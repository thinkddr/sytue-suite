// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package encuadrar

import (
	"fmt"
	"image"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// Orden es un cambio de marco, como lo pide quien no puede llamar a las funciones: el navegador.
type Orden struct {
	// Que es ventana, tamanyo, girar, espejar o revelar.
	Que               string `json:"que"`
	X, Y, Ancho, Alto int
	Relleno           *Color
	Modo, Grados      int
	PPP               float64
	Eje               string
	// Seleccion es la que hay en el editor, que la receta no guarda.
	Seleccion *model.Mascara
}

// Aplicar hace lo que dice una orden.
func Aplicar(r model.Receta, foto image.Point, o Orden) (model.Receta, error) {
	mide := image.Pt(o.Ancho, o.Alto)
	if o.Seleccion != nil {
		r.Seleccion = o.Seleccion
	}
	switch o.Que {
	case "ventana":
		r = Ventana(r, foto, image.Rectangle{Max: mide}.Add(image.Pt(o.X, o.Y)), o.Relleno)
	case "tamanyo":
		r = Tamanyo(r, foto, mide, o.Modo, o.PPP)
	case "girar":
		r = Girar(r, foto, o.Grados)
	case "espejar":
		r = Espejar(r, foto, o.Eje)
	case "revelar":
		r = Revelar(r, foto)
	default:
		return r, fmt.Errorf("%w: no hay ningún cambio de marco que se llame %q", model.ErrInvalidInput, o.Que)
	}
	return r, r.Valida()
}

// TieneRecortado dice si [Revelar] enseñaría algo.
func TieneRecortado(r model.Receta) bool {
	return slices.ContainsFunc(r.Pasos, func(p model.Paso) bool { return p.Tipo == model.PasoRecorte || p.Tipo == model.PasoLienzo })
}

// Revelar vuelve a enseñar todo lo recortado, sin quitar lo que se le haya añadido alrededor. Lo que
// dejaron fuera enderezar o corregir la perspectiva no vuelve.
func Revelar(r model.Receta, foto image.Point) model.Receta {
	var pasos []model.Paso
	for _, p := range r.Pasos {
		if p.EsDeGeometria() {
			pasos = append(pasos, p)
		}
	}
	entero := Medidas(model.Receta{Pasos: pasos}, foto)
	ve := image.Rectangle{Max: entero}
	// Hacia atrás, qué era el marco antes de cada paso, medido en el de ahora.
	desde := len(pasos)
	for desde > 0 && pasos[desde-1].Tipo != model.PasoEnderezar && pasos[desde-1].Tipo != model.PasoPerspectiva {
		desde--
	}
	marco := Medidas(model.Receta{Pasos: pasos[:desde]}, foto)
	todo := image.Rectangle{Max: marco}
	for _, p := range pasos[desde:] {
		despues := marco
		switch p.Tipo {
		case model.PasoRecorte, model.PasoLienzo:
			v := render.LienzoDe(p, marco)
			despues, todo = v.Size(), todo.Union(v).Sub(v.Min)
		case model.PasoTamanyo:
			despues.X, despues.Y = render.TamanyoDe(p, marco.X, marco.Y)
			todo = escalado(todo, marco, despues)
		default:
			todo, despues = deIda(p, todo, marco)
		}
		marco = despues
	}
	if ve = ve.Union(todo); ve == (image.Rectangle{Max: entero}) {
		return r
	}
	return Ventana(r, foto, ve, ultimoRelleno(pasos))
}

// ultimoRelleno es el del último lienzo, para que lo de más siga siendo del mismo color.
func ultimoRelleno(pasos []model.Paso) *Color {
	for _, p := range slices.Backward(pasos) {
		if p.Tipo == model.PasoLienzo {
			return rellenoDe(p)
		}
	}
	return nil
}

// escalado es un rectángulo de un marco, en otro que mide otra cosa.
func escalado(r image.Rectangle, de, a image.Point) image.Rectangle {
	en := func(v, de, a int) int { return int(math.Round(float64(v) * float64(a) / float64(de))) }
	r = image.Rect(en(r.Min.X, de.X, a.X), en(r.Min.Y, de.Y, a.Y), en(r.Max.X, de.X, a.X), en(r.Max.Y, de.Y, a.Y))
	r.Max.X, r.Max.Y = max(r.Max.X, r.Min.X+1), max(r.Max.Y, r.Min.Y+1)
	return r
}

// deIda es dónde cae un rectángulo después de un giro o un espejo, y lo que mide el marco entonces.
func deIda(p model.Paso, r image.Rectangle, antes image.Point) (image.Rectangle, image.Point) {
	if p.Tipo == model.PasoEspejo {
		return deVuelta(p, r, antes), antes
	}
	despues := antes
	if deLado([]model.Paso{p}) {
		despues = image.Pt(antes.Y, antes.X)
	}
	alReves := model.Paso{Tipo: model.PasoGiro, Params: map[string]float64{"grados": -p.Params["grados"]}}
	return deVuelta(alReves, r, despues), despues
}

// Visible es la parte de un marco que no es transparente, en sus píxeles; `pintada` puede medir otra
// cosa, y entonces lo que se corta es siempre algo menos. Vacía, no hay nada que ver.
func Visible(pintada *image.NRGBA, marco image.Point) image.Rectangle {
	w, h := pintada.Rect.Dx(), pintada.Rect.Dy()
	ve := image.Rectangle{Min: image.Pt(w, h)}
	hay := false
	for y := range h {
		fila := pintada.Pix[y*pintada.Stride:][:4*w]
		for x := range w {
			if fila[4*x+3] != 0 {
				hay = true
				ve = image.Rectangle{
					Min: image.Pt(min(ve.Min.X, x), min(ve.Min.Y, y)), Max: image.Pt(max(ve.Max.X, x+1), max(ve.Max.Y, y+1)),
				}
			}
		}
	}
	if !hay {
		return image.Rectangle{}
	}
	kx, ky := float64(marco.X)/float64(w), float64(marco.Y)/float64(h)
	return image.Rect(
		int(math.Floor(float64(ve.Min.X)*kx)), int(math.Floor(float64(ve.Min.Y)*ky)),
		int(math.Ceil(float64(ve.Max.X)*kx)), int(math.Ceil(float64(ve.Max.Y)*ky)),
	).Intersect(image.Rectangle{Max: marco})
}
