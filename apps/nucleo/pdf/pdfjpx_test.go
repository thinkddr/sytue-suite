// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Checks del decodificador JPEG 2000 contra un codificador real.
//
// Los ficheros de testdata/jpx los escribió OpenJPEG a partir de un patrón que
// aquí se reconstruye (patronJPX). Un JPEG 2000 sin pérdida tiene que volver a
// esos valores EXACTOS, muestra a muestra: no hay tolerancia que esconda un
// paquete leído en el orden equivocado o un contexto mal elegido, que es como
// fallaba el decodificador anterior —imágenes «casi bien», con ruido repartido—.
package pdf

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// patronJPX es el patrón de testdata/jpx/generar.py: bordes, rampas y detalle
// casi aleatorio, para que salgan todas las pasadas y los dos tipos de racha.
func patronJPX(x, y, c, prof int) int {
	v := x*7 + y*13 + c*50 + ((x*y)%17)*5 + ((x ^ y) & 31)
	if prof == 8 {
		return v & 0xFF
	}
	return (v*37 + c) & (1<<uint(prof) - 1)
}

func fixtureJPX(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "jpx", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// muestraJPX lee la muestra (x, y, c) de lo decodificado.
func muestraJPX(d *jpxDecodificada, x, y, c int) int {
	i := (y*d.ancho+x)*d.comps + c
	if d.bits == 16 {
		return int(binary.BigEndian.Uint16(d.muestras[2*i:]))
	}
	return int(d.muestras[i])
}

// comprobarJPX compara cada muestra con lo que debería ser.
func comprobarJPX(t *testing.T, d *jpxDecodificada, ancho, alto, comps int, quiero func(x, y, c int) int) {
	t.Helper()
	if d.ancho != ancho || d.alto != alto || d.comps != comps {
		t.Fatalf("salió %d×%d con %d componentes, quiero %d×%d con %d", d.ancho, d.alto, d.comps, ancho, alto, comps)
	}
	malas := 0
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			for c := 0; c < comps; c++ {
				if v, q := muestraJPX(d, x, y, c), quiero(x, y, c); v != q {
					if malas < 3 {
						t.Errorf("(%d,%d) componente %d: %d, quiero %d", x, y, c, v, q)
					}
					malas++
				}
			}
		}
	}
	if malas > 0 {
		t.Errorf("%d muestras distintas de %d", malas, ancho*alto*comps)
	}
}

func decodificarFixtureJPX(t *testing.T, datos []byte, op opcionesJPX) *jpxDecodificada {
	t.Helper()
	d, err := decodificarJPX(datos, op)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Sin pérdida, cada fichero ejercita una parte distinta del formato: tiles y
// capas, precintos con las cinco progresiones, los estilos de code-block
// (bypass, RESET, TERMALL, causal vertical, segmentación), SOP/EPH, 16 bits,
// cuatro componentes y una imagen desplazada en la rejilla con tiles de origen
// propio.
func TestJPXSinPerdidaDevuelveElOriginal(t *testing.T) {
	t.Parallel()
	casos := []struct {
		fichero                  string
		ancho, alto, comps, bits int
	}{
		{"teselas-lrcp.j2k", 37, 29, 3, 8},
		{"precintos-rlcp.j2k", 45, 33, 3, 8},
		{"precintos-rpcl.j2k", 45, 33, 3, 8},
		{"precintos-pcrl.j2k", 45, 33, 3, 8},
		{"precintos-cprl.j2k", 45, 33, 3, 8},
		{"estilos-bypass.j2k", 33, 27, 1, 8},
		{"estilos-todos.j2k", 33, 27, 1, 8},
		{"estilos-segmentacion.j2k", 33, 27, 1, 8},
		{"sop-eph.j2k", 33, 27, 3, 8},
		{"gris16.j2k", 23, 17, 1, 16},
		{"rgba.j2k", 21, 15, 4, 8},
		{"desplazada.j2k", 37, 29, 3, 8},
	}
	for _, c := range casos {
		t.Run(c.fichero, func(t *testing.T) {
			t.Parallel()
			d := decodificarFixtureJPX(t, fixtureJPX(t, c.fichero), opcionesJPX{})
			if d.bits != c.bits {
				t.Fatalf("%d bits, quiero %d", d.bits, c.bits)
			}
			comprobarJPX(t, d, c.ancho, c.alto, c.comps, func(x, y, k int) int {
				return patronJPX(x, y, k, c.bits)
			})
		})
	}
}

// Una componente submuestreada 2×2 sale a tamaño completo repitiendo cada
// muestra, contada desde el origen de la imagen.
func TestJPXSubmuestreadaSeRepite(t *testing.T) {
	t.Parallel()
	d := decodificarFixtureJPX(t, fixtureJPX(t, "submuestreo.j2k"), opcionesJPX{})
	comprobarJPX(t, d, 37, 25, 1, func(x, y, _ int) int { return patronJPX(x/2, y/2, 0, 8) })
}

// Con pérdida no hay valor exacto, pero sí una calidad: la misma que da
// OpenJPEG con el mismo fichero.
func TestJPXIrreversibleSeParece(t *testing.T) {
	t.Parallel()
	d := decodificarFixtureJPX(t, fixtureJPX(t, "irreversible.j2k"), opcionesJPX{})
	if d.ancho != 41 || d.alto != 31 || d.comps != 3 {
		t.Fatalf("salió %d×%d×%d", d.ancho, d.alto, d.comps)
	}
	var mse float64
	for y := 0; y < d.alto; y++ {
		for x := 0; x < d.ancho; x++ {
			for c := 0; c < 3; c++ {
				e := float64(muestraJPX(d, x, y, c) - patronJPX(x, y, c, 8))
				mse += e * e
			}
		}
	}
	mse /= float64(d.ancho * d.alto * 3)
	// OpenJPEG da 23,3 dB con este fichero: el patrón es casi ruido y la tasa
	// es de 3:1. Con la 9/7 mal escalada baja de 10.
	psnr := 10 * math.Log10(255*255/mse)
	if psnr < 23 {
		t.Errorf("PSNR %.1f dB (OpenJPEG da 23,3): la 9/7 no reconstruye la imagen", psnr)
	}
}

// Una imagen enorme se decodifica a menos resolución en vez de rechazarse. Lo
// que sale tiene que ser lo mismo que da OpenJPEG al reducir un nivel (su
// opción `reduce`): la LL del primer nivel, con el nivelado DC normal.
func TestJPXGrandeSeReduce(t *testing.T) {
	t.Parallel()
	d := decodificarFixtureJPX(t, fixtureJPX(t, "teselas-lrcp.j2k"), opcionesJPX{maxPixeles: 300})
	if d.ancho != 19 || d.alto != 15 || d.comps != 3 {
		t.Fatalf("salió %d×%d×%d, quiero 19×15×3", d.ancho, d.alto, d.comps)
	}
	suma := sha256.Sum256(d.muestras)
	// SHA-256 de Pillow 13 con OpenJPEG 2.5.4 y `reduce = 1` sobre el mismo fichero.
	const quiero = "bcf0ed8d5fb8fef45b78a0d31eba9bf1d8aa45fce4e26c42d27b7e864298da86"
	if got := hex.EncodeToString(suma[:]); got != quiero {
		t.Errorf("la reducción no coincide con OpenJPEG: %s", got)
	}
}

// caja escribe una caja JP2.
func caja(tipo string, cuerpo ...[]byte) []byte {
	n := 8
	for _, c := range cuerpo {
		n += len(c)
	}
	out := binary.BigEndian.AppendUint32(nil, uint32(n)) //nolint:gosec // G115: cajas de prueba de unos pocos KB
	out = append(out, tipo...)
	for _, c := range cuerpo {
		out = append(out, c...)
	}
	return out
}

// envolverJP2 mete un codestream en un contenedor JP2 con las cajas dadas
// dentro de jp2h.
func envolverJP2(cs []byte, jp2h ...[]byte) []byte {
	out := caja("jP  ", []byte{0x0D, 0x0A, 0x87, 0x0A})
	out = append(out, caja("ftyp", []byte("jp2 \x00\x00\x00\x00jp2 "))...)
	out = append(out, caja("jp2h", jp2h...)...)
	return append(out, caja("jp2c", cs)...)
}

func cajaColr(enum uint32) []byte {
	return caja("colr", binary.BigEndian.AppendUint32([]byte{1, 0, 0}, enum))
}

// La paleta del contenedor (pclr + cmap) convierte cada índice en su color.
// La tercera columna declara 4 bits y trae valores de hasta 127, como los
// ficheros reales que lo hacen: manda el valor, no la declaración.
func TestJPXPaletaDelContenedor(t *testing.T) {
	t.Parallel()
	pclr := []byte{0x01, 0x00, 3, 7, 7, 3} // 256 entradas, 3 columnas: 8, 8 y «4» bits
	for e := 0; e < 256; e++ {
		pclr = append(pclr, byte(e), byte(255-e), byte(e/2))
	}
	cmap := []byte{0, 0, 1, 0, 0, 0, 1, 1, 0, 0, 1, 2}
	jp2 := envolverJP2(fixtureJPX(t, "estilos-bypass.j2k"), cajaColr(16), caja("pclr", pclr), caja("cmap", cmap))

	d := decodificarFixtureJPX(t, jp2, opcionesJPX{})
	comprobarJPX(t, d, 33, 27, 3, func(x, y, c int) int {
		v := patronJPX(x, y, 0, 8)
		return [3]int{v, 255 - v, v / 2}[c]
	})

	// Con /ColorSpace /Indexed en el PDF, lo que vale es el índice: la paleta
	// del PDF ya dice qué color es.
	d = decodificarFixtureJPX(t, jp2, opcionesJPX{indices: true, color: 1})
	comprobarJPX(t, d, 33, 27, 1, func(x, y, _ int) int { return patronJPX(x, y, 0, 8) })
}

// cdef dice qué canal es opacidad y a qué color va cada uno. Aquí los de color
// van al revés (el canal 0 es el azul) y el cuarto es alfa.
func TestJPXCanalesDelContenedor(t *testing.T) {
	t.Parallel()
	cdef := []byte{0, 4}
	for _, d := range [][3]uint16{{0, 0, 3}, {1, 0, 2}, {2, 0, 1}, {3, 1, 0}} {
		for _, v := range d {
			cdef = binary.BigEndian.AppendUint16(cdef, v)
		}
	}
	jp2 := envolverJP2(fixtureJPX(t, "rgba.j2k"), cajaColr(16), caja("cdef", cdef))

	d := decodificarFixtureJPX(t, jp2, opcionesJPX{alfa: true})
	comprobarJPX(t, d, 21, 15, 3, func(x, y, c int) int { return patronJPX(x, y, 2-c, 8) })
	if len(d.alfa) != 21*15 {
		t.Fatalf("alfa de %d bytes", len(d.alfa))
	}
	for i, a := range d.alfa {
		if q := patronJPX(i%21, i/21, 3, 8); int(a) != q {
			t.Fatalf("alfa del píxel %d: %d, quiero %d", i, a, q)
		}
	}
	// Sin /SMaskInData la opacidad no se pide y no se usa.
	if d = decodificarFixtureJPX(t, jp2, opcionesJPX{}); d.alfa != nil || d.comps != 3 {
		t.Errorf("sin pedirla salió alfa (%v) o %d componentes", d.alfa != nil, d.comps)
	}

	// Sin cdef, cuatro canales en sRGB son RGB y opacidad.
	d = decodificarFixtureJPX(t, envolverJP2(fixtureJPX(t, "rgba.j2k"), cajaColr(16)), opcionesJPX{alfa: true})
	comprobarJPX(t, d, 21, 15, 3, func(x, y, c int) int { return patronJPX(x, y, c, 8) })
	if d.alfa == nil {
		t.Error("el cuarto canal de un sRGB no salió como opacidad")
	}
}

// Un codestream sin espacio declarado con tres componentes y la croma
// submuestreada es YCbCr: así lo deducen OpenJPEG y los visores.
func TestJPXCromaSubmuestreadaEsYCC(t *testing.T) {
	t.Parallel()
	canales := []canalJPX{{}, {}, {}}
	sub := &imagenJPX{comps: []componenteJPX{{dx: 1, dy: 1}, {dx: 2, dy: 2}, {dx: 2, dy: 2}}}
	if !sub.esSYCC(canales) {
		t.Error("tres componentes con la croma a 2×2 no se tomaron como sYCC")
	}
	if (&imagenJPX{comps: []componenteJPX{{dx: 1, dy: 1}, {dx: 1, dy: 1}, {dx: 1, dy: 1}}}).esSYCC(canales) {
		t.Error("tres componentes completas se tomaron como sYCC")
	}
	sub.jp2 = &cajasJP2{espacio: 16}
	if sub.esSYCC(canales) {
		t.Error("una caja colr sRGB no manda sobre la deducción")
	}
}

// tramoPaquete es un paquete del codestream: SOP en [ini, cab0), cabecera (con
// su EPH) en [cab0, cab1) y cuerpo en [cab1, fin).
type tramoPaquete struct {
	capa, r, c, p        int
	ini, cab0, cab1, fin int
}

// trocearPaquetes recorre los paquetes de un tile y apunta dónde está cada uno.
func trocearPaquetes(t *testing.T, img *imagenJPX, tile int, pocs []cambioProgresion) []tramoPaquete {
	t.Helper()
	td, err := img.nuevoTileDec(tile, 0)
	if err != nil {
		t.Fatal(err)
	}
	if pocs != nil {
		td.pocs = pocs
	}
	l := nuevoLectorBitsJPX(td.tile.datos)
	var out []tramoPaquete
	td.recorrer(func(capa, r, c, p int) bool {
		tp := tramoPaquete{capa: capa, r: r, c: c, p: p, ini: l.pos}
		td.saltarSOP(l)
		tp.cab0 = l.pos
		trozos, ok := td.leerCabeceraPaquete(l, td.tcs[c], r, p, capa)
		if !ok {
			t.Fatalf("paquete %v ilegible", tp)
		}
		tp.cab1 = l.pos
		if !leerCuerpos(l, trozos) {
			t.Fatalf("cuerpo del paquete %v truncado", tp)
		}
		tp.fin = l.pos
		out = append(out, tp)
		return true
	})
	if l.pos != len(td.tile.datos) {
		t.Fatalf("tile %d: sobran %d bytes tras el último paquete", tile, len(td.tile.datos)-l.pos)
	}
	return out
}

// marcador escribe un segmento de marcador con su longitud.
func marcador(m uint16, cuerpo []byte) []byte {
	out := binary.BigEndian.AppendUint16(nil, m)
	out = binary.BigEndian.AppendUint16(out, uint16(len(cuerpo)+2)) //nolint:gosec // G115: segmentos de prueba de menos de 64 KB
	return append(out, cuerpo...)
}

// tilePart escribe SOT + marcadores + SOD + datos.
func tilePart(tile int, marcadores, datos []byte) []byte {
	sot := binary.BigEndian.AppendUint16(nil, uint16(tile))                           //nolint:gosec // G115: índice de tile de prueba
	sot = binary.BigEndian.AppendUint32(sot, uint32(12+len(marcadores)+2+len(datos))) //nolint:gosec // G115: tile-parts de prueba de unos pocos KB
	sot = append(sot, 0, 1)
	out := marcador(jpxSOT, sot)
	out = append(out, marcadores...)
	out = binary.BigEndian.AppendUint16(out, jpxSOD)
	return append(out, datos...)
}

// cabeceraPrincipal devuelve el codestream hasta el primer SOT.
func cabeceraPrincipal(t *testing.T, cs []byte) []byte {
	t.Helper()
	for i := 2; i+4 <= len(cs); {
		if binary.BigEndian.Uint16(cs[i:]) == jpxSOT {
			return cs[:i]
		}
		i += 2 + int(binary.BigEndian.Uint16(cs[i+2:]))
	}
	t.Fatal("sin SOT")
	return nil
}

// Las cabeceras de paquete pueden ir aparte del cuerpo: todas en la cabecera
// principal (PPM, troceadas por tile-part) o en la de cada tile-part (PPT). Se
// rehace el mismo fichero de las dos maneras y tiene que decodificarse igual.
func TestJPXCabecerasDePaqueteAparte(t *testing.T) {
	t.Parallel()
	casos := []struct {
		fichero            string
		ancho, alto, comps int
	}{
		{"teselas-lrcp.j2k", 37, 29, 3},
		{"sop-eph.j2k", 33, 27, 3},
	}
	for _, c := range casos {
		cs := fixtureJPX(t, c.fichero)
		img, err := LeerCabecerasJPX(cs)
		if err != nil {
			t.Fatal(err)
		}
		principal := cabeceraPrincipal(t, cs)
		var ppm, conPPM, conPPT []byte
		for k := range img.tiles {
			datos := img.tiles[k].datos
			var cabs, cuerpos []byte
			for _, tp := range trocearPaquetes(t, img, k, nil) {
				cabs = append(cabs, datos[tp.cab0:tp.cab1]...)
				cuerpos = append(cuerpos, datos[tp.ini:tp.cab0]...)
				cuerpos = append(cuerpos, datos[tp.cab1:tp.fin]...)
			}
			ppm = binary.BigEndian.AppendUint32(ppm, uint32(len(cabs))) //nolint:gosec // G115: cabeceras de prueba
			ppm = append(ppm, cabs...)
			conPPM = append(conPPM, tilePart(k, nil, cuerpos)...)
			// El PPT se parte en dos marcadores y se escriben AL REVÉS: lo que
			// ordena es Zppt, no el orden de aparición.
			mitad := len(cabs) / 2
			ppt := append(marcador(jpxPPT, append([]byte{1}, cabs[mitad:]...)),
				marcador(jpxPPT, append([]byte{0}, cabs[:mitad]...))...)
			conPPT = append(conPPT, tilePart(k, ppt, cuerpos)...)
		}
		fin := binary.BigEndian.AppendUint16(nil, jpxEOC)
		variantes := map[string][]byte{
			"PPM": append(append(append(append([]byte{}, principal...), marcador(jpxPPM, append([]byte{0}, ppm...))...), conPPM...), fin...),
			"PPT": append(append(append([]byte{}, principal...), conPPT...), fin...),
		}
		for nombre, v := range variantes {
			t.Run(c.fichero+"/"+nombre, func(t *testing.T) {
				d := decodificarFixtureJPX(t, v, opcionesJPX{})
				comprobarJPX(t, d, c.ancho, c.alto, c.comps, func(x, y, k int) int { return patronJPX(x, y, k, 8) })
			})
		}
	}
}

// POC cambia el orden de los paquetes a mitad del tile. El primer tramo (CPRL,
// solo la capa 0 y las dos resoluciones bajas) se come paquetes que el segundo
// (LRCP, todo) vuelve a recorrer y tiene que SALTARSE: leerlos dos veces
// desplaza todo lo que viene detrás.
func TestJPXCambiosDeProgresion(t *testing.T) {
	t.Parallel()
	cs := fixtureJPX(t, "precintos-rlcp.j2k")
	img, err := LeerCabecerasJPX(cs)
	if err != nil {
		t.Fatal(err)
	}
	datos := img.tiles[0].datos
	porClave := map[[4]int][]byte{}
	for _, tp := range trocearPaquetes(t, img, 0, nil) {
		porClave[[4]int{tp.capa, tp.r, tp.c, tp.p}] = datos[tp.ini:tp.fin]
	}
	pocs := []cambioProgresion{
		{rs: 0, cs: 0, lye: 1, re: 2, ce: 3, orden: 4},
		{rs: 0, cs: 0, lye: 2, re: 4, ce: 3, orden: 0},
	}
	// El orden nuevo lo dice el mismo recorrido; lo que se comprueba es que el
	// decodificador lo lee del marcador y que no pierde ni repite paquetes.
	img2, err := LeerCabecerasJPX(cs)
	if err != nil {
		t.Fatal(err)
	}
	td, err := img2.nuevoTileDec(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	td.pocs = pocs
	var cuerpo []byte
	vistos := 0
	td.recorrer(func(capa, r, c, p int) bool {
		cuerpo = append(cuerpo, porClave[[4]int{capa, r, c, p}]...)
		vistos++
		return true
	})
	if vistos != len(porClave) {
		t.Fatalf("el recorrido con POC dio %d paquetes y hay %d", vistos, len(porClave))
	}
	var poc []byte
	for _, p := range pocs {
		poc = append(poc, byte(p.rs), byte(p.cs))
		poc = binary.BigEndian.AppendUint16(poc, uint16(p.lye)) //nolint:gosec // G115: capas de prueba
		poc = append(poc, byte(p.re), byte(p.ce), byte(p.orden))
	}
	v := append(append([]byte{}, cabeceraPrincipal(t, cs)...), marcador(jpxPOC, poc)...)
	v = append(v, tilePart(0, nil, cuerpo)...)
	v = binary.BigEndian.AppendUint16(v, jpxEOC)
	d := decodificarFixtureJPX(t, v, opcionesJPX{})
	comprobarJPX(t, d, 45, 33, 3, func(x, y, k int) int { return patronJPX(x, y, k, 8) })
}

// Un codestream cortado a mitad se pinta con lo que llegó, sin error: es como
// abren los visores un escaneo truncado.
func TestJPXTruncadoSePintaConLoQueHay(t *testing.T) {
	t.Parallel()
	cs := fixtureJPX(t, "teselas-lrcp.j2k")
	d, err := decodificarJPX(cs[:len(cs)*2/3], opcionesJPX{})
	if err != nil {
		t.Fatalf("truncado: %v", err)
	}
	if d.ancho != 37 || d.alto != 29 {
		t.Errorf("salió %d×%d", d.ancho, d.alto)
	}
	// El primer tile llegó entero.
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			if v, q := muestraJPX(d, x, y, 0), patronJPX(x, y, 0, 8); v != q {
				t.Fatalf("(%d,%d) del primer tile: %d, quiero %d", x, y, v, q)
			}
		}
	}
}

// Un JPEG 2000 con el color y la opacidad dentro del JP2 (/SMaskInData, sin
// /ColorSpace en el diccionario) se censura en color y sin perder la silueta:
// la imagen nueva lleva el alfa en una /SMask, con la zona opaca.
func TestJPXConAlfaSeCensuraEnColorYConSuSilueta(t *testing.T) {
	t.Parallel()
	jp2 := envolverJP2(fixtureJPX(t, "rgba.j2k"), cajaColr(16))
	img := flujoPDF(`/Type /XObject /Subtype /Image /Width 21 /Height 15 /SMaskInData 1 /Filter /JPXDecode`, jp2)
	orig := pdfDe200(t, "q 80 0 0 80 20 100 cm /Im0 Do Q\n", recursosConImagen, "", img)
	out := redactarOK(t, orig, zonaDeNueve)
	var alfa, rgb []byte
	for _, im := range imagenesDelFichero(t, out) {
		switch cs, _ := im.dict["ColorSpace"].(pdfName); cs {
		case "DeviceGray":
			alfa = im.datos
		case "DeviceRGB":
			rgb = im.datos
		}
	}
	if len(rgb) != 21*15*3 {
		t.Fatalf("la imagen censurada no salió en RGB (%d bytes de color)", len(rgb))
	}
	if len(alfa) != 21*15 {
		t.Fatalf("la imagen censurada no lleva la opacidad (%d bytes)", len(alfa))
	}
	for c := 0; c < 3; c++ {
		if v, q := int(rgb[(14*21+20)*3+c]), patronJPX(20, 14, c, 8); v != q {
			t.Errorf("componente %d de (20,14), fuera de la zona: %d, quiero %d", c, v, q)
		}
	}
	// La zona (20-50 × 150-180) cae en las columnas 0-7 y las filas 0-5 de la
	// imagen; se miran solo las que quedan claramente dentro o fuera.
	for y := 0; y < 15; y++ {
		for x := 0; x < 21; x++ {
			a := int(alfa[y*21+x])
			switch {
			case x <= 6 && y <= 4:
				if a != 255 {
					t.Errorf("(%d,%d) en la zona: opacidad %d, quiero 255", x, y, a)
				}
			case x >= 9 || y >= 7:
				if q := patronJPX(x, y, 3, 8); a != q {
					t.Errorf("(%d,%d) fuera de la zona: opacidad %d, quiero %d", x, y, a, q)
				}
			}
		}
	}
}

// Un trozo de tile puede llevar un solo byte de datos, el de un paquete vacío: se tomaba por el
// final de la cabecera y su SOD quedaba dentro como si fuera imagen. Los degradados de Adobe van
// así, un trozo por resolución, y salían moteados (test_2904.pdf de PyMuPDF).
func TestJPXTrozosDeUnByte(t *testing.T) {
	t.Parallel()
	b := fixtureJPX(t, "estilos-bypass.j2k") // un solo tile
	sot := bytes.Index(b, []byte{0xFF, 0x90, 0, 10})
	sod := sot + 12 + bytes.Index(b[sot+12:], []byte{0xFF, 0x93})
	datos := bytes.TrimSuffix(b[sod+2:], []byte{0xFF, 0xD9})
	roto := bytes.Clone(b[:sot])
	for i, d := range datos {
		cabecera := []byte(nil)
		if i == 0 {
			cabecera = b[sot+12 : sod]
		}
		roto = append(roto, 0xFF, 0x90, 0, 10, 0, 0)
		roto = binary.BigEndian.AppendUint32(roto, uint32(12+len(cabecera)+3)) //nolint:gosec // unos pocos bytes
		roto = append(append(roto, 0, 0), cabecera...)
		roto = append(roto, 0xFF, 0x93, d)
	}
	d := decodificarFixtureJPX(t, append(roto, 0xFF, 0xD9), opcionesJPX{})
	comprobarJPX(t, d, 33, 27, 1, func(x, y, k int) int { return patronJPX(x, y, k, 8) })
}
