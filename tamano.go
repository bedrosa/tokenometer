package main

// Tamaño de la letra y de las ventanas, elegido en el menú. Se aplica con un tema que
// escala el estándar de Fyne, y multiplicando por escala los tamaños fijos del código.

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var escala float32 = 1

type tema struct{}

func (tema) Color(nombre fyne.ThemeColorName, variante fyne.ThemeVariant) color.Color {
	return theme.DefaultTheme().Color(nombre, variante)
}

func (tema) Font(estilo fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(estilo)
}

func (tema) Icon(nombre fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(nombre)
}

func (tema) Size(nombre fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(nombre) * escala
}

func escalaInicial() float32 {
	return float32(aplicacion.Preferences().FloatWithFallback("escala", 1))
}

func elegirPequeno() {
	cambiarEscala(0.85)
}

func elegirNormal() {
	cambiarEscala(1)
}

func elegirGrande() {
	cambiarEscala(1.2)
}

func elegirMuyGrande() {
	cambiarEscala(1.4)
}

// El tema lee escala cada vez y las ventanas se rehacen al abrirse, así que basta con cambiarla.
// (Volver a aplicar el tema con el programa en marcha lo cierra en Windows si la ventana
// pequeña no se ha abierto nunca.)
func cambiarEscala(nueva float32) {
	escala = nueva
	aplicacion.Preferences().SetFloat("escala", float64(nueva))
	construirMenu()
}

// Opción del submenú Tamaño, marcada si es la elegida.
func opcionTamano(nombre string, valor float32, accion func()) *fyne.MenuItem {
	opcion := fyne.NewMenuItem(tr(nombre), accion)
	opcion.Checked = escala == valor
	return opcion
}
