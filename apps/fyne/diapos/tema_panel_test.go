// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// avisosCon cuenta los avisos a la vista con ese título.
func avisosCon(e *Editor, titulo string) int {
	n := 0
	for _, a := range e.Avisos().Avisos() {
		if a.Titulo == titulo {
			n++
		}
	}
	return n
}

// TestNormalizarHex: los casos de `normalizeHex` en `slides-temas.test.ts`.
func TestNormalizarHex(t *testing.T) {
	for _, c := range [][2]string{
		{"#0a0B0c", "#0A0B0C"},
		{"0a0b0c", "#0A0B0C"},
		{" #abc ", "#AABBCC"},
		{"f00", "#FF0000"},
		{"", ""},
		{"#12", ""},
		{"#12345", ""},
		{"rojo", ""},
		{"#GGGGGG", ""},
		{"#12345678", ""},
	} {
		crudo, quiero := c[0], c[1]
		if got := NormalizarHex(crudo); got != quiero {
			t.Errorf("NormalizarHex(%q) = %q, toca %q", crudo, got, quiero)
		}
	}
}

// TestPersonalizarTemaParteDelQueHay: «Personalizar tema…» copia los colores del de serie, se lo
// pone a la presentación y abre su panel; repetirlo no crea otro; lo que no es un color no se
// guarda; y eliminarlo vuelve a Papel sin dejar el campo.
func TestPersonalizarTemaParteDelQueHay(t *testing.T) {
	fyne.DoAndWait(func() {
		e, _, _ := montar(t, `{"slides":[{"id":"a","boxes":[]}],"theme":"carbon"}`)
		e.ElegirTema(valorPersonalizar)
		v := temas["carbon"]
		if len(e.m.Temas) != 1 || e.m.Tema != "custom-1" || e.abajo != abajoTema {
			t.Fatalf("tema %q, %d propios, panel %q", e.m.Tema, len(e.m.Temas), e.abajo)
		}
		if p := e.m.Temas[0]; p.Fondo != hexDe(v.Fondo) || p.Tinta != hexDe(v.Tinta) || p.Nombre != "Tema personalizado 1" {
			t.Errorf("el tema propio nace como %+v y parte de Carbón", p)
		}
		if n := len(buscar[*ui.Entrada](e.panelTema())); n != 3 {
			t.Errorf("el panel tiene %d campos: nombre, fondo y texto", n)
		}
		e.ElegirTema(valorPersonalizar)
		if len(e.m.Temas) != 1 {
			t.Error("con un tema propio puesto, «Personalizar tema…» solo abre su panel")
		}
		fondo := e.m.Temas[0].Fondo
		e.m.CambiarTemaPropio("custom-1", func(p *TemaPropio) {
			p.Fondo, p.Tinta, p.Fuente, p.Nombre = "url(x)", "0f0", "Arial; x", strings.Repeat("ñ", 80)
		})
		if p := e.m.Temas[0]; p.Fondo != fondo || p.Tinta != "#00FF00" || p.Fuente != "" || len([]rune(p.Nombre)) != maxNombre {
			t.Errorf("se ha guardado %+v", p)
		}
		e.ElegirTema("menta")
		if e.abajo == abajoTema {
			t.Error("con un tema de serie no queda panel que enseñar")
		}
		e.m.QuitarTemaPropio("custom-1")
		if s := e.Serializar(); strings.Contains(s, `"themes"`) || e.m.Tema != "menta" {
			t.Errorf("eliminar un tema que no es el puesto lo deja así: %s", s)
		}
	})
}

// TestElTopeDeTemasPropios: con doce, el decimotercero no se crea y se dice.
func TestElTopeDeTemasPropios(t *testing.T) {
	fyne.DoAndWait(func() {
		e, _, _ := montar(t, `{"slides":[{"id":"a","boxes":[]}]}`)
		for range MaxTemas {
			e.PersonalizarTema()
			e.ElegirTema("")
		}
		e.PersonalizarTema()
		if len(e.m.Temas) != MaxTemas || e.m.Tema != "" {
			t.Errorf("hay %d temas y está puesto %q", len(e.m.Temas), e.m.Tema)
		}
		if avisosCon(e, "Una presentación admite como máximo 12 temas personalizados.") != 1 {
			t.Error("el tope no se dice")
		}
		vistos := map[string]bool{}
		for _, p := range e.m.Temas {
			vistos[p.ID] = true
		}
		if len(vistos) != MaxTemas {
			t.Errorf("hay identificadores repetidos: %v", vistos)
		}
	})
}
