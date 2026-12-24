package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Las pone la compilación de cada release (-ldflags -X). En una copia compilada a mano quedan así.
var (
	version     = "desarrollo"
	repositorio = ""
)

// El plazo incluye la descarga entera: 25 MB, también con conexiones lentas.
var clienteWeb = &http.Client{Timeout: 15 * time.Minute}

// Ventana que muestra el paso en que va la actualización y la descarga.
// Los datos enlazados (binding) se pueden cambiar desde la descarga, que va en segundo plano.
var (
	ventanaActualizacion fyne.Window
	barraActualizacion   *widget.ProgressBar
	pasoActualizacion    = binding.NewString()
	avanceActualizacion  = binding.NewFloat()
	actualizando         bool // para no lanzar dos a la vez
)

type release struct {
	Version  string `json:"tag_name"`
	Ficheros []struct {
		Nombre string `json:"name"`
		URL    string `json:"browser_download_url"`
	} `json:"assets"`
}

func alPulsarActualizacion() {
	if ventanaActualizacion == nil {
		ventanaActualizacion = aplicacion.NewWindow("TokenSlop")
		ventanaActualizacion.SetFixedSize(true)
		ventanaActualizacion.SetCloseIntercept(ocultarActualizacion)
	}
	if actualizando {
		ventanaActualizacion.Show()
		ventanaActualizacion.RequestFocus()
		return
	}
	actualizando = true
	pasoActualizacion.Set(tr("Buscando una versión nueva..."))
	avanceActualizacion.Set(0)
	margen := layout.NewCustomPaddedLayout(16*escala, 16*escala, 20*escala, 20*escala)
	barraActualizacion = widget.NewProgressBarWithData(avanceActualizacion)
	mensaje := widget.NewLabelWithData(pasoActualizacion)
	mensaje.Wrapping = fyne.TextWrapWord
	contenido := container.NewVBox(mensaje, barraActualizacion)
	ventanaActualizacion.SetContent(container.New(margen, contenido))
	ventanaActualizacion.Resize(fyne.NewSize(420*escala, contenido.MinSize().Height+32*escala))
	ventanaActualizacion.CenterOnScreen()
	ventanaActualizacion.Show()
	ventanaActualizacion.RequestFocus()
	go buscarActualizacion()
}

func ocultarActualizacion() {
	ventanaActualizacion.Hide()
}

// Sin nada que descargar (ya al día) o con un error: queda solo el mensaje.
func quitarBarra() {
	actualizando = false
	barraActualizacion.Hide()
	ventanaActualizacion.Resize(fyne.NewSize(420*escala, ventanaActualizacion.Content().MinSize().Height))
}

// Recibe lo que se va descargando del ejecutable y mueve la barra.
type contador struct {
	leido, total int64
}

func (c *contador) Write(datos []byte) (int, error) {
	c.leido += int64(len(datos))
	if c.total > 0 {
		avanceActualizacion.Set(float64(c.leido) / float64(c.total))
	}
	return len(datos), nil
}

// Solo al pulsar "Buscar actualización".
func buscarActualizacion() {
	mensaje, reiniciar, err := actualizarPrograma()
	if err != nil {
		mensaje = tr("No se pudo actualizar:") + " " + err.Error()
	}
	pasoActualizacion.Set(mensaje)
	if !reiniciar {
		fyne.Do(quitarBarra)
		return
	}
	time.Sleep(2 * time.Second) // que se llegue a leer antes de reiniciar
	exe, _ := os.Executable()
	exec.Command(exe).Start()
	fyne.Do(fyne.CurrentApp().Quit)
}

func actualizarPrograma() (string, bool, error) {
	if repositorio == "" {
		return "", false, errors.New(tr("esta copia no viene de una release"))
	}
	var ultima release
	if err := descargarJSON("https://api.github.com/repos/"+repositorio+"/releases/latest", &ultima); err != nil {
		return "", false, err
	}
	if !esMasNueva(ultima.Version, version) {
		return fmt.Sprintf(tr("Ya tienes la última versión (%s), crack!"), version), false, nil
	}

	nombre := nombreEjecutable()
	pasoActualizacion.Set(tr("Descargando") + " " + ultima.Version + "...")
	programa, err := descargar(urlDe(ultima, nombre), true)
	if err != nil {
		return "", false, err
	}
	suma, err := descargar(urlDe(ultima, nombre+".sha256"), false)
	if err != nil {
		return "", false, err
	}
	calculada := sha256.Sum256(programa)
	if !strings.HasPrefix(strings.TrimSpace(string(suma)), hex.EncodeToString(calculada[:])) {
		return "", false, errors.New(tr("la descarga no coincide con su suma SHA-256"))
	}
	pasoActualizacion.Set(tr("Instalando") + " " + ultima.Version + "...")
	if strings.HasSuffix(nombre, ".zip") {
		programa, err = sacarDeLaApp(programa)
		if err != nil {
			return "", false, err
		}
	}
	if err := sustituir(programa); err != nil {
		return "", false, err
	}
	return tr("Actualizado a") + " " + ultima.Version + ". " + tr("Reiniciando..."), true, nil
}

// Compara versiones como "v1.17.1" número a número: solo se actualiza a una más nueva.
func esMasNueva(nueva, actual string) bool {
	var a, b [3]int
	fmt.Sscanf(nueva, "v%d.%d.%d", &a[0], &a[1], &a[2])
	fmt.Sscanf(actual, "v%d.%d.%d", &b[0], &b[1], &b[2])
	return slices.Compare(a[:], b[:]) > 0
}

func nombreEjecutable() string {
	if runtime.GOOS == "windows" {
		return "tokenslop-windows.exe"
	}
	if runtime.GOOS == "darwin" {
		return "tokenslop-macos.zip" // un solo ejecutable para chip M e Intel
	}
	return "tokenslop-linux"
}

// En Mac la release es un zip con TokenSlop.app: se usa solo el ejecutable de dentro.
func sacarDeLaApp(datos []byte) ([]byte, error) {
	archivo, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return nil, err
	}
	f, err := archivo.Open("TokenSlop.app/Contents/MacOS/tokenslop")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

func urlDe(r release, nombre string) string {
	for _, f := range r.Ficheros {
		if f.Nombre == nombre {
			return f.URL
		}
	}
	return ""
}

// Con conBarra, la descarga mueve la barra de la ventana de actualización.
func descargar(url string, conBarra bool) ([]byte, error) {
	if url == "" {
		return nil, errors.New(tr("la versión nueva no trae ejecutable para este sistema"))
	}
	peticion, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	peticion.Header.Set("User-Agent", "tokenslop")
	respuesta, err := clienteWeb.Do(peticion)
	if err != nil {
		return nil, err
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s %s", tr("GitHub respondió"), respuesta.Status)
	}
	if conBarra {
		return io.ReadAll(io.TeeReader(respuesta.Body, &contador{total: respuesta.ContentLength}))
	}
	return io.ReadAll(respuesta.Body)
}

func descargarJSON(url string, destino any) error {
	datos, err := descargar(url, false)
	if err != nil {
		return err
	}
	return json.Unmarshal(datos, destino)
}

// Pone el ejecutable nuevo en lugar del actual. Windows no deja sobrescribir un
// ejecutable en uso, pero sí renombrarlo: el viejo se borra en el siguiente arranque.
func sustituir(programa []byte) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.WriteFile(exe+".nuevo", programa, 0755); err != nil {
		return err
	}
	os.Remove(exe + ".viejo")
	if err := os.Rename(exe, exe+".viejo"); err != nil {
		return err
	}
	if err := os.Rename(exe+".nuevo", exe); err != nil {
		os.Rename(exe+".viejo", exe) // se deja como estaba
		return err
	}
	// En Mac, el ejecutable nuevo invalida la firma local de la aplicación: se vuelve a firmar.
	// Allí sí se puede borrar un ejecutable en uso, así que el viejo no se deja dentro.
	if runtime.GOOS == "darwin" {
		os.Remove(exe + ".viejo")
		return exec.Command("codesign", "--force", "--deep", "--sign", "-", filepath.Join(exe, "..", "..", "..")).Run()
	}
	return nil
}

func borrarVersionVieja() {
	exe, _ := os.Executable()
	os.Remove(exe + ".viejo")
}
