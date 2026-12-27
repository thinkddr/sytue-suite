// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// fotoDeTelefono es un JPEG de w×h con la mitad izquierda roja y la derecha azul, y esa
// orientación en su EXIF.
func fotoDeTelefono(t *testing.T, w, h int, orientacion uint16) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{R: 255, A: 255}
			if x >= w/2 {
				c = color.RGBA{B: 255, A: 255}
			}
			im.SetRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, im, nil); err != nil {
		t.Fatal(err)
	}
	tiff := []byte("Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01")
	tiff = binary.BigEndian.AppendUint16(tiff, orientacion)
	tiff = append(tiff, 0, 0, 0, 0, 0, 0)
	app1 := binary.BigEndian.AppendUint16([]byte{0xff, 0xe1}, uint16(len(tiff)+2))
	return append(append([]byte{0xff, 0xd8}, append(app1, tiff...)...), b.Bytes()[2:]...)
}

func adjuntoFoto(id string, b []byte) Adjunto {
	return Adjunto{ID: id, Name: "foto.jpg", Type: "image/jpeg", Size: int64(len(b)), DataURL: urlDeDatos("image/jpeg", b)}
}

// TestLaFotoDelTelefonoSaleDerecha: una foto vertical de un teléfono se guarda tumbada con
// «gírame» en el EXIF, y en el texto, en una nota de imagen y en el visor sale de pie, como en
// el navegador.
//
// VISTO EN ROJO: medía 400×300 y tenía el rojo a la izquierda en vez de arriba.
func TestLaFotoDelTelefonoSaleDerecha(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(olvidarTodasLasFotos)
	a := adjuntoFoto("1-derecha", fotoDeTelefono(t, 400, 300, 6))
	im := imagenesDeAdjuntos(func() []Adjunto { return []Adjunto{a} })("adjunto:1-derecha")
	if im == nil {
		t.Fatal("la foto no se lee")
	}
	if tam := im.Bounds().Size(); tam != image.Pt(300, 400) {
		t.Fatalf("la foto de pie mide %v", tam)
	}
	if r, _, _, _ := im.At(150, 40).RGBA(); r < 0x8000 {
		t.Error("arriba no está lo que estaba a la izquierda")
	}
	if _, _, b, _ := im.At(150, 360).RGBA(); b < 0x8000 {
		t.Error("abajo no está lo que estaba a la derecha")
	}
	if img, err := leerFoto(fotoDeTelefono(t, 40, 30, 6), 0); err != nil || img.Bounds().Dy() != 40 {
		t.Errorf("la de una dirección web no sale de pie: %v", err)
	}
}

// TestLaFotoGrandeNoParaLaApp: al pintar una foto grande se sabe lo que mide y no se
// descodifica ahí: llega después, reducida, a donde se está viendo. Y volver a leer la nota no
// la descodifica otra vez.
//
// VISTO EN ROJO: pintarla la descodificaba entera en el hilo de la interfaz —160 ms por foto en
// un ordenador—, y cada guardado de la nota la descodificaba de nuevo.
func TestLaFotoGrandeNoParaLaApp(t *testing.T) {
	test.NewTempApp(t)
	olvidarTodasLasFotos()
	t.Cleanup(olvidarTodasLasFotos)
	a := adjuntoFoto("1-grande", fotoDeTelefono(t, 3000, 1500, 1))
	pedir := func() image.Image {
		return imagenesDeAdjuntos(func() []Adjunto { return []Adjunto{a} })("adjunto:1-grande")
	}
	foto, ok := pedir().(*fotoAdjunta)
	if !ok || foto.Bounds().Size() != image.Pt(3000, 1500) {
		t.Fatal("la foto no dice lo que mide")
	}
	im := &canvas.Image{}
	ponerFoto(im, foto)
	esperar(t, func() (llega bool) {
		fyne.DoAndWait(func() { llega = im.Image.Bounds().Dx() == ladoFoto })
		return llega
	})
	if pedir() != image.Image(foto) {
		t.Error("al releer la nota la foto se descodifica otra vez")
	}
	// Otra nota que diga tener el mismo id no enseña esta.
	otra := adjuntoFoto("1-grande", fotoDeTelefono(t, 60, 30, 1))
	if f := fotoDe(otra); f == nil || f.Bounds().Dx() != 60 {
		t.Error("con el mismo id y otro contenido sale la de antes")
	}
	// La que ya enseña otra cosa no se pisa.
	lenta := &fotoAdjunta{de: a, tam: image.Pt(3000, 1500)}
	ponerFoto(im, lenta)
	suya := image.NewNRGBA(image.Rect(0, 0, 7, 7))
	ponerFoto(im, suya)
	esperar(t, func() bool { return lenta.reducida() != nil })
	fyne.DoAndWait(func() {})
	if im.Image != image.Image(suya) {
		t.Error("una foto que llega tarde pisa a la que hay")
	}
}

// TestElVisorEnsenaLaFotoConTodosSusPuntos: en el texto va reducida; a su tamaño, para leer un
// plano, entera.
func TestElVisorEnsenaLaFotoConTodosSusPuntos(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(olvidarTodasLasFotos)
	p, _ := pantallaConServicio(t, nil)
	f := fotoDe(adjuntoFoto("1-plano", fotoDeTelefono(t, 2600, 100, 1)))
	var ancho int
	p.conTodosSusPuntos(f, func(img image.Image) { ancho = img.Bounds().Dx() })
	esperar(t, func() (ya bool) {
		fyne.DoAndWait(func() { ya = ancho > 0 })
		return ya
	})
	if ancho != 2600 {
		t.Errorf("la foto entera mide %d de ancho", ancho)
	}
}

// TestLasFotosNoCrecenSinFin: lo guardado tiene un tope, y al olvidar la clave no queda nada.
func TestLasFotosNoCrecenSinFin(t *testing.T) {
	test.NewTempApp(t)
	olvidarTodasLasFotos()
	t.Cleanup(olvidarTodasLasFotos)
	cuantas := func() (n, pesan int) {
		memoria.Lock()
		defer memoria.Unlock()
		for _, f := range memoria.fotos {
			pesan += f.pesa()
		}
		return len(memoria.fotos), pesan
	}
	b := fotoDeTelefono(t, 2048, 2048, 1)
	for i := range 12 {
		fotoDe(adjuntoFoto("1-"+string(rune('a'+i)), b))
	}
	if n, pesan := cuantas(); n < 2 || pesan > memoriaFotos {
		t.Errorf("quedan %d fotos y %d MB", n, pesan>>20)
	}
	(&Pantalla{}).olvidarClaveActiva()
	if n, _ := cuantas(); n != 0 {
		t.Errorf("sin la clave quedan %d fotos", n)
	}
}
