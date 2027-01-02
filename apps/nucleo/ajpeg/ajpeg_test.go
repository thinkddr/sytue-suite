// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ajpeg

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestConvertir: donde el sistema convierte, un PNG sale en JPEG del mismo tamaño; donde no,
// se dice. En los dos, limpiar se puede llamar siempre.
func TestConvertir(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "foto.png")
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	img.Set(3, 3, color.White)
	f, err := os.Create(ruta) //nolint:gosec // la carpeta de la prueba
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(png.Encode(f, img), f.Close()); err != nil {
		t.Fatal(err)
	}
	salida, limpiar, err := Convertir(t.Context(), ruta)
	defer limpiar()
	if !Disponible() {
		if !errors.Is(err, ErrNoDisponible) {
			t.Fatalf("no convierte, y dice %v", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	g, err := os.Open(salida) //nolint:gosec // lo que acaba de escribir la conversión
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	if c, err := jpeg.DecodeConfig(g); err != nil || c.Width != 40 || c.Height != 30 {
		t.Errorf("sale %+v (%v)", c, err)
	}
}

func TestConvertirCancelado(t *testing.T) {
	ctx, parar := context.WithCancel(t.Context())
	parar()
	_, limpiar, err := Convertir(ctx, "no-existe.heic")
	limpiar()
	if !errors.Is(err, context.Canceled) {
		t.Errorf("cancelado: %v", err)
	}
}
