// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
)

// TestUnaImagenGrandeSeReduceHastaCaber: un PNG de ruido de 2400 × 1800 (no se comprime)
// sale como JPEG por debajo de los 700 KiB, a 1600 de lado como mucho; y uno con
// transparencia sigue siendo PNG.
func TestUnaImagenGrandeSeReduceHastaCaber(t *testing.T) {
	ruido := image.NewNRGBA(image.Rect(0, 0, 2400, 1800))
	r := rand.New(rand.NewPCG(1, 2))
	for i := range ruido.Pix {
		ruido.Pix[i] = uint8(r.IntN(256))
		if i%4 == 3 {
			ruido.Pix[i] = 255
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, ruido); err != nil {
		t.Fatal(err)
	}
	url, err := CodificarImagen(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(url, "data:image/jpeg;base64,") || len(url) > maxCaracteresImagen {
		t.Errorf("sale %q… de %d caracteres", url[:30], len(url))
	}
	img, ok := dibujo.Imagen(url)
	if !ok || max(img.Bounds().Dx(), img.Bounds().Dy()) > maxLadoImagen {
		t.Errorf("el lado mayor es %v y el tope 1600", img.Bounds())
	}
	vidrio := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	vidrio.Set(1, 1, color.NRGBA{R: 255, A: 128})
	b.Reset()
	_ = png.Encode(&b, vidrio)
	if url, _ := CodificarImagen(b.Bytes()); !strings.HasPrefix(url, "data:image/png;") {
		t.Error("con transparencia tiene que seguir siendo PNG")
	}
}
