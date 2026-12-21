package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Abre el fichero con el programa predeterminado (el navegador para .html).
func abrir(ruta string) {
	exec.Command("xdg-open", ruta).Start()
}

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
