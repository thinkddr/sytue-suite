// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"os"
	"reflect"
	"strconv"
	"testing"
)

// Los casos que exige también la web (`packages/office/test/slides-esquema.test.ts`).
const rutaVectoresEsquema = "../../frontend/packages/office/test/vectores/diapos-esquema.json"

type casoDeDiapos struct {
	Caso   string     `json:"caso"`
	Op     string     `json:"op"`
	Slides [][]string `json:"slides"`
	Args   []any      `json:"args"`
	Nueva  []string   `json:"nueva"`
	Extra  []any      `json:"extra"`
	Sale   [][]string `json:"sale"`
}

func vectoresDeEsquema(t *testing.T) (v struct {
	Renglones [][]*string    `json:"renglones"`
	Escribir  [][]string     `json:"escribir"`
	Diapos    []casoDeDiapos `json:"diapos"`
},
) {
	t.Helper()
	crudo, err := os.ReadFile(rutaVectoresEsquema)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Renglones) == 0 || len(v.Escribir) == 0 || len(v.Diapos) == 0 {
		t.Fatal("vectores ilegibles o vacíos", err)
	}
	return v
}

func TestLosRenglonesDeUnaCajaSonLosDeLaWeb(t *testing.T) {
	v := vectoresDeEsquema(t)
	for _, c := range v.Renglones {
		rs, ok := renglonesDe(*c[1])
		if ok != (c[2] != nil) || (ok && valorDe(rs) != *c[2]) {
			t.Errorf("lee: %s: %q, %v", *c[0], valorDe(rs), ok)
		}
	}
	for _, c := range v.Escribir {
		queda := conRenglones(c[1], leerValor(c[2]))
		if queda != c[3] {
			t.Errorf("escribe: %s:\n %s\nquiero\n %s", c[0], queda, c[3])
		}
		if rs, ok := renglonesDe(queda); ok && valorDe(rs) != c[2] {
			t.Errorf("%s: se lee %q, y se escribió %q", c[0], valorDe(rs), c[2])
		}
	}
}

// Cada paso de quien teclea se lee igual que se escribió, o el cursor saltaría al final.
func TestTeclearEnElEsquemaSeLeeComoSeEscribe(t *testing.T) {
	texto := []rune("Hola  mundo ↵\n\tuno \n\t\tdos↵\n\n\ttres & <4>\u00a0😀")
	h := `<h1><span style="color:red">x</span></h1>`
	for n := 0; n <= 2*len(texto); n++ {
		v := string(texto[:min(n, 2*len(texto)-n)])
		h = conRenglones(h, leerValor(v))
		if rs, ok := renglonesDe(h); !ok || valorDe(rs) != v {
			t.Fatalf("%q se lee %q en %s", v, valorDe(rs), h)
		}
	}
}

func diapoDeHTML(id string, cajas []string) Diapo {
	d := Diapo{ID: id}
	for i, h := range cajas {
		d.Cajas = append(d.Cajas, Caja{ID: "b" + strconv.Itoa(i), HTML: h})
	}
	return d
}

func TestLasDiapositivasDelEsquemaSonLasDeLaWeb(t *testing.T) {
	for _, c := range vectoresDeEsquema(t).Diapos {
		m := &Modelo{}
		for i, s := range c.Slides {
			m.Diapos = append(m.Diapos, diapoDeHTML("s"+strconv.Itoa(i), s))
		}
		if c.Extra != nil {
			m.Diapos[int(c.Extra[0].(float64))].Notas = c.Extra[2].(string)
		}
		n := func(i int) int { return int(c.Args[i].(float64)) }
		hecho := true
		switch c.Op {
		case "partir":
			m.PartirDiapo(n(0), n(1), c.Args[2].(string), c.Args[3].(string), diapoDeHTML("n", c.Nueva))
		case "ascender":
			hecho = m.Ascender(n(0), n(1), n(2), diapoDeHTML("n", c.Nueva))
		case "degradar":
			hecho = m.Degradar(n(0))
		case "borrar":
			hecho = m.BorrarSiVacia(n(0))
		default:
			t.Fatal(c.Op)
		}
		sale := make([][]string, 0, len(m.Diapos))
		for _, d := range m.Diapos {
			var l []string
			for _, caja := range d.Cajas {
				l = append(l, caja.HTML)
			}
			sale = append(sale, l)
		}
		if quiero := c.Sale; hecho != (quiero != nil) {
			t.Errorf("%s: %v", c.Caso, hecho)
		} else if quiero == nil {
			quiero = c.Slides // si no se puede, no se toca nada
			if !reflect.DeepEqual(sale, quiero) {
				t.Errorf("%s: %q, quiero %q", c.Caso, sale, quiero)
			}
		} else if !reflect.DeepEqual(sale, quiero) {
			t.Errorf("%s: %q, quiero %q", c.Caso, sale, quiero)
		}
	}
}
