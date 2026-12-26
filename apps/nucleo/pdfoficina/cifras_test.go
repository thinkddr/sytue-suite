// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
)

// columnaDePrueba lee unos textos separados por «|» y dice, de cada uno, su valor y su formato; los
// que se quedan en texto, «texto».
func columnaDePrueba(l *lectorDeCifras, textos, etiqueta string) string {
	ts := strings.Split(textos, "|")
	es := make([]string, len(ts))
	for i := range es {
		es[i] = etiqueta
	}
	out := make([]string, len(ts))
	for i, d := range l.columna(ts, es) {
		out[i] = d.valor + " " + d.formato
		if d.valor == "" {
			out[i] = "texto"
		}
	}
	return strings.Join(out, "|")
}

func lectorDePrueba(idioma, decimal string, cuantos int) *lectorDeCifras {
	return &lectorDeCifras{idioma: idioma, decimal: map[string]int{decimal: cuantos}, orden: map[string]int{}}
}

func TestUnaColumnaDeNumeros(t *testing.T) {
	for _, c := range []struct{ nombre, textos, quiere string }{
		{"a la española", "1.234,56|950,00", "1234.56 #,##0.00|950 #,##0.00"},
		{"a la inglesa", "1,234.56|950.00", "1234.56 #,##0.00|950 #,##0.00"},
		{"con espacios", "1 234,56|12\u202f345,6|7\u00a0000 000", "1234.56 #,##0.00|12345.6 #,##0.0|7000000 #,##0"},
		{"suizo", "1'234.50|1’000", "1234.5 #,##0.00|1000 #,##0"},
		{"sin separar los millares", "1234,5|12.345,0", "1234.5 0.0|12345 #,##0.0"},
		{"negativos", "-3|−4,5|(1.234)|12,50-", `-3 #,##0|-4.5 #,##0.0|-1234 #,##0;"("#,##0")"|-12.5 #,##0.00;#,##0.00"-"`},
		{"con el más delante", "+3,5|-2,0", `3.5 "+"0.0;-0.0|-2 0.0`},
		{"tanto por ciento", "12 %|12,5%|-3 %", `0.12 0" "%|0.125 0.0%|-0.03 0" "%`},
		{"moneda delante", "€ 12,50|-€ 3,00|€ -3,00|$1,00", `12.5 "€ "0.00|-3 "€ "0.00|-3 "€ "0.00;"€ -"0.00|1 "$"0.00`},
		{"moneda detrás", "12,50 €|12,50 EUR|3 kr.|-1,00 €", `12.5 0.00" €"|12.5 0.00" EUR"|3 0" kr."|-1 0.00" €"`},
		{"millares y decimales, por los demás", "1.234|12,5", "1234 #,##0|12.5 #,##0.0"},
		{"el cero delante de la coma", "1,234|0,125", "1.234 0.000|0.125 0.000"},
		{"dos grupos", "1.234.567|1.234", "1234567 #,##0|1234 #,##0"},
		{"nada lo dice: los millares", "1.234|2.500", "1234 #,##0|2500 #,##0"},
		{"nada lo dice, y se contradicen", "1.234|2,500|3", "texto|texto|3 0"},
		{"el que no cuadra con los demás se queda en texto", "1,5|2,5|3.55", "1.5 0.0|2.5 0.0|texto"},
		{"mal agrupados", "12.34.56|1.23,4|1.2345,6|1 23", "texto|texto|texto|texto"},
		{"lo que no es un número", "n.d.|-|12 kg|3 €/kg|A1|1/2|=1+1|10-12|2-", "texto|texto|texto|texto|texto|texto|texto|texto|texto"},
		{"más de quince cifras", "123456789012345|1234567890123456|1.234.567.890.123.456", "123456789012345 0|texto|texto"},
		{"quince, en grupos", "123.456.789.012.345|1", "123456789012345 #,##0|1 #,##0"},
		{"dos monedas y dos signos", "€ 5 €|--5|(5|5 %%", "texto|texto|texto|texto"},
	} {
		if v := columnaDePrueba(lectorDePrueba("", "", 0), c.textos, ""); v != c.quiere {
			t.Errorf("%s: %s\n  da     %s\n  quiere %s", c.nombre, c.textos, v, c.quiere)
		}
	}
}

func TestLoQueNoEsUnaCantidadSeQuedaEnTexto(t *testing.T) {
	for _, c := range []struct{ nombre, textos, etiqueta, quiere string }{
		{"códigos postales", "08001|28013", "", "texto|texto"},
		{"códigos postales por su cabecera", "28013|46001", "C.P.", "texto|texto"},
		{"las cantidades de al lado, no", "28013|46001", "Importe", "28013 0|46001 0"},
		{"el cero delante no arrastra a otros largos", "007|1234", "", "texto|1234 0"},
		{"teléfonos", "912 345 678|600 111 222", "", "texto|texto"},
		{"teléfonos seguidos", "912345678|600111222", "", "texto|texto"},
		{"teléfono de fuera", "+34912345678|+34 912 345 678", "", "texto|texto"},
		{"millares con espacios", "912 345 678|1 234 567", "", "912345678 #,##0|1234567 #,##0"},
		{"un importe debajo de una cabecera de códigos", "1.234,50", "IBAN", "1234.5 #,##0.00"},
		{"dos números en una celda", "100 120|140|130 160", "", "texto|140 0|texto"},
		{"los mismos con otros que separan los millares", "100 000|5 000", "", "100000 #,##0|5000 #,##0"},
		{"pocas cifras debajo de una de teléfonos", "12|3", "Teléfonos", "12 0|3 0"},
		{"un grupo de cuatro no es de millares", "1234.567", "", "1234.567 0.000"},
		{"cuatro cifras seguidas de una cuenta", "2100 0418 4502", "", "texto"},
		{"llamadas a notas", "(1)|(2)", "", "texto|texto"},
		{"negativos entre paréntesis", "(1)|(2)|35", "", `-1 0;"("0")"|-2 0;"("0")"|35 0`},
	} {
		if v := columnaDePrueba(lectorDePrueba("es", "", 0), c.textos, c.etiqueta); v != c.quiere {
			t.Errorf("%s: %s\n  da     %s\n  quiere %s", c.nombre, c.textos, v, c.quiere)
		}
	}
	// Y con el formato de texto: si no, al editarlos Excel les quita el cero.
	if d := lectorDePrueba("es", "", 0).columna([]string{"08001", "=1+1", "Madrid"}, make([]string, 3)); d[0].formato != "@" || d[1].formato != "@" || d[2].formato != "" {
		t.Errorf("%v", d)
	}
}

func TestElDecimalLoDiceLaColumnaLuegoElDocumentoYLuegoElIdioma(t *testing.T) {
	for _, c := range []struct {
		nombre string
		l      *lectorDeCifras
		textos string
		quiere string
	}{
		{"idioma español", lectorDePrueba("es", "", 0), "1.234|1,234", "1234 #,##0|1.234 #,##0.000"},
		{"idioma inglés", lectorDePrueba("en-GB", "", 0), "1.234|1,234", "1.234 #,##0.000|1234 #,##0"},
		{"el documento manda sobre el idioma", lectorDePrueba("en", ",", 2), "1.234", "1234 #,##0"},
		{"la columna manda sobre el documento", lectorDePrueba("es", ",", 9), "1,234.50|1.234", "1234.5 #,##0.00|1.234 #,##0.000"},
		{"precios con punto en un documento con comas", lectorDePrueba("es", ",", 9), "12.50|3.75", "12.5 0.00|3.75 0.00"},
		{"apartados en un documento con comas", lectorDePrueba("en", ",", 1), "1.1|1.2|1.10", "texto|texto|texto"},
		{"los mismos en uno con puntos", lectorDePrueba("en", ".", 9), "1.1|1.2", "1.1 0.0|1.2 0.0"},
	} {
		// Lo de la columna ya va contado en el documento.
		for x := range strings.SplitSeq(c.textos, "|") {
			q, _ := leerCifra(x)
			c.l.decimal[q.decimalSuyo()]++
		}
		if v := columnaDePrueba(c.l, c.textos, ""); v != c.quiere {
			t.Errorf("%s: da %s, quiere %s", c.nombre, v, c.quiere)
		}
	}
}

func TestLoQueDiceElDocumento(t *testing.T) {
	parrafo := func(s string) Pieza { return Pieza{Clase: Parrafo, Tramos: []Tramo{{Texto: s}}} }
	l := lectorDe(Documento{Hojas: []Hoja{{Piezas: []Pieza{
		parrafo("El total asciende a 1.234,56 y vence el 25/12/2026."),
		parrafo("Cuesta 12,50 € o £12.50 cada uno, según la versión 1.2.3."),
		{Clase: Tabla, Filas: []Fila{{Celdas: []Celda{{Piezas: []Pieza{parrafo("7,5")}}, {Piezas: []Pieza{parrafo("1.234")}}}}}},
	}}}})
	if !lectorDe(Documento{Hojas: []Hoja{{Piezas: []Pieza{parrafo("12 500")}}}}).espacios || l.espacios {
		t.Error("los espacios")
	}
	if l.decimal[","] != 3 || l.decimal["."] != 1 || l.orden[diaMes] != 1 || l.orden[mesDia] != 0 {
		t.Errorf("%v %v", l.decimal, l.orden)
	}
}

func TestFechas(t *testing.T) {
	for _, c := range []struct{ nombre, idioma, textos, quiere string }{
		{"iso", "", "2026-08-12|2026/8/2", `46246 yyyy\-mm\-dd|46236 yyyy\/m\/d`},
		{"con puntos, el día delante", "en", "12.05.2026", `46154 dd\.mm\.yyyy`},
		{"la columna aclara las demás", "", "25/12/2026|05/06/2026", `46381 dd\/mm\/yyyy|46178 dd\/mm\/yyyy`},
		{"la columna, en otro orden", "es", "12/25/2026|05/06/2026", `46381 mm\/dd\/yyyy|46148 mm\/dd\/yyyy`},
		{"nada la aclara", "", "05/06/2026", "texto"},
		{"el mismo día de las dos maneras", "", "07/07/2026", `46210 dd\/mm\/yyyy`},
		{"y con el formato de su columna", "es", "12/25/2026|07/07/2026", `46381 mm\/dd\/yyyy|46210 mm\/dd\/yyyy`},
		{"en inglés depende del país", "en", "05/06/2026", "texto"},
		{"en español no", "es", "5/6/2026", `46178 d\/m\/yyyy`},
		{"se contradicen", "es", "25/12/2026|12/25/2026|05/06/2026", `46381 dd\/mm\/yyyy|46381 mm\/dd\/yyyy|texto`},
		{"no existe", "es", "31.02.2026|32/01/2026|00/01/2026|29/02/2024", `texto|texto|texto|45351 dd\/mm\/yyyy`},
		{"con dos cifras no se sabe", "es", "25/12/26", "texto"},
		{"antes de marzo de 1900 Excel cuenta mal", "es", "28/02/1900|01/03/1900", `texto|61 dd\/mm\/yyyy`},
		{"separadores distintos", "es", "25/12-2026", "texto"},
	} {
		if v := columnaDePrueba(lectorDePrueba(c.idioma, "", 0), c.textos, ""); v != c.quiere {
			t.Errorf("%s: da %s, quiere %s", c.nombre, v, c.quiere)
		}
	}
	l := lectorDePrueba("", "", 0)
	l.orden[mesDia] = 1
	if v := columnaDePrueba(l, "05/06/2026", ""); v != `46148 mm\/dd\/yyyy` {
		t.Errorf("por el documento: %s", v)
	}
}

// Fuera de una tabla, solo lo que no puede ser otra cosa.
func TestUnNumeroSuelto(t *testing.T) {
	l := lectorDePrueba("es", "", 0)
	for s, quiere := range map[string]string{"12": "", "2026": "", "1 234": "", "1.234,50": "1234.5", "12 €": "12", "3 %": "0.03", "Total": ""} {
		if v := l.suelta(s).valor; v != quiere {
			t.Errorf("%q: %q, quiere %q", s, v, quiere)
		}
	}
}

// El formato enseña lo mismo que decía el PDF, según el lector de formatos de Sheets.
func TestElFormatoEnsenaLoMismoQueElPDF(t *testing.T) {
	l := lectorDePrueba("es", ",", 5)
	for _, s := range []string{
		"1.234,56", "0,50", "12 %", "12,5%", "-3", "(1.234,00)", "€ 12,50", "12,50 €", "€ -3,00", "+3,5", "12,50-", "1.234.567", "1.234 kr",
	} {
		d := l.columna([]string{s}, []string{""})[0]
		v, err := strconv.ParseFloat(d.valor, 64)
		if err != nil {
			t.Errorf("%q no es un número: %+v", s, d)
			continue
		}
		if x, _ := numfmt.ConMascara(d.formato, v); x != s {
			t.Errorf("%q se lee %q con %v y %s", s, x, v, d.formato)
		}
	}
}

// Los idiomas que escriben el decimal con punto son los que dice i18n.
func TestLosIdiomasQueEscribenElDecimalConPunto(t *testing.T) {
	for _, l := range i18n.Locales {
		_, decimal := i18n.Separadores(l)
		if idiomaConPunto.MatchString(string(l)) != (decimal == ".") {
			t.Errorf("%s: %q", l, decimal)
		}
	}
	for s, punto := range map[string]bool{"de-CH": true, "de-DE": false, "es-MX": true, "es-ES": false, "eng": false, "EN-us": true} {
		if idiomaConPunto.MatchString(s) != punto {
			t.Error(s)
		}
	}
}

func TestLasPalabrasQueIdentifican(t *testing.T) {
	for s, quiere := range map[string]bool{"C.P.": true, "Cód. postal": true, "Teléfono:": true, "Tel.": true, "Telas": false, "Telefónica": false, "Mobiliario": false, "": false} {
		if esDeCodigos(s) != quiere {
			t.Error(s)
		}
	}
}
