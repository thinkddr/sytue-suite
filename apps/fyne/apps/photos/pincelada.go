// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"math"
	"slices"
	"sort"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/zona"
)

// De lo que hace el puntero a lo que se guarda: menos puntos para la misma línea, y de dónde
// se copia al corregir. La misma cuenta que `editor/pincelada.ts`.
//
// Los productos van con su `float64(…)` donde el resultado decide algo: sin él, en arm64 el
// compilador los junta con la suma y redondea de otra manera que el navegador.

// punto es una x y una y, casi siempre en fracciones de la foto de partida.
type punto = zona.Punto

// redondeado deja cuatro decimales: media décima de píxel en la previa.
func redondeado(v float64) float64 { return math.Floor(v*1e4+0.5) / 1e4 }

func acotado(v, minimo, maximo float64) float64 { return min(maximo, max(minimo, v)) }

// trazoDe es un trazo listo para guardar; se nota menos de una vigésima parte de su grosor.
func trazoDe(puntos []punto, radio, dureza float64, borrar bool) model.Trazo {
	return model.Trazo{
		Radio: redondeado(radio), Dureza: redondeado(dureza), Borrar: borrar, Puntos: zona.EnTrazo(zona.Simplificada(puntos, radio/20)),
	}
}

const (
	// finoDeZona es lo que se puede separar lo guardado de lo que se rodeó a mano: en una pantalla,
	// un píxel. finoDeFigura, de lo que tiene sus puntos contados.
	finoDeZona   = 0.0015
	finoDeFigura = 0.0001
)

// zonaDe es lo que se ha rodeado; false si no encierra nada.
func zonaDe(puntos []punto, fino float64) (model.Trazo, bool) {
	linea := zona.Simplificada(puntos, fino)
	if len(linea) < 3 {
		return model.Trazo{}, false
	}
	return model.Trazo{Puntos: zona.EnTrazo(linea)}, true
}

// figuraEntre son los puntos de un rectángulo o una elipse, dados por dos esquinas.
func figuraEntre(a, b punto, elipse bool) []punto {
	if !elipse {
		return []punto{a, {b[0], a[1]}, b, {a[0], b[1]}}
	}
	const lados = 96
	puntos := make([]punto, lados)
	for i := range puntos {
		sen, cos := math.Sincos(float64(i) / lados * 2 * math.Pi)
		puntos[i] = punto{(a[0]+b[0])/2 + (b[0]-a[0])/2*cos, (a[1]+b[1])/2 + (b[1]-a[1])/2*sen}
	}
	return puntos
}

// enSuLinea son los puntos de un trazo en píxeles; los de una zona, seguidos a lo largo de su
// línea.
func enSuLinea(t model.Trazo, w, h float64) (linea []punto) {
	n := len(t.Puntos) / 2
	en := func(i int) punto { return punto{t.Puntos[2*(i%n)] * w, t.Puntos[2*(i%n)+1] * h} }
	for i := range n {
		a, b, partes := en(i), en(i+1), 1.0
		if t.EsZona() {
			partes = max(1, math.Ceil(math.Hypot(b[0]-a[0], b[1]-a[1])/6))
		}
		for k := 0.0; k < partes; k++ {
			linea = append(linea, punto{a[0] + (b[0]-a[0])*k/partes, a[1] + (b[1]-a[1])*k/partes})
		}
	}
	return linea
}

// encierra dice si p queda dentro de la línea que cierran esos puntos.
func encierra(linea []punto, p punto) (dentro bool) {
	for i, a := range linea {
		b := linea[(i+1)%len(linea)]
		if (a[1] <= p[1]) != (b[1] <= p[1]) && p[0] < a[0]+(p[1]-a[1])*(b[0]-a[0])/(b[1]-a[1]) {
			dentro = !dentro
		}
	}
	return dentro
}

// cajaDePuntos es el rectángulo que los encierra, con ese margen.
func cajaDePuntos(linea []punto, margen float64) (desde, hasta punto) {
	desde, hasta = linea[0], linea[0]
	for _, p := range linea {
		desde = punto{min(desde[0], p[0]), min(desde[1], p[1])}
		hasta = punto{max(hasta[0], p[0]), max(hasta[1], p[1])}
	}
	return punto{desde[0] - margen, desde[1] - margen}, punto{hasta[0] + margen, hasta[1] + margen}
}

// bordeDe es lo que rodea a cada punto del trazo y no tapa ningún otro.
func bordeDe(linea []punto, esZona bool, r, w, h float64) (borde []punto) {
	for _, p := range linea {
		for k := range 24 {
			sen, cos := math.Sincos(float64(k) / 24 * 2 * math.Pi)
			b := punto{p[0] + cos*r*1.25, p[1] + sen*r*1.25}
			tapado := func(q punto) bool { return math.Hypot(b[0]-q[0], b[1]-q[1]) < r*1.1 }
			if b[0] < 0 || b[1] < 0 || b[0] >= w || b[1] >= h || slices.ContainsFunc(linea, tapado) || esZona && encierra(linea, b) {
				continue
			}
			borde = append(borde, b)
		}
	}
	return borde
}

// origenesPara es de dónde copiar para tapar un trazo, de mejor a peor: los trozos de
// alrededor cuyo borde se parece más al de la zona, y a igual parecido, los más cercanos.
// `foto` es la de partida, reducida; lo que devuelve, en fracciones de ella.
func origenesPara(foto *image.NRGBA, t model.Trazo) []punto {
	w, h := float64(foto.Rect.Dx()), float64(foto.Rect.Dy())
	esZona, radio := t.EsZona(), t.Radio
	if esZona {
		radio = 0.008
	}
	r := max(2, radio*max(w, h))
	linea := enSuLinea(t, w, h)
	desde, hasta := cajaDePuntos(linea, r)
	borde := bordeDe(linea, esZona, r, w, h)
	en := func(x, y float64) (luz, tono float64) {
		p := foto.Pix[foto.PixOffset(int(x), int(y)):]
		rojo, verde, azul := float64(p[0])/255, float64(p[1])/255, float64(p[2])/255
		return 0.2126*rojo + 0.7152*verde + 0.0722*azul, rojo - azul
	}
	type candidato struct {
		d     punto
		coste float64
	}
	const direcciones = 16
	var candidatos []candidato
	for _, lejos := range [...]float64{1.15, 1.6, 2.4} {
		for k := range direcciones {
			sen, cos := math.Sincos(float64(k) / direcciones * 2 * math.Pi)
			// Lo justo para que el trozo copiado no pise la zona, en cada dirección.
			salto := lejos * min((hasta[0]-desde[0])/max(1e-6, math.Abs(cos)), (hasta[1]-desde[1])/max(1e-6, math.Abs(sen)))
			dx, dy := cos*salto, sen*salto
			if desde[0]+dx < 0 || desde[1]+dy < 0 || hasta[0]+dx > w || hasta[1]+dy > h {
				continue
			}
			coste := 0.0
			for _, b := range borde {
				luz, tono := en(b[0], b[1])
				otraLuz, otroTono := en(min(b[0]+dx, w-1), min(b[1]+dy, h-1))
				// La luz la iguala corregir; lo que no arregla es otro color u otra textura.
				coste += math.Abs(luz-otraLuz) + 2*math.Abs(tono-otroTono)
			}
			candidatos = append(candidatos, candidato{
				d:     punto{redondeado(dx / w), redondeado(dy / h)},
				coste: coste/float64(max(1, len(borde))) + 0.01*lejos,
			})
		}
	}
	sort.SliceStable(candidatos, func(i, j int) bool { return candidatos[i].coste < candidatos[j].coste })
	origenes := make([]punto, len(candidatos))
	for i, c := range candidatos {
		origenes[i] = c.d
	}
	return origenes
}
