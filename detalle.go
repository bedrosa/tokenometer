package main

// Ventana de detalle: uso por modelo y calendario con lo gastado cada día.

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"image/draw"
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

// Opciones del selector de la pestaña Modelos.
var periodos = []struct {
	nombre string
	dias   int
}{{"Hoy", 1}, {"7 días", 7}, {"30 días", 30}, {"6 meses", 183}, {"1 año", 365}}

// Columnas de la tabla de modelos: nombre, los cuatro tipos de tokens y coste.
var columnasModelos = rejilla{[]float32{180, 88, 142, 130, 80, 80}}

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

	detalle.SetContent(margen(4, 10, container.NewAppTabs(
		container.NewTabItem(espaciar(tr("Modelos")), container.NewVScroll(margen(12, 6, contenidoModelos))),
		container.NewTabItem(espaciar(tr("Calendario")), container.NewVScroll(margen(12, 6, contenidoCalendario))),
	)))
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
	selector := container.NewGridWithColumns(len(periodos))
	for _, p := range periodos {
		boton := widget.NewButton(espaciar(tr(p.nombre)), func() { elegirPeriodo(p.dias) })
		selector.Add(conBorde(boton, p.dias == periodo))
	}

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

func elegirPeriodo(dias int) {
	periodo = dias
	pintarModelos()
}

// Una fila por modelo, del más caro al más barato, y el total. La línea de celdas bajo cada
// modelo es su parte del coste: una celda, un 1 %.
func tablaModelos(herramienta, nombre string) fyne.CanvasObject {
	var filas []usoModelo
	var total uso
	for modelo, u := range modelosDesde(herramienta, haceDias(periodo)) {
		filas = append(filas, usoModelo{modelo, u, conPrecio(modelo)})
		total = total.mas(u)
	}
	slices.SortFunc(filas, masCaroPrimero)

	cabecera := []fyne.CanvasObject{texto(espaciar(nombre), colorTexto, 14, true)}
	for _, columna := range []string{"Entrada", "Escritura caché", "Lectura caché", "Salida", "Coste"} {
		t := etiqueta(tr(columna), colorTenue)
		t.Alignment = fyne.TextAlignTrailing
		cabecera = append(cabecera, t)
	}
	tabla := pila(6, container.New(columnasModelos, cabecera...), linea())
	if len(filas) == 0 {
		tabla.Add(texto(tr("Sin uso en este periodo."), colorTenue, 13, false))
		return panel(colorAcento, margen(12, 14, tabla))
	}
	for _, f := range filas {
		parte := 0.0
		if total.Dolares > 0 {
			parte = f.uso.Dolares / total.Dolares
		}
		tabla.Add(pila(-1,
			filaModelo(texto(nombreModelo(f.modelo), colorTexto, 13, false), f.uso, f.tienePrecio, colorTexto),
			container.New(rejilla{[]float32{640, 60}},
				margen(3, 0, nuevoMedidor(parte, colorAcento, 100, false, 8).lienzo),
				cifras(fmt.Sprintf("%.0f %%", 100*parte), colorTenue, 11.5))))
	}
	tabla.Add(filaModelo(etiqueta(tr("Total"), colorTexto), total, true, colorAcento))
	// Los días del periodo elegido, destacados dentro de un mes como mínimo.
	dias := max(periodo, 30)
	porDia := nuevaTira(herramienta, dias, periodo, 8, 42)
	tabla.Add(linea())
	tabla.Add(container.NewBorder(nil, nil,
		container.NewHBox(etiqueta(tr("Coste por día"), colorTexto), texto(fmt.Sprintf(tr("últimos %d días"), dias), colorTenue, 11.5, false)),
		texto(tr("máximo")+" "+formatoCoste(porDia.maximo), colorTenue, 11.5, false)))
	tabla.Add(porDia.lienzo)
	return panel(colorAcento, margen(12, 14, tabla))
}

func filaModelo(nombre fyne.CanvasObject, u uso, tienePrecio bool, colorCoste color.Color) fyne.CanvasObject {
	coste := formatoCoste(u.Dolares)
	if !tienePrecio {
		coste = "—" // modelo sin precio público: sus tokens se cuentan, su coste no
	}
	celdas := []fyne.CanvasObject{nombre}
	for _, n := range []int64{u.Entrada, u.Escritura, u.Lectura, u.Salida} {
		celdas = append(celdas, cifras(abreviar(n), colorTexto, 13))
	}
	return container.New(columnasModelos, append(celdas, cifras(coste, colorCoste, 13))...)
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
	if len(modelo) > 28 {
		return "…" + modelo[len(modelo)-27:] // que no pise la columna siguiente; el final es lo que lo distingue
	}
	return modelo
}

// ---- Pestaña Calendario ----

func pintarCalendario() {
	anterior := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), mesAnterior)
	if mesVisto.Format(formatoDia) <= primerDia() {
		anterior.Disable()
	}
	siguiente := widget.NewButtonWithIcon("", theme.NavigateNextIcon(), mesSiguiente)
	if mesVisto.AddDate(0, 1, 0).After(time.Now()) {
		siguiente.Disable()
	}
	titulo := texto(espaciar(tr(meses[mesVisto.Month()-1])+" "+fmt.Sprint(mesVisto.Year())), colorTexto, 14, true)
	titulo.Alignment = fyne.TextAlignCenter

	// Semanas de lunes a domingo.
	semana := container.NewGridWithColumns(7)
	for _, i := range []int{1, 2, 3, 4, 5, 6, 0} {
		t := etiqueta(tr(diasSemana[i]), colorTenue)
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
	cabecera := container.NewBorder(nil, nil,
		container.New(rejilla{[]float32{32, 190, 32}}, conBorde(anterior, false), titulo, conBorde(siguiente, false)),
		container.New(layout.NewCustomPaddedHBoxLayout(8*escala), etiqueta(tr("Total"), colorTenue), cifras(formatoCoste(total), colorAcento, 16)))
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
		hueco(4),
		panel(colorAcento, margen(12, 14, pila(6, semana,
			container.NewStack(container.NewGridWithColumns(7, celdas...), capaAviso)))),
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
	fecha, _ := time.ParseInLocation(formatoDia, dia, time.Local)
	titulo := fmt.Sprintf("%s %d %s %d", tr(diasSemana[fecha.Weekday()]), fecha.Day(), tr(meses[fecha.Month()-1]), fecha.Year())
	resumen := pila(6, etiqueta(titulo, colorTexto), linea())

	var filas []usoModelo
	for k, u := range usoDelDia(dia) {
		herramienta := "Claude"
		if k.Herramienta == "codex" {
			herramienta = "Codex"
		}
		filas = append(filas, usoModelo{herramienta + " · " + nombreModelo(k.Modelo), u, conPrecio(k.Modelo)})
	}
	if len(filas) == 0 {
		resumen.Add(texto(tr("Sin uso este día."), colorTenue, 13, false))
		return resumen
	}
	slices.SortFunc(filas, masCaroPrimero)
	tabla := container.New(rejilla{[]float32{230, 70, 70}})
	for _, f := range filas {
		coste := formatoCoste(f.uso.Dolares)
		if !f.tienePrecio {
			coste = "—" // modelo sin precio público: sus tokens se cuentan, su coste no
		}
		tabla.Add(texto(f.modelo, colorTexto, 13, false))
		tabla.Add(cifras(abreviar(f.uso.tokens()), colorTexto, 13))
		tabla.Add(cifras(coste, colorAcento, 13))
	}
	resumen.Add(tabla)
	return resumen
}

func mesAnterior() {
	mesVisto = mesVisto.AddDate(0, -1, 0)
	pintarCalendario()
}

func mesSiguiente() {
	mesVisto = mesVisto.AddDate(0, 1, 0)
	pintarCalendario()
}

// Un día del calendario: su número y un círculo, mayor cuanto más se gastó. Hoy lleva el marco y el
// número en el color de acento. Al pasar el ratón por encima se ve lo gastado ese día.
type casilla struct {
	widget.BaseWidget
	fecha     string
	fraccion  float64
	encima    bool // el ratón está en ella
	lienzo    *canvas.Raster
	contenido fyne.CanvasObject
}

func nuevaCasilla(fecha string, dia int, fraccion float64) *casilla {
	c := &casilla{fecha: fecha, fraccion: fraccion}
	c.lienzo = nuevoLienzo(c.dibujar)
	c.lienzo.SetMinSize(fyne.NewSize(64*escala, 70*escala))
	numeroDia := cifras(fmt.Sprint(dia), colorTenue, 12)
	if c.esHoy() {
		numeroDia.Color = colorAcento
	}
	c.contenido = container.NewStack(c.lienzo, margen(3, 6, pila(0, container.NewHBox(numeroDia))))
	c.ExtendBaseWidget(c)
	return c
}

func (c *casilla) esHoy() bool {
	return c.fecha == time.Now().Format(formatoDia)
}

// El círculo tiene un área proporcional a lo gastado: aro brillante, relleno que se aclara hacia él y resplandor por fuera.
func (c *casilla) dibujar(ancho, alto int) image.Image {
	imagen := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	fondo, borde := colorFondo, colorLinea
	if c.encima {
		fondo = mezclar(colorFondo, colorAcento, 0.15)
	}
	if c.esHoy() {
		borde = colorAcento
	}
	draw.Draw(imagen, imagen.Rect, image.NewUniform(borde), image.Point{}, draw.Src)
	draw.Draw(imagen, imagen.Rect.Inset(max(1, alto/60)), image.NewUniform(fondo), image.Point{}, draw.Src)

	if c.fraccion == 0 {
		return imagen
	}
	radio := 0.38 * float64(min(ancho, alto)) * math.Sqrt(c.fraccion)
	for y := range alto {
		for x := range ancho {
			lejos := math.Hypot(float64(x)+0.5-float64(ancho)/2, float64(y)+0.5-float64(alto)/2) / radio
			if lejos >= 1.25 {
				continue
			}
			c := mezclar(fondo, colorAcento, 0.25+0.4*lejos*lejos)
			if lejos > 1 {
				c = mezclar(fondo, colorAcento, 6*(1.25-lejos)*(1.25-lejos))
			}
			aro := max(0, 1.2-math.Abs(1-lejos)*radio) // de uno o dos píxeles
			imagen.SetRGBA(x, y, mezclar(c, mezclar(colorAcento, colorBlanco, 0.35), min(1, aro)))
		}
	}
	return imagen
}

func (c *casilla) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(c.contenido)
}

// Recuadro con lo gastado ese día, debajo de la casilla (encima si no cabe) y sin salirse por los lados.
func (c *casilla) MouseIn(_ *desktop.MouseEvent) {
	c.encima = true
	c.lienzo.Refresh()
	aviso := panel(colorAcento, margen(10, 14, resumenDia(c.fecha)))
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
	c.encima = false
	c.lienzo.Refresh()
	capaAviso.Objects = nil
	capaAviso.Refresh()
}
