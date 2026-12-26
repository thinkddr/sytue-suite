// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// imagenConClavesDobles es una imagen en línea de 2×1 (rojo y azul) con cada
// clave dos veces: la abreviada bien y la completa mal, como en la prueba de la
// PDF Association (issue14256 de pdf.js). Con la completa saldría otro tamaño,
// otra profundidad, gris, invertida, con otro filtro y otros parámetros, como
// máscara o difuminada.
const imagenConClavesDobles = "BI /W 2 /Width 1 /H 1 /Height 2 /BPC 8 /BitsPerComponent 4 " +
	"/CS /RGB /ColorSpace /DeviceGray /D [0 1 0 1 0 1] /Decode [1 0 1 0 1 0] " +
	"/F /AHx /Filter /A85 /IM false /ImageMask true /I false /Interpolate true " +
	"/DP << /Columns 2 >> /DecodeParms << /Columns 1 >>\n" +
	"ID ff00000000ff> EI"

// En una imagen en línea manda la clave abreviada, que es como se escribe una:
// PDFium pinta las ocho imágenes de issue14256 iguales, y aquí salían seis mal.
func TestImagenEnLineaMandaLaAbreviatura(t *testing.T) {
	t.Parallel()
	raw := rasterizar(t, pdfConContenido(t, "q 100 0 0 100 0 0 cm "+imagenConClavesDobles+" Q", ""),
		OpcionesRender{Escala: 1})
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		x       int
		r, g, b uint32
	}{{5, 0xff, 0, 0}, {45, 0xff, 0, 0}, {55, 0, 0, 0xff}, {95, 0, 0, 0xff}} {
		r, g, b, _ := img.At(c.x, 50).RGBA()
		if r>>8 != c.r || g>>8 != c.g || b>>8 != c.b {
			t.Errorf("en x=%d sale (%d, %d, %d); quería (%d, %d, %d)", c.x, r>>8, g>>8, b>>8, c.r, c.g, c.b)
		}
	}
}

// La censura lee la imagen igual que el pintado: si no, taparía otra cosa de
// la que se ve.
func TestImagenEnLineaComoFlujoMandaLaAbreviatura(t *testing.T) {
	t.Parallel()
	trozo := imagenConClavesDobles[len("BI"):]
	st, err := imagenEnLineaComoFlujo(&PDFDoc{}, []byte(trozo))
	if err != nil {
		t.Fatal(err)
	}
	for clave, quiero := range map[pdfName]pdfObj{
		"Width": int64(2), "Height": int64(1), "BitsPerComponent": int64(8), "ColorSpace": pdfName("RGB"),
		"Filter": pdfName("AHx"), "ImageMask": false, "Interpolate": false,
	} {
		if st.Dict[clave] != quiero {
			t.Errorf("/%s = %v; quería %v", clave, st.Dict[clave], quiero)
		}
	}
	if dp, ok := st.Dict["DecodeParms"].(pdfDict); !ok || dp["Columns"] != int64(2) {
		t.Errorf("/DecodeParms = %v; quería << /Columns 2 >>", st.Dict["DecodeParms"])
	}
	if d, ok := st.Dict["Decode"].(pdfArray); !ok || len(d) != 6 || comoReal(d[0]) != 0 {
		t.Errorf("/Decode = %v; quería [0 1 0 1 0 1]", st.Dict["Decode"])
	}
}

// jpegEnLinea es una imagen en línea JPEG roja de 8×8 que cubre (0,0)-(50,50),
// con el filtro que se le dé y cerrada con su EI y su Q.
func jpegEnLinea(t *testing.T, filtro string) string {
	t.Helper()
	rojo := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := 0; i < len(rojo.Pix); i += 4 {
		rojo.Pix[i], rojo.Pix[i+3] = 255, 255
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, rojo, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	datos := buf.String()
	if filtro == "[/AHx /DCT]" {
		datos = hex.EncodeToString(buf.Bytes()) + ">"
	}
	return "q 50 0 0 50 0 0 cm\nBI /W 8 /H 8 /BPC 8 /CS /RGB /F " + filtro + "\nID " + datos + "\nEI\nQ\n"
}

// Una imagen en línea solo se pinta si la cierra su EI, y tras una cuyo primer
// filtro es DCT PDFium deja de ver los dos últimos bytes del flujo. Todo medido
// frente a PDFium, que es quien deja sin su tercera imagen a
// damaged-inline-image.pdf de qpdf.
func TestImagenEnLineaComoPDFium(t *testing.T) {
	t.Parallel()
	gris := "q 50 0 0 50 50 50 cm\nBI /W 2 /H 2 /BPC 8 /CS /G\nID \x00\x00\x00\x00"
	azul := "0 0 1 rg 50 50 50 50 re f"
	una := func(contenido string) []byte { return pdfConContenido(t, contenido, "") }
	varias := func(flujos ...string) []byte {
		refs := make([]string, len(flujos))
		objs := make([]string, 3, 3+len(flujos))
		objs[0] = `<< /Type /Catalog /Pages 2 0 R >>`
		objs[1] = `<< /Type /Pages /Kids [3 0 R] /Count 1 >>`
		for i, f := range flujos {
			refs[i] = fmt.Sprintf("%d 0 R", 4+i)
			objs = append(objs, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(f), f))
		}
		objs[2] = `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents [` +
			strings.Join(refs, " ") + `] >>`
		return pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs)
	}
	enFormulario := func(pagina, form string) []byte {
		return pdfConContenido(t, pagina, `/Resources << /XObject << /F0 5 0 R >> >>`,
			fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Length %d >>\nstream\n%s\nendstream",
				len(form), form))
	}
	jpg := jpegEnLinea(t, "/DCT")
	for _, c := range []struct {
		nombre string
		pdf    []byte
		x, y   int // un píxel de lo que se mira, en coordenadas de la imagen
		pinta  bool
	}{
		{"sin EI no se pinta", una(gris + "\nE"), 75, 25, false},
		{"ni aunque sigan operadores", una(gris + "\nQ\n" + azul + "\n"), 75, 25, false},
		{"un EI que acaba el flujo vale", una(gris + "\nEI"), 75, 25, true},
		{"el JPEG se pinta", una(jpg), 25, 75, true},
		{"tras un JPEG, el último operador necesita dos bytes", una(jpg + azul + " "), 75, 25, false},
		{"con dos bytes sí", una(jpg + azul + "  "), 75, 25, true},
		{"se pierden bytes, no operadores", una(jpg + azul + "* "), 75, 25, true},
		{"/DCTDecode y [/DCT] también", una(jpegEnLinea(t, "[/DCTDecode]") + azul + " "), 75, 25, false},
		{"una vez por flujo", una(jpg + jpg + azul + "  "), 75, 25, true},
		{"con /AHx delante no", una(jpegEnLinea(t, "[/AHx /DCT]") + azul), 75, 25, true},
		{"y el EI final del JPEG se pierde", una(strings.TrimSuffix(jpg, "\nQ\n")), 25, 75, false},
		{"lo mismo en un formulario", enFormulario("/F0 Do", jpg+azul), 75, 25, false},
		{"array: separador tras el último flujo", varias(jpg, azul+" "), 75, 25, true},
		{"array: sin un byte propio no llega", varias(jpg, azul), 75, 25, false},
		{"array de uno", varias(jpg + azul + "\n"), 75, 25, true},
		// Sin filtro, PDFium lee W×H×BPC bytes y busca el EI a partir de ahí.
		{"sin filtro, el EI pegado al último byte la cierra", una(gris + "EI Q"), 75, 25, true},
		{"y lo que va detrás se ejecuta", una(gris + "EI Q 0 0 1 rg 0 0 50 50 re f"), 25, 75, true},
		{"EIQ no es EI", una(gris + "EIQ Q 0 0 1 rg 0 0 50 50 re f"), 25, 75, false},
		{"ni xyzEI", una(gris + "xyzEI Q 0 0 1 rg 0 0 50 50 re f"), 25, 75, false},
		{"la basura entre los datos y el EI se salta", una(gris + "xyz\nEI Q 0 0 1 rg 0 0 50 50 re f"), 75, 25, true},
		{
			"si faltan bytes, el EI se lo comen los datos",
			una(strings.TrimSuffix(gris, "\x00\x00") + "\nEI Q 0 0 1 rg 0 0 50 50 re f"), 25, 75, false,
		},
		{"y la imagen no sale", una(strings.TrimSuffix(gris, "\x00\x00") + "\nEI Q"), 75, 25, false},
		{"ni si el flujo acaba antes", una(strings.TrimSuffix(gris, "\x00\x00")), 75, 25, false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d, err := LeerPDF(c.pdf)
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			if blanco := img.RGBAAt(c.x, c.y) == (color.RGBA{255, 255, 255, 255}); blanco == c.pinta {
				t.Errorf("(%d,%d) = %v; pinta=%v", c.x, c.y, img.RGBAAt(c.x, c.y), c.pinta)
			}
		})
	}
}

// Con la longitud de los datos sin filtro, un «EI» que cae entre los píxeles
// no corta la imagen: la fila entera sale, hasta su último píxel blanco.
func TestImagenEnLineaSinFiltroNoSeCortaEnUnEIFalso(t *testing.T) {
	t.Parallel()
	contenido := "0 0 1 rg 0 0 100 100 re f q 100 0 0 100 0 0 cm BI /W 8 /H 1 /BPC 8 /CS /G\n" +
		"ID \xff\xff EI \xff\xff\nEI Q"
	d, err := LeerPDF(pdfConContenido(t, contenido, ""))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	cercaDe(t, img, 95, 50, 255, 255, 255, "el último píxel de la fila")
	cercaDe(t, img, 5, 50, 255, 255, 255, "el primero")
}

// En un documento protegido, la imagen en línea llega ya descifrada con el
// contenido de la página. Descifrarla otra vez la dejaba en unos pocos bytes
// sin sentido: la imagen desaparecía, o rompía el pintado, solo por proteger.
func TestImagenEnLineaDeUnDocumentoProtegido(t *testing.T) {
	t.Parallel()
	contenido := "q 100 0 0 100 0 0 cm BI /W 2 /H 1 /BPC 8 /CS /RGB /F /AHx ID ff00000000ff> EI Q"
	d, err := LeerPDF(pdfConContenido(t, contenido, ""))
	if err != nil {
		t.Fatal(err)
	}
	protegido, err := ProtegerPDF(d, OpcionesProteccion{ContrasenaUsuario: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	abierto, err := LeerPDFConClave(protegido, "x")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := abierto.RenderizarPaginaPNG(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		x       int
		r, g, b uint32
	}{{25, 0xff, 0, 0}, {75, 0, 0, 0xff}} {
		r, g, b, _ := img.At(c.x, 50).RGBA()
		if r>>8 != c.r || g>>8 != c.g || b>>8 != c.b {
			t.Errorf("en x=%d sale (%d, %d, %d); quería (%d, %d, %d)", c.x, r>>8, g>>8, b>>8, c.r, c.g, c.b)
		}
	}
}
