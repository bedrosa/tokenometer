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
	ventana.Show()
	ventana.(driver.NativeWindow).RunNative(colocar) // necesita la ventana ya mostrada
	ventana.RequestFocus()
	visible = true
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
	gris := theme.Color(theme.ColorNamePlaceHolder)
	normal := theme.Color(theme.ColorNameForeground)
	hayClaude := instalado(".claude")
	hayCodex := instalado(".codex")
	margen := layout.NewCustomPaddedLayout(18*escala, 16*escala, 22*escala, 22*escala)

	if !hayClaude && !hayCodex {
		return container.New(margen, texto(tr("No se ha encontrado Claude Code ni Codex en este equipo."), gris, 13, false))
	}

	contenido := container.NewVBox()
	// Tokens gastados en este equipo: hoy y en la semana del cupo, una columna por herramienta.
	cabecera := []fyne.CanvasObject{texto(tr("Tokens"), gris, 12, false)}
	filaHoy := []fyne.CanvasObject{texto(tr("Hoy"), normal, 13, false)}
	filaSemana := []fyne.CanvasObject{texto(tr("Esta semana"), normal, 13, false)}

	if hayClaude {
		contenido.Add(titulo("Claude", fechaCupoClaude))
		contenido.Add(fila(tr("5 horas"), cupos[0]))
		contenido.Add(fila(tr("Semanal"), cupos[1]))
		contenido.Add(hueco(10))
		cabecera = append(cabecera, numero("Claude", gris))
		filaHoy = append(filaHoy, celda(usoDesde("claude", haceDias(1))))
		filaSemana = append(filaSemana, celda(usoDesde("claude", inicioSemana(cupos[1]))))
	}
	if hayCodex {
		fecha, _ := time.Parse(time.RFC3339, fechaCupoCodex)
		contenido.Add(titulo("Codex", fecha))
		contenido.Add(fila(tr("5 horas"), cupos[2]))
		contenido.Add(fila(tr("Semanal"), cupos[3]))
		contenido.Add(hueco(10))
		cabecera = append(cabecera, numero("Codex", gris))
		filaHoy = append(filaHoy, celda(usoDesde("codex", haceDias(1))))
		filaSemana = append(filaSemana, celda(usoDesde("codex", inicioSemana(cupos[3]))))
	}

	// Botón de actualizar arriba a la derecha, en la fila del primer título.
	recargar := widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), actualizar)
	recargar.Importance = widget.LowImportance
	contenido.Objects[0] = container.NewBorder(nil, nil, contenido.Objects[0], recargar)

	tabla := append(append(cabecera, filaHoy...), filaSemana...)
	contenido.Add(widget.NewSeparator())
	contenido.Add(container.NewGridWithColumns(len(cabecera), tabla...))
	verDetalle := widget.NewButton(tr("Ver detalle"), abrirDetalle)
	verDetalle.Importance = widget.LowImportance
	contenido.Add(container.NewHBox(layout.NewSpacer(), verDetalle))
	return container.New(margen, contenido)
}

// Texto alineado a la derecha, para las columnas de la tabla de tokens.
func numero(contenido string, c color.Color) *canvas.Text {
	t := texto(contenido, c, 13, false)
	t.Alignment = fyne.TextAlignTrailing
	return t
}

// Tokens y, en gris, su coste estimado por API, alineados a la derecha.
func celda(u uso) fyne.CanvasObject {
	return container.NewHBox(
		layout.NewSpacer(),
		texto(abreviar(u.tokens()), theme.Color(theme.ColorNameForeground), 13, false),
		texto(formatoCoste(u.Dolares), theme.Color(theme.ColorNamePlaceHolder), 12, false),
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

// Nombre de la herramienta y, en gris, de cuándo es su cupo.
func titulo(nombre string, fecha time.Time) fyne.CanvasObject {
	t := container.NewHBox(texto(nombre, theme.Color(theme.ColorNameForeground), 15, true))
	if fecha.Unix() > 0 {
		f := fecha.Local()
		cuando := tr("actualizado") + " " + tr(diasSemana[f.Weekday()]) + f.Format(" 2, 15:04")
		t.Add(texto(cuando, theme.Color(theme.ColorNamePlaceHolder), 12, false))
	}
	return t
}

// Nombre a la izquierda; reinicio y porcentaje a la derecha; debajo, la barra.
// Si la ventana ya se reinició, el porcentaje es 0 mientras no haya más uso; si lo hay, no se enseña.
func fila(nombre string, c cupo) fyne.CanvasObject {
	porcentaje := ""
	if !c.reinicio.IsZero() && !c.caducado {
		porcentaje = fmt.Sprintf("%.0f%% %s", c.actual(), tr("usado"))
	}
	derecha := container.NewHBox(
		texto(describir(c), theme.Color(theme.ColorNamePlaceHolder), 12, false),
		texto(porcentaje, colorDe(c.actual()), 14, true),
	)

	fondo := canvas.NewRectangle(theme.Color(theme.ColorNameDisabledButton))
	fondo.CornerRadius = 4
	relleno := canvas.NewRectangle(colorDe(c.actual()))
	relleno.CornerRadius = 4

	return container.NewVBox(
		container.NewBorder(nil, nil, texto(nombre, theme.Color(theme.ColorNameForeground), 14, false), derecha),
		container.New(&barra{c.actual()}, fondo, relleno),
	)
}

// Distribución de la barra: el fondo ocupa todo y el relleno, el porcentaje.
type barra struct {
	porcentaje float64
}

func (b *barra) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(320*escala, 8*escala)
}

func (b *barra) Layout(objetos []fyne.CanvasObject, tamano fyne.Size) {
	objetos[0].Resize(tamano)
	objetos[1].Resize(fyne.NewSize(tamano.Width*float32(b.porcentaje/100), tamano.Height))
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
	if c.caducado {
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

func colorDe(p float64) color.RGBA {
	if p >= 80 {
		return color.RGBA{225, 60, 60, 255} // rojo del 80 % al 100 %
	}
	if p >= 50 {
		return color.RGBA{240, 150, 40, 255} // naranja del 50 % al 80 %
	}
	return color.RGBA{60, 130, 230, 255} // azul hasta el 50 %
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
