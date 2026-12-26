// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"math"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

// En Go Regular, la «I» es el glifo 44 y la «Í», el 143; la «H», el 43. Ninguno
// es compuesto y todos tienen su margen de hmtx igual al xMin de su cabecera.
const (
	gidGoI      = 44
	gidGoIAguda = 143
	gidGoH      = 43
)

// piezaPrueba es una pieza del compuesto que goConMargenes escribe en lugar de la «Í».
type piezaPrueba struct {
	gid      uint16
	banderas uint16
}

// goConMargenes devuelve Go Regular con los márgenes izquierdos de hmtx que
// diga lsb (glifo → margen) y, si hay piezas, con la «Í» convertida en un
// compuesto de ellas, todas en el origen y con la cabecera de la «I». Con
// numHM > 0, solo los numHM primeros glifos llevan avance en hmtx.
func goConMargenes(t *testing.T, numHM int, lsb map[int]int, piezas ...piezaPrueba) []byte {
	t.Helper()
	be := binary.BigEndian
	datos := bytes.Clone(goregular.TTF)
	hmtx := bytes.Clone(datosTablaSfnt(datos, "hmtx"))
	hhea := bytes.Clone(datosTablaSfnt(datos, "hhea"))
	if numHM > 0 {
		corta := bytes.Clone(hmtx[:4*numHM])
		for g := numHM; 4*g+4 <= len(hmtx); g++ {
			corta = append(corta, hmtx[4*g+2:4*g+4]...)
		}
		hmtx = corta
		be.PutUint16(hhea[34:], uint16(numHM)) //nolint:gosec // pocos glifos
	} else {
		numHM = int(be.Uint16(hhea[34:]))
	}
	for g, v := range lsb {
		off := 4*g + 2
		if g >= numHM {
			off = 4*numHM + 2*(g-numHM)
		}
		be.PutUint16(hmtx[off:], uint16(int16(v))) //nolint:gosec // márgenes de prueba
	}
	glyf := bytes.Clone(datosTablaSfnt(datos, "glyf"))
	if len(piezas) > 0 {
		ng := int(be.Uint16(datosTablaSfnt(datos, "maxp")[4:6]))
		offs, _, ok := leerOffsetsLoca(datosTablaSfnt(datos, "head"), datosTablaSfnt(datos, "loca"), ng)
		if !ok {
			t.Fatal("loca ilegible")
		}
		ini, fin := offs[gidGoIAguda], offs[gidGoIAguda+1]
		g := []byte{0xFF, 0xFF}
		g = append(g, glyf[offs[gidGoI]+2:offs[gidGoI]+10]...)
		for i, p := range piezas {
			b := p.banderas | 0x0003 // ARG_1_AND_2_ARE_WORDS y ARGS_ARE_XY_VALUES
			if i < len(piezas)-1 {
				b |= 0x0020 // MORE_COMPONENTS
			}
			g = be.AppendUint16(g, b)
			g = be.AppendUint16(g, p.gid)
			g = append(g, 0, 0, 0, 0)
		}
		if len(g) > fin-ini {
			t.Fatalf("el compuesto no cabe: %d bytes en %d", len(g), fin-ini)
		}
		copy(glyf[ini:fin], append(g, make([]byte, fin-ini-len(g))...))
	}
	for _, tb := range []struct {
		tag   string
		tabla []byte
	}{{"hmtx", hmtx}, {"hhea", hhea}, {"glyf", glyf}} {
		var ok bool
		if datos, ok = reemplazarTablaSfnt(datos, tb.tag, tb.tabla); !ok {
			t.Fatalf("reemplazar %s", tb.tag)
		}
	}
	return datos
}

// xMinGo es el xMin de la cabecera del glifo g en Go Regular.
func xMinGo(t *testing.T, g int) int {
	t.Helper()
	be := binary.BigEndian
	ng := int(be.Uint16(datosTablaSfnt(goregular.TTF, "maxp")[4:6]))
	offs, _, ok := leerOffsetsLoca(datosTablaSfnt(goregular.TTF, "head"), datosTablaSfnt(goregular.TTF, "loca"), ng)
	if !ok {
		t.Fatal("loca ilegible")
	}
	return int(int16(be.Uint16(datosTablaSfnt(goregular.TTF, "glyf")[offs[g]+2:]))) //nolint:gosec // int16 de la tabla
}

// objetosLetraGo son la fuente, su descriptor y su programa (objetos 5, 6 y
// 7) de una TrueType con solo el código `codigo`, de 400 milésimas.
func objetosLetraGo(programa []byte, codigo byte) []string {
	return []string{
		fmt.Sprintf(`<< /Type /Font /Subtype /TrueType /BaseFont /GoReg /FirstChar %d /LastChar %d `+
			`/Widths [400] /Encoding /WinAnsiEncoding /FontDescriptor 6 0 R >>`, codigo, codigo),
		`<< /Type /FontDescriptor /FontName /GoReg /Flags 32 /FontBBox [0 -200 1000 900] ` +
			`/ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80 /FontFile2 7 0 R >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa),
	}
}

// pdfConLetraGo pinta el código `codigo` a 40 puntos en x = 30 con la Go
// Regular dada incrustada; con recorte, la usa para recortar (7 Tr) y pinta el
// recorte entero.
func pdfConLetraGo(t *testing.T, programa []byte, codigo byte, recorte bool) []byte {
	t.Helper()
	contenido := fmt.Sprintf(`BT /F1 40 Tf 30 40 Td <%02X> Tj ET`, codigo)
	if recorte {
		contenido = fmt.Sprintf(`BT 7 Tr /F1 40 Tf 30 40 Td <%02X> Tj ET 0 0 100 100 re f`, codigo)
	}
	return pdfConContenido(t, contenido, `/Resources << /Font << /F1 5 0 R >> >>`, objetosLetraGo(programa, codigo)...)
}

// bordeIzquierdoDeTinta es la primera columna con algún píxel oscuro.
func bordeIzquierdoDeTinta(t *testing.T, img image.Image) int {
	t.Helper()
	b := img.Bounds()
	for x := b.Min.X; x < b.Max.X; x++ {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			if r, g, bb, _ := img.At(x, y).RGBA(); r < 0x8000 && g < 0x8000 && bb < 0x8000 {
				return x
			}
		}
	}
	t.Fatal("la página no tiene tinta")
	return 0
}

// Una TrueType cuyo margen izquierdo de hmtx no es el xMin del glifo se pinta
// con el glifo movido hasta donde dice hmtx, como en PDFium y Poppler, que lo
// leen con FreeType: en cidfont_cmap_overflow.pdf de pdf.js los doce cuadrados
// salían dos puntos a la derecha. Un compuesto se mueve por su margen y no cada
// pieza por el suyo, salvo con USE_MY_METRICS, donde manda la última pieza que
// lo lleva. Medido con sus binarios en fuentes hechas para la prueba.
func TestGlifoTrueTypeSeColocaPorHmtx(t *testing.T) {
	t.Parallel()
	xI, xH := xMinGo(t, gidGoI), xMinGo(t, gidGoH)
	const escala = 4.0
	casos := []struct {
		nombre string
		numHM  int
		lsb    map[int]int
		piezas []piezaPrueba
		codigo byte
		xMin   int // donde debe quedar el borde izquierdo, en unidades
	}{
		{"simple sin mover", 0, nil, nil, 'I', xI},
		{"simple hacia la izquierda", 0, map[int]int{gidGoI: xI - 600}, nil, 'I', xI - 600},
		{"simple hacia la derecha", 0, map[int]int{gidGoI: xI + 300}, nil, 'I', xI + 300},
		// En cidfont_cmap_overflow.pdf, numberOfHMetrics es 1 y los márgenes van
		// en la lista que sigue.
		{"tras numberOfHMetrics", 40, map[int]int{gidGoI: xI - 600}, nil, 'I', xI - 600},
		{
			"compuesto por su margen", 0,
			map[int]int{gidGoIAguda: xI + 400},
			[]piezaPrueba{{gidGoI, 0}},
			0xCD, xI + 400,
		},
		{
			"la pieza no se mueve por el suyo", 0,
			map[int]int{gidGoI: xI - 600, gidGoIAguda: xI},
			[]piezaPrueba{{gidGoI, 0}},
			0xCD, xI,
		},
		{
			"USE_MY_METRICS manda el de la pieza", 0,
			map[int]int{gidGoI: xI - 600, gidGoIAguda: xI + 900},
			[]piezaPrueba{{gidGoI, 0x0200}},
			0xCD, xI - 600,
		},
		{
			"con dos, la última", 0,
			map[int]int{gidGoI: xI - 600, gidGoIAguda: xI + 900},
			[]piezaPrueba{{gidGoI, 0x0200}, {gidGoH, 0x0200}},
			0xCD, min(xI, xH),
		},
	}
	for _, c := range casos {
		for _, recorte := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, recorte %v", c.nombre, recorte), func(t *testing.T) {
				t.Parallel()
				pdf := pdfConLetraGo(t, goConMargenes(t, c.numHM, c.lsb, c.piezas...), c.codigo, recorte)
				img, err := png.Decode(bytes.NewReader(rasterizar(t, pdf, OpcionesRender{Escala: escala})))
				if err != nil {
					t.Fatal(err)
				}
				quiero := (30 + float64(c.xMin)/2048*40) * escala
				if got := bordeIzquierdoDeTinta(t, img); math.Abs(float64(got)-quiero) > 1.5 {
					t.Errorf("la tinta empieza en x = %d; quería %.1f", got, quiero)
				}
			})
		}
	}
}

// Censurar letra a letra mira la tinta donde se pinta: la segunda «I», movida
// por hmtx 1400 unidades a la derecha, cae en la zona aunque su avance y su
// contorno sin mover no la toquen.
func TestCensurarLaLetraMovidaPorHmtx(t *testing.T) {
	t.Parallel()
	programa := goConMargenes(t, 0, map[int]int{gidGoI: xMinGo(t, gidGoI) + 1400})
	d := paginaACensurar(t, "BT /F1 40 Tf 20 100 Td (II) Tj ET", "/Font << /F1 5 0 R >>",
		objetosLetraGo(programa, 'I')...)
	// Avances: 20-36 y 36-52. La tinta movida va de 49,8 a 60,9 y de 65,8 a 76,9;
	// sin mover, de 22,4 a 33,5 y de 38,4 a 49,5.
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 70, Y1: 100, X2: 80, Y2: 130})
	tj := operandosDe(t, salida, "TJ")
	if len(tj) != 1 || tjEscrito(tj[0]) != "<49> -400" {
		t.Fatalf("TJ = %v; quería [<49> -400]", tj)
	}
}

// Una CFF dentro de una OpenType no se mueve por hmtx: ni PDFium ni Poppler lo
// hacen, y desplazamientosLSB no lee nada de ella. Tampoco la de reserva.
func TestDesplazamientosLSBSoloEnLaTrueTypeIncrustada(t *testing.T) {
	t.Parallel()
	movida := goConMargenes(t, 0, map[int]int{gidGoI: 0})
	if d := desplazamientosLSB(movida); d[gidGoI] != int32(-xMinGo(t, gidGoI)) {
		t.Fatalf("TrueType: la «I» se mueve %d; quería %d", d[gidGoI], -xMinGo(t, gidGoI))
	}
	conCFF := ensamblarSfnt(0x00010000, append(tablasDe(t, movida), entradaTablaSfnt{tag: "CFF ", datos: []byte{1, 0, 4, 1}}))
	if d := desplazamientosLSB(conCFF); d != nil {
		t.Fatalf("con CFF se mueven %d glifos; quería ninguno", len(d))
	}
	if d := desplazamientosLSB(goregular.TTF); d != nil {
		t.Fatalf("Go Regular, bien hecha, mueve %d glifos", len(d))
	}
	// Si la incrustada no se pudo leer y se pinta con la de reserva, su tabla
	// no vale para los glifos de otra.
	f := &fuentePDF{desplLSB: desplazamientosLSB(movida)}
	if d := f.desplazamientoGlifo(gidGoI); d == 0 {
		t.Fatal("la incrustada no mueve la «I»")
	}
	f.reserva = true
	if d := f.desplazamientoGlifo(gidGoI); d != 0 {
		t.Fatalf("la de reserva mueve la «I» %v unidades", d)
	}
}
