package main

import (
	"os"
	"path/filepath"
)

// Arranque con Linux: entrada de autostart del escritorio (XDG).
var ficheroInicio = filepath.Join(carpetaUsuario, ".config", "autostart", "tokens-monitor.desktop")

func inicioActivado() bool {
	_, err := os.Stat(ficheroInicio)
	return err == nil
}

func cambiarInicio(activar bool) {
	if !activar {
		os.Remove(ficheroInicio)
		return
	}
	exe, _ := os.Executable()
	entrada := "[Desktop Entry]\nType=Application\nName=tokens-monitor\nExec=\"" + exe + "\"\n"
	os.MkdirAll(filepath.Dir(ficheroInicio), 0755)
	os.WriteFile(ficheroInicio, []byte(entrada), 0644)
}
