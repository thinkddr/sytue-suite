// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package video

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestLaCintaSeRecortaComoEnLaWeb recorre los casos de `webm.test.ts`: la misma entrada
// (tamaños desconocidos, sin duración y cortada a medias) da los mismos bytes.
func TestLaCintaSeRecortaComoEnLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("../apps/cast/testdata/webm.json")
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		Entrada  string
		Duracion int64
		Casos    []struct {
			Desde, Hasta, Principio int64
			Salida                  string
		}
	}
	if err := json.Unmarshal(crudo, &d); err != nil {
		t.Fatal(err)
	}
	entrada, err := hex.DecodeString(d.Entrada)
	if err != nil {
		t.Fatal(err)
	}
	c, err := AbrirCinta(bytes.NewReader(entrada))
	if err != nil {
		t.Fatal(err)
	}
	if c.Duracion != time.Duration(d.Duracion)*time.Millisecond {
		t.Errorf("dura %v y son %d ms", c.Duracion, d.Duracion)
	}
	if len(d.Casos) == 0 {
		t.Fatal("sin casos")
	}
	for _, x := range d.Casos {
		if p := c.PrincipioDe(time.Duration(x.Desde) * time.Millisecond); p.Milliseconds() != x.Principio {
			t.Errorf("de %d empieza en %v y toca en %d", x.Desde, p, x.Principio)
		}
		var b bytes.Buffer
		if err := c.Recortar(&b, time.Duration(x.Desde)*time.Millisecond, time.Duration(x.Hasta)*time.Millisecond); err != nil {
			t.Fatal(err)
		}
		if got := hex.EncodeToString(b.Bytes()); got != x.Salida {
			t.Errorf("de %d a %d:\n%s\ny toca\n%s", x.Desde, x.Hasta, got, x.Salida)
		}
	}
	if _, err := AbrirCinta(bytes.NewReader([]byte("esto no es un vídeo"))); !errors.Is(err, ErrSinFotogramas) {
		t.Errorf("lo que no es un WebM da %v", err)
	}
}

// grabarDePrueba graba `dura` con un cuadro que se mueve y un tono, en un fichero.
func grabarDePrueba(t *testing.T, dura time.Duration) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "g.webm")
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	g, err := Grabar(f, 160, 90, true)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewYCbCr(image.Rect(0, 0, 160, 90), image.YCbCrSubsampleRatio420)
	for i := range int(dura / (time.Second / FotogramasGrabados)) {
		en := time.Duration(i) * time.Second / FotogramasGrabados
		for k := range img.Y {
			img.Y[k] = 40
			if x := k % img.YStride; x >= i%140 && x < i%140+20 {
				img.Y[k] = 200
			}
		}
		for k := range img.Cb {
			img.Cb[k], img.Cr[k] = 128, 128
		}
		pcm := make([]int16, 48000/FotogramasGrabados)
		for k := range pcm {
			pcm[k] = int16(8000 * math.Sin(float64(i*len(pcm)+k)*2*math.Pi*440/48000))
		}
		if err := g.Sonido(pcm, en); err != nil {
			t.Fatal(err)
		}
		if err := g.Imagen(img, en); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Cerrar(); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// TestLoGrabadoSeVeYSeRecorta: lo que escribe Grabar lo abre el reproductor de Cast, con su
// duración y sus puntos de búsqueda, y también después de recortarlo.
func TestLoGrabadoSeVeYSeRecorta(t *testing.T) {
	ruta := grabarDePrueba(t, 7*time.Second)
	f, err := os.Open(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	w, err := Abrir(f)
	if err != nil {
		t.Fatal(err)
	}
	if v, a := w.Pista(TipoVideo), w.Pista(TipoAudio); v == nil || v.Codec != CodecVP8 || v.Ancho != 160 || a == nil || a.Codec != CodecOpus {
		t.Fatalf("pistas %+v", w.Pistas)
	}
	if w.Duracion < 6800*time.Millisecond || w.Duracion > 7*time.Second {
		t.Errorf("dura %v", w.Duracion)
	}
	if p := w.PuntosDeBusqueda(); len(p) != 4 {
		t.Errorf("un punto cada dos segundos, y hay %v", p)
	}
	if en, err := w.Buscar(5 * time.Second); err != nil || en != 4*time.Second {
		t.Errorf("buscar 5 s cae en %v (%v)", en, err)
	}

	c, err := AbrirCinta(f)
	if err != nil {
		t.Fatal(err)
	}
	if p := c.PrincipioDe(3 * time.Second); p != 2*time.Second {
		t.Fatalf("el corte de 3 s empieza en %v", p)
	}
	var corto bytes.Buffer
	if err := c.Recortar(&corto, 3*time.Second, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	w, err = Abrir(bytes.NewReader(corto.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if w.Duracion < 2900*time.Millisecond || w.Duracion > 3*time.Second {
		t.Errorf("el corte dura %v", w.Duracion)
	}
	p, err := w.Siguiente()
	for err == nil && p.Pista != pistaVideo {
		p, err = w.Siguiente()
	}
	if err != nil || !p.Clave || p.Tiempo != 0 {
		t.Errorf("el corte empieza en %v, completo %v (%v)", p.Tiempo, p.Clave, err)
	}
	// Y se descodifica: el primer fotograma llega al arrancar, en pausa.
	r, err := Nuevo(bytes.NewReader(corto.Bytes()), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Cerrar()
	llega := make(chan image.Image, 8)
	r.AlFotograma = func(img image.Image, _ time.Duration) {
		select {
		case llega <- img:
		default:
		}
	}
	r.Arrancar()
	select {
	case img := <-llega:
		if img.Bounds().Dx() != 160 {
			t.Errorf("mide %v", img.Bounds())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no llega ningún fotograma")
	}
}

// TestUnaGrabacionCortadaSeAprovecha: sin Cerrar (el disco se llenó, el programa se cayó)
// vale lo escrito.
func TestUnaGrabacionCortadaSeAprovecha(t *testing.T) {
	b, err := os.ReadFile(grabarDePrueba(t, 5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	c, err := AbrirCinta(bytes.NewReader(b[:len(b)/2]))
	if err != nil {
		t.Fatal(err)
	}
	if c.Duracion < time.Second || c.Duracion > 4*time.Second {
		t.Errorf("de media grabación quedan %v", c.Duracion)
	}
}

// TestElSonidoNoSeAdelanta: si el micrófono pierde un trozo, lo de después sigue en su sitio.
func TestElSonidoNoSeAdelanta(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "g.webm"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	g, err := Grabar(f, 32, 32, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, en := range []time.Duration{0, 100 * time.Millisecond, time.Second} {
		if err := g.Sonido(make([]int16, 4800), en); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Cerrar(); err != nil {
		t.Fatal(err)
	}
	if g.ultimo != 1080 {
		t.Errorf("el último trozo va en %d ms y tocaba en 1080", g.ultimo)
	}
}

// TestPasoAPaso: en pausa, el siguiente y el anterior son los de al lado.
func TestPasoAPaso(t *testing.T) {
	b, err := os.ReadFile(grabarDePrueba(t, 3*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	r, err := Nuevo(bytes.NewReader(b), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Cerrar()
	llega := make(chan time.Duration, 64)
	r.AlFotograma = func(_ image.Image, en time.Duration) { llega <- en }
	r.Arrancar()
	espera := func() time.Duration {
		t.Helper()
		select {
		case en := <-llega:
			return en
		case <-time.After(5 * time.Second):
			t.Fatal("no llega el fotograma")
			return 0
		}
	}
	if en := espera(); en != 0 {
		t.Fatalf("empieza en %v", en)
	}
	r.Buscar(time.Second)
	en := espera()
	r.Paso(1)
	sig := espera()
	if d := sig - en; d < 50*time.Millisecond || d > 90*time.Millisecond {
		t.Errorf("el siguiente a %v es %v", en, sig)
	}
	r.Paso(-1)
	if ant := espera(); ant != en {
		t.Errorf("el anterior a %v es %v y era %v", sig, ant, en)
	}
}
