// SPDX-License-Identifier: Apache-2.0

package pdf

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

// selloDeDos es un sello de 200×100 con la mitad de arriba roja y la de abajo azul.
func selloDeDos(t *testing.T, rect [4]float64) Anotacion {
	t.Helper()
	return Anotacion{Tipo: AnotSello, Rect: rect, Texto: "cuño", Color: azulDeComentario, Imagen: pngDeDos(t, 200, 100)}
}

// La imagen entra entera, sin deformarse, y el sello mide lo que ella: en lo que sobra de la
// caja marcada no hay nada que pulsar.
func TestUnSelloQueEsUnaImagen(t *testing.T) {
	t.Parallel()
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), selloDeDos(t, [4]float64{40, 40, 240, 240}))
	leido := d.AnotacionesDelDocumento()[0]
	if leido.Rect != [4]float64{40, 90, 240, 190} || leido.Texto != "cuño" || leido.Tipo != "Stamp" {
		t.Errorf("queda %+v", leido)
	}
	dict := d.comentariosEnumerados()[0].dict
	if dict["C"] != nil || dict["Name"] != pdfName("SytueImage") {
		t.Errorf("color %v, nombre %v", dict["C"], dict["Name"])
	}
	for p, quiero := range map[[2]int][3]float64{{50, 180}: {1, 0, 0}, {230, 150}: {1, 0, 0}, {50, 100}: {0, 0, 1}, {50, 80}: {1, 1, 1}, {50, 200}: {1, 1, 1}} {
		if got := colorVisto(t, d, p[0], p[1]); !parecido(got, quiero, 1) {
			t.Errorf("en %v se ve %v", p, got)
		}
	}
}

// En una hoja girada, derecho como se ve.
func TestSelloDeImagenEnUnaHojaGirada(t *testing.T) {
	t.Parallel()
	for _, giro := range []int{90, 180, 270} {
		d := comentado(t, paginaEnBlanco(t, "0 0 400 300", giro), selloDeDos(t, [4]float64{40, 40, 240, 240}))
		quiero := [4]float64{40, 90, 240, 190}
		if giro != 180 {
			quiero = [4]float64{90, 40, 190, 240}
		}
		if got := d.AnotacionesDelDocumento()[0].Rect; got != quiero {
			t.Errorf("a %d grados mide %v", giro, got)
		}
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		// La primera fila con tinta es de la mitad de arriba, y ocupa todo el ancho.
		ancho := 0
		for y := 0; y < img.Bounds().Dy() && ancho == 0; y++ {
			for x := range img.Bounds().Dx() {
				if c := img.RGBAAt(x, y); c.R > 250 && c.G < 5 && c.B < 5 {
					ancho++
				}
			}
		}
		if ancho != 200 {
			t.Errorf("a %d grados la fila de arriba mide %d de rojo", giro, ancho)
		}
	}
}

func TestOpacidadDeUnSelloDeImagen(t *testing.T) {
	t.Parallel()
	poner := func(v float64) *PDFDoc {
		a := selloDeDos(t, [4]float64{40, 40, 240, 140})
		a.Opacidad = v
		return comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), a)
	}
	for _, de := range []float64{0.4, 1} {
		for _, a := range []float64{0.4, 0.8, 1} {
			m := cambiado(t, poner(de), conAspecto(0, PropiedadesDeComentario{Opacidad: &a}))
			if got := colorVisto(t, m, 100, 120); !parecido(got, [3]float64{1, 0, 0}, a) {
				t.Errorf("de %v a %v se ve %v", de, a, got)
			}
		}
	}
	// Lo que es transparente en la imagen lo es en la página.
	calado := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	for i := range 50 * 100 {
		calado.SetNRGBA(i%100, i/100, color.NRGBA{G: 255, A: 255})
	}
	var b bytes.Buffer
	if err := png.Encode(&b, calado); err != nil {
		t.Fatal(err)
	}
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0),
		Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{0, 0, 400, 300}, Color: rojoDeComentario, ColorInterior: &rojoDeComentario},
		Anotacion{Tipo: AnotSello, Rect: [4]float64{40, 40, 140, 140}, Imagen: b.Bytes()})
	if arriba, abajo := colorVisto(t, d, 90, 120), colorVisto(t, d, 90, 60); !parecido(arriba, [3]float64{0, 1, 0}, 1) || !parecido(abajo, rojoDeComentario, 1) {
		t.Errorf("arriba %v, abajo %v", arriba, abajo)
	}
}

// Mover un sello de imagen o cambiarle el texto no lo vuelve un sello escrito.
func TestCambiarUnSelloDeImagenConservaSuImagen(t *testing.T) {
	t.Parallel()
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), selloDeDos(t, [4]float64{40, 40, 240, 140}))
	otro := "otro"
	cambio := ComentarioCambiado{Indice: 0, Texto: &otro, Rect: &[4]float64{100, 150, 300, 250}}
	m := cambiado(t, d, cambio)
	if got := m.AnotacionesDelDocumento()[0]; got.Texto != otro || got.Rect != *cambio.Rect {
		t.Errorf("queda %+v", got)
	}
	if arriba, abajo := colorVisto(t, m, 200, 240), colorVisto(t, m, 200, 160); !parecido(arriba, [3]float64{1, 0, 0}, 1) || !parecido(abajo, [3]float64{0, 0, 1}, 1) {
		t.Errorf("se ve %v y %v", arriba, abajo)
	}
}

// En un PDF/A con las marcas de antes la imagen no cuesta la declaración.
func TestSelloDeImagenEnUnPDFA(t *testing.T) {
	t.Parallel()
	for _, parte := range []string{"2", "3"} {
		d := comentado(t, pdfADePrueba(t, parte, "B", 3, false), selloDeDos(t, [4]float64{40, 40, 240, 140}))
		if d.DeclaraPDFA() == "" {
			t.Errorf("PDF/A-%s deja de declararse", parte)
		}
	}
}

func TestLoQueNoEsUnSelloDeImagen(t *testing.T) {
	t.Parallel()
	d := paginaEnBlanco(t, "0 0 400 300", 0)
	poner := func(tipo, imagen string) error {
		_, err := ApplyAnnotationOperation(d, AnnotationOperationInput{Fields: map[string]string{
			"op": "poner", "anotaciones": fmt.Sprintf(`[{"pagina":0,"tipo":%q,"rect":[10,10,110,60],"imagen":%q}]`, tipo, imagen),
		}})
		return err
	}
	buena := base64.StdEncoding.EncodeToString(pngDeDos(t, 20, 10))
	if err := poner("sello", buena); err != nil {
		t.Error(err)
	}
	if err := poner("rectangulo", buena); err == nil || !strings.Contains(err.Error(), "stamp") {
		t.Errorf("un rectángulo con imagen da %v", err)
	}
	for _, mala := range []string{base64.StdEncoding.EncodeToString([]byte("no es una imagen")), "***"} {
		if poner("sello", mala) == nil {
			t.Errorf("con %q se pone", mala)
		}
	}
}
