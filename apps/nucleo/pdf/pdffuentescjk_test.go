// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
)

// letraQueDibuja es Go Regular con la `cmap` rehecha para que cada carácter
// de `mapa` dibuje la letra latina que se le asocia: una «letra CJK» de
// prueba que cabe en el repositorio.
func letraQueDibuja(t *testing.T, mapa map[rune]rune) []byte {
	t.Helper()
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	aUnicode := map[uint32]string{}
	for cjk, latina := range mapa {
		gid, err := cara.GlyphIndex(&buf, latina)
		if err != nil || gid == 0 {
			t.Fatalf("Go Regular no trae %q", latina)
		}
		aUnicode[uint32(gid)] = string(cjk)
	}
	ttf, ok := reescribirCmapTTF(goregular.TTF, aUnicode)
	if !ok {
		t.Fatal("no se pudo rehacer la cmap")
	}
	return ttf
}

func gidDe(t *testing.T, cara *sfnt.Font, r rune) sfnt.GlyphIndex {
	t.Helper()
	var buf sfnt.Buffer
	gid, err := cara.GlyphIndex(&buf, r)
	if err != nil {
		t.Fatal(err)
	}
	return gid
}

func ficheroTemporal(t *testing.T, nombre string, datos []byte) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), nombre)
	if err := os.WriteFile(ruta, datos, 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// conRutasCJK cambia los ficheros que se prueban y vacía lo ya leído. No va en
// paralelo: los tests que sí lo van esperan a que acaben los que no.
func conRutasCJK(t *testing.T, rutas func(string) []string) *[]string {
	t.Helper()
	var pedidas []string
	var mu sync.Mutex
	antes := rutasFuentesCJK
	fuentesCJK.Lock()
	rutasFuentesCJK = func(c string) []string {
		mu.Lock()
		pedidas = append(pedidas, c)
		mu.Unlock()
		return rutas(c)
	}
	fuentesCJK.caras = nil
	fuentesCJK.Unlock()
	olvidarFicherosDeFuente()
	t.Cleanup(func() {
		fuentesCJK.Lock()
		rutasFuentesCJK = antes
		fuentesCJK.caras = nil
		fuentesCJK.Unlock()
		olvidarFicherosDeFuente()
	})
	return &pedidas
}

func oscurosCJK(t *testing.T, contenido string, fuente []string) int {
	t.Helper()
	img, err := paginaCJK(t, contenido, fuente).RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	return pixelesOscuros(img)
}

// Un PDF japonés que no incrusta la fuente se pinta en el PNG con una letra
// CJK del sistema, escogida por la colección de la fuente. Salía en blanco:
// issue13343.pdf, issue8372.pdf y perf_text_cjk_nonembedded.pdf del corpus de
// PDFium, que sí los pinta con las del sistema.
//
// VISTO EN ROJO (2026-12-14): sin el bucle de carasCJK en
// pintarGlifoReservaExtendida la página sale en blanco; sin el slices.Contains
// de carasCJK, la ruta repetida ocupa el segundo puesto y 約 no se pinta; sin
// la colección de la fuente en coleccionParaCJK, un nombre que no la delata
// pide letras para "".
func TestPNGPintaCJKConLetraDelSistema(t *testing.T) {
	ryumin := fuenteCJKSinIncrustar("Ryumin-Light", "90ms-RKSJ-H", "Japan1", "")
	const yo = "BT /F1 40 Tf 10 10 Td <9776> Tj ET"         // 要
	const yoyaku = "BT /F1 40 Tf 10 10 Td <977696F1> Tj ET" // 要約
	solo := ficheroTemporal(t, "solo.ttf", letraQueDibuja(t, map[rune]rune{'要': 'R'}))
	otra := ficheroTemporal(t, "otra.ttf", letraQueDibuja(t, map[rune]rune{'約': 'W'}))

	conRutasCJK(t, func(string) []string { return nil })
	if n := oscurosCJK(t, yo, ryumin); n != 0 {
		t.Fatalf("sin letras del sistema se pintaron %d píxeles", n)
	}

	pedidas := conRutasCJK(t, func(string) []string { return []string{solo} })
	conLetra := oscurosCJK(t, yo, fuenteCJKSinIncrustar("FuenteSinPista", "90ms-RKSJ-H", "Japan1", ""))
	if conLetra < 100 {
		t.Errorf("con la letra del sistema se pintaron %d píxeles", conLetra)
	}
	if !slices.Contains(*pedidas, "Adobe-Japan1") {
		t.Errorf("se pidieron letras para %q, quería Adobe-Japan1", *pedidas)
	}

	conRutasCJK(t, func(string) []string { return []string{solo} })
	soloYo := oscurosCJK(t, yoyaku, ryumin)
	conRutasCJK(t, func(string) []string { return []string{solo, solo, otra} })
	if ambos := oscurosCJK(t, yoyaku, ryumin); ambos <= soloYo+50 {
		t.Errorf("con la segunda letra se pintaron %d píxeles y sin ella %d: 約 no salió", ambos, soloYo)
	}
}

// Un carácter que no es CJK no hace leer del disco las letras CJK: el Thai que
// no trae Liberation no tiene por qué cargar veinte megas.
//
// VISTO EN ROJO (2026-12-14): sin la guarda esRunaCJK se piden letras.
func TestPNGSoloBuscaLetrasCJKParaTextoCJK(t *testing.T) {
	pedidas := conRutasCJK(t, func(string) []string { return nil })
	cmap := "/CIDInit /ProcSet findresource begin 12 dict begin begincmap 1 begincodespacerange <0000> <FFFF> endcodespacerange 1 beginbfchar <0001> <0E01> endbfchar endcmap end end"
	identity := []string{
		`<< /Type /Font /Subtype /Type0 /BaseFont /Tahoma /Encoding /Identity-H /DescendantFonts [6 0 R] /ToUnicode 8 0 R >>`,
		`<< /Type /Font /Subtype /CIDFontType2 /BaseFont /Tahoma /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor 7 0 R /DW 600 >>`,
		`<< /Type /FontDescriptor /FontName /Tahoma /Flags 32 /FontBBox [0 -200 1000 800] /ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80 >>`,
		"<< /Length " + strconv.Itoa(len(cmap)) + " >>\nstream\n" + cmap + "\nendstream",
	}
	oscurosCJK(t, "BT /F1 40 Tf 10 10 Td <0001> Tj ET", identity)
	if len(*pedidas) > 0 {
		t.Errorf("un carácter tailandés pidió letras CJK para %q", *pedidas)
	}
}

// tablasDe lee el directorio de una sfnt: etiqueta → datos.
func tablasDe(t *testing.T, ttf []byte) []entradaTablaSfnt {
	t.Helper()
	be := binary.BigEndian
	n := int(be.Uint16(ttf[4:6]))
	out := make([]entradaTablaSfnt, 0, n)
	for i := range n {
		rec := ttf[12+16*i:]
		off, lon := be.Uint32(rec[8:12]), be.Uint32(rec[12:16])
		out = append(out, entradaTablaSfnt{tag: string(rec[:4]), datos: ttf[off : off+lon]})
	}
	return out
}

// desalineada arma una TTC (o, con una sola cara y sinCabecera, una TTF) con
// cada tabla empezando dos bytes después de un múltiplo de cuatro, que es lo
// que `sfnt` rechaza y trae la WenQuanYi Zen Hei de Debian.
func desalineada(t *testing.T, sinCabecera bool, caras ...[]byte) []byte {
	t.Helper()
	be := binary.BigEndian
	dirs := make([][]entradaTablaSfnt, 0, len(caras))
	pos := 0
	if !sinCabecera {
		pos = 12 + 4*len(caras)
	}
	inicios := make([]int, len(caras))
	for i, c := range caras {
		dirs = append(dirs, tablasDe(t, c))
		inicios[i] = pos
		pos += 12 + 16*len(dirs[i])
	}
	out := append(make([]byte, 0, pos), make([]byte, pos)...)
	if !sinCabecera {
		copy(out, "ttcf")
		be.PutUint32(out[4:], 0x00010000)
		be.PutUint32(out[8:], uint32(len(caras))) //nolint:gosec // pocas
		for i, ini := range inicios {
			be.PutUint32(out[12+4*i:], uint32(ini)) //nolint:gosec // pequeño
		}
	}
	for i, tablas := range dirs {
		d := out[inicios[i]:]
		be.PutUint32(d, 0x00010000)
		be.PutUint16(d[4:], uint16(len(tablas))) //nolint:gosec // pocas
		for j, tb := range tablas {
			for len(out)%4 != 2 {
				out = append(out, 0)
			}
			rec := out[inicios[i]+12+16*j:]
			copy(rec, tb.tag)
			be.PutUint32(rec[8:], uint32(len(out)))       //nolint:gosec // pequeño
			be.PutUint32(rec[12:], uint32(len(tb.datos))) //nolint:gosec // pequeño
			out = append(out, tb.datos...)
		}
	}
	return out
}

// conNombre cambia «Go» por `nuevo` (dos letras) en la tabla `name`.
func conNombre(t *testing.T, ttf []byte, nuevo string) []byte {
	t.Helper()
	tablas := tablasDe(t, ttf)
	for i, tb := range tablas {
		if tb.tag != "name" {
			continue
		}
		d := bytes.ReplaceAll(tb.datos, []byte{0, 'G', 0, 'o'}, []byte{0, nuevo[0], 0, nuevo[1]})
		tablas[i].datos = bytes.ReplaceAll(d, []byte("Go"), []byte(nuevo))
	}
	return ensamblarSfnt(0x00010000, tablas)
}

// Una colección cuyas tablas no empiezan en múltiplo de cuatro se reensambla
// como las incrustadas, y de ella se toma la cara de la región de la
// colección. La WenQuanYi Zen Hei que trae Debian no se abría, y con ella
// nada de chino simplificado.
//
// VISTO EN ROJO (2026-12-14): sin extraerCaraDeTTC en caraCJK la colección da
// nil; sin la pista de región sale la primera cara para Adobe-Japan1.
func TestLetraCJKDesalineadaYPorRegion(t *testing.T) {
	t.Parallel()
	r := letraQueDibuja(t, map[rune]rune{'要': 'R'})
	i := conNombre(t, letraQueDibuja(t, map[rune]rune{'要': 'I'}), "JP")
	ttc := desalineada(t, false, r, i)
	if col, err := sfnt.ParseCollection(ttc); err == nil {
		if _, err := col.Font(0); err == nil {
			t.Fatal("sfnt abre la colección desalineada: el test no prueba nada")
		}
	}
	base, _ := sfnt.Parse(goregular.TTF)
	for _, c := range []struct {
		coleccion string
		letra     rune
	}{
		{"Adobe-Japan1", 'I'},
		{"Adobe-GB1", 'R'},
		{"", 'R'},
	} {
		cara := caraCJK(ttc, ".ttc", c.coleccion)
		if cara == nil {
			t.Errorf("%q: no se abrió la colección", c.coleccion)
			continue
		}
		if got, want := gidDe(t, cara.cara, '要'), gidDe(t, base, c.letra); got != want {
			t.Errorf("%q: 要 es el glifo %d, quería el de %q (%d)", c.coleccion, got, c.letra, want)
		}
	}
	ttf := desalineada(t, true, r)
	if _, err := sfnt.Parse(ttf); err == nil {
		t.Fatal("sfnt abre la TTF desalineada: el test no prueba nada")
	}
	if cara := caraCJK(ttf, ".ttf", ""); cara == nil || gidDe(t, cara.cara, '要') != gidDe(t, base, 'R') {
		t.Error("la TTF desalineada no se abrió")
	}
	if caraCJK([]byte("ttcf basura"), ".ttc", "") != nil || caraCJK(nil, ".ttf", "") != nil {
		t.Error("basura: quería nil")
	}
}

// Sin colección en la fuente, la delatan el carácter o el nombre: las
// estándar de Acrobat (HeiseiMin, HYGoThic, MHei, STSong) y las de Windows.
//
// VISTO EN ROJO (2026-12-14): sin «heisei» delante de «hei», HeiseiKakuGo sale
// china; sin «hygothic» delante de «gothic», japonesa; sin «simhei» delante de
// «mhei», SimHei sale taiwanesa.
func TestColeccionParaCJK(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		coleccion, nombre string
		r                 rune
		quiero            string
	}{
		{"Adobe-GB1", "Ryumin-Light", 'あ', "Adobe-GB1"},
		{"", "Cualquiera", 'あ', "Adobe-Japan1"},
		{"", "Cualquiera", '가', "Adobe-Korea1"},
		{"", "HeiseiKakuGo-W5", '中', "Adobe-Japan1"},
		{"", "HeiseiMin-W3", '中', "Adobe-Japan1"},
		{"", "MS-Mincho", '中', "Adobe-Japan1"},
		{"", "HYGoThic-Medium", '中', "Adobe-Korea1"},
		{"", "MHei-Medium", '中', "Adobe-CNS1"},
		{"", "MSung-Light", '中', "Adobe-CNS1"},
		{"", "STSong-Light", '中', "Adobe-GB1"},
		{"", "SimHei", '中', "Adobe-GB1"},
		{"", "Cualquiera", '中', ""},
	} {
		f := &fuentePDF{coleccion: c.coleccion, nombreBase: c.nombre}
		if got := coleccionParaCJK(f, c.r); got != c.quiero {
			t.Errorf("%s con %q y %q: %q, quería %q", c.nombre, c.coleccion, c.r, got, c.quiero)
		}
	}
}
