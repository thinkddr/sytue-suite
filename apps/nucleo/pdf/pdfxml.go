// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/hex"
	"strconv"
	"strings"
	"unicode"
)

// --- Un objeto PDF escrito en XML -------------------------------------------------
//
// Es como viaja la apariencia de un sello en un XFDF: <DICT KEY="AP"><STREAM KEY="N">…,
// con cada objeto en su elemento, y todo ello en base64 (ISO 19444-1, <appearance>).

// objetoDeXML lee uno. Los flujos se guardan en `en` como objetos, que es lo que son.
func objetoDeXML(n *nodoXML, en *PDFDoc) pdfObj {
	val := n.attr("VAL")
	switch n.local() {
	case "DICT":
		return diccionarioDeXML(n, en)
	case "ARRAY":
		out := make(pdfArray, 0, len(n.hijos))
		for _, h := range n.elementos("") {
			out = append(out, objetoDeXML(h, en))
		}
		return out
	case "STREAM":
		return flujoDeXML(n, en)
	case "NAME":
		return pdfName(val)
	case "INT":
		if v, err := strconv.ParseInt(strings.TrimSpace(val), 10, 64); err == nil {
			return v
		}
	case "FIXED":
		if v, err := strconv.ParseFloat(strings.TrimSpace(val), 64); err == nil && finitos(v) {
			return v
		}
	case "BOOL":
		return val == "true"
	case "STRING":
		if strings.EqualFold(n.attr("ENCODING"), "HEX") {
			return pdfString(deHexadecimal(val))
		}
		return cadenaDeTexto(val)
	}
	return pdfNull{}
}

func diccionarioDeXML(n *nodoXML, en *PDFDoc) pdfDict {
	out := pdfDict{}
	for _, h := range n.elementos("") {
		if k := h.attr("KEY"); k != "" {
			out[pdfName(k)] = objetoDeXML(h, en)
		}
	}
	return out
}

func flujoDeXML(n *nodoXML, en *PDFDoc) pdfObj {
	dict := diccionarioDeXML(n, en)
	delete(dict, "Length")
	var datos []byte
	if d := n.primero("DATA"); d != nil {
		datos = datosDeXML(d, dict)
	}
	return en.guardarFlujo(dict, datos)
}

// datosDeXML lee el cuerpo de un flujo. En modo «filtered» viene ya descomprimido,
// diga lo que diga su /Filter; en «raw», como en el fichero.
func datosDeXML(n *nodoXML, dict pdfDict) []byte {
	var datos []byte
	if strings.EqualFold(alMenos(n.attr("ENCODING"), n.attr("encoding")), "HEX") {
		datos = deHexadecimal(n.contenido())
	} else {
		texto := n.contenido()
		datos = make([]byte, 0, len(texto))
		for _, r := range texto {
			datos = append(datos, byte(min(r, 0xFF))) //nolint:gosec // G115: acotado en la misma línea.
		}
	}
	if strings.EqualFold(alMenos(n.attr("MODE"), n.attr("mode")), "FILTERED") {
		delete(dict, "Filter")
		delete(dict, "DecodeParms")
	}
	return datos
}

// alMenos es a o, si no dice nada, b.
func alMenos(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// deHexadecimal lee cifras hexadecimales sueltas o seguidas hasta la primera que no lo es.
func deHexadecimal(s string) []byte {
	limpio := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
	datos, _ := hex.DecodeString(limpio)
	return datos
}

// guardarFlujo apunta un flujo como objeto de un documento que no es un fichero.
func (d *PDFDoc) guardarFlujo(dict pdfDict, datos []byte) pdfRef {
	num := len(d.objs) + 1
	d.objs[num] = &pdfStream{Dict: dict, Raw: datos, sinCifrar: true}
	return pdfRef{Num: num}
}

// maxBytesAparienciaXML acota la apariencia escrita de un sello: sus objetos van
// copiados cada vez que se nombran.
const maxBytesAparienciaXML = 12 << 20

// objetoEnXML escribe un objeto con sus referencias resueltas. false si no se puede:
// da vueltas sobre sí mismo o es enorme.
func (d *PDFDoc) objetoEnXML(b *strings.Builder, clave pdfName, o pdfObj, encima map[int]bool) bool {
	if b.Len() > maxBytesAparienciaXML {
		return false
	}
	if r, ok := o.(pdfRef); ok {
		if encima[r.Num] {
			return false
		}
		encima[r.Num] = true
		defer delete(encima, r.Num)
	}
	abre := func(nombre string, attrs ...string) {
		b.WriteString("<" + nombre)
		if clave != "" {
			attrs = append([]string{"KEY", string(clave)}, attrs...)
		}
		for i := 0; i+1 < len(attrs); i += 2 {
			b.WriteString(" " + attrs[i] + `="`)
			xmlEscapar(b, attrs[i+1])
			b.WriteString(`"`)
		}
	}
	valor := func(nombre, val string) { abre(nombre, "VAL", val); b.WriteString("/>\n") }
	switch v := d.resolver(o).(type) {
	case pdfDict:
		abre("DICT")
		b.WriteString(">\n")
		if !d.clavesEnXML(b, v, encima) {
			return false
		}
		b.WriteString("</DICT>\n")
	case pdfArray:
		abre("ARRAY")
		b.WriteString(">\n")
		for _, x := range v {
			if !d.objetoEnXML(b, "", x, encima) {
				return false
			}
		}
		b.WriteString("</ARRAY>\n")
	case *pdfStream:
		datos, err := d.cuerpoEnClaro(v)
		if err != nil || b.Len()+2*len(datos) > maxBytesAparienciaXML {
			return false
		}
		abre("STREAM", "DEFINE", "")
		b.WriteString(">\n")
		if !d.clavesEnXML(b, v.Dict, encima) {
			return false
		}
		b.WriteString(`<DATA MODE="RAW" ENCODING="HEX">` + strings.ToUpper(hex.EncodeToString(datos)) + "</DATA>\n</STREAM>\n")
	case pdfName:
		valor("NAME", string(v))
	case int64:
		valor("INT", strconv.FormatInt(v, 10))
	case float64:
		valor("FIXED", numPDF(v))
	case bool:
		valor("BOOL", strconv.FormatBool(v))
	case pdfString:
		abre("STRING", "ENCODING", "HEX", "VAL", strings.ToUpper(hex.EncodeToString([]byte(v))))
		b.WriteString("/>\n")
	default:
		abre("NULL")
		b.WriteString("/>\n")
	}
	return true
}

func (d *PDFDoc) clavesEnXML(b *strings.Builder, v pdfDict, encima map[int]bool) bool {
	for _, k := range clavesOrdenadas(v) {
		if claveQueNoViajaEn(k, v) || k == "StructParent" || k == "StructParents" {
			continue
		}
		if !d.objetoEnXML(b, k, v[k], encima) {
			return false
		}
	}
	return true
}

// cuerpoEnClaro es el cuerpo de un flujo como está en el fichero, sin su cifrado.
func (d *PDFDoc) cuerpoEnClaro(st *pdfStream) ([]byte, error) {
	if d.cripto == nil || st.sinCifrar {
		return st.Raw, nil
	}
	return d.cripto.descifrarFlujo(d, st)
}
