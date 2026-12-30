// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package historia

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

type orden struct {
	Receta   *model.Receta `json:"receta,omitempty"`
	Ir       int           `json:"ir,omitempty"`
	Otro     int           `json:"otro,omitempty"`
	Captura  *string       `json:"captura,omitempty"`
	Cuando   int64         `json:"cuando,omitempty"`
	Quita    int64         `json:"quita,omitempty"`
	Restaura int64         `json:"restaura,omitempty"`
}

type casos struct {
	Cambios []struct {
		Nombre  string         `json:"nombre"`
		Antes   *model.Receta  `json:"antes"`
		Habia   *model.Mascara `json:"habia"`
		Ahora   model.Receta   `json:"ahora"`
		Cogido  *model.Mascara `json:"cogido"`
		Captura string         `json:"captura"`
		Que     string         `json:"que"`
		Tipo    model.TipoPaso `json:"tipo"`
		Parte   string         `json:"parte"`
	} `json:"cambios"`
	Guardar []struct {
		Nombre string            `json:"nombre"`
		Receta model.Receta      `json:"receta"`
		Hace   []json.RawMessage `json:"hace"`
		Bytes  int               `json:"bytes"`
		Queda  json.RawMessage   `json:"queda"`
	} `json:"guardar"`
}

const fichero = "testdata/casos.json"

func losCasos(t *testing.T) (c casos) {
	t.Helper()
	crudo, err := os.ReadFile(fichero)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestQueCambioLoDiceComoLaWeb(t *testing.T) {
	for _, c := range losCasos(t).Cambios {
		if err := c.Ahora.Valida(); err != nil {
			t.Errorf("%s: %v", c.Nombre, err)
		}
		var antes *Momento
		if c.Antes != nil {
			c.Antes.Seleccion = c.Habia
			antes = &Momento{Receta: *c.Antes}
		}
		c.Ahora.Seleccion = c.Cogido
		sale := QueCambio(antes, Momento{Receta: c.Ahora, Captura: c.Captura})
		if sale.Que != c.Que || sale.Paso.Tipo != c.Tipo || sale.Parte != c.Parte {
			t.Errorf("%s: %s de %q en %q", c.Nombre, sale.Que, sale.Paso.Tipo, sale.Parte)
		}
	}
}

// hacer cumple una orden de los casos.
func hacer(t *testing.T, h Historial, crudo json.RawMessage, cuando int64) Historial {
	t.Helper()
	var o orden
	if err := json.Unmarshal(crudo, &o); err != nil {
		t.Fatal(err)
	}
	var campos map[string]json.RawMessage
	_ = json.Unmarshal(crudo, &campos)
	if coge, hay := campos["coge"]; hay {
		r := h.Receta
		r.Seleccion = nil
		if err := json.Unmarshal(coge, &r.Seleccion); err != nil {
			t.Fatal(err)
		}
		return h.Con(r, "", cuando)
	}
	if o.Cuando != 0 {
		cuando = o.Cuando
	}
	switch {
	case o.Receta != nil:
		o.Receta.Seleccion = h.Receta.Seleccion
		return h.Con(*o.Receta, "", cuando)
	case o.Ir != 0:
		return h.IrA(o.Ir)
	case o.Otro != 0:
		return h.OtroFuturo(o.Otro)
	case o.Captura != nil:
		return h.ConCaptura(*o.Captura, cuando)
	case o.Quita != 0:
		return h.SinCaptura(o.Quita)
	}
	c := h.Captura(o.Restaura)
	return h.Restaurada(*c, c.Nombre, cuando)
}

func TestLoQueSeGuardaEsLoDeLaWeb(t *testing.T) {
	todos := losCasos(t)
	cambia := os.Getenv("ACTUALIZAR_HISTORIA") != ""
	for i, c := range todos.Guardar {
		h := De(c.Receta)
		for k, o := range c.Hace {
			h = hacer(t, h, o, int64(k+1)*1000)
		}
		sale := h.ParaGuardar(c.Bytes)
		if err := sale.Valida(); err != nil {
			t.Errorf("%s: %v", c.Nombre, err)
		}
		crudo, err := json.Marshal(sale)
		if err != nil {
			t.Fatal(err)
		}
		if cambia {
			todos.Guardar[i].Queda = crudo
			continue
		}
		var es, debe any
		_, _ = json.Unmarshal(crudo, &es), json.Unmarshal(c.Queda, &debe)
		if !reflect.DeepEqual(es, debe) {
			t.Errorf("%s:\n  %s\n  %s", c.Nombre, crudo, c.Queda)
		}
		// Abrirla y guardarla otra vez sin tocarla es lo mismo.
		if otra := De(sale).ParaGuardar(c.Bytes); !reflect.DeepEqual(otra, sale) {
			t.Errorf("%s: abrirla y guardarla la cambia:\n  %+v\n  %+v", c.Nombre, otra, sale)
		}
	}
	if cambia {
		var entero map[string]any
		crudo, _ := os.ReadFile(fichero)
		_ = json.Unmarshal(crudo, &entero)
		for i, c := range entero["guardar"].([]any) { //nolint:forcetypeassert // es el fichero de al lado
			c.(map[string]any)["queda"] = todos.Guardar[i].Queda //nolint:forcetypeassert // ídem
		}
		crudo, _ = json.MarshalIndent(entero, "", "  ")
		if err := os.WriteFile(fichero, append(crudo, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func deNumero(n int) model.Receta {
	r := model.RecetaVacia()
	r.Pasos = append(r.Pasos, model.Paso{Tipo: model.PasoInvertir, Nombre: string(rune('a' + n%26)), Params: map[string]float64{"opacidad": float64(n%100) / 100}})
	return r
}

func TestElHistorialNoCreceSinFin(t *testing.T) {
	h := De(model.RecetaVacia())
	for n := range model.MaxMomentos + 40 {
		h = h.Con(deNumero(n), "", int64(n))
	}
	linea := h.Linea()
	if len(linea) != model.MaxMomentos || linea[0].Antes != 0 || linea[len(linea)-1].ID != h.Ahora() {
		t.Fatalf("quedan %d, y el primero va detrás del %d", len(linea), linea[0].Antes)
	}
	if !reflect.DeepEqual(linea[0].Receta, deNumero(40)) {
		t.Errorf("no se ha olvidado lo más viejo: %+v", linea[0].Receta)
	}
	if err := h.ParaGuardar(MaxBytes).Valida(); err != nil {
		t.Error(err)
	}
}

func TestOlvidarElPrincipioSeLlevaSusOtrosFuturos(t *testing.T) {
	h := De(model.RecetaVacia())
	h = h.Con(deNumero(1), "", 0).Deshacer().Con(deNumero(2), "", 0).Con(deNumero(3), "", 0)
	q := h.podado()
	if len(q.momentos) != 2 || q.momentos[0].ID != 3 || q.Deshacer().Deshacible() || !LaMisma(q.Receta, deNumero(3)) {
		t.Errorf("quedan %+v", q.momentos)
	}
	// Desde el principio mismo no queda más que él.
	if q = h.IrA(1).podado(); len(q.momentos) != 1 || q.Rehacible() || q.Deshacible() {
		t.Errorf("quedan %+v", q.momentos)
	}
}

func TestRestablecerNoQuitaLoSeleccionado(t *testing.T) {
	r := deNumero(1)
	r.Seleccion = &model.Mascara{Tipo: model.MascaraLuces}
	if h := De(r).Restablecer(5); len(h.Receta.Pasos) != 0 || h.Receta.Seleccion != r.Seleccion || h.Momento(h.Ahora()).Cuando != 5 {
		t.Errorf("queda %+v", h.Receta)
	}
}

// Solo se cuentan los de donde se cambió de idea.
func TestLosFuturosQueHay(t *testing.T) {
	h := De(model.RecetaVacia()).Con(deNumero(1), "", 0).Con(deNumero(2), "", 0).IrA(1).Con(deNumero(3), "", 0)
	if f := h.Futuros(); !reflect.DeepEqual(f, map[int]int{1: 2}) {
		t.Errorf("hay %v", f)
	}
}

func TestUnHistorialNoCambiaElDeAntes(t *testing.T) {
	h := De(deNumero(1)).Con(deNumero(2), "x", 0)
	antes := slices.Clone(h.momentos)
	_, _, _ = h.Con(deNumero(3), "x", 0), h.Con(deNumero(4), "", 0), h.Deshacer()
	_ = h.Restaurada(model.Captura{Pasos: deNumero(5).Pasos}, "Cinco", 0)
	_ = h.ConCaptura("a", 1).SinCaptura(1)
	if !reflect.DeepEqual(antes, h.momentos) || len(h.Capturas) != 0 {
		t.Error("ha cambiado")
	}
	// Añadir a uno del principio no pisa los que van detrás.
	dos := deNumero(1)
	dos.Pasos = append(dos.Pasos, deNumero(2).Pasos...)
	h = De(dos)
	if _ = append(h.IrA(2).Receta.Pasos, deNumero(3).Pasos...); !reflect.DeepEqual(h.Receta.Pasos[1], deNumero(2).Pasos[0]) {
		t.Error("ha cambiado el siguiente")
	}
}

func TestNoCabenMasCapturasDeLasQueHay(t *testing.T) {
	h := De(deNumero(1))
	for n := range model.MaxCapturas + 3 {
		h = h.ConCaptura("", int64(n))
	}
	if len(h.Capturas) != model.MaxCapturas || h.CabeCaptura() || h.ParaGuardar(0).Valida() != nil {
		t.Errorf("hay %d", len(h.Capturas))
	}
	// Ni de las que admite el servicio de una vez.
	larga := deNumero(1)
	larga.Pasos[0].Tabla = strings.Repeat("a", 200<<10)
	h = De(larga).ConCaptura("", 1).ConCaptura("", 2).ConCaptura("", 3)
	if len(h.Capturas) != 2 {
		t.Errorf("de 200 KiB hay %d", len(h.Capturas))
	}
}

// Un gesto sale de lo que había antes de él, y no de cómo va. VISTO EN ROJO (2026-12-30) contestando siempre lo de
// ahora.
func TestLoQueHabiaAlEmpezarUnGesto(t *testing.T) {
	con := func(v float64) model.Receta {
		return model.Receta{Version: 1, Pasos: []model.Paso{{Tipo: "exposicion", Params: map[string]float64{"valor": v}}}}
	}
	h := De(con(0)).Con(con(0.1), "x", 1).Con(con(0.2), "x", 2)
	for clave, quiere := range map[string]float64{"x": 0, "y": 0.2, "": 0.2} {
		if v := h.AlEmpezar(clave).Pasos[0].Params["valor"]; v != quiere {
			t.Errorf("con la clave %q había %v, y no %v", clave, v, quiere)
		}
	}
	if v := De(con(0.3)).AlEmpezar("x").Pasos[0].Params["valor"]; v != 0.3 {
		t.Errorf("sin haber hecho nada había %v", v)
	}
}
