// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// tablaName arma una tabla `name` de Windows con familia, estilo, nombre
// completo y PostScript. El completo lleva siempre el estilo, como Inter
// Regular: la familia sola se pide por la familia y su estilo normal.
func tablaName(familia, estilo string) []byte {
	completo := familia + " " + estilo
	ps := strings.ReplaceAll(familia, " ", "") + "-" + strings.ReplaceAll(estilo, " ", "")
	textos := []struct {
		id uint16
		s  string
	}{{1, familia}, {2, estilo}, {4, completo}, {6, ps}}
	be := binary.BigEndian
	cadenas := make([]byte, 0, 64)
	out := be.AppendUint16(nil, 0)
	out = be.AppendUint16(out, uint16(len(textos)))      //nolint:gosec // cuatro
	out = be.AppendUint16(out, uint16(6+12*len(textos))) //nolint:gosec // pequeño
	for _, t := range textos {
		var u []byte
		for _, c := range utf16.Encode([]rune(t.s)) {
			u = be.AppendUint16(u, c)
		}
		for _, v := range []uint16{3, 1, 0x409, t.id, uint16(len(u)), uint16(len(cadenas))} { //nolint:gosec // pequeño
			out = be.AppendUint16(out, v)
		}
		cadenas = append(cadenas, u...)
	}
	return append(out, cadenas...)
}

func decodificarPNG(t *testing.T, datos []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// conTablaName cambia la tabla `name` de una TrueType.
func conTablaName(t *testing.T, ttf []byte, familia, estilo string) []byte {
	t.Helper()
	tablas := tablasDe(t, ttf)
	for i := range tablas {
		if tablas[i].tag == "name" {
			tablas[i].datos = tablaName(familia, estilo)
		}
	}
	return ensamblarSfnt(0x00010000, tablas)
}

// comoSimbolica deja la `cmap` de Go Regular en una sola subtabla (3,0), con
// la letra `dibuja` en 0xF000+`codigo`: como Wingdings, que no tiene Unicode.
func comoSimbolica(t *testing.T, codigo byte, dibuja rune) []byte {
	t.Helper()
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	gid := gidDe(t, cara, dibuja)
	ttf, ok := reescribirCmapUnicodeTTF(goregular.TTF, map[uint16]uint16{0xF000 + uint16(codigo): uint16(gid)})
	if !ok {
		t.Fatal("no se pudo rehacer la cmap")
	}
	cmap := datosTablaSfnt(ttf, "cmap")
	i := bytes.Index(ttf, cmap)
	if len(cmap) < 12 || binary.BigEndian.Uint16(cmap[2:]) != 1 || binary.BigEndian.Uint16(cmap[4:]) != 3 {
		t.Fatal("la cmap rehecha no es una sola subtabla (3,1)")
	}
	binary.BigEndian.PutUint16(ttf[i+6:], 0) // (3,1) → (3,0)
	return ttf
}

// conDirectoriosFuentes cambia las carpetas que se indexan y vacía lo ya
// indexado y leído. No va en paralelo.
func conDirectoriosFuentes(t *testing.T, dirs ...string) {
	t.Helper()
	antes := directoriosFuentesSistema
	olvidar := func() {
		fuentesSistema.Lock()
		fuentesSistema.indexado, fuentesSistema.porClave, fuentesSistema.caras = false, nil, nil
		fuentesSistema.Unlock()
		olvidarFicherosDeFuente()
	}
	directoriosFuentesSistema = func() []string { return dirs }
	olvidar()
	t.Cleanup(func() {
		directoriosFuentesSistema = antes
		olvidar()
	})
}

// carpetaConFuentes deja cada fuente en su fichero, a la profundidad que diga
// la ruta.
func carpetaConFuentes(t *testing.T, fuentes map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	for ruta, datos := range fuentes {
		completa := filepath.Join(dir, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(completa), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(completa, datos, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// pdfFuenteSimple pinta «Ra» con una TrueType simple, incrustada si se da el
// programa. Cada letra va en su sitio, así que las anchuras no cuentan.
func pdfFuenteSimple(t *testing.T, base, desc string, programa []byte) []byte {
	t.Helper()
	contenido := `BT /F1 40 Tf 5 30 Td (R) Tj ET BT /F1 40 Tf 50 30 Td (a) Tj ET`
	fuente := fmt.Sprintf(`<< /Type /Font /Subtype /TrueType /BaseFont /%s /Encoding /WinAnsiEncoding /FontDescriptor 6 0 R >>`, base)
	if desc == "" {
		desc = `/Flags 32`
	}
	descriptor := fmt.Sprintf(`<< /Type /FontDescriptor /FontName /%s %s /FontBBox [0 -200 1000 900] `+
		`/ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80`, base, desc)
	objs := []string{fuente}
	if programa != nil {
		objs = append(objs, descriptor+` /FontFile2 7 0 R >>`,
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa))
	} else {
		objs = append(objs, descriptor+` >>`)
	}
	return pdfConContenido(t, contenido, `/Resources << /Font << /F1 5 0 R >> >>`, objs...)
}

// pdfFuenteIdentity pinta los glifos de Go Regular de «Ra» por su número, con
// Identity-H y sin /ToUnicode, como Word con una fuente que no incrusta.
func pdfFuenteIdentity(t *testing.T, base, w string, programa []byte) []byte {
	t.Helper()
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	r, a := gidDe(t, cara, 'R'), gidDe(t, cara, 'a')
	contenido := fmt.Sprintf(`BT /F1 40 Tf 5 30 Td <%04X> Tj ET BT /F1 40 Tf 50 30 Td <%04X> Tj ET`, r, a)
	desc := fmt.Sprintf(`<< /Type /FontDescriptor /FontName /%s /Flags 32 /FontBBox [0 -200 1000 900] `+
		`/ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80`, base)
	objs := []string{
		fmt.Sprintf(`<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [6 0 R] >>`, base),
		fmt.Sprintf(`<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> `+
			`/FontDescriptor 7 0 R /DW 1000 %s >>`, base, w),
	}
	if programa != nil {
		objs = append(objs, desc+` /FontFile2 8 0 R >>`,
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa))
	} else {
		objs = append(objs, desc+` >>`)
	}
	return pdfConContenido(t, contenido, `/Resources << /Font << /F1 5 0 R >> >>`, objs...)
}

// anchosGoRegular es la /W de «R» y «a» en Go Regular; con `mal`, otras.
func anchosGoRegular(t *testing.T, mal bool) string {
	t.Helper()
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	upem := cara.UnitsPerEm()
	partes := make([]string, 0, 2)
	for _, r := range []rune{'R', 'a'} {
		gid := gidDe(t, cara, r)
		av, err := cara.GlyphAdvance(&buf, gid, fixed.Int26_6(upem)<<6, font.HintingNone)
		if err != nil {
			t.Fatal(err)
		}
		ancho := int(float64(av)/64*1000/float64(upem) + 0.5)
		if mal {
			ancho += 120
		}
		partes = append(partes, fmt.Sprintf("%d [%d]", gid, ancho))
	}
	return "/W [" + strings.Join(partes, " ") + "]"
}

// Una fuente que el PDF no incrusta se pinta con la del sistema que nombra,
// exactamente como si viniera dentro; sin ella, con la de reserva. También con
// el prefijo de subconjunto, con el estilo que solo dice /FontWeight y en una
// carpeta dentro de otra. Pintaba siempre Liberation: otro dibujo con las
// anchuras del PDF.
//
// VISTO EN ROJO (2026-12-14): sin usarCaraSistema en cargarCaraSfnt sale la de
// reserva; sin clavesCandidatas con el estilo, «Zq» de peso 700 pinta la
// normal.
func TestPNGPintaConLaFuenteDelSistemaQueNombra(t *testing.T) {
	normal := conTablaName(t, goregular.TTF, "Zq", "Regular")
	negrita := conTablaName(t, letraQueDibuja(t, map[rune]rune{'R': 'W', 'a': 'o'}), "Zq", "Bold")
	quiero := rasterizar(t, pdfFuenteSimple(t, "Zq", "", goregular.TTF), OpcionesRender{Escala: 1})
	quieroNegrita := rasterizar(t, pdfFuenteSimple(t, "Zq", "", negrita), OpcionesRender{Escala: 1})

	conDirectoriosFuentes(t)
	sinSistema := rasterizar(t, pdfFuenteSimple(t, "Zq", "", nil), OpcionesRender{Escala: 1})
	if bytes.Equal(sinSistema, quiero) {
		t.Fatal("sin la fuente del sistema sale igual que incrustada: el test no prueba nada")
	}

	conDirectoriosFuentes(t, carpetaConFuentes(t, map[string][]byte{
		"truetype/zq/Zq-Regular.ttf": normal, "truetype/zq/Zq-Bold.ttf": negrita,
	}))
	for _, c := range []struct {
		nombre, base, desc string
		quiero             []byte
	}{
		{"por su nombre", "Zq", "", quiero},
		{"subconjunto", "ABCDEF+Zq", "", quiero},
		{"estilo en el nombre", "Zq,Bold", "", quieroNegrita},
		{"estilo por /FontWeight", "Zq", "/Flags 32 /FontWeight 700", quieroNegrita},
	} {
		if got := rasterizar(t, pdfFuenteSimple(t, c.base, c.desc, nil), OpcionesRender{Escala: 1}); !bytes.Equal(got, c.quiero) {
			t.Errorf("%s: no se pinta como la fuente incrustada", c.nombre)
		}
	}
}

// Una simbólica sin incrustar, como Wingdings, se resuelve en la del sistema
// por su `cmap` (3,0), con las reglas de §9.6.6.4: el código 0x41 es el glifo
// de 0xF041. Con Liberation salía una «A» o nada.
//
// VISTO EN ROJO (2026-12-14): sin resolverGlifoSimple en indiceDeGlifoSistema
// no se pinta nada.
func TestPNGSimbolicaDelSistema(t *testing.T) {
	simbolos := conTablaName(t, comoSimbolica(t, 'R', 'W'), "Wd", "Regular")
	pdfCon := func(programa []byte) []byte {
		contenido := `BT /F1 40 Tf 5 30 Td (R) Tj ET`
		return pdfConContenido(t, contenido, `/Resources << /Font << /F1 5 0 R >> >>`,
			`<< /Type /Font /Subtype /TrueType /BaseFont /Wd /FontDescriptor 6 0 R >>`,
			`<< /Type /FontDescriptor /FontName /Wd /Flags 4 /FontBBox [0 -200 1000 900] /ItalicAngle 0 `+
				`/Ascent 800 /Descent -200 /CapHeight 700 /StemV 80`+map[bool]string{true: ` /FontFile2 7 0 R >>`, false: ` >>`}[programa != nil],
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa))
	}
	quiero := rasterizar(t, pdfCon(simbolos), OpcionesRender{Escala: 1})
	img := decodificarPNG(t, quiero)
	if pixelesOscuros(img) < 100 {
		t.Fatal("la simbólica incrustada no pinta: el test no prueba nada")
	}
	conDirectoriosFuentes(t, carpetaConFuentes(t, map[string][]byte{"wd.ttf": simbolos}))
	if got := rasterizar(t, pdfCon(nil), OpcionesRender{Escala: 1}); !bytes.Equal(got, quiero) {
		t.Error("la simbólica del sistema no se pinta como incrustada")
	}
}

// Una compuesta Identity sin incrustar ni /ToUnicode se pinta por número de
// glifo con la fuente del sistema del mismo nombre, solo si sus anchuras son
// las de /W: si no, esos números serían otras letras y no se pinta nada, que
// un hueco se ve y una letra cambiada no. Una sustituta métrica (Carlito por
// Calibri) tampoco vale: tiene las anchuras, pero no el orden de glifos.
//
// VISTO EN ROJO (2026-12-14): sin anchosDeSistemaCoinciden se pintan los
// glifos con la /W mala; sin `exacta`, Carlito pinta por número.
func TestPNGCompuestaPorGlifoSoloSiEsLaMisma(t *testing.T) {
	quiero := rasterizar(t, pdfFuenteIdentity(t, "Zq", anchosGoRegular(t, false), goregular.TTF), OpcionesRender{Escala: 1})
	if pixelesOscuros(decodificarPNG(t, quiero)) < 100 {
		t.Fatal("la compuesta incrustada no pinta: el test no prueba nada")
	}
	conDirectoriosFuentes(t, carpetaConFuentes(t, map[string][]byte{
		"zq.ttf":      conTablaName(t, goregular.TTF, "Zq", "Regular"),
		"carlito.ttf": conTablaName(t, goregular.TTF, "Carlito", "Regular"),
	}))
	if got := rasterizar(t, pdfFuenteIdentity(t, "Zq", anchosGoRegular(t, false), nil), OpcionesRender{Escala: 1}); !bytes.Equal(got, quiero) {
		t.Error("con la /W de la fuente no se pinta por glifo")
	}
	for _, c := range []struct{ nombre, base, w string }{
		{"otra /W", "Zq", anchosGoRegular(t, true)},
		{"sin /W", "Zq", ""},
		{"sustituta métrica", "Calibri", anchosGoRegular(t, false)},
	} {
		img := decodificarPNG(t, rasterizar(t, pdfFuenteIdentity(t, c.base, c.w, nil), OpcionesRender{Escala: 1}))
		if n := pixelesOscuros(img); n != 0 {
			t.Errorf("%s: se pintaron %d píxeles", c.nombre, n)
		}
	}
}

// Las catorce estándar no se buscan en el sistema: su sustituta métrica es la
// misma en todas las máquinas. Y la del sistema nunca llega al SVG, que es lo
// que se sirve: se pinta con ella, no se reparte.
//
// VISTO EN ROJO (2026-12-14): sin esEstandar14 una «Helvetica» del sistema
// cambia el PNG.
func TestFuenteDelSistemaNiEstandarNiEnSVG(t *testing.T) {
	conDirectoriosFuentes(t)
	antes := rasterizar(t, pdfFuenteSimple(t, "Helvetica", "", nil), OpcionesRender{Escala: 1})
	conDirectoriosFuentes(t, carpetaConFuentes(t, map[string][]byte{
		"helvetica.ttf": conTablaName(t, letraQueDibuja(t, map[rune]rune{'R': 'W', 'a': 'o'}), "Helvetica", "Regular"),
		"zq.ttf":        conTablaName(t, goregular.TTF, "Zq", "Regular"),
	}))
	if despues := rasterizar(t, pdfFuenteSimple(t, "Helvetica", "", nil), OpcionesRender{Escala: 1}); !bytes.Equal(antes, despues) {
		t.Error("una Helvetica del sistema cambia el PNG")
	}
	svg := renderizar(t, pdfFuenteSimple(t, "Zq", "", nil))
	if strings.Contains(svg, "@font-face") || strings.Contains(svg, "data:font") {
		t.Error("el SVG lleva dentro la fuente del sistema")
	}
}

// El índice lee de cada fichero solo sus nombres: encuentra cada cara de una
// colección y la fuente suelta con las tablas desalineadas, por cualquiera de
// sus nombres, y no pasa de la profundidad fijada ni lee lo que no es una
// fuente.
//
// VISTO EN ROJO (2026-12-14): sin el bucle de carasDeFichero sobre la
// colección solo se encuentra la primera cara; sin profundidadIndice, la de
// la carpeta honda; sin normalizarSfnt en abrirCaraSistema, la suelta; sin la
// familia sola del estilo normal, «AaBb».
func TestIndiceDeFuentesDelSistema(t *testing.T) {
	r := conTablaName(t, goregular.TTF, "Aa Bb", "Regular")
	i := conTablaName(t, letraQueDibuja(t, map[rune]rune{'R': 'I'}), "Aa Bb", "Bold Italic")
	honda := strings.Repeat("d/", profundidadIndice) + "honda.ttf"
	dir := carpetaConFuentes(t, map[string][]byte{
		"coleccion.ttc": desalineada(t, false, r, i),
		"suelta.ttf":    desalineada(t, true, conTablaName(t, letraQueDibuja(t, map[rune]rune{'R': 'S'}), "Suelta", "Regular")),
		honda:           conTablaName(t, goregular.TTF, "Honda", "Regular"),
		"basura.ttf":    []byte("esto no es una fuente"),
		"nota.txt":      conTablaName(t, goregular.TTF, "Nota", "Regular"),
	})
	conDirectoriosFuentes(t, dir, filepath.Join(dir, "no-existe"))
	for _, c := range []struct {
		nombre string
		dibuja rune // lo que pinta su «R»
	}{
		{"AaBb", 'R'},
		{"Aa Bb", 'R'},
		{"AaBb-Regular", 'R'},
		{"AaBb-BoldItalic", 'I'},
		{"Aa Bb,BoldItalic", 'I'},
		{"Aa Bb Bold Italic", 'I'},
		{"Suelta", 'S'},
	} {
		cara, _ := caraSistemaPara(c.nombre, false, false)
		if cara == nil {
			t.Errorf("%q no se encuentra", c.nombre)
			continue
		}
		var buf sfnt.Buffer
		gid, _ := cara.cara.GlyphIndex(&buf, 'R')
		base, _ := sfnt.Parse(goregular.TTF)
		if gid != gidDe(t, base, c.dibuja) {
			t.Errorf("%q: su R es el glifo %d, quería el de %q", c.nombre, gid, c.dibuja)
		}
	}
	for _, n := range []string{"Honda", "Nota", "Basura", ""} {
		if cara, _ := caraSistemaPara(n, false, false); cara != nil {
			t.Errorf("%q no debía encontrarse", n)
		}
	}
}

func TestClavesDeFuentes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre           string
		negrita, italica bool
		quiero           []string
	}{
		{"calibri", true, false, []string{"calibribold", "calibri", "carlitobold", "carlito"}},
		{"cambriabolditalic", true, true, []string{"cambriabolditalic", "cambriabolditalic", "caladeabolditalic", "caladeabolditalic"}},
		{"calibrilight", false, false, []string{"calibrilight", "calibrilight"}},
		{"verdana", false, true, []string{"verdanaitalic", "verdana"}},
	} {
		if got := clavesCandidatas(c.nombre, c.negrita, c.italica); !slices.Equal(got, c.quiero) {
			t.Errorf("clavesCandidatas(%q) = %q, quería %q", c.nombre, got, c.quiero)
		}
	}
	got := clavesDeTablaName(tablaName("Ab Cd", "Bold Italic"))
	if quiero := []string{"abcdbolditalic"}; !slices.Equal(got, quiero) {
		t.Errorf("claves de «Ab Cd Bold Italic» = %q, quería %q", got, quiero)
	}
	got = clavesDeTablaName(tablaName("Ab Cd", "Regular"))
	if quiero := []string{"abcd", "abcdregular"}; !slices.Equal(got, quiero) {
		t.Errorf("claves de «Ab Cd» = %q, quería %q", got, quiero)
	}
	for _, n := range []string{"Helvetica-BoldOblique", "Times-Roman", "ZapfDingbats", "Courier"} {
		if !esEstandar14(claveNombreFuente(n)) {
			t.Errorf("%s no se reconoce como estándar", n)
		}
	}
	if esEstandar14(claveNombreFuente("Helvetica-Narrow")) {
		t.Error("Helvetica-Narrow no es de las catorce")
	}
}
