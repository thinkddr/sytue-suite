// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

// trazosDe son los de un comentario del lápiz, redondeados.
func trazosDe(d *PDFDoc, i int) string {
	l := &lienzo{d: d}
	lista, _ := d.resolver(d.comentariosEnumerados()[i].dict["InkList"]).(pdfArray)
	out := make([]string, 0, len(lista))
	for _, t := range lista {
		var pts []string
		for _, v := range l.reales(t) {
			pts = append(pts, fmt.Sprintf("%.4g", v))
		}
		out = append(out, strings.Join(pts, " "))
	}
	return strings.Join(out, " | ")
}

// La goma parte el trazo por donde pasa, contando con lo ancho que es, y deja quieto lo demás.
func TestLaGomaParteElTrazo(t *testing.T) {
	t.Parallel()
	recto := [][2]float64{{20, 50}, {120, 50}}
	codo := [][2]float64{{20, 50}, {120, 50}, {120, 150}}
	for _, c := range []struct {
		que    string
		trazos [][][2]float64
		goma   PasadaDeGoma
		quiero string
	}{
		{"un toque en medio", [][][2]float64{recto}, PasadaDeGoma{Puntos: [][2]float64{{70, 50}}, Radio: 5}, "20 50 64 50 | 76 50 120 50"},
		{"cruzándolo", [][][2]float64{recto}, PasadaDeGoma{Puntos: [][2]float64{{70, 90}, {70, 10}}, Radio: 5}, "20 50 64 50 | 76 50 120 50"},
		{"en diagonal", [][][2]float64{recto}, PasadaDeGoma{Puntos: [][2]float64{{60, 40}, {80, 60}}, Radio: 5}, "20 50 61.51 50 | 78.49 50 120 50"},
		{"a lo largo", [][][2]float64{recto}, PasadaDeGoma{Puntos: [][2]float64{{50, 52}, {90, 52}}, Radio: 5}, "20 50 44.34 50 | 95.66 50 120 50"},
		{"por un extremo", [][][2]float64{recto}, PasadaDeGoma{Puntos: [][2]float64{{118, 50}}, Radio: 5}, "20 50 112 50"},
		{"casi entero", [][][2]float64{recto}, PasadaDeGoma{Puntos: [][2]float64{{26.4, 50}, {120, 50}}, Radio: 5}, ""},
		{"en la esquina", [][][2]float64{codo}, PasadaDeGoma{Puntos: [][2]float64{{120, 50}}, Radio: 5}, "20 50 114 50 | 120 56 120 150"},
		{"uno de dos", [][][2]float64{recto, codo}, PasadaDeGoma{Puntos: [][2]float64{{120, 100}}, Radio: 5}, "20 50 120 50 | 20 50 120 50 120 94 | 120 106 120 150"},
		{"un punto", [][][2]float64{{{20, 50}}, recto}, PasadaDeGoma{Puntos: [][2]float64{{20, 53}}, Radio: 5}, "25.2 50 120 50"},
		{"dos veces por el mismo sitio", [][][2]float64{recto}, PasadaDeGoma{Puntos: [][2]float64{{70, 90}, {70, 10}, {70, 90}}, Radio: 5}, "20 50 64 50 | 76 50 120 50"},
		{"de delante atrás", [][][2]float64{recto}, PasadaDeGoma{Puntos: [][2]float64{{100, 50}, {100, 90}, {40, 90}, {40, 50}}, Radio: 5}, "20 50 34 50 | 46 50 94 50 | 106 50 120 50"},
		{"volviendo por dentro", [][][2]float64{recto}, PasadaDeGoma{Puntos: [][2]float64{{50, 50}, {90, 50}, {70, 90}, {70, 50}}, Radio: 5}, "20 50 44 50 | 96 50 120 50"},
	} {
		d := comentado(
			t, paginaEnBlanco(t, "0 0 400 300", 0),
			Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{10, 10, 200, 200}},
			Anotacion{Tipo: AnotTinta, Trazos: c.trazos, Grosor: 2, Color: rojoDeComentario},
		)
		out, err := BorrarTrazosPDF(d, []PasadaDeGoma{c.goma})
		if err != nil {
			t.Errorf("%s: %v", c.que, err)
			continue
		}
		queda := reabrir(t, out)
		if c.quiero == "" {
			if got := queda.AnotacionesDelDocumento(); len(got) != 1 || got[0].Tipo != "Square" {
				t.Errorf("%s: quedan %+v", c.que, got)
			}
			continue
		}
		if got := trazosDe(queda, 1); got != c.quiero {
			t.Errorf("%s: queda %s; quería %s", c.que, got, c.quiero)
		}
		// Se ve lo que queda, y la caja es la suya.
		caja, _ := tintaDe(t, queda, rojoDeComentario)
		r := queda.AnotacionesDelDocumento()[1].Rect
		if math.Abs(float64(caja.Min.X)-r[0]) > 3 || math.Abs(float64(caja.Max.X)-r[2]) > 3 || math.Abs(float64(caja.Max.Y)-r[3]) > 3 {
			t.Errorf("%s: se ve en %v y la caja es %v", c.que, caja, r)
		}
	}
}

// Lo que se ve donde pasó la goma vuelve a ser el papel.
func TestDondePasaLaGomaNoQuedaTinta(t *testing.T) {
	t.Parallel()
	garabato := make([][2]float64, 0, 200)
	for i := range 200 {
		garabato = append(garabato, [2]float64{20 + float64(i), 80 + 40*math.Sin(float64(i)/7)})
	}
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotTinta, Trazos: [][][2]float64{garabato}, Grosor: 6, Color: rojoDeComentario})
	goma := PasadaDeGoma{Puntos: [][2]float64{{10, 80}, {110, 95}, {230, 60}}, Radio: 8}
	out, err := BorrarTrazosPDF(d, []PasadaDeGoma{goma})
	if err != nil {
		t.Fatal(err)
	}
	img := pintadaRGBA(t, out)
	quedan := 0
	for y := range img.Rect.Dy() {
		for x := range img.Rect.Dx() {
			if p := img.RGBAAt(x, y); p.G > 200 {
				continue
			}
			quedan++
			c := [2]float64{float64(x) + 0.5, float64(img.Rect.Dy()-y) - 0.5}
			for i := 1; i < len(goma.Puntos); i++ {
				if q := tramoCerca(c, c, goma.Puntos[i-1], goma.Puntos[i], goma.Radio-1); q[0] <= q[1] {
					t.Fatalf("queda tinta en %v", c)
				}
			}
		}
	}
	if quedan < 1000 {
		t.Errorf("solo quedan %d puntos", quedan)
	}
}

func TestLaGomaBorraVariosYSoloDeSuPagina(t *testing.T) {
	t.Parallel()
	raya := [][][2]float64{{{20, 50}, {80, 50}}}
	d := docConIndice(t, "", `<< /Type /Outlines >>`)
	d = comentado(
		t, d,
		Anotacion{Tipo: AnotTinta, Trazos: raya, Grosor: 2},
		Anotacion{Tipo: AnotTinta, Trazos: [][][2]float64{{{48, 50}, {52, 50}}}, Grosor: 2},
		Anotacion{Tipo: AnotTinta, Pagina: 1, Trazos: raya, Grosor: 2},
		Anotacion{Tipo: AnotTinta, Pagina: 2, Trazos: raya, Grosor: 2},
	)
	out, err := BorrarTrazosPDF(d, []PasadaDeGoma{
		{Puntos: [][2]float64{{50, 50}}, Radio: 5},
		{Pagina: 1, Puntos: [][2]float64{{20, 50}, {80, 50}}, Radio: 5},
	})
	if err != nil {
		t.Fatal(err)
	}
	queda := reabrir(t, out)
	if n := len(queda.AnotacionesDelDocumento()); n != 2 {
		t.Fatalf("quedan %d", n)
	}
	if a, b := trazosDe(queda, 0), trazosDe(queda, 1); a != "20 50 44 50 | 56 50 80 50" || b != "20 50 80 50" {
		t.Errorf("quedan %q y %q", a, b)
	}
}

// La goma borra donde se ve el trazo, aunque sus puntos digan otro sitio, y uno sin puntos no
// deja un comentario sin nada.
func TestLaGomaEnUnTrazoAjeno(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "", "/Annots [5 0 R]",
		"<< /Type /Annot /Subtype /Ink /Rect [10 40 90 60] /InkList [[] [220 140 300 160]] /AP << /N 6 0 R >> >>",
		"<< /Type /XObject /Subtype /Form /BBox [0 0 80 20] /Length 18 >>\nstream\n0 0 m 80 20 l S  \nendstream"))
	out, err := BorrarTrazosPDF(d, []PasadaDeGoma{{Puntos: [][2]float64{{50, 50}}, Radio: 5}})
	if err != nil {
		t.Fatal(err)
	}
	if got := trazosDe(reabrir(t, out), 0); strings.Count(got, "|") != 1 {
		t.Errorf("queda %q", got)
	}
	out, err = BorrarTrazosPDF(d, []PasadaDeGoma{{Puntos: [][2]float64{{0, 50}, {100, 50}}, Radio: 15}})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(reabrir(t, out).AnotacionesDelDocumento()); n != 0 {
		t.Errorf("borrado entero, quedan %d", n)
	}
}

func TestLaGomaQueNoBorraLoDice(t *testing.T) {
	t.Parallel()
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotLinea, Puntos: [][2]float64{{20, 50}, {120, 50}}},
		Anotacion{Tipo: AnotTinta, Trazos: [][][2]float64{{{20, 150}, {120, 150}}}})
	toque := func(pagina int, x, y, radio float64) []PasadaDeGoma {
		return []PasadaDeGoma{{Pagina: pagina, Puntos: [][2]float64{{x, y}}, Radio: radio}}
	}
	for que, pasadas := range map[string][]PasadaDeGoma{
		"sin puntos": {{Radio: 5}}, "sin nada": nil, "otra página": toque(1, 0, 0, 5), "sin radio": toque(0, 70, 150, 0),
		"enorme": toque(0, 70, 150, 1000), "infinito": toque(0, math.Inf(1), 150, 5), "demasiados": {{Radio: 5, Puntos: make([][2]float64, maxPuntosDeGoma+1)}},
	} {
		if _, err := BorrarTrazosPDF(d, pasadas); err == nil || errors.Is(err, ErrNadaQueBorrar) {
			t.Errorf("%s: %v", que, err)
		}
	}
	if _, err := BorrarTrazosPDF(d, toque(0, 70, 50, 5)); !errors.Is(err, ErrNadaQueBorrar) {
		t.Errorf("sobre una línea: %v", err)
	}
	bloqueada := reabrir(t, pdfConContenido(t, "", "/Annots [5 0 R]", "<< /Type /Annot /Subtype /Ink /Rect [10 40 90 60] /InkList [[20 50 80 50]] /F 132 >>"))
	if _, err := BorrarTrazosPDF(bloqueada, toque(0, 50, 50, 5)); !errors.Is(err, ErrComentarioBloqueado) {
		t.Errorf("bloqueada: %v", err)
	}
}

// Lo que estaba firmado no se borra sin preguntar; lo que se dibujó después, sí.
func TestLaGomaYLasFirmas(t *testing.T) {
	t.Parallel()
	certPEM, clavePEM := identidadDePrueba(t)
	raya := func(y float64) Anotacion {
		return Anotacion{Tipo: AnotTinta, Trazos: [][][2]float64{{{20, y}, {80, y}}}}
	}
	d := comentado(t, conDosCapas(t), raya(20))
	firmado, err := FirmarIncrementalPDF(d, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	d = comentado(t, reabrir(t, firmado), raya(60), raya(70))
	pasada := func(desde, hasta float64) []PasadaDeGoma {
		return []PasadaDeGoma{{Puntos: [][2]float64{{50, desde}, {50, hasta}}, Radio: 3}}
	}
	entero := []PasadaDeGoma{{Puntos: [][2]float64{{20, 70}, {80, 70}}, Radio: 3}}
	for que, pasadas := range map[string][]PasadaDeGoma{"partir": pasada(60, 60), "borrar": entero, "las dos cosas": append(pasada(60, 60), entero...)} {
		out, err := BorrarTrazosPDF(d, pasadas)
		if err != nil {
			t.Errorf("%s: %v", que, err)
			continue
		}
		if f := reabrir(t, out).VerificarFirmas(OpcionesVerificacion{}); len(f) != 1 || !f[0].Integra {
			t.Errorf("%s deja %+v", que, f)
		}
	}
	mezcla := append(pasada(20, 20), entero...)
	if _, err := BorrarTrazosPDF(d, mezcla); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("lo firmado: %v", err)
	}
	d.PermitirInvalidarFirmas()
	out, err := BorrarTrazosPDF(d, mezcla)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(reabrir(t, out).AnotacionesDelDocumento()); got != 2 {
		t.Errorf("con permiso quedan %d", got)
	}
	// Reescrito: lo borrado no se queda en el fichero.
	if n := bytes.Count(out, []byte("%%EOF")); n != 1 {
		t.Errorf("con permiso va anexado: %d", n)
	}
}
