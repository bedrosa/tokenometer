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
	"strings"
	"time"

	"fyne.io/fyne/v2"
)

// Las pone la compilación de cada release (-ldflags -X). En una copia compilada a mano quedan así.
var (
	version     = "desarrollo"
	repositorio = ""
)

var clienteWeb = &http.Client{Timeout: 2 * time.Minute}

type release struct {
	Version  string `json:"tag_name"`
	Ficheros []struct {
		Nombre string `json:"name"`
		URL    string `json:"browser_download_url"`
	} `json:"assets"`
}

func alPulsarActualizacion() {
	go buscarActualizacion()
}

// Única conexión a la red del programa, y solo al pulsar "Buscar actualización".
func buscarActualizacion() {
	mensaje, reiniciar, err := actualizarPrograma()
	if err != nil {
		mensaje = tr("No se pudo actualizar:") + " " + err.Error()
	}
	fyne.CurrentApp().SendNotification(fyne.NewNotification("tokens-monitor", mensaje))
	if reiniciar {
		exe, _ := os.Executable()
		exec.Command(exe).Start()
		fyne.Do(fyne.CurrentApp().Quit)
	}
}

func actualizarPrograma() (string, bool, error) {
	if repositorio == "" {
		return "", false, errors.New(tr("esta copia no viene de una release"))
	}
	var ultima release
	if err := descargarJSON("https://api.github.com/repos/"+repositorio+"/releases/latest", &ultima); err != nil {
		return "", false, err
	}
	if ultima.Version == version {
		return tr("Ya tienes la última versión") + " (" + version + ").", false, nil
	}

	nombre := nombreEjecutable()
	programa, err := descargar(urlDe(ultima, nombre))
	if err != nil {
		return "", false, err
	}
	suma, err := descargar(urlDe(ultima, nombre+".sha256"))
	if err != nil {
		return "", false, err
	}
	calculada := sha256.Sum256(programa)
	if !strings.HasPrefix(strings.TrimSpace(string(suma)), hex.EncodeToString(calculada[:])) {
		return "", false, errors.New(tr("la descarga no coincide con su suma SHA-256"))
	}
	if strings.HasSuffix(nombre, ".zip") {
		programa, err = sacarDeLaApp(programa)
		if err != nil {
			return "", false, err
		}
	}
	if err := sustituir(programa); err != nil {
		return "", false, err
	}
	return tr("Actualizado a") + " " + ultima.Version + ".", true, nil
}

func nombreEjecutable() string {
	if runtime.GOOS == "windows" {
		return "tokens-monitor-windows.exe"
	}
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		return "tokens-monitor-macos-arm64.zip"
	}
	if runtime.GOOS == "darwin" {
		return "tokens-monitor-macos-intel.zip"
	}
	return "tokens-monitor-linux"
}

// En Mac la release es un zip con tokens-monitor.app: se usa solo el ejecutable de dentro.
func sacarDeLaApp(datos []byte) ([]byte, error) {
	archivo, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return nil, err
	}
	f, err := archivo.Open("tokens-monitor.app/Contents/MacOS/tokens-monitor")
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

func descargar(url string) ([]byte, error) {
	if url == "" {
		return nil, errors.New(tr("la versión nueva no trae ejecutable para este sistema"))
	}
	peticion, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	peticion.Header.Set("User-Agent", "tokens-monitor")
	respuesta, err := clienteWeb.Do(peticion)
	if err != nil {
		return nil, err
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s %s", tr("GitHub respondió"), respuesta.Status)
	}
	return io.ReadAll(respuesta.Body)
}

func descargarJSON(url string, destino any) error {
	datos, err := descargar(url)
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
