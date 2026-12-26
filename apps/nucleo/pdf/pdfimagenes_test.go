// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
)

// cuadro es una imagen de cuatro colores: arriba rojo y verde, abajo azul y amarillo.
var cuadro = flujoPDF("/Type /XObject /Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB /BitsPerComponent 8",
	[]byte{255, 0, 0, 0, 255, 0, 0, 0, 255, 255, 255, 0})

const recursosCuadro = `/XObject << /Im0 5 0 R >>`

// coloresEn son las letras de los colores de la página i en esos puntos del papel de 200×200.
func coloresEn(t *testing.T, d *PDFDoc, i int, puntos ...[2]int) string {
	t.Helper()
	nombres := map[[3]uint8]string{
		{255, 0, 0}: "R", {0, 255, 0}: "V", {0, 0, 255}: "A", {255, 255, 0}: "Y", {255, 255, 255}: ".", {0, 0, 0}: "N", {0, 255, 255}: "C",
	}
	img, err := png.Decode(bytes.NewReader(pngDeLaVista(t, d, i)))
	if err != nil {
		t.Fatal(err)
	}
	esc := float64(img.Bounds().Dx()) / 200
	var b strings.Builder
	for _, p := range puntos {
		r, g, a, _ := img.At(int(float64(p[0])*esc), int((200-float64(p[1]))*esc)).RGBA()
		// Un JPEG no da los colores justos.
		c := nombres[[3]uint8{alExtremo(r), alExtremo(g), alExtremo(a)}]
		if c == "" {
			c = fmt.Sprintf("(%d %d %d)", r>>8, g>>8, a>>8)
		}
		b.WriteString(c)
	}
	return b.String()
}

func alExtremo(v uint32) uint8 {
	switch b := uint8(v >> 8); {
	case b < 3:
		return 0
	case b > 252:
		return 255
	default:
		return b
	}
}

// esquinasDeCaja son cuatro puntos dentro de la caja, como se lee: arriba izquierda y
// derecha, abajo izquierda y derecha.
func esquinasDeCaja(x0, y0, x1, y1 int) [][2]int {
	const d = 4
	return [][2]int{{x0 + d, y1 - d}, {x1 - d, y1 - d}, {x0 + d, y0 + d}, {x1 - d, y0 + d}}
}

func imagenesDe(t *testing.T, d *PDFDoc, i int) []ObjetoDePagina {
	t.Helper()
	ims, err := d.ImagenesDeLaPagina(i)
	if err != nil {
		t.Fatal(err)
	}
	return ims
}

func cambiarImagen(t *testing.T, d *PDFDoc, c CambioDeObjeto) *PDFDoc {
	t.Helper()
	out, _, err := CambiarObjetoPDF(d, c)
	if err != nil {
		t.Fatalf("%+v: %v", c, err)
	}
	return reabrir(t, out)
}

func cajaEn(x0, y0, x1, y1 float64) *[4]float64 { return &[4]float64{x0, y0, x1, y1} }

func TestCambiarUnaImagen(t *testing.T) {
	t.Parallel()
	const puesta = "q 40 0 0 40 20 100 cm /Im0 Do Q" // de (20,100) a (60,140)
	casos := []struct {
		nombre, contenido string
		giro              string // el de la página
		cambio            CambioDeObjeto
		en                [][2]int
		quiere            string
	}{
		{"moverla y estirarla", puesta, "", CambioDeObjeto{Rect: cajaEn(100, 20, 180, 80)}, append(esquinasDeCaja(100, 20, 180, 80), [2]int{40, 120}), "RVAY."},
		{"girarla a la derecha", puesta, "", CambioDeObjeto{Giro: 90}, esquinasDeCaja(20, 100, 60, 140), "ARYV"},
		{"girarla a la izquierda", puesta, "", CambioDeObjeto{Giro: -90}, esquinasDeCaja(20, 100, 60, 140), "VYRA"},
		{"girarla media vuelta", puesta, "", CambioDeObjeto{Giro: 180}, esquinasDeCaja(20, 100, 60, 140), "YAVR"},
		{"espejo", puesta, "", CambioDeObjeto{Voltear: "h"}, esquinasDeCaja(20, 100, 60, 140), "VRYA"},
		{"cabeza abajo", puesta, "", CambioDeObjeto{Voltear: "v"}, esquinasDeCaja(20, 100, 60, 140), "AYRV"},
		// Como se ve: en una página girada un cuarto, lo de la derecha está arriba en el papel.
		{"espejo en una página girada", puesta, "/Rotate 90", CambioDeObjeto{Voltear: "h"}, nil, ""},
		// Girada sobre su centro se saldría por abajo.
		{"girar una apaisada al pie", "q 100 0 0 20 20 10 cm /Im0 Do Q", "", CambioDeObjeto{Giro: 90}, esquinasDeCaja(60, 0, 80, 100), "ARYV"},
		{"girar una de pie al borde", "q 20 0 0 100 10 50 cm /Im0 Do Q", "", CambioDeObjeto{Giro: 90}, esquinasDeCaja(0, 90, 100, 110), "ARYV"},
		// Arriba, a la derecha, abajo y a la izquierda.
		{"girarla media escuadra", puesta, "", CambioDeObjeto{Giro: 45}, [][2]int{{40, 143}, {63, 120}, {40, 97}, {17, 120}}, "RVYA"},
		{"y en otra caja", puesta, "", CambioDeObjeto{Giro: 45, Rect: cajaEn(100, 100, 180, 180)}, [][2]int{{140, 172}, {172, 140}, {140, 108}, {108, 140}, {108, 172}}, "RVYA."},
		{"quitarla", puesta + " 0 0 1 rg 0 0 20 20 re f", "", CambioDeObjeto{Quitar: true}, [][2]int{{40, 120}, {10, 10}}, ".A"},
		// Lo pintado después sigue tapándola, y su color no cambia.
		{
			"moverla debajo de lo que tenía encima", "1 0 0 rg q 0 0 70 200 re W n " + puesta + " Q 0 1 1 rg 100 0 100 100 re f", "",
			CambioDeObjeto{Rect: cajaEn(80, 80, 120, 120)},
			append(esquinasDeCaja(80, 80, 120, 120), [2]int{40, 120}), "RVAC.",
		},
		{"traerla al frente", "0 1 1 rg " + puesta + " 0 0 200 200 re f", "", CambioDeObjeto{Orden: "frente"}, append(esquinasDeCaja(20, 100, 60, 140), [2]int{100, 50}), "RVAYC"},
		{"mandarla al fondo", "0 1 1 rg 0 0 40 200 re f " + puesta, "", CambioDeObjeto{Orden: "fondo"}, esquinasDeCaja(20, 100, 60, 140), "CVCY"},
		// El recorte va con ella: se ve la misma mitad.
		{"con su recorte", "q 20 100 20 40 re W n " + puesta + " Q", "", CambioDeObjeto{Rect: cajaEn(100, 100, 120, 140)}, [][2]int{{104, 136}, {116, 104}, {124, 136}, {30, 120}}, "RA.."},
		{"con un recorte que no es un rectángulo", "q 20 100 m 60 100 l 20 140 l h W n " + puesta + " Q", "", CambioDeObjeto{Rect: cajaEn(100, 100, 140, 140)}, [][2]int{{104, 104}, {136, 136}, {104, 128}}, "A.R"},
		{"encogerla dentro de su recorte", "q 20 100 20 40 re W n " + puesta + " Q", "", CambioDeObjeto{Rect: cajaEn(22, 104, 30, 120)}, [][2]int{{26, 117}, {26, 107}, {34, 117}}, "RA."},
		{"dentro de la caja de su recorte, que es un triángulo", "q 20 100 m 60 100 l 20 140 l h W n " + puesta + " Q", "", CambioDeObjeto{Rect: cajaEn(22, 102, 42, 122)}, [][2]int{{24, 104}, {24, 116}, {38, 112}}, "AR."},
		{"de un recorte que ya no la deja ver", "q 0 90 80 60 re W n " + puesta + " Q", "", CambioDeObjeto{Rect: cajaEn(120, 20, 160, 60)}, esquinasDeCaja(120, 20, 160, 60), "RVAY"},
		// Una Q de más no puede cerrar lo que se abre para dibujarla aparte.
		{"al frente de un estado sin cerrar", "q 0.5 0 0 0.5 0 0 cm q 0.5 0 0 0.5 0 0 cm 0 1 1 rg q 160 0 0 160 80 400 cm /Im0 Do Q 0 0 800 800 re f", "", CambioDeObjeto{Orden: "frente"}, append(esquinasDeCaja(20, 100, 60, 140), [2]int{100, 50}), "RVAYC"},
		{"con una Q de más", "Q 0.5 0 0 0.5 0 0 cm Q q 0 180 160 120 re W n q 80 0 0 80 40 200 cm /Im0 Do Q Q 0 0 1 rg 0 0 40 40 re f", "", CambioDeObjeto{Rect: cajaEn(120, 20, 160, 60)}, append(esquinasDeCaja(120, 20, 160, 60), [2]int{16, 16}, [2]int{24, 24}), "RVAYA."},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := reabrir(t, pdfDe200(t, c.contenido, recursosCuadro, c.giro, cuadro))
			c.cambio.IDs = []string{imagenesDe(t, d, 0)[0].ID}
			d = cambiarImagen(t, d, c.cambio)
			if c.giro != "" {
				// Vista girada a la derecha: el papel (x, y) se ve en (y, 200-x).
				if got := coloresEn(t, d, 0, esquinasDeCaja(100, 140, 140, 180)...); got != "RAVY" {
					t.Errorf("se ve %s", got)
				}
				return
			}
			if got := coloresEn(t, d, 0, c.en...); got != c.quiere {
				t.Errorf("se ve %s, quería %s", got, c.quiere)
			}
		})
	}
}

// paginasDe200 es un documento con una página de 200×200 por contenido, que comparten los
// recursos y los objetos `extra`, numerados desde el 5: el 3 y el 4 no se usan.
func paginasDe200(t *testing.T, recursos string, contenidos []string, extra ...string) *PDFDoc {
	t.Helper()
	objs := append([]string{"<< /Type /Catalog /Pages 2 0 R >>", "", "null", "null"}, extra...)
	hijas := ""
	for _, c := range contenidos {
		n := len(objs) + 1
		hijas += fmt.Sprintf("%d 0 R ", n)
		objs = append(objs, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents %d 0 R /Resources << %s >> >>", n+1, recursos),
			flujoPDF("", []byte(c)))
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", hijas, len(contenidos))
	return reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
}

// El mismo membrete sale en dos páginas, y su logotipo entre un fondo y una raya.
func TestCambiarUnaImagenDeUnFormulario(t *testing.T) {
	t.Parallel()
	const recursos = `/XObject << /Fm 6 0 R >>`
	membrete := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Matrix [1 0 0 1 0 100] /Resources << /XObject << /Im0 5 0 R >> >>",
		[]byte("0 1 1 rg 0 0 100 50 re f q 40 0 0 40 20 20 cm /Im0 Do Q 0 g 0 30 100 4 re f"))
	hoja := "/Fm Do 1 0 0 rg 150 0 50 50 re f"
	antes := append(esquinasDeCaja(20, 120, 60, 160), [2]int{40, 132}, [2]int{8, 108})
	for _, c := range []struct {
		nombre string
		cambio CambioDeObjeto
		en     [][2]int
		quiere string
	}{
		{"sin salir de él", CambioDeObjeto{Rect: cajaEn(50, 110, 90, 150)}, append(esquinasDeCaja(50, 110, 90, 150), [2]int{70, 132}, [2]int{30, 125}), "RVAYNC"},
		{"fuera de él, y la raya sigue encima", CambioDeObjeto{Rect: cajaEn(80, 110, 120, 150)}, append(esquinasDeCaja(80, 110, 120, 150), [2]int{90, 132}, [2]int{110, 132}, [2]int{30, 125}), "RVAYNVC"},
		{"al frente de la página", CambioDeObjeto{Rect: cajaEn(140, 20, 180, 60), Orden: "frente"}, append(esquinasDeCaja(140, 20, 180, 60), [2]int{190, 10}), "RVAYR"},
		{"debajo de todo", CambioDeObjeto{Orden: "fondo"}, append(esquinasDeCaja(20, 120, 60, 160), [2]int{40, 132}), "RVCCN"},
		{"quitarla", CambioDeObjeto{Quitar: true}, antes, "..CCNC"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := paginasDe200(t, recursos, []string{hoja, hoja}, cuadro, membrete)
			im := imagenesDe(t, d, 0)[0]
			if im.Fija || !im.Repetida {
				t.Errorf("fija %v, repetida %v", im.Fija, im.Repetida)
			}
			c.cambio.IDs = []string{im.ID}
			d = cambiarImagen(t, d, c.cambio)
			if got := coloresEn(t, d, 0, c.en...); got != c.quiere {
				t.Errorf("se ve %s, quería %s", got, c.quiere)
			}
			// La otra página dibuja el mismo formulario y no cambia.
			if got := coloresEn(t, d, 1, antes...); got != "RVAYNC" {
				t.Errorf("la otra página cambió: %s", got)
			}
		})
	}
}

// Un formulario dentro de otro: la imagen sale de los dos y sigue debajo de lo que la tapaba.
func TestSacarUnaImagenDeUnFormularioDentroDeOtro(t *testing.T) {
	t.Parallel()
	dentro := flujoPDF("/Subtype /Form /BBox [0 0 50 50] /Resources << /XObject << /Im0 5 0 R >> >>", []byte("q 40 0 0 40 5 5 cm /Im0 Do Q 0 1 1 rg 0 0 10 50 re f"))
	fuera := flujoPDF("/Subtype /Form /BBox [0 0 60 60] /Resources << /XObject << /Fm 6 0 R >> >>", []byte("/Art BMC q 1 0 0 1 5 5 cm /Fm Do Q 0 g 0 0 60 4 re f EMC"))
	d := paginasDe200(t, "/XObject << /Fm 7 0 R >>", []string{"q 1 0 0 1 10 10 cm /Fm Do Q 1 0 0 rg 100 100 20 20 re f"}, cuadro, dentro, fuera)
	id := imagenesDe(t, d, 0)[0].ID
	if strings.Count(id, ".") != 2 {
		t.Fatalf("id %q", id)
	}
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{id}, Rect: cajaEn(100, 100, 180, 180)})
	puntos := append(esquinasDeCaja(100, 100, 180, 180), [2]int{104, 130}, [2]int{20, 40}, [2]int{50, 40}, [2]int{40, 12})
	if got := coloresEn(t, d, 0, puntos...); got != "RVRYAC.N" {
		t.Errorf("se ve %s", got)
	}
	if ims := imagenesDe(t, d, 0); len(ims) != 1 || ims[0].Rect != [4]float64{100, 100, 180, 180} || ims[0].Fija {
		t.Errorf("%+v", ims)
	}
}

// Antes se cambiaba el objeto, y con él todas las páginas que lo dibujaban.
func TestCambiarUnaImagenSoloDondeSePide(t *testing.T) {
	t.Parallel()
	const logo = "q 40 0 0 40 20 100 cm /Im0 Do Q"
	paginas := []string{logo + " q 40 0 0 40 120 20 cm /Im0 Do Q", logo, "q 40 0 0 40 21 100 cm /Im0 Do Q", "0 1 1 rg 0 0 200 200 re f " + logo}
	alli, otra := esquinasDeCaja(20, 100, 60, 140), esquinasDeCaja(120, 20, 160, 60)
	d := paginasDe200(t, recursosCuadro, paginas, cuadro)
	id := imagenesDe(t, d, 0)[0].ID
	ve := func(d *PDFDoc) []string {
		out := append(make([]string, 0, len(paginas)+1), coloresEn(t, d, 0, otra...))
		for i := range paginas {
			out = append(out, coloresEn(t, d, i, alli...))
		}
		return out
	}
	for _, c := range []struct {
		enTodas bool
		paginas int
		quiere  []string
	}{
		{false, 1, []string{"RVAY", "....", "RVAY", "RVAY", "RVAY"}},
		{true, 3, []string{"RVAY", "....", "....", "RVAY", "CCCC"}}, // la tercera la tiene en otro sitio
	} {
		out, n, err := CambiarObjetoPDF(d, CambioDeObjeto{IDs: []string{id}, Quitar: true, EnTodas: c.enTodas})
		if err != nil {
			t.Fatal(err)
		}
		if got := ve(reabrir(t, out)); n != c.paginas || !slices.Equal(got, c.quiere) {
			t.Errorf("en todas %v: %d páginas, %q; quería %d, %q", c.enTodas, n, got, c.paginas, c.quiere)
		}
	}
}

// Un escaneo en dos tiras se mueve, se gira y se cambia como una sola imagen.
func TestCambiarVariasImagenesALaVez(t *testing.T) {
	t.Parallel()
	const tiras = "q 40 0 0 20 20 120 cm /Im0 Do Q q 40 0 0 20 20 100 cm /Im0 Do Q"
	d := reabrir(t, pdfDe200(t, tiras, recursosCuadro, "", cuadro))
	ims := imagenesDe(t, d, 0)
	ids := []string{ims[1].ID, ims[0].ID}
	movida := cambiarImagen(t, d, CambioDeObjeto{IDs: ids, Rect: cajaEn(100, 0, 180, 160)})
	if got := coloresEn(t, movida, 0, append(esquinasDeCaja(100, 80, 180, 160), esquinasDeCaja(100, 0, 180, 80)...)...); got != "RVAYRVAY" {
		t.Errorf("movidas se ven %s", got)
	}
	girada := cambiarImagen(t, d, CambioDeObjeto{IDs: ids, Giro: 90})
	if got := coloresEn(t, girada, 0, append(esquinasDeCaja(20, 100, 40, 140), esquinasDeCaja(40, 100, 60, 140)...)...); got != "ARYVARYV" {
		t.Errorf("giradas se ven %s", got)
	}
	nueva := cambiarImagen(t, d, CambioDeObjeto{IDs: ids, Fichero: pngDeDos(t, 40, 40)})
	if ims := imagenesDe(t, nueva, 0); len(ims) != 1 || ims[0].Rect != [4]float64{20, 100, 60, 140} {
		t.Errorf("cambiadas por una: %+v", ims)
	}
}

// Alinear o repartir lleva cada una a su caja, diga el orden que diga, y no toca la que ya está.
func TestCadaImagenASuCaja(t *testing.T) {
	t.Parallel()
	const dos = "q 40 0 0 40 20 120 cm /Im0 Do Q q 20 0 0 20 100 40 cm /Im0 Do Q"
	d := paginasDe200(t, recursosCuadro, []string{dos, dos, "q 40 0 0 40 20 120 cm /Im0 Do Q"}, cuadro)
	ims := imagenesDe(t, d, 0)
	ids := []string{ims[1].ID, ims[0].ID}
	izquierda := CambioDeObjeto{IDs: ids, Cajas: [][4]float64{{20, 40, 40, 60}, {20, 120, 60, 160}}}
	for i, quiere := range []string{"RVAYRVAY", "RVAY....", "RVAY...."} {
		puntos := append(esquinasDeCaja(20, 120, 60, 160), esquinasDeCaja(20, 40, 40, 60)...)
		if got := coloresEn(t, cambiarImagen(t, d, izquierda), i, puntos...); got != quiere {
			t.Errorf("alineadas, en la página %d se ve %s", i, got)
		}
	}
	if got := contenidosDe(t, cambiarImagen(t, d, izquierda))[0]; strings.Count(got, "q 1 0 0 1 ") != 1 || !strings.HasPrefix(got, "q 40 0 0 40 20 120 cm /Im0 Do") {
		t.Errorf("se ha tocado la que ya estaba en su sitio: %s", got)
	}
	izquierda.EnTodas = true
	out, paginas, err := CambiarObjetoPDF(d, izquierda)
	if err != nil || paginas != 2 {
		t.Fatalf("en todas: %d páginas, %v", paginas, err)
	}
	if got := coloresEn(t, reabrir(t, out), 1, esquinasDeCaja(20, 40, 40, 60)...); got != "RVAY" {
		t.Errorf("en la segunda se ve %s", got)
	}
	// Al mismo tamaño, cada una desde el suyo.
	iguales := cambiarImagen(t, d, CambioDeObjeto{IDs: ids, Cajas: [][4]float64{{100, 40, 140, 80}, {20, 120, 60, 160}}})
	if got := coloresEn(t, iguales, 0, append(esquinasDeCaja(100, 40, 140, 80), esquinasDeCaja(20, 120, 60, 160)...)...); got != "RVAYRVAY" {
		t.Errorf("al mismo tamaño se ve %s", got)
	}
}

// pngDeDos es una imagen con la mitad de arriba roja y la de abajo azul.
func pngDeDos(t *testing.T, ancho, alto int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, dibujoDeDos(ancho, alto)); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func dibujoDeDos(ancho, alto int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			c := color.RGBA{R: 255, A: 255}
			if y >= alto/2 {
				c = color.RGBA{B: 255, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// Antes la nueva se estiraba hasta llenar la caja de la que sustituía.
func TestSustituirUnaImagenSinDeformarla(t *testing.T) {
	t.Parallel()
	var foto bytes.Buffer
	if err := jpeg.Encode(&foto, dibujoDeDos(80, 160), &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	const puesta = "q 80 0 0 80 20 100 cm /Im0 Do Q" // de (20,100) a (100,180)
	for _, c := range []struct {
		nombre, contenido, giro string
		fichero                 []byte
		en                      [][2]int
		quiere                  string
	}{
		{"apaisada", puesta, "", pngDeDos(t, 80, 40), [][2]int{{24, 155}, {96, 155}, {24, 125}, {60, 170}, {60, 110}}, "RRA.."},
		{"de pie", puesta, "", pngDeDos(t, 40, 80), [][2]int{{45, 176}, {75, 104}, {30, 140}, {90, 140}}, "RA.."},
		// La foto dice que hay que girarla a la derecha para verla: lo rojo queda a la derecha.
		{"una foto girada", puesta, "", conOrientacionEXIF(foto.Bytes(), 6), [][2]int{{96, 140}, {24, 140}, {60, 170}}, "RA."},
		// En una página girada se pone derecha como se ve: la cabeza, a la izquierda del papel.
		{"en una página girada", puesta, "/Rotate 90", pngDeDos(t, 40, 80), [][2]int{{140, 176}, {104, 145}, {60, 104}, {60, 176}}, ""},
		// Tumbada en el papel, la nueva queda derecha en su sitio.
		{"por una tumbada", "q 0 80 -80 0 100 100 cm /Im0 Do Q", "", pngDeDos(t, 80, 40), [][2]int{{24, 155}, {96, 125}, {60, 170}}, "RA."},
		{"por una inclinada", "q 40 40 -40 40 100 100 cm /Im0 Do Q", "", pngDeDos(t, 40, 40), [][2]int{{80, 140}, {100, 160}, {100, 120}, {120, 140}, {66, 174}}, "RRAA."},
		// Se ve por el mismo recorte.
		{"recortada", "q 20 100 40 80 re W n " + puesta + " Q", "", pngDeDos(t, 40, 80), [][2]int{{24, 176}, {56, 104}, {64, 140}}, "RA."},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := reabrir(t, pdfDe200(t, c.contenido, recursosCuadro, c.giro, cuadro))
			d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Fichero: c.fichero})
			if c.giro != "" {
				// Se ve en (100..180, 100..180): la imagen, de pie, en el centro.
				if got := coloresEn(t, d, 0, [2]int{140, 176}, [2]int{140, 104}, [2]int{110, 140}, [2]int{170, 140}); got != "RA.." {
					t.Errorf("se ve %s", got)
				}
				return
			}
			if got := coloresEn(t, d, 0, c.en...); got != c.quiere {
				t.Errorf("se ve %s, quería %s", got, c.quiere)
			}
		})
	}
}

// Sustituir y estirar a la vez: la caja nueva manda.
func TestSustituirYEstirarUnaImagen(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfDe200(t, "q 40 0 0 40 20 100 cm /Im0 Do Q", recursosCuadro, "", cuadro))
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Fichero: pngDeDos(t, 40, 40), Rect: cajaEn(100, 20, 180, 60)})
	if got := coloresEn(t, d, 0, append(esquinasDeCaja(100, 20, 180, 60), [2]int{40, 120})...); got != "RRAA." {
		t.Errorf("se ve %s", got)
	}
}

// Las escritas en el propio contenido (BI … EI) son como las demás.
func TestCambiarUnaImagenEnLinea(t *testing.T) {
	t.Parallel()
	const enLinea = "q 40 0 0 40 20 100 cm BI /W 2 /H 2 /CS /RGB /BPC 8 /F /AHx ID ff000000ff000000ffffff00> EI Q 0 0 1 rg 0 0 20 20 re f"
	d := paginasDe200(t, "", []string{enLinea, enLinea, strings.Replace(enLinea, "ff000000", "00000000", 1)})
	c := CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Rect: cajaEn(100, 20, 180, 80), EnTodas: true}
	out, n, err := CambiarObjetoPDF(d, c)
	if err != nil || n != 2 { // la tercera es otra
		t.Fatal(n, err)
	}
	d = reabrir(t, out)
	for i, quiere := range []string{"RVAYA.", "RVAYA."} {
		if got := coloresEn(t, d, i, append(esquinasDeCaja(100, 20, 180, 80), [2]int{10, 10}, [2]int{40, 120})...); got != quiere {
			t.Errorf("página %d: se ve %s", i, got)
		}
	}
	if got := coloresEn(t, d, 2, esquinasDeCaja(20, 100, 60, 140)...); got != "NVAY" {
		t.Errorf("la que es otra se ve %s", got)
	}
	if ims := imagenesDe(t, cambiarImagen(t, d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Quitar: true}), 0); len(ims) != 0 {
		t.Errorf("sigue ahí: %+v", ims)
	}
}

// Lo que se quita no se queda dentro del fichero, salvo que otra página lo dibuje.
func TestLaImagenQuitadaNoSeQuedaEnElFichero(t *testing.T) {
	t.Parallel()
	const puesta = "q 40 0 0 40 20 100 cm /Im0 Do Q"
	form := flujoPDF("/Subtype /Form /BBox [0 0 200 200]", []byte(puesta)) // sin recursos propios
	for _, c := range []struct {
		nombre    string
		contenido []string
		quedan    int
	}{
		{"era la única", []string{puesta}, 0},
		{"otra página la dibuja", []string{puesta, puesta}, 1},
		{"se dibuja otra vez", []string{puesta + " " + puesta}, 1},
		{"la dibuja un formulario con los recursos de la página", []string{puesta + " /Fm Do"}, 1},
	} {
		d := paginasDe200(t, "/XObject << /Im0 5 0 R /Fm 6 0 R >>", c.contenido, cuadro, form)
		out, _, err := CambiarObjetoPDF(d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Quitar: true})
		if err != nil {
			t.Fatal(err)
		}
		if n := len(imagenesDelFichero(t, out)); n != c.quedan {
			t.Errorf("%s: quedan %d, quería %d", c.nombre, n, c.quedan)
		}
	}
}

// Lo que viene detrás sigue donde estaba: el interlineado que deja un TD y la separación que
// deja un `"` también son estado, y hay que repetirlos.
func TestMoverUnaImagenNoCorreElTexto(t *testing.T) {
	t.Parallel()
	contenido := `BT /F1 12 Tf 10 180 Td (uno) Tj 0 -20 TD (dos) Tj 3 1 (tres) " ET ` +
		"q 0 90 80 60 re W n q 40 0 0 40 20 100 cm /Im0 Do Q Q BT 100 60 Td (cua tro) Tj T* (cin co) Tj ET"
	d := reabrir(t, pdfDe200(t, contenido, recursosCuadro+` /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >>`, "", cuadro))
	sitios := func(d *PDFDoc) []string {
		a, err := d.AnalizarEdicion(0)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(a.Fragmentos))
		for _, f := range a.Fragmentos {
			out = append(out, fmt.Sprintf("%s %.1f %.1f %.1f", f.Texto, f.X, f.Y, f.AnchoDisponible))
		}
		return out
	}
	antes := sitios(d)
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Rect: cajaEn(120, 100, 160, 140)})
	if got := sitios(d); len(antes) != 5 || !slices.Equal(got, antes) {
		t.Errorf("el texto pasó de %q a %q", antes, got)
	}
	if got := coloresEn(t, d, 0, esquinasDeCaja(120, 100, 160, 140)...); got != "RVAY" {
		t.Errorf("se ve %s", got)
	}
}

// Al cambiar de orden, una imagen se lleva las marcas que solo la rodean a ella, y la capa
// que la apaga la sigue apagando.
func TestElOrdenDeUnaImagenRespetaSusMarcas(t *testing.T) {
	t.Parallel()
	const puesta = "q 40 0 0 40 20 100 cm /Im0 Do Q"
	const recursos = recursosCuadro + " /Properties << /Capa 6 0 R >>"
	d := paginasDe200(t, recursos, []string{"/OC /Capa BDC " + puesta + " 0 0 1 rg 0 0 20 20 re f EMC /Art BMC " + puesta + " EMC 0 1 1 rg 0 0 200 200 re f"},
		cuadro, "<< /Type /OCG /Name (Capa) >>")
	ims := imagenesDe(t, d, 0)
	marcas := func(d *PDFDoc) string {
		p, _ := d.Pagina(0)
		contenido, err := d.contenidoDePagina(p)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, o := range d.opsDeContenido(contenido) {
			switch o.op {
			case "BMC", "BDC", "EMC", "Do", "f":
				b.WriteString(o.op + " ")
			}
		}
		return b.String()
	}
	for i, quiere := range []string{
		"BDC f EMC BMC Do EMC f BDC Do EMC ", // la capa se repite
		"BDC Do f EMC f BMC Do EMC ",         // la otra se muda entera
	} {
		if got := marcas(cambiarImagen(t, d, CambioDeObjeto{IDs: []string{ims[i].ID}, Orden: "frente"})); got != quiere {
			t.Errorf("imagen %d: %q, quería %q", i, got, quiere)
		}
	}
	// De la que está en una capa apagada no se ofrece nada.
	apagada := reabrir(t, []byte(strings.Replace(string(d.buf), "<< /Type /Catalog", "<< /OCProperties << /OCGs [6 0 R] /D << /OFF [6 0 R] >> >> /Type /Catalog", 1)))
	if ims := imagenesDe(t, apagada, 0); len(ims) != 1 {
		t.Errorf("con la capa apagada hay %d imágenes", len(ims))
	}
}

// Las que no se pueden sacar de su sitio lo dicen, y aun así se quitan y se cambian.
func TestImagenesQueNoSePuedenMover(t *testing.T) {
	t.Parallel()
	const puesta = "q 40 0 0 40 20 100 cm /Im0 Do Q"
	const letra = recursosCuadro + ` /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >>`
	for nombre, contenido := range map[string]string{
		"recortada con letras":         "q BT 7 Tr /F1 90 Tf 10 100 Td (M) Tj ET " + puesta + " Q",
		"en un contenido sin cerrar":   puesta + " (abierta",
		"dentro de un bloque de texto": "BT " + puesta + " ET",
	} {
		d := reabrir(t, pdfDe200(t, contenido, letra, "", cuadro))
		im := imagenesDe(t, d, 0)[0]
		if !im.Fija {
			t.Errorf("%s: se deja mover", nombre)
		}
		for _, c := range []CambioDeObjeto{{Rect: cajaEn(100, 100, 140, 140)}, {Cajas: [][4]float64{{100, 100, 140, 140}}}, {Giro: 90}, {Voltear: "h"}, {Orden: "fondo"}} {
			c.IDs = []string{im.ID}
			if _, _, err := CambiarObjetoPDF(d, c); err == nil || !strings.Contains(err.Error(), "cannot be moved") {
				t.Errorf("%s: %+v: %v", nombre, c, err)
			}
		}
		if ims := imagenesDe(t, cambiarImagen(t, d, CambioDeObjeto{IDs: []string{im.ID}, Fichero: pngDeDos(t, 4, 4)}), 0); len(ims) != 1 || ims[0].Ancho != 4 {
			t.Errorf("%s: cambiada: %+v", nombre, ims)
		}
		if ims := imagenesDe(t, cambiarImagen(t, d, CambioDeObjeto{IDs: []string{im.ID}, Quitar: true}), 0); len(ims) != 0 {
			t.Errorf("%s: quitada: %+v", nombre, ims)
		}
	}
}

func TestImagenesDeLaPagina(t *testing.T) {
	t.Parallel()
	const puesta = "q 40 0 0 40 20 100 cm /Im0 Do Q"
	mascara := flujoPDF("/Subtype /Image /Width 8 /Height 1 /ImageMask true /BitsPerComponent 1", []byte{0x0F})
	ve := func(contenido string) ObjetoDePagina {
		t.Helper()
		d := reabrir(t, pdfDe200(t, contenido, "/XObject << /Im0 5 0 R /Im1 6 0 R >>", "", cuadro, mascara))
		ims := imagenesDe(t, d, 0)
		if len(ims) != 1 {
			t.Fatalf("%s: %d imágenes", contenido, len(ims))
		}
		return ims[0]
	}
	if im := ve(puesta); im.Rect != [4]float64{20, 100, 60, 140} || im.Ancho != 2 || im.Alto != 2 || im.Torcida || im.Fija || im.Repetida || im.EsMascara {
		t.Errorf("%+v", im)
	}
	if im := ve("q 0 110 40 100 re W n " + puesta + " Q"); im.Rect != [4]float64{20, 110, 40, 140} {
		t.Errorf("recortada: %+v", im.Rect)
	}
	if im := ve("q 40 40 -40 40 100 100 cm /Im1 Do Q"); !im.Torcida || !im.EsMascara || im.Ancho != 8 {
		t.Errorf("%+v", im)
	}
	if im := ve("q 0 40 -40 0 100 100 cm /Im0 Do Q"); im.Torcida {
		t.Errorf("a escuadra no está torcida: %+v", im)
	}
	// Lo que no se ve no se ofrece: tapada por su recorte, fuera de la hoja.
	d := reabrir(t, pdfDe200(t, "q 0 0 10 10 re W n "+puesta+" Q q 40 0 0 40 300 100 cm /Im0 Do Q /Nada Do", recursosCuadro, "", cuadro))
	if ims := imagenesDe(t, d, 0); len(ims) != 0 {
		t.Errorf("%+v", ims)
	}
	if _, err := d.ImagenesDeLaPagina(1); err == nil {
		t.Error("una página que no existe no falla")
	}
}

func TestPonerUnaImagen(t *testing.T) {
	t.Parallel()
	d := paginasDe200(t, "", []string{"0 1 1 rg 0 0 200 200 re f", "0 1 1 rg 0 0 200 200 re f q", ""})
	out, err := PonerImagenPDF(d, []int{0, 1}, 0, [4]float64{20, 100, 100, 180}, pngDeDos(t, 80, 40))
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	puntos := [][2]int{{24, 155}, {96, 125}, {60, 170}, {60, 110}}
	if a, b, c := coloresEn(t, d, 0, puntos...), coloresEn(t, d, 1, puntos...), coloresEn(t, d, 2, puntos...); a != "RACC" || b != "RACC" || c != "...." {
		t.Errorf("se ven %s, %s y %s", a, b, c)
	}
	if n := len(imagenesDelFichero(t, out)); n != 1 {
		t.Errorf("la imagen va %d veces en el fichero", n)
	}
	// En una girada, derecha como se ve.
	girada := reabrir(t, pdfDe200(t, "", "", "/Rotate 90"))
	if out, err = PonerImagenPDF(girada, []int{0}, 0, [4]float64{20, 100, 100, 180}, pngDeDos(t, 40, 80)); err != nil {
		t.Fatal(err)
	}
	if got := coloresEn(t, reabrir(t, out), 0, [2]int{140, 176}, [2]int{140, 104}, [2]int{110, 140}); got != "RA." {
		t.Errorf("en la girada se ve %s", got)
	}
	// La caja es de la página que se mira: en otra con otro giro, donde se ve en esa.
	mezcla := paginasDe200(t, "", []string{"", ""})
	mezcla = reabrir(t, []byte(strings.Replace(string(mezcla.buf), "/Type /Page /Parent", "/Rotate 90 /Type /Page /Parent", 1)))
	if out, err = PonerImagenPDF(mezcla, []int{0, 1}, 0, [4]float64{20, 100, 100, 180}, pngDeDos(t, 40, 40)); err != nil {
		t.Fatal(err)
	}
	if got := coloresEn(t, reabrir(t, out), 1, esquinasDeCaja(100, 100, 180, 180)...); got != "RRAA" {
		t.Errorf("en la que no está girada se ve %s", got)
	}
	for _, r := range [][4]float64{{20, 20, 20, 40}, {40, 20, 20, 40}, {0, 0, math.NaN(), 20}, {0, 0, 2e6, 20}} {
		if _, err := PonerImagenPDF(d, []int{0}, 0, r, pngDeDos(t, 4, 4)); err == nil {
			t.Errorf("%v no falla", r)
		}
	}
}

func TestCambiosDeImagenQueNoValen(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfDe200(t, "q 40 0 0 40 20 100 cm /Im0 Do Q", recursosCuadro, "", cuadro))
	id := imagenesDe(t, d, 0)[0].ID
	for _, c := range []CambioDeObjeto{
		{IDs: []string{id}},
		{Quitar: true},
		{IDs: []string{"999"}, Quitar: true},
		{IDs: []string{id + ".1"}, Quitar: true},
		{IDs: []string{id, "999"}, Quitar: true},
		{Pagina: 1, IDs: []string{id}, Quitar: true},
		{Pagina: -1, IDs: []string{id}, Quitar: true},
		{IDs: []string{id}, Voltear: "x"},
		{IDs: []string{id}, Orden: "arriba"},
		{IDs: []string{id}, Giro: math.Inf(1)},
		{IDs: []string{id}, Giro: math.NaN()},
		{IDs: []string{id}, Rect: cajaEn(0, 0, 10, 0)},
		{IDs: []string{id}, Rect: cajaEn(0, 0, 0, 10)},
		{IDs: []string{id}, Fichero: []byte("esto no es una imagen")},
		{IDs: []string{id}, Cajas: [][4]float64{{0, 0, 10, 10}, {0, 0, 10, 10}}},
		{IDs: []string{id}, Cajas: [][4]float64{{0, 0, 10, 0}}},
		{IDs: []string{id}, Cajas: [][4]float64{{0, 0, 10, 10}}, Rect: cajaEn(0, 0, 10, 10)},
		{IDs: []string{id}, Cajas: [][4]float64{{0, 0, 10, 10}}, Giro: 90},
		{IDs: []string{id}, Cajas: [][4]float64{{0, 0, 10, 10}}, Voltear: "h"},
		{IDs: []string{id}, Cajas: [][4]float64{{0, 0, 10, 10}}, Quitar: true},
		{IDs: []string{id}, Cajas: [][4]float64{{0, 0, 10, 10}}, Fichero: pngDeDos(t, 4, 4)},
	} {
		if _, _, err := CambiarObjetoPDF(d, c); err == nil {
			t.Errorf("%+v no falla", c)
		}
	}
}

func TestEditarImagenesPorLaOperacion(t *testing.T) {
	t.Parallel()
	const puesta = "q 40 0 0 40 20 100 cm /Im0 Do Q"
	d := paginasDe200(t, recursosCuadro, []string{puesta, puesta}, cuadro)
	hacer := func(d *PDFDoc, fichero []byte, campos map[string]string) EditOperationResult {
		t.Helper()
		r, err := ApplyEditOperation(d, EditOperationInput{Fields: campos, Image: fichero})
		if err != nil {
			t.Fatalf("%v: %v", campos, err)
		}
		return r
	}
	var lista struct {
		Imagenes []ObjetoDePagina `json:"imagenes"`
	}
	if err := json.Unmarshal(hacer(d, nil, map[string]string{"op": "imagenes", "paginas": "2"}).Data, &lista); err != nil || len(lista.Imagenes) != 1 || lista.Imagenes[0].Pagina != 1 {
		t.Fatalf("%+v %v", lista, err)
	}
	if !lista.Imagenes[0].Repetida {
		t.Error("no dice que está en las dos")
	}
	id := lista.Imagenes[0].ID
	if err := json.Unmarshal(hacer(paginasDe200(t, recursosCuadro, []string{puesta, "", puesta}, cuadro), nil, map[string]string{"op": "imagenes", "paginas": "1-3"}).Data, &lista); err != nil || len(lista.Imagenes) != 2 || lista.Imagenes[1].Pagina != 2 {
		t.Errorf("%+v %v", lista, err)
	}
	r := hacer(d, pngDeDos(t, 40, 40), map[string]string{"op": "imagen", "cambio": `{"pagina":1,"ids":["` + id + `"],"rect":[100,20,140,60],"en_todas":true}`})
	if h := EditOperationHeaders(r)["X-Sytue-Reemplazos"]; h != "2" {
		t.Errorf("páginas cambiadas: %q", h)
	}
	for i := range 2 {
		if got := coloresEn(t, reabrir(t, r.Data), i, esquinasDeCaja(100, 20, 140, 60)...); got != "RRAA" {
			t.Errorf("página %d: %s", i, got)
		}
	}
	r = hacer(d, pngDeDos(t, 40, 40), map[string]string{"op": "poner-imagen", "paginas": "2", "rect": "[100,20,140,60]"})
	if a, b := coloresEn(t, reabrir(t, r.Data), 0, [2]int{120, 50}), coloresEn(t, reabrir(t, r.Data), 1, [2]int{120, 50}); a != "." || b != "R" {
		t.Errorf("añadida se ve %s y %s", a, b)
	}
	// La caja es de la primera página que se dice, no de la primera del documento.
	girada := reabrir(t, []byte(strings.Replace(string(d.buf), "/Type /Page /Parent", "/Rotate 90 /Type /Page /Parent", 1)))
	r = hacer(girada, pngDeDos(t, 40, 40), map[string]string{"op": "poner-imagen", "paginas": "2", "rect": "[100,20,140,60]"})
	if got := coloresEn(t, reabrir(t, r.Data), 1, esquinasDeCaja(100, 20, 140, 60)...); got != "RRAA" {
		t.Errorf("con la primera girada, en la segunda se ve %s", got)
	}
	for _, campos := range []map[string]string{{"op": "poner-imagen", "paginas": "2", "rect": "[100,20,140,60]"}, {"op": "imagen", "cambio": `{"pagina":0}`}} {
		if _, err := ApplyEditOperation(d, EditOperationInput{Fields: campos}); err == nil {
			t.Errorf("%v no falla", campos)
		}
	}
}

// contenidosDe son los de las páginas y los formularios de un fichero.
func contenidosDe(t *testing.T, d *PDFDoc) []string {
	t.Helper()
	var out []string
	for i := range d.NumPaginas() {
		p, err := d.Pagina(i)
		if err != nil {
			t.Fatal(err)
		}
		contenido, err := d.contenidoDePagina(p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(contenido))
	}
	for _, num := range slices.Sorted(maps.Keys(d.xref)) {
		o, _ := d.objeto(num)
		st, ok := o.(*pdfStream)
		if !ok || st.Dict["Subtype"] != pdfName("Form") {
			continue
		}
		datos, err := d.datosParaPintar(st)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(datos))
	}
	return out
}

// Si nada recorta la imagen solo cambia su matriz; si algo la recorta se dibuja aparte, con
// su estado repetido y sin lo que ya no cuenta.
func TestMoverUnaImagenTocaLoJusto(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfDe200(t, "0 g q 40 0 0 40 20 100 cm /Im0 Do Q", recursosCuadro, "", cuadro))
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Rect: cajaEn(60, 100, 100, 140)})
	if got := contenidosDe(t, d)[0]; strings.Join(strings.Fields(got), " ") != "0 g q 40 0 0 40 20 100 cm q 1 0 0 1 1 0 cm /Im0 Do Q Q" {
		t.Errorf("quedó %q", got)
	}
	if got := contenidosDe(t, cambiarImagen(t, d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Quitar: true}))[0]; strings.TrimSpace(got) != "0 g" {
		t.Errorf("quitada, queda %q", got)
	}
	d = reabrir(t, pdfDe200(t, "3 w /Pattern cs /P1 scn 7 w 0 g 0 90 80 60 re W n q 40 0 0 40 20 100 cm /Im0 Do Q", recursosCuadro, "", cuadro))
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Orden: "frente"})
	got := contenidosDe(t, d)[0]
	if suyo := got[strings.LastIndex(got, "/Im0 Do")-60:]; strings.Contains(suyo, "3 w") || strings.Contains(suyo, "scn") || !strings.Contains(suyo, "7 w") || !strings.Contains(suyo, "0 g") {
		t.Errorf("el estado repetido es %q", suyo)
	}
}

// Los trozos en que se parte un formulario son contenidos completos, ninguno vacío, y el
// mismo cambio en varias páginas se escribe una vez.
func TestSacarUnaImagenDejaTrozosEnteros(t *testing.T) {
	t.Parallel()
	form := func(contenido string) string {
		return flujoPDF("/Subtype /Form /BBox [0 0 100 100] /Resources << /XObject << /Im0 5 0 R >> >>", []byte(contenido))
	}
	const suya = "q 40 0 0 40 20 20 cm /Im0 Do Q"
	for _, c := range []struct {
		nombre, contenido string
		formularios       int // además del original, que sigue en su sitio si alguien lo dibuja
	}{
		{"en medio de una marca", "/Art BMC q 0 0 1 rg 0 0 100 50 re f " + suya + " 0 g 0 30 100 4 re f Q EMC", 3},
		{"con nada detrás", "0 0 1 rg 0 0 100 50 re f " + suya, 2},
		{"sola", suya, 1},
	} {
		d := paginasDe200(t, "/XObject << /Fm 6 0 R >>", []string{"/Fm Do", "/Fm Do"}, cuadro, form(c.contenido))
		id := imagenesDe(t, d, 0)[0].ID
		out, n, err := CambiarObjetoPDF(d, CambioDeObjeto{IDs: []string{id}, Rect: cajaEn(80, 110, 120, 150), EnTodas: true})
		if err != nil || n != 2 {
			t.Fatal(c.nombre, n, err)
		}
		contenidos := contenidosDe(t, reabrir(t, out))
		if len(contenidos) != 2+c.formularios {
			t.Errorf("%s: %d contenidos: %q", c.nombre, len(contenidos), contenidos)
		}
		for _, contenido := range contenidos {
			estados, marcas := 0, 0
			for _, palabra := range strings.Fields(contenido) {
				switch palabra {
				case "q":
					estados++
				case "Q":
					estados--
				case "BMC":
					marcas++
				case "EMC":
					marcas--
				}
				if estados < 0 || marcas < 0 {
					break
				}
			}
			if estados != 0 || marcas != 0 {
				t.Errorf("%s: sin cerrar: %q", c.nombre, contenido)
			}
		}
	}
}

// La nueva no puede llamarse como otra que ya está, ni quedarse al alcance de donde no se
// dibuja: al quitarla, seguiría dentro del fichero.
func TestElNombreDeLaImagenNueva(t *testing.T) {
	t.Parallel()
	const puesta = "q 40 0 0 40 20 100 cm /Im0 Do Q"
	roja := flujoPDF("/Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceRGB /BitsPerComponent 8", []byte{255, 0, 0})
	d := paginasDe200(t, "/XObject << /Im0 5 0 R /SytueImg1 6 0 R >>", []string{puesta + " q 40 0 0 40 120 20 cm /SytueImg1 Do Q"}, cuadro, roja)
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Fichero: pngDeDos(t, 40, 40)})
	if got := coloresEn(t, d, 0, append(esquinasDeCaja(20, 100, 60, 140), esquinasDeCaja(120, 20, 160, 60)...)...); got != "RRAARRRR" {
		t.Errorf("se ve %s", got)
	}

	// Ni la segunda que se añade puede pisar a la primera.
	var negra bytes.Buffer
	if err := png.Encode(&negra, image.NewGray(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	for i, fichero := range [][]byte{pngDeDos(t, 40, 40), negra.Bytes()} {
		x := float64(100 + 50*i)
		out, err := PonerImagenPDF(d, []int{0}, 0, [4]float64{x, 120, x + 40, 160}, fichero)
		if err != nil {
			t.Fatal(err)
		}
		d = reabrir(t, out)
	}
	if got := coloresEn(t, d, 0, append(esquinasDeCaja(20, 100, 60, 140), [2]int{140 - 4, 156}, [2]int{154, 124}, [2]int{124, 24})...); got != "RRAARNR" {
		t.Errorf("tras añadir dos se ve %s", got)
	}

	form := flujoPDF("/Subtype /Form /BBox [0 0 100 100] /Resources << /XObject << /Im0 5 0 R >> >>",
		[]byte("0 0 1 rg 0 0 100 50 re f q 40 0 0 40 20 20 cm /Im0 Do Q 0 g 0 30 100 4 re f"))
	d = paginasDe200(t, "/XObject << /Fm 6 0 R >>", []string{"/Fm Do"}, cuadro, form)
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Fichero: pngDeDos(t, 40, 40), Rect: cajaEn(80, 110, 120, 150)})
	out, _, err := CambiarObjetoPDF(d, CambioDeObjeto{IDs: []string{imagenesDe(t, d, 0)[0].ID}, Quitar: true})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(imagenesDelFichero(t, out)); n != 0 {
		t.Errorf("quitada, quedan %d imágenes en el fichero", n)
	}
}

// En las demás páginas solo cambia la misma imagen, y donde se pueda.
func TestCambiarEnTodasSoloLaMismaImagen(t *testing.T) {
	t.Parallel()
	const puesta = "q 40 0 0 40 20 100 cm /Im0 Do Q"
	const otra = "q 40 0 0 40 20 100 cm /Im1 Do Q" // otro objeto, aunque sea igual
	d := paginasDe200(t, "/XObject << /Im0 5 0 R /Im1 6 0 R >>", []string{puesta, otra, puesta + " (abierta"}, cuadro, cuadro)
	ids := []string{imagenesDe(t, d, 0)[0].ID}
	for _, c := range []struct {
		cambio  CambioDeObjeto
		paginas int
	}{
		{CambioDeObjeto{Rect: cajaEn(100, 20, 140, 60)}, 1}, // la tercera no la deja sacar de su sitio
		{CambioDeObjeto{Quitar: true}, 2},
	} {
		c.cambio.IDs, c.cambio.EnTodas = ids, true
		if _, n, err := CambiarObjetoPDF(d, c.cambio); err != nil || n != c.paginas {
			t.Errorf("%+v: %d páginas, %v", c.cambio, n, err)
		}
	}
}

// La que sustituye a varias se queda donde se pintaba la primera, se digan en el orden que se
// digan: aquí, debajo de la franja.
func TestLaImagenNuevaOcupaElSitioDeLaPrimera(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfDe200(t, "q 40 0 0 40 20 100 cm /Im0 Do Q 0 1 1 rg 0 125 200 20 re f q 40 0 0 40 60 100 cm /Im0 Do Q", recursosCuadro, "", cuadro))
	ims := imagenesDe(t, d, 0)
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{ims[1].ID, ims[0].ID}, Fichero: pngDeDos(t, 80, 40)})
	if got := coloresEn(t, d, 0, [2]int{24, 122}, [2]int{24, 130}, [2]int{96, 130}, [2]int{96, 110}); got != "RCCA" {
		t.Errorf("se ve %s", got)
	}
}

// Dos que se tapan llegan al frente igual de apiladas, se digan en el orden que se digan.
func TestVariasImagenesAlFrenteSiguenApiladas(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfDe200(t, "q 40 0 0 40 20 100 cm /Im0 Do Q q 40 0 0 40 40 100 cm /Im0 Do Q", recursosCuadro, "", cuadro))
	ims := imagenesDe(t, d, 0)
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{ims[1].ID, ims[0].ID}, Orden: "frente"})
	if got := coloresEn(t, d, 0, [2]int{24, 136}, [2]int{44, 136}, [2]int{76, 136}); got != "RRV" {
		t.Errorf("se ve %s", got)
	}
}

// Un estado que cambia sin parar no hace que la imagen se quede fija: solo cuenta el último.
func TestMoverUnaImagenTrasMuchosColores(t *testing.T) {
	t.Parallel()
	contenido := strings.Repeat("0.1234567 0.1234567 0.1234567 rg\n", maxEstadoRepetido/30) + "q 40 0 0 40 20 100 cm /Im0 Do Q"
	d := reabrir(t, pdfDe200(t, contenido, recursosCuadro, "", cuadro))
	if im := imagenesDe(t, d, 0)[0]; im.Fija {
		t.Error("se queda fija")
	}
}

// Lo que apaga una capa no se ofrece, y un formulario que se dibuja a sí mismo cuenta una vez.
func TestImagenesQueNoSeOfrecen(t *testing.T) {
	t.Parallel()
	conCapa := func(objeto string) string { return strings.Replace(objeto, "/Subtype", "/OC 8 0 R /Subtype", 1) }
	form := flujoPDF("/Subtype /Form /BBox [0 0 200 200] /Resources << /XObject << /Im0 5 0 R /Fm 7 0 R >> >>", []byte("q 40 0 0 40 20 20 cm /Im0 Do Q /Fm Do"))
	for _, c := range []struct {
		nombre, dibuja, capa string
		quiere               int
	}{
		{"la imagen con la capa apagada", "q 40 0 0 40 20 100 cm /Im1 Do Q", "OFF", 0},
		{"y encendida", "q 40 0 0 40 20 100 cm /Im1 Do Q", "ON", 1},
		{"el formulario con la capa apagada", "/Fm Do", "OFF", 0},
		{"y encendida, una vez", "/Fm Do", "ON", 1},
	} {
		d := paginasDe200(t, "/XObject << /Im1 6 0 R /Fm 7 0 R >>", []string{c.dibuja}, cuadro, conCapa(cuadro), conCapa(form), "<< /Type /OCG /Name (Capa) >>")
		d = reabrir(t, []byte(strings.Replace(string(d.buf), "<< /Type /Catalog", "<< /OCProperties << /OCGs [8 0 R] /D << /"+c.capa+" [8 0 R] >> >> /Type /Catalog", 1)))
		if ims := imagenesDe(t, d, 0); len(ims) != c.quiere {
			t.Errorf("%s: %d imágenes", c.nombre, len(ims))
		}
	}
}

// Leer las imágenes no pide permiso en un firmado; cambiarlas, sí.
func TestLasImagenesDeUnFirmado(t *testing.T) {
	t.Parallel()
	d := reabrir(t, firmadoConFormulario(t))
	for op, pide := range map[string]bool{"imagenes": false, "imagen": true, "poner-imagen": true} {
		_, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": op, "paginas": "1"}})
		if errors.Is(err, ErrInvalidaFirmas) != pide {
			t.Errorf("%s: %v", op, err)
		}
	}
}
