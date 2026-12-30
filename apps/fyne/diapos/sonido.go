// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !js

package diapos

import (
	"image"
	"os"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/llamada/altavoz"
	"git.sytue.eu/sytue/one/apps/fyne/video"
	"git.sytue.eu/sytue/one/apps/fyne/video/sistema"
)

// abrirSonido abre un audio, o el sonido de un vídeo, con el reproductor de la suite: el Opus de
// un WebM lo descodifica él, y lo demás (el AAC de una narración, un MP3) el del sistema.
func abrirSonido(ruta string, alCambiar func()) (Sonido, error) {
	return abrirMedio(ruta, alCambiar, nil)
}

// abrirMedio es abrirSonido con las imágenes del vídeo.
func abrirMedio(ruta string, alCambiar func(), alFotograma func(image.Image)) (Sonido, error) {
	f, err := os.Open(ruta) //nolint:gosec // G304: la escribe esta app en su carpeta temporal
	if err != nil {
		return nil, err
	}
	r, err := video.Nuevo(f, altavoz.Sistema{})
	if err != nil {
		_ = f.Close()
		s, errSistema := sistema.Abrir(ruta)
		if errSistema != nil {
			return nil, errSistema
		}
		f = nil
		if r, err = video.NuevoDeSistema(s, altavoz.Sistema{}); err != nil {
			return nil, err
		}
	}
	r.AlCambiar = alCambiar
	if alFotograma != nil {
		r.AlFotograma = func(img image.Image, _ time.Duration) { alFotograma(img) }
	}
	r.Arrancar()
	return &sonidoDeVideo{Reproductor: r, fichero: f}, nil
}

// sonidoDeVideo es el reproductor con su fichero, que se cierra con él.
type sonidoDeVideo struct {
	*video.Reproductor
	fichero *os.File
	una     sync.Once
}

// Cerrar para el sonido y suelta el fichero.
func (s *sonidoDeVideo) Cerrar() {
	s.una.Do(func() {
		s.Reproductor.Cerrar()
		if s.fichero != nil {
			_ = s.fichero.Close()
		}
	})
}

var (
	_ Sonido     = (*sonidoDeVideo)(nil)
	_ AbreSonido = abrirSonido
	_ AbreMedio  = abrirMedio
)
