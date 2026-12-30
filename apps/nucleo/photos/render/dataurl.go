// SPDX-License-Identifier: Apache-2.0
package render

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/exif"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// ErrNoCabe: ni al mínimo cabe la imagen en el tope.
var ErrNoCabe = errors.New("render: la imagen no cabe en el tope")

// DataURL es `reducirImagen` de la web: la imagen derecha, sin sus metadatos y como data URI de
// `maxCaracteres` como mucho, bajando tamaño y calidad por pasos. En PNG si tiene transparencia;
// si no, en JPEG.
func DataURL(datos []byte, maxLado, maxCaracteres int) (string, error) {
	liberar := miniatura.Turno()
	defer liberar()
	img, err := derecha(datos)
	if err != nil {
		return "", err
	}
	b := img.Bounds()
	lado, calidad := float64(min(maxLado, max(b.Dx(), b.Dy()))), 82
	for range 7 {
		chica := miniatura.Reducir(img, int(lado))
		var buf bytes.Buffer
		tipo := "image/jpeg"
		if chica.Opaque() {
			err = jpeg.Encode(&buf, chica, &jpeg.Options{Quality: calidad})
		} else {
			tipo = "image/png"
			err = png.Encode(&buf, chica)
		}
		if err != nil {
			return "", fmt.Errorf("render: codificar %s: %w", tipo, err)
		}
		if url := "data:" + tipo + ";base64," + base64.StdEncoding.EncodeToString(buf.Bytes()); len(url) <= maxCaracteres {
			return url, nil
		}
		lado, calidad = math.Round(lado*0.75), max(50, calidad-7)
	}
	return "", ErrNoCabe
}

// DeFichero es la imagen de un fichero, derecha, con el lado mayor a `maxLado` como mucho.
func DeFichero(ctx context.Context, datos []byte, maxLado int) (*image.NRGBA, error) {
	liberar, err := miniatura.TurnoConContexto(ctx)
	if err != nil {
		return nil, err
	}
	defer liberar()
	img, err := derecha(datos)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	return miniatura.Reducir(img, min(maxLado, max(b.Dx(), b.Dy()))), nil
}

func derecha(datos []byte) (image.Image, error) {
	img, err := miniatura.Decodificar(datos)
	if err != nil {
		return nil, err
	}
	// Un HEIC ya sale derecho, y sin segmento que leer aquí.
	if md, _ := exif.Leer(datos); md.Orientacion > 1 {
		img = Orientar(img, model.OrientacionDe(int(md.Orientacion)))
	}
	return img, nil
}
