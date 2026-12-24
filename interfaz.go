package main

// Piezas de dibujo de la ventana: una esfera por herramienta, como la de un instrumento.
// Lleva dos arcos: el de fuera, continuo, es el cupo semanal y el de dentro, de láminas, el de 5 horas,
// con su porcentaje en el núcleo. Los dos empiezan abajo, donde está su nombre, y acaban a la derecha,
// donde estaría el 100 %.

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Medidas de un instrumento, sin aplicar escala.
const (
	anchoInstrumento = 364
	ladoEsfera       = 184
	radioSemanal     = 75
	radioCinco       = 53
	radioNucleo      = 41
	radioPlaca       = 80
	giro             = 1.5 * math.Pi // lo que recorre un arco al 100 %: tres cuartos de vuelta
)

type esfera struct {
	cinco, semanal           cupo
	avance                   float64 // de 0 a 1 mientras se anima; 1 es el dibujo final
	fondo                    *canvas.Raster
	cifraCinco, cifraSemanal *canvas.Text
}

var (
	esferas  []*esfera // las de la ventana
	arranque *fyne.Animation
)

// Los arcos suben desde cero y los números cuentan hasta su valor. Dura menos de un segundo y no se repite.
func animar() {
	if arranque != nil {
		arranque.Stop()
	}
	moverEsferas(0)
	arranque = fyne.NewAnimation(850*time.Millisecond, moverEsferas)
	arranque.Curve = fyne.AnimationEaseOut
	arranque.Start()
}

func moverEsferas(avance float32) {
	for _, e := range esferas {
		e.avance = float64(avance)
		e.cifraCinco.Text = cifra(e.cinco, e.avance)
		e.cifraSemanal.Text = cifraSemanal(e.semanal, e.avance)
		e.fondo.Refresh()
		e.cifraCinco.Refresh()
		e.cifraSemanal.Refresh()
	}
}

// Una herramienta: su esfera a la izquierda y, a la derecha, el nombre, los tokens y los reinicios.
func instrumento(nombre, herramienta string, fecha time.Time, cinco, semanal cupo) fyne.CanvasObject {
	claro := theme.Color(theme.ColorNameForeground)
	e := &esfera{cinco: cinco, semanal: semanal, avance: 1}
	e.fondo = canvas.NewRaster(e.dibujar)
	e.cifraCinco = texto(cifra(cinco, 1), claro, 40, false)
	e.cifraCinco.Alignment = fyne.TextAlignCenter
	e.cifraSemanal = texto(cifraSemanal(semanal, 1), colorCupo(semanal), 20, true)
	esferas = append(esferas, e)

	aproximado, signo, usado := "", "", ""
	if cinco.conocido() {
		signo, usado = "%", tr("usado")
	} else {
		e.cifraCinco.Color = colorCupo(cinco)
	}
	if cinco.estimado {
		aproximado = "≈"
	}
	if cinco.actual() > 99 {
		e.cifraCinco.TextSize = 29 * escala // para que quepan tres cifras
	}
	centro := container.New(layout.NewCustomPaddedHBoxLayout(1*escala),
		container.NewCenter(texto(aproximado, colorCupo(cinco), 16, true)),
		sitioFijo(e.cifraCinco),
		container.NewCenter(texto(signo, colorCupo(cinco), 15, true)))
	return container.New(distribucion{},
		e.fondo,
		centro,
		texto(strings.ToUpper(tr("5 horas")), claro, 11, false),
		texto(usado, claro, 11, false),
		titulo(nombre, fecha, cinco.estimado || semanal.estimado),
		consumo(herramienta, semanal),
		lectura(tr("5 horas"), cinco),
		lectura(tr("Semanal"), semanal, sitioFijo(e.cifraSemanal)),
	)
}

// Reserva el ancho del valor final: lo de alrededor no se mueve mientras el número cuenta.
func sitioFijo(t *canvas.Text) fyne.CanvasObject {
	return container.NewGridWrap(t.MinSize(), t)
}

// Prolonga un arco hacia la derecha: su nombre, el valor si no está en el centro de la esfera y el reinicio.
func lectura(nombre string, c cupo, valor ...fyne.CanvasObject) fyne.CanvasObject {
	izquierda := container.NewHBox(texto(strings.ToUpper(nombre), theme.Color(theme.ColorNameForeground), 11, true))
	izquierda.Objects = append(izquierda.Objects, valor...)
	linea := canvas.NewHorizontalGradient(conAlfa(colorCupo(c), 170), conAlfa(colorCupo(c), 20))
	linea.SetMinSize(fyne.NewSize(0, 1))
	return container.NewBorder(nil, nil, izquierda, texto(describir(c), theme.Color(theme.ColorNamePlaceHolder), 12, false),
		container.NewVBox(layout.NewSpacer(), linea, layout.NewSpacer()))
}

func conAlfa(c color.NRGBA, alfa uint8) color.NRGBA {
	c.A = alfa
	return c
}

// Coloca las piezas en el orden en que las añade instrumento(). Cada lectura queda a la altura del
// comienzo de su arco.
type distribucion struct{}

func (distribucion) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(anchoInstrumento*escala, ladoEsfera*escala)
}

func (distribucion) Layout(objetos []fyne.CanvasObject, tamano fyne.Size) {
	centro := ladoEsfera / 2 * escala
	objetos[0].Resize(fyne.NewSquareSize(ladoEsfera * escala))
	for i, altura := range []float32{0, -25, 25} { // número, "5 horas" y "usado"
		pieza := objetos[1+i]
		pieza.Resize(pieza.MinSize())
		pieza.Move(fyne.NewPos(centro-pieza.MinSize().Width/2, centro+altura*escala-pieza.MinSize().Height/2))
	}
	for i, altura := range []float32{8, 62} { // nombre y consumo
		pieza := objetos[4+i]
		pieza.Move(fyne.NewPos((ladoEsfera+3)*escala, altura*escala))
		pieza.Resize(fyne.NewSize(tamano.Width-(ladoEsfera+3)*escala, pieza.MinSize().Height))
	}
	for i, radio := range []float32{radioCinco, radioSemanal} {
		fila := objetos[6+i]
		alto := fila.MinSize().Height
		fila.Move(fyne.NewPos(centro+12*escala, centro+radio*escala-alto/2))
		fila.Resize(fyne.NewSize(tamano.Width-centro-12*escala, alto))
	}
}

// Porcentaje hacia arriba, como en /usage.
func cifra(c cupo, avance float64) string {
	if !c.conocido() {
		return "—"
	}
	return fmt.Sprintf("%.0f", math.Ceil(c.actual()*avance))
}

func cifraSemanal(c cupo, avance float64) string {
	if !c.conocido() {
		return "—"
	}
	if c.estimado {
		return "≈" + cifra(c, avance) + "%"
	}
	return cifra(c, avance) + "%"
}

func (c cupo) conocido() bool {
	return !c.reinicio.IsZero() && !c.sinCalcular
}

func colorCupo(c cupo) color.NRGBA {
	if !c.conocido() {
		return paleta[theme.ColorNameDisabled]
	}
	return colorDe(math.Ceil(c.actual())) // el del número que se ve
}

// ---- Dibujo de la esfera ----

// Luz de un punto: rojo, verde y azul, que se van sumando.
type luz [3]float64

func (l *luz) sumar(c color.NRGBA, cantidad float64) {
	l[0] += float64(c.R) * cantidad
	l[1] += float64(c.G) * cantidad
	l[2] += float64(c.B) * cantidad
}

// Un arco de la esfera, con lo que lleva lleno en este momento de la animación.
type arco struct {
	radio, grosor    float64
	laminas          float64 // en cuántas piezas está cortado; 0 si es continuo
	lleno            float64 // de 0 a 1
	cabezaX, cabezaY float64 // donde acaba la parte llena
	conocido         bool    // sin dato solo se ve el carril
	tono             color.NRGBA
}

func nuevoArco(c cupo, avance, radio, grosor, laminas float64) arco {
	lleno := c.actual() / 100 * avance
	x, y := puntoArco(radio, lleno)
	return arco{radio, grosor, laminas, lleno, x, y, c.conocido(), colorCupo(c)}
}

func (e *esfera) dibujar(ancho, alto int) image.Image {
	semanal := nuevoArco(e.semanal, e.avance, radioSemanal, 5, 0)
	cinco := nuevoArco(e.cinco, e.avance, radioCinco, 13, 40)
	imagen := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	pixel := ladoEsfera / float64(ancho) // lo que mide un píxel
	for j := 0; j < alto; j++ {
		for i := 0; i < ancho; i++ {
			x := (float64(i)+0.5)*pixel - ladoEsfera/2
			y := (float64(j)+0.5)*pixel - ladoEsfera/2
			l := luzEn(x, y, pixel, semanal, cinco)
			// Tan opaco como luminoso: donde no hay luz se ve el fondo de la ventana.
			imagen.SetRGBA(i, j, color.RGBA{uint8(min(l[0], 255)), uint8(min(l[1], 255)), uint8(min(l[2], 255)),
				uint8(min(max(l[0], l[1], l[2]), 255))})
		}
	}
	return imagen
}

var (
	azulado = color.NRGBA{120, 165, 220, 255}
	blanco  = color.NRGBA{255, 255, 255, 255}
)

// La luz de un punto de la esfera, medido desde su centro.
func luzEn(x, y, pixel float64, semanal, cinco arco) luz {
	var l luz
	radio := math.Hypot(x, y)
	if radio > ladoEsfera/2 {
		return l
	}
	// Parte del recorrido: 0 abajo, 1 a la derecha. En el hueco entre los dos, negativa cerca del comienzo.
	recorrido := math.Atan2(-x, y) / giro
	if recorrido < -1.0/6 {
		recorrido += 4.0 / 3
	}

	// Placa sobre la que van los arcos, con la luz desde arriba.
	l.sumar(azulado, (0.05-0.045*y/radioPlaca)*cobertura(radioPlaca-radio, pixel))
	// Núcleo: el borde arde con el color del cupo de 5 horas y su luz cae hacia el centro.
	if cinco.conocido && radio < radioNucleo {
		l.sumar(cinco.tono, 0.5*resplandor(radioNucleo-radio, 7))
	}
	l.sumar(cinco.tono, 0.8*resplandor(radio-radioNucleo, 1.1))

	marcas(&l, radio, recorrido, pixel, semanal)
	semanal.iluminar(&l, x, y, radio, recorrido, pixel)
	cinco.iluminar(&l, x, y, radio, recorrido, pixel)
	return l
}

// Escala exterior, como la de un cuentavueltas: una marca cada 2 % y otra más larga cada 10 %, del color
// de su nivel. Las que ya ha pasado el arco semanal están encendidas.
func marcas(l *luz, radio, recorrido, pixel float64, semanal arco) {
	n := math.Round(recorrido * 50)
	if radio < radioPlaca || n < 0 || n > 50 {
		return
	}
	lado := math.Abs(recorrido*50-n) / 50 * giro * radio // distancia a la marca más cercana
	fuerza, largo := 0.4, 3.0
	if math.Mod(n, 5) == 0 {
		fuerza, largo = 0.7, 6.0
	}
	if semanal.conocido && n <= semanal.lleno*50 {
		fuerza += 0.3
	}
	l.sumar(colorDe(n*2), fuerza*cobertura(0.55-lado, pixel)*cobertura(largo/2-math.Abs(radio-82-largo/2), pixel))
}

// El carril apagado, la parte llena con su resplandor, más viva hacia el final, y la cabeza brillante.
func (a arco) iluminar(l *luz, x, y, radio, recorrido, pixel float64) {
	corte := 1.0
	if a.laminas > 0 {
		n := recorrido * a.laminas
		corte = cobertura(math.Abs(n-math.Round(n))/a.laminas*giro*radio-0.6, pixel)
		if recorrido < 0 || recorrido > 1 {
			corte = 0
		}
	}
	carril := corte * cobertura(a.grosor/2-distanciaArco(x, y, radio, recorrido, a.radio, 1), pixel)
	if !a.conocido {
		l.sumar(azulado, 0.16*carril)
		return
	}
	distancia := distanciaArco(x, y, radio, recorrido, a.radio, a.lleno)
	relleno := corte * cobertura(a.grosor/2-distancia, pixel)
	if a.laminas > 0 && recorrido > a.lleno {
		relleno = 0 // las láminas acaban en la aguja, sin punta redonda
	}
	brillo := 0.45
	if a.lleno > 0 {
		brillo += 0.55 * max(0, min(recorrido/a.lleno, 1))
	}
	l.sumar(azulado, 0.16*(1-relleno)*carril)
	l.sumar(a.tono, brillo*(0.75*relleno+0.3*resplandor(distancia, a.grosor/2+4)))

	cabeza := math.Hypot(x-a.cabezaX, y-a.cabezaY)
	l.sumar(a.tono, 0.6*resplandor(cabeza, 9))
	if a.laminas == 0 {
		l.sumar(blanco, cobertura(3-cabeza, pixel))
		return
	}
	// En el arco de láminas la cabeza es una aguja que lo cruza.
	lado := math.Abs(recorrido-a.lleno) * giro * radio
	l.sumar(blanco, cobertura(1.3-lado, pixel)*cobertura(a.grosor/2+2-math.Abs(radio-a.radio), pixel))
}

// Distancia de un punto a la línea central de un arco que llega hasta esa parte del recorrido.
func distanciaArco(x, y, radio, recorrido, radioArco, hasta float64) float64 {
	if recorrido >= 0 && recorrido <= hasta {
		return math.Abs(radio - radioArco)
	}
	extremoX, extremoY := puntoArco(radioArco, max(0, min(recorrido, hasta)))
	return math.Hypot(x-extremoX, y-extremoY)
}

func puntoArco(radio, recorrido float64) (x, y float64) {
	seno, coseno := math.Sincos(recorrido * giro)
	return -radio * seno, radio * coseno
}

// Luz que llega a esa distancia: 1 en el centro y casi nada a dos veces el alcance.
func resplandor(distancia, alcance float64) float64 {
	d := distancia / alcance
	return math.Exp(-d * d)
}

// Parte de un píxel que queda dentro de una forma: así los bordes salen suaves.
func cobertura(dentro, pixel float64) float64 {
	return max(0, min(dentro/pixel+0.5, 1))
}

// Fondo de las dos ventanas: azul muy oscuro que se apaga hacia abajo.
func conFondo(contenido fyne.CanvasObject) fyne.CanvasObject {
	return container.NewStack(canvas.NewVerticalGradient(color.NRGBA{14, 23, 42, 255}, paleta[theme.ColorNameBackground]), contenido)
}

// ---- Ventana de detalle ----

// Botón de un periodo; el elegido, con el borde y el fondo iluminados.
func botonPeriodo(p plazo) fyne.CanvasObject {
	boton := widget.NewButton(tr(p.nombre), func() { elegirPeriodo(p) })
	boton.Importance = widget.LowImportance
	if p != periodo {
		return boton
	}
	resalte := canvas.NewRectangle(conAlfa(paleta[theme.ColorNamePrimary], 45))
	resalte.CornerRadius = theme.InputRadiusSize()
	resalte.StrokeColor = paleta[theme.ColorNamePrimary]
	resalte.StrokeWidth = 1
	return container.NewStack(resalte, boton)
}

// Panel con el borde fino en el que va cada tabla.
func panel(contenido fyne.CanvasObject) fyne.CanvasObject {
	fondo := canvas.NewRectangle(conAlfa(azulado, 14))
	fondo.CornerRadius = 10 * escala
	fondo.StrokeColor = conAlfa(azulado, 45)
	fondo.StrokeWidth = 1
	return container.NewStack(fondo, container.New(layout.NewCustomPaddedLayout(10*escala, 12*escala, 16*escala, 16*escala), contenido))
}

// Parte de arriba de cada pestaña: los controles y, a la derecha, el coste total de lo que se ve.
func encabezado(controles fyne.CanvasObject, dolares float64) fyne.CanvasObject {
	total := container.NewHBox(
		container.NewCenter(texto(strings.ToUpper(tr("Total")), theme.Color(theme.ColorNamePlaceHolder), 11, false)),
		texto(formatoCoste(dolares), theme.Color(theme.ColorNameForeground), 30, false))
	return container.NewBorder(nil, nil, container.NewCenter(controles), total)
}

// Columnas de la tabla: la del nombre, más ancha, y las de números, iguales.
type columnas struct{}

func (columnas) MinSize(objetos []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objetos[0].MinSize().Height)
}

func (columnas) Layout(objetos []fyne.CanvasObject, tamano fyne.Size) {
	ancho := tamano.Width * 0.74 / float32(len(objetos)-1)
	objetos[0].Resize(fyne.NewSize(tamano.Width*0.26, tamano.Height))
	for i, o := range objetos[1:] {
		o.Move(fyne.NewPos(tamano.Width*0.26+ancho*float32(i), 0))
		o.Resize(fyne.NewSize(ancho, tamano.Height))
	}
}

// Raya bajo un modelo, iluminada según su parte del coste total.
func barra(parte float64) fyne.CanvasObject {
	claro := paleta[theme.ColorNamePrimary]
	return container.New(proporcion{float32(parte)},
		canvas.NewRectangle(theme.Color(theme.ColorNameSeparator)),
		canvas.NewHorizontalGradient(conAlfa(claro, 30), claro),
		canvas.NewCircle(color.White))
}

type proporcion struct {
	parte float32
}

func (proporcion) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, 5*escala)
}

func (p proporcion) Layout(objetos []fyne.CanvasObject, tamano fyne.Size) {
	lleno := tamano.Width * p.parte
	objetos[0].Resize(fyne.NewSize(tamano.Width, 1))
	objetos[0].Move(fyne.NewPos(0, tamano.Height/2))
	objetos[1].Resize(fyne.NewSize(lleno, 2*escala))
	objetos[1].Move(fyne.NewPos(0, tamano.Height/2-1*escala))
	if lleno >= tamano.Height {
		objetos[2].Resize(fyne.NewSquareSize(tamano.Height))
		objetos[2].Move(fyne.NewPos(lleno-tamano.Height, 0))
	}
}
