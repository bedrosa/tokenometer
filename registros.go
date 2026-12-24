package main

// Lectura de los registros locales de Claude Code y Codex.

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type cupo struct {
	porcentaje float64
	reinicio   time.Time // cero si no hay dato
	caducado   bool      // ya se reinició y se ha vuelto a usar: no se sabe el porcentaje
}

// Lo ya leído de cada fichero, para leer solo lo nuevo en cada pasada.
type fichero struct {
	posicion int64
	modelo   string // Codex: modelo de las peticiones que siguen
}

var (
	carpetaUsuario, _ = os.UserHomeDir()

	ficheros = map[string]*fichero{}

	// Lo ya contado, para descartar repeticiones.
	idsClaude    = map[string]bool{}
	eventosCodex = map[infoCodex]bool{}

	claude5h, claudeSemanal, codex5h, codexSemanal cupo
	fechaCupoClaude                                time.Time // cuándo lo consultó Claude Code
	fechaCupoCodex                                 string    // marca de tiempo del evento que lo trae
	ultimoUsoClaude                                string    // marca de tiempo de la última respuesta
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
		Uso        struct {
			CincoHoras *ventanaClaude `json:"five_hour"`
			Semanal    *ventanaClaude `json:"seven_day"`
		} `json:"utilization"`
	} `json:"cachedUsageUtilization"`
}

type ventanaClaude struct {
	Porcentaje float64 `json:"utilization"`
	Reinicio   string  `json:"resets_at"` // fecha ISO; vacía si no hay ventana empezada
}

// Se leen todos los registros si aún no hay historial guardado o si han cambiado los precios
// (para recalcular el coste de los días antiguos); si no, los ficheros cambiados desde 8 días antes
// de la última lectura (la fecha del historial), para no perder el último cupo semanal de Codex.
func leerTodo() {
	var limite time.Time
	preferencias := aplicacion.Preferences()
	guardado, err := os.Stat(rutaHistorial())
	if err == nil && len(historial) > 0 && preferencias.String("precios") == huellaPrecio {
		limite = guardado.ModTime().AddDate(0, 0, -8)
	}
	leerCarpeta(filepath.Join(carpetaUsuario, ".claude", "projects"), limite, lineaDeClaude)
	leerCarpeta(filepath.Join(carpetaUsuario, ".codex", "sessions"), limite, lineaDeCodex)

	datos, err := os.ReadFile(filepath.Join(carpetaUsuario, ".claude.json"))
	var estado estadoClaude
	if err == nil && json.Unmarshal(datos, &estado) == nil {
		fechaCupoClaude = time.UnixMilli(estado.Cache.Consultado)
		claude5h = cupoClaude(estado.Cache.Uso.CincoHoras, 5*time.Hour)
		claudeSemanal = cupoClaude(estado.Cache.Uso.Semanal, 7*24*time.Hour)
	}
	guardarHistorial()
	preferencias.SetString("precios", huellaPrecio)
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

func lineaDeClaude(linea []byte, _ *fichero) {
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
	ultimoUsoClaude = max(ultimoUsoClaude, l.Timestamp)
	u := l.Message.Usage
	unaHora := u.Escrituras.UnaHora
	dolares := costeDolares(l.Message.Modelo, u.Entrada, u.CacheEscrita-unaHora, unaHora, u.CacheLeida, u.Salida)
	anotar(clave{"claude", dia(l.Timestamp), l.Message.Modelo}, uso{u.Entrada, u.CacheEscrita, u.CacheLeida, u.Salida, dolares})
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
	anotar(clave{"codex", dia(l.Timestamp), estado.modelo}, uso{sinCache, u.CacheEscrita, u.CacheLeida, u.Salida, dolares})
}

func cupoCodex(v *ventanaCodex) cupo {
	if v == nil {
		return cupo{}
	}
	return cupo{porcentaje: v.Porcentaje, reinicio: time.Unix(v.Reinicio, 0)}
}

// Claude Code solo guarda el cupo cuando lo consulta (en VS Code, al escribir /usage), no con cada uso.
// Si la ventana guardada ya se reinició y después se ha usado Claude, el porcentaje no se sabe.
// Si el último uso es más antiguo que la propia ventana, esa también ha terminado: vuelve a ser 0.
func cupoClaude(v *ventanaClaude, duracion time.Duration) cupo {
	if v == nil {
		return cupo{}
	}
	reinicio, err := time.Parse(time.RFC3339, v.Reinicio)
	if err != nil {
		reinicio = fechaCupoClaude
	}
	ultimoUso, _ := time.Parse(time.RFC3339, ultimoUsoClaude)
	caducado := ultimoUso.After(reinicio) && time.Since(ultimoUso) < duracion
	return cupo{v.Porcentaje, reinicio, caducado}
}

// Día local de una marca de tiempo ISO, como "2006-01-02".
func dia(marca string) string {
	t, _ := time.Parse(time.RFC3339, marca)
	return t.Local().Format(formatoDia)
}

// Una herramienta está instalada si existe su carpeta en el perfil del usuario (.claude o .codex).
func instalado(carpeta string) bool {
	_, err := os.Stat(filepath.Join(carpetaUsuario, carpeta))
	return err == nil
}
