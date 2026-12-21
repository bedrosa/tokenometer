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
	"runtime"
	"strings"
	"time"

	"fyne.io/systray"
)

var nombres = [4]string{"Claude 5 horas", "Claude semanal", "Codex 5 horas", "Codex semanal"}
var diasSemana = [7]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"}

func main() {
	systray.Run(alArrancar, nil)
}

func alArrancar() {
	var lineas [4]*systray.MenuItem
	for i := range lineas {
		lineas[i] = systray.AddMenuItem(nombres[i], "")
		lineas[i].Disable()
	}
	systray.AddSeparator()
	actualizar := systray.AddMenuItem("Actualizar", "")
	inicio := systray.AddMenuItemCheckbox("Iniciar con el sistema", "", inicioActivado())
	salir := systray.AddMenuItem("Salir", "")
	go bucle(lineas, actualizar, inicio, salir)
}

// Actualiza cada 30 segundos y atiende el menú.
func bucle(lineas [4]*systray.MenuItem, actualizar, inicio, salir *systray.MenuItem) {
	temporizador := time.NewTicker(30 * time.Second)
	for {
		mostrar(lineas)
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

func mostrar(lineas [4]*systray.MenuItem) {
	leerTodo()
	cupos := [4]cupo{claude5h, claudeSemanal, codex5h, codexSemanal}
	for i, c := range cupos {
		lineas[i].SetTitle(nombres[i] + ": " + describir(c))
	}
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
	return fmt.Sprintf("%.0f%%, reinicio %s %s", c.actual(), diasSemana[r.Weekday()], r.Format("2/01 15:04"))
}

// Dibuja las cuatro barras, de arriba abajo en el orden de nombres.
func icono(cupos [4]cupo) []byte {
	gris := color.RGBA{128, 128, 128, 255}
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for i, c := range cupos {
		p := c.actual()
		relleno := color.RGBA{60, 130, 230, 255} // azul hasta el 50 %
		if p >= 50 {
			relleno = color.RGBA{240, 150, 40, 255} // naranja del 50 % al 80 %
		}
		if p >= 80 {
			relleno = color.RGBA{225, 60, 60, 255} // rojo del 80 % al 100 %
		}
		lleno := int(32 * p / 100)
		for y := i*8 + 1; y < i*8+7; y++ {
			for x := 0; x < 32; x++ {
				if x < lleno {
					img.Set(x, y, relleno)
				} else {
					img.Set(x, y, gris)
				}
			}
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
