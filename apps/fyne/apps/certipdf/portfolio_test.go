// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los mismos casos que `portfolio.test.ts`, con lo mismo que pinta la web.

func TestCarteraPorCarpetas(t *testing.T) {
	t.Parallel()
	p := &Portfolio{Carpetas: []string{"", "Facturas", "Facturas/2025", "Vacía"}}
	resumen := func(gs []grupoDeCarpeta) []string {
		out := make([]string, 0, len(gs))
		for _, g := range gs {
			s := g.carpeta + ":"
			for _, a := range g.adjuntos {
				s += " " + a.Nombre
			}
			out = append(out, s)
		}
		return out
	}
	// En el orden del árbol, con las vacías y sin la raíz si no tiene nada.
	got := resumen(porCarpetas([]Adjunto{
		{Nombre: "b.pdf", Carpeta: "Facturas/2025"}, {Nombre: "a.pdf", Carpeta: "Facturas"}, {Nombre: "c.pdf", Carpeta: "Facturas"},
	}, p))
	if quiero := []string{"Facturas: a.pdf c.pdf", "Facturas/2025: b.pdf", "Vacía:"}; !slices.Equal(got, quiero) {
		t.Errorf("%q", got)
	}
	// Lo de una carpeta que no está en la lista va a la raíz, la primera.
	got = resumen(porCarpetas([]Adjunto{{Nombre: "a.pdf", Carpeta: "Facturas"}, {Nombre: "x.pdf", Carpeta: "Otra"}}, p))
	if got[0] != ": x.pdf" {
		t.Errorf("%q", got)
	}
	// Sin cartera, un solo grupo con todo.
	got = resumen(porCarpetas([]Adjunto{{Nombre: "factura.xml"}, {Nombre: "b.pdf"}}, nil))
	if !slices.Equal(got, []string{": factura.xml b.pdf"}) {
		t.Errorf("%q", got)
	}
}

func TestCarteraValorDeColumna(t *testing.T) {
	t.Parallel()
	col := func(tipo string) ColumnaPortfolio { return ColumnaPortfolio{Clave: "k", Nombre: "K", Tipo: tipo} }
	for _, c := range []struct {
		tipo, v, idioma, quiero string
	}{
		{"fecha", "2025-03-01T00:00:00", "es", "1 mar 2025"},
		{"modificado", "2025-03-01T23:59:59", "en", "1 Mar 2025"},
		{"numero", "1234.5", "es", "1234,5"},
		{"numero", "-2", "de", "-2"},
		{"tamano", "2048", "es", "2,0 KB"},
		// Lo que no es del tipo de su columna, como lo escribió el autor.
		{"numero", "no es un número", "es", "no es un número"},
		{"numero", "0x10", "es", "0x10"},
		{"fecha", "mañana", "es", "mañana"},
		{"texto", "2025-03-01T00:00:00", "es", "2025-03-01T00:00:00"},
	} {
		if got := valorDeColumna(col(c.tipo), c.v, i18n.Locale(c.idioma)); got != c.quiero {
			t.Errorf("%s %q en %s: %q; la web pinta %q", c.tipo, c.v, c.idioma, got, c.quiero)
		}
	}
}

func TestCarteraLineasDeColumnas(t *testing.T) {
	t.Parallel()
	p := &Portfolio{Columnas: []ColumnaPortfolio{
		{Clave: "Nombre", Nombre: "Nombre", Tipo: "nombre"},
		{Clave: "Importe", Nombre: "Importe", Tipo: "numero"},
		{Clave: "Tam", Nombre: "Tamaño", Tipo: "tamano"},
		{Clave: "Ref", Nombre: "Referencia", Tipo: "texto"},
		{Clave: "Falta", Nombre: "Falta", Tipo: "texto"},
	}}
	a := Adjunto{Nombre: "a.pdf", Valores: map[string]string{"Nombre": "a.pdf", "Importe": "2.5", "Tam": "10", "Ref": "Num. 7"}}
	if got := lineasDeColumnas(a, p, "es"); !slices.Equal(got, []string{"Importe: 2,5", "Referencia: Num. 7"}) {
		t.Errorf("%q", got)
	}
	if got := lineasDeColumnas(a, p, ""); !slices.Equal(got, []string{"Importe: 2.5", "Referencia: Num. 7"}) {
		t.Errorf("sin idioma, el de respaldo: %q", got)
	}
	if got := lineasDeColumnas(a, nil, "es"); got != nil {
		t.Errorf("%q", got)
	}
}

func TestCarteraEsPDF(t *testing.T) {
	t.Parallel()
	if !esPDF(Adjunto{Nombre: "informe", Tipo: "application/pdf"}) || !esPDF(Adjunto{Nombre: "Informe.PDF"}) ||
		esPDF(Adjunto{Nombre: "factura.xml", Tipo: "text/xml"}) {
		t.Error("un PDF es el que lo declara o el que se llama así")
	}
}

// Una cartera se abre por sus ficheros, con la pestaña que se llama como ella; lo demás,
// por las páginas y con «Adjuntos».
func TestCarteraAbreElPanelEnSusFicheros(t *testing.T) {
	t.Parallel()
	c := &Contenido{Total: 1, Adjuntos: []Adjunto{{Nombre: "a.pdf"}}, Portfolio: &Portfolio{Carpetas: []string{""}}}
	if p := NuevoPanelLateral(nil, c); p.on != PanelAdjuntos {
		t.Errorf("abre en %v", p.on)
	}
	if i := slices.IndexFunc(tiraDelPanel(c), func(x pestanaDelPanel) bool { return x.id == PanelAdjuntos }); i < 0 ||
		tiraDelPanel(c)[i].clave != "pdf.panel.portfolio" {
		t.Errorf("tira %v", tiraDelPanel(c))
	}
	c.Portfolio = nil
	if p := NuevoPanelLateral(nil, c); p.on != PanelPaginas {
		t.Errorf("sin cartera abre en %v", p.on)
	}
	// Una cartera sin ficheros no tiene pestaña de ficheros que abrir.
	if p := NuevoPanelLateral(nil, &Contenido{Portfolio: &Portfolio{}}); p.on != PanelPaginas {
		t.Errorf("cartera vacía abre en %v", p.on)
	}
}

// Dos ficheros con el mismo nombre, como en la web: cada uno con su identidad, uno
// solo es el inicial y cada uno se pide con su «cual».
func TestCarteraAdjuntosConElMismoNombre(t *testing.T) {
	t.Parallel()
	primero := Adjunto{Nombre: "informe.pdf", Carpeta: "2024"}
	segundo := Adjunto{Nombre: "informe.pdf", Carpeta: "2025", Cual: 1}
	if idDeAdjunto(primero) == idDeAdjunto(segundo) {
		t.Error("los dos tienen la misma identidad")
	}
	p := &Portfolio{Inicial: "informe.pdf", InicialCual: 1}
	if !esInicial(segundo, p) || esInicial(primero, p) {
		t.Error("solo el segundo es el inicial")
	}
	if !esInicial(primero, &Portfolio{Inicial: "informe.pdf"}) || esInicial(primero, &Portfolio{}) || esInicial(primero, nil) {
		t.Error("sin «cual», el primero; sin inicial, ninguno")
	}
	if got := camposDeAdjunto(primero); len(got) != 1 || got["nombre"] != "informe.pdf" {
		t.Errorf("%v", got)
	}
	if got := camposDeAdjunto(segundo); got["cual"] != "1" || got["nombre"] != "informe.pdf" {
		t.Errorf("%v", got)
	}
}
