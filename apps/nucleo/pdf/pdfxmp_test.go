// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

// Los prefijos no son los de costumbre, hay propiedades escritas como atributo y como elemento,
// y un esquema de la casa que no se toca.
const xmpDePrueba = `<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
<rdf:Description rdf:about="uuid:7" xmlns:xap="http://ns.adobe.com/xap/1.0/" xmlns:p="http://ns.adobe.com/pdf/1.3/"
  xap:ModifyDate='2001-01-01T00:00:00Z' p:Keywords="uno, dos" xap:CreatorTool="Writer > 7" p:Producer="Otro"/>
<rdf:Description rdf:about="uuid:7" xmlns:d="http://purl.org/dc/elements/1.1/">
<d:title><rdf:Alt><rdf:li xml:lang="x-default">Viejo &amp; usado</rdf:li><rdf:li xml:lang="es">Viejo &amp; usado</rdf:li><rdf:li xml:lang="fr">Ancien</rdf:li></rdf:Alt></d:title>
<d:creator><rdf:Seq><rdf:li>Ana</rdf:li><rdf:li>Luis</rdf:li></rdf:Seq></d:creator>
<d:subject><rdf:Bag><rdf:li>uno</rdf:li><rdf:li>dos</rdf:li></rdf:Bag></d:subject>
</rdf:Description>
<rdf:Description rdf:about="uuid:7" xmlns:casa="urn:casa"><casa:expediente>X-14</casa:expediente></rdf:Description>
</rdf:RDF></x:xmpmeta>
<?xpacket end="w"?>`

func pdfConXMP(t *testing.T, xmp, info string) []byte {
	t.Helper()
	return pdfMinimo(t, "<< /Size 6 /Root 1 0 R /Info 5 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /Metadata 4 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] >>",
		fmt.Sprintf("<< /Type /Metadata /Subtype /XML /Length %d >>\nstream\n%s\nendstream", len(xmp), xmp),
		"<< " + info + " >>",
	})
}

func editado(t *testing.T, datos []byte, m Metadatos) (doc *PDFDoc, xmpViejo bool) {
	t.Helper()
	doc, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	sale, xmpViejo, err := EditarMetadatosPDF(doc, m)
	if err != nil {
		t.Fatal(err)
	}
	if doc, err = LeerPDF(sale); err != nil {
		t.Fatal(err)
	}
	return doc, xmpViejo
}

func TestLasPropiedadesCambianTambienEnElXMP(t *testing.T) {
	t.Parallel()
	doc, viejo := editado(t, pdfConXMP(t, xmpDePrueba, "/Title (Viejo)"), Metadatos{
		Titulo: new("Nuevo <1>"), Autor: new("Eva & cía"), Palabras: new("tres; cuatro"),
	})
	if viejo {
		t.Error("dice que el XMP no ha cambiado")
	}
	x, num, err := doc.xmp()
	if err != nil {
		t.Fatal(err)
	}
	info, _ := doc.resolver(doc.trailer["Info"]).(pdfDict)
	fecha, _ := info["ModDate"].(pdfString)
	enXMP, err := time.Parse(time.RFC3339, x.texto(xml.Name{Space: espacioXMP, Local: "ModifyDate"}))
	if err != nil || fechaPDF(enXMP) != string(fecha) {
		t.Errorf("la fecha es %v en el XMP y %s en el /Info", enXMP, fecha)
	}
	quiero := []textoXMP{{"x-default", "Nuevo <1>"}, {"fr", "Ancien"}}
	if got := x.textos(xmpTitulo); fmt.Sprint(got) != fmt.Sprint(quiero) {
		t.Errorf("títulos %q; quería %q", got, quiero)
	}
	if got := x.textos(xmpAutor); len(got) != 1 || got[0].texto != "Eva & cía" {
		t.Errorf("autores %q", got)
	}
	if got := x.texto(xmpPalabras) + "|" + x.texto(xmpTemas); got != "tres; cuatro|tres; cuatro" {
		t.Errorf("palabras %q", got)
	}
	for _, s := range []string{`xap:CreatorTool="Writer > 7"`, "<casa:expediente>X-14</casa:expediente>", `rdf:about="uuid:7" xmlns:dc=`, `<?xpacket end="w"?>`} {
		if !strings.Contains(string(x.datos), s) {
			t.Errorf("se pierde %s", s)
		}
	}
	for _, s := range []string{"Viejo", "Luis", "Otro", "2001", "dos"} {
		if strings.Contains(string(x.datos), s) {
			t.Errorf("queda lo de antes, %q:\n%s", s, x.datos)
		}
	}
	if st, _ := doc.resolver(pdfRef{Num: num}).(*pdfStream); st == nil || st.Dict["Filter"] != nil {
		t.Error("el XMP va comprimido, y PDF/A-1 no lo admite")
	}
}

// Lo que no se pide se queda, y vaciar un campo lo quita de los dos sitios.
func TestVaciarUnaPropiedadLaQuitaDelXMP(t *testing.T) {
	t.Parallel()
	doc, _ := editado(t, pdfConXMP(t, xmpDePrueba, "/Author (Ana)"), Metadatos{Autor: new("")})
	h := doc.Huella()
	if h.Autor != "" || h.Titulo != "Viejo & usado" || h.Palabras != "uno, dos" {
		t.Errorf("quedan %+v", h)
	}
}

// Corregir muchas veces no acumula nodos vacíos.
func TestCorregirVariasVecesNoEngordaElXMP(t *testing.T) {
	t.Parallel()
	x, err := leerXMP([]byte(xmpDePrueba))
	if err != nil {
		t.Fatal(err)
	}
	m, largo := Metadatos{Titulo: new("Uno"), Autor: new("Dos"), Asunto: new("Tres"), Palabras: new("Cuatro")}, 0
	for i := range 5 {
		datos := x.con(m, time.Unix(int64(i), 0))
		if i > 0 && len(datos) != largo {
			t.Fatalf("a la %d pasa de %d a %d bytes:\n%s", i+1, largo, len(datos), datos)
		}
		largo = len(datos)
		if x, err = leerXMP(datos); err != nil {
			t.Fatal(err)
		}
	}
}

// Las propiedades que el /Info no trae se leen del XMP; las que trae mandan.
func TestLasPropiedadesSeLeenDelXMP(t *testing.T) {
	t.Parallel()
	casos := map[string]string{"UTF-8": xmpDePrueba, "UTF-8 con marca": "\uFEFF" + xmpDePrueba}
	for marca, texto := range map[string]string{"": xmpDePrueba, "con marca": "\uFEFF" + xmpDePrueba} {
		for orden, o := range map[string]binary.AppendByteOrder{"BE": binary.BigEndian, "LE": binary.LittleEndian} {
			var de16, de32 []byte
			for _, u := range utf16.Encode([]rune(texto)) {
				de16 = o.AppendUint16(de16, u)
			}
			for _, c := range texto {
				de32 = o.AppendUint32(de32, uint32(c)) //nolint:gosec // G115: un carácter no es negativo
			}
			casos["UTF-16"+orden+" "+marca], casos["UTF-32"+orden+" "+marca] = string(de16), string(de32)
		}
	}
	for nombre, xmp := range casos {
		doc, err := LeerPDF(pdfConXMP(t, xmp, "/Title (Del Info)"))
		if err != nil {
			t.Fatal(err)
		}
		if h := doc.Huella(); h.Titulo != "Del Info" || h.Autor != "Ana; Luis" || h.Palabras != "uno, dos" {
			t.Errorf("%s: %+v", nombre, h)
		}
	}
	doc, err := LeerPDF(pdfConXMP(t, `<r:RDF xmlns:r="`+espacioRDF+`"><r:Description xmlns:dc="`+espacioDC+`"><dc:description>Cuentas</dc:description><dc:subject><r:Bag><r:li>uno</r:li><r:li>dos</r:li></r:Bag></dc:subject></r:Description></r:RDF>`, ""))
	if err != nil {
		t.Fatal(err)
	}
	if h := doc.Huella(); h.Asunto != "Cuentas" || h.Palabras != "uno; dos" {
		t.Errorf("asunto y temas: %+v", h)
	}
}

// Acrobat escribe un RDF sin nada dentro, y ahí también cabe.
func TestUnXMPVacioTambienCambia(t *testing.T) {
	t.Parallel()
	for _, final := range []string{`/>`, "\n />", `></r:RDF>`} {
		doc, viejo := editado(t, pdfConXMP(t, `<x:xmpmeta xmlns:x="adobe:ns:meta/"><r:RDF xmlns:r="`+espacioRDF+`"`+final+`</x:xmpmeta>`, ""), Metadatos{Titulo: new("Nuevo")})
		x, _, err := doc.xmp()
		if err != nil || viejo || x.texto(xmpTitulo) != "Nuevo" {
			t.Errorf("con %q: viejo %v, %v", final, viejo, err)
		}
	}
}

// Un XMP que no se entiende se deja como está, y se dice.
func TestUnXMPIlegibleSeDejaYSeDice(t *testing.T) {
	t.Parallel()
	for nombre, xmp := range map[string]string{
		"cortado":   xmpDePrueba[:len(xmpDePrueba)/2],
		"sin RDF":   "<x/>",
		"otro RDF":  `<RDF xmlns="urn:otro"><a/></RDF>`,
		"otra cosa": "%PDF",
	} {
		doc, viejo := editado(t, pdfConXMP(t, xmp, "/Title (Viejo)"), Metadatos{Titulo: new("Nuevo")})
		st, _ := doc.resolver(pdfRef{Num: 4}).(*pdfStream)
		if datos, _ := doc.datosDeFlujo(st); !viejo || string(datos) != xmp {
			t.Errorf("%s: dice que cambió (%v) o lo cambia: %q", nombre, !viejo, datos)
		}
		if doc.Huella().Titulo != "Nuevo" {
			t.Errorf("%s: no cambia el /Info", nombre)
		}
	}
	if _, viejo := editado(t, pdfConContenido(t, "", ""), Metadatos{Titulo: new("Nuevo")}); viejo {
		t.Error("sin XMP, dice que hay uno viejo")
	}
}

// Las maneras de escribir lo mismo que deja el XMP.
func TestLasFormasDelXMP(t *testing.T) {
	t.Parallel()
	cambiado := func(dentro, sobre string, m Metadatos) (antes, despues *paqueteXMP) {
		antes, err := leerXMP([]byte(`<r:RDF xmlns:r="` + espacioRDF + `"><r:Description ` + sobre + ` xmlns:dc="` + espacioDC + `">` + dentro + `</r:Description></r:RDF>`))
		if err != nil {
			t.Fatal(err)
		}
		if despues, err = leerXMP(antes.con(m, time.Unix(0, 0))); err != nil {
			t.Fatal(err)
		}
		return antes, despues
	}
	titulo := func(li string) string { return "<dc:title><r:Alt>" + li + "</r:Alt></dc:title>" }

	a, d := cambiado(titulo(`<r:li xml:lang="es">Uno</r:li><r:li xml:lang="x-default">Dos</r:li>`), `about="uuid:9"`, Metadatos{Titulo: new(""), Palabras: new("a; b, c")})
	if got := a.texto(xmpTitulo); got != "Dos" {
		t.Errorf("manda x-default: %q", got)
	}
	if d.textos(xmpTitulo) != nil || d.textos(xmpTemas) != nil || d.sobre != "uuid:9" {
		t.Errorf("título %q, temas %q, de %q", d.textos(xmpTitulo), d.textos(xmpTemas), d.sobre)
	}
	for _, fecha := range []string{"ModifyDate", "MetadataDate"} {
		if got := d.texto(xml.Name{Space: espacioXMP, Local: fecha}); got != "1970-01-01T00:00:00Z" {
			t.Errorf("%s: %q", fecha, got)
		}
	}
	a, d = cambiado(titulo(`<r:li xml:lang="es">Uno</r:li><r:li xml:lang="fr">Un</r:li>`)+"<dc:subject>x</dc:subject>", `r:about=""`, Metadatos{Palabras: new("a; b, c")})
	if got := a.texto(xmpTitulo); got != "Uno" {
		t.Errorf("sin x-default, el primero: %q", got)
	}
	if got := d.textos(xmpTemas); len(got) != 3 {
		t.Errorf("temas %q", got)
	}

	// Con dos RDF, que no debería haber, manda el primero y sale bien escrito.
	dos, err := leerXMP([]byte(`<x><r:RDF xmlns:r="` + espacioRDF + `"/><r:RDF xmlns:r="` + espacioRDF + `"></r:RDF></x>`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := leerXMP(dos.con(Metadatos{Titulo: new("Nuevo")}, time.Unix(0, 0))); err != nil {
		t.Error(err)
	}
}

// Con otra generación, el objeto anexado no sería el suyo.
func TestElXMPDeOtraGeneracionNoSeCambia(t *testing.T) {
	t.Parallel()
	datos := bytes.Replace(pdfConXMP(t, xmpDePrueba, ""), []byte("\n4 0 obj"), []byte("\n4 1 obj"), 1)
	doc, viejo := editado(t, datos, Metadatos{Titulo: new("Nuevo")})
	if x, _, err := doc.xmp(); err != nil || !viejo || x.texto(xmpTitulo) != "Viejo & usado" {
		t.Errorf("viejo %v, %v", viejo, err)
	}
}

// Lo que se escribe se vuelve a leer con los valores nuevos, venga lo que venga.
func FuzzXMP(f *testing.F) {
	f.Add(xmpDePrueba, "Título")
	f.Add(`<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><a/></rdf:RDF><b><c/></b>`, "")
	f.Add(`<r:RDF xmlns:r="http://www.w3.org/1999/02/22-rdf-syntax-ns#"/>`, "x")
	f.Add(`<r:RDF xmlns:r="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><r:Description><x xmlns="http://purl.org/dc/elements/1.1/"><title/></x></r:Description></r:RDF>`, "a]]>b")
	f.Fuzz(func(t *testing.T, xmp, valor string) {
		x, err := leerXMP([]byte(xmp))
		if err != nil {
			return
		}
		datos := x.con(Metadatos{Titulo: &valor, Autor: &valor, Asunto: &valor, Palabras: &valor}, time.Unix(0, 0))
		y, err := leerXMP(datos)
		if err != nil {
			t.Fatalf("no se vuelve a leer: %v\n%s", err, datos)
		}
		quiero := strings.TrimSpace(strings.ToValidUTF8(recortarMetadato(valor), "\uFFFD"))
		if y.texto(xmpTitulo) != quiero || y.texto(xmpAutor) != quiero || y.texto(xmpAsunto) != quiero || y.texto(xmpPalabras) != quiero {
			t.Fatalf("quería %q en\n%s", quiero, datos)
		}
	})
}

// Las propiedades de un documento firmado: cambiarlas se cuenta como cambio, esté donde esté
// lo nuevo, y sobre una certificación se pregunta antes. Lo que un programa pone suyo al
// guardar —fechas, productor, otro XMP que dice lo mismo— no.
func TestLasPropiedadesSeFirman(t *testing.T) {
	t.Parallel()
	e := nuevoEscenario(t)
	id := e.firmantes.emitir(t, "Ana", time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour))
	xmp := func(dentro string) string {
		s := `<r:RDF xmlns:r="` + espacioRDF + `"><r:Description r:about="" xmlns:dc="` + espacioDC + `" xmlns:pdf="` + espacioPDF + `">` + dentro + `</r:Description></r:RDF>`
		return fmt.Sprintf("<< /Type /Metadata /Subtype /XML /Length %d >>\nstream\n%s\nendstream", len(s), s)
	}
	// El asunto ya no decía lo mismo en los dos sitios cuando se firmó.
	const delXMP = `<dc:creator><r:Seq><r:li>Ana</r:li></r:Seq></dc:creator><dc:description>Dos</dc:description>`
	base := pdfConXMP(t, "", "/Title (Viejo) /Creator (Writer) /Subject (Uno)")
	base = anexarRevision(t, base, 4, xmp(delXMP))
	for p := range 4 {
		firmado := firmarPara(t, reabrir(t, base), id, e.sello(t, time.Now()), func(o *OpcionesFirma) {
			if p > 0 {
				o.Bloquear, o.permisos = true, p
			}
		})
		sano, roto := VeredictoValida, VeredictoModificada
		if p > 0 {
			roto = VeredictoInvalida
		}
		d := reabrir(t, firmado)
		n := d.maxObjeto() + 1
		otroInfo := func(cuerpo string) []byte {
			return anexarRevision(t, firmado, n, cuerpo, fmt.Sprintf("/Info %d 0 R", n))
		}
		for nombre, c := range map[string]struct {
			pdf    []byte
			quiero string
		}{
			"un /Info nuevo con otro título":    {otroInfo("<< /Title (Nuevo) /Creator (Writer) /Subject (Uno) >>"), roto},
			"un /Info nuevo sin el título":      {otroInfo("<< /Creator (Writer) /Subject (Uno) >>"), roto},
			"un /Info nuevo con un asunto":      {otroInfo("<< /Title (Viejo) /Subject (Otro) >>"), roto},
			"un /Info nuevo con palabras clave": {otroInfo("<< /Title (Viejo) /Keywords (Otras) /Subject (Uno) >>"), roto},
			"un /Info nuevo que dice lo mismo":  {otroInfo("<< /Title (Viejo) /Author (Ana) /Creator (Otro) /Producer (Otro) /Subject (Uno) >>"), sano},
			"el mismo /Info con otro título":    {anexarRevision(t, firmado, 5, "<< /Title (Nuevo) /Subject (Uno) >>"), roto},
			"otro autor en el XMP":              {anexarRevision(t, firmado, 4, xmp(`<dc:creator><r:Seq><r:li>Eva</r:li></r:Seq></dc:creator>`)), roto},
			"otro título solo en el XMP":        {anexarRevision(t, firmado, 4, xmp(delXMP+`<dc:title><r:Alt><r:li xml:lang="x-default">Nuevo</r:li></r:Alt></dc:title>`)), roto},
			"el XMP con lo del /Info":           {anexarRevision(t, firmado, 4, xmp(delXMP+`<dc:title><r:Alt><r:li xml:lang="x-default">Viejo</r:li></r:Alt></dc:title><pdf:Producer>Otro</pdf:Producer>`)), sano},
		} {
			if f := unaFirma(t, verificar(t, c.pdf, e.opciones(time.Now()))); f.Veredicto != c.quiero || f.Cambios.Objetos > 1 {
				t.Errorf("/P %d, %s: %s %v %+v, quería %s", p, nombre, f.Veredicto, f.Motivos, f.Cambios, c.quiero)
			}
		}

		nuevo, _, err := EditarMetadatosPDF(d, Metadatos{Titulo: new("Nuevo")})
		if p == 0 {
			if err != nil || !bytes.HasPrefix(nuevo, firmado) {
				t.Errorf("sin certificar se anexa: %v", err)
			}
			continue
		}
		if !errors.Is(err, ErrInvalidaFirmas) {
			t.Errorf("/P %d: %v, quería ErrInvalidaFirmas", p, err)
		}
		d.PermitirInvalidarFirmas()
		if _, _, err := EditarMetadatosPDF(d, Metadatos{Titulo: new("Nuevo")}); err != nil {
			t.Errorf("/P %d, con permiso: %v", p, err)
		}
	}
}
