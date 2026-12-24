package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// Coloca la ventana bajo el icono de la barra de menús (donde está el ratón),
// con esquinas redondeadas y sin icono en el Dock.
static void colocarVentana(uintptr_t puntero) {
	NSWindow *ventana = (NSWindow *)puntero;
	[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];

	ventana.opaque = NO;
	ventana.backgroundColor = [NSColor clearColor];
	ventana.contentView.wantsLayer = YES;
	ventana.contentView.layer.cornerRadius = 12;
	ventana.contentView.layer.masksToBounds = YES;

	NSPoint raton = [NSEvent mouseLocation];
	NSScreen *pantalla = [NSScreen mainScreen];
	for (NSScreen *s in [NSScreen screens]) {
		if (NSMouseInRect(raton, s.frame, NO)) {
			pantalla = s;
		}
	}
	NSRect zona = pantalla.visibleFrame;
	NSSize tamano = ventana.frame.size;
	CGFloat x = MIN(MAX(raton.x - tamano.width / 2, NSMinX(zona) + 8), NSMaxX(zona) - tamano.width - 8);
	[ventana setFrameOrigin:NSMakePoint(x, NSMaxY(zona) - tamano.height - 8)];
	[NSApp activateIgnoringOtherApps:YES];
	[ventana makeKeyAndOrderFront:nil];
}
*/
import "C"

import (
	"html"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2/driver"
)

func colocar(contexto any) {
	ventana, ok := contexto.(driver.MacWindowContext)
	if ok && ventana.NSWindow != 0 {
		C.colocarVentana(C.uintptr_t(ventana.NSWindow))
	}
}

// Arranque con macOS: un LaunchAgent del usuario.
// Con el primer nombre del programa (tokens-monitor), para no perder el inicio ya activado.
var ficheroInicio = filepath.Join(carpetaUsuario, "Library", "LaunchAgents", "tokens-monitor.plist")

// Solo cuenta si apunta a este ejecutable.
func inicioActivado() bool {
	plist, _ := os.ReadFile(ficheroInicio)
	exe, _ := os.Executable()
	return strings.Contains(string(plist), "<string>"+html.EscapeString(exe)+"</string>")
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

// WSL solo existe en Windows.
func perfilesWSL() []string { return nil }
