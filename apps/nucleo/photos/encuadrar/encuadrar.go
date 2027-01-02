// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package encuadrar es cambiar el marco de una foto en Sytue Photos: recortarlo, agrandar el lienzo,
// girarlo, darle la vuelta o cambiarlo de tamaño. Devuelve la receta con el paso puesto y con lo que
// va medido en el marco —textos, formas, otras fotos, degradados, luces— donde se veía.
//
// Lo usan el editor nativo y, a través del núcleo, el del navegador.
package encuadrar

import (
	"image"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// Color es el de lo que se añade a un lienzo, de 0 a 1.
type Color [3]float64

// Medidas es lo que mide el marco de una receta sobre una foto, en píxeles.
func Medidas(r model.Receta, foto image.Point) image.Point {
	w, h := render.EncuadreDe(foto, r).Medidas()
	return image.Pt(int(w), int(h))
}

// Ventana deja el marco en `v`, en píxeles del de ahora, que puede salirse de él. Con `relleno`, lo
// que se añade es de ese color; sin él, transparente. Lo que ya se había recortado vuelve a verse si
// el marco crece por allí.
func Ventana(r model.Receta, foto image.Point, v image.Rectangle, relleno *Color) model.Receta {
	v.Max = v.Min.Add(cabida(v.Size()))
	return cambiar(r, foto, func(pasos []model.Paso) []model.Paso {
		return conVentana(pasos, foto, v, relleno)
	})
}

// cabida es ese tamaño, o el mayor de su proporción que puede medir un lienzo.
func cabida(p image.Point) image.Point {
	entero := model.Paso{Tipo: model.PasoTamanyo, Params: map[string]float64{"ancho": 1, "alto": 1}}
	p.X, p.Y = render.TamanyoDe(entero, max(1, p.X), max(1, p.Y))
	return p
}

// Tamanyo cambia lo que mide la imagen entera, con lo que lleva encima. Con `ppp`, además, a cuántos
// puntos por pulgada se imprime; solo con eso no cambia ni un píxel.
func Tamanyo(r model.Receta, foto, a image.Point, modo int, ppp float64) model.Receta {
	return cambiar(r, foto, func(pasos []model.Paso) []model.Paso {
		m := Medidas(model.Receta{Pasos: pasos}, foto)
		params := map[string]float64{"ancho": float64(a.X) / float64(m.X), "alto": float64(a.Y) / float64(m.Y), "modo": float64(modo)}
		if ppp > 0 {
			params["ppp"] = ppp
		} else if ya := (model.Receta{Pasos: pasos}).PPP(); ya > 0 {
			params["ppp"] = ya
		}
		return conTamanyo(pasos, params)
	})
}

// Girar da vueltas de 90 grados, en el sentido del reloj; con menos, al revés.
func Girar(r model.Receta, foto image.Point, grados int) model.Receta {
	return cambiar(r, foto, func(pasos []model.Paso) []model.Paso {
		grados = ((grados % 360) + 360) % 360
		if n := len(pasos); n > 0 && pasos[n-1].Tipo == model.PasoGiro {
			grados = (grados + int(math.Round(pasos[n-1].Params["grados"]))) % 360
			pasos = pasos[:n-1]
		}
		if grados == 0 {
			return pasos
		}
		return append(pasos, model.Paso{Tipo: model.PasoGiro, Params: map[string]float64{"grados": float64(grados)}})
	})
}

// Espejar da la vuelta al marco: "h", de izquierda a derecha, o "v", de arriba abajo.
func Espejar(r model.Receta, foto image.Point, eje string) model.Receta {
	return cambiar(r, foto, func(pasos []model.Paso) []model.Paso {
		if n := len(pasos); n > 0 && pasos[n-1].Tipo == model.PasoEspejo && pasos[n-1].Eje == eje {
			return pasos[:n-1]
		}
		return append(pasos, model.Paso{Tipo: model.PasoEspejo, Eje: eje})
	})
}

// cambiar pasa los pasos de geometría por `como`, y lleva lo demás al marco que sale.
func cambiar(r model.Receta, foto image.Point, como func([]model.Paso) []model.Paso) model.Receta {
	geometria := []model.Paso{} // sin pasos se escribe [], y no null, que el navegador no espera
	var demas []model.Paso
	for _, p := range r.Clonar().Pasos {
		if p.EsDeGeometria() {
			geometria = append(geometria, p)
		} else {
			demas = append(demas, p)
		}
	}
	antes := render.EncuadreDe(foto, r)
	sale := r.Clonar()
	sale.Pasos = append(como(geometria), demas...)
	m := mudanzaDe(antes, render.EncuadreDe(foto, sale))
	if m.quieta() {
		return sale
	}
	m.todos(sale.Pasos)
	m.ayudas(sale.Ayudas)
	m.siluetas(sale.Seleccion)
	for i := range sale.Selecciones {
		m.siluetas(&sale.Selecciones[i].Mascara)
	}
	return sale
}

// ventana es la que se le pide a un marco: dónde cae en él, y de qué color es lo que se añade.
type ventana struct {
	image.Rectangle
	relleno *Color
}

func rellenoDe(p model.Paso) *Color {
	if _, hay := p.Params["r"]; !hay {
		return nil
	}
	return &Color{p.Params["r"], p.Params["g"], p.Params["b"]}
}

func mismoColor(a, b *Color) bool { return a == b || a != nil && b != nil && *a == *b }

// conVentana pone una al final, o la junta con las que ya había. Recortar, girar y volver a recortar
// son dos pasos, y no tres; y agrandar el lienzo de una foto recortada enseña lo que se recortó.
func conVentana(pasos []model.Paso, foto image.Point, v image.Rectangle, relleno *Color) []model.Paso {
	w := ventana{v, relleno}
	hasta := len(pasos)
	marco := Medidas(model.Receta{Pasos: pasos}, foto)
	for {
		i, suya := anterior(pasos[:hasta], foto, w, marco)
		if i < 0 {
			break
		}
		// Lo que hay detrás de ella mide ahora lo que diga la de antes, y no lo suyo.
		pasos, w = slices.Delete(pasos, i, i+1), suya
		pasos = conMedidas(pasos, i, foto, suya, v.Size())
		hasta, marco = i, Medidas(model.Receta{Pasos: pasos[:i]}, foto)
	}
	if w.Rectangle == (image.Rectangle{Max: marco}) {
		return pasos
	}
	return slices.Insert(pasos, hasta, pasoDe(w, marco))
}

// conMedidas arregla los cambios de tamaño que quedan detrás de una ventana que ha cambiado: al final
// el marco tiene que medir justo lo que se pidió.
func conMedidas(pasos []model.Paso, desde int, foto image.Point, w ventana, fin image.Point) []model.Paso {
	marco := Medidas(model.Receta{Pasos: pasos[:desde]}, foto)
	con := slices.Clone(pasos)
	if w.Rectangle != (image.Rectangle{Max: marco}) {
		con = slices.Insert(con, desde, pasoDe(w, marco))
	}
	for i := len(con) - 1; i >= desde && Medidas(model.Receta{Pasos: con}, foto) != fin; i-- {
		if p := con[i]; p.Tipo == model.PasoTamanyo {
			if deLado(con[i+1:]) {
				fin.X, fin.Y = fin.Y, fin.X
			}
			antes := Medidas(model.Receta{Pasos: con[:i]}, foto)
			p.Params["ancho"], p.Params["alto"] = float64(fin.X)/float64(antes.X), float64(fin.Y)/float64(antes.Y)
			break
		}
	}
	return pasos
}

// deLado dice si unos pasos cambian el ancho por el alto.
func deLado(pasos []model.Paso) (si bool) {
	for _, p := range pasos {
		if p.Tipo == model.PasoGiro && int(math.Round(p.Params["grados"]))%180 != 0 {
			si = !si
		}
	}
	return si
}

func pasoDe(w ventana, marco image.Point) model.Paso {
	fw, fh := float64(marco.X), float64(marco.Y)
	p := model.Paso{Tipo: model.PasoRecorte, Params: map[string]float64{
		"x": float64(w.Min.X) / fw, "y": float64(w.Min.Y) / fh, "ancho": float64(w.Dx()) / fw, "alto": float64(w.Dy()) / fh,
	}}
	if w.In(image.Rectangle{Max: marco}) {
		return p
	}
	p.Tipo = model.PasoLienzo
	if c := w.relleno; c != nil {
		p.Params["r"], p.Params["g"], p.Params["b"] = c[0], c[1], c[2]
	}
	return p
}

// anterior busca el último recorte o lienzo con el que se puede juntar una ventana que va detrás de
// todos esos pasos, y dice cómo queda junta; -1 si no hay ninguno.
func anterior(pasos []model.Paso, foto image.Point, w ventana, marco image.Point) (int, ventana) {
	crece := !w.In(image.Rectangle{Max: marco})
	for i := len(pasos) - 1; i >= 0; i-- {
		p := pasos[i]
		antes := Medidas(model.Receta{Pasos: pasos[:i]}, foto)
		switch p.Tipo {
		case model.PasoRecorte, model.PasoLienzo:
			suyo := render.LienzoDe(p, antes)
			juntas := ventana{w.Add(suyo.Min), w.relleno}
			if p.Tipo == model.PasoLienzo {
				if crece && !mismoColor(rellenoDe(p), w.relleno) {
					return -1, w // lo que ya se añadió es de otro color
				}
				juntas.relleno = rellenoDe(p)
			}
			return i, juntas
		case model.PasoGiro, model.PasoEspejo:
			w.Rectangle = deVuelta(p, w.Rectangle, antes)
		case model.PasoTamanyo:
			// Recortar lo que ya mide lo que se pidió no tiene por qué cambiar cómo se redondeó.
			if !crece {
				return -1, w
			}
			despues := Medidas(model.Receta{Pasos: pasos[:i+1]}, foto)
			w.Rectangle = escalado(w.Rectangle, despues, antes)
		default: // enderezar y corregir la perspectiva: lo de fuera ya no está
			return -1, w
		}
	}
	return -1, w
}

// deVuelta es dónde caía un rectángulo antes de un giro o un espejo, en el marco que había.
func deVuelta(p model.Paso, r image.Rectangle, antes image.Point) image.Rectangle {
	grados := 0
	if p.Tipo == model.PasoGiro {
		grados = ((int(math.Round(p.Params["grados"])) % 360) + 360) % 360
	}
	en := func(q image.Point) image.Point {
		switch {
		case p.Tipo == model.PasoEspejo && p.Eje == "v":
			return image.Pt(q.X, antes.Y-q.Y)
		case p.Tipo == model.PasoEspejo:
			return image.Pt(antes.X-q.X, q.Y)
		case grados == 90:
			return image.Pt(q.Y, antes.Y-q.X)
		case grados == 180:
			return image.Pt(antes.X-q.X, antes.Y-q.Y)
		case grados == 270:
			return image.Pt(antes.X-q.Y, q.X)
		}
		return q
	}
	return image.Rectangle{Min: en(r.Min), Max: en(r.Max)}.Canon()
}

// conTamanyo pone un cambio de tamaño al final, o lo junta con el de antes: reducir y volver a
// agrandar es agrandar desde lo que había. Al vecino y en un dibujo a píxeles, no, que es justo lo
// que se busca.
func conTamanyo(pasos []model.Paso, params map[string]float64) []model.Paso {
	if n := len(pasos); n > 0 && pasos[n-1].Tipo == model.PasoTamanyo {
		antes := pasos[n-1].Params
		quieto := func(q map[string]float64) bool { return q["ancho"] == 1 && q["alto"] == 1 }
		if quieto(params) {
			params["ancho"], params["alto"], params["modo"] = antes["ancho"], antes["alto"], antes["modo"]
			pasos = pasos[:n-1]
		} else if quieto(antes) || seJunta(antes) && seJunta(params) {
			params["ancho"] *= antes["ancho"]
			params["alto"] *= antes["alto"]
			pasos = pasos[:n-1]
		}
	}
	const poco = 1e-9
	if math.Abs(params["ancho"]-1) < poco && math.Abs(params["alto"]-1) < poco {
		if params["ppp"] == 0 {
			return pasos
		}
		params["ancho"], params["alto"], params["modo"] = 1, 1, 0
	}
	return append(pasos, model.Paso{Tipo: model.PasoTamanyo, Params: params})
}

func seJunta(q map[string]float64) bool {
	return q["modo"] != model.RemuestreoVecino && q["modo"] < model.RemuestreoXBR
}
