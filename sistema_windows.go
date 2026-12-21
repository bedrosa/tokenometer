package main

import (
	"os"
	"unsafe"

	"fyne.io/fyne/v2/driver"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Esquinas redondeadas de Windows 11 (en Windows 10 no tiene efecto).
func redondear(contexto any) {
	ventana, ok := contexto.(driver.WindowsWindowContext)
	if !ok {
		return
	}
	redondas := uint32(2) // DWMWCP_ROUND
	windows.DwmSetWindowAttribute(windows.HWND(ventana.HWND), windows.DWMWA_WINDOW_CORNER_PREFERENCE, unsafe.Pointer(&redondas), 4)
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
