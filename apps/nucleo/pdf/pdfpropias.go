// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Las propiedades personalizadas del documento: las que alguien le puso con su nombre —«Company»,
// «Expediente»—, además del título, el autor, el asunto y las palabras clave (pdfmetadatos.go).
//
// Van en el /Info, donde cualquier clave que la norma no define es de quien la pone (§14.3.3), y
// en el XMP con el espacio pdfx. Como un nombre XML no admite cualquier carácter, ahí los demás
// se escriben con «ↂ» y sus cuatro cifras: «Formↂ0020fields» es «Form fields».
package pdf

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Propiedad es una de las personalizadas. Al cambiar, un valor vacío la quita.
type Propiedad struct {
	Nombre string `json:"nombre"`
	Valor  string `json:"valor"`
}

const (
	espacioPDFX = "http://ns.adobe.com/pdfx/1.3/"
	// maxPropias acota las que se enseñan y las que se cambian de una vez.
	maxPropias = 200
	// maxNombrePropia son bytes: el tope de un nombre para la norma (ISO 32000-1, anexo C).
	maxNombrePropia = 127
)

// errNombreDePropia: el nombre no vale para una propiedad nueva.
var errNombreDePropia = &OperationFailure{Status: 422, Code: "pdf_property_name", Message: "The name of a property cannot be empty, too long, repeated, or one that PDF already uses, such as Title or Author."}

// infoDeLaNorma son las claves del /Info que no son de nadie: las de la Tabla 317, y las dos con
// las que un PDF/X dice que lo es, que cambia la copia para imprenta (pdfimprenta.go).
var infoDeLaNorma = map[string]bool{
	"Title": true, "Author": true, "Subject": true, "Keywords": true, "Creator": true, "Producer": true,
	"CreationDate": true, "ModDate": true, "Trapped": true,
	"GTS_PDFXVersion": true, "GTS_PDFXConformance": true,
}

// propiasDeInfo son las del /Info, con lo que dicen. Lo que no es un texto, un nombre, un número
// o un sí o no es de un programa y no se puede enseñar.
func (d *PDFDoc) propiasDeInfo() map[string]string {
	out := map[string]string{}
	info, _ := d.resolver(d.trailer["Info"]).(pdfDict)
	for k, v := range info {
		if infoDeLaNorma[string(k)] || k == "" {
			continue
		}
		switch x := d.resolver(v).(type) {
		case pdfString:
			out[string(k)] = decodificarTextoPDF(x)
		case pdfName:
			out[string(k)] = string(x)
		case int64, float64, bool:
			out[string(k)] = string(serializarObjetoPDF(x))
		}
	}
	return out
}

// propias son las del XMP.
func (p *paqueteXMP) propias() map[string]string {
	out := map[string]string{}
	for _, q := range p.propiedades {
		if q.nombre.Space != espacioPDFX {
			continue
		}
		if nombre := nombreDePropiaXMP(q.nombre.Local); !infoDeLaNorma[nombre] {
			out[nombre] = p.texto(q.nombre)
		}
	}
	return out
}

// propias son las del documento, por orden alfabético: las del /Info y las que solo están en el
// XMP, que es donde van en PDF 2.0.
func (d *PDFDoc) propias(x *paqueteXMP) []Propiedad {
	todas := x.propias()
	maps.Copy(todas, d.propiasDeInfo())
	out := make([]Propiedad, 0, len(todas))
	for nombre, valor := range todas {
		out = append(out, Propiedad{Nombre: nombre, Valor: valor})
	}
	slices.SortFunc(out, func(a, b Propiedad) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Nombre), strings.ToLower(b.Nombre)), cmp.Compare(a.Nombre, b.Nombre))
	})
	return out
}

// revisarPropias comprueba los nombres y limpia los valores. Uno que ya está en el documento vale
// tal cual, aunque hoy no se admitiera: si no, no habría forma de quitarlo.
func revisarPropias(doc *PDFDoc, cambios []Propiedad) ([]Propiedad, error) {
	if len(cambios) > maxPropias {
		return nil, inputError(fmt.Sprintf("Change at most %d properties at a time.", maxPropias))
	}
	estan := doc.propiasDeInfo()
	if x, _, err := doc.xmp(); err == nil {
		maps.Copy(estan, x.propias())
	}
	vistas := map[string]bool{}
	out := make([]Propiedad, len(cambios))
	for i, c := range cambios {
		nombre := c.Nombre
		_, esta := estan[nombre]
		if !esta {
			nombre = recortarMetadato(nombre)
		}
		if nombre == "" || !esta && len(nombre) > maxNombrePropia || infoDeLaNorma[nombre] || vistas[nombre] {
			return nil, errNombreDePropia
		}
		vistas[nombre] = true
		out[i] = Propiedad{Nombre: nombre, Valor: recortarMetadato(c.Valor)}
	}
	return out, nil
}

// ponerPropias escribe en el XMP las que cambian. En un PDF/A de las partes 1 a 3, una que no
// estaba no se pone: cada propiedad que la norma no conoce tiene que venir descrita en el propio
// XMP (ISO 19005-2 §6.6.2.3), y para decirla basta el /Info.
func (p *paqueteXMP) ponerPropias(cambios []Propiedad, quitar map[xml.Name]bool, poner func(nombre xml.Name, prefijo, valor string)) {
	dec := rePDFAParte.FindSubmatch(p.datos)
	soloLasQueEstan := len(dec) > 1 && string(dec[1]) != "4"
	for _, c := range cambios {
		estaba := false
		for _, q := range p.propiedades {
			if q.nombre.Space == espacioPDFX && nombreDePropiaXMP(q.nombre.Local) == c.Nombre {
				quitar[q.nombre], estaba = true, true
			}
		}
		if estaba || !soloLasQueEstan {
			poner(xml.Name{Space: espacioPDFX, Local: nombreParaXMP(c.Nombre)}, "pdfx", escaparXML(c.Valor))
		}
	}
}

// quedan son las propiedades que siguen en el documento al reescribirlo. El título siempre: es su
// nombre, lo que un lector de pantalla anuncia al abrirlo. Las demás son historial y no viajan
// (claveQueNoViaja), salvo que alguien las haya corregido con nosotros —lo dice el productor—: las
// ha visto y las ha dejado así, y no espera perderlas por subrayar una línea.
func (d *PDFDoc) quedan() huellaDelDocumento {
	h := d.huellaEntera()
	q := huellaDelDocumento{Titulo: limpiarMetadato(h.Titulo)}
	if h.Productor == productorSytue {
		q.Productor = h.Productor
		q.Autor, q.Asunto, q.Palabras = limpiarMetadato(h.Autor), limpiarMetadato(h.Asunto), limpiarMetadato(h.Palabras)
		q.Propias = h.Propias
	}
	return q
}

// info es el /Info que las dice, o nada si no hay ninguna.
func (h huellaDelDocumento) info() pdfDict {
	info := pdfDict{}
	poner := func(clave, valor string) {
		if valor != "" {
			info[pdfName(clave)] = cadenaUTF16(valor)
		}
	}
	for _, p := range h.Propias {
		poner(p.Nombre, p.Valor)
	}
	poner("Title", h.Titulo)
	poner("Author", h.Autor)
	poner("Subject", h.Asunto)
	poner("Keywords", h.Palabras)
	poner("Producer", h.Productor)
	return info
}

// enXMP pone en un XMP recién escrito, que ya lleva el título, las demás.
func (h huellaDelDocumento) enXMP(xmp string) (string, error) {
	if h.Productor == "" {
		return xmp, nil
	}
	p, err := leerXMP([]byte(xmp))
	if err != nil {
		return "", err
	}
	return string(p.con(Metadatos{Autor: &h.Autor, Asunto: &h.Asunto, Palabras: &h.Palabras, Propias: h.Propias}, time.Time{})), nil
}

var reLetraXMP = expresion.Perezosa(`(?:ↂ[0-9A-Fa-f]{4})+`)

// nombreDePropiaXMP es el nombre que se lee, con lo que en XML va en cifras puesto en letras.
func nombreDePropiaXMP(local string) string {
	return reLetraXMP.ReplaceAllStringFunc(local, func(s string) string {
		var u []uint16
		for cifras := range strings.SplitSeq(strings.TrimPrefix(s, "ↂ"), "ↂ") {
			n, _ := strconv.ParseUint(cifras, 16, 16)
			u = append(u, uint16(n))
		}
		return string(utf16.Decode(u))
	})
}

// nombreParaXMP escribe un nombre como nombre XML: las letras y las cifras corrientes van tal
// cual, y lo demás —también lo que no puede ir delante— con «ↂ» y sus cifras.
func nombreParaXMP(nombre string) string {
	var b strings.Builder
	for i, r := range nombre {
		letra := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_'
		if letra || i > 0 && (r >= '0' && r <= '9' || r == '-' || r == '.') {
			b.WriteRune(r)
			continue
		}
		for _, u := range utf16.Encode([]rune{r}) {
			fmt.Fprintf(&b, "ↂ%04X", u)
		}
	}
	return b.String()
}
