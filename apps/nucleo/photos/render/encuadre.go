// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"context"
	"image"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Encuadre pasa un punto del marco —la foto ya recortada y girada, que es lo que se ve— a la
// foto de partida, que es donde se guardan las máscaras y el retoque, y al revés. Los puntos,
// en fracciones de cada una.
type Encuadre struct {
	t      transformacion
	vuelta matriz
}

// EncuadreDe es el de una receta sobre una foto de ese tamaño.
func EncuadreDe(origen image.Point, r domain.Receta) Encuadre {
	t := transformacionDe(origen.X, origen.Y, r)
	return Encuadre{t: t, vuelta: t.aOrigen.Inversa()}
}

// Medidas son las del marco, en píxeles de la foto de partida.
func (e Encuadre) Medidas() (ancho, alto float64) { return float64(e.t.w), float64(e.t.h) }

// Largo es el lado largo de la foto de partida, que es la medida de los radios.
func (e Encuadre) Largo() float64 { return e.t.largo }

// LargoEnElMarco es lo que ocupa ahí un largo como el lado largo de la foto, en partes del ancho y del
// alto del marco: un pincel de radio 0,1 mide la décima parte.
func (e Encuadre) LargoEnElMarco() (ancho, alto float64) {
	largo := e.t.largo * e.t.escalaMarco
	return largo / float64(e.t.w), largo / float64(e.t.h)
}

// Ondas son las que caben en el lado largo de la foto de partida, de lado a lado del [Espectro]
// de un marco pintado con ese ancho: allí, la del borde se repite cada dos píxeles.
func (e Encuadre) Ondas(ancho int) float64 { return e.t.largo * e.t.enTamanyo(ancho).escalaMarco }

// AFoto lleva un punto del marco a la foto de partida.
func (e Encuadre) AFoto(x, y float64) (u, v float64) {
	u, v = e.t.aOrigen.Aplicar(x*float64(e.t.w), y*float64(e.t.h))
	return u / float64(e.t.ow), v / float64(e.t.oh)
}

// AMarco lleva un punto de la foto de partida al marco.
func (e Encuadre) AMarco(u, v float64) (x, y float64) {
	x, y = e.vuelta.Aplicar(u*float64(e.t.ow), v*float64(e.t.oh))
	return x / float64(e.t.w), y / float64(e.t.h)
}

// Cobertura es cuánto coge una máscara en cada píxel de la foto. `fuente` es lo que devuelve
// [Fuente], o una copia reducida, con las capas de debajo, y `foto`, lo mismo sin ninguna; `otras`
// son las fotos de las capas de una silueta.
//
//nolint:contextcheck // las otras fotos de un editor ya están en memoria: no hay espera que cancelar.
func Cobertura(fuente, foto *image.NRGBA, r domain.Receta, k *domain.Mascara, origen image.Point, otras *Otras) *image.Alpha {
	m := image.NewAlpha(fuente.Rect)
	marco := transformacionDe(origen.X, origen.Y, r)
	_ = otras.preparar(context.Background(), domain.Receta{Pasos: k.Siluetas()}, sitioEn(marco, fuente.Rect.Dx(), fuente.Rect.Dy()))
	t := marco.enTamanyo(fuente.Rect.Dx())
	q := pintorDeFoto(sinParar, enMemoria(), otras, t, fuente.Rect)
	q.foto = foto
	en, antes := q.mascaraDe(k)
	for _, f := range antes {
		f(fuente)
	}
	porFilas(m.Rect.Dy(), func(y int) {
		for x := range m.Rect.Dx() {
			p := fuente.Pix[fuente.PixOffset(x, y):]
			c := rgb{float64(p[0]) / 255, float64(p[1]) / 255, float64(p[2]) / 255}
			m.Pix[y*m.Stride+x] = a8(en(&c, x, y))
		}
	})
	return m
}

// MascaraALaVista tiñe de rojo lo que coge una máscara, sobre un fondo transparente.
func MascaraALaVista(coge *image.Alpha) *image.NRGBA {
	m := image.NewNRGBA(coge.Rect)
	for i, a := range coge.Pix {
		m.Pix[4*i], m.Pix[4*i+1], m.Pix[4*i+2], m.Pix[4*i+3] = 225, 40, 40, uint8((150*uint32(a)+127)/255) //nolint:gosec // de 0 a 150
	}
	return m
}

// MedidaDelTexto es lo que ocupa un texto en un marco de ese alto, en sus mismos píxeles y sin
// girarlo.
func MedidaDelTexto(p domain.Paso, altoMarco float64) (ancho, alto float64) {
	cuerpo := p.Params["tamanyo"] * altoMarco
	lineas := strings.Split(p.Texto, "\n")
	ancho, alto = cuerpo/2, float64(len(lineas))*interlinea*cuerpo
	f, err := letras[int(p.Params["fuente"])]()
	if err != nil {
		return ancho, alto
	}
	var buf sfnt.Buffer
	ppem := fixed.I(int(f.UnitsPerEm()))
	for _, linea := range lineas {
		suyo := 0.0
		for _, c := range linea {
			id, _ := f.GlyphIndex(&buf, c)
			a, _ := f.GlyphAdvance(&buf, id, ppem, font.HintingNone)
			suyo += float64(a) * cuerpo / 64 / float64(f.UnitsPerEm())
		}
		ancho = max(ancho, suyo)
	}
	return ancho, alto
}
