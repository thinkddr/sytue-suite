// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

// renglonDePrueba es un <text> de la capa que se selecciona: lo que se copia y, resumido, dónde
// va cada palabra.
type renglonDePrueba struct {
	texto, transform, letra string
	palabras                []string
}

// seCopia es el texto que se copia de un SVG: un renglón por <text>, como en un navegador.
func seCopia(t *testing.T, svg string) string {
	t.Helper()
	_, rs := leerCapa(t, svg)
	textos := make([]string, len(rs))
	for i, r := range rs {
		textos[i] = r.texto
	}
	return strings.Join(textos, "\n")
}

// leerCapa lee la capa que se selecciona. Un SVG que no sea un XML bien formado no vale.
func leerCapa(t *testing.T, svg string) (transform string, renglones []renglonDePrueba) {
	t.Helper()
	x := xml.NewDecoder(strings.NewReader(svg))
	dentro, palabra := false, ""
	for {
		tok, err := x.Token()
		if errors.Is(err, io.EOF) {
			return transform, renglones
		}
		if err != nil {
			t.Fatalf("el SVG no es un XML bien formado: %v", err)
		}
		switch e := tok.(type) {
		case xml.StartElement:
			a := map[string]string{}
			for _, v := range e.Attr {
				a[v.Name.Local] = v.Value
			}
			switch {
			case e.Name.Local == "g" && strings.HasSuffix(a["class"], "-t"):
				dentro, transform = true, a["transform"]
			case dentro && e.Name.Local == "text":
				renglones = append(renglones, renglonDePrueba{transform: a["transform"], letra: a["font-size"] + a["font-family"]})
			case dentro && e.Name.Local == "tspan":
				palabra = a["x"] + "+" + a["textLength"]
				for _, extra := range []string{"y", "font-size", "font-family"} {
					if v, hay := a[extra]; hay {
						palabra += " " + extra + "=" + v
					}
				}
			}
		case xml.CharData:
			if dentro && palabra != "" {
				r := &renglones[len(renglones)-1]
				r.texto += string(e)
				r.palabras = append(r.palabras, palabra+" «"+string(e)+"»")
				palabra = ""
			}
		case xml.EndElement:
			dentro = dentro && e.Name.Local != "g"
		}
	}
}

func igualCapa(t *testing.T, nombre string, datos []byte, quiero ...string) {
	t.Helper()
	_, rs := leerCapa(t, renderizar(t, datos))
	tengo := make([]string, len(rs))
	for i, r := range rs {
		tengo[i] = r.transform + " " + r.letra + ": " + strings.Join(r.palabras, " ")
	}
	if a, b := strings.Join(tengo, "\n"), strings.Join(quiero, "\n"); a != b {
		t.Errorf("%s:\n%s\nquería\n%s", nombre, a, b)
	}
}

// Un renglón de la página se copia en un renglón y el doble clic coge la palabra entera, la
// parta como la parta el PDF; y cada palabra va donde se ve.
func TestLoQueSeSeleccionaVaPorRenglones(t *testing.T) {
	t.Parallel()
	recursos := `/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> ` +
		`/F2 << /Type /Font /Subtype /Type1 /BaseFont /Times-Roman >> /F3 << /Type /Font /Subtype /Type1 /BaseFont /Courier >> >> >>`
	for _, c := range []struct {
		nombre, contenido string
		quiero            []string
	}{
		{
			"letra a letra", "BT /F1 10 Tf 1 0 0 1 10 50 Tm (o) Tj 1 0 0 1 15.56 50 Tm (o) Tj 1 0 0 1 23.9 50 Tm (o) Tj 1 0 0 1 29.46 50 Tm (o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+13.9 «oo » 13.9+11.12 «oo»"},
		},
		{
			"dos renglones", "BT /F1 10 Tf 12 TL 10 50 Td (oo) Tj T* (o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+11.12 «oo»", "matrix(1 0 0 -1 10 38) 10: 0+5.56 «o»"},
		},
		// Las celdas de una fila van en un renglón, y el espacio que las separa no llega de una a otra.
		{
			"una fila de tabla", "BT /F1 10 Tf 10 50 Td (oo) Tj 60 0 Td (o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+13.62 «oo » 60+5.56 «o»"},
		},
		{
			"en la misma cadena y lejos", "BT /F1 10 Tf 10 50 Td [(oo ) -1500 (o)] TJ ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+16.4 «oo » 28.9+5.56 «o»"},
		},
		{
			"blancos seguidos", "BT /F1 10 Tf 10 50 Td (oo   o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+11.12 «oo» 11.12+8.34 «   » 19.46+5.56 «o»"},
		},
		{
			"un superíndice", "BT /F1 10 Tf 10 50 Td (o) Tj /F1 6 Tf 4 Ts (o) Tj /F1 10 Tf 0 Ts (o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+5.56 «o» 5.56+3.336 y=-4 font-size=6 «o» 8.896+5.56 y=0 «o»"},
		},
		{
			"la misma letra, más arriba", "BT /F1 10 Tf 10 50 Td (o) Tj 4 Ts (o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+5.56 «o» 5.56+5.56 y=-4 «o»"},
		},
		{
			"más pequeña, a la misma altura", "BT /F1 10 Tf 10 50 Td (o) Tj /F1 6 Tf (o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+5.56 «o» 5.56+3.336 font-size=6 «o»"},
		},
		{
			"encima de lo anterior", "BT /F1 10 Tf 10 50 Td (oo) Tj 5 0 Td (o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+11.12 «oo» 5+5.56 «o»"},
		},
		{
			"girado desde el mismo punto", "BT /F1 10 Tf 10 50 Td (oo) Tj 0 1 -1 0 10 50 Tm (o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+11.12 «oo»", "matrix(0 1 1 0 10 50) 10: 0+5.56 «o»"},
		},
		{
			"otra letra", "BT /F2 10 Tf 10 50 Td (o ) Tj /F1 10 Tf (o ) Tj /F3 10 Tf (o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10serif: 0+7.5 «o » 7.5+8.34 font-family=sans-serif «o » 15.84+6 font-family=monospace «o»"},
		},
		{
			"de abajo arriba", "BT /F1 10 Tf 0 1 -1 0 50 10 Tm (oo) Tj ET",
			[]string{"matrix(0 1 1 0 50 10) 10: 0+11.12 «oo»"},
		},
		{
			"boca abajo", "BT /F1 -10 Tf 60 50 Td (oo) Tj ET",
			[]string{"matrix(-1 0 0 1 60 50) 10: 0+11.12 «oo»"},
		},
		{
			"en espejo", "BT /F1 10 Tf 1 0 0 -1 10 50 Tm (oo) Tj ET",
			[]string{"matrix(1 0 0 1 10 50) 10: 0+11.12 «oo»"},
		},
		{
			"letra enorme en una matriz diminuta", "BT /F1 50000 Tf 0.0004 0 0 0.0004 10 50 Tm (oo) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 20: 0+22.24 «oo»"},
		},
		{"solo espacios", "BT /F1 10 Tf 10 50 Td (   ) Tj ET", nil},
		{
			"/ActualText en dos cadenas", "BT /F1 10 Tf 10 50 Td /Span << /ActualText (fi) >> BDC (o) Tj (o) Tj EMC (o) Tj ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+16.68 «fio»"},
		},
		{
			"/ActualText con espacios", "BT /F1 10 Tf 10 50 Td /Span << /ActualText (a b) >> BDC (o o) Tj EMC ET",
			[]string{"matrix(1 0 0 -1 10 50) 10: 0+13.9 «a b»"},
		},
	} {
		igualCapa(t, c.nombre, pdfConContenido(t, c.contenido, recursos), c.quiero...)
	}
}

// La capa gira con la página: lo que cae en la hoja lo dice la del grupo.
func TestLoQueSeSeleccionaGiraConLaPagina(t *testing.T) {
	t.Parallel()
	for giro, quiero := range map[int]string{0: "matrix(1 0 0 -1 0 100)", 90: "matrix(0 1 1 0 0 0)", 180: "matrix(-1 0 0 1 100 0)"} {
		datos := pdfConContenido(t, "BT /F1 10 Tf 10 50 Td (oo) Tj ET", fmt.Sprintf(`/Rotate %d /Resources << %s >>`, giro, helveticaSuelta))
		if tr, rs := leerCapa(t, renderizar(t, datos)); tr != quiero || len(rs) != 1 || rs[0].transform != "matrix(1 0 0 -1 10 50)" {
			t.Errorf("a %d grados: %s %+v", giro, tr, rs)
		}
	}
}

// Los glifos de una tipo 3 son dibujos —así van las letras de los PDF antiguos de LaTeX—, y su
// texto también se selecciona. El que escriba uno por dentro, no: ya lo dice el glifo.
func TestElTextoDeUnaTipo3SeSelecciona(t *testing.T) {
	t.Parallel()
	glifo := "1000 0 d0 BT /F1 500 Tf (interior) Tj ET"
	datos := pdfConContenido(t, "BT /T3 58 Tf 10 50 Td (A A) Tj ET", `/Resources << /Font << /T3 5 0 R >> >>`,
		`<< /Type /Font /Subtype /Type3 /FontBBox [0 0 100 200] /FontMatrix [.0001 0 0 .0001 0 0] /FirstChar 32 /LastChar 65 `+
			`/Widths [500`+strings.Repeat(" 0", 32)+` 1000] /Encoding << /Type /Encoding /Differences [65 /A] >> /CharProcs << /A 6 0 R >> `+
			`/Resources << `+helveticaSuelta+` >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(glifo), glifo))
	// Mide 5,8 puntos y no 58: el tamaño lo dice su avance.
	igualCapa(t, "tipo 3", datos, "matrix(1 0 0 -1 10 50) 12.76: 0+8.7 «A » 8.7+5.8 «A»")
	// Dibujada a escala natural y pedida a 0,24 puntos mide lo que su caja, y sin ella lo
	// que su avance.
	for caja, quiero := range map[string]string{"[0 -10 40 40]": "12", "[0 0 0 0]": "21.12"} {
		glifo := "40 0 d0 0 0 40 40 re f"
		datos := pdfConContenido(t, "BT /T3 .24 Tf 10 50 Td (A) Tj ET", `/Resources << /Font << /T3 5 0 R >> >>`,
			`<< /Type /Font /Subtype /Type3 /FontBBox `+caja+` /FontMatrix [1 0 0 1 0 0] /FirstChar 65 /LastChar 65 `+
				`/Widths [40] /Encoding << /Type /Encoding /Differences [65 /A] >> /CharProcs << /A 6 0 R >> >>`,
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(glifo), glifo))
		igualCapa(t, "a escala natural", datos, "matrix(1 0 0 -1 10 50) "+quiero+": 0+9.6 «A»")
	}
}

// Lo de una anotación se selecciona si se pinta.
func TestLoDeUnaAnotacionSeSeleccionaSiSeVe(t *testing.T) {
	t.Parallel()
	ap := "BT /F1 10 Tf 2 5 Td (nota) Tj ET"
	datos := pdfConContenido(t, "BT /F1 10 Tf 10 50 Td (oo) Tj ET", `/Resources << `+helveticaSuelta+` >> /Annots [5 0 R]`,
		`<< /Type /Annot /Subtype /Stamp /Rect [10 10 60 30] /F 4 /AP << /N 6 0 R >> >>`,
		fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 50 20] /Resources << %s >> /Length %d >>\nstream\n%s\nendstream", helveticaSuelta, len(ap), ap))
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	for sin, quiero := range map[bool]string{false: "oo\nnota", true: "oo"} {
		svg, err := d.RenderizarPaginaSVG(0, OpcionesRender{SinAnotaciones: sin})
		if err != nil {
			t.Fatal(err)
		}
		if tengo := seCopia(t, svg); tengo != quiero {
			t.Errorf("sin anotaciones %v: se copia %q", sin, tengo)
		}
	}
}

// Lo de una capa apagada no se ve ni se selecciona.
func TestLoOcultoNoSeSelecciona(t *testing.T) {
	t.Parallel()
	datos := pdfConCatalogo(t, `/OCProperties << /OCGs [5 0 R] /D << /OFF [5 0 R] >> >>`,
		"BT /F1 10 Tf 10 50 Td /OC /No BDC (oculto) Tj EMC 0 -20 Td (o) Tj ET",
		`/Resources << `+helveticaSuelta+` /Properties << /No 5 0 R >> >>`, `<< /Type /OCG /Name (No) >>`)
	igualCapa(t, "capa apagada", datos, "matrix(1 0 0 -1 10 30) 10: 0+5.56 «o»")
}

// El hebreo se copia en orden de lectura, con cada palabra en su sitio, vaya la cadena en el
// orden en que se ve o avance hacia la izquierda.
func TestLoQueSeSeleccionaEnHebreo(t *testing.T) {
	t.Parallel()
	conLetras := func(contenido string) []byte {
		return pdfMostrandoToUnicode(t, contenido, "05D0", "05D1", "0020", "05D2", "0028")
	}
	// De izquierda a derecha se ve «אב ג(»: se lee «)ג בא», con el paréntesis del otro lado.
	igualCapa(t, "como se ve", conLetras(`BT /F1 20 Tf 10 50 Td (ABCDE) Tj ET`),
		"matrix(1 0 0 -1 10 50) 20: 41.12+27.78 «)ג» 0+41.12 « בא»")
	// Hacia la izquierda ya va como se lee: «אב ג», cada una a la izquierda de la anterior.
	igualCapa(t, "hacia la izquierda", conLetras(`BT /F1 20 Tf -1 0 0 1 90 50 Tm (ABCD) Tj ET`),
		"matrix(1 0 0 -1 90 50) 20: -41.12+41.12 «אב » -55.56+14.44 «ג»")
	// Boca abajo avanza hacia la izquierda de la hoja, pero va en el orden en que se ve.
	igualCapa(t, "boca abajo", conLetras(`BT /F1 20 Tf -1 0 0 -1 90 50 Tm (AB) Tj ET`),
		"matrix(-1 0 0 1 90 50) 20: 0+26.68 «בא»")
	// Las formas de presentación se copian en letras, y la U+FB4F son dos.
	igualCapa(t, "formas de presentación", pdfMostrandoToUnicode(t, `BT /F1 20 Tf 10 50 Td (AB) Tj ET`, "FB4F", "05D1"),
		"matrix(1 0 0 -1 10 50) 20: 0+26.68 «באל»")
}

// En tailandés la vocal de debajo se escribe a veces antes que su letra, y se copia detrás: no
// descoloca las palabras que siguen.
func TestLoQueSeSeleccionaConLaMarcaDelante(t *testing.T) {
	t.Parallel()
	cmap := "/CIDInit /ProcSet findresource begin 1 begincmap\n" +
		"4 beginbfchar <0001> <0E01> <0002> <0E39> <0003> <0E19> <0004> <0020> endbfchar\nendcmap end"
	datos := pdfConContenido(t, "BT /F1 10 Tf 10 50 Td [-200 <0002> 200 <00010003000400010003>] TJ ET",
		`/Resources << /Font << /F1 5 0 R >> >>`,
		`<< /Type /Font /Subtype /Type0 /BaseFont /Sub+Thai /Encoding /Identity-H /DescendantFonts [6 0 R] /ToUnicode 7 0 R >>`,
		`<< /Type /Font /Subtype /CIDFontType2 /BaseFont /Sub+Thai /DW 600 /W [2 [0]] >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(cmap), cmap))
	igualCapa(t, "la vocal delante", datos, "matrix(1 0 0 -1 12 50) 10: -2+18 «กูน » 16+12 «กน»")
}

// Un carácter de control no cabe en un XML, y un salto partiría el renglón al copiarlo.
func TestLoQueSeSeleccionaSinCaracteresDeControl(t *testing.T) {
	t.Parallel()
	igualCapa(t, "control", pdfConToUnicode(t, "0001", "0042", "000A", "0043", "FFFE"),
		"matrix(1 0 0 -1 10 50) 20: 0+68.9 «B C»")
	igualCapa(t, "solo control", pdfConToUnicode(t, "0001", "0002"))
}

// En vertical cada letra lleva su altura, y va derecha.
func TestLoQueSeSeleccionaEnVertical(t *testing.T) {
	t.Parallel()
	datos := pdfConContenido(t, "BT /F1 10 Tf 50 90 Td <65E5672C> Tj ET", `/Resources << /Font << /F1 5 0 R >> >>`,
		`<< /Type /Font /Subtype /Type0 /BaseFont /MSung-Light /Encoding /UniJIS-UCS2-V /DescendantFonts [6 0 R] >>`,
		`<< /Type /Font /Subtype /CIDFontType0 /BaseFont /KozMinPro-Regular /CIDSystemInfo << /Registry (Adobe) /Ordering (Japan1) /Supplement 4 >> /DW 1000 >>`)
	igualCapa(t, "vertical", datos, "matrix(1 0 0 -1 50 90) 10: -5+10 y=8.8 «日» -5+10 y=18.8 «本»")
}
