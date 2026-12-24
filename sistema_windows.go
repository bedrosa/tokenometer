package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"fyne.io/fyne/v2/driver"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procShowWindow       = user32.NewProc("ShowWindow")
	procGetWindowLong    = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLong    = user32.NewProc("SetWindowLongPtrW")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procMonitorFromPoint = user32.NewProc("MonitorFromPoint")
	procGetMonitorInfo   = user32.NewProc("GetMonitorInfoW")
	procGetWindowRect    = user32.NewProc("GetWindowRect")
	procSetWindowPos     = user32.NewProc("SetWindowPos")
	procSetForeground    = user32.NewProc("SetForegroundWindow")
	procGetDpiForWindow  = user32.NewProc("GetDpiForWindow")
)

type punto struct{ X, Y int32 }

type rectangulo struct{ Izquierda, Arriba, Derecha, Abajo int32 }

type infoMonitor struct {
	Tamano  uint32
	Monitor rectangulo
	Trabajo rectangulo // la pantalla sin la barra de tareas
	Flags   uint32
}

// Coloca la ventana junto al icono de la bandeja, sin botón en la barra de tareas
// y con esquinas redondeadas (Windows 11).
func colocar(contexto any) {
	v, ok := contexto.(driver.WindowsWindowContext)
	if !ok || v.HWND == 0 {
		return
	}
	hwnd := v.HWND

	// Ventana de herramientas: sin botón en la barra de tareas. Se oculta para que se aplique.
	indiceEstilo := int32(-20) // GWL_EXSTYLE
	procShowWindow.Call(hwnd, 0)
	estilo, _, _ := procGetWindowLong.Call(hwnd, uintptr(indiceEstilo))
	procSetWindowLong.Call(hwnd, uintptr(indiceEstilo), estilo|0x80&^0x40000) // + WS_EX_TOOLWINDOW, - WS_EX_APPWINDOW

	redondas := uint32(2) // DWMWCP_ROUND
	windows.DwmSetWindowAttribute(windows.HWND(hwnd), windows.DWMWA_WINDOW_CORNER_PREFERENCE, unsafe.Pointer(&redondas), 4)

	// El ratón está sobre el icono: la ventana va encima de la barra de tareas, centrada en él.
	var cursor punto
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	monitor, _, _ := procMonitorFromPoint.Call(uintptr(uint32(cursor.X))|uintptr(uint32(cursor.Y))<<32, 2) // MONITOR_DEFAULTTONEAREST
	info := infoMonitor{Tamano: uint32(unsafe.Sizeof(infoMonitor{}))}
	procGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
	var r rectangulo
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))

	// Al pasar a un monitor con otra escala, Fyne cambia el tamaño de la ventana en esa proporción:
	// se lleva primero allí, aún oculta, para calcular el sitio con el tamaño que va a tener.
	zona := info.Trabajo
	antes, _, _ := procGetDpiForWindow.Call(hwnd)
	procSetWindowPos.Call(hwnd, 0, uintptr(zona.Izquierda+12), uintptr(zona.Arriba+12), 0, 0, 0x0001|0x0004|0x0010) // SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE
	ahora, _, _ := procGetDpiForWindow.Call(hwnd)
	ancho := (r.Derecha - r.Izquierda) * int32(ahora) / int32(antes)
	alto := (r.Abajo - r.Arriba) * int32(ahora) / int32(antes)
	x := min(max(cursor.X-ancho/2, zona.Izquierda+12), zona.Derecha-ancho-12)
	y := zona.Abajo - alto - 12
	if cursor.Y < zona.Arriba {
		y = zona.Arriba + 12 // barra de tareas arriba
	}
	procSetWindowPos.Call(hwnd, ^uintptr(0), uintptr(x), uintptr(y), 0, 0, 0x0001|0x0040) // HWND_TOPMOST, SWP_NOSIZE|SWP_SHOWWINDOW
	procSetForeground.Call(hwnd)
}

// Carpetas de usuario dentro de WSL. Solo en las distribuciones que ya están en marcha:
// leer las demás las arrancaría.
func perfilesWSL() []string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Lxss`, registry.QUERY_VALUE)
	if err != nil {
		return nil // sin WSL
	}
	k.Close()
	plazo, cancelar := context.WithTimeout(context.Background(), 3*time.Second) // por si WSL no responde
	defer cancelar()
	orden := exec.CommandContext(plazo, "wsl.exe", "--list", "--running", "--quiet")
	orden.Env = append(os.Environ(), "WSL_UTF8=1")
	orden.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	salida, err := orden.Output()
	if err != nil {
		return nil // ninguna en marcha
	}
	var perfiles []string
	for _, distribucion := range strings.Split(strings.TrimSpace(string(salida)), "\n") {
		hallados, _ := filepath.Glob(prefijoWSL + strings.TrimSpace(distribucion) + `\home\*`)
		perfiles = append(perfiles, hallados...)
	}
	return perfiles
}

// Arranque con Windows: valor en HKCU\...\Run.
const claveInicio = `Software\Microsoft\Windows\CurrentVersion\Run`

// La entrada del registro conserva el primer nombre del programa (TokensMonitor),
// para no perder el inicio ya activado. Solo cuenta si apunta a este ejecutable.
func inicioActivado() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, claveInicio, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	valor, _, _ := k.GetStringValue("TokensMonitor")
	exe, _ := os.Executable()
	return strings.EqualFold(valor, `"`+exe+`"`)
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
