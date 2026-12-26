// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"strings"
	"testing"
)

// Lo que hace falta para pasar la misma operación por un fichero tras otro.

func TestLaNumeracionBatesDiceCualLeTocaAlFicheroSiguiente(t *testing.T) {
	doc, err := LeerPDF(bytesDePrueba("uno", "dos", "tres"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		op, desde, paginas, quiere string
	}{
		{"bates", "", "", "4"},
		{"bates", "9", "", "12"},
		{"bates", "9", "1,3", "11"},
		{"bates", "9", "2,2", "10"}, // la hoja se numera una vez
		{"bates", "x", "", ""},
		{"numerar", "9", "", ""},
	} {
		if got := SiguienteBates(c.op, doc, map[string]string{"desde": c.desde, "paginas": c.paginas}); got != c.quiere {
			t.Errorf("%s desde %q en %q: sigue %q; quiero %q", c.op, c.desde, c.paginas, got, c.quiere)
		}
	}
}

func TestQuitarTodasLasCapasSinNombrarlas(t *testing.T) {
	d, err := LeerPDF(bytesDePrueba("uno", "dos"))
	if err != nil {
		t.Fatal(err)
	}
	d = conCapa(t, conCapa(t, d, "marca-agua", map[string]string{"texto": "BORRADOR"}), "pie", map[string]string{"texto": "fin"})
	todas := map[string]string{"capas": "todas"}
	limpio, err := ApplyLayerOperation("quitar-capas", d, todas, nil)
	if err != nil {
		t.Fatal(err)
	}
	if d, err = LeerPDF(limpio); err != nil || len(d.CapasPuestas()) != 0 {
		t.Fatalf("quedan %v (%v)", d.CapasPuestas(), err)
	}
	if _, err := ApplyLayerOperation("quitar-capas", d, todas, nil); DescribeOperationError(err).Code != "pdf_layers_none" {
		t.Fatalf("sin ninguna: %v", err)
	}
}

// Uno firmado sin capas ni contraseña que quitar no cambia: no es que rompa sus firmas.
func TestLoQueNoHayQueQuitarNoPreguntaPorLasFirmas(t *testing.T) {
	d, err := LeerPDF(firmadoConFormulario(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyLayerOperation("quitar-capas", d, map[string]string{"capas": "todas"}, nil); DescribeOperationError(err).Code != "pdf_layers_none" {
		t.Errorf("capas: %v", err)
	}
	if _, err := ApplyProtectionOperation(d, map[string]string{"op": "desproteger"}); DescribeOperationError(err).Code != "pdf_not_protected" {
		t.Errorf("contraseña: %v", err)
	}
	// Con capas y con contraseña sí se le quita algo, y entonces se pregunta.
	d.PermitirInvalidarFirmas()
	marcado := conCapa(t, d, "marca-agua", map[string]string{"texto": "BORRADOR"})
	if _, err := ApplyLayerOperation("quitar-capas", marcado, map[string]string{"capas": "todas"}, nil); DescribeOperationError(err).Code != "pdf_invalidates_signatures" {
		t.Errorf("quitarlas sin preguntar: %v", err)
	}
	con, err := ApplyProtectionOperation(d, map[string]string{"op": "proteger", "usuario": "x"})
	if err != nil {
		t.Fatal(err)
	}
	if d, err = LeerPDFConClave(con.Data, "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyProtectionOperation(d, map[string]string{"op": "desproteger"}); DescribeOperationError(err).Code != "pdf_invalidates_signatures" {
		t.Errorf("quitarla sin preguntar: %v", err)
	}
}

func TestGirarSinDecirPaginasLasGiraTodas(t *testing.T) {
	doc, err := LeerPDF(bytesDePrueba("uno", "dos"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := ApplyPageOperation("rotar", " ", "90", doc)
	if err != nil {
		t.Fatal(err)
	}
	girado, err := LeerPDF(out)
	if err != nil {
		t.Fatal(err)
	}
	for i := range girado.NumPaginas() {
		if p, _ := girado.Pagina(i); p.Rotacion != 90 {
			t.Errorf("la página %d está a %d", i+1, p.Rotacion)
		}
	}
	if _, err := ApplyPageOperation("borrar", "", "", doc); err == nil {
		t.Error("borrar sin decir cuáles las borró todas")
	}
	if f := DescribeOperationError(falloDe(ApplyPageOperation("rotar", "3", "90", doc))); f.Code != "pdf_page_missing" || f.Params["total"] != "2" {
		t.Errorf("una página que no hay: %+v", f)
	}
}

// Las elegidas, al revés entre ellas; las demás, en su sitio. Sin decir cuáles, todas.
func TestInvertirElOrdenDeLasPaginas(t *testing.T) {
	t.Parallel()
	doc, err := LeerPDF(bytesDePrueba("1", "2", "3", "4", "5"))
	if err != nil {
		t.Fatal(err)
	}
	for spec, quiero := range map[string]string{"": "54321", ":pares": "14325", "5,1,2,2": "52341", "3": "12345"} {
		out, err := ApplyPageOperation(PageReversal, spec, "", doc)
		if err != nil {
			t.Fatal(err)
		}
		if hay := strings.Join(textos(t, out), ""); hay != quiero {
			t.Errorf("%q: %s; quería %s", spec, hay, quiero)
		}
	}
	if _, err := ApplyPageOperation(PageReversal, "6", "", doc); DescribeOperationError(err).Code != "pdf_page_missing" {
		t.Errorf("una página que no hay: %v", err)
	}
}

func falloDe(_ []byte, err error) error { return err }

// Todas estas escriben el documento entero: a uno firmado le rompían la firma sin decirlo.
func TestLoQueReescribeUnFirmadoLoPreguntaAntes(t *testing.T) {
	firmado := firmadoConFormulario(t)
	herramienta := func(d *PDFDoc, c map[string]string) ([]byte, error) {
		r, err := ApplyToolOperation(d, c)
		return r.Data, err
	}
	proteccion := func(d *PDFDoc, c map[string]string) ([]byte, error) {
		r, err := ApplyProtectionOperation(d, c)
		return r.Data, err
	}
	anotacion := func(d *PDFDoc, c map[string]string) ([]byte, error) {
		return ApplyAnnotationOperation(d, AnnotationOperationInput{Fields: c})
	}
	for _, c := range []struct {
		aplicar func(*PDFDoc, map[string]string) ([]byte, error)
		campos  map[string]string
	}{
		{herramienta, map[string]string{"op": "comprimir"}},
		{herramienta, map[string]string{"op": "recortar", "margenes": "9,9,9,9"}},
		{herramienta, map[string]string{"op": "archivo"}},
		{proteccion, map[string]string{"op": "proteger", "usuario": "x"}},
		{proteccion, map[string]string{"op": "sanear"}},
		{proteccion, map[string]string{"op": "redactar", "areas": `[{"Pagina":0,"X1":0,"Y1":0,"X2":9,"Y2":9}]`}},
		{anotacion, map[string]string{"op": "aplanar"}},
	} {
		d, err := LeerPDF(firmado)
		if err != nil {
			t.Fatal(err)
		}
		if err := falloDe(c.aplicar(d, c.campos)); DescribeOperationError(err).Code != "pdf_invalidates_signatures" {
			t.Errorf("%s, sin preguntar: %v", c.campos["op"], err)
		}
		d.PermitirInvalidarFirmas()
		if err := falloDe(c.aplicar(d, c.campos)); err != nil {
			t.Errorf("%s, con permiso: %v", c.campos["op"], err)
		}
	}
	// Las propiedades se anexan: no hay nada que preguntar.
	d, _ := LeerPDF(firmado)
	salida, err := proteccion(d, map[string]string{"op": "metadatos", "metadatos": `{"titulo":"Contrato"}`})
	if err != nil {
		t.Fatal(err)
	}
	conservaLaFirma(t, "propiedades", firmado, salida)
}

func TestQuitarLoBlancoDeUnLibroLargoDiceSuTope(t *testing.T) {
	largo, err := LeerPDF(bytesDePrueba(strings.Split(strings.Repeat("x,", MaxPaginasSinMargenes)+"x", ",")...))
	if err != nil {
		t.Fatal(err)
	}
	_, err = ApplyToolOperation(largo, map[string]string{"op": "recortar", "margenes": "auto"})
	if f := DescribeOperationError(err); f.Code != "pdf_margins_too_many" || f.Params["max"] != "100" {
		t.Fatalf("%+v", f)
	}
}
