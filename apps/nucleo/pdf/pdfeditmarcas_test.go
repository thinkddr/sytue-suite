// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Editar lo que va dentro de una marca con /ActualText (pdfeditmarcas.go): el
// cuadro enseña el texto de la marca, y reescribirlo cambia también la marca,
// que es lo que leen buscar y copiar.
package pdf

import (
	"slices"
	"strings"
	"testing"
)

const helveticaSimple = `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>`

func docConMarcas(t *testing.T, contenido, recursos string) *PDFDoc {
	t.Helper()
	if recursos == "" {
		recursos = helvetica
	}
	d, err := LeerPDF(pdfConContenido(t, contenido, recursos, helveticaSimple))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func editarYLeer(t *testing.T, d *PDFDoc, id int, nuevo string) (*PDFDoc, string) {
	t.Helper()
	out, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: id, Nuevo: nuevo}})
	if err != nil {
		t.Fatal(err)
	}
	editado, err := LeerPDF(out)
	if err != nil {
		t.Fatal(err)
	}
	return editado, string(contenidoDeSalida(t, out))
}

func textoDePagina(t *testing.T, d *PDFDoc) string {
	t.Helper()
	txt, err := d.TextoPlano(0)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(txt)
}

// Antes el cuadro decía «Hxla» (los glifos) y, al reescribirlo, la marca seguía
// diciendo «Hola»: buscar «Chao» en el documento editado no lo encontraba.
func TestEditarTextoConActualText(t *testing.T) {
	d := docConMarcas(t, `BT /F1 12 Tf 10 50 Td /Span <</ActualText (Hola)>> BDC (Hxla) Tj EMC `+
		`/Span <</ActualText <FEFF00AD>>> BDC (-) Tj EMC ET`, "")
	if got := textosEditables(t, d); !slices.Equal(got, []string{"Hola"}) {
		t.Fatalf("el cuadro debía dar el texto de la marca, y un guion blando no es texto que editar: %q", got)
	}
	editado, contenido := editarYLeer(t, d, 0, "Chao")
	// El guion blando sigue ahí, como al extraer el original.
	if got := textoDePagina(t, editado); got != "Chao\u00ad" {
		t.Errorf("tras editar se lee %q:\n%s", got, contenido)
	}
	if got := textosEditables(t, editado); !slices.Equal(got, []string{"Chao"}) {
		t.Errorf("el cuadro del editado da %q", got)
	}
}

// Una marca con nombre de /Properties se reescribe en línea, con lo demás que
// llevaba, y el diccionario compartido no se toca.
func TestEditarTextoConActualTextConNombre(t *testing.T) {
	d := docConMarcas(t, `BT /F1 12 Tf 10 50 Td /Span /P0 BDC (Hxla) Tj EMC ET`,
		`/Resources << /Font << /F1 5 0 R >> /Properties << /P0 << /ActualText (Hola) /Lang (es) >> >> >>`)
	editado, contenido := editarYLeer(t, d, 0, "Chao")
	if got := textoDePagina(t, editado); got != "Chao" {
		t.Errorf("tras editar se lee %q", got)
	}
	if !strings.Contains(contenido, "/Lang (es)") || strings.Contains(contenido, "/P0 BDC") {
		t.Errorf("la marca debía ir en línea y conservar /Lang:\n%s", contenido)
	}
	p, _ := editado.Pagina(0)
	rec, _ := editado.resolver(p.dict["Resources"]).(pdfDict)
	props, _ := editado.resolver(rec["Properties"]).(pdfDict)
	p0, _ := editado.resolver(props["P0"]).(pdfDict)
	if s, _ := p0["ActualText"].(pdfString); string(s) != "Hola" {
		t.Errorf("el /P0 de /Properties no se debía tocar: %v", p0)
	}
}

// Lo que pinta una marca en una línea es un fragmento que ocupa el hueco de
// todos sus operadores; lo de detrás, colocado por su cuenta, no se mueve.
func TestEditarMarcaDeVariosOperadores(t *testing.T) {
	d := docConMarcas(t, `BT /F1 12 Tf 10 50 Td /Span <</ActualText (AB)>> BDC 2 Ts (A) Tj 0 Ts (BBBB) Tj EMC `+
		`45 0 Td (C) Tj ET`, "")
	a, err := d.AnalizarEdicion(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Fragmentos) != 2 || a.Fragmentos[0].Texto != "AB" || a.Fragmentos[1].Texto != "C" {
		t.Fatalf("fragmentos %+v", a.Fragmentos)
	}
	// A y cuatro B de Helvetica a 12 puntos: 667 + 4·667 milésimas.
	if got := a.Fragmentos[0].AnchoDisponible; got < 40.01 || got > 40.03 {
		t.Errorf("el hueco debía ser el de los dos operadores, 40,02: %v", got)
	}
	editado, contenido := editarYLeer(t, d, 0, "XY")
	b, err := editado.AnalizarEdicion(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Fragmentos) != 2 || b.Fragmentos[0].Texto != "XY" || b.Fragmentos[1].X != a.Fragmentos[1].X {
		t.Errorf("tras editar: %+v", b.Fragmentos)
	}
	if got := textoDePagina(t, editado); got != "XY C" {
		t.Errorf("se lee %q", got)
	}
	// El primero iba subido (2 Ts): lo nuevo va en la línea de los demás.
	if !strings.Contains(contenido, "0 Ts\n") || !strings.Contains(contenido, "2 Ts\n") || !strings.Contains(contenido, "() Tj") {
		t.Errorf("lo nuevo debía ir sin subir y el segundo operador vacío:\n%s", contenido)
	}
}

// Sin poder juntarlos (varias líneas, o un texto detrás que empieza donde acaba
// la marca), cada operador es su fragmento, y reescribir uno quita el
// /ActualText: el texto vuelve a ser el de los glifos, que es el que cambió.
func TestEditarMarcaQueNoSePuedeJuntar(t *testing.T) {
	for _, c := range []struct {
		que, contenido string
		cuadro         []string
		leido          string
		quedan         int // marcas que siguen con /ActualText
	}{
		{
			"dos líneas", `BT /F1 12 Tf 10 50 Td /Span <</ActualText (Hola Adios)>> BDC (Hola) Tj 0 -20 Td (Adios) Tj EMC ET`,
			[]string{"Hola", "Adios"},
			"Chao\nAdios", 0,
		},
		{
			"texto detrás sin colocar", `BT /F1 12 Tf 10 50 Td /Span <</ActualText (AB)>> BDC (A) Tj (B) Tj EMC (C) Tj ET`,
			[]string{"A", "B", "C"},
			"ChaoBC", 0,
		},
		// La de fuera pinta A y C, con otra marca entre ellas: no hay un sitio
		// donde poner su texto entero.
		{
			"otra marca dentro", `BT /F1 12 Tf 10 50 Td /Span <</ActualText (AB)>> BDC (A) Tj /Span <</ActualText (X)>> BDC (B) Tj EMC (C) Tj EMC ET`,
			[]string{"A", "X", "C"},
			"ChaoXC", 1,
		},
	} {
		t.Run(c.que, func(t *testing.T) {
			d := docConMarcas(t, c.contenido, "")
			if got := textosEditables(t, d); !slices.Equal(got, c.cuadro) {
				t.Fatalf("cuadro %q", got)
			}
			editado, contenido := editarYLeer(t, d, 0, "Chao")
			if got := textoDePagina(t, editado); got != c.leido {
				t.Errorf("se lee %q", got)
			}
			if n := strings.Count(contenido, "ActualText"); n != c.quedan {
				t.Errorf("la marca debía quedarse sin /ActualText (quedan %d):\n%s", n, contenido)
			}
		})
	}
}
