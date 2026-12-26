// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !js

package video

import (
	"image"
	"testing"
	"time"

	"github.com/thesyncim/govpx"
)

// sistemaQueCae da dos fotogramas y luego entra en pánico, como un demultiplexor con un
// fichero mal formado.
type sistemaQueCae struct{ n int }

func (*sistemaQueCae) Info() InfoSistema {
	return InfoSistema{Duracion: time.Second, Ancho: 2, Alto: 2, ConVideo: true}
}

func (s *sistemaQueCae) Siguiente() (Muestra, error) {
	if s.n >= 2 {
		panic("fichero dañado")
	}
	s.n++
	return Muestra{Tiempo: time.Duration(s.n-1) * 10 * time.Millisecond, Imagen: image.NewRGBA(image.Rect(0, 0, 2, 2))}, nil
}

func (*sistemaQueCae) Buscar(t time.Duration) (time.Duration, error) { return t, nil }
func (*sistemaQueCae) Close() error                                  { return nil }

// Un pánico de la fuente no tumba la app: la lectura acaba, el reproductor llega al
// final y lo dice como error.
func TestUnPanicoDeLaFuenteAcabaConError(t *testing.T) {
	r, err := NuevoDeSistema(&sistemaQueCae{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	r.Arrancar()
	t.Cleanup(r.Cerrar)
	r.Reproducir()
	for fin := time.Now().Add(5 * time.Second); !r.Terminado(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(fin) {
			t.Fatal("el reproductor no acaba tras el pánico de la fuente")
		}
	}
	if r.Err() == nil {
		t.Error("el pánico no se dice como error")
	}
}

type descodificadorQueCae struct{}

func (descodificadorQueCae) Decode([]byte) error            { panic("flujo mal formado") }
func (descodificadorQueCae) NextFrame() (govpx.Image, bool) { return govpx.Image{}, false }
func (descodificadorQueCae) Close() error                   { return nil }

// Un pánico del descodificador de vídeo apaga la imagen y nada más.
func TestUnPanicoDelDescodificadorApagaLaImagen(t *testing.T) {
	r := &Reproductor{vdec: descodificadorQueCae{}}
	if img := r.descodificarVideo([]byte{1}, true); img != nil || r.vdec != nil {
		t.Fatalf("imagen %v, descodificador %v", img, r.vdec)
	}
	if _, err := descodificarOpus(nil, []byte{1}, make([]int16, 16)); err == nil {
		t.Error("un Opus que entra en pánico no da error")
	}
}
