package main

// Cambio dólar-euro para mostrar el coste en euros. Es el de referencia del Banco
// Central Europeo: se descarga como mucho una vez al día y se guarda para usarlo sin conexión.

import (
	"encoding/xml"
	"time"

	"fyne.io/fyne/v2"
)

const urlCambio = "https://www.ecb.europa.eu/stats/eurofxref/eurofxref-daily.xml"

// Dólares por euro; 0 mientras no se haya podido descargar nunca (el coste se muestra en dólares).
var (
	dolaresPorEuro float64
	cambioNuevo    float64
)

type cambiosBCE struct {
	Monedas []struct {
		Moneda string  `xml:"currency,attr"`
		Cambio float64 `xml:"rate,attr"`
	} `xml:"Cube>Cube>Cube"`
}

// Usa el último cambio guardado y, si tiene más de un día, pide uno nuevo sin esperar.
func revisarCambio() {
	preferencias := aplicacion.Preferences()
	dolaresPorEuro = preferencias.Float("dolaresPorEuro")
	consultado := time.Unix(int64(preferencias.Int("cambioConsultado")), 0)
	if time.Since(consultado) > 24*time.Hour {
		go descargarCambio()
	}
}

func descargarCambio() {
	datos, err := descargar(urlCambio, false)
	if err != nil {
		return // sin conexión: se sigue con el último cambio guardado
	}
	var cambios cambiosBCE
	if xml.Unmarshal(datos, &cambios) != nil {
		return
	}
	for _, m := range cambios.Monedas {
		if m.Moneda == "USD" && m.Cambio > 0 {
			cambioNuevo = m.Cambio
			fyne.Do(guardarCambio)
		}
	}
}

func guardarCambio() {
	dolaresPorEuro = cambioNuevo
	aplicacion.Preferences().SetFloat("dolaresPorEuro", cambioNuevo)
	aplicacion.Preferences().SetInt("cambioConsultado", int(time.Now().Unix()))
	if visible {
		pintar() // la primera vez llega con la ventana ya abierta: pasar el coste a euros
	}
}
