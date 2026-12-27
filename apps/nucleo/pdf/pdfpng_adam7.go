// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"cmp"
	"compress/flate"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"io"
	"math"
)

/*
Codificador PNG entrelazado Adam7 (ISO/IEC 15948 §8.2) sin dependencias externas.

`image/png` de la biblioteca estándar decodifica PNG entrelazados, pero solo codifica sin
entrelazar (interlace method 0). Aquí se recorre `tira` UNA sola vez de arriba abajo (para no
romper su ventana deslizante de bandas ni recomputar el tramado de Floyd-Steinberg): la pasada 1
entra directa al flujo zlib de IDAT y las pasadas 2..7 se comprimen al vuelo en búferes temporales
y se vuelcan en orden al terminar el barrido.
*/

const (
	firmaPNG        = "\x89PNG\r\n\x1a\n"
	tamanoTrozoIDAT = 64 << 10
)

type pasoAdam7 struct{ x0, y0, dx, dy int }

var pasosAdam7 = [7]pasoAdam7{
	{0, 0, 8, 8},
	{4, 0, 8, 8},
	{0, 4, 4, 8},
	{2, 0, 4, 4},
	{0, 2, 2, 4},
	{1, 0, 2, 2},
	{0, 1, 1, 2},
}

func medidaDePaso(total, inicio, paso int) int {
	if total <= inicio {
		return 0
	}
	return (total - inicio + paso - 1) / paso
}

// codificarPNGEntrelazado escribe la tira como PNG Adam7 (interlace method = 1), con su trozo
// pHYs de resolución en el mismo sitio que el PNG sin entrelazar.
func (s *salidaDeImagenes) codificarPNGEntrelazado(t *tira) ([]byte, error) {
	w := &escritorPNG{}
	w.b.WriteString(firmaPNG)

	bitDepth, colorType := formatoColorPNG(t.color)
	var ihdr [13]byte
	binary.BigEndian.PutUint32(ihdr[0:4], uint32(max(t.ancho, 0))) //nolint:gosec // G115: t.ancho está acotado a maxLadoDeImagen
	binary.BigEndian.PutUint32(ihdr[4:8], uint32(max(t.alto, 0)))  //nolint:gosec // G115: t.alto está acotado a maxLadoDeImagen
	ihdr[8] = bitDepth
	ihdr[9] = colorType
	ihdr[10] = 0 // compresión deflate
	ihdr[11] = 0 // filtro adaptativo
	ihdr[12] = 1 // entrelazado Adam7
	if err := w.escribirTrozo("IHDR", ihdr[:]); err != nil {
		return nil, err
	}

	var phys [9]byte
	porMetro := uint32(math.Round(t.ppp / 0.0254))
	binary.BigEndian.PutUint32(phys[0:4], porMetro)
	binary.BigEndian.PutUint32(phys[4:8], porMetro)
	phys[8] = 1
	if err := w.escribirTrozo("pHYs", phys[:]); err != nil {
		return nil, err
	}

	if t.color == tiraEnTinta {
		if err := w.escribirTrozo("PLTE", []byte{0, 0, 0, 255, 255, 255}); err != nil {
			return nil, err
		}
	}

	if err := escribirDatosAdam7(w, t); err != nil {
		return nil, cmp.Or(t.err, err)
	}
	if err := w.escribirTrozo("IEND", nil); err != nil {
		return nil, cmp.Or(t.err, err)
	}
	return w.b.Bytes(), t.err
}

func formatoColorPNG(c colorDeImagen) (bitDepth, colorType byte) {
	switch c {
	case tiraEnGrises:
		return 8, 0
	case tiraEnTinta:
		return 1, 3
	default:
		return 8, 2
	}
}

func escribirDatosAdam7(w *escritorPNG, t *tira) error {
	idat := &escritorIDAT{w: w}
	zw, err := zlib.NewWriterLevel(idat, zlib.BestSpeed)
	if err != nil {
		return err
	}

	var (
		anchoPaso [7]int
		altoPaso  [7]int
		activo    [7]bool
		bufs      [7]bytes.Buffer
		flates    [7]*flate.Writer
		destinos  [7]io.Writer
	)
	for i, p := range pasosAdam7 {
		pw := medidaDePaso(t.ancho, p.x0, p.dx)
		ph := medidaDePaso(t.alto, p.y0, p.dy)
		if pw == 0 || ph == 0 {
			continue
		}
		anchoPaso[i], altoPaso[i], activo[i] = pw, ph, true
		if i == 0 {
			destinos[0] = zw
			continue
		}
		fw, ferr := flate.NewWriter(&bufs[i], flate.BestSpeed)
		if ferr != nil {
			return ferr
		}
		flates[i], destinos[i] = fw, fw
	}

	scan := make([]byte, largoLineaPNG(t.color, t.ancho))
	for y := range t.alto {
		fila := t.fila(y)
		if t.err != nil {
			return t.err
		}
		for i, p := range pasosAdam7 {
			if !activo[i] || y < p.y0 || (y-p.y0)%p.dy != 0 {
				continue
			}
			n := filtrarLineaAdam7(scan, fila, t.color, p.x0, p.dx, anchoPaso[i])
			if _, err := destinos[i].Write(scan[:n]); err != nil {
				return err
			}
		}
	}

	for i := 1; i < len(pasosAdam7); i++ {
		if !activo[i] {
			continue
		}
		if err := flates[i].Close(); err != nil {
			return err
		}
		esperados := int64(altoPaso[i]) * int64(largoLineaPNG(t.color, anchoPaso[i]))
		r := flate.NewReader(&bufs[i])
		_, copyErr := io.CopyN(zw, r, esperados)
		closeErr := r.Close()
		bufs[i] = bytes.Buffer{}
		if err := cmp.Or(copyErr, closeErr); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return idat.vaciar()
}

func largoLineaPNG(c colorDeImagen, ancho int) int {
	switch c {
	case tiraEnColor:
		return 1 + 3*ancho
	case tiraEnGrises:
		return 1 + ancho
	default:
		return 1 + (ancho+7)/8
	}
}

// filtrarLineaAdam7 extrae una fila de la pasada Adam7 y aplica filtro Sub (8 bits) o None (1 bit).
func filtrarLineaAdam7(dst, fila []byte, c colorDeImagen, x0, dx, passW int) int {
	switch c {
	case tiraEnColor:
		dst[0] = 1 // filtro Sub (bpp = 3)
		var pr, pg, pb byte
		for px := range passW {
			off := 4 * (x0 + px*dx)
			r, g, b := fila[off], fila[off+1], fila[off+2]
			dst[1+3*px] = r - pr
			dst[2+3*px] = g - pg
			dst[3+3*px] = b - pb
			pr, pg, pb = r, g, b
		}
		return 1 + 3*passW
	case tiraEnGrises:
		dst[0] = 1 // filtro Sub (bpp = 1)
		var prev byte
		for px := range passW {
			v := fila[x0+px*dx]
			dst[1+px] = v - prev
			prev = v
		}
		return 1 + passW
	default:
		dst[0] = 0 // filtro None (1 bit por píxel)
		nBytes := (passW + 7) / 8
		clear(dst[1 : 1+nBytes])
		for px := range passW {
			if fila[x0+px*dx]&1 != 0 {
				dst[1+px/8] |= 1 << (7 - uint(px&7))
			}
		}
		return 1 + nBytes
	}
}

type escritorPNG struct {
	b bytes.Buffer
}

func (w *escritorPNG) escribirTrozo(tipo string, datos []byte) error {
	if w.b.Len()+12+len(datos) > maxBytesDeImagenes {
		return ErrImagenesDeMas
	}
	var cabecera [8]byte
	binary.BigEndian.PutUint32(cabecera[0:4], uint32(len(datos))) //nolint:gosec // G115: acotado por maxBytesDeImagenes
	copy(cabecera[4:8], tipo)
	w.b.Write(cabecera[:])
	w.b.Write(datos)
	crc := crc32.NewIEEE()
	_, _ = crc.Write(cabecera[4:8])
	_, _ = crc.Write(datos)
	var pie [4]byte
	binary.BigEndian.PutUint32(pie[:], crc.Sum32())
	w.b.Write(pie[:])
	return nil
}

type escritorIDAT struct {
	w   *escritorPNG
	buf bytes.Buffer
}

func (e *escritorIDAT) Write(p []byte) (int, error) {
	total := len(p)
	for len(p) > 0 {
		libre := tamanoTrozoIDAT - e.buf.Len()
		if libre <= 0 {
			if err := e.vaciar(); err != nil {
				return 0, err
			}
			libre = tamanoTrozoIDAT
		}
		n := min(len(p), libre)
		e.buf.Write(p[:n])
		p = p[n:]
		if e.buf.Len() >= tamanoTrozoIDAT {
			if err := e.vaciar(); err != nil {
				return 0, err
			}
		}
	}
	return total, nil
}

func (e *escritorIDAT) vaciar() error {
	if e.buf.Len() == 0 {
		return nil
	}
	err := e.w.escribirTrozo("IDAT", e.buf.Bytes())
	e.buf.Reset()
	return err
}
