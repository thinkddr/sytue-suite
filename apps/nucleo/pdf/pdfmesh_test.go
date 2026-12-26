// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Checks de los sombreados de malla. El fallo que cubren no es un error: es un
// degradado que sale como un bloque de color plano, que es lo que pasaba cuando
// los tipos 4-7 se resolvían con el color del centro del dominio.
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

// vertice8 escribe un vértice con coordenadas y color de 8 bits, que es lo que
// usan estos tests: con /Decode [0 255 0 255 0 1 0 1 0 1] el byte ES la
// coordenada, así que los números del test se leen directamente.
func (w *escritorDeBits) vertice8(x, y, r, g, b uint64) {
	w.poner(x, 8)
	w.poner(y, 8)
	w.poner(r, 8)
	w.poner(g, 8)
	w.poner(b, 8)
}

const decodeMalla8 = "[0 255 0 255 0 1 0 1 0 1]"

// pdfConMalla arma un PDF cuyo `sh` apunta a una malla con el flujo dado.
func pdfConMalla(t *testing.T, tipo int, extraSombreado string, flujo []byte) []byte {
	t.Helper()
	return pdfConContenido(t,
		"q 0 0 100 100 re W n /Sh0 sh Q",
		`/Resources << /Shading << /Sh0 5 0 R >> >>`,
		fmt.Sprintf("<< /ShadingType %d /ColorSpace /DeviceRGB "+
			"/BitsPerCoordinate 8 /BitsPerComponent 8 /BitsPerFlag 8 "+
			"/Decode %s %s /Length %d >>\nstream\n%s\nendstream",
			tipo, decodeMalla8, extraSombreado, len(flujo), string(flujo)))
}

// TestMallaLibreDibujaTriangulos es el check central del tipo 4: antes salía un
// solo rectángulo de color plano y ahora tienen que salir figuras.
func TestMallaLibreDibujaTriangulos(t *testing.T) {
	w := &escritorDeBits{}
	// Un triángulo: rojo abajo-izquierda, verde abajo-derecha, azul arriba.
	for _, v := range [][5]uint64{
		{0, 0, 255, 0, 0},
		{100, 0, 0, 255, 0},
		{50, 100, 0, 0, 255},
	} {
		w.poner(0, 8) // bandera 0: triángulo nuevo
		w.vertice8(v[0], v[1], v[2], v[3], v[4])
		w.alinear()
	}

	// SVG no tiene degradado de malla: la página va pintada, con los colores
	// intermedios. Si saliera un bloque plano habría un solo color.
	if colores := coloresDistintos(mapaDelSVG(t, renderizar(t, pdfConMalla(t, 4, "", w.bytes)))); colores < 100 {
		t.Errorf("solo %d colores: la malla salió plana", colores)
	}
}

// TestMallaLibreEncadenaTiras cubre las banderas 1 y 2, que reutilizan vértices
// del triángulo anterior. Confundirlas no da error: retuerce la tira.
func TestMallaLibreEncadenaTiras(t *testing.T) {
	w := &escritorDeBits{}
	for _, v := range [][5]uint64{{0, 0, 255, 0, 0}, {50, 0, 0, 255, 0}, {25, 50, 0, 0, 255}} {
		w.poner(0, 8)
		w.vertice8(v[0], v[1], v[2], v[3], v[4])
		w.alinear()
	}
	// Un cuarto vértice con bandera 1 debe formar un segundo triángulo.
	w.poner(1, 8)
	w.vertice8(75, 50, 255, 255, 0)
	w.alinear()

	d, err := LeerPDF(pdfConMalla(t, 4, "", w.bytes))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	st, _ := d.resolver(pdfRef{Num: 5}).(*pdfStream)
	if st == nil {
		t.Fatal("no se encontró el sombreado")
	}
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	tris, ok := l.trianguloDeMalla(st, 4)
	if !ok {
		t.Fatal("no se decodificó la malla")
	}
	if len(tris) != 2 {
		t.Fatalf("triángulos = %d, quería 2 (uno nuevo + uno encadenado)", len(tris))
	}
	// El encadenado con bandera 1 hereda el 2.º y 3.er vértice del anterior.
	if tris[1].a != tris[0].b || tris[1].b != tris[0].c {
		t.Error("la bandera 1 no encadenó por los vértices que dice la especificación")
	}
}

// TestMallaEnRejilla cubre el tipo 5: sin banderas, por filas.
func TestMallaEnRejilla(t *testing.T) {
	w := &escritorDeBits{}
	// Dos filas de dos vértices = un cuadrilátero = dos triángulos.
	w.vertice8(0, 0, 255, 0, 0)
	w.vertice8(100, 0, 0, 255, 0)
	w.vertice8(0, 100, 0, 0, 255)
	w.vertice8(100, 100, 255, 255, 0)

	d, err := LeerPDF(pdfConMalla(t, 5, "/VerticesPerRow 2", w.bytes))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	st, _ := d.resolver(pdfRef{Num: 5}).(*pdfStream)
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	tris, ok := l.trianguloDeMalla(st, 5)
	if !ok || len(tris) != 2 {
		t.Fatalf("triángulos = %d, quería 2", len(tris))
	}
}

// TestParcheCoonsSigueSusCurvas cubre el tipo 6. Un parche son cuatro curvas de
// Bézier: si se ignoraran los puntos de control, el degradado saldría recortado
// en recto en vez de seguir el borde.
func TestParcheCoonsSigueSusCurvas(t *testing.T) {
	w := &escritorDeBits{}
	w.poner(0, 8) // bandera 0: parche completo
	// Doce puntos de control dando la vuelta a un cuadrado con los lados
	// abombados hacia fuera.
	for _, p := range [][2]uint64{
		{0, 0},
		{0, 40},
		{0, 60},
		{0, 100},
		{40, 130},
		{60, 130},
		{100, 100},
		{130, 60},
		{130, 40},
		{100, 0},
		{60, -0 + 0},
		{40, 0},
	} {
		w.poner(p[0], 8)
		w.poner(p[1], 8)
	}
	for _, c := range [][3]uint64{{255, 0, 0}, {0, 255, 0}, {0, 0, 255}, {255, 255, 0}} {
		w.poner(c[0], 8)
		w.poner(c[1], 8)
		w.poner(c[2], 8)
	}
	w.alinear()

	if colores := coloresDistintos(mapaDelSVG(t, renderizar(t, pdfConMalla(t, 6, "", w.bytes)))); colores < 100 {
		t.Errorf("solo %d colores: el parche salió plano", colores)
	}
}

// TestParcheTensorLeeSusDieciseisPuntos: el tipo 7 trae cuatro puntos interiores
// más. Si no se leyeran, el flujo se desalinearía y el parche siguiente saldría
// en cualquier sitio.
func TestParcheTensorLeeSusDieciseisPuntos(t *testing.T) {
	w := &escritorDeBits{}
	w.poner(0, 8)
	for i := range 16 {
		w.poner(uint64(i*6), 8)
		w.poner(uint64(i*5), 8)
	}
	for i := range 4 {
		w.poner(uint64(60*i), 8)
		w.poner(0, 8)
		w.poner(uint64(255-60*i), 8)
	}
	w.alinear()

	d, err := LeerPDF(pdfConMalla(t, 7, "", w.bytes))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	st, _ := d.resolver(pdfRef{Num: 5}).(*pdfStream)
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	tris, ok := l.parchesDeMalla(st, 7)
	if !ok {
		t.Fatal("no se decodificó el parche tensor")
	}
	if len(tris) != pasosDelParche*pasosDelParche*2 {
		t.Errorf("triángulos = %d, quería %d", len(tris), pasosDelParche*pasosDelParche*2)
	}
}

// Una malla como relleno (un patrón de sombreado) también se ve.
func TestMallaComoRelleno(t *testing.T) {
	w := &escritorDeBits{}
	for _, v := range [][5]uint64{{0, 0, 255, 0, 0}, {100, 0, 0, 255, 0}, {50, 100, 0, 0, 255}} {
		w.poner(0, 8)
		w.vertice8(v[0], v[1], v[2], v[3], v[4])
		w.alinear()
	}
	svg := renderizar(t, pdfConContenido(t,
		"/Pattern cs /P0 scn 0 0 100 100 re f",
		`/Resources << /Pattern << /P0 5 0 R >> >>`,
		`<< /PatternType 2 /Shading 6 0 R >>`,
		fmt.Sprintf("<< /ShadingType 4 /ColorSpace /DeviceRGB "+
			"/BitsPerCoordinate 8 /BitsPerComponent 8 /BitsPerFlag 8 "+
			"/Decode %s /Length %d >>\nstream\n%s\nendstream",
			decodeMalla8, len(w.bytes), string(w.bytes))))

	if colores := coloresDistintos(mapaDelSVG(t, svg)); colores < 100 {
		t.Errorf("solo %d colores: el relleno no lleva la malla", colores)
	}
}

// TestMallaNoSeAtascaConBasura: el flujo de una malla es binario y adverso.
func TestMallaNoSeAtascaConBasura(t *testing.T) {
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		for _, tipo := range []int{4, 5, 6, 7} {
			for _, flujo := range [][]byte{
				{},
				{0},
				{0xFF},
				make([]byte, 300),
				[]byte("esto no es una malla ni de lejos"),
			} {
				extra := ""
				if tipo == 5 {
					extra = "/VerticesPerRow 2"
				}
				svg := renderizar(t, pdfConMalla(t, tipo, extra, flujo))
				if !strings.HasSuffix(svg, "</svg>") {
					t.Errorf("tipo %d con %d bytes: SVG mal cerrado", tipo, len(flujo))
				}
			}
		}
	}()
	select {
	case <-hecho:
	case <-timeoutCorto():
		t.Fatal("la decodificación de una malla se colgó")
	}
}

// coloresDistintos cuenta los `fill="#rrggbb"` únicos del SVG, que es la forma
// barata de distinguir un degradado de un bloque plano.
func coloresDistintos(img image.Image) int {
	vistos := map[color.Color]bool{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			vistos[img.At(x, y)] = true
		}
	}
	return len(vistos)
}

// mapaDelSVG es la página pintada que lleva el SVG cuando tiene algo que no sabe pintar.
func mapaDelSVG(t *testing.T, svg string) image.Image {
	t.Helper()
	_, resto, ok := strings.Cut(svg, `<image data-mapa="`)
	if !ok {
		t.Fatalf("la página no va pintada: %s", primerasLineas(svg))
	}
	_, resto, _ = strings.Cut(resto, ";base64,")
	b64, _, _ := strings.Cut(resto, `"`)
	datos, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// TestMallaDeMuchosParchesLlegaHastaElUltimo: con ocho pasos fijos por parche,
// el tope de triángulos cortaba la malla en el parche 156 y lo demás quedaba en
// blanco (perf_shadings_mesh_patches.pdf, 216 parches). Ahora la rejilla se
// ajusta al número de parches y se pintan los 400.
func TestMallaDeMuchosParchesLlegaHastaElUltimo(t *testing.T) {
	w := &escritorDeBits{}
	for fila := 0; fila < 20; fila++ {
		for col := 0; col < 20; col++ {
			x0, y0 := uint64(col*5), uint64(fila*5)
			x1, y1 := x0+5, y0+5
			w.poner(0, 8)
			// Lados rectos: los puntos de control caen sobre las esquinas.
			for _, p := range [12][2]uint64{
				{x0, y0},
				{x0, y0},
				{x0, y1},
				{x0, y1},
				{x0, y1},
				{x1, y1},
				{x1, y1},
				{x1, y1},
				{x1, y0},
				{x1, y0},
				{x1, y0},
				{x0, y0},
			} {
				w.poner(p[0], 8)
				w.poner(p[1], 8)
			}
			for range 4 {
				w.poner(255, 8)
				w.poner(0, 8)
				w.poner(0, 8)
			}
		}
	}
	d, err := LeerPDF(pdfConMalla(t, 6, "", w.bytes))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	rojo := color.RGBA{255, 0, 0, 255}
	// Abajo a la izquierda está el primer parche; arriba a la derecha, el último.
	for _, p := range [][2]int{{2, 97}, {97, 2}, {50, 50}} {
		if got := img.RGBAAt(p[0], p[1]); !cercaRGBA(got, rojo) {
			t.Errorf("(%d, %d): %v, se esperaba rojo", p[0], p[1], got)
		}
	}
}

// TestMallaEnRejillaLlegaHastaLaUltimaFila: un tope de «vértices por fila ×
// triángulos» cortaba la rejilla mucho antes del tope de triángulos, y lo de
// arriba quedaba en blanco (perf_shadings_mesh_triangles.pdf, 70 × 60).
func TestMallaEnRejillaLlegaHastaLaUltimaFila(t *testing.T) {
	w := &escritorDeBits{}
	for fila := uint64(0); fila <= 100; fila++ {
		for col := uint64(0); col <= 100; col++ {
			w.poner(col, 8)
			w.poner(fila, 8)
			w.poner(0, 8)
			w.poner(0, 8)
			w.poner(255, 8)
		}
	}
	d, err := LeerPDF(pdfConMalla(t, 5, "/VerticesPerRow 101", w.bytes))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	azul := color.RGBA{0, 0, 255, 255}
	for _, p := range [][2]int{{50, 97}, {50, 2}} {
		if got := img.RGBAAt(p[0], p[1]); !cercaRGBA(got, azul) {
			t.Errorf("(%d, %d): %v, se esperaba azul", p[0], p[1], got)
		}
	}
}
