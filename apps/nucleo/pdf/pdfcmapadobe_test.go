// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/flate"
	"fmt"
	"strings"
	"testing"
)

// El mismo carácter da el mismo CID por su CMap nacional y por la Unicode de su
// colección, y los valores son los de los ficheros de Adobe. Antes de tener las
// tablas, las nacionales se leían de dos en dos bytes como si el código fuera
// el CID y las Uni* daban de CID el propio carácter.
//
// VISTO EN ROJO (2026-12-14): sin la rama `adobe` de cmapCodigos.cid fallan
// todas menos las de un solo carácter que coincide por casualidad; sin los
// rangos con CID 0 de las diferencias, «UniJIS-UCS2-H tapa la UTF16».
func TestCMapsAdobeDanElCIDDeAdobe(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre, por string
		codigo      string
		cid         uint32
	}{
		{"90ms-RKSJ-H", "paréntesis, de un byte", "\x28", 239},
		{"90ms-RKSJ-H", "cifra, de un byte", "\x35", 252},
		{"90ms-RKSJ-H", "katakana de medio ancho", "\xB1", 343},
		{"90ms-RKSJ-H", "【", "\x81\x79", 690},
		{"90ms-RKSJ-H", "あ", "\x82\xA0", 843},
		{"90ms-RKSJ-H", "、", "\x81\x41", 634},
		{"90ms-RKSJ-V", "、 vertical", "\x81\x41", 7887},
		{"90ms-RKSJ-V", "あ heredada de la -H", "\x82\xA0", 843},
		{"EUC-H", "あ", "\xA4\xA2", 843},
		{"H", "あ", "\x24\x22", 843},
		{"UniJIS-UCS2-H", "あ", "\x30\x42", 843},
		{"UniJIS-UTF16-H", "あ", "\x30\x42", 843},
		{"UniJIS-UTF8-H", "あ, buscada en la UTF16", "あ", 843},
		{"UniJIS-UTF32-H", "𠮷, por la UTF16", "\x00\x02\x0B\xB7", 13706},
		{"UniJIS-UTF16-H", "𠮷", "\xD8\x42\xDF\xB7", 13706},
		{"UniJIS-UCS2-H", "| no es el de la UTF16", "\x00\x7C", 93},
		{"UniJIS-UTF16-H", "|", "\x00\x7C", 99},
		{"UniJIS-UTF16-H", "espacio duro", "\x00\xA0", 1},
		{"UniJIS-UCS2-H", "tapa la UTF16", "\x00\xA0", 0},
		{"GBK-EUC-H", "中", "\xD6\xD0", 4559},
		{"GBK-EUC-H", "A, de un byte", "\x41", 846},
		{"UniGB-UCS2-H", "中", "\x4E\x2D", 4559},
		{"ETen-B5-H", "中", "\xA4\xA4", 661},
		{"UniCNS-UCS2-H", "中", "\x4E\x2D", 661},
		{"KSCms-UHC-H", "가", "\xB0\xA1", 1086},
		{"KSC-EUC-H", "가", "\xB0\xA1", 1086},
		{"UniKS-UCS2-H", "가", "\xAC\x00", 1086},
	} {
		cm := cmapPredefinida(c.nombre)
		if cm == nil {
			t.Fatalf("%s: sin tabla", c.nombre)
		}
		codigo, n := cm.siguiente(pdfString(c.codigo))
		if n != len(c.codigo) {
			t.Errorf("%s, %s: el código mide %d bytes y quería %d", c.nombre, c.por, n, len(c.codigo))
			continue
		}
		if got := cm.cid(codigo, n); got != c.cid {
			t.Errorf("%s, %s: CID %d, quería %d", c.nombre, c.por, got, c.cid)
		}
	}
	for _, nombre := range nombresCMapsAdobe {
		if tablaAdobe(nombre) == nil {
			t.Errorf("%s no está en datos/cmaps-adobe.bin", nombre)
		}
	}
	if cmapPredefinida("Identity-H") != nil || cmapPredefinida("78-EUC-H") != nil {
		t.Error("Identity y las CMaps sin tabla se leen de dos en dos bytes: quería nil")
	}
}

// El texto de un CID sale de la CMap Adobe-*-UCS2 de su colección, sin los
// selectores de variante que algunos llevan detrás.
func TestTextoDeLosCIDsDeAdobe(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		coleccion string
		cid       uint32
		texto     string
	}{
		{"Adobe-Japan1", 843, "あ"},
		{"Adobe-Japan1", 7887, "、"},
		{"Adobe-Japan1", 1, " "},
		{"Adobe-Japan1", 239, "("},
		{"Adobe-Japan1", 1133, "逢"}, // U+9022 con U+E0100 en la tabla
		{"Adobe-GB1", 4559, "中"},
		{"Adobe-CNS1", 661, "中"},
		{"Adobe-Korea1", 1086, "가"},
		{"Adobe-Korea1", 8207, "(("},
		{"Adobe-Japan1", 0, ""},
		{"Adobe-Japan1", 99999, ""},
		{"Adobe-Identity", 843, ""},
		{"", 843, ""},
	} {
		if got := textoDeCIDAdobe(c.coleccion, c.cid); got != c.texto {
			t.Errorf("%s CID %d: %q, quería %q", c.coleccion, c.cid, got, c.texto)
		}
	}
}

// Un fichero que no se entiende no se lee a medias.
func TestCMapsAdobeEstropeadas(t *testing.T) {
	t.Parallel()
	if _, _, err := leerCMapsAdobe(cmapsAdobeComprimidas); err != nil {
		t.Fatalf("el fichero embebido: %v", err)
	}
	crudo := descomprimirFlate(t, cmapsAdobeComprimidas)
	if _, _, err := leerCMapsAdobe(deflateCrudo(t, crudo)); err != nil {
		t.Fatalf("recomprimido: %v", err)
	}
	for nombre, datos := range map[string][]byte{
		"sin la marca":  append([]byte("OTRACOSA"), crudo[len(magiaCMapsAdobe):]...),
		"cortado":       crudo[:len(crudo)/2],
		"solo la marca": []byte(magiaCMapsAdobe),
	} {
		if _, _, err := leerCMapsAdobe(deflateCrudo(t, datos)); err == nil {
			t.Errorf("%s: se leyó sin error", nombre)
		}
	}
	if _, _, err := leerCMapsAdobe([]byte("no es deflate")); err == nil {
		t.Error("basura: se leyó sin error")
	}
}

func descomprimirFlate(t *testing.T, b []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	if _, err := out.ReadFrom(flate.NewReader(bytes.NewReader(b))); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func deflateCrudo(t *testing.T, b []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	w, _ := flate.NewWriter(&out, flate.BestSpeed)
	if _, err := w.Write(b); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// fuenteCJKSinIncrustar es una compuesta que no trae programa ni /ToUnicode,
// como las de un PDF japonés, chino o coreano de hace veinte años.
func fuenteCJKSinIncrustar(base, encoding, ordering, w string) []string {
	return []string{
		fmt.Sprintf(`<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /%s /DescendantFonts [6 0 R] >>`, base, encoding),
		fmt.Sprintf(`<< /Type /Font /Subtype /CIDFontType0 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (%s) /Supplement 2 >> /FontDescriptor 7 0 R /DW 1000 %s >>`, base, ordering, w),
		fmt.Sprintf(`<< /Type /FontDescriptor /FontName /%s /Flags 6 /FontBBox [0 -120 1000 880] /ItalicAngle 0 /Ascent 880 /Descent -120 /CapHeight 700 /StemV 80 >>`, base),
	}
}

func paginaCJK(t *testing.T, contenido string, fuente []string) *PDFDoc {
	t.Helper()
	objs := append([]string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 60] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
	}, fuente...)
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

// El texto de un PDF CJK sin incrustar sale por su CMap y su colección, con la
// anchura de /W de cada CID. issue13343.pdf daba seis U+200B por «(57)【要約】».
//
// VISTO EN ROJO (2026-12-14): sin textoDeCIDAdobe en glifoCompuesto todos los
// casos salen en U+200B; sin la rama `adobe` de cmapCodigos.cid, «90ms» junta
// «(5» en un solo código y las anchuras son todas 1000.
func TestTextoDeCMapsPredefinidas(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre                   string
		base, encoding, ordering string
		cadena                   string
		texto                    string
		anchos                   []float64
	}{
		{
			"90ms-RKSJ", "Ryumin-Light", "90ms-RKSJ-H", "Japan1", "\x28\x35\x37\x29\x81\x79\x97\x76\x96\xF1\x81\x7A", "(57)【要約】",
			[]float64{500, 500, 500, 500, 1000, 1000, 1000, 1000},
		},
		{"GBK", "STSong-Light", "GBK-EUC-H", "GB1", "\xD6\xD0\xCE\xC4", "中文", []float64{1000, 1000}},
		{"Big5", "MSung-Light", "ETen-B5-H", "CNS1", "\xA4\xA4\xA4\xE5", "中文", []float64{1000, 1000}},
		{"UHC", "HYSMyeongJo-Medium", "KSCms-UHC-H", "Korea1", "\xC7\xD1\xB1\xB9", "한국", []float64{1000, 1000}},
		{"Identity con Japan1", "KozMinPro-Regular", "Identity-H", "Japan1", "\x03\x4B", "あ", []float64{1000}},
		{"UniJIS-UCS2", "KozMinPro-Regular", "UniJIS-UCS2-H", "Japan1", "\x00\x28\x30\x42", "(あ", []float64{250, 1000}},
	} {
		w := `/W [231 [500] 239 [500 500] 252 [500 500 500 500 500 500 500 500 500 500] 9 [250]]`
		d := paginaCJK(t, "BT /F1 10 Tf 0 0 Td <"+fmt.Sprintf("%X", c.cadena)+"> Tj ET",
			fuenteCJKSinIncrustar(c.base, c.encoding, c.ordering, w))
		if got, _ := d.TextoPlano(0); strings.TrimSpace(got) != c.texto {
			t.Errorf("%s: texto %q, quería %q", c.nombre, got, c.texto)
		}
		l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}, texto: &recolectorTexto{}}
		fd, _ := d.resolver(pdfRef{Num: 5}).(pdfDict)
		f := l.construir(fd)
		glifos := f.decodificar(pdfString(c.cadena))
		if len(glifos) != len(c.anchos) {
			t.Errorf("%s: %d glifos, quería %d", c.nombre, len(glifos), len(c.anchos))
			continue
		}
		for i, g := range glifos {
			if g.ancho != c.anchos[i] {
				t.Errorf("%s: el glifo %d (%q) mide %v, quería %v", c.nombre, i, g.texto, g.ancho, c.anchos[i])
			}
		}
	}
}
