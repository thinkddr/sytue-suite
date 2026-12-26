// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Censura de lo que antes se negaba: imágenes que no caben como RGBA, máscaras
// por color, imágenes ilegibles (solo con permiso, y enteras), una imagen en
// línea con blancos de más y formularios sin recursos propios o sin /BBox.
//
// Como en el resto de la censura, cada prueba mira el fichero entero —bytes y
// flujos descomprimidos— para afirmar que lo de la zona ya no está, y lo de
// fuera para afirmar que sigue.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"testing"
)

// --- Imágenes por muestras -----------------------------------------------------

func TestRedactarEscaneoDeUnBitQueNoCabeComoRGBA(t *testing.T) {
	// 5200×5200 a un bit son 27 Mpx: como RGBA no caben (tope de 24 Mi) y como
	// lo que son, 3 MiB. Cubre la página: 26 píxeles por punto.
	const lado, porFila = 5200, 650
	datos := bytes.Repeat([]byte{0xFF}, porFila*lado)
	dentro, fuera := []byte("SECRETO-EN-UN-BIT"), []byte("FUERA-DE-LA-ZONA")
	copy(datos[2000*porFila+300:], dentro) // fila 2000, columnas 2400…: en la zona
	copy(datos[100*porFila+10:], fuera)    // fila 100: arriba, fuera de la zona
	orig := pdfDe200(t, "q 200 0 0 200 0 0 cm /Im0 Do Q\n", recursosConImagen, "",
		flujoPDF(fmt.Sprintf(`/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray `+
			`/BitsPerComponent 1 /Filter /FlateDecode`, lado, lado), comprimirFlate(datos)))
	out := redactarOK(t, orig, zonaCentral)

	if bytes.Contains(todoElFichero(t, out), dentro) {
		t.Error("los bits de la zona siguen en el fichero")
	}
	imgs := imagenesDelFichero(t, out)
	if len(imgs) != 1 || len(imgs[0].datos) != porFila*lado {
		t.Fatalf("debería quedar una imagen de %d bytes: %d imágenes (%d bytes)", porFila*lado, len(imgs),
			len(imgs[0].datos))
	}
	got := imgs[0].datos
	if v, _ := comoInt(imgs[0].dict["BitsPerComponent"]); v != 1 {
		t.Errorf("el escaneo debe seguir siendo de un bit: %v", imgs[0].dict["BitsPerComponent"])
	}
	if !bytes.Equal(got[100*porFila+10:100*porFila+10+len(fuera)], fuera) {
		t.Error("lo de fuera de la zona ha cambiado")
	}
	// La zona son las columnas y filas 1300..3899: los bytes enteros de dentro,
	// a negro (0).
	for j := 1301; j < 3899; j += 7 {
		for b := 163; b < 487; b++ {
			if got[j*porFila+b] != 0 {
				t.Fatalf("el byte %d de la fila %d, en la zona, vale %#x", b, j, got[j*porFila+b])
			}
		}
	}
	for b := range porFila {
		if got[b] != 0xFF {
			t.Fatalf("la primera fila, fuera de la zona, cambió en el byte %d", b)
		}
	}
}

func TestRedactarImagenConMascaraPorColor(t *testing.T) {
	// La clave tapa el negro (0 0 0) y el píxel (0,0) del original: la zona no
	// puede quedarse en un valor que la máscara vuelva transparente.
	pix := pixelesRGB8()
	orig := pdfConImagen(t, "/Mask [0 20 0 40 0 255]")
	out := redactarOK(t, orig, zonaDeNueve)

	if bytes.Contains(todoElFichero(t, out), pix[:9]) {
		t.Error("los píxeles de la zona siguen en el fichero")
	}
	imgs := imagenesDelFichero(t, out)
	if len(imgs) != 1 {
		t.Fatalf("imágenes = %d", len(imgs))
	}
	clave, ok := imgs[0].dict["Mask"].(pdfArray)
	if !ok || len(clave) != 6 {
		t.Fatalf("la imagen nueva debe conservar la máscara por color: %v", imgs[0].dict["Mask"])
	}
	got := imgs[0].datos
	for y := range 8 {
		for x := range 8 {
			o := (y*8 + x) * 3
			if x < 3 && y < 3 {
				if got[o] <= 20 && got[o+1] <= 40 {
					t.Errorf("el píxel (%d,%d) de la zona cae en la máscara: se vería transparente", x, y)
				}
				continue
			}
			if !bytes.Equal(got[o:o+3], pix[o:o+3]) {
				t.Errorf("el píxel (%d,%d), fuera de la zona, cambió", x, y)
			}
		}
	}
}

// --- Imágenes que no se pueden censurar píxel a píxel --------------------------

func pdfConImagenIlegible(t *testing.T) ([]byte, []byte) {
	t.Helper()
	roto := []byte("JPX-ROTO-CON-EL-SECRETO-DENTRO")
	return pdfDe200(t, "q 80 0 0 80 20 100 cm /Im0 Do Q\n0 0 1 rg 150 20 20 20 re f\n", recursosConImagen, "",
		flujoPDF(`/Type /XObject /Subtype /Image /Width 8 /Height 8 /ColorSpace /DeviceRGB `+
			`/BitsPerComponent 8 /Filter /JPXDecode`, roto)), roto
}

func TestRedactarImagenIlegibleSeNiegaSinPermiso(t *testing.T) {
	orig, _ := pdfConImagenIlegible(t)
	doc, _ := LeerPDF(orig)
	_, err := RedactarPDF(doc, []AreaRedaccion{zonaDeNueve})
	if !errors.Is(err, ErrRedaccionImagenIlegible) || !errors.Is(err, ErrRedaccionNoGarantizada) {
		t.Fatalf("una imagen ilegible en la zona debe negarse con ErrRedaccionImagenIlegible: %v", err)
	}
	if f := DescribeOperationError(err); f.Status != 409 || f.Code != "pdf_redaction_unreadable_image" {
		t.Errorf("la negativa debe pedir confirmación (409): %+v", f)
	}
}

func TestRedactarImagenIlegibleConPermisoSeQuitaEntera(t *testing.T) {
	orig, roto := pdfConImagenIlegible(t)
	doc, _ := LeerPDF(orig)
	res, err := ApplyProtectionOperation(doc, map[string]string{
		"op": "redactar", "areas": `[{"Pagina":0,"X1":20,"Y1":150,"X2":50,"Y2":180}]`, "imagenes_ilegibles": "quitar",
	})
	if err != nil {
		t.Fatalf("con permiso la censura debe salir: %v", err)
	}
	out := res.Data
	if bytes.Contains(todoElFichero(t, out), roto) {
		t.Error("los datos de la imagen ilegible siguen en el fichero")
	}
	if len(imagenesDelFichero(t, out)) != 0 {
		t.Error("la imagen ilegible no debe viajar")
	}
	q := res.Redaction.ImagenesQuitadas
	if len(q) != 1 || q[0].Nombre != "Im0" || q[0].Pagina != 0 || q[0].Motivo == "" {
		t.Errorf("el informe debe contar la imagen quitada y por qué: %+v", res.Redaction)
	}
	// La imagen entera, no solo la zona, queda en negro; el resto sigue.
	img := renderPagina(t, out)
	for _, p := range [][2]int{{25, 200 - 105}, {95, 200 - 175}, {60, 200 - 140}} {
		if r, g, b, _ := img.At(p[0], p[1]).RGBA(); r>>8 > 10 || g>>8 > 10 || b>>8 > 10 {
			t.Errorf("el píxel %v, donde estaba la imagen, no es negro: %d %d %d", p, r>>8, g>>8, b>>8)
		}
	}
	if r, g, b, _ := img.At(160, 200-30).RGBA(); r != 0 || g != 0 || b>>8 < 200 {
		t.Errorf("el resto de la página cambió: %d %d %d", r>>8, g>>8, b>>8)
	}
}

// --- Imagen en línea -------------------------------------------------------------

func TestRedactarImagenEnLineaJPEGConBlancoDeMas(t *testing.T) {
	// «ID» va seguido de UN blanco; el generador puso «\r\n», así que el JPEG
	// empieza con un salto de línea delante del SOI.
	src := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := range 16 {
			src.SetNRGBA(x, y, color.NRGBA{R: 230, G: byte(100 + x*8), B: byte(60 + y*8), A: 255})
		}
	}
	var jb bytes.Buffer
	if err := jpeg.Encode(&jb, src, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	var c bytes.Buffer
	c.WriteString("q 80 0 0 80 20 100 cm\nBI /W 16 /H 16 /CS /RGB /BPC 8 /F /DCT ID\r\n")
	c.Write(jb.Bytes())
	c.WriteString("\nEI Q\n")
	orig := pdfDe200(t, c.String(), "", "")
	out := redactarOK(t, orig, zonaDeNueve)

	if bytes.Contains(todoElFichero(t, out), jb.Bytes()[len(jb.Bytes())/2:]) {
		t.Error("los bytes del JPEG en línea siguen en el fichero")
	}
	imgs := imagenesDelFichero(t, out)
	if len(imgs) != 1 {
		t.Fatalf("la imagen en línea debe quedar como imagen censurada: %d imágenes", len(imgs))
	}
	dec, err := jpeg.Decode(bytes.NewReader(imgs[0].datos))
	if err != nil {
		t.Fatalf("la imagen nueva no se decodifica: %v", err)
	}
	// Píxel de 5 pt: la zona son las columnas y filas 0..5.
	if r, g, b, _ := dec.At(2, 2).RGBA(); r>>8 > 40 || g>>8 > 40 || b>>8 > 40 {
		t.Errorf("el píxel (2,2), de la zona, no es negro: %d %d %d", r>>8, g>>8, b>>8)
	}
	if r, _, _, _ := dec.At(12, 12).RGBA(); r>>8 < 200 {
		t.Errorf("el píxel (12,12), fuera de la zona, cambió: R=%d", r>>8)
	}
}

// --- Formularios -------------------------------------------------------------------

const fuenteDePrueba = `/Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >>`

func TestRedactarFormularioSinRecursosCensuraConLosDeLaPagina(t *testing.T) {
	// Fm0 no trae /Resources: pinta con los de la página (§7.8.3), y ahí está Im1.
	pix := pixelesRGB8()
	form := flujoPDF(`/Type /XObject /Subtype /Form /BBox [0 0 100 100]`, []byte("q 80 0 0 80 10 10 cm /Im1 Do Q\n"))
	img := flujoPDF(`/Type /XObject /Subtype /Image /Width 8 /Height 8 /ColorSpace /DeviceRGB /BitsPerComponent 8`, pix)
	orig := pdfDe200(t, "q 1 0 0 1 50 50 cm /Fm0 Do Q\n", `/XObject << /Fm0 5 0 R /Im1 6 0 R >>`, "", form, img)
	// La imagen va de (60,60) a (140,140), 10 pt por píxel: columnas 0..2, filas 0..1.
	out := redactarOK(t, orig, AreaRedaccion{Pagina: 0, X1: 60, Y1: 120, X2: 90, Y2: 140})

	if bytes.Contains(todoElFichero(t, out), pix[:9]) {
		t.Error("los píxeles de la zona siguen en el fichero")
	}
	imgs := imagenesDelFichero(t, out)
	if len(imgs) != 1 {
		t.Fatalf("debería quedar solo la imagen censurada: %d", len(imgs))
	}
	for y := range 8 {
		for x := range 8 {
			o := (y*8 + x) * 3
			want := pix[o : o+3]
			if x < 3 && y < 2 {
				want = []byte{0, 0, 0}
			}
			if !bytes.Equal(imgs[0].datos[o:o+3], want) {
				t.Errorf("píxel (%d,%d) = %v, quería %v", x, y, imgs[0].datos[o:o+3], want)
			}
		}
	}
	// La copia lleva sus recursos explícitos: no depende de dónde los busque cada lector.
	d, _ := LeerPDF(out)
	for n := range d.xref {
		o, _ := d.objeto(n)
		if st, ok := o.(*pdfStream); ok && st.Dict["Subtype"] == pdfName("Form") {
			r, _ := d.resolver(st.Dict["Resources"]).(pdfDict)
			if xo, _ := d.resolver(r["XObject"]).(pdfDict); len(xo) != 1 {
				t.Errorf("la copia del formulario debe llevar solo la imagen censurada: %v", st.Dict["Resources"])
			}
		}
	}
}

func TestRedactarFormularioSinRecursosQueViajaConservaLoQueDibuja(t *testing.T) {
	// La página dibuja Im1 en la zona y, lejos, Fm0 (sin recursos), que también
	// dibuja Im1: la de la página se censura, y la original se queda para Fm0.
	form := flujoPDF(`/Type /XObject /Subtype /Form /BBox [0 0 100 100]`, []byte("q 80 0 0 80 0 0 cm /Im1 Do Q\n"))
	img := flujoPDF(`/Type /XObject /Subtype /Image /Width 8 /Height 8 /ColorSpace /DeviceRGB /BitsPerComponent 8`,
		pixelesRGB8())
	orig := pdfDe200(t, "q 80 0 0 80 20 100 cm /Im1 Do Q q 1 0 0 1 110 0 cm /Fm0 Do Q\n",
		`/XObject << /Fm0 5 0 R /Im1 6 0 R >>`, "", form, img)
	out := redactarOK(t, orig, zonaDeNueve)

	antes, despues := renderPagina(t, orig), renderPagina(t, out)
	for _, p := range [][2]int{{115, 200 - 5}, {185, 200 - 75}, {150, 200 - 40}} {
		if antes.At(p[0], p[1]) != despues.At(p[0], p[1]) {
			t.Errorf("la imagen que dibuja el formulario, fuera de la zona, cambió en %v", p)
		}
	}
	if len(imagenesDelFichero(t, out)) != 2 {
		t.Error("deberían viajar la imagen censurada y la original, que el formulario sigue dibujando")
	}
}

func TestRedactarCopiaSinRecursosNoArrastraLoQueQuitaLaPagina(t *testing.T) {
	// La página censura Im0 y también Fm0, que no trae recursos y escribe en la
	// zona: la copia de Fm0 lleva los de la página, pero sin la Im0 original.
	form := flujoPDF(`/Type /XObject /Subtype /Form /BBox [0 0 200 200]`,
		[]byte("BT /F1 12 Tf 30 160 Td (SECRETO) Tj ET\n"))
	img := flujoPDF(`/Type /XObject /Subtype /Image /Width 8 /Height 8 /ColorSpace /DeviceRGB /BitsPerComponent 8`,
		pixelesRGB8())
	orig := pdfDe200(t, "q 80 0 0 80 20 100 cm /Im0 Do Q /Fm0 Do\n",
		`/XObject << /Fm0 5 0 R /Im0 6 0 R >> `+fuenteDePrueba, "", form, img)
	out := redactarOK(t, orig, zonaDeNueve)

	todo := todoElFichero(t, out)
	if bytes.Contains(todo, pixelesRGB8()) {
		t.Error("la imagen original sigue en el fichero, colgada de la copia del formulario")
	}
	if bytes.Contains(todo, []byte("SECRETO")) {
		t.Error("el texto del formulario sigue en el fichero")
	}
}

func TestRedactarFormularioSinBBoxSeMiraPorDentro(t *testing.T) {
	// Sin /BBox no se sabe hasta dónde dibuja: no se puede dar por fuera de la zona.
	form := flujoPDF(`/Type /XObject /Subtype /Form /Resources << `+fuenteDePrueba+` >>`,
		[]byte("BT /F1 12 Tf 30 160 Td (SECRETO) Tj ET\n"))
	orig := pdfDe200(t, "/Fm0 Do\n", `/XObject << /Fm0 5 0 R >>`, "", form)
	out := redactarOK(t, orig, zonaDeNueve)
	if bytes.Contains(todoElFichero(t, out), []byte("SECRETO")) {
		t.Error("el texto de un formulario sin /BBox sigue en el fichero")
	}
}

func TestRedactarDoSinResolverEnLaZonaSeQuita(t *testing.T) {
	// /Fm9 no existe en los recursos: un lector que lo buscara en otros (pdfium
	// mira en los de la página) dibujaría en la zona algo que no se ha censurado.
	orig := pdfDe200(t, "q 30 0 0 30 20 150 cm /Fm9 Do Q q 30 0 0 30 150 10 cm /Fm8 Do Q\n",
		`/XObject << >>`, "")
	out := redactarOK(t, orig, zonaDeNueve)
	c := string(contenidoDePagina0(t, out))
	if strings.Contains(c, "/Fm9 Do") {
		t.Error("un `Do` sin resolver en la zona debe quitarse")
	}
	if !strings.Contains(c, "/Fm8 Do") {
		t.Error("un `Do` sin resolver fuera de la zona no cambia nada y se queda")
	}
}

// Un fax con paleta se censura en SU espacio. Por el camino de siempre (a RGBA)
// la paleta dice de qué color es cada bit; por el de las muestras —aquí lo fuerza
// la máscara por color— la imagen nueva lleva la paleta y la zona va a la entrada
// más oscura, que es el 1. Leído como gris, el 0 habría sido el negro y lo de
// fuera de la zona habría salido en negativo.
func TestRedactarFaxConPaletaNoLaInvierte(t *testing.T) {
	fax := bitsAByte(t, "001"+"1011"+"011") // 11110000
	conFax := func(extra string) []byte {
		return pdfDe200(t, "q 200 0 0 200 0 0 cm /Im0 Do Q\n", recursosConImagen, "",
			flujoPDF(`/Type /XObject /Subtype /Image /Width 8 /Height 1 /BitsPerComponent 1 `+
				`/ColorSpace [/Indexed /DeviceRGB 1 <ffffff000000>] /Filter /CCITTFaxDecode `+
				`/DecodeParms << /K -1 /Columns 8 /Rows 1 >>`+extra, fax))
	}

	t.Run("a RGBA", func(t *testing.T) {
		d, err := LeerPDF(redactarOK(t, conFax(""), zonaCentral))
		if err != nil {
			t.Fatal(err)
		}
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		// Cada píxel de la imagen son 25 puntos. Los 1 son negros; la zona
		// (píxeles 2-5), negra; los dos últimos, que son 0, blancos.
		for _, c := range []struct {
			x     int
			negro bool
		}{{12, true}, {37, true}, {87, true}, {137, true}, {162, false}, {187, false}} {
			if p := img.RGBAAt(c.x, 20); (p.R < 128) != c.negro {
				t.Errorf("x=%d: %v, quería negro=%v", c.x, p, c.negro)
			}
		}
	})

	t.Run("por muestras", func(t *testing.T) {
		imgs := imagenesDelFichero(t, redactarOK(t, conFax(" /Mask [0 0]"), zonaCentral))
		if len(imgs) != 1 {
			t.Fatalf("imágenes = %d", len(imgs))
		}
		if cs, _ := imgs[0].dict["ColorSpace"].(pdfArray); len(cs) != 4 || cs[0] != pdfName("Indexed") {
			t.Errorf("la imagen nueva debe llevar la paleta: %v", imgs[0].dict["ColorSpace"])
		}
		// Píxeles 2-5 en la zona (de x=50 a 150), a la entrada negra (1); 0-1
		// siguen en 1 y 6-7 en 0.
		if len(imgs[0].datos) != 1 || imgs[0].datos[0] != 0b11111100 {
			t.Errorf("muestras %08b, quería 11111100", imgs[0].datos)
		}
	})
}
