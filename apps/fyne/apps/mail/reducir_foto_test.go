// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"testing"
)

// perfilICC construye un perfil ICC mínimo válido con las primarias XYZ dadas, curva
// opcional `para` (sRGB g=2.4) o lineal (`curv` count=0), y una etiqueta `cicp` opcional.
func perfilICC(rXYZ, gXYZ, bXYZ [3]float64, lineal bool, cicpTransfer byte) []byte {
	type tag struct {
		sig  string
		data []byte
	}
	xyz := func(v [3]float64) []byte {
		b := make([]byte, 20)
		copy(b[0:4], "XYZ ")
		for i := range 3 {
			binary.BigEndian.PutUint32(b[8+i*4:12+i*4], uint32(int32(math.Round(v[i]*65536.0))))
		}
		return b
	}
	var trc []byte
	if lineal {
		trc = make([]byte, 12)
		copy(trc[0:4], "curv") // count=0 -> identidad lineal 1.0
	} else {
		// parametricCurveType función 3 (sRGB: g=2.4)
		trc = make([]byte, 32)
		copy(trc[0:4], "para")
		binary.BigEndian.PutUint16(trc[8:10], 3)
		binary.BigEndian.PutUint32(trc[12:16], uint32(int32(math.Round(2.4*65536.0))))
	}
	tags := []tag{
		{"rXYZ", xyz(rXYZ)},
		{"gXYZ", xyz(gXYZ)},
		{"bXYZ", xyz(bXYZ)},
		{"rTRC", trc},
	}
	if cicpTransfer != 0 {
		c := make([]byte, 12)
		copy(c[0:4], "cicp")
		c[8] = 12 // Display P3 primaries
		c[9] = cicpTransfer
		tags = append(tags, tag{"cicp", c})
	}
	headLen := 132 + len(tags)*12
	var body bytes.Buffer
	header := make([]byte, headLen)
	copy(header[16:20], "RGB ")
	copy(header[20:24], "XYZ ")
	copy(header[36:40], "acsp")
	binary.BigEndian.PutUint32(header[128:132], uint32(len(tags)))
	for i, tg := range tags {
		off := headLen + body.Len()
		base := 132 + i*12
		copy(header[base:base+4], tg.sig)
		binary.BigEndian.PutUint32(header[base+4:base+8], uint32(off))
		binary.BigEndian.PutUint32(header[base+8:base+12], uint32(len(tg.data)))
		body.Write(tg.data)
		for body.Len()%4 != 0 {
			body.WriteByte(0)
		}
	}
	out := make([]byte, headLen+body.Len())
	copy(out, header)
	copy(out[headLen:], body.Bytes())
	binary.BigEndian.PutUint32(out[0:4], uint32(len(out)))
	return out
}

// jpegConICC inyecta `icc` (partido en `trozos` segmentos APP2) justo tras el SOI de un JPEG.
func jpegConICC(t *testing.T, img image.Image, icc []byte, trozos int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 98}); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	if len(icc) == 0 {
		return raw
	}
	var out bytes.Buffer
	out.Write(raw[:2]) // SOI
	if trozos < 1 {
		trozos = 1
	}
	paso := (len(icc) + trozos - 1) / trozos
	for i := range trozos {
		ini := i * paso
		fin := min(ini+paso, len(icc))
		var seg bytes.Buffer
		seg.WriteString("ICC_PROFILE\x00")
		seg.WriteByte(byte(i + 1))
		seg.WriteByte(byte(trozos))
		seg.Write(icc[ini:fin])
		out.Write([]byte{0xFF, 0xE2})
		var lenBuf [2]byte
		binary.BigEndian.PutUint16(lenBuf[:], uint16(seg.Len()+2))
		out.Write(lenBuf[:])
		out.Write(seg.Bytes())
	}
	out.Write(raw[2:])
	return out.Bytes()
}

func imagenUniforme(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// TestReducirFotoConvierteDisplayP3ASRGB vigila que una foto Display P3 reducida en Mail
// nativo no salga apagada al quitar el perfil ICC: el rojo sRGB (255, 0, 0) codificado en
// Display P3 como (234, 51, 35) vuelve a rojo sRGB puro; una foto sRGB o sin perfil no se
// altera; y un perfil partido en varios segmentos APP2 se recompone entero.
func TestReducirFotoConvierteDisplayP3ASRGB(t *testing.T) {
	// Rojo sRGB (255, 0, 0) expresado en Display P3 8 bits ≈ (234, 51, 35).
	rojoP3 := color.RGBA{R: 234, G: 51, B: 35, A: 255}
	p3ICC := perfilICC(
		[3]float64{0.515121, 0.241196, -0.001053},
		[3]float64{0.291977, 0.692245, 0.041885},
		[3]float64{0.157104, 0.066574, 0.784073},
		false, 0,
	)
	srgbICC := perfilICC(
		[3]float64{0.436066, 0.222488, 0.013916},
		[3]float64{0.385147, 0.716873, 0.097076},
		[3]float64{0.143066, 0.060608, 0.714096},
		false, 0,
	)

	// 1. Display P3 (también partido en 3 segmentos APP2): convierte a rojo sRGB puro.
	entradaP3 := jpegConICC(t, imagenUniforme(64, 64, rojoP3), p3ICC, 3)
	if !esDisplayP3(extraerICC(entradaP3)) {
		t.Fatal("no se reconoció el perfil Display P3 partido en varios segmentos APP2")
	}
	salidaP3, err := reducirFoto(entradaP3)
	if err != nil {
		t.Fatal(err)
	}
	if extraerICC(salidaP3) != nil {
		t.Error("la foto reducida debe salir en sRGB sin perfil ICC")
	}
	decP3, err := jpeg.Decode(bytes.NewReader(salidaP3))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := decP3.At(32, 32).RGBA()
	r8, g8, b8 := uint8(r>>8), uint8(g>>8), uint8(b>>8)
	if r8 < 248 || g8 > 10 || b8 > 10 {
		t.Fatalf("Display P3 -> sRGB esperaba rojo puro ~(255,0,0), tengo (%d,%d,%d)", r8, g8, b8)
	}

	// 2. Foto sRGB con perfil ICC: NO se reconvierte (conserva sus valores).
	entradaSRGB := jpegConICC(t, imagenUniforme(64, 64, rojoP3), srgbICC, 1)
	if esDisplayP3(extraerICC(entradaSRGB)) {
		t.Fatal("un perfil sRGB se confundió con Display P3")
	}
	salidaSRGB, err := reducirFoto(entradaSRGB)
	if err != nil {
		t.Fatal(err)
	}
	decSRGB, err := jpeg.Decode(bytes.NewReader(salidaSRGB))
	if err != nil {
		t.Fatal(err)
	}
	rs, gs, bs, _ := decSRGB.At(32, 32).RGBA()
	if uint8(rs>>8) > 242 || uint8(gs>>8) < 42 {
		t.Fatalf("foto sRGB alterada indebidamente: (%d,%d,%d)", rs>>8, gs>>8, bs>>8)
	}

	// 3. Perfiles no SDR (lineal o HDR PQ/HLG) y cabeceras truncadas no se convierten ni fallan.
	p3Lineal := perfilICC(primariasDisplayP3[0], primariasDisplayP3[1], primariasDisplayP3[2], true, 0)
	p3PQ := perfilICC(primariasDisplayP3[0], primariasDisplayP3[1], primariasDisplayP3[2], false, 16)
	if esDisplayP3(p3Lineal) || esDisplayP3(p3PQ) {
		t.Error("un perfil Display P3 lineal o HDR PQ no debe tratarse como Display P3 SDR")
	}
	if extraerICC([]byte{0xFF, 0xD8, 0xFF, 0xE2, 0x00, 0x10, 'I', 'C'}) != nil {
		t.Error("un segmento APP2 truncado devolvió perfil")
	}

	// 4. Grises neutros y saturación fuera de gama sRGB (sin desbordes ni derivas).
	cuadro := image.NewRGBA(image.Rect(0, 0, 4, 1))
	cuadro.SetRGBA(0, 0, color.RGBA{R: 0, G: 0, B: 0, A: 255})
	cuadro.SetRGBA(1, 0, color.RGBA{R: 128, G: 128, B: 128, A: 255})
	cuadro.SetRGBA(2, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	cuadro.SetRGBA(3, 0, color.RGBA{R: 0, G: 255, B: 0, A: 255}) // verde P3 fuera de sRGB
	convertirP3ASRGB(cuadro)
	if got := cuadro.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Errorf("negro cambió: %+v", got)
	}
	if got := cuadro.RGBAAt(1, 0); got.R != 128 || got.G != 128 || got.B != 128 {
		t.Errorf("gris neutro derivó: %+v", got)
	}
	if got := cuadro.RGBAAt(2, 0); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Errorf("blanco cambió: %+v", got)
	}
	if got := cuadro.RGBAAt(3, 0); got.R != 0 || got.G != 255 || got.B != 0 {
		t.Errorf("verde P3 fuera de gama no recortó limpio: %+v", got)
	}
}
