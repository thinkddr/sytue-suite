// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Los comentarios en XFDF: cada anotación es un elemento con el nombre de su tipo y sus
// valores en atributos.

// elementosXFDF da el elemento de cada tipo.
var elementosXFDF = map[pdfName]string{
	"Text": "text", "FreeText": "freetext", "Line": "line", "Square": "square", "Circle": "circle",
	"Polygon": "polygon", "PolyLine": "polyline", "Highlight": "highlight", "Underline": "underline",
	"Squiggly": "squiggly", "StrikeOut": "strikeout", "Stamp": "stamp", "Caret": "caret", "Ink": "ink",
	"FileAttachment": "fileattachment", "Redact": "redact",
}

// claseXFDF dice cómo se escribe un valor en su atributo.
type claseXFDF int

const (
	textoXFDF claseXFDF = iota
	nombreXFDF
	numeroXFDF
	numerosXFDF
	colorXFDF
)

// atributosXFDF son los que dicen lo mismo que una clave del diccionario. Los que
// necesitan más que eso están en atributosPropios y diccionarioDeXFDF.
var atributosXFDF = []struct {
	atributo string
	clave    pdfName
	clase    claseXFDF
}{
	{"rect", "Rect", numerosXFDF},
	{"color", "C", colorXFDF},
	{"interior-color", "IC", colorXFDF},
	{"opacity", "CA", numeroXFDF},
	{"title", "T", textoXFDF},
	{"subject", "Subj", textoXFDF},
	{"date", "M", textoXFDF},
	{"creationdate", "CreationDate", textoXFDF},
	{"icon", "Name", nombreXFDF},
	{"intent", "IT", nombreXFDF},
	{"state", "State", textoXFDF},
	{"statemodel", "StateModel", textoXFDF},
	{"coords", "QuadPoints", numerosXFDF},
	{"fringe", "RD", numerosXFDF},
	{"callout", "CL", numerosXFDF},
	{"rotation", "Rotate", numeroXFDF},
	{"leaderLength", "LL", numeroXFDF},
	{"leaderExtend", "LLE", numeroXFDF},
	{"leader-offset", "LLO", numeroXFDF},
	{"caption-style", "CP", nombreXFDF},
	{"overlay-text", "OverlayText", textoXFDF},
}

// Los que se escriben con nombres: el lugar de cada uno es su valor.
var (
	banderasXFDF    = []string{"invisible", "hidden", "print", "nozoom", "norotate", "noview", "readonly", "locked", "togglenoview", "lockedcontents"}
	alineacionXFDF  = []string{"left", "centered", "right"}
	estilosDeBorde  = map[string]pdfName{"solid": "S", "dash": "D", "bevelled": "B", "inset": "I", "underline": "U"}
	estiloPorNombre = map[pdfName]string{"S": "solid", "D": "dash", "B": "bevelled", "I": "inset", "U": "underline"}
)

// --- Escribir ---------------------------------------------------------------------

// ExportarComentariosXFDF devuelve los comentarios del documento en XFDF, con sus
// respuestas y sus estados.
func (d *PDFDoc) ExportarComentariosXFDF(nombreFichero string) ([]byte, error) {
	propios := d.comentariosQueViajan()
	if len(propios) == 0 {
		return nil, inputError("The document has no comments.")
	}
	nombreDe := map[int]string{}
	for _, c := range propios {
		nombreDe[c.num] = c.nombre
	}
	delete(nombreDe, 0)
	var b strings.Builder
	b.WriteString(xml.Header + `<xfdf xmlns="http://ns.adobe.com/xfdf/" xml:space="preserve"><annots>` + "\n")
	for _, c := range propios {
		d.comentarioEnXFDF(&b, c, nombreDe)
	}
	b.WriteString("</annots>")
	if nombreFichero != "" {
		b.WriteString(`<f href="`)
		xmlEscapar(&b, nombreFichero)
		b.WriteString(`"/>`)
	}
	b.WriteString("</xfdf>\n")
	return []byte(b.String()), nil
}

func (d *PDFDoc) comentarioEnXFDF(b *strings.Builder, c comentarioPropio, nombreDe map[int]string) {
	sub, _ := d.resolver(c.dict["Subtype"]).(pdfName)
	elemento := elementosXFDF[sub]
	pon := func(atributo, valor string) {
		if valor == "" {
			return
		}
		b.WriteString(" " + atributo + `="`)
		xmlEscapar(b, valor)
		b.WriteString(`"`)
	}
	b.WriteString("<" + elemento)
	pon("page", strconv.Itoa(c.pagina))
	pon("name", c.nombre)
	for _, a := range atributosXFDF {
		if v := d.resolver(c.dict[a.clave]); v != nil {
			pon(a.atributo, d.valorEnXFDF(v, a.clase))
		}
	}
	if r, ok := c.dict["IRT"].(pdfRef); ok && nombreDe[r.Num] != "" {
		pon("inreplyto", nombreDe[r.Num])
		if rt, _ := d.resolver(c.dict["RT"]).(pdfName); rt == "Group" {
			pon("replyType", "group")
		}
	}
	d.atributosPropios(c.dict, sub, pon)
	b.WriteString(">")
	d.dentroDelComentario(b, c.dict, sub)
	b.WriteString("</" + elemento + ">\n")
}

func (d *PDFDoc) valorEnXFDF(v pdfObj, clase claseXFDF) string {
	switch clase {
	case numeroXFDF:
		if esNumeroPDF(v) {
			return numPDF(comoReal(v))
		}
		return ""
	case numerosXFDF:
		return numerosEnXFDF((&lienzo{d: d}).reales(v))
	case colorXFDF:
		c, ok := rgbDeMK(v)
		if !ok {
			return ""
		}
		var rgb [3]byte
		for i := range rgb {
			rgb[i] = byte(max(0, min(255, c[i]*255+0.5)))
		}
		return fmt.Sprintf("#%02X%02X%02X", rgb[0], rgb[1], rgb[2])
	default:
		return d.textoDe(v)
	}
}

func numerosEnXFDF(ns []float64) string {
	partes := make([]string, len(ns))
	for i, n := range ns {
		partes[i] = numPDF(n)
	}
	return strings.Join(partes, ",")
}

// atributosPropios escribe los que no son una clave tal cual: las banderas, el borde, la
// alineación y las puntas.
func (d *PDFDoc) atributosPropios(ad pdfDict, sub pdfName, pon func(string, string)) {
	if f, ok := comoEntero(d.resolver(ad["F"])); ok {
		var puestas []string
		for i, nombre := range banderasXFDF {
			if f&(1<<i) != 0 {
				puestas = append(puestas, nombre)
			}
		}
		pon("flags", strings.Join(puestas, ","))
	}
	d.bordeEnXFDF(ad, pon)
	if q, ok := comoEntero(d.resolver(ad["Q"])); ok && q >= 0 && int(q) < len(alineacionXFDF) {
		pon("justification", alineacionXFDF[q])
	}
	d.lineaEnXFDF(ad, pon)
	if sub == "Caret" && d.resolver(ad["Sy"]) == pdfName("P") {
		pon("symbol", "paragraph")
	}
	if sub == "FileAttachment" {
		d.atributosDelAdjunto(ad, pon)
	}
}

func (d *PDFDoc) bordeEnXFDF(ad pdfDict, pon func(string, string)) {
	be, _ := d.resolver(ad["BE"]).(pdfDict)
	nube := d.resolver(be["S"]) == pdfName("C")
	if d.resolver(ad["BS"]) != nil || d.resolver(ad["Border"]) != nil {
		grosor, estilo, guiones := (&lienzo{d: d}).bordeDeAnotacion(ad)
		pon("width", numPDF(grosor))
		if !nube {
			if len(guiones) > 0 && estilo == "S" {
				estilo = "D" // el /Border de antes solo dice los guiones
			}
			pon("style", estiloPorNombre[estilo])
		}
		if estilo == "D" {
			pon("dashes", numerosEnXFDF(guiones))
		}
	}
	if nube {
		pon("style", "cloudy")
		pon("intensity", numPDF(comoReal(d.resolver(be["I"]))))
	}
}

// lineaEnXFDF escribe los extremos de una línea, sus puntas y el sitio de su rótulo.
func (d *PDFDoc) lineaEnXFDF(ad pdfDict, pon func(string, string)) {
	l := &lienzo{d: d}
	if p := l.reales(ad["L"]); len(p) == 4 {
		pon("start", numerosEnXFDF(p[:2]))
		pon("end", numerosEnXFDF(p[2:]))
	}
	switch le := d.resolver(ad["LE"]).(type) {
	case pdfName:
		pon("head", string(le))
	case pdfArray:
		if len(le) == 2 {
			pon("head", d.textoDe(le[0]))
			pon("tail", d.textoDe(le[1]))
		}
	}
	if rotulo, _ := d.resolver(ad["Cap"]).(bool); rotulo {
		pon("caption", "yes")
	}
	if co := l.reales(ad["CO"]); len(co) == 2 {
		pon("caption-offset-h", numPDF(co[0]))
		pon("caption-offset-v", numPDF(co[1]))
	}
}

// dentroDelComentario escribe lo que va en elementos.
func (d *PDFDoc) dentroDelComentario(b *strings.Builder, ad pdfDict, sub pdfName) {
	escribe := func(nombre, texto string) {
		if texto == "" {
			return
		}
		b.WriteString("<" + nombre + ">")
		xmlEscapar(b, sinRetornos.Replace(texto))
		b.WriteString("</" + nombre + ">")
	}
	escribe("contents", d.loQueDice(ad))
	if rico := cuerpoDeTextoRico(d.textoDe(ad["RC"])); rico != "" {
		b.WriteString("<contents-richtext>" + rico + "</contents-richtext>")
	}
	if sub == "FreeText" || sub == "Redact" || ad["DA"] != nil { // el rótulo de una medición lleva el suyo
		escribe("defaultappearance", d.textoDe(ad["DA"]))
		escribe("defaultstyle", d.textoDe(ad["DS"]))
	}
	l := &lienzo{d: d}
	if v := l.reales(ad["Vertices"]); len(v) >= 4 {
		escribe("vertices", puntosEnXFDF(v))
	}
	if trazos, _ := d.resolver(ad["InkList"]).(pdfArray); len(trazos) > 0 {
		b.WriteString("<inklist>")
		for _, t := range trazos {
			escribe("gesture", puntosEnXFDF(l.reales(t)))
		}
		b.WriteString("</inklist>")
	}
	if pop, _ := d.resolver(ad["Popup"]).(pdfDict); pop != nil {
		if r := l.reales(pop["Rect"]); len(r) == 4 {
			abierta := "no"
			if a, _ := d.resolver(pop["Open"]).(bool); a {
				abierta = "yes"
			}
			b.WriteString(`<popup open="` + abierta + `" rect="` + numerosEnXFDF(r) + `"/>`)
		}
	}
	switch sub {
	case "Stamp":
		// El dibujo solo viaja en los sellos: los demás los dibuja quien los recibe.
		var ap strings.Builder
		if n := l.aparienciaNormal(ad); n != nil {
			dic, _ := d.resolver(ad["AP"]).(pdfDict)
			if d.objetoEnXML(&ap, "AP", pdfDict{"N": dic["N"]}, map[int]bool{}) {
				escribe("appearance", base64.StdEncoding.EncodeToString([]byte(ap.String())))
			}
		}
	case "FileAttachment":
		d.contenidoDelAdjunto(b, ad)
	}
}

func puntosEnXFDF(v []float64) string {
	var b strings.Builder
	for i := 0; i+1 < len(v); i += 2 {
		if i > 0 {
			b.WriteByte(';')
		}
		b.WriteString(numPDF(v[i]) + "," + numPDF(v[i+1]))
	}
	return b.String()
}

// cuerpoDeTextoRico es el <body> de un /RC, si se puede meter en otro XML tal cual: bien
// formado y con sus prefijos declarados dentro.
func cuerpoDeTextoRico(rc string) string {
	if rc == "" {
		return ""
	}
	raiz, err := leerXML([]byte(rc))
	if err != nil {
		return ""
	}
	cuerpo := raiz.primero("body")
	if cuerpo == nil || !prefijosDeclarados(cuerpo, nil) {
		return ""
	}
	return cuerpoEscrito(cuerpo)
}

// prefijosDeclarados: ningún nombre usa un prefijo que no se declare dentro.
func prefijosDeclarados(n *nodoXML, fuera []string) bool {
	declarados := append(slices.Clone(fuera), "xml", "xmlns")
	for _, a := range n.attrs {
		if a.Name.Space == "xmlns" {
			declarados = append(declarados, a.Name.Local)
		}
	}
	vale := func(prefijo string) bool { return prefijo == "" || slices.Contains(declarados, prefijo) }
	prefijo, _, hay := strings.Cut(n.nombre, ":")
	if hay && !vale(prefijo) {
		return false
	}
	for _, a := range n.attrs {
		if !vale(a.Name.Space) {
			return false
		}
	}
	for _, h := range n.elementos("") {
		if !prefijosDeclarados(h, declarados) {
			return false
		}
	}
	return true
}

func (d *PDFDoc) atributosDelAdjunto(ad pdfDict, pon func(string, string)) {
	spec, _ := d.resolver(ad["FS"]).(pdfDict)
	pon("file", UploadedDocumentName(d.nombreDelFilespec(spec)))
	ef, _ := d.resolver(spec["EF"]).(pdfDict)
	st, _ := d.flujoDelAdjunto(ef)
	if st == nil {
		return
	}
	pon("mimetype", d.textoDe(st.Dict["Subtype"]))
	params, _ := d.resolver(st.Dict["Params"]).(pdfDict)
	if n, ok := comoEntero(d.resolver(params["Size"])); ok {
		pon("size", strconv.FormatInt(n, 10))
	}
	pon("creation", d.textoDe(params["CreationDate"]))
	pon("modification", d.textoDe(params["ModDate"]))
	if s, ok := d.resolver(params["CheckSum"]).(pdfString); ok {
		pon("checksum", strings.ToUpper(hex.EncodeToString([]byte(s))))
	}
}

func (d *PDFDoc) contenidoDelAdjunto(b *strings.Builder, ad pdfDict) {
	spec, _ := d.resolver(ad["FS"]).(pdfDict)
	ef, _ := d.resolver(spec["EF"]).(pdfDict)
	st, _ := d.flujoDelAdjunto(ef)
	if st == nil {
		return
	}
	datos, err := d.datosDeFlujo(st)
	if err != nil {
		return
	}
	comprimido := comprimirFlate(datos)
	b.WriteString(`<data MODE="raw" encoding="hex" length="` + strconv.Itoa(len(comprimido)) + `" filter="FlateDecode">` +
		strings.ToUpper(hex.EncodeToString(comprimido)) + "</data>")
}

// --- Leer -------------------------------------------------------------------------

func leerComentariosXFDF(datos []byte) (lecturaDeComentarios, error) {
	out := lecturaDeComentarios{fuente: &PDFDoc{objs: map[int]pdfObj{}}}
	arbol, err := leerXML(datos)
	if err != nil {
		return out, inputError("The file is not valid XFDF or FDF.")
	}
	raiz := arbol.primero("xfdf")
	if raiz == nil {
		return out, inputError("The file is not valid XFDF or FDF.")
	}
	tipos := make(map[string]pdfName, len(elementosXFDF))
	for sub, elemento := range elementosXFDF {
		tipos[elemento] = sub
	}
	annots := raiz.primero("annots")
	if annots == nil {
		return out, nil
	}
	for i, n := range annots.elementos("") {
		sub, ok := tipos[n.local()]
		pagina, err := strconv.Atoi(strings.TrimSpace(n.attr("page")))
		if !ok || err != nil {
			out.omitidos++
			continue
		}
		c := comentarioAjeno{pagina: pagina, dict: diccionarioDeXFDF(n, sub, out.fuente), nombre: strings.TrimSpace(n.attr("name"))}
		if !valeComoComentario(out.fuente, c.dict) {
			out.omitidos++
			continue
		}
		if c.nombre == "" {
			c.nombre = out.fuente.nombreDeComentario(pagina+i<<20, c.dict)
		}
		c.padre = strings.TrimSpace(n.attr("inreplyto"))
		out.lista = append(out.lista, c)
	}
	return out, nil
}

// valeComoComentario exige lo mínimo para que se vea y se pueda señalar.
func valeComoComentario(d *PDFDoc, ad pdfDict) bool {
	sub, _ := d.resolver(ad["Subtype"]).(pdfName)
	if _, ok := (&lienzo{d: d}).rectangulo(ad["Rect"]); !ok || !tiposDeComentario[sub] {
		return false
	}
	if sub == "FileAttachment" {
		spec, _ := d.resolver(ad["FS"]).(pdfDict)
		ef, _ := d.resolver(spec["EF"]).(pdfDict)
		st, _ := d.flujoDelAdjunto(ef)
		return st != nil // uno que solo nombra un fichero de otro ordenador no trae nada
	}
	return true
}

func diccionarioDeXFDF(n *nodoXML, sub pdfName, en *PDFDoc) pdfDict {
	ad := pdfDict{"Subtype": sub}
	for _, a := range atributosXFDF {
		if o := valorDeXFDF(n.attr(a.atributo), a.clase); o != nil {
			ad[a.clave] = o
		}
	}
	if v := valorDeXFDF(n.attr("leaderExtended"), numeroXFDF); v != nil {
		ad["LLE"] = v // así lo escribe iText
	}
	bordeDeXFDF(n, ad)
	var f int64
	for nombre := range strings.SplitSeq(n.attr("flags"), ",") {
		if i := slices.Index(banderasXFDF, strings.TrimSpace(nombre)); i >= 0 {
			f |= 1 << i
		}
	}
	ad["F"] = f
	if n.attr("replyType") == "group" {
		ad["RT"] = pdfName("Group")
	}
	if i := slices.Index(alineacionXFDF, n.attr("justification")); i >= 0 {
		ad["Q"] = int64(i)
	}
	lineaDeXFDF(n, sub, ad)
	if n.attr("symbol") == "paragraph" {
		ad["Sy"] = pdfName("P")
	}
	for _, h := range n.elementos("") {
		hijoDeXFDF(h, ad, en)
	}
	conCaja(en, ad)
	if sub == "FileAttachment" {
		if d := n.primero("data"); d != nil {
			ad["FS"] = adjuntoDeXFDF(n, d, en)
		}
	}
	return ad
}

func lineaDeXFDF(n *nodoXML, sub pdfName, ad pdfDict) {
	if v, ok := numerosDeXFDF(n.attr("start") + "," + n.attr("end")); ok && len(v) == 4 {
		ad["L"] = v
	}
	cabeza, cola := n.attr("head"), n.attr("tail")
	switch {
	case cabeza == "" && cola == "":
	case sub == "FreeText" && cola == "":
		ad["LE"] = pdfName(cabeza)
	default:
		ad["LE"] = pdfArray{pdfName(alMenos(cabeza, "None")), pdfName(alMenos(cola, "None"))}
	}
	if n.attr("caption") == "yes" {
		ad["Cap"] = true
	}
	if v, ok := numerosDeXFDF(n.attr("caption-offset-h") + "," + n.attr("caption-offset-v")); ok && len(v) == 2 {
		ad["CO"] = v
	}
}

func bordeDeXFDF(n *nodoXML, ad pdfDict) {
	bs := pdfDict{}
	if v := valorDeXFDF(n.attr("width"), numeroXFDF); v != nil {
		bs["W"] = v
	}
	estilo := n.attr("style")
	if s, ok := estilosDeBorde[estilo]; ok {
		bs["S"] = s
	}
	if v, ok := numerosDeXFDF(n.attr("dashes")); ok && len(v) > 0 {
		bs["D"] = v
		if bs["S"] == nil {
			bs["S"] = pdfName("D")
		}
	}
	if len(bs) > 0 {
		ad["BS"] = bs
	}
	if estilo == "cloudy" {
		be := pdfDict{"S": pdfName("C")}
		if v := valorDeXFDF(n.attr("intensity"), numeroXFDF); v != nil {
			be["I"] = v
		}
		ad["BE"] = be
	}
}

func hijoDeXFDF(h *nodoXML, ad pdfDict, en *PDFDoc) {
	switch h.local() {
	case "contents", "contents-richtext":
		cuerpo := h.primero("body")
		if cuerpo == nil {
			if ad["Contents"] == nil || h.local() == "contents" {
				ad["Contents"] = cadenaDeTexto(h.contenido())
			}
			return
		}
		ad["RC"] = cadenaDeTexto(`<?xml version="1.0"?>` + cuerpoEscrito(cuerpo))
		if ad["Contents"] == nil {
			ad["Contents"] = cadenaDeTexto(textoSinFormato(cuerpo))
		}
	case "defaultappearance":
		ad["DA"] = cadenaDeTexto(h.contenido())
	case "defaultstyle":
		ad["DS"] = cadenaDeTexto(h.contenido())
	case "vertices":
		if v, ok := numerosDeXFDF(strings.ReplaceAll(h.contenido(), ";", ",")); ok && len(v) >= 4 {
			ad["Vertices"] = v[:len(v)&^1]
		}
	case "inklist":
		var trazos pdfArray
		for _, g := range h.elementos("gesture") {
			if v, ok := numerosDeXFDF(strings.ReplaceAll(g.contenido(), ";", ",")); ok && len(v) >= 2 {
				trazos = append(trazos, v[:len(v)&^1])
			}
		}
		if len(trazos) > 0 {
			ad["InkList"] = trazos
		}
	case "appearance":
		datos, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(h.contenido()), ""))
		if err != nil {
			return
		}
		if raiz, err := leerXML(datos); err == nil && raiz.primero("DICT") != nil {
			ad["AP"] = diccionarioDeXML(raiz.primero("DICT"), en)
		}
	}
}

func cuerpoEscrito(n *nodoXML) string {
	var b bytes.Buffer
	n.escribir(&b)
	return b.String()
}

// textoSinFormato es lo que dice un <body>, con un salto entre párrafos.
func textoSinFormato(cuerpo *nodoXML) string {
	var b strings.Builder
	var recorrer func(n *nodoXML)
	recorrer = func(n *nodoXML) {
		for _, h := range n.hijos {
			switch {
			case h.crudo:
			case h.nombre == "":
				b.WriteString(h.texto)
			case h.local() == "br":
				b.WriteByte('\n')
			default:
				recorrer(h)
			}
		}
	}
	parrafos := cuerpo.elementos("")
	if len(parrafos) == 0 {
		return strings.TrimSpace(cuerpo.contenido())
	}
	for i, p := range parrafos {
		if i > 0 {
			b.WriteByte('\n')
		}
		recorrer(p)
	}
	return b.String()
}

func adjuntoDeXFDF(n, datos *nodoXML, en *PDFDoc) pdfObj {
	dict := pdfDict{"Type": pdfName("EmbeddedFile")}
	if f := datos.attr("filter"); f != "" {
		dict["Filter"] = pdfName(f)
	}
	if m := n.attr("mimetype"); m != "" {
		dict["Subtype"] = pdfName(m)
	}
	params := pdfDict{}
	if v, err := strconv.ParseInt(n.attr("size"), 10, 64); err == nil {
		params["Size"] = v
	}
	for atributo, clave := range map[string]pdfName{"creation": "CreationDate", "modification": "ModDate"} {
		if v := n.attr(atributo); v != "" {
			params[clave] = cadenaDeTexto(v)
		}
	}
	if suma := deHexadecimal(n.attr("checksum")); len(suma) > 0 {
		params["CheckSum"] = pdfString(suma)
	}
	if len(params) > 0 {
		dict["Params"] = params
	}
	cuerpo := datosDeXML(datos, dict)
	nombre := cadenaDeTexto(alMenos(UploadedDocumentName(n.attr("file")), "adjunto"))
	return pdfDict{"Type": pdfName("Filespec"), "F": nombre, "UF": nombre, "EF": pdfDict{"F": en.guardarFlujo(dict, cuerpo)}}
}

func valorDeXFDF(v string, clase claseXFDF) pdfObj {
	if v = strings.TrimSpace(v); v == "" {
		return nil
	}
	switch clase {
	case nombreXFDF:
		return pdfName(v)
	case numeroXFDF:
		if n, ok := numerosDeXFDF(v); ok && len(n) == 1 {
			return n[0]
		}
	case numerosXFDF:
		if n, ok := numerosDeXFDF(v); ok {
			return n
		}
	case colorXFDF:
		if n, err := strconv.ParseUint(strings.TrimPrefix(v, "#"), 16, 24); err == nil && len(v) == 7 {
			return pdfArray{float64(n>>16) / 255, float64(n>>8&0xFF) / 255, float64(n&0xFF) / 255}
		}
	default:
		return cadenaDeTexto(v)
	}
	return nil
}

// numerosDeXFDF lee una lista separada por comas; una coma de más al final no cuenta.
func numerosDeXFDF(s string) (pdfArray, bool) {
	var out pdfArray
	for parte := range strings.SplitSeq(s, ",") {
		if parte = strings.TrimSpace(parte); parte == "" {
			continue
		}
		v, err := strconv.ParseFloat(parte, 64)
		if err != nil || !finitos(v) {
			return nil, false
		}
		out = append(out, v)
	}
	return out, len(out) > 0
}
