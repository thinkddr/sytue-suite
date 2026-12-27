// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"strings"
	"testing"
)

// Un comentario /FreeText con varios formatos en /RC (negrita, cursiva, subrayado,
// tachado, colores, tamaños, familias y alineación) dibuja cada tramo con el suyo:
// al pintar sin /AP, al importar desde XFDF y al aplanar.
func TestComentarioConVariosFormatos(t *testing.T) {
	t.Parallel()
	const rc = `<body xmlns="http://www.w3.org/1999/xhtml" style="font-size:12pt;color:#000000">` +
		`<p><span style="color:#E00000;font-weight:bold;font-size:16pt">ROJO</span> ` +
		`<i style="color:#0000E0">azul</i> ` +
		`<u style="color:#008000">verde</u> ` +
		`<s>tachado</s></p>` +
		`<p style="text-align:right;font-family:Courier">derecha</p>` +
		`</body>`

	contarColores := func(img *image.RGBA) (rojos, azules, verdes int) {
		for i := 0; i < len(img.Pix); i += 4 {
			r, g, b := img.Pix[i], img.Pix[i+1], img.Pix[i+2]
			switch {
			case r > 180 && g < 70 && b < 70:
				rojos++
			case b > 180 && r < 70 && g < 70:
				azules++
			case g > 90 && r < 60 && b < 60:
				verdes++
			}
		}
		return rojos, azules, verdes
	}

	t.Run("sin apariencia y aplanado", func(t *testing.T) {
		anot := `<< /Type /Annot /Subtype /FreeText /Rect [10 80 290 190] /DA (0 g /Helv 12 Tf) /BS << /W 0 >> /Contents (ROJO azul verde tachado\nderecha) /RC (` + rc + `) >>`
		d := reabrir(t, pdfConContenido(t, "", "/Annots [5 0 R]", anot))
		d.paginas[0].dict["MediaBox"] = pdfArray{0.0, 0.0, 300.0, 200.0}
		d.paginas[0].Ancho, d.paginas[0].Alto = 300, 200
		d.paginas[0].Caja = [4]float64{0, 0, 300, 200}

		// La apariencia sintetizada lleva varias fuentes, tamaños, colores y rayas.
		ad, _ := d.resolver(arrayResuelto(d, d.paginas[0].dict["Annots"])[0]).(pdfDict)
		ap := (&lienzo{d: d}).aparienciaDeTextoLibre(ad)
		if ap == nil {
			t.Fatal("aparienciaDeTextoLibre = nil")
		}
		flujo := string(ap.Raw)
		for _, espera := range []string{"/SytueAnotF ", "/SytueAnotF1 ", " 16 Tf", " 12 Tf", " l S"} {
			if !strings.Contains(flujo, espera) {
				t.Errorf("falta %q en el flujo:\n%s", espera, flujo)
			}
		}

		// Al renderizar salen los tres colores distintos.
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 2})
		if err != nil {
			t.Fatal(err)
		}
		rojos, azules, verdes := contarColores(img)
		if rojos < 40 || azules < 20 || verdes < 20 {
			t.Errorf("faltan colores distintos al pintar /RC: rojos=%d azules=%d verdes=%d", rojos, azules, verdes)
		}

		// Al extraer el texto, el segundo párrafo («derecha») queda a la derecha del primero.
		frags, err := d.TextoDePagina(0)
		if err != nil {
			t.Fatal(err)
		}
		xIzq, xDer := -1.0, -1.0
		for _, f := range frags {
			if strings.Contains(f.Texto, "ROJO") {
				xIzq = f.X
			}
			if strings.Contains(f.Texto, "derecha") {
				xDer = f.X
			}
		}
		if xIzq < 0 || xDer < 0 || xDer <= xIzq+100 {
			t.Errorf("alineación derecha perdida: xIzq=%v xDer=%v (frags=%+v)", xIzq, xDer, frags)
		}

		// Al aplanar se conservan los colores y desaparecen las anotaciones.
		aplanado, err := AplanarAnotacionesPDF(d)
		if err != nil {
			t.Fatal(err)
		}
		d2 := reabrir(t, aplanado)
		img2, err := d2.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 2})
		if err != nil {
			t.Fatal(err)
		}
		r2, a2, v2 := contarColores(img2)
		if r2 < 40 || a2 < 20 || v2 < 20 {
			t.Errorf("tras aplanar faltan colores: rojos=%d azules=%d verdes=%d", r2, a2, v2)
		}
	})

	t.Run("importado desde XFDF con apariencia guardada", func(t *testing.T) {
		xfdf := `<xfdf xmlns="http://ns.adobe.com/xfdf/"><annots>` +
			`<freetext page="0" width="0" name="rico" rect="10,80,195,190">` +
			`<contents-richtext>` + rc + `</contents-richtext>` +
			`<defaultappearance>0 g /Helv 12 Tf</defaultappearance>` +
			`</freetext></annots></xfdf>`
		d, _ := traer(t, paginasDePrueba(t, 1), []byte(xfdf))
		ad := d.comentariosQueViajan()[0].dict
		ap := (&lienzo{d: d}).aparienciaNormal(ad)
		if ap == nil {
			t.Fatal("no se guardó apariencia al importar /RC")
		}
		datos, err := d.datosDeFlujo(ap)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(datos, []byte("/SytueAnotF1 ")) {
			t.Errorf("apariencia guardada sin segunda fuente:\n%s", string(datos))
		}
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 2})
		if err != nil {
			t.Fatal(err)
		}
		rojos, azules, verdes := contarColores(img)
		if rojos < 40 || azules < 20 || verdes < 20 {
			t.Errorf("en el XFDF importado faltan colores: rojos=%d azules=%d verdes=%d", rojos, azules, verdes)
		}
	})
}
