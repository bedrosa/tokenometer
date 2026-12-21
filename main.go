// Monitor del cupo y los tokens de Claude Code y Codex en la bandeja del sistema.
// Solo lee ficheros locales y no usa credenciales. Se conecta a la red para dos cosas:
// el cambio dólar-euro del BCE, una vez al día (cambio.go), y "Buscar actualización" (actualizacion.go).
package main

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"maps"
	"os"
	"slices"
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
	os.Setenv("FYNE_SCALE", "0.77") // ventana algo más pequeña que el tamaño estándar de Fyne
	aplicacion = app.NewWithID("tokens-monitor")
	aplicacion.SetIcon(icono()) // también lo usa la bandeja
	bandeja = aplicacion.(desktop.App)
	idioma = idiomaInicial()
	construirMenu()

	// Clic izquierdo: abre y cierra la ventana con el resumen.
	// Se cierra también al hacer clic fuera, y cerrarla solo la oculta.
	ventana = aplicacion.Driver().(desktop.Driver).CreateSplashWindow()
	ventana.SetCloseIntercept(ocultarVentana)
	aplicacion.Lifecycle().SetOnExitedForeground(ocultarVentana)
	systray.SetOnTapped(alPulsarIcono)

	aplicacion.Lifecycle().SetOnStarted(alArrancar)
	aplicacion.Run()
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

// La primera lectura es la más larga (8 días de ficheros): se hace al arrancar para que
// el primer clic sea rápido. Después solo se lee al abrir la ventana, y solo lo nuevo.
func alArrancar() {
	systray.SetTooltip("tokens-monitor")
	leerTodo()
	revisarCambio()
}

func actualizar() {
	leerTodo()
	revisarCambio()
	cupos := [4]cupo{claude5h, claudeSemanal, codex5h, codexSemanal}
	ventana.SetContent(vista(cupos))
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
	numeroVersion := fyne.NewMenuItem(tr("Versión")+" "+version, nil)
	numeroVersion.Disabled = true
	salir := fyne.NewMenuItem(tr("Salir"), aplicacion.Quit)
	salir.IsQuit = true

	bandeja.SetSystemTrayMenu(fyne.NewMenu("tokens-monitor",
		inicio,
		idiomas,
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
	hoy := time.Now().Format("2006-01-02")
	hayClaude := instalado(".claude")
	hayCodex := instalado(".codex")
	margen := layout.NewCustomPaddedLayout(18, 16, 22, 22)

	if !hayClaude && !hayCodex {
		return container.New(margen, texto(tr("No se ha encontrado Claude Code ni Codex en este equipo."), gris, 13, false))
	}

	contenido := container.NewVBox()
	// Tokens gastados en este equipo: hoy y en los últimos 7 días, una columna por herramienta.
	cabecera := []fyne.CanvasObject{texto(tr("Tokens"), gris, 12, false)}
	filaHoy := []fyne.CanvasObject{texto(tr("Hoy"), normal, 13, false)}
	filaSemana := []fyne.CanvasObject{texto(tr("Últimos 7 días"), normal, 13, false)}

	if hayClaude {
		contenido.Add(texto("Claude", normal, 15, true))
		contenido.Add(fila(tr("5 horas"), cupos[0]))
		contenido.Add(fila(tr("Semanal"), cupos[1]))
		contenido.Add(hueco(10))
		cabecera = append(cabecera, numero("Claude", gris))
		filaHoy = append(filaHoy, celda(tokensClaude[hoy], costeClaude[hoy]))
		filaSemana = append(filaSemana, celda(tokensSemana(tokensClaude), costeSemana(costeClaude)))
	}
	if hayCodex {
		contenido.Add(texto("Codex", normal, 15, true))
		contenido.Add(fila(tr("5 horas"), cupos[2]))
		contenido.Add(fila(tr("Semanal"), cupos[3]))
		contenido.Add(hueco(10))
		cabecera = append(cabecera, numero("Codex", gris))
		filaHoy = append(filaHoy, celda(tokensCodex[hoy], costeCodex[hoy]))
		filaSemana = append(filaSemana, celda(tokensSemana(tokensCodex), costeSemana(costeCodex)))
	}

	tabla := append(append(cabecera, filaHoy...), filaSemana...)
	contenido.Add(widget.NewSeparator())
	contenido.Add(container.NewGridWithColumns(len(cabecera), tabla...))
	if len(modelosSinPrecio) > 0 {
		sinPrecio := strings.Join(slices.Sorted(maps.Keys(modelosSinPrecio)), ", ")
		contenido.Add(texto(tr("Sin precio, no cuenta en el coste:")+" "+sinPrecio, gris, 11, false))
	}
	return container.New(margen, contenido)
}

// Texto alineado a la derecha, para las columnas de la tabla de tokens.
func numero(contenido string, c color.Color) *canvas.Text {
	t := texto(contenido, c, 13, false)
	t.Alignment = fyne.TextAlignTrailing
	return t
}

// Tokens y, en gris, su coste estimado por API, alineados a la derecha.
func celda(tokens int64, dolares float64) fyne.CanvasObject {
	return container.NewHBox(
		layout.NewSpacer(),
		texto(abreviar(tokens), theme.Color(theme.ColorNameForeground), 13, false),
		texto(formatoCoste(dolares), theme.Color(theme.ColorNamePlaceHolder), 12, false),
	)
}

// Coste de los últimos 7 días, hoy incluido.
func costeSemana(tabla map[string]float64) float64 {
	var total float64
	for i := 0; i < 7; i++ {
		total += tabla[time.Now().AddDate(0, 0, -i).Format("2006-01-02")]
	}
	return total
}

// Tokens de los últimos 7 días, hoy incluido.
func tokensSemana(tabla map[string]int64) int64 {
	var total int64
	for i := 0; i < 7; i++ {
		total += tabla[time.Now().AddDate(0, 0, -i).Format("2006-01-02")]
	}
	return total
}

func texto(contenido string, c color.Color, tamano float32, negrita bool) *canvas.Text {
	t := canvas.NewText(contenido, c)
	t.TextSize = tamano
	t.TextStyle.Bold = negrita
	return t
}

func hueco(alto float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(0, alto))
	return r
}

// Nombre a la izquierda; reinicio y porcentaje a la derecha; debajo, la barra.
func fila(nombre string, c cupo) fyne.CanvasObject {
	porcentaje := ""
	if time.Now().Before(c.reinicio) {
		porcentaje = fmt.Sprintf("%.0f%%", c.actual())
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
	return fyne.NewSize(320, 8)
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
	if time.Now().After(c.reinicio) {
		return tr("reiniciado")
	}
	r := c.reinicio.Local()
	hora := r.Format("15:04")
	if r.Sub(time.Now()) > 24*time.Hour {
		hora = tr(diasSemana[r.Weekday()]) + " " + hora
	}
	return tr("reinicio") + " " + hora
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

// Icono: "TM" en blanco sobre un círculo negro, a 32 píxeles, el tamaño que carga Windows.
// Se dibuja con el propio motor de Fyne para que el texto salga suavizado.
func icono() fyne.Resource {
	circulo := canvas.NewCircle(color.Black)
	letras := canvas.NewText("TM", color.White)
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
