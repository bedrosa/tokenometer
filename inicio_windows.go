package main

import (
	"os"

	"golang.org/x/sys/windows/registry"
)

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
