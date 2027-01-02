// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
)

// Las capas que trabajan con lo que tienen debajo: una copia de un trozo, el retoque dado encima
// de otras, y las dos mitades de una separación de frecuencias.

// copiada es lo que pone una capa de [domain.PasoCopia]: lo que coge su máscara de `img`, ya en su
// sitio. Si se lo lleva en vez de copiarlo, `img` se queda sin ello.
func (q *pintor) copiada(img *image.NRGBA, p domain.Paso) *image.NRGBA {
	f, antes := q.mascaraDe(p.Mascara)
	for _, prepara := range antes {
		prepara(img)
	}
	m := q.hoja(img.Rect)
	copy(m.Pix, img.Pix)
	recortarPor(m, img, f)
	switch p.Params["hueco"] {
	case 1:
		porFilas(img.Rect.Dy(), func(y int) {
			for o := img.PixOffset(0, y) + 3; o < img.PixOffset(img.Rect.Max.X, y); o += 4 {
				if img.Pix[o] > 0 {
					img.Pix[o] = uint8(max(0, int(img.Pix[o])-int(m.Pix[o]))) //nolint:gosec // la diferencia de dos bytes
				}
			}
		})
	case 2:
		// Con algo de margen: el borde de lo que se quita está mezclado con ello.
		ancha := domain.Mascara{Tipo: domain.MascaraCompuesta, Partes: []domain.Mascara{*p.Mascara}, Params: map[string]float64{"crecer": 0.08}}
		tallerDe(q, img, false).rellenar(domain.Paso{Tipo: domain.PasoRellenar, Mascara: &ancha, Params: map[string]float64{"opacidad": 1}})
	}
	return q.llevada(m, p.Params)
}

// llevada es una imagen del marco puesta en otro sitio, girada o estirada, como el [domain.Mascara]
// de una selección que se mueve: se mide en la foto de partida, así que un recorte no la descoloca.
func (q *pintor) llevada(m *image.NRGBA, sitio map[string]float64) *image.NRGBA {
	ow, oh := float64(q.t.ow), float64(q.t.oh)
	caja := marco.De(sitio, ow, oh, ow, oh)
	// El sitio lleva cuatro decimales: sin moverla, que se quede como estaba.
	if math.Abs(caja.W-ow) < 1e-4*q.t.largo {
		caja.H *= ow / caja.W
		caja.W = ow
	}
	if sitio["espejoh"] != 0 {
		caja.W = -caja.W
	}
	if sitio["espejov"] != 0 {
		caja.H = -caja.H
	}
	if caja == (marco.Caja{CX: ow / 2, CY: oh / 2, W: ow, H: oh, Cos: 1}) {
		return m
	}
	vuelta := q.t.aOrigen.Inversa()
	tomasX, tomasY := tomasDe(ow/caja.W), tomasDe(oh/caja.H)
	dst := q.hoja(m.Rect)
	porFilas(m.Rect.Dy(), func(y int) {
		for x := range m.Rect.Dx() {
			var s [4]float64
			for i := range tomasX * tomasY {
				u, v := q.t.aOrigen.Aplicar(float64(x)+(float64(i%tomasX)+0.5)/float64(tomasX), float64(y)+(float64(i/tomasX)+0.5)/float64(tomasY))
				u, v = caja.Dentro(marco.Punto{u, v})
				u, v = vuelta.Aplicar((u/caja.W+0.5)*ow, (v/caja.H+0.5)*oh)
				var c [4]uint8
				muestra(m, u-0.5, v-0.5, fueraNada, c[:])
				a := float64(c[3])
				s[0], s[1], s[2], s[3] = s[0]+a*float64(c[0]), s[1]+a*float64(c[1]), s[2]+a*float64(c[2]), s[3]+a
			}
			if s[3] <= 0 {
				continue // la hoja viene vacía
			}
			out := dst.Pix[dst.PixOffset(x, y):][:4]
			for j := range 3 {
				out[j] = uint8(min(255, math.Floor(s[j]/s[3]+0.5)))
			}
			out[3] = uint8(math.Floor(s[3]/float64(tomasX*tomasY) + 0.5))
		}
	})
	return dst
}

// tomasDe es cuántos píxeles hay que mirar por cada uno que se pinta, a lo largo de un lado.
func tomasDe(encoge float64) int {
	return min(maxTomas, max(1, int(math.Ceil(math.Abs(encoge)-0.05))))
}

// retocada es lo que hay debajo con los pasos de una capa de retoque.
func (q *pintor) retocada(p domain.Paso) func(*image.NRGBA) *image.NRGBA {
	return func(m *image.NRGBA) *image.NRGBA {
		dst := q.hoja(m.Rect)
		copy(dst.Pix, m.Pix)
		return tallerDe(q, dst, false).dar(p.Pasos)
	}
}

// separada parte `img` en dos mitades, le da a cada una sus capas y las vuelve a juntar. Lo que no
// se toca queda como estaba: se suma lo que ha cambiado cada mitad, y no las mitades.
func (q *pintor) separada(img *image.NRGBA, p domain.Paso) {
	var baja, alta []domain.Paso
	for _, d := range p.Pasos {
		switch {
		case !seVe(d):
		case d.Tipo == domain.PasoGrupo && d.Params["alta"] != 0:
			alta = append(alta, d)
		default:
			baja = append(baja, d)
		}
	}
	ver := p.Params["ver"]
	if len(baja)+len(alta) == 0 && ver == 0 {
		return
	}
	luz, soltar := q.lienzos.copia(q.alisada(img, p), img.Rect)
	defer soltar()
	q.soltarHojas()
	for o := 3; o < len(luz.Pix); o += 4 {
		luz.Pix[o] = img.Pix[o]
	}
	// mitad le da sus capas a una de las dos y suma a `suma` lo que cambian, `veces` veces.
	mitad := func(una *image.NRGBA, capas []domain.Paso, veces int, suma *image.NRGBA) {
		if len(capas) == 0 {
			return
		}
		otra, soltar := q.lienzos.copia(una, una.Rect)
		defer soltar()
		q.lista(otra, capas, true)
		porFilas(img.Rect.Dy(), func(fila int) {
			desde := fila * img.Stride
			for o := desde; o < desde+4*img.Rect.Dx(); o++ {
				if o%4 != 3 {
					suma.Pix[o] = aByte(int(suma.Pix[o]) + veces*(int(otra.Pix[o])-int(una.Pix[o])))
				}
			}
		})
	}
	if ver == 1 {
		mitad(luz, baja, 1, luz)
		copy(img.Pix, luz.Pix)
		return
	}
	if len(alta) == 0 && ver == 0 {
		mitad(luz, baja, 1, img)
		return
	}
	detalle, soltarDetalle := q.lienzos.nuevo(img.Rect)
	defer soltarDetalle()
	porFilas(img.Rect.Dy(), func(fila int) {
		desde := fila * img.Stride
		for o := desde; o < desde+4*img.Rect.Dx(); o++ {
			if o%4 == 3 {
				detalle.Pix[o] = img.Pix[o]
			} else {
				detalle.Pix[o] = aByte(128 + (int(img.Pix[o])-int(luz.Pix[o]))/2)
			}
		}
	})
	if ver == 2 {
		mitad(detalle, alta, 1, detalle)
		copy(img.Pix, detalle.Pix)
		return
	}
	mitad(luz, baja, 1, img)
	mitad(detalle, alta, 2, img)
}

// aByte recorta a lo que cabe en uno.
func aByte(v int) uint8 {
	return uint8(min(255, max(0, v))) //nolint:gosec // acaba de recortarse
}

// alisada es la mitad de la luz y el color: la imagen sin su detalle.
func (q *pintor) alisada(img *image.NRGBA, p domain.Paso) *image.NRGBA {
	radio := p.Params["radio"] * q.t.largo * q.t.escalaMarco
	switch p.Params["metodo"] {
	case 1:
		return q.lienzos.conAlfa(img, func(m *image.NRGBA) *image.NRGBA { return q.mediana(m, int(math.Round(radio))) })
	case 2:
		tolerancia := 0.15
		if v, hay := p.Params["tolerancia"]; hay {
			tolerancia = v
		}
		return q.lienzos.conAlfa(img, func(m *image.NRGBA) *image.NRGBA { return q.sinCruzar(m, radio, tolerancia) })
	}
	return q.desenfocada(img, radio)
}
