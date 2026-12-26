// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// El XMP del documento (§14.3.2): las mismas propiedades que el /Info, en XML. Se lee lo que
// el /Info no dice y, al corregir una propiedad, se cambia también aquí: un lector que mira
// primero el XMP seguiría enseñando el título viejo, y PDF/A-1 exige que los dos digan lo mismo.
//
// Se cambian solo los bytes de esas propiedades. Lo demás —el historial, los esquemas de cada
// casa, la marca PDF/A— queda como estaba.
package pdf

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

const (
	espacioRDF = "http://www.w3.org/1999/02/22-rdf-syntax-ns#"
	espacioDC  = "http://purl.org/dc/elements/1.1/"
	espacioPDF = "http://ns.adobe.com/pdf/1.3/"
	espacioXMP = "http://ns.adobe.com/xap/1.0/"
)

var (
	xmpTitulo   = xml.Name{Space: espacioDC, Local: "title"}
	xmpAutor    = xml.Name{Space: espacioDC, Local: "creator"}
	xmpAsunto   = xml.Name{Space: espacioDC, Local: "description"}
	xmpTemas    = xml.Name{Space: espacioDC, Local: "subject"}
	xmpPalabras = xml.Name{Space: espacioPDF, Local: "Keywords"}
	// xmpProductor es el programa que escribió el fichero.
	xmpProductor = xml.Name{Space: espacioPDF, Local: "Producer"}

	errXMP = errors.New("pdf: el XMP no se entiende")
)

// textoXMP es uno de los valores de una propiedad, con su idioma si lo lleva.
type textoXMP struct{ idioma, texto string }

// propiedadXMP es una propiedad y los bytes que la escriben: un elemento, o un atributo de su
// rdf:Description.
type propiedadXMP struct {
	nombre       xml.Name
	nodo         int
	desde, hasta int
	textos       []textoXMP
}

// nodoXMP es un rdf:Description: sus bytes y cuántas propiedades lleva.
type nodoXMP struct{ desde, hasta, propiedades int }

type paqueteXMP struct {
	datos       []byte
	propiedades []propiedadXMP
	nodos       []nodoXMP
	fin, sigue  int    // hasta dónde llega lo de dentro del rdf:RDF, y dónde sigue
	abre        string // y lo que hay que escribir antes y después, si no tenía nada dentro
	cierra      string
	sobre       string // el rdf:about, que es el mismo en todos los nodos
}

// escriturasXMP son las que admite el XMP además de UTF-8 (ISO 16684-1 §7.1), y cómo empieza
// cada una: con su marca, o con su primer «<». Las de cuatro bytes van antes: una de sus
// marcas empieza como la de dos.
var escriturasXMP = []struct {
	marca, primero string
	ancho          int
	orden          binary.ByteOrder
}{
	{"\x00\x00\xFE\xFF", "\x00\x00\x00<", 4, binary.BigEndian},
	{"\xFF\xFE\x00\x00", "<\x00\x00\x00", 4, binary.LittleEndian},
	{"\xFE\xFF", "\x00<", 2, binary.BigEndian},
	{"\xFF\xFE", "<\x00", 2, binary.LittleEndian},
}

func xmpEnUTF8(datos []byte) []byte {
	for _, e := range escriturasXMP {
		if !bytes.HasPrefix(datos, []byte(e.marca)) && !bytes.HasPrefix(datos, []byte(e.primero)) {
			continue
		}
		if e.ancho == 2 {
			return []byte(utf16DeBytes(datos, e.orden))
		}
		var s bytes.Buffer
		for ; len(datos) >= 4; datos = datos[4:] {
			s.WriteRune(rune(e.orden.Uint32(datos))) //nolint:gosec // G115: lo que no es un carácter sale U+FFFD
		}
		return s.Bytes()
	}
	return datos
}

// leerXMP entiende un paquete XMP, que datosDeFlujo ya ha acotado. encoding/xml no resuelve
// entidades externas ni las que declare el documento.
func leerXMP(datos []byte) (*paqueteXMP, error) {
	datos = xmpEnUTF8(datos)
	p := &paqueteXMP{datos: datos, fin: -1}
	d := xml.NewDecoder(bytes.NewReader(datos)) //nolint:gosec // G709: sin entidades externas y acotado; ver arriba
	hondo, rdf, abre := 0, 0, 0                 // la profundidad, y la del rdf:RDF y dónde empieza
	for {
		desde := int(d.InputOffset())
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errXMP, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			hondo++
			switch {
			case rdf == 0 && t.Name.Space == espacioRDF && t.Name.Local == "RDF":
				rdf, abre = hondo, desde
			case rdf > 0 && hondo == rdf+1:
				p.nodos = append(p.nodos, nodoXMP{desde: desde})
				if err := p.leerAtributos(t.Attr, desde, int(d.InputOffset())); err != nil {
					return nil, err
				}
			case rdf > 0 && hondo == rdf+2:
				textos, err := textosXMP(d)
				if err != nil {
					return nil, err
				}
				hondo--
				p.anadir(propiedadXMP{nombre: t.Name, desde: desde, hasta: int(d.InputOffset()), textos: textos})
			}
		case xml.EndElement:
			switch {
			case rdf > 0 && hondo == rdf:
				p.cerrar(abre, desde, int(d.InputOffset()))
				rdf = -1 // uno por paquete
			case rdf > 0 && hondo == rdf+1:
				p.nodos[len(p.nodos)-1].hasta = int(d.InputOffset())
			}
			hondo--
		}
	}
	if p.fin < 0 {
		return nil, errXMP
	}
	return p, nil
}

// cerrar apunta dónde acaba lo de dentro del rdf:RDF que empieza en abre.
func (p *paqueteXMP) cerrar(abre, desde, hasta int) {
	p.fin, p.sigue = desde, desde
	if hasta == desde { // un <rdf:RDF/>: se abre para escribir dentro
		p.fin = desde - len("/>")
		p.abre, p.cierra = ">", "</"+string(bytes.Fields(p.datos[abre+1 : p.fin])[0])+">"
	}
}

func (p *paqueteXMP) anadir(q propiedadXMP) {
	q.nodo = len(p.nodos) - 1
	p.nodos[q.nodo].propiedades++
	p.propiedades = append(p.propiedades, q)
}

// leerAtributos apunta las propiedades escritas como atributos del nodo, con sus bytes: el
// decodificador da los atributos en orden, pero no dónde está cada uno.
func (p *paqueteXMP) leerAtributos(atributos []xml.Attr, desde, hasta int) error {
	i := desde + 1
	for i < hasta && !strings.ContainsRune(" \t\r\n/>", rune(p.datos[i])) {
		i++
	}
	for _, a := range atributos {
		ini := i
		for i < hasta && p.datos[i] != '"' && p.datos[i] != '\'' {
			i++
		}
		if i >= hasta {
			return errXMP
		}
		cierre := bytes.IndexByte(p.datos[i+1:hasta], p.datos[i])
		if cierre < 0 {
			return errXMP
		}
		i += cierre + 2
		switch {
		case a.Name.Local == "about" && (a.Name.Space == espacioRDF || a.Name.Space == ""):
			if p.sobre == "" {
				p.sobre = a.Value
			}
		case strings.Contains(a.Name.Space, ":"): // un xmlns y lo que no lleva espacio no son propiedades
			p.anadir(propiedadXMP{nombre: a.Name, desde: ini, hasta: i, textos: []textoXMP{{texto: a.Value}}})
		}
	}
	return nil
}

// textosXMP lee los valores de una propiedad hasta que se cierra: los de su lista, o el suyo.
func textosXMP(d *xml.Decoder) ([]textoXMP, error) {
	var lista []textoXMP
	var suelto, b strings.Builder
	hondo, enLista, idioma := 0, 0, ""
	for {
		tok, err := d.Token()
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errXMP, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			hondo++
			if enLista == 0 && t.Name.Space == espacioRDF && t.Name.Local == "li" {
				enLista, idioma = hondo, ""
				if i := slices.IndexFunc(t.Attr, func(a xml.Attr) bool { return a.Name.Local == "lang" }); i >= 0 {
					idioma = t.Attr[i].Value
				}
				b.Reset()
			}
		case xml.CharData:
			if enLista != 0 {
				b.Write(t)
			} else {
				suelto.Write(t)
			}
		case xml.EndElement:
			if hondo == 0 {
				if lista == nil {
					lista = []textoXMP{{texto: strings.TrimSpace(suelto.String())}}
				}
				return lista, nil
			}
			if hondo == enLista {
				lista = append(lista, textoXMP{idioma, strings.TrimSpace(b.String())})
				enLista = 0
			}
			hondo--
		}
	}
}

// textos son los valores de la propiedad, si está.
func (p *paqueteXMP) textos(nombre xml.Name) []textoXMP {
	for _, q := range p.propiedades {
		if q.nombre == nombre {
			return q.textos
		}
	}
	return nil
}

// texto es el valor de la propiedad: en su idioma por defecto si está en varios, y todos
// seguidos si es una lista.
func (p *paqueteXMP) texto(nombre xml.Name) string {
	var todos []string
	for _, t := range p.textos(nombre) {
		if t.idioma == "x-default" {
			return t.texto
		}
		if t.texto != "" {
			todos = append(todos, t.texto)
		}
	}
	if (nombre == xmpTitulo || nombre == xmpAsunto) && len(todos) > 1 {
		todos = todos[:1]
	}
	return strings.Join(todos, "; ")
}

// con devuelve el paquete con los cambios de m, y con quién y cuándo lo escribió, igual que
// el /Info (infoCon). Sin fecha, no la dice: una copia reescrita da siempre los mismos bytes.
func (p *paqueteXMP) con(m Metadatos, ahora time.Time) []byte {
	var b strings.Builder
	quitar := map[xml.Name]bool{}
	poner := func(nombre xml.Name, prefijo, valor string) {
		quitar[nombre] = true
		if valor != "" {
			etiqueta := prefijo + ":" + nombre.Local
			b.WriteString("<" + etiqueta + ">" + valor + "</" + etiqueta + ">\n")
		}
	}
	// Un texto en varios idiomas: cambia el de por defecto y los que decían lo mismo, y una
	// traducción se queda.
	alterna := func(nombre xml.Name, v *string) {
		if v == nil {
			return
		}
		nuevo, viejo := recortarMetadato(*v), p.texto(nombre)
		if nuevo == "" {
			poner(nombre, "dc", "")
			return
		}
		lista := `<rdf:li xml:lang="x-default">` + escaparXML(nuevo) + "</rdf:li>"
		for _, t := range p.textos(nombre) {
			if t.idioma != "" && t.texto != viejo {
				lista += `<rdf:li xml:lang="` + escaparXML(t.idioma) + `">` + escaparXML(t.texto) + "</rdf:li>"
			}
		}
		poner(nombre, "dc", "<rdf:Alt>"+lista+"</rdf:Alt>")
	}
	lista := func(nombre xml.Name, clase string, valores ...string) {
		dentro := ""
		for _, v := range valores {
			if v = strings.TrimSpace(v); v != "" {
				dentro += "<rdf:li>" + escaparXML(v) + "</rdf:li>"
			}
		}
		if dentro != "" {
			dentro = "<rdf:" + clase + ">" + dentro + "</rdf:" + clase + ">"
		}
		poner(nombre, "dc", dentro)
	}
	alterna(xmpTitulo, m.Titulo)
	if m.Autor != nil {
		// Uno solo, como lo pide PDF/A-1 (ISO 19005-1 §6.7.3): el /Author es una cadena.
		lista(xmpAutor, "Seq", recortarMetadato(*m.Autor))
	}
	alterna(xmpAsunto, m.Asunto)
	if m.Palabras != nil {
		palabras := recortarMetadato(*m.Palabras)
		poner(xmpPalabras, "pdf", escaparXML(palabras))
		if p.textos(xmpTemas) != nil {
			lista(xmpTemas, "Bag", strings.FieldsFunc(palabras, func(r rune) bool { return r == ',' || r == ';' })...)
		}
	}
	p.ponerPropias(m.Propias, quitar, poner)
	poner(xmpProductor, "pdf", productorSytue)
	if !ahora.IsZero() {
		for _, fecha := range []string{"ModifyDate", "MetadataDate"} {
			poner(xml.Name{Space: espacioXMP, Local: fecha}, "xmp", ahora.UTC().Format(time.RFC3339))
		}
	}
	propio := ""
	if strings.Contains(b.String(), "<pdfx:") {
		propio = `" xmlns:pdfx="` + espacioPDFX
	}

	var sale bytes.Buffer
	hasta := 0
	for _, c := range p.cortes(quitar) {
		sale.Write(p.datos[hasta:c[0]])
		hasta = c[1]
	}
	sale.Write(p.datos[hasta:p.fin])
	sale.WriteString(p.abre + `<rdf:Description xmlns:rdf="` + espacioRDF + `" rdf:about="` + escaparXML(p.sobre) + `" xmlns:dc="` + espacioDC +
		`" xmlns:pdf="` + espacioPDF + `" xmlns:xmp="` + espacioXMP + propio + "\">\n" + b.String() + "</rdf:Description>\n" + p.cierra)
	sale.Write(p.datos[p.sigue:])
	return sale.Bytes()
}

// cortes son los bytes que se van, en orden: las propiedades que se cambian y el nodo entero
// que se queda sin ninguna, para que corregir diez veces no deje diez vacíos.
func (p *paqueteXMP) cortes(quitar map[xml.Name]bool) [][2]int {
	quedan := make([]int, len(p.nodos))
	for i, n := range p.nodos {
		quedan[i] = n.propiedades
	}
	for _, q := range p.propiedades {
		if quitar[q.nombre] {
			quedan[q.nodo]--
		}
	}
	var out [][2]int
	for i, n := range p.nodos {
		if n.propiedades > 0 && quedan[i] == 0 {
			hasta := n.hasta
			for hasta < p.fin && (p.datos[hasta] == '\n' || p.datos[hasta] == '\r') {
				hasta++
			}
			out = append(out, [2]int{n.desde, hasta})
		}
	}
	for _, q := range p.propiedades {
		if quitar[q.nombre] && quedan[q.nodo] > 0 {
			out = append(out, [2]int{q.desde, q.hasta})
		}
	}
	slices.SortFunc(out, func(a, b [2]int) int { return a[0] - b[0] })
	return out
}

// xmp lee el XMP del catálogo. Devuelve también su número de objeto.
func (d *PDFDoc) xmp() (*paqueteXMP, int, error) {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	st, ok := d.resolver(raiz["Metadata"]).(*pdfStream)
	if !ok {
		return nil, 0, errXMP
	}
	datos, err := d.datosDeFlujo(st)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", errXMP, err)
	}
	p, err := leerXMP(datos)
	return p, d.xmpDelCatalogo(), err
}

// xmpCon es el flujo del XMP con los cambios de m, para anexarlo en su sitio. Falso si no se
// puede: no se entiende, o no es un objeto que se pueda reescribir.
func (d *PDFDoc) xmpCon(m Metadatos, ahora time.Time) (int, objetoSalida, bool) {
	p, num, err := d.xmp()
	if err != nil || d.generacion(num) != 0 {
		return 0, objetoSalida{}, false
	}
	return num, objetoSalida{
		// Sin comprimir: PDF/A-1 no admite /Filter en el XMP.
		valor: pdfDict{"Type": pdfName("Metadata"), "Subtype": pdfName("XML")},
		flujo: p.con(m, ahora), esFlujo: true,
	}, true
}
