// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
)

func conEcuacion(t *testing.T, html string) (d *Documento, bs []Bloque) {
	t.Helper()
	d = Parse(html)
	if !d.Editable() {
		t.Fatalf("no se entiende: %v", d.NoEntendido())
	}
	bs = d.Bloques()
	return d, bs
}

// TestUnaEcuacionEsUnaRuna: el documento con ecuaciones se puede editar, vuelve igual y cada una es una
// pieza que se lee en una línea.
func TestUnaEcuacionEsUnaRuna(t *testing.T) {
	html := "<p>Sea " + ecuacion.HTML(`\frac{1}{2}`, false, "color: #C0392B;") + ` y <b>ya</b></p><p style="text-align: center;">` + ecuacion.HTML("E=mc^2", true, "") + "</p>"
	d, bs := conEcuacion(t, html)
	if got := d.HTML(); got != html {
		t.Errorf("no vuelve igual:\n%s\n%s", got, html)
	}
	if got := bs[0].Texto(); got != "Sea \uFFFC y ya" {
		t.Errorf("texto: %q", got)
	}
	if got := d.Texto(); got != "Sea 1/2 y ya\nE=mc^2" {
		t.Errorf("leído: %q", got)
	}
	if got := bs[0].TextoLeido(3, 6); got != " 1/2 " {
		t.Errorf("un trozo: %q", got)
	}
	eq := bs[0].Tramos[1]
	if eq.Ecuacion == nil || eq.Ecuacion.Aparte || eq.Estilo.Color.R != 0xC0 || !bs[1].Tramos[0].Ecuacion.Aparte {
		t.Errorf("la ecuación: %+v", eq)
	}
	bs[0].Editar().Sustituir(0, 3, "Si")
	if got := d.Texto(); got != "Si 1/2 y ya\nE=mc^2" {
		t.Errorf("tras escribir al lado: %q", got)
	}
}

func TestPonerCambiarYAislarUnaEcuacion(t *testing.T) {
	d, bs := conEcuacion(t, "<p>Sea y ya</p>")
	e := bs[0].Editar()
	e.InsertarEcuacion(4, "x^2", false)
	if got, want := d.HTML(), "<p>Sea "+ecuacion.HTML("x^2", false, "")+"y ya</p>"; got != want {
		t.Fatalf("poner:\n%s\n%s", got, want)
	}
	e.CambiarEcuacion(4, "x_1", false)
	if got, want := d.HTML(), "<p>Sea "+ecuacion.HTML("x_1", false, "")+"y ya</p>"; got != want {
		t.Fatalf("cambiar:\n%s\n%s", got, want)
	}
	e.CambiarEcuacion(1, "no", false) // ahí hay una letra
	if _, ok := d.AislarEcuacion(d.Bloques(), 0, 4); !ok {
		t.Fatal("no se aísla")
	}
	if got, want := d.HTML(), `<p>Sea&nbsp;</p><p style="text-align: center;">`+ecuacion.HTML("x_1", false, "")+"</p><p>y ya</p>"; got != want {
		t.Errorf("aislar:\n%s\n%s", got, want)
	}
	for _, html := range []string{
		"<ul><li>" + ecuacion.HTML("x", true, "") + "</li></ul>",
		"<table><tbody><tr><td>" + ecuacion.HTML("x", true, "") + "</td></tr></tbody></table>",
	} {
		d, bs := conEcuacion(t, html)
		if _, ok := d.AislarEcuacion(bs, 0, 0); ok || d.HTML() != html {
			t.Errorf("se queda donde está: %s", d.HTML())
		}
	}
	// Sola en el documento deja dónde seguir, y el color que la envolvía va con ella.
	d, bs = conEcuacion(t, `<p><span style="color: #C0392B;">`+ecuacion.HTML("x", true, "")+"</span></p>")
	if _, ok := d.AislarEcuacion(bs, 0, 0); !ok {
		t.Fatal("no se aísla")
	}
	if got, want := d.HTML(), `<p style="text-align: center;"><span style="color: #C0392B;">`+ecuacion.HTML("x", true, "")+"</span></p><p><br></p>"; got != want {
		t.Errorf("sola:\n%s\n%s", got, want)
	}
}
