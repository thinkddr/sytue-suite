// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

func objetosDe(t *testing.T, d *PDFDoc, i int) []ObjetoDePagina {
	t.Helper()
	return d.ObjetosDeLasPaginas([]int{i})
}

// comoEs describe un objeto en una línea.
func comoEs(o ObjetoDePagina) string {
	r := o.Rect
	s := fmt.Sprintf("%s %s %g,%g,%g,%g", o.ID, o.Tipo, redondo(r[0]), redondo(r[1]), redondo(r[2]), redondo(r[3]))
	if o.Relleno != "" {
		s += " f" + o.Relleno
	}
	if o.Trazo != "" {
		s += fmt.Sprintf(" s%s w%g", o.Trazo, o.Grosor)
	}
	if o.Fija {
		s += " fija"
	}
	return s
}

func redondo(v float64) float64 { return math.Round(v*10) / 10 }

// recursosDeFormas: un degradado rojo de x = 20 a x = 60, que ni antes ni después pinta; el
// mismo como motivo; uno de cuadros verdes, y otro sin color propio.
var (
	degradadoRojo = "<< /ShadingType 2 /ColorSpace /DeviceRGB /Coords [20 0 60 0] /Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [1 0 0] /N 1 >> >>"

	recursosDeFormas = `/XObject << /Im0 5 0 R /Fm0 9 0 R >> /Shading << /Sh0 6 0 R >> /ColorSpace << /Sin [/Pattern /DeviceRGB] >> ` +
		`/Pattern << /P1 << /PatternType 2 /Shading 6 0 R >> /P2 7 0 R /P3 8 0 R >> /ExtGState << /Letra << /LW 4 /Font [10 0 R 12] >> >>`
	objetosDeFormas = []string{
		cuadro, degradadoRojo,
		flujoPDF("/Type /Pattern /PatternType 1 /PaintType 1 /TilingType 1 /BBox [0 0 20 20] /XStep 40 /YStep 40 /Resources << >>", []byte("0 1 0 rg 0 0 20 20 re f")),
		flujoPDF("/Type /Pattern /PatternType 1 /PaintType 2 /TilingType 1 /BBox [0 0 20 20] /XStep 40 /YStep 40 /Resources << >>", []byte("0 0 20 20 re f")),
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Matrix [1 0 0 1 0 100] /Resources << /Pattern << /P1 << /PatternType 2 /Shading 6 0 R >> >> >>",
			[]byte("0 1 1 rg 0 0 100 50 re f 0 0 1 rg 20 20 40 40 re f 0 g 0 30 100 4 re f")),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	}
)

func hojaDeFormas(t *testing.T, contenido string) *PDFDoc {
	t.Helper()
	return paginasDe200(t, recursosDeFormas, []string{contenido}, objetosDeFormas...)
}

func TestLasFormasDeUnaPagina(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre, contenido string
		quiere            []string
	}{
		{"un recuadro", "1 0 0 rg 20 30 40 50 re f", []string{"2 forma 20,30,60,80 f#ff0000"}},
		{"una raya", "0 0 1 RG 4 w 20 50 m 180 50 l S", []string{"4 forma 18,48,182,52 s#0000ff w4"}},
		{"una raya de un pelo", "0 w 20 50 m 180 50 l S", []string{"3 forma 20,49.8,180,50.3 s#000000 w0"}},
		{"con el grosor de su escala", "q 2 0 0 2 0 0 cm 3 w 10 10 20 20 re B Q", []string{"4 forma 17,17,63,63 f#000000 s#000000 w6"}},
		{"con un estado que lleva la letra", "/Letra gs 20 50 m 180 50 l S", []string{"3 forma 18,48,182,52 s#000000 w4"}},
		{"girada", "0 1 -1 0 100 0 cm 0.5 g 10 20 30 40 re f*", []string{"3 forma 40,10,80,40 f#808080"}},
		// Los puntos que guían la curva suben hasta 140 y ella no: 20 + 0,75·120.
		{"una curva", "20 20 m 20 140 60 140 60 20 c f", []string{"2 forma 20,20,60,110 f#000000"}},
		{"una curva v y otra y", "20 20 m 60 100 100 20 v 140 100 180 20 y f", []string{"3 forma 20,20,180,55.6 f#000000"}},
		{"un punto suelto no cuenta", "0 0 m 20 30 m 60 80 l 60 30 l h 190 190 m f", []string{"6 forma 20,30,60,80 f#000000"}},
		{"cerrar y seguir", "20 20 m 60 20 l 60 60 l h 10 100 l b*", []string{"5 forma 9.5,19.5,60.5,100.5 f#000000 s#000000 w1"}},
		{"seguir desde un rectángulo", "50 50 10 10 re 20 20 l S", []string{"2 forma 19.5,19.5,60.5,60.5 s#000000 w1"}},
		{"lo que tapa el recorte", "q 0 0 40 200 re W n 20 30 40 50 re f Q 20 30 40 50 re f", []string{"5 forma 20,30,40,80 f#000000", "8 forma 20,30,60,80 f#000000"}},
		{"nada", "20 30 40 50 re n 300 300 10 10 re f f 10 10 m f q 0 0 10 10 re W n 50 50 10 10 re f Q 0 0 0 0 0 0 cm 0 0 9 9 re f", nil},
		{"de una capa apagada", "/OC /Nada BDC 0 0 10 10 re f EMC BT 0 0 10 10 re f ET", []string{"2 forma 0,0,10,10 f#000000", "6 forma 0,0,10,10 f#000000 fija"}},
		{"un degradado", "q 20 20 100 40 re W n /Sh0 sh Q /Sh0 sh", []string{"4 degradado 20,20,120,60", "6 degradado 0,0,200,200"}},
		{"con motivos", "/Pattern cs /P1 scn /Pattern CS /P2 SCN 20 20 40 40 re B 1 g 0 G 20 20 40 40 re B", []string{
			"5 forma 19.5,19.5,60.5,60.5 fmotivo smotivo w1", "9 forma 19.5,19.5,60.5,60.5 f#ffffff s#000000 w1",
		}},
		{"en su orden y con las imágenes", "0 0 10 10 re f q 40 0 0 40 20 100 cm /Im0 Do Q /Fm0 Do 5 5 5 5 re f", []string{
			"1 forma 0,0,10,10 f#000000", "4  20,100,60,140",
			"6.2 forma 0,100,100,150 f#00ffff", "6.5 forma 20,120,60,160 f#0000ff", "6.8 forma 0,130,100,134 f#000000", "8 forma 5,5,10,10 f#000000",
		}},
		{"recortadas por unas letras", "BT /F1 40 Tf 7 Tr 10 10 Td (A) Tj ET 0 0 50 50 re f", []string{"7 forma 0,0,50,50 f#000000 fija"}},
	} {
		var hay []string
		for _, o := range objetosDe(t, hojaDeFormas(t, c.contenido), 0) {
			hay = append(hay, comoEs(o))
		}
		if !slices.Equal(hay, c.quiere) {
			t.Errorf("%s:\n hay %q\n quiere %q", c.nombre, hay, c.quiere)
		}
	}
}

func TestCambiarUnaForma(t *testing.T) {
	t.Parallel()
	const roja = "1 0 0 rg 20 20 40 40 re f "
	for _, c := range []struct {
		nombre, contenido string
		cual              int
		c                 CambioDeObjeto
		en                [][2]int
		quiere            string
	}{
		{"moverla", roja, 0, CambioDeObjeto{Rect: cajaEn(120, 120, 160, 160)}, [][2]int{{40, 40}, {122, 122}, {158, 158}, {162, 140}}, ".RR."},
		{"estirarla", roja, 0, CambioDeObjeto{Rect: cajaEn(20, 20, 180, 40)}, [][2]int{{22, 38}, {178, 22}, {40, 50}}, "RR."},
		{"lo de detrás, con su color y en su sitio", roja + "60 60 40 40 re f 0 1 0 rg 0 0 10 10 re f", 0, CambioDeObjeto{Rect: cajaEn(120, 120, 160, 160)}, [][2]int{{80, 80}, {5, 5}, {140, 140}}, "RVR"},
		{"una raya", "0 0 1 RG 10 w 20 50 m 180 50 l S", 0, CambioDeObjeto{Rect: cajaEn(15, 145, 185, 155)}, [][2]int{{100, 50}, {100, 150}, {100, 146}}, ".AA"},
		{"girarla", "1 0 0 rg 20 90 160 20 re f", 0, CambioDeObjeto{Giro: 90}, [][2]int{{30, 100}, {100, 30}, {100, 170}}, ".RR"},
		{"quitarla", roja + "0 1 0 rg 60 60 40 40 re f", 0, CambioDeObjeto{Quitar: true}, [][2]int{{40, 40}, {80, 80}}, ".V"},
		{"con su recorte", "q 0 0 100 200 re W n 0 1 0 rg 20 20 160 40 re f Q 1 0 0 rg 0 0 10 10 re f", 0, CambioDeObjeto{Rect: cajaEn(100, 100, 180, 140)}, [][2]int{{60, 40}, {110, 120}, {170, 120}, {185, 120}, {5, 5}}, ".VV.R"},
		// La que además recorta sigue recortando lo de detrás, en su sitio.
		{"moverla y que siga recortando", "1 0 0 rg 20 20 60 60 re W f 0 0 1 rg 0 0 50 200 re f", 0, CambioDeObjeto{Rect: cajaEn(120, 120, 180, 180)}, [][2]int{{40, 40}, {70, 70}, {10, 10}, {150, 150}}, "A..R"},
		{"quitarla y que siga recortando", "1 0 0 rg 20 20 60 60 re W* f 0 0 1 rg 0 0 50 200 re f", 0, CambioDeObjeto{Quitar: true}, [][2]int{{40, 40}, {70, 70}, {10, 10}}, "A.."},
		{"traerla delante y que siga recortando", "1 0 0 rg 20 20 60 60 re W f 0 0 1 rg 0 0 50 200 re f", 0, CambioDeObjeto{Orden: "frente"}, [][2]int{{40, 40}, {70, 70}, {10, 10}}, "RR."},
		{"traerla delante", roja + "0 0 1 rg 0 0 200 200 re f", 0, CambioDeObjeto{Orden: "frente"}, [][2]int{{40, 40}, {150, 150}}, "RA"},
		{"mandarla detrás", roja + "0 0 1 rg 0 0 200 200 re f", 1, CambioDeObjeto{Orden: "fondo"}, [][2]int{{40, 40}, {150, 150}}, "RA"},
		{"otro color", roja + "60 60 40 40 re f", 0, CambioDeObjeto{Relleno: "#00ff00"}, [][2]int{{40, 40}, {80, 80}}, "VR"},
		{"ponerle línea", roja, 0, CambioDeObjeto{Trazo: "#0000ff", Grosor: 10}, [][2]int{{40, 40}, {17, 40}, {23, 40}, {28, 40}}, "RAAR"},
		{"dejarla en línea", roja, 0, CambioDeObjeto{Relleno: "no", Trazo: "#0000ff", Grosor: 10}, [][2]int{{40, 40}, {17, 40}, {23, 40}}, ".AA"},
		{"quitarle la línea", "1 0 0 rg 0 0 1 RG 10 w 20 20 40 40 re B", 0, CambioDeObjeto{Trazo: "no"}, [][2]int{{40, 40}, {17, 40}, {23, 40}}, "R.R"},
		{"el grosor, en puntos", "0 0 1 RG q 4 0 0 4 0 0 cm 5 10 m 45 10 l S Q", 0, CambioDeObjeto{Grosor: 12}, [][2]int{{100, 45}, {100, 35}, {100, 48}, {100, 32}}, "AA.."},
		{"los agujeros siguen siéndolo", "1 0 0 rg 20 20 80 80 re 40 40 40 40 re f*", 0, CambioDeObjeto{Trazo: "#0000ff"}, [][2]int{{60, 60}, {30, 30}}, ".R"},
		{"un trazado que se cierra solo", "1 0 0 rg 0 0 1 RG 10 w 20 20 m 100 20 l 100 100 l 20 100 l b*", 0, CambioDeObjeto{Relleno: "#00ff00"}, [][2]int{{60, 60}, {60, 20}, {20, 60}, {17, 17}}, "VAAA"},
		{"y sin relleno", "0 0 1 RG 10 w 20 20 m 100 20 l 100 100 l 20 100 l s", 0, CambioDeObjeto{Trazo: "#00ff00"}, [][2]int{{60, 60}, {60, 20}, {20, 60}}, ".VV"},
		{"quitarle el relleno a uno que se cierra", "1 0 0 rg 0 0 1 RG 10 w 20 20 m 100 20 l 100 100 l 20 100 l b", 0, CambioDeObjeto{Relleno: "no"}, [][2]int{{60, 60}, {60, 20}, {20, 60}}, ".AA"},
		// La mitad de fuera de la línea no se veía, y no aparece al moverla.
		{"la línea que tapaba el recorte", "q 20 20 100 100 re W n 1 0 0 RG 20 w 20 20 40 40 re S Q", 0, CambioDeObjeto{Rect: cajaEn(50, 50, 100, 100)}, [][2]int{{55, 75}, {45, 75}, {75, 45}, {95, 75}}, "R..R"},
		{"un degradado, con su recorte", "q 0 20 100 40 re W n /Sh0 sh Q", 0, CambioDeObjeto{Rect: cajaEn(100, 120, 200, 160)}, [][2]int{{40, 40}, {110, 140}, {122, 140}, {158, 140}, {162, 140}, {140, 110}}, "..RR.."},
		// Un motivo está fijo en la página: hay que moverlo con lo que rellena.
		{"con un degradado de relleno", "/Pattern cs /P1 scn 0 20 100 40 re f 20 80 40 40 re f", 0, CambioDeObjeto{Rect: cajaEn(100, 120, 200, 160)}, [][2]int{{40, 40}, {110, 140}, {122, 140}, {158, 140}, {162, 140}, {40, 100}}, "..RR.R"},
		{"con cuadros", "/Pattern cs /P2 scn 0 0 40 40 re f", 0, CambioDeObjeto{Rect: cajaEn(110, 110, 150, 150)}, [][2]int{{115, 115}, {128, 128}, {135, 115}, {115, 135}}, "VV.."},
		{"con cuadros de un color", "/Sin cs 0 0 1 /P3 scn 0 0 40 40 re f", 0, CambioDeObjeto{Rect: cajaEn(110, 110, 150, 150)}, [][2]int{{115, 115}, {128, 128}, {135, 115}, {115, 135}}, "AA.."},
		{"cuadros en la línea", "/Pattern CS /P2 SCN 20 w 0 10 m 200 10 l S", 0, CambioDeObjeto{Rect: cajaEn(0, 110, 200, 130)}, [][2]int{{10, 120}, {30, 120}, {50, 120}, {10, 10}}, "V.V."},
		{"cuadros delante, con su recorte", "q 0 0 40 40 re W n /Pattern cs /P2 scn 0 0 80 80 re f Q 0 0 1 rg 100 100 100 100 re f", 0, CambioDeObjeto{Rect: cajaEn(110, 110, 150, 150), Orden: "frente"}, [][2]int{{115, 115}, {135, 115}, {115, 135}, {155, 115}}, "VAAA"},
		// En el formulario, sin salir de él y saliendo.
		{"dentro de un formulario", "/Fm0 Do", 1, CambioDeObjeto{Rect: cajaEn(50, 110, 90, 150)}, [][2]int{{30, 125}, {60, 125}, {60, 132}, {60, 145}}, "CANA"},
		{"y fuera de él", "/Fm0 Do", 1, CambioDeObjeto{Rect: cajaEn(80, 110, 120, 150)}, [][2]int{{30, 125}, {90, 125}, {90, 132}, {110, 132}}, "CANA"},
		{"de un formulario, al frente", "/Fm0 Do", 1, CambioDeObjeto{Orden: "frente", Relleno: "#ff0000"}, [][2]int{{30, 125}, {30, 132}, {70, 132}}, "RRN"},
		{"de lo que recorta otra", "q 20 20 m 180 20 l 20 180 l h W n 1 0 0 rg 20 20 160 160 re f Q", 0, CambioDeObjeto{Giro: 180}, [][2]int{{30, 30}, {170, 170}}, ".R"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaDeFormas(t, c.contenido)
			c.c.IDs = []string{objetosDe(t, d, 0)[c.cual].ID}
			d = cambiarImagen(t, d, c.c)
			if hay := coloresEn(t, d, 0, c.en...); hay != c.quiere {
				t.Errorf("se ve %s y no %s:\n%s", hay, c.quiere, contenidosDe(t, d)[0])
			}
		})
	}
}

// Una línea que llega justo al borde de su recorte se movería a medias sin él.
func TestElTrazoCuentaParaElRecorte(t *testing.T) {
	t.Parallel()
	d := hojaDeFormas(t, "q 20 20 60 60 re W n 1 0 0 RG 20 w 20 20 60 60 re S Q")
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{objetosDe(t, d, 0)[0].ID}, Rect: cajaEn(120, 120, 180, 180)})
	if hay := coloresEn(t, d, 0, [2]int{125, 150}, [2]int{115, 150}, [2]int{150, 150}); hay != "R.." {
		t.Errorf("se ve %s", hay)
	}
}

func TestCambiarVariosObjetos(t *testing.T) {
	t.Parallel()
	d := hojaDeFormas(t, "1 0 0 rg 0 0 40 40 re f q 40 0 0 40 40 0 cm /Im0 Do Q 0 0 1 RG 4 w 2 42 m 78 42 l S")
	ids := []string{}
	for _, o := range objetosDe(t, d, 0) {
		ids = append(ids, o.ID)
	}
	// De 80×44 a la mitad, en otra esquina, y como si fueran uno.
	movidos := cambiarImagen(t, d, CambioDeObjeto{IDs: ids, Rect: cajaEn(100, 100, 140, 122)})
	if hay := coloresEn(t, movidos, 0, [2]int{110, 110}, [2]int{125, 115}, [2]int{135, 105}, [2]int{110, 121}, [2]int{20, 20}); hay != "RRYA." {
		t.Errorf("se ve %s", hay)
	}
	// El relleno nuevo solo es para las formas que lo tienen, y el trazo igual.
	d = hojaDeFormas(t, "1 0 0 rg 0 0 40 40 re f q 40 0 0 40 40 0 cm /Im0 Do Q 0 0 1 RG 10 w 10 60 60 60 re S")
	ids = ids[:0]
	for _, o := range objetosDe(t, d, 0) {
		ids = append(ids, o.ID)
	}
	puntos := [][2]int{{20, 20}, {1, 20}, {50, 30}, {70, 10}, {10, 90}, {40, 90}}
	for _, c := range []struct {
		c      CambioDeObjeto
		quiere string
	}{
		{CambioDeObjeto{IDs: ids, Relleno: "#00ff00"}, "VVRYA."},
		{CambioDeObjeto{IDs: ids, Trazo: "#00ff00"}, "RRRYV."},
		{CambioDeObjeto{IDs: ids[1:], Relleno: "#00ff00"}, "RRRYAV"},
		{CambioDeObjeto{IDs: ids[:2], Trazo: "#00ff00", Grosor: 4}, "RVRYA."},
		{CambioDeObjeto{IDs: ids[:1], Trazo: "#00ff00", Grosor: 4}, "RVRYA."},
	} {
		if hay := coloresEn(t, cambiarImagen(t, d, c.c), 0, puntos...); hay != c.quiere {
			t.Errorf("%+v: se ve %s y no %s", c.c, hay, c.quiere)
		}
	}
}

func TestCambiarUnaFormaEnTodas(t *testing.T) {
	t.Parallel()
	const pie = "0 0 1 rg 20 20 160 10 re f"
	d := paginasDe200(t, recursosDeFormas, []string{pie, "1 0 0 rg 0 100 10 10 re f " + pie, "0 1 0 rg 20 20 160 10 re f", "q 2 0 0 2 0 0 cm 0 0 1 rg 20 20 160 10 re f Q", "1 0 0 1 0 0 cm " + pie}, objetosDeFormas...)
	out, cuantas, err := CambiarObjetoPDF(d, CambioDeObjeto{IDs: []string{objetosDe(t, d, 0)[0].ID}, Quitar: true, EnTodas: true})
	if err != nil || cuantas != 3 {
		t.Fatalf("en %d páginas, %v", cuantas, err)
	}
	d = reabrir(t, out)
	for i, quiere := range []string{"..", ".R", "V.", ".", "."} {
		if hay := coloresEn(t, d, i, [][2]int{{100, 25}, {5, 105}}[:len(quiere)]...); hay != quiere {
			t.Errorf("en la página %d se ve %s", i+1, hay)
		}
	}
}

func TestLoQueNoSeHaceConUnaForma(t *testing.T) {
	t.Parallel()
	d := hojaDeFormas(t, "1 0 0 rg 20 20 40 40 re f q 40 0 0 40 40 0 cm /Im0 Do Q BT /F1 40 Tf 7 Tr 10 10 Td (A) Tj ET 0 0 50 50 re f")
	os := objetosDe(t, d, 0)
	forma, ultima := []string{os[0].ID}, []string{os[2].ID}
	for nombre, c := range map[string]CambioDeObjeto{
		"needs a fill or a line":  {IDs: forma, Relleno: "no"},
		"Only an image":           {IDs: forma, Fichero: pngDeDos(t, 4, 4)},
		"Colours are written":     {IDs: forma, Relleno: "rojo"},
		"written \"#rrggbb\"":     {IDs: forma, Trazo: "#12"},
		"line width":              {IDs: forma, Grosor: -1},
		"width is not valid":      {IDs: forma, Grosor: math.NaN()},
		"The line width is not":   {IDs: forma, Grosor: 1001},
		"Say how to change":       {IDs: forma},
		"no longer in":            {IDs: []string{"0"}, Quitar: true},
		"cut out with":            {IDs: ultima, Rect: cajaEn(0, 0, 9, 9)},
		"The new position is not": {IDs: forma, Rect: cajaEn(0, 0, 0, 9)},
	} {
		if _, _, err := CambiarObjetoPDF(d, c); err == nil || !strings.Contains(err.Error(), nombre) {
			t.Errorf("%+v: %v, y no %q", c, err, nombre)
		}
	}
	// Donde está, sí se le cambia el color y se quita.
	if hay := coloresEn(t, cambiarImagen(t, d, CambioDeObjeto{IDs: forma, Relleno: "#0000ff"}), 0, [2]int{30, 55}); hay != "A" {
		t.Errorf("se ve %s", hay)
	}
	if n := len(objetosDe(t, cambiarImagen(t, d, CambioDeObjeto{IDs: ultima, Quitar: true}), 0)); n != 2 {
		t.Errorf("quedan %d", n)
	}
}

// Un mapa puede llevar cientos de miles de trazos: se ofrecen los primeros, y todas las imágenes.
func TestMuchasFormas(t *testing.T) {
	t.Parallel()
	d := hojaDeFormas(t, strings.Repeat("0 0 10 10 re f\n", maxFormasPorPagina+5)+"q 40 0 0 40 40 0 cm /Im0 Do Q")
	os := objetosDe(t, d, 0)
	if len(os) != maxFormasPorPagina+1 || os[maxFormasPorPagina].Tipo != "" {
		t.Errorf("salen %d", len(os))
	}
	// Traer muchas al frente repite el estado de cada una.
	d = hojaDeFormas(t, strings.Repeat("1 0 0 1 0 0 cm\n", 60000)+strings.Repeat("0 0 10 10 re f\n", 60))
	todas := objetosDe(t, d, 0)
	ids := make([]string, len(todas))
	for i, o := range todas {
		ids[i] = o.ID
	}
	if _, _, err := CambiarObjetoPDF(d, CambioDeObjeto{IDs: ids, Orden: "frente"}); err == nil || !strings.Contains(err.Error(), "too many") {
		t.Errorf("de %d: %v", len(ids), err)
	}
	if _, _, err := CambiarObjetoPDF(d, CambioDeObjeto{IDs: ids, Rect: cajaEn(20, 20, 30, 30)}); err != nil {
		t.Error(err)
	}
}

// Lo que se trae delante se lleva la marca que solo lo marcaba a él, y ninguna otra.
func TestLasMarcasDeUnaForma(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ contenido, quiere string }{
		{"/P << /MCID 0 >> BDC 1 0 0 rg 20 20 40 40 re f EMC 0 0 9 9 re f", "0 0 9 9 re f | /P << /MCID 0 >> BDC 1 0 0 rg q 20 20 40 40 re f Q EMC"},
		{"/P << /MCID 0 >> BDC 20 20 40 40 re f 0 0 9 9 re f EMC", "/P << /MCID 0 >> BDC 0 0 9 9 re f EMC | 20 20 40 40 re f"},
		{"/P << /MCID 0 >> BDC 20 20 40 40 re W f EMC 0 0 9 9 re f", "20 20 40 40 re W n 0 0 9 9 re f | /P << /MCID 0 >> BDC q 20 20 40 40 re f Q EMC"},
	} {
		d := hojaDeFormas(t, c.contenido)
		d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{objetosDe(t, d, 0)[0].ID}, Orden: "frente"})
		hay := strings.Join(strings.Fields(contenidosDe(t, d)[0]), " ")
		partes := strings.SplitN(c.quiere, " | ", 2)
		if i := strings.Index(hay, partes[0]); i < 0 || !strings.Contains(hay[i+len(partes[0]):], partes[1]) || strings.Count(hay, "MCID") != 1 {
			t.Errorf("%s:\n %s", c.contenido, hay)
		}
	}
}

// Un documento con formulario lo sigue siendo se cambie lo que se cambie de su página.
func TestElFormularioSigueAlCambiarLaPagina(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConCatalogo(t, "/AcroForm << /Fields [5 0 R] /DA (/Helv 10 Tf 0 g) >>", "0 0 5 5 re f",
		"/Resources << >> /Annots [5 0 R]", "<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /V (hola) /Rect [10 70 90 90] /P 3 0 R >>"))
	caja := [4]float64{10, 10, 60, 60}
	con, err := PonerImagenPDF(d, []int{0}, 0, caja, pngDeDos(t, 40, 40))
	if err != nil {
		t.Fatal(err)
	}
	conImagen := reabrir(t, con)
	sin := cambiarImagen(t, conImagen, CambioDeObjeto{IDs: []string{objetosDe(t, conImagen, 0)[1].ID}, Rect: cajaEn(20, 20, 40, 40)})
	for nombre, x := range map[string]*PDFDoc{"ponerla": conImagen, "moverla": sin} {
		if c := x.CamposDelFormulario(); len(c) != 1 || c[0].Nombre != "nombre" || c[0].Valor != "hola" || x.formulario()["DA"] == nil {
			t.Errorf("tras %s: %+v", nombre, c)
		}
	}
}
