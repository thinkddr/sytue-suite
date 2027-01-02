// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dibujo

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
)

// El fichero es un PNG corriente con un trozo más detrás de la cabecera, comprimido con zlib. Sus
// letras dicen, según la norma, que no hace falta entenderlo para enseñar la imagen, que es privado
// y que quien cambie la imagen lo tiene que quitar: un dibujo recortado en otro programa deja de
// poder abrirse como dibujo, en vez de abrirse como era.
const trozoPropio = "syTR"

const (
	firmaPNG = "\x89PNG\r\n\x1a\n"
	// cabeceraPNG es lo que hay hasta el final de IHDR, que va siempre el primero.
	cabeceraPNG = len(firmaPNG) + 8 + 13 + 4
	// pxAncho es el de la imagen: se ve bien a todo lo ancho de una nota.
	pxAncho = 1600

	version = 1
	// decimas y centesimas son con qué finura se guardan las medidas y los anchos.
	decimas    = 10
	centesimas = 100
)

// Los topes de lo que se lee: una nota la puede haber escrito otra persona.
const (
	maxLado    = 4000
	minLado    = 100
	maxGrosor  = 200
	maxTrazos  = 20_000
	maxPuntos  = 400_000
	maxTextoJS = 16 << 20
)

type hojaGuardada struct {
	V      int             `json:"v"`
	Ancho  int             `json:"w"`
	Alto   int             `json:"h"`
	Trazos []trazoGuardado `json:"t"`
}

type trazoGuardado struct {
	Color     string `json:"c"`
	Grosor    int    `json:"g"`
	Rotulador bool   `json:"r,omitempty"`
	// Puntos van de tres en tres: lo que cambia la x, lo que cambia la y, y el ancho.
	Puntos []int `json:"p"`
}

func enteros(v float32, por float64) int { return int(math.Round(float64(v) * por)) }

// PNG es el fichero.
func (d Dibujo) PNG() ([]byte, error) {
	if !valida(d.Ancho, d.Alto) {
		return nil, fmt.Errorf("dibujo: una hoja de %g por %g", d.Ancho, d.Alto)
	}
	img := image.NewRGBA(image.Rect(0, 0, pxAncho, int(math.Round(float64(pxAncho*d.Alto/d.Ancho)))))
	d.Pintar(img)
	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&b, img); err != nil {
		return nil, err
	}
	trazos, err := d.guardada()
	if err != nil {
		return nil, err
	}
	trozo := binary.BigEndian.AppendUint32(nil, uint32(len(trazos))) //nolint:gosec // cabe: maxPuntos
	trozo = append(append(trozo, trozoPropio...), trazos...)
	trozo = binary.BigEndian.AppendUint32(trozo, crc32.ChecksumIEEE(trozo[4:]))
	todo := b.Bytes()
	return bytes.Join([][]byte{todo[:cabeceraPNG], trozo, todo[cabeceraPNG:]}, nil), nil
}

func (d Dibujo) guardada() ([]byte, error) {
	h := hojaGuardada{V: version, Ancho: enteros(d.Ancho, 1), Alto: enteros(d.Alto, 1), Trazos: make([]trazoGuardado, len(d.Trazos))}
	for i, t := range d.Trazos {
		g := trazoGuardado{
			Color: fmt.Sprintf("#%02x%02x%02x", t.Color.R, t.Color.G, t.Color.B), Grosor: enteros(t.Grosor, decimas),
			Rotulador: t.Rotulador, Puntos: make([]int, 0, 3*len(t.Puntos)),
		}
		zx, zy := 0, 0
		for _, p := range t.Puntos {
			x, y := enteros(p.X, decimas), enteros(p.Y, decimas)
			g.Puntos = append(g.Puntos, x-zx, y-zy, enteros(p.Ancho, centesimas))
			zx, zy = x, y
		}
		h.Trazos[i] = g
	}
	var b bytes.Buffer
	z := zlib.NewWriter(&b)
	if err := errors.Join(json.NewEncoder(z).Encode(h), z.Close()); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Leer saca el dibujo de un PNG. false: es una imagen y nada más, o la hizo una versión posterior,
// que guardada por esta perdería lo que no entiende.
func Leer(fichero []byte) (Dibujo, bool) {
	trozo, ok := buscarTrozo(fichero)
	if !ok {
		return Dibujo{}, false
	}
	z, err := zlib.NewReader(bytes.NewReader(trozo))
	if err != nil {
		return Dibujo{}, false
	}
	texto, err := io.ReadAll(io.LimitReader(z, maxTextoJS+1))
	if err != nil || len(texto) > maxTextoJS {
		return Dibujo{}, false
	}
	var h hojaGuardada
	if json.Unmarshal(texto, &h) != nil || h.V != version || !valida(float32(h.Ancho), float32(h.Alto)) || len(h.Trazos) > maxTrazos {
		return Dibujo{}, false
	}
	d := Dibujo{Ancho: float32(h.Ancho), Alto: float32(h.Alto), Trazos: make([]Trazo, 0, len(h.Trazos))}
	total := 0
	for _, g := range h.Trazos {
		t, ok := g.leer(d)
		if total += len(t.Puntos); !ok || total > maxPuntos {
			return Dibujo{}, false
		}
		d.Trazos = append(d.Trazos, t)
	}
	return d, true
}

func valida(ancho, alto float32) bool {
	return ancho >= minLado && ancho <= maxLado && alto >= minLado && alto <= maxLado
}

func (g trazoGuardado) leer(d Dibujo) (Trazo, bool) {
	t := Trazo{Grosor: float32(g.Grosor) / decimas, Rotulador: g.Rotulador}
	var r, v, a uint8
	if n, err := fmt.Sscanf(g.Color, "#%02x%02x%02x", &r, &v, &a); n != 3 || err != nil || len(g.Color) != 7 {
		return t, false
	}
	t.Color = color.NRGBA{R: r, G: v, B: a, A: 255}
	if t.Grosor <= 0 || t.Grosor > maxGrosor || len(g.Puntos) == 0 || len(g.Puntos)%3 != 0 {
		return t, false
	}
	t.Puntos = make([]Punto, 0, len(g.Puntos)/3)
	x, y := 0, 0
	for i := 0; i < len(g.Puntos); i += 3 {
		x, y = x+g.Puntos[i], y+g.Puntos[i+1]
		p := Punto{X: float32(x) / decimas, Y: float32(y) / decimas, Ancho: float32(g.Puntos[i+2]) / centesimas}
		if p.X < -d.Ancho || p.X > 2*d.Ancho || p.Y < -d.Alto || p.Y > 2*d.Alto || p.Ancho < 0 || p.Ancho > 1 {
			return t, false
		}
		t.Puntos = append(t.Puntos, p)
	}
	return t, true
}

// buscarTrozo recorre los del fichero hasta dar con el propio.
func buscarTrozo(b []byte) ([]byte, bool) {
	if !bytes.HasPrefix(b, []byte(firmaPNG)) {
		return nil, false
	}
	for b = b[len(firmaPNG):]; len(b) >= 12; {
		largo := int64(binary.BigEndian.Uint32(b))
		if largo > int64(len(b)-12) {
			return nil, false
		}
		fin := 8 + int(largo)
		if string(b[4:8]) == trozoPropio {
			return b[8:fin], crc32.ChecksumIEEE(b[4:fin]) == binary.BigEndian.Uint32(b[fin:])
		}
		b = b[fin+4:]
	}
	return nil, false
}
