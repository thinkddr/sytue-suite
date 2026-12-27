// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"image"
	"math"
	"strconv"
	"strings"
	"testing"
)

// pintarNube pinta una página de 100×100 con una única anotación, a escala 4:
// el punto (x, y) del PDF es el píxel (4x, 4(100−y)).
func pintarNube(t *testing.T, anot string) *image.RGBA {
	t.Helper()
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", "<< /Type /Annot "+anot+" >>"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// hayTinta dice si el píxel no es blanco.
func hayTinta(img *image.RGBA, x, y int) bool {
	c := img.RGBAAt(x, y)
	return c.R < 200 || c.G < 200 || c.B < 200
}

// tintaEnFila dice si hay tinta en algún píxel de la fila y entre x0 y x1.
func tintaEnFila(img *image.RGBA, y, x0, x1 int) bool {
	for x := x0; x <= x1; x++ {
		if hayTinta(img, x, y) {
			return true
		}
	}
	return false
}

// tintaFuera cuenta los píxeles con tinta fuera del rectángulo de píxeles r.
func tintaFuera(img *image.RGBA, r image.Rectangle) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !(image.Point{x, y}).In(r) && hayTinta(img, x, y) {
				n++
			}
		}
	}
	return n
}

// pixelesDistintos cuenta los píxeles en que difieren dos imágenes.
func pixelesDistintos(a, b *image.RGBA) int {
	n := 0
	for i := range a.Pix {
		if i%4 == 0 && (a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2]) {
			n++
		}
	}
	return n
}

// Con /BE /S /C el borde de un cuadrado sin apariencia es una nube, como la de
// las herramientas de revisión de Acrobat y Foxit, no un borde recto: la
// primera fila con tinta de cada columna sube y baja con los arcos.
// VISTO EN ROJO: con intensidadNube devolviendo siempre 0 el borde salía recto.
func TestNubeFestoneaElBorde(t *testing.T) {
	altura := func(img *image.RGBA) int {
		alta, baja := 400, -1
		for x := 120; x <= 280; x++ {
			for y := range 200 {
				if hayTinta(img, x, y) {
					alta, baja = min(alta, y), max(baja, y)
					break
				}
			}
		}
		return baja - alta
	}
	recto := pintarNube(t, "/Subtype /Square /Rect [10 10 90 90] /C [1 0 0]")
	nube := pintarNube(t, "/Subtype /Square /Rect [10 10 90 90] /C [1 0 0] /BE << /S /C /I 1 >>")
	if h := altura(recto); h > 1 {
		t.Errorf("el borde recto sube y baja %d píxeles", h)
	}
	// Arcos de radio 5 cada 7 puntos: unos 1,4 puntos (5,7 píxeles) del pico al arco.
	if h := altura(nube); h < 4 {
		t.Errorf("la nube sube y baja solo %d píxeles: no hay arcos", h)
	}
}

// La nube solo sale con /S /C y una intensidad de más de 0 (§12.5.4), y la
// intensidad no pasa de 2.
// VISTO EN ROJO: sin mirar /S, /S /S también hacía nube; y sin el tope, /I 5
// salía más grande que /I 2.
func TestNubeSoloConEstiloCYIntensidad(t *testing.T) {
	const cuadrado = "/Subtype /Square /Rect [10 10 90 90] /C [1 0 0] "
	recto := pintarNube(t, cuadrado)
	for _, be := range []string{
		"/BE << /S /C /I 0 >>",
		"/BE << /S /C >>",
		"/BE << /S /S /I 1 >>",
		"/BE << /I 1 >>",
		"/BE << /S /C /I -1 >>",
	} {
		if n := pixelesDistintos(recto, pintarNube(t, cuadrado+be)); n != 0 {
			t.Errorf("%s: %d píxeles distintos del borde recto", be, n)
		}
	}
	dos := pintarNube(t, cuadrado+"/BE << /S /C /I 2 >>")
	if n := pixelesDistintos(dos, pintarNube(t, cuadrado+"/BE << /S /C /I 5 >>")); n != 0 {
		t.Errorf("/I 5: %d píxeles distintos de /I 2", n)
	}
	if pixelesDistintos(recto, dos) == 0 {
		t.Error("/I 2 sale igual que el borde recto")
	}
}

// Sin /RD la nube cabe entera en /Rect, con los arcos llegando a su borde. Con
// /RD sale del rectángulo de dentro hacia el margen que aparta, que es como la
// escriben Acrobat y Foxit.
// VISTO EN ROJO: sin meter la nube en /Rect se salía; sin el radio en la caja
// de la apariencia se cortaban los arcos por fuera; y metiéndola en /Rect
// también con /RD no llegaba al margen.
func TestNubeDentroDeSuRect(t *testing.T) {
	for _, sub := range []string{"Square", "Circle"} {
		img := pintarNube(t, "/Subtype /"+sub+" /Rect [20 20 80 80] /C [0 0 1] /BS << /W 2 >> /BE << /S /C /I 2 >>")
		if n := tintaFuera(img, image.Rect(79, 79, 322, 322)); n != 0 {
			t.Errorf("%s: %d píxeles de tinta fuera de /Rect", sub, n)
		}
		// Los arcos llegan a menos de un punto del borde de /Rect.
		if !tintaEnFila(img, 4*(100-21), 80, 320) && !tintaEnFila(img, 4*(100-20)-1, 80, 320) {
			t.Errorf("%s: la nube no llega al borde de /Rect", sub)
		}
	}
	// Radio 10 y grosor 2: llega a 11 puntos del rectángulo de dentro, que es /RD.
	img := pintarNube(t, "/Subtype /Square /Rect [9 9 91 91] /RD [11 11 11 11] /C [0 0 1] /BS << /W 2 >> /BE << /S /C /I 2 >>")
	if !tintaEnFila(img, 4*(100-11), 120, 280) {
		t.Error("con /RD la nube no sale al margen")
	}
	if n := tintaFuera(img, image.Rect(35, 35, 366, 366)); n != 0 {
		t.Errorf("con /RD: %d píxeles de tinta fuera de /Rect", n)
	}
}

// Los arcos de un polígono van hacia fuera lo den sus vértices en un sentido o
// en el otro: por dentro, junto al lado, no hay tinta.
// VISTO EN ROJO: sin ordenar los vértices, en el sentido de las agujas del
// reloj los arcos daban casi la vuelta y pintaban por dentro; y cortando los
// círculos por dentro pasaba lo mismo en los dos sentidos.
func TestNubeDePoligonoEnLosDosSentidos(t *testing.T) {
	const resto = " /C [0 0 1] /BE << /S /C /I 1 >>"
	antihorario := pintarNube(t, "/Subtype /Polygon /Rect [0 0 100 100] /Vertices [10 10 90 10 50 90]"+resto)
	horario := pintarNube(t, "/Subtype /Polygon /Rect [0 0 100 100] /Vertices [10 10 50 90 90 10]"+resto)
	for nombre, img := range map[string]*image.RGBA{"antihorario": antihorario, "horario": horario} {
		// El lado de abajo va por y = 10; un punto por encima ya es dentro.
		if tintaEnFila(img, 4*(100-11), 4*40, 4*60) {
			t.Errorf("%s: hay tinta por dentro, junto al lado de abajo", nombre)
		}
		// Los arcos de radio 5 bajan hasta y = 5, con el pico a unos 3,6 puntos.
		if !tintaEnFila(img, int(4*(100-5.5)), 4*40, 4*60) {
			t.Errorf("%s: no hay arcos por fuera del lado de abajo", nombre)
		}
	}
	if n := pixelesDistintos(antihorario, horario); n > 40 {
		t.Errorf("los dos sentidos difieren en %d píxeles", n)
	}
}

// /IC rellena la nube entera, hasta los picos, no solo el rectángulo de dentro.
func TestNubeRellena(t *testing.T) {
	img := pintarNube(t, "/Subtype /Square /Rect [10 10 90 90] /C [1 0 0] /IC [1 1 0] /BE << /S /C /I 1 >>")
	// Los centros van a 5,5 puntos del borde y los picos a unos 3,6 por fuera.
	for _, p := range [][2]float64{{50, 50}, {50, 14}, {14, 50}} {
		x, y := int(4*p[0]), int(4*(100-p[1]))
		if c := img.RGBAAt(x, y); c.R < 240 || c.G < 240 || c.B > 30 {
			t.Errorf("(%v, %v): %v, se esperaba amarillo", p[0], p[1], c)
		}
	}
}

// /BE solo vale para el polígono (§12.5.6.9): la polilínea es abierta y sigue
// con su trazo recto.
// VISTO EN ROJO: sin mirar que esté cerrado, la polilínea salía como un
// polígono con nube.
func TestPolilineaSinNube(t *testing.T) {
	const poli = "/Subtype /PolyLine /Rect [0 0 100 100] /Vertices [10 10 90 10 50 90] /C [0 0 1]"
	if n := pixelesDistintos(pintarNube(t, poli), pintarNube(t, poli+" /BE << /S /C /I 1 >>")); n != 0 {
		t.Errorf("la polilínea con /BE difiere en %d píxeles", n)
	}
}

// puntosDeTrazado devuelve los puntos por los que pasa un trazado de m, l, c y
// h: los extremos de cada tramo y, de cada curva, también su punto medio.
func puntosDeTrazado(t *testing.T, ops string) [][2]float64 {
	t.Helper()
	var pila []float64
	var out [][2]float64
	var actual [2]float64
	for _, tok := range strings.Fields(ops) {
		switch tok {
		case "m", "l":
			actual = [2]float64{pila[0], pila[1]}
			out = append(out, actual)
		case "c":
			p := [4][2]float64{actual, {pila[0], pila[1]}, {pila[2], pila[3]}, {pila[4], pila[5]}}
			// Bézier cúbica en t = 1/2.
			out = append(out, [2]float64{
				(p[0][0] + 3*p[1][0] + 3*p[2][0] + p[3][0]) / 8,
				(p[0][1] + 3*p[1][1] + 3*p[2][1] + p[3][1]) / 8,
			}, p[3])
			actual = p[3]
		case "h":
		default:
			v, err := strconv.ParseFloat(tok, 64)
			if err != nil {
				t.Fatalf("operando %q", tok)
			}
			pila = append(pila, v)
			continue
		}
		pila = pila[:0]
	}
	return out
}

// dentroDePoligono dice si p queda dentro del polígono a más de `margen` de
// sus lados.
func dentroDePoligono(p [2]float64, pts [][2]float64, margen float64) bool {
	dentro := false
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		dx, dy := b[0]-a[0], b[1]-a[1]
		t := max(0, min(1, ((p[0]-a[0])*dx+(p[1]-a[1])*dy)/(dx*dx+dy*dy)))
		if math.Hypot(a[0]+t*dx-p[0], a[1]+t*dy-p[1]) <= margen {
			return false
		}
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < a[0]+(p[1]-a[1])*dx/dy {
			dentro = !dentro
		}
	}
	return dentro
}

// La nube es el contorno de fuera de sus círculos también en los vértices
// cóncavos: ningún punto suyo cae dentro de la figura ni dentro de otro de
// los círculos.
// VISTO EN ROJO: dándole la vuelta al arco que no abarcaba nada, cada vértice
// cóncavo dibujaba un bucle cerrado por dentro de la figura, como en
// cmp_xfdfBorderStyleAttributes.pdf de iText; y sin volver a mirar los vecinos
// del círculo quitado, la rendija dejaba arcos dentro de otros círculos.
func TestNubeSinBuclesEnLosVerticesConcavos(t *testing.T) {
	const radio = 5.0
	for nombre, pts := range map[string][][2]float64{
		"uve":    {{10, 10}, {90, 10}, {90, 90}, {50, 40}, {10, 90}},
		"ele":    {{10, 10}, {90, 10}, {90, 40}, {40, 40}, {40, 90}, {10, 90}},
		"aguja":  {{10, 10}, {90, 10}, {90, 90}, {52, 12}, {48, 12}, {10, 90}},
		"suave":  {{10, 10}, {90, 10}, {90, 90}, {50, 80}, {10, 90}},
		"sierra": {{10, 10}, {90, 10}, {90, 90}, {70, 60}, {50, 90}, {30, 60}, {10, 90}},
		// Tan estrecha que al quitar el círculo del vértice sobran también los
		// siguientes, uno tras otro hacia arriba.
		"rendija": {{10, 10}, {90, 10}, {90, 90}, {50, 15}, {40, 90}, {10, 90}},
	} {
		pts = sentidoAntihorario(pts)
		centros := centrosPorLados(pts, 1.4*radio)
		var b strings.Builder
		if !dibujarNube(&b, centros, radio) {
			t.Errorf("%s: sin nube", nombre)
			continue
		}
		for _, p := range puntosDeTrazado(t, b.String()) {
			if dentroDePoligono(p, pts, 0.01) {
				t.Errorf("%s: (%.2f, %.2f) cae dentro de la figura", nombre, p[0], p[1])
				break
			}
			for _, c := range centros {
				if d := math.Hypot(p[0]-c[0], p[1]-c[1]); d < radio-0.01 {
					t.Errorf("%s: (%.2f, %.2f) cae dentro del círculo de (%.2f, %.2f)", nombre, p[0], p[1], c[0], c[1])
					break
				}
			}
		}
	}
}

// Los arcos de nube tienen el tamaño de Acrobat (~7 pt con /I 1, ~14 pt con /I 2),
// y un /RD más estrecho que ese radio recorta el arco para que nunca salga de /Rect.
func TestNubeAEscalaDeAcrobat(t *testing.T) {
	t.Parallel()
	if r1 := radioNube(1, 1); r1 < 6.5 {
		t.Errorf("radioNube(1, 1) = %v, quería >= 6.5 (escala Acrobat)", r1)
	}
	if r2 := radioNube(2, 1); r2 < 13 {
		t.Errorf("radioNube(2, 1) = %v, quería >= 13 (escala Acrobat)", r2)
	}
	img := pintarNube(t, "/Subtype /Square /Rect [10 10 90 90] /C [1 0 0] /BE << /S /C /I 1 >>")
	alta, baja := 400, -1
	for x := 120; x <= 280; x++ {
		for y := range 200 {
			if hayTinta(img, x, y) {
				alta, baja = min(alta, y), max(baja, y)
				break
			}
		}
	}
	if h := baja - alta; h < 9 {
		t.Errorf("profundidad del festón = %d px a escala 4, quería >= 9 px", h)
	}
	// Con un /RD ajustado a 6 pt en una nube de intensidad 2, sigue dentro de /Rect.
	ajustada := pintarNube(t, "/Subtype /Square /Rect [14 14 86 86] /RD [6 6 6 6] /C [0 0 1] /BS << /W 1 >> /BE << /S /C /I 2 >>")
	if n := tintaFuera(ajustada, image.Rect(55, 55, 346, 346)); n != 0 {
		t.Errorf("con /RD ajustado salen %d píxeles fuera de /Rect", n)
	}
}
