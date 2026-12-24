package main

// Ventana de detalle: uso por modelo y calendario con lo gastado cada día.

import (
	"cmp"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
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
	contenidoCalendario = container.NewStack()
	periodo             = periodos[1]                  // el que abarca la pestaña Modelos
	mesVisto            time.Time                      // primer día del mes que muestra el calendario
	capaAviso           = container.NewWithoutLayout() // encima del calendario: el recuadro del día bajo el ratón
)

type plazo struct {
	dias   int
	nombre string
}

var periodos = []plazo{{1, "Hoy"}, {7, "Últimos 7 días"}, {30, "Últimos 30 días"}, {183, "Últimos 6 meses"}, {365, "Último año"}}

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

	margen := layout.NewCustomPaddedLayout(12*escala, 12*escala, 8*escala, 8*escala)
	pestanas := container.NewAppTabs(
		container.NewTabItem(tr("Modelos"), container.NewVScroll(container.New(margen, contenidoModelos))),
		container.NewTabItem(tr("Calendario"), container.NewVScroll(container.New(margen, contenidoCalendario))),
	)
	detalle.SetContent(conFondo(container.New(layout.NewCustomPaddedLayout(4*escala, 0, 8*escala, 8*escala), pestanas)))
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
	selector := container.NewHBox()
	for _, p := range periodos {
		selector.Add(botonPeriodo(p))
	}

	total := 0.0
	var tablas []fyne.CanvasObject
	if instalado(".claude") {
		tablas = append(tablas, hueco(4), panel(tablaModelos("claude", "Claude")))
		total += usoDesde("claude", haceDias(periodo.dias)).Dolares
	}
	if instalado(".codex") {
		tablas = append(tablas, hueco(4), panel(tablaModelos("codex", "Codex")))
		total += usoDesde("codex", haceDias(periodo.dias)).Dolares
	}
	contenidoModelos.Objects = append([]fyne.CanvasObject{encabezado(selector, total)}, tablas...)
	contenidoModelos.Refresh()
}

func elegirPeriodo(p plazo) {
	periodo = p
	pintarModelos()
}

// Una fila por modelo, del más caro al más barato, y el total.
func tablaModelos(herramienta, nombre string) fyne.CanvasObject {
	gris := theme.Color(theme.ColorNamePlaceHolder)
	var filas []usoModelo
	for modelo, u := range modelosDesde(herramienta, haceDias(periodo.dias)) {
		filas = append(filas, usoModelo{modelo, u, conPrecio(modelo)})
	}
	slices.SortFunc(filas, masCaroPrimero)

	tabla := container.NewVBox(container.New(columnas{},
		texto(nombre, theme.Color(theme.ColorNameForeground), 18, true),
		numero(tr("Entrada"), gris), numero(tr("Escritura caché"), gris),
		numero(tr("Lectura caché"), gris), numero(tr("Salida"), gris), numero(tr("Coste"), gris),
	))
	if len(filas) == 0 {
		tabla.Add(texto(tr("Sin uso en este periodo."), gris, 13, false))
		return tabla
	}
	var total uso
	for _, f := range filas {
		total = total.mas(f.uso)
	}
	for _, f := range filas {
		parte := 0.0
		if total.Dolares > 0 {
			parte = f.uso.Dolares / total.Dolares
		}
		nombre := []rune(nombreModelo(f.modelo))
		if len(nombre) > 30 {
			nombre = append([]rune("…"), nombre[len(nombre)-29:]...) // el final es lo que distingue al modelo
		}
		tabla.Add(filaModelo(string(nombre), f.uso, f.tienePrecio, false))
		tabla.Add(barra(parte))
	}
	tabla.Add(filaModelo(tr("Total"), total, true, true))
	return tabla
}

func filaModelo(nombre string, u uso, tienePrecio, negrita bool) fyne.CanvasObject {
	normal := theme.Color(theme.ColorNameForeground)
	coste := formatoCoste(u.Dolares)
	if !tienePrecio {
		coste = "—" // modelo sin precio público: sus tokens se cuentan, su coste no
	}
	fila := container.New(columnas{}, texto(nombre, normal, 13, negrita))
	for _, n := range []int64{u.Entrada, u.Escritura, u.Lectura, u.Salida} {
		fila.Add(numero(abreviar(n), normal))
	}
	dinero := numero(coste, theme.Color(theme.ColorNamePrimary))
	dinero.TextStyle.Bold = negrita
	fila.Add(dinero)
	return fila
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
	titulo := texto(tr(meses[mesVisto.Month()-1])+" "+fmt.Sprint(mesVisto.Year()), normal, 18, true)
	controles := container.NewHBox(anterior, container.NewCenter(titulo), siguiente)

	// Semanas de lunes a domingo.
	semana := container.NewGridWithColumns(7)
	for _, i := range []int{1, 2, 3, 4, 5, 6, 0} {
		t := texto(strings.ToUpper(tr(diasSemana[i])), gris, 12, false)
		t.Alignment = fyne.TextAlignCenter
		semana.Add(t)
	}
	var celdas []fyne.CanvasObject
	for i := 0; i < (int(mesVisto.Weekday())+6)%7; i++ {
		celdas = append(celdas, hueco(0))
	}
	ultimo := mesVisto.AddDate(0, 1, -1).Day()
	maximo, total := 0.0, 0.0
	for d := 1; d <= ultimo; d++ {
		valor := valorDia(mesVisto.AddDate(0, 0, d-1).Format(formatoDia))
		maximo = max(maximo, valor)
		total += valor
	}
	for d := 1; d <= ultimo; d++ {
		fecha := mesVisto.AddDate(0, 0, d-1).Format(formatoDia)
		fraccion := 0.0
		if maximo > 0 {
			fraccion = valorDia(fecha) / maximo
		}
		// Un día con uso, aunque sea poco o de modelos sin precio, siempre lleva un círculo visible.
		if len(usoDelDia(fecha)) > 0 {
			fraccion = max(fraccion, 0.17)
		}
		celdas = append(celdas, nuevaCasilla(fecha, d, fraccion))
	}

	capaAviso.Objects = nil
	contenidoCalendario.Objects = []fyne.CanvasObject{container.NewBorder(
		container.NewVBox(encabezado(controles, total), hueco(4), semana), nil, nil, nil,
		container.NewStack(container.NewGridWithColumns(7, celdas...), capaAviso))}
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
	modelos, tokens, costes := container.NewVBox(), container.NewVBox(), container.NewVBox()
	for _, f := range filas {
		coste := formatoCoste(f.uso.Dolares)
		if !f.tienePrecio {
			coste = "—" // modelo sin precio público: sus tokens se cuentan, su coste no
		}
		modelos.Add(texto(f.modelo, normal, 13, false))
		tokens.Add(numero(abreviar(f.uso.tokens()), normal))
		costes.Add(numero(coste, theme.Color(theme.ColorNamePrimary)))
	}
	tabla := container.New(layout.NewCustomPaddedHBoxLayout(18*escala), modelos, layout.NewSpacer(), tokens, costes)
	return container.NewVBox(append(objetos, tabla)...)
}

func mesAnterior() {
	mesVisto = mesVisto.AddDate(0, -1, 0)
	pintarCalendario()
}

func mesSiguiente() {
	mesVisto = mesVisto.AddDate(0, 1, 0)
	pintarCalendario()
}

// Un día del calendario: un círculo de luz, mayor y más vivo cuanto más se gastó, y el número del día
// (hoy, en negrita y con el borde blanco). Al pasar el ratón por encima se ve lo gastado ese día.
type casilla struct {
	widget.BaseWidget
	fecha     string
	contenido fyne.CanvasObject
}

func nuevaCasilla(fecha string, dia int, fraccion float64) *casilla {
	claro := paleta[theme.ColorNamePrimary]
	circulo := canvas.NewCircle(conAlfa(claro, uint8(60+110*fraccion)))
	circulo.StrokeColor = conAlfa(claro, uint8(130+125*fraccion))
	circulo.StrokeWidth = 1.5 * escala
	circulo.Shadow = canvas.Shadow{Color: conAlfa(claro, uint8(40+110*fraccion)), BlurRadius: 12 * escala}
	if fraccion == 0 {
		circulo.Hide()
	}
	// Se oscurece hacia el centro: la luz queda en el borde, como en el núcleo de las esferas.
	fondo := paleta[theme.ColorNameBackground]
	centro := canvas.NewRadialGradient(conAlfa(fondo, 235), conAlfa(fondo, 0))
	numeroDia := texto(fmt.Sprint(dia), theme.Color(theme.ColorNameForeground), 13, false)
	if fecha == time.Now().Format(formatoDia) {
		numeroDia.TextStyle.Bold = true
		numeroDia.TextSize = 15 * escala
		circulo.StrokeColor = color.White
	} else if fraccion == 0 {
		numeroDia.Color = theme.Color(theme.ColorNamePlaceHolder)
	}

	c := &casilla{fecha: fecha, contenido: container.New(&burbuja{fraccion}, circulo, centro, numeroDia)}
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
	fondo.StrokeColor = theme.Color(theme.ColorNamePrimary)
	fondo.StrokeWidth = 1
	fondo.Shadow = canvas.Shadow{Color: conAlfa(paleta[theme.ColorNamePrimary], 70), BlurRadius: 14 * escala}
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

// Distribución de una casilla: el círculo, con su centro oscuro encima, tiene un área proporcional a lo
// gastado, y el número va en medio.
type burbuja struct {
	fraccion float64
}

func (b *burbuja) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(64*escala, 68*escala)
}

func (b *burbuja) Layout(objetos []fyne.CanvasObject, tamano fyne.Size) {
	diametro := min(tamano.Width, tamano.Height) * float32(math.Sqrt(b.fraccion))
	centrar(objetos[0], fyne.NewSquareSize(diametro), tamano)
	centrar(objetos[1], fyne.NewSquareSize(diametro), tamano)
	centrar(objetos[2], objetos[2].MinSize(), tamano)
}

func centrar(objeto fyne.CanvasObject, tamano, espacio fyne.Size) {
	objeto.Resize(tamano)
	objeto.Move(fyne.NewPos((espacio.Width-tamano.Width)/2, (espacio.Height-tamano.Height)/2))
}
