// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pintando

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

type casos struct {
	DeFabrica Mandos
	Puntas    []struct {
		Punta   model.Punta
		Mandos  json.RawMessage
		Queda   *model.Punta
		Canales []string
	}
	Trazos []struct {
		Mandos   json.RawMessage
		Color    *DeColor
		Parecido *DeParecido
		Queda    model.Trazo
	}
	Mas, Borra []struct {
		Paso, Queda model.Paso
		Trazo       model.Trazo
		Punta       *model.Punta
		Corte       *model.Mascara
	}
	Siguen []struct {
		A, B model.Paso
		Si   bool
	}
	Cogidos []struct {
		Punta, Queda model.Punta
		Pone, Con    map[string]float64
	}
	DeEntrada Opciones
	Puesto    Puesto
	Obras     []struct {
		H, Mezcla string
		Op        map[string]float64
		Alterna   bool
		Queda     Obra
	}
	Ajustes []struct {
		Capa   model.Paso
		Op     map[string]float64
		Borrar bool
		Queda  Obra
	}
	EnLaMascara []struct {
		Paso, Queda model.Paso
		Trazo       model.Trazo
		Punta       *model.Punta
	}
	Pintadas []struct {
		Obra
		Nombre    string
		Receta    model.Receta
		N         int
		Trazo     model.Trazo
		Seleccion *model.Mascara
		Fallo     string
		Queda     model.Receta
		En        int
	}
}

func deTestdata(t *testing.T) (c casos) {
	t.Helper()
	crudo, err := os.ReadFile("testdata/pintando.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func (c casos) con(t *testing.T, crudo json.RawMessage) Mandos {
	t.Helper()
	m := c.DeFabrica
	if err := json.Unmarshal(crudo, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func igual(t *testing.T, que string, n int, sale, quiere any) {
	t.Helper()
	if a, b := escrito(sale), escrito(quiere); !slices.Equal(a, b) {
		t.Errorf("%s %d:\n  sale   %s\n  y toca %s", que, n, a, b)
	}
}

// Los mismos que pasa `editor/pintando.test.ts`.
func TestLosCasosDeLaWeb(t *testing.T) {
	c := deTestdata(t)
	for i, x := range c.Puntas {
		p := PuntaCon(x.Punta, c.con(t, x.Mandos))
		igual(t, "la punta", i, p, x.Queda)
		if !slices.Equal(CanalesDe(p), x.Canales) {
			t.Errorf("la punta %d pide %v, y no %v", i, CanalesDe(p), x.Canales)
		}
	}
	for i, x := range c.Trazos {
		igual(t, "el trazo", i, TrazoCon(c.con(t, x.Mandos), x.Color, x.Parecido), x.Queda)
	}
	for i, x := range c.Mas {
		antes := string(escrito(x.Paso))
		p, cabe := ConTrazoMas(x.Paso, x.Trazo, x.Punta)
		igual(t, "con uno más", i, p, x.Queda)
		if !cabe || antes != string(escrito(x.Paso)) {
			t.Errorf("con uno más %d: no cabe, o ha cambiado el de antes", i)
		}
	}
	for i, x := range c.Borra {
		antes := string(escrito(x.Paso))
		p, cabe := SinLoDe(x.Paso, x.Trazo, x.Punta, x.Corte)
		igual(t, "borrado", i, p, x.Queda)
		if !cabe || antes != string(escrito(x.Paso)) {
			t.Errorf("borrado %d: no cabe, o ha cambiado el de antes", i)
		}
		if err := (model.Receta{Version: 1, Pasos: []model.Paso{p}}).Valida(); err != nil {
			t.Errorf("borrado %d: %v", i, err)
		}
	}
	for i, x := range c.Siguen {
		if MismaCapa(x.A, x.B) != x.Si {
			t.Errorf("seguir %d: %v", i, !x.Si)
		}
	}
}

func TestLasHerramientasDeLaWeb(t *testing.T) {
	c := deTestdata(t)
	if !maps.Equal(DeEntrada(), c.DeEntrada) {
		t.Errorf("se empieza con %v, y toca %v", DeEntrada(), c.DeEntrada)
	}
	for i, x := range c.Cogidos {
		igual(t, "lo que pone un pincel", i, AlCoger(x.Punta), x.Pone)
		igual(t, "un pincel como está", i, ComoEsta(x.Punta, DeEntrada().Con(x.Pone).Con(x.Con)), x.Queda)
	}
	for i, x := range c.Obras {
		q := c.Puesto
		q.Mezcla = x.Mezcla
		igual(t, "la obra", i, ObraDe(x.H, DeEntrada().Con(x.Op), q, x.Alterna), x.Queda)
	}
	for i, x := range c.Ajustes {
		igual(t, "la del pincel de ajuste", i, ObraDeAjuste(x.Capa, DeEntrada().Con(x.Op), c.Puesto, x.Borrar), x.Queda)
	}
	for i, x := range c.EnLaMascara {
		antes := string(escrito(x.Paso))
		p, cabe := EnSuMascara(x.Paso, x.Trazo, x.Punta)
		igual(t, "en su máscara", i, p, x.Queda)
		if !cabe || antes != string(escrito(x.Paso)) {
			t.Errorf("en su máscara %d: no cabe, o ha cambiado la de antes", i)
		}
	}
	for i, x := range c.Pintadas {
		antes := string(escrito(x.Receta))
		r, n, err := Pintado(x.Receta, x.N, x.Obra, x.Trazo, x.Seleccion)
		if antes != string(escrito(x.Receta)) {
			t.Errorf("%s: ha cambiado la de antes", x.Nombre)
		}
		if x.Fallo != "" {
			if !errors.Is(err, map[string]error{"bloqueada": ErrBloqueada, "llena": ErrLlena}[x.Fallo]) {
				t.Errorf("%s: sale %v", x.Nombre, err)
			}
			continue
		}
		igual(t, x.Nombre, i, r, x.Queda)
		if err != nil || n != x.En || r.Valida() != nil {
			t.Errorf("%s: en la %d y no en la %d: %v %v", x.Nombre, n, x.En, err, r.Valida())
		}
	}
	for modo, quiere := range []float64{13, 0.03, 13} {
		op := DeEntrada().Con(map[string]float64{"estabiliza": float64(modo)})
		if m, largo := op.Estabilizador(); m != modo || largo != quiere {
			t.Errorf("el estabilizador %d es %d de %v", modo, m, largo)
		}
	}
}

func TestNoCabenMasPuntas(t *testing.T) {
	p := model.Paso{Tipo: model.PasoPintura}
	trazo := model.Trazo{Radio: 0.1, Dureza: 1, Puntos: []float64{0.5, 0.5}}
	con := func(flujo int) *model.Punta {
		return &model.Punta{Params: map[string]float64{"flujo": float64(flujo) / 100}}
	}
	for i := range model.MaxPuntas {
		q, cabe := ConTrazoMas(p, trazo, con(i))
		if p = q; !cabe {
			t.Fatalf("la %d ya no cabe", i)
		}
	}
	if q, cabe := ConTrazoMas(p, trazo, con(99)); cabe || len(q.Trazos) != model.MaxPuntas {
		t.Error("le cabe una de más")
	}
	if q, cabe := ConTrazoMas(p, trazo, con(3)); !cabe || q.Trazos[model.MaxPuntas].Punta != 4 {
		t.Error("una de las que ya tiene sí cabe")
	}
}
