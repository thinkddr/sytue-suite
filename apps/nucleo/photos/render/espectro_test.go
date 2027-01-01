// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"math/cmplx"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

func TestLaTransformadaEsLaDeLibro(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2, 8, 64} {
		v := make([]complex128, n)
		for i := range v {
			v[i] = complex(math.Sin(float64(i*i)), math.Cos(float64(3*i)))
		}
		quiero := make([]complex128, n)
		for k := range quiero {
			for i, x := range v {
				quiero[k] += x * cmplx.Rect(1, -2*math.Pi*float64(i*k)/float64(n))
			}
		}
		transformar(v)
		for k := range v {
			if cmplx.Abs(v[k]-quiero[k]) > 1e-9 {
				t.Fatalf("de %d, la %d es %v y toca %v", n, k, v[k], quiero[k])
			}
		}
	}
}

// TestUnaTramaSeVeYSeQuita: el punto que se señala en el espectro es la onda que quita el
// filtro, con las mismas cuentas en los dos.
//
// VISTO EN ROJO (2026-12-28): sin llevar la frecuencia cero al centro.
func TestUnaTramaSeVeYSeQuita(t *testing.T) {
	t.Parallel()
	const w, h, u, v = 600, 400, 60.0, 90.0 // ondas en el lado largo
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for o := 0; o < len(m.Pix); o += 4 {
		x, y := float64(o/4%w), float64(o/4/w)
		gris := a8(0.4 + 0.2*math.Sin(x/90)*math.Cos(y/70) + 0.1*math.Sin(2*math.Pi*(u*x+v*y)/w))
		copy(m.Pix[o:], []uint8{gris, gris, gris, 255})
	}
	brillo := func(m *image.NRGBA) int {
		e := Espectro(m)
		n := float64(e.Rect.Dx())
		if n != 256 || e.Rect.Dy() != 256 {
			t.Fatalf("mide %v", e.Rect)
		}
		a := colorEn(e, int(math.Round(n/2+n*u/w)), int(math.Round(n/2+n*v/w)))
		b := colorEn(e, int(math.Round(n/2-n*u/w)), int(math.Round(n/2-n*v/w)))
		if a != b {
			t.Errorf("no es igual por los dos lados: %v y %v", a, b)
		}
		if c := colorEn(e, int(n/2), int(n/2)); c[0] < 250 {
			t.Errorf("la luz de la foto no está en el centro: %v", c)
		}
		return a[0]
	}
	antes := brillo(m)
	sin := brillo(pintadaEn(t, m, domain.Paso{Tipo: domain.PasoFrecuencias, Params: numeros{"cantidad": 1}, Puntos: []float64{u, v, 8}}))
	if antes < 200 || sin > antes/2 {
		t.Errorf("con la trama el punto brilla %d, y sin ella, %d", antes, sin)
	}
	if e := Espectro(lisa(5, 3, 9, 9, 9, 255)); e.Rect.Dx() != 16 {
		t.Errorf("de una foto diminuta mide %v", e.Rect)
	}
}

// TestUnaTramaEsUnSoloPunto: el más claro es el suyo y no una mancha, que es de donde lo coge
// quien lo toca.
//
// VISTO EN ROJO (2026-12-28) dejando en blanco las trece más fuertes.
func TestUnaTramaEsUnSoloPunto(t *testing.T) {
	t.Parallel()
	m := image.NewNRGBA(image.Rect(0, 0, 256, 128))
	for o := 0; o < len(m.Pix); o += 4 {
		gris := uint8(100 + 50*(o/16%2)) //nolint:gosec // 100 o 150
		copy(m.Pix[o:], []uint8{gris, gris, gris, 255})
	}
	e := Espectro(m) // 128 de lado: 32 ondas en 256 píxeles son 16 más allá del centro
	for x := 67; x < 128; x++ {
		if gris := colorEn(e, x, 64)[0]; (gris == 255) != (x == 80) {
			t.Errorf("a %d del centro brilla %d", x-64, gris)
		}
	}
}

func BenchmarkEspectro(b *testing.B) {
	m := fotoDePrueba(2048, 1365)
	for b.Loop() {
		Espectro(m)
	}
}

// Con pocos cuadros se mira la foto de lado a lado, y no solo una esquina.
//
// VISTO EN ROJO (2026-12-30): con todos los cuadros en el mismo sitio.
func TestConPocosCuadrosSeMiraTodaLaFoto(t *testing.T) {
	t.Parallel()
	m := image.NewNRGBA(image.Rect(0, 0, 900, 100))
	for x := 850; x < 900; x++ {
		m.Pix[m.PixOffset(x, 50)] = 255
	}
	rojo := func(p []uint8) float64 { return float64(p[0]) }
	for _, cuadros := range []int{1, 3, math.MaxInt} {
		suma, n, cuantos := Potencias(m, 64, cuadros, rojo)
		if toca := min(cuadros, 27) * min(cuadros, 2); n != 64 || cuantos != toca {
			t.Fatalf("de %d en %d, y tocan %d", cuantos, n, toca)
		}
		hay := 0.0
		for _, v := range suma {
			hay += v
		}
		if (hay > 0) != (cuadros > 1) {
			t.Errorf("con %d cuadros suma %g", cuadros, hay)
		}
	}
}
