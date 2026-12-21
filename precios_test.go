package main

// Compara los precios de tarifas (precios.go) con las páginas oficiales.
// Lo ejecuta cada semana la action .github/workflows/precios.yml; a mano:
//   COMPROBAR_PRECIOS=1 go test -run TestPreciosOficiales .

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const (
	paginaClaude = "https://platform.claude.com/docs/en/about-claude/pricing.md"
	paginaOpenAI = "https://developers.openai.com/api/docs/pricing.md"
)

var numeroEnDolares = regexp.MustCompile(`\$([0-9.]+)`)

func TestPreciosOficiales(t *testing.T) {
	if os.Getenv("COMPROBAR_PRECIOS") == "" {
		t.Skip("necesita red: COMPROBAR_PRECIOS=1")
	}
	claude, err := descargar(paginaClaude)
	if err != nil {
		t.Fatal(paginaClaude, err)
	}
	openai, err := descargar(paginaOpenAI)
	if err != nil {
		t.Fatal(paginaOpenAI, err)
	}

	for modelo, tf := range tarifas {
		if strings.HasPrefix(modelo, "claude-") {
			comprobarClaude(t, string(claude), modelo, tf)
		} else {
			comprobarOpenAI(t, string(openai), modelo, tf)
		}
	}
}

// Tabla de Claude: entrada, escritura 5 min, escritura 1 h, lectura, salida.
// Los modelos con tarifa larga tienen dos filas: "(for prompts up to ..." y "(for prompts over ...".
func comprobarClaude(t *testing.T, pagina, modelo string, tf tarifa) {
	nombre := nombreClaude(modelo)
	if tf.umbral == 0 {
		comparar(t, modelo, tf.normal, filaDeTabla(pagina, "| "+nombre+" |"))
		return
	}
	comparar(t, modelo, tf.normal, filaDeTabla(pagina, "| "+nombre+" (for prompts up to"))
	comparar(t, modelo+" (larga)", tf.larga, filaDeTabla(pagina, "| "+nombre+" (for prompts over"))
}

// Tabla de OpenAI (la primera, la estándar): entrada, salida, lectura, escritura 30 min,
// escritura 12 h, y las mismas cinco para contexto largo.
func comprobarOpenAI(t *testing.T, pagina, modelo string, tf tarifa) {
	fila := filaDeTabla(pagina, "| "+modelo+" |")
	if len(fila) < 10 {
		t.Errorf("%s: no aparece en %s con los 10 precios esperados", modelo, paginaOpenAI)
		return
	}
	comparar(t, modelo, tf.normal, []float64{fila[0], fila[3], fila[4], fila[2], fila[1]})
	comparar(t, modelo+" (larga)", tf.larga, []float64{fila[5], fila[8], fila[9], fila[7], fila[6]})
}

// "claude-opus-5-5" -> "Claude Opus 5.5"
func nombreClaude(modelo string) string {
	partes := strings.Split(strings.TrimPrefix(modelo, "claude-"), "-")
	return "Claude " + strings.ToUpper(partes[0][:1]) + partes[0][1:] + " " + strings.Join(partes[1:], ".")
}

// Precios de la primera fila de tabla que empieza por inicio, en el orden de sus columnas.
func filaDeTabla(pagina, inicio string) []float64 {
	var precios []float64
	for _, linea := range strings.Split(pagina, "\n") {
		if !strings.HasPrefix(linea, inicio) {
			continue
		}
		for _, celda := range strings.Split(linea, "|")[2:] {
			encontrado := numeroEnDolares.FindStringSubmatch(celda)
			if encontrado != nil {
				valor, _ := strconv.ParseFloat(encontrado[1], 64)
				precios = append(precios, valor)
			}
		}
		return precios
	}
	return nil
}

// Orden de p: entrada, escritura corta, escritura larga, lectura, salida.
func comparar(t *testing.T, modelo string, p precio, oficial []float64) {
	if len(oficial) < 5 {
		t.Errorf("%s: no aparece en la página oficial", modelo)
		return
	}
	nuestro := []float64{p.entrada, p.escrituraCorta, p.escrituraLarga, p.lectura, p.salida}
	for i := range nuestro {
		if nuestro[i] != oficial[i] {
			t.Errorf("%s: precios.go tiene %v y la página oficial %v (entrada, escritura corta, escritura larga, lectura, salida)", modelo, nuestro, oficial[:5])
			return
		}
	}
}
