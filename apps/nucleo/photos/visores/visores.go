// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package visores dibuja y cuenta los tonos y los colores de una foto, como los aparatos de un estudio
// de vídeo: la forma de onda, el desfile, el vectorscopio, las frecuencias que tiene y el histograma. La
// web dibuja con él por `photos.visor`, y cuenta igual en `editor/histograma.ts`.
package visores

import (
	"image"
	"image/color"
	"math"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// Los que se dibujan.
const (
	// Onda y Desfile son, de izquierda a derecha, los tonos de cada columna de la foto, con lo más claro
	// arriba: el rojo, el verde y el azul encima unos de otros, o uno detrás de otro.
	Onda    = "onda"
	Desfile = "desfile"
	// Intensidad es lo mismo de la luz.
	Intensidad = "intensidad"
	// Vector es hacia dónde tiran los colores, y cuánto: el gris, en el centro.
	Vector = "vector"
	// Densidad es cuánta fuerza tiene cada frecuencia, de lo más grande a lo más fino.
	Densidad = "densidad"
)

const (
	// Alto es el de todos, un punto por tono; Ancho, el de los apaisados. El vectorscopio es cuadrado.
	Alto  = 256
	Ancho = 512
	// MaxGanancia es lo más que se aviva un visor.
	MaxGanancia = 8

	mudo  = 0.18 // lo que se ven las rayas de detrás
	poco  = 0.25 // y un punto con un solo píxel de la foto
	colmo = 0.03 // con esta parte de los píxeles de su columna, un punto se ve del todo

	ladoDeDensidad, cuadrosDeDensidad = 256, 4
	// decibelios son los que caben a lo alto: menos que eso es el redondeo a ocho bits.
	decibelios = 100
)

// Fondo es el de todos.
var Fondo = color.NRGBA{R: 18, G: 18, B: 20, A: 255}

type rgb = [3]float64

// Vale dice si hay un visor que se llame así.
func Vale(cual string) bool {
	switch cual {
	case Onda, Desfile, Intensidad, Vector, Densidad:
		return true
	}
	return false
}

// Dibujar mira una foto: solo lo que coja `coge`, si no es nil, que puede ser de otro tamaño. La ganancia
// aviva los puntos.
func Dibujar(foto *image.NRGBA, coge *image.Alpha, cual string, ganancia float64) *image.NRGBA {
	switch cual {
	case Vector:
		p := nueva(Alto)
		recorrer(foto, coge, func(_ float64, c rgb) {
			cb, cr := cromas(c)
			// Un punto apagado se ve igual que uno vivo del mismo color.
			p.poner(int((0.5+cb)*Alto), int((0.5-cr)*Alto), entre(c, max(1, c[0], c[1], c[2])))
		})
		return p.sobre(detrasDelVector(), Alto, ganancia)
	case Densidad:
		return deDensidad(foto, coge, ganancia)
	}
	p, columnas := nueva(Ancho), Ancho
	if cual == Desfile {
		columnas /= 3
	}
	recorrer(foto, coge, func(x float64, c rgb) {
		if cual == Intensidad {
			p.poner(int(x*Ancho), Alto-1-nivelDeLuz(c), rgb{1, 1, 1})
			return
		}
		for i, v := range c {
			de := 0
			if cual == Desfile {
				de = i * Ancho / 3
			}
			var tinta rgb
			tinta[i] = 1
			p.poner(de+int(x*float64(columnas)), Alto-1-int(v), tinta)
		}
	})
	return p.sobre(detrasDeLaOnda(cual == Desfile), columnas, ganancia)
}

// recorrer pasa por los píxeles que cuentan: a qué parte del ancho están, y su color de 0 a 255.
func recorrer(foto *image.NRGBA, coge *image.Alpha, hacer func(x float64, c rgb)) {
	mide := foto.Rect.Size()
	for y := range mide.Y {
		fila := foto.Pix[y*foto.Stride:][:4*mide.X]
		var suya []uint8
		if coge != nil {
			suya = coge.Pix[y*coge.Rect.Dy()/mide.Y*coge.Stride:][:coge.Rect.Dx()]
		}
		for x := range mide.X {
			p := fila[4*x:][:4]
			if p[3] == 0 || coge != nil && suya[x*len(suya)/mide.X] < 128 {
				continue
			}
			hacer(float64(x)/float64(mide.X), rgb{float64(p[0]), float64(p[1]), float64(p[2])})
		}
	}
}

// luz es la luminancia, de 0 a 255, y nivelDeLuz, su tono. Los pesos suman 1 con el error de la coma
// flotante: sin la holgura, un gris de 252 sería de 251.
func luz(c rgb) float64          { return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2] }
func nivelDeLuz(c rgb) int       { return min(255, int(luz(c)+1e-9)) }
func entre(c rgb, k float64) rgb { return rgb{c[0] / k, c[1] / k, c[2] / k} }

// cromas son los de vídeo, de −0,5 a 0,5: cuánto tira al azul y cuánto al rojo.
func cromas(c rgb) (cb, cr float64) {
	return (-0.1146*c[0] - 0.3854*c[1] + 0.5*c[2]) / 255, (0.5*c[0] - 0.4542*c[1] - 0.0458*c[2]) / 255
}

// pantalla suma los colores de lo que va cayendo en cada punto.
type pantalla struct {
	ancho  int
	suma   []rgb
	puntos int
}

func nueva(ancho int) *pantalla { return &pantalla{ancho: ancho, suma: make([]rgb, ancho*Alto)} }

func (p *pantalla) poner(x, y int, c rgb) {
	s := &p.suma[min(Alto-1, max(0, y))*p.ancho+min(p.ancho-1, max(0, x))]
	s[0], s[1], s[2] = s[0]+c[0], s[1]+c[1], s[2]+c[2]
	p.puntos++
}

// sobre los enseña encima de lo de detrás, que no se toca. `columnas` son las que se han repartido los
// puntos.
func (p *pantalla) sobre(detras *image.NRGBA, columnas int, ganancia float64) *image.NRGBA {
	sale := image.NewNRGBA(detras.Rect)
	copy(sale.Pix, detras.Pix)
	lleno := max(1, float64(p.puntos)/float64(columnas)*colmo)
	for i, s := range p.suma {
		alto := max(s[0], s[1], s[2])
		if alto > 0 {
			velar(sale.Pix[4*i:], claro(entre(s, alto)), min(1, (poco+alto/lleno)*ganancia))
		}
	}
	return sale
}

// claro es el color de una luz de 0 a 1, que sobre lo oscuro se vea también si es azul.
func claro(c rgb) rgb { return rgb{60 + 195*c[0], 60 + 195*c[1], 60 + 195*c[2]} }

// velar pone un color encima de un punto, que tapa.
func velar(pix []uint8, c rgb, cuanto float64) {
	for i, v := range c {
		pix[i] = uint8(float64(pix[i])*(1-cuanto) + v*cuanto + 0.5)
	}
}

// ---- Lo de detrás ----

func lisa(ancho int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, ancho, Alto))
	for i := 0; i < len(m.Pix); i += 4 {
		m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = Fondo.R, Fondo.G, Fondo.B, Fondo.A
	}
	return m
}

var blanco = rgb{255, 255, 255}

// raya va de un punto a otro, con sus bordes suaves.
func raya(m *image.NRGBA, x0, y0, x1, y1 float64, c rgb, cuanto float64) {
	dx, dy := x1-x0, y1-y0
	largo := dx*dx + dy*dy
	for i := 0; i < len(m.Pix); i += 4 {
		x, y := float64(i/4%m.Rect.Dx())-x0, float64(i/4/m.Rect.Dx())-y0
		k := min(1, max(0, (x*dx+y*dy)/largo))
		if d := math.Hypot(x-k*dx, y-k*dy); d < 1 {
			velar(m.Pix[i:], c, cuanto*(1-d))
		}
	}
}

// cuadriculada tiene una raya a cada una de esas alturas y a cada uno de esos anchos.
func cuadriculada(alturas, anchos []float64) *image.NRGBA {
	m := lisa(Ancho)
	for _, y := range alturas {
		raya(m, 0, y, Ancho, y, blanco, mudo)
	}
	for _, x := range anchos {
		raya(m, x, 0, x, Alto, blanco, mudo)
	}
	return m
}

var (
	cuartos = []float64{0, 63.75, 127.5, 191.25, 255}
	// Las que no llevan nada de la foto son siempre iguales.
	deOnda     = sync.OnceValue(func() *image.NRGBA { return cuadriculada(cuartos, nil) })
	deDesfile  = sync.OnceValue(func() *image.NRGBA { return cuadriculada(cuartos, []float64{Ancho / 3, 2 * Ancho / 3}) })
	deDecibels = sync.OnceValue(func() *image.NRGBA {
		// Cada veinte decibelios, y cada cuarto del camino hasta la onda más fina.
		return cuadriculada([]float64{0.2 * Alto, 0.4 * Alto, 0.6 * Alto, 0.8 * Alto}, []float64{Ancho / 4, Ancho / 2, 3 * Ancho / 4})
	})
	detrasDelVector = sync.OnceValue(func() *image.NRGBA {
		m := lisa(Alto)
		hacia := func(cb, cr float64, c rgb, cuanto float64) {
			raya(m, Alto/2, Alto/2, (0.5+cb)*Alto, (0.5-cr)*Alto, c, cuanto)
		}
		for i := 1; i < 7; i++ { // los tres primarios y los tres secundarios
			c := rgb{float64(i & 1 * 255), float64(i >> 1 & 1 * 255), float64(i >> 2 & 1 * 255)}
			cb, cr := cromas(c)
			hacia(cb, cr, claro(entre(c, 255)), 2*mudo)
		}
		// La línea I, a 123 grados: por ella va la piel, sea la que sea.
		cr, cb := math.Sincos(123 * math.Pi / 180)
		hacia(cb/2, cr/2, blanco, 2*mudo)
		return m
	})
)

func detrasDeLaOnda(desfile bool) *image.NRGBA {
	if desfile {
		return deDesfile()
	}
	return deOnda()
}

// ---- Las frecuencias ----

// deDensidad: de lo seleccionado, el rectángulo en el que está, que un borde sería otra frecuencia.
func deDensidad(foto *image.NRGBA, coge *image.Alpha, ganancia float64) *image.NRGBA {
	p := nueva(Ancho)
	if donde := loQueCoge(foto, coge); !donde.Empty() {
		foto, _ = foto.SubImage(donde).(*image.NRGBA)
		var potencias [3][]float64
		var n, cuantos int
		for i := range potencias {
			potencias[i], n, cuantos = render.Potencias(foto, ladoDeDensidad, cuadrosDeDensidad, func(pix []uint8) float64 {
				return float64(pix[i]) * float64(pix[3]) / 255
			})
		}
		// Una onda de negro a blanco es lo más que puede haber: cero decibelios.
		tope := math.Pow(63.75*float64(n*n)/4, 2) * float64(cuantos)
		for y := range n/2 + 1 {
			for x := range n {
				vueltas := math.Hypot(float64(min(x, n-x)), float64(y))
				frec := vueltas / float64(n/2)
				c := rgb{potencias[0][y*n+x], potencias[1][y*n+x], potencias[2][y*n+x]}
				mayor := max(c[0], c[1], c[2])
				// La luz de la foto no es una onda, y se reparte entre las de al lado.
				if frec > 1 || vueltas < 2 || mayor == 0 {
					continue
				}
				if db := 10 * math.Log10((c[0]+c[1]+c[2])/3/tope); db > -decibelios {
					p.poner(int(frec*Ancho), int(-db/decibelios*Alto), entre(c, mayor))
				}
			}
		}
	}
	return p.sobre(deDecibels(), Ancho, ganancia)
}

// loQueCoge es el rectángulo de la foto con lo seleccionado, o toda.
func loQueCoge(foto *image.NRGBA, coge *image.Alpha) image.Rectangle {
	if coge == nil {
		return foto.Rect
	}
	var donde image.Rectangle
	for i, v := range coge.Pix {
		if v >= 128 {
			donde = donde.Union(image.Rect(0, 0, 1, 1).Add(image.Pt(i%coge.Stride, i/coge.Stride)))
		}
	}
	w, h, cw, ch := foto.Rect.Dx(), foto.Rect.Dy(), coge.Rect.Dx(), coge.Rect.Dy()
	return image.Rect(donde.Min.X*w/cw, donde.Min.Y*h/ch, donde.Max.X*w/cw, donde.Max.Y*h/ch).Add(foto.Rect.Min)
}
