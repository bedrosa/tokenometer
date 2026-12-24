package main

import (
	"strings"

	"fyne.io/fyne/v2/lang"
)

// Los textos se escriben en español en el código; tr() los cambia por su versión en
// inglés cuando ese es el idioma elegido.
var ingles = map[string]string{
	// Menú
	"Iniciar con el sistema":  "Start with the system",
	"Idioma":                  "Language",
	"Tamaño":                  "Size",
	"Pequeño":                 "Small",
	"Normal":                  "Normal",
	"Grande":                  "Large",
	"Muy grande":              "Extra large",
	"Versión":                 "Version",
	"Buscar actualización":    "Check for updates",
	"Salir":                   "Quit",
	"Avisar al 90 % del cupo": "Alert at 90% of quota",
	// Ventana
	"No se ha encontrado Claude Code ni Codex en este equipo.": "Neither Claude Code nor Codex was found on this computer.",
	"14 días":               "14 days",
	"estimado desde":        "estimated since",
	"Hoy":                   "Today",
	"Esta semana":           "This week",
	"5 horas":               "5 hours",
	"usado":                 "used",
	"Semanal":               "Weekly",
	"sin dato":              "no data",
	"sin dato: abre /usage": "no data: open /usage",
	"actualizado":           "updated",
	"reinicio":              "resets",
	"agota":                 "out",
	"Ver detalle":           "Details",
	// Detalle
	"Modelos":                  "Models",
	"Calendario":               "Calendar",
	"7 días":                   "7 days",
	"30 días":                  "30 days",
	"6 meses":                  "6 months",
	"1 año":                    "1 year",
	"últimos %d días":          "last %d days",
	"máximo":                   "maximum",
	"Entrada":                  "Input",
	"Escritura caché":          "Cache write",
	"Lectura caché":            "Cache read",
	"Salida":                   "Output",
	"Coste":                    "Cost",
	"Coste por día":            "Cost per day",
	"Total":                    "Total",
	"sin modelo":               "no model",
	"Sin uso en este periodo.": "No usage in this period.",
	"Sin uso este día.":        "No usage this day.",
	"enero":                    "January",
	"febrero":                  "February",
	"marzo":                    "March",
	"abril":                    "April",
	"mayo":                     "May",
	"junio":                    "June",
	"julio":                    "July",
	"agosto":                   "August",
	"septiembre":               "September",
	"octubre":                  "October",
	"noviembre":                "November",
	"diciembre":                "December",
	"dom":                      "Sun",
	"lun":                      "Mon",
	"mar":                      "Tue",
	"mié":                      "Wed",
	"jue":                      "Thu",
	"vie":                      "Fri",
	"sáb":                      "Sat",
	// Actualización
	"No se pudo actualizar:":                                "Could not update:",
	"Ya tienes la última versión (%s).":                     "You already have the latest version (%s).",
	"Buscando una versión nueva...":                         "Looking for a new version...",
	"Descargando":                                           "Downloading",
	"Instalando":                                            "Installing",
	"Reiniciando...":                                        "Restarting...",
	"Actualizado a":                                         "Updated to",
	"esta copia no viene de una release":                    "this copy does not come from a release",
	"la descarga no coincide con su suma SHA-256":           "the download does not match its SHA-256 checksum",
	"la versión nueva no trae ejecutable para este sistema": "the new version has no executable for this system",
	"GitHub respondió":                                      "GitHub answered",
}

var idioma = "es"

func tr(texto string) string {
	if traduccion, ok := ingles[texto]; ok && idioma == "en" {
		return traduccion
	}
	return texto
}

// El idioma elegido en el menú; si nunca se ha elegido, el del sistema.
func idiomaInicial() string {
	guardado := aplicacion.Preferences().String("idioma")
	if guardado != "" {
		return guardado
	}
	if strings.HasPrefix(string(lang.SystemLocale()), "es") {
		return "es"
	}
	return "en"
}

func elegirEspanol() {
	cambiarIdioma("es")
}

func elegirIngles() {
	cambiarIdioma("en")
}

func cambiarIdioma(nuevo string) {
	idioma = nuevo
	aplicacion.Preferences().SetString("idioma", nuevo)
	construirMenu()
	ocultarDetalle() // se rehace al volver a abrirla
}
