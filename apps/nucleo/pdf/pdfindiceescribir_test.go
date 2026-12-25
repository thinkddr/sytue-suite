// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Checks de escribir el índice.
//
// El check de verdad es la IDA Y VUELTA: se escribe un árbol anidado y se relee
// con `IndiceDelDocumento`, que es código independiente y ya probado. Un árbol
// de marcadores tiene seis enlaces por nodo (/First, /Last, /Next, /Prev,
// /Parent, /Count) y equivocarse en uno solo da un índice que el lector recorre
// a medias sin dar ningún error: comprobar el diccionario clave a clave no lo
// vería, releerlo sí.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestElIndiceEscritoSeVuelveALeerIgual(t *testing.T) {
	d := docConIndice(t, "",
		// El documento YA trae un índice: reescribirlo es el caso real, no
		// ponerle uno a un documento pelado.
		`<< /Type /Outlines /First 7 0 R /Last 7 0 R /Count 1 >>`,
		`<< /Title (viejo) /Parent 6 0 R /Dest [3 0 R /Fit] >>`,
	)

	quiero := []Marcador{
		{Titulo: "Uno", Pagina: 0, Nivel: 0},
		{Titulo: "Uno.a", Pagina: 1, Nivel: 1},
		{Titulo: "Uno.b", Pagina: 1, Nivel: 1, Abierto: true},
		// Volver a nivel 0 después de dos hijos es donde se rompe un árbol mal
		// enlazado: «Dos» tiene que ser hermano de «Uno», no de «Uno.b».
		{Titulo: "Dos", Pagina: 2, Nivel: 0},
	}
	salida, err := EscribirIndicePDF(d, quiero)
	if err != nil {
		t.Fatalf("EscribirIndicePDF: %v", err)
	}
	// Va por anexo: el fichero CRECE y lo anterior sigue byte a byte donde estaba.
	if len(salida) <= len(d.buf) || !bytes.Equal(salida[:len(d.buf)], d.buf) {
		t.Fatal("el índice no se escribió por anexo: se ha reescrito el original")
	}

	releido, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("LeerPDF de la salida: %v", err)
	}
	got := releido.IndiceDelDocumento()
	if len(got) != len(quiero) {
		t.Fatalf("releído %d marcadores, quería %d: %+v", len(got), len(quiero), got)
	}
	for i := range quiero {
		if got[i].Titulo != quiero[i].Titulo || got[i].Pagina != quiero[i].Pagina ||
			got[i].Nivel != quiero[i].Nivel {
			t.Errorf("marcador %d = %+v, quería %+v", i, got[i], quiero[i])
		}
	}
	// El viejo tiene que haber DESAPARECIDO: si el catálogo siguiera apuntando al
	// árbol anterior, el documento tendría dos índices y el lector vería el malo.
	for _, m := range got {
		if m.Titulo == "viejo" {
			t.Error("el índice anterior sigue ahí")
		}
	}
}

// TestUnaListaVaciaQuitaElIndice: es la única forma de deshacerse del índice de
// un documento mal generado, así que tiene que quitar la clave del catálogo y no
// dejar un árbol sin entradas —que un lector enseña como panel vacío—.
func TestUnaListaVaciaQuitaElIndice(t *testing.T) {
	d := docConIndice(t, "",
		`<< /Type /Outlines /First 7 0 R /Last 7 0 R /Count 1 >>`,
		`<< /Title (algo) /Parent 6 0 R /Dest [3 0 R /Fit] >>`,
	)
	salida, err := EscribirIndicePDF(d, nil)
	if err != nil {
		t.Fatalf("EscribirIndicePDF: %v", err)
	}
	releido, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	if got := releido.IndiceDelDocumento(); len(got) != 0 {
		t.Errorf("quedaron %d marcadores: %+v", len(got), got)
	}
	if raiz, ok := releido.resolver(releido.trailer["Root"]).(pdfDict); ok {
		if _, hay := raiz["Outlines"]; hay {
			t.Error("el catálogo conserva /Outlines: debe quitarse la clave, no vaciar el árbol")
		}
	}
}

// TestUnMarcadorNoPuedeApuntarFueraDelDocumento: el nivel se corrige en silencio
// —una sangría rara no es motivo para perder el trabajo— pero una página que no
// existe sí se rechaza: escribirla daría un marcador que no navega a ningún
// sitio, que es exactamente el defecto que esta función viene a arreglar.
func TestUnMarcadorNoPuedeApuntarFueraDelDocumento(t *testing.T) {
	d := docConIndice(t, "", `<< /Type /Outlines >>`)
	if _, err := EscribirIndicePDF(d, []Marcador{{Titulo: "x", Pagina: 9}}); err == nil {
		t.Error("una página inexistente debería rechazarse")
	}

	// El primero sangrado y un salto de nivel se ARREGLAN: el resultado es un
	// árbol legal, no un error.
	salida, err := EscribirIndicePDF(d, []Marcador{
		{Titulo: "sangrado sin padre", Pagina: 0, Nivel: 3},
		{Titulo: "salto", Pagina: 0, Nivel: 7},
		{Titulo: "", Pagina: 0}, // sin título: se cae de la lista, no rompe
	})
	if err != nil {
		t.Fatalf("EscribirIndicePDF: %v", err)
	}
	releido, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	got := releido.IndiceDelDocumento()
	if len(got) != 2 || got[0].Nivel != 0 || got[1].Nivel != 1 {
		t.Errorf("niveles sin arreglar: %+v", got)
	}
}

// El marcador que llegaba por un nombre lo conserva al guardar el índice, mientras siga yendo
// adonde lleva ese nombre.
func TestElIndiceConservaLosNombres(t *testing.T) {
	d := conDestinos(t, "/Dests << /llano [4 0 R /XYZ null 150 null] >> /Names << /Dests << /Names [(raro\xff) [5 0 R /Fit]] >> >> /Outlines 6 0 R", "",
		"<< /First 7 0 R /Last 11 0 R >>",
		"<< /Title (A) /Dest /llano /Next 8 0 R >>",
		"<< /Title (B) /A << /S /GoTo /D (raro\xff) >> /Next 9 0 R >>",
		"<< /Title (C) /Dest /llano /Next 10 0 R >>",
		"<< /Title (D) /Dest /llano /Next 11 0 R >>",
		"<< /Title (E) /Dest [3 0 R /Fit] >>")
	ms := d.IndiceDelDocumento()
	ms[0], ms[1] = ms[1], ms[0] // de sitio en el índice, no de destino
	ms[2].Pagina, ms[2].Altura = 0, nil
	ms[3].Altura = nil
	// Una versión anterior de la app no dice cuál era: el nombre se conserva igual.
	sinDecirCual := ms[1]
	sinDecirCual.Titulo, sinDecirCual.Era = "H", 0
	ms[4].Titulo = "Con otro título"
	ms = append(ms, Marcador{Titulo: "F", Pagina: 2, Nombrado: "no está"}, Marcador{Titulo: "G", Pagina: 0, Nombrado: "raro\xff"}, sinDecirCual)
	out, err := EscribirIndicePDF(d, ms)
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	var quedan []string
	d.nodosDelIndice(func(_ pdfRef, nodo pdfDict) {
		quedan = append(quedan, fmt.Sprintf("%s:%T", decodificarTextoPDF(nodo["Title"].(pdfString)), nodo["Dest"]))
	})
	if hay := strings.Join(quedan, " "); hay != "B:<nil> A:pdf.pdfName C:pdf.pdfArray D:pdf.pdfArray Con otro título:pdf.pdfArray F:pdf.pdfArray G:pdf.pdfArray H:pdf.pdfName" {
		t.Errorf("quedan %s", hay)
	}
	if hay := listados(d); !strings.Contains(hay, "llano:1:50: 0e 2m") {
		t.Errorf("los usos: %s", hay)
	}
}

// conMarcadoresDeTodo son marcadores que hacen de todo en un documento de tres páginas.
func conMarcadoresDeTodo(t *testing.T) *PDFDoc {
	t.Helper()
	return conDestinos(t, "/Outlines 6 0 R", "",
		"<< /First 7 0 R /Last 14 0 R /Count 8 >>",
		"<< /Title (Encaje) /Dest [4 0 R /FitR 10 20 100 120] /C [1 0 0] /F 2 /SE 3 0 R /Next 8 0 R >>",
		"<< /Title (Zoom) /A << /S /GoTo /D [5 0 R /XYZ 0 150 2] /Next << /S /Named /N /Print >> >> /C [0 0 0] /F 1 /Next 9 0 R >>",
		"<< /Title (Web) /A << /S /URI /URI (https://example.org/a) /IsMap true >> /F 3 /Next 10 0 R >>",
		"<< /Title (Otra) /A << /S /URI /URI (file:///etc/passwd) >> /Next 11 0 R >>",
		"<< /Title (Fuera) /A << /S /GoToR /F (otro.pdf) /D [0 /Fit] >> /Next 12 0 R >>",
		"<< /Title (Nada) /C [.5 .5] /Next 13 0 R >>",
		"<< /Title (Mala) /Dest [99 0 R /Fit] /C [2 -1 .5] /Next 14 0 R >>",
		"<< /Title (Llana) /Dest [3 0 R /Fit] >>")
}

func escritoEn(t *testing.T, d *PDFDoc, ms []Marcador) (nodos []pdfDict, leidos []Marcador) {
	t.Helper()
	out, err := EscribirIndicePDF(d, ms)
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	d.recorrerMarcadores(func(nodo pdfDict, _ int) { nodos = append(nodos, nodo) })
	return nodos, d.IndiceDelDocumento()
}

func TestDeUnMarcadorSeLeeComoSeVeYQueHace(t *testing.T) {
	hay := conMarcadoresDeTodo(t).IndiceDelDocumento()
	son := make([]string, 0, len(hay))
	for _, m := range hay {
		son = append(son, fmt.Sprintf("%d %s p%d %s %t %t %s %s", m.Era, m.Titulo, m.Pagina, m.Color, m.Negrita, m.Cursiva, m.Web, m.Hace))
	}
	quiero := []string{
		"1 Encaje p1 #ff0000 true false  ", "2 Zoom p2  false true  ", "3 Web p-1  true true https://example.org/a ",
		"4 Otra p-1  false false  URI", "5 Fuera p-1  false false  GoToR", "6 Nada p-1  false false  ",
		"7 Mala p-1 #ff0080 false false  ", "8 Llana p0  false false  ",
	}
	if !slices.Equal(son, quiero) {
		t.Errorf("se lee\n%s", strings.Join(son, "\n"))
	}
}

// Guardar el índice sin tocar un marcador no le cambia nada: antes el que abría una web
// acababa en la primera página, y los colores y el encaje se perdían.
func TestGuardarElIndiceNoCambiaLoQueNoSeToca(t *testing.T) {
	d := conMarcadoresDeTodo(t)
	var antes []pdfDict
	d.recorrerMarcadores(func(nodo pdfDict, _ int) { antes = append(antes, nodo) })
	ms := d.IndiceDelDocumento()
	slices.Reverse(ms)
	despues, _ := escritoEn(t, d, ms)
	slices.Reverse(despues)
	if len(despues) != len(antes) {
		t.Fatalf("quedan %d de %d", len(despues), len(antes))
	}
	for i := range antes {
		for _, k := range []pdfName{"Title", "Dest", "A", "C", "F", "SE"} {
			if !reflect.DeepEqual(antes[i][k], despues[i][k]) {
				t.Errorf("%v /%s: %v y era %v", antes[i]["Title"], k, despues[i][k], antes[i][k])
			}
		}
	}
}

func TestCambiarUnMarcador(t *testing.T) {
	d := conMarcadoresDeTodo(t)
	ms := d.IndiceDelDocumento()
	ms[0].Color, ms[0].Negrita, ms[0].Cursiva = "", false, true
	ms[1].Pagina, ms[1].Altura, ms[1].Color = 0, nil, "#0000ff"
	ms[2].Web, ms[2].Pagina = "", 1
	ms[4].Web = "www.example.org"
	ms[5].Pagina = 2
	ms = append(ms, Marcador{Titulo: "Nuevo", Pagina: -1, Web: "ana@example.org", Negrita: true, Era: 40})
	nodos, leidos := escritoEn(t, d, ms)
	son := make([]string, 0, len(leidos))
	for i, m := range leidos {
		son = append(son, fmt.Sprintf("%s p%d %s %t %t %s %s SE:%t", m.Titulo, m.Pagina, m.Color, m.Negrita, m.Cursiva, m.Web, m.Hace, nodos[i]["SE"] != nil))
	}
	quiero := []string{
		"Encaje p1  false true   SE:true", "Zoom p0 #0000ff false true   SE:false", "Web p1  true true   SE:false",
		"Otra p-1  false false  URI SE:false", "Fuera p-1  false false https://www.example.org  SE:false", "Nada p2  false false   SE:false",
		"Mala p-1 #ff0080 false false   SE:false", "Llana p0  false false   SE:false", "Nuevo p-1  true false mailto:ana@example.org  SE:false",
	}
	if !slices.Equal(son, quiero) {
		t.Errorf("queda\n%s", strings.Join(son, "\n"))
	}
	if _, hay := nodos[0]["C"]; hay || nodos[0]["F"] != int64(marcadorEnCursiva) {
		t.Errorf("al quitarle el color queda %v y %v", nodos[0]["C"], nodos[0]["F"])
	}
	if _, hay := nodos[7]["F"]; hay {
		t.Errorf("la letra de siempre se escribe: %v", nodos[7])
	}

	for nombre, m := range map[string]Marcador{
		"un color que no lo es":     {Titulo: "x", Color: "rojo"},
		"una web que no se abre":    {Titulo: "x", Web: "javascript:alert(1)"},
		"a ninguna parte, y nuevo":  {Titulo: "x", Pagina: -1},
		"a la página que no existe": {Titulo: "x", Pagina: 3, Era: 1},
	} {
		if _, err := EscribirIndicePDF(d, []Marcador{m}); err == nil {
			t.Errorf("se guarda %s", nombre)
		}
	}
}

// /Count dice cuántos se ven, contando los de los que están desplegados.
func TestElIndiceDiceCuantosSeVen(t *testing.T) {
	d := docConIndice(t, "", "<< >>")
	nodos, _ := escritoEn(t, d, []Marcador{
		{Titulo: "A", Abierto: true},
		{Titulo: "A1", Nivel: 1, Abierto: true},
		{Titulo: "A11", Nivel: 2},
		{Titulo: "A12", Nivel: 2, Abierto: true},
		{Titulo: "A2", Nivel: 1},
		{Titulo: "A21", Nivel: 2},
		{Titulo: "A3", Nivel: 1},
		{Titulo: "B"},
		{Titulo: "B1", Nivel: 1, Abierto: true},
		{Titulo: "B11", Nivel: 2},
	})
	son := make([]any, 0, len(nodos))
	for _, n := range nodos {
		son = append(son, n["Count"])
	}
	if quiero := []any{int64(5), int64(2), nil, nil, int64(-1), nil, nil, int64(-2), int64(1), nil}; !slices.Equal(son, quiero) {
		t.Errorf("/Count %v", son)
	}
	out, _ := EscribirIndicePDF(d, []Marcador{{Titulo: "A", Abierto: true}, {Titulo: "A1", Nivel: 1}, {Titulo: "B"}})
	d = reabrir(t, out)
	if n := d.resolver(d.catalogo()["Outlines"]).(pdfDict)["Count"]; n != int64(3) {
		t.Errorf("la raíz dice %v", n)
	}
}

// Los códigos legales pasan de dos mil marcadores. De uno que no cabe entero no se guarda la
// parte que se ve.
func TestUnIndiceLargoNoPierdeElFinal(t *testing.T) {
	largo := func(n, hondo int) *PDFDoc {
		objs := make([]string, 0, n+hondo+1)
		objs = append(objs, "<< /First 7 0 R >>")
		for i := range n + hondo {
			hijo := "Next"
			if i >= n-1 {
				hijo = "First"
			}
			if i == n+hondo-1 {
				hijo = "Nada"
			}
			objs = append(objs, fmt.Sprintf("<< /Title (%d) /Dest [3 0 R /Fit] /%s %d 0 R >>", i, hijo, i+8))
		}
		return docConIndice(t, "", objs...)
	}
	d := largo(2500, maxNivelDeMarcador-1)
	ms := d.IndiceDelDocumento()
	if len(ms) != 2500+maxNivelDeMarcador-1 || ms[len(ms)-1].Nivel != maxNivelDeMarcador-1 {
		t.Fatalf("se leen %d, el último en el nivel %d", len(ms), ms[len(ms)-1].Nivel)
	}
	if _, leidos := escritoEn(t, d, ms); len(leidos) != len(ms) || leidos[len(ms)-1].Nivel != maxNivelDeMarcador-1 {
		t.Errorf("se guardan %d", len(leidos))
	}
	for nombre, d := range map[string]*PDFDoc{"largo": largo(maxMarcadores+1, 0), "hondo": largo(1, maxNivelDeMarcador)} {
		ms := d.IndiceDelDocumento()
		if _, err := EscribirIndicePDF(d, ms[:1]); !errors.Is(err, ErrIndiceDemasiadoLargo) {
			t.Errorf("%s: de los que no caben se guardan %d: %v", nombre, len(ms), err)
		}
	}
	if ms := largo(maxMarcadores, 0).IndiceDelDocumento(); len(ms) != maxMarcadores {
		t.Errorf("de %d se leen %d", maxMarcadores, len(ms))
	}
}

// El que venía sin título se queda, con lo que cuelga de él; el que se queda sin él, no.
func TestUnMarcadorQueVeniaSinTituloSeQueda(t *testing.T) {
	d := docConIndice(t, "",
		`<< /First 7 0 R /Last 10 0 R /Count 4 >>`,
		`<< /Title ( ) /Parent 6 0 R /Dest [3 0 R /Fit] /First 8 0 R /Last 8 0 R /Count 1 /Next 9 0 R >>`,
		`<< /Title (Dentro) /Parent 7 0 R /Dest [3 0 R /Fit] >>`,
		`<< /Parent 6 0 R /Dest [3 0 R /Fit] /Next 10 0 R >>`,
		`<< /Title (Otro) /Parent 6 0 R /Dest [3 0 R /Fit] >>`)
	ms := d.IndiceDelDocumento()
	nodos, hay := escritoEn(t, d, ms)
	niveles := make([]int, 0, len(hay))
	for _, m := range hay {
		niveles = append(niveles, m.Nivel)
	}
	if !slices.Equal(niveles, []int{0, 1, 0, 0}) || hay[0].Titulo != " " || nodos[2]["Title"] == nil {
		t.Errorf("queda %+v", hay)
	}
	ms[3].Titulo = " "
	ms = append(ms, Marcador{Titulo: "", Era: 9})
	if _, hay = escritoEn(t, d, ms); len(hay) != 3 {
		t.Errorf("queda %+v", hay)
	}
}
