// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !js && !android && !ios && !windows

package sistema

import (
	"bytes"
	"errors"
	"image"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/video"
)

const corto = "../../../nucleo/local/conversor/testdata/corto.mp4"

func TestLeerDescubrimiento(t *testing.T) {
	salida := `Properties:
  Duration: 0:01:02.500000000
  container #0: video/quicktime
    video #1: video/x-h264
      Width: 640
      Height: 360
      Frame rate: 30000/1001
    audio #2: audio/mpeg
`
	d, err := leerDescubrimiento([]byte(salida))
	if err != nil {
		t.Fatal(err)
	}
	if d.Duracion != 62500*time.Millisecond || d.Ancho != 640 || d.Alto != 360 || !d.Video || !d.Audio || d.Cadencia < 29.9 || d.Cadencia > 30 {
		t.Fatalf("%+v", d)
	}
	if _, err := leerDescubrimiento([]byte("nada")); err == nil {
		t.Fatal("sin pistas no vale")
	}
}

// TestGStreamerDescodificaUnMP4 corre solo donde GStreamer está instalado (con el
// descodificador de H.264 y AAC: gst-libav).
func TestGStreamerDescodificaUnMP4(t *testing.T) {
	p, err := BuscarGStreamer()
	if err != nil {
		t.Skip(err)
	}
	f, err := p.Abrir(corto)
	if err != nil {
		t.Skip("GStreamer no descodifica el MP4 de prueba aquí: ", err)
	}
	defer f.Close()
	in := f.Info()
	if !in.ConVideo || in.Ancho != 320 || in.Duracion <= 0 {
		t.Fatalf("info: %+v", in)
	}
	var cuadros, trozos int
	ultimo := time.Duration(-1)
	for {
		m, err := f.Siguiente()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if m.Tiempo+time.Second < ultimo {
			t.Fatalf("el tiempo va hacia atrás: %v tras %v", m.Tiempo, ultimo)
		}
		ultimo = max(ultimo, m.Tiempo)
		if m.Imagen != nil {
			cuadros++
			if m.Imagen.Bounds().Dx() != 320 {
				t.Fatalf("tamaño %v", m.Imagen.Bounds())
			}
		} else {
			trozos++
		}
	}
	if cuadros == 0 || (in.ConAudio && trozos == 0) {
		t.Fatalf("%d fotogramas y %d trozos de audio", cuadros, trozos)
	}
	// Buscar a la mitad: lo siguiente empieza ahí.
	mitad := in.Duracion / 2
	if _, err := f.Buscar(mitad); err != nil {
		t.Fatal(err)
	}
	m, err := f.Siguiente()
	if err != nil || m.Tiempo < mitad-100*time.Millisecond {
		t.Fatalf("tras buscar: %v %v", m.Tiempo, err)
	}

	// Por el reproductor: Nuevo con un *os.File que no es WebM va por el sistema, y
	// Fotograma saca el póster.
	video.RegistrarSistema(func(ruta string) (video.Sistema, error) { return p.Abrir(ruta) })
	fh, err := os.Open(corto)
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	img, err := video.Fotograma(fh, time.Second)
	if err != nil || img.Bounds().Dx() != 320 {
		t.Fatalf("fotograma: %v %v", img, err)
	}
	r, err := video.Nuevo(fh, nil)
	if err != nil {
		t.Fatal(err)
	}
	llego := make(chan struct{}, 1)
	r.AlFotograma = func(image.Image, time.Duration) {
		select {
		case llego <- struct{}{}:
		default:
		}
	}
	r.Arrancar()
	defer r.Cerrar()
	select {
	case <-llego:
	case <-time.After(10 * time.Second):
		t.Fatal("el reproductor no enseñó el primer fotograma")
	}
	if r.Duracion() != in.Duracion {
		t.Fatalf("duración %v", r.Duracion())
	}
}

// El VP9 de perfil 1 que govpx no descodifica (el `mandelbrot` de ffmpeg con libvpx), con
// GStreamer de verdad: el reproductor y el póster lo sacan por el sistema. Solo donde
// GStreamer está instalado con su descodificador de VP9 (gst-plugins-good, libvpx).
func TestGStreamerSacaElVP9QueGoNo(t *testing.T) {
	const perfil1 = "../testdata/vp9-perfil1.webm"
	p, err := BuscarGStreamer()
	if err != nil {
		t.Skip(err)
	}
	if s, err := p.Abrir(perfil1); err != nil {
		t.Skip("GStreamer no descodifica VP9 aquí: ", err)
	} else {
		_ = s.Close()
	}
	video.RegistrarSistema(func(ruta string) (video.Sistema, error) { return p.Abrir(ruta) })
	f, err := os.Open(perfil1)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := video.Fotograma(f, 0)
	if err != nil || img.Bounds().Dx() != 160 || img.Bounds().Dy() != 120 {
		t.Fatalf("póster: %v %v", img, err)
	}
	r, err := video.Nuevo(f, nil)
	if err != nil {
		t.Fatal(err)
	}
	llego := make(chan image.Image, 1)
	r.AlFotograma = func(img image.Image, _ time.Duration) {
		select {
		case llego <- img:
		default:
		}
	}
	r.Arrancar()
	defer r.Cerrar()
	select {
	case img := <-llego:
		if img.Bounds().Dx() != 160 {
			t.Fatalf("fotograma de %v", img.Bounds())
		}
	case <-time.After(15 * time.Second):
		t.Fatal("el reproductor no enseñó el primer fotograma del VP9 de perfil 1")
	}
}

// Si GStreamer no arranca al buscar, el fichero queda acabado: Siguiente da io.EOF y no
// un puntero nulo (la pista quedaba sin terminar y sin proceso).
func TestUnLanzarFallidoAcabaSinPanico(t *testing.T) {
	f := &Fichero{
		p:    Programas{Lanzar: "/no/existe/gst-launch-1.0"},
		ruta: corto,
		d:    Datos{Duracion: time.Second, Ancho: 2, Alto: 2, Cadencia: 25, Video: true, Audio: true},
	}
	if _, err := f.Buscar(0); err == nil {
		t.Fatal("un gst-launch que no existe arranca")
	}
	if _, err := f.Siguiente(); !errors.Is(err, io.EOF) {
		t.Fatalf("tras un lanzar fallido: %v", err)
	}
	// Y una pista sin terminar y sin proceso tampoco cae.
	f.finVid, f.finAud = false, false
	if _, err := f.Siguiente(); !errors.Is(err, io.EOF) {
		t.Fatalf("sin procesos: %v", err)
	}
}

// Un fotograma de más de 1 MiB (720p en I420 son 1,38 MB) cabe entero en el lector: el
// Peek de Abrir daba ErrBufferFull y el vídeo se quitaba.
func TestElLectorCabeUnFotogramaGrande(t *testing.T) {
	ruta, err := exec.LookPath("true")
	if err != nil {
		t.Skip(err)
	}
	f := &Fichero{p: Programas{Lanzar: ruta}, d: Datos{Ancho: 1280, Alto: 720, Cadencia: 25, Video: true}}
	pr, err := f.p.proceso(f.tamCuadro(), "x")
	if err != nil {
		t.Fatal(err)
	}
	defer pr.cerrar()
	if pr.datos.Size() < f.tamCuadro() {
		t.Fatalf("lector de %d para fotogramas de %d", pr.datos.Size(), f.tamCuadro())
	}
}

// Los anchos que no son múltiplo de 8 (p. ej. 480p = 854×480) llevan relleno de 4 bytes
// por fila en GStreamer (GST_ROUND_UP_4), y las rutas con espacios o signos van entrecomilladas.
func TestGStreamerPasoYEscapado(t *testing.T) {
	yPaso, cPaso, cw, ch := pasosGStreamerI420(854, 480)
	if yPaso != 856 || cPaso != 428 || cw != 427 || ch != 240 {
		t.Fatalf("pasos 854x480: y=%d c=%d cw=%d ch=%d", yPaso, cPaso, cw, ch)
	}
	// Simula un plano de 6×2 con paso 8 (2 bytes de relleno por fila).
	crudo := []byte{1, 2, 3, 4, 5, 6, 0xFF, 0xFF, 7, 8, 9, 10, 11, 12, 0xFF, 0xFF}
	dst := make([]byte, 12)
	if err := leerPlanoConPaso(bytes.NewReader(crudo), dst, 6, 2, 8); err != nil {
		t.Fatal(err)
	}
	esperado := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	if !bytes.Equal(dst, esperado) {
		t.Fatalf("plano leído: %v != %v", dst, esperado)
	}
	if got := escaparUbicacionGStreamer(`/tmp/mi "clip" ! (1)\a.mp4`); got != `location="/tmp/mi \"clip\" ! (1)\\a.mp4"` {
		t.Fatalf("escapado inesperado: %s", got)
	}
}
