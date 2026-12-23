// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// CFF SUELTO (/FontFile3 /Type1C y /CIDFontType0C) envuelto en OpenType.
//
// Es como incrustan sus fuentes Acrobat Distiller, InDesign, Chrome y casi todo
// lo que pasa por la Adobe PDF Library. Un CFF suelto no lo abre ni un navegador
// ni `x/image/font/sfnt`: hay que meterlo en un contenedor OpenType (`OTTO`) con
// las tablas que piden (head, hhea, hmtx, maxp, name, OS/2, post y cmap). Sin
// esto se pintaba con la letra de reserva —otra forma, y en una fuente de
// símbolos otros glifos—: el 28 % de las páginas con estas fuentes salía mal
// contra Poppler en la medida de scripts/certipdf-compat.
//
// Se lee de la norma lo justo (Adobe TN 5176, «The Compact Font Format»): las
// INDEX de cabecera, el Top DICT, el charset (qué nombre o qué CID tiene cada
// glifo) y la codificación propia. Los contornos no se tocan: los interpreta
// quien abra el OpenType.
package pdf

import (
	"encoding/binary"
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
)

var errCFF = errors.New("pdf: CFF ilegible")

// infoCFF es lo que hace falta del CFF para envolverlo.
type infoCFF struct {
	numGlifos int
	cid       bool
	nombres   []string // fuente simple: nombre de cada glifo, por índice
	cids      []int    // fuente CID: CID de cada glifo, por índice
	propia    map[byte]int
	upem      int
}

// indiceCFF lee una INDEX (§5) y devuelve sus elementos y dónde acaba.
func indiceCFF(b []byte, pos int) ([][]byte, int, error) {
	if pos+2 > len(b) {
		return nil, 0, errCFF
	}
	n := int(binary.BigEndian.Uint16(b[pos:]))
	if n == 0 {
		return nil, pos + 2, nil
	}
	if pos+3 > len(b) {
		return nil, 0, errCFF
	}
	tam := int(b[pos+2])
	if tam < 1 || tam > 4 {
		return nil, 0, errCFF
	}
	offs := pos + 3
	datos := offs + (n+1)*tam - 1 // los desplazamientos cuentan desde 1
	if datos >= len(b) {
		return nil, 0, errCFF
	}
	leer := func(i int) int {
		v := 0
		for j := range tam {
			v = v<<8 | int(b[offs+i*tam+j])
		}
		return v
	}
	out := make([][]byte, n)
	for i := range n {
		a, z := datos+leer(i), datos+leer(i+1)
		if a < datos || z < a || z > len(b) {
			return nil, 0, errCFF
		}
		out[i] = b[a:z]
	}
	return out, datos + leer(n), nil
}

// dictCFF lee un DICT (§4): operadores de uno o dos bytes (12 x → 1200+x) con
// sus operandos delante.
func dictCFF(b []byte) map[int][]float64 {
	d := map[int][]float64{}
	pila := make([]float64, 0, 6)
	for i := 0; i < len(b); {
		c := int(b[i])
		switch {
		case c <= 21:
			op := c
			i++
			if c == 12 && i < len(b) {
				op = 1200 + int(b[i])
				i++
			}
			d[op] = pila
			pila = make([]float64, 0, 6)
		case c == 28 && i+2 < len(b):
			pila = append(pila, float64(int16(binary.BigEndian.Uint16(b[i+1:])))) //nolint:gosec // G115: el DICT guarda un entero con signo de 16 bits
			i += 3
		case c == 29 && i+4 < len(b):
			pila = append(pila, float64(int32(binary.BigEndian.Uint32(b[i+1:])))) //nolint:gosec // G115: idem, de 32 bits
			i += 5
		case c == 30:
			v, n := realCFF(b[i+1:])
			pila = append(pila, v)
			i += 1 + n
		case c >= 32 && c <= 246:
			pila = append(pila, float64(c-139))
			i++
		case c >= 247 && c <= 250 && i+1 < len(b):
			pila = append(pila, float64((c-247)*256+int(b[i+1])+108))
			i += 2
		case c >= 251 && c <= 254 && i+1 < len(b):
			pila = append(pila, float64(-(c-251)*256-int(b[i+1])-108))
			i += 2
		default:
			return d
		}
	}
	return d
}

// realCFF lee un número real de medios bytes (§4, tabla 5).
func realCFF(b []byte) (float64, int) {
	var s strings.Builder
	for i, x := range b {
		for _, n := range [2]byte{x >> 4, x & 15} {
			switch {
			case n <= 9:
				s.WriteByte('0' + n)
			case n == 0xa:
				s.WriteByte('.')
			case n == 0xb:
				s.WriteByte('E')
			case n == 0xc:
				s.WriteString("E-")
			case n == 0xe:
				s.WriteByte('-')
			case n == 0xf:
				v, err := strconv.ParseFloat(s.String(), 64)
				if err != nil {
					return 0, i + 1
				}
				return v, i + 1
			}
		}
	}
	return 0, len(b)
}

func leerCFF(b []byte) (*infoCFF, error) {
	if len(b) < 4 || b[0] != 1 {
		return nil, errCFF
	}
	pos := int(b[2])
	_, pos, err := indiceCFF(b, pos) // nombres
	if err != nil {
		return nil, err
	}
	tops, pos, err := indiceCFF(b, pos)
	if err != nil || len(tops) == 0 {
		return nil, errCFF
	}
	cadenas, _, err := indiceCFF(b, pos)
	if err != nil {
		return nil, err
	}
	top := dictCFF(tops[0])
	cs := top[17]
	if len(cs) != 1 {
		return nil, errCFF
	}
	glifos, _, err := indiceCFF(b, int(cs[0]))
	if err != nil || len(glifos) == 0 {
		return nil, errCFF
	}
	info := &infoCFF{numGlifos: len(glifos), upem: upemEfectivoCFF(b, top)}
	_, info.cid = top[1230] // ROS
	sids, err := charsetCFF(b, top, info.numGlifos)
	if err != nil {
		return nil, err
	}
	if info.cid {
		info.cids = sids
		return info, nil
	}
	info.nombres = make([]string, len(sids))
	for gid, sid := range sids {
		switch {
		case sid < len(cadenasEstandarCFF):
			info.nombres[gid] = cadenasEstandarCFF[sid]
		case sid-len(cadenasEstandarCFF) < len(cadenas):
			info.nombres[gid] = string(cadenas[sid-len(cadenasEstandarCFF)])
		}
	}
	info.propia = codificacionCFF(b, top, sids)
	return info, nil
}

// upemEfectivoCFF calcula las unidades por em combinando `FontMatrix` de Top
// DICT y, en una fuente CID, `FDArray[0]` (TN 5176 §18, como en text_clip_cff_cid.pdf).
func upemEfectivoCFF(b []byte, top map[int][]float64) int {
	topM := top[1207]
	var fdM []float64
	if fda := top[1236]; len(fda) == 1 && fda[0] >= 0 && int(fda[0]) < len(b) {
		if fds, _, err := indiceCFF(b, int(fda[0])); err == nil && len(fds) > 0 {
			fdM = dictCFF(fds[0])[1207]
		}
	}
	if len(topM) >= 4 && topM[0] > 0 {
		if len(fdM) >= 4 && fdM[0] > 0 {
			if u := int(math.Round(1 / (topM[0] * fdM[0]))); u >= 16 && u <= 16384 {
				return u
			}
		}
		if u := int(math.Round(1 / topM[0])); u >= 16 && u <= 16384 {
			return u
		}
	} else if len(fdM) >= 4 && fdM[0] > 0 {
		if u := int(math.Round(1 / fdM[0])); u >= 16 && u <= 16384 {
			return u
		}
		if u := int(math.Round(1 / (0.001 * fdM[0]))); u >= 16 && u <= 16384 {
			return u
		}
	}
	return 1000
}

// charsetCFF devuelve el SID (o el CID) de cada glifo (§13). El glifo 0 es
// siempre .notdef.
func charsetCFF(b []byte, top map[int][]float64, n int) ([]int, error) {
	out := make([]int, n)
	off := 0
	if v := top[15]; len(v) == 1 {
		off = int(v[0])
	}
	if off == 0 { // ISOAdobe: el glifo i es el SID i
		for i := range out {
			out[i] = i
		}
		return out, nil
	}
	if off <= 2 || off >= len(b) {
		return nil, errCFF // Expert y ExpertSubset: no aparecen en un PDF de verdad
	}
	p := off + 1
	u16 := func() int {
		if p+2 > len(b) {
			p = len(b) + 1
			return 0
		}
		v := int(binary.BigEndian.Uint16(b[p:]))
		p += 2
		return v
	}
	switch b[off] {
	case 0:
		for g := 1; g < n; g++ {
			out[g] = u16()
		}
	case 1, 2:
		for g := 1; g < n && p < len(b); {
			primero := u16()
			var quedan int
			if b[off] == 1 {
				if p >= len(b) {
					break
				}
				quedan = int(b[p])
				p++
			} else {
				quedan = u16()
			}
			for k := 0; k <= quedan && g < n; k++ {
				out[g] = primero + k
				g++
			}
		}
	default:
		return nil, errCFF
	}
	if p > len(b) {
		return nil, errCFF
	}
	return out, nil
}

// codificacionCFF es la codificación propia de una fuente simple (§12): código →
// glifo. La 0 es la estándar de Adobe y la 1, la experta, que llevan las
// fuentes de versalitas y cifras antiguas (TimesNRExpertMT en issue8586.pdf de
// pdf.js, donde «a» es la A versalita).
func codificacionCFF(b []byte, top map[int][]float64, sids []int) map[byte]int {
	gidDeSID := make(map[int]int, len(sids))
	for g, s := range sids {
		gidDeSID[s] = g
	}
	out := map[byte]int{}
	off := 0
	if v := top[16]; len(v) == 1 {
		off = int(v[0])
	}
	if off == 0 || off == 1 {
		predefinida := codificacionEstandarCFF
		if off == 1 {
			predefinida = codificacionExpertaCFF
		}
		for c, sid := range predefinida {
			if g, ok := gidDeSID[sid]; ok {
				out[c] = g
			}
		}
		return out
	}
	if off >= len(b) {
		return out
	}
	formato, p := b[off], off+1
	if p >= len(b) {
		return out
	}
	switch formato & 0x7f {
	case 0:
		n := int(b[p])
		for g := 1; g <= n && p+g < len(b); g++ {
			out[b[p+g]] = g
		}
		p += 1 + n
	case 1:
		n, g := int(b[p]), 1
		p++
		for r := 0; r < n && p+1 < len(b); r++ {
			primero, quedan := int(b[p]), int(b[p+1])
			p += 2
			for k := 0; k <= quedan && primero+k < 256; k++ {
				out[byte((primero+k)&0xFF)] = g
				g++
			}
		}
	}
	if formato&0x80 != 0 {
		suplementosCFF(b, p, gidDeSID, out)
	}
	return out
}

// suplementosCFF añade los suplementos de la codificación: código → SID.
func suplementosCFF(b []byte, p int, gidDeSID map[int]int, out map[byte]int) {
	if p >= len(b) {
		return
	}
	n := int(b[p])
	p++
	for i := 0; i < n && p+2 < len(b); i++ {
		if g, ok := gidDeSID[int(binary.BigEndian.Uint16(b[p+1:]))]; ok {
			out[b[p]] = g
		}
		p += 3
	}
}

// envolverCFF devuelve el CFF dentro de un OpenType que abren el navegador y el
// rasterizador, con la cmap que cada uno necesita:
//
//   - Unicode → glifo, para el `<text>` del SVG y para buscar por carácter;
//   - U+F000 + código → glifo en una fuente simple, que es por donde el PNG
//     busca primero un código suelto (indiceDeGlifo);
//   - y en una compuesta, f.cidAGid: el CID no es el índice de glifo en un CFF.
func (f *fuentePDF) envolverCFF(cff []byte) ([]byte, bool) {
	info, err := leerCFF(cff)
	if err != nil || info.numGlifos > 0xFFFF {
		return nil, false
	}
	inverso := map[uint16]uint16{}
	anchos := make([]float64, info.numGlifos) // en milésimas de em
	switch {
	case info.cid:
		f.cmapCID(info, inverso, anchos)
	case f.dosBytes:
		f.cmapType0SobreSimpleCFF(info, anchos)
	default:
		f.cmapSimpleCFF(info, inverso, anchos)
	}
	otf := sfntNuevo(0x4F54544F, "CFF ", cff)
	tablas := tablasMetricasCFF(info, anchos)
	for _, tag := range []string{"head", "hhea", "hmtx", "maxp", "name"} {
		var ok bool
		if otf, ok = reemplazarTablaSfnt(otf, tag, tablas[tag]); !ok {
			return nil, false
		}
	}
	otf = f.completarMetadatosTTF(otf)
	if info.cid || f.dosBytes {
		return f.reescribirCmapCompuesta(otf, info.numGlifos)
	}
	if len(inverso) == 0 {
		inverso[0xE000] = 0
	}
	return reescribirCmapUnicodeTTF(otf, inverso)
}

// cmapType0SobreSimpleCFF cubre un Type0/CIDFontType0 cuyo programa incrustado
// es una Type 1 o CFF no CID-keyed (como en issue11740_reduced.pdf).
func (f *fuentePDF) cmapType0SobreSimpleCFF(info *infoCFF, anchos []float64) {
	if len(f.cidAGid) == 0 {
		f.cidAGid = tablaCidSobreSimpleCFF(info, f.cidEsGlifo)
	}
	if len(f.gidARuna) == 0 {
		f.gidARuna = runasDeNombresCFF(info)
	}
	for c, w := range f.anchos {
		if gid, ok := f.gidDeCID(c); ok && int(gid) < len(anchos) {
			anchos[gid] = w
		}
	}
}

// tablaCidSobreSimpleCFF da el glifo de cada CID: el mismo índice si
// cidEsGlifo y, si no, el de su codificación cuando la tiene.
func tablaCidSobreSimpleCFF(info *infoCFF, cidEsGlifo bool) []byte {
	mayor := max(info.numGlifos-1, 255)
	tabla := make([]byte, 2*(mayor+1))
	for cid := 0; cid <= mayor; cid++ {
		gid := 0
		if cid < 256 && !cidEsGlifo {
			if gp, ok := info.propia[byte(cid)]; ok && gp < info.numGlifos {
				gid = gp
			}
		}
		if gid == 0 && cid < info.numGlifos {
			gid = cid
		}
		binary.BigEndian.PutUint16(tabla[2*cid:], uint16(gid)) //nolint:gosec // gid < numGlifos <= 0xFFFF
	}
	return tabla
}

func runasDeNombresCFF(info *infoCFF) map[uint16]rune {
	out := map[uint16]rune{}
	for g, nom := range info.nombres {
		if g <= 0 || g >= info.numGlifos {
			continue
		}
		if r, ok := runaDeNombreGlifo(nom); ok && esRunaTextoUtil(r) {
			out[uint16(g)] = r //nolint:gosec // g < numGlifos <= 0xFFFF
		}
	}
	return out
}

// cmapCID resuelve una fuente compuesta: el código es el CID, y el charset dice
// qué glifo es cada CID.
func (f *fuentePDF) cmapCID(info *infoCFF, inverso map[uint16]uint16, anchos []float64) {
	gidDeCID := make(map[uint32]int, len(info.cids))
	mayor := 0
	for g, c := range info.cids {
		gidDeCID[uint32(c)] = g //nolint:gosec // G115: un CID cabe en 16 bits
		mayor = max(mayor, c)
	}
	// La tabla CID → glifo, en el formato de /CIDToGIDMap: dos bytes por CID.
	tabla := make([]byte, 2*(mayor+1))
	for c, g := range gidDeCID {
		binary.BigEndian.PutUint16(tabla[2*c:], uint16(g)) //nolint:gosec // G115: g < numGlifos ≤ 0xFFFF
	}
	f.cidAGid = tabla
	for c, t := range f.aUnicode {
		r := []rune(t)
		if g, ok := gidDeCID[c]; ok && len(r) == 1 && r[0] <= 0xFFFF {
			inverso[uint16(r[0])] = uint16(g) //nolint:gosec // G115: comprobado arriba
		}
	}
	for c, w := range f.anchos {
		if g, ok := gidDeCID[c]; ok {
			anchos[g] = w
		}
	}
}

// cmapSimpleCFF resuelve una fuente simple: cada código se busca por nombre
// explícito de /Differences, por la letra que el PDF dice que es y, si no casa
// (o es simbólica), por la codificación propia del CFF.
func (f *fuentePDF) cmapSimpleCFF(info *infoCFF, inverso map[uint16]uint16, anchos []float64) {
	gidDeNombre, gidDeRuna := indicesNombresCFF(info)
	for c := range 256 {
		gl := f.glifoDe(uint32(c), false)
		g, ok := f.buscarGlifoSimpleCFF(byte(c), primeraRuna(gl.texto), info, gidDeNombre, gidDeRuna)
		if !ok {
			continue
		}
		if g > 0 {
			f.simpleGid[c] = uint16(g) //nolint:gosec // G115: g < numGlifos <= 0xFFFF
		}
		inverso[uint16(0xE000+c)] = uint16(g) //nolint:gosec // G115: g < numGlifos <= 0xFFFF
		inverso[uint16(0xF000+c)] = uint16(g) //nolint:gosec // G115: g < numGlifos <= 0xFFFF
		rs := []rune(gl.texto)
		if len(rs) == 1 && rs[0] > 0 && rs[0] <= 0xFFFF && rs[0] != 0xFFFD {
			u := uint16(rs[0]) //nolint:gosec // G115: rs[0] <= 0xFFFF
			if _, ya := inverso[u]; !ya {
				inverso[u] = uint16(g) //nolint:gosec // G115: idem
			}
		}
		anchos[g] = gl.ancho
	}
}

func indicesNombresCFF(info *infoCFF) (map[string]int, map[rune]int) {
	gidDeNombre := make(map[string]int, len(info.nombres))
	gidDeRuna := map[rune]int{}
	for g, n := range info.nombres {
		if n != "" && n != ".notdef" {
			if _, ya := gidDeNombre[n]; !ya {
				gidDeNombre[n] = g
			}
		}
		r, ok := runaDeNombreGlifo(n)
		if !ok {
			r, ok = nombresAcentuados[n]
		}
		if ok {
			if _, ya := gidDeRuna[r]; !ya {
				gidDeRuna[r] = g
			}
		}
	}
	return gidDeNombre, gidDeRuna
}

// buscarGlifoSimpleCFF: un nombre de /Differences que la fuente tiene manda
// siempre, también en una simbólica: modifica la codificación propia de la
// Type 1, no al revés (bug1157493.pdf pintaba «aaNET:aa» por «net:»). Después,
// la letra del código y la codificación propia, en el orden que pide /Flags.
func (f *fuentePDF) buscarGlifoSimpleCFF(c byte, r rune, info *infoCFF, porNom map[string]int, porRuna map[rune]int) (int, bool) {
	if nom := f.nombresSimple[c]; nom != "" {
		if g, ok := porNom[nom]; ok {
			return g, true
		}
	}
	if !f.simbolica {
		if g, ok := porRuna[r]; ok {
			return g, true
		}
	}
	if gp, ok := info.propia[c]; ok {
		return gp, true
	}
	if f.simbolica {
		// Un código que la codificación no define no pinta nada en una
		// simbólica, aunque /ToUnicode o la WinAnsi de respaldo digan qué letra
		// es (issue6721_reduced.pdf: 0xE0 en una Type 1 con la StandardEncoding,
		// que no lo define; PDFium y Poppler dejan el hueco, también con un «à»
		// en /ToUnicode). Con /WinAnsiEncoding sí lo pintan.
		if _, ok := f.simple[c]; !ok && f.codificacionCompleta {
			return 0, false
		}
		g, ok := porRuna[r]
		return g, ok
	}
	return 0, false
}

// sfntNuevo arma un sfnt de una sola tabla, para ir añadiendo las demás con
// reemplazarTablaSfnt.
func sfntNuevo(version uint32, tag string, datos []byte) []byte {
	be := binary.BigEndian
	out := make([]byte, 28, 28+len(datos)+4)
	be.PutUint32(out[0:], version)
	be.PutUint16(out[4:], 1)  // una tabla
	be.PutUint16(out[6:], 16) // searchRange
	copy(out[12:16], tag)
	be.PutUint32(out[16:], sumaSfnt(datos))
	be.PutUint32(out[20:], 28)
	be.PutUint32(out[24:], uint32(len(datos))) //nolint:gosec // G115: acotado por maxFuenteIncrustada
	return append(out, datos...)
}

// tablasMetricasCFF son las tablas mínimas de un OpenType con contornos CFF: los
// avances salen de las anchuras del PDF, que son las que mandan al pintar.
func tablasMetricasCFF(info *infoCFF, anchos []float64) map[string][]byte {
	be := binary.BigEndian
	u := float64(info.upem)
	n := info.numGlifos
	head := make([]byte, 54)
	be.PutUint32(head[0:], 0x00010000)
	be.PutUint32(head[12:], 0x5F0F3CF5)
	be.PutUint16(head[16:], 3)
	be.PutUint16(head[18:], uint16(info.upem)) //nolint:gosec // G115: 16..16384
	be.PutUint16(head[44:], 0)                 // macStyle
	be.PutUint16(head[46:], 8)
	be.PutUint16(head[48:], 2)
	hmtx := make([]byte, 4*n)
	maxAvance := 0
	for g, w := range anchos {
		a := int(math.Round(w / 1000 * u))
		if a < 0 || a > 0xFFFF {
			a = 0
		}
		maxAvance = max(maxAvance, a)
		be.PutUint16(hmtx[4*g:], uint16(a)) //nolint:gosec // G115: acotado arriba
	}
	sube, baja := int16(0.8*u), int16(-0.2*u)
	hhea := make([]byte, 36)
	be.PutUint32(hhea[0:], 0x00010000)
	be.PutUint16(hhea[4:], uint16(sube))       //nolint:gosec // G115: hhea guarda int16 en esos dos campos
	be.PutUint16(hhea[6:], uint16(baja))       //nolint:gosec // G115: idem
	be.PutUint16(hhea[10:], uint16(maxAvance)) //nolint:gosec // G115: ≤ 0xFFFF
	be.PutUint16(hhea[18:], 1)                 // caretSlopeRise
	be.PutUint16(hhea[34:], uint16(n))         //nolint:gosec // G115: n ≤ 0xFFFF, comprobado al leer
	maxp := make([]byte, 6)
	be.PutUint32(maxp[0:], 0x00005000) // versión 0.5: la de los contornos CFF
	be.PutUint16(maxp[4:], uint16(n))  //nolint:gosec // G115: n ≤ 0xFFFF
	return map[string][]byte{"head": head, "hhea": hhea, "hmtx": hmtx, "maxp": maxp, "name": tablaNombre("SytuePDF")}
}

// tablaNombre es una tabla name con la familia (1) y el nombre PostScript (6), en
// la plataforma de Windows: lo mínimo que el saneador del navegador acepta.
func tablaNombre(nombre string) []byte {
	be := binary.BigEndian
	texto := utf16.Encode([]rune(nombre))
	cadena := make([]byte, 2*len(texto))
	for i, c := range texto {
		be.PutUint16(cadena[2*i:], c)
	}
	out := make([]byte, 6+2*12+len(cadena))
	copy(out[6+2*12:], cadena)
	be.PutUint16(out[2:], 2)
	be.PutUint16(out[4:], 6+2*12)
	for i, id := range []uint16{1, 6} {
		r := out[6+12*i:]
		be.PutUint16(r[0:], 3)
		be.PutUint16(r[2:], 1)
		be.PutUint16(r[4:], 0x409)
		be.PutUint16(r[6:], id)
		be.PutUint16(r[8:], uint16(len(cadena))) //nolint:gosec // G115: nombre corto
		be.PutUint16(r[10:], 0)                  // las dos comparten la cadena
	}
	return out
}

// cadenasEstandarCFF son los 391 nombres que todo CFF trae sin escribirlos
// (TN 5176, apéndice A): un SID menor que 391 es uno de estos.
var cadenasEstandarCFF = strings.Fields(`
.notdef space exclam quotedbl numbersign dollar percent ampersand quoteright parenleft parenright
asterisk plus comma hyphen period slash zero one two three four five six seven eight nine colon
semicolon less equal greater question at A B C D E F G H I J K L M N O P Q R S T U V W X Y Z
bracketleft backslash bracketright asciicircum underscore quoteleft a b c d e f g h i j k l m n o p
q r s t u v w x y z braceleft bar braceright asciitilde exclamdown cent sterling fraction yen florin
section currency quotesingle quotedblleft guillemotleft guilsinglleft guilsinglright fi fl endash
dagger daggerdbl periodcentered paragraph bullet quotesinglbase quotedblbase quotedblright
guillemotright ellipsis perthousand questiondown grave acute circumflex tilde macron breve dotaccent
dieresis ring cedilla hungarumlaut ogonek caron emdash AE ordfeminine Lslash Oslash OE ordmasculine
ae dotlessi lslash oslash oe germandbls onesuperior logicalnot mu trademark Eth onehalf plusminus
Thorn onequarter divide brokenbar degree thorn threequarters twosuperior registered minus eth
multiply threesuperior copyright Aacute Acircumflex Adieresis Agrave Aring Atilde Ccedilla Eacute
Ecircumflex Edieresis Egrave Iacute Icircumflex Idieresis Igrave Ntilde Oacute Ocircumflex Odieresis
Ograve Otilde Scaron Uacute Ucircumflex Udieresis Ugrave Yacute Ydieresis Zcaron aacute acircumflex
adieresis agrave aring atilde ccedilla eacute ecircumflex edieresis egrave iacute icircumflex
idieresis igrave ntilde oacute ocircumflex odieresis ograve otilde scaron uacute ucircumflex
udieresis ugrave yacute ydieresis zcaron exclamsmall Hungarumlautsmall dollaroldstyle dollarsuperior
ampersandsmall Acutesmall parenleftsuperior parenrightsuperior twodotenleader onedotenleader
zerooldstyle oneoldstyle twooldstyle threeoldstyle fouroldstyle fiveoldstyle sixoldstyle
sevenoldstyle eightoldstyle nineoldstyle commasuperior threequartersemdash periodsuperior
questionsmall asuperior bsuperior centsuperior dsuperior esuperior isuperior lsuperior msuperior
nsuperior osuperior rsuperior ssuperior tsuperior ff ffi ffl parenleftinferior parenrightinferior
Circumflexsmall hyphensuperior Gravesmall Asmall Bsmall Csmall Dsmall Esmall Fsmall Gsmall Hsmall
Ismall Jsmall Ksmall Lsmall Msmall Nsmall Osmall Psmall Qsmall Rsmall Ssmall Tsmall Usmall Vsmall
Wsmall Xsmall Ysmall Zsmall colonmonetary onefitted rupiah Tildesmall exclamdownsmall centoldstyle
Lslashsmall Scaronsmall Zcaronsmall Dieresissmall Brevesmall Caronsmall Dotaccentsmall Macronsmall
figuredash hypheninferior Ogoneksmall Ringsmall Cedillasmall questiondownsmall oneeighth
threeeighths fiveeighths seveneighths onethird twothirds zerosuperior foursuperior fivesuperior
sixsuperior sevensuperior eightsuperior ninesuperior zeroinferior oneinferior twoinferior
threeinferior fourinferior fiveinferior sixinferior seveninferior eightinferior nineinferior
centinferior dollarinferior periodinferior commainferior Agravesmall Aacutesmall Acircumflexsmall
Atildesmall Adieresissmall Aringsmall AEsmall Ccedillasmall Egravesmall Eacutesmall Ecircumflexsmall
Edieresissmall Igravesmall Iacutesmall Icircumflexsmall Idieresissmall Ethsmall Ntildesmall
Ogravesmall Oacutesmall Ocircumflexsmall Otildesmall Odieresissmall OEsmall Oslashsmall Ugravesmall
Uacutesmall Ucircumflexsmall Udieresissmall Yacutesmall Thornsmall Ydieresissmall 001.000 001.001
001.002 001.003 Black Bold Book Light Medium Regular Roman Semibold`)

// codificacionEstandarCFF es la codificación estándar de Adobe (TN 5176,
// apéndice B), código → SID: la que vale cuando el CFF no trae la suya.
var codificacionEstandarCFF = map[byte]int{
	0x20: 1, 0x21: 2, 0x22: 3, 0x23: 4, 0x24: 5, 0x25: 6, 0x26: 7, 0x27: 8, 0x28: 9, 0x29: 10,
	0x2A: 11, 0x2B: 12, 0x2C: 13, 0x2D: 14, 0x2E: 15, 0x2F: 16, 0x30: 17, 0x31: 18, 0x32: 19,
	0x33: 20, 0x34: 21, 0x35: 22, 0x36: 23, 0x37: 24, 0x38: 25, 0x39: 26, 0x3A: 27, 0x3B: 28,
	0x3C: 29, 0x3D: 30, 0x3E: 31, 0x3F: 32, 0x40: 33, 0x41: 34, 0x42: 35, 0x43: 36, 0x44: 37,
	0x45: 38, 0x46: 39, 0x47: 40, 0x48: 41, 0x49: 42, 0x4A: 43, 0x4B: 44, 0x4C: 45, 0x4D: 46,
	0x4E: 47, 0x4F: 48, 0x50: 49, 0x51: 50, 0x52: 51, 0x53: 52, 0x54: 53, 0x55: 54, 0x56: 55,
	0x57: 56, 0x58: 57, 0x59: 58, 0x5A: 59, 0x5B: 60, 0x5C: 61, 0x5D: 62, 0x5E: 63, 0x5F: 64,
	0x60: 65, 0x61: 66, 0x62: 67, 0x63: 68, 0x64: 69, 0x65: 70, 0x66: 71, 0x67: 72, 0x68: 73,
	0x69: 74, 0x6A: 75, 0x6B: 76, 0x6C: 77, 0x6D: 78, 0x6E: 79, 0x6F: 80, 0x70: 81, 0x71: 82,
	0x72: 83, 0x73: 84, 0x74: 85, 0x75: 86, 0x76: 87, 0x77: 88, 0x78: 89, 0x79: 90, 0x7A: 91,
	0x7B: 92, 0x7C: 93, 0x7D: 94, 0x7E: 95, 0xA1: 96, 0xA2: 97, 0xA3: 98, 0xA4: 99, 0xA5: 100,
	0xA6: 101, 0xA7: 102, 0xA8: 103, 0xA9: 104, 0xAA: 105, 0xAB: 106, 0xAC: 107, 0xAD: 108, 0xAE: 109,
	0xAF: 110, 0xB1: 111, 0xB2: 112, 0xB3: 113, 0xB4: 114, 0xB6: 115, 0xB7: 116, 0xB8: 117, 0xB9: 118,
	0xBA: 119, 0xBB: 120, 0xBC: 121, 0xBD: 122, 0xBF: 123, 0xC1: 124, 0xC2: 125, 0xC3: 126, 0xC4: 127,
	0xC5: 128, 0xC6: 129, 0xC7: 130, 0xC8: 131, 0xCA: 132, 0xCB: 133, 0xCD: 134, 0xCE: 135, 0xCF: 136,
	0xD0: 137, 0xE1: 138, 0xE3: 139, 0xE8: 140, 0xE9: 141, 0xEA: 142, 0xEB: 143, 0xF1: 144, 0xF5: 145,
	0xF8: 146, 0xF9: 147, 0xFA: 148, 0xFB: 149,
}

// codificacionExpertaCFF es la codificación predefinida 1 de un CFF, la
// experta (apéndice B de la nota técnica 5176): código → SID. Los SID 229 a
// 378 son los nombres expertos de cadenasEstandarCFF, de exclamsmall a
// Ydieresissmall.
var codificacionExpertaCFF = map[byte]int{
	0x20: 1, 0x21: 229, 0x22: 230, 0x24: 231, 0x25: 232, 0x26: 233, 0x27: 234, 0x28: 235, 0x29: 236,
	0x2A: 237, 0x2B: 238, 0x2C: 13, 0x2D: 14, 0x2E: 15, 0x2F: 99, 0x30: 239, 0x31: 240, 0x32: 241,
	0x33: 242, 0x34: 243, 0x35: 244, 0x36: 245, 0x37: 246, 0x38: 247, 0x39: 248, 0x3A: 27, 0x3B: 28,
	0x3C: 249, 0x3D: 250, 0x3E: 251, 0x3F: 252, 0x41: 253, 0x42: 254, 0x43: 255, 0x44: 256,
	0x45: 257, 0x49: 258, 0x4C: 259, 0x4D: 260, 0x4E: 261, 0x4F: 262, 0x52: 263, 0x53: 264,
	0x54: 265, 0x56: 266, 0x57: 109, 0x58: 110, 0x59: 267, 0x5A: 268, 0x5B: 269, 0x5D: 270,
	0x5E: 271, 0x5F: 272, 0x60: 273, 0x61: 274, 0x62: 275, 0x63: 276, 0x64: 277, 0x65: 278,
	0x66: 279, 0x67: 280, 0x68: 281, 0x69: 282, 0x6A: 283, 0x6B: 284, 0x6C: 285, 0x6D: 286,
	0x6E: 287, 0x6F: 288, 0x70: 289, 0x71: 290, 0x72: 291, 0x73: 292, 0x74: 293, 0x75: 294,
	0x76: 295, 0x77: 296, 0x78: 297, 0x79: 298, 0x7A: 299, 0x7B: 300, 0x7C: 301, 0x7D: 302,
	0x7E: 303, 0xA1: 304, 0xA2: 305, 0xA3: 306, 0xA6: 307, 0xA7: 308, 0xA8: 309, 0xA9: 310,
	0xAA: 311, 0xAC: 312, 0xAF: 313, 0xB2: 314, 0xB3: 315, 0xB6: 316, 0xB7: 317, 0xB8: 318,
	0xBC: 158, 0xBD: 155, 0xBE: 163, 0xBF: 319, 0xC0: 320, 0xC1: 321, 0xC2: 322, 0xC3: 323,
	0xC4: 324, 0xC5: 325, 0xC8: 326, 0xC9: 150, 0xCA: 164, 0xCB: 169, 0xCC: 327, 0xCD: 328,
	0xCE: 329, 0xCF: 330, 0xD0: 331, 0xD1: 332, 0xD2: 333, 0xD3: 334, 0xD4: 335, 0xD5: 336,
	0xD6: 337, 0xD7: 338, 0xD8: 339, 0xD9: 340, 0xDA: 341, 0xDB: 342, 0xDC: 343, 0xDD: 344,
	0xDE: 345, 0xDF: 346, 0xE0: 347, 0xE1: 348, 0xE2: 349, 0xE3: 350, 0xE4: 351, 0xE5: 352,
	0xE6: 353, 0xE7: 354, 0xE8: 355, 0xE9: 356, 0xEA: 357, 0xEB: 358, 0xEC: 359, 0xED: 360,
	0xEE: 361, 0xEF: 362, 0xF0: 363, 0xF1: 364, 0xF2: 365, 0xF3: 366, 0xF4: 367, 0xF5: 368,
	0xF6: 369, 0xF7: 370, 0xF8: 371, 0xF9: 372, 0xFA: 373, 0xFB: 374, 0xFC: 375, 0xFD: 376,
	0xFE: 377, 0xFF: 378,
}

// nombresAcentuados completa runaDeNombreGlifo con las letras acentuadas y los
// signos de la lista estándar, que en un CFF llegan por su nombre.
var nombresAcentuados = map[string]rune{
	"AE": 'Æ', "Aacute": 'Á', "Acircumflex": 'Â', "Adieresis": 'Ä', "Agrave": 'À', "Aring": 'Å',
	"Atilde": 'Ã', "Ccedilla": 'Ç', "Eacute": 'É', "Ecircumflex": 'Ê', "Edieresis": 'Ë',
	"Egrave": 'È', "Eth": 'Ð', "Iacute": 'Í', "Icircumflex": 'Î', "Idieresis": 'Ï', "Igrave": 'Ì',
	"Lslash": 'Ł', "Ntilde": 'Ñ', "OE": 'Œ', "Oacute": 'Ó', "Ocircumflex": 'Ô', "Odieresis": 'Ö',
	"Ograve": 'Ò', "Oslash": 'Ø', "Otilde": 'Õ', "Scaron": 'Š', "Thorn": 'Þ', "Uacute": 'Ú',
	"Ucircumflex": 'Û', "Udieresis": 'Ü', "Ugrave": 'Ù', "Yacute": 'Ý', "Ydieresis": 'Ÿ',
	"Zcaron": 'Ž', "aacute": 'á', "acircumflex": 'â', "acute": '´', "adieresis": 'ä', "ae": 'æ',
	"agrave": 'à', "aring": 'å', "atilde": 'ã', "breve": '˘', "brokenbar": '¦', "caron": 'ˇ',
	"ccedilla": 'ç', "cedilla": '¸', "circumflex": 'ˆ', "dieresis": '¨', "dotaccent": '˙',
	"dotlessi": 'ı', "eacute": 'é', "ecircumflex": 'ê', "edieresis": 'ë', "egrave": 'è', "eth": 'ð',
	"hungarumlaut": '˝', "iacute": 'í', "icircumflex": 'î', "idieresis": 'ï', "igrave": 'ì',
	"lslash": 'ł', "macron": '¯', "mu": 'µ', "ntilde": 'ñ', "oacute": 'ó', "ocircumflex": 'ô',
	"odieresis": 'ö', "oe": 'œ', "ogonek": '˛', "ograve": 'ò', "onehalf": '½', "onequarter": '¼',
	"onesuperior": '¹', "oslash": 'ø', "otilde": 'õ', "ring": '˚', "scaron": 'š', "thorn": 'þ',
	"threequarters": '¾', "threesuperior": '³', "tilde": '˜', "twosuperior": '²', "uacute": 'ú',
	"ucircumflex": 'û', "udieresis": 'ü', "ugrave": 'ù', "yacute": 'ý', "ydieresis": 'ÿ',
	"zcaron": 'ž',
}
