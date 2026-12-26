// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// formularioConTotales: dos líneas (unidades × precio), su subtotal por notación
// simplificada, el total como suma del grupo «linea» y un IVA en porcentaje. El
// /CO va AL REVÉS que el árbol a propósito: el total está antes que los
// subtotales en /Fields y tiene que calcularse después. Los widgets de `extra`
// van detrás, del 15 en adelante, en /Fields y en la página.
func formularioConTotales(t *testing.T, extra ...string) []byte {
	t.Helper()
	tx := func(nombre, extra string) string {
		return fmt.Sprintf(`<< /Type /Annot /Subtype /Widget /FT /Tx /T (%s) /Rect [20 500 200 520] /DA (/Helv 10 Tf 0 g) %s >>`, nombre, extra)
	}
	js := func(clave, codigo string) string {
		return fmt.Sprintf(`/%s << /S /JavaScript /JS (%s) >>`, clave, strings.NewReplacer(`(`, `\(`, `)`, `\)`).Replace(codigo))
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R 6 0 R 7 0 R 8 0 R 9 0 R 13 0 R 14 0 R] /CO [11 0 R 12 0 R 5 0 R 14 0 R] /DA (/Helv 0 Tf 0 g) >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R /Annots [5 0 R 6 0 R 7 0 R 8 0 R 9 0 R 11 0 R 12 0 R 13 0 R 14 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		// 5: el total, con formato «1.234,50 EUR»
		tx("total", `/V (0) /AA << `+js("C", `AFSimple_Calculate("SUM", new Array ("linea"));`)+` `+js("F", `AFNumber_Format(2, 2, 0, 0, " EUR", false);`)+` >>`),
		tx("uds1", ""), tx("precio1", ""), tx("uds2", ""), tx("precio2", ""),
		// 10: el grupo de los subtotales
		`<< /T (linea) /Kids [11 0 R 12 0 R] >>`,
		tx("1", `/Parent 10 0 R /AA << `+js("C", `/** BVCALC uds1 * precio1 EVCALC **/ event.value = 0;`)+` >>`),
		tx("2", `/Parent 10 0 R /AA << `+js("C", `/** BVCALC uds2*(precio2 - 1) EVCALC **/ event.value = 0;`)+` >>`),
		// 13: un cálculo que NO se reconoce: se deja como está
		tx("raro", `/V (antes) /AA << `+js("C", `event.value = app.alert("hola");`)+` >>`),
		// 14: porcentaje sobre el total
		tx("iva", `/AA << `+js("C", `/** BVCALC 21 / 100 EVCALC **/`)+` `+js("F", `AFPercent_Format(1, 2);`)+` >>`),
	}
	// El grupo va en /Fields en lugar de sus hijos.
	objs[0] = strings.Replace(objs[0], "9 0 R 13 0 R", "9 0 R 10 0 R 13 0 R", 1)
	refs := ""
	for i := range extra {
		refs += fmt.Sprintf(" %d 0 R", len(objs)+1+i)
	}
	objs[0] = strings.Replace(objs[0], "14 0 R]", "14 0 R"+refs+"]", 1)
	objs[2] = strings.Replace(objs[2], "14 0 R]", "14 0 R"+refs+"]", 1)
	todos := slices.Concat(objs, extra)
	return pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(todos)+1), todos)
}

// Rellenar los sumandos pone al día el total: entregar un impreso con las líneas
// nuevas y el total de antes es entregar un impreso que miente.
func TestRellenarRecalculaLosTotales(t *testing.T) {
	doc := reabrir(t, formularioConTotales(t))
	if c := campoDe(t, doc, "total"); !c.Calculado {
		t.Fatal("el total no se da por calculado")
	}
	if c := campoDe(t, doc, "raro"); c.Calculado {
		t.Fatal("un guion que no se reconoce no es un cálculo que sepamos hacer")
	}
	salida, err := RellenarFormularioPDF(doc, map[string]string{
		"uds1": "3", "precio1": "410,5", "uds2": "2", "precio2": "2.25", "total": "999",
	})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, salida)
	for nombre, quiero := range map[string]string{
		"linea.1": "1231.5", "linea.2": "2.5", "total": "1234", "raro": "antes", "iva": "0.21",
	} {
		if c := campoDe(t, d2, nombre); c.Valor != quiero {
			t.Errorf("%s = %q, quería %q", nombre, c.Valor, quiero)
		}
	}
	// El valor guardado es el número; lo dibujado, su formato.
	// La letra va incrustada y el dibujo lleva glifos, no texto: se cuenta que haya
	// uno por carácter del texto con formato.
	for nombre, quiero := range map[string]string{"total": "1.234,00 EUR", "iva": "21,0%"} {
		c := campoDe(t, d2, nombre)
		if got := c.formatoVisible(c.Valor); got != quiero {
			t.Errorf("%s se enseña como %q, quería %q", nombre, got, quiero)
		}
		_, dibujo := dibujoDe(t, d2, objetoDeCampo(t, d2, nombre))
		m := reGlifos.FindStringSubmatch(dibujo)
		if len(m) != 2 || len(m[1]) != 4*len(quiero) {
			t.Errorf("%s no se dibuja con su formato (%d caracteres):\n%s", nombre, len(quiero), dibujo)
		}
	}
}

var reGlifos = regexp.MustCompile(`<([0-9A-F]+)> Tj`)

func TestNumeroConFormato(t *testing.T) {
	for _, c := range []struct {
		v             float64
		dec, sep, neg int
		moneda        string
		delante       bool
		quiero        string
	}{
		{1234567.891, 2, 0, 0, "", false, "1,234,567.89"},
		{1234.5, 2, 1, 0, "", false, "1234.50"},
		{1234.5, 2, 2, 0, " €", false, "1.234,50 €"},
		{1234.5, 0, 3, 0, "", false, "1235"},
		{1234.5, 1, 4, 0, "", false, "1'234.5"},
		{-12.5, 2, 0, 0, "$", true, "-$12.50"},
		{-12.5, 2, 0, 2, "$", true, "($12.50)"},
		{-0.001, 2, 0, 0, "", false, "0.00"}, // nada de «-0.00»
		{999, 0, 0, 0, "", false, "999"},
	} {
		if got := numeroConFormato(c.v, c.dec, c.sep, c.neg, c.moneda, c.delante); got != c.quiero {
			t.Errorf("%v → %q, quería %q", c.v, got, c.quiero)
		}
	}
}

// Lo que no es EXACTAMENTE una de las formas que genera Acrobat no se evalúa:
// aquí no hay intérprete y no se adivina lo que haría el resto del guion.
func TestCalcularSoloReconoceLoQueGeneraAcrobat(t *testing.T) {
	valores := map[string]string{"a": "2", "b": "3", "g.x": "10", "g.y": "3", "con espacio": "4"}
	orden := []string{"a", "b", "g.x", "g.y", "con espacio"}
	for codigo, quiero := range map[string]string{
		`AFSimple_Calculate("SUM", new Array ("a", "b"));`:        "5",
		`AFSimple_Calculate("PRD", new Array("a","b","g"))`:       "180",
		`AFSimple_Calculate("AVG", new Array("g"));`:              "6.5",
		`AFSimple_Calculate("MIN", new Array("a", "b"));`:         "2",
		`AFSimple_Calculate("MAX", new Array("a", "b"));`:         "3",
		`/** BVCALC (a + b) * -2 / 4 EVCALC **/ event.value = 1;`: "-2.5",
		`/** BVCALC con\ espacio + 0.1 + 0.2 EVCALC **/`:          "4.3",
		`/** BVCALC g EVCALC **/`:                                 "13",
	} {
		if got, ok := calcular(codigo, orden, valores); !ok || got != quiero {
			t.Errorf("%s → %q (%v), quería %q", codigo, got, ok, quiero)
		}
	}
	for _, codigo := range []string{
		``,
		`event.value = this.getField("a").value * 2;`,
		`AFSimple_Calculate("SUM", new Array("a", b()));`,
		`AFSimple_Calculate("SUM", new Array("a")); app.launchURL("http://x");`,
		`AFSimple_Calculate("SUM", new Array("no_existe"));`,
		`/** BVCALC a / 0 EVCALC **/`,
		`/** BVCALC a + EVCALC **/`,
		`/** BVCALC f(a) EVCALC **/`,
	} {
		if got, ok := calcular(codigo, orden, valores); ok {
			t.Errorf("%q se evaluó a %q y no debía", codigo, got)
		}
	}
}
