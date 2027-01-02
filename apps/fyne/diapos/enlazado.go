// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/video"
	"git.sytue.eu/sytue/one/apps/nucleo/local/conversor"
)

// Cuánto dura un medio enlazado, sin bajarlo: se piden por tramos solo sus cabeceras. Al navegador
// de un teléfono hay que decirle desde el principio dónde acaba lo recortado.

const (
	tramoEnlazado   = 64 << 10
	tramosEnlazados = 12 // como mucho: lo que no dice ahí cuánto dura no lo dice
	esperaEnlazado  = 4 * time.Second
)

var errMedioEnlazado = errors.New("diapos: el medio enlazado no se deja leer por tramos")

// duraciones guarda las que se saben, por dirección.
var duraciones sync.Map

// duracionEnlazada es lo que dura el medio de esa dirección; 0 si no se sabe.
func duracionEnlazada(direccion string) time.Duration {
	if v, ok := duraciones.Load(direccion); ok {
		if d, ok := v.(time.Duration); ok {
			return d
		}
	}
	ctx, cancelar := context.WithTimeout(context.Background(), esperaEnlazado)
	defer cancelar()
	r := &medioRemoto{ctx: ctx, direccion: direccion, tramos: map[int64][]byte{}}
	d := r.duracion()
	if d > 0 {
		duraciones.Store(direccion, d)
	}
	return d
}

// medioRemoto lee un fichero de un servidor por tramos.
type medioRemoto struct {
	ctx       context.Context //nolint:containedctx // vive lo que la lectura
	direccion string
	tam       int64
	tramos    map[int64][]byte
}

func (r *medioRemoto) tramo(k int64) ([]byte, error) {
	if b, ok := r.tramos[k]; ok {
		return b, nil
	}
	if len(r.tramos) >= tramosEnlazados {
		return nil, errMedioEnlazado
	}
	req, err := http.NewRequestWithContext(r.ctx, http.MethodGet, r.direccion, http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Range", "bytes="+strconv.FormatInt(k*tramoEnlazado, 10)+"-"+strconv.FormatInt((k+1)*tramoEnlazado-1, 10))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode == http.StatusPartialContent:
		_, total, _ := strings.Cut(resp.Header.Get("Content-Range"), "/")
		r.tam, _ = strconv.ParseInt(total, 10, 64)
	case resp.StatusCode == http.StatusOK && k == 0: // sin tramos: el principio, y nada más
		r.tam = max(resp.ContentLength, 0)
	default:
		return nil, errMedioEnlazado
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, tramoEnlazado))
	if err != nil {
		return nil, err
	}
	r.tramos[k] = b
	return b, nil
}

// ReadAt lee de donde haga falta.
func (r *medioRemoto) ReadAt(p []byte, off int64) (n int, err error) {
	for n < len(p) {
		en := off + int64(n)
		b, err := r.tramo(en / tramoEnlazado)
		if err != nil {
			return n, err
		}
		desde := int(en % tramoEnlazado)
		if desde >= len(b) {
			return n, io.EOF
		}
		n += copy(p[n:], b[desde:])
	}
	return n, nil
}

func (r *medioRemoto) duracion() time.Duration {
	cab, err := r.tramo(0)
	if err != nil || len(cab) < 12 || r.tam <= 0 {
		return 0
	}
	switch {
	case bytes.HasPrefix(cab, []byte("\x1aE\xdf\xa3")):
		if w, err := video.Abrir(io.NewSectionReader(r, 0, r.tam)); err == nil {
			return w.Duracion
		}
	case string(cab[:4]) == "RIFF" && string(cab[8:12]) == "WAVE":
		return duracionWAV(cab)
	case string(cab[:3]) == "ID3", cab[0] == 0xFF && cab[1]&0xE0 == 0xE0:
		return duracionMP3(r, r.tam)
	default:
		if i, err := conversor.LeerMP4(r, r.tam); err == nil {
			return i.Duracion
		}
	}
	return 0
}

// duracionWAV es lo que ocupan sus muestras entre los octetos de un segundo.
func duracionWAV(cab []byte) time.Duration {
	porSegundo := uint32(0)
	for pos := 12; pos+8 <= len(cab); {
		tam := binary.LittleEndian.Uint32(cab[pos+4:])
		switch string(cab[pos : pos+4]) {
		case "fmt ":
			if pos+20 <= len(cab) {
				porSegundo = binary.LittleEndian.Uint32(cab[pos+16:])
			}
		case "data":
			if porSegundo == 0 {
				return 0
			}
			return enTiempo(float64(tam) / float64(porSegundo))
		}
		pos += 8 + int(min(tam, uint32(len(cab)))) + int(tam&1) //nolint:gosec // acotado a lo leído
	}
	return 0
}

// Lo que dice la cabecera de un marco de MPEG capa III (ISO/IEC 11172-3 y 13818-3).
var (
	kbpsMP3 = [2][16]int{
		{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}, // MPEG 1
		{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160},     // MPEG 2 y 2.5
	}
	hercios = [4]int{44100, 48000, 32000}
)

// duracionMP3 es la de los marcos que cuenta su cabecera Xing o Info o, sin ella, la de un MP3 de
// caudal constante.
func duracionMP3(r io.ReaderAt, tam int64) time.Duration {
	var h [10]byte
	if _, err := r.ReadAt(h[:], 0); err != nil {
		return 0
	}
	inicio := int64(0)
	if string(h[:3]) == "ID3" { // su tamaño, de 7 en 7 bits
		inicio = 10 + int64(h[6]&0x7F)<<21 + int64(h[7]&0x7F)<<14 + int64(h[8]&0x7F)<<7 + int64(h[9]&0x7F)
	}
	marco := make([]byte, 4+32+12)
	if _, err := r.ReadAt(marco, inicio); err != nil || marco[0] != 0xFF || marco[1]&0xE0 != 0xE0 || marco[1]>>1&3 != 1 {
		return 0
	}
	version, mono := marco[1]>>3&3, marco[3]>>6 == 3 // 3, MPEG 1; 2, el 2; 0, el 2.5
	tabla, muestras, hz, lado := 0, 1152, hercios[marco[2]>>2&3], 32
	if mono {
		lado = 17
	}
	if version != 3 {
		tabla, muestras, lado = 1, 576, 17
		if mono {
			lado = 9
		}
		hz /= map[byte]int{2: 2, 0: 4, 1: 1}[version]
	}
	kbps := kbpsMP3[tabla][marco[2]>>4]
	if hz == 0 || kbps == 0 || version == 1 {
		return 0
	}
	if x := marco[4+lado:]; (string(x[:4]) == "Xing" || string(x[:4]) == "Info") && x[7]&1 != 0 {
		return enTiempo(float64(binary.BigEndian.Uint32(x[8:])) * float64(muestras) / float64(hz))
	}
	return enTiempo(float64(tam-inicio) * 8 / float64(kbps*1000))
}
