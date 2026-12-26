// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !js

package video

import (
	"encoding/binary"
	"image"
	"io"
	"math"
	"time"

	"github.com/thesyncim/govpx"
	"github.com/tphakala/go-opus/opus"

	"git.sytue.eu/sytue/one/apps/fyne/llamada"
)

const (
	// FotogramasGrabados son los que se graban por segundo: los de la cámara al emitir.
	FotogramasGrabados = 15
	// completoCada es la precisión con la que se puede cortar el principio.
	completoCada = 2 * time.Second
	kbpsVideo    = 2500
	bpsSonido    = 32000
	pistaVideo   = 1
	pistaSonido  = 2
	// desfaseMax es lo que el sonido puede ir por detrás del reloj antes de saltar: un
	// aparato que se atraganta pierde trozos, y sin esto el resto iría adelantado.
	desfaseMax = 200 * time.Millisecond
	tramoOpus  = llamada.Muestreo / 50 // 20 ms
)

// Grabacion escribe un WebM (VP8 y Opus) mientras se graba. Si el programa se corta a
// medias, lo escrito hasta ahí se puede abrir. No es segura para varias rutinas.
type Grabacion struct {
	w           io.WriteSeeker
	ancho, alto int
	enc         *govpx.VP8Encoder
	voz         *opus.Encoder
	buf         []byte
	escrito     int64
	segmento    int64 // dónde empiezan los datos del Segment
	enSeek      int64 // dónde va la posición del índice, y enDuracion la duración
	enDuracion  int64
	hora        int64 // la del grupo abierto, en ms; negativa, ninguno
	grupo       int64 // y dónde empieza, para el índice
	ultimo      int64
	fotogramas  uint64
	completo    time.Duration
	indice      []puntoCue
	resto       []int16
	sonidoEn    time.Duration
	err         error
}

// Grabar empieza una grabación de ese tamaño (par) en `w`; `sonido`, si lleva micrófono.
func Grabar(w io.WriteSeeker, ancho, alto int, sonido bool) (*Grabacion, error) {
	enc, err := govpx.NewVP8Encoder(govpx.EncoderOptions{
		Width: ancho, Height: alto, FPS: FotogramasGrabados, TargetBitrateKbps: kbpsVideo,
		RateControlMode: govpx.RateControlCBR, Threads: 2, Deadline: govpx.DeadlineRealtime, CpuUsed: 8,
	})
	if err != nil {
		return nil, err
	}
	g := &Grabacion{w: w, ancho: ancho, alto: alto, enc: enc, hora: -1, buf: make([]byte, max(ancho*alto*3/2, 64<<10))}
	pistas := [][]byte{elemento(idTrackEntry,
		elemento(idTrackNumber, []byte{pistaVideo}), elemento(0x73C5, []byte{pistaVideo}), elemento(idTrackType, []byte{TipoVideo}),
		elemento(idCodecID, []byte(CodecVP8)),
		elemento(idVideo, elemento(idPixelWidth, entero(uint64(ancho), 2)), elemento(idPixelHeight, entero(uint64(alto), 2))))} //nolint:gosec // G115: el tamaño de una imagen
	if sonido {
		if g.voz, err = opus.NewEncoder(opus.EncoderConfig{SampleRate: llamada.Muestreo, Channels: 1, Bitrate: bpsSonido}); err != nil {
			_ = enc.Close()
			return nil, err
		}
		cabeza := append([]byte("OpusHead\x01\x01"), 0, 0) // un canal, sin adelanto
		cabeza = binary.LittleEndian.AppendUint32(cabeza, llamada.Muestreo)
		cabeza = append(cabeza, 0, 0, 0)
		pistas = append(pistas, elemento(idTrackEntry,
			elemento(idTrackNumber, []byte{pistaSonido}), elemento(0x73C5, []byte{pistaSonido}), elemento(idTrackType, []byte{TipoAudio}),
			elemento(idCodecID, []byte(CodecOpus)), elemento(idCodecPrivate, cabeza),
			elemento(idAudio, elemento(idSampling, entero(math.Float64bits(llamada.Muestreo), 8)), elemento(idChannels, []byte{1}))))
	}
	g.escribir(cabeceraEBML())
	// Sin saber aún lo que mide: a medias, un tamaño inventado lo haría ilegible.
	g.escribir(append(abierto(idSegment, 0)[:4], 0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF))
	g.segmento = g.escrito
	g.escribir(elemento(idSeekHead, elemento(idSeek, elemento(idSeekID, entero(idCues, 4)), elemento(idSeekPosition, entero(0, 8)))))
	g.enSeek = g.escrito - 8
	g.escribir(elemento(idInfo, elemento(idTimecodeScale, entero(1_000_000, 3)),
		elemento(idMuxingApp, []byte(autorWebM)), elemento(idWritingApp, []byte(autorWebM)), elemento(idDuration, entero(0, 8))))
	g.enDuracion = g.escrito - 8
	g.escribir(elemento(idTracks, pistas...))
	return g, g.err
}

// Escrito son los bytes que ocupa hasta ahora.
func (g *Grabacion) Escrito() int64 { return g.escrito }

func (g *Grabacion) escribir(b []byte) {
	if g.err != nil {
		return
	}
	n, err := g.w.Write(b)
	g.escrito += int64(n)
	g.err = err
}

// Imagen añade un fotograma, que mide lo que se dijo en Grabar.
func (g *Grabacion) Imagen(img *image.YCbCr, en time.Duration) error {
	if g.err != nil {
		return g.err
	}
	var banderas govpx.EncodeFlags
	if g.fotogramas == 0 || en-g.completo >= completoCada {
		banderas = govpx.EncodeForceKeyFrame
	}
	r, err := g.enc.EncodeInto(g.buf, govpx.Image{
		Width: g.ancho, Height: g.alto, Y: img.Y, U: img.Cb, V: img.Cr,
		YStride: img.YStride, UStride: img.CStride, VStride: img.CStride,
	}, g.fotogramas, 1, banderas)
	if err != nil {
		return err
	}
	g.fotogramas++
	if len(r.Data) == 0 {
		return nil // el codificador se ha saltado uno para no pasarse de tasa
	}
	if r.KeyFrame {
		g.completo = en
	}
	g.bloque(pistaVideo, en, r.KeyFrame, r.Data)
	return g.err
}

// Sonido añade lo que dio el micrófono (mono a 48 kHz); `en` es cuándo empieza.
func (g *Grabacion) Sonido(pcm []int16, en time.Duration) error {
	if g.err != nil || g.voz == nil {
		return g.err
	}
	dura := func(n int) time.Duration { return time.Duration(n) * time.Second / llamada.Muestreo }
	if en-g.sonidoEn-dura(len(g.resto)) > desfaseMax {
		g.resto, g.sonidoEn = g.resto[:0], en
	}
	g.resto = append(g.resto, pcm...)
	for len(g.resto) >= tramoOpus {
		n, err := g.voz.Encode(g.resto[:tramoOpus], g.buf)
		if err != nil {
			return err
		}
		if n > 0 {
			g.bloque(pistaSonido, g.sonidoEn, true, g.buf[:n])
		}
		g.resto, g.sonidoEn = g.resto[tramoOpus:], g.sonidoEn+dura(tramoOpus)
	}
	return g.err
}

// bloque escribe un fotograma, abriendo grupo en los de vídeo que se ven por sí solos.
func (g *Grabacion) bloque(pista uint64, en time.Duration, completo bool, datos []byte) {
	ms := en.Milliseconds()
	if g.hora < 0 || ms-g.hora > maxGrupo || (pista == pistaVideo && completo && ms > g.hora) {
		g.hora, g.grupo = max(ms, 0), g.escrito-g.segmento
		g.escribir(append(abierto(idCluster, 0)[:4], 0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF))
		g.escribir(elemento(idTimecode, entero(uint64(g.hora), 8))) //nolint:gosec // G115: nunca negativo
	}
	if pista == pistaVideo && completo {
		g.indice = append(g.indice, puntoCue{tiempo: en, pos: g.grupo})
	}
	g.ultimo = max(g.ultimo, ms)
	g.escribir(bloqueSimple(pista, ms-g.hora, 0, completo, len(datos)))
	g.escribir(datos)
}

// Cerrar suelta los codificadores y remata el fichero con su duración y su índice, para
// que se pueda mover uno por él. No cierra `w`.
func (g *Grabacion) Cerrar() error {
	_ = g.enc.Close()
	if g.err != nil {
		return g.err
	}
	enIndice := g.escrito - g.segmento
	var puntos [][]byte
	for _, p := range g.indice {
		puntos = append(puntos, elemento(idCuePoint, elemento(idCueTime, entero(uint64(p.tiempo.Milliseconds()), 8)), //nolint:gosec // G115: nunca negativo
			elemento(idCueTrackPos, elemento(idCueTrack, []byte{pistaVideo}), elemento(idCueClusterPos, entero(uint64(p.pos), 8))))) //nolint:gosec // G115: una posición
	}
	if len(puntos) > 0 {
		g.escribir(elemento(idCues, puntos...))
	}
	for _, r := range []struct {
		en int64
		v  uint64
	}{{g.enSeek, uint64(enIndice)}, {g.enDuracion, math.Float64bits(float64(g.ultimo))}} { //nolint:gosec // G115: una posición
		if _, err := g.w.Seek(r.en, io.SeekStart); err != nil {
			return err
		}
		if _, err := g.w.Write(entero(r.v, 8)); err != nil {
			return err
		}
	}
	return g.err
}
