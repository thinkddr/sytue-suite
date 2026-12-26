// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
)

// reconocidaConDudas es una hoja con tres renglones reconocidos: dos palabras dudosas, una
// de la que el reconocedor no dice nada y las demás seguras.
func reconocidaConDudas(t *testing.T, d *PDFDoc) *PDFDoc {
	t.Helper()
	out, err := CapaDeTextoPDF(d, map[int][]TextoReconocido{0: {
		{Texto: "Zaragqza,", Rect: [4]float64{40, 200, 110, 212}, Confianza: 41.7},
		{Texto: "marzo", Rect: [4]float64{114, 200, 150, 212}, Confianza: 96},
		{Texto: "Total", Rect: [4]float64{40, 160, 80, 172}},
		{Texto: "1.2B4,50", Rect: [4]float64{84, 160, 140, 172}, Confianza: confianzaDudosa - 0.1},
		{Texto: "|", Rect: [4]float64{40, 120, 44, 132}, Confianza: 31},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

func dudosas(t *testing.T, d *PDFDoc, todas bool) []PalabraReconocida {
	t.Helper()
	r, err := d.RepasarOCR(nil, todas)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Paginas) == 0 {
		return nil
	}
	return r.Paginas[0].Palabras
}

func dichas(ps []PalabraReconocida) string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Texto
	}
	return strings.Join(out, " ")
}

func corregida(t *testing.T, d *PDFDoc, cambios []CorreccionDeOCR, buenas ...int) *PDFDoc {
	t.Helper()
	out, err := CorregirOCR(d, cambios, buenas)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

func mismaCaja(a, b [4]float64, holgura float64) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > holgura {
			return false
		}
	}
	return true
}

func TestRepasarLoDudosoDelOCR(t *testing.T) {
	t.Parallel()
	for _, giro := range []int{0, 90, 270} {
		hoja := paginaEnBlanco(t, "0 0 400 400", giro)
		d := reconocidaConDudas(t, hoja)
		ps := dudosas(t, d, false)
		if dichas(ps) != "Zaragqza, 1.2B4,50 |" || ps[0].Confianza != 41 || ps[1].Confianza != 84 || ps[0].N != 0 || ps[1].N != 3 {
			t.Fatalf("girada %d: dudosas %+v", giro, ps)
		}
		todas := dudosas(t, d, true)
		if dichas(todas) != "Zaragqza, marzo Total 1.2B4,50 |" || todas[1].Confianza != 0 || todas[2].Confianza != 0 {
			t.Errorf("girada %d: todas %+v", giro, todas)
		}
		if !mismaCaja(ps[0].Rect, [4]float64{40, 200, 110, 212}, 0.1) || !mismaCaja(ps[1].Rect, [4]float64{84, 160, 140, 172}, 0.1) {
			t.Errorf("girada %d: están en %v y %v", giro, ps[0].Rect, ps[1].Rect)
		}
		mismaHoja(t, "con dudas", pintadaRGBA(t, d.buf), pintadaRGBA(t, hoja.buf))

		// Una se corrige, otra se da por buena con el mismo texto y la mancha se quita.
		d2 := corregida(t, d, []CorreccionDeOCR{
			{N: 0, Era: "Zaragqza,", Texto: " Zaragoza,\n"}, {N: 3, Era: "1.2B4,50", Texto: "1.2B4,50"}, {N: 4, Era: "|", Texto: " "},
		})
		if quedan := dudosas(t, d2, false); len(quedan) != 0 {
			t.Errorf("girada %d: aún en duda %+v", giro, quedan)
		}
		nuevas := dudosas(t, d2, true)
		if dichas(nuevas) != "Zaragoza, marzo Total 1.2B4,50" {
			t.Fatalf("girada %d: ahora dice %+v", giro, nuevas)
		}
		for i, w := range nuevas {
			if !mismaCaja(w.Rect, todas[i].Rect, 0.1) {
				t.Errorf("girada %d: «%s» ocupa %v y ocupaba %v", giro, w.Texto, w.Rect, todas[i].Rect)
			}
		}
		if texto, _ := d2.TextoPlano(0); giro == 0 && strings.TrimSpace(texto) != "Zaragoza, marzo\nTotal 1.2B4,50" {
			t.Errorf("se lee %q", texto)
		}
		if !bytes.HasPrefix(d2.buf, d.buf) {
			t.Errorf("girada %d: se ha reescrito el fichero", giro)
		}
		if !slices.Equal(d2.PaginasReconocidas(), []int{0}) {
			t.Errorf("girada %d: ya no se puede volver a reconocer", giro)
		}
	}
}

// Corregir otra vez, y con una palabra más larga: la caja sigue siendo la de la imagen.
func TestCorregirDosVecesNoMueveLaPalabra(t *testing.T) {
	t.Parallel()
	d := reconocidaConDudas(t, paginaEnBlanco(t, "0 0 400 400", 0))
	antes := dudosas(t, d, true)
	d = corregida(t, d, []CorreccionDeOCR{{N: 0, Era: "Zaragqza,", Texto: "En la Zaragoza de 1908, Ω"}})
	d = corregida(t, d, []CorreccionDeOCR{{N: 0, Era: "En la Zaragoza de 1908, Ω", Texto: "Σ"}}, 0)
	ahora := dudosas(t, d, true)
	if dichas(ahora) != "Σ marzo Total 1.2B4,50 |" || len(dudosas(t, d, false)) != 0 {
		t.Fatalf("dice %+v", ahora)
	}
	for i := range ahora {
		if !mismaCaja(ahora[i].Rect, antes[i].Rect, 0.2) {
			t.Errorf("«%s» ocupa %v y ocupaba %v", ahora[i].Texto, ahora[i].Rect, antes[i].Rect)
		}
	}
	if texto, _ := d.TextoPlano(0); strings.TrimSpace(texto) != "Σ marzo\nTotal 1.2B4,50\n|" {
		t.Errorf("se lee %q", texto)
	}
}

// Lo reconocido se repasa igual en una hoja que se enderezó después y en un documento ya
// etiquetado, donde la capa acaba dentro del contenido de la página.
func TestRepasarTrasEnderezarYEtiquetar(t *testing.T) {
	t.Parallel()
	centro := func(r [4]float64) [2]float64 { return [2]float64{(r[0] + r[2]) / 2, (r[1] + r[3]) / 2} }
	d := reconocidaConDudas(t, escaneada(t, []*image.Gray{torcida(hojaEscrita(t), -4, 255)}, "", ""))
	antes := dudosas(t, d, true)
	recta, out := mejorado(t, d, MejoraDeEscaneos{Enderezar: true})
	etiquetado, err := EtiquetarPDF(recta, OpcionesDeEtiquetado{Idioma: "es"})
	if err != nil {
		t.Fatal(err)
	}
	for que, doc := range map[string]*PDFDoc{"enderezado": recta, "y etiquetado": reabrir(t, etiquetado)} {
		ps := dudosas(t, doc, true)
		if dichas(ps) != dichas(antes) || ps[0].Confianza != 41 || ps[1].Confianza != 0 || ps[3].Confianza != 84 {
			t.Fatalf("%s: %+v", que, ps)
		}
		s, c := math.Sincos(out.Giradas[0] * math.Pi / 180)
		for i, w := range ps {
			// La hoja gira sobre su centro, y con ella cada palabra.
			de, a := centro(antes[i].Rect), centro(w.Rect)
			x, y := de[0]-300, de[1]-400
			if x, y = 300+x*c-y*s, 400+x*s+y*c; math.Hypot(a[0]-x, a[1]-y) > 0.1 {
				t.Errorf("%s: «%s» está en %.2f y no en %.2f %.2f", que, w.Texto, a, x, y)
			}
		}
		bien := corregida(t, doc, []CorreccionDeOCR{{N: 0, Era: "Zaragqza,", Texto: "Zaragoza,"}, {N: 4, Era: "|"}}, 0)
		ahora := dudosas(t, bien, true)
		if dichas(ahora) != "Zaragoza, marzo Total 1.2B4,50" || !mismaCaja(ahora[0].Rect, ps[0].Rect, 0.1) || len(dudosas(t, bien, false)) != 0 {
			t.Errorf("%s, y corregido: %+v", que, ahora)
		}
		ls, err := bien.letrasDe(0, false)
		if err != nil || len(ls) == 0 || math.Abs(math.Atan2(ls[0].dirY, ls[0].dirX)*180/math.Pi-out.Giradas[0]) > 0.01 {
			t.Errorf("%s: al corregir se tuerce la palabra: %v %v", que, ls, err)
		}
		mismaHoja(t, que, pintadaRGBA(t, bien.buf), pintadaRGBA(t, doc.buf))
	}
}

func TestCorregirUnDocumentoFirmado(t *testing.T) {
	t.Parallel()
	d := reabrir(t, firmadoConFormulario(t))
	cambio := []CorreccionDeOCR{{Era: "a", Texto: "b"}}
	if _, err := CorregirOCR(d, cambio, nil); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("sin preguntar: %v", err)
	}
	d.PermitirInvalidarFirmas()
	if _, err := CorregirOCR(d, cambio, nil); !errors.Is(err, errCapaCambiada) {
		t.Errorf("con permiso: %v", err)
	}
}

func TestCorregirLoQueNoSePuede(t *testing.T) {
	t.Parallel()
	d := reconocidaConDudas(t, docDePrueba(t, "membrete", "otra"))
	for que, c := range map[string]CorreccionDeOCR{
		"ya no dice eso":   {N: 0, Era: "Zaragoza,", Texto: "x"},
		"no hay tantas":    {N: 5, Era: "", Texto: "x"},
		"antes de primera": {N: -1, Era: "", Texto: "x"},
		"sin capa":         {Pagina: 1, N: 0, Era: "otra", Texto: "x"},
	} {
		if _, err := CorregirOCR(d, []CorreccionDeOCR{c}, nil); !errors.Is(err, errCapaCambiada) {
			t.Errorf("%s: %v", que, err)
		}
	}
	var mal *InputError
	for que, hacer := range map[string]func() error{
		"nada":             func() error { _, err := CorregirOCR(d, nil, nil); return err },
		"nada que aceptar": func() error { _, err := CorregirOCR(d, nil, []int{1}); return err },
		"página de más":    func() error { _, err := CorregirOCR(d, nil, []int{2}); return err },
		"página negativa":  func() error { _, err := CorregirOCR(d, []CorreccionDeOCR{{Pagina: -1}}, nil); return err },
		"larguísima": func() error {
			_, err := CorregirOCR(d, []CorreccionDeOCR{{Era: "Zaragqza,", Texto: strings.Repeat("ñ", maxLargoDeCorreccion+1)}}, nil)
			return err
		},
		"demasiadas":     func() error { _, err := CorregirOCR(d, make([]CorreccionDeOCR, maxCorrecciones+1), nil); return err },
		"repasar de más": func() error { _, err := d.RepasarOCR([]int{2}, false); return err },
	} {
		if err := hacer(); !errors.As(err, &mal) {
			t.Errorf("%s: %v", que, err)
		}
	}
	if texto, _ := corregida(t, d, []CorreccionDeOCR{{Era: "Zaragqza,", Texto: "Zaragoza,"}}).TextoPlano(0); !strings.Contains(texto, "membrete") || !strings.Contains(texto, "Zaragoza,") {
		t.Errorf("tras corregir se lee %q", texto)
	}
}
