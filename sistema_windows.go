package main

import (
	"os"
	"os/exec"

	"golang.org/x/sys/windows/registry"
)

// Abre el fichero con el programa predeterminado (el navegador para .html).
func abrir(ruta string) {
	exec.Command("rundll32", "url.dll,FileProtocolHandler", ruta).Start()
}

// Arranque con Windows: valor en HKCU\...\Run.
const claveInicio = `Software\Microsoft\Windows\CurrentVersion\Run`

func inicioActivado() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, claveInicio, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue("TokensMonitor")
	return err == nil
}

func cambiarInicio(activar bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, claveInicio, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if !activar {
		k.DeleteValue("TokensMonitor")
		return
	}
	exe, _ := os.Executable()
	k.SetStringValue("TokensMonitor", `"`+exe+`"`)
}
