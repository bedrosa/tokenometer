package main

// Coste estimado si los tokens se pagaran por API, con los precios públicos de cada modelo.
// Las suscripciones no cobran así: es solo una referencia.

// Precios en dólares por millón de tokens.
type precio struct {
	entrada        float64
	escrituraCorta float64 // caché de 5 minutos (Claude) o 30 minutos (OpenAI)
	escrituraLarga float64 // caché de 1 hora (Claude) o 12 horas (OpenAI)
	lectura        float64
	salida         float64
}

// Algunos modelos cobran más cuando una petición pasa de cierto número de tokens de entrada.
type tarifa struct {
	normal precio
	larga  precio
	umbral int64 // 0 si el modelo no tiene tarifa larga
}

// Fuentes (consultadas el 2026-12-21):
// https://platform.claude.com/docs/en/about-claude/pricing
// https://developers.openai.com/api/docs/pricing
// Un modelo que no esté aquí no se cuenta en el coste: la ventana lo avisa (modelosSinPrecio).
// Una action semanal compara estos precios con las páginas oficiales (precios_test.go).
var tarifas = map[string]tarifa{
	"claude-fable-5-2":  {normal: precio{8, 10, 16, 0.20, 40}},
	"claude-fable-5-1":  {normal: precio{10, 12.50, 20, 0.25, 50}},
	"claude-opus-5-5":   {normal: precio{4, 5, 8, 0.20, 20}},
	"claude-opus-5":     {normal: precio{5, 6.25, 10, 0.50, 25}},
	"claude-opus-4-8":   {normal: precio{5, 6.25, 10, 0.50, 25}},
	"claude-sonnet-5-5": {normal: precio{2, 2.50, 4, 0.10, 10}},
	"claude-sonnet-5":   {normal: precio{2, 2.50, 4, 0.20, 10}},
	"claude-haiku-5-5":  {normal: precio{0.10, 0.125, 0.20, 0.01, 0.50}, larga: precio{0.50, 0.625, 1, 0.05, 2.50}, umbral: 100000},

	"gpt-6.3-astra": {normal: precio{8, 10, 20, 0.40, 40}, larga: precio{16, 20, 40, 0.80, 60}, umbral: 272000},
	"gpt-6.2-sol":   {normal: precio{2, 2.50, 5, 0.10, 10}, larga: precio{4, 5, 10, 0.20, 15}, umbral: 272000},
	"gpt-6.1-sol":   {normal: precio{2, 2.50, 5, 0.10, 10}, larga: precio{4, 5, 10, 0.20, 15}, umbral: 272000},
	"gpt-6-astra":   {normal: precio{10, 12.50, 25, 1, 50}, larga: precio{20, 25, 50, 2, 75}, umbral: 272000},
}

// Modelos usados que no están en tarifas.
var modelosSinPrecio = map[string]bool{}

// Coste en dólares de una petición. Se pasa a euros al mostrarlo (ver cambio.go).
func costeDolares(modelo string, entrada, escrituraCorta, escrituraLarga, lectura, salida int64) float64 {
	t, conocido := tarifas[modelo]
	if !conocido {
		if modelo != "" && entrada+escrituraCorta+escrituraLarga+lectura+salida > 0 {
			modelosSinPrecio[modelo] = true
		}
		return 0
	}
	p := t.normal
	if t.umbral > 0 && entrada+escrituraCorta+escrituraLarga+lectura > t.umbral {
		p = t.larga
	}
	dolares := float64(entrada)*p.entrada + float64(escrituraCorta)*p.escrituraCorta +
		float64(escrituraLarga)*p.escrituraLarga + float64(lectura)*p.lectura + float64(salida)*p.salida
	return dolares / 1000000
}
