// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"math"

	"golang.org/x/image/draw"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/exif"
)

const (
	// ladoFotoReducida es el lado mayor de una foto reducida, en píxeles.
	ladoFotoReducida = 2048
	// pesoFotoGrande es desde cuándo merece la pena preguntar.
	pesoFotoGrande      = 1_000_000
	calidadFotoReducida = 82
	// maxPerfilICC acota el perfil ICC reconstruido de los segmentos APP2 de un JPEG
	// ajeno: un perfil Display P3 real mide ~548 bytes.
	maxPerfilICC = 256 << 10
)

// MedidasReducidas son las de una foto para que su lado mayor no pase de 2048.
//
// Casos con la web en testdata/medidas-foto.json.
func MedidasReducidas(ancho, alto int) (nuevoAncho, nuevoAlto int) {
	mayor := max(ancho, alto)
	if mayor <= ladoFotoReducida {
		return ancho, alto
	}
	reducir := func(n int) int {
		return max(int(math.Round(float64(n)*ladoFotoReducida/float64(mayor))), 1)
	}
	return reducir(ancho), reducir(alto)
}

// topePixelesFoto es lo más que se descomprime: por encima, en un teléfono no cabe.
const topePixelesFoto = 120_000_000

// reducidas es lo que ocupaban las fotos de una tanda y lo que ocupan, y los nombres de las
// que no se han podido reducir y van enteras.
type reducidas struct {
	antes, despues int
	enteras        []string
}

// sePuedeReducir: solo las JPEG grandes.
func sePuedeReducir(nombre string, peso int64) bool {
	return peso > pesoFotoGrande && tipoPorExtension(nombre) == "image/jpeg"
}

// reducirFoto la vuelve a codificar a su medida, con la orientación aplicada. Al hacerlo se
// van los datos que llevaba dentro (dónde se hizo, con qué cámara). Si traía perfil
// Display P3, se convierte a sRGB antes de codificar sin perfil para que los colores no se
// apaguen, igual que el canvas sRGB del navegador en la web.
func reducirFoto(datos []byte) ([]byte, error) {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		return nil, err
	}
	if cfg.Width*cfg.Height > topePixelesFoto {
		return nil, errors.New("foto: demasiados píxeles")
	}
	src, err := jpeg.Decode(bytes.NewReader(datos))
	if err != nil {
		return nil, err
	}
	ancho, alto := MedidasReducidas(cfg.Width, cfg.Height)
	dst := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	if esDisplayP3(extraerICC(datos)) {
		convertirP3ASRGB(dst)
	}
	meta, _ := exif.Leer(datos) // sin EXIF, derecha
	var out bytes.Buffer
	err = jpeg.Encode(&out, enderezar(dst, meta.Orientacion), &jpeg.Options{Quality: calidadFotoReducida})
	return out.Bytes(), err
}

// extraerICC reconstruye el perfil ICC de los segmentos APP2 (`ICC_PROFILE\0`) de un JPEG.
// Ante cualquier cabecera truncada, repetida o desmesurada devuelve nil: reducir no falla
// por un perfil mal formado.
func extraerICC(datos []byte) []byte {
	if len(datos) < 4 || datos[0] != 0xFF || datos[1] != 0xD8 {
		return nil
	}
	var partes [][]byte
	totalBytes := 0
	for pos := 2; pos < len(datos); {
		marca, carga, sig, ok := siguienteSegmentoJPEG(datos, pos)
		if !ok {
			break
		}
		pos = sig
		if carga == nil {
			continue
		}
		seq, total, trozo, esICC := trozoICC(marca, carga)
		if !esICC {
			continue
		}
		if seq < 1 || total < 1 || seq > total {
			return nil
		}
		if partes == nil {
			partes = make([][]byte, total)
		} else if len(partes) != total || partes[seq-1] != nil {
			return nil
		}
		totalBytes += len(trozo)
		if totalBytes > maxPerfilICC {
			return nil
		}
		partes[seq-1] = trozo
	}
	return unirTrozosICC(partes, totalBytes)
}

func siguienteSegmentoJPEG(datos []byte, pos int) (marca byte, carga []byte, sig int, ok bool) {
	if pos >= len(datos) || datos[pos] != 0xFF {
		return 0, nil, pos, false
	}
	for pos < len(datos) && datos[pos] == 0xFF {
		pos++
	}
	if pos >= len(datos) {
		return 0, nil, pos, false
	}
	marca = datos[pos]
	pos++
	if marca == 0xDA || marca == 0xD9 { // SOS o EOI: fin de cabeceras
		return marca, nil, pos, false
	}
	if marca == 0x00 || marca == 0x01 || (marca >= 0xD0 && marca <= 0xD8) {
		return marca, nil, pos, true
	}
	if pos+2 > len(datos) {
		return marca, nil, pos, false
	}
	largo := int(binary.BigEndian.Uint16(datos[pos : pos+2]))
	if largo < 2 || pos+largo > len(datos) {
		return marca, nil, pos, false
	}
	return marca, datos[pos+2 : pos+largo], pos + largo, true
}

func trozoICC(marca byte, carga []byte) (seq, total int, trozo []byte, ok bool) {
	const firma = "ICC_PROFILE\x00"
	if marca != 0xE2 || len(carga) <= len(firma)+2 || string(carga[:len(firma)]) != firma {
		return 0, 0, nil, false
	}
	return int(carga[len(firma)]), int(carga[len(firma)+1]), carga[len(firma)+2:], true
}

func unirTrozosICC(partes [][]byte, totalBytes int) []byte {
	if len(partes) == 0 {
		return nil
	}
	out := make([]byte, 0, totalBytes)
	for _, p := range partes {
		if p == nil {
			return nil
		}
		out = append(out, p...)
	}
	return out
}

// Primarias D50 (adaptación Bradford desde D65) del perfil Display P3 estándar (Apple,
// Android, W3C CSS Color 4 / SMPTE RP 431-2 + punto blanco D65).
var primariasDisplayP3 = [3][3]float64{
	{0.5151, 0.2412, -0.0011}, // rXYZ
	{0.2920, 0.6922, 0.0419},  // gXYZ
	{0.1571, 0.0666, 0.7841},  // bXYZ
}

// esDisplayP3 comprueba si un perfil ICC es Display P3 SDR (RGB con PCS XYZ, primarias
// rXYZ/gXYZ/bXYZ de Display P3 y curva de transferencia compatible con sRGB/gamma ~2.2,
// nunca HDR PQ/HLG ni lineal).
func esDisplayP3(icc []byte) bool {
	if !cabeceraICCRGB(icc) {
		return false
	}
	n := binary.BigEndian.Uint32(icc[128:132])
	if n == 0 || n > 256 || uint64(132)+uint64(n)*12 > uint64(len(icc)) {
		return false
	}
	var primarias [3][3]float64
	var vistas [3]bool
	var tieneTRC, trcValida bool
	for i := range n {
		base := 132 + i*12
		sig := string(icc[base : base+4])
		off := binary.BigEndian.Uint32(icc[base+4 : base+8])
		tam := binary.BigEndian.Uint32(icc[base+8 : base+12])
		switch sig {
		case "rXYZ":
			primarias[0], vistas[0] = leerEtiquetaXYZ(icc, off, tam)
		case "gXYZ":
			primarias[1], vistas[1] = leerEtiquetaXYZ(icc, off, tam)
		case "bXYZ":
			primarias[2], vistas[2] = leerEtiquetaXYZ(icc, off, tam)
		case "rTRC":
			tieneTRC = true
			trcValida = esTRCSRGB(icc, off, tam)
		case "cicp":
			if cicpNoSDR(icc, off, tam) {
				return false
			}
		}
	}
	if !vistas[0] || !vistas[1] || !vistas[2] || (tieneTRC && !trcValida) {
		return false
	}
	return primariasSonDisplayP3(primarias)
}

func cabeceraICCRGB(icc []byte) bool {
	return len(icc) >= 132 && string(icc[36:40]) == "acsp" && string(icc[16:20]) == "RGB " && string(icc[20:24]) == "XYZ "
}

func cicpNoSDR(icc []byte, off, tam uint32) bool {
	if uint64(off)+12 > uint64(len(icc)) || tam < 12 || string(icc[off:off+4]) != "cicp" {
		return false
	}
	tf := icc[off+9]
	return tf == 8 || tf == 16 || tf == 18 // lineal, PQ o HLG
}

func primariasSonDisplayP3(primarias [3][3]float64) bool {
	const tol = 0.015
	for i := range 3 {
		for j := range 3 {
			if math.Abs(primarias[i][j]-primariasDisplayP3[i][j]) > tol {
				return false
			}
		}
	}
	return true
}

// s15Fixed16 decodifica un número fijo con signo ICC (complemento a dos, 16 bits
// fraccionarios) sin convertir de uint32 a int32.
func s15Fixed16(b []byte) float64 {
	u := binary.BigEndian.Uint32(b)
	if u >= 0x80000000 {
		return (float64(u) - 4294967296.0) / 65536.0
	}
	return float64(u) / 65536.0
}

func leerEtiquetaXYZ(icc []byte, off, tam uint32) ([3]float64, bool) {
	if tam < 20 || uint64(off)+uint64(tam) > uint64(len(icc)) || string(icc[off:off+4]) != "XYZ " {
		return [3]float64{}, false
	}
	var out [3]float64
	for i := range 3 {
		pos := off + 8 + uint32(i)*4
		out[i] = s15Fixed16(icc[pos : pos+4])
	}
	return out, true
}

// esTRCSRGB comprueba que la curva de transferencia sea compatible con Display P3 SDR
// (función sRGB `para`, gamma ~2.2 o tabla LUT cuyo punto medio cae cerca de 0,214).
func esTRCSRGB(icc []byte, off, tam uint32) bool {
	if tam < 12 || uint64(off)+uint64(tam) > uint64(len(icc)) {
		return false
	}
	switch string(icc[off : off+4]) {
	case "para":
		if tam < 16 {
			return false
		}
		g := s15Fixed16(icc[off+12 : off+16])
		return g >= 1.8 && g <= 2.6
	case "curv":
		count := binary.BigEndian.Uint32(icc[off+8 : off+12])
		switch count {
		case 0: // identidad (lineal 1.0)
			return false
		case 1: // gamma u8Fixed8Number
			if tam < 14 {
				return false
			}
			g := float64(binary.BigEndian.Uint16(icc[off+12:off+14])) / 256.0
			return g >= 1.8 && g <= 2.6
		default:
			if uint64(tam) < 12+uint64(count)*2 {
				return false
			}
			medio := off + 12 + (count/2)*2
			v := float64(binary.BigEndian.Uint16(icc[medio:medio+2])) / 65535.0
			return v >= 0.15 && v <= 0.30
		}
	default:
		return false
	}
}

var (
	tablaSRGBALineal = func() [256]float64 {
		var t [256]float64
		for i := range 256 {
			v := float64(i) / 255.0
			if v <= 0.04045 {
				t[i] = v / 12.92
			} else {
				t[i] = math.Pow((v+0.055)/1.055, 2.4)
			}
		}
		return t
	}()
	tablaLinealASRGB = func() [16385]uint8 {
		var t [16385]uint8
		for i := range t {
			v := float64(i) / 16384.0
			var s float64
			if v <= 0.0031308 {
				s = 12.92 * v
			} else {
				s = 1.055*math.Pow(v, 1.0/2.4) - 0.055
			}
			t[i] = uint8(math.Round(s * 255.0))
		}
		return t
	}()
)

func linealASRGB(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return tablaLinealASRGB[int(v*16384.0+0.5)]
}

// convertirP3ASRGB convierte los píxeles de `img` de Display P3 a sRGB en su sitio, usando
// la matriz lineal exacta de CSS Color 4 (`inv(M_sRGB_D65) * M_DisplayP3_D65`) y la curva
// de transferencia IEC 61966-2-1 compartida por ambos espacios.
func convertirP3ASRGB(img *image.RGBA) {
	pix := img.Pix
	for i := 0; i+3 < len(pix); i += 4 {
		lr := tablaSRGBALineal[pix[i]]
		lg := tablaSRGBALineal[pix[i+1]]
		lb := tablaSRGBALineal[pix[i+2]]
		r := 1.22494018*lr - 0.22494018*lg
		g := -0.04205695*lr + 1.04205695*lg
		b := -0.01963755*lr - 0.07863604*lg + 1.09827360*lb
		pix[i] = linealASRGB(r)
		pix[i+1] = linealASRGB(g)
		pix[i+2] = linealASRGB(b)
	}
}

// enderezar aplica la orientación EXIF: del 2 al 4 espejo y media vuelta; del 5 al 8, además,
// los lados cambiados.
func enderezar(src *image.RGBA, orientacion uint16) *image.RGBA {
	if orientacion < 2 || orientacion > 8 {
		return src
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dw, dh := w, h
	if orientacion >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := range dh {
		for x := range dw {
			sx, sy := x, y
			switch orientacion {
			case 2:
				sx = w - 1 - x
			case 3:
				sx, sy = w-1-x, h-1-y
			case 4:
				sy = h - 1 - y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, h-1-x
			case 7:
				sx, sy = w-1-y, h-1-x
			case 8:
				sx, sy = w-1-y, x
			}
			dst.SetRGBA(x, y, src.RGBAAt(sx, sy))
		}
	}
	return dst
}
