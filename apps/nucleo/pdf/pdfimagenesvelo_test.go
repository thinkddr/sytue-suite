// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

// conSuVelo es comoEs con la opacidad y la caja que tendría sin sus recortes.
func conSuVelo(o ObjetoDePagina) string {
	s := comoEs(o)
	if o.Opacidad != nil {
		s += fmt.Sprintf(" al %g", *o.Opacidad*100)
	}
	if o.Entera != nil {
		r := *o.Entera
		s += fmt.Sprintf(" de %g,%g,%g,%g", redondo(r[0]), redondo(r[1]), redondo(r[2]), redondo(r[3]))
	}
	return s
}

func loQueSeVe(os []ObjetoDePagina) []string {
	out := make([]string, 0, len(os))
	for _, o := range os {
		out = append(out, conSuVelo(o))
	}
	return out
}

// conVelos es una hoja como las de las formas, con estados que dejan ver lo de debajo.
func conVelos(t *testing.T, contenido string) *PDFDoc {
	t.Helper()
	recursos := strings.Replace(recursosDeFormas, "/ExtGState << ", "/ExtGState << /Medio << /ca 0.5 /CA 0.25 >> /Nada << /ca 1 /CA 1 >> ", 1)
	return paginasDe200(t, recursos, []string{contenido}, objetosDeFormas...)
}

const (
	rojaEntera = "1 0 0 rg 20 20 160 160 re f"
	cuadroEn   = "q 160 0 0 160 20 20 cm /Im0 Do Q"
)

func TestLaOpacidadYElRecorteQueTienen(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre, contenido string
		quiere            []string
	}{
		{"una imagen", "/Medio gs " + cuadroEn + " /Nada gs " + cuadroEn, []string{"3  20,20,180,180 al 50", "8  20,20,180,180"}},
		{"lo que rellena, por su relleno, y una línea, por la suya", "/Medio gs 0 0 9 9 re f 0 0 9 9 re B 2 2 5 5 re S 0 0 9 9 re W n /Sh0 sh", []string{
			"2 forma 0,0,9,9 f#000000 al 50", "4 forma -0.5,-0.5,9.5,9.5 f#000000 s#000000 w1 al 50", "6 forma 1.5,1.5,7.5,7.5 s#000000 w1 al 25", "10 degradado 0,0,9,9 al 50",
		}},
		{"vuelve con su Q", "q /Medio gs Q " + cuadroEn, []string{"5  20,20,180,180"}},
		{"recortadas", "q 0 0 100 200 re W n " + cuadroEn + " 1 0 0 rg 20 20 160 160 re f 20 20 9 9 re f Q", []string{
			"6  20,20,100,180 de 20,20,180,180", "10 forma 20,20,100,180 f#ff0000 de 20,20,180,180", "12 forma 20,20,29,29 f#ff0000",
		}},
		{"un degradado no tiene más que su recorte", "q 20 20 100 40 re W n /Sh0 sh Q", []string{"4 degradado 20,20,120,60"}},
	} {
		if hay := loQueSeVe(objetosDe(t, conVelos(t, c.contenido), 0)); !slices.Equal(hay, c.quiere) {
			t.Errorf("%s:\n hay %q\n quiere %q", c.nombre, hay, c.quiere)
		}
	}
	// Las imágenes solas dicen lo mismo.
	ims := imagenesDe(t, conVelos(t, "/Medio gs q 0 0 100 200 re W n "+cuadroEn+" Q"), 0)
	if hay := loQueSeVe(ims); !slices.Equal(hay, []string{"7  20,20,100,180 al 50 de 20,20,180,180"}) {
		t.Errorf("solas: %q", hay)
	}
}

// Lo de dentro de un formulario lleva la opacidad con que se dibuja, salvo si es un grupo: esa
// es del grupo entero, y aparte de la suya.
func TestLaOpacidadDentroDeUnFormulario(t *testing.T) {
	t.Parallel()
	for grupo, quiere := range map[string]string{"": "1.2 forma 0,0,50,50 f#000000 al 50", "/Group << /S /Transparency >>": "1.2 forma 0,0,50,50 f#000000"} {
		form := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 100] "+grupo, []byte("0 g 0 0 50 50 re f"))
		d := paginasDe200(t, "/XObject << /Fm0 5 0 R >> /ExtGState << /Medio << /ca 0.5 >> >>", []string{"/Medio gs /Fm0 Do"}, form)
		if hay := loQueSeVe(objetosDe(t, d, 0)); !slices.Equal(hay, []string{quiere}) {
			t.Errorf("con %q: %q", grupo, hay)
		}
	}
}

func al(v float64) *float64 { return &v }

func TestPonerLaOpacidad(t *testing.T) {
	t.Parallel()
	const detras = " 0 0 1 rg 0 0 10 10 re f"
	for _, c := range []struct {
		nombre, contenido string
		cual              int
		opacidad          float64
		en                [2]int // dentro de lo cambiado
		quiere            [3]uint8
		queda             string
	}{
		{"una imagen", "0 g 0 0 200 200 re f " + cuadroEn + detras, 1, 0.5, [2]int{30, 170}, [3]uint8{128, 0, 0}, "20,20,180,180 al 50"},
		{"una forma", rojaEntera + detras, 0, 0.25, [2]int{100, 100}, [3]uint8{255, 191, 191}, "20,20,180,180 f#ff0000 al 25"},
		{"una línea", "0 1 0 RG 20 w 20 100 m 180 100 l S" + detras, 0, 0.5, [2]int{100, 100}, [3]uint8{128, 255, 128}, "10,90,190,110 s#00ff00 w20 al 50"},
		{"un degradado", "q 20 20 40 40 re W n /Sh0 sh Q" + detras, 0, 0.5, [2]int{40, 40}, [3]uint8{255, 128, 128}, "20,20,60,60 al 50"},
		{"cambia la que tenía", "/Medio gs " + rojaEntera + " /Nada gs" + detras, 0, 0.8, [2]int{100, 100}, [3]uint8{255, 51, 51}, "20,20,180,180 f#ff0000 al 80"},
		{"se la quita", "/Medio gs " + rojaEntera + " /Nada gs" + detras, 0, 1, [2]int{100, 100}, [3]uint8{255, 0, 0}, "20,20,180,180 f#ff0000"},
		{"dentro de un formulario", "/Fm0 Do" + detras, 1, 0.5, [2]int{25, 125}, [3]uint8{0, 128, 255}, "20,120,60,160 f#0000ff al 50"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := conVelos(t, c.contenido)
			d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{objetosDe(t, d, 0)[c.cual].ID}, Opacidad: &c.opacidad})
			if hay := pintada(t, d, 0).RGBAAt(2*c.en[0], 2*(200-c.en[1])); !cerca([3]uint8{hay.R, hay.G, hay.B}, c.quiere) {
				t.Errorf("se ve %v y no %v:\n%s", hay, c.quiere, contenidosDe(t, d)[0])
			}
			if hay := coloresEn(t, d, 0, [2]int{5, 5}); hay != "A" {
				t.Errorf("lo de detrás se ve %s", hay)
			}
			if hay := conSuVelo(objetosDe(t, d, 0)[c.cual]); !strings.HasSuffix(hay, c.queda) {
				t.Errorf("queda %q y no %q", hay, c.queda)
			}
		})
	}
}

func TestPonerElRecorte(t *testing.T) {
	t.Parallel()
	const mitad = "q 20 20 80 160 re W n "
	for _, c := range []struct {
		nombre, contenido string
		c                 CambioDeObjeto
		en                [][2]int
		quiere, queda     string
	}{
		{"una imagen", cuadroEn, CambioDeObjeto{Recorte: cajaEn(60, 60, 140, 180)}, [][2]int{{64, 176}, {136, 176}, {64, 64}, {136, 64}, {56, 100}, {144, 100}, {100, 56}}, "RVAY...", "60,60,140,180 de 20,20,180,180"},
		{"girada", "q 0 160 -160 0 180 20 cm /Im0 Do Q", CambioDeObjeto{Recorte: cajaEn(60, 60, 140, 180)}, [][2]int{{64, 176}, {136, 176}, {64, 64}, {136, 64}, {56, 100}}, "VYRA.", "60,60,140,180 de 20,20,180,180"},
		{"una forma", rojaEntera, CambioDeObjeto{Recorte: cajaEn(20, 20, 100, 180)}, [][2]int{{30, 30}, {96, 170}, {104, 100}}, "RR.", "20,20,100,180 f#ff0000 de 20,20,180,180"},
		{"lo que se sale no cuenta", rojaEntera, CambioDeObjeto{Recorte: cajaEn(-50, 100, 100, 900)}, [][2]int{{30, 170}, {30, 90}, {104, 170}}, "R..", "20,100,100,180 f#ff0000 de 20,20,180,180"},
		{"más estrecho que el que tiene", mitad + rojaEntera + " Q", CambioDeObjeto{Recorte: cajaEn(40, 20, 60, 180)}, [][2]int{{30, 100}, {50, 100}, {80, 100}}, ".R.", "40,20,60,180 f#ff0000 de 20,20,180,180"},
		{"más ancho que el que tiene", mitad + rojaEntera + " Q", CambioDeObjeto{Recorte: cajaEn(60, 20, 140, 180)}, [][2]int{{50, 100}, {80, 100}, {130, 100}, {150, 100}}, ".RR.", "60,20,140,180 f#ff0000 de 20,20,180,180"},
		{"una imagen, más ancho", mitad + cuadroEn + " Q", CambioDeObjeto{Recorte: cajaEn(60, 20, 140, 180)}, [][2]int{{50, 170}, {80, 170}, {130, 170}, {150, 170}}, ".RV.", "60,20,140,180 de 20,20,180,180"},
		{"un degradado, más estrecho", "q 0 20 100 40 re W n /Sh0 sh Q", CambioDeObjeto{Recorte: cajaEn(30, 0, 200, 200)}, [][2]int{{25, 40}, {40, 40}, {40, 70}}, ".R.", "30,20,100,60"},
		{"quitárselo a una imagen", mitad + cuadroEn + " Q", CambioDeObjeto{SinRecorte: true}, esquinasDeCaja(20, 20, 180, 180), "RVAY", "20,20,180,180"},
		{"y a una forma", mitad + rojaEntera + " 0 0 1 rg 20 20 160 20 re f Q", CambioDeObjeto{SinRecorte: true}, [][2]int{{170, 170}, {90, 25}, {170, 25}}, "RAR", "20,20,180,180 f#ff0000"},
		{"y a una línea, entera", "q 20 20 80 80 re W n 0 0 1 RG 20 w 20 20 80 80 re S Q", CambioDeObjeto{SinRecorte: true}, [][2]int{{13, 60}, {107, 60}, {60, 60}}, "AA.", "10,10,110,110 s#0000ff w20"},
		{"con uno que no es un rectángulo", "q 20 20 m 180 20 l 20 180 l h W n " + cuadroEn + " Q", CambioDeObjeto{SinRecorte: true}, esquinasDeCaja(20, 20, 180, 180), "RVAY", "20,20,180,180"},
		{"con la opacidad y el color", mitad + rojaEntera + " Q", CambioDeObjeto{Recorte: cajaEn(60, 20, 140, 180), Relleno: "#0000ff", Opacidad: al(1)}, [][2]int{{50, 100}, {80, 100}, {130, 100}}, ".AA", "60,20,140,180 f#0000ff de 20,20,180,180"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := conVelos(t, c.contenido)
			c.c.IDs = []string{objetosDe(t, d, 0)[0].ID}
			d = cambiarImagen(t, d, c.c)
			if hay := coloresEn(t, d, 0, c.en...); hay != c.quiere {
				t.Errorf("se ve %s y no %s:\n%s", hay, c.quiere, contenidosDe(t, d)[0])
			}
			if hay := loQueSeVe(objetosDe(t, d, 0)); !slices.ContainsFunc(hay, func(s string) bool { return strings.HasSuffix(s, c.queda) }) {
				t.Errorf("queda %q y no %q", hay, c.queda)
			}
		})
	}
}

// Con varias, cada una pierde el suyo, y la que no tiene se queda como está.
func TestQuitarElRecorteDeVarias(t *testing.T) {
	t.Parallel()
	d := hojaDeFormas(t, "1 0 0 rg q 0 0 40 200 re W n 20 20 40 40 re f Q 0 1 0 rg 100 20 40 40 re f q 0 0 1 rg 0 100 200 20 re W n 100 90 40 40 re f Q")
	os := objetosDe(t, d, 0)
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{os[0].ID, os[1].ID, os[2].ID}, SinRecorte: true})
	if hay := coloresEn(t, d, 0, [2]int{50, 40}, [2]int{120, 40}, [2]int{120, 95}, [2]int{120, 125}); hay != "RVAA" {
		t.Errorf("se ve %s", hay)
	}
	if n := strings.Count(contenidosDe(t, d)[0], "100 20 40 40 re"); n != 1 {
		t.Errorf("la que no lo tenía está %d veces", n)
	}
}

func TestLaOpacidadEnTodas(t *testing.T) {
	t.Parallel()
	d := paginasDe200(t, recursosDeFormas, []string{rojaEntera, rojaEntera, "0 0 1 rg 0 0 9 9 re f"}, objetosDeFormas...)
	out, cuantas, err := CambiarObjetoPDF(d, CambioDeObjeto{IDs: []string{objetosDe(t, d, 0)[0].ID}, Opacidad: al(0.5), EnTodas: true})
	if err != nil || cuantas != 2 {
		t.Fatalf("en %d páginas, %v", cuantas, err)
	}
	d = reabrir(t, out)
	for i, quiere := range []string{"al 50", "al 50", "f#0000ff"} {
		if hay := conSuVelo(objetosDe(t, d, i)[0]); !strings.HasSuffix(hay, quiere) {
			t.Errorf("en la página %d, %q", i+1, hay)
		}
	}
	// Un estado para todas, no uno por página.
	if n := strings.Count(string(out), "/ca 0.5"); n > 1 {
		t.Errorf("se escribe %d veces", n)
	}
}

// Sin perfil de salida, la página que transparenta necesita su grupo; en la parte 1 no cabe nada
// transparente.
func TestLaOpacidadEnUnPDFA(t *testing.T) {
	t.Parallel()
	const texto = "BT /F1 12 Tf 10 50 Td (hola) Tj ET"
	for _, c := range []struct {
		parte          string
		componentes    int
		opacidad       float64
		declara, grupo bool
	}{{"1", 3, 0.5, false, false}, {"2", 3, 0.5, true, false}, {"2", 0, 0.5, true, true}, {"2", 0, 1, true, false}, {"1", 3, 1, true, false}} {
		d := pdfADePrueba(t, c.parte, "B", c.componentes, false)
		d = reabrir(t, bytes.Replace(d.buf, []byte(texto), fmt.Appendf(nil, "%-*s", len(texto), "20 20 40 40 re f"), 1))
		d = cambiarImagen(t, d, CambioDeObjeto{IDs: []string{objetosDe(t, d, 0)[0].ID}, Opacidad: &c.opacidad})
		if hay := d.DeclaraPDFA(); (hay != "") != c.declara {
			t.Errorf("%+v: queda como %q", c, hay)
		}
		if hay := d.paginas[0].dict["Group"] != nil; hay != c.grupo {
			t.Errorf("%+v: con grupo, %v", c, hay)
		}
	}
}

func TestLosVelosQueNoValen(t *testing.T) {
	t.Parallel()
	d := hojaDeFormas(t, "1 0 0 rg 20 20 40 40 re f 80 80 40 40 re f q 0 0 50 50 re W n BT /F1 40 Tf 7 Tr 10 10 Td (A) Tj ET 0 0 80 80 re f Q")
	os := objetosDe(t, d, 0)
	una, dos, fija := []string{os[0].ID}, []string{os[0].ID, os[1].ID}, []string{os[2].ID}
	for _, c := range []struct {
		c      CambioDeObjeto
		quiere string
	}{
		{CambioDeObjeto{IDs: una, Opacidad: al(0)}, "opacity goes"},
		{CambioDeObjeto{IDs: una, Opacidad: al(1.01)}, "opacity goes"},
		{CambioDeObjeto{IDs: una, Opacidad: al(math.NaN())}, "opacity goes"},
		{CambioDeObjeto{IDs: una, Recorte: cajaEn(70, 70, 90, 90)}, "Nothing would be left"},
		{CambioDeObjeto{IDs: una, Recorte: cajaEn(20, 20, 20, 60)}, "position is not"},
		{CambioDeObjeto{IDs: dos, Recorte: cajaEn(20, 20, 40, 60)}, "position is not"},
		{CambioDeObjeto{IDs: una, Recorte: cajaEn(20, 20, 40, 60), SinRecorte: true}, "position is not"},
		{CambioDeObjeto{IDs: una, Recorte: cajaEn(20, 20, 40, 60), Rect: cajaEn(0, 0, 40, 60)}, "position is not"},
		{CambioDeObjeto{IDs: una, SinRecorte: true, Giro: 90}, "position is not"},
		{CambioDeObjeto{IDs: una, SinRecorte: true, Orden: "frente"}, "position is not"},
		{CambioDeObjeto{IDs: fija, SinRecorte: true}, "cut out with"},
	} {
		if _, _, err := CambiarObjetoPDF(d, c.c); err == nil || !strings.Contains(err.Error(), c.quiere) {
			t.Errorf("%+v: %v, y no %q", c.c, err, c.quiere)
		}
	}
	// La que está recortada con letras sí se puede estrechar, y nunca ensanchar.
	d = cambiarImagen(t, d, CambioDeObjeto{IDs: fija, Recorte: cajaEn(0, 0, 70, 20)})
	if r := objetosDe(t, d, 0)[2].Rect; r != [4]float64{0, 0, 50, 20} {
		t.Errorf("queda en %v", r)
	}
}

// Una página que no declara recursos también tiene que llevar el estado que da la opacidad.
func TestLaOpacidadDeUnaPaginaSinRecursos(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "1 0 0 rg 20 20 60 60 re f", ""))
	media := cambiarImagen(t, d, CambioDeObjeto{IDs: []string{objetosDe(t, d, 0)[0].ID}, Opacidad: al(0.5)})
	if hay := loQueSeVe(objetosDe(t, media, 0)); !slices.Equal(hay, []string{"4 forma 20,20,80,80 f#ff0000 al 50"}) {
		t.Errorf("queda %q", hay)
	}
	if c := pintada(t, media, 0).RGBAAt(100, 100); !cerca([3]uint8{c.R, c.G, c.B}, [3]uint8{255, 127, 127}) {
		t.Errorf("se pinta %v", c)
	}
}

// Quitar el recorte de una forma dentro de grupos transparentes solapados (con opacidad
// de grupo) no parte el grupo en varios ni cambia el tono de la zona que ya se veía.
func TestQuitarRecorteEnGruposTransparentesSolapados(t *testing.T) {
	t.Parallel()
	// FmInner (grupo transparente con dos formas que se solapan: azul y rojo recortado a x<=100,
	// más verde encima en x<=100). FmOuter (grupo transparente dibujado con ca=0.5 que llama a FmInner
	// bajo un recorte de página x<=100).
	inner := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 200 200] /Group << /S /Transparency /I true >>",
		[]byte("0 0 1 rg 20 20 160 160 re f q 0 0 100 200 re W n 1 0 0 rg 20 20 160 160 re f Q 0 1 0 rg 40 40 50 50 re f"))
	outer := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 200] /Group << /S /Transparency /I true >> /Resources << /XObject << /In 5 0 R >> >>",
		[]byte("/In Do"))
	d := paginasDe200(t, "/XObject << /Out 6 0 R >> /ExtGState << /Medio << /ca 0.5 >> >>",
		[]string{"q 0 0 100 200 re W n /Medio gs /Out Do Q"}, inner, outer)

	antes := pintada(t, d, 0)
	// El objeto 1 es la forma roja recortada dentro de los dos grupos transparentes.
	os := objetosDe(t, d, 0)
	if len(os) != 3 {
		t.Fatalf("esperaba 3 formas, hay %d: %v", len(os), loQueSeVe(os))
	}
	despuesDoc := cambiarImagen(t, d, CambioDeObjeto{IDs: []string{os[1].ID}, SinRecorte: true})
	despues := pintada(t, despuesDoc, 0)

	// En la zona que ya estaba visible y solapada (x < 100), ni un solo punto cambia de tono.
	distintos := 0
	for y := 0; y < antes.Rect.Dy(); y++ {
		for x := 0; x < 190; x++ { // x < 95pt (escala 2 → 190px), lejos del borde del recorte en 100pt
			if antes.RGBAAt(x, y) != despues.RGBAAt(x, y) {
				distintos++
			}
		}
	}
	if distintos != 0 {
		t.Errorf("cambiaron %d píxeles en la zona solapada (azul+rojo+verde bajo ca=0.5)", distintos)
	}
	// La parte destapada de la forma roja (x=140, y=100) se ve roja al 50 %, no azul ni blanca.
	if c := despues.RGBAAt(280, 200); !cerca([3]uint8{c.R, c.G, c.B}, [3]uint8{255, 127, 127}) {
		t.Errorf("la zona destapada sale %v y no rosa al 50%%", c)
	}
}
