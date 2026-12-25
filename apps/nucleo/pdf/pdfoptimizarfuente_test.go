// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// conFuentes es una página de 400×100 que escribe `contenido`. Cada fuente son sus objetos, desde
// el 6; la primera es /F1.
func conFuentes(t *testing.T, contenido, catalogo string, objetos ...string) []byte {
	t.Helper()
	return pdfMinimo(t, "<< /Root 1 0 R >>", append([]string{
		"<< /Type /Catalog /Pages 2 0 R " + catalogo + " >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 100] /Contents 4 0 R /Resources << /Font 5 0 R >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
		"<< /F1 6 0 R /F2 9 0 R >>",
	}, objetos...))
}

// simpleConPrograma son los tres objetos, desde el 6, de una fuente simple con ese fichero.
func simpleConPrograma(sub, enc, clave, extra string, bandera int, programa []byte) []string {
	anchos := strings.Repeat(" 600", 224)
	return []string{
		"<< /Type /Font /Subtype /" + sub + " /BaseFont /Entera " + enc + " /FirstChar 32 /LastChar 255 /Widths [" + anchos + "] /FontDescriptor 7 0 R >>",
		fmt.Sprintf("<< /Type /FontDescriptor /FontName /Entera /Flags %d /FontBBox [0 0 1000 1000] /ItalicAngle 0 /Ascent 900 /Descent -200 /CapHeight 700 /StemV 80 /CharSet (/A) /%s 8 0 R >>", bandera, clave),
		fmt.Sprintf("<< %s /Length1 %d /Length %d >>\nstream\n%s\nendstream", extra, len(programa), len(programa), programa),
	}
}

func liberation() []byte { return pdffuente.Pila(false, false)[1].Datos() }

// fuenteDeLaCopia es la /F1 de la primera página, con su fichero en claro.
func fuenteDeLaCopia(t *testing.T, datos []byte, nombre pdfName) (fuenteConPrograma, []byte) {
	t.Helper()
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	fd := comoDict(d, comoDict(d, comoDict(d, d.paginas[0].dict["Resources"])["Font"])[nombre])
	f, ok := d.fuenteConPrograma(fd)
	if !ok {
		return f, nil
	}
	b, err := d.datosDeFlujo(f.st)
	if err != nil {
		t.Fatal(err)
	}
	return f, b
}

// letraTieneTinta dice si un programa dibuja algo con ese carácter.
func letraTieneTinta(t *testing.T, programa []byte, r rune) bool {
	t.Helper()
	f, err := sfnt.Parse(programa)
	if err != nil {
		t.Fatal(err)
	}
	var b sfnt.Buffer
	g, err := f.GlyphIndex(&b, r)
	if err != nil || g == 0 {
		t.Fatalf("la fuente no tiene %q (%v)", r, err)
	}
	caja, _, err := f.GlyphBounds(&b, g, fixed.I(1000), font.HintingNone)
	return err == nil && !caja.Empty()
}

func igualesPintadas(t *testing.T, a, b []byte) {
	t.Helper()
	antes, despues := pintadaRGBA(t, a), pintadaRGBA(t, b)
	if !bytes.Equal(antes.Pix, despues.Pix) {
		t.Error("la página no se ve igual")
	}
	if !slices.ContainsFunc(antes.Pix, func(v uint8) bool { return v < 100 }) {
		t.Error("la página de la prueba no tiene nada escrito")
	}
}

func optimizado(t *testing.T, datos []byte, o OpcionesDeOptimizar) ([]byte, ResultadoCompresion) {
	t.Helper()
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	out, res, err := OptimizarPDF(d, o)
	if err != nil {
		t.Fatal(err)
	}
	return out, res
}

func TestOptimizarDejaSoloLasLetrasUsadas(t *testing.T) {
	// «Niño»: la ñ es una letra compuesta, y sus dos piezas no están escritas.
	const texto = "BT /F1 40 Tf 20 30 Td (Ni\\361o) Tj ET"
	antes := conFuentes(t, texto, "", simpleConPrograma("TrueType", "/Encoding /WinAnsiEncoding", "FontFile2", "", 32, liberation())...)
	despues, res := optimizado(t, antes, OpcionesDeOptimizar{SoloLetrasUsadas: true})
	if len(despues) > len(antes)/4 || res.FuentesAligeradas != 1 {
		t.Errorf("de %d bytes a %d, con %d fuentes aligeradas", len(antes), len(despues), res.FuentesAligeradas)
	}
	igualesPintadas(t, antes, despues)
	f, programa := fuenteDeLaCopia(t, despues, "F1")
	for r, dibuja := range map[rune]bool{'N': true, 'i': true, 'ñ': true, 'n': true, 'o': true, 'Z': false, 'a': false} {
		if letraTieneTinta(t, programa, r) != dibuja {
			t.Errorf("%q dibuja algo: se esperaba %v", r, dibuja)
		}
	}
	for _, n := range []pdfObj{f.fd["BaseFont"], f.desc["FontName"]} {
		if n, _ := n.(pdfName); !esSubconjunto(string(n)) || !strings.HasSuffix(string(n), "+Entera") || n != f.fd["BaseFont"] {
			t.Errorf("la fuente recortada se llama %v", n)
		}
	}
	if f.desc["CharSet"] != nil {
		t.Error("lleva la lista de letras de antes")
	}
	if n, _ := comoEntero(f.st.Dict["Length1"]); int(n) != len(programa) {
		t.Errorf("/Length1 %d, y el fichero son %d", n, len(programa))
	}
	if datosTablaSfnt(programa, "GPOS") != nil {
		t.Error("lleva tablas que no usa quien pinta un PDF")
	}
	// Otra vez: ya va recortada.
	if _, res := optimizado(t, despues, OpcionesDeOptimizar{SoloLetrasUsadas: true}); res.FuentesAligeradas != 0 {
		t.Error("recorta una que ya lo estaba")
	}
	// Sin pedirlo, entera.
	igual, res := optimizado(t, antes, OpcionesDeOptimizar{})
	if _, programa := fuenteDeLaCopia(t, igual, "F1"); res.FuentesAligeradas != 0 || !bytes.Equal(programa, liberation()) {
		t.Error("recorta la fuente sin que se le pida")
	}
}

// Una fuente de símbolos de Word llega a sus letras por otras tablas, y una compuesta, por el
// número del glifo: las dos llevan aquí el mismo fichero.
func TestOptimizarJuntaLasLetrasDeDosFuentesConElMismoFichero(t *testing.T) {
	f := pdffuente.Pila(false, false)[1]
	contenido := fmt.Sprintf("BT /F1 40 Tf 20 30 Td (Q) Tj /F2 40 Tf <%04X> Tj ET", f.Glifo('Ω'))
	objetos := append(simpleConPrograma("TrueType", "", "FontFile2", "", 4, liberation()),
		"<< /Type /Font /Subtype /Type0 /BaseFont /Entera /Encoding /Identity-H /DescendantFonts [10 0 R] >>",
		"<< /Type /Font /Subtype /CIDFontType2 /BaseFont /Entera /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /CIDToGIDMap /Identity /DW 700 /FontDescriptor 11 0 R >>",
		"<< /Type /FontDescriptor /FontName /Entera /Flags 4 /FontBBox [0 0 1000 1000] /ItalicAngle 0 /Ascent 900 /Descent -200 /CapHeight 700 /StemV 80 /CIDSet 4 0 R /FontFile2 8 0 R >>")
	antes := conFuentes(t, contenido, "", objetos...)
	despues, res := optimizado(t, antes, OpcionesDeOptimizar{SoloLetrasUsadas: true})
	if len(despues) > len(antes)/4 || res.FuentesAligeradas != 1 {
		t.Errorf("de %d bytes a %d, con %d fuentes aligeradas", len(antes), len(despues), res.FuentesAligeradas)
	}
	igualesPintadas(t, antes, despues)
	una, programa := fuenteDeLaCopia(t, despues, "F1")
	otra, _ := fuenteDeLaCopia(t, despues, "F2")
	for r, dibuja := range map[rune]bool{'Q': true, 'Ω': true, 'Z': false} {
		if letraTieneTinta(t, programa, r) != dibuja {
			t.Errorf("%q dibuja algo: se esperaba %v", r, dibuja)
		}
	}
	for _, n := range []pdfObj{una.fd["BaseFont"], otra.fd["BaseFont"], otra.suya["BaseFont"], otra.desc["FontName"]} {
		if n, _ := n.(pdfName); !esSubconjunto(string(n)) || n != una.desc["FontName"] {
			t.Errorf("la misma fuente se llama %v y %v", n, una.desc["FontName"])
		}
	}
	if otra.desc["CIDSet"] != nil {
		t.Error("lleva la lista de letras de antes")
	}
}

func TestOptimizarRecortaUnaCFF(t *testing.T) {
	otf, err := os.ReadFile("../pdffuente/datos/texgyreheros-regular.otf")
	if err != nil {
		t.Fatal(err)
	}
	cff := datosTablaSfnt(otf, "CFF ")
	const texto = "BT /F1 40 Tf 20 30 Td (Ni\\361o) Tj ET"
	for nombre, objetos := range map[string][]string{
		"suelta":   simpleConPrograma("Type1", "/Encoding /WinAnsiEncoding", "FontFile3", "/Subtype /Type1C", 32, cff),
		"OpenType": simpleConPrograma("Type1", "/Encoding /WinAnsiEncoding", "FontFile3", "/Subtype /OpenType", 32, otf),
	} {
		antes := conFuentes(t, texto, "", objetos...)
		despues, res := optimizado(t, antes, OpcionesDeOptimizar{SoloLetrasUsadas: true})
		if len(despues) > len(antes)/3 || res.FuentesAligeradas != 1 {
			t.Errorf("%s: de %d bytes a %d, con %d fuentes aligeradas", nombre, len(antes), len(despues), res.FuentesAligeradas)
		}
		igualesPintadas(t, antes, despues)
		_, programa := fuenteDeLaCopia(t, despues, "F1")
		if nombre == "OpenType" {
			if string(programa[:4]) != "OTTO" {
				t.Errorf("ya no dice que es OpenType: %q", programa[:4])
			}
			programa = datosTablaSfnt(programa, "CFF ")
		}
		info, err := leerCFF(programa)
		if err != nil {
			t.Fatal(err)
		}
		prog, err := leerProgramasCFF(programa)
		if err != nil {
			t.Fatal(err)
		}
		vacias, n := 0, 0
		for g, cs := range prog.glifos {
			vacia := bytes.Equal(cs, []byte{14})
			if vacia {
				vacias++
			}
			switch info.nombres[g] {
			case "N", "i", "ntilde", "o":
				n++
				if vacia {
					t.Errorf("%s: falta la letra %q", nombre, info.nombres[g])
				}
			case "Z", "a":
				if !vacia {
					t.Errorf("%s: sobra la letra %q", nombre, info.nombres[g])
				}
			}
		}
		if n != 4 || vacias < len(prog.glifos)-10 {
			t.Errorf("%s: %d letras de las que se usan y %d vacías de %d", nombre, n, vacias, len(prog.glifos))
		}
		if quedan := subrutinasQueQuedan(prog); quedan == 0 || quedan > 60 {
			t.Errorf("%s: quedan %d subrutinas", nombre, quedan)
		}
	}
}

func subrutinasQueQuedan(p *programasCFF) int {
	n := 0
	for _, lista := range [][][]byte{p.globales, p.fds[0].locales} {
		for _, s := range lista {
			if !bytes.Equal(s, []byte{11}) {
				n++
			}
		}
	}
	return n
}

// Con lo que no se sabe qué letras usa, la fuente se queda entera.
func TestOptimizarNoRecortaLoQueNoSabe(t *testing.T) {
	fuente := simpleConPrograma("TrueType", "/Encoding /WinAnsiEncoding", "FontFile2", "", 32, liberation())
	restringida := bytes.Clone(liberation())
	os2 := datosTablaSfnt(restringida, "OS/2")
	os2[8] |= 1 // no se puede repartir recortada
	const texto = "BT /F1 40 Tf 20 30 Td (Ni\\361o) Tj ET"
	forma := "<< /Type /XObject /Subtype /Form /BBox [0 0 400 100] /Resources << >> /Length 14 >>\nstream\nBT (Zas) Tj ET\nendstream"
	for nombre, datos := range map[string][]byte{
		"la del formulario": conFuentes(t, texto, "/AcroForm << /Fields [] /DR << /Font << /X 6 0 R >> >> >>", fuente...),
		"no se deja":        conFuentes(t, texto, "", simpleConPrograma("TrueType", "/Encoding /WinAnsiEncoding", "FontFile2", "", 32, restringida)...),
		"hereda la fuente": bytes.Replace(conFuentes(t, "BT /F1 40 Tf ET /X Do", "", append(fuente, forma)...),
			[]byte("/Resources << /Font 5 0 R >>"), []byte("/Resources << /XObject << /X 9 0 R >> /Font 5 0 R >>"), 1),
		"sin escribir nada": conFuentes(t, "BT /F1 40 Tf ET", "", fuente...),
	} {
		despues, res := optimizado(t, datos, OpcionesDeOptimizar{SoloLetrasUsadas: true})
		if f, _ := fuenteDeLaCopia(t, despues, "F1"); res.FuentesAligeradas != 0 || f.fd["BaseFont"] != pdfName("Entera") {
			t.Errorf("%s: se recorta (%v)", nombre, f.fd["BaseFont"])
		}
	}
}

func TestOptimizarSacaUnaFuente(t *testing.T) {
	const texto = "BT /F1 40 Tf 20 30 Td (Ni\\361o) Tj ET"
	const winAnsi = "/Encoding /WinAnsiEncoding"
	sin := OpcionesDeOptimizar{SinFuente: []string{"Entera"}}
	antes := conFuentes(t, texto, "", simpleConPrograma("TrueType", winAnsi, "FontFile2", "", 32, liberation())...)
	antes = bytes.ReplaceAll(antes, []byte("/BaseFont /Entera"), []byte("/BaseFont /ABCDEF+Entera"))
	antes = bytes.ReplaceAll(antes, []byte("/FontName /Entera"), []byte("/FontName /ABCDEF+Entera"))
	despues, res := optimizado(t, antes, sin)
	f, programa := fuenteDeLaCopia(t, despues, "F1")
	if programa != nil || f.desc == nil || f.desc["FontFile2"] != nil || len(despues) > 8000 || res.FuentesAligeradas != 1 {
		t.Errorf("sigue llevando su fichero: %v, %d bytes", f.desc, len(despues))
	}
	if f.fd["BaseFont"] != pdfName("Entera") || f.desc["FontName"] != pdfName("Entera") {
		t.Errorf("se queda con la etiqueta de recortada: %v y %v", f.fd["BaseFont"], f.desc["FontName"])
	}
	for nombre, datos := range map[string][]byte{
		"no se sabe qué letras son": conFuentes(t, texto, "", simpleConPrograma("TrueType", "", "FontFile2", "", 4, liberation())...),
		"es otra":                   bytes.ReplaceAll(antes, []byte("+Entera"), []byte("+Entero")),
		"la usa el formulario": conFuentes(t, texto, "/AcroForm << /Fields [] /DR << /Font << /X 6 0 R >> >> >>",
			simpleConPrograma("TrueType", winAnsi, "FontFile2", "", 32, liberation())...),
	} {
		despues, res := optimizado(t, datos, sin)
		if _, programa := fuenteDeLaCopia(t, despues, "F1"); programa == nil || res.FuentesAligeradas != 0 {
			t.Errorf("%s: se queda sin fichero", nombre)
		}
	}
}

// Un PDF/A lleva sus fuentes dentro: sin una deja de serlo, y con menos letras lo sigue siendo.
func TestOptimizarUnaFuenteDeUnPDFA(t *testing.T) {
	entera := simpleConPrograma("TrueType", "/Encoding /WinAnsiEncoding", "FontFile2", "", 32, liberation())
	orig := conFuentes(t, "BT /F1 40 Tf 20 30 Td (Nido) Tj ET", "/Metadata 9 0 R", append(entera, metadatosPDFA("2"))...)
	for _, c := range []struct {
		o     OpcionesDeOptimizar
		parte string
	}{
		{OpcionesDeOptimizar{SoloLetrasUsadas: true}, "2"},
		{OpcionesDeOptimizar{SinFuente: []string{"Otra"}}, "2"},
		{OpcionesDeOptimizar{SinFuente: []string{"Entera"}}, ""},
	} {
		doc, out := optimizar(t, orig, c.o)
		if a, _ := doc.declaraPDFA(); a.parte != c.parte || len(out) >= len(orig) {
			t.Errorf("con %+v declara la parte %q, quería %q", c.o, a.parte, c.parte)
		}
	}
}
