package main

// Lectura de los registros locales de Claude Code y Codex.

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type cupo struct {
	porcentaje  float64
	reinicio    time.Time // cero si no hay dato
	estimado    bool      // calculado con lo gastado desde la última consulta (cupo.go)
	sinCalcular bool      // se ha usado desde el reinicio, pero aún no se sabe cuánto cuesta un punto
}

// Lo ya leído de cada fichero, para leer solo lo nuevo en cada pasada.
type fichero struct {
	posicion int64
	modelo   string // Codex: modelo de las peticiones que siguen
	origen   string // para el historial, ver clave
}

const prefijoWSL = `\\wsl.localhost\`

var (
	carpetaUsuario, _ = os.UserHomeDir()
	carpetas          = map[string][]string{} // las de cada herramienta, ver buscarCarpetas

	ficheros = map[string]*fichero{}

	// Lo ya contado, para descartar repeticiones.
	idsClaude    = map[string]bool{}
	eventosCodex = map[infoCodex]bool{}

	claude5h, claudeSemanal, codex5h, codexSemanal cupo
	fechaCupoClaude                                time.Time // cuándo lo consultó Claude Code
	fechaCupoCodex                                 string    // marca de tiempo del evento que lo trae
	cupoDeTerminal                                 bool      // el de Claude viene de statusline.go
)

// Solo se declaran los campos que se usan: el resto de la línea, incluido
// el texto de la conversación, no se guarda.
type lineaClaude struct {
	Timestamp string `json:"timestamp"`
	RequestID string `json:"requestId"`
	Message   struct {
		ID     string `json:"id"`
		Modelo string `json:"model"`
		Usage  *struct {
			Entrada      int64 `json:"input_tokens"`
			CacheEscrita int64 `json:"cache_creation_input_tokens"` // 5 minutos + 1 hora
			CacheLeida   int64 `json:"cache_read_input_tokens"`
			Salida       int64 `json:"output_tokens"`
			Escrituras   struct {
				UnaHora int64 `json:"ephemeral_1h_input_tokens"`
			} `json:"cache_creation"`
		} `json:"usage"`
	} `json:"message"`
}

type lineaCodex struct {
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Payload   struct {
		Type    string     `json:"type"`
		Modelo  string     `json:"model"` // en las líneas turn_context
		Info    *infoCodex `json:"info"`
		Limites *struct {
			ID       string        `json:"limit_id"`
			Primario *ventanaCodex `json:"primary"`
			Semanal  *ventanaCodex `json:"secondary"`
		} `json:"rate_limits"`
	} `json:"payload"`
}

type infoCodex struct {
	Total struct {
		Tokens int64 `json:"total_tokens"`
	} `json:"total_token_usage"`
	Ultimo struct {
		Entrada      int64 `json:"input_tokens"` // incluye la caché
		CacheLeida   int64 `json:"cached_input_tokens"`
		CacheEscrita int64 `json:"cache_write_input_tokens"`
		Salida       int64 `json:"output_tokens"` // incluye el razonamiento
	} `json:"last_token_usage"`
}

type ventanaCodex struct {
	Porcentaje float64 `json:"used_percent"`
	Reinicio   int64   `json:"resets_at"` // segundos epoch
	Minutos    int     `json:"window_minutes"`
}

// De ~/.claude.json solo se usa el cupo que Claude Code guarda ahí cuando lo consulta.
type estadoClaude struct {
	Cache struct {
		Consultado int64 `json:"fetchedAtMs"`
		Terminal   bool  `json:"terminal,omitempty"` // solo en el fichero de statusline.go
		Uso        struct {
			CincoHoras *ventanaClaude `json:"five_hour"`
			Semanal    *ventanaClaude `json:"seven_day"`
		} `json:"utilization"`
	} `json:"cachedUsageUtilization"`
}

type ventanaClaude struct {
	Porcentaje float64 `json:"utilization"`
	Preciso    float64 `json:"utilization_precise"` // con un decimal; falta en versiones antiguas
	Reinicio   string  `json:"resets_at"`           // fecha ISO; vacía si no hay ventana empezada
}

func leerTodo() {
	empezado := time.Now()
	perfiles := perfilesWSL()
	carpetas["claude"] = buscarCarpetas(".claude", "CLAUDE_CONFIG_DIR", perfiles)
	carpetas["codex"] = buscarCarpetas(".codex", "CODEX_HOME", perfiles)
	for _, c := range carpetas["claude"] {
		leerCarpeta(filepath.Join(c, "projects"), limiteLectura(c), lineaDeClaude)
	}
	for _, c := range carpetas["codex"] {
		leerCarpeta(filepath.Join(c, "archived_sessions"), limiteLectura(c), lineaDeCodex)
		leerCarpeta(filepath.Join(c, "sessions"), limiteLectura(c), lineaDeCodex)
	}
	ordenarGastosClaude()
	leerCupoClaude()
	guardarHistorial()
	for _, c := range slices.Concat(carpetas["claude"], carpetas["codex"]) {
		aplicacion.Preferences().SetString("leido "+c, fmt.Sprint(huellaPrecio, " ", empezado.Unix()))
	}
}

// Carpetas de una herramienta que existen: la del usuario, o la que diga su variable de entorno, y las de WSL.
func buscarCarpetas(nombre, variable string, perfiles []string) []string {
	var existen []string
	propia := cmp.Or(os.Getenv(variable), filepath.Join(carpetaUsuario, nombre))
	if _, err := os.Stat(propia); err == nil {
		existen = append(existen, propia)
	}
	for _, perfil := range perfiles {
		// Un enlace a la carpeta de Windows no cuenta: es la misma.
		info, err := os.Lstat(filepath.Join(perfil, nombre))
		if err == nil && info.IsDir() {
			existen = append(existen, filepath.Join(perfil, nombre))
		}
	}
	return existen
}

// De una carpeta se leen todos los registros la primera vez y cuando cambian los precios (para recalcular
// el coste de los días antiguos); si no, los ficheros cambiados desde 8 días antes de su última lectura,
// para no perder el último cupo semanal de Codex.
func limiteLectura(carpeta string) time.Time {
	var huella string
	var leida int64
	fmt.Sscan(aplicacion.Preferences().String("leido "+carpeta), &huella, &leida)
	if len(historial) == 0 || huella != huellaPrecio {
		return time.Time{}
	}
	return time.Unix(leida, 0).AddDate(0, 0, -8)
}

// El cupo de la consulta más reciente. El fichero está junto a la carpeta .claude (~/.claude.json)
// o, si se ha cambiado de sitio con CLAUDE_CONFIG_DIR, dentro de ella. También vale el de statusline.go.
func leerCupoClaude() {
	rutas := []string{rutaCupoExacto()}
	for _, c := range carpetas["claude"] {
		rutas = append(rutas, c+".json", filepath.Join(c, ".claude.json"))
	}
	var reciente estadoClaude
	for _, ruta := range rutas {
		var estado estadoClaude
		datos, err := os.ReadFile(ruta)
		if err == nil && json.Unmarshal(datos, &estado) == nil && estado.Cache.Consultado > reciente.Cache.Consultado {
			reciente = estado
		}
	}
	if reciente.Cache.Consultado > 0 {
		fechaCupoClaude = time.UnixMilli(reciente.Cache.Consultado)
		cupoDeTerminal = reciente.Cache.Terminal
		claude5h = cupoClaude("claude5h", reciente.Cache.Uso.CincoHoras, 5*time.Hour)
		claudeSemanal = cupoClaude("claudeSemanal", reciente.Cache.Uso.Semanal, 7*24*time.Hour)
	}
}

func leerCarpeta(carpeta string, limite time.Time, procesar func([]byte, *fichero)) {
	for _, ruta := range buscarJsonl(carpeta) {
		info, err := os.Stat(ruta)
		if err == nil && info.ModTime().After(limite) {
			leerFichero(ruta, procesar)
		}
	}
}

// Devuelve los .jsonl de la carpeta y de sus subcarpetas.
func buscarJsonl(carpeta string) []string {
	var rutas []string
	entradas, _ := os.ReadDir(carpeta)
	for _, e := range entradas {
		ruta := filepath.Join(carpeta, e.Name())
		if e.IsDir() {
			rutas = append(rutas, buscarJsonl(ruta)...)
		} else if strings.HasSuffix(ruta, ".jsonl") {
			rutas = append(rutas, ruta)
		}
	}
	return rutas
}

// Lee lo escrito desde la última vez, hasta la última línea completa.
func leerFichero(ruta string, procesar func([]byte, *fichero)) {
	estado := ficheros[ruta]
	if estado == nil {
		estado = &fichero{}
		if strings.HasPrefix(ruta, prefijoWSL) {
			estado.origen, _, _ = strings.Cut(ruta, `\.`) // hasta la carpeta .claude o .codex
		}
		ficheros[ruta] = estado
	}

	f, err := os.Open(ruta)
	if err != nil {
		return
	}
	defer f.Close()
	f.Seek(estado.posicion, io.SeekStart)
	datos, _ := io.ReadAll(f)

	fin := bytes.LastIndexByte(datos, '\n')
	if fin < 0 {
		return
	}
	estado.posicion += int64(fin + 1)
	for _, linea := range bytes.Split(datos[:fin], []byte("\n")) {
		procesar(linea, estado)
	}
}

func lineaDeClaude(linea []byte, estado *fichero) {
	if !bytes.Contains(linea, []byte(`"usage"`)) {
		return
	}
	var l lineaClaude
	if json.Unmarshal(linea, &l) != nil || l.Message.Usage == nil {
		return
	}
	// Una misma respuesta aparece en varias líneas con el mismo uso.
	id := l.Message.ID + "|" + l.RequestID
	if idsClaude[id] {
		return
	}
	idsClaude[id] = true
	u := l.Message.Usage
	unaHora := u.Escrituras.UnaHora
	dolares := costeDolares(l.Message.Modelo, u.Entrada, u.CacheEscrita-unaHora, unaHora, u.CacheLeida, u.Salida)
	if u.Entrada+u.CacheEscrita+u.CacheLeida+u.Salida > 0 { // los avisos de error van a cero
		anotarGastoClaude(l.Timestamp, l.Message.Modelo, dolares)
	}
	anotar(clave{"claude", dia(l.Timestamp), l.Message.Modelo, estado.origen}, uso{u.Entrada, u.CacheEscrita, u.CacheLeida, u.Salida, dolares})
}

func lineaDeCodex(linea []byte, estado *fichero) {
	if !bytes.Contains(linea, []byte(`"token_count"`)) && !bytes.Contains(linea, []byte(`"turn_context"`)) {
		return
	}
	var l lineaCodex
	if json.Unmarshal(linea, &l) != nil {
		return
	}
	if l.Type == "turn_context" {
		estado.modelo = l.Payload.Modelo
		return
	}
	if l.Payload.Type != "token_count" {
		return
	}

	// El cupo se toma del evento más reciente de todos los ficheros.
	limites := l.Payload.Limites
	if limites != nil && limites.ID == "codex" && l.Timestamp > fechaCupoCodex {
		fechaCupoCodex = l.Timestamp
		codex5h = cupoCodex(limites.Primario)
		codexSemanal = cupoCodex(limites.Semanal)
		// A veces Codex solo manda la ventana semanal, y en el sitio de la de 5 horas.
		if limites.Primario != nil && limites.Primario.Minutos == 7*24*60 {
			codex5h, codexSemanal = codexSemanal, codex5h
		}
	}

	// El mismo acumulado con el mismo uso es un evento repetido, en la misma sesión
	// o en otra que empezó copiando la conversación.
	info := l.Payload.Info
	if info == nil || eventosCodex[*info] {
		return
	}
	eventosCodex[*info] = true
	u := info.Ultimo
	sinCache := u.Entrada - u.CacheLeida - u.CacheEscrita
	dolares := costeDolares(estado.modelo, sinCache, u.CacheEscrita, 0, u.CacheLeida, u.Salida)
	anotar(clave{"codex", dia(l.Timestamp), estado.modelo, estado.origen}, uso{sinCache, u.CacheEscrita, u.CacheLeida, u.Salida, dolares})
}

func cupoCodex(v *ventanaCodex) cupo {
	if v == nil {
		return cupo{}
	}
	return cupo{porcentaje: v.Porcentaje, reinicio: time.Unix(v.Reinicio, 0)}
}

// Día local de una marca de tiempo ISO, como "2006-01-02".
func dia(marca string) string {
	t, _ := time.Parse(time.RFC3339, marca)
	return t.Local().Format(formatoDia)
}

// Una herramienta está instalada si existe alguna de sus carpetas.
func instalado(herramienta string) bool {
	return len(carpetas[herramienta]) > 0
}
