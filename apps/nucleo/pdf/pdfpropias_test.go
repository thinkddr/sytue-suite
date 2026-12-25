// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Con una escrita como atributo, otra con el nombre en cifras y una de PDF/X, que no es de nadie.
var xmpConPropias = strings.Replace(xmpDePrueba, "<rdf:Description rdf:about=\"uuid:7\" xmlns:casa",
	`<rdf:Description rdf:about="uuid:7" xmlns:x1="`+espacioPDFX+`" x1:Company="ACME"><x1:Formↂ0020fields>7</x1:Formↂ0020fields>`+
		`<x1:ↂD83DↂDE00>cara</x1:ↂD83DↂDE00><x1:GTS_PDFXVersion>PDF/X-4</x1:GTS_PDFXVersion></rdf:Description>`+
		"\n<rdf:Description rdf:about=\"uuid:7\" xmlns:casa", 1)

const infoConPropias = "/Title (Viejo) /Company (Sytue) /Copias 3 /Revisado true /Clase /Interna /Lista [1 2] /Comments () /GTS_PDFXVersion (PDF/X-4) /Trapped /False / (nada)"

func lasPropias(d *PDFDoc) string {
	var b strings.Builder
	for _, p := range d.Huella().Propias {
		fmt.Fprintf(&b, "%s=%s;", p.Nombre, p.Valor)
	}
	return b.String()
}

// Se leen del /Info y, lo que no diga, del XMP.
func TestLasPropiedadesPersonalizadas(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConXMP(t, xmpConPropias, infoConPropias))
	if got := lasPropias(d); got != "Clase=Interna;Comments=;Company=Sytue;Copias=3;Form fields=7;Revisado=true;😀=cara;" {
		t.Errorf("se leen %s", got)
	}
	if got := lasPropias(reabrir(t, pdfConXMP(t, xmpDePrueba, "/Title (Viejo)"))); got != "" {
		t.Errorf("sin ninguna, %s", got)
	}
	var muchas strings.Builder
	for i := range maxPropias + 1 {
		fmt.Fprintf(&muchas, "/P%04d (%s) ", i, strings.Repeat("ñ", maxLargoMetadato+1))
	}
	propias := reabrir(t, pdfConXMP(t, xmpDePrueba, muchas.String())).Huella().Propias
	if len(propias) != maxPropias || propias[0].Nombre != "P0000" || len([]rune(propias[0].Valor)) != maxLargoMetadato {
		t.Errorf("se enseñan %d, con %d letras", len(propias), len([]rune(propias[0].Valor)))
	}
}

// Las que se cambian quedan en los dos sitios; las demás, como estaban.
func TestCambiarPropiedadesPersonalizadas(t *testing.T) {
	t.Parallel()
	d, viejo := editado(t, pdfConXMP(t, xmpConPropias, infoConPropias), Metadatos{Propias: []Propiedad{
		{Nombre: "Company", Valor: "Otra & cía"},
		{Nombre: "Form fields"},
		{Nombre: "Clase"},
		{Nombre: " Nº de expediente ", Valor: "X-14"},
		{Nombre: "1º", Valor: "a"},
		{Nombre: "P-2.b", Valor: "c"},
		{Nombre: "expediente", Valor: "9"},
	}})
	if viejo {
		t.Error("dice que el XMP no ha cambiado")
	}
	if got := lasPropias(d); got != "1º=a;Comments=;Company=Otra & cía;Copias=3;expediente=9;Nº de expediente=X-14;P-2.b=c;Revisado=true;😀=cara;" {
		t.Errorf("quedan %s", got)
	}
	x, _, err := d.xmp()
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(x.propias()); got != "map[1º:a Company:Otra & cía Nº de expediente:X-14 P-2.b:c expediente:9 😀:cara]" {
		t.Errorf("en el XMP, %s", got)
	}
	for _, s := range []string{"<pdfx:Nↂ00BAↂ0020deↂ0020expediente>X-14<", "<pdfx:ↂ0031ↂ00BA>a<", "<pdfx:P-2.b>c<", "<x1:GTS_PDFXVersion>PDF/X-4<", "<casa:expediente>X-14<"} {
		if !strings.Contains(string(x.datos), s) {
			t.Errorf("falta %s en\n%s", s, x.datos)
		}
	}
	info, _ := d.resolver(d.trailer["Info"]).(pdfDict)
	if textoDeObjeto(d, info["Title"]) != "Viejo" || info["GTS_PDFXVersion"] == nil || info["Lista"] == nil || info["😀"] != nil {
		t.Errorf("el /Info es %v", info)
	}

	if ref, _ := d.trailer["Info"].(pdfRef); d.trailer["Size"] != int64(ref.Num+1) {
		t.Errorf("con el /Info en el %d, /Size %v", ref.Num, d.trailer["Size"])
	}

	// Sin ninguna personalizada, el XMP no dice nada de ellas.
	d, _ = editado(t, pdfConXMP(t, xmpDePrueba, ""), Metadatos{Palabras: new("nuevas")})
	if x, _, _ := d.xmp(); strings.Contains(string(x.datos), "pdfx") {
		t.Errorf("sobra el espacio de nombres:\n%s", x.datos)
	}
}

// Uno con el índice roto se reescribe, sin su XMP: lo que solo decía él pasa al /Info.
func TestCambiarLasPropiedadesDeUnoReparado(t *testing.T) {
	t.Parallel()
	roto := bytes.Replace(pdfConXMP(t, xmpConPropias, "/Title () /Author (Ana) /Company (Sytue) /Copias 3"), []byte("startxref\n"), []byte("startxref\n9"), 1)
	if !reabrir(t, roto).seReescribeAlAnexar() {
		t.Fatal("no hacía falta repararlo")
	}
	d, _ := editado(t, roto, Metadatos{Propias: []Propiedad{{Nombre: "Form fields"}, {Nombre: "Nueva", Valor: "1"}}})
	h := d.Huella()
	if h.Titulo != "Viejo & usado" || h.Autor != "Ana" || h.Palabras != "uno, dos" || h.Productor != productorSytue || lasPropias(d) != "Company=Sytue;Copias=3;Nueva=1;😀=cara;" {
		t.Errorf("queda %+v", h)
	}
	if info, _ := d.resolver(d.trailer["Info"]).(pdfDict); info["Copias"] != int64(3) {
		t.Errorf("el número es %T", info["Copias"])
	}
}

func TestLosNombresDePropiedadQueNoValen(t *testing.T) {
	t.Parallel()
	largo := strings.Repeat("a", maxNombrePropia+1)
	// Una de un XMP ajeno empieza por un espacio.
	xmp := strings.Replace(xmpConPropias, "<x1:Form", "<x1:ↂ0020Exp>e</x1:ↂ0020Exp><x1:Form", 1)
	d := reabrir(t, pdfConXMP(t, xmp, infoConPropias+" /"+largo+" ()"))
	for _, c := range []struct {
		dice    string
		cambios []Propiedad
		vale    bool
	}{
		{"vacío", []Propiedad{{Nombre: " ", Valor: "x"}}, false},
		{"uno de la norma", []Propiedad{{Nombre: "Title", Valor: "x"}}, false},
		{"uno de PDF/X", []Propiedad{{Nombre: "GTS_PDFXVersion"}}, false},
		{"repetido", []Propiedad{{Nombre: "a", Valor: "x"}, {Nombre: "a ", Valor: "y"}}, false},
		{"largo", []Propiedad{{Nombre: largo + "b", Valor: "x"}}, false},
		{"justo", []Propiedad{{Nombre: largo[1:], Valor: "x"}}, true},
		{"uno largo que ya está", []Propiedad{{Nombre: largo, Valor: "x"}}, true},
		{"parecido a uno de la norma", []Propiedad{{Nombre: "title", Valor: "x"}}, true},
	} {
		_, _, err := EditarMetadatosPDF(d, Metadatos{Propias: c.cambios})
		if c.vale != (err == nil) || !c.vale && !errors.Is(err, errNombreDePropia) {
			t.Errorf("%s: %v", c.dice, err)
		}
	}
	sin, _ := editado(t, d.buf, Metadatos{Propias: []Propiedad{{Nombre: " Exp"}}})
	if antes, queda := lasPropias(d), lasPropias(sin); !strings.Contains(antes, " Exp=e;") || strings.Contains(queda, "Exp") {
		t.Errorf("de %s queda %s", antes, queda)
	}
	var malo *InputError
	if _, _, err := EditarMetadatosPDF(d, Metadatos{Propias: make([]Propiedad, maxPropias+1)}); !errors.As(err, &malo) {
		t.Errorf("demasiadas: %v", err)
	}
}

// Una propiedad que la norma no conoce tiene que venir descrita en el XMP de un PDF/A-1, 2 o 3:
// solo va en el /Info. En un PDF/A-4 es al revés, que no admite /Info.
func TestLasPersonalizadasDeUnPDFA(t *testing.T) {
	t.Parallel()
	for parte, enXMP := range map[string]bool{"1": false, "2": false, "3": false, "4": true} {
		cuerpo := metadatosPDFA(parte)
		cuerpo = cuerpo[strings.Index(cuerpo, "stream\n")+7 : strings.LastIndex(cuerpo, "\nendstream")]
		cuerpo = strings.Replace(cuerpo, "</rdf:RDF>", `<rdf:Description rdf:about="" xmlns:pdfx="`+espacioPDFX+`"><pdfx:Vieja>1</pdfx:Vieja></rdf:Description></rdf:RDF>`, 1)
		if parte == "4" {
			cuerpo = strings.Replace(cuerpo, "<pdfaid:conformance>B</pdfaid:conformance>", "<pdfaid:rev>2020</pdfaid:rev>", 1)
		}
		d := docParaCompactar(t, `/Metadata 16 0 R`, flujoDePrueba("/Type /Metadata /Subtype /XML", cuerpo))
		if len(d.Huella().Propias) != 1 {
			t.Fatalf("PDF/A-%s: %+v", parte, d.Huella())
		}
		sale, _, err := EditarMetadatosPDF(d, Metadatos{Autor: new("Ana"), Asunto: new("Cuentas"), Propias: []Propiedad{{Nombre: "Vieja", Valor: "2"}, {Nombre: "Nueva", Valor: "3"}}})
		if err != nil {
			t.Fatal(err)
		}
		d = reabrir(t, sale)
		quiero := "map[Vieja:2]"
		if enXMP {
			quiero = "map[Nueva:3 Vieja:2]"
		}
		// Tal cual, y después de reescribirlo.
		for i, d := range []*PDFDoc{d, reabrir(t, mustComprimir(t, d))} {
			x, _, err := d.xmp()
			if err != nil || d.DeclaraPDFA() == "" {
				t.Fatalf("PDF/A-%s, %d: %v %q", parte, i, err, d.DeclaraPDFA())
			}
			if i == 1 && !enXMP {
				quiero = "map[]" // el XMP es nuevo, y tampoco la describe
			}
			h, info := d.Huella(), d.trailer["Info"]
			if lasPropias(d) != "Nueva=3;Vieja=2;" || fmt.Sprint(x.propias()) != quiero || h.Autor != "Ana" || (info == nil) != enXMP {
				t.Errorf("PDF/A-%s, %d: %+v, /Info %v, en el XMP %v", parte, i, h, info, x.propias())
			}
			if x.texto(xmpAutor) != "Ana" || x.texto(xmpAsunto) != "Cuentas" || x.texto(xmpProductor) != productorSytue {
				t.Errorf("PDF/A-%s, %d: el XMP dice\n%s", parte, i, x.datos)
			}
		}
	}
	// El que ya las llevaba en el /Info las cambia ahí.
	const cuatro = `<rdf:Description xmlns:pdfaid="http://www.aiim.org/pdfa/ns/id/"><pdfaid:part>4</pdfaid:part></rdf:Description>`
	for info, conInfo := range map[string]bool{"/ModDate (D:20200101)": false, "/Title (Uno)": true, "/ModDate (D:2020)": true} {
		cuerpo := strings.Replace(xmpDePrueba, "</rdf:RDF>", cuatro+"</rdf:RDF>", 1)
		if info == "/ModDate (D:2020)" { // en uno que no se entiende no se puede poner
			cuerpo = strings.Replace(xmpDePrueba, "</rdf:RDF>", cuatro, 1)
		}
		d := reabrir(t, pdfConXMP(t, cuerpo, info))
		antes := d.trailer["Info"]
		sale, _, err := EditarMetadatosPDF(d, Metadatos{Titulo: new("Dos")})
		if err != nil {
			t.Fatal(err)
		}
		if d = reabrir(t, sale); d.Huella().Titulo != "Dos" || (d.trailer["Info"] != antes) != conInfo {
			t.Errorf("con %s: %q, /Info %v", info, d.Huella().Titulo, d.trailer["Info"])
		}
	}
}

// La copia de archivo lleva las propiedades que alguien corrigió, y manda lo que se pide al hacerla.
func TestLaCopiaDeArchivoLlevaLoCorregido(t *testing.T) {
	t.Parallel()
	d, _ := editado(t, pdfConXMP(t, xmpDePrueba, "/Title (Viejo) /Company (Sytue)"), Metadatos{Autor: new("Ana")})
	for _, c := range []struct {
		pide                  OpcionesArchivo
		titulo, autor, propia string
	}{
		{OpcionesArchivo{}, "Viejo", "Ana", "Company=Sytue;"},
		{OpcionesArchivo{Titulo: "Otro", Autor: "Eva"}, "Otro", "Eva", "Company=Sytue;"},
	} {
		sale, err := PrepararArchivoPDF(d, c.pide)
		if err != nil {
			t.Fatal(err)
		}
		n := reabrir(t, sale)
		x, _, err := n.xmp()
		if err != nil {
			t.Fatal(err)
		}
		h := n.Huella()
		if h.Titulo != c.titulo || h.Autor != c.autor || lasPropias(n) != c.propia || h.Palabras != "uno, dos" || n.DeclaraPDFA() != "2b" {
			t.Errorf("%+v: queda %+v, %s", c.pide, h, n.DeclaraPDFA())
		}
		if x.texto(xmpAutor) != c.autor || x.texto(xmpTitulo) != c.titulo || x.texto(xmpPalabras) != h.Palabras || bytes.Contains(x.datos, []byte("0001-01-01")) {
			t.Errorf("%+v: el XMP dice\n%s", c.pide, x.datos)
		}
	}
	// Si no las corrigió nadie, solo el título.
	sale, err := PrepararArchivoPDF(reabrir(t, pdfConXMP(t, xmpDePrueba, "/Title (Viejo) /Author (Ana) /Company (Sytue)")), OpcionesArchivo{})
	if err != nil {
		t.Fatal(err)
	}
	if h := reabrir(t, sale).Huella(); h.Titulo != "Viejo" || h.Autor != "" || len(h.Propias) > 0 {
		t.Errorf("sin corregir queda %+v", h)
	}
}

// Cambiarlas después de firmar se dice, estén donde estén.
func TestLasPersonalizadasSeFirman(t *testing.T) {
	t.Parallel()
	e := nuevoEscenario(t)
	id := e.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	firmado := firmarPara(t, reabrir(t, pdfConXMP(t, xmpConPropias, "/Title (Viejo) /Company (Sytue) /Comments ()")), id, e.sello(t, time.Now()))
	n := reabrir(t, firmado).maxObjeto() + 1
	for _, c := range []struct{ info, quiero string }{
		{"/Title (Viejo) /Company (Sytue)", VeredictoValida},
		{"/Title (Viejo) /Company (ACME) /Otra ()", VeredictoValida}, // lo que ya decía el XMP
		{"/Title (Viejo) /Company (Otra)", VeredictoModificada},
		{"/Title (Viejo) /Company (Sytue) /Expediente (7)", VeredictoModificada},
		{"/Title (Viejo) /Company (Sytue) /Comments (Aprobado)", VeredictoModificada},
	} {
		pdf := anexarRevision(t, firmado, n, "<< "+c.info+" >>", fmt.Sprintf("/Info %d 0 R", n))
		if f := unaFirma(t, verificar(t, pdf, e.opciones(time.Now()))); f.Veredicto != c.quiero {
			t.Errorf("%s: %s %v, quería %s", c.info, f.Veredicto, f.Motivos, c.quiero)
		}
	}
	otro := strings.Replace(xmpConPropias, `x1:Company="ACME"`, `x1:Company="Otra"`, 1)
	pdf := anexarRevision(t, firmado, 4, fmt.Sprintf("<< /Type /Metadata /Subtype /XML /Length %d >>\nstream\n%s\nendstream", len(otro), otro))
	if f := unaFirma(t, verificar(t, pdf, e.opciones(time.Now()))); f.Veredicto != VeredictoModificada {
		t.Errorf("solo en el XMP: %s %v", f.Veredicto, f.Motivos)
	}
}
