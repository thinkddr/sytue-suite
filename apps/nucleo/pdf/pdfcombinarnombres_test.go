// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"strings"
	"testing"
)

// Al unir, cada documento entra con el marcador que se le ponga, a su primera página y con los
// suyos dentro; sin nombre, los suyos quedan arriba, como sin nombres.
func TestCombinarPoneElMarcadorDeCadaFichero(t *testing.T) {
	t.Parallel()
	libro := func(marca string) *PDFDoc { return libroDePrueba(t, marca, "es-ES") }
	const (
		deA     = "A portada:0 A capitulo:1 >A apartado:2 A anexo:3"
		deB     = "B portada:4 B capitulo:5 >B apartado:6 B anexo:7"
		dentroA = ">A portada:0 >A capitulo:1 >>A apartado:2 >A anexo:3"
		dentroB = ">B portada:4 >B capitulo:5 >>B apartado:6 >B anexo:7"
	)
	for caso, c := range map[string]struct {
		nombres string
		docs    []*PDFDoc
		quiero  string
	}{
		"los dos": {`["Uno","Dos «ñ»"]`, []*PDFDoc{libro("A"), libro("B")}, "Uno:0 " + dentroA + " Dos «ñ»:4 " + dentroB},
		// Un nombre de solo espacios es ninguno, y uno con un salto de línea va en una.
		"solo el segundo": {`["  ","Dos\nfin"]`, []*PDFDoc{libro("A"), libro("B")}, deA + " Dos fin:4 " + dentroB},
		"ninguno":         {`["",""]`, []*PDFDoc{libro("A"), libro("B")}, deA + " " + deB},
		"sin decirlo":     {"", []*PDFDoc{libro("A"), libro("B")}, deA + " " + deB},
		"sin marcadores":  {`["Uno","Dos","Tres"]`, []*PDFDoc{docDePrueba(t, "x", "y"), docDePrueba(t, "z"), libro("A")}, "Uno:0 Dos:2 Tres:3 >A portada:3 >A capitulo:4 >>A apartado:5 >A anexo:6"},
		"uno sin páginas": {`["Uno","Nada","Dos"]`, []*PDFDoc{libro("A"), {}, libro("B")}, "Uno:0 " + dentroA + " Dos:4 " + dentroB},
	} {
		out, err := ApplyPageCombination(c.nombres, c.docs...)
		if err != nil {
			t.Fatalf("%s: %v", caso, err)
		}
		if got := indiceEscrito(reabrir(t, out)); got != c.quiero {
			t.Errorf("%s: %q, quería %q", caso, got, c.quiero)
		}
	}

	// El mismo documento abierto, dos veces: entra una con su marcador, y se puede leer.
	a := libro("A")
	out, err := ApplyPageCombination(`["Uno","Otra vez"]`, a, a)
	if err != nil {
		t.Fatal(err)
	}
	if got := indiceEscrito(reabrir(t, out)); !strings.HasPrefix(got, "Uno:0 >A portada:0") || strings.Contains(got, "Otra vez") {
		t.Errorf("dos veces el mismo: %q", got)
	}

	for _, mal := range []string{`["Uno"]`, `["Uno","Dos","Tres"]`, `Uno`, `[1,2]`} {
		if _, err := ApplyPageCombination(mal, libro("A"), libro("B")); DescribeOperationError(err).Status != 400 {
			t.Errorf("%s: %v", mal, err)
		}
	}
}

// Con nombre, los marcadores de un fichero se abren plegados: el índice empieza siendo la lista de
// ficheros.
func TestElMarcadorDeUnFicheroEmpiezaPlegado(t *testing.T) {
	t.Parallel()
	out, err := CombinarPDFConNombres([]string{"Uno", ""}, libroDePrueba(t, "A", "es-ES"), docDePrueba(t, "x"))
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, out)
	raiz, _ := d.resolver(d.catalogo()["Outlines"]).(pdfDict)
	uno, _ := d.resolver(raiz["First"]).(pdfDict)
	if raiz["Count"] != int64(1) || uno["Count"] == nil || uno["Count"].(int64) >= 0 {
		t.Errorf("raíz %v, el del fichero %v", raiz["Count"], uno["Count"])
	}
}
