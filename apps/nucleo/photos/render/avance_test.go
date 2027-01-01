// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"context"
	"fmt"
	"image"
	"math/rand/v2"
	"slices"
	"sync/atomic"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Editar de cualquier manera da lo mismo que pintar cada vez desde el principio.
// VISTO EN ROJO (2026-12-28) guardando más allá de lo que no cambia, empezando por una capa que
// se junta con la de debajo, sin mirar los pasos que no son capas y sin copiar la receta.
func TestLoYaPintadoNoSeNota(t *testing.T) {
	t.Parallel()
	nuevas := lasNuevas(t)
	tipos := make([]domain.TipoPaso, 0, len(nuevas))
	for tipo := range nuevas {
		tipos = append(tipos, tipo)
	}
	slices.Sort(tipos)
	img := alAzar(60, 40, 7)
	origen := image.Pt(120, 80)
	azar := rand.New(rand.NewPCG(1, 2))
	una := func() domain.Paso {
		p := domain.Receta{Pasos: []domain.Paso{nuevas[tipos[azar.IntN(len(tipos))]]}}.Clonar().Pasos[0]
		if azar.IntN(3) == 0 { // de las que se juntan en una pasada
			p = domain.Paso{Tipo: domain.PasoContraste, Params: map[string]float64{"valor": azar.Float64() - 0.5}}
		}
		if azar.IntN(3) == 0 {
			p.Mascara = &domain.Mascara{Tipo: domain.MascaraLineal, Params: map[string]float64{"x0": 0, "y0": 0, "x1": 1, "y1": 0}}
		}
		p.Recorta = azar.IntN(4) == 0
		p.Oculto = azar.IntN(8) == 0
		if azar.IntN(5) == 0 {
			p = domain.Paso{Tipo: domain.PasoGrupo, Pasos: []domain.Paso{p}, Recorta: p.Recorta}
		}
		return p
	}
	var a Avance
	r := domain.Receta{Version: 1}
	aprovechadas := 0
	for vez := range 400 {
		var que string
		switch n, suerte := len(r.Pasos), azar.IntN(36); {
		case n < 3 || (n < 9 && azar.IntN(5) == 0):
			que = "poner"
			r.Pasos = slices.Insert(r.Pasos, azar.IntN(n+1), una())
		case suerte < 6:
			que = "quitar"
			r.Pasos = slices.Delete(r.Pasos, n-1, n)
		case suerte < 11:
			que = "cambiar por otra"
			r.Pasos[n-1] = una()
		case suerte < 13:
			que = "girar"
			r.Pasos = append(r.Pasos, domain.Paso{Tipo: domain.PasoEspejo, Eje: "h"})
		default:
			que = "cambiar"
			p := &r.Pasos[azar.IntN(n)]
			if !p.EsCapa() {
				break
			}
			if p.Params == nil {
				p.Params = map[string]float64{}
			}
			p.Params["opacidad"] = float64(1+azar.IntN(100)) / 100 // en la misma receta
		}
		antes := a.hecho
		if a.img != nil && antes > 0 {
			aprovechadas++
		}
		bien := NRGBA(Capas(img, r, origen))
		if sale := NRGBA(a.Capas(img, r, origen)); !slices.Equal(sale.Pix, bien.Pix) {
			t.Fatalf("la vez %d, después de %s, no da lo mismo (%s)", vez, que, fmt.Sprint(len(r.Pasos)))
		}
	}
	if aprovechadas < 100 {
		t.Errorf("solo ha servido %d veces", aprovechadas)
	}
}

// Moviendo un mando de la última capa, las de debajo no se vuelven a pintar.
func TestDeLasDeDebajoNoSePintaNinguna(t *testing.T) {
	t.Parallel()
	nuevas := lasNuevas(t)
	img, otra := alAzar(60, 40, 7), alAzar(60, 40, 8)
	for _, ultima := range []domain.Paso{
		nuevas[domain.PasoDesenfoque],
		{Tipo: domain.PasoGrupo, Params: map[string]float64{}, Pasos: []domain.Paso{nuevas[domain.PasoInvertir]}},
	} {
		r := domain.Receta{Version: 1, Pasos: []domain.Paso{
			nuevas[domain.PasoMediana], nuevas[domain.PasoBilateral], nuevas[domain.PasoInvertir], ultima,
		}}.Clonar()
		var a Avance
		for i, bien := range []int{0, 3, 3, 3} {
			r.Pasos[3].Params["opacidad"] = 0.1 * float64(i+1)
			a.Capas(img, r, img.Rect.Size())
			if a.hecho != bien {
				t.Errorf("%s: la vez %d se acuerda de %d capas, y no de %d", ultima.Tipo, i, a.hecho, bien)
			}
		}
		a.Capas(otra, r, img.Rect.Size())
		if a.hecho != 0 {
			t.Errorf("%s: se acuerda de otra foto", ultima.Tipo)
		}
	}
}

// La foto entera se pinta sin guardar otra.
func TestLaFotoEnteraNoSeGuarda(t *testing.T) {
	t.Parallel()
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{
		lasNuevas(t)[domain.PasoInvertir], {Tipo: domain.PasoGrupo, Pasos: []domain.Paso{lasNuevas(t)[domain.PasoInvertir]}},
	}}
	for _, c := range []struct {
		alto   int
		guarda bool
	}{{16, true}, {maxAvance/64 + 1, false}} {
		var a Avance
		img := image.NewNRGBA(image.Rect(0, 0, 64, c.alto))
		a.Capas(img, r, img.Rect.Size())
		a.Capas(img, r, img.Rect.Size())
		if (a.img != nil) != c.guarda {
			t.Errorf("con %d de alto, guarda = %v", c.alto, a.img != nil)
		}
	}
}

// Dejarlo a medias no deja nada a medio hacer para la siguiente, y sin dejarlo da lo mismo. VISTO EN ROJO
// (2026-12-30) sin parar, y guardando lo que quedó a medias.
func TestLoDejadoAMediasNoSeAprovecha(t *testing.T) {
	t.Parallel()
	img, origen := alAzar(300, 200, 3), image.Pt(300, 200)
	raya := func(y float64) domain.Trazo {
		return domain.Trazo{Radio: 0.02, Dureza: 1, Params: map[string]float64{"r": 1}, Puntos: []float64{0.05, y, 0.95, y, 0.05, y + 0.1}}
	}
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{
		{Tipo: domain.PasoDesenfoque, Params: map[string]float64{"radio": 0.01, "opacidad": 0.5}},
		{Tipo: domain.PasoPintura, Trazos: []domain.Trazo{raya(0.1), raya(0.4), raya(0.7)}},
		{Tipo: domain.PasoDesenfoque, Params: map[string]float64{"radio": 0.02, "opacidad": 0.5}},
	}}
	quiero := NRGBA(new(Avance).Capas(img, r, origen))
	if hay := NRGBA(new(Avance).CapasHasta(t.Context(), img, r, origen)); !slices.Equal(hay.Pix, quiero.Pix) {
		t.Fatal("sin dejarlo no sale lo mismo")
	}
	for cuando := range 20 {
		ctx := &seCansa{Context: t.Context()}
		ctx.quedan.Store(int64(cuando))
		a := Avance{Otras: OtrasDeEditar(nil)}
		otras := a.Otras
		a.CapasHasta(ctx, img, r, origen)
		if ctx.Err() == nil {
			t.Fatalf("a la %d no se ha mirado si seguir", cuando)
		}
		if a.Otras != otras {
			t.Fatal("se olvida de dónde salen las otras fotos")
		}
		if hay := NRGBA(a.Capas(img, r, origen)); !slices.Equal(hay.Pix, quiero.Pix) {
			t.Fatalf("dejada a la %d, la siguiente sale distinta", cuando)
		}
	}
}

// seCansa es una que se cancela a la de tantas que se le pregunta.
type seCansa struct {
	context.Context
	quedan atomic.Int64
}

func (c *seCansa) Err() error {
	if c.quedan.Add(-1) < 0 {
		return context.Canceled
	}
	return nil
}
