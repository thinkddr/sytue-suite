// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"crypto/sha256"
	"encoding/binary"
	"maps"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

/*
LAS FUENTES AL OPTIMIZAR. Muchos programas meten la fuente entera aunque el documento escriba
con ella veinte letras. Se pueden dejar solo las que se usan, o sacar del todo una que cualquier
equipo tiene.

Quitar letras no mueve nada: las que no se usan se quedan en su sitio, vacías. Los números de
glifo, las tablas de caracteres y los anchos siguen siendo los mismos, así que cada lector llega
a la misma letra por su camino de siempre. De un código se guardan todas a las que se puede
llegar con él, que no todos los lectores miran las tablas en el mismo orden.
*/

// letrasEscritas son las que se escriben con cada fuente, leídas a la vez que las imágenes
// (pdfoptimizarusos.go).
type letrasEscritas struct {
	l       *lienzo
	fuentes map[uintptr]*fuentePDF
	usos    usosDeFuentes
	// enteras son las que usa algo que no se lee.
	enteras map[uintptr]bool
	// sinSaber: hay texto que no se sabe con qué fuente va.
	sinSaber bool
}

func (d *PDFDoc) nuevasLetrasEscritas() *letrasEscritas {
	return &letrasEscritas{
		l: &lienzo{d: d, fuentes: map[string]*fuentePDF{}, texto: &recolectorTexto{}}, fuentes: map[uintptr]*fuentePDF{},
		usos: usosDeFuentes{}, enteras: map[uintptr]bool{},
	}
}

// letrasDeNivel sigue la fuente de un contenido.
type letrasDeNivel struct {
	x      *letrasEscritas
	n      *nivelDeContenido
	dentro bool // es un formulario, que empieza con la fuente de quien lo dibuja
	ahora  *fuentePDF
	pila   []*fuentePDF
}

func (x *letrasEscritas) enNivel(n *nivelDeContenido, hondura int) *letrasDeNivel {
	return &letrasDeNivel{x: x, n: n, dentro: hondura > 0}
}

func (s *letrasDeNivel) aplicar(o opDeContenido) {
	if s.x == nil {
		return
	}
	d := s.n.d
	switch o.op {
	case "q":
		s.pila = append(s.pila, s.ahora)
	case "Q":
		if len(s.pila) > 0 {
			s.ahora, s.pila = s.pila[len(s.pila)-1], s.pila[:len(s.pila)-1]
		}
	case "Tf":
		nombre := o.nombre(max(len(o.operandos)-2, 0))
		for _, r := range []pdfDict{s.n.recursos, s.n.l.recursosPagina} {
			if fd := comoDict(d, comoDict(d, r["Font"])[nombre]); fd != nil {
				s.ahora = s.x.fuente(fd)
				return
			}
		}
		s.ahora = fuenteDeReserva()
	case "gs":
		estado := comoDict(d, comoDict(d, s.n.recursos["ExtGState"])[o.nombre(len(o.operandos)-1)])
		if arr := arrayResuelto(d, estado["Font"]); len(arr) > 0 {
			if fd := comoDict(d, arr[0]); fd != nil {
				s.ahora = s.x.fuente(fd)
			}
		}
	case "Tj", "'", "\"", "TJ":
		s.escribir(s.n.operandosDe(o))
	}
}

func (s *letrasDeNivel) escribir(operandos []pdfObj) {
	if s.ahora == nil {
		s.x.sinSaber = s.x.sinSaber || s.dentro
		return
	}
	for _, v := range operandos {
		switch v := s.n.d.resolver(v).(type) {
		case pdfString:
			s.x.usos.sumar(s.ahora, s.ahora.decodificar(v))
		case pdfArray:
			s.escribir(v)
		}
	}
}

func (x *letrasEscritas) fuente(fd pdfDict) *fuentePDF {
	quien := identidadDe(fd)
	if x.fuentes[quien] == nil {
		x.fuentes[quien] = x.l.construir(fd)
	}
	return x.fuentes[quien]
}

// seQuedan deja enteras las fuentes de unos recursos.
func (x *letrasEscritas) seQuedan(d *PDFDoc, recursos pdfDict) {
	if x == nil {
		return
	}
	for _, v := range comoDict(d, recursos["Font"]) {
		x.enteras[identidadDe(comoDict(d, v))] = true
	}
	for _, v := range comoDict(d, recursos["ExtGState"]) {
		if arr := arrayResuelto(d, comoDict(d, v)["Font"]); len(arr) > 0 {
			x.enteras[identidadDe(comoDict(d, arr[0]))] = true
		}
	}
}

// --- Las que llevan su fichero dentro -------------------------------------------------------

// fuenteConPrograma es una fuente y el fichero que lleva dentro.
type fuenteConPrograma struct {
	fd, suya, desc pdfDict // suya es la descendiente, o ella misma si no es compuesta
	clave          pdfName
	st             *pdfStream
}

func (d *PDFDoc) fuenteConPrograma(fd pdfDict) (fuenteConPrograma, bool) {
	f := fuenteConPrograma{fd: fd, suya: fd}
	if arr := arrayResuelto(d, fd["DescendantFonts"]); len(arr) > 0 {
		f.suya = comoDict(d, arr[0])
	}
	f.desc = comoDict(d, f.suya["FontDescriptor"])
	for _, k := range []pdfName{"FontFile3", "FontFile2", "FontFile"} {
		if st, ok := d.resolver(f.desc[k]).(*pdfStream); ok && st.Num > 0 {
			f.clave, f.st = k, st
			return f, true
		}
	}
	return f, false
}

// nombre es el suyo, sin la etiqueta de subconjunto.
func (f *fuenteConPrograma) nombre(d *PDFDoc) string {
	n, _ := d.resolver(f.fd["BaseFont"]).(pdfName)
	return sinEtiqueta(string(n))
}

func sinEtiqueta(nombre string) string {
	if esSubconjunto(nombre) {
		return nombre[7:]
	}
	return nombre
}

// fuentesDeOptimizar son las del documento que llevan su fichero dentro, por el fichero: varias
// pueden llevar el mismo.
type fuentesDeOptimizar struct {
	d          *PDFDoc
	letras     *letrasEscritas
	porFichero map[int][]fuenteConPrograma
}

func (d *PDFDoc) fuentesDeOptimizar(u *usosDeImagenes) *fuentesDeOptimizar {
	x := &fuentesDeOptimizar{d: d, letras: u.letras, porFichero: map[int][]fuenteConPrograma{}}
	x.letras.sinSaber = x.letras.sinSaber || u.aMedias
	vistas := map[uintptr]bool{}
	d.fuentesUsadas(func(fd pdfDict) {
		if f, ok := d.fuenteConPrograma(fd); ok && !vistas[identidadDe(fd)] {
			vistas[identidadDe(fd)] = true
			x.porFichero[f.st.Num] = append(x.porFichero[f.st.Num], f)
		}
	}, d.catalogo())
	return x
}

// conLetrasDeSobra da el fichero de unas fuentes solo con las letras que se usan, suelto y
// comprimido. false si no las lleva todas, si no se sabe cuáles se usan o si no es de las que se
// saben recortar.
func (x *fuentesDeOptimizar) conLetrasDeSobra(usan []fuenteConPrograma) (menos, z []byte, ok bool) {
	if x.letras.sinSaber || len(usan) == 0 {
		return nil, nil, false
	}
	usadas := 0
	for i := range usan {
		quien := identidadDe(usan[i].fd)
		n, _ := x.d.resolver(usan[i].fd["BaseFont"]).(pdfName)
		if x.letras.enteras[quien] || esSubconjunto(string(n)) || x.d.resolver(usan[i].fd["Subtype"]) == pdfName("Type3") {
			return nil, nil, false
		}
		usadas += len(x.letras.usos[quien])
	}
	st := usan[0].st
	b, err := x.d.datosDeFlujo(st)
	if usadas == 0 || err != nil || len(b) < 12 {
		return nil, nil, false
	}
	p := &programaConLetras{b: b, crudo: tablasDeProgramaSuelto(b)}
	deja := map[int]bool{0: true}
	for i := range usan {
		f := &usan[i]
		quien := identidadDe(f.fd)
		p.sumar(x.d, x.letras.fuentes[quien], f.suya, x.letras.usos[quien], deja)
	}
	menos, ok = p.solo(deja)
	if !ok {
		return nil, nil, false
	}
	z = comprimirFlateAlMaximo(menos)
	if len(z)*100 > len(st.Raw)*(100-ahorroMinimoFlate) {
		return nil, nil, false
	}
	return menos, z, true
}

// sePuedeSacar dice si una fuente se seguiría leyendo sin su fichero: el documento dice qué
// carácter es cada código que usa, y con eso cualquier otra sirve.
func (x *fuentesDeOptimizar) sePuedeSacar(f *fuenteConPrograma) bool {
	quien := identidadDe(f.fd)
	switch sub, _ := x.d.resolver(f.fd["Subtype"]).(pdfName); sub {
	case "Type1", "MMType1", "TrueType":
	default:
		return false
	}
	if x.letras.sinSaber || x.letras.enteras[quien] {
		return false
	}
	fuente := x.letras.fuentes[quien]
	if fuente == nil {
		return true // no se escribe nada con ella
	}
	for c := range x.letras.usos[quien] {
		if r := fuente.runaEncodingSimple(byte(c & 0xFF)); r == 0 || r >= 0xE000 && r < 0xF900 {
			return false
		}
	}
	return !fuente.simbolica || fuente.tieneBaseEncoding
}

// --- Las letras de un fichero ---------------------------------------------------------------

type programaConLetras struct {
	b     []byte
	crudo *tablasCrudasSfnt
}

// tablasDeProgramaSuelto lee cómo se llega a cada glifo de un programa, TrueType, OpenType o CFF.
func tablasDeProgramaSuelto(b []byte) *tablasCrudasSfnt {
	if b[0] == 1 && b[1] == 0 && b[2] <= 32 && string(b[:4]) != "\x00\x01\x00\x00" {
		t := leerTablasCrudasSfnt(nil)
		t.leerCFFCruda(b)
		return t
	}
	return leerTablasCrudasSfnt(b)
}

// sumar apunta los glifos a los que se puede llegar desde esos códigos con esa fuente.
func (p *programaConLetras) sumar(d *PDFDoc, f *fuentePDF, suya pdfDict, usadas map[uint32]glifo, deja map[int]bool) {
	if f == nil {
		return
	}
	if !f.dosBytes {
		for c, g := range usadas {
			p.sumarSimple(f, byte(c&0xFF), g, deja)
		}
		return
	}
	var mapa []byte
	if st, ok := d.resolver(suya["CIDToGIDMap"]).(*pdfStream); ok {
		mapa, _ = d.datosDeFlujo(st)
	}
	for cid := range usadas {
		c := int(cid & 0xFFFFFF)
		deja[c] = true
		for _, tabla := range [2][]byte{mapa, p.crudo.cidAGidCFF} {
			if 2*c+1 < len(tabla) {
				deja[int(binary.BigEndian.Uint16(tabla[2*c:]))] = true
			}
		}
	}
}

func (p *programaConLetras) sumarSimple(f *fuentePDF, c byte, g glifo, deja map[int]bool) {
	t := p.crudo
	for _, base := range [4]uint16{0xF000, 0xF100, 0xF200, 0} {
		deja[int(t.simboloAGid[base|uint16(c)])] = true
		deja[int(t.unicodeAGid[rune(base|uint16(c))])] = true
	}
	for _, gid := range [3]uint16{t.propiaAGid[c], t.macRomanAGid[c], t.macArabeAGid[c]} {
		deja[int(gid)] = true
	}
	deja[int(t.nombreAGid[f.nombresSimple[c]])] = true
	for _, r := range [3]rune{primeraRuna(g.texto), f.runaEncodingSimple(c), f.runaDeCodificacion(c)} {
		deja[int(t.buscarPorUnicodeOMac(r))] = true
		deja[int(t.buscarPorRunaEnNombres(r, c))] = true
		deja[int(t.porRunaDeNombre(r))] = true
	}
	if gid, ok := f.resolverGlifoSimple(t, g); ok {
		deja[int(gid)] = true
	}
}

// solo da el programa con esas letras y las demás vacías.
func (p *programaConLetras) solo(deja map[int]bool) ([]byte, bool) {
	tablas := map[string][]byte{}
	firma := binary.BigEndian.Uint32(p.b)
	switch firma {
	case 0x00010000, 0x74727565, 0x4F54544F: // «true» y «OTTO»
	default:
		return soloLetrasCFF(p.b, deja)
	}
	for _, t := range tablasQueSeQuedan {
		if d := datosTablaSfnt(p.b, t); d != nil {
			tablas[t] = d
		}
	}
	if os2 := tablas["OS/2"]; len(os2) >= 10 && binary.BigEndian.Uint16(os2[8:])&0x0100 != 0 {
		return nil, false // su dueño no deja repartirla recortada
	}
	if len(tablas["head"]) < 54 {
		return nil, false
	}
	var ok bool
	if cff := tablas["CFF "]; cff != nil {
		tablas["CFF "], ok = soloLetrasCFF(cff, deja)
	} else {
		ok = soloLetrasGlyf(tablas, deja)
	}
	if !ok {
		return nil, false
	}
	tablas["head"] = slices.Clone(tablas["head"])
	binary.BigEndian.PutUint32(tablas["head"][8:], 0) // la suma, que se calcula al final
	return pdffuente.Ensamblar(firma, tablas), true
}

// tablasQueSeQuedan son las que usa quien pinta un PDF. Las de ligar letras, separarlas o firmar
// el fichero no las mira nadie: eso ya viene hecho.
var tablasQueSeQuedan = []string{
	"head", "hhea", "maxp", "hmtx", "loca", "glyf", "CFF ", "cmap", "cvt ", "fpgm", "prep", "post", "name", "OS/2", "vhea", "vmtx",
}

// conSusPiezas añade a las letras que se quedan aquellas de las que están hechas: la «á» de una
// fuente suele ser una «a» y un acento.
func conSusPiezas(deja map[int]bool, n int, glifo func(int) ([]byte, bool)) bool {
	pendientes := slices.Collect(maps.Keys(deja))
	for len(pendientes) > 0 {
		g := pendientes[len(pendientes)-1]
		pendientes = pendientes[:len(pendientes)-1]
		if g >= n {
			continue
		}
		b, ok := glifo(g)
		piezas, err := pdffuente.PiezasCompuesto(b)
		if !ok || err != nil {
			return false
		}
		for _, p := range piezas {
			if !deja[p.Glifo] {
				deja[p.Glifo] = true
				pendientes = append(pendientes, p.Glifo)
			}
		}
	}
	return true
}

// soloLetrasGlyf vacía en `glyf` las letras que sobran.
func soloLetrasGlyf(tablas map[string][]byte, deja map[int]bool) bool {
	be := binary.BigEndian
	loca, glyf := tablas["loca"], tablas["glyf"]
	if len(tablas["maxp"]) < 6 || glyf == nil {
		return false
	}
	n, corto := int(be.Uint16(tablas["maxp"][4:])), be.Uint16(tablas["head"][50:]) == 0
	donde := func(g int) int { return int(be.Uint32(loca[4*g:])) }
	tam := 4
	if corto {
		donde, tam = func(g int) int { return 2 * int(be.Uint16(loca[2*g:])) }, 2
	}
	if len(loca) < tam*(n+1) {
		return false
	}
	glifo := func(g int) ([]byte, bool) {
		a, z := donde(g), donde(g+1)
		if a > z || z > len(glyf) {
			return nil, false
		}
		return glyf[a:z], true
	}
	if !conSusPiezas(deja, n, glifo) {
		return false
	}
	var nueva []byte
	locaNueva := make([]byte, 0, tam*(n+1))
	for g := range n + 1 {
		if corto {
			locaNueva = be.AppendUint16(locaNueva, uint16(len(nueva)/2)) //nolint:gosec // G115: no pasa de lo que ya cabía
		} else {
			locaNueva = be.AppendUint32(locaNueva, uint32(len(nueva))) //nolint:gosec // G115: lo mismo
		}
		if g < n && deja[g] {
			b, _ := glifo(g)
			nueva = append(nueva, b...)
			if len(nueva)%2 != 0 {
				nueva = append(nueva, 0)
			}
		}
	}
	if corto && len(nueva)/2 > 0xFFFF {
		return false
	}
	tablas["loca"], tablas["glyf"] = locaNueva, nueva
	if hhea := tablas["hhea"]; len(hhea) >= 36 {
		tablas["hmtx"] = sinMedidas(tablas["hmtx"], int(be.Uint16(hhea[34:])), deja)
	}
	return true
}

// sinMedidas pone a cero lo que avanzan las letras que no están: no se usa, y así ocupa menos. La
// última de las n es la de todas las que siguen.
func sinMedidas(hmtx []byte, n int, deja map[int]bool) []byte {
	out := slices.Clone(hmtx)
	for g := range max(n-1, 0) {
		if !deja[g] && 4*g+4 <= len(out) {
			clear(out[4*g : 4*g+4])
		}
	}
	return out
}

// soloLetrasCFF vacía las letras que sobran de un CFF y las subrutinas que ya nadie llama. Cada
// lista se escribe donde estaba, con lo que sobra a ceros, y así no se mueve nada de lo demás.
func soloLetrasCFF(cff []byte, deja map[int]bool) ([]byte, bool) {
	info, err := leerCFF(cff)
	if err != nil {
		return nil, false
	}
	prog, err := leerProgramasCFF(cff)
	if err != nil || len(prog.glifos) != info.numGlifos {
		return nil, false
	}
	porNombre := make(map[string]int, len(info.nombres))
	for g, n := range slices.Backward(info.nombres) {
		porNombre[n] = g // de los repetidos, la primera
	}
	llamadas := map[[2]int]bool{}
	pendientes := slices.Sorted(maps.Keys(deja))
	trazos := map[int][]segmentoT1{}
	correr := func(p *programasCFF, g int) (*interpreteType2, bool) {
		in := &interpreteType2{prog: p, fd: p.fd(g), gidDeNombre: porNombre}
		in.llama = func(indice, n int) { llamadas[[2]int{indice, n}] = true }
		in.pinta = func(g int) {
			if !deja[g] {
				deja[g] = true
				pendientes = append(pendientes, g)
			}
		}
		return in, in.correr(p.glifos[g], 0) == nil
	}
	for len(pendientes) > 0 {
		g := pendientes[0]
		pendientes = pendientes[1:]
		if g >= len(prog.glifos) || len(prog.glifos[g]) == 0 {
			continue
		}
		in, ok := correr(prog, g)
		if !ok {
			return nil, false
		}
		trazos[g] = in.segs
	}
	out := slices.Clone(cff)
	listas := map[int]bool{prog.dondeGlobales: true}
	for _, fd := range prog.fds {
		listas[fd.dondeLocales] = true
	}
	delete(listas, 0)
	for donde := range listas {
		vaciarIndiceCFF(out, cff, donde, func(i int) bool { return llamadas[[2]int{donde, i}] }, 11) // return
	}
	vaciarIndiceCFF(out, cff, int(prog.top[17][0]), func(g int) bool { return deja[g] }, 14) // endchar

	// Una lista podía ir encima de otra cosa: si algo no dibuja lo mismo, se deja como estaba.
	nuevo, err := leerProgramasCFF(out)
	if err != nil || len(nuevo.glifos) != len(prog.glifos) {
		return nil, false
	}
	for g, antes := range trazos {
		if in, ok := correr(nuevo, g); !ok || !slices.Equal(in.segs, antes) {
			return nil, false
		}
	}
	return out, true
}

// vaciarIndiceCFF escribe en out, donde estaba en cff, una INDEX con los elementos que se quedan
// y, en lugar de los demás, un solo byte.
func vaciarIndiceCFF(out, cff []byte, donde int, deja func(i int) bool, vacio byte) {
	elementos, fin, err := indiceCFF(cff, donde)
	if err != nil || len(elementos) == 0 {
		return
	}
	tam := int(cff[donde+2])
	pos := donde + 3
	datos := make([]byte, 0, fin-pos)
	apuntar := func() {
		v := len(datos) + 1
		for j := range tam {
			out[pos+j] = byte(v >> (8 * (tam - 1 - j))) //nolint:gosec // G115: byte a byte
		}
		pos += tam
	}
	apuntar()
	for i, e := range elementos {
		if !deja(i) && len(e) > 0 {
			e = []byte{vacio}
		}
		datos = append(datos, e...)
		apuntar()
	}
	clear(out[pos:fin])
	copy(out[pos:fin], datos)
}

// --- Lo que se escribe ----------------------------------------------------------------------

// aligerar prepara lo que cambia en la copia: los ficheros que se escriben con menos letras y los
// diccionarios que los nombran. Dice cuántas fuentes cambian.
func (x *fuentesDeOptimizar) aligerar(e *PDFEnsamblador) (n int) {
	o := &e.comprimir.opciones
	e.comprimir.programas = map[int][]byte{}
	archivo, _ := x.d.declaraPDFA()
	for _, num := range slices.Sorted(maps.Keys(x.porFichero)) {
		usan := x.porFichero[num]
		sacar := func(f fuenteConPrograma) bool {
			return slices.Contains(o.SinFuente, f.nombre(x.d)) && x.sePuedeSacar(&f)
		}
		if len(o.SinFuente) > 0 && !slices.ContainsFunc(usan, func(f fuenteConPrograma) bool { return !sacar(f) }) {
			for i := range usan {
				usan[i].renombrar(x.d, e.otros, "")
			}
			e.sinSusFuentes = true
			n++
			continue
		}
		// En PDF/A-1, un subconjunto tiene que llevar la lista de sus letras, y estas siguen estando
		// todas, aunque vacías.
		if !o.SoloLetrasUsadas || archivo.parte == "1" {
			continue
		}
		if menos, _, ok := x.conLetrasDeSobra(usan); ok {
			e.comprimir.programas[num] = menos
			etiqueta := etiquetaDeSubconjunto(menos)
			for i := range usan {
				usan[i].renombrar(x.d, e.otros, etiqueta)
			}
			n++
		}
	}
	return n
}

// etiquetaDeSubconjunto son las seis letras que dicen que una fuente no va entera (§9.6.4).
func etiquetaDeSubconjunto(programa []byte) string {
	h := sha256.Sum256(programa)
	out := make([]byte, 0, 7)
	for _, b := range h[:6] {
		out = append(out, 'A'+b%26)
	}
	return string(append(out, '+'))
}

// renombrar cambia el nombre de la fuente en los diccionarios que lo dicen. Sin etiqueta, la fuente
// se queda sin su fichero.
func (f *fuenteConPrograma) renombrar(d *PDFDoc, otros map[uintptr]pdfDict, etiqueta string) {
	poner := func(dict pdfDict, clave pdfName) pdfDict {
		copia := maps.Clone(dict)
		if otra, ya := otros[identidadDe(dict)]; ya {
			copia = otra // dos fuentes con el mismo descriptor
		}
		if n, ok := d.resolver(copia[clave]).(pdfName); ok {
			copia[clave] = pdfName(etiqueta + sinEtiqueta(string(n)))
		}
		otros[identidadDe(dict)] = copia
		return copia
	}
	poner(f.fd, "BaseFont")
	if identidadDe(f.suya) != identidadDe(f.fd) {
		poner(f.suya, "BaseFont")
	}
	desc := poner(f.desc, "FontName")
	delete(desc, "CharSet") // la lista de las que lleva, que ya no es esa
	delete(desc, "CIDSet")
	if etiqueta == "" {
		delete(desc, f.clave)
	}
}

// ponerPrograma escribe un fichero de fuente que ha cambiado.
func ponerPrograma(dict pdfDict, programa []byte) []byte {
	dict["Filter"] = pdfName("FlateDecode")
	delete(dict, "DecodeParms")
	if dict["Length1"] != nil {
		dict["Length1"] = int64(len(programa))
	}
	return comprimirFlateAlMaximo(programa)
}
