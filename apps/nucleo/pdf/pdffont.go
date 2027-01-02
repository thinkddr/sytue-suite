// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Fuentes para el render de PDF a SVG: qué anchura tiene cada código, qué texto
// representa y con qué tipografía se pinta.
//
// Hay dos cosas distintas que resolver y conviene no confundirlas:
//
//  1. QUÉ SE LEE. El PDF guarda códigos, no caracteres. /ToUnicode dice qué
//     carácter es cada código; sin él se cae a WinAnsi. De esto dependen la
//     selección, el copiar y la búsqueda.
//  2. QUÉ ANCHO OCUPA. Sale de /Widths (fuentes simples) o /W (compuestas), y
//     es lo que pone cada letra donde el PDF dice, sea cual sea la tipografía
//     con la que se acabe pintando.
//
// LA FUENTE INCRUSTADA. Un PDF trae la tipografía dentro (/FontFile2 TrueType,
// /FontFile3 OpenType o CFF, /FontFile Type1), y de ella salen los contornos que
// pintan el PNG y la letra de la página en el SVG (pdfsvgletra.go). Aquí queda
// en un contenedor OpenType que se pueda leer: el CFF suelto se envuelve
// (pdfcff.go), el Type1 se convierte antes en CFF (pdftype1.go) y, en una
// compuesta con codificación Identity-H —cuyos códigos son ÍNDICES DE GLIFO y
// cuya `cmap` suele venir vacía—, la tabla se rehace invirtiendo /ToUnicode. Lo
// que no se puede leer se sustituye por la que más se le parezca.
package pdf

import (
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/text/unicode/norm"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// Topes de los identificadores que llegan del fichero. Un PDF manipulado puede
// declarar un CID de 2^40 o un punto de código imposible; acotarlos aquí evita
// que la conversión al tipo pequeño coloque el dato sobre OTRO glifo en silencio.
const (
	maxCID  = 0xFFFF
	maxRuna = 0x10FFFF
)

// glifo es un código ya resuelto: qué texto representa y cuánto avanza.
type glifo struct {
	texto string
	// codigo es el código tal y como venía en la cadena del PDF. En una fuente
	// compuesta ES el CID, que es por donde se llega al contorno sin pasar por
	// Unicode; el SVG no lo necesita porque el navegador busca por carácter.
	codigo uint32
	// bruto es el código como va en la cadena, también en una compuesta: el que
	// hay que escribir para volver a pintar ese glifo (pdfeditarabe.go).
	bruto uint32
	ancho float64 // en milésimas de em, como los guarda el PDF
	// alto es el desplazamiento vertical (w1 de /W2 o /DW2, normalmente −1000)
	// en una fuente de escritura vertical; vx y vy colocan el origen vertical
	// respecto al horizontal (§9.2.4, §9.7.4.3).
	alto, vx, vy float64
	// esEspacioSimple marca el código 32 de UN byte, el único al que se le aplica
	// el espaciado de palabra (§9.3.3). En una fuente de dos bytes NO se aplica,
	// y aplicarlo separa las palabras el doble.
	esEspacioSimple bool
	// largo es cuántos bytes de la cadena ocupa su código: censurar quita los de
	// las letras de la zona y deja los demás tal cual (pdfredact.go).
	largo int
}

type fuentePDF struct {
	origen           pdfDict // el diccionario del que sale
	familia          string
	nombreBase       string
	negrita, italica bool
	// conRemate dice que la fuente es de remate, por su nombre o por /Flags,
	// venga incrustada o no: el editor sustituye lo que le falta con una serif.
	conRemate bool
	// deAnchoFijo, que es de máquina de escribir.
	deAnchoFijo bool

	anchos   map[uint32]float64
	anchoDef float64
	// vertical es la escritura vertical (CMap «-V» o /WMode 1, §9.7.4.3): cada
	// glifo baja en vez de avanzar, lo que dicen /W2 y /DW2.
	vertical bool
	altos    map[uint32]float64
	vx, vy   map[uint32]float64
	altoDef  float64
	vyDef    float64
	aUnicode map[uint32]string
	dosBytes bool
	// subconjunto marca la fuente cuyo nombre lleva el prefijo «ABCDEF+», que
	// significa que el PDF solo incrustó los glifos QUE YA SE USABAN. Escribir en
	// ella una letra que el documento no tenía no dibuja nada, así que el editor
	// tiene que avisar antes en vez de dejar un hueco.
	subconjunto bool
	// cmap es la CMap de /Encoding de una compuesta cuando no es Identity
	// (pdfcmap.go); nil significa códigos de dos bytes que son el CID.
	cmap *cmapCodigos
	// unicodeIdentidad: la /ToUnicode dice «Identity» (por nombre, o con una
	// CMap de CIDs en vez de caracteres): el código es el carácter.
	unicodeIdentidad bool
	// gidARuna es el respaldo de una compuesta sin /ToUnicode útil: el
	// carácter de cada glifo según la `cmap` de su propia TrueType.
	gidARuna map[uint16]rune
	// runasPendientes lee runasDelPrograma de la `cmap` del programa
	// incrustado la primera vez que un código falta en una /ToUnicode a
	// medias (runaParaTexto).
	runasPendientes  func() map[uint16]rune
	runasDelPrograma map[uint16]rune
	// cidTrueType: la descendiente es CIDFontType2, cuyos CIDs pasan a
	// números de glifo de una TrueType (§9.7.4.2).
	cidTrueType bool
	// coleccion es la colección de CIDs de Adobe de una compuesta
	// ("Adobe-Japan1"…), por su CMap predefinida o por /CIDSystemInfo: el
	// último respaldo para el texto de un CID (§9.10.2, pdfcmapadobe.go).
	coleccion string
	// unicodeHeredado es la colección cuya CMap «Adobe-…-UCS2» trae la
	// /ToUnicode con `usecmap`: el texto de los códigos que no lista ella.
	unicodeHeredado   string
	simple            map[byte]string
	nombresSimple     map[byte]string
	tieneBaseEncoding bool
	// codificacionCompleta: la base de /Encoding da la tabla entera (la
	// estándar o la del programa de una Type 1), así que un código que no
	// está en simple no tiene letra; con WinAnsi o MacRoman, simple solo
	// guarda lo que difiere de textoWinAnsi.
	codificacionCompleta bool
	// type3, si no es nil, son los DIBUJOS de una fuente de tipo 3: ahí cada
	// glifo es un flujo de contenido y no un contorno. Ver pdftype3.go.
	type3 *type3

	// Lo que sigue solo lo usa la salida PNG (`pdfraster.go`): el programa de la
	// tipografía tal y como el SVG lo incrusta, ya parseado, y la tabla que lleva
	// del CID al índice de glifo cuando no es la identidad.
	programa  []byte
	cara      *sfnt.Font
	caraLista bool
	reserva   bool // la cara es una de reserva, no la del documento
	// estrechar es la escala horizontal de la cara de reserva para que quepa
	// en las anchuras del PDF (escalaReserva); estrecharLista, si ya se midió.
	estrechar      float64
	estrecharLista bool
	// ajustarGlifos: además, cada letra que no cabe en su anchura se estrecha
	// ella sola (estrecharGlifo); no en las estándar ni en la del sistema.
	ajustarGlifos bool
	// delSistema: la cara de reserva es la fuente del sistema que el PDF
	// nombra (pdffuentessistema.go), con sus tablas crudas; porGlifoSistema,
	// que es la misma y se pinta por número de glifo.
	delSistema bool
	// sinSistema: ni se mira en las del sistema (pdfincrustar.go).
	sinSistema      bool
	porGlifoSistema bool
	crudoSistema    *tablasCrudasSfnt
	cidAGid         []byte
	crudo           *tablasCrudasSfnt
	desplLSB        map[uint16]int32 // lo que se mueve cada glifo (desplazamientosLSB)
	simpleGid       [256]uint16
	yaEnvueltaCFF   bool
	// cidEsGlifo: en una compuesta, el CFF suelto no CID-keyed se lee por
	// índice de glifo, no por su codificación (envolverCFFCrudo).
	cidEsGlifo bool
	// cmapUnicode: la tipografía trae una tabla por carácter; si no, sus
	// tablas van por código (ver `indiceDeGlifo`).
	cmapUnicode bool
	simbolica   bool // una fuente simple simbólica se consulta por código, no por Unicode
	// cmapMacRoman permite consultar por carácter una fuente Macintosh normal.
	// Una simbólica de Word con códigos renumerados conserva la consulta por código.
	cmapMacRoman bool
	// resueltos recuerda el glifo de la cara que pinta cada código de una
	// fuente simple (indiceDeGlifoRecordado).
	resueltos *[256]glifoResuelto
	// simplesLeidos recuerda el texto y la anchura de cada código de una
	// fuente simple (glifoSimple).
	simplesLeidos *[256]simpleLeido
}

// simpleLeido es lo que glifoDe dio para un byte de una fuente simple.
type simpleLeido struct {
	texto string
	ancho float64
	listo bool
}

// glifoSimple es glifoDe de un byte de una fuente simple, recordado: el texto
// y la anchura de un código no cambian una vez leída la fuente, y cada letra
// que se pintaba los volvía a buscar en tres mapas.
func (f *fuentePDF) glifoSimple(b byte) glifo {
	if f.simplesLeidos == nil {
		f.simplesLeidos = new([256]simpleLeido)
	}
	s := &f.simplesLeidos[b]
	if !s.listo {
		g := f.glifoDe(uint32(b), b == 32)
		*s = simpleLeido{texto: g.texto, ancho: g.ancho, listo: true}
	}
	return glifo{texto: s.texto, codigo: uint32(b), bruto: uint32(b), ancho: s.ancho, esEspacioSimple: b == 32, largo: 1}
}

// esSubconjunto reconoce el prefijo de seis mayúsculas y un «+» que la
// especificación reserva para los subconjuntos (§9.6.4).
func esSubconjunto(nombre string) bool {
	if len(nombre) < 8 || nombre[6] != '+' {
		return false
	}
	for i := range 6 {
		if nombre[i] < 'A' || nombre[i] > 'Z' {
			return false
		}
	}
	return true
}

// fuenteDeReserva es lo que se usa cuando el flujo pinta texto sin haber
// seleccionado fuente, o con una que sus recursos no declaran. Es un PDF roto,
// pero pintar el texto con una métrica razonable es mejor que amontonarlo todo
// en el mismo punto. Mide como la Helvetica, que es como lo mide PDFium: con
// 500 para todo, «Issue 5954» salía «I ssue  5954» (issue5954.pdf de pdf.js,
// con la fuente en los recursos de /Pages y no en los de la página).
func fuenteDeReserva() *fuentePDF {
	f := &fuentePDF{familia: "sans-serif", anchoDef: 556, anchos: make(map[uint32]float64, len(anchosHelvetica))}
	for i, w := range anchosHelvetica {
		f.anchos[uint32(32+i)] = float64(w)
	}
	return f
}

// decodificar parte la cadena en códigos y resuelve texto y anchura de cada uno.
func (f *fuentePDF) decodificar(s pdfString) []glifo {
	out := make([]glifo, 0, len(s))
	if f.cmap != nil {
		for i := 0; i < len(s); {
			c, n := f.cmap.siguiente(s[i:])
			// §9.3.3: el espaciado de palabra va al código 32 de UN byte también
			// en una compuesta cuya CMap lo define así.
			g := f.glifoCompuesto(c, f.cmap.cid(c, n), n, n == 1 && c == 32)
			g.bruto, g.largo = c, n
			out = append(out, g)
			i += n
		}
		return out
	}
	if f.dosBytes {
		for i := 0; i+1 < len(s); i += 2 {
			c := uint32(binary.BigEndian.Uint16(s[i : i+2]))
			g := f.glifoCompuesto(c, c, 2, false)
			g.bruto, g.largo = c, 2
			out = append(out, g)
		}
		if len(s)%2 == 1 { // byte suelto al final: se toma como código corto
			c := uint32(s[len(s)-1])
			g := f.glifoCompuesto(c, c, 1, false)
			g.bruto, g.largo = c, 1
			out = append(out, g)
		}
		return out
	}
	for _, b := range s {
		out = append(out, f.glifoSimple(b))
	}
	return out
}

// codificar es lo contrario de decodificar: los códigos de ESTA fuente que se
// leen como `texto`. Sirve para escribir en un flujo de contenido con la fuente
// que ya usa la página.
//
// Falla con la primera letra que la fuente no puede pintar: en una compuesta,
// la que no esté en su /ToUnicode; en un subconjunto, la que no tenga anchura
// o cuyo glifo no esté en el programa incrustado (el generador no lo metió).
// Mejor decirlo que escribir un hueco.
func (f *fuentePDF) codificar(texto string) (pdfString, error) {
	inversa := f.tablaInversa()
	out := make(pdfString, 0, len(texto)*2)
	for _, r := range texto {
		c, ok := f.codigoDeRuna(r, inversa)
		if !ok && (r == '\u200b' || len(inversa) == 0) {
			return nil, ErrLetrasDesconocidas
		}
		if !ok {
			return nil, fmt.Errorf("pdf: la fuente de ese texto no tiene la letra «%c»", r)
		}
		out = f.anexarCodigo(out, c)
	}
	return out, nil
}

// anexarCodigo escribe un código con los bytes que le tocan en ESTA fuente: los
// que diga su CMap, dos en una compuesta Identity y uno en una simple.
func (f *fuentePDF) anexarCodigo(out pdfString, c uint32) pdfString {
	switch {
	case f.cmap != nil:
		for i := f.cmap.largo(c) - 1; i >= 0; i-- {
			out = append(out, byte((c>>(8*i))&0xFF))
		}
	case f.dosBytes:
		out = append(out, byte((c>>8)&0xFF), byte(c&0xFF))
	default:
		out = append(out, byte(c&0xFF))
	}
	return out
}

// tablaInversa construye el mapa carácter → código para codificar con esta fuente.
func (f *fuentePDF) tablaInversa() map[rune]uint32 {
	inversa := map[rune]uint32{}
	apuntar := func(c uint32, t string) {
		r, n := utf8.DecodeRuneInString(t)
		if n != len(t) || r == utf8.RuneError {
			return // ligaduras y vacíos: no son una letra
		}
		if _, ya := inversa[r]; !ya {
			inversa[r] = c
		}
	}
	if !f.dosBytes {
		enPrograma := f.glifosDelSubconjunto()
		for c := range uint32(256) {
			if texto, ok := f.escribible(byte(c), enPrograma); ok {
				apuntar(c, texto)
			}
		}
		return inversa
	}
	codigos := make([]uint32, 0, len(f.aUnicode))
	for c := range f.aUnicode {
		codigos = append(codigos, c)
	}
	slices.Sort(codigos) // el menor código gana, siempre el mismo
	for _, c := range codigos {
		if c <= 0xFFFF || f.cmap != nil {
			apuntar(c, f.aUnicode[c])
		}
	}
	f.apuntarInversaCID(apuntar)
	return inversa
}

// escribible da el texto del código c de una fuente simple, si se puede
// escribir con él: que la fuente lo dibuje, y avanzando lo que mide.
// enPrograma son los códigos con glifo en el programa (glifosDelSubconjunto).
func (f *fuentePDF) escribible(c byte, enPrograma *[256]bool) (string, bool) {
	codigo := uint32(c)
	if f.subconjunto && c != ' ' && f.anchos[codigo] <= 0 {
		return "", false
	}
	if f.type3 != nil && c != ' ' && f.type3.procs[f.type3.codificacion[c]] == nil {
		return "", false
	}
	if _, dicho := f.aUnicode[codigo]; f.type3 != nil && len(f.aUnicode) > 0 && !dicho {
		return "", false // ese código dibuja la caja de lo que falta, no la letra que le tocaría
	}
	texto := f.glifoDe(codigo, false).texto
	if enPrograma != nil && !enPrograma[c] && strings.ContainsFunc(texto, seVeComoLetra) {
		// Sin glifo, solo se descarta lo que tenía que verse: un espacio o un
		// carácter de control tampoco se ven en el original, y quitarlos impedía
		// reescribir la línea entera aunque no se tocaran.
		return "", false
	}
	if f.type3 == nil && len(f.anchos) > 0 && f.anchos[codigo] <= 0 && strings.ContainsFunc(texto, avanza) {
		// Sin anchura en /Widths, la letra no avanza lo suyo: Word da 0 a las
		// que el documento no usa y /MissingWidth a las de fuera del rango, y
		// escrita así salía encima de la siguiente o separada como a máquina.
		// Va con la sustituta, que trae las suyas.
		return "", false
	}
	return texto, true
}

// seVeComoLetra: un carácter que deja tinta, ni espacio ni de control.
func seVeComoLetra(r rune) bool {
	return unicode.IsGraphic(r) && !unicode.IsSpace(r)
}

// avanza: una letra que ocupa su sitio en la línea. Las marcas que se ponen
// sobre otra (la virama, una tilde combinante) no avanzan, y una anchura 0 en
// /Widths es la suya.
func avanza(r rune) bool {
	return seVeComoLetra(r) && !unicode.IsMark(r)
}

// glifosDelSubconjunto dice qué códigos de una fuente simple incrustada como
// subconjunto tienen glifo en su programa, o nil si no se sabe (sin programa
// legible). pdfTeX escribe en /Widths la anchura de todo el rango de la
// codificación, metiera o no la letra en el Type 1: la anchura sola daba por
// buena una «Q» que no existe, y lo escrito con ella no se veía, ni aquí ni en
// PDFium.
func (f *fuentePDF) glifosDelSubconjunto() *[256]bool {
	if !f.subconjunto || f.dosBytes || f.type3 != nil || len(f.programa) == 0 {
		return nil
	}
	cara, _ := f.caraSfnt()
	if cara == nil || f.reserva || f.delSistema {
		return nil
	}
	var hay [256]bool
	var buf sfnt.Buffer
	for c := range uint32(256) {
		if f.anchos[c] <= 0 {
			continue
		}
		gid, ok := f.indiceDeGlifo(cara, &buf, f.glifoDe(c, false))
		hay[c] = ok && gid != 0
	}
	return &hay
}

// apuntarInversaCID completa el mapa carácter → código con la `cmap` de la
// TrueType incrustada (runaDeCID), la CMap de /Encoding y, al final, la
// colección de Adobe, cuando no había /ToUnicode.
func (f *fuentePDF) apuntarInversaCID(apuntar func(uint32, string)) {
	f.apuntarInversaPorGlifo(apuntar)
	f.apuntarInversaColeccion(apuntar)
}

// apuntarInversaColeccion añade el texto que da la colección de Adobe a los
// CIDs de una compuesta Identity sin /ToUnicode, que es como se LEE una fuente
// que declara Adobe-Japan1 y nada más (las de macOS, OpenOffice): se leía pero
// no se podía editar. De un programa incrustado solo valen los CIDs con glifo,
// porque escribir otro sería escribir algo que no se ve (glifosDelSubconjunto).
// Va detrás de lo demás: apuntar se queda con el primer código de cada letra.
func (f *fuentePDF) apuntarInversaColeccion(apuntar func(uint32, string)) {
	if f.coleccion == "" || f.cmap != nil || !f.dosBytes {
		return
	}
	cargarCMapsAdobe()
	t := cmapsAdobe.textos[f.coleccion]
	if t == nil {
		return
	}
	incrustada := f.incrustada()
	for cid := uint32(1); int64(cid) < int64(len(t.runas)); cid++ {
		if (len(f.cidAGid) >= 2 || incrustada) && !f.tieneGlifoCID(cid) {
			continue
		}
		if texto := textoDeCIDAdobe(f.coleccion, cid); texto != "" {
			apuntar(cid, texto)
		}
	}
}

// tieneGlifoCID dice si el programa de una compuesta trae el glifo de un CID:
// por su /CIDToGIDMap o su charset, y si no hay mapa, por si /W le da anchura,
// que es lo que el generador declara de lo que metió en el subconjunto.
func (f *fuentePDF) tieneGlifoCID(cid uint32) bool {
	if len(f.cidAGid) >= 2 {
		return int(2*cid+1) < len(f.cidAGid) && f.cidAGid[2*cid]|f.cidAGid[2*cid+1] != 0
	}
	_, ok := f.anchos[cid]
	return ok
}

// incrustada dice si la fuente se pinta con su propio programa (el que
// incrusta el PDF) y no con una del sistema o de reserva.
func (f *fuentePDF) incrustada() bool {
	return f.familia == familiaIncrustada
}

// apuntarInversaPorGlifo es la inversa de runaDeCID: del carácter al CID por la
// `cmap` del propio programa.
func (f *fuentePDF) apuntarInversaPorGlifo(apuntar func(uint32, string)) {
	if len(f.gidARuna) == 0 {
		return
	}
	if f.cmap != nil && (len(f.cmap.cids) > 0 || len(f.cmap.rangos) > 0) {
		cods := make([]uint32, 0, len(f.cmap.cids))
		for c := range f.cmap.cids {
			cods = append(cods, c)
		}
		slices.Sort(cods)
		for _, c := range cods {
			if r, ok := f.runaDeCID(f.cmap.cids[c]); ok {
				apuntar(c, string(r))
			}
		}
		for _, rg := range f.cmap.rangos {
			for c := rg.desde; c <= rg.hasta && c-rg.desde < 70000; c++ {
				if r, ok := f.runaDeCID(rg.base + c - rg.desde); ok {
					apuntar(c, string(r))
				}
			}
		}
		return
	}
	if len(f.cidAGid) >= 2 {
		for cid := uint32(0); int(2*cid+1) < len(f.cidAGid); cid++ {
			if r, ok := f.runaDeCID(cid); ok {
				apuntar(cid, string(r))
			}
		}
		return
	}
	gids := make([]int, 0, len(f.gidARuna))
	for g := range f.gidARuna {
		gids = append(gids, int(g))
	}
	slices.Sort(gids)
	for _, g := range gids {
		apuntar(uint32(g), string(f.gidARuna[uint16(g)])) //nolint:gosec // G115: g proviene de uint16
	}
}

func (f *fuentePDF) codigoDeRuna(r rune, inversa map[rune]uint32) (uint32, bool) {
	if c, ok := inversa[r]; ok {
		return c, true
	}
	if !f.dosBytes {
		return 0, false
	}
	if f.cmap != nil && f.cmap.unicode != "" {
		return f.cmap.codigoUnicode(r)
	}
	if f.unicodeIdentidad && r > 0 && (r <= 0xFFFF || f.cmap != nil) && (r < 0xD800 || r > 0xDFFF) {
		return uint32(r), true
	}
	return 0, false
}

// medidasVerticales pone a un glifo de una fuente vertical su alto y su
// vector de posición (/W2 y /DW2), o los de omisión.
func (f *fuentePDF) medidasVerticales(g *glifo, cid uint32) {
	g.alto, g.vx, g.vy = f.altoDef, g.ancho/2, f.vyDef
	if h, ok := f.altos[cid]; ok {
		g.alto = h
	}
	if x, ok := f.vx[cid]; ok {
		g.vx = x
	}
	if y, ok := f.vy[cid]; ok {
		g.vy = y
	}
}

// glifoCompuesto resuelve un código de una fuente compuesta: la anchura va por
// CID y el texto por código (/ToUnicode se indexa por código, no por CID).
func (f *fuentePDF) glifoCompuesto(codigo, cid uint32, n int, espacio bool) glifo {
	g := glifo{ancho: f.anchoDef, esEspacioSimple: espacio, codigo: cid}
	if w, ok := f.anchos[cid]; ok {
		g.ancho = w
	}
	if f.vertical {
		f.medidasVerticales(&g, cid)
	}
	if t, ok := f.aUnicode[codigo]; ok {
		g.texto = t
		return g
	}
	if f.unicodeHeredado != "" {
		if t := textoDeCIDAdobe(f.unicodeHeredado, codigo); t != "" {
			g.texto = t
			return g
		}
	}
	if f.cmap != nil && f.cmap.unicode != "" {
		if t := f.cmap.textoUnicode(codigo, n); t != "" {
			g.texto = t
			return g
		}
	}
	if f.unicodeIdentidad && codigo > 0 && codigo <= maxRuna && (codigo < 0xD800 || codigo > 0xDFFF) {
		g.texto = string(rune(codigo))
		return g
	}
	if r, ok := f.runaParaTexto(cid); ok {
		g.texto = string(r)
		return g
	}
	if t := textoDeCIDAdobe(f.coleccion, cid); t != "" {
		g.texto = t
		return g
	}
	if len(f.aUnicode) > 0 && g.ancho == 0 {
		// Un CID de anchura 0 ausente del /ToUnicode de una fuente que sí lo trae
		// es una marca combinante posicionada sobre la base; emitir U+200B dentro
		// de la palabra partiría la búsqueda del texto base.
		return g
	}
	// Sin /ToUnicode ni tipografía que lo diga no hay forma honesta de saber qué
	// letra es. Se emite un espacio de anchura cero para no inventar texto en una
	// selección, pero el hueco sí avanza y la línea siguiente no se descoloca.
	g.texto = "\u200b"
	return g
}

// coleccionAdobe es la colección de CIDs de una compuesta si es una de las
// cuatro de Adobe con tabla: la de su CMap predefinida o, con Identity, la que
// declara el /CIDSystemInfo del descendiente. Cuenta el /Ordering aunque el
// /Registry no sea «Adobe»: el «Unidocs-Korea1» de issue5010.pdf numera sus
// CIDs como Adobe-Korea1, y así lo lee PDFium (con «Foo-Korea1», coreano; con
// «Foo-Bar», los códigos crudos).
func (l *lienzo) coleccionAdobe(descendiente pdfDict, cm *cmapCodigos) string {
	if cm != nil && cm.adobe != nil {
		return cm.adobe.coleccion
	}
	info, _ := l.d.resolver(descendiente["CIDSystemInfo"]).(pdfDict)
	orden, _ := l.d.resolver(info["Ordering"]).(pdfString)
	for _, c := range coleccionesAdobe {
		if c == "Adobe-"+string(orden) {
			return c
		}
	}
	return ""
}

// runaDeCID busca el carácter de un CID en la `cmap` de la propia TrueType:
// CID → glifo (por /CIDToGIDMap) → carácter.
func (f *fuentePDF) runaDeCID(cid uint32) (rune, bool) {
	return f.runaDeGlifo(f.gidARuna, cid)
}

// runaParaTexto es runaDeCID y, si no lo sabe, la `cmap` del programa que
// runasPorGlifo dejó para cuando faltara un código de una /ToUnicode a medias.
// Solo la usa el texto extraído: la edición escribe con lo que dice la
// /ToUnicode y, lo que no, lo declara en la copia ampliada con su /W.
func (f *fuentePDF) runaParaTexto(cid uint32) (rune, bool) {
	if r, ok := f.runaDeCID(cid); ok {
		return r, true
	}
	if f.runasPendientes != nil {
		f.runasDelPrograma, f.runasPendientes = f.runasPendientes(), nil
	}
	return f.runaDeGlifo(f.runasDelPrograma, cid)
}

func (f *fuentePDF) runaDeGlifo(gidARuna map[uint16]rune, cid uint32) (rune, bool) {
	if len(gidARuna) == 0 {
		return 0, false
	}
	gid := cid
	if len(f.cidAGid) > 0 {
		if int(2*cid+1) >= len(f.cidAGid) {
			return 0, false
		}
		gid = uint32(f.cidAGid[2*cid])<<8 | uint32(f.cidAGid[2*cid+1])
	}
	if gid > 0xFFFF {
		return 0, false
	}
	r, ok := gidARuna[uint16(gid)]
	return r, ok
}

func (f *fuentePDF) glifoDe(c uint32, espacio bool) glifo {
	if f.dosBytes {
		return f.glifoCompuesto(c, c, 2, espacio)
	}
	g := glifo{ancho: f.anchoDef, esEspacioSimple: espacio, codigo: c}
	if w, ok := f.anchos[c]; ok {
		g.ancho = w
	}
	if t, ok := f.aUnicode[c]; ok {
		g.texto = t
		return g
	}
	codigo := byte(c & 0xFF)
	if f.type3 != nil && f.type3.codificacion[codigo] == "" && g.ancho == 0 {
		return g
	}
	if t, ok := f.simple[codigo]; ok {
		g.texto = t
		return g
	}
	g.texto = textoWinAnsi(codigo)
	return g
}

// runaDeCodificacion es la letra que da la codificación (base y /Differences),
// sin mirar /ToUnicode: la que elige el glifo de una fuente sin incrustar. Un
// nombre de /Differences que no se conoce no da ninguna (0).
func (f *fuentePDF) runaDeCodificacion(c byte) rune {
	if t, ok := f.simple[c]; ok {
		return primeraRuna(t)
	}
	if f.nombresSimple[c] != "" {
		return 0
	}
	return primeraRuna(textoWinAnsi(c))
}

// sinLetra dice si la codificación deja el código c sin carácter: una tabla
// entera (la estándar, Symbol, la propia de una Type 1) que no lo nombra, un
// código de control que nada nombra, o uno que /Differences renombra a
// /.notdef o a un nombre que no es de ninguna letra. PDFium no pinta nada ahí,
// con /Widths o sin ellas, y en una de las 14 estándar sin /Widths avanza lo
// que el espacio. Antes el renombrado se quedaba con la letra de la base, y se
// pintaba la «A» de un «65 /.notdef» con lo que ella mide.
func (f *fuentePDF) sinLetra(c byte) bool {
	if n := f.nombresSimple[c]; n != "" {
		_, conLetra := textoDeNombreGlifo(n)
		return !conLetra
	}
	if _, ok := f.simple[c]; ok {
		return false
	}
	return f.codificacionCompleta || c < 0x20
}

// --- Construcción ------------------------------------------------------------

func (l *lienzo) fuente(nombre pdfName, recursos pdfDict) *fuentePDF {
	if recursos == nil {
		return fuenteDeReserva()
	}
	cat, _ := l.d.resolver(recursos["Font"]).(pdfDict)
	if cat == nil {
		return fuenteDeReserva()
	}
	ref, ok := cat[nombre]
	if !ok {
		return fuenteDeReserva()
	}
	fd, ok := l.d.resolver(ref).(pdfDict)
	if !ok {
		return fuenteDeReserva()
	}
	return l.fuenteDeDict(fd, refClave(ref))
}

func (l *lienzo) fuenteDeDict(fd pdfDict, clave string) *fuentePDF {
	if l.opts.SinTexto { // no la va a usar nadie, y prepararla es de lo que más cuesta
		return fuenteDeReserva()
	}
	if clave != "" {
		if f, ok := l.fuentes[clave]; ok {
			return f
		}
	}
	f := l.construir(fd)
	if clave != "" {
		if l.fuentes == nil { // un lienzo que solo mide, y un /ExtGState que trae su fuente
			l.fuentes = map[string]*fuentePDF{}
		}
		l.fuentes[clave] = f
	}
	return f
}

// compuesta lee lo que una Type 0 lleva en su /Encoding y en su descendiente, y da este.
func (l *lienzo) compuesta(fd pdfDict, f *fuentePDF) pdfDict {
	descendiente := fd
	f.dosBytes = true
	if arr, ok := l.d.resolver(fd["DescendantFonts"]).(pdfArray); ok && len(arr) > 0 {
		if dd, ok := l.d.resolver(arr[0]).(pdfDict); ok {
			descendiente = dd
		}
	}
	// Una CMap que no sea Identity parte la cadena en códigos de uno a cuatro
	// bytes y les da su CID (pdfcmap.go).
	switch v := l.d.resolver(fd["Encoding"]).(type) {
	case pdfName:
		f.cmap = cmapPredefinida(string(v))
		// «V» es la vertical de «H», la JIS X 0208 sin más (tabla 118): la
		// única predefinida cuyo nombre no acaba en «-V».
		f.vertical = v == "V" || strings.HasSuffix(string(v), "-V")
	case *pdfStream:
		f.cmap, f.vertical = l.d.leerCMapCodigos(v)
	}
	f.coleccion = l.coleccionAdobe(descendiente, f.cmap)
	f.cidTrueType = l.d.resolver(descendiente["Subtype"]) == pdfName("CIDFontType2")
	l.anchosCID(descendiente, f)
	if f.vertical {
		l.altosCID(descendiente, f)
	}
	if st, ok := l.d.resolver(descendiente["CIDToGIDMap"]).(*pdfStream); ok {
		if b, err := l.d.datosDeFlujo(st); err == nil {
			f.cidAGid = b
		}
	}
	return descendiente
}

func (l *lienzo) construir(fd pdfDict) *fuentePDF {
	f := &fuentePDF{origen: fd, anchos: map[uint32]float64{}, aUnicode: map[uint32]string{}, anchoDef: 500}
	sub, _ := l.d.resolver(fd["Subtype"]).(pdfName)
	base, _ := l.d.resolver(fd["BaseFont"]).(pdfName)
	nombreBase := string(base)
	f.nombreBase = nombreBase

	descendiente := fd
	switch {
	case sub == "Type0":
		descendiente = l.compuesta(fd, f)
	case l.chinaSimpleEnGBK(fd, nombreBase, sub):
		comoCompuestaGBK(f)
	default:
		f.simple, f.nombresSimple, f.tieneBaseEncoding, f.codificacionCompleta = l.codificacionSimpleConNombres(fd, nombreBase, sub)
		l.anchosSimples(fd, f)
		// Una fuente de tipo 3 no tiene contornos: sus glifos son flujos de
		// contenido y hay que EJECUTARLOS. Se lee aquí para que `mostrar` pueda
		// bifurcar sin volver a resolver el diccionario.
		f.type3 = l.leerType3(fd)
	}

	l.leerToUnicode(fd, f)

	desc, _ := l.d.resolver(descendiente["FontDescriptor"]).(pdfDict)
	l.runasPorGlifo(descendiente, desc, f)
	f.subconjunto = esSubconjunto(nombreBase)
	if n, ok := l.d.resolver(desc["FontName"]).(pdfName); ok && f.type3 != nil && nombreBase == "" {
		nombreBase = string(n) // una de tipo 3 no lleva /BaseFont, y Chrome lo dice aquí
	}
	f.negrita, f.italica = rasgos(nombreBase, l, desc)
	if desc != nil {
		flags, _ := comoEntero(l.d.resolver(desc["Flags"]))
		f.simbolica = flags&4 != 0 && !f.dosBytes
	}
	// Para sacar el texto no hace falta el programa de la fuente —el carácter
	// sale de /ToUnicode, /Encoding y /Widths—, y prepararlo (completar sus
	// tablas, rehacer su cmap) era casi todo el coste: un sumario del BOE pasaba
	// de 30 ms a varios segundos por página al extraer con el intérprete.
	sustituta := familiaSustituta(nombreBase, l, desc)
	f.conRemate, f.deAnchoFijo = sustituta == familiaCSSSerif, sustituta == familiaCSSMono
	if desc != nil && (desc["FontFile"] != nil || desc["FontFile2"] != nil || desc["FontFile3"] != nil || f.type3 != nil) {
		f.comoSeLlama(nombreBase, l, desc)
	}
	if l.texto == nil {
		f.familia = l.incrustar(desc, f, sub)
	}
	if f.familia == "" {
		f.familia = sustituta
	}
	return f
}

// prefijosChinosGBK son los nombres de las fuentes chinas de Windows, escritos
// en GBK, con los que PDFium lee una TrueType simple sin incrustar como si
// fuera china: 宋体 (SimSun), 黑体 (SimHei), 仿宋, 楷体 y 新宋体. Basta con que
// el /BaseFont empiece por uno («宋体,Bold», «仿宋_GB2312»); con prefijo de
// subconjunto, en latín («SimSun»), en UTF-8 o en otras escrituras, no.
var prefijosChinosGBK = [...]string{
	"\xCB\xCE\xCC\xE5", "\xBA\xDA\xCC\xE5", "\xB7\xC2\xCB\xCE", "\xBF\xAC\xCC\xE5",
	"\xD0\xC2\xCB\xCE\xCC\xE5",
}

// chinaSimpleEnGBK dice si una fuente simple es una de esas: TrueType, sin
// programa y con el nombre de una china de Windows en GBK. Sus cadenas van
// entonces en GBK, un byte para el ASCII y dos para cada ideograma, aunque
// declaren WinAnsi: es lo que escribían programas chinos antiguos, y PDFium
// las pinta y las extrae en chino (XiaoBiaoSong.pdf y SimFang-variant.pdf de
// pdf.js, de «目　录» y no «Ä¿¡¡Â¼»). Una Type 1 o una incrustada no.
func (l *lienzo) chinaSimpleEnGBK(fd pdfDict, nombreBase string, sub pdfName) bool {
	if sub != "TrueType" {
		return false
	}
	desc, _ := l.d.resolver(fd["FontDescriptor"]).(pdfDict)
	if tienePrograma(desc) {
		return false
	}
	for _, p := range prefijosChinosGBK {
		if strings.HasPrefix(nombreBase, p) {
			return true
		}
	}
	return false
}

// comoCompuestaGBK la lee como una compuesta con la CMap GBK-EUC-H de
// Adobe-GB1. Sus /Widths no cuentan, como en PDFium: un ideograma mide un
// cuadratín y un código de un byte, medio (lo que la SimSun).
func comoCompuestaGBK(f *fuentePDF) {
	f.dosBytes = true
	f.cmap = cmapPredefinida("GBK-EUC-H")
	f.coleccion = "Adobe-GB1"
	f.anchoDef = 1000
	if f.cmap == nil {
		return
	}
	for b := range uint32(0x81) {
		f.anchos[f.cmap.cid(b, 1)] = 500
	}
}

// runasPorGlifo saca el texto de una fuente compuesta de sus glifos cuando
// /ToUnicode no lo dice. Una /ToUnicode «identidad» —la CMap Identity-H
// copiada ahí— en una TrueType compuesta de Windows sin incrustar tampoco lo
// dice: sus códigos son glifos de la fuente del sistema, y es por glifo como la
// pinta Acrobat. issue5801.pdf salía «3/$1B/$72B» por «PLAN_LATO».
//
// Y cuando la /ToUnicode está a medias, los códigos que no dice salen de la
// `cmap` del programa incrustado, que se lee solo si hace falta: en
// PDFBOX-5838-0024320-reduced.pdf de PDFBox la del subconjunto de Times New
// Roman da 8 de las 14 letras de «Honors Research Project» y salía
// «H Re ea ch P ec » con huecos de U+200B (PDFium da «HRQRUV ReVeaUch»).
func (l *lienzo) runasPorGlifo(descendiente, desc pdfDict, f *fuentePDF) {
	if f.unicodeIdentidad && len(f.aUnicode) == 0 && l.esCIDDeWindowsSinIncrustar(descendiente, desc, f) {
		f.unicodeIdentidad = false
	}
	if !f.dosBytes || f.unicodeIdentidad || (f.cmap != nil && f.cmap.unicode != "") {
		return
	}
	if len(f.aUnicode) == 0 {
		f.gidARuna = l.runasSinToUnicode(descendiente, desc, f)
	} else if tienePrograma(desc) {
		f.runasPendientes = func() map[uint16]rune { return l.runasDeFuenteCompuesta(desc, f) }
	}
}

// runasSinToUnicode es glifo → carácter de una fuente compuesta sin /ToUnicode
// útil: de las tablas de su programa si viene incrustada y, si no, del orden
// de glifos de una TrueType básica de Windows (runasDeWindows).
//
// Ese orden vale también para un subconjunto incrustado sin `cmap` ni `post`
// que conserva los números de glifo de la fuente entera, si los anchos del /W
// lo confirman (anchosDeWindowsCuadran). Así vienen los dos PDF reales de
// SafeDocs de la carpeta UnknownFilter de pdf-differences: una Times New Roman
// Italic de 2533 glifos con 40 dibujados. Salía todo U+200B; PDFium y Poppler
// sacan los códigos tal cual, «*RXUQLHU» por «Gournier».
func (l *lienzo) runasSinToUnicode(descendiente, desc pdfDict, f *fuentePDF) map[uint16]rune {
	if out := l.runasDeFuenteCompuesta(desc, f); len(out) > 0 {
		return out
	}
	if l.esCIDDeWindowsSinIncrustar(descendiente, desc, f) {
		return runasDeWindows(f.nombreBase)
	}
	if l.esCIDDeWindows(descendiente, f) && len(f.cidAGid) == 0 {
		return l.runasDeWindowsIncrustada(desc, f)
	}
	return nil
}

// runasDeWindowsIncrustada es el orden de Windows para un subconjunto
// incrustado sin tablas que lo digan, si los anchos lo confirman, y solo en
// los glifos que el programa dibuja o que son espacios (sinGlifosVacios): lo
// que el subconjunto vació o no tiene no está en la página.
func (l *lienzo) runasDeWindowsIncrustada(desc pdfDict, f *fuentePDF) map[uint16]rune {
	todas := runasDeWindows(f.nombreBase)
	if !anchosDeWindowsCuadran(f, todas) {
		return nil
	}
	st, ok := l.d.resolver(desc["FontFile2"]).(*pdfStream)
	if !ok {
		return nil
	}
	b, err := l.d.datosDeFlujo(st)
	if err != nil || len(b) > l.topeFuente() {
		return nil
	}
	limpia, ok := normalizarSfnt(b, f.nombreBase)
	if !ok {
		return nil
	}
	maxp := datosTablaSfnt(limpia, "maxp")
	if len(maxp) < 6 {
		return nil
	}
	ng := int(binary.BigEndian.Uint16(maxp[4:6]))
	out := make(map[uint16]rune, len(todas))
	for gid, r := range todas {
		if int(gid) < ng {
			out[gid] = r
		}
	}
	sinGlifosVacios(limpia, out)
	return out
}

// anchosDeWindowsCuadran dice si los anchos que el /W da a los CIDs son los de
// los caracteres que el orden de Windows les asigna: los de la Helvetica, la
// Times o la Courier, que son los de la Arial, la Times New Roman y la Courier
// New. Un subconjunto que renumera sus glifos no pasa: con otra letra detrás
// de cada número, los anchos no cuadran. Se pide que cuadren nueve de cada
// diez, y al menos cuatro, con dos unidades de margen por el redondeo de las
// 2048 de la TrueType a las 1000 del PDF.
func anchosDeWindowsCuadran(f *fuentePDF, runas map[uint16]rune) bool {
	i := basicaDeWindows(f.nombreBase)
	if i < 0 || !basicasDeWindows[i].anchosEstandar || len(runas) == 0 {
		return false
	}
	tabla, fijo := tablaEstandar(f.nombreBase)
	vistos, cuadran := 0, 0
	for cid, w := range f.anchos {
		if cid > 0xFFFF {
			continue
		}
		r, ok := runas[uint16(cid)]
		if !ok {
			continue
		}
		esperado := fijo
		if tabla != nil {
			if esperado, ok = anchoEstandar(tabla, string(r)); !ok {
				continue
			}
		}
		vistos++
		if math.Abs(w-esperado) <= 2 {
			cuadran++
		}
	}
	return vistos >= 4 && cuadran*10 >= vistos*9
}

// esCIDDeWindows dice si la fuente es una TrueType compuesta sin /ToUnicode
// útil de una de las familias de Windows cuyo orden de glifos se conoce, venga
// incrustada o no.
func (l *lienzo) esCIDDeWindows(descendiente pdfDict, f *fuentePDF) bool {
	return f.dosBytes && (f.cmap == nil || f.cmap.unicode == "") &&
		l.d.resolver(descendiente["Subtype"]) == pdfName("CIDFontType2") &&
		basicaDeWindows(f.nombreBase) >= 0
}

// esCIDDeWindowsSinIncrustar dice si la fuente es una TrueType compuesta sin
// programa de una de las familias de Windows cuyo orden de glifos se conoce.
func (l *lienzo) esCIDDeWindowsSinIncrustar(descendiente, desc pdfDict, f *fuentePDF) bool {
	return !tienePrograma(desc) && l.esCIDDeWindows(descendiente, f)
}

// tienePrograma dice si el descriptor trae la fuente incrustada.
func tienePrograma(desc pdfDict) bool {
	if desc == nil {
		return false
	}
	for _, k := range []pdfName{"FontFile", "FontFile2", "FontFile3"} {
		if _, ok := desc[k]; ok {
			return true
		}
	}
	return false
}

// basicasDeWindows son las familias de Windows cuyo orden de glifos se
// conoce, con hasta dónde: el glifo de cada carácter de la Arial, la Times New
// Roman y la Courier New de Windows es el mismo hasta el 653 (ver
// tramosWGL4DeWindows). La Verdana coincide con ellas hasta el 194 y después
// sigue otro orden; la Century Gothic, contrastada con pdf.js solo en el ASCII,
// se queda en él (del 3 al 97). Arial Black lleva su propia tabla. Calibri y
// Cambria NO: hasta sus cifras están en otro sitio.
//
// anchosEstandar dice que la familia mide lo que la Helvetica, la Times o la
// Courier (tablaEstandar), que es con lo que anchosDeWindowsCuadran comprueba
// el orden de un subconjunto incrustado.
var basicasDeWindows = []struct {
	familia        string
	tramos         []tramoGlifos
	tope           uint16
	anchosEstandar bool
}{
	{"arial", tramosWGL4DeWindows[:], 653, true},
	{"arialblack", tramosArialBlack[:], 669, false},
	{"timesnewroman", tramosWGL4DeWindows[:], 653, true},
	{"couriernew", tramosWGL4DeWindows[:], 653, true},
	{"verdana", tramosWGL4DeWindows[:], 194, false},
	{"centurygothic", tramosWGL4DeWindows[:], 98, false},
}

// rasgosDeEstilo son lo único que puede ir detrás de la familia en el nombre
// de una de esas fuentes («Arial,BoldItalic», «TimesNewRomanPS-BoldMT»). Con
// cualquier otra cosa es otra fuente con otro orden: Arial Black, Arial Narrow
// o Arial Unicode MS no son la Arial, y con su tabla salían otras letras.
var rasgosDeEstilo = []string{"bold", "italic", "oblique", "regular", "mt", "ps"}

// basicaDeWindows dice qué familia de esas es la fuente por su nombre, con su
// estilo detrás y quizá subconjunto. -1 si no es ninguna. Se comparan sin
// espacios, comas ni guiones.
func basicaDeWindows(nombre string) int {
	if esSubconjunto(nombre) {
		nombre = nombre[7:]
	}
	n := claveNombreFuente(nombre)
	for i, b := range basicasDeWindows {
		if resto, ok := strings.CutPrefix(n, b.familia); ok && soloRasgos(resto) {
			return i
		}
	}
	return -1
}

// soloRasgos dice si s está hecha solo de rasgos de estilo.
func soloRasgos(s string) bool {
	for s != "" {
		corto := false
		for _, r := range rasgosDeEstilo {
			if resto, ok := strings.CutPrefix(s, r); ok {
				s, corto = resto, true
				break
			}
		}
		if !corto {
			return false
		}
	}
	return true
}

// runasDeWindows es glifo → carácter de una TrueType compuesta SIN incrustar,
// con Identity-H y sin /ToUnicode, como las que escribe Word: sus códigos son
// glifos de la fuente del sistema de quien la hizo, y en una de las familias
// básicas de Windows se sabe qué letra dibuja cada uno. Sin esto no había texto
// ni nada que pintar (issue11242_reduced.pdf y otras de pdf.js, en blanco), y
// con solo el ASCII el checo de issue13916.pdf perdía «š», «ě» y «ř»; Poppler
// pinta con esos números los glifos de otra fuente, que es basura. Lo que queda
// por encima del tope se queda sin texto: un hueco se ve, una letra cambiada no.
func runasDeWindows(nombre string) map[uint16]rune {
	i := basicaDeWindows(nombre)
	if i < 0 {
		return nil
	}
	return runasHastaGlifo(i)
}

// runasHastaGlifo construye la tabla de cada familia una vez.
var runasHastaGlifo = func() func(int) map[uint16]rune {
	var mu sync.Mutex
	hechas := map[int]map[uint16]rune{}
	return func(i int) map[uint16]rune {
		mu.Lock()
		defer mu.Unlock()
		if out, ok := hechas[i]; ok {
			return out
		}
		b := basicasDeWindows[i]
		out := make(map[uint16]rune, b.tope)
		for _, t := range b.tramos {
			for k := uint16(0); k < t.n && t.gid+k < b.tope; k++ {
				out[t.gid+k] = rune(t.runa + k)
			}
		}
		hechas[i] = out
		return out
	}
}()

// runasDeFuenteCompuesta extrae glifo -> carácter desde las tablas crudas del
// programa incrustado (`FontFile2`, `FontFile3` o `FontFile`) cuando una fuente
// compuesta carece de `/ToUnicode` útil.
func (l *lienzo) runasDeFuenteCompuesta(desc pdfDict, f *fuentePDF) map[uint16]rune {
	if desc == nil {
		return nil
	}
	if out := l.runasDeFontFile2(desc, f); out != nil {
		return out
	}
	if out := l.runasDeFontFile3(desc, f); out != nil {
		return out
	}
	return l.runasDeFontFile1(desc, f)
}

func (l *lienzo) runasDeFontFile2(desc pdfDict, f *fuentePDF) map[uint16]rune {
	st, ok := l.d.resolver(desc["FontFile2"]).(*pdfStream)
	if !ok {
		return nil
	}
	b, err := l.d.datosDeFlujo(st)
	if err != nil || len(b) > l.topeFuente() {
		return nil
	}
	limpia, ok := normalizarSfnt(b, f.nombreBase)
	if !ok {
		return nil
	}
	out := leerTablasCrudasSfnt(limpia).gidARuna
	sinGlifosVacios(limpia, out)
	return out
}

func (l *lienzo) runasDeFontFile3(desc pdfDict, f *fuentePDF) map[uint16]rune {
	st, ok := l.d.resolver(desc["FontFile3"]).(*pdfStream)
	if !ok {
		return nil
	}
	b, err := l.d.datosDeFlujo(st)
	if err != nil || len(b) <= 4 || len(b) > l.topeFuente() {
		return nil
	}
	s3, _ := l.d.resolver(st.Dict["Subtype"]).(pdfName)
	switch {
	case s3 == "OpenType" || esFlujoSfntOTTC(b):
		limpia, ok := normalizarSfnt(b, f.nombreBase)
		if !ok {
			return nil
		}
		crudo := leerTablasCrudasSfnt(limpia)
		if len(f.cidAGid) == 0 && len(crudo.cidAGidCFF) > 0 {
			f.cidAGid = crudo.cidAGidCFF
		}
		return crudo.gidARuna
	case s3 == "Type1C" || s3 == "CIDFontType0C" || esFlujoCFFCrudo(b):
		info, err := leerCFF(b)
		if err != nil {
			return nil
		}
		if info.cid {
			if len(f.cidAGid) == 0 {
				f.cidAGid = construirMapaCidCFF(info.cids)
			}
			return nil
		}
		return runasDeNombresCFF(info)
	}
	return nil
}

func (l *lienzo) runasDeFontFile1(desc pdfDict, f *fuentePDF) map[uint16]rune {
	st, ok := l.d.resolver(desc["FontFile"]).(*pdfStream)
	if !ok {
		return nil
	}
	b, err := l.d.datosDeFlujo(st)
	if err != nil || len(b) <= 4 || len(b) > l.topeFuente() {
		return nil
	}
	if esFlujoCFFCrudo(b) {
		info, err := leerCFF(b)
		if err != nil {
			return nil
		}
		if info.cid {
			if len(f.cidAGid) == 0 {
				f.cidAGid = construirMapaCidCFF(info.cids)
			}
			return nil
		}
		anchos := make([]float64, info.numGlifos)
		f.cmapType0SobreSimpleCFF(info, anchos)
		return f.gidARuna
	}
	if esFlujoSfntOTTC(b) {
		limpia, ok := normalizarSfnt(b, f.nombreBase)
		if !ok {
			return nil
		}
		crudo := leerTablasCrudasSfnt(limpia)
		if len(f.cidAGid) == 0 && len(crudo.cidAGidCFF) > 0 {
			f.cidAGid = crudo.cidAGidCFF
		}
		return crudo.gidARuna
	}
	if len(b) < 16 {
		return nil
	}
	len1, _ := numeroPDF(l.d.resolver(st.Dict["Length1"]))
	cff, err := type1ACFF(b, int(len1))
	if err != nil {
		return nil
	}
	info, err := leerCFF(cff)
	if err != nil {
		return nil
	}
	anchos := make([]float64, info.numGlifos)
	f.cmapType0SobreSimpleCFF(info, anchos)
	return f.gidARuna
}

// anchosSimples lee /FirstChar + /Widths, que es un array de anchuras
// consecutivas desde el primer código.
func (l *lienzo) anchosSimples(fd pdfDict, f *fuentePDF) {
	primero := 0
	if v, ok := comoEntero(l.d.resolver(fd["FirstChar"])); ok && v >= 0 && v <= 255 {
		primero = int(v)
	}
	arr, _ := l.d.resolver(fd["Widths"]).(pdfArray)

	// Type3 mide sus glifos en el espacio de /FontMatrix, no en milésimas; y un
	// código fuera de /FirstChar..LastChar sin /MissingWidth tiene anchura 0.
	escala := 1.0
	if s, _ := l.d.resolver(fd["Subtype"]).(pdfName); s == "Type3" {
		f.anchoDef = 0
		if fm, ok := l.d.resolver(fd["FontMatrix"]).(pdfArray); ok && len(fm) >= 1 {
			escala = comoReal(l.d.resolver(fm[0])) * 1000
		}
	}
	for i, w := range arr {
		if primero+i > 255 {
			break
		}
		f.anchos[uint32(primero+i)] = comoReal(l.d.resolver(w)) * escala
	}
	if len(arr) > 0 {
		// Con /Widths, lo que se sale del array no avanza salvo que lo diga
		// /MissingWidth (§9.6.2.1), como en Poppler y PDFium. Los 500 de
		// relleno son para la fuente que no trae anchuras.
		f.anchoDef = 0
	}
	if desc, ok := l.d.resolver(fd["FontDescriptor"]).(pdfDict); ok {
		if mw, ok := desc["MissingWidth"]; ok {
			f.anchoDef = comoReal(l.d.resolver(mw))
		}
	}
	if len(arr) == 0 {
		// Sin /Widths solo quedan las métricas de las 14 fuentes estándar, que la
		// especificación permite omitir precisamente porque el visor las conoce.
		aplicarMetricasEstandar(l, fd, f)
	}
}

// altosCID lee el desplazamiento vertical w1 de /DW2 y /W2 (§9.7.4.3), con las
// mismas dos formas que /W pero en tríos «w1 v1x v1y». Sin ellos, −1000.
func (l *lienzo) altosCID(dd pdfDict, f *fuentePDF) {
	f.altoDef, f.vyDef = -1000, 880
	f.altos, f.vx, f.vy = map[uint32]float64{}, map[uint32]float64{}, map[uint32]float64{}
	if a, ok := l.d.resolver(dd["DW2"]).(pdfArray); ok && len(a) == 2 {
		f.vyDef = comoReal(l.d.resolver(a[0]))
		f.altoDef = comoReal(l.d.resolver(a[1]))
	}
	arr, _ := l.d.resolver(dd["W2"]).(pdfArray)
	for i := 0; i+1 < len(arr); {
		c, ok := comoEntero(l.d.resolver(arr[i]))
		if !ok || c < 0 || c > maxCID {
			i++
			continue
		}
		if v, ok := l.d.resolver(arr[i+1]).(pdfArray); ok {
			l.altosCIDLista(f, c, v)
			i += 2
			continue
		}
		if i+2 >= len(arr) {
			return
		}
		l.altosCIDRango(f, c, arr[i+1:])
		i += 5
	}
}

func (l *lienzo) altosCIDLista(f *fuentePDF, c int64, v pdfArray) {
	for j := 0; 3*j < len(v) && c+int64(j) <= maxCID; j++ {
		cid := uint32(c + int64(j)) //nolint:gosec // G115: 0 ≤ c+j ≤ maxCID
		f.altos[cid] = comoReal(l.d.resolver(v[3*j]))
		if 3*j+2 < len(v) {
			f.vx[cid] = comoReal(l.d.resolver(v[3*j+1]))
			f.vy[cid] = comoReal(l.d.resolver(v[3*j+2]))
		}
	}
}

func (l *lienzo) altosCIDRango(f *fuentePDF, c int64, resto pdfArray) {
	hasta, _ := comoEntero(l.d.resolver(resto[0]))
	if hasta < c || hasta-c >= 70000 || hasta > maxCID {
		return
	}
	w1 := comoReal(l.d.resolver(resto[1]))
	vx, vy, tieneV := 0.0, 0.0, len(resto) >= 4
	if tieneV {
		vx = comoReal(l.d.resolver(resto[2]))
		vy = comoReal(l.d.resolver(resto[3]))
	}
	for x := c; x <= hasta; x++ {
		cid := uint32(x) //nolint:gosec // G115: 0 ≤ x ≤ maxCID
		f.altos[cid] = w1
		if tieneV {
			f.vx[cid], f.vy[cid] = vx, vy
		}
	}
}

// anchosCID lee /W de una fuente compuesta, que admite dos formas mezcladas en
// el mismo array: «c [w1 w2 …]» y «cPrimero cUltimo w».
func (l *lienzo) anchosCID(dd pdfDict, f *fuentePDF) {
	f.anchoDef = 1000
	if v, ok := dd["DW"]; ok {
		f.anchoDef = comoReal(l.d.resolver(v))
	}
	arr, _ := l.d.resolver(dd["W"]).(pdfArray)
	for i := 0; i < len(arr); {
		c, ok := comoEntero(l.d.resolver(arr[i]))
		if !ok {
			i++
			continue
		}
		if i+1 >= len(arr) {
			break
		}
		if c < 0 || c > maxCID {
			// Un CID fuera de rango viene de un fichero manipulado: se salta en vez
			// de truncarlo, que colocaría la anchura sobre OTRO glifo.
			i += 2
			continue
		}
		switch v := l.d.resolver(arr[i+1]).(type) {
		case pdfArray:
			for j, w := range v {
				if cid := c + int64(j); cid <= maxCID {
					f.anchos[uint32(cid)] = comoReal(l.d.resolver(w))
				}
			}
			i += 2
		default:
			hasta, _ := comoEntero(v)
			if i+2 >= len(arr) {
				return
			}
			w := comoReal(l.d.resolver(arr[i+2]))
			// Un rango absurdo llenaría el mapa hasta agotar la memoria.
			if hasta >= c && hasta-c < 70000 && hasta <= maxCID {
				for x := c; x <= hasta; x++ {
					f.anchos[uint32(x)] = w
				}
			}
			i += 3
		}
	}
}

// codificacionSimpleConNombres resuelve /Encoding: la base y las /Differences,
// que es como un PDF mete un símbolo suelto en un hueco de la tabla. Sin base
// explícita, una Type 1 usa la codificación de su programa, ZapfDingbats la suya
// y el resto de Type 1 la estándar (§9.6.5.2); en una TrueType lo que falte se
// sigue leyendo como WinAnsi, salvo en una simbólica con `cmap` de Macintosh
// (simbolicaConCmapMac). El último valor dice si la base da la tabla entera
// (ver codificacionCompleta).
func (l *lienzo) codificacionSimpleConNombres(fd pdfDict, base string, sub pdfName) (tabla, nombres map[byte]string, conBase, completa bool) {
	tabla = map[byte]string{}
	nombres = map[byte]string{}
	var baseEnc pdfName
	var difs pdfArray
	switch v := l.d.resolver(fd["Encoding"]).(type) {
	case pdfName:
		baseEnc = v
	case pdfDict:
		baseEnc, _ = l.d.resolver(v["BaseEncoding"]).(pdfName)
		difs, _ = l.d.resolver(v["Differences"]).(pdfArray)
	}
	if l.codificacionUnica(base, sub, fd) {
		baseEnc = ""
	}
	completa = l.aplicarBase(tabla, baseEnc, base, sub, fd)
	codigo := 0
	for _, e := range difs {
		switch x := l.d.resolver(e).(type) {
		case int64:
			if x < 0 || x > 255 {
				codigo = -1
			} else {
				codigo = int(x)
			}
		case float64:
			if x < 0 || x > 255 {
				codigo = -1
			} else {
				codigo = int(x)
			}
		case pdfName:
			if codigo >= 0 && codigo < 256 {
				nombres[byte(codigo)] = string(x)
				if t, ok := textoDeNombreGlifo(string(x)); ok && !nombreDeDibujoType3(sub, codigo, string(x), t) {
					tabla[byte(codigo)] = t
				}
			}
			codigo++
		}
	}
	return tabla, nombres, baseEnc != "", completa
}

// nombreDeDibujoType3 dice si un nombre de /Differences de una Type 3 sin
// /ToUnicode nombra solo el dibujo de /CharProcs y no su carácter, y entonces
// el texto es el del código. Pasa con «/square» o «/triangle» sobre una letra
// ASCII imprimible, que no se cambia por un símbolo geométrico (U+2000..), y
// con los «/a192» que TeX numera por el código: son de la lista de
// ZapfDingbats, que en una Type 3 no aplica. PDFium y Poppler sacan ahí «À» y
// no «➚» (french_diacritics.pdf de pdf.js).
func nombreDeDibujoType3(sub pdfName, codigo int, nombre, texto string) bool {
	if sub != "Type3" {
		return false
	}
	if _, dingbat := runaZapfDingbats(nombre); dingbat {
		return true
	}
	r, _ := utf8.DecodeRuneInString(texto)
	return codigo >= 32 && codigo < 127 && r >= 0x2000
}

// codificacionUnica dice si es una Symbol o una ZapfDingbats de las catorce estándar, sin
// incrustar: tienen su codificación y no hay otra, y PDFium no mira ahí un /WinAnsiEncoding ni
// un /BaseEncoding. Con él, su «α» salía «a».
func (l *lienzo) codificacionUnica(base string, sub pdfName, fd pdfDict) bool {
	if sub != "Type1" || (!esSymbolNombre(base) && claveSinEstilo(base) != "zapfdingbats") {
		return false
	}
	desc, _ := l.d.resolver(fd["FontDescriptor"]).(pdfDict)
	return !tienePrograma(desc)
}

// aplicarBase pone la codificación base de una fuente simple (ver
// codificacionSimpleConNombres) y dice si la tabla queda entera.
func (l *lienzo) aplicarBase(tabla map[byte]string, baseEnc pdfName, base string, sub pdfName, fd pdfDict) bool {
	switch baseEnc {
	case "WinAnsiEncoding":
		for b, r := range winAnsiEspecial {
			tabla[b] = string(r)
		}
		for _, b := range vinetasWinAnsi {
			tabla[b] = "•"
		}
	case "MacRomanEncoding":
		for c := 128; c < 256; c++ {
			tabla[byte(c)] = textoMacRoman(byte(c))
		}
	case "StandardEncoding":
		aplicarEstandar(tabla)
		return true
	case "":
		n := strings.ToLower(base)
		switch sub {
		case "Type1", "MMType1":
			desc, _ := l.d.resolver(fd["FontDescriptor"]).(pdfDict)
			switch {
			case l.codificacionPropia(desc, tabla):
			case strings.Contains(n, "dingbats"):
				aplicarZapfDingbats(tabla)
			case strings.Contains(n, "symbol"):
				aplicarSymbol(tabla)
			default:
				aplicarEstandar(tabla)
			}
			return true
		case "TrueType":
			desc, _ := l.d.resolver(fd["FontDescriptor"]).(pdfDict)
			if desc == nil || (desc["FontFile2"] == nil && desc["FontFile3"] == nil) {
				switch {
				case strings.Contains(n, "dingbats"):
					aplicarZapfDingbats(tabla)
					return true
				case strings.Contains(n, "symbol"):
					aplicarSymbol(tabla)
					return true
				default:
					aplicarEstandar(tabla)
				}
			} else if l.simbolicaConCmapMac(desc) {
				for c := 128; c < 256; c++ {
					tabla[byte(c)] = textoMacRoman(byte(c))
				}
			}
		}
	}
	return false
}

// simbolicaConCmapMac dice si una TrueType incrustada sin /Encoding es
// simbólica y su programa trae la `cmap` de Macintosh (1,0) y no la de
// Unicode (3,1). Entonces un código de 128 a 255 es el carácter de Mac Roman,
// que es lo que eligen esa tabla y PDFium, y no el de WinAnsi: «àâçé» y no
// «ˆ‰\x8dŽ» en issue2017r.pdf de pdf.js. Con la bandera de no simbólica, o
// sin esa tabla, sigue WinAnsi. Y con la (3,1) también, aunque PDFium lea Mac
// Roman: la Arial de issue15910.pdf numera su (1,0) con los códigos de
// WinAnsi, su (3,1) dice que el glifo del 0xE4 es la «ä» y PDFium da «Allg‰u».
func (l *lienzo) simbolicaConCmapMac(desc pdfDict) bool {
	flags, _ := comoEntero(l.d.resolver(desc["Flags"]))
	st, ok := l.d.resolver(desc["FontFile2"]).(*pdfStream)
	if flags&4 == 0 || !ok {
		return false
	}
	datos, err := l.d.datosDeFlujo(st)
	if err != nil {
		return false
	}
	cmap := datosTablaSfnt(datos, "cmap")
	return cmapConSubtabla(cmap, 1, 0) && !cmapConSubtabla(cmap, 3, 1)
}

// cmapConSubtabla dice si una tabla `cmap` lista la subtabla (pid, psid).
func cmapConSubtabla(cmap []byte, pid, psid uint16) bool {
	if len(cmap) < 4 {
		return false
	}
	be := binary.BigEndian
	for i := range int(be.Uint16(cmap[2:4])) {
		rec := 4 + 8*i
		if rec+8 > len(cmap) {
			return false
		}
		if be.Uint16(cmap[rec:]) == pid && be.Uint16(cmap[rec+2:]) == psid {
			return true
		}
	}
	return false
}

// nombresDeGlifo es el trozo corriente de la lista de Adobe: la puntuación y los
// signos que un generador mete por /Differences porque no caben en la codificación
// base. La lista entera es la de `textoDeListaAdobe`; esta se lee también al revés,
// de la letra al nombre, y por eso cada letra está una sola vez.
var nombresDeGlifo = map[string]rune{
	"space": ' ', "exclam": '!', "quotedbl": '"', "numbersign": '#', "dollar": '$',
	"percent": '%', "ampersand": '&', "quotesingle": '\'', "quoteright": '’',
	"quoteleft": '‘', "parenleft": '(', "parenright": ')', "asterisk": '*',
	"plus": '+', "comma": ',', "hyphen": '-', "period": '.', "slash": '/',
	"zero": '0', "one": '1', "two": '2', "three": '3', "four": '4', "five": '5',
	"six": '6', "seven": '7', "eight": '8', "nine": '9', "colon": ':',
	"semicolon": ';', "less": '<', "equal": '=', "greater": '>', "question": '?',
	"at": '@', "bracketleft": '[', "backslash": '\\', "bracketright": ']',
	"asciicircum": '^', "underscore": '_', "grave": '`', "braceleft": '{',
	"bar": '|', "braceright": '}', "asciitilde": '~', "quotedblleft": '“',
	"quotedblright": '”', "quotedblbase": '„', "quotesinglbase": '‚',
	"endash": '–', "emdash": '—', "bullet": '•', "dagger": '†',
	"daggerdbl": '‡', "ellipsis": '…', "perthousand": '‰',
	"guilsinglleft": '‹', "guilsinglright": '›', "guillemotleft": '«',
	"guillemotright": '»', "fraction": '⁄', "florin": 'ƒ',
	"trademark": '™', "Euro": '€', "currency": '¤',
	"sterling": '£', "yen": '¥', "cent": '¢', "section": '§',
	"paragraph": '¶', "copyright": '©', "registered": '®',
	"degree": '°', "plusminus": '±', "multiply": '×',
	"divide": '÷', "minus": '−', "periodcentered": '·',
	"exclamdown": '¡', "questiondown": '¿', "germandbls": 'ß',
	"ordfeminine": 'ª', "ordmasculine": 'º', "logicalnot": '¬',
	"onequarter": '¼', "onehalf": '½', "threequarters": '¾',
	"fi": 'ﬁ', "fl": 'ﬂ', "ff": 'ﬀ', "ffi": 'ﬃ', "ffl": 'ﬄ',
	"nbspace": ' ', "hyphensoft": '­', "arrowright": '→',
	"arrowleft": '←', "arrowup": '↑', "arrowdown": '↓',
	"checkmark": '✓', "circle": '○', "square": '■',
	"alpha": 'α', "beta": 'β', "gamma": 'γ', "delta": 'δ', "epsilon": 'ε',
	"zeta": 'ζ', "eta": 'η', "theta": 'θ', "iota": 'ι', "kappa": 'κ',
	"lambda": 'λ', "nu": 'ν', "xi": 'ξ', "omicron": 'ο', "pi": 'π',
	"rho": 'ρ', "sigma": 'σ', "sigma1": 'ς', "tau": 'τ', "upsilon": 'υ',
	"phi": 'φ', "chi": 'χ', "psi": 'ψ', "omega": 'ω',
	"Alpha": 'Α', "Beta": 'Β', "Gamma": 'Γ', "Delta": 'Δ', "Epsilon": 'Ε',
	"Zeta": 'Ζ', "Eta": 'Η', "Theta": 'Θ', "Iota": 'Ι', "Kappa": 'Κ',
	"Lambda": 'Λ', "Mu": 'Μ', "Nu": 'Ν', "Xi": 'Ξ', "Omicron": 'Ο',
	"Pi": 'Π', "Rho": 'Ρ', "Sigma": 'Σ', "Tau": 'Τ', "Upsilon": 'Υ',
	"Phi": 'Φ', "Chi": 'Χ', "Psi": 'Ψ', "Omega": 'Ω',
	"infinity": '∞', "integral": '∫', "summation": '∑', "product": '∏',
	"radical": '√', "partialdiff": '∂', "lessequal": '≤', "greaterequal": '≥',
	"notequal": '≠', "approxequal": '≈', "equivalence": '≡', "element": '∈',
	"notelement": '∉', "intersection": '∩', "union": '∪', "emptyset": '∅',
	"logicaland": '∧', "logicalor": '∨', "arrowboth": '↔', "lozenge": '◊',
}

// --- /ToUnicode --------------------------------------------------------------

// leerToUnicode interpreta la CMap de /ToUnicode. No es un flujo de contenido
// normal: son bloques `beginbfchar`/`beginbfrange` con pares de cadenas hex.
//
// Hay generadores que ponen ahí la CMap Identity-H —por nombre o copiando el
// fichero de Adobe, que es de CIDs y no trae ni un `bfchar`—: declaran que el
// código es el carácter, y así se lee.
func (l *lienzo) leerToUnicode(fd pdfDict, f *fuentePDF) {
	var st *pdfStream
	switch v := l.d.resolver(fd["ToUnicode"]).(type) {
	case pdfName:
		f.unicodeIdentidad = strings.HasPrefix(string(v), "Identity")
		return
	case *pdfStream:
		st = v
	default:
		return
	}
	datos, err := l.d.datosDeFlujo(st)
	if err != nil {
		return
	}
	cidIdentidad := l.interpretarCMapToUnicode(datos, f)
	if len(f.aUnicode) == 0 && !cidIdentidad && len(l.d.listaDeNombres(st.Dict["Filter"])) == 0 {
		if inflado, err := inflar(datos); err == nil {
			cidIdentidad = l.interpretarCMapToUnicode(inflado, f)
		}
	}
	f.unicodeIdentidad = len(f.aUnicode) == 0 && cidIdentidad
}

func (l *lienzo) interpretarCMapToUnicode(flujo []byte, f *fuentePDF) bool {
	cidIdentidad := false
	l.d.recorrerCMap(flujo, func(op string, pila []pdfObj) {
		switch op {
		case "endbfchar":
			for i := 0; i+1 < len(pila); i += 2 {
				o, ok1 := pila[i].(pdfString)
				dst, ok2 := pila[i+1].(pdfString)
				if ok1 && ok2 {
					if t := strings.Trim(textoUTF16(dst), "\x00"); t != "" {
						f.aUnicode[codigoDeHex(o)] = t
					}
				}
			}
		case "endbfrange":
			l.rangoBF(pila, f)
		case "endcidrange":
			for i := 0; i+2 < len(pila); i += 3 {
				a, ok := pila[i].(pdfString)
				cid, ok2 := comoEntero(pila[i+2])
				cidIdentidad = cidIdentidad || (ok && ok2 && int64(codigoDeHex(a)) == cid)
			}
		case "usecmap":
			if n := len(pila); n > 0 {
				if nombre, ok := pila[n-1].(pdfName); ok {
					f.unicodeHeredado = coleccionDeCMapUCS2(string(nombre))
				}
			}
		}
	})
	return cidIdentidad
}

// coleccionDeCMapUCS2 es la colección de una CMap predefinida de CIDs a UCS-2
// («Adobe-Korea1-UCS2»), que es la que una /ToUnicode puede heredar con
// `usecmap` para no listar sus miles de CIDs: lo hace la de issue5010.pdf de
// pdf.js, que solo añade cinco. PDFium la sigue (con la de Adobe-Japan1 saca
// japonés de esos mismos códigos) y aquí salían espacios de anchura cero.
func coleccionDeCMapUCS2(nombre string) string {
	base, ok := strings.CutSuffix(nombre, "-UCS2")
	if !ok {
		return ""
	}
	for _, c := range coleccionesAdobe {
		if c == base {
			return c
		}
	}
	return ""
}

func (l *lienzo) rangoBF(pila []pdfObj, f *fuentePDF) {
	for i := 0; i+2 < len(pila); i += 3 {
		desde, ok1 := pila[i].(pdfString)
		hasta, ok2 := pila[i+1].(pdfString)
		if !ok1 || !ok2 {
			continue
		}
		a, b := codigoDeHex(desde), codigoDeHex(hasta)
		if b < a || b-a > 70000 {
			continue
		}
		switch dst := pila[i+2].(type) {
		case pdfString:
			// Rango consecutivo: el último punto de código se incrementa.
			us := utf16Puntos(dst)
			if len(us) == 0 {
				continue
			}
			for c := a; c <= b; c++ {
				copia := append([]uint16(nil), us...)
				copia[len(copia)-1] += uint16((c - a) & 0xFFFF)
				f.aUnicode[c] = string(utf16.Decode(copia))
			}
		case pdfArray:
			for j, e := range dst {
				if s, ok := e.(pdfString); ok && a+uint32(j) <= b {
					f.aUnicode[a+uint32(j)] = textoUTF16(s)
				}
			}
		}
	}
}

// codigoDeHex convierte la cadena de una CMap a número: sus bytes son el código,
// en orden de mayor a menor peso.
func codigoDeHex(s pdfString) uint32 {
	var v uint32
	for i, b := range s {
		if i >= 4 {
			break
		}
		v = v<<8 | uint32(b)
	}
	return v
}

func utf16Puntos(s pdfString) []uint16 {
	out := make([]uint16, 0, len(s)/2)
	for i := 0; i+1 < len(s); i += 2 {
		out = append(out, binary.BigEndian.Uint16(s[i:i+2]))
	}
	if len(s) == 1 {
		out = append(out, uint16(s[0]))
	}
	return out
}

func textoUTF16(s pdfString) string {
	t := string(utf16.Decode(utf16Puntos(s)))
	// Un destino de un solo carácter nulo aparece en subconjuntos mal generados;
	// dejarlo metería NUL en el SVG, que es un carácter XML inválido.
	return strings.ReplaceAll(t, "\x00", "")
}

// --- Sustitución e incrustación ---------------------------------------------

func rasgos(nombre string, l *lienzo, desc pdfDict) (negrita, italica bool) {
	n := strings.ToLower(nombre)
	negrita = strings.Contains(n, "bold") || strings.Contains(n, "black") ||
		strings.Contains(n, "heavy") || strings.Contains(n, "semibold")
	italica = strings.Contains(n, "italic") || strings.Contains(n, "oblique")
	if desc == nil {
		return negrita, italica
	}
	if v, ok := comoEntero(l.d.resolver(desc["Flags"])); ok {
		const italicaBit = 1 << 6
		italica = italica || v&italicaBit != 0
	}
	if v, ok := desc["ItalicAngle"]; ok && math.Abs(comoReal(l.d.resolver(v))) > 4 {
		italica = true
	}
	if v, ok := desc["FontWeight"]; ok && comoReal(l.d.resolver(v)) >= 600 {
		negrita = true
	}
	if v, ok := desc["StemV"]; ok && comoReal(l.d.resolver(v)) >= 120 {
		negrita = true
	}
	return negrita, italica
}

// Las letras con remate y las de ancho fijo que ni lo llevan en el nombre ni lo dicen en
// /Flags, que las de TeX traen siempre a 4.
var (
	nombreConRemate = expresion.Perezosa(`^(cm|sf|ec|tc)(r|rm|bx|b|ti|bi|bxti|bxsl|sl|csc|cc|u|mi|mib)[0-9]+$|` +
		`nimbusrom|palladio|palatino|pagella|termes|schola|bonum|bookman|century|charter|utopia|libertin|stix|xits|caslon|baskerville|bodoni|didot`)
	nombreDeAnchoFijo = expresion.Perezosa(`^(cm|sf|ec|tc)(tt|itt|sltt|tcsc|st|it)[0-9]+$|nimbusmon|typewriter|inconsolat|menlo`)
	nombreEnNegrita   = expresion.Perezosa(`^(cm|sf|ec|tc)(bx|b|bi|bxti|bxsl|mib|ssbx)[0-9]+$|nimbus.*-medi|-(bd|blk|hv|sb|demi)|bold|black([-, ]|it|obl|$)|heavy|negr[ei]ta`)
	// nombreConEstilo son las que ya dicen cómo van: una «VerdanaRegular» lo es, diga lo que diga
	// por dentro.
	nombreConEstilo = expresion.Perezosa(`regular|roman|book|normal|medium|light|thin|ital|obli`)
	// nombreDePaloSeco son las que no tienen remate aunque su nombre lleve «Century», o un
	// «Roman» o un «Book» que en ellas es el grueso.
	nombreDePaloSeco = expresion.Perezosa(`sans|gothic|grotes[kq]|helvet|arial|futura|frutiger|univers|avenir|gotham|myriad|verdana|tahoma|calibri|segoe|optima`)
)

// comoSeLlama corrige los rasgos de una fuente incrustada con lo que dice su nombre: con
// ellos se elige la que se le parece para escribir lo que no tiene.
func (f *fuentePDF) comoSeLlama(nombre string, l *lienzo, desc pdfDict) {
	if esSubconjunto(nombre) {
		nombre = nombre[7:]
	}
	nombre = strings.ToLower(nombre)
	switch {
	case nombreDePaloSeco.MatchString(nombre):
		f.conRemate = false
	case !f.conRemate && !f.deAnchoFijo:
		f.deAnchoFijo = nombreDeAnchoFijo.MatchString(nombre)
		f.conRemate = !f.deAnchoFijo && nombreConRemate.MatchString(nombre)
	}
	// El /StemV no cuenta: Chrome pone 141 a una Regular, y otros, hasta 500 a una Helvetica.
	f.negrita = nombreEnNegrita.MatchString(nombre) || comoReal(l.d.resolver(desc["FontWeight"])) >= 600
	if !f.negrita && !f.italica && !nombreConEstilo.MatchString(nombre) {
		f.negrita, f.italica = l.estiloDelPrograma(desc)
	}
}

// estiloDelPrograma es lo que dice de sí misma una TrueType incrustada. Ghostscript da el mismo
// nombre a la normal, la negrita y la cursiva («AAAAAA+TrebuchetMS»); solo cambia esto.
func (l *lienzo) estiloDelPrograma(desc pdfDict) (negrita, italica bool) {
	st, ok := l.d.resolver(desc["FontFile2"]).(*pdfStream)
	if !ok {
		return false, false
	}
	estilo, ok := l.d.macStyles[st]
	if !ok {
		if datos, err := l.d.datosDeFlujo(st); err == nil {
			if head := datosTablaSfnt(datos, "head"); len(head) >= 46 {
				estilo = head[45]
			}
		}
		if l.d.macStyles == nil {
			l.d.macStyles = map[*pdfStream]byte{}
		}
		l.d.macStyles[st] = estilo
	}
	return estilo&1 != 0, estilo&2 != 0
}

// familiaSustituta elige la familia genérica CSS que más se parece. Es el plan B
// cuando la fuente no viene incrustada o no se puede reemitir.
func familiaSustituta(nombre string, l *lienzo, desc pdfDict) string {
	n := strings.ToLower(nombre)
	fijo := strings.Contains(n, "courier") || strings.Contains(n, "mono") ||
		strings.Contains(n, "consol")
	// «Sans» en el nombre manda sobre «serif» y sobre /Flags: Microsoft Sans
	// Serif o una «SansSerif» son de palo seco, y con Liberation Serif detrás
	// pintarlas con remate ya se ve.
	sinRemate := strings.Contains(n, "sans") || strings.Contains(n, "gothic") ||
		strings.Contains(n, "grotesk")
	serif := !nombreDePaloSeco.MatchString(n) && (strings.Contains(n, "times") || strings.Contains(n, "serif") ||
		strings.Contains(n, "georgia") || strings.Contains(n, "garamond") ||
		strings.Contains(n, "book") || strings.Contains(n, "roman") ||
		strings.Contains(n, "minion") || strings.Contains(n, "cambria"))
	if desc != nil {
		if v, ok := comoEntero(l.d.resolver(desc["Flags"])); ok {
			const (
				pasoFijo  = 1 << 0
				conRemate = 1 << 1
			)
			fijo = fijo || v&pasoFijo != 0
			serif = serif || v&conRemate != 0
		}
	}
	serif = serif && !sinRemate
	switch {
	case fijo:
		return familiaCSSMono
	case serif:
		return familiaCSSSerif
	default:
		return familiaCSSSans
	}
}

// Las tres familias de sustitución, en CSS para el SVG. El PNG elige su cara de
// reserva por ellas (`caraDeReserva`).
const (
	familiaCSSMono  = "ui-monospace,monospace"
	familiaCSSSerif = "Georgia,'Times New Roman',serif"
	familiaCSSSans  = "'Helvetica Neue',Helvetica,Arial,sans-serif"
	// familiaIncrustada es la de una que trae su programa en el PDF.
	familiaIncrustada = "incrustada"
)

// incrustar prepara la tipografía que trae el PDF y devuelve familiaIncrustada.
// Cadena vacía = no se pudo, hay que sustituir.
func (l *lienzo) incrustar(desc pdfDict, f *fuentePDF, sub pdfName) string {
	if desc == nil {
		return ""
	}
	var datos []byte
	if st, ok := l.d.resolver(desc["FontFile2"]).(*pdfStream); ok {
		if b, err := l.d.datosDeFlujo(st); err == nil && len(b) > 4 && len(b) <= l.topeFuente() {
			switch {
			case esFlujoCFFCrudo(b):
				if otf, ok := f.envolverCFFCrudo(b); ok {
					datos = otf
				}
			case len(b) > 12:
				datos = b
			}
		}
	}
	if datos == nil {
		datos = l.programaFontFile3(desc, f)
	}
	if datos == nil {
		datos = l.programaType1(desc, f)
	}
	if datos == nil || len(datos) > l.topeFuente() {
		return ""
	}

	if !l.prepararFuenteIncrustada(datos, sub, f) {
		return ""
	}

	return familiaIncrustada
}

// programaFontFile3 lee /FontFile3. El contenedor OpenType se sirve tal cual;
// un CFF suelto se envuelve en uno (pdfcff.go), que es lo que abren el
// navegador y el rasterizador.
func (l *lienzo) programaFontFile3(desc pdfDict, f *fuentePDF) []byte {
	st, ok := l.d.resolver(desc["FontFile3"]).(*pdfStream)
	if !ok {
		return nil
	}
	b, err := l.d.datosDeFlujo(st)
	if err != nil || len(b) <= 4 || len(b) > l.topeFuente() {
		return nil
	}
	s3, _ := l.d.resolver(st.Dict["Subtype"]).(pdfName)
	switch {
	case s3 == "OpenType" || esFlujoSfntOTTC(b):
		if len(b) > 12 {
			return b
		}
	case s3 == "Type1C" || s3 == "CIDFontType0C" || esFlujoCFFCrudo(b):
		if otf, ok := f.envolverCFFCrudo(b); ok {
			return otf
		}
	case len(b) >= 16:
		if cff, err := type1ACFF(b, 0); err == nil {
			if otf, ok := f.envolverCFF(cff); ok {
				f.yaEnvueltaCFF = true
				return otf
			}
		}
	}
	return nil
}

// envolverCFFCrudo envuelve un CFF tal como viene en el fichero. En una
// fuente compuesta, un CFF que no es CID-keyed se lee por índice de glifo: el
// CID es el glifo, como en Poppler y pdf.js, y no el código de su codificación
// (bug898853.pdf pintaba «$BOBEJBO» por «Canadian»). Por eso el aplanado
// conserva el orden. Una Type 1 convertida (programaType1) sí va por su
// codificación, que es lo único que ordena sus glifos (issue11740_reduced.pdf).
func (f *fuentePDF) envolverCFFCrudo(b []byte) ([]byte, bool) {
	cff := aplanarSeacCFF(b)
	if f.dosBytes {
		cff = aplanarCFFEnSfnt(b, unidadesCFFDeType1)
		f.cidEsGlifo = true
	}
	otf, ok := f.envolverCFF(cff)
	f.yaEnvueltaCFF = ok
	return otf, ok
}

// programaType1 convierte la Type 1 de /FontFile en CFF (pdftype1.go) y la
// envuelve en OpenType como un CFF suelto, aceptando también flujos CFF o SFNT
// colocados por error en /FontFile (issue5751.pdf).
func (l *lienzo) programaType1(desc pdfDict, f *fuentePDF) []byte {
	st, ok := l.d.resolver(desc["FontFile"]).(*pdfStream)
	if !ok {
		return nil
	}
	b, err := l.d.datosDeFlujo(st)
	if err != nil || len(b) <= 4 || len(b) > l.topeFuente() {
		return nil
	}
	if esFlujoCFFCrudo(b) {
		if otf, ok := f.envolverCFFCrudo(b); ok {
			return otf
		}
		return nil
	}
	if esFlujoSfntOTTC(b) {
		return b
	}
	if len(b) < 16 {
		return nil
	}
	len1, _ := numeroPDF(l.d.resolver(st.Dict["Length1"]))
	cff, err := type1ACFF(b, int(len1))
	if err != nil {
		return nil
	}
	if otf, ok := f.envolverCFF(cff); ok {
		f.yaEnvueltaCFF = true
		return otf
	}
	return nil
}

func esFlujoCFFCrudo(b []byte) bool {
	return len(b) > 4 && b[0] == 1 && b[1] == 0 && b[2] >= 4 && b[3] >= 1 && b[3] <= 4
}

func esFlujoSfntOTTC(b []byte) bool {
	if len(b) <= 12 {
		return false
	}
	if string(b[:4]) == "ttcf" {
		return true
	}
	_, ok := versionSfntNormalizada(b[:4])
	return ok
}

func (l *lienzo) prepararFuenteIncrustada(datos []byte, sub pdfName, f *fuentePDF) bool {
	if f.yaEnvueltaCFF {
		f.guardarPrograma(l, datos)
		return true
	}
	limpia, ok := normalizarSfnt(datos, f.nombreBase)
	if !ok {
		return false
	}
	f.crudo = leerTablasCrudasSfnt(limpia)
	if !f.crudo.esOTTO {
		f.desplLSB = desplazamientosLSB(limpia)
	}
	if f.dosBytes && len(f.cidAGid) == 0 && len(f.crudo.cidAGidCFF) > 0 {
		f.cidAGid = f.crudo.cidAGidCFF
	}
	if f.dosBytes && len(f.aUnicode) == 0 && len(f.gidARuna) == 0 && len(f.crudo.gidARuna) > 0 {
		f.gidARuna = f.crudo.gidARuna
	}

	datos = f.repararTablasMetricasSfnt(limpia)

	if sub != "Type0" {
		parcheada, ok := f.cmapSimpleParaTexto(datos)
		if !ok {
			return false
		}
		f.guardarPrograma(l, parcheada)
		return true
	}

	parcheada, ok := f.reescribirCmapCompuesta(datos, f.crudo.numGlifos)
	if !ok {
		return false
	}
	f.guardarPrograma(l, parcheada)
	return true
}

// completarMetadatosTTF repone tablas que un subconjunto PDF puede omitir.
// post formato 3 declara que no hay nombres; OS/2 conserva peso y métricas del
// head/hhea; name y hmtx se sanean para OTS. Si la fuente está truncada o tiene
// desplazamientos fuera de rango, la devuelve intacta.
func (f *fuentePDF) completarMetadatosTTF(datos []byte) []byte {
	limpia, ok := normalizarSfnt(datos, f.nombreBase)
	if !ok {
		return datos
	}
	return f.repararTablasMetricasSfnt(limpia)
}

func datosTablaSfnt(datos []byte, etiqueta string) []byte {
	return tablaSfntEn(datos, 0, etiqueta)
}

// tablaSfntEn es datosTablaSfnt para un directorio de tablas que empieza en
// offDir, como el de cada cara de una colección (.ttc), cuyos desplazamientos
// cuentan desde el principio del fichero.
func tablaSfntEn(datos []byte, offDir int, etiqueta string) []byte {
	if offDir < 0 || offDir+12 > len(datos) {
		return nil
	}
	be := binary.BigEndian
	for i := 0; i < int(be.Uint16(datos[offDir+4:])); i++ {
		pos := offDir + 12 + 16*i
		if pos+16 > len(datos) {
			return nil
		}
		if string(datos[pos:pos+4]) != etiqueta {
			continue
		}
		off, longitud := uint64(be.Uint32(datos[pos+8:pos+12])), uint64(be.Uint32(datos[pos+12:pos+16]))
		if off+longitud > uint64(len(datos)) {
			return nil
		}
		return datos[off : off+longitud]
	}
	return nil
}

// cmapSimpleParaTexto resuelve cada código con las mismas reglas del PNG sobre
// las tablas crudas originales y reconstruye Unicode → glifo (incluida la banda
// visual U+E000+código para ligaduras, variantes y fuentes simbólicas).
func (f *fuentePDF) cmapSimpleParaTexto(datos []byte) ([]byte, bool) {
	crudo := f.crudo
	if crudo == nil {
		crudo = leerTablasCrudasSfnt(datos)
		f.crudo = crudo
	}
	f.cmapUnicode = crudo.tieneUnicode
	f.cmapMacRoman = crudo.tieneMac
	unicodeAGlifo := map[uint16]uint16{}

	registrar := func(codigo uint32) {
		g := f.glifoDe(codigo, codigo == 32)
		gid, ok := f.resolverGlifoSimple(crudo, g)
		if !ok || gid == 0 {
			return
		}
		f.simpleGid[codigo] = gid
		unicodeAGlifo[0xE000+uint16(codigo&0xFF)] = gid
		rs := []rune(g.texto)
		if len(rs) == 1 && rs[0] > 0 && rs[0] <= 0xFFFF && rs[0] != 0xFFFD && (rs[0] < 0xE000 || rs[0] > 0xE0FF) {
			u := uint16(rs[0] & 0xFFFF)
			if _, ya := unicodeAGlifo[u]; !ya {
				unicodeAGlifo[u] = gid
			}
		}
	}
	for _, codigo := range f.ordenCodigosSimples() {
		registrar(codigo)
	}
	if len(unicodeAGlifo) == 0 {
		unicodeAGlifo[0xE000] = 0
	}
	salida, ok := reescribirCmapUnicodeTTF(datos, unicodeAGlifo)
	return salida, ok
}

// ordenCodigosSimples ordena los 256 códigos para poblar la `cmap`: primero los
// que tienen `/ToUnicode` coincidente con `/Encoding`, después el resto con
// `/ToUnicode` explícito y por último los códigos sin `/ToUnicode`.
func (f *fuentePDF) ordenCodigosSimples() [256]uint32 {
	var out [256]uint32
	pos := 0
	for codigo := range uint32(256) {
		t, ok := f.aUnicode[codigo]
		if ok && f.runaEncodingSimple(byte(codigo)) == primeraRuna(t) {
			out[pos] = codigo
			pos++
		}
	}
	for codigo := range uint32(256) {
		t, ok := f.aUnicode[codigo]
		if ok && f.runaEncodingSimple(byte(codigo)) != primeraRuna(t) {
			out[pos] = codigo
			pos++
		}
	}
	for codigo := range uint32(256) {
		if _, ok := f.aUnicode[codigo]; !ok {
			out[pos] = codigo
			pos++
		}
	}
	return out
}

func (f *fuentePDF) runaEncodingSimple(c byte) rune {
	if t, ok := f.simple[c]; ok {
		return primeraRuna(t)
	}
	if f.nombresSimple[c] != "" {
		return 0
	}
	if f.tieneBaseEncoding && c >= 0x20 {
		return primeraRuna(textoWinAnsi(c))
	}
	return 0
}

// guardarPrograma conserva el programa preparado durante el render por si
// `pdfraster.go` o un recorte de texto (`Tr` 4-7 en SVG) piden sus contornos.
func (f *fuentePDF) guardarPrograma(l *lienzo, datos []byte) {
	if !l.recolectando {
		f.programa = datos
	}
}

// maxFuenteIncrustada acota lo que se reemite en el SVG. Una CJK completa pasa
// de 15 MB y multiplicaría por diez el peso de la página; por encima del tope se
// sustituye, que se ve peor pero llega: el navegador pone la letra con una
// fuente del sistema.
const maxFuenteIncrustada = 6 << 20

// maxFuenteRaster es el tope cuando se pinta en PNG, que no reemite nada: solo
// lee los contornos que usa. Ahí sustituir no es «peor pero llega», porque las
// fuentes de reserva no traen ideogramas y el texto CJK desaparecía: la MS
// Mincho de 10 MB de issue9262_reduced.pdf salía como un «1» suelto.
const maxFuenteRaster = 32 << 20

// topeFuente es el tamaño máximo de un programa de fuente incrustado. El de
// PNG vale solo si hay rasterizador: la extracción de texto también va sin SVG,
// pero no pinta, y descomprimir decenas de megas en cada página para sacar
// texto que ya da /ToUnicode sería trabajo tirado.
func (l *lienzo) topeFuente() int {
	if l.r != nil || l.letra != nil {
		return maxFuenteRaster
	}
	return maxFuenteIncrustada
}

// --- Reconstrucción de la tabla cmap ----------------------------------------

// reescribirCmapTTF devuelve el TrueType con una tabla `cmap` nueva que mapea
// Unicode → índice de glifo, deducida de /ToUnicode. Sin ella, una fuente
// Identity-H incrustada no sabe qué dibujar para una letra.
//
// Se emite formato 4 en la plataforma (3,1), que es el que todos los navegadores
// entienden y el que su saneador de fuentes acepta sin discutir.
// de campos con sus validaciones; no hay bucle que extraer.
//
//nolint:gocyclo // Construir una subtabla cmap de formato 4 es una secuencia
func reescribirCmapTTF(ttf []byte, aUnicode map[uint32]string) ([]byte, bool) {
	if len(aUnicode) == 0 || len(ttf) < 12 {
		return nil, false
	}
	// Invertir: carácter → glifo. Si dos glifos dan el mismo carácter (ligaduras
	// descompuestas, variantes), gana el de índice menor, que es el que el
	// subconjunto colocó primero y casi siempre la forma normal.
	inverso := map[uint16]uint16{}
	for gid, texto := range aUnicode {
		rs := []rune(texto)
		if len(rs) != 1 || gid > 0xFFFF || rs[0] > 0xFFFF || rs[0] == 0 {
			continue
		}
		u := uint16(rs[0] & 0xFFFF)
		if v, ok := inverso[u]; !ok || gid&0xFFFF < uint32(v) {
			inverso[u] = uint16(gid & 0xFFFF)
		}
	}
	return reescribirCmapUnicodeTTF(ttf, inverso)
}

// reescribirCmapUnicodeTTF conserva también alias Unicode del mismo glifo.
//
//nolint:gocyclo // Construcción y validación de una subtabla cmap de formato 4.
func reescribirCmapUnicodeTTF(ttf []byte, inverso map[uint16]uint16) ([]byte, bool) {
	if len(inverso) == 0 {
		return nil, false
	}

	claves := make([]int, 0, len(inverso))
	for u := range inverso {
		claves = append(claves, int(u))
	}
	sort.Ints(claves)

	// Segmentos: un tramo consecutivo con delta constante cabe en uno solo.
	type seg struct{ ini, fin, delta uint16 }
	var segs []seg
	for _, k := range claves {
		u := uint16(k & 0xFFFF)
		g := inverso[u]
		delta := g - u // aritmética uint16, que es exactamente lo que pide idDelta
		if n := len(segs); n > 0 && segs[n-1].delta == delta && segs[n-1].fin+1 == u {
			segs[n-1].fin = u
			continue
		}
		segs = append(segs, seg{ini: u, fin: u, delta: delta})
	}
	// El último segmento tiene que ser el centinela 0xFFFF (§cmap formato 4).
	if segs[len(segs)-1].fin != 0xFFFF {
		segs = append(segs, seg{ini: 0xFFFF, fin: 0xFFFF, delta: 1})
	}

	n := len(segs)
	sub := make([]byte, 0, 16+n*8)
	be := binary.BigEndian
	u16 := func(v uint16) { sub = be.AppendUint16(sub, v) }
	longitud := 16 + n*8
	u16(4)
	u16(uint16(longitud & 0xFFFF))
	u16(0) // idioma
	u16(uint16(n * 2 & 0xFFFF))
	potencia := uint16(1)
	sel := uint16(0)
	for int(potencia)*2 <= n {
		potencia *= 2
		sel++
	}
	u16(potencia * 2)
	u16(sel)
	u16(uint16(n*2&0xFFFF) - potencia*2)
	for _, s := range segs {
		u16(s.fin)
	}
	u16(0) // relleno reservado
	for _, s := range segs {
		u16(s.ini)
	}
	for _, s := range segs {
		u16(s.delta)
	}
	for range segs {
		u16(0) // idRangeOffset: 0 = usar idDelta directamente
	}

	tabla := make([]byte, 0, 12+len(sub))
	tabla = be.AppendUint16(tabla, 0) // versión
	tabla = be.AppendUint16(tabla, 1) // una subtabla
	tabla = be.AppendUint16(tabla, 3) // plataforma Windows
	tabla = be.AppendUint16(tabla, 1) // BMP Unicode
	tabla = be.AppendUint32(tabla, 12)
	tabla = append(tabla, sub...)

	return reemplazarTablaSfnt(ttf, "cmap", tabla)
}

// reemplazarTablaSfnt reconstruye un fichero sfnt sustituyendo (o añadiendo) una
// tabla. Hay que rehacer el directorio entero porque cambian los desplazamientos
// de todo lo que va detrás.
func reemplazarTablaSfnt(fuente []byte, etiqueta string, contenido []byte) ([]byte, bool) {
	be := binary.BigEndian
	if len(fuente) < 12 {
		return nil, false
	}
	version := be.Uint32(fuente[0:4])
	numTablas := int(be.Uint16(fuente[4:6]))
	if numTablas <= 0 || numTablas > 512 || 12+numTablas*16 > len(fuente) {
		return nil, false
	}

	type entrada struct {
		tag   string
		datos []byte
	}
	var tablas []entrada
	visto := false
	for i := range numTablas {
		rec := fuente[12+i*16 : 12+i*16+16]
		tag := string(rec[0:4])
		off := int(be.Uint32(rec[8:12]))
		lon := int(be.Uint32(rec[12:16]))
		if off < 0 || lon < 0 || off+lon > len(fuente) {
			return nil, false
		}
		if tag == etiqueta {
			tablas = append(tablas, entrada{tag, contenido})
			visto = true
			continue
		}
		tablas = append(tablas, entrada{tag, fuente[off : off+lon]})
	}
	if !visto {
		tablas = append(tablas, entrada{etiqueta, contenido})
	}
	// El directorio va ordenado por etiqueta; el saneador de fuentes del
	// navegador rechaza el fichero si no lo está.
	sort.Slice(tablas, func(i, j int) bool { return tablas[i].tag < tablas[j].tag })

	n := len(tablas)
	cabecera := 12 + n*16
	// Capacidad, no longitud: el directorio se rellena por índice más abajo y
	// las tablas se van anexando detrás.
	out := make([]byte, cabecera, cabecera+4096)
	be.PutUint32(out[0:4], version)
	be.PutUint16(out[4:6], uint16(n&0xFFFF))
	potencia := 1
	sel := 0
	for potencia*2 <= n {
		potencia *= 2
		sel++
	}
	be.PutUint16(out[6:8], uint16(potencia*16&0xFFFF))
	be.PutUint16(out[8:10], uint16(sel&0xFFFF))
	be.PutUint16(out[10:12], uint16((n*16-potencia*16)&0xFFFF))

	for i, t := range tablas {
		off := len(out)
		out = append(out, t.datos...)
		for len(out)%4 != 0 { // cada tabla empieza en múltiplo de 4
			out = append(out, 0)
		}
		rec := out[12+i*16 : 12+i*16+16]
		copy(rec[0:4], t.tag)
		be.PutUint32(rec[4:8], sumaSfnt(t.datos))
		be.PutUint32(rec[8:12], uint32(off&0xFFFFFFFF))
		be.PutUint32(rec[12:16], uint32(len(t.datos)&0xFFFFFFFF))
	}
	return out, true
}

// sumaSfnt es la suma de comprobación de una tabla: enteros de 32 bits sumados
// con desbordamiento, rellenando con ceros hasta múltiplo de cuatro.
func sumaSfnt(b []byte) uint32 {
	var s uint32
	for i := 0; i < len(b); i += 4 {
		var v uint32
		for j := range 4 {
			v <<= 8
			if i+j < len(b) {
				v |= uint32(b[i+j])
			}
		}
		s += v
	}
	return s
}

// --- Métricas de las 14 fuentes estándar ------------------------------------

// aplicarMetricasEstandar rellena las anchuras cuando el PDF omite /Widths, algo
// que la especificación permite solo con las 14 fuentes estándar. Sin esto el
// avance sería cero y el texto saldría amontonado en el margen.
func aplicarMetricasEstandar(l *lienzo, fd pdfDict, f *fuentePDF) {
	base, _ := l.d.resolver(fd["BaseFont"]).(pdfName)
	tabla, def := tablaEstandar(string(base))
	f.anchoDef = def
	if n := strings.ToLower(string(base)); strings.Contains(n, "zapf") || strings.Contains(n, "dingbat") {
		aplicarMetricasSimbolicas(f, &anchosDingbats, aplicarZapfDingbats)
		return
	} else if strings.Contains(n, "symbol") {
		aplicarMetricasSimbolicas(f, &anchosSymbol, aplicarSymbol)
		return
	}
	if tabla == nil {
		return // Courier es de paso fijo
	}
	for i, w := range tabla {
		f.anchos[uint32(32+i)] = float64(w)
	}
	// Lo demás, por su carácter: de 128 a 255 el de WinAnsi si la codificación
	// no dice otro, y por debajo, o en ASCII, el que /Differences ponga (la «ł»
	// que un campo sin apariencia escribe en un código libre).
	for c := range 256 {
		t := f.simple[byte(c)]
		if f.sinLetra(byte(c)) {
			// Lo que mide el espacio, como PDFium: con lo que mide por defecto
			// (556 en la Helvetica), una tabla de caracteres de TCPDF corría el
			// resto de la línea. Salvo el espacio renombrado a /.notdef, que en
			// PDFium no avanza (issue4304.pdf de pdf.js).
			f.anchos[uint32(c)] = float64(tabla[0])
			if c == ' ' && f.nombresSimple[byte(c)] == ".notdef" {
				f.anchos[uint32(c)] = 0
			}
			continue
		}
		if t == "" {
			if c < 128 {
				continue
			}
			t = textoWinAnsi(byte(c))
		}
		if c >= 32 && c <= 126 && t == string(rune(c)) {
			continue
		}
		if w, ok := anchoEstandar(tabla, t); ok {
			f.anchos[uint32(c)] = w
		}
	}
}

// aplicarMetricasSimbolicas pone las anchuras de Symbol o ZapfDingbats, que
// van por código de su codificación propia. Un código que /Differences
// renombra mide lo que el glifo de ese nombre: «/degree» sobre el 1 es el
// grado de Symbol, 400. Con el ancho medio para todo, un TJ que superpone dos
// θ desplazando hacia atrás sus 521 las dejaba corridas 1,6 puntos, y salían
// en negrita (issue11150_reduced.pdf de pdf.js).
func aplicarMetricasSimbolicas(f *fuentePDF, anchos *[256]uint16, codificacion func(map[byte]string)) {
	propia := map[byte]string{}
	codificacion(propia)
	porTexto := map[string]float64{}
	for c := 255; c >= 0; c-- { // si dos códigos dan el mismo texto, manda el primero
		if t, ok := propia[byte(c)]; ok && anchos[c] > 0 {
			porTexto[t] = float64(anchos[c])
		}
	}
	for c := 0; c < 256; c++ {
		w := float64(anchos[c])
		if t, ok := f.simple[byte(c)]; ok && t != propia[byte(c)] {
			if wt, ok := porTexto[t]; ok {
				w = wt
			}
		}
		if w > 0 {
			f.anchos[uint32(c)] = w
		}
	}
}

// tablaEstandar es la tabla de anchos de una de las fuentes estándar por su
// nombre, con el ancho de lo que no está en ella. Sin tabla (nil), todos los
// glifos miden lo mismo: Courier, que es de paso fijo, y Symbol y Dingbats.
// La usan también las páginas de un XFA dinámico, que se escriben con ellas.
func tablaEstandar(nombreBase string) (*[95]uint16, float64) {
	n := strings.ToLower(nombreBase)
	switch {
	case strings.Contains(n, "courier"):
		return nil, 600
	case strings.Contains(n, "times"):
		cursiva := strings.Contains(n, "italic") || strings.Contains(n, "oblique")
		switch {
		case strings.Contains(n, "bold") && cursiva:
			return &anchosTimesNegritaCursiva, 500
		case strings.Contains(n, "bold"):
			return &anchosTimesNegrita, 500
		case cursiva:
			return &anchosTimesCursiva, 500
		}
		return &anchosTimes, 500
	case strings.Contains(n, "zapf"), strings.Contains(n, "dingbat"):
		return nil, 760
	case strings.Contains(n, "symbol"):
		return nil, 600
	case strings.Contains(n, "bold"):
		return &anchosHelveticaNegrita, 556
	}
	return &anchosHelvetica, 556
}

// anchoEstandar es el ancho de un carácter fuera de ASCII con una tabla
// estándar: el de su letra base («é» mide lo que «e»), salvo los que no tienen.
func anchoEstandar(tabla *[95]uint16, t string) (float64, bool) {
	switch t {
	case "…":
		return 1000, true
	case "º", "ª":
		return 300, true
	case "\u00a0":
		// El 0xA0 de WinAnsi y el 0xCA de MacRoman son el glifo «space» (Anexo D,
		// nota 6): miden lo que el espacio, no la anchura por defecto
		// (bug850854.pdf, bug878026.pdf).
		return float64(tabla[0]), true
	}
	if d := norm.NFD.String(t); d != "" && d[0] >= 32 && d[0] <= 126 {
		return float64(tabla[d[0]-32]), true
	}
	// Lo que no se descompone en una letra de la tabla («ł», «ß», «€», las
	// comillas tipográficas) mide lo que en la Liberation que la sustituye,
	// que tiene las anchuras de Arial y Times New Roman, que son las de la
	// Helvetica y la Times: la «ł» de «Załącznik» medía 556 y no 222.
	if f := sustitutaMetrica(tabla); f != nil {
		if r, tam := utf8.DecodeRuneInString(t); tam == len(t) && r != utf8.RuneError {
			if g := f.Glifo(r); g != 0 {
				return float64(f.Avance(g)), true
			}
		}
	}
	return 0, false
}

// sustitutaMetrica es la Liberation que mide como la fuente de la tabla.
func sustitutaMetrica(tabla *[95]uint16) *pdffuente.Fuente {
	switch tabla {
	case &anchosHelvetica:
		return pdffuente.Pila(false, false)[1]
	case &anchosHelveticaNegrita:
		return pdffuente.Pila(true, false)[1]
	case &anchosTimes:
		return pdffuente.Serif(false, false)
	case &anchosTimesNegrita:
		return pdffuente.Serif(true, false)
	case &anchosTimesCursiva:
		return pdffuente.Serif(false, true)
	case &anchosTimesNegritaCursiva:
		return pdffuente.Serif(true, true)
	}
	return nil
}

// Anchuras de los códigos 32 a 126 tomadas de las métricas AFM publicadas por
// Adobe para las fuentes estándar. La Helvetica oblicua comparte tabla con la
// recta porque mide exactamente lo mismo; la Times cursiva no: su «M» mide 833
// y no 889, y su «w», 667 y no 722. Con la tabla de la recta, «Medicine Bow  936»
// en Times-Italic sin /Widths acababa seis píxeles más allá que en PDFium
// (issue6019.pdf de pdf.js).
var (
	anchosHelvetica = [95]uint16{
		278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278,
		556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556,
		1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778,
		667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556,
		333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556,
		556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584,
	}
	anchosHelveticaNegrita = [95]uint16{
		278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278,
		556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 333, 333, 584, 584, 584, 611,
		975, 722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611, 833, 722, 778,
		667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 333, 278, 333, 584, 556,
		333, 556, 611, 556, 611, 556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611,
		611, 611, 389, 556, 333, 611, 556, 778, 556, 556, 500, 389, 280, 389, 584,
	}
	anchosTimes = [95]uint16{
		250, 333, 408, 500, 500, 833, 778, 180, 333, 333, 500, 564, 250, 333, 250, 278,
		500, 500, 500, 500, 500, 500, 500, 500, 500, 500, 278, 278, 564, 564, 564, 444,
		921, 722, 667, 667, 722, 611, 556, 722, 722, 333, 389, 722, 611, 889, 722, 722,
		556, 722, 667, 556, 611, 722, 722, 944, 722, 722, 611, 333, 278, 333, 469, 500,
		333, 444, 500, 444, 500, 444, 333, 500, 500, 278, 278, 500, 278, 778, 500, 500,
		500, 500, 333, 389, 278, 500, 500, 722, 500, 500, 444, 480, 200, 480, 541,
	}
	anchosTimesNegrita = [95]uint16{
		250, 333, 555, 500, 500, 1000, 833, 278, 333, 333, 500, 570, 250, 333, 250, 278,
		500, 500, 500, 500, 500, 500, 500, 500, 500, 500, 333, 333, 570, 570, 570, 500,
		930, 722, 667, 722, 722, 667, 611, 778, 778, 389, 500, 778, 667, 944, 722, 778,
		611, 778, 722, 556, 667, 722, 722, 1000, 722, 722, 667, 333, 278, 333, 581, 500,
		333, 500, 556, 444, 556, 444, 333, 500, 556, 278, 333, 556, 278, 833, 556, 500,
		556, 556, 444, 389, 333, 556, 500, 722, 500, 500, 444, 394, 220, 394, 520,
	}
	anchosTimesCursiva = [95]uint16{
		250, 333, 420, 500, 500, 833, 778, 214, 333, 333, 500, 675, 250, 333, 250, 278,
		500, 500, 500, 500, 500, 500, 500, 500, 500, 500, 333, 333, 675, 675, 675, 500,
		920, 611, 611, 667, 722, 611, 611, 722, 722, 333, 444, 667, 556, 833, 667, 722,
		611, 722, 611, 500, 556, 722, 611, 833, 611, 556, 556, 389, 278, 389, 422, 500,
		333, 500, 500, 444, 500, 444, 278, 500, 500, 278, 278, 444, 278, 722, 500, 500,
		500, 500, 389, 389, 278, 500, 444, 667, 444, 444, 389, 400, 275, 400, 541,
	}
	anchosTimesNegritaCursiva = [95]uint16{
		250, 389, 555, 500, 500, 833, 778, 278, 333, 333, 500, 570, 250, 333, 250, 278,
		500, 500, 500, 500, 500, 500, 500, 500, 500, 500, 333, 333, 570, 570, 570, 500,
		832, 667, 667, 667, 722, 667, 667, 722, 778, 389, 500, 667, 611, 889, 722, 722,
		611, 722, 667, 556, 611, 722, 667, 889, 667, 611, 611, 333, 278, 333, 570, 500,
		333, 500, 500, 444, 500, 444, 333, 500, 556, 278, 278, 500, 278, 778, 556, 500,
		500, 500, 389, 389, 278, 556, 444, 667, 500, 444, 389, 348, 220, 348, 570,
	}
	// Symbol y ZapfDingbats, por código de su codificación propia (anexo D.5 y
	// D.6) y de las mismas métricas AFM de Adobe. Cero es un código sin glifo.
	anchosSymbol = [256]uint16{
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		250, 333, 713, 500, 549, 833, 778, 439, 333, 333, 500, 549, 250, 549, 250, 278,
		500, 500, 500, 500, 500, 500, 500, 500, 500, 500, 278, 278, 549, 549, 549, 444,
		549, 722, 667, 722, 612, 611, 763, 603, 722, 333, 631, 722, 686, 889, 722, 722,
		768, 741, 556, 592, 611, 690, 439, 768, 645, 795, 611, 333, 863, 333, 658, 500,
		500, 631, 549, 549, 494, 439, 521, 411, 603, 329, 603, 549, 549, 576, 521, 549,
		549, 521, 549, 603, 439, 576, 713, 686, 493, 686, 494, 480, 200, 480, 549, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		750, 620, 247, 549, 167, 713, 500, 753, 753, 753, 753, 1042, 987, 603, 987, 603,
		400, 549, 411, 549, 549, 713, 494, 460, 549, 549, 549, 549, 1000, 603, 1000, 658,
		823, 686, 795, 987, 768, 768, 823, 768, 768, 713, 713, 713, 713, 713, 713, 713,
		768, 713, 790, 790, 890, 823, 549, 250, 713, 603, 603, 1042, 987, 603, 987, 603,
		494, 329, 790, 790, 786, 713, 384, 384, 384, 384, 384, 384, 494, 494, 494, 494,
		0, 329, 274, 686, 686, 686, 384, 384, 384, 384, 384, 384, 494, 494, 494, 0,
	}
	anchosDingbats = [256]uint16{
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		278, 974, 961, 974, 980, 719, 789, 790, 791, 690, 960, 939, 549, 855, 911, 933,
		911, 945, 974, 755, 846, 762, 761, 571, 677, 763, 760, 759, 754, 494, 552, 537,
		577, 692, 786, 788, 788, 790, 793, 794, 816, 823, 789, 841, 823, 833, 816, 831,
		923, 744, 723, 749, 790, 792, 695, 776, 768, 792, 759, 707, 708, 682, 701, 826,
		815, 789, 789, 707, 687, 696, 689, 786, 787, 713, 791, 785, 791, 873, 761, 762,
		762, 759, 759, 892, 892, 788, 784, 438, 138, 277, 415, 392, 392, 668, 668, 0,
		390, 390, 317, 317, 276, 276, 509, 509, 410, 410, 234, 234, 334, 334, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 732, 544, 544, 910, 667, 760, 760, 776, 595, 694, 626, 788, 788, 788, 788,
		788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788,
		788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788, 788,
		788, 788, 788, 788, 894, 838, 1016, 458, 748, 924, 748, 918, 927, 928, 928, 834,
		873, 828, 924, 924, 917, 930, 931, 463, 883, 836, 836, 867, 867, 696, 696, 874,
		0, 874, 760, 946, 771, 865, 771, 888, 967, 888, 831, 873, 927, 970, 918, 0,
	}
)
