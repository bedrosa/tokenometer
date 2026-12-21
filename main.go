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
	"runtime"
	"strings"
	"time"

	"fyne.io/systray"
)

// Nombres cortos: el texto al pasar el ratón admite como mucho 127 caracteres en Windows.
var nombres = [4]string{"Claude 5h", "Claude 7d", "Codex 5h", "Codex 7d"}
var diasSemana = [7]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"}

func main() {
	systray.Run(alArrancar, nil)
}

func alArrancar() {
	tokens := systray.AddMenuItem("", "")
	tokens.Disable()
	systray.AddSeparator()
	actualizar := systray.AddMenuItem("Actualizar", "")
	inicio := systray.AddMenuItemCheckbox("Iniciar con el sistema", "", inicioActivado())
	salir := systray.AddMenuItem("Salir", "")
	go bucle(tokens, actualizar, inicio, salir)
}

// Actualiza cada 30 segundos y atiende el menú.
func bucle(tokens, actualizar, inicio, salir *systray.MenuItem) {
	temporizador := time.NewTicker(30 * time.Second)
	for {
		mostrar(tokens)
		select {
		case <-temporizador.C:
		case <-actualizar.ClickedCh:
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

func mostrar(tokens *systray.MenuItem) {
	leerTodo()
	cupos := [4]cupo{claude5h, claudeSemanal, codex5h, codexSemanal}

	var lineas []string
	for i, c := range cupos {
		lineas = append(lineas, barra(c)+" "+nombres[i]+" "+describir(c))
	}
	systray.SetTooltip(strings.Join(lineas, "\n"))
	systray.SetIcon(icono(cupos))

	hoy := time.Now().Format("2006-01-02")
	tokens.SetTitle("Tokens hoy: Claude " + abreviar(tokensClaude[hoy]) + ", Codex " + abreviar(tokensCodex[hoy]))
}

// Porcentaje vigente: si la ventana ya se reinició, es 0.
func (c cupo) actual() float64 {
	if time.Now().Before(c.reinicio) {
		return min(c.porcentaje, 100)
	}
	return 0
}

// Barra de texto de 8 bloques.
func barra(c cupo) string {
	llenos := int(math.Round(c.actual() / 100 * 8))
	return strings.Repeat("█", llenos) + strings.Repeat("░", 8-llenos)
}

func describir(c cupo) string {
	if c.reinicio.IsZero() {
		return "sin dato"
	}
	if time.Now().After(c.reinicio) {
		return "reiniciado"
	}
	r := c.reinicio.Local()
	hora := r.Format("15:04")
	if r.Sub(time.Now()) > 24*time.Hour {
		hora = diasSemana[r.Weekday()] + " " + hora
	}
	return fmt.Sprintf("%.0f%% %s", c.actual(), hora)
}

// Círculo del color del cupo más alto; gris si no hay ningún dato.
func icono(cupos [4]cupo) []byte {
	relleno := color.RGBA{128, 128, 128, 255}
	maximo := -1.0
	for _, c := range cupos {
		if !c.reinicio.IsZero() && c.actual() > maximo {
			maximo = c.actual()
			relleno = color.RGBA{60, 130, 230, 255} // azul hasta el 50 %
			if maximo >= 50 {
				relleno = color.RGBA{240, 150, 40, 255} // naranja del 50 % al 80 %
			}
			if maximo >= 80 {
				relleno = color.RGBA{225, 60, 60, 255} // rojo del 80 % al 100 %
			}
		}
	}

	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			// Borde suavizado: opacidad según lo cerca que está el píxel del radio.
			distancia := math.Hypot(float64(x)-15.5, float64(y)-15.5)
			o := math.Max(0, math.Min(1, 14.5-distancia))
			img.Set(x, y, color.RGBA{uint8(float64(relleno.R) * o), uint8(float64(relleno.G) * o), uint8(float64(relleno.B) * o), uint8(255 * o)})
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
