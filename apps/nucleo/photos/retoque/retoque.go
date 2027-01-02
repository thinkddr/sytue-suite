// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package retoque es lo que las herramientas de retocar de Sytue Photos escriben en la receta: de
// dónde copia un trazo, cómo llega lo copiado y qué pasa al llevar un parche a otro sitio.
//
// El navegador hace lo mismo en `apps/frontend/apps/photos/src/editor/catalogo-retoque.ts`, y los
// dos pasan los casos de `testdata/retoque.json`.
package retoque

import (
	"image"
	"maps"
	"math"
	"reflect"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/zona"
)

// Punto son una x y una y, casi siempre en fracciones de la foto de partida.
type Punto = zona.Punto

func redondeado(v float64) float64 { return math.Floor(v*1e4+0.5) / 1e4 }

func enUno(v float64) float64 { return redondeado(min(1, max(-1, v))) }

// Copiando es de dónde se copia: a cuánto está, y el punto que se pintó con lo que hay justo ahí.
type Copiando struct{ Desfase, Pivote Punto }

// Desde es lo que copia un trazo que empieza en `p`, si el origen es ese.
func Desde(origen, p Punto) Copiando {
	return Copiando{
		Desfase: Punto{enUno(origen[0] - p[0]), enUno(origen[1] - p[1])},
		Pivote:  Punto{redondeado(p[0]), redondeado(p[1])},
	}
}

// Los mandos de lo que se copia, por el nombre de su parámetro, y lo que valen si no se tocan.
var (
	deLoCopiado = map[string]float64{"giro": 0, "escala": 1, "espejoh": 0, "espejov": 0}
	deCorregir  = []string{"solotextura", "transparente"}
)

// Params son los parámetros que añaden los mandos a un trazo que copia: solo los que cambian algo.
// `pivote` es el punto alrededor del que gira y crece.
func Params(mandos map[string]float64, tipo model.TipoPaso, pivote *Punto) map[string]float64 {
	params := map[string]float64{}
	for p, quieto := range deLoCopiado {
		if v := mandos[p]; v != quieto {
			params[p] = v
		}
	}
	if len(params) > 0 && pivote != nil {
		params["x"], params["y"] = pivote[0], pivote[1]
	}
	if tipo == model.PasoCorregir {
		for _, p := range deCorregir {
			if v := mandos[p]; v != 0 {
				params[p] = v
			}
		}
	}
	return params
}

// Sitio es de dónde sale lo que se pinta en `p`, en una foto de w×h.
func Sitio(mandos map[string]float64, p Punto, de Copiando, w, h float64) Punto {
	sen, cos := math.Sincos(mandos["giro"] * math.Pi / 180)
	dx, dy := (p[0]-de.Pivote[0])*w, (p[1]-de.Pivote[1])*h
	u, v := (dx*cos+dy*sen)/mandos["escala"], (dy*cos-dx*sen)/mandos["escala"]
	if mandos["espejoh"] != 0 {
		u = -u
	}
	if mandos["espejov"] != 0 {
		v = -v
	}
	return Punto{de.Pivote[0] + de.Desfase[0] + u/w, de.Pivote[1] + de.Desfase[1] + v/h}
}

// Pinceladas son los trazos de un paso de retoque, que recortado por una selección los lleva en la
// primera parte de su máscara.
func Pinceladas(p model.Paso) []model.Trazo {
	switch k := p.Mascara; {
	case k == nil:
		return nil
	case k.Tipo == model.MascaraCompuesta && len(k.Partes) > 0:
		return k.Partes[0].Trazos
	default:
		return k.Trazos
	}
}

// ConTrazo añade un trazo a un paso de retoque.
func ConTrazo(p model.Paso, t model.Trazo) model.Paso {
	p = p.Clonar()
	pincel := p.Mascara
	if pincel == nil {
		pincel = &model.Mascara{Tipo: model.MascaraPincel}
		p.Mascara = pincel
	}
	if pincel.Tipo == model.MascaraCompuesta && len(pincel.Partes) > 0 {
		pincel = &pincel.Partes[0]
	}
	pincel.Trazos = append(pincel.Trazos, t)
	return p
}

// Centro es el de lo que ocupan unos trazos.
func Centro(trazos []model.Trazo) Punto {
	desde, hasta := Punto{math.Inf(1), math.Inf(1)}, Punto{math.Inf(-1), math.Inf(-1)}
	for _, t := range trazos {
		for i, v := range t.Puntos {
			desde[i%2], hasta[i%2] = min(desde[i%2], v), max(hasta[i%2], v)
		}
	}
	if hasta[0] < desde[0] {
		return Punto{0.5, 0.5}
	}
	return Punto{(desde[0] + hasta[0]) / 2, (desde[1] + hasta[1]) / 2}
}

// Parche es la zona de uno, que es lo que se rodeó; falso si se pintó con el pincel.
func Parche(p model.Paso) (model.Trazo, bool) {
	if t := Pinceladas(p); p.Tipo == model.PasoCorregir && len(t) > 0 && t[0].EsZona() {
		return t[0], true
	}
	return model.Trazo{}, false
}

// EnElParche dice si ese punto está en un parche, o en el sitio del que copia.
func EnElParche(p model.Paso, en Punto) bool {
	t, hay := Parche(p)
	return hay && (rodea(t, en) || rodea(t, Punto{en[0] - p.Params["dx"], en[1] - p.Params["dy"]}))
}

func rodea(t model.Trazo, p Punto) (dentro bool) {
	n := len(t.Puntos) / 2
	for i := range n {
		j := (i + 1) % n
		ax, ay, bx, by := t.Puntos[2*i], t.Puntos[2*i+1], t.Puntos[2*j], t.Puntos[2*j+1]
		if (ay <= p[1]) != (by <= p[1]) && p[0] < ax+(p[1]-ay)*(bx-ax)/(by-ay) {
			dentro = !dentro
		}
	}
	return dentro
}

// Llevado es un parche arrastrado `d`: tapando, cambia de dónde copia; copiando, dónde cae la copia.
func Llevado(p model.Paso, d Punto, copiando bool) model.Paso {
	p = p.Clonar()
	params := maps.Clone(p.Params)
	p.Params = params
	if !copiando {
		params["dx"], params["dy"] = enUno(params["dx"]+d[0]), enUno(params["dy"]+d[1])
		return p
	}
	params["dx"], params["dy"] = enUno(params["dx"]-d[0]), enUno(params["dy"]-d[1])
	if x, hay := params["x"]; hay {
		params["x"], params["y"] = redondeado(x+d[0]), redondeado(params["y"]+d[1])
	}
	for _, t := range Pinceladas(p) {
		for i := range t.Puntos {
			t.Puntos[i] = zona.AlAlcance(t.Puntos[i] + d[i%2])
		}
	}
	return p
}

// Mismo dice si es el mismo retoque y se puede seguir en `a`. La opacidad es de lo ya pintado.
func Mismo(a, b model.Paso) bool {
	suyos := maps.Clone(a.Params)
	delete(suyos, "opacidad")
	return a.Tipo == b.Tipo && !a.Bloqueo && a.Mezcla == "" && maps.Equal(suyos, b.Params) &&
		reflect.DeepEqual(corte(a), corte(b))
}

// corte es lo que recorta un retoque: las partes de su máscara, menos el pincel.
func corte(p model.Paso) []model.Mascara {
	if p.Mascara == nil || len(p.Mascara.Partes) < 2 {
		return nil
	}
	return p.Mascara.Partes[1:]
}

// Dentro dice si todo lo que pinta un trazo está cogido del todo: recortarlo no cambiaría nada. De
// una zona no basta con mirar su línea, y no se sabe.
func Dentro(coge *image.Alpha, en render.Encuadre, t model.Trazo) bool {
	if t.EsZona() {
		return false
	}
	rx, ry := en.LargoEnElMarco()
	rx, ry = t.Radio*rx, t.Radio*ry
	cogido := func(u, v float64) bool {
		return u >= 0 && v >= 0 && u < 1 && v < 1 &&
			coge.AlphaAt(coge.Rect.Min.X+int(u*float64(coge.Rect.Dx())), coge.Rect.Min.Y+int(v*float64(coge.Rect.Dy()))).A == 255
	}
	n := len(t.Puntos) / 2
	for i := range n {
		x0, y0 := en.AMarco(t.Puntos[2*i], t.Puntos[2*i+1])
		x1, y1 := x0, y0
		if i+1 < n {
			x1, y1 = en.AMarco(t.Puntos[2*i+2], t.Puntos[2*i+3])
		}
		pasos := max(1, math.Ceil(math.Hypot((x1-x0)/rx, (y1-y0)/ry)*2))
		for k := 0.0; k < pasos; k++ {
			x, y := x0+(x1-x0)*k/pasos, y0+(y1-y0)*k/pasos
			for j := range 12 {
				sen, cos := math.Sincos(float64(j) / 12 * 2 * math.Pi)
				if !cogido(x+cos*rx, y+sen*ry) {
					return false
				}
			}
		}
	}
	return true
}
