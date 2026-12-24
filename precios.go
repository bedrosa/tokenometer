package main

// Coste estimado si los tokens se pagaran por API, con los precios públicos de cada modelo.
// Las suscripciones no cobran así: es solo una referencia.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"regexp"
)

// Precios en dólares por millón de tokens.
type precio struct {
	Entrada        float64
	EscrituraCorta float64 // caché de 5 minutos (Claude) o 30 minutos (OpenAI)
	EscrituraLarga float64 // caché de 1 hora (Claude) o 12 horas (OpenAI)
	Lectura        float64
	Salida         float64
}

// Algunos modelos cobran más cuando una petición pasa de cierto número de tokens de entrada.
type tarifa struct {
	Normal precio
	Larga  precio
	Umbral int64 // 0 si el modelo no tiene tarifa larga
}

// precios.json lo genera cada lunes la action .github/workflows/precios.yml a partir de las
// páginas oficiales de Anthropic y OpenAI (ver actualizar-precios). Un modelo que no esté ahí,
// como codex-auto-review, no se cuenta en el coste: en el detalle sale con un guion.
//
//go:embed precios.json
var datosPrecios []byte

var (
	tarifas      = leerTarifas()
	huellaPrecio = fmt.Sprintf("2-%08x", crc32.ChecksumIEEE(datosPrecios)) // cambia si cambian los precios; subir el 2 obliga a releer todos los registros
	fechaFinal   = regexp.MustCompile(`-[0-9]{8}$`)
)

func leerTarifas() map[string]tarifa {
	var t map[string]tarifa
	json.Unmarshal(datosPrecios, &t)
	return t
}

// Algunos modelos antiguos aparecen en los registros con fecha: "claude-sonnet-4-5-20250929".
func buscarTarifa(modelo string) (tarifa, bool) {
	t, conocido := tarifas[modelo]
	if !conocido {
		t, conocido = tarifas[fechaFinal.ReplaceAllString(modelo, "")]
	}
	return t, conocido
}

// Coste en dólares de una petición. Se pasa a euros al mostrarlo (ver cambio.go).
func costeDolares(modelo string, entrada, escrituraCorta, escrituraLarga, lectura, salida int64) float64 {
	t, conocido := buscarTarifa(modelo)
	if !conocido {
		return 0
	}
	p := t.Normal
	if t.Umbral > 0 && entrada+escrituraCorta+escrituraLarga+lectura > t.Umbral {
		p = t.Larga
	}
	dolares := float64(entrada)*p.Entrada + float64(escrituraCorta)*p.EscrituraCorta +
		float64(escrituraLarga)*p.EscrituraLarga + float64(lectura)*p.Lectura + float64(salida)*p.Salida
	return dolares / 1000000
}
