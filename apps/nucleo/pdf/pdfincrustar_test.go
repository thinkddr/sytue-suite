// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

// conLetras arma una página que escribe con estas fuentes, una debajo de otra. Cada una es
// «diccionario|texto»; el texto, como operando de Tj.
func conLetras(t *testing.T, raiz string, fuentes ...string) *PDFDoc {
	t.Helper()
	var contenido, cat strings.Builder
	for i, f := range fuentes {
		dict, texto, _ := strings.Cut(f, "|")
		fmt.Fprintf(&cat, "/F%d << /Type /Font %s >> ", i, dict)
		fmt.Fprintf(&contenido, "BT /F%d 24 Tf 10 %d Td %s Tj ET\n", i, 30*(len(fuentes)-i)-20, texto)
	}
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R " + raiz + " >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 %d] /Contents 4 0 R /Resources << /Font << %s >> >> >>", 30*len(fuentes)+10, cat.String()),
		flujoPDF("", []byte(contenido.String())),
	}
	return reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", objs))
}

// fuentesDe son las de la primera página, por su clave.
func fuentesDe(d *PDFDoc) map[pdfName]pdfDict {
	recursos, _ := d.resolver(d.paginas[0].dict["Resources"]).(pdfDict)
	cat, _ := d.resolver(recursos["Font"]).(pdfDict)
	out := map[pdfName]pdfDict{}
	for k, v := range cat {
		out[k], _ = d.resolver(v).(pdfDict)
	}
	return out
}

// archivada da la copia PDF/A, que se tiene que ver y leer igual.
func archivada(t *testing.T, d *PDFDoc) *PDFDoc {
	t.Helper()
	datos, err := PrepararArchivoPDF(d, OpcionesArchivo{})
	if err != nil {
		t.Fatal(err)
	}
	out := reabrir(t, datos)
	antes, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 2})
	if err != nil {
		t.Fatal(err)
	}
	luego, err := out.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 2})
	if err != nil {
		t.Fatal(err)
	}
	var suma, peor float64
	for i, v := range antes.Pix {
		dif := math.Abs(float64(v) - float64(luego.Pix[i]))
		suma, peor = suma+dif, max(peor, dif)
	}
	// Los contornos van en milésimas enteras: los bordes cambian de tono, y poco.
	if media := suma / float64(len(antes.Pix)); media > 0.03 || peor > 24 {
		t.Errorf("no se ve igual: %.3f de media, %v en el peor punto", media, peor)
	}
	uno, _ := d.TextoPlano(0)
	if otro, _ := out.TextoPlano(0); uno != otro || strings.TrimSpace(uno) == "" {
		t.Errorf("se lee %q y era %q", otro, uno)
	}
	return out
}

func TestCompletarLasFuentesQueFaltan(t *testing.T) {
	conDirectoriosFuentes(t)
	d := conLetras(
		t, "",
		"/Subtype /Type1 /BaseFont /Helvetica|(Hola, mundo)",
		"/Subtype /Type1 /BaseFont /Times-BoldItalic /Encoding /WinAnsiEncoding|(A\\361o \\200)",
		// Estrecha, con su descriptor y su prefijo de subconjunto.
		"/Subtype /TrueType /BaseFont /ABCDEF+Futura /Encoding /WinAnsiEncoding /FirstChar 65 /LastChar 67 /Widths [400 410 420] /FontDescriptor << /Type /FontDescriptor /FontName /ABCDEF+Futura /Flags 32 /Ascent 777 /CharSet (/A) /MissingWidth 9 >>|(ABC)",
		"/Subtype /Type1 /BaseFont /Courier-Bold /Encoding << /Differences [65 /eacute /B /B /g12] >>|(ABCD)",
		"/Subtype /Type1 /BaseFont /ZapfDingbats|(4a)",
		"/Subtype /Type1 /BaseFont /Symbol|(abc)",
		// La misma dos veces, y una que dice qué texto es.
		"/Subtype /Type1 /BaseFont /Helvetica|(otra)",
	)
	out := archivada(t, d)
	fuentes := fuentesDe(out)
	programas := map[int]bool{}
	for k, f := range fuentes {
		desc, _ := out.resolver(f["FontDescriptor"]).(pdfDict)
		st, _ := out.resolver(desc["FontFile3"]).(*pdfStream)
		if st == nil || st.Dict["Subtype"] != pdfName("Type1C") || f["Subtype"] != pdfName("Type1") || f["BaseFont"] != desc["FontName"] {
			t.Fatalf("%s: %v %v", k, f, desc)
		}
		programas[numDeRef(desc["FontFile3"])] = true
		if caja, _ := out.resolver(desc["FontBBox"]).(pdfArray); len(caja) != 4 || comoReal(caja[3]) < 500 || comoReal(caja[1]) > 0 || comoReal(caja[2]) < 400 {
			t.Errorf("%s: caja %v", k, caja)
		}
	}
	if len(programas) != len(fuentes)-1 {
		t.Errorf("%d programas para %d fuentes, dos iguales", len(programas), len(fuentes))
	}
	for k, quiere := range map[pdfName]string{
		"F0": "SYTUEL+Helvetica 32 0 80", "F1": "SYTUEL+Times-BoldItalic 98 -12 140", "F2": "SYTUEL+Futura 32 0 80",
		"F3": "SYTUEL+Courier-Bold 33 0 140", "F4": "SYTUEL+ZapfDingbats 4 0 80", "F5": "SYTUEL+Symbol 4 0 80",
	} {
		desc, _ := out.resolver(fuentes[k]["FontDescriptor"]).(pdfDict)
		if dice := fmt.Sprint(desc["FontName"], " ", desc["Flags"], " ", desc["ItalicAngle"], " ", desc["StemV"]); dice != quiere {
			t.Errorf("%s: %s, y era %s", k, dice, quiere)
		}
	}
	// Las anchuras siguen siendo las del documento, y lo que ya decía el descriptor.
	futura := fuentes["F2"]
	anchos, _ := out.resolver(futura["Widths"]).(pdfArray)
	if len(anchos) != 256 || comoReal(anchos[65]) != 400 || comoReal(anchos[67]) != 420 {
		t.Errorf("anchuras %v", anchos)
	}
	desc, _ := out.resolver(futura["FontDescriptor"]).(pdfDict)
	if desc["Ascent"] != int64(777) || desc["CharSet"] != nil || desc["MissingWidth"] != nil {
		t.Errorf("descriptor %v", desc)
	}
	// Un nombre de letra que no dice nada se queda como venía.
	enc, _ := out.resolver(fuentes["F3"]["Encoding"]).(pdfDict)
	difs, _ := out.resolver(enc["Differences"]).(pdfArray)
	if len(difs) != 257 || !slices.Equal(difs[66:70], pdfArray{pdfName("eacute"), pdfName("B"), pdfName("B"), pdfName("g12")}) {
		t.Errorf("nombres %v", difs)
	}
	if inf := out.ComprobarArchivo(); !inf.CumplePDFA || !inf.SePuede {
		t.Errorf("la copia no cumple: %+v", inf)
	}
}

// Una letra repetida con otra anchura es otra letra del programa, con otro nombre.
func TestCompletarUnaLetraConDosAnchuras(t *testing.T) {
	conDirectoriosFuentes(t)
	out := archivada(t, conLetras(t, "", "/Subtype /Type1 /BaseFont /Futura /Encoding << /Differences [65 /H /H /H] >> /FirstChar 65 /LastChar 67 /Widths [722 400 722]|(ABC)"))
	f := fuentesDe(out)["F0"]
	enc, _ := out.resolver(f["Encoding"]).(pdfDict)
	difs, _ := out.resolver(enc["Differences"]).(pdfArray)
	if !slices.Equal(difs[66:69], pdfArray{pdfName("H"), pdfName("H.66"), pdfName("H")}) {
		t.Errorf("nombres %v", difs[60:75])
	}
}

// Lo que no se sabe dibujar no se inventa, y la letra de este equipo no se reparte.
func TestNoSeCompletanTodas(t *testing.T) {
	conDirectoriosFuentes(t, carpetaConFuentes(t, map[string][]byte{"futura.ttf": conTablaName(t, goregular.TTF, "Futura", "Regular")}))
	const (
		wingdings = "/Subtype /TrueType /BaseFont /Wingdings-Regular /Encoding /WinAnsiEncoding|(a)"
		compuesta = "/Subtype /Type0 /BaseFont /MiFuente /Encoding /Identity-H /DescendantFonts [<< /Type /Font /Subtype /CIDFontType2 /BaseFont /MiFuente /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> >>]|<0041>"
		signos    = "/Subtype /TrueType /BaseFont /MisSignos /FontDescriptor << /Type /FontDescriptor /FontName /MisSignos /Flags 4 >>|(a)"
		helvetica = "/Subtype /Type1 /BaseFont /Helvetica|(a)"
		futura    = "/Subtype /Type1 /BaseFont /Futura /Encoding /WinAnsiEncoding|(a)"
		arabe     = "/Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding << /Differences [97 /uni4E2D] >> /FirstChar 97 /LastChar 97 /Widths [1000]|(a)"
		dibujada  = "/Subtype /Type3 /FontBBox [0 0 1 1] /FontMatrix [1 0 0 1 0 0] /FirstChar 0 /LastChar 0 /Widths [1] /Encoding << >> /CharProcs << >>|(a)"
	)
	for _, caso := range []struct {
		nombre, faltan, sinRemedio string
		fuentes                    []string
	}{
		{"de símbolos", "Wingdings-Regular", "Wingdings-Regular", []string{wingdings}},
		{"compuesta", "Helvetica, MiFuente", "MiFuente", []string{helvetica, compuesta}},
		{"símbolos que no se conocen", "MisSignos", "MisSignos", []string{signos}},
		{"una letra que no se tiene", "Helvetica-Bold", "Helvetica-Bold", []string{arabe}},
		{"la del equipo", "Futura", "", []string{futura}},
		{"la de dibujos no lleva fichero", "", "", []string{dibujada}},
	} {
		d := conLetras(t, "", caso.fuentes...)
		faltan, sinRemedio := d.fuentesSinIncrustar()
		if strings.Join(faltan, ", ") != caso.faltan || strings.Join(sinRemedio, ", ") != caso.sinRemedio {
			t.Errorf("%s: faltan %v, sin remedio %v", caso.nombre, faltan, sinRemedio)
		}
		informe, dice := d.ComprobarArchivo(), ""
		for _, p := range informe.Problemas {
			if p.Codigo == "fuenteSinIncrustar" {
				dice = fmt.Sprint(p.Detalle, " ", p.Arreglable)
			}
		}
		quiere := ""
		if caso.faltan != "" {
			quiere = caso.faltan + " true"
			if caso.sinRemedio != "" {
				quiere = caso.sinRemedio + " false"
			}
		}
		if dice != quiere || informe.SePuede != (caso.sinRemedio == "") || informe.CumplePDFA {
			t.Errorf("%s: dice %q, se puede %v, cumple %v", caso.nombre, dice, informe.SePuede, informe.CumplePDFA)
		}
		out, err := PrepararArchivoPDF(d, OpcionesArchivo{})
		if caso.sinRemedio != "" {
			if hay := fuentesQueLoImpiden(err); hay != caso.sinRemedio {
				t.Errorf("%s: la impiden %q, %v", caso.nombre, hay, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", caso.nombre, err)
			continue
		}
		if nueva := reabrir(t, out); caso.nombre == "la del equipo" {
			// La nuestra (Heros, 556 la «a») y no la del equipo.
			if g := fuentesDe(nueva)["F0"]; comoReal(g["Widths"].(pdfArray)[97]) != 556 {
				t.Errorf("anchura %v", g["Widths"])
			}
		}
	}
}

// fuentesQueLoImpiden son las que dice el error de una copia PDF/A.
func fuentesQueLoImpiden(err error) string {
	if f, ok := errors.AsType[*OperationFailure](err); ok && f.Code == "pdf_archive_fonts" && f.Status == 422 {
		return f.Params["fuentes"]
	}
	return ""
}

// La que va dentro y no tiene las letras que se usan también se nombra; lo demás que impide la
// copia lleva su propio código.
func TestPorQueNoSePuedeArchivar(t *testing.T) {
	conDirectoriosFuentes(t)
	con := func(contenido string) *PDFDoc {
		return reabrir(t, pdfMinimo(t, "<< /Size 6 /Root 1 0 R >>", []string{
			"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R /Resources << /Font << /F << /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Wingdings /FirstChar 65 /LastChar 65 /Widths [500] /FontDescriptor << /Type /FontDescriptor /FontName /ABCDEF+Wingdings /Flags 4 /FontFile2 5 0 R >> >> >> >> >>",
			flujoPDF("", []byte(contenido)), flujoPDF("/Length1 4", []byte("nada")),
		}))
	}
	archivo := map[string]string{"op": "archivo"}
	if _, err := ApplyToolOperation(con("BT /F 10 Tf 5 5 Td (A) Tj ET"), archivo); fuentesQueLoImpiden(err) != "ABCDEF+Wingdings" {
		t.Errorf("sin sus letras: %v", err)
	}
	_, err := ApplyToolOperation(con(strings.Repeat("q ", 40)+strings.Repeat("Q ", 40)), archivo)
	if f, ok := errors.AsType[*OperationFailure](err); !ok || f.Code != "pdf_archive_not_possible" {
		t.Errorf("con demasiados estados: %v", err)
	}
	if out, err := ApplyToolOperation(con("0 g"), archivo); err != nil || len(out.Data) == 0 {
		t.Errorf("con una fuente rota que no se usa: %v", err)
	}
}

// Se miran también las fuentes de los formularios, las anotaciones y el formulario del
// documento, y no se da vueltas en un círculo.
func TestLasFuentesDeTodasPartes(t *testing.T) {
	conDirectoriosFuentes(t)
	fuente := func(n string) string { return "<< /Type /Font /Subtype /Type1 /BaseFont /" + n + " >>" }
	d := reabrir(t, pdfMinimo(t, "<< /Size 9 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R] /DR << /Font << /Helv " + fuente("Helvetica") + " >> >> >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R /Annots [5 0 R] /Resources << /XObject << /X 6 0 R >> /Font << /T 8 0 R >> >> >>",
		flujoPDF("", []byte("/X Do")),
		"<< /Type /Annot /Subtype /Widget /FT /Tx /T (uno) /P 3 0 R /Rect [10 10 50 30] /F 4 /AP << /N 7 0 R >> >>",
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Resources << /XObject << /X 6 0 R >> /Font << /C "+fuente("Courier")+" >> >>", []byte("BT /C 10 Tf 5 60 Td (uno) Tj ET")),
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 40 20] /Resources << /Font << /S "+fuente("Symbol")+" >> >>", []byte("BT /S 10 Tf 5 5 Td (a) Tj ET")),
		fuente("Times-Roman"),
	}))
	faltan, sinRemedio := d.fuentesSinIncrustar()
	if s := strings.Join(faltan, " "); s != "Courier Helvetica Symbol Times-Roman" || len(sinRemedio) > 0 {
		t.Errorf("faltan %q, sin remedio %v", s, sinRemedio)
	}
	if faltan, _ := archivada(t, d).fuentesSinIncrustar(); len(faltan) > 0 {
		t.Errorf("en la copia faltan %v", faltan)
	}
}

func TestNombreParaCFF(t *testing.T) {
	if n := nombreParaCFF("SYTUEL+Mi (Fuente)/ñ" + strings.Repeat("x", 200)); n != "SYTUEL+MiFuente"+strings.Repeat("x", 112) {
		t.Errorf("%q, %d", n, len(n))
	}
}
