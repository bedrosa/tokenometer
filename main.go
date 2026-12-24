// Monitor del cupo y los tokens de Claude Code y Codex en la bandeja del sistema.
// Solo lee ficheros locales y no usa credenciales. Se conecta a la red para dos cosas:
// el cambio dólar-euro del BCE, una vez al día (cambio.go), y "Buscar actualización" (actualizacion.go).
package main

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"fyne.io/systray"
)

var diasSemana = [7]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"}

var (
	aplicacion fyne.App
	bandeja    desktop.App
	ventana    fyne.Window
	visible    bool
	ocultadaEn time.Time
)

func main() {
	borrarVersionVieja()
	os.Setenv("FYNE_SCALE", "0.77")              // ventana algo más pequeña que el tamaño estándar de Fyne
	aplicacion = app.NewWithID("tokens-monitor") // primer nombre del programa: ahí están las preferencias y el historial
	aplicacion.SetIcon(icono())                  // también lo usa la bandeja
	bandeja = aplicacion.(desktop.App)
	idioma = idiomaInicial()
	escala = escalaInicial()
	aplicacion.Settings().SetTheme(tema{})
	construirMenu()

	// Clic izquierdo: abre y cierra la ventana con el resumen. Se cierra también al hacer clic fuera.
	aplicacion.Lifecycle().SetOnExitedForeground(ocultarVentana)
	systray.SetOnTapped(alPulsarIcono)

	aplicacion.Lifecycle().SetOnStarted(alArrancar)
	aplicacion.Run()
	systray.Quit() // en Windows, sin esto el icono se queda en la bandeja después de salir
}

func alPulsarIcono() {
	fyne.Do(alternarVentana)
}

func alternarVentana() {
	if visible {
		ocultarVentana()
		return
	}
	// Pulsar el icono con la ventana abierta le quita el foco y la cierra justo antes: no reabrirla.
	if time.Since(ocultadaEn) < 400*time.Millisecond {
		return
	}
	// Se crea en el primer clic, no al arrancar: en Windows, Fyne cierra el programa si cambia
	// el tema o su carpeta de datos (también al crearla) con una ventana que nunca se ha mostrado.
	if ventana == nil {
		ventana = aplicacion.Driver().(desktop.Driver).CreateSplashWindow()
		ventana.SetCloseIntercept(ocultarVentana) // cerrarla solo la oculta
	}
	actualizar()
	moverEsferas(0) // Fyne la dibuja al mostrarla: sin esto se vería un instante el final de la animación
	ventana.Show()
	ventana.(driver.NativeWindow).RunNative(colocar) // necesita la ventana ya mostrada
	ventana.RequestFocus()
	visible = true
	animar()
}

func ocultarVentana() {
	if visible {
		ventana.Hide()
		visible = false
		ocultadaEn = time.Now()
	}
}

// La primera lectura es la más larga: se hace al arrancar para que el primer clic sea rápido.
// Después solo se lee al abrir la ventana, y solo lo nuevo.
func alArrancar() {
	systray.SetTooltip("TokenSlop")
	cargarHistorial()
	leerTodo()
	revisarCambio()
}

func actualizar() {
	borrarVersionVieja() // al arrancar tras actualizarse, la anterior aún se estaba cerrando
	leerTodo()
	revisarCambio()
	pintar()
}

func pintar() {
	cupos := [4]cupo{claude5h, claudeSemanal, codex5h, codexSemanal}
	ventana.SetContent(vista(cupos))
	// Fyne agranda la ventana si el contenido crece, pero no la encoge: se ajusta al contenido.
	ventana.Resize(ventana.Content().MinSize())
}

// Clic derecho: menú. Se rehace entero al cambiar una opción o el idioma.
func construirMenu() {
	inicio := fyne.NewMenuItem(tr("Iniciar con el sistema"), alternarInicio)
	inicio.Checked = inicioActivado()
	espanol := fyne.NewMenuItem("Español", elegirEspanol)
	espanol.Checked = idioma == "es"
	english := fyne.NewMenuItem("English", elegirIngles)
	english.Checked = idioma == "en"
	idiomas := fyne.NewMenuItem(tr("Idioma"), nil)
	idiomas.ChildMenu = fyne.NewMenu("", espanol, english)
	tamano := fyne.NewMenuItem(tr("Tamaño"), nil)
	tamano.ChildMenu = fyne.NewMenu("",
		opcionTamano("Pequeño", 0.85, elegirPequeno),
		opcionTamano("Normal", 1, elegirNormal),
		opcionTamano("Grande", 1.2, elegirGrande),
		opcionTamano("Muy grande", 1.4, elegirMuyGrande))
	numeroVersion := fyne.NewMenuItem(tr("Versión")+" "+version, nil)
	numeroVersion.Disabled = true
	salir := fyne.NewMenuItem(tr("Salir"), aplicacion.Quit)
	salir.IsQuit = true

	bandeja.SetSystemTrayMenu(fyne.NewMenu("TokenSlop",
		inicio,
		idiomas,
		tamano,
		fyne.NewMenuItemSeparator(),
		numeroVersion,
		fyne.NewMenuItem(tr("Buscar actualización"), alPulsarActualizacion),
		fyne.NewMenuItemSeparator(),
		salir))
}

func alternarInicio() {
	cambiarInicio(!inicioActivado())
	construirMenu()
}

// ---- Ventana ----

// Solo muestra las herramientas instaladas en este equipo (las que tienen su carpeta en el perfil).
func vista(cupos [4]cupo) fyne.CanvasObject {
	hayClaude := instalado(".claude")
	hayCodex := instalado(".codex")
	margen := layout.NewCustomPaddedLayout(4*escala, 8*escala, 4*escala, 12*escala)
	esferas = nil

	if !hayClaude && !hayCodex {
		aviso := texto(tr("No se ha encontrado Claude Code ni Codex en este equipo."), theme.Color(theme.ColorNamePlaceHolder), 13, false)
		return conFondo(container.New(layout.NewCustomPaddedLayout(18*escala, 16*escala, 22*escala, 22*escala), aviso))
	}

	contenido := container.New(layout.NewCustomPaddedVBoxLayout(0))
	if hayClaude {
		contenido.Add(instrumento("Claude", "claude", fechaCupoClaude, cupos[0], cupos[1]))
	}
	if hayCodex {
		fecha, _ := time.Parse(time.RFC3339, fechaCupoCodex)
		contenido.Add(instrumento("Codex", "codex", fecha, cupos[2], cupos[3]))
	}
	verDetalle := widget.NewButtonWithIcon(tr("Ver detalle"), theme.NavigateNextIcon(), abrirDetalle)
	verDetalle.IconPlacement = widget.ButtonIconTrailingText
	verDetalle.Importance = widget.LowImportance
	contenido.Add(aLaDerecha(verDetalle))

	// Botón de actualizar arriba a la derecha, encima del primer instrumento.
	recargar := widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), recargarVentana)
	recargar.Importance = widget.LowImportance
	return conFondo(container.New(margen, container.NewStack(contenido, container.NewVBox(aLaDerecha(recargar)))))
}

// Un botón pegado a la derecha: su margen interior queda fuera, para que el dibujo acabe donde los textos.
func aLaDerecha(boton *widget.Button) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(0, 0, 0, -10*escala), container.NewHBox(layout.NewSpacer(), boton))
}

func recargarVentana() {
	actualizar()
	animar()
}

// Texto alineado a la derecha, para las columnas de números.
func numero(contenido string, c color.Color) *canvas.Text {
	t := texto(contenido, c, 13, false)
	t.Alignment = fyne.TextAlignTrailing
	return t
}

// Tokens gastados en este equipo, hoy y en la semana del cupo, y en gris su coste estimado por API.
func consumo(herramienta string, semanal cupo) fyne.CanvasObject {
	normal := theme.Color(theme.ColorNameForeground)
	gris := theme.Color(theme.ColorNamePlaceHolder)
	hoy := usoDesde(herramienta, haceDias(1))
	semana := usoDesde(herramienta, inicioSemana(semanal))
	junto := layout.NewCustomPaddedVBoxLayout(-1 * escala)
	return container.NewGridWithColumns(2,
		container.New(junto, texto(strings.ToUpper(tr("Hoy")), gris, 11, false),
			texto(abreviar(hoy.tokens()), normal, 17, false), texto(formatoCoste(hoy.Dolares), gris, 13, false)),
		container.New(junto, texto(strings.ToUpper(tr("Esta semana")), gris, 11, false),
			texto(abreviar(semana.tokens()), normal, 17, false), texto(formatoCoste(semana.Dolares), gris, 13, false)),
	)
}

func texto(contenido string, c color.Color, tamano float32, negrita bool) *canvas.Text {
	t := canvas.NewText(contenido, c)
	t.TextSize = tamano * escala
	t.TextStyle.Bold = negrita
	return t
}

func hueco(alto float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(0, alto*escala))
	return r
}

// Nombre de la herramienta y, debajo en gris, de cuándo es su cupo o desde cuándo se calcula.
func titulo(nombre string, fecha time.Time, estimado bool) fyne.CanvasObject {
	cuando := ""
	if fecha.Unix() > 0 {
		f := fecha.Local()
		cuando = tr("actualizado")
		if estimado {
			cuando = tr("estimado desde")
		}
		cuando += " " + tr(diasSemana[f.Weekday()]) + f.Format(" 2, 15:04")
	}
	return container.New(layout.NewCustomPaddedVBoxLayout(0),
		texto(nombre, theme.Color(theme.ColorNameForeground), 18, true),
		texto(cuando, theme.Color(theme.ColorNamePlaceHolder), 12, false))
}

// ---- Datos y formato ----

// Porcentaje vigente: si la ventana ya se reinició, es 0.
func (c cupo) actual() float64 {
	if time.Now().Before(c.reinicio) {
		return min(c.porcentaje, 100)
	}
	return 0
}

func describir(c cupo) string {
	if c.reinicio.IsZero() {
		return tr("sin dato")
	}
	if c.sinCalcular {
		return tr("sin dato: abre /usage")
	}
	if time.Now().After(c.reinicio) {
		return "" // ya se reinició: solo se ve el 0 %
	}
	r := c.reinicio.Local()
	hora := r.Format("15:04")
	if r.Sub(time.Now()) > 24*time.Hour {
		hora = tr(diasSemana[r.Weekday()]) + " " + hora
	}
	return tr("reinicio") + " " + hora
}

// Primer día de la semana del cupo: 7 días antes del próximo reinicio, o el día del último
// reinicio si ya pasó. Va por días enteros: incluye el día en que empezó la semana completo.
// Sin dato del cupo, o si es de hace más de una semana, los últimos 7 días.
func inicioSemana(c cupo) string {
	if time.Since(c.reinicio) > 7*24*time.Hour {
		return haceDias(7)
	}
	inicio := c.reinicio.AddDate(0, 0, -7)
	if time.Now().After(c.reinicio) {
		inicio = c.reinicio
	}
	return inicio.Local().Format(formatoDia)
}

func colorDe(p float64) color.NRGBA {
	if p >= 80 {
		return color.NRGBA{255, 66, 76, 255} // rojo del 80 % al 100 %
	}
	if p >= 50 {
		return color.NRGBA{255, 170, 44, 255} // ámbar del 50 % al 80 %
	}
	return color.NRGBA{48, 196, 255, 255} // cian hasta el 50 %
}

// Icono: "TS" (TokenSlop) en blanco sobre un círculo negro, a 32 píxeles, el tamaño que carga Windows.
// Se dibuja con el propio motor de Fyne para que el texto salga suavizado.
func icono() fyne.Resource {
	circulo := canvas.NewCircle(color.Black)
	letras := canvas.NewText("TS", color.White)
	letras.TextStyle.Bold = true
	letras.TextSize = 15

	lienzo := software.NewTransparentCanvas()
	lienzo.SetPadded(false)
	lienzo.SetContent(container.NewStack(circulo, container.NewCenter(letras)))
	lienzo.Resize(fyne.NewSquareSize(32))

	var imagen bytes.Buffer
	png.Encode(&imagen, lienzo.Capture())
	return fyne.NewStaticResource("icono.png", imagen.Bytes())
}

// En euros con el cambio del BCE; en dólares si aún no se ha podido descargar.
// Sin decimales a partir de 10: es una estimación.
func formatoCoste(dolares float64) string {
	cantidad, moneda := dolares, "$"
	if dolaresPorEuro > 0 {
		cantidad, moneda = dolares/dolaresPorEuro, "€"
	}
	texto := fmt.Sprintf("%.0f", cantidad)
	if cantidad < 10 {
		texto = fmt.Sprintf("%.2f", cantidad)
	}
	if idioma == "en" {
		return moneda + texto
	}
	return strings.Replace(texto, ".", ",", 1) + " " + moneda
}

func abreviar(n int64) string {
	if n >= 1000000 && idioma == "en" {
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	}
	if n >= 1000000 {
		return strings.Replace(fmt.Sprintf("%.1fM", float64(n)/1000000), ".", ",", 1)
	}
	if n >= 1000 {
		return fmt.Sprintf("%dk", n/1000)
	}
	return fmt.Sprint(n)
}
