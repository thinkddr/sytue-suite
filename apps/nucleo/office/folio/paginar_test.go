// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package folio

import (
	"encoding/json"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

const vectores = "../../../frontend/packages/office/test/vectores/paginado.json"

type tramoEscrito struct {
	Y        float64
	Y2       *float64
	N        *int
	Notas    []int
	NotasDe  map[string][]int
	Celdas   [][]tramoEscrito
	Salto    Salto
	Hoja     int
	Unido    bool
	Sueltas  bool
	Cabecera float64
}

func (e tramoEscrito) leer() Tramo {
	t := Tramo{Y: e.Y, Notas: e.Notas, Salto: e.Salto, Hoja: e.Hoja, Unido: e.Unido, Sueltas: e.Sueltas, Cabecera: e.Cabecera}
	if e.N != nil {
		rs := make([]Renglon, *e.N)
		for i := range rs {
			y := e.Y + float64(i)*10
			rs[i] = Renglon{Y: y, Y2: y + 10, Notas: e.NotasDe[strconv.Itoa(i)]}
		}
		t.Y2 = e.Y + float64(*e.N)*10
		t.Renglones = func() []Renglon { return rs }
	}
	if e.Y2 != nil {
		t.Y2 = *e.Y2
	}
	for _, c := range e.Celdas {
		suyos := make([]Tramo, 0, len(c))
		for _, x := range c {
			suyos = append(suyos, x.leer())
		}
		t.Celdas = append(t.Celdas, suyos)
	}
	return t
}

type hojaEscrita struct {
	Alto, Arriba, Abajo float64
	Primera, Par        *Margenes
	Desde               *int
}

func (e hojaEscrita) leer() Hoja {
	return Hoja{Margenes: Margenes{e.Arriba, e.Abajo}, Alto: e.Alto, Primera: e.Primera, Par: e.Par, Desde: e.Desde}
}

// TestPaginar pasa los casos de la web, uno a uno.
func TestPaginar(t *testing.T) {
	crudo, err := os.ReadFile(vectores)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Hueco float64
		Hoja  hojaEscrita
		Casos []struct {
			Nombre  string
			Hojas   []hojaEscrita
			Notas   []float64
			Tramos  []tramoEscrito
			Cortes  [][]any
			Filas   [][]any
			Paginas []struct {
				Y, Alto, Arriba, Abajo float64
				Hoja, Numero           int
				Primera, Blanca        bool
				Notas                  []int
				YNotas                 *float64
			}
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Casos) < 20 {
		t.Fatalf("solo hay %d casos", len(v.Casos))
	}
	enRuta := func(r []int) string {
		s := make([]string, len(r))
		for i, n := range r {
			s[i] = strconv.Itoa(n)
		}
		return strings.Join(s, ".")
	}
	for _, c := range v.Casos {
		t.Run(c.Nombre, func(t *testing.T) {
			hojas := []Hoja{v.Hoja.leer()}
			if c.Hojas != nil {
				hojas = make([]Hoja, 0, len(c.Hojas))
				for _, h := range c.Hojas {
					hojas = append(hojas, h.leer())
				}
			}
			tramos := make([]Tramo, 0, len(c.Tramos))
			for _, x := range c.Tramos {
				tramos = append(tramos, x.leer())
			}
			r := Paginar(tramos, hojas, c.Notas, v.Hueco)
			cortes := make([][]any, 0, len(r.Cortes))
			for _, k := range r.Cortes {
				cortes = append(cortes, []any{enRuta(k.Ruta), float64(k.Renglon), k.Baja, float64(k.Pagina)})
			}
			if !reflect.DeepEqual(cortes, c.Cortes) {
				t.Errorf("cortes %v, se esperaban %v", cortes, c.Cortes)
			}
			filas := make([][]any, 0, len(r.Filas))
			for _, f := range r.Filas {
				filas = append(filas, []any{enRuta(f.Ruta), f.Crece})
			}
			if len(filas)+len(c.Filas) > 0 && !reflect.DeepEqual(filas, c.Filas) {
				t.Errorf("filas %v, se esperaban %v", filas, c.Filas)
			}
			if len(r.Paginas) != len(c.Paginas) {
				t.Fatalf("%d páginas, se esperaban %d", len(r.Paginas), len(c.Paginas))
			}
			for i, p := range r.Paginas {
				e := c.Paginas[i]
				espera := Pagina{
					Margenes: Margenes{e.Arriba, e.Abajo}, Y: e.Y, Alto: e.Alto, Hoja: e.Hoja, Numero: e.Numero,
					Primera: e.Primera, Blanca: e.Blanca, Notas: e.Notas, YNotas: p.YNotas,
				}
				if e.YNotas != nil {
					espera.YNotas = *e.YNotas
				}
				if len(p.Notas) == 0 {
					p.Notas = nil
				}
				if !reflect.DeepEqual(p, espera) {
					t.Errorf("página %d: %+v, se esperaba %+v", i, p, espera)
				}
			}
		})
	}
}
