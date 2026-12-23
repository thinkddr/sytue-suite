// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/flate"
	_ "embed" // datos/cmaps-adobe.bin
	"encoding/binary"
	"errors"
	"io"
	"sort"
	"strings"
	"sync"
	"unicode/utf16"
)

// CMaps predefinidas de Adobe (tabla 118 de ISO 32000-1) y el texto de los
// CIDs de sus cuatro colecciones (§9.10.2).
//
// Un PDF japonés, chino o coreano que no incrusta la fuente nombra la CMap por
// su nombre —90ms-RKSJ-H, GBK-EUC-H, ETen-B5-H, KSCms-UHC-H— y no trae
// /ToUnicode: confía en que el lector tenga las tablas de Adobe. Sin ellas los
// códigos se leían de dos en dos como si fueran CIDs, los de un byte se
// juntaban con el siguiente y no salía ni el texto ni la anchura de las
// letras (issue13343.pdf: seis U+200B por «(57)【要約】»). Las Uni* sí daban el
// texto, porque el código ya es el carácter, pero el CID con el que se busca
// la anchura en /W y el glifo en una fuente incrustada era el propio código.
//
// Las tablas salen de los ficheros de Adobe (BSD-3-Clause, el aviso en
// datos/LICENCIA-cmaps-adobe.txt) y las genera TestGenerarCMapsAdobe. Ocupan
// unos 300 KB comprimidas y se leen la primera vez que un PDF las pide.

//go:embed datos/cmaps-adobe.bin
var cmapsAdobeComprimidas []byte

const magiaCMapsAdobe = "SYTUECMAPS1"

// coleccionesAdobe son las colecciones de CIDs que traen tabla, en el orden
// en que las numera el fichero.
var coleccionesAdobe = [...]string{"Adobe-Japan1", "Adobe-GB1", "Adobe-CNS1", "Adobe-Korea1"}

// nombresCMapsAdobe son las CMaps que se generan: las de la tabla 118 y las
// UniJIS2004 que añadió Acrobat 9. Cada una va después de las que pueden
// servirle de base (las -H antes que sus -V, las UTF16 antes que las UCS2),
// porque se guarda como la diferencia con una ya escrita.
var nombresCMapsAdobe = []string{
	"H", "V", "EUC-H", "EUC-V",
	"90ms-RKSJ-H", "90ms-RKSJ-V", "90msp-RKSJ-H", "90msp-RKSJ-V", "83pv-RKSJ-H", "90pv-RKSJ-H",
	"Add-RKSJ-H", "Add-RKSJ-V", "Ext-RKSJ-H", "Ext-RKSJ-V",
	"UniJIS-UTF16-H", "UniJIS-UTF16-V", "UniJIS-UCS2-H", "UniJIS-UCS2-V",
	"UniJIS-UCS2-HW-H", "UniJIS-UCS2-HW-V", "UniJIS2004-UTF16-H", "UniJIS2004-UTF16-V",

	"GB-EUC-H", "GB-EUC-V", "GBpc-EUC-H", "GBpc-EUC-V", "GBK-EUC-H", "GBK-EUC-V",
	"GBKp-EUC-H", "GBKp-EUC-V", "GBK2K-H", "GBK2K-V",
	"UniGB-UTF16-H", "UniGB-UTF16-V", "UniGB-UCS2-H", "UniGB-UCS2-V",

	"B5pc-H", "B5pc-V", "ETen-B5-H", "ETen-B5-V", "ETenms-B5-H", "ETenms-B5-V",
	"HKscs-B5-H", "HKscs-B5-V", "CNS-EUC-H", "CNS-EUC-V",
	"UniCNS-UTF16-H", "UniCNS-UTF16-V", "UniCNS-UCS2-H", "UniCNS-UCS2-V",

	"KSC-EUC-H", "KSC-EUC-V", "KSCpc-EUC-H", "KSCms-UHC-H", "KSCms-UHC-V",
	"KSCms-UHC-HW-H", "KSCms-UHC-HW-V",
	"UniKS-UTF16-H", "UniKS-UTF16-V", "UniKS-UCS2-H", "UniKS-UCS2-V",
}

// tablaCMapAdobe es código → CID de una CMap predefinida. Lo que no está en
// sus rangos se busca en el padre; un rango con CID 0 tapa lo del padre.
type tablaCMapAdobe struct {
	coleccion string
	padre     *tablaCMapAdobe
	espacios  []espacioCodigos
	rangos    []rangoCID // por largo y, dentro, por código; sin solaparse
}

func (t *tablaCMapAdobe) buscar(codigo uint32, n int) (uint32, bool) {
	for ; t != nil; t = t.padre {
		rs := t.rangos
		i := sort.Search(len(rs), func(i int) bool {
			return rs[i].n > n || rs[i].n == n && rs[i].hasta >= codigo
		})
		if i < len(rs) && rs[i].n == n && rs[i].desde <= codigo {
			return rs[i].base + codigo - rs[i].desde, true
		}
	}
	return 0, false
}

// textoCIDsAdobe es CID → texto de una colección.
type textoCIDsAdobe struct {
	runas    []rune            // 0: sin carácter
	multiple map[uint32]string // los CIDs que son más de un carácter
}

var cmapsAdobe struct {
	sync.Once
	tablas map[string]*tablaCMapAdobe
	textos map[string]*textoCIDsAdobe
}

func cargarCMapsAdobe() {
	cmapsAdobe.Do(func() {
		tablas, textos, err := leerCMapsAdobe(cmapsAdobeComprimidas)
		if err != nil {
			// El fichero va dentro del binario y un test lo lee entero: si no
			// se entiende, el PDF se lee como antes de tenerlo.
			return
		}
		cmapsAdobe.tablas, cmapsAdobe.textos = tablas, textos
	})
}

// tablaAdobe es la CMap predefinida de ese nombre, o nil.
func tablaAdobe(nombre string) *tablaCMapAdobe {
	cargarCMapsAdobe()
	return cmapsAdobe.tablas[nombre]
}

// espaciosDeMedioAncho son los CIDs del espacio de medio ancho, el que dan
// GBK-EUC-H y las demás CMaps de byte suelto al 0x20. La tabla de Adobe los
// lleva a U+2002 (espacio de media raya) y PDFium a un espacio normal, que es
// lo que se busca y se copia: con U+2002, «目 录» no casaba con «目 录».
var espaciosDeMedioAncho = map[string]uint32{"Adobe-Japan1": 231, "Adobe-GB1": 7716, "Adobe-CNS1": 13648}

// textoDeCIDAdobe es el texto de un CID de una de las cuatro colecciones de
// Adobe, o "" si no tiene.
func textoDeCIDAdobe(coleccion string, cid uint32) string {
	cargarCMapsAdobe()
	t := cmapsAdobe.textos[coleccion]
	if t == nil || cid == 0 {
		return ""
	}
	if espaciosDeMedioAncho[coleccion] == cid {
		return " "
	}
	if s, ok := t.multiple[cid]; ok {
		return s
	}
	if int64(cid) < int64(len(t.runas)) && t.runas[cid] != 0 {
		return string(t.runas[cid])
	}
	return ""
}

var errCMapsAdobe = errors.New("pdf: datos/cmaps-adobe.bin no se entiende")

// lectorCMaps lee los enteros del fichero y recuerda el primer fallo.
type lectorCMaps struct {
	b   *bytes.Reader
	err error
}

func (l *lectorCMaps) uvarint() uint64 {
	v, err := binary.ReadUvarint(l.b)
	if err != nil && l.err == nil {
		l.err = err
	}
	return v
}

func (l *lectorCMaps) varint() int64 {
	v, err := binary.ReadVarint(l.b)
	if err != nil && l.err == nil {
		l.err = err
	}
	return v
}

func (l *lectorCMaps) byte() byte {
	c, err := l.b.ReadByte()
	if err != nil && l.err == nil {
		l.err = err
	}
	return c
}

func (l *lectorCMaps) cadena() string {
	n := l.uvarint()
	if n > 64 {
		l.err = errCMapsAdobe
		return ""
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(l.b, b); err != nil && l.err == nil {
		l.err = err
	}
	return string(b)
}

// cuenta lee un número de elementos y lo acota a lo que cabe en lo que queda
// del fichero, que trae al menos un byte por elemento.
func (l *lectorCMaps) cuenta() int {
	n := l.uvarint()
	if n > uint64(l.b.Len()) { //nolint:gosec // Len() no es negativo
		l.err = errCMapsAdobe
		return 0
	}
	return int(n) //nolint:gosec // acotado por Len()
}

func leerCMapsAdobe(comprimido []byte) (map[string]*tablaCMapAdobe, map[string]*textoCIDsAdobe, error) {
	crudo, err := io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(comprimido)), 16<<20))
	if err != nil {
		return nil, nil, err
	}
	if !bytes.HasPrefix(crudo, []byte(magiaCMapsAdobe)) {
		return nil, nil, errCMapsAdobe
	}
	l := &lectorCMaps{b: bytes.NewReader(crudo[len(magiaCMapsAdobe):])}
	tablas := map[string]*tablaCMapAdobe{}
	orden := make([]*tablaCMapAdobe, 0, len(nombresCMapsAdobe))
	for range l.cuenta() {
		nombre, t, err := leerTablaCMap(l, orden)
		if err != nil {
			return nil, nil, err
		}
		tablas[nombre] = t
		orden = append(orden, t)
	}
	textos := map[string]*textoCIDsAdobe{}
	for _, col := range coleccionesAdobe {
		t, err := leerTextoCIDs(l)
		if err != nil {
			return nil, nil, err
		}
		textos[col] = t
	}
	return tablas, textos, nil
}

// leerTablaCMap lee una CMap: su nombre, su padre entre las ya leídas, su
// colección, sus espacios de códigos y sus rangos.
func leerTablaCMap(l *lectorCMaps, orden []*tablaCMapAdobe) (string, *tablaCMapAdobe, error) {
	nombre := l.cadena()
	padre := l.uvarint()
	col := l.byte()
	if l.err != nil || padre > uint64(len(orden)) || int(col) >= len(coleccionesAdobe) {
		return "", nil, errCMapsAdobe
	}
	t := &tablaCMapAdobe{coleccion: coleccionesAdobe[col]}
	if padre > 0 {
		t.padre = orden[padre-1]
	}
	for range l.cuenta() {
		e := espacioCodigos{n: int(l.byte())}
		if e.n < 1 || e.n > 4 {
			return "", nil, errCMapsAdobe
		}
		for i := range e.n {
			e.lo[i] = l.byte()
		}
		for i := range e.n {
			e.hi[i] = l.byte()
		}
		t.espacios = append(t.espacios, e)
	}
	t.rangos = make([]rangoCID, 0, l.cuenta())
	var finCodigo, finCID int64
	n := 0
	for range cap(t.rangos) {
		r := rangoCID{n: int(l.byte())}
		if r.n != n {
			n, finCodigo = r.n, 0
		}
		desde := finCodigo + l.varint()
		largo := int64(l.uvarint()) //nolint:gosec // acotado abajo
		base := finCID + l.varint()
		if desde < 0 || largo < 0 || desde+largo > 0xFFFFFFFF || base < 0 || base+largo > maxCID {
			return "", nil, errCMapsAdobe
		}
		r.desde, r.hasta, r.base = uint32(desde), uint32(desde+largo), uint32(base) //nolint:gosec // acotados arriba
		t.rangos = append(t.rangos, r)
		finCodigo, finCID = desde+largo, base+largo
	}
	return nombre, t, l.err
}

func leerTextoCIDs(l *lectorCMaps) (*textoCIDsAdobe, error) {
	l.cadena()
	t := &textoCIDsAdobe{multiple: map[uint32]string{}}
	var finCID, finRuna int64
	for range l.cuenta() {
		cid := finCID + int64(l.uvarint()) //nolint:gosec // acotado abajo
		n := int64(l.uvarint())            //nolint:gosec // idem
		cuantas := int(l.uvarint() & 0xFF) //nolint:gosec // idem
		runa := finRuna + l.varint()
		if l.err != nil || cid+n > maxCID+1 || n < 1 || cuantas < 1 || runa < 0 || runa+n > maxRuna+1 {
			return nil, errCMapsAdobe
		}
		if cuantas > 1 {
			var b strings.Builder
			b.WriteRune(rune(runa)) //nolint:gosec // acotado arriba a maxRuna
			for range cuantas - 1 {
				b.WriteRune(rune(l.uvarint() & maxRuna)) //nolint:gosec // acotado por la máscara
			}
			t.multiple[uint32(cid)] = b.String() //nolint:gosec // acotado arriba
		} else {
			if need := cid + n; need > int64(len(t.runas)) {
				t.runas = append(t.runas, make([]rune, need-int64(len(t.runas)))...)
			}
			for k := range n {
				t.runas[cid+k] = rune(runa + k) //nolint:gosec // acotado arriba a maxRuna
			}
		}
		finCID, finRuna = cid+n, runa+n
	}
	return t, l.err
}

// cmapAdobe es la CMap de /Encoding cuando es un nombre de los de Adobe:
// con su tabla si la hay y, en las Uni*, con el texto sacado del propio código.
func cmapAdobe(nombre string) *cmapCodigos {
	forma := formaUnicode(nombre)
	if t := tablaAdobe(nombre); t != nil {
		return &cmapCodigos{espacios: t.espacios, adobe: t, unicode: forma}
	}
	c := cmapUnicodeSinTabla(forma)
	if c == nil {
		return nil
	}
	// UTF-8 y UTF-32 no traen tabla propia: el CID es el de la UTF16 de la
	// misma colección y dirección, buscando el carácter en UTF-16.
	base := strings.NewReplacer("-UTF8-", "-UTF16-", "-UTF32-", "-UTF16-").Replace(nombre)
	c.adobe = tablaAdobe(base)
	return c
}

// formaUnicode dice en qué forma va el carácter en el código de una CMap
// Uni*: "ucs2", "utf16", "utf8", "utf32" o "" si no es de esas.
func formaUnicode(nombre string) string {
	if !strings.HasPrefix(nombre, "Uni") {
		return ""
	}
	for _, f := range []string{"UCS2", "UTF16", "UTF8", "UTF32"} {
		if strings.Contains(nombre, "-"+f+"-") {
			return strings.ToLower(f)
		}
	}
	return ""
}

// cidAdobe es el CID de un código según la tabla de Adobe. En las Uni* en
// UTF-8 o UTF-32 se busca el carácter en UTF-16, que es como está la tabla.
// Lo que la tabla no cubre es el CID 0, como en Acrobat.
func (c *cmapCodigos) cidAdobe(codigo uint32, n int) uint32 {
	if c.unicode == "utf8" || c.unicode == "utf32" {
		rs := []rune(c.textoUnicode(codigo, n))
		if len(rs) != 1 {
			return 0
		}
		if r1, r2 := utf16.EncodeRune(rs[0]); r1 != 0xFFFD {
			codigo, n = uint32(r1)<<16|uint32(r2), 4 //nolint:gosec // mitades de un par sustituto
		} else {
			codigo, n = uint32(rs[0]), 2 //nolint:gosec // runa del plano básico
		}
	}
	cid, _ := c.adobe.buscar(codigo, n)
	return cid
}
