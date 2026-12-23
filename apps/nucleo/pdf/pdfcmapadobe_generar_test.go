// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unicode/utf16"
)

// Generador de datos/cmaps-adobe.bin, el fichero que lee pdfcmapadobe.go.
//
// Las fuentes son las CMaps de Adobe en texto (cmap-resources, BSD-3-Clause:
// datos/LICENCIA-cmaps-adobe.txt), tal como las distribuye el paquete
// poppler-data 0.4.12 en usr/share/poppler/cMap. Solo de ese directorio: los de
// cidToUnicode, nameToUnicode y unicodeMap del mismo paquete son GPL y no se
// leen.
//
//	apt-get download poppler-data && dpkg-deb -x poppler-data_*.deb x
//	SYTUE_CMAPS_ADOBE=$PWD/x/usr/share/poppler/cMap \
//	  go test -tags goolm -run TestGenerarCMapsAdobe ./pdf/
//
// Sin la variable no hace nada: lo que vigila que el fichero sirve son los
// tests de pdfcmapadobe_test.go.
func TestGenerarCMapsAdobe(t *testing.T) {
	dir := os.Getenv("SYTUE_CMAPS_ADOBE")
	if dir == "" {
		t.Skip("sin SYTUE_CMAPS_ADOBE no se regenera datos/cmaps-adobe.bin")
	}
	g := &generadorCMaps{dir: dir, leidas: map[string]*cmapTexto{}}
	var crudo bytes.Buffer
	crudo.WriteString(magiaCMapsAdobe)
	escribirVarint(&crudo, uint64(len(nombresCMapsAdobe)))
	resueltas := map[string]map[claveCodigo]uint32{}
	emitidas := make([]string, 0, len(nombresCMapsAdobe))
	for _, nombre := range nombresCMapsAdobe {
		c := g.leer(t, nombre)
		mapa := g.resolver(t, nombre)
		resueltas[nombre] = mapa
		espacios := g.espacios(t, nombre)
		// El padre es la ya emitida de la misma colección que deja la
		// diferencia más corta: las -V son su -H y unos pocos cambios, y las
		// UCS2 son la UTF16 de su colección con cuatro retoques.
		padre, propias := -1, rangosDeMapa(mapa)
		for i, otra := range emitidas {
			if g.leer(t, otra).coleccion != c.coleccion {
				continue
			}
			dif := rangosDeMapa(diferenciaCMap(resueltas[otra], mapa, espacios))
			if len(dif) < len(propias) {
				padre, propias = i, dif
			}
		}
		escribirCadena(&crudo, nombre)
		escribirVarint(&crudo, uint64(padre+1)) //nolint:gosec // padre >= -1
		crudo.WriteByte(byte(slices.Index(coleccionesAdobe[:], c.coleccion)))
		escribirVarint(&crudo, uint64(len(espacios)))
		for _, e := range espacios {
			crudo.WriteByte(byte(e.n))
			crudo.Write(e.lo[:e.n])
			crudo.Write(e.hi[:e.n])
		}
		escribirRangos(&crudo, propias)
		emitidas = append(emitidas, nombre)
		t.Logf("%-20s padre=%-20s rangos=%d", nombre, nombrePadre(emitidas, padre), len(propias))
	}
	for _, col := range coleccionesAdobe {
		escribirUCS2(t, &crudo, filepath.Join(dir, col, col+"-UCS2"))
	}
	var comprimido bytes.Buffer
	w, err := flate.NewWriter(&comprimido, flate.BestCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(crudo.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("datos", "cmaps-adobe.bin"), comprimido.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("datos/cmaps-adobe.bin: %d bytes (%d sin comprimir)", comprimido.Len(), crudo.Len())
}

func nombrePadre(emitidas []string, i int) string {
	if i < 0 {
		return "-"
	}
	return emitidas[i]
}

type claveCodigo struct {
	n      int
	codigo uint32
}

// cmapTexto es una CMap tal cual viene en su fichero, sin resolver usecmap.
type cmapTexto struct {
	coleccion string
	padre     string
	espacios  []espacioCodigos
	notdef    []rangoCID
	cids      []rangoCID
}

type generadorCMaps struct {
	dir    string
	leidas map[string]*cmapTexto
}

func (g *generadorCMaps) leer(t *testing.T, nombre string) *cmapTexto {
	t.Helper()
	if c, ok := g.leidas[nombre]; ok {
		return c
	}
	for _, col := range coleccionesAdobe {
		datos, err := os.ReadFile(filepath.Join(g.dir, col, nombre))
		if err != nil {
			continue
		}
		c := &cmapTexto{coleccion: col}
		rango := func(pila []pdfObj, paso int, destino *[]rangoCID) {
			for i := 0; i+paso-1 < len(pila); i += paso {
				a, ok1 := pila[i].(pdfString)
				b, ok2 := pila[i+paso-2].(pdfString)
				cid, ok3 := comoEntero(pila[i+paso-1])
				if !ok1 || !ok2 || !ok3 || len(a) != len(b) {
					t.Fatalf("%s: entrada rara %v", nombre, pila[i:i+paso])
				}
				if !bytes.Equal(a[:len(a)-1], b[:len(b)-1]) {
					t.Fatalf("%s: rango que cambia más que el último byte: %x-%x", nombre, a, b)
				}
				*destino = append(*destino, rangoCID{n: len(a), desde: codigoDeHex(a), hasta: codigoDeHex(b), base: uint32(cid)}) //nolint:gosec // CID de un fichero de Adobe
			}
		}
		(&PDFDoc{}).recorrerCMap(datos, func(op string, pila []pdfObj) {
			switch op {
			case "usecmap":
				if n, ok := pila[len(pila)-1].(pdfName); ok {
					c.padre = string(n)
				}
			case "endcodespacerange":
				c.anadirEspacios(pila)
			case "endcidrange":
				rango(pila, 3, &c.cids)
			case "endcidchar":
				rango(pila, 2, &c.cids)
			case "endnotdefrange":
				rango(pila, 3, &c.notdef)
			case "endnotdefchar":
				rango(pila, 2, &c.notdef)
			}
		})
		g.leidas[nombre] = c
		return c
	}
	t.Fatalf("no está %s en %s", nombre, g.dir)
	return nil
}

func (c *cmapTexto) anadirEspacios(pila []pdfObj) {
	tmp := &cmapCodigos{espacios: c.espacios}
	tmp.anadirEspacios(pila)
	c.espacios = tmp.espacios
}

func (g *generadorCMaps) espacios(t *testing.T, nombre string) []espacioCodigos {
	t.Helper()
	c := g.leer(t, nombre)
	if len(c.espacios) > 0 || c.padre == "" {
		return c.espacios
	}
	return g.espacios(t, c.padre)
}

// resolver es código → CID de la CMap con su usecmap aplicado: primero lo
// heredado, después los notdef propios donde no haya nada y por último los
// CIDs propios, que mandan.
func (g *generadorCMaps) resolver(t *testing.T, nombre string) map[claveCodigo]uint32 {
	t.Helper()
	c := g.leer(t, nombre)
	m := map[claveCodigo]uint32{}
	if c.padre != "" {
		for k, v := range g.resolver(t, c.padre) {
			m[k] = v
		}
	}
	for _, r := range c.notdef {
		for k := r.desde; k <= r.hasta; k++ {
			if _, ok := m[claveCodigo{r.n, k}]; !ok {
				m[claveCodigo{r.n, k}] = r.base
			}
		}
	}
	for _, r := range c.cids {
		for k := r.desde; k <= r.hasta; k++ {
			m[claveCodigo{r.n, k}] = r.base + k - r.desde
		}
	}
	return m
}

// diferenciaCMap es lo que hay que añadir a `padre` para que la búsqueda dé
// `hija`: lo que cambia y, con CID 0, lo que el padre tiene y la hija no
// dentro de su espacio de códigos.
func diferenciaCMap(padre, hija map[claveCodigo]uint32, espacios []espacioCodigos) map[claveCodigo]uint32 {
	d := map[claveCodigo]uint32{}
	for k, v := range hija {
		if pv, ok := padre[k]; !ok || pv != v {
			d[k] = v
		}
	}
	for k := range padre {
		if _, ok := hija[k]; !ok && enEspacio(espacios, k) {
			d[k] = 0
		}
	}
	return d
}

func enEspacio(espacios []espacioCodigos, k claveCodigo) bool {
	for _, e := range espacios {
		if e.n != k.n {
			continue
		}
		dentro := true
		for i := 0; i < e.n && dentro; i++ {
			b := byte(k.codigo >> (8 * (e.n - 1 - i)))
			dentro = b >= e.lo[i] && b <= e.hi[i]
		}
		if dentro {
			return true
		}
	}
	return false
}

// rangosDeMapa junta en rangos los códigos seguidos con CIDs seguidos, en el
// orden en que se buscan: por largo y después por código.
func rangosDeMapa(m map[claveCodigo]uint32) []rangoCID {
	claves := make([]claveCodigo, 0, len(m))
	for k := range m {
		claves = append(claves, k)
	}
	slices.SortFunc(claves, func(a, b claveCodigo) int {
		if a.n != b.n {
			return a.n - b.n
		}
		return int(a.codigo) - int(b.codigo)
	})
	var out []rangoCID
	for _, k := range claves {
		v := m[k]
		if l := len(out) - 1; l >= 0 && out[l].n == k.n && out[l].hasta+1 == k.codigo &&
			out[l].base+(k.codigo-out[l].desde) == v && k.codigo>>8 == out[l].desde>>8 {
			out[l].hasta = k.codigo
			continue
		}
		out = append(out, rangoCID{n: k.n, desde: k.codigo, hasta: k.codigo, base: v})
	}
	return out
}

func escribirRangos(b *bytes.Buffer, rs []rangoCID) {
	escribirVarint(b, uint64(len(rs)))
	var finCodigo, finCID int64
	n := 0
	for _, r := range rs {
		if r.n != n {
			n, finCodigo = r.n, 0
		}
		b.WriteByte(byte(r.n))
		escribirZigzag(b, int64(r.desde)-finCodigo)
		escribirVarint(b, uint64(r.hasta-r.desde))
		escribirZigzag(b, int64(r.base)-finCID)
		finCodigo, finCID = int64(r.hasta), int64(r.base)+int64(r.hasta-r.desde)
	}
}

// escribirUCS2 guarda CID → texto de una colección, de su CMap Adobe-*-UCS2:
// tramos de CIDs seguidos con caracteres seguidos y, sueltos, los CIDs que dan
// más de un carácter.
func escribirUCS2(t *testing.T, b *bytes.Buffer, ruta string) {
	t.Helper()
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	m := map[uint32][]rune{}
	// Los selectores de variante (U+FE00…, U+E0100…) que acompañan a algunos
	// CIDs dicen qué forma del ideograma es, no qué texto: con ellos la
	// búsqueda de «逢» no encontraría el 逢 del CID 1133.
	texto := func(s pdfString) []rune {
		u := make([]uint16, len(s)/2)
		for i := range u {
			u[i] = binary.BigEndian.Uint16(s[2*i:])
		}
		return slices.DeleteFunc(utf16.Decode(u), func(r rune) bool {
			return r >= 0xFE00 && r <= 0xFE0F || r >= 0xE0100 && r <= 0xE01EF
		})
	}
	(&PDFDoc{}).recorrerCMap(datos, func(op string, pila []pdfObj) {
		switch op {
		case "endbfchar":
			for i := 0; i+1 < len(pila); i += 2 {
				a, _ := pila[i].(pdfString)
				v, _ := pila[i+1].(pdfString)
				m[codigoDeHex(a)] = texto(v)
			}
		case "endbfrange":
			for i := 0; i+2 < len(pila); i += 3 {
				a, _ := pila[i].(pdfString)
				z, _ := pila[i+1].(pdfString)
				desde, hasta := codigoDeHex(a), codigoDeHex(z)
				if arr, ok := pila[i+2].(pdfArray); ok {
					for k, o := range arr {
						v, _ := o.(pdfString)
						m[desde+uint32(k)] = texto(v) //nolint:gosec // k >= 0
					}
					continue
				}
				v, _ := pila[i+2].(pdfString)
				rs := texto(v)
				for k := desde; k <= hasta; k++ {
					cp := slices.Clone(rs)
					cp[len(cp)-1] += rune(k - desde) //nolint:gosec // rango de un fichero de Adobe
					m[k] = cp
				}
			}
		}
	})
	cids := make([]uint32, 0, len(m))
	for c := range m {
		cids = append(cids, c)
	}
	slices.Sort(cids)
	type tramo struct {
		cid, n uint32
		runas  []rune
	}
	var tramos []tramo
	for _, c := range cids {
		rs := m[c]
		if len(rs) == 0 {
			continue
		}
		if l := len(tramos) - 1; l >= 0 && len(rs) == 1 && len(tramos[l].runas) == 1 &&
			tramos[l].cid+tramos[l].n == c && tramos[l].runas[0]+rune(tramos[l].n) == rs[0] { //nolint:gosec // n pequeño
			tramos[l].n++
			continue
		}
		tramos = append(tramos, tramo{cid: c, n: 1, runas: rs})
	}
	escribirCadena(b, filepath.Base(ruta))
	escribirVarint(b, uint64(len(tramos)))
	var finCID uint32
	var finRuna int64
	for _, tr := range tramos {
		escribirVarint(b, uint64(tr.cid-finCID))
		escribirVarint(b, uint64(tr.n))
		escribirVarint(b, uint64(len(tr.runas)))
		escribirZigzag(b, int64(tr.runas[0])-finRuna)
		for _, r := range tr.runas[1:] {
			escribirVarint(b, uint64(r)) //nolint:gosec // runa válida
		}
		finCID = tr.cid + tr.n
		finRuna = int64(tr.runas[0]) + int64(tr.n)
	}
	t.Logf("%s: %d CIDs en %d tramos", filepath.Base(ruta), len(m), len(tramos))
}

func escribirVarint(b *bytes.Buffer, v uint64) {
	var tmp [binary.MaxVarintLen64]byte
	b.Write(tmp[:binary.PutUvarint(tmp[:], v)])
}

func escribirZigzag(b *bytes.Buffer, v int64) {
	var tmp [binary.MaxVarintLen64]byte
	b.Write(tmp[:binary.PutVarint(tmp[:], v)])
}

func escribirCadena(b *bytes.Buffer, s string) {
	escribirVarint(b, uint64(len(s)))
	b.WriteString(s)
}
