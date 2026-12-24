// Monitor del cupo y los tokens de Claude Code y Codex en la bandeja del sistema.
// Solo lee ficheros locales y no usa credenciales. Se conecta a la red para dos cosas:
// el cambio dólar-euro del BCE, una vez al día (cambio.go), y "Buscar actualización" (actualizacion.go).
package main

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"math"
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
	if len(os.Args) > 1 && os.Args[1] == "--statusline" {
		barraDeEstado()
		return
	}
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
	avanzar(0) // Show ya dibuja la ventana: que no se vea un instante el valor final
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
	vigilar()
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
	avisos := fyne.NewMenuItem(tr("Avisar al 90 % del cupo"), alternarAvisos)
	avisos.Checked = avisosActivados()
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
		avisos,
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
	indicadores, tiras = nil, nil
	paneles := pila(6, cabecera())
	if instalado("claude") {
		paneles.Add(panelHerramienta("Claude", "claude", fechaCupoClaude, cupos[0], cupos[1]))
	}
	if instalado("codex") {
		fecha, _ := time.Parse(time.RFC3339, fechaCupoCodex)
		paneles.Add(panelHerramienta("Codex", "codex", fecha, cupos[2], cupos[3]))
	}
	if len(paneles.Objects) == 1 {
		paneles.Add(texto(tr("No se ha encontrado Claude Code ni Codex en este equipo."), colorTenue, 13, false))
	}
	return container.NewStack(canvas.NewRectangle(colorFondo), margen(10, 12, paneles))
}

// Nombre del programa y, a la derecha, los botones de detalle y de actualizar.
func cabecera() fyne.CanvasObject {
	verDetalle := conBorde(widget.NewButton(espaciar(tr("Ver detalle")), abrirDetalle), false)
	refrescar := conBorde(widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), recargar), false)
	return container.NewBorder(nil, nil, texto(espaciar("TokenSlop"), colorAcento, 13, true), container.NewHBox(verDetalle, refrescar),
		pila(0, layout.NewSpacer(), linea(), layout.NewSpacer()))
}

func recargar() {
	actualizar()
	animar()
}

// Los dos cupos de una herramienta y, debajo, lo gastado en este equipo. El borde lleva el color
// del cupo más gastado de los dos.
func panelHerramienta(nombre, herramienta string, fecha time.Time, cincoHoras, semanal cupo) fyne.CanvasObject {
	actividad := nuevaTira(herramienta, 14, 14, 5, 20)
	tiras = append(tiras, actividad)
	contenido := pila(6,
		container.New(rejilla{[]float32{114, 218}},
			texto(espaciar(nombre), colorTexto, 14, true),
			texto(cuandoCupo(fecha, cincoHoras.estimado || semanal.estimado), colorTenue, 11.5, false)),
		filaCupo(tr("5 horas"), cincoHoras, 5*time.Hour),
		filaCupo(tr("Semanal"), semanal, 7*24*time.Hour),
		linea(),
		container.New(rejilla{[]float32{114, 114, 104}},
			etiqueta(tr("Hoy"), colorTenue), etiqueta(tr("Esta semana"), colorTenue), etiqueta(tr("14 días"), colorTenue),
			celda(usoDesde(herramienta, haceDias(1))), celda(usoDesde(herramienta, inicioSemana(semanal))),
			container.New(layout.NewCustomPaddedLayout(2*escala, 0, 0, 0), actividad.lienzo)))
	peor := math.Ceil(max(cincoHoras.actual(), semanal.actual()))
	return panel(colorDe(peor), container.NewStack(margen(4, 4, simbolo(herramienta)), margen(10, 12, contenido)))
}

// De cuándo es el cupo o, si se ha calculado, desde cuándo.
func cuandoCupo(fecha time.Time, estimado bool) string {
	if fecha.Unix() <= 0 {
		return ""
	}
	prefijo := tr("actualizado")
	if estimado {
		prefijo = tr("estimado desde")
	}
	f := fecha.Local()
	return prefijo + " " + tr(diasSemana[f.Weekday()]) + f.Format(" 2, 15:04")
}

// Porcentaje en grande; a su derecha, nombre, reinicio y la barra.
func filaCupo(nombre string, c cupo, duracion time.Duration) fyne.CanvasObject {
	cifra := cifras("--", colorTenue, 34)
	signo := pila(0, hueco(15), texto("%", colorTenue, 15, false))
	barra := nuevoMedidor(0, colorAcento, 34, true, 20)
	barra.ritmo = c.transcurrido(duracion)
	titulo := container.NewHBox(etiqueta(nombre, colorTexto))
	estado := texto(describir(c), colorTenue, 11.5, false)
	fin := c.seAgota(duracion)
	if !fin.IsZero() {
		estado.Text = tr("agota") + " " + momento(fin) + ", " + tr("reinicio") + " " + momento(c.reinicio)
		estado.Color = colorDe(math.Ceil(c.actual()))
	}
	// Si la ventana ya se reinició, el porcentaje es 0 mientras no haya más uso; si lo hay, no se enseña.
	if !c.reinicio.IsZero() && !c.sinCalcular {
		if fin.IsZero() { // con el aviso no caben los dos
			titulo.Add(texto(tr("usado"), colorTenue, 11.5, false))
		}
		i := &indicador{c.actual(), c.estimado, cifra, barra}
		i.mostrar(1)
		indicadores = append(indicadores, i)
	}
	return container.New(rejilla{[]float32{102, 12, 218}},
		margen(-2, 0, container.NewBorder(nil, nil, nil, signo, cifra)), hueco(0), pila(1,
			container.NewBorder(nil, nil, titulo, estado),
			barra.lienzo))
}

// Tokens y, más tenue, su coste estimado por API.
func celda(u uso) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedHBoxLayout(8*escala),
		cifras(abreviar(u.tokens()), colorTexto, 12.5), cifras(formatoCoste(u.Dolares), colorTenue, 12.5))
}

// ---- Datos y formato ----

// Porcentaje vigente: si la ventana ya se reinició, es 0.
func (c cupo) actual() float64 {
	if time.Now().Before(c.reinicio) {
		return min(c.porcentaje, 100)
	}
	return 0
}

// Parte de la ventana que ya ha pasado, de 0 a 1; 0 si no hay ninguna abierta.
func (c cupo) transcurrido(duracion time.Duration) float64 {
	falta := time.Until(c.reinicio)
	if falta <= 0 || falta > duracion || c.sinCalcular {
		return 0
	}
	return 1 - float64(falta)/float64(duracion)
}

// Cuándo se acabará el cupo si se sigue gastando al ritmo medio de la ventana. Cero si llega al reinicio,
// si va por debajo del 50 % o si se acabaría poco antes (menos de un séptimo de la ventana).
func (c cupo) seAgota(duracion time.Duration) time.Time {
	usado := c.actual()
	lleva := c.transcurrido(duracion) * float64(duracion)
	if lleva == 0 || usado < 50 || math.Ceil(usado) >= 100 {
		return time.Time{}
	}
	fin := time.Now().Add(time.Duration(lleva * (100 - usado) / usado))
	if fin.Add(duracion / 7).After(c.reinicio) {
		return time.Time{}
	}
	return fin
}

// La hora o, si faltan más de 24 horas, solo el día de la semana.
func momento(t time.Time) string {
	if time.Until(t) > 24*time.Hour {
		return tr(diasSemana[t.Local().Weekday()])
	}
	return t.Local().Format("15:04")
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
