package main

// Ventana de detalle: uso por modelo y calendario con lo gastado cada día.

import (
	"cmp"
	"fmt"
	"image/color"
	"math"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var meses = [12]string{"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}

var (
	detalle             fyne.Window
	contenidoModelos    = container.NewVBox()
	contenidoCalendario = container.NewVBox()
	periodo             = 7                            // días que abarca la pestaña Modelos
	mesVisto            time.Time                      // primer día del mes que muestra el calendario
	capaAviso           = container.NewWithoutLayout() // encima del calendario: el recuadro del día bajo el ratón
)

type usoModelo struct {
	modelo      string
	uso         uso
	tienePrecio bool
}

func abrirDetalle() {
	ocultarVentana()
	if detalle == nil {
		detalle = aplicacion.NewWindow("TokenSlop")
		detalle.SetCloseIntercept(ocultarDetalle)
	}
	detalle.Resize(fyne.NewSize(760*escala, 600*escala))
	hoy := time.Now()
	mesVisto = time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, time.Local)
	pintarModelos()
	pintarCalendario()

	margen := layout.NewCustomPaddedLayout(12*escala, 12*escala, 16*escala, 16*escala)
	detalle.SetContent(container.NewAppTabs(
		container.NewTabItem(tr("Modelos"), container.NewVScroll(container.New(margen, contenidoModelos))),
		container.NewTabItem(tr("Calendario"), container.NewVScroll(container.New(margen, contenidoCalendario))),
	))
	detalle.CenterOnScreen()
	detalle.Show()
	detalle.RequestFocus()
}

func ocultarDetalle() {
	if detalle != nil {
		detalle.Hide()
	}
}

// ---- Pestaña Modelos ----

func pintarModelos() {
	selector := widget.NewRadioGroup([]string{tr("Hoy"), tr("Últimos 7 días"), tr("Últimos 30 días"), tr("Últimos 6 meses"), tr("Último año")}, elegirPeriodo)
	selector.Horizontal = true
	selector.Required = true // pulsar la opción ya elegida no la quita
	selector.Selected = nombrePeriodo()

	objetos := []fyne.CanvasObject{selector}
	if instalado(".claude") {
		objetos = append(objetos, hueco(8), tablaModelos("claude", "Claude"))
	}
	if instalado(".codex") {
		objetos = append(objetos, hueco(8), tablaModelos("codex", "Codex"))
	}
	contenidoModelos.Objects = objetos
	contenidoModelos.Refresh()
}

func nombrePeriodo() string {
	switch periodo {
	case 1:
		return tr("Hoy")
	case 30:
		return tr("Últimos 30 días")
	case 183:
		return tr("Últimos 6 meses")
	case 365:
		return tr("Último año")
	}
	return tr("Últimos 7 días")
}

func elegirPeriodo(opcion string) {
	switch opcion {
	case tr("Hoy"):
		periodo = 1
	case tr("Últimos 30 días"):
		periodo = 30
	case tr("Últimos 6 meses"):
		periodo = 183 // medio año
	case tr("Último año"):
		periodo = 365
	default:
		periodo = 7
	}
	pintarModelos()
}

// Una fila por modelo, del más caro al más barato, y el total.
func tablaModelos(herramienta, nombre string) fyne.CanvasObject {
	gris := theme.Color(theme.ColorNamePlaceHolder)
	var filas []usoModelo
	for modelo, u := range modelosDesde(herramienta, haceDias(periodo)) {
		filas = append(filas, usoModelo{modelo, u, conPrecio(modelo)})
	}
	slices.SortFunc(filas, masCaroPrimero)

	celdas := []fyne.CanvasObject{
		texto(nombre, theme.Color(theme.ColorNameForeground), 15, true),
		numero(tr("Entrada"), gris), numero(tr("Escritura caché"), gris),
		numero(tr("Lectura caché"), gris), numero(tr("Salida"), gris), numero(tr("Coste"), gris),
	}
	if len(filas) == 0 {
		return container.NewVBox(container.NewGridWithColumns(6, celdas...), texto(tr("Sin uso en este periodo."), gris, 13, false))
	}
	var total uso
	for _, f := range filas {
		total = total.mas(f.uso)
		celdas = append(celdas, filaModelo(nombreModelo(f.modelo), f.uso, f.tienePrecio, false)...)
	}
	celdas = append(celdas, filaModelo(tr("Total"), total, true, true)...)
	return container.NewGridWithColumns(6, celdas...)
}

func filaModelo(nombre string, u uso, tienePrecio, negrita bool) []fyne.CanvasObject {
	normal := theme.Color(theme.ColorNameForeground)
	coste := formatoCoste(u.Dolares)
	if !tienePrecio {
		coste = "—" // modelo sin precio público: sus tokens se cuentan, su coste no
	}
	celdas := []fyne.CanvasObject{texto(nombre, normal, 13, negrita)}
	for _, n := range []int64{u.Entrada, u.Escritura, u.Lectura, u.Salida} {
		celdas = append(celdas, numero(abreviar(n), normal))
	}
	return append(celdas, numero(coste, normal))
}

func masCaroPrimero(a, b usoModelo) int {
	return cmp.Or(cmp.Compare(b.uso.Dolares, a.uso.Dolares), cmp.Compare(b.uso.tokens(), a.uso.tokens()))
}

func conPrecio(modelo string) bool {
	_, existe := buscarTarifa(modelo)
	return existe
}

func nombreModelo(modelo string) string {
	if modelo == "" {
		return tr("sin modelo")
	}
	return modelo
}

// ---- Pestaña Calendario ----

func pintarCalendario() {
	normal := theme.Color(theme.ColorNameForeground)
	gris := theme.Color(theme.ColorNamePlaceHolder)

	anterior := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), mesAnterior)
	if mesVisto.Format(formatoDia) <= primerDia() {
		anterior.Disable()
	}
	siguiente := widget.NewButtonWithIcon("", theme.NavigateNextIcon(), mesSiguiente)
	if mesVisto.AddDate(0, 1, 0).After(time.Now()) {
		siguiente.Disable()
	}
	titulo := texto(tr(meses[mesVisto.Month()-1])+" "+fmt.Sprint(mesVisto.Year()), normal, 15, true)
	cabecera := container.NewHBox(anterior, container.NewCenter(titulo), siguiente)

	// Semanas de lunes a domingo.
	var celdas []fyne.CanvasObject
	for _, i := range []int{1, 2, 3, 4, 5, 6, 0} {
		t := texto(tr(diasSemana[i]), gris, 12, false)
		t.Alignment = fyne.TextAlignCenter
		celdas = append(celdas, t)
	}
	for i := 0; i < (int(mesVisto.Weekday())+6)%7; i++ {
		celdas = append(celdas, hueco(0))
	}
	ultimo := mesVisto.AddDate(0, 1, -1).Day()
	maximo := 0.0
	for d := 1; d <= ultimo; d++ {
		maximo = max(maximo, valorDia(mesVisto.AddDate(0, 0, d-1).Format(formatoDia)))
	}
	for d := 1; d <= ultimo; d++ {
		fecha := mesVisto.AddDate(0, 0, d-1).Format(formatoDia)
		fraccion := 0.0
		if maximo > 0 {
			fraccion = valorDia(fecha) / maximo
		}
		// Un día con uso, aunque sea poco o de modelos sin precio, siempre lleva un círculo visible.
		if len(usoDelDia(fecha)) > 0 {
			fraccion = max(fraccion, 0.1)
		}
		celdas = append(celdas, nuevaCasilla(fecha, d, fraccion))
	}

	capaAviso.Objects = nil
	contenidoCalendario.Objects = []fyne.CanvasObject{
		cabecera,
		container.NewStack(container.NewGridWithColumns(7, celdas...), capaAviso),
	}
	contenidoCalendario.Refresh()
}

// Coste de un día, sumando las dos herramientas: da el tamaño del círculo.
func valorDia(dia string) float64 {
	var total uso
	for _, u := range usoDelDia(dia) {
		total = total.mas(u)
	}
	return total.Dolares
}

// Lo gastado un día, por herramienta y modelo.
func resumenDia(dia string) fyne.CanvasObject {
	normal := theme.Color(theme.ColorNameForeground)
	gris := theme.Color(theme.ColorNamePlaceHolder)
	fecha, _ := time.ParseInLocation(formatoDia, dia, time.Local)
	titulo := fmt.Sprintf("%s %d %s %d", tr(diasSemana[fecha.Weekday()]), fecha.Day(), tr(meses[fecha.Month()-1]), fecha.Year())
	objetos := []fyne.CanvasObject{texto(titulo, normal, 14, true)}

	var filas []usoModelo
	for k, u := range usoDelDia(dia) {
		herramienta := "Claude"
		if k.Herramienta == "codex" {
			herramienta = "Codex"
		}
		filas = append(filas, usoModelo{herramienta + " · " + nombreModelo(k.Modelo), u, conPrecio(k.Modelo)})
	}
	if len(filas) == 0 {
		return container.NewVBox(append(objetos, texto(tr("Sin uso este día."), gris, 13, false))...)
	}
	slices.SortFunc(filas, masCaroPrimero)
	var celdas []fyne.CanvasObject
	for _, f := range filas {
		coste := formatoCoste(f.uso.Dolares)
		if !f.tienePrecio {
			coste = "—" // modelo sin precio público: sus tokens se cuentan, su coste no
		}
		celdas = append(celdas, texto(f.modelo, normal, 13, false), numero(abreviar(f.uso.tokens()), normal), numero(coste, gris))
	}
	return container.NewVBox(append(objetos, container.NewGridWithColumns(3, celdas...))...)
}

func mesAnterior() {
	mesVisto = mesVisto.AddDate(0, -1, 0)
	pintarCalendario()
}

func mesSiguiente() {
	mesVisto = mesVisto.AddDate(0, 1, 0)
	pintarCalendario()
}

// Un día del calendario: un círculo difuminado, mayor cuanto más se gastó, y el número del día
// (en negrita, hoy). Al pasar el ratón por encima se ve lo gastado ese día.
type casilla struct {
	widget.BaseWidget
	fecha     string
	contenido fyne.CanvasObject
}

func nuevaCasilla(fecha string, dia int, fraccion float64) *casilla {
	azul := color.NRGBA{60, 130, 230, 255}
	exterior := canvas.NewCircle(color.NRGBA{azul.R, azul.G, azul.B, 55})
	interior := canvas.NewCircle(color.NRGBA{azul.R, azul.G, azul.B, 150})
	numeroDia := texto(fmt.Sprint(dia), theme.Color(theme.ColorNameForeground), 13, fecha == time.Now().Format(formatoDia))

	c := &casilla{fecha: fecha, contenido: container.New(&burbuja{fraccion}, exterior, interior, numeroDia)}
	c.ExtendBaseWidget(c)
	return c
}

func (c *casilla) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(c.contenido)
}

// Recuadro con lo gastado ese día, debajo de la casilla (encima si no cabe) y sin salirse por los lados.
func (c *casilla) MouseIn(_ *desktop.MouseEvent) {
	fondo := canvas.NewRectangle(theme.Color(theme.ColorNameOverlayBackground))
	fondo.CornerRadius = 8 * escala
	fondo.StrokeColor = theme.Color(theme.ColorNameSeparator)
	fondo.StrokeWidth = 1
	margen := layout.NewCustomPaddedLayout(8*escala, 8*escala, 12*escala, 12*escala)
	aviso := container.NewStack(fondo, container.New(margen, resumenDia(c.fecha)))
	tamano := aviso.MinSize()
	aviso.Resize(tamano)

	x := c.Position().X + (c.Size().Width-tamano.Width)/2
	x = max(0, min(x, capaAviso.Size().Width-tamano.Width))
	y := c.Position().Y + c.Size().Height
	if y+tamano.Height > capaAviso.Size().Height {
		y = c.Position().Y - tamano.Height
	}
	aviso.Move(fyne.NewPos(x, y))
	capaAviso.Objects = []fyne.CanvasObject{aviso}
	capaAviso.Refresh()
}

func (c *casilla) MouseMoved(_ *desktop.MouseEvent) {}

func (c *casilla) MouseOut() {
	capaAviso.Objects = nil
	capaAviso.Refresh()
}

// Distribución de una casilla: el círculo exterior tiene un área proporcional a lo gastado,
// el interior es más pequeño y más intenso, y el número va en el centro.
type burbuja struct {
	fraccion float64
}

func (b *burbuja) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(64*escala, 52*escala)
}

func (b *burbuja) Layout(objetos []fyne.CanvasObject, tamano fyne.Size) {
	diametro := min(tamano.Width, tamano.Height) * float32(math.Sqrt(b.fraccion))
	centrar(objetos[0], fyne.NewSquareSize(diametro), tamano)
	centrar(objetos[1], fyne.NewSquareSize(diametro*0.6), tamano)
	centrar(objetos[2], objetos[2].MinSize(), tamano)
}

func centrar(objeto fyne.CanvasObject, tamano, espacio fyne.Size) {
	objeto.Resize(tamano)
	objeto.Move(fyne.NewPos((espacio.Width-tamano.Width)/2, (espacio.Height-tamano.Height)/2))
}
