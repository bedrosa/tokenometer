package main

// Piezas de la interfaz: paleta, paneles, medidores de celdas y la animación de entrada.
// Paneles y medidores se dibujan píxel a píxel para que celdas y líneas salgan nítidas a cualquier escala.

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

var (
	colorFondo  = color.RGBA{4, 6, 9, 255}
	colorPanel  = color.RGBA{10, 15, 21, 255}
	colorLinea  = color.RGBA{34, 47, 60, 255}
	colorTexto  = color.RGBA{230, 239, 245, 255}
	colorTenue  = color.RGBA{150, 171, 187, 255}
	colorAcento = color.RGBA{64, 208, 255, 255}
	colorAmbar  = color.RGBA{255, 166, 38, 255}
	colorRojo   = color.RGBA{255, 66, 66, 255}
	colorBlanco = color.RGBA{255, 255, 255, 255}
)

func colorDe(p float64) color.RGBA {
	if p >= 80 {
		return colorRojo // del 80 % al 100 %
	}
	if p >= 50 {
		return colorAmbar // del 50 % al 80 %
	}
	return colorAcento // hasta el 50 %
}

// De a (cantidad 0) a b (cantidad 1).
func mezclar(a, b color.RGBA, cantidad float64) color.RGBA {
	return color.RGBA{
		uint8(float64(a.R) + (float64(b.R)-float64(a.R))*cantidad),
		uint8(float64(a.G) + (float64(b.G)-float64(a.G))*cantidad),
		uint8(float64(a.B) + (float64(b.B)-float64(a.B))*cantidad),
		uint8(float64(a.A) + (float64(b.A)-float64(a.A))*cantidad),
	}
}

// ---- Textos ----

func texto(contenido string, c color.Color, tamano float32, negrita bool) *canvas.Text {
	t := canvas.NewText(contenido, c)
	t.TextSize = tamano * escala
	t.TextStyle.Bold = negrita
	return t
}

// Mayúsculas con las letras separadas por un espacio fino.
func espaciar(contenido string) string {
	return strings.Join(strings.Split(strings.ToUpper(contenido), ""), "\u200a")
}

func etiqueta(contenido string, c color.Color) *canvas.Text {
	return texto(espaciar(contenido), c, 11.5, true)
}

// Cifras de ancho fijo, alineadas a la derecha para que cuadren en columnas.
func cifras(contenido string, c color.Color, tamano float32) *canvas.Text {
	t := texto(contenido, c, tamano, false)
	t.TextStyle.Monospace = true
	t.Alignment = fyne.TextAlignTrailing
	return t
}

// ---- Distribución ----

func hueco(alto float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(0, alto*escala))
	return r
}

func linea() fyne.CanvasObject {
	r := canvas.NewRectangle(colorLinea)
	r.SetMinSize(fyne.NewSize(0, 1.3)) // 1 píxel con la escala 0,77
	return r
}

// Uno debajo de otro, con la separación indicada.
func pila(separacion float32, objetos ...fyne.CanvasObject) *fyne.Container {
	return container.New(layout.NewCustomPaddedVBoxLayout(separacion*escala), objetos...)
}

func margen(vertical, horizontal float32, objeto fyne.CanvasObject) *fyne.Container {
	v, h := vertical*escala, horizontal*escala
	return container.New(layout.NewCustomPaddedLayout(v, v, h, h), objeto)
}

// Botón con borde; el elegido entre varios, en el color de acento.
func conBorde(boton *widget.Button, elegido bool) fyne.CanvasObject {
	boton.Importance = widget.LowImportance // sin fondo propio
	fondo := canvas.NewRectangle(colorPanel)
	fondo.StrokeColor = colorLinea
	fondo.StrokeWidth = 1.3
	if elegido {
		fondo.FillColor = mezclar(colorPanel, colorAcento, 0.25)
		fondo.StrokeColor = colorAcento
	}
	return container.NewStack(fondo, boton)
}

// Tabla con el ancho de cada columna; si sobra sitio, crecen en proporción.
type rejilla struct {
	columnas []float32
}

func (r rejilla) ancho() float32 {
	var total float32
	for _, c := range r.columnas {
		total += c
	}
	return total
}

func (r rejilla) altoFila(objetos []fyne.CanvasObject, primero int) float32 {
	var alto float32
	for _, o := range objetos[primero:min(primero+len(r.columnas), len(objetos))] {
		alto = max(alto, o.MinSize().Height)
	}
	return alto
}

func (r rejilla) MinSize(objetos []fyne.CanvasObject) fyne.Size {
	var alto float32
	for i := 0; i < len(objetos); i += len(r.columnas) {
		alto += r.altoFila(objetos, i)
	}
	return fyne.NewSize(r.ancho()*escala, alto)
}

func (r rejilla) Layout(objetos []fyne.CanvasObject, tamano fyne.Size) {
	var y float32
	for i := 0; i < len(objetos); i += len(r.columnas) {
		var x float32
		alto := r.altoFila(objetos, i)
		for j, o := range objetos[i:min(i+len(r.columnas), len(objetos))] {
			ancho := r.columnas[j] * tamano.Width / r.ancho()
			o.Move(fyne.NewPos(x, y))
			o.Resize(fyne.NewSize(ancho, alto))
			x += ancho
		}
		y += alto
	}
}

// ---- Panel ----

// Fondo con dos esquinas cortadas y las otras dos marcadas con el color del borde.
type marco struct {
	borde  color.RGBA
	lienzo *canvas.Raster
}

func panel(borde color.RGBA, contenido fyne.CanvasObject) fyne.CanvasObject {
	m := &marco{borde: borde}
	m.lienzo = nuevoLienzo(m.dibujar)
	return container.NewStack(m.lienzo, contenido)
}

// Símbolos de Claude y de OpenAI, ya difuminados, para el fondo de cada panel.
//
//go:embed simbolos
var simbolos embed.FS

// Muy tenue, a la izquierda y de todo el alto del panel.
func simbolo(herramienta string) fyne.CanvasObject {
	nombre := "simbolos/" + herramienta + ".png"
	datos, _ := simbolos.ReadFile(nombre)
	imagen := canvas.NewImageFromResource(fyne.NewStaticResource(nombre, datos))
	imagen.FillMode = canvas.ImageFillContain
	imagen.Translucency = 0.82
	imagen.SetMinSize(fyne.NewSize(168*escala, 0))
	return container.NewBorder(nil, nil, imagen, nil)
}

func nuevoLienzo(dibujar func(ancho, alto int) image.Image) *canvas.Raster {
	r := canvas.NewRaster(dibujar)
	r.ScaleMode = canvas.ImageScalePixels // sin suavizar: ya se dibuja a su tamaño
	return r
}

func (m *marco) dibujar(ancho, alto int) image.Image {
	imagen := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	unidad := float64(ancho) / float64(m.lienzo.Size().Width) * float64(escala)
	grosor := max(1, math.Round(unidad))
	corte := 12 * unidad
	brazo := int(16 * unidad) // largo de las marcas de las esquinas
	for y := range alto {
		fondo := mezclar(colorPanel, m.borde, 0.06*(1-float64(y)/float64(alto))) // algo más claro arriba
		for x := range ancho {
			derecha, abajo := ancho-1-x, alto-1-y
			// Distancia al borde más cercano; negativa en las esquinas cortadas.
			distancia := min(float64(min(x, y, derecha, abajo)),
				(float64(derecha+y)-corte)/math.Sqrt2, (float64(x+abajo)-corte)/math.Sqrt2)
			if distancia <= -1 {
				continue
			}
			c := fondo
			if distancia < grosor {
				raya := colorLinea
				if max(x, y) < brazo || max(derecha, abajo) < brazo {
					raya = m.borde
				}
				c = mezclar(c, raya, min(1, grosor-distancia))
			}
			imagen.SetRGBA(x, y, mezclar(color.RGBA{}, c, min(1, 1+distancia)))
		}
	}
	return imagen
}

// ---- Medidores ----

// Barra de celdas: encendidas hasta la fracción, con resplandor y la última más brillante.
type medidor struct {
	fraccion float64
	color    color.RGBA
	celdas   int
	zonas    bool    // las celdas apagadas insinúan el color de su nivel
	ritmo    float64 // parte del tiempo que ya ha pasado, marcada con una raya; 0 = sin raya
	lienzo   *canvas.Raster
}

func nuevoMedidor(fraccion float64, c color.RGBA, celdas int, zonas bool, alto float32) *medidor {
	m := &medidor{fraccion: fraccion, color: c, celdas: celdas, zonas: zonas}
	m.lienzo = nuevoLienzo(m.dibujar)
	m.lienzo.SetMinSize(fyne.NewSize(0, alto*escala))
	return m
}

func (m *medidor) dibujar(ancho, alto int) image.Image {
	imagen := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	// El número de celdas se ajusta para que todas midan casi lo mismo en píxeles.
	paso := max(2, math.Round(float64(ancho)/float64(m.celdas)))
	celdas := int(math.Round(float64(ancho) / paso))
	separacion := max(1, int(paso/4))
	halo := alto / 4 // sitio del resplandor, encima y debajo de las celdas
	encendidas := int(math.Ceil(m.fraccion * float64(celdas)))

	if encendidas > 0 {
		m.dibujarHalo(imagen, encendidas*ancho/celdas-separacion, halo)
	}
	for i := range celdas {
		celda := image.Rect(i*ancho/celdas, halo, (i+1)*ancho/celdas-separacion, alto-halo)
		c := mezclar(colorPanel, colorLinea, 0.8)
		if m.zonas {
			c = mezclar(colorPanel, colorDe(100*float64(i)/float64(celdas)), 0.17)
		}
		if encendidas > 0 {
			reflejo := max(0, 1-float64(i-encendidas+1)/5) // el resplandor alcanza a las primeras apagadas
			c = mezclar(c, m.color, 0.4*reflejo*reflejo)
		}
		if i < encendidas {
			c = mezclar(colorPanel, m.color, 0.45+0.5*float64(i+1)/float64(encendidas))
		}
		if i == encendidas-1 {
			c = mezclar(m.color, colorBlanco, 0.65)
			celda.Min.Y -= halo / 2
			celda.Max.Y += halo / 2
		}
		draw.Draw(imagen, celda, image.NewUniform(c), image.Point{}, draw.Src)
	}
	if m.ritmo > 0 {
		x := int(math.Ceil(m.ritmo*float64(celdas))) * ancho / celdas // en el hueco entre dos celdas
		draw.Draw(imagen, image.Rect(x-separacion, 0, x, alto), image.NewUniform(colorTexto), image.Point{}, draw.Src)
	}
	return imagen
}

// Resplandor alrededor de las celdas encendidas, más fuerte junto a la última.
func (m *medidor) dibujarHalo(imagen *image.RGBA, fin, halo int) {
	ancho, alto := imagen.Rect.Dx(), imagen.Rect.Dy()
	centro, radio := float64(alto)/2, float64(alto)
	for y := range alto {
		fuera := float64(max(halo-y, y-(alto-1-halo), 0)) / float64(halo+1)
		for x := range ancho {
			fuerza := 0.0
			if x < fin {
				fuerza = 0.3 * (1 - fuera) * (1 - fuera) * float64(x) / float64(fin)
			}
			cerca := max(0, 1-math.Hypot(float64(x-fin), float64(y)-centro)/radio)
			fuerza = min(1, fuerza+0.5*cerca*cerca*(1-fuera))
			imagen.SetRGBA(x, y, mezclar(color.RGBA{}, m.color, fuerza))
		}
	}
}

// Gasto de los últimos días: una columna de celdas por día, hoy la última y más brillante.
type tira struct {
	valores []float64
	maximo  float64
	periodo int // cuántos de los últimos días van destacados
	filas   int
	avance  float64 // lo que lleva subido en la animación de entrada, de 0 a 1
	lienzo  *canvas.Raster
}

func nuevaTira(herramienta string, dias, periodo, filas int, alto float32) *tira {
	porDia := map[string]float64{}
	for k, u := range historial {
		if k.Herramienta == herramienta {
			porDia[k.Dia] += u.Dolares
		}
	}
	t := &tira{periodo: periodo, filas: filas, avance: 1}
	for i := dias; i > 0; i-- {
		valor := porDia[haceDias(i)]
		t.valores = append(t.valores, valor)
		t.maximo = max(t.maximo, valor)
	}
	t.lienzo = nuevoLienzo(t.dibujar)
	t.lienzo.SetMinSize(fyne.NewSize(0, alto*escala))
	return t
}

func (t *tira) dibujar(ancho, alto int) image.Image {
	imagen := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	dias := len(t.valores)
	fila := max(2, alto/t.filas)
	separacion := max(1, fila/4)
	entreDias := min(separacion, ancho/dias/3) // con muchos días las columnas van pegadas
	for i, v := range t.valores {
		encendidas := 0
		if v > 0 {
			encendidas = int(math.Ceil(float64(t.filas) * v / t.maximo * t.avance))
		}
		encendida := mezclar(colorPanel, colorAcento, 0.65)
		if i < dias-t.periodo {
			encendida = mezclar(colorPanel, colorAcento, 0.28)
		}
		if i == dias-1 {
			encendida = mezclar(colorAcento, colorBlanco, 0.6)
		}
		for f := range t.filas {
			c := mezclar(colorPanel, colorLinea, 0.6)
			if f < encendidas {
				c = encendida
			}
			suelo := alto - f*fila
			celda := image.Rect(i*ancho/dias, suelo-fila+separacion, (i+1)*ancho/dias-entreDias, suelo)
			draw.Draw(imagen, celda, image.NewUniform(c), image.Point{}, draw.Src)
		}
	}
	return imagen
}

// ---- Animación de entrada ----

// Porcentaje de un cupo: su cifra y su barra, que suben juntas.
type indicador struct {
	porcentaje float64
	estimado   bool
	cifra      *canvas.Text
	barra      *medidor
}

var (
	indicadores []*indicador // los de la ventana; vista() los renueva
	tiras       []*tira
	entrada     *fyne.Animation
)

// Los medidores suben desde cero hasta su valor y ahí se paran: después no se vuelve a dibujar nada.
func animar() {
	if entrada != nil {
		entrada.Stop()
	}
	entrada = fyne.NewAnimation(800*time.Millisecond, avanzar)
	entrada.Curve = fyne.AnimationEaseOut
	avanzar(0)
	entrada.Start()
}

func avanzar(avance float32) {
	for _, i := range indicadores {
		i.mostrar(float64(avance))
	}
	for _, t := range tiras {
		t.avance = float64(avance)
		t.lienzo.Refresh()
	}
}

// Redondea hacia arriba, como /usage. El color es el del nivel por el que va pasando.
func (i *indicador) mostrar(avance float64) {
	valor := math.Ceil(i.porcentaje * avance)
	i.cifra.Text = fmt.Sprintf("%.0f", valor)
	if i.estimado {
		i.cifra.Text = "≈" + i.cifra.Text
	}
	i.cifra.Color = colorDe(valor)
	i.cifra.Refresh()
	i.barra.fraccion = i.porcentaje * avance / 100
	i.barra.color = colorDe(valor)
	i.barra.lienzo.Refresh()
}
