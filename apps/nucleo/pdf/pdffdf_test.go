// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"strings"
	"testing"
)

// fdfDePdftk es como escribe un FDF pdftk generate_fdf: sin tabla de referencias,
// con nombres jerárquicos en /Kids y texto en UTF-16 con su BOM.
const fdfDePdftk = "%FDF-1.2\n%\xe2\xe3\xcf\xd3\n1 0 obj \n<<\n/FDF \n<<\n/Fields [\n" +
	"<<\n/T (cliente)\n/Kids [<< /T (nombre) /V (\xfe\xff\x00A\x00n\x00a\x00 \x00N\x00\xfa\x00\xf1\x00e\x00z) >>]\n>>\n" +
	"<<\n/V /Marcado\n/T (acepto)\n>>\n" +
	"<<\n/V [(Portugues) (Castellano)]\n/T (idiomas)\n>>\n" +
	"<<\n/V /Off\n/T (boletin)\n>>]\n>>\n>>\nendobj \ntrailer\n\n<<\n/Root 1 0 R\n>>\n%%EOF\n"

func TestImportarFDFDePdftk(t *testing.T) {
	if !EsFDF([]byte(fdfDePdftk)) || EsFDF([]byte("<?xml version")) {
		t.Fatal("EsFDF no distingue un FDF de un XFDF")
	}
	valores, err := ImportarFDF([]byte(fdfDePdftk))
	if err != nil {
		t.Fatalf("ImportarFDF: %v", err)
	}
	for nombre, quiero := range map[string]string{
		"cliente.nombre": "Ana Núñez", "acepto": "Marcado", "idiomas": "Portugues\nCastellano", "boletin": "Off",
	} {
		if valores[nombre] != quiero {
			t.Errorf("%s = %q, quería %q", nombre, valores[nombre], quiero)
		}
	}
	for _, malo := range []string{"", "%PDF-1.7\n", "%FDF-1.2\nbasura", strings.Repeat("x", maxXFDFBytes+1)} {
		if _, err := ImportarFDF([]byte(malo)); err == nil {
			t.Errorf("%.20q se aceptó como FDF", malo)
		}
	}
}

// Exportar en FDF e importarlo devuelve los mismos datos, y aplicados al impreso
// lo dejan igual: la casilla marcada, el texto con acentos.
func TestFDFVaYVuelve(t *testing.T) {
	d := reabrir(t, pdfConFormulario(t))
	relleno, err := RellenarFormularioPDF(d, map[string]string{"nombre": "Ana Núñez", "acepto": "sí"})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, relleno)
	fdf, err := d2.ExportarFDF("contrato.pdf")
	if err != nil {
		t.Fatalf("ExportarFDF: %v", err)
	}
	if !strings.HasPrefix(string(fdf), "%FDF-1.2") {
		t.Fatalf("no empieza como un FDF: %.40q", fdf)
	}
	valores, err := ImportarFDF(fdf)
	if err != nil {
		t.Fatalf("ImportarFDF de lo exportado: %v", err)
	}
	if valores["nombre"] != "Ana Núñez" || valores["acepto"] != "Marcado" {
		t.Fatalf("ida y vuelta: %v", valores)
	}
	otra, err := RellenarFormularioPDF(reabrir(t, pdfConFormulario(t)), valores)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range reabrir(t, otra).CamposDelFormulario() {
		if c.Nombre == "acepto" && c.Valor != "Marcado" || c.Nombre == "nombre" && c.Valor != "Ana Núñez" {
			t.Errorf("%s = %q tras importar el FDF", c.Nombre, c.Valor)
		}
	}
}

// Los nombres con puntos se exportan como /Kids, que es lo que esperan Acrobat y
// pdftk al importar.
func TestExportarFDFAnidaLosNombres(t *testing.T) {
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [6 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /T (cliente) /Kids [6 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /Parent 5 0 R /V (Ana) /Rect [0 0 10 10] >>`,
	}
	d := reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	fdf, err := d.ExportarFDF("")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(fdf), "/Kids") || strings.Contains(string(fdf), "cliente.nombre") {
		t.Errorf("el nombre compuesto no se partió en /Kids:\n%s", fdf)
	}
	if v, err := ImportarFDF(fdf); err != nil || v["cliente.nombre"] != "Ana" {
		t.Errorf("reimportado: %v, %v", v, err)
	}
}

// Una lista de selección múltiple viaja en XFDF con un <value> por opción, y al
// importarlo vuelve una por línea: una opción con coma dentro no se parte.
func TestXFDFSeleccionMultiple(t *testing.T) {
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [5 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /Type /Annot /Subtype /Widget /FT /Ch /T (sabores) /Ff 2097152 /Rect [0 0 100 60] ` +
			`/Opt [(Fresa) (Chocolate, con leche) (Vainilla)] /V [(Fresa) (Chocolate, con leche)] >>`,
	}
	d := reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	xfdf, err := d.ExportarXFDF("")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(xfdf), "<value>"); n != 2 {
		t.Fatalf("<value> = %d, quería uno por opción:\n%s", n, xfdf)
	}
	v, err := ImportarXFDF(xfdf)
	if err != nil {
		t.Fatal(err)
	}
	if v["sabores"] != "Fresa\nChocolate, con leche" {
		t.Errorf("importado = %q", v["sabores"])
	}
}
