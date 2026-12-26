// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestFuentesDelDocumento(t *testing.T) {
	t.Parallel()
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R /AcroForm << /DR << /Font << /H << /Type /Font /Subtype /Type1 /BaseFont /Sin#20usar >> >> >> >> >>",
		`<< /Type /Pages /Kids [3 0 R 3 0 R] /Count 2 /MediaBox [0 0 100 100] /Resources << /Font <<
			/A 4 0 R /B 5 0 R /C 6 0 R /D 7 0 R /E 8 0 R /F 9 0 R /G 10 0 R /I 14 0 R >> /XObject << /X 11 0 R >> >> >>`,
		"<< /Type /Page /Parent 2 0 R >>",
		"<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Prueba /FontDescriptor << /FontFile2 12 0 R >> >>",
		"<< /Type /Font /Subtype /TrueType /BaseFont /GHIJKL+Prueba /FontDescriptor << /FontFile2 12 0 R >> >>",
		"<< /Type /Font /Subtype /MMType1 /BaseFont /Prueba /FontDescriptor << /FontFile 12 0 R >> >>",
		"<< /Subtype /Type0 /BaseFont /ABCDEF+Otra#e1 /DescendantFonts [<< /Subtype /CIDFontType2 /FontDescriptor << /FontFile2 12 0 R >> >>] >>",
		"<< /Subtype /Type0 /BaseFont /Otra /DescendantFonts [13 0 R] >>",
		"<< /Subtype /Type3 /CharProcs << /a 12 0 R >> /Resources << /Font << /T << /Subtype /Type1 /BaseFont /Times-Italic >> /H << /Subtype /Type1 /BaseFont /Helv,Bold >> >> >> >>",
		"<< /Subtype /Type3 /FontDescriptor << /FontName /Dibujada >> /CharProcs << >> >>",
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 1 1] /Resources << /Font << /Z << /Subtype /Type1 /BaseFont /ZapfDingbats >> /S << /Subtype /Type1 /BaseFont /Symbol >> /M << /Subtype /Type1 /BaseFont /ABCDEF+Courier >> >> >>", nil),
		flujoPDF("", []byte("nada")),
		"<< /Subtype /CIDFontType0 >>",
		"<< /Subtype /Type0 /BaseFont /Sinhija >>",
	}
	d := reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
	res, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": "fuentes"}})
	if err != nil {
		t.Fatal(err)
	}
	var leido struct{ Fuentes []FuenteDelDocumento }
	if err := json.Unmarshal(res.Data, &leido); err != nil {
		t.Fatal(err)
	}
	hay := make([]string, 0, len(leido.Fuentes))
	for _, f := range leido.Fuentes {
		donde := "fuera, con " + f.Parecida
		if f.Dentro {
			donde = "dentro"
		}
		if f.Parte {
			donde += " en parte"
		}
		hay = append(hay, f.Nombre+" · "+f.Tipo+" · "+donde)
	}
	quiero := []string{
		" · Type 3 · dentro",
		"Courier · Type 1 · fuera, con TeX Gyre Cursor",
		"Dibujada · Type 3 · dentro",
		"Helv,Bold · Type 1 · fuera, con TeX Gyre Heros Bold",
		"Otra · Type 1 (CID) · fuera, con TeX Gyre Heros",
		"Otraá · TrueType (CID) · dentro en parte",
		"Prueba · TrueType · dentro en parte",
		"Prueba · Type 1 · dentro",
		"Sinhija · CID · fuera, con TeX Gyre Heros",
		"Symbol · Type 1 · fuera, con Sytue Symbol",
		"Times-Italic · Type 1 · fuera, con Liberation Serif Italic",
		"ZapfDingbats · Type 1 · fuera, con DejaVu Sans",
	}
	if !slices.Equal(hay, quiero) {
		t.Errorf("da\n%s\ny quería\n%s", strings.Join(hay, "\n"), strings.Join(quiero, "\n"))
	}

	vacio := reabrir(t, pdfMinimo(t, "<< /Size 4 /Root 1 0 R >>", []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R >>"}))
	if res, err := ApplyEditOperation(vacio, EditOperationInput{Fields: map[string]string{"op": "fuentes"}}); err != nil || string(res.Data) != `{"fuentes":[]}` {
		t.Errorf("sin ninguna da %s, %v", res.Data, err)
	}
}

// Ir a una página al abrirse no es ejecutar nada.
func TestHuellaConJavaScript(t *testing.T) {
	t.Parallel()
	for abre, quiero := range map[string]bool{
		"":                         false,
		"/OpenAction [3 0 R /Fit]": false,
		"/OpenAction << /S /GoTo /D [3 0 R /Fit] >>":                                                false,
		"/OpenAction << /S /JavaScript /JS (1) >>":                                                  true,
		"/OpenAction << /S /GoTo /D [3 0 R /Fit] /Next [<< /S /Named >> << /S /JavaScript >>] >>":   true,
		"/Names << /JavaScript << /Names [(a) << /S /JavaScript /JS (1) >>] >> >>":                  true,
		"/OpenAction [3 0 R /Fit] /Names << /JavaScript << /Names [(a) << /S /JavaScript >>] >> >>": true,
		"/OpenAction << /S /GoTo /D [3 0 R /Fit] >> /Names << /EmbeddedFiles << /Names [] >> >>":    false,
	} {
		d := reabrir(t, pdfMinimo(t, "<< /Size 4 /Root 1 0 R >>", []string{"<< /Type /Catalog /Pages 2 0 R " + abre + " >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R >>"}))
		if hay := d.Huella().ConJS; hay != quiero {
			t.Errorf("con %q dice %v", abre, hay)
		}
	}
}
