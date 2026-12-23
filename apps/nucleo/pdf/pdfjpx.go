// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// JPEG 2000 (ISO/IEC 15444-1), el filtro /JPXDecode.
//
// En PDF aparece sobre todo en escaneos de archivo —expedientes, planos,
// digitalizaciones de patrimonio—, que es justo lo que alguien abre esperando
// VERLO. El decodificador aritmético MQ es el mismo de JBIG2 (`pdfjbig2.go`).
//
// El camino completo, de fuera adentro:
//
//  1. contenedor JP2 (cajas: color, paleta, canales) o codestream a pelo — aquí
//  2. marcadores de la cabecera principal y de cada tile-part — aquí
//  3. Tier-2: geometría, progresiones y cabeceras de paquete — `pdfjpxt2.go`
//  4. Tier-1: EBCOT sobre el MQ, con sus estilos de code-block — `pdfjpxt1.go`
//  5. wavelet inversa 5/3 y 9/7 — `pdfjpxidwt.go`
//  6. cuantificación, color, submuestreo y salida — `pdfjpxsalida.go`
//
// La primera versión leía solo el caso de un tile sin precintos, y ni siquiera
// ese coincidía con OpenJPEG: ningún JPEG 2000 del corpus salía bien. Esta se
// mide contra OpenJPEG imagen a imagen.
package pdf

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Marcadores de la norma (tabla A.2).
const (
	jpxSOC = 0xFF4F // arranque del codestream
	jpxSIZ = 0xFF51 // tamaño de imagen y de las componentes
	jpxCOD = 0xFF52 // estilo de codificación por defecto
	jpxCOC = 0xFF53 // estilo de codificación de UNA componente
	jpxQCD = 0xFF5C // cuantificación por defecto
	jpxQCC = 0xFF5D // cuantificación de UNA componente
	jpxRGN = 0xFF5E // región de interés
	jpxPOC = 0xFF5F // cambios de progresión
	jpxPPM = 0xFF60 // cabeceras de paquete en la cabecera principal
	jpxPPT = 0xFF61 // cabeceras de paquete en la del tile-part
	jpxSOT = 0xFF90 // arranque de tile-part
	jpxSOP = 0xFF91 // arranque de paquete
	jpxEPH = 0xFF92 // fin de cabecera de paquete
	jpxSOD = 0xFF93 // arranque de los datos del tile-part
	jpxEOC = 0xFFD9 // fin del codestream
)

// Topes. Un JPEG 2000 declara su tamaño en la cabecera y de ahí saldría una
// reserva de memoria enorme antes de leer un solo píxel.
const (
	// maxJPXLado es el lado máximo que se acepta en la rejilla de referencia.
	maxJPXLado = 1 << 20
	// maxJPXPixeles es lo que se DECODIFICA por componente. Una imagen mayor no
	// se rechaza: se decodifica a una resolución menor, que es lo que da la
	// wavelet gratis —cada nivel descartado divide el tamaño entre cuatro— y lo
	// que hace falta para pintarla en una página.
	maxJPXPixeles     = 1 << 24
	maxJPXComponentes = 64
	maxJPXNiveles     = 32
	maxJPXTiles       = 1 << 16
	// maxJPXPaquetes acota capas × precintos: una cabecera puede declarar 65.535
	// capas y precintos de un píxel, y recorrerlos sería trabajo sin datos.
	maxJPXPaquetes = 1 << 24
)

// componenteJPX describe una componente de la imagen.
type componenteJPX struct {
	bits   int  // profundidad en bits (aquí hasta 16)
	signo  bool // muestras con signo
	dx, dy int  // submuestreo horizontal y vertical
}

// estiloCodigo es lo que dice un SPcod o un SPcoc: cómo se descompone y se parte
// una componente.
type estiloCodigo struct {
	niveles    int
	xcb, ycb   int  // exponentes del tamaño de code-block
	estiloCB   byte // bypass, RESET, TERMALL, causal vertical, segmentación
	reversible bool // 5/3 (sin pérdida) o 9/7
	// precintos es PPx | PPy<<4 por resolución; nil son los 2^15 por defecto.
	precintos []byte
}

// precinto devuelve los exponentes del precinto de la resolución r.
func (e *estiloCodigo) precinto(r int) (int, int) {
	if r < len(e.precintos) {
		return int(e.precintos[r] & 0x0F), int(e.precintos[r] >> 4)
	}
	return 15, 15
}

// cuantificacionJPX es un QCD o un QCC.
type cuantificacionJPX struct {
	estilo byte // 0 sin cuantificar, 1 escalar derivado, 2 escalar expuesto
	guarda int
	pasos  []pasoCuantificacion
}

// pasoCuantificacion es el par exponente/mantisa de una subbanda.
type pasoCuantificacion struct {
	exp, mant int
}

// cambioProgresion es una entrada de POC: un trozo del recorrido de paquetes con
// sus límites (resolución, componente y capa) y su propio orden.
type cambioProgresion struct {
	rs, cs, lye, re, ce, orden int
}

// cabeceraJPX junta lo que dice una cabecera: la principal o la de un tile.
// Las dos tienen los mismos marcadores y las precedencias son de la norma
// (§A.6): COC del tile > COD del tile > COC principal > COD principal, y lo
// mismo con QCC y QCD.
type cabeceraJPX struct {
	hayCOD     bool
	progresion int
	capas      int
	mct        bool
	sop, eph   bool
	cod        estiloCodigo
	cocs       map[int]estiloCodigo
	hayQCD     bool
	qcd        cuantificacionJPX
	qccs       map[int]cuantificacionJPX
	rgn        map[int]int
	pocs       []cambioProgresion
}

func nuevaCabeceraJPX() cabeceraJPX {
	return cabeceraJPX{
		cocs: map[int]estiloCodigo{},
		qccs: map[int]cuantificacionJPX{},
		rgn:  map[int]int{},
	}
}

// tileJPX junta los tile-parts de un tile.
type tileJPX struct {
	cab   cabeceraJPX
	visto bool
	// datos son los cuerpos de todos sus tile-parts, concatenados en orden.
	datos []byte
	// cabPaq son las cabeceras de paquete si van aparte (PPM o PPT).
	cabPaq  []byte
	aparte  bool
	ppt     map[int][]byte
	partes  int
	maxZppt int
}

// cajasJP2 es lo que interesa del contenedor JP2.
type cajasJP2 struct {
	espacio int // EnumCS de la caja colr (16 sRGB, 17 gris, 12 CMYK, 18 sYCC…)
	icc     []byte
	// paleta (pclr): entradas × columnas, con la profundidad de cada columna.
	paleta     [][]int32
	bitsPaleta []int
	// mapa (cmap): cada canal sale de una componente, directa o por paleta.
	mapa []mapeoCanal
	// definicion (cdef): qué es cada canal —color o alfa— y a qué color va.
	definicion []defCanal
}

type mapeoCanal struct {
	comp    int
	paleta  bool
	columna int
}

type defCanal struct {
	canal, tipo, asoc int
}

// imagenJPX es lo que sale de leer las cabeceras: el mapa del terreno.
type imagenJPX struct {
	xsiz, ysiz     int // esquina inferior derecha en la rejilla de referencia
	x0, y0         int // origen de la imagen dentro de la rejilla
	ancho, alto    int
	tileAncho      int
	tileAlto       int
	tileX0, tileY0 int
	tilesX, tilesY int
	comps          []componenteJPX
	principal      cabeceraJPX
	tiles          []*tileJPX
	// ppm son las cabeceras de paquete de la cabecera principal, ya troceadas
	// por tile-part en el orden en que aparecen.
	ppm      [][]byte
	hayPPM   bool
	tilePart int // cuántos tile-parts se han visto, para repartir el PPM
	jp2      *cajasJP2
}

// LeerCabecerasJPX interpreta el codestream hasta saber qué hay dentro.
//
// Se separa de la decodificación a propósito: con esto ya se puede DECIR qué
// trae un fichero que no se sepa pintar, en vez de dejar el hueco mudo.
func LeerCabecerasJPX(datos []byte) (*imagenJPX, error) {
	cs, cajas, err := codestreamDeJP2(datos)
	if err != nil {
		return nil, err
	}
	if len(cs) < 4 || binary.BigEndian.Uint16(cs) != jpxSOC {
		return nil, fmt.Errorf("jpx: no empieza por SOC")
	}
	img := &imagenJPX{principal: nuevaCabeceraJPX(), jp2: cajas}
	i := 2
	vistoSIZ := false
	for i+4 <= len(cs) {
		marca := binary.BigEndian.Uint16(cs[i:])
		if marca == jpxSOT || marca == jpxEOC {
			break
		}
		if marca>>8 != 0xFF {
			return nil, fmt.Errorf("jpx: se esperaba un marcador en el byte %d", i)
		}
		largo := int(binary.BigEndian.Uint16(cs[i+2:]))
		if largo < 2 || i+2+largo > len(cs) {
			return nil, fmt.Errorf("jpx: marcador %04X con longitud imposible", marca)
		}
		cuerpo := cs[i+4 : i+2+largo]
		if marca == jpxSIZ {
			if err := img.leerSIZ(cuerpo); err != nil {
				return nil, err
			}
			vistoSIZ = true
		} else if vistoSIZ {
			if err := img.aplicarMarcador(&img.principal, marca, cuerpo, true); err != nil {
				return nil, err
			}
		}
		i += 2 + largo
	}
	if !vistoSIZ {
		return nil, fmt.Errorf("jpx: no trae SIZ, así que no dice ni cuánto mide")
	}
	if !img.principal.hayCOD || !img.principal.hayQCD {
		return nil, fmt.Errorf("jpx: a la cabecera principal le falta COD o QCD")
	}
	if img.hayPPM {
		img.ppm = trocearPPM(img.ppm)
	}
	if err := img.leerTileParts(cs, i); err != nil {
		return nil, err
	}
	return img, nil
}

// leerTileParts recorre los tile-parts desde `i` hasta el EOC.
//
// Es tolerante con lo truncado a propósito: un escaneo cortado a medias se pinta
// con lo que llegó —la progresión deja lo importante delante—, que es lo que
// hacen los visores de referencia.
func (img *imagenJPX) leerTileParts(cs []byte, i int) error {
	hay := false
	for i+12 <= len(cs) {
		if binary.BigEndian.Uint16(cs[i:]) != jpxSOT {
			break
		}
		siguiente, err := img.leerTilePart(cs, i)
		if err != nil {
			return err
		}
		hay = true
		if siguiente <= i {
			break
		}
		i = siguiente
	}
	if !hay {
		return fmt.Errorf("jpx: no trae datos de imagen")
	}
	return nil
}

// leerTilePart guarda un tile-part y devuelve dónde sigue el codestream.
func (img *imagenJPX) leerTilePart(cs []byte, pos int) (int, error) {
	lsot := int(binary.BigEndian.Uint16(cs[pos+2:]))
	if lsot != 10 {
		return 0, fmt.Errorf("jpx: SOT de longitud %d", lsot)
	}
	idx := int(binary.BigEndian.Uint16(cs[pos+4:]))
	psot := int(binary.BigEndian.Uint32(cs[pos+6:]))
	if idx >= len(img.tiles) {
		return 0, fmt.Errorf("jpx: tile %d, y la imagen tiene %d", idx, len(img.tiles))
	}
	// Psot = 0 es «hasta el final»; uno que se pasa es un fichero truncado.
	fin := len(cs)
	if psot >= 14 && pos+psot < fin {
		fin = pos + psot
	}
	t := img.tiles[idx]
	primera := !t.visto
	t.visto = true
	if primera {
		t.cab = nuevaCabeceraJPX()
	}
	k, err := img.cabeceraTilePart(cs[:fin], pos+12, t, primera)
	if err != nil {
		return 0, fmt.Errorf("jpx: tile %d: %w", idx, err)
	}
	cuerpo := cs[k:fin]
	// Un EOC al final del último tile-part no es dato.
	if fin == len(cs) && len(cuerpo) >= 2 && binary.BigEndian.Uint16(cuerpo[len(cuerpo)-2:]) == jpxEOC {
		cuerpo = cuerpo[:len(cuerpo)-2]
	}
	t.datos = append(t.datos, cuerpo...)
	if img.hayPPM {
		t.aparte = true
		if img.tilePart < len(img.ppm) {
			t.cabPaq = append(t.cabPaq, img.ppm[img.tilePart]...)
		}
	}
	img.tilePart++
	t.partes++
	return fin, nil
}

// cabeceraTilePart aplica los marcadores de un tile-part hasta SOD y devuelve
// dónde empiezan sus datos.
func (img *imagenJPX) cabeceraTilePart(cs []byte, k int, t *tileJPX, primera bool) (int, error) {
	for k+2 <= len(cs) {
		m := binary.BigEndian.Uint16(cs[k:])
		if m == jpxSOD { // detrás puede ir un solo byte, el de un paquete vacío
			return k + 2, nil
		}
		if k+4 > len(cs) {
			break
		}
		largo := int(binary.BigEndian.Uint16(cs[k+2:]))
		if m>>8 != 0xFF || largo < 2 || k+2+largo > len(cs) {
			return 0, fmt.Errorf("basura en la cabecera")
		}
		// COD, COC, QCD, QCC y RGN solo valen en el primer tile-part; POC y PPT
		// pueden venir en cualquiera.
		if primera || m == jpxPOC || m == jpxPPT {
			if err := img.aplicarMarcador(&t.cab, m, cs[k+4:k+2+largo], false); err != nil {
				return 0, err
			}
			if m == jpxPPT {
				t.aparte = true
				if err := t.guardarPPT(cs[k+4 : k+2+largo]); err != nil {
					return 0, err
				}
			}
		}
		k += 2 + largo
	}
	return min(k, len(cs)), nil
}

// guardarPPT apunta un trozo de cabeceras de paquete del tile. Se ordenan por su
// índice Zppt, no por cómo aparezcan.
func (t *tileJPX) guardarPPT(b []byte) error {
	if len(b) < 1 {
		return fmt.Errorf("jpx: PPT vacío")
	}
	if t.ppt == nil {
		t.ppt = map[int][]byte{}
	}
	z := int(b[0])
	t.ppt[z] = append(t.ppt[z], b[1:]...)
	t.maxZppt = max(t.maxZppt, z)
	return nil
}

// cabecerasDePaquete devuelve las cabeceras de paquete del tile si van aparte.
func (t *tileJPX) cabecerasDePaquete() []byte {
	if t.ppt == nil {
		return t.cabPaq
	}
	var out []byte
	for z := 0; z <= t.maxZppt; z++ {
		out = append(out, t.ppt[z]...)
	}
	return out
}

// aplicarMarcador interpreta UN marcador de cabecera sobre `cab`.
func (img *imagenJPX) aplicarMarcador(cab *cabeceraJPX, marca uint16, b []byte, principal bool) error {
	n := len(img.comps)
	switch marca {
	case jpxCOD:
		return leerCOD(b, cab)
	case jpxCOC:
		c, off, err := indiceDeComponente(b, n)
		if err != nil || len(b) < off+1 {
			return fmt.Errorf("jpx: COC imposible")
		}
		e, err := leerSPcod(b[off+1:], b[off]&1 != 0)
		if err != nil {
			return err
		}
		cab.cocs[c] = e
	case jpxQCD:
		q, err := leerQCD(b)
		if err != nil {
			return err
		}
		cab.hayQCD, cab.qcd = true, q
	case jpxQCC:
		c, off, err := indiceDeComponente(b, n)
		if err != nil {
			return fmt.Errorf("jpx: QCC imposible")
		}
		q, err := leerQCD(b[off:])
		if err != nil {
			return err
		}
		cab.qccs[c] = q
	case jpxRGN:
		c, off, err := indiceDeComponente(b, n)
		if err != nil || len(b) < off+2 {
			return fmt.Errorf("jpx: RGN imposible")
		}
		cab.rgn[c] = int(b[off+1])
	case jpxPOC:
		return leerPOC(b, n, cab)
	case jpxPPM:
		if principal && len(b) >= 1 {
			img.hayPPM = true
			// Se guardan por Zppm; el troceado por tile-part va después, porque
			// un par Nppm/Ippm puede cruzar de un marcador al siguiente.
			z := int(b[0])
			for len(img.ppm) <= z {
				img.ppm = append(img.ppm, nil)
			}
			img.ppm[z] = append(img.ppm[z], b[1:]...)
		}
	}
	return nil
}

// trocearPPM concatena los PPM en orden y los parte en un trozo por tile-part.
func trocearPPM(partes [][]byte) [][]byte {
	var todo []byte
	for _, p := range partes {
		todo = append(todo, p...)
	}
	var out [][]byte
	for i := 0; i+4 <= len(todo); {
		n := int(binary.BigEndian.Uint32(todo[i:]))
		i += 4
		fin := min(len(todo), i+n)
		if n < 0 || fin < i {
			break
		}
		out = append(out, todo[i:fin])
		i = fin
	}
	return out
}

// indiceDeComponente lee Ccoc/Cqcc/Crgn, que ocupa uno o dos bytes según cuántas
// componentes haya.
func indiceDeComponente(b []byte, ncomp int) (int, int, error) {
	ancho := 1
	if ncomp >= 257 {
		ancho = 2
	}
	if len(b) < ancho {
		return 0, 0, fmt.Errorf("corto")
	}
	c := int(b[0])
	if ancho == 2 {
		c = int(binary.BigEndian.Uint16(b))
	}
	if c >= ncomp {
		return 0, 0, fmt.Errorf("componente %d", c)
	}
	return c, ancho, nil
}

// leerSIZ saca el tamaño de la imagen, de los tiles y de cada componente.
func (img *imagenJPX) leerSIZ(b []byte) error {
	if len(b) < 36 {
		return fmt.Errorf("jpx: SIZ demasiado corto")
	}
	rsiz := binary.BigEndian.Uint16(b)
	if rsiz&0x4000 != 0 {
		return fmt.Errorf("jpx: HTJ2K (parte 15), que este decodificador no lee")
	}
	u32 := func(o int) int { return int(binary.BigEndian.Uint32(b[o:])) }
	img.xsiz, img.ysiz = u32(2), u32(6)
	img.x0, img.y0 = u32(10), u32(14)
	img.tileAncho, img.tileAlto = u32(18), u32(22)
	img.tileX0, img.tileY0 = u32(26), u32(30)
	n := int(binary.BigEndian.Uint16(b[34:]))

	img.ancho, img.alto = img.xsiz-img.x0, img.ysiz-img.y0
	if img.ancho <= 0 || img.alto <= 0 || img.ancho > maxJPXLado || img.alto > maxJPXLado {
		return fmt.Errorf("jpx: tamaño imposible (%d×%d)", img.ancho, img.alto)
	}
	if img.tileAncho <= 0 || img.tileAlto <= 0 || img.tileX0 > img.x0 || img.tileY0 > img.y0 ||
		img.tileX0+img.tileAncho <= img.x0 || img.tileY0+img.tileAlto <= img.y0 {
		return fmt.Errorf("jpx: rejilla de tiles imposible")
	}
	img.tilesX = ceilDiv(img.xsiz-img.tileX0, img.tileAncho)
	img.tilesY = ceilDiv(img.ysiz-img.tileY0, img.tileAlto)
	if img.tilesX*img.tilesY > maxJPXTiles {
		return fmt.Errorf("jpx: %d×%d tiles", img.tilesX, img.tilesY)
	}
	img.tiles = make([]*tileJPX, img.tilesX*img.tilesY)
	for k := range img.tiles {
		img.tiles[k] = &tileJPX{}
	}
	return img.leerComponentesSIZ(b, n)
}

// leerComponentesSIZ lee la profundidad y el submuestreo de cada componente.
func (img *imagenJPX) leerComponentesSIZ(b []byte, n int) error {
	if n <= 0 || n > maxJPXComponentes {
		return fmt.Errorf("jpx: %d componentes (se admiten hasta %d)", n, maxJPXComponentes)
	}
	if len(b) < 36+3*n {
		return fmt.Errorf("jpx: SIZ dice %d componentes y no caben", n)
	}
	img.comps = make([]componenteJPX, n)
	for k := range n {
		s := b[36+3*k]
		img.comps[k] = componenteJPX{
			bits:  int(s&0x7F) + 1,
			signo: s&0x80 != 0,
			dx:    int(b[37+3*k]),
			dy:    int(b[38+3*k]),
		}
		if img.comps[k].dx <= 0 || img.comps[k].dy <= 0 {
			return fmt.Errorf("jpx: componente %d con submuestreo cero", k)
		}
		if img.comps[k].bits > 16 {
			return fmt.Errorf("jpx: componente %d de %d bits (se admiten hasta 16)",
				k, img.comps[k].bits)
		}
	}
	return nil
}

// leerCOD interpreta el estilo de codificación.
func leerCOD(b []byte, cab *cabeceraJPX) error {
	if len(b) < 10 {
		return fmt.Errorf("jpx: COD demasiado corto")
	}
	scod := b[0]
	prog := int(b[1])
	capas := int(binary.BigEndian.Uint16(b[2:]))
	if prog > 4 {
		return fmt.Errorf("jpx: progresión %d desconocida", prog)
	}
	if capas == 0 {
		return fmt.Errorf("jpx: COD sin capas")
	}
	e, err := leerSPcod(b[5:], scod&1 != 0)
	if err != nil {
		return err
	}
	cab.hayCOD = true
	cab.progresion, cab.capas = prog, capas
	cab.mct = b[4] != 0
	cab.sop, cab.eph = scod&2 != 0, scod&4 != 0
	cab.cod = e
	return nil
}

// leerSPcod lee la parte común de COD y COC: niveles, code-block, transformada
// y, si se declaran, los precintos.
func leerSPcod(b []byte, conPrecintos bool) (estiloCodigo, error) {
	if len(b) < 5 {
		return estiloCodigo{}, fmt.Errorf("jpx: SPcod demasiado corto")
	}
	var e estiloCodigo
	e.niveles = int(b[0])
	if e.niveles > maxJPXNiveles {
		return e, fmt.Errorf("jpx: %d niveles de descomposición", e.niveles)
	}
	// El tamaño va como exponente menos 2: un 4 significa 2^6 = 64.
	e.xcb, e.ycb = int(b[1]&0x0F)+2, int(b[2]&0x0F)+2
	if e.xcb > 10 || e.ycb > 10 || e.xcb+e.ycb > 12 {
		return e, fmt.Errorf("jpx: code-block de 2^%d×2^%d, fuera de la norma", e.xcb, e.ycb)
	}
	e.estiloCB = b[3]
	if e.estiloCB&0xC0 != 0 {
		return e, fmt.Errorf("jpx: code-blocks HT (parte 15), que este decodificador no lee")
	}
	switch b[4] {
	case 0:
	case 1:
		e.reversible = true
	default:
		return e, fmt.Errorf("jpx: transformada %d (parte 2)", b[4])
	}
	if conPrecintos {
		if len(b) < 5+e.niveles+1 {
			return e, fmt.Errorf("jpx: faltan los tamaños de precinto")
		}
		e.precintos = append([]byte(nil), b[5:5+e.niveles+1]...)
	}
	return e, nil
}

// leerQCD interpreta una cuantificación (QCD, o QCC sin su índice).
func leerQCD(b []byte) (cuantificacionJPX, error) {
	if len(b) < 1 {
		return cuantificacionJPX{}, fmt.Errorf("jpx: QCD vacío")
	}
	q := cuantificacionJPX{estilo: b[0] & 0x1F, guarda: int(b[0] >> 5)}
	cuerpo := b[1:]
	switch q.estilo {
	case 0: // sin cuantificar: un exponente por subbanda, en 5 bits
		for _, v := range cuerpo {
			q.pasos = append(q.pasos, pasoCuantificacion{exp: int(v >> 3)})
		}
	case 1, 2: // escalar derivado (1) o expuesto (2): 16 bits por subbanda
		for k := 0; k+1 < len(cuerpo); k += 2 {
			v := binary.BigEndian.Uint16(cuerpo[k:])
			q.pasos = append(q.pasos, pasoCuantificacion{exp: int(v >> 11), mant: int(v & 0x7FF)})
		}
	default:
		return q, fmt.Errorf("jpx: estilo de cuantificación %d desconocido", q.estilo)
	}
	if len(q.pasos) == 0 {
		return q, fmt.Errorf("jpx: QCD sin ningún paso")
	}
	return q, nil
}

// leerPOC añade los cambios de progresión de un marcador POC.
func leerPOC(b []byte, ncomp int, cab *cabeceraJPX) error {
	tam := 7
	if ncomp >= 257 {
		tam = 9
	}
	if len(b) < tam {
		return fmt.Errorf("jpx: POC demasiado corto")
	}
	for k := 0; k+tam <= len(b); k += tam {
		e := b[k : k+tam]
		var p cambioProgresion
		if tam == 7 {
			p = cambioProgresion{
				rs: int(e[0]), cs: int(e[1]), lye: int(binary.BigEndian.Uint16(e[2:])),
				re: int(e[4]), ce: int(e[5]), orden: int(e[6]),
			}
			if p.ce == 0 {
				p.ce = 256
			}
		} else {
			p = cambioProgresion{
				rs: int(e[0]), cs: int(binary.BigEndian.Uint16(e[1:])),
				lye: int(binary.BigEndian.Uint16(e[3:])), re: int(e[5]),
				ce: int(binary.BigEndian.Uint16(e[6:])), orden: int(e[8]),
			}
			if p.ce == 0 {
				p.ce = 16384
			}
		}
		if p.orden > 4 {
			return fmt.Errorf("jpx: POC con progresión %d", p.orden)
		}
		cab.pocs = append(cab.pocs, p)
	}
	return nil
}

// codestreamDeJP2 saca el codestream de un contenedor JP2, con las cajas de
// color que interesan, o lo devuelve tal cual si ya venía a pelo.
//
// Un PDF puede traer las dos cosas: el contenedor con sus cajas (cuando la
// imagen viene de un fichero .jp2) o el codestream desnudo. Distinguirlos por la
// firma es más fiable que por lo que declare el diccionario.
func codestreamDeJP2(datos []byte) ([]byte, *cajasJP2, error) {
	if len(datos) < 4 {
		return nil, nil, fmt.Errorf("jpx: fichero vacío")
	}
	if binary.BigEndian.Uint16(datos) == jpxSOC {
		return datos, nil, nil
	}
	cajas := &cajasJP2{}
	var cs []byte
	err := recorrerCajas(datos, func(tipo string, cuerpo []byte) error {
		switch tipo {
		case "jp2c":
			if cs == nil {
				cs = cuerpo
			}
		case "jp2h":
			return recorrerCajas(cuerpo, cajas.leer)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if cs == nil {
		return nil, nil, fmt.Errorf("jpx: el contenedor no trae ninguna caja de imagen")
	}
	return cs, cajas, nil
}

// recorrerCajas llama a f con cada caja de primer nivel de `datos`.
func recorrerCajas(datos []byte, f func(tipo string, cuerpo []byte) error) error {
	for i := 0; i+8 <= len(datos); {
		largo := int(binary.BigEndian.Uint32(datos[i:]))
		tipo := string(datos[i+4 : i+8])
		cabecera := 8
		switch {
		case largo == 1:
			// Longitud extendida de 64 bits.
			if i+16 > len(datos) {
				return fmt.Errorf("jpx: caja con longitud extendida truncada")
			}
			l64 := binary.BigEndian.Uint64(datos[i+8:])
			// El tope se compara contra `math.MaxInt` ADEMÁS de contra lo que queda:
			// en 32 bits un valor de 5 GB cabría en la segunda comprobación y no en
			// un `int`, y la conversión daría un largo negativo con el que el
			// recorte de abajo lee fuera del slice. Es lo que avisa gosec G115, y
			// aquí el dato lo escribe un fichero de terceros.
			if l64 < 16 || l64 > uint64(len(datos)-i) || l64 > math.MaxInt {
				return fmt.Errorf("jpx: caja %q más larga que el fichero", tipo)
			}
			largo, cabecera = int(l64), 16
		case largo == 0:
			// Hasta el final del fichero.
			largo = len(datos) - i
		case largo < 8:
			return fmt.Errorf("jpx: caja %q con longitud imposible", tipo)
		case i+largo > len(datos):
			// Un fichero truncado: lo que queda es de esta caja.
			largo = len(datos) - i
		}
		if err := f(tipo, datos[i+cabecera:i+largo]); err != nil {
			return err
		}
		i += largo
	}
	return nil
}

// leer interpreta una caja de dentro de jp2h.
func (c *cajasJP2) leer(tipo string, b []byte) error {
	switch tipo {
	case "colr":
		// Vale la primera; las siguientes son alternativas.
		if c.espacio != 0 || c.icc != nil || len(b) < 3 {
			return nil
		}
		switch b[0] {
		case 1:
			if len(b) >= 7 {
				c.espacio = int(binary.BigEndian.Uint32(b[3:]))
			}
		case 2, 3:
			c.icc = b[3:]
		}
	case "pclr":
		return c.leerPaleta(b)
	case "cmap":
		for k := 0; k+4 <= len(b); k += 4 {
			c.mapa = append(c.mapa, mapeoCanal{
				comp:    int(binary.BigEndian.Uint16(b[k:])),
				paleta:  b[k+2] == 1,
				columna: int(b[k+3]),
			})
		}
	case "cdef":
		if len(b) < 2 {
			return nil
		}
		n := int(binary.BigEndian.Uint16(b))
		for k := 0; k < n && 2+6*k+6 <= len(b); k++ {
			e := b[2+6*k:]
			c.definicion = append(c.definicion, defCanal{
				canal: int(binary.BigEndian.Uint16(e)),
				tipo:  int(binary.BigEndian.Uint16(e[2:])),
				asoc:  int(binary.BigEndian.Uint16(e[4:])),
			})
		}
	}
	return nil
}

// leerPaleta interpreta la caja pclr: NE entradas de NPC columnas.
func (c *cajasJP2) leerPaleta(b []byte) error {
	if len(b) < 3 {
		return fmt.Errorf("jpx: pclr demasiado corta")
	}
	ne, npc := int(binary.BigEndian.Uint16(b)), int(b[2])
	if ne == 0 || ne > 1024 || npc == 0 || len(b) < 3+npc {
		return fmt.Errorf("jpx: paleta de %d×%d", ne, npc)
	}
	c.bitsPaleta = make([]int, npc)
	ancho := 0
	for k := 0; k < npc; k++ {
		c.bitsPaleta[k] = int(b[3+k]&0x7F) + 1
		if c.bitsPaleta[k] > 16 {
			return fmt.Errorf("jpx: paleta de %d bits", c.bitsPaleta[k])
		}
		ancho += (c.bitsPaleta[k] + 7) / 8
	}
	p := 3 + npc
	if len(b) < p+ne*ancho {
		return fmt.Errorf("jpx: paleta truncada")
	}
	c.paleta = make([][]int32, ne)
	for e := 0; e < ne; e++ {
		fila := make([]int32, npc)
		for k := 0; k < npc; k++ {
			if c.bitsPaleta[k] > 8 {
				fila[k] = int32(binary.BigEndian.Uint16(b[p:]))
				p += 2
			} else {
				fila[k] = int32(b[p])
				p++
			}
		}
		c.paleta[e] = fila
	}
	// Hay paletas que declaran menos bits de los que traen sus valores (4 bits
	// con colores de 0 a 255): manda el valor, que es lo que el autor quiso
	// pintar, con la profundidad de lo que ocupa cada entrada (8 o 16 bits).
	// Escalar desde 4 bits desbordaba cada color.
	for k := range c.bitsPaleta {
		for _, fila := range c.paleta {
			if fila[k] >= int32(1)<<uint(c.bitsPaleta[k]) {
				c.bitsPaleta[k] = 8 * ((c.bitsPaleta[k] + 7) / 8)
				break
			}
		}
	}
	return nil
}

func ceilDiv(a, b int) int {
	if b == 0 {
		return a
	}
	if a <= 0 {
		return -((-a) / b)
	}
	return (a + b - 1) / b
}

func floorDiv(a, b int) int {
	if a >= 0 {
		return a / b
	}
	return -((-a + b - 1) / b)
}

func ceilDivPot(a, p int) int { return ceilDiv(a, 1<<uint(p)) }
