// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"log/slog"
	"maps"
	"math"
	"reflect"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	caja "git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
)

// # Lo seleccionado, en otro sitio
//
// En una capa —que se lleva, se estira y se gira por el trozo que se ve de ella, y no por la foto
// entera de la que sale—, tapado con lo de alrededor o en el portapapeles.

// loQueQueda es lo que hay donde estaba lo que se pasa a una capa: lo mismo, o el hueco tapado con lo
// de alrededor. Dejarlo vacío se elige luego en su panel.
type loQueQueda float64

const (
	quedaIgual   loQueQueda = 0
	quedaRelleno loQueQueda = 2
)

func (t *taller) copiarSeleccion(queda loQueQueda) {
	e := t.editor()
	if e == nil || e.seleccionada() == nil {
		return
	}
	k, foto := seleccion.ComoMascara(*e.seleccionada()), e.origen()
	params := seleccion.SinMover(seleccion.Punto{float64(foto.X), float64(foto.Y)})
	params["opacidad"], params["hueco"] = 1, float64(queda)
	t.usar(herramientaMover)
	t.ponerPaso(api.PasoReceta{Tipo: model.PasoCopia, Params: params, Mascara: &k})
}

// otraIgual deja lo seleccionado en una capa o, sin nada seleccionado, otra como la elegida.
func (t *taller) otraIgual() {
	switch e := t.editor(); {
	case e == nil:
	case e.seleccionada() != nil:
		t.copiarSeleccion(quedaIgual)
	case e.capaElegida >= 0:
		t.duplicar(e.elegidas())
	}
}

// rellenarSeleccion la tapa con trozos de lo de alrededor, elegidos por lo que se parecen.
func (t *taller) rellenarSeleccion() {
	e := t.editor()
	if e == nil || e.seleccionada() == nil || seleccion.EsToda(e.seleccionada()) {
		return
	}
	k := seleccion.ComoMascara(*e.seleccionada())
	t.ponerPaso(api.PasoReceta{Tipo: model.PasoRellenar, Mascara: &k})
}

// ---- El portapapeles ----

// alPortapapeles deja lo que se ve de lo seleccionado, sin lo que sobra alrededor.
func (t *taller) alPortapapeles() {
	e := t.editor()
	if e == nil || e.seleccionada() == nil {
		return
	}
	foto, r, k, origen := e.original, model.Receta(e.receta).Clonar(), e.seleccionada(), e.origen()
	otras := render.OtrasDeEditar(e.otras.buscar)
	t.a.enSesion(func(vida context.Context) {
		datos, err := recortada(foto, r, k, otras, origen)
		if err == nil {
			err = ponerImagen(vida, datos)
		}
		if err != nil {
			slog.Warn("photos: lo seleccionado no ha llegado al portapapeles", "error", err)
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		t.a.deVueltaA(e, func() {
			if err != nil {
				t.avisar("editor.selNotCopied")
			} else {
				t.avisar("editor.selCopied")
			}
		})
	})
}

var errNadaCogido = errors.New("photos: la selección no coge nada")

// recortada es la foto con su receta, solo en lo que coge esa selección, en un PNG.
func recortada(foto *image.NRGBA, r model.Receta, k *model.Mascara, otras *render.Otras, origen image.Point) ([]byte, error) {
	fuente := fuenteDe(foto, api.Receta(r), render.Previa{Origen: origen, Lado: ladoFuente})
	coge := render.Cobertura(fuente, fuente, r, k, origen, otras)
	z, hay := caja.PiezaDe(coge, float64(fuente.Rect.Dx()), float64(fuente.Rect.Dy()))
	if !hay {
		return nil, errNadaCogido
	}
	pintada := (&render.Avance{Otras: otras}).Capas(fuente, r, origen)
	trozo := image.Rect(0, 0, int(z.W), int(z.H)).Add(image.Pt(int(z.CX-z.W/2), int(z.CY-z.H/2)))
	hoja := image.NewNRGBA(image.Rect(0, 0, trozo.Dx(), trozo.Dy()))
	draw.DrawMask(hoja, hoja.Rect, pintada, pintada.Bounds().Min.Add(trozo.Min), coge, coge.Rect.Min.Add(trozo.Min), draw.Src)
	var sale bytes.Buffer
	err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&sale, hoja)
	return sale.Bytes(), err
}

// ---- Llevar una copia ----

// piezaPuesta es lo que ocupa en la foto lo que lleva la copia elegida.
type piezaPuesta struct {
	loQueCoge
	de    *image.Alpha
	pieza caja.Pieza
}

// piezaDe la dice; falso mientras se mira. La que no coge nada se lleva por la foto entera.
func (t *taller) piezaDe(capa api.PasoReceta) (caja.Pieza, bool) {
	p := &t.trozo
	coge := t.cobertura(&p.loQueCoge, model.RecetaVacia(), t.enLaMesa(), capa.Mascara)
	if coge == nil || !reflect.DeepEqual(p.k, capa.Mascara) {
		return caja.Pieza{}, false
	}
	if coge != p.de {
		w, h := t.a.ed.medidas()
		pieza, hay := caja.PiezaDe(coge, w, h)
		if !hay {
			pieza = caja.Pieza{CX: w / 2, CY: h / 2, W: w, H: h}
		}
		p.pieza = pieza
		p.de = coge
	}
	return p.pieza, true
}

// medidas son las de la foto de partida.
func (e *estadoEditor) medidas() (w, h float64) {
	return float64(e.origen().X), float64(e.origen().Y)
}

// desdeAqui es cómo se lleva una capa desde donde está, en fracciones del marco; nil si aún no se
// puede.
func (t *taller) desdeAqui(capa api.PasoReceta) func(p *api.PasoReceta, d punto) {
	x, y := capa.Params["x"], capa.Params["y"]
	if capa.Tipo != model.PasoCopia {
		return func(p *api.PasoReceta, d punto) { ponerSitio(p, x+d[0], y+d[1]) }
	}
	z, hay := t.piezaDe(capa)
	if !hay {
		return nil
	}
	en := t.a.ed.encuadre()
	w, h := t.a.ed.medidas()
	x, y = deLaPieza(capa, w, h, z)
	x, y = en.AMarco(x, y)
	return func(p *api.PasoReceta, d punto) {
		u, v := en.AFoto(x+d[0], y+d[1])
		conPieza(p, w, h, z, func(q map[string]float64) map[string]float64 { return conSitio(q, u, v) })
	}
}

func deLaPieza(capa api.PasoReceta, w, h float64, z caja.Pieza) (x, y float64) {
	q := caja.APieza(capa.Params, w, h, z)
	return q["x"], q["y"]
}

// conPieza cambia la copia por el sitio de lo que se ve de ella.
func conPieza(p *api.PasoReceta, w, h float64, z caja.Pieza, como func(q map[string]float64) map[string]float64) {
	p.Params = caja.DePieza(como(caja.APieza(p.Params, w, h, z)), w, h, z)
}

func conSitio(q map[string]float64, x, y float64) map[string]float64 {
	q = maps.Clone(q)
	q["x"], q["y"] = x, y
	return q
}

// asasDeCopia son las de lo que se ve de ella, y la línea de su caja.
func asasDeCopia(capa api.PasoReceta, en render.Encuadre, w, h float64, z caja.Pieza) (asas []asaDeCapa, borde []punto) {
	return asasEnLaFoto(caja.APieza(capa.Params, w, h, z), caja.Punto{z.W, z.H}, en, w, h, conSitioEnPx(w, h),
		func(como sitioLlevado) asaDeCapa {
			return asaDeCapa{mover: func(p *api.PasoReceta, a punto) {
				conPieza(p, w, h, z, func(q map[string]float64) map[string]float64 { return como(q, deMarcoAPx(en, a, w, h)) })
			}}
		})
}

// ---- Lo que va con la foto de partida, y no con el marco ----

// sitioLlevado es cómo queda un sitio —como el de una capa de imagen— al llevarle un asa a ese punto,
// en píxeles de la foto de partida.
type sitioLlevado func(q map[string]float64, a caja.Punto) map[string]float64

func conSitioEnPx(w, h float64) sitioLlevado {
	return func(q map[string]float64, a caja.Punto) map[string]float64 { return conSitio(q, a[0]/w, a[1]/h) }
}

func deMarcoAPx(en render.Encuadre, a punto, w, h float64) caja.Punto {
	x, y := en.AFoto(a[0], a[1])
	return caja.Punto{x * w, y * h}
}

// asasEnLaFoto son las de algo que mide `imagen` y está en `q`: las ocho de estirarlo, la del centro,
// que hace `centro`, y la de girarlo; y la línea de su caja. `una` las lleva a lo que se cambia.
func asasEnLaFoto(q map[string]float64, imagen caja.Punto, en render.Encuadre, w, h float64, centro sitioLlevado, una func(sitioLlevado) asaDeCapa) (asas []asaDeCapa, borde []punto) {
	c := caja.De(q, w, h, imagen[0], imagen[1])
	ancho, alto := en.Medidas()
	enElMarco := func(p caja.Punto) punto {
		x, y := en.AMarco(p[0]/w, p[1]/h)
		return punto{x, y}
	}
	poner := func(donde caja.Punto, como sitioLlevado) *asaDeCapa {
		a := una(como)
		a.en = enElMarco(donde)
		asas = append(asas, a)
		return &asas[len(asas)-1]
	}
	for _, cual := range caja.Asas {
		recta := porSuRecta(ancho, alto, enElMarco(c.Donde(cual)), enElMarco(c.Donde(deEnfrente(cual))))
		poner(c.Donde(cual), func(q map[string]float64, a caja.Punto) map[string]float64 {
			return caja.ConAsa(q, w, h, imagen[0], imagen[1], cual, a, mayusPulsada())
		}).pega = func(p punto) (punto, comoVa) {
			if esEsquina(cual) && mayusPulsada() { // va suelta, por donde vaya el puntero
				return p, comoVa{}
			}
			return recta(p)
		}
	}
	elCentro := poner(caja.Punto{c.CX, c.CY}, centro)
	for _, a := range asas {
		elCentro.claves = append(elCentro.claves, a.en)
	}
	medio := elCentro.en
	giro := poner(caja.Punto{c.CX + c.Sen*c.H/2, c.CY - c.Cos*c.H/2}, func(q map[string]float64, a caja.Punto) map[string]float64 {
		return caja.ConGiro(q, w, h, a, mayusPulsada())
	})
	giro.suelta = true
	dx, dy := (giro.en[0]-medio[0])*ancho, (giro.en[1]-medio[1])*alto
	if largo := math.Hypot(dx, dy); largo > 0 {
		giro.fuera = punto{dx / largo, dy / largo}
	}
	for _, a := range [...]caja.Asa{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}, {-1, -1}} {
		borde = append(borde, enElMarco(c.Donde(a)))
	}
	return asas, borde
}
