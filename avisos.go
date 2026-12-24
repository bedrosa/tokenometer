package main

// Avisos de cupo, si se activan en el menú: cada 5 minutos lee lo nuevo de los registros y, cuando un cupo
// llega al 90 %, manda una notificación. Desactivados (por defecto), no se lee nada con la ventana cerrada.

import (
	"fmt"
	"math"
	"time"

	"fyne.io/fyne/v2"
)

var vigilancia *time.Timer

func avisosActivados() bool {
	return aplicacion.Preferences().Bool("avisos")
}

func alternarAvisos() {
	aplicacion.Preferences().SetBool("avisos", !avisosActivados())
	construirMenu()
	vigilar()
}

func vigilar() {
	if vigilancia != nil {
		vigilancia.Stop()
	}
	if !avisosActivados() {
		return
	}
	leerTodo()
	avisar("Claude", "5 horas", claude5h)
	avisar("Claude", "Semanal", claudeSemanal)
	avisar("Codex", "5 horas", codex5h)
	avisar("Codex", "Semanal", codexSemanal)
	vigilancia = time.AfterFunc(5*time.Minute, func() { fyne.Do(vigilar) })
}

// Una sola vez por ventana: se guarda el reinicio de la última avisada, que puede variar algo entre lecturas.
func avisar(herramienta, nombre string, c cupo) {
	preferencias, avisado := aplicacion.Preferences(), "avisado "+herramienta+" "+nombre
	if c.actual() < 90 || c.reinicio.Sub(time.Unix(int64(preferencias.Float(avisado)), 0)) < time.Hour {
		return
	}
	preferencias.SetFloat(avisado, float64(c.reinicio.Unix()))
	aplicacion.SendNotification(fyne.NewNotification(herramienta+" - "+tr(nombre),
		fmt.Sprintf("%.0f %% %s, %s", math.Ceil(c.actual()), tr("usado"), describir(c))))
}
