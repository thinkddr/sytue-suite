// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import "math"

// # Desde dónde se mira la foto en el editor
//
// Cuánto se amplía, hacia dónde y girada cuánto. No cambia la foto. La web lo calcula igual
// (`lib/mirada.ts`), con los mismos casos en `testdata/mirada.json`.
//
// Los puntos de la mesa van en puntos de la pantalla desde el centro de la foto encajada, y los de la
// foto, en partes de su marco.

type mirada struct {
	// Z es 1 con la foto encajada en su hueco.
	Z float64
	// X e Y son lo corrido que está su centro, en partes de lo que mide encajada.
	X, Y float64
	// Giro va en grados, a favor del reloj.
	Giro float64
}

// huecoDeFoto es dónde se mira.
type huecoDeFoto struct {
	// ancho y alto son lo que mide la foto encajada, y sitio, el que hay para ella.
	ancho, alto float64
	sitio       punto
	// escala son los puntos de la pantalla que ocupa entonces un píxel de la foto.
	escala float64
}

var deEntrada = mirada{Z: 1}

const (
	// giroDeCadaVez es lo que gira cada vez, en grados, y pixelMaximo, lo más que se ve un píxel de la
	// foto.
	giroDeCadaVez = 15
	pixelMaximo   = 32
	// ladoMaximo: más grande no lo dibuja bien ningún navegador.
	ladoMaximo   = 131_072
	zoomMinimo   = 0.1
	holguraDeVer = 0.9 // lo que ocupa de la mesa el trozo al que se acerca
)

func girado(p punto, grados float64) punto {
	if grados == 0 { // sin pasar por el seno: una esquina cae donde está
		return p
	}
	sen, cos := math.Sincos(grados * math.Pi / 180)
	return punto{p[0]*cos - p[1]*sen, p[0]*sen + p[1]*cos}
}

// mediaVuelta lo deja entre -180 y 180.
func mediaVuelta(g float64) float64 {
	if r := g - 360*math.Floor(g/360+0.5); r != -180 {
		return r
	}
	return 180
}

// ocupa es lo que ocupa a lo ancho y a lo alto un rectángulo girado.
func ocupa(w, h, giro float64) punto {
	sen, cos := math.Sincos(giro * math.Pi / 180)
	sen, cos = math.Abs(sen), math.Abs(cos)
	return punto{w*cos + h*sen, w*sen + h*cos}
}

func (h huecoDeFoto) topes() (menor, mayor float64) {
	return zoomMinimo, max(1, min(pixelMaximo/h.escala, ladoMaximo/max(h.ancho, h.alto)))
}

// acotada no la deja perderse de vista: la foto que cabe se queda en el centro, y la que no se corre
// hasta que una de sus esquinas llega al centro de la mesa.
func (v mirada) acotada(h huecoDeFoto) mirada {
	mide := ocupa(h.ancho*v.Z, h.alto*v.Z, v.Giro)
	tope := func(eje int, encajada float64) float64 {
		return max(0, min(mide[eje]/2, mide[eje]-h.sitio[eje])) / encajada
	}
	mx, my := tope(0, h.ancho), tope(1, h.alto)
	v.X, v.Y = acotado(v.X, -mx, mx), acotado(v.Y, -my, my)
	return v
}

func (h huecoDeFoto) con(z, giro float64, centro punto) mirada {
	return mirada{z, centro[0] / h.ancho, centro[1] / h.alto, giro}.acotada(h)
}

func (v mirada) centro(h huecoDeFoto) punto { return punto{v.X * h.ancho, v.Y * h.alto} }

// aMesa lleva de la foto a la mesa, y deMesa, de la mesa a la foto.
func (v mirada) aMesa(h huecoDeFoto, p punto) punto {
	c, d := v.centro(h), girado(punto{(p[0] - 0.5) * h.ancho * v.Z, (p[1] - 0.5) * h.alto * v.Z}, v.Giro)
	return punto{c[0] + d[0], c[1] + d[1]}
}

func (v mirada) deMesa(h huecoDeFoto, p punto) punto {
	c := v.centro(h)
	d := girado(punto{p[0] - c[0], p[1] - c[1]}, -v.Giro)
	return punto{0.5 + d[0]/(h.ancho*v.Z), 0.5 + d[1]/(h.alto*v.Z)}
}

// corrida lo está esos puntos.
func (v mirada) corrida(h huecoDeFoto, dx, dy float64) mirada {
	c := v.centro(h)
	return h.con(v.Z, v.Giro, punto{c[0] + dx, c[1] + dy})
}

// ampliada, a ese aumento, no mueve lo que hay en ese punto de la mesa.
func (v mirada) ampliada(h huecoDeFoto, z float64, en punto) mirada {
	menor, mayor := h.topes()
	nueva := acotado(z, menor, mayor)
	r, c := nueva/v.Z, v.centro(h)
	return h.con(nueva, v.Giro, punto{en[0] - (en[0]-c[0])*r, en[1] - (en[1]-c[1])*r})
}

// girada hasta ahí tampoco lo mueve.
func (v mirada) girada(h huecoDeFoto, giro float64, en punto) mirada {
	nuevo, c := mediaVuelta(giro), v.centro(h)
	d := girado(punto{c[0] - en[0], c[1] - en[1]}, nuevo-v.Giro)
	return h.con(v.Z, nuevo, punto{en[0] + d[0], en[1] + d[1]})
}

// mirandoA deja ese punto de la foto en el centro de la mesa.
func (h huecoDeFoto) mirandoA(p punto, z, giro float64) mirada {
	menor, mayor := h.topes()
	nueva := acotado(z, menor, mayor)
	return h.con(nueva, giro, girado(punto{(0.5 - p[0]) * h.ancho * nueva, (0.5 - p[1]) * h.alto * nueva}, giro))
}

// entera es la foto entera, con ese giro.
func (h huecoDeFoto) entera(giro float64) mirada {
	mide := ocupa(h.ancho, h.alto, giro)
	return mirada{Z: min(1, h.sitio[0]/mide[0], h.sitio[1]/mide[1]), Giro: giro}
}

// acercadaA es lo más cerca que cabe un trozo de la foto, de una esquina a la otra.
func (h huecoDeFoto) acercadaA(a, b punto, giro float64) mirada {
	mide := ocupa((b[0]-a[0])*h.ancho, (b[1]-a[1])*h.alto, giro)
	z := holguraDeVer * min(h.sitio[0]/max(mide[0], 1e-6), h.sitio[1]/max(mide[1], 1e-6))
	return h.mirandoA(punto{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}, z, giro)
}

// loQueSeVe son sus cuatro esquinas, en la foto.
func (v mirada) loQueSeVe(h huecoDeFoto) (esquinas [4]punto) {
	x, y := h.sitio[0]/2, h.sitio[1]/2
	for i, p := range [...]punto{{-x, -y}, {x, -y}, {x, y}, {-x, y}} {
		esquinas[i] = v.deMesa(h, p)
	}
	return esquinas
}

// porCiento es de los píxeles de la foto: a 100, cada uno es uno de la pantalla, que tiene `densidad` en
// cada punto. deCiento es el aumento al que se ve así.
func (h huecoDeFoto) porCiento(z, densidad float64) float64 { return 100 * h.escala * z * densidad }

func (h huecoDeFoto) deCiento(p, densidad float64) float64 { return p / (100 * h.escala * densidad) }
