// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
)

// Las reglas de los objetos, de presentar, de buscar y de los gráficos contra los VECTORES
// COMPARTIDOS con la web (`packages/office/test/vectores/diapos-funciones.json`, que recorre
// `slides-funciones.test.ts`): la misma presentación no puede verse ni sonar distinta según
// dónde se abra.
const rutaFunciones = "../../frontend/packages/office/test/vectores/diapos-funciones.json"

// oNulo es el valor, o nil si no lo hay: en los vectores, lo que la web deja sin definir.
func oNulo[T any](v T, ok bool) any {
	if !ok {
		return nil
	}
	return v
}

// en lee la entrada de un caso con la forma que pida cada sección.
func en[T any](t *testing.T, crudo json.RawMessage) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

type medidaVector struct{ W, H float64 }

func marcaComoLaWeb(m figuras.Marca) map[string]any {
	s := map[string]any{"k": m.K}
	poner := func(k string, v any, va bool) {
		if va {
			s[k] = v
		}
	}
	switch m.K {
	case "rect":
		s["x"], s["y"], s["w"], s["h"], s["fill"] = m.X, m.Y, m.W, m.H, m.Relleno
	case "line":
		s["x1"], s["x2"], s["y1"], s["y2"], s["stroke"] = m.X1, m.X2, m.Y1, m.Y2, m.Trazo
	case "circle":
		s["cx"], s["cy"], s["r"], s["fill"], s["stroke"], s["sw"] = m.X, m.Y, m.R, m.Relleno, m.Trazo, m.Grosor
	case "path":
		s["d"], s["fill"] = m.D, m.Relleno
		poner("stroke", m.Trazo, m.Trazo != "")
		poner("sw", m.Grosor, m.Grosor != 0)
		poner("round", true, m.Redondo)
		poner("op", m.Opacidad, m.Opacidad != 0)
	case "text":
		s["x"], s["y"], s["text"], s["size"], s["fill"] = m.X, m.Y, m.Texto, m.Tam, m.Relleno
		s["anchor"] = map[figuras.Ancla]string{
			figuras.AnclaInicio: "start", figuras.AnclaMedio: "middle", figuras.AnclaFin: "end",
		}[m.Ancla]
	}
	poner("title", m.Titulo, m.Titulo != "")
	return s
}

// calcularFuncion es `calcular` de `diapos-funciones.ts`: lo que sale de cada caso.
func calcularFuncion(t *testing.T, seccion string, crudo json.RawMessage) any {
	switch seccion {
	case "trazo":
		e := en[struct {
			Forma       string
			StrokeWidth *float64
			Dash        string
		}](t, crudo)
		g := dibujo.GrosorDe(e.StrokeWidth, dibujo.GrosorDeSerie(e.Forma))
		r := dibujo.RayasDe(e.Dash, g)
		return map[string]any{"grosor": g, "rayas": oNulo(r, r != ""), "margen": escena.MargenDeTrazo(g)}
	case "texto":
		c := en[Caja](t, crudo)
		v := verticalDe(c.Vertical)
		return map[string]any{"pad": oNulo(MargenDe(c)), "valign": oNulo(v, v != "")}
	case "opacidad":
		return OpacidadDe(en[Caja](t, crudo))
	case "enlace":
		s := en[string](t, crudo)
		web := EnlaceDe(Caja{Enlace: s})
		escrito := htmltext.EnlaceEscrito(s)
		return map[string]any{"web": oNulo(web, web != ""), "escrito": oNulo(escrito, escrito != "")}
	case "fondo":
		return FondoImagen(Diapo{ImagenFondo: en[string](t, crudo)}) != ""
	case "recorte":
		e := en[struct {
			Nat, Caja medidaVector
			Crop      *dibujo.Recorte
		}](t, crudo)
		ventana, imagen := dibujo.Encuadre(e.Nat.W, e.Nat.H, e.Caja.W, e.Caja.H, RecorteDe(Caja{Recorte: e.Crop}))
		return map[string]any{"ventana": ventana, "imagen": imagen}
	case "recortar":
		e := en[struct {
			Box  Caja
			Nat  medidaVector
			Crop dibujo.Recorte
			Sh   float64
		}](t, crudo)
		return recortarCaja(e.Box, e.Nat.W, e.Nat.H, e.Crop, 960, e.Sh)
	case "voltear":
		e := en[struct {
			Boxes []Caja
			IDs   []string
			Eje   string
		}](t, crudo)
		return voltearCajas(e.Boxes, e.IDs, e.Eje == "v")
	case "igualar":
		e := en[struct {
			Boxes    []Caja
			IDs      []string
			Ref, Que string
		}](t, crudo)
		return igualarTamano(e.Boxes, e.IDs, e.Ref, e.Que)
	case "formato":
		e := en[struct{ De, A Caja }](t, crudo)
		return ponerAspecto(e.A, e.De)
	case "tiempos":
		a, d := en[Anim](t, crudo), en[Diapo](t, crudo)
		return map[string]any{
			"dur": oNulo(DuracionDe(a)), "delay": RetardoDe(a),
			"transitionMs": oNulo(TransicionMSDe(d)), "advance": oNulo(AvanceDe(d)),
		}
	case "plan":
		fuera := []any{}
		for _, p := range Plan(Diapo{Cajas: en[[]Caja](t, crudo)}) {
			fuera = append(fuera, map[string]any{"boxId": p.Caja, "index": p.Indice, "step": p.Paso, "delayMs": p.RetardoMS})
		}
		return fuera
	case "automatico":
		e := en[struct {
			Slides              []Diapo
			Slide, Step, Avance int
		}](t, crudo)
		p, ok := PasoAutomatico(e.Slides, e.Slide, e.Step, e.Avance)
		if !ok {
			return nil
		}
		out := map[string]any{"ms": p.Espera.Milliseconds(), "slide": p.Diapo, "step": p.Paso}
		if p.En > 0 {
			out["en"] = p.En.Milliseconds()
		}
		return out
	case "ensayo":
		e := en[struct {
			Slides []Diapo
			Pasos  []struct {
				ID    string
				Ahora int64
			}
		}](t, crudo)
		ens := Ensayo{ID: e.Pasos[0].ID, Desde: time.UnixMilli(e.Pasos[0].Ahora)}
		for _, p := range e.Pasos[1:] {
			ens = ens.Pasar(p.ID, time.UnixMilli(p.Ahora))
		}
		lleva := map[string]int64{}
		for id, d := range ens.Lleva {
			lleva[id] = d.Milliseconds()
		}
		aplicarEnsayo(e.Slides, tiemposPorDiapo(ens.Lleva))
		return map[string]any{"ms": lleva, "slides": e.Slides}
	case "lapiz":
		return caminoDeTrazo(en[[]fyne.Position](t, crudo))
	case "buscar":
		e := en[struct {
			Slides   []Diapo
			Consulta string
			Opts     struct{ CaseSensitive, WholeWord bool }
			Por      string
		}](t, crudo)
		hs := BuscarEnDiapos(e.Slides, e.Consulta, e.Opts.CaseSensitive, e.Opts.WholeWord)
		dichos := []any{}
		for _, h := range hs {
			d := map[string]any{"slide": h.Diapo, "desde": h.Desde, "hasta": h.Hasta}
			if h.Caja != "" {
				d["box"] = h.Caja
			}
			if h.Elem >= 0 {
				d["item"] = h.Elem
			}
			dichos = append(dichos, d)
		}
		m := &Modelo{Diapos: e.Slides}
		ReemplazarEnDiapos(m, hs, e.Por)
		return map[string]any{"hallazgos": dichos, "slides": m.Diapos}
	case "grafico":
		e := en[struct {
			Chart Grafico
			W, H  float64
		}](t, crudo)
		s := figuras.EscenaDeGrafico(&e.Chart, e.W, e.H)
		marcas := []any{}
		for _, m := range s.Marcas {
			marcas = append(marcas, marcaComoLaWeb(m))
		}
		return map[string]any{"marcas": marcas, "vacio": s.Vacia, "letra": s.Letra}
	default:
		t.Fatalf("sección sin calcular: %s", seccion)
		return nil
	}
}

// mismoValor compara dos valores de JSON; los números, con una milésima de holgura: JavaScript y Go
// no redondean igual la última cifra de un seno.
func mismoValor(a, b any) bool {
	switch x := a.(type) {
	case float64:
		y, ok := b.(float64)
		return ok && math.Abs(x-y) < 0.0011
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !mismoValor(x[i], y[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k := range x {
			if v, esta := y[k]; !esta || !mismoValor(x[k], v) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(a, b)
	}
}

func TestLasFuncionesDeDiaposConLosVectoresDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile(rutaFunciones)
	if err != nil {
		t.Fatal(err)
	}
	var todo map[string]json.RawMessage
	if err := json.Unmarshal(crudo, &todo); err != nil {
		t.Fatal(err)
	}
	for seccion, casos := range todo {
		switch seccion {
		case "version", "nota":
			continue
		case "deshacer":
			// Con cambios ajenos por medio: la nativa no los recibe con la presentación
			// abierta (ver deshacer.go). Lo suyo lo prueba deshacer_test.go.
			continue
		}
		var cs []struct{ En, Sale json.RawMessage }
		if err := json.Unmarshal(casos, &cs); err != nil {
			t.Fatal(seccion, err)
		}
		for i, c := range cs {
			t.Run(seccion+"/"+strconv.Itoa(i), func(t *testing.T) {
				dicho, err := json.Marshal(calcularFuncion(t, seccion, c.En))
				if err != nil {
					t.Fatal(err)
				}
				var sale, quiere any
				if json.Unmarshal(dicho, &sale) != nil || json.Unmarshal(c.Sale, &quiere) != nil {
					t.Fatal("no es JSON")
				}
				if !mismoValor(sale, quiere) {
					t.Errorf("con %s\n sale %s\n y la web %s", c.En, dicho, c.Sale)
				}
			})
		}
	}
}
