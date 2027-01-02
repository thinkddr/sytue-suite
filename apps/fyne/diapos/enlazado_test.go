// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/local/conversor"
)

func marcoMP3(cabecera [4]byte, lado int, xing uint32) []byte {
	b := make([]byte, 400)
	copy(b, cabecera[:])
	if xing > 0 {
		copy(b[4+lado:], "Xing\x00\x00\x00\x01")
		binary.BigEndian.PutUint32(b[4+lado+8:], xing)
	}
	return b
}

// TestCuantoDuraUnMedioEnlazado: se sabe por sus cabeceras, sin bajarlo entero.
func TestCuantoDuraUnMedioEnlazado(t *testing.T) {
	leer := func(ruta string) []byte {
		b, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	wav := []byte("RIFF\x00\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x40\x1f\x00\x00\x80\x3e\x00\x00\x02\x00\x10\x00data\x00\x7d\x00\x00")
	estereo, mono2 := [4]byte{0xFF, 0xFB, 0x90, 0x00}, [4]byte{0xFF, 0xF3, 0x40, 0xC0} // 128 kbps a 44 100 Hz; 32 kbps a 22 050 Hz
	conID3 := append([]byte("ID3\x03\x00\x00\x00\x04\x00\x00"), make([]byte, 4<<14)...)
	const corto = "../../nucleo/local/conversor/testdata/corto.mp4"
	mp4 := leer(corto)
	sabido, err := conversor.SondearMP4(corto)
	if err != nil || sabido.Duracion <= 0 {
		t.Fatal(err)
	}
	// Con lo que ocupa entre medias de lo que se lee.
	hueco := slices.Concat([]byte("\x00\x00\x00\x18ftypisom\x00\x00\x00\x00isommp42"), []byte{0, 0x40, 0, 0}, []byte("free"), make([]byte, 0x400000-8))
	largo := slices.Concat(hueco, mp4)
	casos := map[string]struct {
		datos  []byte
		quiero time.Duration
	}{
		"/corto.mp4":  {mp4, sabido.Duracion},
		"/largo.mp4":  {largo, sabido.Duracion},
		"/a.wav":      {append(wav, make([]byte, 32000)...), 2 * time.Second},
		"/cbr.mp3":    {append(marcoMP3(estereo, 32, 0), make([]byte, 160000-400)...), 10 * time.Second},
		"/vbr.mp3":    {marcoMP3(estereo, 32, 441), 11520 * time.Millisecond},
		"/mpeg2.mp3":  {marcoMP3(mono2, 9, 441), 11520 * time.Millisecond},
		"/id3.mp3":    {append(conID3, marcoMP3(estereo, 32, 441)...), 11520 * time.Millisecond},
		"/nada.bin":   {bytes.Repeat([]byte("no "), 100), 0},
		"/vacio.mp3":  {nil, 0},
		"/roto.webm":  {[]byte("\x1aE\xdf\xa3 y nada más"), 0},
		"/corto.webm": {[]byte("\x1aE"), 0},
	}
	servido := map[string]int{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		c, ok := casos[q.URL.Path]
		if !ok {
			http.NotFound(w, q)
			return
		}
		servido[q.URL.Path]++
		http.ServeContent(w, q, "", time.Time{}, bytes.NewReader(c.datos))
	}))
	defer s.Close()
	for ruta, c := range casos {
		d := duracionEnlazada(s.URL + ruta)
		if dif := d - c.quiero; dif < -time.Millisecond || dif > time.Millisecond {
			t.Errorf("%s: %v, quería %v", ruta, d, c.quiero)
		}
	}
	if n := servido["/largo.mp4"]; n > 4 {
		t.Errorf("un MP4 de 4 MB se ha pedido en %d tramos", n)
	}
	if duracionEnlazada(s.URL+"/no-está") != 0 {
		t.Error("lo que no está dura algo")
	}
}
