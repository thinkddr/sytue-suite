// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"testing"
)

// flujosDeflateAlAzar son flujos de Flate de todo tipo: enteros, cortados, con
// un byte cambiado, con la suma mal, sin cabecera, con diccionario, vacíos y
// basura.
func flujosDeflateAlAzar(t *testing.T, rnd *rand.Rand, n int) [][]byte {
	t.Helper()
	var flujos [][]byte
	for range n {
		claro := make([]byte, rnd.IntN(6000))
		for i := range claro {
			if rnd.IntN(3) == 0 {
				claro[i] = byte(rnd.Uint32())
			} else {
				claro[i] = byte(i / 50)
			}
		}
		var b bytes.Buffer
		w := zlib.NewWriter(&b)
		if _, err := w.Write(claro); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		z := b.Bytes()
		switch rnd.IntN(8) {
		case 0:
			z = z[:rnd.IntN(len(z)+1)]
		case 1:
			if len(z) > 2 {
				z[2+rnd.IntN(len(z)-2)] ^= byte(1 + rnd.IntN(255))
			}
		case 2:
			z[len(z)-1] ^= 0xff
		case 3:
			z = z[2:]
		case 4:
			z[1] |= 0x20 // pide un diccionario
		case 5:
			z = []byte{byte(rnd.Uint32()), byte(rnd.Uint32()), byte(rnd.Uint32())}
		case 6:
			var c bytes.Buffer
			fw, err := flate.NewWriter(&c, flate.BestSpeed)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = fw.Write(claro)
			_ = fw.Close()
			z = c.Bytes()
		}
		flujos = append(flujos, z)
	}
	return append(flujos, nil, []byte{0x78}, []byte{0x78, 0x9c})
}

// TestInflarConLectoresReusadosDaLoMismo: con lectores de zlib ya usados —por
// un flujo bueno, por uno dañado o por uno sin cabecera— cada flujo sale igual
// que con uno nuevo.
func TestInflarConLectoresReusadosDaLoMismo(t *testing.T) {
	rnd := rand.New(rand.NewPCG(8, 3))
	flujos := flujosDeflateAlAzar(t, rnd, 150)
	resultado := func(z []byte, previsto int) string {
		out, err := inflarPrevisto(z, previsto)
		return fmt.Sprintf("%x %v", out, err)
	}
	quiero := make([]string, len(flujos))
	previstos := make([]int, len(flujos))
	for i, z := range flujos {
		previstos[i] = []int{0, 1, 100, 1 << 20}[rnd.IntN(4)]
		// Dos recogidas vacían lectoresZlib: el lector es nuevo.
		runtime.GC()
		runtime.GC()
		quiero[i] = resultado(z, previstos[i])
	}
	for range 3 {
		for _, i := range rnd.Perm(len(flujos)) {
			if got := resultado(flujos[i], previstos[i]); got != quiero[i] {
				t.Fatalf("flujo %d con un lector usado:\n%.200s\ncon uno nuevo:\n%.200s", i, got, quiero[i])
			}
		}
	}
}

// Una imagen en línea pequeña ya no reserva un lector de zlib (unos 40 KiB con
// su ventana) ni 32 KiB de salida: reserva lo que sale.
// VISTO EN ROJO: con zlib.NewReader en cada flujo, 72 KiB por flujo; con el
// lector reusado pero la salida de 32 KiB, 36. Ahora, unos 4.
//
// Se mira el flujo que menos reserva, no la suma: que lectoresZlib guarde el
// lector no está garantizado. Con -race, sync.Pool tira al azar uno de cada
// cuatro, y la suma de diez salía en rojo 85 veces de 100 (ci-desktop,
// 21-12-2026). Si se deja de reusar, no hay ninguno barato.
func TestInflarUnFlujoPequenoReservaPoco(t *testing.T) {
	z := []byte(ceros(t, 200))
	if _, err := inflarPrevisto(z, 200); err != nil {
		t.Fatal(err)
	}
	r := uint64(math.MaxUint64)
	for range 50 {
		r = min(r, bytesReservados(func() { _, _ = inflarPrevisto(z, 200) }))
	}
	if r > 8192 {
		t.Errorf("de cincuenta flujos de 200 bytes, el que menos reservó %d bytes; quería menos de %d", r, 8192)
	}
}
