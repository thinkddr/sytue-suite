// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
	"unicode/utf16"
)

func hojaDeCSV(t *testing.T, datos, idioma string) sheetData {
	t.Helper()
	res, err := ImportLocalized("datos.csv", []byte(datos), false, idioma)
	if err != nil || res.Kind != KindSpreadsheet {
		t.Fatalf("importar %q: %v", datos, err)
	}
	return parseSheetModelJSON(t, res.Content).Sheets[0]
}

// comoEsta es la hoja en una línea: cada celda con lo que guarda y, si lo tiene, su formato.
func comoEsta(h sheetData, refs ...string) string {
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = h.Cells[r]
		if f := h.Formats[r]; f.ID != "" {
			out[i] += "{" + f.ID + f.Mask + "}"
		}
	}
	return strings.Join(out, " | ")
}

// TestUnCSVSeLeeComoLoEscribieron: el separador, el decimal, el orden de la fecha y los códigos
// salen de lo que trae el fichero.
func TestUnCSVSeLeeComoLoEscribieron(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ nombre, csv, idioma, refs, quiero string }{
		{"punto y coma", "Nombre;Precio\nCafé;1,50\nTé;2,00\n", "", "A1 B1 A2 B2 B3", "Nombre | Precio | Café | 1.50 | 2.00"},
		{"coma", "a,1.5,\"1,234.50\"\n", "", "A1 B1 C1", "a | 1.5 | 1234.50{thousands}"},
		{"miles por lo que dice la columna", "x;1.234\ny;5,5", "", "B1 B2", "1234{thousands} | 5.5"},
		{"punto decimal con punto y coma", "x;1.5\ny;1.234", "", "B1 B2", "1.5 | 1.234"},
		{"cada columna con lo suyo", "1,5;1.5\n2,25;2.25", "", "A1 B1 A2 B2", "1.5 | 1.5 | 2.25 | 2.25"},
		{"comas decimales sin comillas", "1,5;2,5\n3,5;4,5", "", "A1 B1", "1.5 | 2.5"},
		{"tabuladores", "a\tb\n1,5\t2", "", "A2 B2", "1.5 | 2"},
		{"sin pista, el idioma", "a\tb\nx\t1,234", "es", "B2", "1.234"},
		{"sin pista, el idioma en inglés", "a\tb\nx\t1,234", "en", "B2", "1234{thousands}"},
		{"barras", "a|b\n1|2\n", "", "A1 B2", "a | 2"},
		{"lo dice Excel", "sep=|\na,b|c\n", "", "A1 B1", "a,b | c"},
		{"espacios duros de miles", "a;1\u00a0234,5\nb;1 234,50", "", "B1 B2", "1234.5{thousands} | 1234.50{thousands}"},
		{"importes y porcentajes", "1.234,56 €;12 %;-3,5", "", "A1 B1 C1", "1234.56{currency} | 0.12{percent} | -3.5"},
		{"fechas día/mes", "15/03/2024;04/03/2024", "", "A1 B1", "45366{date} | 45355{date}"},
		{"fechas mes/día", "03/15/2024,1.5\n03/04/2024,2.5", "", "A1 A2", "45366{date} | 45355{date}"},
		{"fecha ISO con hora", "2024-03-15 10:30;2024-03-15", "", "A1 B1", "45366.4375{customd/m/yyyy h:mm} | 45366{date}"},
		{"fechas que se contradicen", "15/03/2024;1\n03/15/2024;2", "", "A1 A2", "15/03/2024 | 03/15/2024"},
		{
			"códigos", "08001;600 111 222;+34600111222;41111111111111112222;1E5;192.168.100.200;10.0.0.1", "", "A1 B1 C1 D1 E1 F1 G1",
			"&#39;08001 | 600 111 222 | &#39;+34600111222 | &#39;41111111111111112222 | &#39;1E5 | 192.168.100.200 | 10.0.0.1",
		},
		{"versiones e IP en la misma columna", "192.168.100.200\n10.0.0.1", "", "A1 A2", "192.168.100.200 | 10.0.0.1"},
		{"nada de fechas a medias", "3/4;mar-24;SEP-2;15 mar;3 1/2", "", "A1 B1 C1 D1 E1", "3/4 | mar-24 | SEP-2 | 15 mar | 3 1/2"},
		{"una fórmula no se ejecuta", `=1+1;=""007"";"=""007""";-A1+3`, "", "A1 C1 D1", "&#39;=1+1 | &#39;007 | -A1+3"},
		{"el apóstrofo es del texto", "'90s;'5", "", "A1 B1", "'90s | &#39;&#39;5"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			quiero := strings.ReplaceAll(c.quiero, "&#39;", "'")
			if got := comoEsta(hojaDeCSV(t, c.csv, c.idioma), strings.Fields(c.refs)...); got != quiero {
				t.Errorf("sale  %s\nquiero %s", got, quiero)
			}
		})
	}
}

// TestLasCeldasDeUnCSV: comillas, saltos dentro, filas vacías y juegos de caracteres.
func TestLasCeldasDeUnCSV(t *testing.T) {
	t.Parallel()
	h := hojaDeCSV(t, "\uFEFFa,\"b, c\",\"dice \"\"hola\"\"\"\r\n\r\n\"dos\r\nlíneas\",5\" de,\"sin cerrar\r\nfin <b>&,\r\n", "")
	for ref, quiero := range map[string]string{
		"A1": "a", "B1": "b, c", "C1": `dice "hola"`, "A3": "dos\nlíneas", "B3": `5" de`, "C3": `"sin cerrar`,
		"A4": "fin &lt;b&gt;&amp;",
	} {
		if h.Cells[ref] != quiero {
			t.Errorf("%s = %q, quiero %q", ref, h.Cells[ref], quiero)
		}
	}
	if len(h.Cells) != 7 {
		t.Errorf("salen %d celdas: %v", len(h.Cells), h.Cells)
	}
	if h := hojaDeCSV(t, "A\xf1o;Le\xf3n;5 \x80\n", ""); comoEsta(h, "A1", "B1", "C1") != "Año | León | 5{currency}" {
		t.Errorf("Windows-1252: %v", h.Cells)
	}
	for _, orden := range []binary.ByteOrder{binary.LittleEndian, binary.BigEndian} {
		us := utf16.Encode([]rune("\uFEFFAño\t1,5\nx\t2"))
		b := make([]byte, 2*len(us))
		for i, u := range us {
			orden.PutUint16(b[2*i:], u)
		}
		if h := hojaDeCSV(t, string(b), "es"); comoEsta(h, "A1", "B1") != "Año | 1.5" {
			t.Errorf("UTF-16: %v", h.Cells)
		}
	}
	if _, err := Import("x.csv", []byte("a,b\x00\x01\x02")); err == nil {
		t.Error("un binario con nombre de .csv no es una hoja vacía: es un error")
	}
}

// TestUnCSVQueNoCabeSeAbreRecortado, con su aviso, como un .xlsx.
func TestUnCSVQueNoCabeSeAbreRecortado(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	relleno := strings.Repeat("palabra ", 30)
	for i := range 2 * MaxContenidoSembrado / len(relleno) {
		fmt.Fprintf(&b, "%d,%s\n", i, relleno)
	}
	res, err := ImportLocalized("grande.csv", []byte(b.String()), false, "es")
	if err != nil {
		t.Fatal(err)
	}
	m := parseSheetModelJSON(t, res.Content)
	if !res.Truncated || len(m.Sheets) != 2 || len(m.Sheets[1].Cells) < 1000 {
		t.Errorf("recortado %v, %d hojas, %v", res.Truncated, len(m.Sheets), m.Sheets[0].Cells)
	}
}
