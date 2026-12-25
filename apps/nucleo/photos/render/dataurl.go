// SPDX-License-Identifier: Apache-2.0
package render

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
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
	img, err := miniatura.Decodificar(datos)
	if err != nil {
		return "", err
	}
	// Un HEIC ya sale derecho, y sin segmento que leer aquí.
	if md, _ := exif.Leer(datos); md.Orientacion > 1 {
		img = Orientar(img, model.OrientacionDe(int(md.Orientacion)))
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
