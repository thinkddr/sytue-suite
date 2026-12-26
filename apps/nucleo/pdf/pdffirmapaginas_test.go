// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

// hojasDistintas junta una A4, una A5 girada, un tique y una A4 apaisada con la caja corrida.
func hojasDistintas(t *testing.T) *PDFDoc {
	t.Helper()
	out, err := CombinarPDF(
		paginaEnBlanco(t, "0 0 595 842", 0), paginaEnBlanco(t, "0 0 420 595", 90),
		paginaEnBlanco(t, "0 0 160 400", 0), paginaEnBlanco(t, "100 200 942 795", 0), paginaEnBlanco(t, "0 0 595 842", 270))
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

// ultimaAnotacion es la de cada página: el /Subtype de todas y el diccionario de la última.
func ultimaAnotacion(d *PDFDoc) (tipos []string, dicts []pdfDict) {
	for i := range d.NumPaginas() {
		tipo := "-"
		var dict pdfDict
		for _, a := range arrayResuelto(d, d.paginas[i].dict["Annots"]) {
			dict, _ = d.resolver(a).(pdfDict)
			sub, _ := dict["Subtype"].(pdfName)
			tipo = strings.TrimPrefix(tipo, "-") + string(sub)
		}
		tipos, dicts = append(tipos, tipo), append(dicts, dict)
	}
	return tipos, dicts
}

// comoFirman son los tres caminos: anexando, reescribiendo y en dos pasos con el certificado fuera.
func comoFirman(t *testing.T) map[string]func(*PDFDoc, OpcionesFirma) ([]byte, error) {
	t.Helper()
	certPEM, clavePEM := identidadDePrueba(t)
	con := func(f func(*PDFDoc, OpcionesFirma) ([]byte, error)) func(*PDFDoc, OpcionesFirma) ([]byte, error) {
		return func(d *PDFDoc, o OpcionesFirma) ([]byte, error) {
			o.CertificadoPEM, o.ClavePEM = certPEM, clavePEM
			return f(d, o)
		}
	}
	return map[string]func(*PDFDoc, OpcionesFirma) ([]byte, error){
		"anexando":      con(FirmarIncrementalPDF),
		"reescribiendo": con(FirmarConCertificadoPDF),
		"en dos pasos": func(d *PDFDoc, o OpcionesFirma) ([]byte, error) {
			cadena, clave, err := cargarIdentidad(certPEM, clavePEM)
			if err != nil {
				return nil, err
			}
			p, err := PrepararFirmaPDF(d, o, cadena)
			if err != nil {
				return nil, err
			}
			out, _, err := CompletarFirmaPDF(*p, cadena, firmaDelResumen(t, clave, p), nil)
			return out, err
		},
	}
}

// Una sola firma, en la primera página elegida; en las demás, una copia de su dibujo que dice de
// qué lo es, derecha, dentro de la hoja y cubierta por la firma.
func TestFirmaConCertificadoEnVariasPaginas(t *testing.T) {
	t.Parallel()
	for que, firmar := range comoFirman(t) {
		out, err := firmar(hojasDistintas(t), OpcionesFirma{
			Rect: [4]float64{299, 712, 539, 786}, TodasLasPaginas: true, Paginas: "5,2-4,2",
			Trazos: [][][2]float64{{{300, 713}, {538, 785}}},
		})
		if err != nil {
			t.Fatalf("%s: %v", que, err)
		}
		d := reabrir(t, out)
		tipos, dicts := ultimaAnotacion(d)
		if got := strings.Join(tipos, " "); got != "- Widget Stamp Stamp Stamp" {
			t.Fatalf("%s: %s", que, got)
		}
		firmas := d.FirmasDelDocumento()
		if len(firmas) != 1 || !firmas[0].CubreTodo || firmas[0].Nombre != "Ana Pérez" {
			t.Fatalf("%s: firmas = %+v", que, firmas)
		}
		if err := validarFirma(out); err != nil {
			t.Errorf("%s: %v", que, err)
		}
		for i, dict := range dicts[1:] {
			p := d.paginas[i+1]
			r, _ := d.cajaOrdenada(dict["Rect"])
			v := rectEn(aSuVista(p), r)
			w, h := v[2]-v[0], v[3]-v[1]
			if v[0] < -0.01 || v[1] < -0.01 || v[2] > p.Ancho+0.01 || v[3] > p.Alto+0.01 || math.Abs(w/h-240.0/74) > 0.02 {
				t.Errorf("%s, página %d: el recuadro %v no cabe derecho en %gx%g", que, i+2, v, p.Ancho, p.Alto)
			}
			// Arriba a la derecha en la primera: la misma parte del hueco en todas.
			if fx, fy := v[0]/(p.Ancho-w), v[1]/(p.Alto-h); p.Ancho-w > 1 && (math.Abs(fx-299.0/355) > 0.01 || math.Abs(fy-712.0/768) > 0.01) {
				t.Errorf("%s, página %d: cae en %.2f, %.2f", que, i+2, fx, fy)
			}
			if i > 0 {
				quiero := "Copia de la firma " + firmas[0].Campo + ": Firmado por Ana Pérez"
				if got := d.textoDe(dict["Contents"]); got != quiero {
					t.Errorf("%s: la copia dice %q, no %q", que, got, quiero)
				}
				if dict["FT"] != nil || dict["V"] != nil {
					t.Errorf("%s: la copia se hace pasar por un campo", que)
				}
			}
		}
	}
}

// Lo que se ve en cada página es lo mismo que si se firmara solo esa.
func TestLaCopiaDeLaFirmaSeVeIgual(t *testing.T) {
	t.Parallel()
	firmar := comoFirman(t)["anexando"]
	partes := make([]*PDFDoc, 0, 4)
	for _, giro := range []int{0, 90, 180, 270} {
		partes = append(partes, paginaEnBlanco(t, hojasGiradas[giro], giro))
	}
	junto, err := CombinarPDF(partes...)
	if err != nil {
		t.Fatal(err)
	}
	r := [4]float64{40, 60, 280, 134}
	o := OpcionesFirma{Rect: r, Nombre: "Łukasz", Trazos: [][][2]float64{{{50, 70}, {120, 130}, {270, 90}}}, TodasLasPaginas: true}
	out, err := firmar(reabrir(t, junto), o)
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, out)
	quiero, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < 4; i++ {
		hoja, err := d.RenderizarPaginaRGBA(i, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		mismaHoja(t, fmt.Sprintf("página %d", i+1), hoja, quiero)
	}
}

// La letra incrustada va una vez: cien páginas no son cien copias de ella.
func TestLasCopiasDeLaFirmaCompartenElDibujo(t *testing.T) {
	t.Parallel()
	for que, firmar := range comoFirman(t) {
		tamano := func(paginas string) int {
			out, err := firmar(docDePrueba(t, make([]string, 100)...), OpcionesFirma{Rect: [4]float64{56, 56, 296, 130}, TodasLasPaginas: true, Paginas: paginas})
			if err != nil {
				t.Fatal(err)
			}
			return len(out)
		}
		if mas := tamano("") - tamano("1"); mas > 100*1000 {
			t.Errorf("%s: 99 copias ocupan %d bytes", que, mas)
		}
	}
}

// Las copias cambian lo que ya se firmó: se pregunta antes, aunque la firma que hay no certifique.
// En una sola página se firma como siempre.
func TestFirmarEnVariasPaginasSobreUnFirmadoPregunta(t *testing.T) {
	t.Parallel()
	firmar := comoFirman(t)["anexando"]
	r := [4]float64{56, 56, 296, 130}
	firmado, err := firmar(docDePrueba(t, "uno", "dos", "tres"), OpcionesFirma{Rect: r})
	if err != nil {
		t.Fatal(err)
	}
	for paginas, pregunta := range map[string]bool{"": true, "2-3": true, "2": false} {
		o := OpcionesFirma{Rect: r, TodasLasPaginas: true, Paginas: paginas}
		out, err := firmar(reabrir(t, firmado), o)
		if errors.Is(err, ErrInvalidaFirmas) != pregunta || !pregunta && err != nil {
			t.Fatalf("en %q: %v", paginas, err)
		}
		if pregunta {
			d := reabrir(t, firmado)
			d.PermitirInvalidarFirmas()
			if out, err = firmar(d, o); err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.HasPrefix(out, firmado) {
			t.Errorf("en %q no se anexó", paginas)
		}
		if n := len(reabrir(t, out).FirmasDelDocumento()); n != 2 {
			t.Errorf("en %q hay %d firmas", paginas, n)
		}
		for n := range 2 {
			if err := validarFirmaN(out, n); err != nil {
				t.Errorf("en %q, la firma %d: %v", paginas, n+1, err)
			}
		}
	}
	if _, err := firmar(reabrir(t, firmado), OpcionesFirma{Rect: r}); err != nil {
		t.Errorf("sin decir páginas: %v", err)
	}
}

// Sin recuadro no hay dibujo que repetir, y unas páginas que no se entienden se dicen.
func TestFirmaInvisibleNoDejaCopias(t *testing.T) {
	t.Parallel()
	for que, firmar := range comoFirman(t) {
		out, err := firmar(docDePrueba(t, "uno", "dos"), OpcionesFirma{TodasLasPaginas: true})
		if err != nil {
			t.Fatalf("%s: %v", que, err)
		}
		if tipos, _ := ultimaAnotacion(reabrir(t, out)); !slices.Equal(tipos, []string{"Widget", "-"}) {
			t.Errorf("%s: %v", que, tipos)
		}
		var mala *InputError
		o := OpcionesFirma{Rect: [4]float64{56, 56, 296, 130}, TodasLasPaginas: true, Paginas: "9"}
		if _, err := firmar(docDePrueba(t, "uno"), o); !errors.As(err, &mala) {
			t.Errorf("%s: la página 9 de una hoja: %v", que, err)
		}
	}
}

// La misma hoja puesta dos veces en el documento es un solo objeto: lleva el dibujo una vez.
func TestFirmaEnUnaHojaRepetida(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfMinimo(t, "<< /Size 4 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R 3 0 R] /Count 2 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >>",
	}))
	out, err := comoFirman(t)["anexando"](d, OpcionesFirma{Rect: [4]float64{56, 56, 296, 130}, TodasLasPaginas: true})
	if err != nil {
		t.Fatal(err)
	}
	if tipos, _ := ultimaAnotacion(reabrir(t, out)); !slices.Equal(tipos, []string{"Widget", "Widget"}) {
		t.Errorf("%v", tipos)
	}
}

// La dibujada, en las que se digan y dentro de cada hoja.
func TestFirmaDibujadaEnLasPaginasElegidas(t *testing.T) {
	t.Parallel()
	for paginas, quiero := range map[string]string{"": "11111", "1-3,5": "11101", ":pares": "01010", ":apaisadas": "01011"} {
		out, err := FirmarDibujadoPDF(hojasDistintas(t), Firma{
			Rect: [4]float64{299, 712, 539, 786}, Trazos: [][][2]float64{{{300, 713}, {538, 785}}}, Grosor: 4,
			TodasLasPaginas: true, Paginas: paginas,
		})
		if err != nil {
			t.Fatal(err)
		}
		d, got := reabrir(t, out), ""
		for i := range d.NumPaginas() {
			hoja, err := d.RenderizarPaginaRGBA(i, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			// De esquina a esquina del recuadro: entera, si no se sale de la hoja.
			x0, x1 := hoja.Rect.Max.X, 0
			for x := range hoja.Rect.Max.X {
				for y := range hoja.Rect.Max.Y {
					if c := hoja.RGBAAt(x, y); c.R < 128 {
						x0, x1 = min(x0, x), max(x1, x)
					}
				}
			}
			switch ancho := x1 - x0; {
			case ancho < 0:
				got += "0"
			case ancho > min(230, hoja.Rect.Dx()-10):
				got += "1"
			default:
				t.Errorf("%q, página %d: la rúbrica mide %d", paginas, i+1, ancho)
			}
		}
		if got != quiero {
			t.Errorf("%q: sale en %s, no en %s", paginas, got, quiero)
		}
	}
	var mala *InputError
	f := Firma{Rect: [4]float64{1, 1, 100, 50}, Trazos: [][][2]float64{{{2, 2}, {9, 9}}}, TodasLasPaginas: true, Paginas: "9"}
	if _, err := FirmarDibujadoPDF(docDePrueba(t, "uno"), f); !errors.As(err, &mala) {
		t.Errorf("la página 9 de una hoja: %v", err)
	}
}
