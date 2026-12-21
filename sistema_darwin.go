package main

import (
	"html"
	"os"
	"os/exec"
	"path/filepath"
)

// Abre el fichero con el programa predeterminado (el navegador para .html).
func abrir(ruta string) {
	exec.Command("open", ruta).Start()
}

// Arranque con macOS: un LaunchAgent del usuario.
var ficheroInicio = filepath.Join(carpetaUsuario, "Library", "LaunchAgents", "tokens-monitor.plist")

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
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>tokens-monitor</string>
	<key>ProgramArguments</key><array><string>` + html.EscapeString(exe) + `</string></array>
	<key>RunAtLoad</key><true/>
</dict>
</plist>
`
	os.MkdirAll(filepath.Dir(ficheroInicio), 0755)
	os.WriteFile(ficheroInicio, []byte(plist), 0644)
}
