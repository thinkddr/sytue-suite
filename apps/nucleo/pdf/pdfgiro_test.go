// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"strings"
	"testing"
	"time"
)

// hojasGiradas son las formas de una hoja que se ve de 400 × 300.
var hojasGiradas = map[int]string{0: "0 0 400 300", 90: "0 0 300 400", 180: "50 70 450 370", 270: "-20 30 280 430"}

// enPagina lleva un recuadro de la hoja como se ve, con el origen abajo a la
// izquierda, a las coordenadas de la página.
func enPagina(t *testing.T, d *PDFDoc, r [4]float64) [4]float64 {
	t.Helper()
	p, err := d.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	inv, ok := matrizBase(p).inversa()
	if !ok {
		t.Fatal("la caja no se puede invertir")
	}
	m := (matriz{1, 0, 0, -1, 0, p.Alto}).por(inv)
	x := func(u, v float64) (float64, float64) { return m[0]*u + m[2]*v + m[4], m[1]*u + m[3]*v + m[5] }
	x0, y0 := x(r[0], r[1])
	x1, y1 := x(r[2], r[3])
	return [4]float64{min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)}
}

func pintadaRGBA(t *testing.T, datos []byte) *image.RGBA {
	t.Helper()
	img, err := reabrir(t, datos).RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// mismaHoja falla si dos hojas no se ven igual, salvo el suavizado de un borde.
func mismaHoja(t *testing.T, que string, got, quiero *image.RGBA) {
	t.Helper()
	if got.Rect != quiero.Rect {
		t.Fatalf("%s: mide %v, no %v", que, got.Rect, quiero.Rect)
	}
	n := 0
	for i := range got.Pix {
		if d := int(got.Pix[i]) - int(quiero.Pix[i]); d > 60 || d < -60 {
			n++
		}
	}
	if n > 0 {
		t.Errorf("%s: %d muestras distintas de la hoja sin girar", que, n)
	}
}

// En una página girada, lo que lleva texto o una imagen sale derecho, como en una
// hoja sin girar de las mismas medidas. Antes salía tumbado: el sello y la nota
// de un escaneo apaisado se leían de lado.
func TestAnotacionesDerechasEnPaginaGirada(t *testing.T) {
	t.Parallel()
	anotada := func(giro int) *image.RGBA {
		d := paginaEnBlanco(t, hojasGiradas[giro], giro)
		linea := enPagina(t, d, [4]float64{40, 40, 240, 40})
		azul := [3]float64{0.1, 0.2, 0.8}
		out, err := AnadirAnotacionesPDF(d, []Anotacion{
			{Tipo: AnotTextoLibre, Rect: enPagina(t, d, [4]float64{40, 90, 240, 150}), Texto: "Conforme, Łukasz", Tamano: 16, Color: azul},
			{Tipo: AnotSello, Rect: enPagina(t, d, [4]float64{40, 180, 240, 240}), Etiqueta: "APROBADO", Color: azul},
			{Tipo: AnotNota, Rect: enPagina(t, d, [4]float64{300, 200, 324, 224}), Texto: "x", Color: azul},
			{
				Tipo: AnotMedida, Etiqueta: "12,4 m", Color: azul, Tamano: 14,
				Puntos: [][2]float64{{linea[0], linea[1]}, {linea[2], linea[3]}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		return pintadaRGBA(t, out)
	}
	quiero := anotada(0)
	for _, giro := range []int{90, 180, 270} {
		mismaHoja(t, "girada", anotada(giro), quiero)
	}
}

// Lo medido se ve, del color de la cota y entero. Se escribía en blanco sobre
// blanco, con una letra que no estaba en los recursos.
func TestLaEtiquetaDeUnaMedidaSeVe(t *testing.T) {
	t.Parallel()
	out, err := AnadirAnotacionesPDF(paginaEnBlanco(t, "0 0 400 300", 0), []Anotacion{{
		Tipo: AnotMedida, Etiqueta: "12,4 m", Color: [3]float64{0, 0, 1}, Tamano: 20,
		Puntos: [][2]float64{{100, 100}, {104, 100}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	img, tinta := pintadaRGBA(t, out), image.Rectangle{Min: image.Pt(400, 300)}
	for y := range 300 {
		for x := range 400 {
			if c := img.RGBAAt(x, y); c.B > 200 && c.R < 100 {
				tinta = image.Rect(min(tinta.Min.X, x), min(tinta.Min.Y, y), max(tinta.Max.X, x+1), max(tinta.Max.Y, y+1))
			}
		}
	}
	// 12,4 m a 20 puntos mide 58: la cota, de 4, no puede recortarla.
	if tinta.Dx() < 50 || tinta.Dy() < 13 {
		t.Errorf("la etiqueta se ve recortada o no se ve: %v", tinta)
	}
	if got := textoDeTodasLasPaginas(t, out)[0]; !strings.Contains(got, "12,4 m") {
		t.Errorf("la etiqueta no se lee: %q", got)
	}
}

// La firma visible sale derecha en una página girada, reescribiendo y anexando, y
// dice el nombre del firmante en cualquier alfabeto de la UE. En griego decía
// «Firmado por ?????».
func TestFirmaVisibleDerechaYConSuNombre(t *testing.T) {
	t.Parallel()
	certPEM, clavePEM := identidadDePrueba(t)
	firmada := func(giro int, incremental bool, nombre string) []byte {
		d := paginaEnBlanco(t, hojasGiradas[giro], giro)
		r := enPagina(t, d, [4]float64{40, 60, 280, 134})
		trazo := func(u, v float64) [2]float64 { // en fracciones del recuadro, como la interfaz
			return [2]float64{r[0] + u*(r[2]-r[0]), r[1] + v*(r[3]-r[1])}
		}
		opts := OpcionesFirma{
			CertificadoPEM: certPEM, ClavePEM: clavePEM, Rect: r, Nombre: nombre, Fecha: time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC),
			Trazos: [][][2]float64{{trazo(0.1, 0.5), trazo(0.3, 0.9), trazo(0.5, 0.4)}},
		}
		firmar := FirmarConCertificadoPDF
		if incremental {
			firmar = FirmarIncrementalPDF
		}
		out, err := firmar(d, opts)
		if err != nil {
			t.Fatal(err)
		}
		if err := validarFirma(out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	for _, incremental := range []bool{false, true} {
		quiero := pintadaRGBA(t, firmada(0, incremental, "Νίκος Παπαδόπουλος"))
		for _, giro := range []int{90, 180, 270} {
			mismaHoja(t, "firma girada", pintadaRGBA(t, firmada(giro, incremental, "Νίκος Παπαδόπουλος")), quiero)
		}
		for _, nombre := range []string{"Νίκος Παπαδόπουλος", "Иван Петров", "Łukasz Żółć"} {
			out := firmada(0, incremental, nombre)
			if got := textoDeTodasLasPaginas(t, out)[0]; !strings.Contains(got, "Firmado por "+nombre) {
				t.Errorf("la firma dice %q, y firma %q", got, nombre)
			}
		}
	}
	// Uno larguísimo se achica en vez de salirse del recuadro.
	largo := strings.Repeat("Representante legal de la empresa ", 4)
	img := pintadaRGBA(t, firmada(0, false, largo))
	for i := range 7 * 66 {
		x, y := 271+i%7, 170+i/7
		if c := img.RGBAAt(x, y); c.R < 150 && c.B < 150 {
			t.Fatalf("el nombre llega al borde del recuadro: %v en (%d, %d)", c, x, y)
		}
	}
}

// La firma a mano, su pie y la escaneada salen derechas, y «en todas las páginas»
// cae en el mismo sitio de cada hoja aunque unas estén giradas y otras no.
func TestFirmaAManoDerecha(t *testing.T) {
	t.Parallel()
	firmada := func(imagen []byte, giros ...int) []*image.RGBA {
		partes := make([]*PDFDoc, len(giros))
		for i, g := range giros {
			partes[i] = paginaEnBlanco(t, hojasGiradas[g], g)
		}
		d := partes[0]
		if len(partes) > 1 {
			junto, err := CombinarPDF(partes...)
			if err != nil {
				t.Fatal(err)
			}
			d = reabrir(t, junto)
		}
		r := enPagina(t, d, [4]float64{40, 60, 280, 134})
		p := func(u, v float64) [2]float64 { return [2]float64{r[0] + u*(r[2]-r[0]), r[1] + v*(r[3]-r[1])} }
		out, err := FirmarDibujadoPDF(d, Firma{
			Rect: r, Pie: "Conforme, Łukasz", TodasLasPaginas: true, ImagenPNG: imagen,
			Trazos: [][][2]float64{{p(0.1, 0.2), p(0.3, 0.9), p(0.9, 0.4)}},
		})
		if err != nil {
			t.Fatal(err)
		}
		hojas := make([]*image.RGBA, len(giros))
		for i := range hojas {
			if hojas[i], err = reabrir(t, out).RenderizarPaginaRGBA(i, OpcionesRender{Escala: 1}); err != nil {
				t.Fatal(err)
			}
		}
		return hojas
	}
	img := image.NewRGBA(image.Rect(0, 0, 24, 8))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for x := range 12 { // media imagen oscura: se nota si sale girada
		img.Set(x, x%4, image.Black)
	}
	var escaneada bytes.Buffer
	if err := png.Encode(&escaneada, img); err != nil {
		t.Fatal(err)
	}
	for que, imagen := range map[string][]byte{"a mano": nil, "escaneada": escaneada.Bytes()} {
		quiero := firmada(imagen, 0)[0]
		for i, hoja := range firmada(imagen, 90, 0, 270, 180) {
			mismaHoja(t, fmt.Sprintf("%s, página %d", que, i+1), hoja, quiero)
		}
	}
}

// Un campo creado en una página girada se rellena derecho.
func TestCampoNuevoEnPaginaGirada(t *testing.T) {
	t.Parallel()
	con := func(giro int) *image.RGBA {
		d := paginaEnBlanco(t, hojasGiradas[giro], giro)
		out, err := AnadirCamposPDF(d, []CampoNuevo{
			{Tipo: CampoTexto, Nombre: "a", Rect: enPagina(t, d, [4]float64{40, 200, 240, 230}), Valor: "Conforme"},
			{Tipo: CampoCasilla, Nombre: "b", Rect: enPagina(t, d, [4]float64{40, 120, 70, 140}), Valor: "true"},
		})
		if err != nil {
			t.Fatal(err)
		}
		return pintadaRGBA(t, out)
	}
	quiero := con(0)
	for _, giro := range []int{90, 180, 270} {
		mismaHoja(t, "campos", con(giro), quiero)
	}
}

// Un /Rotate que no es un cuarto de vuelta se redondea hacia cero, como en PDFium.
func TestGiroEnCuartosDeVuelta(t *testing.T) {
	t.Parallel()
	for giro, quiero := range map[int]int{45: 0, 100: 90, 135: 90, -45: 0, -90: 270, -100: 270, 450: 90, 200: 180, 315: 270} {
		if p := paginaEnBlanco(t, "0 0 360 300", giro).paginas[0]; p.Rotacion != quiero {
			t.Errorf("/Rotate %d gira %d; PDFium, %d", giro, p.Rotacion, quiero)
		}
	}
}

// El recuadro que dibuja el motor para una firma hecha en el dispositivo es el
// mismo que el del servicio.
func TestFirmaDelDispositivoIgualQueLaDelServicio(t *testing.T) {
	t.Parallel()
	certPEM, clavePEM := identidadDePrueba(t)
	fecha := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	for giro, caja := range hojasGiradas {
		d := paginaEnBlanco(t, caja, giro)
		r := enPagina(t, d, [4]float64{40, 60, 280, 134})
		trazos := [][][2]float64{{{r[0] + 5, r[1] + 5}, {r[2] - 5, r[3] - 20}}}
		servicio, err := FirmarIncrementalPDF(d, OpcionesFirma{
			CertificadoPEM: certPEM, ClavePEM: clavePEM, Rect: r, Nombre: "Νίκος", Fecha: fecha, Trazos: trazos,
		})
		if err != nil {
			t.Fatal(err)
		}
		objetos, err := DeviceSignature{Name: "Νίκος", Date: fecha, Rect: r, Strokes: trazos, Rotation: giro, First: 5}.Objects()
		if err != nil {
			t.Fatal(err)
		}
		cuerpos := []string{
			"<</Type /Catalog /Pages 2 0 R>>", "<</Type /Pages /Kids [3 0 R] /Count 1>>",
			fmt.Sprintf("<</Type /Page /Parent 2 0 R /MediaBox [%s] /Rotate %d /Annots [4 0 R]>>", caja, giro),
			fmt.Sprintf("<</Type /Annot /Subtype /Widget /FT /Sig /F 4 /Rect [%g %g %g %g] /AP <</N 5 0 R>>>>", r[0], r[1], r[2], r[3]),
		}
		for _, o := range objetos {
			cuerpos = append(cuerpos, string(o))
		}
		mismaHoja(t, fmt.Sprintf("girada %d", giro), pintadaRGBA(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(cuerpos)+1), cuerpos)), pintadaRGBA(t, servicio))
	}
	for _, mala := range []DeviceSignature{
		{Rect: [4]float64{0, 0, 100, 50}},
		{First: 1},
		{First: 1, Rect: [4]float64{0, 0, math.NaN(), 50}},
		{First: 1, Rect: [4]float64{0, 0, 100, 50}, Strokes: [][][2]float64{make([][2]float64, maxDeviceStrokePoints+1)}},
	} {
		if _, err := mala.Objects(); err == nil {
			t.Errorf("se dibujó una firma imposible: %v", mala.Rect)
		}
	}
}
