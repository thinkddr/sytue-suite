// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package video

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"time"
)

// Recortar los extremos de un WebM sin volver a comprimirlo, que es `lib/webm.ts` de Cast:
// los mismos casos (`apps/cast/testdata/webm.json`) y la misma salida, byte a byte.
//
// Aquí no se guarda la grabación en memoria como en el navegador: se apunta dónde está cada
// fotograma en el fichero y se copian los que se quedan.

// Cinta es una grabación abierta para recortarla. No es segura para varias rutinas.
type Cinta struct {
	// Duracion es la del último fotograma.
	Duracion time.Duration

	r          io.ReadSeeker
	pistas     []byte // el elemento de las pistas, tal cual venía
	video      uint64 // cero, sin vídeo
	fotogramas []trozo
}

// trozo es un fotograma sin leer: dónde está y cuándo va.
type trozo struct {
	pista    uint64
	ms       int64
	completo bool // se ve por sí solo: por ahí se puede empezar
	marcas   byte
	en       int64
	largo    int64
}

// maxGrupo es lo más que cabe entre la hora de un grupo y la de un bloque suyo (16 bits).
const maxGrupo = 30_000

// ErrSinFotogramas es una grabación de la que no se puede sacar nada.
var ErrSinFotogramas = errors.New("video: la grabación no trae ningún fotograma")

// AbrirCinta recorre el WebM y apunta sus fotogramas. Si está cortado a medias, vale lo que
// haya hasta el corte.
func AbrirCinta(r io.ReadSeeker) (*Cinta, error) {
	fin, err := r.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, err
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	c, l := &Cinta{r: r}, nuevoLector(r)
	escala, hora := uint64(1_000_000), uint64(0)
	for {
		inicio := l.pos
		id, tam, err := l.cabecera()
		if err != nil {
			break
		}
		if id == idSegment || id == idCluster {
			continue // se entra: sus hijos son lo que se lee a continuación
		}
		if tam < 0 || l.pos+tam > fin {
			break
		}
		hasta := l.pos + tam
		switch id {
		case idInfo:
			err = l.hijos(tam, func(id uint32, t int64) (err error) {
				if id == idTimecodeScale {
					escala, err = l.uint(t)
					return err
				}
				return l.saltar(t)
			})
		case idTracks:
			err = c.leerPistas(l, inicio, tam)
		case idTimecode:
			hora, err = l.uint(tam)
		case idSimpleBlock:
			err = c.apuntar(l, tam, hora, escala, nil)
		case idBlockGroup:
			err = c.apuntarGrupo(l, tam, hora, escala)
		}
		if err != nil {
			break
		}
		if err := l.saltar(hasta - l.pos); err != nil {
			return nil, err
		}
	}
	if len(c.pistas) == 0 || len(c.fotogramas) == 0 {
		return nil, ErrSinFotogramas
	}
	ultimo := int64(0)
	for _, f := range c.fotogramas {
		ultimo = max(ultimo, f.ms)
	}
	c.Duracion = time.Duration(ultimo) * time.Millisecond
	return c, nil
}

func (c *Cinta) leerPistas(l *lector, inicio, tam int64) error {
	hasta := l.pos + tam
	err := l.hijos(tam, func(id uint32, t int64) error {
		if id != idTrackEntry {
			return l.saltar(t)
		}
		var numero, tipo uint64
		err := l.hijos(t, func(id uint32, t int64) (err error) {
			switch id {
			case idTrackNumber:
				numero, err = l.uint(t)
			case idTrackType:
				tipo, err = l.uint(t)
			default:
				err = l.saltar(t)
			}
			return err
		})
		if c.video == 0 && tipo == TipoVideo {
			c.video = numero
		}
		return err
	})
	if err != nil {
		return err
	}
	if err := l.ir(inicio); err != nil {
		return err
	}
	c.pistas, err = l.bytes(hasta - inicio)
	return err
}

// apuntarGrupo apunta el bloque de un BlockGroup: completo si no se apoya en otro.
func (c *Cinta) apuntarGrupo(l *lector, tam int64, hora, escala uint64) error {
	completo, van := true, len(c.fotogramas)
	err := l.hijos(tam, func(id uint32, t int64) error {
		switch id {
		case idBlock:
			return c.apuntar(l, t, hora, escala, &completo)
		case idReference:
			completo = false
		}
		return l.saltar(t)
	})
	for i := van; i < len(c.fotogramas); i++ {
		c.fotogramas[i].completo = completo
	}
	return err
}

// apuntar guarda dónde está el bloque que empieza aquí y lo salta. `completo` nil: lo dice
// su marca.
func (c *Cinta) apuntar(l *lector, tam int64, hora, escala uint64, completo *bool) error {
	hasta := l.pos + tam
	pista, err := l.vintCrudo(8, false)
	if err != nil {
		return err
	}
	if hasta-l.pos < 3 {
		return l.saltar(hasta - l.pos)
	}
	b, err := l.bytes(3)
	if err != nil {
		return err
	}
	rel := int16(binary.BigEndian.Uint16(b))  //nolint:gosec // G115: el tiempo relativo es con signo en el formato
	base := float64(int64(hora) + int64(rel)) //nolint:gosec // G115: un Timecode cabe de sobra en int64
	c.fotogramas = append(c.fotogramas, trozo{
		pista: uint64(pista), //nolint:gosec // G115: vintCrudo no lo da negativo salvo «desconocido»
		// Al milisegundo más cercano, con la misma cuenta que `Math.round`.
		ms:       int64(math.Floor(base*float64(escala)/1_000_000 + 0.5)),
		completo: (completo == nil && b[2]&0x80 != 0) || (completo != nil && *completo),
		marcas:   b[2] & 0x0E,
		en:       l.pos, largo: hasta - l.pos,
	})
	return l.saltar(hasta - l.pos)
}

// PrincipioDe es dónde empezaría de verdad un corte pedido en `t`: en el fotograma completo
// de detrás.
func (c *Cinta) PrincipioDe(t time.Duration) time.Duration {
	hay, da := false, int64(0)
	for _, f := range c.fotogramas {
		if c.video != 0 && (f.pista != c.video || !f.completo) {
			continue
		}
		if hay && f.ms > t.Milliseconds() {
			break
		}
		hay, da = true, f.ms
	}
	return time.Duration(da) * time.Millisecond
}

// Recortar escribe el WebM con lo que hay entre `desde` y `hasta`.
func (c *Cinta) Recortar(w io.Writer, desde, hasta time.Duration) error {
	type grupo struct {
		hora    int64
		largo   int
		bloques []trozo
	}
	inicio := c.PrincipioDe(desde).Milliseconds()
	var grupos []*grupo
	var g *grupo
	ultimo := int64(0)
	for _, f := range c.fotogramas {
		if f.ms < inicio || f.ms > hasta.Milliseconds() {
			continue
		}
		f.ms -= inicio
		ultimo = max(ultimo, f.ms)
		if g == nil || f.ms-g.hora > maxGrupo || (f.pista == c.video && f.completo && f.ms > g.hora) {
			g = &grupo{hora: f.ms, largo: len(elemento(idTimecode, entero(0, 8)))}
			grupos = append(grupos, g)
		}
		g.bloques = append(g.bloques, f)
		g.largo += cabeceraBloque + int(f.largo)
	}
	info := elemento(idInfo,
		elemento(idTimecodeScale, entero(1_000_000, 3)),
		elemento(idDuration, entero(math.Float64bits(float64(ultimo)), 8)),
		elemento(idMuxingApp, []byte(autorWebM)), elemento(idWritingApp, []byte(autorWebM)))
	dentro := len(info) + len(c.pistas)
	for _, g := range grupos {
		dentro += len(abierto(idCluster, 0)) + g.largo
	}
	b := bufio.NewWriterSize(w, 256<<10)
	// bufio recuerda el primer fallo y no escribe más: basta con mirar el de Flush.
	for _, x := range [][]byte{cabeceraEBML(), abierto(idSegment, dentro), info, c.pistas} {
		_, _ = b.Write(x)
	}
	for _, g := range grupos {
		_, _ = b.Write(abierto(idCluster, g.largo))
		_, _ = b.Write(elemento(idTimecode, entero(uint64(g.hora), 8))) //nolint:gosec // G115: milisegundos, nunca negativos
		for _, f := range g.bloques {
			_, _ = b.Write(bloqueSimple(f.pista, f.ms-g.hora, f.marcas, f.completo, int(f.largo)))
			if _, err := c.r.Seek(f.en, io.SeekStart); err != nil {
				return err
			}
			if _, err := io.CopyN(b, c.r, f.largo); err != nil {
				return err
			}
		}
	}
	return b.Flush()
}

// ---- Escribir EBML ----

const (
	idMuxingApp  = 0x4D80
	idWritingApp = 0x5741
	autorWebM    = "Sytue Cast"
	// cabeceraBloque es lo que ocupa un SimpleBlock sin sus datos.
	cabeceraBloque = 1 + 8 + 4
)

// entero son los `n` bytes de v, de más a menos peso.
func entero(v uint64, n int) []byte {
	b := binary.BigEndian.AppendUint64(nil, v)
	return b[8-n:]
}

// abierto es el principio de un elemento de `largo` bytes. El tamaño va siempre en 8: se
// escribe sin contar antes.
func abierto(id uint32, largo int) []byte {
	b := entero(uint64(id), 8)
	for len(b) > 1 && b[0] == 0 {
		b = b[1:]
	}
	return append(append(b, 0x01), entero(uint64(largo), 7)...) //nolint:gosec // G115: un largo no es negativo
}

func elemento(id uint32, partes ...[]byte) []byte {
	var dentro []byte
	for _, p := range partes {
		dentro = append(dentro, p...)
	}
	return append(abierto(id, len(dentro)), dentro...)
}

func cabeceraEBML() []byte {
	return elemento(idEBML,
		elemento(0x4286, []byte{1}), elemento(0x42F7, []byte{1}), elemento(0x42F2, []byte{4}), elemento(0x42F3, []byte{8}),
		elemento(idDocType, []byte("webm")), elemento(0x4287, []byte{4}), elemento(0x4285, []byte{2}))
}

func bloqueSimple(pista uint64, relativo int64, marcas byte, completo bool, largo int) []byte {
	if completo {
		marcas |= 0x80
	}
	return append(abierto(idSimpleBlock, largo+4), 0x80|byte(pista), byte(relativo>>8), byte(relativo), marcas) //nolint:gosec // G115: 16 bits, que es lo que cabe
}
