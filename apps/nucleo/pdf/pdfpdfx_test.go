// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"
)

// paraPDFX es una hoja con todo lo que PDF/X-4 no deja como está.
func paraPDFX(t *testing.T, raiz, pagina string) *PDFDoc {
	t.Helper()
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R /Lang (es) /PageMode /UseOutlines /OpenAction << /S /JavaScript /JS (app.alert\\(1\\)) >> /Outlines << /Type /Outlines >> " + raiz + " >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 240 340] ` + pagina + ` /Contents 4 0 R /AA << /O << /S /JavaScript /JS (1) >> >>
			/Group << /S /Transparency /CS /DeviceRGB >> /Annots [6 0 R 7 0 R]
			/Resources << /ExtGState << /G 8 0 R >> /XObject << /Fm 5 0 R /Sin 9 0 R /Im 10 0 R >> >> >>`,
		flujoPDF("", []byte("/G gs 1 0 0 rg 100 100 50 50 re f 0 0 240 5 re f /Fm Do /Sin Do q 20 0 0 20 60 200 cm /Im Do Q")),
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 240 340] /Resources << /ColorSpace << /Mio [/CalRGB << /WhitePoint [0.95 1 1.09] >>] >> >>", []byte("0 1 0 rg 100 200 50 50 re f")),
		"<< /Type /Annot /Subtype /Square /F 4 /Rect [30 30 60 60] /C [0 0 1] /AP << /N 11 0 R >> >>",
		"<< /Type /Annot /Subtype /Link /F 4 /Rect [30 30 60 60] /A << /S /URI /URI (https://example.com) >> >>",
		"<< /Type /ExtGState /TR /Identity /TR2 /Default /HT /Default /LW 2 >>",
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 240 340]", []byte("0 0 1 rg 100 260 20 20 re f")),
		flujoPDF("/Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Alternates [<< /Image 10 0 R >>]", []byte{0}),
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 30 30]", []byte("0 0 1 rg 0 0 30 30 re f")),
		"<< /Title (Un t\355tulo & m\341s) >>",
	}
	return reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R /Info 12 0 R >>", len(objs)+1), objs))
}

func imprentaDePrueba(t *testing.T, d *PDFDoc, o OpcionesDePDFX) (*PDFDoc, []byte) {
	t.Helper()
	o.Fecha = time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	b, err := PrepararImprentaPDF(d, o)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, b), b
}

func TestPrepararImprenta(t *testing.T) {
	d, b := imprentaDePrueba(t, paraPDFX(t, "", corteDePrueba), OpcionesDePDFX{})
	if !bytes.HasPrefix(b, []byte("%PDF-1.6\n")) {
		t.Errorf("empieza por %q", b[:9])
	}
	if d.DeclaraPDFX() != "PDF/X-4" {
		t.Errorf("declara %q", d.DeclaraPDFX())
	}
	for _, no := range []string{"/JavaScript", "/Annots", "/URI", "/Outlines", "/AA", "/TR", "/HT", "/Alternates", "/OpenAction", "/PageMode"} {
		if bytes.Contains(b, []byte(no)) {
			t.Errorf("sigue llevando %s", no)
		}
	}
	for _, si := range []string{
		"<xmp:ModifyDate>2026-12-23T10:00:00Z</xmp:ModifyDate>", "Un título &amp; más</rdf:li>", "<pdf:Trapped>False</pdf:Trapped>", "<xmpMM:DocumentID>uuid:",
		"/LW 2", "/Lang",
	} {
		if !bytes.Contains(b, []byte(si)) {
			t.Errorf("le falta %s", si)
		}
	}
	// El color de pantalla lleva su perfil en cada sitio con recursos propios, y el que ya tenía
	// los suyos no los pierde. El formulario sin ellos usa los de la página: no se le ponen.
	p := d.paginas[0]
	rec, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	con := func(rec pdfDict) bool {
		cs, _ := d.resolver(rec["ColorSpace"]).(pdfDict)
		v, _ := d.resolver(cs["DefaultRGB"]).(pdfArray)
		if len(v) != 2 || v[0] != pdfName("ICCBased") {
			return false
		}
		st, _ := d.resolver(v[1]).(*pdfStream)
		perfil, err := d.datosDeFlujo(st)
		return err == nil && leerPerfilICC(perfil, 3) != nil && leerPerfilICC(perfil, 3).equivaleADispositivo()
	}
	xs, _ := d.resolver(rec["XObject"]).(pdfDict)
	fm, _ := d.resolver(xs["Fm"]).(*pdfStream)
	sin, _ := d.resolver(xs["Sin"]).(*pdfStream)
	if fm == nil || sin == nil {
		t.Fatal("faltan los formularios")
	}
	suyos, _ := d.resolver(fm.Dict["Resources"]).(pdfDict)
	cs, _ := d.resolver(suyos["ColorSpace"]).(pdfDict)
	if !con(rec) || !con(suyos) || cs["Mio"] == nil || sin.Dict["Resources"] != nil {
		t.Errorf("los perfiles de pantalla quedan en %v, %v y %v", rec, suyos, sin.Dict)
	}
	if g, _ := d.resolver(p.dict["Group"]).(pdfDict); d.resolver(g["CS"]) == pdfName("DeviceRGB") {
		t.Error("las transparencias siguen mezclándose en DeviceRGB")
	}
	// Se ve lo mismo, con el comentario ya fundido.
	inf := RevisarImprentaPDF(d, OpcionesDeImprenta{})
	if inf.Declara != "PDF/X-4" || inf.Condicion != "FOGRA39" || inf.Limites.Tinta != 330 {
		t.Errorf("%+v", inf)
	}
	antes, despues := pintarImprenta(t, paraPDFX(t, "", corteDePrueba)), pintarImprenta(t, d)
	if !bytes.Equal(antes, despues) {
		t.Error("la copia no se ve igual")
	}
}

func pintarImprenta(t *testing.T, d *PDFDoc) []byte {
	t.Helper()
	b, err := d.RenderizarPaginaPNG(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestPrepararImprentaCajas(t *testing.T) {
	for _, c := range []struct {
		nombre, pagina string
		o              OpcionesDePDFX
		media, corte   [4]float64
		sangre         [4]float64
	}{
		{"sin nada", "", OpcionesDePDFX{}, [4]float64{0, 0, 240, 340}, [4]float64{0, 0, 240, 340}, [4]float64{0, 0, 240, 340}},
		{"con su corte", corteDePrueba, OpcionesDePDFX{}, [4]float64{0, 0, 240, 340}, [4]float64{20, 20, 220, 320}, [4]float64{20, 20, 220, 320}},
		{"su corte en /ArtBox", "/ArtBox [20 20 220 320]", OpcionesDePDFX{}, [4]float64{0, 0, 240, 340}, [4]float64{20, 20, 220, 320}, [4]float64{20, 20, 220, 320}},
		{"su sangre", corteDePrueba + " /BleedBox [10 10 230 400]", OpcionesDePDFX{}, [4]float64{0, 0, 240, 340}, [4]float64{20, 20, 220, 320}, [4]float64{10, 10, 230, 340}},
		{"otra sangre", corteDePrueba + " /BleedBox [10 10 230 330]", OpcionesDePDFX{Sangre: 25.4 / 12}, [4]float64{0, 0, 240, 340}, [4]float64{20, 20, 220, 320}, [4]float64{14, 14, 226, 326}},
		{"más de la que cabe", corteDePrueba, OpcionesDePDFX{Sangre: 25.4 / 2}, [4]float64{0, 0, 240, 340}, [4]float64{20, 20, 220, 320}, [4]float64{0, 0, 240, 340}},
		{"con marcas", "/CropBox [10 10 200 200] " + corteDePrueba, OpcionesDePDFX{Sangre: 25.4 / 2, Marcas: true}, [4]float64{-40, -40, 280, 380}, [4]float64{20, 20, 220, 320}, [4]float64{-16, -16, 256, 356}},
		{"en unidades grandes", corteDePrueba + " /UserUnit 2", OpcionesDePDFX{Sangre: 25.4 / 6}, [4]float64{0, 0, 240, 340}, [4]float64{20, 20, 220, 320}, [4]float64{14, 14, 226, 326}},
	} {
		d, _ := imprentaDePrueba(t, paraPDFX(t, "", c.pagina), c.o)
		p := d.paginas[0]
		corte, _ := d.cajaDe(p.dict["TrimBox"])
		sangre, _ := d.cajaDe(p.dict["BleedBox"])
		if p.media != c.media || corte != c.corte || sangre != c.sangre || p.dict["ArtBox"] != nil {
			t.Errorf("%s: %v, se corta por %v y sangra hasta %v", c.nombre, p.media, corte, sangre)
		}
	}
}

func TestPrepararImprentaMarcas(t *testing.T) {
	d, _ := imprentaDePrueba(t, paraPDFX(t, "", corteDePrueba), OpcionesDePDFX{Marcas: true, Sangre: 3})
	inf := RevisarImprentaPDF(d, OpcionesDeImprenta{})
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4})
	if err != nil {
		t.Fatal(err)
	}
	// El margen de la izquierda de la hoja y la sangre: de ahí sale dónde está cada cosa.
	media := d.paginas[0].media
	en := func(x, y float64) [3]uint8 {
		c := img.RGBAAt(int(4*(x-media[0])), int(4*(media[3]-y)))
		return [3]uint8{c.R, c.G, c.B}
	}
	blanco := [3]uint8{255, 255, 255}
	sangre := 3 * puntosPorMilimetro
	for _, m := range [][2]float64{{20, 320 + sangre + 10}, {220, 320 + sangre + 10}, {20, 20 - sangre - 10}, {20 - sangre - 10, 20}, {220 + sangre + 10, 320}} {
		if en(m[0], m[1]) == blanco {
			t.Errorf("no hay marca de corte en %v", m)
		}
	}
	// La cruz de registro de cada orilla, y su círculo de cuatro puntos.
	for _, c := range [][2]float64{{120, 320 + sangre + 12}, {120, 20 - sangre - 12}, {20 - sangre - 12, 170}, {220 + sangre + 12, 170}} {
		for _, m := range [][2]float64{{0, 0}, {6, 0}, {-6, 0}, {0, 6}, {0, -6}, {4 * math.Sqrt2 / 2, 4 * math.Sqrt2 / 2}, {-4 * math.Sqrt2 / 2, -4 * math.Sqrt2 / 2}} {
			hay := false
			for _, dx := range []float64{-0.25, 0, 0.25} {
				hay = hay || en(c[0]+m[0]+dx, c[1]+m[1]) != blanco || en(c[0]+m[0], c[1]+m[1]+dx) != blanco
			}
			if !hay {
				t.Errorf("a la cruz de registro de %v le falta %v", c, m)
			}
		}
	}
	// La raya roja del pie llegaba hasta el borde de la hoja: se corta donde acaba la sangre.
	if en(100, 3) != blanco || en(100, 20-sangre+0.5) != blanco {
		t.Error("lo de más allá de la sangre se ve entre las marcas")
	}
	for _, x := range inf.Tintas {
		if x.Nombre == todasLasTintas {
			t.Error("el color de registro no es una plancha")
		}
	}
	// Van en todas las planchas, y cada círculo empieza en su sitio.
	contenido := contenidoDeLaPrimera(t, d)
	if n := len(regexp.MustCompile(`(?m)^[\d.-]+ [\d.-]+ m [\d. -]+ c .* c S$`).FindAllString(contenido, -1)); n != 4 || !strings.Contains(contenido, "/SytueRegistro CS 1 SCN 0.250 w\n") {
		t.Errorf("%d círculos en\n%s", n, contenido)
	}
}

func TestPrepararImprentaCondicion(t *testing.T) {
	ifra, err := perfilDeCondicion("ifra26")
	if err != nil {
		t.Fatal(err)
	}
	suya := func(perfil []byte, mas string) *PDFDoc {
		objs := []string{
			"<< /Type /Catalog /Pages 2 0 R /OutputIntents [<< /S /GTS_PDFA1 /OutputConditionIdentifier (sRGB) >> << /S /GTS_PDFX " + mas + " /DestOutputProfile 4 0 R >>] >>",
			"<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 240 340] >>",
			flujoPDF("/N 4", perfil),
		}
		return reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", objs))
	}
	otro, err := perfilDeCondicion("fogra47")
	if err != nil {
		t.Fatal(err)
	}
	srgb, _ := perfilesDeImprenta.ReadFile("datos/srgb.icc")
	mio := bytes.Clone(ifra)
	for _, c := range []struct {
		nombre string
		d      *PDFDoc
		o      OpcionesDePDFX
		quiero string
	}{
		{"la primera", paraPDFX(t, "", ""), OpcionesDePDFX{}, "FOGRA39|Offset printing on coated paper (ISO 12647-2:2004)|FOGRA39L Coated"},
		{"la elegida", paraPDFX(t, "", ""), OpcionesDePDFX{Condicion: "fogra47"}, "FOGRA47|Offset printing on uncoated paper (ISO 12647-2:2004)|FOGRA47L Uncoated"},
		{"la suya", suya(ifra, "/OutputConditionIdentifier (IFRA26) /Info (La de siempre)"), OpcionesDePDFX{}, "IFRA26|La de siempre|IFRA26S 2004 Newsprint"},
		{"la suya, sin decir más", suya(ifra, "/OutputConditionIdentifier (IFRA26)"), OpcionesDePDFX{}, "IFRA26|IFRA26S 2004 Newsprint|IFRA26S 2004 Newsprint"},
		{"otra en vez de la suya", suya(ifra, "/OutputConditionIdentifier (IFRA26)"), OpcionesDePDFX{Condicion: "fogra39"}, "FOGRA39|Offset printing on coated paper (ISO 12647-2:2004)|FOGRA39L Coated"},
		{"la suya no es de una prensa", suya(srgb, "/OutputConditionIdentifier (sRGB)"), OpcionesDePDFX{}, "FOGRA39|Offset printing on coated paper (ISO 12647-2:2004)|FOGRA39L Coated"},
		{"un perfil", suya(ifra, "/OutputConditionIdentifier (IFRA26)"), OpcionesDePDFX{Perfil: mio, Condicion: "fogra39"}, "Custom|IFRA26S 2004 Newsprint|IFRA26S 2004 Newsprint"},
		{"un perfil y nada más", suya(ifra, "/OutputConditionIdentifier (IFRA26)"), OpcionesDePDFX{Perfil: otro}, "Custom|FOGRA47L Uncoated|FOGRA47L Uncoated"},
	} {
		d, _ := imprentaDePrueba(t, c.d, c.o)
		it := d.intencionDeImprenta()
		st, _ := d.resolver(it["DestOutputProfile"]).(*pdfStream)
		perfil, err := d.datosDeFlujo(st)
		if err != nil {
			t.Fatal(err)
		}
		if hay := textoDeObjeto(d, it["OutputConditionIdentifier"]) + "|" + textoDeObjeto(d, it["Info"]) + "|" + descripcionICC(perfil); hay != c.quiero {
			t.Errorf("%s: %s", c.nombre, hay)
		}
	}
	for _, c := range condicionesDeImprenta {
		if b, err := perfilDeCondicion(c.clave); err != nil || !esPerfilDePrensa(b) {
			t.Errorf("el perfil de %s no vale: %v", c.clave, err)
		}
	}
	for nombre, mal := range map[string][]byte{"de pantalla": srgb, "cortado": ifra[:200], "otra cosa": []byte("hola"), "de otro aparato": append(append(bytes.Clone(ifra[:12]), "scnr"...), ifra[16:]...), "de tres": append(append(bytes.Clone(ifra[:16]), "RGB "...), ifra[20:]...), "sin firma": append(append(bytes.Clone(ifra[:36]), "nada"...), ifra[40:]...)} {
		if _, err := PrepararImprentaPDF(paraPDFX(t, "", ""), OpcionesDePDFX{Perfil: mal}); !errors.Is(err, errPerfilDeImprenta) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}

func TestPrepararImprentaSeNiega(t *testing.T) {
	codigo := func(err error) string {
		if f, ok := errors.AsType[*OperationFailure](err); ok {
			return f.Code + " " + f.Params["fuentes"]
		}
		return fmt.Sprint(err)
	}
	conFuente := deImprenta(t, "BT /F2 10 Tf 100 100 Td (A) Tj ET q 1 0 0 1 60 60 cm /Fm Do Q", "")
	if _, err := PrepararImprentaPDF(conFuente, OpcionesDePDFX{}); codigo(err) != "pdf_print_fonts Webdings" {
		t.Errorf("sin sus fuentes: %v", codigo(err))
	}
	protegido, err := ProtegerPDF(paraPDFX(t, "", ""), OpcionesProteccion{ContrasenaDueno: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PrepararImprentaPDF(reabrir(t, protegido), OpcionesDePDFX{}); codigo(err) != "pdf_print_protected " {
		t.Errorf("protegido: %v", codigo(err))
	}
	roto := reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 99 99] /Contents 4 0 R >>", flujoPDF("/Filter /FlateDecode", []byte{1, 2, 3, 4, 5, 6}),
	}))
	if _, err := PrepararImprentaPDF(roto, OpcionesDePDFX{}); codigo(err) != "pdf_print_unreadable " {
		t.Errorf("ilegible: %v", codigo(err))
	}
	firmado := paraPDFX(t, "/AcroForm << /SigFlags 3 /Fields [<< /FT /Sig /T (F) /V << /Type /Sig /Filter /Adobe.PPKLite /SubFilter /adbe.pkcs7.detached /ByteRange [0 1 2 3] /Contents <00> >> >>] >>", "")
	if _, err := PrepararImprentaPDF(firmado, OpcionesDePDFX{}); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("firmado: %v", err)
	}
	largo, err := perfilDeCondicion("ifra26")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PrepararImprentaPDF(paraPDFX(t, "", ""), OpcionesDePDFX{Perfil: append(largo, make([]byte, maxPerfil)...)}); !errors.Is(err, errPerfilDeImprenta) {
		t.Errorf("un perfil enorme: %v", err)
	}
}

// Quien no dice cuándo la hace, ahora; y la sangre no pasa de lo que se admite.
func TestPrepararImprentaPorDefecto(t *testing.T) {
	antes := time.Now().UTC().Truncate(time.Second)
	b, err := PrepararImprentaPDF(paraPDFX(t, "", corteDePrueba), OpcionesDePDFX{Marcas: true, Sangre: 10 * maxSangre})
	if err != nil {
		t.Fatal(err)
	}
	_, resto, _ := strings.Cut(string(b), "<xmp:ModifyDate>")
	cuando, _, _ := strings.Cut(resto, "<")
	if f, err := time.Parse(time.RFC3339, cuando); err != nil || f.Before(antes) || f.After(time.Now()) {
		t.Errorf("la fecha es %q", cuando)
	}
	d := reabrir(t, b)
	if c, _ := d.cajaDe(d.paginas[0].dict["BleedBox"]); math.Abs(c[2]-220-maxSangre*puntosPorMilimetro) > 0.01 {
		t.Errorf("sangra hasta %v", c)
	}
}

// tituloDelXMP es el que dicen los metadatos del fichero, que tienen que poder leerse.
func tituloDelXMP(t *testing.T, pdf []byte) string {
	t.Helper()
	_, resto, _ := strings.Cut(string(pdf), "<?xpacket begin")
	xmp, _, _ := strings.Cut(resto, "<?xpacket end")
	_, xmp, _ = strings.Cut(xmp, "?>")
	var m struct {
		Titulos []string `xml:"RDF>Description>title>Alt>li"`
	}
	if err := xml.Unmarshal([]byte(xmp), &m); err != nil || len(m.Titulos) != 1 {
		t.Fatal(m, err)
	}
	return m.Titulos[0]
}

// El escrito, el del documento, el nombre del fichero y, si no hay nada, «PDF».
func TestElTituloDeLaCopiaParaImprenta(t *testing.T) {
	con, sin := paraPDFX(t, "", corteDePrueba), deImprenta(t, "0 1 1 1 k 50 50 9 9 re f", corteDePrueba)
	for _, c := range []struct {
		d      *PDFDoc
		campos map[string]string
		quiero string
	}{
		{con, map[string]string{"titulo": " Cartel ", "nombre": "a.pdf"}, "Cartel"},
		{con, map[string]string{"titulo": "\x01", "nombre": "a.pdf"}, "Un título & más"},
		{sin, map[string]string{"nombre": `C:\Casos/Cartel <1> & 2.PDF`}, "Cartel <1> & 2"},
		{sin, map[string]string{"nombre": "Contrato 1.2"}, "Contrato 1.2"},
		{sin, map[string]string{"nombre": "a\x00b\uffff\x1f\xff.pdf"}, "ab\ufffd"},
		{sin, map[string]string{"nombre": strings.Repeat("ñ", 2*maxLargoMetadato) + ".pdf"}, strings.Repeat("ñ", maxLargoMetadato)},
		{sin, map[string]string{"nombre": ".pdf"}, "PDF"},
		{sin, map[string]string{}, "PDF"},
	} {
		c.campos["op"] = "imprenta"
		r, err := ApplyToolOperation(c.d, c.campos)
		if err != nil {
			t.Fatal(err)
		}
		if hay := tituloDelXMP(t, r.Data); hay != c.quiero {
			t.Errorf("%.60q: %.60q", c.campos, hay)
		}
	}
	// El del PDF/A tampoco se rompe.
	r, err := ApplyToolOperation(reabrir(t, bytesDePrueba("")), map[string]string{"op": "archivo", "idioma": "es", "titulo": "Un\x02o", "autor": "An\x03a"})
	if err != nil || tituloDelXMP(t, r.Data) != "Uno" || !bytes.Contains(r.Data, []byte("<rdf:li>Ana<")) {
		t.Error(err)
	}
}

func TestImprentaPorLaOperacion(t *testing.T) {
	d := deImprenta(t, "0 1 1 1 k 50 50 9 9 re f", corteDePrueba)
	perfil, err := perfilDeCondicion("ifra26")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		campos string
		quiero string
	}{
		{"op=comprobar-imprenta", `"tinta":330`},
		{"op=comprobar-imprenta condicion=ifra26", `"tintaExcesiva"`},
		{"op=comprobar-imprenta condicion=ifra26 tinta=320", `"tinta":320`},
		{"op=comprobar-imprenta ppp=150 ppplinea=600 sangre=5 margen=4", `"ppp":150,"ppplinea":600,"sangre":5,"margen":4`},
		{"op=comprobar-imprenta ppp=mucho", "must be a number"},
		{"op=comprobar-imprenta tinta=401", "must be a number"},
		{"op=comprobar-imprenta sangre=-1", "must be a number"},
		{"op=comprobar-imprenta condicion=otra", "not a known printing condition"},
		{"op=imprenta condicion=otra", "not a known printing condition"},
		{"op=imprenta condicion=fogra47", "(FOGRA47)"},
		{"op=imprenta sangre=51", "must be a number"},
		{"op=imprenta anotaciones=otra", "sin-comentarios"},
		{"op=imprenta perfil=%%%", "ICC profile"},
		{"op=imprenta titulo=Cartel perfil=" + base64.StdEncoding.EncodeToString(perfil), "Cartel</rdf:li>"},
		{"op=imprenta marcas=1", "/SytueRegistro"},
	} {
		campos := map[string]string{}
		for _, x := range strings.Fields(c.campos) {
			k, v, _ := strings.Cut(x, "=")
			campos[k] = v
		}
		r, err := ApplyToolOperation(d, campos)
		hay := string(r.Data)
		if err != nil {
			hay = err.Error()
		}
		if !strings.Contains(hay, c.quiero) {
			t.Errorf("%s: %.300s", c.campos[:min(60, len(c.campos))], hay)
		}
	}
}

// La tira lleva un parche de cada tinta si cabe a la izquierda de la cruz.
func TestPrepararImprentaTiraDeColor(t *testing.T) {
	for ancho, quiero := range map[int]int{240: 0, 252: len(tiraDeColor), 251: 0} {
		d, _ := imprentaDePrueba(t, reabrir(t, pdfMinimo(t, "<< /Size 4 /Root 1 0 R >>", []string{
			"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d 340] >>", ancho+1),
		})), OpcionesDePDFX{Marcas: true})
		contenido := contenidoDeLaPrimera(t, d)
		if n := strings.Count(contenido, " k "); n != quiero {
			t.Errorf("con %d de ancho hay %d parches", ancho+1, n)
		}
		if quiero > 0 && (!strings.Contains(contenido, "1 0 0 0 k 18.000 348.000 9.000 9.000 re f") || !strings.Contains(contenido, "0 0 0 0.25 k 99.000 348.000 9.000 9.000 re f")) {
			t.Errorf("la tira: %s", contenido)
		}
	}
}

// Las capas siguen, que PDF/X-4 las admite, y lo que no se ve sigue sin verse.
func TestPrepararImprentaCapas(t *testing.T) {
	d, _ := imprentaDePrueba(t, deImprenta(t, "/OC /Oculta BDC 0 g 50 50 20 20 re f EMC 0.5 g 90 90 20 20 re f", corteDePrueba, "null", "<< /Type /OCG /Name (Oculta) >>"), OpcionesDePDFX{})
	if n := nombresDeCapas(d); n != "Oculta-" {
		t.Errorf("capas: %q", n)
	}
	sin, b := imprentaDePrueba(t, paraPDFX(t, "", corteDePrueba), OpcionesDePDFX{})
	if sin.capas() != nil || bytes.Contains(b, []byte("OCProperties")) {
		t.Error("un documento sin capas dice que las tiene")
	}
}

// A la letra que no iba dentro se le pone una parecida, y ya no falta ninguna.
func TestPrepararImprentaLetras(t *testing.T) {
	sin := deImprenta(t, "BT /F2 10 Tf 100 100 Td (A) Tj ET", corteDePrueba)
	d, _ := imprentaDePrueba(t, sin, OpcionesDePDFX{})
	if antes, hay := comoSeImprime(RevisarImprentaPDF(sin, OpcionesDeImprenta{})), comoSeImprime(RevisarImprentaPDF(d, OpcionesDeImprenta{})); antes != "letraParecida(Futura)" || hay != "" {
		t.Errorf("antes %q, y en la copia %q", antes, hay)
	}
}

// Lo que solo valía en pantalla o para una máquina se va también de lo que está anidado, y lo
// que se recortaba para verse no recorta la hoja con marcas.
func TestPrepararImprentaLoQueNoLleva(t *testing.T) {
	const pagina = "/CropBox [10 10 200 200] /OPI << >> " + corteDePrueba
	d, b := imprentaDePrueba(t, paraPDFX(t, "", pagina), OpcionesDePDFX{Marcas: true})
	if d.paginas[0].dict["CropBox"] != nil || bytes.Contains(b, []byte("/OPI")) {
		t.Errorf("quedan %v", d.paginas[0].dict)
	}
	// Lo que ya se mezcla en tinta sigue así.
	d, _ = imprentaDePrueba(t, deImprenta(t, "0 g 50 50 9 9 re f", corteDePrueba+" /Group << /S /Transparency /CS /DeviceCMYK >>"), OpcionesDePDFX{})
	if g, _ := d.resolver(d.paginas[0].dict["Group"]).(pdfDict); d.resolver(g["CS"]) != pdfName("DeviceCMYK") {
		t.Errorf("las transparencias se mezclan en %v", g)
	}
	// El color de pantalla que el documento ya define se respeta.
	suyo := conRecurso(t, "ColorSpace", "/DefaultRGB [/CalRGB << /WhitePoint [0.95 1 1.09] >>]")
	d, _ = imprentaDePrueba(t, suyo, OpcionesDePDFX{})
	rec, _ := d.resolver(d.paginas[0].dict["Resources"]).(pdfDict)
	cs, _ := d.resolver(rec["ColorSpace"]).(pdfDict)
	if v, _ := d.resolver(cs["DefaultRGB"]).(pdfArray); len(v) != 2 || v[0] != pdfName("CalRGB") {
		t.Errorf("el /DefaultRGB del documento pasa a ser %v", v)
	}
}

func conRecurso(t *testing.T, clase, valor string) *PDFDoc {
	t.Helper()
	return reabrir(t, pdfDe200(t, "1 0 0 rg 0 0 9 9 re f", "/"+clase+" << "+valor+" >>", ""))
}

// El nombre de un perfil viene en ASCII o en varios idiomas, y uno que no cuadra se queda sin él.
func TestDescripcionICC(t *testing.T) {
	perfil := func(tipo string, n uint32, mas ...byte) []byte {
		e := append(append([]byte(tipo), 0, 0, 0, 0), binary.BigEndian.AppendUint32(nil, n)...)
		e = append(e, mas...)
		b := append(make([]byte, 128), 0, 0, 0, 1, 'd', 'e', 's', 'c', 0, 0, 0, 144)
		return append(binary.BigEndian.AppendUint32(b, uint32(len(e))), e...)
	}
	// Tras el número van lo que mide cada registro, su idioma, cuánto ocupa y desde dónde.
	idiomas := func(largo, desde uint32) []byte {
		r := binary.BigEndian.AppendUint32([]byte{0, 0, 0, 12, 'e', 's', 'E', 'S'}, largo)
		return append(binary.BigEndian.AppendUint32(r, desde), 0, 'P', 0, 'a', 0, 0x1F, 0, 'p', 0, 'e', 0, 'l')
	}
	for _, c := range []struct {
		nombre string
		b      []byte
		quiero string
	}{
		{"en ASCII", perfil("desc", 6, []byte("Papel\x00sobra")...), "Papel"},
		{"hasta el final", perfil("desc", 5, []byte("Papel")...), "Papel"},
		{"en ASCII y vacío", perfil("desc", 0, []byte("Papel")...), ""},
		{"más largo que el fichero", perfil("desc", 6, []byte("Papel")...), ""},
		{"de un largo imposible", perfil("desc", 1<<31, []byte("Papel")...), ""},
		{"por idiomas", perfil("mluc", 1, idiomas(12, 28)...), "Papel"},
		{"por idiomas y ninguno", perfil("mluc", 0, idiomas(12, 28)...), ""},
		{"por idiomas, cortado", perfil("mluc", 1, idiomas(12, 28)[:12]...), ""},
		{"empieza fuera", perfil("mluc", 1, idiomas(0, 41)...), ""},
		{"acaba fuera", perfil("mluc", 1, idiomas(13, 28)...), ""},
		{"de otra clase", perfil("text", 5, []byte("Papel")...), ""},
		{"sin nada", perfil("des", 0)[:150], ""},
		{"sin perfil", nil, ""},
	} {
		if hay := descripcionICC(c.b); hay != c.quiero {
			t.Errorf("%s: %q", c.nombre, hay)
		}
	}
}

func TestDeclaraPDFX(t *testing.T) {
	const xmp = "<x:xmpmeta xmlns:x='adobe:ns:meta/'><pdfxid:GTS_PDFXVersion>%s</pdfxid:GTS_PDFXVersion></x:xmpmeta>"
	for _, c := range []struct{ info, xmp, quiero string }{
		{"/GTS_PDFXVersion (PDF/X-1:2001) /GTS_PDFXConformance (PDF/X-1a:2001)", "", "PDF/X-1a:2001"},
		{"/GTS_PDFXVersion (PDF/X-3:2003)", "", "PDF/X-3:2003"},
		{"/GTS_PDFXVersion (Otra)", "PDF/X-4", "PDF/X-4"},
		{"", "PDF/X-4", "PDF/X-4"},
		{"", "PDF/A-2", ""},
		{"", "", ""},
	} {
		objs := []string{
			"<< /Type /Catalog /Pages 2 0 R /Metadata 4 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 240 340] >>",
			flujoPDF("/Type /Metadata /Subtype /XML", fmt.Appendf(nil, xmp, c.xmp)), "<< " + c.info + " >>",
		}
		if hay := reabrir(t, pdfMinimo(t, "<< /Size 6 /Root 1 0 R /Info 5 0 R >>", objs)).DeclaraPDFX(); hay != c.quiero {
			t.Errorf("%s y %q declara %q", c.info, c.xmp, hay)
		}
	}
}

// Las propiedades corregidas a mano (autor, asunto, palabras clave y propiedades propias)
// viajan también en la copia para imprenta, en /Info y en el XMP, sin perder PDF/X-4.
func TestPrepararImprentaConservaPropiedadesCorregidas(t *testing.T) {
	t.Parallel()
	str := func(s string) *string { return &s }
	base := paraPDFX(t, "", "")
	editado, _, err := EditarMetadatosPDF(base, Metadatos{
		Titulo:   str("Memoria corregida"),
		Autor:    str("Ana Sanz"),
		Asunto:   str("Presupuesto 2026"),
		Palabras: str("imprenta, anual"),
		Propias:  []Propiedad{{Nombre: "Expediente", Valor: "2026-42"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	imprenta, err := PrepararImprentaPDF(reabrir(t, editado), OpcionesDePDFX{
		Condicion: "fogra39",
		Fecha:     time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, imprenta)
	if hay := d.DeclaraPDFX(); hay != "PDF/X-4" {
		t.Fatalf("declara %q, quería PDF/X-4", hay)
	}
	meta := d.Huella()
	if meta.Titulo != "Memoria corregida" || meta.Autor != "Ana Sanz" || meta.Asunto != "Presupuesto 2026" || meta.Palabras != "imprenta, anual" {
		t.Errorf("metadatos perdidos en PDF/X-4: %+v", meta)
	}
	if len(meta.Propias) != 1 || meta.Propias[0].Nombre != "Expediente" || meta.Propias[0].Valor != "2026-42" {
		t.Errorf("propiedades propias perdidas: %+v", meta.Propias)
	}
	// También deben estar en el flujo XMP, no solo en /Info.
	xmpStream, _ := d.resolver(d.catalogo()["Metadata"]).(*pdfStream)
	xmp, err := d.datosDeFlujo(xmpStream)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"GTS_PDFXVersion", "Memoria corregida", "Ana Sanz", "Presupuesto 2026", "imprenta, anual", "2026-42"} {
		if !bytes.Contains(xmp, []byte(want)) {
			t.Errorf("falta %q en el XMP de PDF/X-4:\n%s", want, xmp)
		}
	}
	// Si OpcionesDePDFX pide otro título, ese manda conservando el resto.
	conOtro, err := PrepararImprentaPDF(reabrir(t, editado), OpcionesDePDFX{
		Condicion: "fogra39",
		Titulo:    "Edición de imprenta",
		Fecha:     time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if m2 := reabrir(t, conOtro).Huella(); m2.Titulo != "Edición de imprenta" || m2.Autor != "Ana Sanz" {
		t.Errorf("con título propio quedó %+v", m2)
	}
}
