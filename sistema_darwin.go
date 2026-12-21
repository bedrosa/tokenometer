package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// Recorta las esquinas de la ventana con un radio de 12 puntos.
static void redondearVentana(uintptr_t puntero) {
	NSWindow *ventana = (NSWindow *)puntero;
	ventana.opaque = NO;
	ventana.backgroundColor = [NSColor clearColor];
	ventana.contentView.wantsLayer = YES;
	ventana.contentView.layer.cornerRadius = 12;
	ventana.contentView.layer.masksToBounds = YES;
}
*/
import "C"

import (
	"html"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2/driver"
)

// Esquinas redondeadas en macOS.
func redondear(contexto any) {
	ventana, ok := contexto.(driver.MacWindowContext)
	if ok {
		C.redondearVentana(C.uintptr_t(ventana.NSWindow))
	}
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
