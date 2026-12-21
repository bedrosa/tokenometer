// Descarga las tablas de precios oficiales de Anthropic y OpenAI y escribe precios.json,
// que el programa lleva dentro (ver precios.go). Lo ejecuta cada lunes la action
// .github/workflows/precios.yml; a mano, desde la raíz del repositorio:
//
//	go run ./actualizar-precios
//
// Si algún control falla no escribe nada y termina con error, para que la action abra un issue.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	paginaClaude = "https://platform.claude.com/docs/en/about-claude/pricing.md"
	paginaOpenAI = "https://developers.openai.com/api/docs/pricing.md"
	fichero      = "precios.json"
	umbralOpenAI = 272000 // la página: "Above 272,000 input tokens, Long rates apply"
)

// Mismo formato que en precios.go: dólares por millón de tokens.
type precio struct {
	Entrada        float64
	EscrituraCorta float64
	EscrituraLarga float64
	Lectura        float64
	Salida         float64
}

type tarifa struct {
	Normal precio
	Larga  precio
	Umbral int64
}

var (
	dolares    = regexp.MustCompile(`\$([0-9.,]+)`)
	enlace     = regexp.MustCompile(`\s*\(\[[^\]]*\]\([^)]*\)\)`) // "([retired, ...](https://...))"
	tramoCorto = regexp.MustCompile(`\s*\(for prompts up to ([0-9,]+) tokens\)`)
	tramoLargo = regexp.MustCompile(`\s*\(for prompts over [0-9,]+ tokens\)`)
)

var errores []string

func main() {
	nuevas := map[string]tarifa{}
	leerClaude(seccion(descargar(paginaClaude), "## Model pricing", "\n## "), nuevas)
	leerOpenAI(seccion(descargar(paginaOpenAI), "### Standard pricing data", "\n### "), nuevas)

	viejas := map[string]tarifa{}
	datos, _ := os.ReadFile(fichero)
	json.Unmarshal(datos, &viejas)
	comprobar(viejas, nuevas)
	if len(errores) > 0 {
		fmt.Println(strings.Join(errores, "\n"))
		os.Exit(1)
	}

	resumen := cambios(viejas, nuevas)
	if len(resumen) == 0 {
		fmt.Println("Los precios no han cambiado.")
		return
	}
	salida, _ := json.MarshalIndent(nuevas, "", "  ")
	os.WriteFile(fichero, append(salida, '\n'), 0o644)
	fmt.Println(strings.Join(resumen, "\n"))
}

func descargar(url string) string {
	respuesta, err := http.Get(url)
	if err != nil {
		fmt.Println(url, err)
		os.Exit(1)
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		fmt.Println(url, respuesta.Status)
		os.Exit(1)
	}
	datos, _ := io.ReadAll(respuesta.Body)
	return string(datos)
}

// Texto desde la línea inicio hasta el siguiente fin.
func seccion(texto, inicio, fin string) string {
	_, resto, encontrado := strings.Cut(texto, inicio)
	if !encontrado {
		errores = append(errores, "no se encuentra la sección "+inicio)
		return ""
	}
	parte, _, _ := strings.Cut(resto, fin)
	return parte
}

// Celdas de una fila de tabla markdown, sin los bordes.
func celdas(linea string) []string {
	partes := strings.Split(linea, "|")
	for i := range partes {
		partes[i] = strings.TrimSpace(partes[i])
	}
	return partes[1 : len(partes)-1]
}

// Precio de una celda: "$0.20 / MTok<sup>1</sup>" es 0.20 y "-" (sin precio) es 0.
func valor(modelo, celda string) float64 {
	if celda == "-" {
		return 0
	}
	encontrado := dolares.FindStringSubmatch(celda)
	if encontrado == nil {
		errores = append(errores, fmt.Sprintf("%s: no se entiende el precio %q", modelo, celda))
		return 0
	}
	numero, _ := strconv.ParseFloat(strings.ReplaceAll(encontrado[1], ",", ""), 64)
	return numero
}

// Tabla de Claude: modelo, entrada, escritura 5 min, escritura 1 h, lectura, salida.
// Un modelo con tarifa larga tiene dos filas: "(for prompts up to N tokens)" y "(for prompts over N tokens)".
func leerClaude(tabla string, tarifas map[string]tarifa) {
	for _, linea := range strings.Split(tabla, "\n") {
		if !strings.HasPrefix(linea, "| Claude ") {
			continue
		}
		c := celdas(linea)
		nombre := enlace.ReplaceAllString(c[0], "")
		larga := tramoLargo.MatchString(nombre)
		nombre = tramoLargo.ReplaceAllString(nombre, "")
		umbral := tramoCorto.FindStringSubmatch(nombre)
		nombre = tramoCorto.ReplaceAllString(nombre, "")
		// "Claude Opus 5.5" -> "claude-opus-5-5"
		modelo := strings.ToLower(strings.NewReplacer(" ", "-", ".", "-").Replace(nombre))
		if len(c) != 6 {
			errores = append(errores, modelo+": la fila de Claude no tiene 6 columnas")
			continue
		}

		p := precio{valor(modelo, c[1]), valor(modelo, c[2]), valor(modelo, c[3]), valor(modelo, c[4]), valor(modelo, c[5])}
		t := tarifas[modelo]
		if larga {
			t.Larga = p
		} else {
			t.Normal = p
		}
		if umbral != nil {
			t.Umbral, _ = strconv.ParseInt(strings.ReplaceAll(umbral[1], ",", ""), 10, 64)
		}
		tarifas[modelo] = t
	}
}

// Tablas estándar de OpenAI. La de 10 precios: entrada, salida, lectura, escritura 30 min y
// escritura 12 h, primero hasta 272.000 tokens de entrada y luego por encima. La de 3 precios:
// entrada, salida y lectura, sin escrituras ni tarifa larga.
func leerOpenAI(tablas string, tarifas map[string]tarifa) {
	for _, linea := range strings.Split(tablas, "\n") {
		if !strings.HasPrefix(linea, "| ") || strings.HasPrefix(linea, "| Model") || strings.HasPrefix(linea, "| ---") {
			continue
		}
		c := celdas(linea)
		modelo, _, _ := strings.Cut(c[0], " (") // "gpt-5.5 (<272K context length)" -> "gpt-5.5"
		switch len(c) {
		case 11:
			tarifas[modelo] = tarifa{
				Normal: precio{valor(modelo, c[1]), valor(modelo, c[4]), valor(modelo, c[5]), valor(modelo, c[3]), valor(modelo, c[2])},
				Larga:  precio{valor(modelo, c[6]), valor(modelo, c[9]), valor(modelo, c[10]), valor(modelo, c[8]), valor(modelo, c[7])},
				Umbral: umbralOpenAI,
			}
		case 4:
			tarifas[modelo] = tarifa{Normal: precio{valor(modelo, c[1]), 0, 0, valor(modelo, c[3]), valor(modelo, c[2])}}
		default:
			errores = append(errores, modelo+": la fila de OpenAI no tiene 4 ni 11 columnas")
		}
	}
}

// Controles antes de publicar: ningún modelo desaparece, todos tienen precio de entrada y
// de salida, y ningún precio cambia más de un 50 %. Si algo falla, lo revisa una persona.
func comprobar(viejas, nuevas map[string]tarifa) {
	if len(nuevas) == 0 {
		errores = append(errores, "no se ha leído ningún modelo")
	}
	for modelo := range viejas {
		if _, existe := nuevas[modelo]; !existe {
			errores = append(errores, modelo+": ya no aparece en la página oficial")
		}
	}
	for modelo, t := range nuevas {
		if t.Normal.Entrada <= 0 || t.Normal.Salida <= 0 || (t.Umbral > 0 && (t.Larga.Entrada <= 0 || t.Larga.Salida <= 0)) {
			errores = append(errores, modelo+": falta el precio de entrada o de salida")
		}
		vieja, existe := viejas[modelo]
		if existe && (cambioGrande(vieja.Normal, t.Normal) || cambioGrande(vieja.Larga, t.Larga)) {
			errores = append(errores, fmt.Sprintf("%s: cambia más de un 50 %%, de %+v a %+v", modelo, vieja, t))
		}
	}
}

func cambioGrande(antes, ahora precio) bool {
	a := []float64{antes.Entrada, antes.EscrituraCorta, antes.EscrituraLarga, antes.Lectura, antes.Salida}
	b := []float64{ahora.Entrada, ahora.EscrituraCorta, ahora.EscrituraLarga, ahora.Lectura, ahora.Salida}
	for i := range a {
		if a[i] > 0 && (b[i] > a[i]*1.5 || b[i] < a[i]*0.5) {
			return true
		}
	}
	return false
}

// Una línea por modelo nuevo o con precios distintos, para el mensaje del commit.
func cambios(viejas, nuevas map[string]tarifa) []string {
	var resumen []string
	for modelo, t := range nuevas {
		vieja, existe := viejas[modelo]
		if !existe {
			resumen = append(resumen, modelo+": nuevo")
		} else if vieja != t {
			resumen = append(resumen, fmt.Sprintf("%s: de %+v a %+v", modelo, vieja, t))
		}
	}
	slices.Sort(resumen)
	return resumen
}
