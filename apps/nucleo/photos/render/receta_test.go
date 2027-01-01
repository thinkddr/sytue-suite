// SPDX-License-Identifier: Apache-2.0
package render

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Los MISMOS vectores que apps/frontend/apps/photos/src/editor/capas.test.ts:
// si un lado cambia una fórmula, el otro lo delata.

func pixel(t *testing.T, img image.Image, x, y int) (uint8, uint8, uint8) {
	t.Helper()
	c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	return c.R, c.G, c.B
}

// cerca admite ±1: la salida es de 8 bits y un valor que cae en x,5 redondea
// hacia un lado u otro según el ruido de coma flotante. Es la misma tolerancia
// que `toBeCloseTo` en el test del navegador.
func cerca(t *testing.T, que string, tengo, quiero uint8) {
	t.Helper()
	if d := int(tengo) - int(quiero); d < -1 || d > 1 {
		t.Fatalf("%s: %d, quería %d (±1)", que, tengo, quiero)
	}
}

func uno(c color.NRGBA) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	m.Set(0, 0, c)
	return m
}

func receta(pasos ...domain.Paso) domain.Receta {
	return domain.Receta{Version: domain.VersionReceta, Pasos: pasos}
}

func TestColor_exposicionDoblaLaLuz(t *testing.T) {
	t.Parallel()
	out := AplicarReceta(t.Context(), uno(color.NRGBA{64, 64, 64, 255}),
		receta(domain.Paso{Tipo: domain.PasoExposicion, Params: map[string]float64{"valor": 1}}))
	r, _, _ := pixel(t, out, 0, 0)
	cerca(t, "exposición +1 sobre 64", r, 128)
}

func TestColor_contrasteNoMueveElGrisMedio(t *testing.T) {
	t.Parallel()
	out := AplicarReceta(t.Context(), uno(color.NRGBA{191, 64, 128, 255}),
		receta(domain.Paso{Tipo: domain.PasoContraste, Params: map[string]float64{"valor": 1}}))
	r, g, b := pixel(t, out, 0, 0)
	cerca(t, "contraste +1, rojo", r, 255)
	cerca(t, "contraste +1, verde", g, 0)
	cerca(t, "contraste +1, azul (gris medio, no se mueve)", b, 128)
}

func TestColor_saturacionMenosUnoDejaGrisRec709(t *testing.T) {
	t.Parallel()
	out := AplicarReceta(t.Context(), uno(color.NRGBA{230, 51, 26, 255}),
		receta(domain.Paso{Tipo: domain.PasoSaturacion, Params: map[string]float64{"valor": -1}}))
	r, g, b := pixel(t, out, 0, 0)
	quiero := a8(luminancia(230.0/255, 51.0/255, 26.0/255))
	if r != g || g != b {
		t.Fatalf("saturación −1 debía dar gris, dio (%d,%d,%d)", r, g, b)
	}
	cerca(t, "saturación −1, gris Rec.709", r, quiero)
}

func TestColor_temperaturaCalidaSubeRojoBajaAzul(t *testing.T) {
	t.Parallel()
	out := AplicarReceta(t.Context(), uno(color.NRGBA{128, 128, 128, 255}),
		receta(domain.Paso{Tipo: domain.PasoTemperatura, Params: map[string]float64{"valor": 1}}))
	r, g, b := pixel(t, out, 0, 0)
	if r <= 128 || g != 128 || b >= 128 {
		t.Fatalf("temperatura +1 sobre gris: (%d,%d,%d)", r, g, b)
	}
}

func TestColor_seRecortaAlFinalNoEntrePasos(t *testing.T) {
	t.Parallel()
	out := AplicarReceta(t.Context(), uno(color.NRGBA{128, 128, 128, 255}), receta(
		domain.Paso{Tipo: domain.PasoExposicion, Params: map[string]float64{"valor": 2}},
		domain.Paso{Tipo: domain.PasoExposicion, Params: map[string]float64{"valor": -2}},
	))
	r, _, _ := pixel(t, out, 0, 0)
	cerca(t, "+2 y −2 pasos vuelven al origen (¿se recortó entre pasos?)", r, 128)
}

func TestGeometria_recorteGiroYEspejoEnOrden(t *testing.T) {
	t.Parallel()
	// 2×1: rojo | azul. Recortar la mitad derecha deja azul; girar 90 lo pone 1×1
	// igual; el espejo no cambia un píxel. Luego el orden: girar 90 el 2×1 entero
	// da 1×2 con rojo ARRIBA; espejar en vertical lo baja.
	src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.NRGBA{255, 0, 0, 255})
	src.Set(1, 0, color.NRGBA{0, 0, 255, 255})

	out := AplicarReceta(t.Context(), src, receta(domain.Paso{
		Tipo:   domain.PasoRecorte,
		Params: map[string]float64{"x": 0.5, "y": 0, "ancho": 0.5, "alto": 1},
	}))
	if out.Bounds().Dx() != 1 || out.Bounds().Dy() != 1 {
		t.Fatalf("recorte de la mitad: %v", out.Bounds())
	}
	if _, _, b := pixel(t, out, 0, 0); b != 255 {
		t.Fatalf("la mitad derecha era azul")
	}

	out = AplicarReceta(t.Context(), src, receta(
		domain.Paso{Tipo: domain.PasoGiro, Params: map[string]float64{"grados": 90}},
		domain.Paso{Tipo: domain.PasoEspejo, Eje: "v"},
	))
	if out.Bounds().Dx() != 1 || out.Bounds().Dy() != 2 {
		t.Fatalf("giro de 90 sobre 2×1 debía dar 1×2, dio %v", out.Bounds())
	}
	if r, _, _ := pixel(t, out, 0, 1); r != 255 {
		t.Fatalf("tras girar (rojo arriba) y espejar en vertical, el rojo debía quedar abajo")
	}
}

func TestReceta_vaciaDevuelveLaMismaImagen(t *testing.T) {
	t.Parallel()
	src := uno(color.NRGBA{1, 2, 3, 255})
	if AplicarReceta(t.Context(), src, domain.RecetaVacia()) != image.Image(src) {
		t.Fatal("la receta vacía debe devolver la imagen sin copiar")
	}
}

// Las medidas de una foto enderezada son las del navegador (`editor/ajustes.test.ts`):
// los mismos casos, que viven con la app nativa.
func TestCajaEnderezada(t *testing.T) {
	t.Parallel()
	datos, err := os.ReadFile("../../../fyne/apps/photos/testdata/enderezar.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct {
		Ancho, Alto int
		Grados      float64
		Queda       [2]int
	}
	if err := json.Unmarshal(datos, &casos); err != nil {
		t.Fatal(err)
	}
	for _, c := range casos {
		w, h := CajaEnderezada(c.Ancho, c.Alto, c.Grados)
		if [2]int{w, h} != c.Queda {
			t.Errorf("%dx%d a %g°: %dx%d, quería %v", c.Ancho, c.Alto, c.Grados, w, h, c.Queda)
		}
	}
}

// Enderezar no deja esquinas vacías, gira en el sentido del reloj y a 0 no toca nada.
func TestEnderezar(t *testing.T) {
	t.Parallel()
	blanca := image.NewNRGBA(image.Rect(0, 0, 97, 61))
	draw.Draw(blanca, blanca.Rect, image.White, image.Point{}, draw.Src)
	paso := func(g float64) domain.Receta {
		return receta(domain.Paso{Tipo: domain.PasoEnderezar, Params: map[string]float64{"grados": g}})
	}
	if AplicarReceta(t.Context(), blanca, paso(0)) != image.Image(blanca) {
		t.Fatal("a 0 grados no es la misma imagen")
	}
	for _, g := range []float64{-45, -15, -7.5, 0.5, 3, 15, 31, 45} {
		out := AplicarReceta(t.Context(), blanca, paso(g))
		b := out.Bounds()
		for y := range b.Dy() {
			for x := range b.Dx() {
				if r, _, _, a := out.At(x, y).RGBA(); a != 0xffff || r != 0xffff {
					t.Fatalf("%g°: hueco en %d,%d de %v", g, x, y, b)
				}
			}
		}
	}
	// Mitad de arriba roja: al girar en el sentido del reloj, el borde baja por la derecha.
	mitad := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	draw.Draw(mitad, mitad.Rect, image.White, image.Point{}, draw.Src)
	draw.Draw(mitad, image.Rect(0, 0, 100, 50), image.NewUniform(color.NRGBA{255, 0, 0, 255}), image.Point{}, draw.Src)
	out := AplicarReceta(t.Context(), mitad, paso(10))
	b := out.Bounds()
	_, izq, _ := pixel(t, out, 2, b.Dy()/2)
	_, der, _ := pixel(t, out, b.Dx()-3, b.Dy()/2)
	if izq != 255 || der != 0 {
		t.Fatalf("gira al revés: verde a la izquierda %d y a la derecha %d", izq, der)
	}
	if paso(45).Valida() != nil || paso(-45).Valida() != nil || paso(45.1).Valida() == nil {
		t.Fatal("el rango no es -45..45")
	}
}

// Una receta sin enderezar da los mismos bytes y la misma huella que antes de que el
// paso existiera: los de este test se calcularon con el código anterior.
func TestSinEnderezarNadaCambia(t *testing.T) {
	t.Parallel()
	img := image.NewNRGBA(image.Rect(0, 0, 40, 24))
	for i := range img.Pix {
		img.Pix[i] = uint8(i * 7)
		if i%4 == 3 {
			img.Pix[i] = 255
		}
	}
	r := receta(
		domain.Paso{Tipo: domain.PasoGiro, Params: map[string]float64{"grados": 90}},
		domain.Paso{Tipo: domain.PasoRecorte, Params: map[string]float64{"x": 0.1, "y": 0.2, "ancho": 0.5, "alto": 0.5}},
		domain.Paso{Tipo: domain.PasoEspejo, Eje: "h"},
		domain.Paso{Tipo: domain.PasoExposicion, Params: map[string]float64{"valor": 0.3}},
		domain.Paso{Tipo: domain.PasoTemperatura, Params: map[string]float64{"valor": -0.4}},
	)
	out := AplicarReceta(t.Context(), img, r).(*image.NRGBA)
	h, err := r.Huella()
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%s %v %x", h, out.Rect.Size(), sha256.Sum256(out.Pix)); got != sinEnderezar {
		t.Fatalf("cambia: %s", got)
	}
}

const sinEnderezar = "98c89ac2d0c3 (12,20) c7cc9db0d41a28a83d5540ba43815163e49f5d68c98141ca1e164b819be88ef6"
