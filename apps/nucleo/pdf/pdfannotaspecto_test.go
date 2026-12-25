// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"image"
	"math"
	"reflect"
	"strings"
	"testing"
)

func conAspecto(indice int, p PropiedadesDeComentario) ComentarioCambiado {
	return ComentarioCambiado{Indice: indice, PropiedadesDeComentario: p}
}

// colorVisto es el del punto (x, y) de la página, con el origen abajo.
func colorVisto(t *testing.T, d *PDFDoc, x, y int) [3]int {
	t.Helper()
	img := pintadaRGBA(t, d.buf)
	p := img.RGBAAt(x, img.Bounds().Dy()-1-y)
	return [3]int{int(p.R), int(p.G), int(p.B)}
}

// parecido dice si es ese color, puesto con esa opacidad sobre el blanco.
func parecido(got [3]int, c [3]float64, opacidad float64) bool {
	for i, v := range c {
		if math.Abs(float64(got[i])-255*(1-opacidad+opacidad*v)) > 4 {
			return false
		}
	}
	return true
}

// cortes cuenta las veces que se interrumpe lo dibujado a lo largo de una fila.
func cortes(img *image.RGBA, y, x0, x1 int) int {
	n := 0
	for x := x0; x < x1; x++ {
		if hayTinta(img, x, img.Bounds().Dy()-1-y) && !hayTinta(img, x+1, img.Bounds().Dy()-1-y) {
			n++
		}
	}
	return n
}

func TestPropiedadesDeUnaForma(t *testing.T) {
	t.Parallel()
	for tipo, geometria := range map[TipoAnotacion]Anotacion{
		AnotRectangulo: {Rect: [4]float64{50, 50, 250, 250}},
		AnotElipse:     {Rect: [4]float64{50, 50, 250, 250}},
		AnotPoligono:   {Puntos: [][2]float64{{50, 50}, {250, 50}, {250, 250}, {50, 250}}},
	} {
		geometria.Tipo, geometria.Color, geometria.Grosor = tipo, rojoDeComentario, 4
		d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), geometria)
		leida := d.AnotacionesDelDocumento()[0]
		if leida.Opacidad != 0 || leida.Relleno != nil || leida.Guiones != nil || leida.Nube != 0 || leida.Puntas != nil || leida.Tamano != 0 {
			t.Errorf("%s: recién puesta dice %+v", tipo, leida)
		}
		m := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{
			AspectoDeComentario: AspectoDeComentario{Guiones: &[]float64{12, 6}, Relleno: &[]float64{0, 0.2, 0.8}},
			Opacidad:            new(0.5),
		}))
		leida = m.AnotacionesDelDocumento()[0]
		if leida.Opacidad != 0.5 || leida.Relleno == nil || *leida.Relleno != azulDeComentario || !reflect.DeepEqual(leida.Guiones, []float64{12, 6}) || leida.Grosor != 4 {
			t.Errorf("%s: dice %+v", tipo, leida)
		}
		if got := colorVisto(t, m, 150, 150); !parecido(got, azulDeComentario, 0.5) {
			t.Errorf("%s: por dentro se ve %v", tipo, got)
		}
		// Sin borde, sin relleno o rizada, lo demás sigue como estaba.
		sin := cambiado(t, m, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Borde: new(0.0)}, Opacidad: new(1.0)}))
		if _, puntos := tintaDe(t, sin, rojoDeComentario); puntos != 0 {
			t.Errorf("%s: sin borde quedan %d puntos", tipo, puntos)
		}
		if got := colorVisto(t, sin, 150, 150); !parecido(got, azulDeComentario, 1) {
			t.Errorf("%s: opaca se ve %v", tipo, got)
		}
		if leida := sin.AnotacionesDelDocumento()[0]; leida.Opacidad != 0 || leida.Grosor != 0 || leida.Guiones == nil {
			t.Errorf("%s: sin borde dice %+v", tipo, leida)
		}
		nube := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Nube: new(2.0)}}))
		if leida := nube.AnotacionesDelDocumento()[0]; leida.Nube != 2 {
			t.Errorf("%s: la nube dice %+v", tipo, leida)
		}
		recta, _ := tintaDe(t, d, rojoDeComentario)
		if tipo != AnotPoligono {
			// Se riza hacia dentro de su sitio.
			if rizada, _ := tintaDe(t, nube, rojoDeComentario); rizada.Dx() > recta.Dx()+2 {
				t.Errorf("%s: rizada ocupa %v y recta %v", tipo, rizada, recta)
			}
		} else if it := nube.comentariosEnumerados()[0].dict["IT"]; it != pdfName("PolygonCloud") {
			t.Errorf("la nube es %v", it)
		}
		lisa := cambiado(t, nube, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Nube: new(0.0)}}))
		if vuelta, _ := tintaDe(t, lisa, rojoDeComentario); tipo != AnotPoligono && vuelta != recta {
			t.Errorf("%s: alisada ocupa %v y antes %v", tipo, vuelta, recta)
		}
		if ad := lisa.comentariosEnumerados()[0].dict; ad["BE"] != nil || ad["IT"] != nil {
			t.Errorf("%s: alisada sigue diciendo %v %v", tipo, ad["BE"], ad["IT"])
		}
	}
}

func TestGuionesDeUnComentario(t *testing.T) {
	t.Parallel()
	d := comentado(
		t, paginaEnBlanco(t, "0 0 400 300", 0),
		Anotacion{Tipo: AnotLinea, Puntos: [][2]float64{{20, 50}, {200, 50}}, Color: rojoDeComentario},
		Anotacion{Tipo: AnotTinta, Trazos: [][][2]float64{{{20, 100}, {200, 100}}}, Color: rojoDeComentario},
		Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{20, 150, 200, 250}, Color: rojoDeComentario},
	)
	puestos := PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Guiones: &[]float64{10, 10}}}
	m := cambiado(t, d, conAspecto(0, puestos), conAspecto(1, puestos), conAspecto(2, puestos))
	// Al cambiar el grosor crecen con él, y quitarlos deja la línea seguida.
	m = cambiado(t, m, ComentarioCambiado{Indice: 0, Grosor: 3}, ComentarioCambiado{Indice: 1, Grosor: 3}, ComentarioCambiado{Indice: 2, Grosor: 3})
	seguidos := PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Guiones: &[]float64{}}}
	q := cambiado(t, m, conAspecto(0, seguidos), conAspecto(1, seguidos), conAspecto(2, seguidos))
	con, sin := pintadaRGBA(t, m.buf), pintadaRGBA(t, q.buf)
	for i, y := range []int{50, 100, 151} {
		if a, b := cortes(con, y, 10, 210), cortes(sin, y, 10, 210); a != 6 || b != 1 {
			t.Errorf("%d: %d trazos con guiones y %d sin ellos", i, a, b)
		}
		if leida := q.AnotacionesDelDocumento()[i]; leida.Guiones != nil || leida.Grosor != 3 {
			t.Errorf("%d: dice %+v", i, leida)
		}
		if bs, _ := q.comentariosEnumerados()[i].dict["BS"].(pdfDict); bs["S"] != pdfName("S") || bs["D"] != nil {
			t.Errorf("%d: sin guiones queda %v", i, bs)
		}
	}
	// Sin borde no hay nada que medir: al volver a tenerlo, los guiones son los que eran.
	sinBorde := cambiado(t, m, ComentarioCambiado{Indice: 2, PropiedadesDeComentario: PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Borde: new(0.0), Relleno: &[]float64{1, 1, 0}}}})
	otra := cambiado(t, sinBorde, conAspecto(2, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Borde: new(2.0)}}))
	if got := otra.AnotacionesDelDocumento()[2]; !reflect.DeepEqual(got.Guiones, []float64{15, 15}) || got.Grosor != 2 {
		t.Errorf("de vuelta dice %+v", got)
	}
}

// Los guiones de /Border valen igual que los de /BS: así los dibuja PDFium.
func TestGuionesEnBorder(t *testing.T) {
	t.Parallel()
	de := func(borde string) *image.RGBA {
		return pintarNube(t, "/Subtype /Square /Rect [10 10 90 90] /C [1 0 0] "+borde)
	}
	border, bs := de("/Border [0 0 2 [10 5]]"), de("/BS << /W 2 /S /D /D [10 5] >>")
	if n := pixelesDistintos(border, bs); n != 0 {
		t.Errorf("cambian %d píxeles", n)
	}
	if n := pixelesDistintos(border, de("/Border [0 0 2]")); n < 100 {
		t.Errorf("solo %d píxeles entre con guiones y sin ellos", n)
	}
}

func TestPuntasDeUnaLinea(t *testing.T) {
	t.Parallel()
	d := comentado(
		t, paginaEnBlanco(t, "0 0 400 300", 0),
		Anotacion{Tipo: AnotLinea, Puntos: [][2]float64{{50, 50}, {200, 50}}, Color: rojoDeComentario, Grosor: 4},
		Anotacion{Tipo: AnotPolilinea, Puntos: [][2]float64{{50, 150}, {120, 150}, {200, 150}}, Color: rojoDeComentario, Grosor: 4},
	)
	puntas := func(a, b string) PropiedadesDeComentario {
		return PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Puntas: &[2]string{a, b}}}
	}
	m := cambiado(t, d, conAspecto(0, puntas("Circle", "ClosedArrow")), conAspecto(1, puntas("Circle", "ClosedArrow")))
	for i, y := range []int{50, 150} {
		leida := m.AnotacionesDelDocumento()[i]
		if leida.Puntas == nil || *leida.Puntas != [2]string{"Circle", "ClosedArrow"} {
			t.Errorf("%d: dice %+v", i, leida)
		}
		// La primera cerrada va llena, del color de la línea.
		if got := colorVisto(t, m, 50, y+4); !parecido(got, rojoDeComentario, 1) {
			t.Errorf("%d: el círculo se ve %v", i, got)
		}
		if got := colorVisto(t, d, 50, y+4); parecido(got, rojoDeComentario, 1) {
			t.Errorf("%d: sin punta ya había algo", i)
		}
	}
	// Vaciarla y cambiarla por otra cerrada la deja vacía.
	hueca := cambiado(t, m, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Relleno: &[]float64{}}}))
	hueca = cambiado(t, hueca, conAspecto(0, puntas("Square", "None")))
	if got := colorVisto(t, hueca, 50, 54); parecido(got, rojoDeComentario, 1) || hueca.AnotacionesDelDocumento()[0].Relleno != nil {
		t.Errorf("vacía se ve %v", got)
	}
	// Pedirla vacía de una vez, también.
	a := puntas("Circle", "None")
	a.Relleno = &[]float64{}
	if got := cambiado(t, d, conAspecto(0, a)).AnotacionesDelDocumento()[0].Relleno; got != nil {
		t.Errorf("queda llena de %v", got)
	}
	// Basta con una, del lado que sea; una abierta no se llena, y lo que ya estaba lleno se respeta.
	for _, x := range []struct {
		p     [2]string
		llena bool
	}{{[2]string{"Diamond", "None"}, true}, {[2]string{"None", "ClosedArrow"}, true}, {[2]string{"OpenArrow", "Butt"}, false}} {
		if got := cambiado(t, d, conAspecto(0, puntas(x.p[0], x.p[1]))).AnotacionesDelDocumento()[0].Relleno; (got != nil) != x.llena {
			t.Errorf("%v: el relleno es %v", x.p, got)
		}
	}
	azul := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Relleno: &[]float64{0, 0.2, 0.8}}}))
	if got := cambiado(t, azul, conAspecto(0, puntas("Circle", "None"))).AnotacionesDelDocumento()[0].Relleno; got == nil || *got != azulDeComentario {
		t.Errorf("tenía el azul y queda %v", got)
	}
	if got := cambiado(t, m, conAspecto(0, puntas("None", "None"))).AnotacionesDelDocumento()[0].Puntas; got != nil {
		t.Errorf("sin puntas dice %v", got)
	}
}

func TestPropiedadesDeUnTextoLibre(t *testing.T) {
	t.Parallel()
	texto := "Hola a todos los que lleguen hasta aquí"
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotTextoLibre, Rect: [4]float64{40, 200, 240, 230}, Texto: texto, Color: rojoDeComentario, Tamano: 11})
	if leida := d.AnotacionesDelDocumento()[0]; leida.Tamano != 11 || leida.Relleno != nil || leida.Grosor != 0 || leida.Alineacion != 0 {
		t.Errorf("recién puesto dice %+v", leida)
	}
	m := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{
		AspectoDeComentario: AspectoDeComentario{Guiones: &[]float64{6, 6}, Relleno: &[]float64{1, 1, 0.6}, Borde: new(2.0), Alineacion: new(2)},
		Tamano:              new(24.0),
	}))
	leida := m.AnotacionesDelDocumento()[0]
	if leida.Tamano != 24 || leida.Relleno == nil || leida.Grosor != 2 || leida.Alineacion != 2 || leida.Texto != texto || *leida.Color != rojoDeComentario || len(leida.Guiones) != 2 {
		t.Errorf("dice %+v", leida)
	}
	// El cuadro crece hacia abajo, y dentro cabe todo lo que dice.
	if leida.Rect[0] != 40 || leida.Rect[2] != 240 || leida.Rect[3] != 230 || leida.Rect[1] > 230-3*24 {
		t.Errorf("el cuadro queda en %v", leida.Rect)
	}
	if got := strings.Join(strings.Fields(textoDeTodasLasPaginas(t, m.buf)[0]), " "); got != texto {
		t.Errorf("se lee %q", got)
	}
	tinta, _ := tintaDe(t, m, rojoDeComentario)
	if tinta.Min.Y < int(leida.Rect[1]) || tinta.Max.X < 230 {
		t.Errorf("la letra ocupa %v en %v", tinta, leida.Rect)
	}
	if got := colorVisto(t, m, 44, int(leida.Rect[3])-6); !parecido(got, [3]float64{1, 1, 0.6}, 1) {
		t.Errorf("el fondo se ve %v", got)
	}
	// Más pequeña no lo encoge, ni la que le ponen ya un sitio.
	if got := cambiado(t, m, conAspecto(0, PropiedadesDeComentario{Tamano: new(8.0)})).AnotacionesDelDocumento()[0].Rect; got != leida.Rect {
		t.Errorf("encoge a %v", got)
	}
	x := conAspecto(0, PropiedadesDeComentario{Tamano: new(24.0)})
	x.Rect = &[4]float64{40, 200, 240, 230}
	if got := cambiado(t, d, x).AnotacionesDelDocumento()[0].Rect; got != *x.Rect {
		t.Errorf("con su sitio, queda en %v", got)
	}
	largo := strings.Repeat("otra vez ", 30)
	if got := cambiado(t, d, ComentarioCambiado{Texto: &largo}).AnotacionesDelDocumento()[0].Rect; got[1] > 150 {
		t.Errorf("con más texto queda en %v", got)
	}
}

// En una página girada, hacia abajo es como se ve; y una llamada sigue señalando a lo suyo.
func TestUnTextoCreceHaciaAbajoComoSeVe(t *testing.T) {
	t.Parallel()
	grande := conAspecto(0, PropiedadesDeComentario{Tamano: new(40.0)})
	for giro, lado := range map[int]int{0: 1, 90: 2, 180: 3, 270: 0} {
		antes := [4]float64{150, 120, 250, 180}
		d := comentado(t, paginaEnBlanco(t, "0 0 400 300", giro), Anotacion{Tipo: AnotTextoLibre, Rect: antes, Texto: "uno dos tres cuatro cinco", Color: rojoDeComentario})
		m := cambiado(t, d, grande)
		despues := m.AnotacionesDelDocumento()[0].Rect
		for i := range antes {
			if (despues[i] != antes[i]) != (i == lado) {
				t.Errorf("a %d°, de %v a %v", giro, antes, despues)
			}
		}
	}
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotLlamada, Rect: [4]float64{150, 200, 250, 230}, Puntos: [][2]float64{{60, 60}, {150, 215}}, Texto: "uno dos tres cuatro cinco", Color: rojoDeComentario})
	m := cambiado(t, d, grande)
	a, b := d.comentariosEnumerados()[0].dict, m.comentariosEnumerados()[0].dict
	l := &lienzo{d: m}
	if !reflect.DeepEqual(l.reales(a["CL"]), l.reales(b["CL"])) {
		t.Errorf("señalaba a %v y ahora a %v", a["CL"], b["CL"])
	}
	cuadro := func(ad pdfDict) [4]float64 {
		r, rd := l.reales(ad["Rect"]), l.reales(ad["RD"])
		return [4]float64{r[0] + rd[0], r[1] + rd[1], r[2] - rd[2], r[3] - rd[3]}
	}
	de, queda := cuadro(a), cuadro(b)
	for i, crece := range []bool{false, true, false, false} {
		if (math.Abs(de[i]-queda[i]) > 0.01) != crece {
			t.Errorf("el cuadro pasa de %v a %v", de, queda)
		}
	}
	if queda[1] > 230-5*40 {
		t.Errorf("cinco renglones de 40 puntos no caben en %v", queda)
	}
	if caja := l.reales(b["Rect"]); caja[0] > 60 || caja[1] > min(60, queda[1]) {
		t.Errorf("no caben la llamada y el cuadro en %v", caja)
	}
}

func TestOpacidadDeUnaMarca(t *testing.T) {
	t.Parallel()
	d := comentado(
		t, paginaEnBlanco(t, "0 0 400 300", 0),
		Anotacion{Tipo: AnotResaltado, Rect: [4]float64{20, 20, 120, 60}, Color: rojoDeComentario},
		Anotacion{Tipo: AnotNota, Rect: [4]float64{200, 20, 220, 40}, Texto: "x", Color: rojoDeComentario},
	)
	m := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{Opacidad: new(0.25)}), conAspecto(1, PropiedadesDeComentario{Opacidad: new(0.25)}))
	if got := colorVisto(t, m, 70, 40); !parecido(got, rojoDeComentario, 0.25) {
		t.Errorf("la marca se ve %v", got)
	}
	if got := colorVisto(t, m, 202, 30); !parecido(got, rojoDeComentario, 0.25) {
		t.Errorf("la nota se ve %v", got)
	}
}

// El dibujo de un sello de otro programa no se toca: se pinta entero con esa opacidad, y volver
// atrás lo deja como estaba.
func TestOpacidadDeUnSello(t *testing.T) {
	t.Parallel()
	// Dos cuadros que se pisan, girados con la /Matrix y en su caja.
	sello := `<< /Type /Annot /Subtype /Stamp /Rect [40 40 140 140] /F 4 /AP << /N 6 0 R >> >>`
	dibujo := "0.8 0 0 rg 0 0 60 60 re f 0 0.2 0.8 rg 40 40 60 60 re f"
	forma := fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Matrix [0 1 -1 0 0 0] /Length %d >>\nstream\n%s\nendstream", len(dibujo), dibujo)
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", sello, forma))
	if err != nil {
		t.Fatal(err)
	}
	opaco := func(d *PDFDoc, v float64) *PDFDoc {
		return cambiado(t, d, conAspecto(0, PropiedadesDeComentario{Opacidad: &v}))
	}
	antes := pintadaRGBA(t, d.buf)
	for nombre, m := range map[string]*PDFDoc{"una vez": opaco(d, 0.4), "dos veces": opaco(opaco(d, 0.8), 0.4), "de menos a más": opaco(opaco(d, 0.1), 0.4)} {
		if got := m.AnotacionesDelDocumento()[0].Opacidad; got != 0.4 {
			t.Errorf("%s: dice %v", nombre, got)
		}
		despues := pintadaRGBA(t, m.buf)
		for _, p := range [][2]int{{45, 60}, {55, 95}, {90, 55}, {80, 60}} {
			a, b := antes.RGBAAt(p[0], p[1]), despues.RGBAAt(p[0], p[1])
			if !parecido([3]int{int(b.R), int(b.G), int(b.B)}, [3]float64{float64(a.R) / 255, float64(a.G) / 255, float64(a.B) / 255}, 0.4) {
				t.Errorf("%s: en %v había %v y se ve %v", nombre, p, a, b)
			}
		}
		if n := pixelesDistintos(antes, pintadaRGBA(t, opaco(m, 1).buf)); n != 0 {
			t.Errorf("%s: de vuelta cambian %d píxeles", nombre, n)
		}
	}
	// Uno que ya venía a medias no se vuelve más opaco que su dibujo.
	d.comentariosEnumerados()[0].dict["CA"] = 0.5
	if got := opaco(d, 0.9).AnotacionesDelDocumento()[0].Opacidad; got != 0.5 {
		t.Errorf("el que venía a la mitad dice %v", got)
	}
	if got := opaco(opaco(d, 0.25), 0.4).AnotacionesDelDocumento()[0].Opacidad; got != 0.4 {
		t.Errorf("de un cuarto pasa a %v", got)
	}
}

// Los nuestros traen su opacidad en el dibujo, y se cambia allí: a más también.
func TestOpacidadDeUnSelloNuestro(t *testing.T) {
	t.Parallel()
	pintadaDe := func(d *PDFDoc) *image.RGBA { // el que está abierto, sin volver a leerlo
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	poner := func(v float64) *PDFDoc {
		return comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotSello, Rect: [4]float64{40, 40, 240, 100}, Etiqueta: "VISTO", Color: rojoDeComentario, Opacidad: v})
	}
	for _, de := range []float64{0.3, 1} {
		for _, a := range []float64{0.3, 0.7, 1} {
			d := poner(de)
			comprimido, _, err := ComprimirPDF(d, CompresionSinPerdida)
			if err != nil {
				t.Fatal(err)
			}
			d = reabrir(t, comprimido)
			antes := pintadaRGBA(t, d.buf)
			m := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{Opacidad: &a}))
			if n := pixelesDistintos(antes, pintadaDe(d)); n != 0 {
				t.Errorf("de %v a %v: el documento de partida cambia %d píxeles", de, a, n)
			}
			x, y := pintadaRGBA(t, m.buf), pintadaRGBA(t, poner(a).buf)
			peor := 0
			for i := range x.Pix {
				peor = max(peor, int(x.Pix[i])-int(y.Pix[i]), int(y.Pix[i])-int(x.Pix[i]))
			}
			if peor > 1 {
				t.Errorf("de %v a %v hay hasta %d de diferencia con ponerlo así", de, a, peor)
			}
			if got := m.AnotacionesDelDocumento()[0].Opacidad; got != a && a < 1 || a == 1 && got != 0 {
				t.Errorf("de %v a %v dice %v", de, a, got)
			}
		}
	}
}

func TestBloquearYSoltarUnComentario(t *testing.T) {
	t.Parallel()
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{20, 20, 80, 60}, Color: rojoDeComentario})
	candado := func(si bool) PropiedadesDeComentario { return PropiedadesDeComentario{Bloqueado: &si} }
	texto := "x"
	// Bloquear va lo último, y soltar lo primero: se puede a la vez que otra cosa.
	x := conAspecto(0, candado(true))
	x.Color = &azulDeComentario
	m := cambiado(t, d, x)
	leida := m.AnotacionesDelDocumento()[0]
	if !leida.Bloqueado || leida.SoloLectura || *leida.Color != azulDeComentario {
		t.Errorf("bloqueado dice %+v", leida)
	}
	if f, _ := comoEntero(m.comentariosEnumerados()[0].dict["F"]); f != 4|1<<7|1<<9 {
		t.Errorf("/F %d", f)
	}
	for _, x := range []ComentarioCambiado{
		{Texto: &texto},
		conAspecto(0, PropiedadesDeComentario{Opacidad: new(0.5)}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Relleno: &[]float64{}}}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Borde: new(3.0)}}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Nube: new(1.0)}}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Guiones: &[]float64{3}}}),
	} {
		if _, err := CambiarComentariosPDF(m, []ComentarioCambiado{x}); !errors.Is(err, ErrComentarioBloqueado) {
			t.Errorf("%+v: %v", x, err)
		}
	}
	x = conAspecto(0, candado(false))
	x.Texto = &texto
	if leida := cambiado(t, m, x).AnotacionesDelDocumento()[0]; leida.Bloqueado || leida.Texto != texto {
		t.Errorf("suelto dice %+v", leida)
	}
	fijo, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", "<< /Type /Annot /Subtype /Square /Rect [20 20 80 60] /F 68 >>"))
	if err != nil {
		t.Fatal(err)
	}
	if leida := fijo.AnotacionesDelDocumento()[0]; !leida.SoloLectura || !leida.Bloqueado {
		t.Errorf("de solo lectura dice %+v", leida)
	}
	for _, si := range []bool{true, false} {
		if _, err := CambiarComentariosPDF(fijo, []ComentarioCambiado{conAspecto(0, candado(si))}); !errors.Is(err, ErrComentarioBloqueado) {
			t.Errorf("de solo lectura, candado %v: %v", si, err)
		}
	}
}

func TestPropiedadesQueNoSonDeEse(t *testing.T) {
	t.Parallel()
	d := comentado(
		t, paginaEnBlanco(t, "0 0 400 300", 0),
		Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{20, 20, 80, 60}},
		Anotacion{Tipo: AnotLinea, Puntos: [][2]float64{{20, 100}, {200, 100}}},
		Anotacion{Tipo: AnotResaltado, Rect: [4]float64{20, 200, 80, 220}},
		Anotacion{Tipo: AnotTextoLibre, Rect: [4]float64{200, 20, 300, 60}, Texto: "x"},
	)
	linea := func(l AspectoDeComentario) PropiedadesDeComentario {
		return PropiedadesDeComentario{AspectoDeComentario: l}
	}
	for i, x := range []ComentarioCambiado{
		conAspecto(0, PropiedadesDeComentario{Opacidad: new(0.0)}),
		conAspecto(0, PropiedadesDeComentario{Opacidad: new(1.1)}),
		conAspecto(0, PropiedadesDeComentario{Opacidad: new(math.NaN())}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Relleno: &[]float64{1}}}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Relleno: &[]float64{1, 1, 1.5}}}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Relleno: &[]float64{1, 1, -1}}}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Borde: new(-1.0)}}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Borde: new(101.0)}}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Borde: new(0.0)}}), // ni borde ni relleno
		conAspecto(0, PropiedadesDeComentario{Tamano: new(12.0)}),
		conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Alineacion: new(1)}}),
		conAspecto(0, linea(AspectoDeComentario{Nube: new(3.0)})),
		conAspecto(0, linea(AspectoDeComentario{Nube: new(-1.0)})),
		conAspecto(0, linea(AspectoDeComentario{Guiones: &[]float64{0, 0}})),
		conAspecto(0, linea(AspectoDeComentario{Guiones: &[]float64{-1, 3}})),
		conAspecto(0, linea(AspectoDeComentario{Guiones: &[]float64{1001}})),
		conAspecto(0, linea(AspectoDeComentario{Guiones: &[]float64{1, 1, 1, 1, 1, 1, 1, 1, 1}})),
		conAspecto(0, linea(AspectoDeComentario{Puntas: &[2]string{"None", "OpenArrow"}})),
		conAspecto(1, linea(AspectoDeComentario{Puntas: &[2]string{"None", "Rara"}})),
		conAspecto(1, linea(AspectoDeComentario{Puntas: &[2]string{"", "None"}})),
		conAspecto(1, linea(AspectoDeComentario{Nube: new(1.0)})),
		conAspecto(1, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Borde: new(1.0)}}),
		conAspecto(2, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Relleno: &[]float64{1, 1, 1}}}),
		conAspecto(2, linea(AspectoDeComentario{Guiones: &[]float64{3}})),
		conAspecto(3, PropiedadesDeComentario{Tamano: new(0.0)}),
		conAspecto(3, PropiedadesDeComentario{Tamano: new(2001.0)}),
		conAspecto(3, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Alineacion: new(3)}}),
		conAspecto(3, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Alineacion: new(-1)}}),
		conAspecto(3, linea(AspectoDeComentario{Nube: new(1.0)})),
	} {
		if _, err := CambiarComentariosPDF(d, []ComentarioCambiado{x}); err == nil {
			t.Errorf("%d se da por bueno", i)
		}
	}
	if _, err := AnadirAnotacionesPDF(d, []Anotacion{{Tipo: AnotNota, Rect: [4]float64{1, 1, 20, 20}, AspectoDeComentario: AspectoDeComentario{Nube: new(1.0)}}}); err == nil {
		t.Error("una nota rizada se da por buena")
	}
}

// Uno nuevo puede nacer ya con su línea.
func TestPonerUnComentarioConSuLinea(t *testing.T) {
	t.Parallel()
	d := comentado(
		t, paginaEnBlanco(t, "0 0 400 300", 0),
		Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{20, 20, 180, 160}, Color: rojoDeComentario, AspectoDeComentario: AspectoDeComentario{Nube: new(1.0)}},
		Anotacion{Tipo: AnotFlecha, Puntos: [][2]float64{{20, 200}, {200, 200}}, Color: rojoDeComentario, AspectoDeComentario: AspectoDeComentario{Guiones: &[]float64{8, 8}, Puntas: &[2]string{"Diamond", "OpenArrow"}}},
	)
	leidas := d.AnotacionesDelDocumento()
	if leidas[0].Nube != 1 || leidas[1].Puntas == nil || leidas[1].Puntas[0] != "Diamond" || len(leidas[1].Guiones) != 2 {
		t.Errorf("dicen %+v", leidas)
	}
	if n := cortes(pintadaRGBA(t, d.buf), 200, 10, 210); n < 8 {
		t.Errorf("%d trazos en la flecha", n)
	}
	if _, err := AnadirAnotacionesPDF(d, []Anotacion{{
		Tipo: AnotElipse, Rect: [4]float64{20, 20, 180, 160}, AspectoDeComentario: AspectoDeComentario{Borde: new(0.0)},
	}}); err == nil {
		t.Error("una forma que no se ve se da por buena")
	}
}

// Y un texto, con su marco, su fondo y su alineación, en un cuadro en el que quepa.
func TestPonerUnTextoConSuCuadro(t *testing.T) {
	t.Parallel()
	texto := "Lo que se escribe en un cuadro pequeño también se lee"
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{
		Tipo: AnotTextoLibre, Rect: [4]float64{40, 200, 200, 220}, Texto: texto, Tamano: 14, // en negro
		AspectoDeComentario: AspectoDeComentario{Borde: new(3.0), Relleno: &[]float64{1, 1, 0.6}, Alineacion: new(1)},
	})
	leida := d.AnotacionesDelDocumento()[0]
	if leida.Grosor != 3 || leida.Alineacion != 1 || leida.Relleno == nil || *leida.Relleno != [3]float64{1, 1, 0.6} || leida.Tamano != 14 || *leida.Color != [3]float64{} {
		t.Errorf("dice %+v", leida)
	}
	if leida.Rect[3] != 220 || leida.Rect[1] > 220-3*14 {
		t.Errorf("queda en %v", leida.Rect)
	}
	if got := strings.Join(strings.Fields(textoDeTodasLasPaginas(t, d.buf)[0]), " "); got != texto {
		t.Errorf("se lee %q", got)
	}
}

// El negro es un color como otro cualquiera.
func TestPonerUnComentarioEnNegro(t *testing.T) {
	t.Parallel()
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotLinea, Puntos: [][2]float64{{20, 50}, {200, 50}}, Grosor: 6})
	if got := colorVisto(t, d, 100, 50); got != [3]int{} {
		t.Errorf("se ve %v", got)
	}
}

// En chino, la letra de la casa no sabe escribirlo: no se cambia lo que no se podría enseñar.
func TestPropiedadesDeUnTextoQueNoSeSabeEscribir(t *testing.T) {
	t.Parallel()
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", "<< /Type /Annot /Subtype /FreeText /Rect [20 20 80 60] /F 4 /DA (0 g /Helv 12 Tf) /Contents <FEFF4F60597D> >>"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CambiarComentariosPDF(d, []ComentarioCambiado{conAspecto(0, PropiedadesDeComentario{Tamano: new(20.0)})}); !errors.Is(err, ErrLetraSinSustituto) {
		t.Errorf("%v", err)
	}
}

// El color de un comentario en gris o en CMYK también se lee.
func TestColorDeUnComentarioEnGrisOCMYK(t *testing.T) {
	t.Parallel()
	for c, quiere := range map[string]*[3]float64{"[0.5]": {0.5, 0.5, 0.5}, "[0 0 0 0]": {1, 1, 1}, "[]": nil, "[1 0 0]": {1, 0, 0}} {
		d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", "<< /Type /Annot /Subtype /Square /Rect [20 20 80 60] /C "+c+" >>"))
		if err != nil {
			t.Fatal(err)
		}
		if got := d.AnotacionesDelDocumento()[0].Color; !reflect.DeepEqual(got, quiere) {
			t.Errorf("/C %s: %v", c, got)
		}
	}
}

// En un PDF/A, dejar ver lo de debajo pide un grupo en la página para que lo siga siendo.
func TestLaOpacidadNoQuitaElPDFA(t *testing.T) {
	t.Parallel()
	for parte, sigue := range map[string]bool{"2": true, "1": false} {
		d := comentado(t, pdfADePrueba(t, parte, "B", 0, false), Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{20, 20, 80, 60}, Color: rojoDeComentario})
		if _, es := d.declaraPDFA(); !es {
			t.Fatalf("PDF/A-%s: comentado ya no lo es", parte)
		}
		m := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{Opacidad: new(0.5)}))
		if _, es := m.declaraPDFA(); es != sigue {
			t.Errorf("PDF/A-%s: lo es %v", parte, es)
		}
		if grupo := m.paginas[0].dict["Group"]; (grupo != nil) != sigue {
			t.Errorf("PDF/A-%s: el grupo es %v", parte, grupo)
		}
	}
	// La página que ya tiene el suyo no se vuelve a escribir: en el fichero sigue como estaba.
	d := comentado(t, pdfADePrueba(t, "2", "B", 0, false), Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{20, 20, 80, 60}, Color: rojoDeComentario})
	pagina, _ := d.resolver(pdfRef{Num: d.paginas[0].num}).(pdfDict)
	pagina["Group"] = pdfDict{"S": pdfName("Transparency")}
	if got := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{Opacidad: new(0.5)})).paginas[0].dict["Group"]; got != nil {
		t.Errorf("se le pone %v", got)
	}
}

// Uno en el que no caben los rizos, o al que el borde lo llena entero, se sigue viendo.
func TestUnaFormaPequenaNoDesaparece(t *testing.T) {
	t.Parallel()
	for _, tipo := range []TipoAnotacion{AnotRectangulo, AnotElipse} {
		d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: tipo, Rect: [4]float64{50, 50, 62, 70}, Color: rojoDeComentario, Grosor: 2})
		_, recta := tintaDe(t, d, rojoDeComentario)
		nube := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Nube: new(1.0)}}))
		if _, puntos := tintaDe(t, nube, rojoDeComentario); puntos != recta {
			t.Errorf("%s: rizada pinta %d puntos y recta %d", tipo, puntos, recta)
		}
		gruesa := cambiado(t, d, ComentarioCambiado{Grosor: 12})
		if caja, puntos := tintaDe(t, gruesa, rojoDeComentario); puntos < recta*3/2 || caja.Dx() > 13 || caja.Dy() > 21 {
			t.Errorf("%s: con el borde más ancho que ella pinta %d puntos en %v", tipo, puntos, caja)
		}
		if got := colorVisto(t, gruesa, 56, 60); !parecido(got, rojoDeComentario, 1) {
			t.Errorf("%s: por dentro se ve %v", tipo, got)
		}
	}
}

// Hay programas que dejan el texto solo en el dibujo: se lee de ahí, y al cambiarle algo no se
// pierde.
func TestUnTextoLibreQueSoloEstaEnSuDibujo(t *testing.T) {
	t.Parallel()
	dibujo := "BT 0 g /Helv 10 Tf 2 14 Td (Hola a) Tj 0 -12 Td (todos) Tj ET"
	forma := fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 100 30] /Resources << /Font << /Helv << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >> /Length %d >>\nstream\n%s\nendstream", len(dibujo), dibujo)
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", "<< /Type /Annot /Subtype /FreeText /Rect [40 40 140 70] /F 4 /DA (/Helv 10 Tf 0 g) /AP << /N 6 0 R >> >>", forma))
	if err != nil {
		t.Fatal(err)
	}
	if got := d.AnotacionesDelDocumento()[0].Texto; got != "Hola a\ntodos" {
		t.Errorf("se lee %q", got)
	}
	m := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{Tamano: new(16.0)}))
	if leida := m.AnotacionesDelDocumento()[0]; leida.Texto != "Hola a\ntodos" || leida.Tamano != 16 {
		t.Errorf("a 16 puntos dice %+v", leida)
	}
	if got := strings.Fields(textoDeTodasLasPaginas(t, m.buf)[0]); !reflect.DeepEqual(got, []string{"Hola", "a", "todos"}) {
		t.Errorf("a 16 puntos se lee %q", got)
	}
	if leida := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Relleno: &[]float64{1, 1, 0}}})).AnotacionesDelDocumento()[0]; leida.Texto != "Hola a\ntodos" {
		t.Errorf("con fondo dice %+v", leida)
	}
	// Solo moverlo no le escribe nada.
	if ad := cambiado(t, d, ComentarioCambiado{Rect: &[4]float64{60, 60, 160, 90}}).comentariosEnumerados()[0].dict; ad["Contents"] != nil {
		t.Errorf("movido dice %v", ad["Contents"])
	}
}

// deUna lee un PDF con esa anotación y lo que necesite detrás (desde el objeto 6).
func deUna(t *testing.T, anotacion string, objetos ...string) *PDFDoc {
	t.Helper()
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", append([]string{"<< /Type /Annot /F 4 " + anotacion + " >>"}, objetos...)...))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Lo que no es de un comentario no se le lee, aunque su diccionario lo traiga.
func TestPropiedadesLeidasDeCadaTipo(t *testing.T) {
	t.Parallel()
	todo := " /Rect [20 20 80 60] /IC [1 1 0] /BE << /S /C /I 1 >> /BS << /W 3 /S /D /D [4 2] >> /LE [/Circle /Square] /Q 1"
	for tipo, quiere := range map[string][4]bool{ // relleno, grosor, nube, puntas
		"Square": {true, true, true, false}, "Polygon": {true, true, true, false},
		"Line": {true, true, false, true}, "PolyLine": {true, true, false, true},
		"Ink": {false, true, false, false}, "Highlight": {}, "Text": {}, "Stamp": {},
	} {
		a := deUna(t, "/Subtype /"+tipo+todo).AnotacionesDelDocumento()[0]
		if got := [4]bool{a.Relleno != nil, a.Grosor == 3 && len(a.Guiones) == 2, a.Nube != 0, a.Puntas != nil}; got != quiere || a.Alineacion != 0 {
			t.Errorf("%s: %+v", tipo, a)
		}
	}
	for q, quiere := range map[string]int{"0": 0, "1": 1, "2": 2, "3": 0, "-1": 0} {
		if got := deUna(t, "/Subtype /FreeText /Rect [20 20 80 60] /DA (0 g /Helv 12 Tf) /Contents (a) /Q "+q).AnotacionesDelDocumento()[0].Alineacion; got != quiere {
			t.Errorf("/Q %s: %d", q, got)
		}
	}
	// El /C de los que se escribían antes era el color de la letra, no el del fondo.
	viejo := deUna(t, "/Subtype /FreeText /Rect [20 20 80 60] /C [1 0 0] /Contents (a) /DA ("+daDeAntes(t)+")")
	if a := viejo.AnotacionesDelDocumento()[0]; a.Relleno != nil || a.Grosor != 0 {
		t.Errorf("uno de los de antes dice %+v", a)
	}
}

// daDeAntes es la /DA que llevan los textos libres de la casa.
func daDeAntes(t *testing.T) string {
	t.Helper()
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotTextoLibre, Rect: [4]float64{20, 20, 80, 60}, Texto: "a", Color: rojoDeComentario})
	da, _ := d.comentariosEnumerados()[0].dict["DA"].(pdfString)
	if !esTextoLibrePropio(string(da)) {
		t.Fatalf("la /DA es %q", da)
	}
	return string(da)
}

// Un polígono que dice para qué es lo sigue diciendo al rizarlo, y solo un polígono dice que es
// una nube.
func TestLaNubeRespetaLaIntencion(t *testing.T) {
	t.Parallel()
	riza := func(d *PDFDoc, v float64) pdfDict {
		return cambiado(t, d, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Nube: &v}})).comentariosEnumerados()[0].dict
	}
	forma := " /Rect [20 20 80 80] /Vertices [20 20 80 20 80 80 20 80] /C [1 0 0]"
	medida := deUna(t, "/Subtype /Polygon /IT /PolygonDimension"+forma)
	for _, v := range []float64{0, 1} {
		if it := riza(medida, v)["IT"]; it != pdfName("PolygonDimension") {
			t.Errorf("con nube %v pasa a ser %v", v, it)
		}
	}
	if it := riza(deUna(t, "/Subtype /Square"+forma), 1)["IT"]; it != nil {
		t.Errorf("un rectángulo dice que es %v", it)
	}
}

// Una forma sin relleno tiene que tener borde, y un texto o una línea no necesitan ninguno.
func TestQuitarElBordeOElRelleno(t *testing.T) {
	t.Parallel()
	cuadro := deUna(t, "/Subtype /Square /Rect [20 20 80 60] /C [1 0 0]")
	if got := cambiado(t, cuadro, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Borde: new(3.0), Relleno: &[]float64{}}})).AnotacionesDelDocumento()[0]; got.Grosor != 3 || got.Relleno != nil {
		t.Errorf("con borde y sin relleno dice %+v", got)
	}
	texto := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotTextoLibre, Rect: [4]float64{20, 20, 80, 60}, Texto: "a", Color: rojoDeComentario})
	cambiado(t, texto, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Borde: new(0.0), Relleno: &[]float64{}}}))
	linea := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotLinea, Puntos: [][2]float64{{20, 50}, {200, 50}}, Color: rojoDeComentario})
	cambiado(t, linea, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Relleno: &[]float64{}}}))
}

// Al volverlo opaco no le queda ninguna de las dos opacidades que puede traer.
func TestVolverOpacoUnComentario(t *testing.T) {
	t.Parallel()
	d := deUna(t, "/Subtype /Square /Rect [20 20 80 60] /C [1 0 0] /CA 0.5 /ca 0.5")
	if ad := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{Opacidad: new(1.0)})).comentariosEnumerados()[0].dict; ad["CA"] != nil || ad["ca"] != nil {
		t.Errorf("quedan %v y %v", ad["CA"], ad["ca"])
	}
}

// Un texto con formato lo pierde al cambiarle la letra, pero no lo que dice.
func TestCambiarLaLetraDeUnTextoConFormato(t *testing.T) {
	t.Parallel()
	d := deUna(t, `/Subtype /FreeText /Rect [20 20 180 60] /DA (0 g /Helv 12 Tf) /RC (<body><p style="font-size:9pt">Hola a todos</p></body>)`)
	if got := cambiado(t, d, conAspecto(0, PropiedadesDeComentario{Tamano: new(14.0)})).AnotacionesDelDocumento()[0]; got.Texto != "Hola a todos" || got.Tamano != 14 {
		t.Errorf("dice %+v", got)
	}
	// Lo que no se le cambia es lo de su formato, no lo que dice el /DA.
	d = deUna(t, `/Subtype /FreeText /Rect [20 20 180 60] /DA (0 g /Helv 12 Tf) /RC (<body><p style="font-size:9pt;color:#CC0000">Hola</p></body>)`)
	otro := "Adiós"
	if got := cambiado(t, d, ComentarioCambiado{Texto: &otro}).AnotacionesDelDocumento()[0]; got.Texto != otro || got.Tamano != 9 || *got.Color != rojoDeComentario {
		t.Errorf("con otro texto dice %+v", got)
	}
	if got := cambiado(t, d, ComentarioCambiado{Color: &azulDeComentario}).AnotacionesDelDocumento()[0]; got.Texto != "Hola" || got.Tamano != 9 || *got.Color != azulDeComentario {
		t.Errorf("con otro color dice %+v", got)
	}
}

// Un sello con varios dibujos enseña el de su estado; y sin ninguno, el lector pone el suyo.
func TestOpacidadDeUnSelloConEstadosOSinDibujo(t *testing.T) {
	t.Parallel()
	forma := func(color string) string {
		dibujo := color + " rg 0 0 60 40 re f"
		return fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 60 40] /Length %d >>\nstream\n%s\nendstream", len(dibujo), dibujo)
	}
	medio := conAspecto(0, PropiedadesDeComentario{Opacidad: new(0.5)})
	m := cambiado(t, deUna(t, "/Subtype /Stamp /Rect [20 20 80 60] /AS /Si /AP << /N << /No 6 0 R /Si 7 0 R /Nunca 6 0 R >> >>", forma("0 0.2 0.8"), forma("0.8 0 0")), medio)
	if got := colorVisto(t, m, 50, 40); !parecido(got, [3]float64{0.8, 0, 0}, 0.5) {
		t.Errorf("se ve %v", got)
	}
	if as := m.comentariosEnumerados()[0].dict["AS"]; as != nil {
		t.Errorf("sigue con el estado %v de un dibujo que ya es uno", as)
	}
	sin := cambiado(t, deUna(t, "/Subtype /Stamp /Name /Approved /Rect [20 20 80 60]"), medio)
	if got := sin.AnotacionesDelDocumento()[0].Opacidad; got != 0.5 {
		t.Errorf("sin dibujo dice %v", got)
	}
}

// Un cuadro sin texto es su fondo y su borde, venga así o se le pongan después; PDFium, igual.
func TestUnCuadroDeTextoVacioSeVe(t *testing.T) {
	t.Parallel()
	amarillo := [3]float64{1, 1, 0}
	venia := deUna(t, "/Subtype /FreeText /Rect [20 20 80 60] /DA (1 0 0 rg /Helv 12 Tf) /C [1 1 0]")
	pelado := deUna(t, "/Subtype /FreeText /Rect [20 20 80 60] /DA (1 0 0 rg /Helv 12 Tf) /Border [0 0 0]")
	puesto := cambiado(t, pelado, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: AspectoDeComentario{Relleno: &[]float64{1, 1, 0}, Borde: new(1.0)}}))
	for nombre, d := range map[string]*PDFDoc{"venía así": venia, "puesto después": puesto} {
		if got := colorVisto(t, d, 50, 40); !parecido(got, amarillo, 1) {
			t.Errorf("%s: el fondo se ve %v", nombre, got)
		}
		if got := colorVisto(t, d, 20, 40); !parecido(got, [3]float64{1, 0, 0}, 1) {
			t.Errorf("%s: el borde se ve %v", nombre, got)
		}
	}
	if got := colorVisto(t, pelado, 50, 40); !parecido(got, [3]float64{1, 1, 1}, 1) {
		t.Errorf("sin fondo se ve %v", got)
	}
	ad := puesto.comentariosEnumerados()[0].dict
	if ad["Contents"] != nil {
		t.Errorf("sigue sin decir nada, y dice %v", ad["Contents"])
	}
	// Sin letras no pide ninguna fuente, que no estaría en el fichero.
	recursos, _ := puesto.resolver((&lienzo{d: puesto}).aparienciaNormal(ad).Dict["Resources"]).(pdfDict)
	if recursos["Font"] != nil {
		t.Errorf("pide %v", recursos["Font"])
	}
}

// Lo que se cambia solo, también se ve; y no queda dicho de dos maneras.
func TestCambiarUnaSolaPropiedad(t *testing.T) {
	t.Parallel()
	cambia := func(d *PDFDoc, a AspectoDeComentario) *PDFDoc {
		return cambiado(t, d, conAspecto(0, PropiedadesDeComentario{AspectoDeComentario: a}))
	}
	texto := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotTextoLibre, Rect: [4]float64{40, 200, 240, 230}, Texto: "Hola", Color: rojoDeComentario})
	izquierda, _ := tintaDe(t, texto, rojoDeComentario)
	if derecha, _ := tintaDe(t, cambia(texto, AspectoDeComentario{Alineacion: new(2)}), rojoDeComentario); derecha.Min.X < izquierda.Max.X {
		t.Errorf("a la derecha, la letra ocupa %v; antes, %v", derecha, izquierda)
	}
	forma := " /Rect [20 20 80 80] /Vertices [20 20 80 20 80 80 20 80] /C [1 0 0] /Border [0 0 9]"
	if ad := cambia(deUna(t, "/Subtype /Square"+forma), AspectoDeComentario{Borde: new(2.0)}).comentariosEnumerados()[0].dict; ad["Border"] != nil {
		t.Errorf("sigue diciendo el borde de antes: %v", ad["Border"])
	}
	nube := deUna(t, "/Subtype /Polygon /IT /PolygonCloud /BE << /S /C /I 1 >>"+forma)
	if it := cambia(nube, AspectoDeComentario{Nube: new(2.0)}).comentariosEnumerados()[0].dict["IT"]; it != pdfName("PolygonCloud") {
		t.Errorf("una nube más rizada pasa a ser %v", it)
	}
}

// Uno bloqueado no se cambia aunque a la vez se vuelva a bloquear.
func TestBloquearOtraVezNoDejaCambiar(t *testing.T) {
	t.Parallel()
	d := deUna(t, "/Subtype /Square /Rect [20 20 80 60] /C [1 0 0]")
	si := conAspecto(0, PropiedadesDeComentario{Bloqueado: new(true)})
	d = cambiado(t, d, si)
	cambiado(t, d, si)
	si.Opacidad = new(0.5)
	if _, err := CambiarComentariosPDF(d, []ComentarioCambiado{si}); !errors.Is(err, ErrComentarioBloqueado) {
		t.Errorf("%v", err)
	}
}

// El /RD es cosa de las llamadas: en otro texto no dice nada, y no se toca.
func TestElMargenDeUnTextoSinLlamada(t *testing.T) {
	t.Parallel()
	const sinMas = "/Subtype /FreeText /Rect [40 200 240 230] /DA (0 g /Helv 12 Tf) /Contents (Hola a todos los que lleguen hasta este renglon)"
	crecido := func(d *PDFDoc) AnotacionLeida {
		d = cambiado(t, d, conAspecto(0, PropiedadesDeComentario{Tamano: new(24.0)}))
		if rd := d.comentariosEnumerados()[0].dict["RD"]; rd != nil && !reflect.DeepEqual(rd, pdfArray{int64(20), int64(0), int64(100), int64(0)}) {
			t.Errorf("el /RD pasa a ser %v", rd)
		}
		return d.AnotacionesDelDocumento()[0]
	}
	quiere := crecido(deUna(t, sinMas)).Rect
	if quiere[1] >= 200 {
		t.Fatalf("no crece: %v", quiere)
	}
	if got := crecido(deUna(t, sinMas+" /RD [20 0 100 0]")).Rect; got != quiere {
		t.Errorf("crece a %v, y sin él a %v", got, quiere)
	}
	if d := cambiado(t, deUna(t, sinMas), conAspecto(0, PropiedadesDeComentario{Tamano: new(24.0)})); d.comentariosEnumerados()[0].dict["RD"] != nil {
		t.Error("se le pone un /RD")
	}
}

// Lo que no tiene opacidad propia no la admite: una censura, o un sello que no ocupa nada.
func TestLoQueNoAdmiteOpacidad(t *testing.T) {
	t.Parallel()
	plano := func(caja string) string {
		return "<< /Type /XObject /Subtype /Form /BBox " + caja + " /Length 12 >>\nstream\n0 0 9 9 re f\nendstream"
	}
	for nombre, d := range map[string]*PDFDoc{
		"censura":         deUna(t, "/Subtype /Redact /Rect [20 20 80 60]"),
		"sello sin ancho": deUna(t, "/Subtype /Stamp /Rect [20 20 80 60] /AP << /N 6 0 R >>", plano("[5 0 5 40]")),
		"sello sin alto":  deUna(t, "/Subtype /Stamp /Rect [20 20 80 60] /AP << /N 6 0 R >>", plano("[0 5 60 5]")),
	} {
		if _, err := CambiarComentariosPDF(d, []ComentarioCambiado{conAspecto(0, PropiedadesDeComentario{Opacidad: new(0.5)})}); err == nil {
			t.Errorf("%s: se da por bueno", nombre)
		}
	}
}

// El grupo es solo para el PDF/A que no dice sus colores, y no se lleva lo demás que cambia en
// la página: un comentario escrito dentro de ella.
func TestElGrupoDeUnaPaginaTransparente(t *testing.T) {
	t.Parallel()
	medio := conAspecto(0, PropiedadesDeComentario{Opacidad: new(0.5)})
	cuadro := Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{20, 20, 80, 60}, Color: rojoDeComentario}
	for nombre, d := range map[string]*PDFDoc{
		"sin PDF/A":       paginaEnBlanco(t, "0 0 400 300", 0),
		"con sus colores": pdfADePrueba(t, "2", "B", 3, false),
	} {
		if grupo := cambiado(t, comentado(t, d, cuadro), medio).paginas[0].dict["Group"]; grupo != nil {
			t.Errorf("%s: se le pone %v", nombre, grupo)
		}
	}
	d := pdfADePrueba(t, "2", "B", 0, false)
	pagina, _ := d.resolver(pdfRef{Num: d.paginas[0].num}).(pdfDict)
	pagina["Annots"] = pdfArray{pdfDict{"Type": pdfName("Annot"), "Subtype": pdfName("Square"), "F": int64(4), "Rect": rectPDF([4]float64{20, 20, 80, 60})}}
	d.paginas[0].dict["Annots"] = pagina["Annots"]
	m := cambiado(t, d, medio)
	if got := m.AnotacionesDelDocumento(); len(got) != 1 || got[0].Opacidad != 0.5 {
		t.Errorf("el que está en la página dice %+v", got)
	}
	if m.paginas[0].dict["Group"] == nil {
		t.Error("la página se queda sin su grupo")
	}
}

// Los comentarios que se traen de un fichero también piden el grupo, si dejan ver lo de debajo.
func TestImportarLoTransparenteNoQuitaElPDFA(t *testing.T) {
	t.Parallel()
	traido := func(d *PDFDoc, opacidad string) *PDFDoc {
		out, _, err := ImportarComentariosPDF(d, []byte(`<xfdf xmlns="http://ns.adobe.com/xfdf/"><annots><square page="0" rect="20,20,80,60" color="#CC0000" flags="print"`+opacidad+`/></annots></xfdf>`))
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, out)
	}
	const medio = ` opacity="0.5"`
	m := traido(pdfADePrueba(t, "2", "B", 0, false), medio)
	if _, es := m.declaraPDFA(); !es || m.paginas[0].dict["Group"] == nil {
		t.Errorf("es PDF/A %v, y su grupo es %v", es, m.paginas[0].dict["Group"])
	}
	for nombre, d := range map[string]*PDFDoc{
		"sin PDF/A": traido(paginaEnBlanco(t, "0 0 400 300", 0), medio),
		"opaco":     traido(pdfADePrueba(t, "2", "B", 0, false), ""),
	} {
		if grupo := d.paginas[0].dict["Group"]; grupo != nil {
			t.Errorf("%s: se le pone %v", nombre, grupo)
		}
	}
	d := pdfADePrueba(t, "2", "B", 0, false)
	suyo := pdfDict{"S": pdfName("Transparency"), "I": true}
	pagina, _ := d.resolver(pdfRef{Num: d.paginas[0].num}).(pdfDict)
	pagina["Group"], d.paginas[0].dict["Group"] = suyo, suyo
	if grupo := traido(d, medio).paginas[0].dict["Group"]; !reflect.DeepEqual(grupo, suyo) {
		t.Errorf("el que tenía pasa a ser %v", grupo)
	}
}
