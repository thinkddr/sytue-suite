// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math/rand/v2"
	"testing"

	"golang.org/x/image/font/sfnt"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// Lo que se recuerda por código de una fuente simple —su texto WinAnsi, su
// texto y anchura, el glifo de la cara que lo pinta— tiene que dar lo mismo
// que preguntarlo cada vez, también cuando el mismo código vuelve con otro
// texto o con otra cara. VISTO EN ROJO: llenando la tabla de WinAnsi sin
// winAnsiEspecial, guardando en glifoSimple la anchura por defecto, y
// respondiendo en indiceDeGlifoRecordado sin comparar el texto o la cara.

// textoWinAnsiConMapa es textoWinAnsi como era, consultando el mapa en cada
// letra: la referencia de la tabla.
func textoWinAnsiConMapa(c byte) string {
	if r, ok := winAnsiEspecial[c]; ok {
		return string(r)
	}
	return string(rune(c))
}

func TestTextosWinAnsiComoElMapa(t *testing.T) {
	for c := range 256 {
		if got, want := textoWinAnsi(byte(c)), textoWinAnsiConMapa(byte(c)); got != want {
			t.Errorf("código %#x: %q, quería %q", c, got, want)
		}
	}
}

var textosDePrueba = []string{"", "a", "A", "fi", "€", "\u00a0", "ß", "\U0001F600", "ab"}

// fuenteSimpleAlAzar es una fuente simple con anchuras, /ToUnicode,
// codificación y a veces dibujos de tipo 3 al azar.
func fuenteSimpleAlAzar(rng *rand.Rand) *fuentePDF {
	f := &fuentePDF{
		anchoDef:      float64(rng.IntN(1000)),
		anchos:        map[uint32]float64{},
		aUnicode:      map[uint32]string{},
		simple:        map[byte]string{},
		nombresSimple: map[byte]string{},
	}
	f.codificacionCompleta = rng.IntN(2) == 0
	f.simbolica = rng.IntN(4) == 0
	f.cmapUnicode = rng.IntN(2) == 0
	f.cmapMacRoman = rng.IntN(4) == 0
	if rng.IntN(3) == 0 {
		f.type3 = &type3{codificacion: map[byte]pdfName{}}
	}
	for c := range 256 {
		if rng.IntN(3) == 0 {
			f.anchos[uint32(c)] = float64(rng.IntN(3)) * float64(rng.IntN(1500))
		}
		if rng.IntN(5) == 0 {
			f.aUnicode[uint32(c)] = textosDePrueba[rng.IntN(len(textosDePrueba))]
		}
		if rng.IntN(4) == 0 {
			f.simple[byte(c)] = textosDePrueba[rng.IntN(len(textosDePrueba))]
		}
		if rng.IntN(6) == 0 {
			f.nombresSimple[byte(c)] = "g" + string(rune('a'+rng.IntN(26)))
		}
		if f.type3 != nil && rng.IntN(2) == 0 {
			f.type3.codificacion[byte(c)] = "x"
		}
		f.simpleGid[c] = uint16(rng.IntN(3) * rng.IntN(300)) //nolint:gosec // G115: menos de 600
	}
	return f
}

func TestGlifoSimpleComoGlifoDe(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 11))
	for n := range 40 {
		f := fuenteSimpleAlAzar(rng)
		for range 3 {
			cadena := make(pdfString, 300)
			for i := range cadena {
				cadena[i] = byte(rng.IntN(256))
			}
			got := f.decodificar(cadena)
			for i, b := range cadena {
				want := f.glifoDe(uint32(b), b == 32)
				want.bruto, want.largo = uint32(b), 1
				if got[i] != want {
					t.Fatalf("fuente %d, código %#x: %+v, quería %+v", n, b, got[i], want)
				}
			}
		}
	}
}

func TestIndiceDeGlifoRecordadoComoSinRecordar(t *testing.T) {
	caras := []*sfnt.Font{pdffuente.Pila(false, false)[1].SFNT(), pdffuente.Mono(false, false), pdffuente.Sans(false, false)}
	for _, c := range caras {
		if c == nil {
			t.Fatal("falta una cara de reserva")
		}
	}
	rng := rand.New(rand.NewPCG(3, 5))
	var buf sfnt.Buffer
	for n := range 40 {
		f := fuenteSimpleAlAzar(rng)
		f.reserva = rng.IntN(2) == 0
		for range 2000 {
			cara := caras[rng.IntN(len(caras))]
			if rng.IntN(4) != 0 {
				cara = caras[0]
			}
			g := glifo{codigo: uint32(rng.IntN(256)), texto: textosDePrueba[rng.IntN(len(textosDePrueba))]}
			gid, ok := f.indiceDeGlifoRecordado(cara, &buf, g)
			wGid, wOk := f.indiceDeGlifo(cara, &buf, g)
			if gid != wGid || ok != wOk {
				t.Fatalf("fuente %d, código %#x, texto %q: %d %v, quería %d %v",
					n, g.codigo, g.texto, gid, ok, wGid, wOk)
			}
		}
	}
}
