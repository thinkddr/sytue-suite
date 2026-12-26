// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"strings"
	"testing"
)

// desplegableDR es un desplegable de 150 × 20 con la Helvetica del /DR.
const desplegableDR = `/FT /Ch /Ff 131072 /Opt [(alpha) (beta)] /Rect [10 10 160 30] `

// Al pintar, un desplegable lleva el botón de PDFium a la derecha, dentro del
// borde, y su valor a la izquierda aunque /Q pida la derecha.
//
// VISTO EN ROJO (2026-12-14): sin botonDesplegable no hay fondo gris claro ni
// triángulo; sin desplegable(), «alpha» sale a la derecha, en x = 124,54.
func TestDesplegableAlPintarConBoton(t *testing.T) {
	t.Parallel()
	l, ad := campoParaRedibujar(t, desplegableDR+`/V (alpha) /Q 2 /DA (/F1 10 Tf 0 g)`, helveticaDR)
	tam, escritas, _ := redibujar(t, l, ad)
	if tam != 10 || len(escritas) != 1 {
		t.Fatalf("tam %v, escrituras %v", tam, escritas)
	}
	// Base: 20/2 − 10·(945 − 225)/2000, la Helvetica sin descriptor de PDFium.
	if e := escritas[0]; !casiIgual(e.x, 1) || !casiIgual(e.y, 6.4) {
		t.Errorf("valor en (%v, %v); quería (1, 6,4), a la izquierda", e.x, e.y)
	}
	dibujo := string(l.aparienciaRegenerada(ad).Raw)
	// El botón va de 136 a 149 y de 1 a 19: fondo dentro del marco y el bisel,
	// y el triángulo en su centro, (142,5, 10).
	for _, quiero := range []string{"0.8627 g 138 3 9 14 re f", "0 g 139.5 11.5 m 145.5 11.5 l 142.5 8.5 l f"} {
		if !strings.Contains(dibujo, quiero) {
			t.Errorf("falta %q en:\n%s", quiero, dibujo)
		}
	}
}

// El tamaño automático de un desplegable cuenta con el botón: el texto cabe en
// el ancho sin el borde y sin los 13 puntos del botón.
//
// VISTO EN ROJO (2026-12-14): sin descontar el botón, 8 en vez de 6.
func TestDesplegableAutomaticoSinElBoton(t *testing.T) {
	t.Parallel()
	largo := strings.Repeat("alpha", 7) // 136,98 a 8 puntos: cabe en 148, no en 135
	l, ad := campoParaRedibujar(t, `/FT /Ch /Ff 131072 /Opt [(`+largo+`)] /V (`+largo+`) /Rect [10 10 160 30] /DA (/F1 0 Tf 0 g)`, helveticaDR)
	if tam, _, _ := redibujar(t, l, ad); tam != 6 {
		t.Errorf("tamaño automático %v; quería 6", tam)
	}
}

// Sin nada elegido y sin /AP, el desplegable se dibuja igual: PDFium enseña su
// botón.
//
// VISTO EN ROJO (2026-12-14): sin dibujaSinValor no hay apariencia.
func TestDesplegableVacioAlPintar(t *testing.T) {
	t.Parallel()
	l, ad := campoParaRedibujar(t, desplegableDR+`/DA (/F1 10 Tf 0 g)`, helveticaDR)
	st := l.aparienciaRegenerada(ad)
	if st == nil {
		t.Fatal("un desplegable vacío sin /AP no se dibuja")
	}
	if dibujo := string(st.Raw); !strings.Contains(dibujo, "142.5 8.5 l f") || strings.Contains(dibujo, " Tj") {
		t.Errorf("quería solo el botón:\n%s", dibujo)
	}
}

// Lo que se rellena no lleva el botón: Acrobat no lo imprime, y ese dibujo es
// el que se guarda en el fichero.
func TestDesplegableRellenadoSinBoton(t *testing.T) {
	t.Parallel()
	campo := CampoFormulario{Tipo: CampoDesplegable, Rect: [4]float64{10, 10, 160, 30}, Opciones: []string{"alpha"}}
	obj, ok := aparienciaDeCampo(pdfDict{"Rect": pdfArray{10.0, 10.0, 160.0, 30.0}}, campo, "alpha", "/Helv 10 Tf 0 g", nil)
	if !ok {
		t.Fatal("sin apariencia")
	}
	if dibujo := string(obj.flujo); strings.Contains(dibujo, "0.8627 g") {
		t.Errorf("el desplegable rellenado lleva botón:\n%s", dibujo)
	}
}

// Al pintar, una lista empieza en su /TI y no baja hasta la elegida; cada
// opción ocupa ascendente − descendente (11,7 a 10 puntos en Helvetica) desde
// el borde de arriba, a la izquierda, y la elegida va en blanco sobre la banda
// azul de PDFium. Con tamaño automático, a 12.
//
// VISTO EN ROJO (2026-12-14): sin listaVisor la primera es «alpha», la banda
// es azul claro y las bases bajan de 12 en 12; sin leer /TI, la primera es
// «alpha».
func TestListaAlPintarComoPDFium(t *testing.T) {
	t.Parallel()
	const lista = `/FT /Ch /Opt [(alpha) (beta) (gamma) (delta) (eps) (zeta)] /TI 2 /V (delta) /Rect [10 10 160 70] `
	l, ad := campoParaRedibujar(t, lista+`/DA (/F1 10 Tf 0 g)`, helveticaDR)
	tam, escritas, _ := redibujar(t, l, ad)
	if tam != 10 {
		t.Errorf("tamaño %v; quería 10", tam)
	}
	quiero := []escrituraCampo{{1, 49.55, "<67616D6D61>"}, {1, 37.85, "<64656C7461>"}, {1, 26.15, "<657073>"}, {1, 14.45, "<7A657461>"}}
	if len(escritas) != len(quiero) {
		t.Fatalf("escritas %+v; quería %+v", escritas, quiero)
	}
	for i, e := range escritas {
		if e.cadena != quiero[i].cadena || !casiIgual(e.x, quiero[i].x) || !casiIgual(e.y, quiero[i].y) {
			t.Errorf("línea %d: %+v; quería %+v", i, e, quiero[i])
		}
	}
	dibujo := string(l.aparienciaRegenerada(ad).Raw)
	for _, q := range []string{"q 0 0.2 0.4431 rg 1 35.6 148 11.7 re f Q", "1 g\n1 0 0 1 1 37.85 Tm", "0 0 0 rg\n1 0 0 1 1 26.15 Tm"} {
		if !strings.Contains(dibujo, q) {
			t.Errorf("falta %q en:\n%s", q, dibujo)
		}
	}

	l, ad = campoParaRedibujar(t, lista+`/DA (/F1 0 Tf 0 g)`, helveticaDR)
	if tam, _, _ := redibujar(t, l, ad); tam != 12 {
		t.Errorf("tamaño automático %v; quería 12", tam)
	}
}

// Con /NeedAppearances, PDFium redibuja vacíos el texto, las listas y los
// desplegables aunque traigan /AP: lo que hubiera en ella no se ve, y el
// desplegable enseña su botón. La firma se queda con la suya. Medido en su
// binario con una apariencia roja en cada clase de campo.
//
// VISTO EN ROJO: quedándose con la /AP de un campo vacío, el rojo se veía en
// el texto, la lista y el desplegable, y este no tenía botón.
func TestNeedAppearancesRedibujaLosVaciosConAP(t *testing.T) {
	t.Parallel()
	const ap = "<< /Type /XObject /Subtype /Form /BBox [0 0 80 20] /Length 24 >>\nstream\n1 0 0 rg 0 0 80 20 re f\nendstream"
	for _, c := range []struct {
		nombre, campo string
		necesita      bool
		rojo, boton   bool
	}{
		{"texto", "/FT /Tx", true, false, false},
		{"texto con /V vacío", "/FT /Tx /V ()", true, false, false},
		{"lista", "/FT /Ch /Opt [(a) (b)]", true, false, false},
		{"desplegable", "/FT /Ch /Ff 131072 /Opt [(a) (b)] /V ()", true, false, true},
		{"firma", "/FT /Sig", true, true, false},
		{"texto sin /NeedAppearances", "/FT /Tx", false, true, false},
	} {
		forma := "/AcroForm << /Fields [5 0 R] /DR << /Font << /Helv 7 0 R >> >> >>"
		if c.necesita {
			forma = "/AcroForm << /Fields [5 0 R] /NeedAppearances true /DR << /Font << /Helv 7 0 R >> >> >>"
		}
		d, err := LeerPDF(pdfConCatalogo(t, forma, "", "/Annots [5 0 R]",
			"<< /Type /Annot /Subtype /Widget /T (c) /F 4 /Rect [10 40 90 60] /DA (/Helv 10 Tf 0 g) /AP << /N 6 0 R >> "+c.campo+" >>",
			ap, helveticaDR))
		if err != nil {
			t.Fatal(err)
		}
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		// (20, 50) es dentro del campo, lejos del botón; (79, 45), el fondo gris
		// claro del botón, debajo del triángulo.
		if p := img.RGBAAt(20, 50); (p.R > 200 && p.G < 60) != c.rojo {
			t.Errorf("%s: en el campo %v; rojo = %v", c.nombre, p, c.rojo)
		}
		if p := img.RGBAAt(79, 55); (p.R > 210 && p.R < 230 && p.G > 210 && p.G < 230) != c.boton {
			t.Errorf("%s: en el botón %v; botón = %v", c.nombre, p, c.boton)
		}
	}
}

// Un campo de casillas («peine») con el borde de color lleva una división entre cada
// dos, de alto completo y con los guiones del borde; con relieve, subrayado o sin color
// de borde, ninguna. Medido en PDFium con /NeedAppearances.
func TestDivisionesDelPeine(t *testing.T) {
	t.Parallel()
	for nombre, caso := range map[string]struct{ resto, quiero string }{
		"liso":     {`/MK << /BC [1 0 0] >>`, "1 0 0 RG 1 w 50.333 0 m 50.333 20 l 99.667 0 m 99.667 20 l S"},
		"grueso":   {`/MK << /BC [1 0 0] >> /BS << /W 3 >>`, "1 0 0 RG 3 w 51 0 m 51 20 l 99 0 m 99 20 l S"},
		"guiones":  {`/MK << /BC [1 0 0] >> /BS << /S /D >>`, "1 0 0 RG 1 w [3] 0 d 50.333 0 m"},
		"relieve":  {`/MK << /BC [1 0 0] >> /BS << /S /B >>`, ""},
		"hundido":  {`/MK << /BC [1 0 0] >> /BS << /S /I >>`, ""},
		"rayado":   {`/MK << /BC [1 0 0] >> /BS << /S /U >>`, ""},
		"sinColor": {`/MK << /BG [1 1 0] >>`, ""},
	} {
		for _, valor := range []string{"", "/V (12) "} {
			l, ad := campoParaRedibujar(t, `/FT /Tx /Ff 16777216 /MaxLen 3 /Rect [10 10 160 30] /DA (/F1 10 Tf 0 g) `+valor+caso.resto, helveticaDR)
			dibujo := string(l.aparienciaRegenerada(ad).Raw)
			if caso.quiero == "" && strings.Contains(dibujo, " 0 m ") {
				t.Errorf("%s %q: no quería divisiones:\n%s", nombre, valor, dibujo)
			}
			if !strings.Contains(dibujo, caso.quiero) {
				t.Errorf("%s %q: falta %q en:\n%s", nombre, valor, caso.quiero, dibujo)
			}
		}
	}
	// /MaxLen lo pone el documento: con un disparate no se trazan millones de rayas.
	l, ad := campoParaRedibujar(t, `/FT /Tx /Ff 16777216 /MaxLen 2000000000 /V (1) /Rect [10 10 160 30] /MK << /BC [1 0 0] >> /DA (/F1 10 Tf 0 g)`, helveticaDR)
	if n := len(l.aparienciaRegenerada(ad).Raw); n > 1000 {
		t.Errorf("el dibujo ocupa %d bytes", n)
	}
}

// Al volver a dibujarlo, un campo con formato sale con él: el importe guardado es
// «1234.5» y se ve «1.234,50 EUR», también si el guion lo hereda del padre.
func TestFormatoAlPintar(t *testing.T) {
	t.Parallel()
	const guion = `/AA << /F << /S /JavaScript /JS (AFNumber_Format\(2, 2, 0, 0, " EUR", false\);) >> >>`
	for _, donde := range []string{guion, `/Parent << /T (p) ` + guion + ` >>`} {
		l, _ := campoParaRedibujar(t, `/FT /Tx /V (1234.5) /Rect [10 10 160 30] /DA (/F1 10 Tf 0 g) `+donde, helveticaDR)
		if texto, err := l.d.TextoPlano(0); err != nil || texto != "1.234,50 EUR" {
			t.Errorf("%.12s: se lee %q (%v)", donde, texto, err)
		}
	}
}
