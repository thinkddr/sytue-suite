// SPDX-License-Identifier: Apache-2.0
package render

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"strings"
	"testing"
)

func pngDe(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func abrirDataURL(t *testing.T, url string) (image.Image, string) {
	t.Helper()
	tipo, datos, ok := strings.Cut(strings.TrimPrefix(url, "data:"), ";base64,")
	b, err := base64.StdEncoding.DecodeString(datos)
	if !ok || err != nil {
		t.Fatalf("no es un data URI: %.40q", url)
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return img, tipo
}

// Lo que no cabe baja de tamaño y de calidad hasta caber; lo opaco sale en JPEG, y con
// transparencia sigue en PNG.
func TestDataURLCabeEnLoQueSePide(t *testing.T) {
	t.Parallel()
	ruido := image.NewNRGBA(image.Rect(0, 0, 900, 300))
	r := rand.New(rand.NewPCG(1, 2))
	for i := range ruido.Pix {
		ruido.Pix[i] = uint8(r.IntN(256)) | uint8(255*((i%4)/3)) //nolint:gosec // cabe
	}
	for _, c := range []struct{ lado, tope, ancho int }{{600, 1 << 20, 600}, {5000, 1 << 20, 900}, {600, 60_000, 0}} {
		url, err := DataURL(pngDe(t, ruido), c.lado, c.tope)
		if err != nil {
			t.Fatal(err)
		}
		img, tipo := abrirDataURL(t, url)
		b := img.Bounds()
		if tipo != "image/jpeg" || len(url) > c.tope || b.Dx() > c.lado || c.ancho != 0 && b.Dx() != c.ancho || max(b.Dx()-3*b.Dy(), 3*b.Dy()-b.Dx()) > 2 {
			t.Errorf("a %d y %d sale %s de %v en %d", c.lado, c.tope, tipo, b, len(url))
		}
	}
	if _, err := DataURL(pngDe(t, ruido), 600, 100); !errors.Is(err, ErrNoCabe) {
		t.Errorf("en cien letras: %v", err)
	}
	vidrio := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	vidrio.Set(1, 1, color.NRGBA{R: 255, A: 128})
	url, err := DataURL(pngDe(t, vidrio), 600, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if img, tipo := abrirDataURL(t, url); tipo != "image/png" || img.At(5, 5) != (color.NRGBA{}) {
		t.Errorf("con transparencia sale %s", tipo)
	}
	if _, err := DataURL([]byte("no es una imagen"), 600, 1<<20); err == nil {
		t.Error("lo que no es una imagen pasa")
	}
}

// La foto que la cámara guardó de lado sale derecha, y sin decir que estaba de lado.
func TestDataURLEnderezaLaFoto(t *testing.T) {
	t.Parallel()
	foto := image.NewGray(image.Rect(0, 0, 80, 40))
	for i := range foto.Pix {
		if i%80 < 40 {
			foto.Pix[i] = 255 // la mitad izquierda, blanca
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, foto, nil); err != nil {
		t.Fatal(err)
	}
	// Un APP1 con la etiqueta 0x0112 a 6: un cuarto de vuelta en el sentido del reloj.
	tiff := binary.BigEndian.AppendUint32([]byte("MM\x00\x2a"), 8)
	tiff = append(tiff, 0, 1, 1, 0x12, 0, 3, 0, 0, 0, 1, 0, 6, 0, 0, 0, 0, 0, 0)
	app1 := append([]byte("Exif\x00\x00"), tiff...)
	de := append([]byte{0xff, 0xd8, 0xff, 0xe1, 0, byte(len(app1) + 2)}, app1...)
	url, err := DataURL(append(de, b.Bytes()[2:]...), 600, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	img, _ := abrirDataURL(t, url)
	arriba, _, _, _ := img.At(20, 10).RGBA()
	abajo, _, _, _ := img.At(20, 70).RGBA()
	if img.Bounds() != image.Rect(0, 0, 40, 80) || arriba>>8 < 200 || abajo>>8 > 50 {
		t.Errorf("sale de %v, arriba %d y abajo %d", img.Bounds(), arriba>>8, abajo>>8)
	}
	_, datos, _ := strings.Cut(url, ",")
	if crudo, _ := base64.StdEncoding.DecodeString(datos); bytes.Contains(crudo, []byte("Exif")) {
		t.Error("los metadatos de la foto viajan con ella")
	}
}
