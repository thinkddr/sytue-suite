// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import "testing"

// Un código fuera de /FirstChar../LastChar avanza lo que diga /MissingWidth,
// que por defecto es 0 (§9.6.2.1, tabla 111): Poppler y PDFium no lo mueven.
// Con 500 de relleno, los \002 de issue7439.pdf separaban «Issue» de «7439»
// el doble de lo que se ve en cualquier otro lector.
func TestCodigoFueraDeWidthsUsaMissingWidth(t *testing.T) {
	t.Parallel()
	ancho := func(descriptor string, codigo uint32) float64 {
		t.Helper()
		d, err := LeerPDF(pdfConContenido(t,
			`BT /F1 20 Tf 10 50 Td (A\002) Tj ET`,
			`/Resources << /Font << /F1 5 0 R >> >>`,
			`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 65 /LastChar 66 /Widths [600 600]`+
				descriptor+` >>`,
			`<< /Type /FontDescriptor /FontName /Helvetica /Flags 32 /MissingWidth 250 >>`))
		if err != nil {
			t.Fatal(err)
		}
		p, _ := d.Pagina(0)
		recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
		l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
		return l.fuente("F1", recursos).glifoDe(codigo, false).ancho
	}
	if w := ancho("", 'A'); w != 600 {
		t.Errorf("A: %v; quiero 600, el de /Widths", w)
	}
	if w := ancho("", 2); w != 0 {
		t.Errorf("sin /MissingWidth: %v; quiero 0", w)
	}
	if w := ancho(" /FontDescriptor 6 0 R", 2); w != 250 {
		t.Errorf("con /MissingWidth 250: %v; quiero 250", w)
	}
}
