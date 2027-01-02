// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"image/color"
	"math"
	"slices"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Previa dice de qué foto es copia la que se pinta y hasta qué largo hace falta. Cero es que es la de
// verdad, y entera.
//
// Un cambio de tamaño se pide en píxeles: a una foto de 6000 que se queda en 600 hay que verle los
// 600, aunque la copia tenga 2000. Y si se agranda a 20 000, en la pantalla no hacen falta.
type Previa struct {
	Origen image.Point
	Lado   int
}

func (de Previa) de(src image.Image) Previa {
	if de.Origen == (image.Point{}) {
		de.Origen = src.Bounds().Size()
	}
	return de
}

// CambiaElLienzo dice si la receta cambia lo que mide la foto de otra manera que recortándola: entonces
// importa lo que mide la de verdad, y no la copia con la que se trabaja.
func CambiaElLienzo(r domain.Receta) bool {
	return slices.ContainsFunc(r.Pasos, func(p domain.Paso) bool { return p.Tipo == domain.PasoTamanyo || p.Tipo == domain.PasoLienzo })
}

// geometria hace los pasos de geometría, en su orden.
func geometria(parar parada, src image.Image, r domain.Receta, de Previa) image.Image {
	de, img := de.de(src), src
	if de.Lado > 0 && CambiaElLienzo(r) {
		if b := src.Bounds(); haceFalta(de.Origen, r, de.Lado) < max(b.Dx(), b.Dy()) {
			img = reducirA(src, haceFalta(de.Origen, r, de.Lado))
		}
	}
	w, h := de.Origen.X, de.Origen.Y
	for _, p := range r.Pasos {
		if parar() != nil {
			return img
		}
		if !p.EsDeGeometria() {
			continue
		}
		t := transformacionDe(w, h, domain.Receta{Pasos: []domain.Paso{p}})
		switch p.Tipo {
		case domain.PasoRecorte:
			img = recortar(img, p.Params["x"], p.Params["y"], p.Params["ancho"], p.Params["alto"])
		case domain.PasoGiro:
			img = girar(img, int(math.Round(p.Params["grados"])))
		case domain.PasoEspejo:
			img = espejar(img, p.Eje != "v")
		case domain.PasoEnderezar:
			img = Enderezar(img, p.Params["grados"])
		case domain.PasoPerspectiva:
			if p.Params["vertical"] != 0 || p.Params["horizontal"] != 0 {
				img = corregirPerspectiva(NRGBA(img), p.Params["vertical"], p.Params["horizontal"])
			}
		case domain.PasoLienzo:
			img = enLienzo(img, p, LienzoDe(p, image.Pt(w, h)), w)
		case domain.PasoTamanyo:
			img = cambiarDeTamanyo(parar, img, p, t.w, t.h, de.Lado)
		}
		w, h = t.w, t.h
	}
	return img
}

// haceFalta es el largo que necesita una foto para que su marco se pinte a `lado`.
func haceFalta(origen image.Point, r domain.Receta, lado int) int {
	t := transformacionDe(origen.X, origen.Y, r)
	return max(1, int(float64(max(origen.X, origen.Y)*lado)*t.escalaMarco/float64(max(t.w, t.h))))
}

// cambiarDeTamanyo cambia de tamaño una imagen que tendría que medir w×h, o en una previa, lo que haga falta
// para verla.
func cambiarDeTamanyo(parar parada, img image.Image, p domain.Paso, w, h, lado int) image.Image {
	b, modo := img.Bounds(), int(p.Params["modo"])
	if largo := max(w, h); lado > 0 {
		if hasta := max(b.Dx(), b.Dy(), lado); hasta < largo {
			w, h = max(1, int(math.Round(float64(w)*float64(hasta)/float64(largo)))), max(1, int(math.Round(float64(h)*float64(hasta)/float64(largo))))
		}
	}
	if b.Dx() == w && b.Dy() == h {
		return img
	}
	m := NRGBA(img)
	if modo >= domain.RemuestreoXBR {
		if n := int(p.Params["ancho"]); b.Dx()*b.Dy()*n*n <= domain.MaxPixelesDelMarco {
			m = agrandarDibujo(m, n, modo)
		}
		modo = domain.RemuestreoBilineal
	}
	return remuestrear(parar, m, w, h, modo)
}

// enLienzo pone la imagen en uno que empieza y mide como `r`, medido en un marco de `de` píxeles de
// ancho: el suyo, si no es una previa. Lo que se añade es del color del paso, o nada.
func enLienzo(img image.Image, p domain.Paso, r image.Rectangle, de int) image.Image {
	m := NRGBA(img)
	if k := float64(m.Rect.Dx()) / float64(de); k != 1 {
		en := func(v int) int { return int(math.Round(float64(v) * k)) }
		r = image.Rectangle{Min: image.Pt(en(r.Min.X), en(r.Min.Y)), Max: image.Pt(max(1, en(r.Dx())), max(1, en(r.Dy())))}
		r.Max = r.Max.Add(r.Min)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	if _, hay := p.Params["r"]; hay {
		c := color.NRGBA{a8(p.Params["r"]), a8(p.Params["g"]), a8(p.Params["b"]), 255}
		for x := range r.Dx() {
			dst.SetNRGBA(x, 0, c)
		}
		fila := dst.Pix[:4*r.Dx()]
		for y := 1; y < r.Dy(); y++ {
			copy(dst.Pix[y*dst.Stride:], fila)
		}
	}
	dentro := r.Intersect(m.Rect)
	for y := dentro.Min.Y; y < dentro.Max.Y; y++ {
		copy(dst.Pix[dst.PixOffset(dentro.Min.X-r.Min.X, y-r.Min.Y):], m.Pix[m.PixOffset(dentro.Min.X, y):m.PixOffset(dentro.Max.X, y)])
	}
	return dst
}
