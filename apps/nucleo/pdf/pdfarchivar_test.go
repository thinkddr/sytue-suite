// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// copiaDeArchivo es la copia PDF/A de una página de 200×200 (pdfDe200).
func copiaDeArchivo(t *testing.T, contenido, recursos, pagina string, extra ...string) *PDFDoc {
	t.Helper()
	conDirectoriosFuentes(t)
	return archivado(t, reabrir(t, pdfDe200(t, contenido, recursos, pagina, extra...)))
}

func archivado(t *testing.T, d *PDFDoc) *PDFDoc {
	t.Helper()
	datos, err := PrepararArchivoPDF(d, OpcionesArchivo{})
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, datos)
}

// Los metadatos dicen cuándo se hizo la copia y con qué; de lo que no se sabe, no dejan un hueco.
func TestLoQueDicenLosMetadatosDelArchivo(t *testing.T) {
	t.Parallel()
	d := reabrir(t, bytesDePrueba(""))
	datos, err := PrepararArchivoPDF(d, OpcionesArchivo{Titulo: "Acta", Fecha: time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	if tituloDelXMP(t, datos) != "Acta" || bytes.Contains(datos, []byte("dc:creator")) {
		t.Error("no dicen solo el título")
	}
	for _, s := range []string{"<xmp:CreateDate>2026-03-04T05:06:07Z<", "<xmp:ModifyDate>2026-03-04T05:06:07Z<", "<xmp:CreatorTool>Sytue PDF<"} {
		if !bytes.Contains(datos, []byte(s)) {
			t.Errorf("no está %s", s)
		}
	}
	if datos, err = PrepararArchivoPDF(d, OpcionesArchivo{Autor: "Ana"}); err != nil || !bytes.Contains(datos, []byte("<rdf:li>Ana<")) || bytes.Contains(datos, []byte("dc:title")) {
		t.Errorf("no dicen solo el autor: %v", err)
	}
	if datos, err = PrepararArchivoPDF(d, OpcionesArchivo{}); err != nil || bytes.Contains(datos, []byte("xmlns:dc")) {
		t.Errorf("sin título ni autor dejan el hueco: %v", err)
	}
}

// anotacionesDe son las de la primera página.
func anotacionesDe(d *PDFDoc) []pdfDict {
	lista, _ := d.resolver(d.paginas[0].dict["Annots"]).(pdfArray)
	out := make([]pdfDict, len(lista))
	for i, o := range lista {
		out[i], _ = d.resolver(o).(pdfDict)
	}
	return out
}

const dibujoDeAnotacion = "/Type /XObject /Subtype /Form /BBox [0 0 40 20] /Resources << >>"

// Cada anotación se queda impresa, a la vista y con un solo dibujo, se funde con la página o no va.
func TestArchivarCadaAnotacion(t *testing.T) {
	verde, rojo := flujoPDF(dibujoDeAnotacion, []byte("0 1 0 rg 0 0 40 20 re f")), flujoPDF(dibujoDeAnotacion, []byte("1 0 0 rg 0 0 40 20 re f"))
	for _, caso := range []struct {
		nombre, anotacion string
		// queda: lo que dice la que se queda, con sus claves en orden; vacío si no se queda.
		queda   string
		seFunde bool
	}{
		{"una nota", "/Subtype /Text /F 25 /AP << /N 5 0 R /R 6 0 R /D 6 0 R >>", "AP{N} F=28", false},
		{"oculta", "/Subtype /Text /F 2 /AP << /N 5 0 R >>", "", false},
		{"que no se ve en pantalla", "/Subtype /Text /F 36 /AP << /N 5 0 R >>", "", false},
		{"que cambia al pasar", "/Subtype /Stamp /F 260 /AP << /N 5 0 R >>", "AP{N} F=4", false},
		{"un enlace sin dibujo", "/Subtype /Link /A << /S /URI /URI (https://sytue.eu) >>", "A F=4", false},
		{"un enlace con dibujo", "/Subtype /Link /AP << /N 5 0 R >>", "AP{N} F=4", false},
		{"la ventana de una nota", "/Subtype /Popup /AP << /N 5 0 R >>", "F=4", false},
		{"sin dibujo", "/Subtype /Square /C [1 0 0]", "AP{N} F=4", false},
		{"un vídeo", "/Subtype /Screen /F 4 /AP << /N 5 0 R >>", "", true},
		{"un adjunto", "/Subtype /FileAttachment /F 4 /FS << /Type /Filespec /F (a.txt) >> /AP << /N 5 0 R >>", "", true},
		{"un campo", "/Subtype /Widget /FT /Tx /T (uno) /F 4 /A << /S /URI /URI (https://sytue.eu) >> /AA << /K << /S /JavaScript /JS (1) >> >> /AP << /N 5 0 R >>", "AP{N} F=4", false},
		{"una casilla", "/Subtype /Widget /FT /Btn /T (dos) /F 4 /AS /Si /AP << /N << /Si 5 0 R /Off 6 0 R >> /D << /Si 6 0 R >> >>", "AP{N{Off,Si}} AS=Si F=4", false},
		{"una casilla sin dibujo", "/Subtype /Widget /FT /Btn /T (tres) /F 4", "AP{N{Off}} AS=Off F=4", false},
		{"una firma puesta", "/Subtype /Widget /FT /Sig /T (cuatro) /F 4 /V << /Type /Sig /ByteRange [0 1 2 3] /Contents <00> >> /AP << /N 5 0 R >>", "", true},
		{"una firma por poner", "/Subtype /Widget /FT /Sig /T (cinco) /F 4 /AP << /N 5 0 R >>", "AP{N} F=4", false},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			dict := "<< /Type /Annot /Rect [20 20 60 40] " + caso.anotacion + " >>"
			comprobarAnotacion(t, conAnotacion(t, "", dict, verde, rojo, "<< >>"), caso.queda, caso.seFunde)
			raiz := ""
			if strings.Contains(dict, "/FT") {
				raiz = "/AcroForm << /Fields [7 0 R] /SigFlags 3 >>"
			}
			comprobarAnotacion(t, conAnotacion(t, raiz, "7 0 R", verde, rojo, dict), caso.queda, caso.seFunde)
		})
	}
}

// conAnotacion es una página de 200×200 con una anotación. Los objetos, del 5 en adelante.
func conAnotacion(t *testing.T, raiz, anotacion string, objetos ...string) *PDFDoc {
	t.Helper()
	conDirectoriosFuentes(t)
	objs := append([]string{
		"<< /Type /Catalog /Pages 2 0 R " + raiz + " >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Annots [" + anotacion + "] >>",
		flujoPDF("", []byte("0 0 1 rg 0 0 5 5 re f")),
	}, objetos...)
	return reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
}

// comprobarAnotacion hace la copia y mira qué ha sido de su única anotación.
func comprobarAnotacion(t *testing.T, d *PDFDoc, queda string, seFunde bool) {
	t.Helper()
	out := archivado(t, d)
	annots := anotacionesDe(out)
	if queda == "" {
		if len(annots) > 0 {
			t.Errorf("sigue: %v", annots)
		}
	} else if len(annots) != 1 {
		t.Fatalf("%d anotaciones", len(annots))
	} else if dice := comoQueda(out, annots[0]); dice != queda {
		t.Errorf("queda %q, y era %q", dice, queda)
	}
	im, err := out.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1, SinAnotaciones: true})
	if err != nil {
		t.Fatal(err)
	}
	if c := im.RGBAAt(40, 170); (c.G > 200 && c.R < 50) != seFunde {
		t.Errorf("en la página se ve %v", c)
	}
	form, _ := out.resolver(out.catalogo()["AcroForm"]).(pdfDict)
	campos, _ := out.resolver(form["Fields"]).(pdfArray)
	eran, _ := d.resolver(d.catalogo()["AcroForm"]).(pdfDict)
	if sigue := len(campos) == 1 && out.resolver(campos[0]) != nil; eran != nil && (sigue != (queda != "") || form["SigFlags"] != nil) {
		t.Errorf("el formulario queda %v", form)
	}
}

// comoQueda resume una anotación de la copia.
func comoQueda(d *PDFDoc, a pdfDict) string {
	var out []string
	for _, k := range clavesOrdenadas(a) {
		switch k {
		case "A", "AA":
			out = append(out, string(k))
		case "F", "AS":
			out = append(out, fmt.Sprintf("%s=%v", k, a[k]))
		case "AP":
			ap, _ := d.resolver(a[k]).(pdfDict)
			var entradas []string
			for _, e := range clavesOrdenadas(ap) {
				if estados, ok := d.resolver(ap[e]).(pdfDict); ok {
					var nombres []string
					for _, n := range clavesOrdenadas(estados) {
						nombres = append(nombres, string(n))
					}
					entradas = append(entradas, string(e)+"{"+strings.Join(nombres, ",")+"}")
				} else {
					entradas = append(entradas, string(e))
				}
			}
			out = append(out, "AP{"+strings.Join(entradas, ",")+"}")
		}
	}
	return strings.Join(out, " ")
}

// Una que dibuja más allá de su recuadro lo lleva puesto en la copia, y la que no enseña nada
// lleva un dibujo en blanco de su tamaño.
func TestArchivarElRecuadroDeUnaAnotacion(t *testing.T) {
	out := archivado(t, conAnotacion(t, "", "<< /Type /Annot /Subtype /Line /Rect [20 20 60 40] /L [20 20 180 180] /C [1 0 0] >>"))
	if r, _ := (&lienzo{d: out}).rectangulo(anotacionesDe(out)[0]["Rect"]); r[2] < 180 || r[3] < 180 {
		t.Errorf("la línea queda en %v", r)
	}
	out = archivado(t, conAnotacion(t, "", "<< /Type /Annot /Subtype /Watermark /Rect [20 20 60 40] >>"))
	ad := anotacionesDe(out)[0]
	ap := (&lienzo{d: out}).aparienciaNormal(ad)
	if ap == nil {
		t.Fatal("sin dibujo")
	}
	if caja, _ := (&lienzo{d: out}).rectangulo(ap.Dict["BBox"]); caja != [4]float64{0, 0, 40, 20} || ap.Dict["Subtype"] != pdfName("Form") {
		t.Errorf("el dibujo en blanco es %v", ap.Dict)
	}
}

// Si el formulario dice que sus dibujos no valen, en la copia va lo que se está viendo.
func TestArchivarUnFormularioPorDibujar(t *testing.T) {
	const raiz = "/AcroForm << /NeedAppearances true /DA (/Helv 12 Tf 0 g) /Fields [7 0 R] >>"
	viejo, otro := flujoPDF(dibujoDeAnotacion, []byte("1 0 0 rg 0 0 40 20 re f")), flujoPDF(dibujoDeAnotacion, nil)
	campo := func(resto string) string {
		return "<< /Type /Annot /Subtype /Widget /T (a) /F 4 /Rect [20 20 60 40] " + resto + " >>"
	}
	out := archivado(t, conAnotacion(t, raiz, "7 0 R", viejo, otro, campo("/FT /Tx /V (hola) /AP << /N 5 0 R >>")))
	form, _ := out.resolver(out.catalogo()["AcroForm"]).(pdfDict)
	if texto, _ := out.TextoPlano(0); form["NeedAppearances"] != nil || !strings.Contains(texto, "hola") {
		t.Errorf("se lee %q con %v", texto, form)
	}
	// Una casilla se dibuja en el estado en el que está, y conserva los demás.
	d := conAnotacion(t, raiz, "7 0 R", viejo, otro, campo("/FT /Btn /V /Si /AS /Si /MK << /CA (4) >> /AP << /N << /Si 5 0 R /Off 6 0 R >> >>"))
	out = archivado(t, d)
	ad := anotacionesDe(out)[0]
	if s := comoQueda(out, ad); s != "AP{N{Off,Si}} AS=Si F=4" {
		t.Errorf("la casilla queda %q", s)
	}
	antes, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	luego, err := out.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(antes.Pix, luego.Pix) {
		t.Error("la casilla no se ve igual")
	}
	// Lo que no se sabe escribir no se queda en blanco sin decirlo.
	if _, err := PrepararArchivoPDF(conAnotacion(t, raiz, "7 0 R", viejo, otro, campo("/FT /Tx /V <FEFF4E2D6587> /AP << >>")), OpcionesArchivo{}); !errors.Is(err, errAplanarSinLetra) {
		t.Errorf("un campo en chino: %v", err)
	}
}

// De un enlace queda lo que lleva a un sitio; nada que ejecute, abra o imprima.
func TestArchivarLasAcciones(t *testing.T) {
	for accion, queda := range map[string]string{
		"/S /URI /URI (https://sytue.eu)":                         "URI",
		"/S /GoToR /F (otro.pdf) /D [0 /Fit]":                     "GoToR",
		"/S /Named /N /NextPage":                                  "Named",
		"/S /Named /N /Print":                                     "",
		"/S /JavaScript /JS (app.alert\\(1\\))":                   "",
		"/S /Launch /F (calc.exe)":                                "",
		"/S /ResetForm":                                           "",
		"/S /URI /URI (a:b) /Next << /S /Launch /F (calc.exe) >>": "URI",
		"/S /URI /URI (a:b) /Next [<< /S /Named /N /LastPage >>]": "URI Named",
		"/S /URI /URI (a:b) /Next [<< /S /Named /N /LastPage >> << /S /Hide /T (x) >>]": "URI",
	} {
		out := copiaDeArchivo(t, "", "", "/Annots [<< /Type /Annot /Subtype /Link /Rect [20 20 60 40] /A << "+accion+" >> >>]")
		var dice []string
		var bajar func(v pdfObj)
		bajar = func(v pdfObj) {
			switch t := out.resolver(v).(type) {
			case pdfArray:
				for _, x := range t {
					bajar(x)
				}
			case pdfDict:
				dice = append(dice, string(t["S"].(pdfName)))
				bajar(t["Next"])
			}
		}
		bajar(anotacionesDe(out)[0]["A"])
		if s := strings.Join(dice, " "); s != queda {
			t.Errorf("%s: queda %q, y era %q", accion, s, queda)
		}
	}
}

// Lo que la norma no admite dentro del contenido se corrige sin que cambie lo que se ve.
func TestArchivarElContenido(t *testing.T) {
	const (
		dibujo = "/Type /XObject /Subtype /Form /BBox [0 0 9 9]"
		imagen = "/Type /XObject /Subtype /Image /Width 1 /Height 1 /BitsPerComponent 8 /ColorSpace /DeviceGray"
	)
	for _, caso := range []struct{ nombre, antes, luego string }{
		{"un operador que no existe", "1 2 inventado 0 0 5 5 re f", "  0 0 5 5 re f"},
		{"una intención que no existe", "/Mia ri 0 0 5 5 re f", "/RelativeColorimetric ri 0 0 5 5 re f"},
		{"una que sí", "/Perceptual ri 0 0 5 5 re f", "/Perceptual ri 0 0 5 5 re f"},
		{"un hexadecimal a medias", "BT /F 9 Tf <414> Tj [<4> 3 <41>] TJ ET", "BT /F 9 Tf <4140> Tj [<40> 3 <41>] TJ ET"},
		{"un entero que no cabe", "0 0 99999999999 -99999999999 re n", "0 0 2147483647 -2147483648 re n"},
		{"uno que no cabe ni en 64 bits", "0 -499999999999999991611392 5 5 re n", "0 -2147483648 5 5 re n"},
		{"un número con decimales", "0 0 3000000000.5 5 re n", "0 0 3000000000.5 5 re n"},
		{"una imagen que no está", "q /Nada Do Q 0 0 5 5 re f", "q   Q 0 0 5 5 re f"},
		{"un dibujo que sí", "q /X Do Q", "q /X Do Q"},
		{"un estado que no está", "/Nada gs 0 0 5 5 re f", "  0 0 5 5 re f"},
		{"un color que no está", "/Nada cs 0 0 5 5 re f", "  0 0 5 5 re f"},
		{"uno de siempre", "/DeviceRGB cs 1 0 0 sc 0 0 5 5 re f", "/DeviceRGB cs 1 0 0 sc 0 0 5 5 re f"},
		{"una marca que no está", "/OC /Nada BDC 0 0 5 5 re f EMC", "/OC <<>> BDC 0 0 5 5 re f EMC"},
		{"una marca escrita ahí mismo", "/P << /MCID 0 >> BDC 0 0 5 5 re f EMC", "/P << /MCID 0 >> BDC 0 0 5 5 re f EMC"},
		{"una fuente que no está", "BT /G 9 Tf (a) Tj ET", "BT /G 9 Tf (a) Tj ET"},
		{"una imagen en línea", "BI /W 1 /H 1 /BPC 8 /CS /G /I true ID x EI 0 0 5 5 re f", "BI /W 1 /H 1 /BPC 8 /CS /G /I false ID x EI 0 0 5 5 re f"},
	} {
		out := copiaDeArchivo(t, caso.antes, "/Font << /F << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> /XObject << /X 5 0 R /I 6 0 R >>", "",
			flujoPDF(dibujo, []byte("0 0 5 5 re f")), flujoPDF(imagen, []byte("inventado")))
		if s := strings.TrimSpace(contenidoDeLaPrimera(t, out)); s != strings.TrimSpace(caso.luego) {
			t.Errorf("%s: %q, y era %q", caso.nombre, s, caso.luego)
		}
		// Una imagen no es contenido, aunque lo que lleva parezca un operador.
		recursos, _ := out.resolver(out.paginas[0].dict["Resources"]).(pdfDict)
		xo, _ := out.resolver(recursos["XObject"]).(pdfDict)
		im, _ := out.resolver(xo["I"]).(*pdfStream)
		if b, err := out.datosDeFlujo(im); err != nil || string(b) != "inventado" {
			t.Errorf("%s: la imagen dice %q, %v", caso.nombre, b, err)
		}
		letras, _ := out.resolver(recursos["Font"]).(pdfDict)
		if g, _ := out.resolver(letras["G"]).(pdfDict); (g["FontDescriptor"] != nil) != strings.Contains(caso.antes, "/G 9") {
			t.Errorf("%s: la fuente que no está es %v", caso.nombre, g)
		}
	}
}

func contenidoDeLaPrimera(t *testing.T, d *PDFDoc) string {
	t.Helper()
	b, err := d.contenidoDePagina(d.paginas[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Dos páginas con el mismo contenido y distintos recursos: lo que a una le falta a la otra no.
func TestArchivarUnContenidoDeDosPaginas(t *testing.T) {
	conDirectoriosFuentes(t)
	d := reabrir(t, pdfMinimo(t, "<< /Size 7 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 20 20] /Contents 5 0 R /Resources << >> >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 20 20] /Contents 5 0 R /Resources << /XObject << /X 6 0 R >> >> >>",
		flujoPDF("", []byte("/X Do")),
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 20 20]", []byte("1 0 0 rg 0 0 20 20 re f")),
	}))
	datos, err := PrepararArchivoPDF(d, OpcionesArchivo{})
	if err != nil {
		t.Fatal(err)
	}
	im, err := reabrir(t, datos).RenderizarPaginaRGBA(1, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if c := im.RGBAAt(10, 10); c.R < 200 || c.G > 50 {
		t.Errorf("la segunda se ha quedado sin su dibujo: %v", c)
	}
}

// Un formulario sin /Resources, o al que le falta una clase, usa los de la página: en la copia van dichos.
func TestArchivarLosRecursosPrestados(t *testing.T) {
	const estado = "/ExtGState << /G << /ca 0.5 >> >>"
	for _, suyos := range []string{"", "/Resources << /Font << >> >>"} {
		out := copiaDeArchivo(t, "/X Do", estado+" /XObject << /X 5 0 R >>", "",
			flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 90 90] "+suyos, []byte("/G gs 0 g 0 0 90 90 re f")))
		recursos, _ := out.resolver(out.paginas[0].dict["Resources"]).(pdfDict)
		xo, _ := out.resolver(recursos["XObject"]).(pdfDict)
		x, _ := out.resolver(xo["X"]).(*pdfStream)
		dentro, _ := out.resolver(x.Dict["Resources"]).(pdfDict)
		gs, _ := out.resolver(dentro["ExtGState"]).(pdfDict)
		if gs["G"] == nil {
			t.Errorf("con %q dentro queda %v", suyos, dentro)
		}
		im, err := out.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		if c := im.RGBAAt(40, 160); c.R < 100 || c.R > 155 {
			t.Errorf("con %q se ve %v", suyos, c)
		}
	}
}

// El color de cada cosa lo dice la intención de salida; el que no es el suyo, un perfil aparte.
func TestArchivarElColor(t *testing.T) {
	icc := func(que string) string {
		b := perfilDePantalla()
		if que != "" {
			b = []byte(que)
		}
		return flujoPDF("/N 3", b)
	}
	for _, caso := range []struct {
		nombre, contenido, recursos, componentes string
		porDefecto                               []pdfName
	}{
		{"en pantalla", "1 0 0 rg 0 0 5 5 re f", "", "RGB ", nil},
		{"en tintas", "0 1 0 0 k 0 0 5 5 re f", "", "CMYK", []pdfName{"DefaultRGB"}},
		{"en tintas por su espacio", "/C cs 0 0 5 5 re f", "/ColorSpace << /C [/Indexed /DeviceCMYK 0 <00000000>] >>", "CMYK", []pdfName{"DefaultRGB"}},
		{"en tintas en una imagen en línea", "BI /W 1 /H 1 /BPC 8 /CS /CMYK ID abcd EI", "", "CMYK", []pdfName{"DefaultRGB"}},
		{"con un perfil que dice sus tintas", "/C cs 0 0 5 5 re f", "/ColorSpace << /C [/ICCBased 5 0 R] >>", "RGB ", nil},
		{"con un perfil roto", "/C cs 0 0 5 5 re f", "/ColorSpace << /C [/ICCBased 6 0 R] >>", "RGB ", nil},
	} {
		out := copiaDeArchivo(t, caso.contenido, caso.recursos, "", icc(""), icc("esto no es un perfil"))
		intenciones, _ := out.resolver(out.catalogo()["OutputIntents"]).(pdfArray)
		if len(intenciones) != 1 {
			t.Fatalf("%s: %v", caso.nombre, intenciones)
		}
		it, _ := out.resolver(intenciones[0]).(pdfDict)
		st, _ := out.resolver(it["DestOutputProfile"]).(*pdfStream)
		b, err := out.datosDeFlujo(st)
		if err != nil || string(b[16:20]) != caso.componentes || it["S"] != pdfName("GTS_PDFA1") {
			t.Errorf("%s: %q %v %v", caso.nombre, b[16:20], it["S"], err)
		}
		recursos, _ := out.resolver(out.paginas[0].dict["Resources"]).(pdfDict)
		espacios, _ := out.resolver(recursos["ColorSpace"]).(pdfDict)
		var defecto []pdfName
		for _, k := range clavesOrdenadas(espacios) {
			if strings.HasPrefix(string(k), "Default") {
				defecto = append(defecto, k)
			}
		}
		if !slices.Equal(defecto, caso.porDefecto) {
			t.Errorf("%s: por defecto %v", caso.nombre, defecto)
		}
		if roto := out.resolver(espacios["C"]) == pdfName("DeviceRGB"); roto != strings.Contains(caso.nombre, "roto") {
			t.Errorf("%s: %v", caso.nombre, espacios["C"])
		}
	}
}

// El que ya era PDF/A conserva la suya, y si pinta con otras tintas lo dice aparte.
func TestArchivarConservaLaIntencionDeSalida(t *testing.T) {
	conDirectoriosFuentes(t)
	tintas, err := perfilDeCondicion(condicionesDeImprenta[0].clave)
	if err != nil {
		t.Fatal(err)
	}
	for _, caso := range []struct {
		perfil     []byte
		n          int
		s, dice    string
		contenido  string
		porDefecto string
	}{
		{tintas, 4, "GTS_PDFA1", "CMYK", "1 0 0 rg 0 0 5 5 re f", "DefaultRGB"},
		{tintas, 4, "GTS_PDFX", "RGB ", "1 0 0 rg 0 0 5 5 re f", ""},
		{tintas, 4, "GTS_PDFX", "CMYK", "1 0 0 0 k 0 0 5 5 re f", "DefaultRGB"},
	} {
		d := reabrir(t, pdfMinimo(t, "<< /Size 6 /Root 1 0 R >>", []string{
			"<< /Type /Catalog /Pages 2 0 R /OutputIntents [<< /Type /OutputIntent /S /" + caso.s + " /OutputConditionIdentifier (X) /DestOutputProfile 5 0 R >>] >>",
			"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 20 20] /Contents 4 0 R /Resources << >> >>",
			flujoPDF("", []byte(caso.contenido)), flujoPDF(fmt.Sprintf("/N %d", caso.n), caso.perfil),
		}))
		datos, err := PrepararArchivoPDF(d, OpcionesArchivo{})
		if err != nil {
			t.Fatal(err)
		}
		out := reabrir(t, datos)
		b, _ := out.perfilDeArchivo()
		if len(b) < 20 || string(b[16:20]) != caso.dice || caso.dice == "CMYK" && !bytes.Equal(b, caso.perfil) {
			t.Errorf("%s: %d octetos", caso.s, len(b))
		}
		recursos, _ := out.resolver(out.paginas[0].dict["Resources"]).(pdfDict)
		espacios, _ := out.resolver(recursos["ColorSpace"]).(pdfDict)
		if s := strings.Join(nombresOrdenados(espacios), " "); s != caso.porDefecto {
			t.Errorf("%s: por defecto %q", caso.s, s)
		}
	}
}

func nombresOrdenados(d pdfDict) []string {
	claves := clavesOrdenadas(d)
	out := make([]string, len(claves))
	for i, k := range claves {
		out[i] = string(k)
	}
	return out
}

// Una tinta plana se define igual en todo el documento, y una mezcla dice cómo es cada una.
func TestArchivarLasTintasPlanas(t *testing.T) {
	const (
		aRojo = "<< /FunctionType 2 /Domain [0 1] /C0 [1 1 1] /C1 [1 0 0] /N 1 >>"
		aAzul = "<< /FunctionType 2 /Domain [0 1] /C0 [1 1 1] /C1 [0 0 1] /N 1 >>"
	)
	mezcla := flujoPDF("/FunctionType 4 /Domain [0 1 0 1] /Range [0 1 0 1 0 1]", []byte("{ exch pop dup 1 exch sub exch pop dup 1 }"))
	out := copiaDeArchivo(t, "/A cs 1 scn 0 0 50 50 re f /B cs 1 scn 50 0 50 50 re f /M cs 1 1 scn 100 0 50 50 re f",
		"/ColorSpace << /A [/Separation /Rojo /DeviceRGB "+aRojo+"] /B [/Separation /Rojo /DeviceRGB "+aAzul+"] /M [/DeviceN [/Rojo /Lima] /DeviceRGB 5 0 R] >>", "", mezcla)
	recursos, _ := out.resolver(out.paginas[0].dict["Resources"]).(pdfDict)
	cs, _ := out.resolver(recursos["ColorSpace"]).(pdfDict)
	a, _ := out.resolver(cs["A"]).(pdfArray)
	b, _ := out.resolver(cs["B"]).(pdfArray)
	m, _ := out.resolver(cs["M"]).(pdfArray)
	if a[0] != pdfName("Separation") || b[0] != pdfName("DeviceN") || len(b) != 5 || len(m) != 5 {
		t.Fatalf("A %v, B %v, M %v", a, b, m)
	}
	atributos, _ := out.resolver(m[4]).(pdfDict)
	if s := strings.Join(nombresOrdenados(out.resolver(atributos["Colorants"]).(pdfDict)), " "); s != "Lima Rojo" {
		t.Errorf("la mezcla dice cómo son %q", s)
	}
	im, err := out.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if c := im.RGBAAt(25, 175); c.R < 200 || c.B > 50 {
		t.Errorf("la primera se ve %v", c)
	}
	if c := im.RGBAAt(75, 175); c.B < 200 || c.R > 50 {
		t.Errorf("la definida de otra manera se ve %v", c)
	}
}

// Lo que no tiene arreglo sin cambiar el documento se dice, y no se declara PDF/A.
func TestArchivarSeNiega(t *testing.T) {
	conDirectoriosFuentes(t)
	for motivo, caso := range map[string][2]string{
		"nombre de más de 127 letras":          {"", "/ExtGState << /" + strings.Repeat("x", 128) + " << >> >>"},
		"texto de más de 32 767":               {"BT (" + strings.Repeat("x", 32768) + ") Tj ET", ""},
		"anida demasiados estados":             {strings.Repeat("q ", 29) + strings.Repeat("Q ", 29), ""},
		"mezcla más de 32 tintas":              {"", "/ColorSpace << /M [/DeviceN [" + strings.Repeat("/a ", 33) + "] /DeviceRGB << /FunctionType 2 /Domain [0 1] /N 1 >>] >>"},
		"no dice qué color es la tinta «Lima»": {"", "/ColorSpace << /M [/DeviceN [/Lima] /DeviceRGB /Nada] >>"},
	} {
		_, err := PrepararArchivoPDF(reabrir(t, pdfDe200(t, caso[0], caso[1], "")), OpcionesArchivo{})
		if err == nil || !strings.Contains(err.Error(), motivo) {
			t.Errorf("%s: %v", motivo, err)
		}
	}
	// Justo en el límite, sí.
	for _, caso := range [][2]string{
		{"", "/ExtGState << /" + strings.Repeat("x", 127) + " << >> >>"},
		{"BT (" + strings.Repeat("x", 32767) + ") Tj ET " + strings.Repeat("q ", 28) + strings.Repeat("Q ", 28), ""},
	} {
		if _, err := PrepararArchivoPDF(reabrir(t, pdfDe200(t, caso[0], caso[1], "")), OpcionesArchivo{}); err != nil {
			t.Error(err)
		}
	}
}

// Lo que va suelto en un diccionario y la norma no admite tampoco viaja.
func TestArchivarLosDiccionarios(t *testing.T) {
	out := copiaDeArchivo(t, "/G gs /I Do", "/ExtGState << /G << /Type /ExtGState /ca 0.5 /TR /Identity /HT /Default /BM [/Rara /Multiply] /RI /Mia >> /H << /BM /Rara /SMask << /S /Luminosity /G 6 0 R /TR /Identity >> >> /I << /BM /Multiply /RI /Perceptual >> /J << /BM [/Rara] >> >> /XObject << /I 5 0 R /X 6 0 R >>",
		"/CropBox [0 0 2 2] /TrimBox [0 0 50 50] /PresSteps << >> /Grande 99999999999",
		flujoPDF("/Type /XObject /Subtype /Image /Width 1 /Height 1 /BitsPerComponent 8 /ColorSpace /DeviceGray /Interpolate true /Intent /Mia /OPI << >> /Alternates []", []byte("x")),
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 9 9] /PS (x) /Subtype2 /PS /Ref << >> /OPI << >>", []byte("0 0 5 5 re f")))
	pag := out.paginas[0].dict
	recursos, _ := out.resolver(pag["Resources"]).(pdfDict)
	gs, _ := out.resolver(recursos["ExtGState"]).(pdfDict)
	g, _ := out.resolver(gs["G"]).(pdfDict)
	if s := strings.Join(nombresOrdenados(g), " "); s != "BM Type ca" || g["BM"] != pdfName("Multiply") {
		t.Errorf("el estado queda %v", g)
	}
	if i, _ := out.resolver(gs["I"]).(pdfDict); i["BM"] != pdfName("Multiply") || i["RI"] != pdfName("Perceptual") {
		t.Errorf("el que sí vale queda %v", i)
	}
	h, _ := out.resolver(gs["H"]).(pdfDict)
	mascara, _ := out.resolver(h["SMask"]).(pdfDict)
	j, _ := out.resolver(gs["J"]).(pdfDict)
	if h["BM"] != pdfName("Normal") || j["BM"] != pdfName("Normal") || mascara["TR"] == nil {
		t.Errorf("el de la máscara queda %v, %v", h, mascara)
	}
	xo, _ := out.resolver(recursos["XObject"]).(pdfDict)
	for k, sobran := range map[pdfName][]pdfName{"I": {"Interpolate", "Intent", "OPI", "Alternates"}, "X": {"PS", "Subtype2", "Ref", "OPI"}} {
		st, _ := out.resolver(xo[k]).(*pdfStream)
		for _, s := range sobran {
			if st.Dict[s] != nil {
				t.Errorf("%s lleva %s", k, s)
			}
		}
	}
	if pag["CropBox"] != nil || pag["TrimBox"] == nil || pag["PresSteps"] != nil {
		t.Errorf("la página queda %v", pag)
	}
}
