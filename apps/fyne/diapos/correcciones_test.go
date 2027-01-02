// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
)

// TestLasCorreccionesSeVen: la imagen se pinta corregida, cuenta así para saber si el texto de encima se
// lee, y «Copiar formato» las lleva a otra imagen y a nada más.
func TestLasCorreccionesSeVen(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for i := range 64 {
		img.SetNRGBA(i%8, i/8, color.NRGBA{R: 220, G: 38, B: 38, A: 255})
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	src := "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
	gris, ok := dibujo.Corregida(src, "0 0 gray")
	if !ok {
		t.Fatal("no se lee")
	}
	if r, g, az, _ := gris.At(2, 2).RGBA(); r != g || g != az {
		t.Errorf("no es gris: %x %x %x", r, g, az)
	}
	if entera, _ := dibujo.Imagen(src); entera == gris {
		t.Error("ha tocado la entera")
	}
	c := Caja{ID: "a", Tipo: "image", Src: src, Tono: "0 0 mono", W: 10, H: 10}
	if p, que := pintaImagen(c, 0.5, 0.5, 100, 100, pixelesDe); que != pintaColor || p.r != 0 || p.a != 1 {
		t.Errorf("detrás hay %+v (%v)", p, que)
	}
	if d := ponerAspecto(Caja{Tipo: "image"}, c); d.Tono != c.Tono {
		t.Error("«Copiar formato» no las lleva a otra imagen")
	}
	if d := ponerAspecto(Caja{Tipo: "shape"}, c); d.Tono != "" {
		t.Error("una forma no lleva correcciones")
	}
}
