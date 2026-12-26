// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"bytes"
	"encoding/binary"
	"errors"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/llamada"
)

// Mensajes de voz, gemelo de lib/voz.ts con los mismos casos (testdata/compartido.json). Lo
// grabado viaja como un adjunto normal, en WAV PCM de 16 bits, mono y a 16 kHz: es lo único
// que reproducen todos los navegadores y esta app sin un códec, y una versión sin
// actualizar lo enseña como el fichero de audio que es.
const (
	MuestreoVoz = 16_000
	TipoVoz     = "audio/wav"
	// TopeVoz son cinco minutos: unos 10 MB.
	TopeVoz = 5 * time.Minute
)

// razonVoz es lo que hay que diezmar la tarjeta (48 kHz) para dejarla en 16.
const razonVoz = llamada.Muestreo / MuestreoVoz

// WAVDe es el fichero de esas muestras: la cabecera de 44 bytes y el PCM.
func WAVDe(pcm []int16) []byte {
	var b bytes.Buffer
	poner := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) } // a un Buffer no falla
	datos := uint32(len(pcm) * 2)                                         //nolint:gosec // acotado por TopeVoz: unos 10 MB
	b.WriteString("RIFF")
	poner(36 + datos)
	b.WriteString("WAVEfmt ")
	poner(uint32(16))
	poner([]uint16{1, 1}) // PCM y mono
	poner([]uint32{MuestreoVoz, MuestreoVoz * 2})
	poner([]uint16{2, 16})
	b.WriteString("data")
	poner(datos)
	poner(pcm)
	return b.Bytes()
}

var errNoEsVoz = errors.New("rooms: not a playable wav")

// PCMDe lee un WAV de 16 bits PCM y lo deja mono a la velocidad de la tarjeta (48 kHz).
// Vale para lo que graban las dos apps y para cualquier otro WAV corriente.
func PCMDe(datos []byte) ([]int16, error) {
	if len(datos) < 12 || string(datos[:4]) != "RIFF" || string(datos[8:12]) != "WAVE" {
		return nil, errNoEsVoz
	}
	canales, muestreo := 0, 0
	for resto := datos[12:]; len(resto) >= 8; {
		nombre, n := string(resto[:4]), int(binary.LittleEndian.Uint32(resto[4:8]))
		resto = resto[8:]
		n = min(n, len(resto)) // un fichero cortado se oye hasta donde llega
		trozo := resto[:n]
		switch nombre {
		case "fmt ":
			if n < 16 || binary.LittleEndian.Uint16(trozo) != 1 || binary.LittleEndian.Uint16(trozo[14:]) != 16 {
				return nil, errNoEsVoz
			}
			canales, muestreo = int(binary.LittleEndian.Uint16(trozo[2:])), int(binary.LittleEndian.Uint32(trozo[4:]))
		case "data":
			if canales < 1 || canales > 8 || muestreo < 8000 || muestreo > 192_000 {
				return nil, errNoEsVoz
			}
			return aLaTarjeta(trozo, canales, muestreo), nil
		}
		resto = resto[min(n+n%2, len(resto)):] // los trozos van a par
	}
	return nil, errNoEsVoz
}

// aLaTarjeta mezcla los canales y remuestrea por interpolación lineal.
func aLaTarjeta(crudo []byte, canales, muestreo int) []int16 {
	n := len(crudo) / 2 / canales
	mono := make([]int32, n)
	for i := range mono {
		for c := range canales {
			mono[i] += int32(int16(binary.LittleEndian.Uint16(crudo[(i*canales+c)*2:]))) //nolint:gosec // es la muestra con signo
		}
		mono[i] /= int32(canales) //nolint:gosec // hasta ocho
	}
	out := make([]int16, n*llamada.Muestreo/muestreo)
	for i := range out {
		en := i * muestreo
		j, f := en/llamada.Muestreo, int64(en%llamada.Muestreo)
		a, b := int64(mono[j]), int64(mono[min(j+1, n-1)])
		out[i] = int16(a + (b-a)*f/llamada.Muestreo) //nolint:gosec // entre dos muestras de 16 bits
	}
	return out
}

// diezmar baja un tramo de la tarjeta a MuestreoVoz promediando: basta para la voz.
func diezmar(pcm []int16) []int16 {
	out := make([]int16, 0, len(pcm)/razonVoz)
	for i := 0; i+razonVoz <= len(pcm); i += razonVoz {
		suma := 0
		for _, v := range pcm[i : i+razonVoz] {
			suma += int(v)
		}
		out = append(out, int16(suma/razonVoz)) //nolint:gosec // la media de tres muestras de 16 bits
	}
	return out
}

// NombreDeVoz es `audio-2026-12-22-0905.wav`: el nombre lo ve quien lo recibe, y «audio» se
// entiende igual en casi todos los idiomas de la suite.
func NombreDeVoz(d time.Time) string { return d.Local().Format("audio-2006-01-02-1504.wav") }

// nivelDe es el pico de un tramo, de 0 a 1, con la misma escala que `medirNivel` de la web.
func nivelDe(pcm []int16) float64 {
	pico := 0
	for _, v := range pcm {
		pico = max(pico, int(v), -int(v))
	}
	return min(1, float64(pico)/(32768/2))
}
