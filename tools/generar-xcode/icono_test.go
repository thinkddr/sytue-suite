// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// valorPrueba es un patrón sin estructura (los bloques no salen iguales), el mismo con
// el que se calcularon las huellas de abajo con generar.py.
func valorPrueba(x, y, k, semilla int) int {
	return x*7919 + y*104729 + k*1299709 + semilla*15485863 + x*y*31
}

// imagenPrueba pinta una imagen del tipo que image/png codifica como RGB o RGBA, de 8 o
// 16 bits, según el tipo de Go.
func imagenPrueba(tipo string, lado int) image.Image {
	r := image.Rect(0, 0, lado, lado)
	switch tipo {
	case "rgb8":
		m := image.NewRGBA(r)
		for y := range lado {
			for x := range lado {
				m.SetRGBA(x, y, color.RGBA{uint8(valorPrueba(x, y, 0, 1)), uint8(valorPrueba(x, y, 1, 1)), uint8(valorPrueba(x, y, 2, 1)), 255}) //nolint:gosec // G115: se trunca a propósito.
			}
		}
		return m
	case "rgba8":
		m := image.NewNRGBA(r)
		for y := range lado {
			for x := range lado {
				m.SetNRGBA(x, y, color.NRGBA{uint8(valorPrueba(x, y, 0, 2)), uint8(valorPrueba(x, y, 1, 2)), uint8(valorPrueba(x, y, 2, 2)), uint8(valorPrueba(x, y, 3, 2))}) //nolint:gosec // G115: se trunca a propósito.
			}
		}
		return m
	case "rgb16":
		m := image.NewRGBA64(r)
		for y := range lado {
			for x := range lado {
				m.SetRGBA64(x, y, color.RGBA64{uint16(valorPrueba(x, y, 0, 3)), uint16(valorPrueba(x, y, 1, 3)), uint16(valorPrueba(x, y, 2, 3)), 0xffff}) //nolint:gosec // G115: se trunca a propósito.
			}
		}
		return m
	default:
		m := image.NewNRGBA64(r)
		for y := range lado {
			for x := range lado {
				m.SetNRGBA64(x, y, color.NRGBA64{uint16(valorPrueba(x, y, 0, 4)), uint16(valorPrueba(x, y, 1, 4)), uint16(valorPrueba(x, y, 2, 4)), uint16(valorPrueba(x, y, 3, 4))}) //nolint:gosec // G115: se trunca a propósito.
			}
		}
		return m
	}
}

func escribirPNG(t *testing.T, img image.Image) string {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "Icon.png")
	if err := os.WriteFile(ruta, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// Las huellas son las de icono_widgets de generar.py con las mismas imágenes: la
// media, el redondeo, los bloques «stored» (el RGBA de 128² no cabe en uno) y los CRC.
func TestIconoWidgetsEsElDeGenerarPy(t *testing.T) {
	casos := []struct {
		tipo   string
		lado   int
		color  byte
		huella string
	}{
		{"rgb8", 256, 2, "2b1bdc08a71ac39ee92b27ab0c0ecba2f80de5cbd2d6ba38cd698d8e46893f8c"},
		{"rgba8", 256, 6, "e5c90f55650f57bd01fd0689d96164814ab04c74448007db0166174647124b4e"},
		{"rgb16", 384, 2, "dd82aa74613de11a4dd079914715adc304d495519251b82b41ed7ef89a1ecb51"},
		{"rgba16", 256, 6, "70b154a65c864eb10cf91f4866a3909df408b80aad62dfaf3c1cd7a287dbd3d8"},
	}
	for _, c := range casos {
		t.Run(c.tipo, func(t *testing.T) {
			ruta := escribirPNG(t, imagenPrueba(c.tipo, c.lado))
			fuente, _ := os.ReadFile(ruta) //nolint:gosec // G304: fichero de la prueba.
			if fuente[25] != c.color {
				t.Fatalf("image/png escribió el tipo de color %d, no %d", fuente[25], c.color)
			}
			icono, err := iconoWidgets(ruta)
			if err != nil {
				t.Fatal(err)
			}
			suma := sha256.Sum256(icono)
			if got := hex.EncodeToString(suma[:]); got != c.huella {
				t.Errorf("huella %s, quiero %s", got, c.huella)
			}
			// Y es un PNG válido de 128² y 8 bits del mismo tipo de color.
			img, err := png.Decode(bytes.NewReader(icono))
			if err != nil {
				t.Fatal(err)
			}
			if img.Bounds().Dx() != ladoIconoWidgets || img.Bounds().Dy() != ladoIconoWidgets || icono[24] != 8 || icono[25] != c.color {
				t.Errorf("%v, %d bits, color %d", img.Bounds(), icono[24], icono[25])
			}
		})
	}
}

// Un bloque de un solo color da ese color; el paso de 16 a 8 bits redondea.
func TestIconoWidgetsMediaYRedondeo(t *testing.T) {
	m := image.NewRGBA64(image.Rect(0, 0, 256, 256))
	for y := range 256 {
		for x := range 256 {
			v := uint16(0x8080) // 32896·255/65535 = 128
			if x >= 128 {
				v = 0x7F7F + uint16(x%2) // media de 0x7F7F y 0x7F80: redondea arriba
			}
			m.SetRGBA64(x, y, color.RGBA64{v, v, v, 0xffff})
		}
	}
	icono, err := iconoWidgets(escribirPNG(t, m))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(icono))
	if err != nil {
		t.Fatal(err)
	}
	if got := img.At(0, 0).(color.RGBA).R; got != 128 { //nolint:forcetypeassert // un PNG RGB de 8 bits es image.RGBA.
		t.Errorf("izquierda %d, quiero 128", got)
	}
	// Media de 0x7F7F y 0x7F80 en bloques de 2×2: (2·32639 + 2·32640 + 2)/4 = 32640,
	// y 32640·255/65535 = 127,0…: 127.
	if got := img.At(127, 0).(color.RGBA).R; got != 127 { //nolint:forcetypeassert // un PNG RGB de 8 bits es image.RGBA.
		t.Errorf("derecha %d, quiero 127", got)
	}
}

// cabeceraFalsa es un PNG con solo IHDR e IEND, para las validaciones que no llegan a
// decodificar.
func cabeceraFalsa(ancho, alto uint32, bits, tipo, entrelazado byte) []byte {
	var b bytes.Buffer
	b.Write(firmaPNG)
	cuerpo := binary.BigEndian.AppendUint32(nil, ancho)
	cuerpo = binary.BigEndian.AppendUint32(cuerpo, alto)
	cuerpo = append(cuerpo, bits, tipo, 0, 0, entrelazado)
	trozoPNG(&b, "IHDR", cuerpo)
	trozoPNG(&b, "IEND", nil)
	return b.Bytes()
}

func TestIconoWidgetsRechazaLoQueNoSabeReducir(t *testing.T) {
	const requisito = "el icono de los widgets sale de un PNG RGB o RGBA de 8 o 16 bits, cuadrado, sin entrelazar y de lado múltiplo de 128"
	casos := map[string]struct {
		datos []byte
		error string
	}{
		"no es PNG":      {[]byte("GIF89a"), "no es un PNG"},
		"sin IHDR":       {append(append([]byte{}, firmaPNG...), 0, 0, 0, 0, 'I', 'E', 'N', 'D', 0xAE, 0x42, 0x60, 0x82), "no tiene IHDR"},
		"paleta":         {cabeceraFalsa(256, 256, 8, 3, 0), requisito},
		"gris":           {cabeceraFalsa(256, 256, 8, 0, 0), requisito},
		"4 bits":         {cabeceraFalsa(256, 256, 4, 2, 0), requisito},
		"entrelazado":    {cabeceraFalsa(256, 256, 8, 6, 1), requisito},
		"no cuadrado":    {cabeceraFalsa(256, 128, 8, 6, 0), requisito},
		"no múltiplo":    {cabeceraFalsa(200, 200, 8, 6, 0), requisito},
		"menor que 128":  {cabeceraFalsa(64, 64, 16, 2, 0), requisito},
		"IHDR truncado":  {append(append([]byte{}, firmaPNG...), 0, 0, 0, 13, 'I', 'H', 'D', 'R', 0, 0), "no tiene IHDR"},
		"datos dañados":  {cabeceraFalsa(256, 256, 8, 6, 0), ""}, // pasa la cabecera; image/png falla
		"IHDR más corto": {append(append([]byte{}, firmaPNG...), cabeceraCorta()...), "no tiene IHDR"},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			ruta := filepath.Join(t.TempDir(), "Icon.png")
			if err := os.WriteFile(ruta, c.datos, 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := iconoWidgets(ruta)
			if err == nil || !strings.Contains(err.Error(), c.error) || !strings.HasPrefix(err.Error(), ruta) {
				t.Errorf("error %v, quiero %q", err, c.error)
			}
		})
	}
}

func cabeceraCorta() []byte {
	var b bytes.Buffer
	trozoPNG(&b, "IHDR", []byte{0, 0, 1, 0})
	return b.Bytes()
}

func TestPNGGuardadoPartaEnBloquesStored(t *testing.T) {
	crudo := make([]byte, 0xFFFF+10)
	for i := range crudo {
		crudo[i] = byte(i)
	}
	p := pngGuardado(crudo, 1, 6)
	// Firma, IHDR (8+13+4) y luego el IDAT: longitud, tipo, 78 01 y el primer bloque.
	idat := p[8+25:]
	n := binary.BigEndian.Uint32(idat)
	if string(idat[4:8]) != "IDAT" || n != uint32(2+2*5+len(crudo)+4) { //nolint:gosec // G115: tamaño de la prueba.
		t.Fatalf("IDAT de %d bytes", n)
	}
	flujo := idat[8 : 8+n]
	if !bytes.Equal(flujo[:7], []byte{0x78, 0x01, 0, 0xFF, 0xFF, 0, 0}) {
		t.Errorf("primer bloque % x", flujo[:7])
	}
	segundo := flujo[2+5+0xFFFF:]
	if !bytes.Equal(segundo[:5], []byte{1, 10, 0, 0xF5, 0xFF}) {
		t.Errorf("último bloque % x", segundo[:5])
	}
	if crc := binary.BigEndian.Uint32(idat[8+n:]); crc != crc32.ChecksumIEEE(idat[4:8+n]) {
		t.Errorf("CRC %08x", crc)
	}
	if !bytes.HasSuffix(p, []byte{0, 0, 0, 0, 'I', 'E', 'N', 'D', 0xAE, 0x42, 0x60, 0x82}) {
		t.Errorf("sin IEND: % x", p[len(p)-12:])
	}
}

// Lo que escribe ET.tostring de generar.py con la misma marca: comentarios e
// instrucciones fuera (el texto de alrededor se junta), xmlns solo en la raíz, saltos
// y tabuladores de un atributo a espacios, «&<>"» escapados y vacíos como «<x />».
func TestCapasSVGComoElementTree(t *testing.T) {
	fuente := `<?xml version="1.0"?>
<!-- marca -->
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><rect fill="#123456" width="512"
 height="512"/><!-- cuña --><path d="M0 0
	L1 1" data-x="a&amp;b&lt;&gt;&quot;'"/>
  <g transform="translate(1 2)">texto &amp; más<circle r="3"/>cola<?pi x?>junta</g>
</svg>`
	raiz, err := leerSVG([]byte(fuente))
	if err != nil {
		t.Fatal(err)
	}
	quiero := []string{
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><rect fill="#123456" width="512" height="512" /></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M0 0  L1 1" data-x="a&amp;b&lt;&gt;&quot;'" />` + "\n  </svg>",
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><g transform="translate(1 2)">texto &amp; más<circle r="3" />colajunta</g>` + "\n</svg>",
	}
	if len(raiz.hijos) != len(quiero) {
		t.Fatalf("%d hijos", len(raiz.hijos))
	}
	for i, h := range raiz.hijos {
		var b strings.Builder
		d := &nodo{espacio: espacioSVG, nombre: "svg", atributos: raiz.atributos[:1], hijos: []*nodo{h}}
		if err := escribirSVG(&b, d, true); err != nil {
			t.Fatal(err)
		}
		if b.String() != quiero[i] {
			t.Errorf("capa %d:\n%s\nquiero\n%s", i, b.String(), quiero[i])
		}
	}
}

func TestCapasSVGSoloSVG(t *testing.T) {
	for _, fuente := range []string{
		`<svg xmlns="http://www.w3.org/2000/svg"><x:a xmlns:x="urn:otro"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" xmlns:x="urn:otro"><a x:b="1"/></svg>`,
	} {
		raiz, err := leerSVG([]byte(fuente))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := capaSVG(raiz.hijos[0]); err == nil {
			t.Errorf("%s: sin error", fuente)
		}
	}
	if _, err := leerSVG([]byte("<!-- nada -->")); err == nil {
		t.Error("un SVG sin raíz no da error")
	}
}
