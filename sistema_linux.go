package main

/*
#cgo LDFLAGS: -lX11
#include <X11/Xlib.h>

// Coloca la ventana junto al ratón, que está sobre el icono del panel.
static void colocarVentana(unsigned long ventana) {
	Display *pantalla = XOpenDisplay(NULL);
	if (pantalla == NULL) {
		return;
	}
	Window raiz, hijo;
	int x, y, xVentana, yVentana;
	unsigned int botones;
	XQueryPointer(pantalla, DefaultRootWindow(pantalla), &raiz, &hijo, &x, &y, &xVentana, &yVentana, &botones);

	XWindowAttributes atributos;
	XGetWindowAttributes(pantalla, ventana, &atributos);
	int ancho = DisplayWidth(pantalla, DefaultScreen(pantalla));
	int alto = DisplayHeight(pantalla, DefaultScreen(pantalla));

	int nuevaX = x - atributos.width / 2;
	if (nuevaX > ancho - atributos.width - 8) nuevaX = ancho - atributos.width - 8;
	if (nuevaX < 8) nuevaX = 8;
	int nuevaY = y < alto / 2 ? y + 24 : y - atributos.height - 24; // panel arriba o abajo

	XMoveWindow(pantalla, ventana, nuevaX, nuevaY);
	XRaiseWindow(pantalla, ventana);
	XCloseDisplay(pantalla);
}
*/
import "C"

import (
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2/driver"
)

// En X11 coloca la ventana junto al icono. En Wayland el sistema decide dónde va.
func colocar(contexto any) {
	ventana, ok := contexto.(driver.X11WindowContext)
	if ok && ventana.WindowHandle != 0 {
		C.colocarVentana(C.ulong(ventana.WindowHandle))
	}
}

// Arranque con Linux: entrada de autostart del escritorio (XDG).
// Con el primer nombre del programa (tokens-monitor), para no perder el inicio ya activado.
var ficheroInicio = filepath.Join(carpetaUsuario, ".config", "autostart", "tokens-monitor.desktop")

// Solo cuenta si apunta a este ejecutable.
func inicioActivado() bool {
	entrada, _ := os.ReadFile(ficheroInicio)
	exe, _ := os.Executable()
	return strings.Contains(string(entrada), "Exec=\""+exe+"\"\n")
}

func cambiarInicio(activar bool) {
	if !activar {
		os.Remove(ficheroInicio)
		return
	}
	exe, _ := os.Executable()
	entrada := "[Desktop Entry]\nType=Application\nName=TokenSlop\nExec=\"" + exe + "\"\n"
	os.MkdirAll(filepath.Dir(ficheroInicio), 0755)
	os.WriteFile(ficheroInicio, []byte(entrada), 0644)
}

// WSL solo existe en Windows.
func perfilesWSL() []string { return nil }
