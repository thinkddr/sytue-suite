// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"encoding/binary"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestElNumeroDeLaBarraCabe(t *testing.T) {
	for n, quiero := range map[int]string{-3: "", 0: "", 1: "1", 9: "9", 10: "9+", 4321: "9+"} {
		if s := textoInsignia(n); s != quiero {
			t.Errorf("%d se pinta %q y no %q", n, s, quiero)
		}
	}
}

// El círculo deja las esquinas transparentes, es rojo y lleva una cifra blanca centrada. Con
// cada número y a cada escala.
func TestLaInsigniaEsUnCirculoConSuCifra(t *testing.T) {
	if dibujarInsignia(0, 16) != nil {
		t.Error("sin nada sin leer se dibuja una insignia")
	}
	for _, lado := range []int{16, 20, 32, 64} {
		for _, n := range []int{1, 8, 25} {
			img := dibujarInsignia(n, lado)
			if img.Bounds() != image.Rect(0, 0, lado, lado) {
				t.Fatalf("mide %v y no %d", img.Bounds(), lado)
			}
			en := func(x, y int) color.NRGBA { return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA) }
			if a := en(0, 0).A; a != 0 {
				t.Errorf("%d a %d: la esquina no es transparente (%d)", n, lado, a)
			}
			if c := en(lado/2, 1); c.R < 0xB0 || c.G > 0x60 || c.A < 0xE0 {
				t.Errorf("%d a %d: el borde de arriba no es rojo: %v", n, lado, c)
			}
			tinta := image.Rectangle{}
			for y := range lado {
				for x := range lado {
					if c := en(x, y); c.A > 0xF0 && c.G > 0xA0 {
						tinta = tinta.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			if tinta.Empty() {
				t.Errorf("%d a %d: no lleva cifra", n, lado)
				continue
			}
			margen := max(lado/10, 1)
			if tinta.Min.X < margen || tinta.Min.Y < margen || tinta.Max.X > lado-margen || tinta.Max.Y > lado-margen {
				t.Errorf("%d a %d: la cifra se sale: %v", n, lado, tinta)
			}
			if d := tinta.Min.Y + tinta.Max.Y - lado; d < -lado/8-1 || d > lado/8+1 {
				t.Errorf("%d a %d: la cifra no está centrada: %v", n, lado, tinta)
			}
		}
	}
}

// Los bytes son los que lee CreateIconFromResourceEx: el alto contado dos veces, los píxeles
// en BGRA empezando por la fila de ABAJO y la máscara detrás. VISTO EN ROJO con el alto sin
// doblar y con las filas al derecho.
func TestElIconoVaComoEnUnEjecutable(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	img.SetNRGBA(0, 0, color.NRGBA{R: 1, G: 2, B: 3, A: 4})
	img.SetNRGBA(0, 1, color.NRGBA{R: 5, G: 6, B: 7, A: 8})
	b := iconoRecurso(img)
	if n := 40 + 3*2*4 + 2*4; len(b) != n {
		t.Fatalf("son %d bytes y no %d", len(b), n)
	}
	u32 := func(i int) uint32 { return binary.LittleEndian.Uint32(b[i:]) }
	if u32(0) != 40 || u32(4) != 3 || u32(8) != 4 || binary.LittleEndian.Uint16(b[12:]) != 1 || binary.LittleEndian.Uint16(b[14:]) != 32 {
		t.Errorf("la cabecera es %v", b[:40])
	}
	if p := [4]byte(b[40:]); p != [4]byte{7, 6, 5, 8} {
		t.Errorf("el primer píxel es %v y no el de abajo a la izquierda", p)
	}
	if p := [4]byte(b[52:]); p != [4]byte{3, 2, 1, 4} {
		t.Errorf("la segunda fila empieza por %v", p)
	}
}

func TestElNumeroTambienSeLee(t *testing.T) {
	t.Cleanup(func() { describir.Store(nil) })
	if s := descripcionInsignia(3); s != "3" {
		t.Errorf("sin quien lo describa se lee %q", s)
	}
	DescribirInsignia(func(n int) string { return strings.Repeat("x", n) })
	if descripcionInsignia(12) != "xxxxxxxxxxxx" || descripcionInsignia(0) != "" {
		t.Error("no se lee lo que ha dicho la app")
	}
}

func TestLaMiniaturaSoloLlevaBotonesQueSeVen(t *testing.T) {
	ico := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	bs := []BotonMiniatura{
		{ID: "micro", Titulo: "Silenciar", Icono: ico},
		{ID: "", Titulo: "Sin identificador", Icono: ico},
		{ID: "x", Titulo: "", Icono: ico},
		{ID: "y", Titulo: "Sin icono"},
		{ID: "colgar", Titulo: "Salir", Icono: ico},
	}
	r := botonesDeMiniatura(bs)
	if len(r) != 2 || r[0].ID != "micro" || r[1].ID != "colgar" {
		t.Fatalf("se pintan %+v", r)
	}
	if id, ok := pulsadoEnMiniatura(r, primerBotonMiniatura+1); !ok || id != "colgar" {
		t.Errorf("el segundo es %q, %v", id, ok)
	}
	// Uno que no está puesto: el mensaje lo puede mandar cualquier programa.
	for _, n := range []int{0, primerBotonMiniatura - 1, primerBotonMiniatura + 2} {
		if id, ok := pulsadoEnMiniatura(r, n); ok {
			t.Errorf("el botón %d, que no está, es %q", n, id)
		}
	}
	for len(bs) < 20 {
		bs = append(bs, bs[0])
	}
	if n := len(botonesDeMiniatura(bs)); n != maxMiniatura {
		t.Errorf("se piden %d botones", n)
	}
}

// El título cabe con su cero al final por largo que sea.
func TestElTituloDeLaMiniaturaAcabaEnCero(t *testing.T) {
	largo := make([]uint16, 400)
	for i := range largo {
		largo[i] = 'a'
	}
	if x := tituloMiniatura(largo); x[258] != 'a' || x[259] != 0 {
		t.Errorf("acaba en %v", x[256:])
	}
}

func TestMiniaturaRespetaElUltimoCaracterUTF16(t *testing.T) {
	u := make([]uint16, 260)
	u[258], u[259] = 0xd83d, 0xdcc4
	if x := tituloMiniatura(u); x[258] != 0 {
		t.Fatal("queda medio carácter")
	}
	if x := tituloMiniatura(u[1:]); x[257] != 0xd83d || x[258] != 0xdcc4 || x[259] != 0 {
		t.Fatal("se perdió una pareja completa")
	}
}
