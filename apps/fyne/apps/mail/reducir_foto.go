// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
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
// van los datos que llevaba dentro (dónde se hizo, con qué cámara).
//
// ponytail: sin el perfil de color: una foto en Display P3 se queda algo más apagada. Se
// convierte a sRGB si alguien lo nota.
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
	meta, _ := exif.Leer(datos) // sin EXIF, derecha
	var out bytes.Buffer
	err = jpeg.Encode(&out, enderezar(dst, meta.Orientacion), &jpeg.Options{Quality: calidadFotoReducida})
	return out.Bytes(), err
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
