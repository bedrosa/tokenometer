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

// Siempre oscuro, sea cual sea el tema del sistema.
func (tema) Color(nombre fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch nombre {
	case theme.ColorNameBackground:
		return colorFondo
	case theme.ColorNameButton:
		return mezclar(colorPanel, colorLinea, 0.45)
	case theme.ColorNameDisabledButton, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground, theme.ColorNameInputBackground:
		return colorPanel
	case theme.ColorNameSeparator, theme.ColorNameInputBorder, theme.ColorNameScrollBar:
		return colorLinea
	case theme.ColorNameForeground:
		return colorTexto
	case theme.ColorNamePlaceHolder:
		return colorTenue
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return colorAcento
	case theme.ColorNameForegroundOnPrimary:
		return colorFondo
	case theme.ColorNameHover, theme.ColorNameFocus, theme.ColorNamePressed, theme.ColorNameSelection:
		return color.NRGBA{colorAcento.R, colorAcento.G, colorAcento.B, 50}
	}
	return theme.DefaultTheme().Color(nombre, theme.VariantDark)
}

func (tema) Font(estilo fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(estilo)
}

func (tema) Icon(nombre fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(nombre)
}

func (tema) Size(nombre fyne.ThemeSizeName) float32 {
	switch nombre {
	case theme.SizeNameButtonRadius, theme.SizeNameInputRadius, theme.SizeNameMenuRadius, theme.SizeNamePopupRadius,
		theme.SizeNameSelectionRadius, theme.SizeNameScrollBarRadius:
		return 0 // todo en ángulo recto
	case theme.SizeNameText:
		return 12 * escala
	case theme.SizeNameInnerPadding:
		return 6 * escala
	}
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
func cambiarEscala(nueva float32) {
	escala = nueva
	aplicacion.Preferences().SetFloat("escala", float64(nueva))
	construirMenu()
	ocultarDetalle() // se rehace al volver a abrirla
}

// Opción del submenú Tamaño, marcada si es la elegida.
func opcionTamano(nombre string, valor float32, accion func()) *fyne.MenuItem {
	opcion := fyne.NewMenuItem(tr(nombre), accion)
	opcion.Checked = escala == valor
	return opcion
}
