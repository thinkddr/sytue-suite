// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/image/font/sfnt"
)

/*
LAS FUENTES QUE NO CASAN. Que una fuente vaya dentro no basta para archivar el documento: puede
faltarle una letra que se usa, medirla distinta de lo que dice el PDF, o no decir con la norma
en la mano qué letra es cada código. Cada lector sale del paso a su manera, y eso es lo que
PDF/A no admite (§6.2.11). Se rehace con las letras que pinta el nuestro y las anchuras del PDF,
como las que no van (pdfincrustar.go).

Las compuestas, vayan o no, se escriben solo con las letras que usa el documento: enteras son
miles.
*/

// usosDeFuentes son las letras que se escriben con cada fuente, por su código o su CID. La
// fuente, por el diccionario que la define.
type usosDeFuentes map[uintptr]map[uint32]glifo

func identidadDe(d pdfDict) uintptr { return reflect.ValueOf(d).Pointer() }

func (u usosDeFuentes) sumar(f *fuentePDF, glifos []glifo) {
	if u == nil || f.origen == nil {
		return
	}
	quien := identidadDe(f.origen)
	if u[quien] == nil {
		u[quien] = map[uint32]glifo{}
	}
	for _, g := range glifos {
		u[quien][g.codigo] = g
	}
}

// usadas son las letras que el documento escribe con una fuente.
func (x *letrasQueFaltan) usadas(doc *PDFDoc, fd pdfDict) map[uint32]glifo {
	usos, ya := x.usos[doc]
	if !ya {
		usos = usosDeFuentes{}
		for _, p := range doc.paginas {
			l := &lienzo{fuentes: map[string]*fuentePDF{}, texto: &recolectorTexto{}, usos: usos}
			_ = doc.recorrerTexto(p, l, true) // la página que no se lee tampoco se ve
		}
		x.usos[doc] = usos
	}
	return usos[identidadDe(fd)]
}

// rehacer da la fuente que va en la copia en lugar de esta. nil si vale la suya, o si no se
// sabe hacer otra, y entonces la copia no puede ser PDF/A.
func (x *letrasQueFaltan) rehacer(e *PDFEnsamblador, doc *PDFDoc, fd pdfDict) pdfDict {
	if x == nil || fd["BaseFont"] == nil {
		return nil
	}
	_, falta := doc.fuenteQueFalta(fd)
	compuesta := false
	switch sub, _ := doc.resolver(fd["Subtype"]).(pdfName); sub {
	case "Type0":
		compuesta = true
	case "Type1", "MMType1", "TrueType":
		if falta {
			return nil // se completa ya copiada (ajustar)
		}
	default:
		return nil
	}
	if !falta && !x.queCasen || len(x.usadas(doc, fd)) == 0 {
		return nil
	}
	if !falta && x.casa(doc, fd) {
		return nil
	}
	copia := pdfDict{"Type": pdfName("Font")}
	if compuesta {
		f, letras, ok := x.leerCompuesta(doc, fd)
		if !ok {
			x.sinRehacer(e, doc, fd, falta)
			return nil
		}
		x.escribirCompuesta(e, doc, f, letras, fd, copia)
	} else {
		f, letras, ok := x.leer(doc, fd)
		if !ok {
			x.sinRehacer(e, doc, fd, falta)
			return nil
		}
		copia["FontDescriptor"] = doc.rasgosDeFuente(fd)
		x.escribir(e, f, letras, copia)
	}
	if tu := fd["ToUnicode"]; tu != nil {
		copia["ToUnicode"] = e.copiarValor(doc, tu)
	}
	return copia
}

func (x *letrasQueFaltan) sinRehacer(e *PDFEnsamblador, doc *PDFDoc, fd pdfDict, falta bool) {
	if !falta && e.archivo != nil {
		n, _ := doc.resolver(fd["BaseFont"]).(pdfName)
		e.archivo.sinLetras[string(enUTF8(n))] = true
	}
}

// tieneRemedio dice si la copia puede llevar dentro una fuente que no va.
func (x *letrasQueFaltan) tieneRemedio(doc *PDFDoc, fd pdfDict) bool {
	if doc.resolver(fd["Subtype"]) == pdfName("Type0") {
		if len(x.usadas(doc, fd)) == 0 {
			return true
		}
		_, _, ok := x.leerCompuesta(doc, fd)
		return ok
	}
	_, _, ok := x.leer(doc, fd)
	return ok
}

// casa dice si el programa de una fuente trae cada letra que se usa, con la anchura que dice el
// PDF y donde manda la norma.
func (x *letrasQueFaltan) casa(doc *PDFDoc, fd pdfDict) bool {
	f := x.fuente(doc, fd)
	cara, _ := f.caraSfnt()
	if cara == nil || f.reserva || f.delSistema || f.cmap != nil && f.cmap.conBF {
		return false
	}
	if !doc.programaDondeToca(fd) || !doc.codificacionDeLaNorma(fd, f) {
		return false
	}
	mide := f.anchosDelPrograma()
	var buf sfnt.Buffer
	for c, g := range x.usadas(doc, fd) {
		gid, ok := f.indiceDeGlifo(cara, &buf, g)
		if !ok || gid == 0 || !f.loDiceLaNorma(byte(c&0xFF), uint16(gid)) {
			return false
		}
		// El último es el cuadro de la letra que falta, si hubo que copiarlo.
		if t := f.crudo; t != nil && len(t.simboloCero)+len(t.unicodeCero) > 0 && int(gid) == t.numGlifos-1 {
			return false
		}
		if ancho, ok := mide(uint16(gid)); !ok || math.Abs(ancho-g.ancho) > 1 {
			return false
		}
	}
	return true
}

// programaDondeToca dice si el fichero de la fuente es de lo que dice ser y va en la entrada que
// le toca (ISO 32000-1, tabla 126).
func (d *PDFDoc) programaDondeToca(fd pdfDict) bool {
	if arr, ok := d.resolver(fd["DescendantFonts"]).(pdfArray); ok && len(arr) > 0 {
		fd, _ = d.resolver(arr[0]).(pdfDict)
		if _, mapa := d.resolver(fd["CIDToGIDMap"]).(*pdfStream); mapa && d.resolver(fd["Subtype"]) != pdfName("CIDFontType2") {
			return false // es de las TrueType: a otra, unos le hacen caso y otros no
		}
	}
	sub, _ := d.resolver(fd["Subtype"]).(pdfName)
	desc, _ := d.resolver(fd["FontDescriptor"]).(pdfDict)
	for _, k := range []pdfName{"FontFile", "FontFile2", "FontFile3"} {
		if st, ok := d.resolver(desc[k]).(*pdfStream); ok {
			b, err := d.datosDeFlujo(st)
			return err == nil && len(b) >= 4 && d.programaDeLaEntrada(k, sub, st.Dict, b)
		}
	}
	return false
}

// programaDeLaEntrada dice si b es un programa de los que van en la entrada k de una fuente sub.
func (d *PDFDoc) programaDeLaEntrada(k, sub pdfName, dict pdfDict, b []byte) bool {
	esTrueType := sub == "TrueType" || sub == "CIDFontType2"
	firma := string(b[:4])
	deTrueType := firma == "\x00\x01\x00\x00" || firma == "true"
	switch {
	case k == "FontFile":
		len1, _ := numeroPDF(d.resolver(dict["Length1"]))
		return sub != "CIDFontType0" && !esTrueType && (b[0] == '%' || b[0] == 0x80) && type1Cifrada(b, int(len1))
	case k == "FontFile2":
		return esTrueType && deTrueType && cmapEntera(datosTablaSfnt(b, "cmap"))
	case d.resolver(dict["Subtype"]) == pdfName("OpenType"):
		return firma == "OTTO" || esTrueType && deTrueType
	default:
		return !esTrueType && b[0] == 1
	}
}

// type1Cifrada dice si las letras de una Type 1 van cifradas, como manda su norma: sin cifrar
// (/lenIV -1) las leen Acrobat y casi todos, pero no todos.
func type1Cifrada(b []byte, len1 int) bool {
	_, cifrado := partirType1(quitarSegmentosPFB(b), len1)
	m := reLenIV.FindSubmatch(descifrarType1(cifrado, 55665, 4))
	return len(m) < 2 || m[1][0] != '-'
}

// cmapEntera dice si cada tabla de caracteres cabe donde dice que está. Sin ninguna, también vale.
func cmapEntera(cmap []byte) bool {
	if len(cmap) < 4 {
		return true
	}
	be := binary.BigEndian
	for i := range int(be.Uint16(cmap[2:])) {
		if len(cmap) < 12+8*i {
			return false
		}
		donde := uint64(be.Uint32(cmap[8+8*i:]))
		if donde+12 > uint64(len(cmap)) {
			return false
		}
		largo := uint64(be.Uint16(cmap[donde+2:]))
		if be.Uint16(cmap[donde:]) >= 8 {
			largo = uint64(be.Uint32(cmap[donde+4:]))
		}
		if largo < 6 || donde+largo > uint64(len(cmap)) {
			return false
		}
	}
	return true
}

// codificacionDeLaNorma dice si una TrueType simple declara sus letras como pide PDF/A
// (§6.2.11.6): la de símbolos, sin /Encoding; las demás, con una de las dos que valen.
func (d *PDFDoc) codificacionDeLaNorma(fd pdfDict, f *fuentePDF) bool {
	if d.resolver(fd["Subtype"]) != pdfName("TrueType") || f.crudo == nil {
		return true
	}
	enc := d.resolver(fd["Encoding"])
	if f.simbolica {
		return enc == nil && (f.crudo.tieneSimbolo || !f.crudo.tieneUnicode || !f.crudo.tieneMac)
	}
	if dict, ok := enc.(pdfDict); ok {
		enc = d.resolver(dict["BaseEncoding"])
		if len(f.nombresSimple) > 0 && !f.crudo.tieneUnicode {
			return false
		}
		for _, n := range f.nombresSimple {
			if _, ok := runaDeNombreGlifo(n); !ok {
				return false
			}
		}
	}
	return enc == pdfName("WinAnsiEncoding") || enc == pdfName("MacRomanEncoding")
}

// loDiceLaNorma dice si a un código le toca ese glifo sin ninguna de las licencias que nos
// tomamos al pintar (ISO 32000-1, §9.6.6.4).
func (f *fuentePDF) loDiceLaNorma(c byte, gid uint16) bool {
	switch t := f.crudo; {
	case f.dosBytes || t == nil:
		return true
	case f.simbolica:
		if t.tieneSimbolo {
			g, ok := t.buscarSimbolo30(c)
			return ok && g == gid
		}
		return gid == t.macRomanAGid[c]
	default:
		if g := t.buscarPorUnicodeOMac(f.runaEncodingSimple(c)); g != 0 {
			return g == gid
		}
		return gid == t.nombreAGid[f.nombresSimple[c]]
	}
}

// anchosDelPrograma mide un glifo con lo que dice el programa de la fuente, en milésimas.
func (f *fuentePDF) anchosDelPrograma() func(gid uint16) (float64, bool) {
	head := datosTablaSfnt(f.programa, "head")
	if len(head) < 20 {
		return func(uint16) (float64, bool) { return 0, false }
	}
	upem := float64(max(1, binary.BigEndian.Uint16(head[18:])))
	if cff := datosTablaSfnt(f.programa, "CFF "); cff != nil {
		prog, err := leerProgramasCFFEn(cff, upem)
		return func(gid uint16) (float64, bool) {
			if err != nil || int(gid) >= len(prog.glifos) {
				return 0, false
			}
			in := interpreteType2{prog: prog, fd: prog.fd(int(gid))}
			if in.correr(prog.glifos[gid], 0) != nil {
				return 0, false
			}
			return in.ancho * in.fd.escala[0] / upem * milesimas, true
		}
	}
	hhea, hmtx, maxp := datosTablaSfnt(f.programa, "hhea"), datosTablaSfnt(f.programa, "hmtx"), datosTablaSfnt(f.programa, "maxp")
	return func(gid uint16) (float64, bool) {
		if len(hhea) < 36 || len(maxp) < 6 || gid >= binary.BigEndian.Uint16(maxp[4:]) {
			return 0, false
		}
		donde := 4 * (min(int(gid)+1, int(binary.BigEndian.Uint16(hhea[34:]))) - 1)
		if donde < 0 || donde+2 > len(hmtx) {
			return 0, false
		}
		return float64(binary.BigEndian.Uint16(hmtx[donde:])) / upem * milesimas, true
	}
}

// rasgosDeFuente son lo que dice su descriptor de cómo es, sin nada de su programa.
func (d *PDFDoc) rasgosDeFuente(fd pdfDict) pdfDict {
	desc, _ := d.resolver(fd["FontDescriptor"]).(pdfDict)
	out := pdfDict{}
	for _, k := range []pdfName{
		"Flags", "ItalicAngle", "StemV", "StemH", "Ascent", "Descent", "Leading", "CapHeight", "XHeight",
		"AvgWidth", "MaxWidth", "FontFamily", "FontStretch", "FontWeight",
	} {
		switch v := d.resolver(desc[k]).(type) {
		case int64, float64, pdfName, pdfString:
			out[k] = v
		}
	}
	return out
}

// letraDeCompuesta es lo que dibuja un CID.
type letraDeCompuesta struct {
	cid   int
	ancho float64
	forma []segmentoT1
}

// leerCompuesta da las letras que el documento usa de una compuesta, por su CID en la copia.
// false, y queda apuntada, si no se sabe cómo es alguna.
func (x *letrasQueFaltan) leerCompuesta(doc *PDFDoc, fd pdfDict) (*fuentePDF, []letraDeCompuesta, bool) {
	f := x.fuente(doc, fd)
	f.caraSfnt()
	usadas := x.usadas(doc, fd)
	out := make([]letraDeCompuesta, 0, len(usadas))
	for _, c := range slices.Sorted(maps.Keys(usadas)) {
		g := usadas[c]
		forma, ok := x.forma(doc, f, g)
		cid := int(c)
		if c == 0 {
			// El 0 es la letra que falta, y no se puede usar: se le da otro número.
			cid = cidDelCero(usadas)
			ok = ok && f.cmap == nil
		}
		// De una letra que no va dentro y no se sabe cuál es, no hay dibujo que valga.
		if !ok || cid >= maxCID || f.reserva && (g.texto == "" || g.texto == "\u200b") {
			if nombre, falta := doc.fuenteQueFalta(fd); falta {
				x.faltan[nombre] = true
			}
			return f, nil, false
		}
		out = append(out, letraDeCompuesta{cid: cid, ancho: max(g.ancho, 0), forma: forma})
	}
	slices.SortFunc(out, func(a, b letraDeCompuesta) int { return a.cid - b.cid })
	return f, out, true
}

func hayLetra(usadas map[uint32]glifo, cid int) bool {
	_, hay := usadas[uint32(cid)] //nolint:gosec // G115: un CID, que no pasa de 16 bits
	return hay
}

// escribirCompuesta deja la fuente con su programa dentro.
func (x *letrasQueFaltan) escribirCompuesta(e *PDFEnsamblador, doc *PDFDoc, f *fuentePDF, letras []letraDeCompuesta, fd, copia pdfDict) {
	caja := cajaDeLetras{}
	cids, cs := append(make([]int, 0, 1+len(letras)), 0), append(make([][]byte, 0, 1+len(letras)), []byte{139, 14})
	anchos := make(pdfArray, 0, 2*len(letras))
	for _, l := range letras {
		caja.sumar(l.forma)
		cids, cs = append(cids, l.cid), append(cs, charstringDeLetra(l.forma, l.ancho))
		anchos = append(anchos, int64(l.cid), pdfArray{l.ancho})
	}
	nombre := f.nombreDeCompletada()
	arr, _ := doc.resolver(fd["DescendantFonts"]).(pdfArray)
	suya := pdfDict{}
	if len(arr) > 0 {
		suya, _ = doc.resolver(arr[0]).(pdfDict)
	}
	coleccion := pdfObj(pdfDict{"Registry": pdfString("Adobe"), "Ordering": pdfString("Identity"), "Supplement": int64(0)})
	usadas := x.usadas(doc, fd)
	switch _, ceros := usadas[0]; {
	case ceros:
		copia["Encoding"] = e.tablaDeCodigos(sinElCero(cidDelCero(usadas)), f.vertical)
	case f.cmap != nil && f.cmap.conBF:
		copia["Encoding"] = e.tablaDeCodigos(f.cmap, f.vertical)
	default:
		copia["Encoding"] = e.copiarValor(doc, fd["Encoding"])
		if v := suya["CIDSystemInfo"]; v != nil {
			coleccion = e.copiarValor(doc, v)
		}
	}
	programa := x.programa(e, "CIDFontType0C", armarCFFCid(nombreParaCFF(nombre), cids, cs))
	desc := e.reservar()
	e.cuerpos[desc-1] = objetoSalida{valor: f.descriptorCompletado(doc.rasgosDeFuente(suya), nombre, caja.comoPDF(), programa)}
	descendiente := pdfDict{
		"Type": pdfName("Font"), "Subtype": pdfName("CIDFontType0"), "BaseFont": pdfName(nombre), "CIDSystemInfo": coleccion,
		"FontDescriptor": pdfRef{Num: desc}, "W": anchos,
	}
	for _, k := range []pdfName{"DW2", "W2"} {
		if v := suya[k]; v != nil {
			descendiente[k] = e.copiarValor(doc, v)
		}
	}
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: descendiente}
	copia["Subtype"], copia["BaseFont"], copia["DescendantFonts"] = pdfName("Type0"), pdfName(nombre), pdfArray{pdfRef{Num: num}}
}

func cidDelCero(usadas map[uint32]glifo) int {
	cid := 1
	for hayLetra(usadas, cid) {
		cid++
	}
	return cid
}

// sinElCero es la tabla de códigos que da a cada uno su número, menos al 0, que pasa a ser `cid`.
func sinElCero(cid int) *cmapCodigos {
	return &cmapCodigos{
		espacios: []espacioCodigos{{n: 2, hi: [4]byte{0xFF, 0xFF}}},
		cids:     map[uint32]uint32{0: uint32(cid)}, //nolint:gosec // G115: menos de maxCID
		rangos:   []rangoCID{{n: 2, desde: 1, hasta: maxCID, base: 1}},
	}
}

// tablaDeCodigos la escribe en la copia (§9.7.5.4).
func (e *PDFEnsamblador) tablaDeCodigos(c *cmapCodigos, vertical bool) pdfRef {
	nombre, modo := "Sytue-H", int64(0)
	if vertical {
		nombre, modo = "Sytue-V", 1
	}
	espacios, letras, rangos := make([]string, 0, len(c.espacios)), make([]string, 0, len(c.cids)), make([]string, 0, len(c.rangos))
	for _, s := range c.espacios {
		espacios = append(espacios, fmt.Sprintf("<%x> <%x>", s.lo[:s.n], s.hi[:s.n]))
	}
	for _, codigo := range slices.Sorted(maps.Keys(c.cids)) {
		letras = append(letras, fmt.Sprintf("<%0*x> %d", 2*c.bytesDe(codigo), codigo, c.cids[codigo]))
	}
	for _, r := range c.rangos {
		rangos = append(rangos, fmt.Sprintf("<%0*x> <%0*x> %d", 2*r.n, r.desde, 2*r.n, r.hasta, r.base))
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, `/CIDInit /ProcSet findresource begin
12 dict begin
begincmap
/CIDSystemInfo 3 dict dup begin /Registry (Adobe) def /Ordering (Identity) def /Supplement 0 def end def
/CMapName /%s def
/CMapType 1 def
/WMode %d def
`, nombre, modo)
	for _, bloque := range []struct {
		que    string
		lineas []string
	}{{"codespacerange", espacios}, {"cidrange", rangos}, {"cidchar", letras}} {
		for l := range slices.Chunk(bloque.lineas, 100) {
			fmt.Fprintf(&b, "%d begin%s\n%s\nend%s\n", len(l), bloque.que, strings.Join(l, "\n"), bloque.que)
		}
	}
	b.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\n" + strings.Repeat("end\n", 2))
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: pdfDict{
		"Type": pdfName("CMap"), "CMapName": pdfName(nombre), "WMode": modo,
		"CIDSystemInfo": pdfDict{"Registry": pdfString("Adobe"), "Ordering": pdfString("Identity"), "Supplement": int64(0)},
		"Filter":        pdfName("FlateDecode"),
	}, flujo: comprimirFlateAlMaximo(b.Bytes()), esFlujo: true}
	return pdfRef{Num: num}
}

// bytesDe son los que ocupa un código: los del primer espacio que lo contiene.
func (c *cmapCodigos) bytesDe(codigo uint32) int {
	for _, s := range c.espacios {
		dentro := s.n == 4 || codigo>>(8*s.n) == 0
		for i := range s.n {
			b := byte(codigo >> (8 * (s.n - 1 - i)) & 0xFF)
			dentro = dentro && b >= s.lo[i] && b <= s.hi[i]
		}
		if dentro {
			return s.n
		}
	}
	return 2
}
