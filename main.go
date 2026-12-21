// Monitor del cupo y los tokens de Claude Code y Codex en la bandeja del sistema.
// Solo lee ficheros locales: sin red y sin credenciales.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"fyne.io/systray"
)

var nombres = [4]string{"Claude 5 horas", "Claude semanal", "Codex 5 horas", "Codex semanal"}
var diasSemana = [7]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"}

// Página con las barras; se reescribe en cada actualización y el navegador la recarga sola.
var rutaPagina string

func main() {
	systray.Run(alArrancar, nil)
}

func alArrancar() {
	cache, _ := os.UserCacheDir()
	rutaPagina = filepath.Join(cache, "tokens-monitor", "cupo.html")
	os.MkdirAll(filepath.Dir(rutaPagina), 0755)

	systray.SetOnTapped(abrirPagina) // clic izquierdo: barras; clic derecho: menú
	ver := systray.AddMenuItem("Ver cupo", "")
	actualizar := systray.AddMenuItem("Actualizar", "")
	inicio := systray.AddMenuItemCheckbox("Iniciar con el sistema", "", inicioActivado())
	salir := systray.AddMenuItem("Salir", "")
	go bucle(ver, actualizar, inicio, salir)
}

func abrirPagina() {
	abrir(rutaPagina)
}

// Actualiza cada 30 segundos y atiende el menú.
func bucle(ver, actualizar, inicio, salir *systray.MenuItem) {
	temporizador := time.NewTicker(30 * time.Second)
	for {
		mostrar()
		select {
		case <-temporizador.C:
		case <-actualizar.ClickedCh:
		case <-ver.ClickedCh:
			abrirPagina()
		case <-inicio.ClickedCh:
			cambiarInicio(!inicio.Checked())
			if inicioActivado() {
				inicio.Check()
			} else {
				inicio.Uncheck()
			}
		case <-salir.ClickedCh:
			systray.Quit()
			return
		}
	}
}

func mostrar() {
	leerTodo()
	cupos := [4]cupo{claude5h, claudeSemanal, codex5h, codexSemanal}
	os.WriteFile(rutaPagina, []byte(pagina(cupos)), 0644)
	systray.SetIcon(icono(cupos))
	hoy := time.Now().Format("2006-01-02")
	systray.SetTooltip("Claude hoy " + abreviar(tokensClaude[hoy]) + " | Codex hoy " + abreviar(tokensCodex[hoy]))
}

// Porcentaje vigente: si la ventana ya se reinició, es 0.
func (c cupo) actual() float64 {
	if time.Now().Before(c.reinicio) {
		return min(c.porcentaje, 100)
	}
	return 0
}

func describir(c cupo) string {
	if c.reinicio.IsZero() {
		return "sin dato"
	}
	if time.Now().After(c.reinicio) {
		return "reiniciado"
	}
	r := c.reinicio.Local()
	return fmt.Sprintf("%.0f%% · reinicio %s %s", c.actual(), diasSemana[r.Weekday()], r.Format("2/01 15:04"))
}

func colorDe(p float64) color.RGBA {
	if p >= 80 {
		return color.RGBA{225, 60, 60, 255} // rojo del 80 % al 100 %
	}
	if p >= 50 {
		return color.RGBA{240, 150, 40, 255} // naranja del 50 % al 80 %
	}
	return color.RGBA{60, 130, 230, 255} // azul hasta el 50 %
}

const plantilla = `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="utf-8">
<meta http-equiv="refresh" content="30">
<title>Cupo de Claude y Codex</title>
<style>
body { background: #202020; color: #eee; font: 15px system-ui, "Segoe UI", sans-serif; margin: 0; }
main { width: 400px; margin: 48px auto; }
.fila { display: flex; justify-content: space-between; margin-top: 20px; }
.dato { color: #aaa; }
.barra { height: 12px; background: #464646; margin-top: 6px; border-radius: 3px; overflow: hidden; }
.barra div { height: 100%%; }
</style>
</head>
<body><main>%s</main></body>
</html>
`

func pagina(cupos [4]cupo) string {
	var filas strings.Builder
	for i, c := range cupos {
		r := colorDe(c.actual())
		fmt.Fprintf(&filas, `<div class="fila"><span>%s</span><span class="dato">%s</span></div>`, nombres[i], describir(c))
		fmt.Fprintf(&filas, `<div class="barra"><div style="width: %.0f%%; background: #%02x%02x%02x"></div></div>`, c.actual(), r.R, r.G, r.B)
		filas.WriteString("\n")
	}
	return fmt.Sprintf(plantilla, filas.String())
}

// Círculo del color del cupo más alto; gris si no hay ningún dato.
func icono(cupos [4]cupo) []byte {
	relleno := color.RGBA{128, 128, 128, 255}
	maximo := -1.0
	for _, c := range cupos {
		if !c.reinicio.IsZero() && c.actual() > maximo {
			maximo = c.actual()
			relleno = colorDe(maximo)
		}
	}

	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			// Borde suavizado: opacidad según lo cerca que está el píxel del radio.
			distancia := math.Hypot(float64(x)-15.5, float64(y)-15.5)
			opacidad := math.Max(0, math.Min(1, 14.5-distancia))
			a := uint8(255 * opacidad)
			img.Set(x, y, color.RGBA{uint8(float64(relleno.R) * opacidad), uint8(float64(relleno.G) * opacidad), uint8(float64(relleno.B) * opacidad), a})
		}
	}

	var imagen bytes.Buffer
	png.Encode(&imagen, img)
	if runtime.GOOS != "windows" {
		return imagen.Bytes()
	}
	// Windows pide un .ico: cabecera de un icono de 32x32 con el PNG dentro.
	ico := []byte{0, 0, 1, 0, 1, 0, 32, 32, 0, 0, 1, 0, 32, 0}
	ico = binary.LittleEndian.AppendUint32(ico, uint32(imagen.Len()))
	ico = binary.LittleEndian.AppendUint32(ico, 22)
	return append(ico, imagen.Bytes()...)
}

func abreviar(n int64) string {
	if n >= 1000000 {
		return strings.Replace(fmt.Sprintf("%.1fM", float64(n)/1000000), ".", ",", 1)
	}
	if n >= 1000 {
		return fmt.Sprintf("%dk", n/1000)
	}
	return fmt.Sprint(n)
}
