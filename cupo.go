package main

// Cupo de Claude. Claude Code solo guarda el porcentaje cuando lo consulta (al escribir /usage), no con
// cada uso. Entre consultas se calcula con lo gastado en este equipo: un punto del cupo cuesta siempre
// más o menos lo mismo a precio de API, y ese coste se aprende de las propias consultas.

import (
	"cmp"
	"slices"
	"time"
)

type gasto struct {
	cuando    time.Time
	dolares   float64
	conPrecio bool // falso si el modelo es más nuevo que la tabla de precios
}

var gastosClaude []gasto // los de los últimos 8 días, por orden

func anotarGastoClaude(marca, modelo string, dolares float64) {
	cuando, _ := time.Parse(time.RFC3339, marca)
	if time.Since(cuando) < 8*24*time.Hour {
		gastosClaude = append(gastosClaude, gasto{cuando, dolares, conPrecio(modelo)})
	}
}

func ordenarGastosClaude() {
	slices.SortFunc(gastosClaude, func(a, b gasto) int { return a.cuando.Compare(b.cuando) })
}

// Lo gastado en un intervalo y si se sabe entero: no, si empieza antes de lo guardado o usa modelos sin precio.
func gastadoClaude(desde, hasta time.Time) (total float64, completo bool) {
	completo = time.Since(desde) < 8*24*time.Hour
	for _, g := range gastosClaude {
		if !g.cuando.Before(desde) && g.cuando.Before(hasta) {
			total += g.dolares
			completo = completo && g.conPrecio
		}
	}
	return total, completo
}

func cupoClaude(nombre string, v *ventanaClaude, duracion time.Duration) cupo {
	if v == nil {
		return cupo{}
	}
	ahora := time.Now()
	leido := cmp.Or(v.Preciso, v.Porcentaje)
	reinicio, err := time.Parse(time.RFC3339, v.Reinicio)
	if err != nil {
		reinicio = fechaCupoClaude // al consultarlo no había ninguna ventana empezada
	}
	punto := costePunto(nombre, leido, reinicio, duracion)

	// La ventana consultada sigue abierta: lo leído más lo gastado desde entonces.
	if ahora.Before(reinicio) {
		nuevo, completo := gastadoClaude(fechaCupoClaude, ahora)
		if nuevo == 0 || punto == 0 || !completo {
			return cupo{porcentaje: leido, reinicio: reinicio}
		}
		return cupo{porcentaje: leido + nuevo/punto, reinicio: reinicio, estimado: true}
	}

	// Ya se reinició: lo gastado en la ventana de ahora.
	inicio := reinicio.Add(ahora.Sub(reinicio).Truncate(duracion)) // la semanal se reinicia siempre a la misma hora
	if duracion == 5*time.Hour {
		inicio = inicioCincoHoras(reinicio)
	}
	fin := inicio.Add(duracion)
	gastado, completo := gastadoClaude(inicio, ahora)
	if gastado == 0 && completo || ahora.After(fin) {
		return cupo{reinicio: reinicio} // sin uso desde el reinicio: 0 %
	}
	if punto == 0 || !completo {
		return cupo{reinicio: reinicio, sinCalcular: true}
	}
	return cupo{porcentaje: gastado / punto, reinicio: fin, estimado: true}
}

// La ventana de 5 horas empieza con el primer mensaje después de que acabe la anterior.
func inicioCincoHoras(reinicio time.Time) time.Time {
	inicio, fin := reinicio, reinicio
	for _, g := range gastosClaude {
		if !g.cuando.Before(fin) {
			inicio = g.cuando.Truncate(10 * time.Minute)
			fin = inicio.Add(5 * time.Hour)
		}
	}
	return inicio
}

// Dólares de API que cuesta un punto del cupo: lo gastado entre dos consultas de la misma ventana entre lo
// que subió el porcentaje. La de 5 horas se mide también desde que empezó; la semanal no, porque parte pudo
// gastarse en otro equipo. Eso sube el porcentaje sin que aquí conste el gasto y abarata el punto, así que
// en cada consulta puede bajar como mucho a la mitad.
func costePunto(nombre string, leido float64, reinicio time.Time, duracion time.Duration) float64 {
	p := aplicacion.Preferences()
	punto := p.Float(nombre + ".punto")
	if cupoDeTerminal {
		return punto // llega con cada respuesta: subidas demasiado pequeñas para medir
	}
	desde, anterior := reinicio.Add(-duracion), 0.0
	if p.Float(nombre+".reinicio") == float64(reinicio.Unix()) {
		desde, anterior = time.UnixMilli(int64(p.Float(nombre+".consulta"))), p.Float(nombre+".leido")
	} else if duracion > 5*time.Hour {
		desde, anterior = fechaCupoClaude, leido // primera consulta de la semana: solo sirve de partida
	}
	gastado, completo := gastadoClaude(desde, fechaCupoClaude)
	subida := leido - anterior
	if gastado > 0 && subida < 2 {
		return punto // muy poca subida para medirlo: se espera a la siguiente consulta
	}
	if gastado > 0 && completo {
		punto = max(gastado/subida, punto/2)
		p.SetFloat(nombre+".punto", punto)
	}
	p.SetFloat(nombre+".reinicio", float64(reinicio.Unix()))
	p.SetFloat(nombre+".consulta", float64(fechaCupoClaude.UnixMilli()))
	p.SetFloat(nombre+".leido", leido)
	return punto
}
