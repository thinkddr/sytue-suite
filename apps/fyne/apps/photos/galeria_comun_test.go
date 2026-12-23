// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLosCasosDeLaGaleria pasa los que comparte con la web (`testdata/galeria.json`):
// agrupar, preferencias, pase, etiquetas y encuadre.
func TestLosCasosDeLaGaleria(t *testing.T) {
	var casos struct {
		Agrupar []struct {
			Por    string      `json:"por"`
			Fechas []time.Time `json:"fechas"`
			Grupos [][2]any    `json:"grupos"`
		} `json:"agrupar"`
		Vista []struct {
			Guardada string   `json:"guardada"`
			Queda    ComoSeVe `json:"queda"`
		} `json:"vista"`
		Pase []struct {
			Nombre    string  `json:"nombre"`
			Total     int     `json:"total"`
			Desde     int     `json:"desde"`
			Aleatorio bool    `json:"aleatorio"`
			Bucle     bool    `json:"bucle"`
			Azar      float64 `json:"azar"`
			Ve        []int   `json:"ve"`
		} `json:"pase"`
		Etiquetas []struct {
			Actuales []string  `json:"actuales"`
			Anyadir  string    `json:"anyadir"`
			Quitar   string    `json:"quitar"`
			Queda    *[]string `json:"queda"`
		} `json:"etiquetas"`
		Encuadre []struct {
			Nombre string     `json:"nombre"`
			Pasos  [][]any    `json:"pasos"`
			Queda  [3]float64 `json:"queda"`
		} `json:"encuadre"`
	}
	casosDe(t, "galeria.json", &casos)

	tr, err := Traductor("es")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range casos.Agrupar {
		fotos := make([]api.Photo, len(c.Fechas))
		for i, f := range c.Fechas {
			fotos[i].TakenAt = f
		}
		grupos := Agrupar(fotos, c.Por, tr)
		if len(grupos) != len(c.Grupos) {
			t.Fatalf("por %s salen %d grupos y tocan %d", c.Por, len(grupos), len(c.Grupos))
		}
		for i, g := range grupos {
			if conInicial(g.Titulo) != c.Grupos[i][0] || float64(len(g.Fotos)) != c.Grupos[i][1] {
				t.Errorf("por %s: %q con %d y toca %v", c.Por, g.Titulo, len(g.Fotos), c.Grupos[i])
			}
		}
	}
	for _, c := range casos.Vista {
		if got := leerComoSeVe(c.Guardada); got != c.Queda {
			t.Errorf("de %q sale %+v", c.Guardada, got)
		}
	}
	for _, c := range casos.Pase {
		orden := ordenDelPase(c.Total, c.Desde, c.Aleatorio, func() float64 { return c.Azar })
		ve, actual, sigue := []int{c.Desde}, c.Desde, true
		for sigue && len(ve) <= len(c.Ve) {
			if actual, sigue = siguienteDelPase(orden, actual, AjustesPase{Aleatorio: c.Aleatorio, Bucle: c.Bucle}); sigue {
				ve = append(ve, actual)
			}
		}
		// El de bucle no acaba: los casos dicen cómo empieza.
		if !slices.Equal(ve[:min(len(ve), len(c.Ve))], c.Ve) || !c.Bucle && len(ve) != len(c.Ve) {
			t.Errorf("%s: se ven %v y toca %v", c.Nombre, ve, c.Ve)
		}
	}
	for _, c := range casos.Etiquetas {
		if c.Quitar != "" {
			if got := sinEtiqueta(c.Actuales, c.Quitar); !slices.Equal(got, *c.Queda) {
				t.Errorf("quitar %q deja %v", c.Quitar, got)
			}
			continue
		}
		got, cabe := conEtiqueta(c.Actuales, c.Anyadir)
		if cabe != (c.Queda != nil) || cabe && !slices.Equal(got, *c.Queda) {
			t.Errorf("añadir %q deja %v (cabe: %v)", c.Anyadir, got, cabe)
		}
	}
	for _, c := range casos.Encuadre {
		e := encajada
		for _, p := range c.Pasos {
			n := func(i int) float64 { return p[i].(float64) }
			if p[0] == "mover" {
				e = e.mover(n(1), n(2))
			} else {
				e = e.ampliar(n(1), n(2), n(3))
			}
		}
		for i, v := range [3]float64{e.Z, e.X, e.Y} {
			if math.Abs(v-c.Queda[i]) > 1e-9 {
				t.Errorf("%s: queda %+v y toca %v", c.Nombre, e, c.Queda)
				break
			}
		}
	}
}

// TestLoQueSeVeSeRecuerda: cambiar una preferencia guarda solo la suya y no pisa las
// demás; sin almacén (o sin nadie dentro) se aplica igual y no se recuerda.
func TestLoQueSeVeSeRecuerda(t *testing.T) {
	a := &App{Almacen: almacenDePrueba{}}
	a.guardarComoSeVe(func(c *ComoSeVe) { c.Tamanyo = "l" })
	a.guardarComoSeVe(func(c *ComoSeVe) { c.Pase.Segundos = 10 })
	otra := &App{Almacen: a.Almacen}
	if c := otra.comoSeVe(); c.Tamanyo != "l" || c.Pase.Segundos != 10 || c.Agrupar != AgruparMes || c.Escala() != 1.6 {
		t.Errorf("se recuerda %+v", c)
	}
	sin := &App{}
	sin.guardarComoSeVe(func(c *ComoSeVe) { c.Agrupar = AgruparDia })
	if c := sin.comoSeVe(); c.Agrupar != AgruparDia || c.Pase.Segundos != 4 {
		t.Errorf("sin almacén: %+v", c)
	}
}

type almacenDePrueba map[string]string

func (a almacenDePrueba) Leer(clave string) string  { return a[clave] }
func (a almacenDePrueba) Poner(clave, valor string) { a[clave] = valor }
