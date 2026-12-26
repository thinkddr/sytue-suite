// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// marcadoresEnLinea los resume: nivel, título, página y altura.
func marcadoresEnLinea(ms []Marcador) string {
	partes := make([]string, 0, len(ms))
	for _, m := range ms {
		s := fmt.Sprintf("%d %s p%d", m.Nivel, m.Titulo, m.Pagina+1)
		if m.Altura != nil {
			s += fmt.Sprintf("@%.0f", *m.Altura)
		}
		partes = append(partes, s)
	}
	return strings.Join(partes, " | ")
}

func TestMarcadoresDeLosTitulosQueSeVen(t *testing.T) {
	hoja := func(resto string) string {
		return lineas("F1", 16, 50, 780, 12, "Informe anual") + resto + refluParrafo(300)
	}
	d := variasHojas(t,
		hoja(lineas("F1", 24, 50, 700, 30, "La primera parte es la mas larga", "del informe")+refluParrafo(600)),
		hoja(lineas("F1", 16, 50, 500, 20, "Un apartado")+refluParrafo(450)),
		hoja(lineas("F1", 24, 50, 700, 30, "La segunda parte")+refluParrafo(600)),
	)
	out := d.MarcadoresDeTitulos()
	const quiero = "0 La primera parte es la mas larga del informe p1@78 | 1 Un apartado p2@286 | 0 La segunda parte p3@78"
	if hay := marcadoresEnLinea(out.Marcadores); hay != quiero || out.DeEtiquetas || out.Leidas != 3 || out.Recortado {
		t.Errorf("propone %s (%+v)", hay, out)
	}
	if out := variasHojas(t, refluParrafo(700)).MarcadoresDeTitulos(); out.Marcadores == nil || len(out.Marcadores) != 0 {
		t.Errorf("sin títulos propone %+v", out)
	}
}

func TestMarcadoresDeLosTitulosDelAutor(t *testing.T) {
	arbol := "<< /Type /StructTreeRoot /K [10 0 R] /RoleMap << /Titular /H1 >> >>"
	documento := func(k string) string { return "<< /Type /StructElem /S /Document /P 9 0 R /K [" + k + "] >>" }
	hijo := func(tipo, resto string) string {
		return "<< /Type /StructElem /S /" + tipo + " /P ~1 /Pg 3 0 R " + resto + " >>"
	}
	for _, c := range []struct {
		nombre, contenido string
		elementos         []string
		quiero            string
	}{
		{
			"con su nivel y en su orden", marcados("Dos", "Uno", "Un parrafo"),
			[]string{documento("~2 ~3 ~4"), hijo("Titular", "/K 1"), hijo("H2", "/K 0"), hijo("P", "/K 2")},
			"0 Uno p1@121 | 1 Dos p1@91",
		},
		{
			"los H, por lo hondo que están", marcados("Libro", "Capitulo", "Otro"),
			[]string{documento("~2 ~3 ~5"), hijo("H", "/K 0"), hijo("Sect", "/K [~4]"), "<< /Type /StructElem /S /H /P ~3 /Pg 3 0 R /K 1 >>", hijo("H", "/K 2")},
			"0 Libro p1@91 | 1 Capitulo p1@121 | 0 Otro p1@151",
		},
		{
			"en varias marcas y dentro de otro", marcados("Uno", "dos"),
			[]string{documento("~2"), hijo("H1", "/K [0 ~3]"), "<< /Type /StructElem /S /Span /P ~2 /Pg 3 0 R /K 1 >>"},
			"0 Uno dos p1@91",
		},
		{
			"una palabra en dos marcas, y media más gruesa", "/P << /MCID 0 >> BDC BT /F1 10 Tf 50 700 Td (Gran) Tj ET EMC /P << /MCID 1 >> BDC BT 2 Tr /F1 10 Tf 72.23 700 Td (des) Tj ET EMC",
			[]string{documento("~2"), hijo("H1", "/K [0 1]")},
			"0 Grandes p1@91",
		},
		{
			"con el texto que dice su autor", marcados("U n o"),
			[]string{documento("~2"), hijo("H1", "/K 0 /ActualText (Uno)")},
			"0 Uno p1@91",
		},
		{
			"sin saltarse niveles", marcados("Uno", "Dos", "Tres"),
			[]string{documento("~2 ~3 ~4"), hijo("H3", "/K 0"), hijo("H6", "/K 1"), hijo("H2", "/K 2")},
			"0 Uno p1@91 | 1 Dos p1@121 | 1 Tres p1@151",
		},
		{
			"si no dicen nada, los que se ven", marcados(" ") + lineas("F1", 24, 50, 700, 30, "Grande") + refluParrafo(600),
			[]string{documento("~2"), hijo("H1", "/K 0")},
			"vistos: 0 Grande p1@78",
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			out := conEtiquetas(t, c.contenido, arbol, c.elementos...).MarcadoresDeTitulos()
			hay := marcadoresEnLinea(out.Marcadores)
			if !out.DeEtiquetas {
				hay = "vistos: " + hay
			}
			if hay != c.quiero || out.Leidas != 1 {
				t.Errorf("propone\n%s\ny tenía que ser\n%s", hay, c.quiero)
			}
		})
	}
}

// Con demasiados se quedan los de arriba; y si no da tiempo a leerlo todo, se dice.
func TestMarcadoresDeTitulosConTope(t *testing.T) {
	var hijos, marcas strings.Builder
	elementos := append(make([]string, 0, maxTitulosPropuestos+11), "")
	for i := range maxTitulosPropuestos + 10 {
		tipo := "H2"
		if i < 3 {
			tipo = "H1"
		}
		fmt.Fprintf(&hijos, "%d 0 R ", 11+i)
		fmt.Fprintf(&marcas, "/P << /MCID %d >> BDC BT /F1 5 Tf 50 %d Td (t%d) Tj ET EMC\n", i, 790-i%700, i)
		elementos = append(elementos, fmt.Sprintf("<< /Type /StructElem /S /%s /P 10 0 R /Pg 3 0 R /K %d >>", tipo, i))
	}
	elementos[0] = "<< /Type /StructElem /S /Document /P 9 0 R /K [" + hijos.String() + "] >>"
	d := refluEtiquetada(t, marcas.String(), "", elementos...)
	out := d.MarcadoresDeTitulos()
	if hay := marcadoresEnLinea(out.Marcadores); !out.Recortado || !strings.HasPrefix(hay, "0 t0 p1") || len(out.Marcadores) != 3 {
		t.Errorf("con %d títulos propone %d (%t)", maxTitulosPropuestos+10, len(out.Marcadores), out.Recortado)
	}

	antes := plazoDeTitulos
	plazoDeTitulos = time.Nanosecond
	defer func() { plazoDeTitulos = antes }()
	grande := lineas("F1", 24, 50, 700, 30, "Grande") + refluParrafo(600)
	if out := variasHojas(t, grande, grande, grande).MarcadoresDeTitulos(); out.Leidas != 1 || len(out.Marcadores) != 1 {
		t.Errorf("sin tiempo lee %d y propone %d", out.Leidas, len(out.Marcadores))
	}
	if out := d.MarcadoresDeTitulos(); out.DeEtiquetas || out.Leidas != 1 {
		t.Errorf("las etiquetas, sin tiempo: %t y %d", out.DeEtiquetas, out.Leidas)
	}
}

// La altura se dice desde el borde de arriba de la página como se ve, gire lo que gire.
func TestLaAlturaDeUnMarcador(t *testing.T) {
	for _, c := range []struct {
		pagina, dest, quiero string
	}{
		{"", "/XYZ 0 700 null", "@100"},
		{"", "/XYZ null null null", ""},
		{"", "/XYZ 0", ""},
		{"", "/Fit", ""},
		{"", "/FitH 600", "@200"},
		{"", "/FitBH 600", "@200"},
		{"", "/FitR 10 20 300 500", "@300"},
		{"", "/FitV 50", ""},
		{"", "/XYZ 0 9999 null", "@0"},
		{"", "/XYZ 0 -50 null", "@800"},
		{"/CropBox [0 100 600 700]", "/XYZ 0 650 null", "@50"},
		{"/Rotate 90", "/XYZ 150 700 null", "@150"},
		{"/Rotate 90", "/FitH 700", ""},
		{"/Rotate 90", "/FitR 10 20 300 500", ""},
		{"/Rotate 180", "/XYZ 0 700 null", "@700"},
		{"/Rotate 270", "/XYZ 150 700 null", "@450"},
	} {
		d := hojaCon(t, "/Outlines 9 0 R", "", "", c.pagina, "<< /First 10 0 R /Last 10 0 R /Count 1 >>", "<< /Title (Uno) /Parent 9 0 R /Dest [3 0 R "+c.dest+"] >>")
		ms := d.IndiceDelDocumento()
		if hay := marcadoresEnLinea(ms); hay != "0 Uno p1"+c.quiero {
			t.Errorf("%s con %s: %s", c.dest, c.pagina, hay)
		}
		if len(ms) == 0 || ms[0].Altura == nil {
			continue
		}
		escrito, err := EscribirIndicePDF(d, ms)
		if err != nil {
			t.Fatal(err)
		}
		otra := reabrir(t, escrito)
		if hay := marcadoresEnLinea(otra.IndiceDelDocumento()); hay != "0 Uno p1"+c.quiero {
			t.Errorf("%s con %s, escrito: %s", c.dest, c.pagina, hay)
		}
		if girada := c.pagina == "/Rotate 90" || c.pagina == "/Rotate 270"; girada != bytesDicen(escrito[len(d.buf):], "/XYZ 150 ") {
			t.Errorf("de lado hacen falta las dos coordenadas, y derecha sobra una: %s", escrito[len(d.buf):])
		}
	}
	lejos := -30.0
	escrito, err := EscribirIndicePDF(variasHojas(t, ""), []Marcador{{Titulo: "Uno", Altura: &lejos}})
	if err != nil || !bytesDicen(escrito, "/XYZ null 800 ") {
		t.Errorf("la altura se queda en la hoja: %v", err)
	}
}

func bytesDicen(b []byte, s string) bool { return strings.Contains(string(b), s) }
