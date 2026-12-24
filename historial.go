package main

// Uso por herramienta, día y modelo. Se guarda en un fichero propio (solo números)
// para que el historial no se pierda cuando Claude Code o Codex borran sus registros antiguos.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const formatoDia = "2006-01-02"

type uso struct {
	Entrada   int64 // sin caché
	Escritura int64 // escritura en caché
	Lectura   int64 // lectura de caché
	Salida    int64
	Dolares   float64 // coste estimado por API, ver precios.go
}

type clave struct {
	Herramienta string // "claude" o "codex"
	Dia         string // día local, "2006-01-02"
	Modelo      string
	Origen      string `json:",omitempty"` // la carpeta, si es de WSL: cada una se suma aparte
}

// Una línea del fichero de historial.
type registro struct {
	clave
	uso
}

var (
	leidos    = map[clave]uso{} // lo leído de los registros desde que arrancó el programa
	historial = map[clave]uso{} // lo guardado más lo leído
)

func (u uso) tokens() int64 {
	return u.Entrada + u.Escritura + u.Lectura + u.Salida
}

func (u uso) mas(otro uso) uso {
	return uso{u.Entrada + otro.Entrada, u.Escritura + otro.Escritura, u.Lectura + otro.Lectura,
		u.Salida + otro.Salida, u.Dolares + otro.Dolares}
}

func anotar(k clave, u uso) {
	if u.tokens() > 0 {
		leidos[k] = leidos[k].mas(u)
	}
}

func rutaHistorial() string {
	return filepath.Join(aplicacion.Storage().RootURI().Path(), "historial.json")
}

func cargarHistorial() {
	datos, err := os.ReadFile(rutaHistorial())
	var registros []registro
	if err != nil || json.Unmarshal(datos, &registros) != nil {
		return
	}
	for _, r := range registros {
		historial[r.clave] = r.uso
	}
}

// Para cada herramienta, día y modelo se queda con el mayor de lo guardado y lo leído:
// si un registro antiguo ya no existe, lo guardado tiene más.
func guardarHistorial() {
	for k, u := range leidos {
		if u.tokens() >= historial[k].tokens() {
			historial[k] = u
		}
	}
	var registros []registro
	for k, u := range historial {
		registros = append(registros, registro{k, u})
	}
	datos, _ := json.Marshal(registros)
	os.MkdirAll(filepath.Dir(rutaHistorial()), 0o755)
	os.WriteFile(rutaHistorial(), datos, 0o644)
}

// Primer día de los últimos n días, hoy incluido.
func haceDias(n int) string {
	return time.Now().AddDate(0, 0, 1-n).Format(formatoDia)
}

// Uso de una herramienta desde un día hasta hoy.
func usoDesde(herramienta, desde string) uso {
	var total uso
	for k, u := range historial {
		if k.Herramienta == herramienta && k.Dia >= desde {
			total = total.mas(u)
		}
	}
	return total
}

// Uso de una herramienta por modelo desde un día hasta hoy.
func modelosDesde(herramienta, desde string) map[string]uso {
	porModelo := map[string]uso{}
	for k, u := range historial {
		if k.Herramienta == herramienta && k.Dia >= desde {
			porModelo[k.Modelo] = porModelo[k.Modelo].mas(u)
		}
	}
	return porModelo
}

// Uso de un día por herramienta y modelo.
func usoDelDia(dia string) map[clave]uso {
	delDia := map[clave]uso{}
	for k, u := range historial {
		if k.Dia == dia {
			k.Origen = ""
			delDia[k] = delDia[k].mas(u)
		}
	}
	return delDia
}

// Primer día con datos, para no pasar de ahí en el calendario.
func primerDia() string {
	primero := time.Now().Format(formatoDia)
	for k := range historial {
		primero = min(primero, k.Dia)
	}
	return primero
}
