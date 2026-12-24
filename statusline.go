package main

// "tokenslop --statusline", opcional, para Claude Code en la terminal: recibe por la entrada los datos de su
// barra de estado, guarda el cupo exacto (solo porcentajes y horas) y lo escribe para que salga en la barra.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"
)

type ventanaBarra struct {
	Porcentaje float64 `json:"used_percentage"`
	Reinicio   int64   `json:"resets_at"` // segundos epoch
}

type datosBarra struct {
	Conversacion string `json:"transcript_path"` // solo se mira su fecha
	Limites      struct {
		CincoHoras *ventanaBarra `json:"five_hour"`
		Semanal    *ventanaBarra `json:"seven_day"`
	} `json:"rate_limits"`
}

func rutaCupoExacto() string {
	carpeta, _ := os.UserCacheDir()
	return filepath.Join(carpeta, "tokenslop-cupo.json")
}

func barraDeEstado() {
	var datos datosBarra
	json.NewDecoder(os.Stdin).Decode(&datos)
	cincoHoras, semanal := datos.Limites.CincoHoras, datos.Limites.Semanal
	if cincoHoras == nil || semanal == nil {
		return // no los trae antes de la primera respuesta
	}
	fmt.Printf("5h %.0f%% | 7d %.0f%%\n", math.Ceil(cincoHoras.Porcentaje), math.Ceil(semanal.Porcentaje))

	// Una sesión parada repite un cupo viejo: solo se guarda si la conversación se acaba de escribir.
	info, err := os.Stat(datos.Conversacion)
	if err != nil || time.Since(info.ModTime()) > time.Minute {
		return
	}
	var estado estadoClaude
	estado.Cache.Consultado = time.Now().UnixMilli()
	estado.Cache.Terminal = true
	estado.Cache.Uso.CincoHoras = cincoHoras.comoConsulta()
	estado.Cache.Uso.Semanal = semanal.comoConsulta()
	contenido, _ := json.Marshal(estado)
	// Se escribe aparte y se renombra, para que nunca se lea a medias.
	temporal := fmt.Sprint(rutaCupoExacto(), ".", os.Getpid())
	os.WriteFile(temporal, contenido, 0o600)
	if os.Rename(temporal, rutaCupoExacto()) != nil {
		os.Remove(temporal)
	}
}

// En el formato en que Claude Code guarda el suyo.
func (v ventanaBarra) comoConsulta() *ventanaClaude {
	return &ventanaClaude{Porcentaje: v.Porcentaje, Reinicio: time.Unix(v.Reinicio, 0).UTC().Format(time.RFC3339)}
}
