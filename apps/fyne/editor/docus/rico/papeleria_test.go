// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/papeleria"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// vectoresPapeleria son los que comparten la web, los ficheros y la app nativa.
type vectoresPapeleria struct {
	Piezas []struct {
		Valor, Tabla string
	}
	Combinar []struct {
		Valor     string
		Celdas    []string
		Registros []map[string]string
		HTML      string
	}
}

func leerPapeleria(t *testing.T) (v vectoresPapeleria) {
	t.Helper()
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/docus-papeleria.json")), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// deLaWeb es el HTML de los vectores como lo escribe un navegador.
var deLaWeb = strings.NewReplacer("<br/>", "<br>", "&#34;", `"`, "&#39;", "'")

// TestLasPiezasDeLaWebSeEditan: la tabla que deja la web se entiende entera, vuelve igual y es una
// pieza. Una marca que no se entiende puede ser de algo que aún no se sabe dibujar: se lee.
func TestLasPiezasDeLaWebSeEditan(t *testing.T) {
	n := 0
	for _, c := range leerPapeleria(t).Piezas {
		p, ok := papeleria.Leer(c.Valor)
		if !ok || c.Tabla == "" { // las que se repiten van sin su tabla
			continue
		}
		n++
		web := p.CapaPagina() + deLaWeb.Replace(c.Tabla)
		d := Parse(web)
		if !d.Editable() || d.HTML() != web {
			t.Errorf("%s: no se edita (%v) o no vuelve igual\n%s\n%s", c.Valor, d.NoEntendido(), web, d.HTML())
			continue
		}
		if pieza := d.PiezaDe(); pieza == nil || pieza.Pieza != p {
			t.Errorf("%s: %+v", c.Valor, pieza)
		}
		if tabla, ok := d.Bloques()[0].Celda.Tabla.Pieza(); !ok || tabla != p {
			t.Errorf("%s: la tabla no la dibuja: %+v", c.Valor, tabla)
		}
	}
	if n == 0 {
		t.Fatal("sin piezas en los vectores")
	}
	if d := Parse(`<table data-sytue-pieza="tarjetas 1 2"><tbody><tr><td>a</td></tr></tbody></table>`); d.Editable() {
		t.Error("una pieza que no se conoce no se edita")
	}
	if d := Parse(`<table><tbody><tr style="height:9px"><td>a</td></tr></tbody></table>`); d.Editable() {
		t.Error("el alto de una fila corriente no se sabe pintar")
	}
}

// TestPonerYCombinarUnaPieza con los vectores compartidos: una etiqueta o un sobre por registro.
func TestPonerYCombinarUnaPieza(t *testing.T) {
	casos := leerPapeleria(t).Combinar
	if len(casos) == 0 {
		t.Fatal("sin casos")
	}
	for _, c := range casos {
		p, _ := papeleria.Leer(c.Valor)
		d := Parse(`<div data-sytue-page="" data-width="500" data-height="500" data-margins="1 2 3 4" data-color="#ff0000" data-lang="fr" contenteditable="false" aria-hidden="true"></div><p>antes</p>`)
		o := Origen{Campos: []string{"Nombre", "Dirección"}, Registros: c.Registros}
		d.PonerOrigen(&o)
		d.PonerPieza(p, c.Celdas)
		capa := strings.Replace(p.CapaPagina(), ` contenteditable`, ` data-lang="fr" contenteditable`, 1)
		if !strings.HasPrefix(d.HTML(), capa) || strings.Contains(d.HTML(), "antes") || d.OrigenCombinacion() == nil || !d.Guardable() {
			t.Fatalf("%s: puesta:\n%s", c.Valor, d.HTML())
		}
		pieza := d.PiezaDe()
		for i, quiero := range c.Celdas {
			if quiero == "" {
				quiero = "<br>"
			}
			if pieza.HTML[i] != quiero {
				t.Errorf("%s: la celda %d dice %s, quería %s", c.Valor, i, pieza.HTML[i], quiero)
			}
		}
		if got, quiero := d.Combinado(o), capa+deLaWeb.Replace(c.HTML); got != quiero {
			t.Errorf("%s:\n  hay     %s\n  quería  %s", c.Valor, got, quiero)
		}
	}
}

// TestElRegistroDeCadaCelda es el de su etiqueta o el de su sobre.
func TestElRegistroDeCadaCelda(t *testing.T) {
	for _, c := range []struct {
		valor  string
		celdas int
		quiero []int
	}{
		{"etiquetas 210 297 105 148.5 2 2 0 0 0 0", 4, []int{0, 1, 2, 3}},
		{"sobre 220 110 110 55", 4, []int{0, 0, 0, 0, 1, 1, 1, 1}},
	} {
		p, _ := papeleria.Leer(c.valor)
		d := Parse("")
		d.PonerPieza(p, slices.Repeat([]string{"a"}, c.celdas))
		pieza := d.PiezaDe()
		bloques := d.Bloques()
		hay := make([]int, len(bloques))
		for i, b := range bloques {
			hay[i] = pieza.Registro(b.Celda)
		}
		if !slices.Equal(hay, c.quiero) {
			t.Errorf("%s: %v, quería %v", c.valor, hay, c.quiero)
		}
	}
}
