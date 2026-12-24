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

// Colores propios, casi negros con un punto de azul. Los que no están aquí son los oscuros de Fyne.
var paleta = map[fyne.ThemeColorName]color.NRGBA{
	theme.ColorNameBackground:          {6, 10, 18, 255},
	theme.ColorNameForeground:          {232, 242, 255, 255},
	theme.ColorNamePlaceHolder:         {160, 181, 210, 255},
	theme.ColorNameDisabled:            {74, 92, 120, 255},
	theme.ColorNamePrimary:             {48, 196, 255, 255},
	theme.ColorNameForegroundOnPrimary: {4, 18, 30, 255},
	theme.ColorNameButton:              {16, 26, 42, 255},
	theme.ColorNameDisabledButton:      {12, 19, 31, 255},
	theme.ColorNameHover:               {120, 180, 255, 28},
	theme.ColorNamePressed:             {120, 180, 255, 56},
	theme.ColorNameFocus:               {48, 196, 255, 60},
	theme.ColorNameSeparator:           {28, 42, 64, 255},
	theme.ColorNameOverlayBackground:   {12, 20, 34, 255},
	theme.ColorNameMenuBackground:      {12, 20, 34, 255},
	theme.ColorNameScrollBar:           {120, 165, 220, 110},
}

// Siempre oscuro, sea cual sea el tema del sistema.
func (tema) Color(nombre fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	if propio, ok := paleta[nombre]; ok {
		return propio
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
