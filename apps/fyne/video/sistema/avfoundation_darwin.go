// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin

// gocritic lee este fichero ya pasado por cgo y da avisos de otro código («dupImport»
// de `C` y `unsafe`): se silencia en el fichero, y el resto de linters sí lo miran.
//
//nolint:gocritic // cgo: los avisos no son de este fichero, ver arriba
package sistema

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -Wno-deprecated-declarations
#cgo LDFLAGS: -framework AVFoundation -framework CoreMedia -framework CoreVideo -framework CoreFoundation -framework Foundation
#include <stdlib.h>
#include "avfoundation_darwin.h"
*/
import "C"

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
	"unsafe"

	"git.sytue.eu/sytue/one/apps/fyne/llamada/comun"
	"git.sytue.eu/sytue/one/apps/fyne/video"
)

// # AVFoundation (macOS e iOS)
//
// El descodificador del sistema es un `AVAssetReader` con la imagen en 4:2:0 y el sonido en
// PCM mono de 16 bits a 48 kHz, cada cosa con su instante. Lee MP4, MOV, M4A, MP3, AAC, WAV y
// AIFF; un WebM no lo abre, y ese lo lee el reproductor en Go.
//
// Lo usa Diapos con [Abrir]. Cast y Photos siguen como estaban: su Registrar no lo registra,
// porque en ellos no se ha probado.

// Abrir abre ruta con el descodificador del sistema, sin registrarlo.
func Abrir(ruta string) (video.Sistema, error) {
	if _, err := os.Stat(ruta); err != nil {
		return nil, err
	}
	c := C.CString(ruta)
	defer C.free(unsafe.Pointer(c))
	var in C.SytueAVInfo
	h := C.sytueAVAbrir(c, &in)
	if h == nil {
		return nil, errors.New("sistema: AVFoundation no lee este fichero")
	}
	return &avFoundation{h: h, info: video.InfoSistema{
		Duracion: time.Duration(in.dur_us) * time.Microsecond,
		Ancho:    int(in.ancho), Alto: int(in.alto),
		ConVideo: in.con_video != 0, ConAudio: in.con_audio != 0,
	}}, nil
}

// avFoundation es un fichero abierto con AVAssetReader: cumple video.Sistema.
type avFoundation struct {
	mu   sync.Mutex
	h    unsafe.Pointer // el SytueAV; nil, cerrado
	info video.InfoSistema
	// desde es adónde se ha saltado: el sonido de antes se recorta al punto justo, que el
	// reproductor tira ENTERO un trozo que empiece antes, y aquí duran más de 100 ms.
	desde time.Duration
}

var _ video.Sistema = (*avFoundation)(nil)

// Info es lo que dijo AVFoundation al abrir.
func (a *avFoundation) Info() video.InfoSistema { return a.info }

// Siguiente es la imagen o el trozo de sonido que va antes.
func (a *avFoundation) Siguiente() (video.Muestra, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.h == nil {
		return video.Muestra{}, io.EOF
	}
	var us C.int64_t
	var bytes C.int
	que := C.sytueAVSiguiente(a.h, &us, &bytes)
	switch {
	case que == C.SYTUE_AV_FIN:
		return video.Muestra{}, io.EOF
	case que == C.SYTUE_AV_ERROR || bytes <= 0:
		return video.Muestra{}, errors.New("sistema: AVFoundation no pudo seguir leyendo")
	}
	b := make([]byte, int(bytes))
	if n := C.sytueAVCopiar(a.h, (*C.uint8_t)(unsafe.Pointer(&b[0])), bytes); n != bytes {
		return video.Muestra{}, fmt.Errorf("sistema: AVFoundation dio %d bytes de %d", int(n), int(bytes))
	}
	m := video.Muestra{Tiempo: time.Duration(us) * time.Microsecond}
	if que == C.SYTUE_AV_IMAGEN {
		m.Imagen = imagenI420(b, a.info.Ancho, a.info.Alto)
		return m, nil
	}
	m.PCM = make([]int16, len(b)/2)
	for i := range m.PCM {
		m.PCM[i] = int16(binary.LittleEndian.Uint16(b[2*i:])) //nolint:gosec // G115: el bit de signo viaja tal cual
	}
	if falta := a.desde - m.Tiempo; falta > 0 {
		m.PCM = m.PCM[min(int(falta.Seconds()*comun.Muestreo), len(m.PCM)):]
		m.Tiempo = a.desde
	}
	return m, nil
}

// Buscar salta a t.
func (a *avFoundation) Buscar(t time.Duration) (time.Duration, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.h == nil {
		return 0, errors.New("sistema: AVFoundation cerrado")
	}
	if d := a.info.Duracion; d > 0 && t > d {
		t = d
	}
	t = max(t, 0)
	if C.sytueAVBuscar(a.h, C.int64_t(t.Microseconds())) == 0 {
		return 0, errors.New("sistema: AVFoundation no pudo buscar")
	}
	a.desde = t
	return t, nil
}

// Close suelta el lector.
func (a *avFoundation) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.h != nil {
		C.sytueAVCerrar(a.h)
		a.h = nil
	}
	return nil
}
