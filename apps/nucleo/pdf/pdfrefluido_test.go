// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// comoSeRefluye es lo que se lee de una página en una línea: «H1×2(Título) P(uno *negrita*)»,
// con lo que hay que enseñar de una figura detrás: «Figure[50 100 200 300]».
func comoSeRefluye(t *testing.T, d *PDFDoc, pagina int) string {
	t.Helper()
	ps := d.PaginasRefluidas([]int{pagina})
	if len(ps) != 1 || ps[0].Pagina != pagina {
		t.Fatalf("la página %d no sale: %+v", pagina, ps)
	}
	if _, err := json.Marshal(ps); err != nil {
		t.Fatalf("la página %d no se puede enviar: %v", pagina, err) // un NaN en una caja
	}
	return bloquesEnLinea(ps[0].Bloques)
}

func bloquesEnLinea(bs []BloqueRefluido) string {
	partes := make([]string, 0, len(bs))
	for _, b := range bs {
		s := b.Tipo
		if b.Tam > 0 {
			s += fmt.Sprintf("×%g", b.Tam)
		}
		if b.Filas > 0 || b.Columnas > 0 {
			s += fmt.Sprintf("%dx%d", b.Filas, b.Columnas)
		}
		if b.Tipo == etFigura || b.Tipo == etCampo {
			s += strings.ReplaceAll(fmt.Sprintf("%.0f", b.Caja), "-0", "0")
		}
		if b.Alt != "" {
			s += "«" + b.Alt + "»"
		}
		var dentro []string
		if b.Rotulo != "" {
			dentro = append(dentro, b.Rotulo+"|")
		}
		var texto strings.Builder
		for _, x := range b.Trozos {
			marca := ""
			for _, m := range []struct {
				si  bool
				con string
			}{{x.Negrita, "*"}, {x.Cursiva, "/"}, {x.AnchoFijo, "`"}, {x.Sube > 0, "^"}, {x.Sube < 0, "_"}} {
				if m.si {
					marca += m.con
				}
			}
			fmt.Fprint(&texto, marca, x.Texto, marca)
			switch {
			case x.Enlace == nil:
			case x.Enlace.URL != "":
				texto.WriteString("→" + x.Enlace.URL)
			default:
				fmt.Fprintf(&texto, "→%d", x.Enlace.Destino)
			}
		}
		if texto.Len() > 0 {
			dentro = append(dentro, texto.String())
		}
		if len(b.Bloques) > 0 {
			dentro = append(dentro, bloquesEnLinea(b.Bloques))
		}
		if len(dentro) > 0 {
			s += "(" + strings.Join(dentro, " ") + ")"
		}
		partes = append(partes, s)
	}
	return strings.Join(partes, " ")
}

const (
	refluLargo   = "Un parrafo cualquiera que ocupa casi todo el ancho de la hoja"
	refluSeguido = refluLargo + " " + refluLargo + " y se acaba aqui."
)

func refluParrafo(y float64) string {
	return lineas("F1", 10, 50, y, 12, refluLargo, refluLargo, "y se acaba aqui.")
}

func TestRefluirElTexto(t *testing.T) {
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{"título y párrafos", lineas("F2", 20, 50, 700, 24, "Un titulo") + refluParrafo(660), "H1×2(*Un titulo*) P(" + refluSeguido + ")"},
		{"estilos", refluParrafo(700) + "BT /F1 10 Tf 50 650 Td (Uno ) Tj /F2 10 Tf (dos) Tj /F1 10 Tf ( y ) Tj /F4 10 Tf (tres) Tj /F1 10 Tf ( iguales.) Tj ET\n", "P(" + refluSeguido + ") P(Uno *dos *y `tres `iguales.)"},
		{"superíndice", refluParrafo(700) + "BT /F1 10 Tf 50 650 Td (Einstein) Tj /F1 6 Tf 4 Ts (12) Tj 0 Ts /F1 10 Tf ( y H) Tj /F1 6 Tf -2 Ts (2) Tj 0 Ts /F1 10 Tf (O) Tj ET\n", "P(" + refluSeguido + ") P(Einstein^12 ^y H_2_O)"},
		{"líneas que acaban", refluParrafo(700) + lineas("F1", 10, 50, 650, 12, "Calle Mayor, 1", "28013 Madrid", "Correo postal"), "P(" + refluSeguido + ") P(Calle Mayor, 1) P(28013 Madrid) P(Correo postal)"},
		{"palabra partida", lineas("F1", 10, 50, 700, 12, "Un parrafo cualquiera que ocupa casi todo el ancho de la ho-", "ja y se acaba aqui."), "P(" + refluLargo + " y se acaba aqui.)"},
		{"lista con su signo aparte", refluParrafo(700) + "BT /F1 10 Tf 50 650 Td (\225) Tj 15 0 Td (uno) Tj -15 -12 Td (\225) Tj 15 0 Td (dos) Tj ET\n", "P(" + refluSeguido + ") L(LI(•| uno) LI(•| dos))"},
		{"lista con el signo pegado", refluParrafo(700) + lineas("F1", 10, 50, 650, 12, "1. uno", "2. dos"), "P(" + refluSeguido + ") L(LI(1.| uno) LI(2.| dos))"},
		{"un número de apartado no es una lista", refluParrafo(700) + lineas("F1", 10, 50, 650, 12, "3.1 El plazo"), "P(" + refluSeguido + ") P(3.1 El plazo)"},
		{"varios apartados", refluParrafo(700) + lineas("F1", 10, 50, 650, 12, "3.1. El plazo", "3.2. El precio"), "P(" + refluSeguido + ") L(LI(3.1.| El plazo) LI(3.2.| El precio))"},
		{"un número de lista solo", refluParrafo(700) + lineas("F1", 10, 50, 650, 12, "3\\) El plazo"), "P(" + refluSeguido + ") L(LI(3)| El plazo))"},
		{"un título de dos renglones", lineas("F2", 20, 50, 700, 24, "Un titulo largo", "que sigue") + refluParrafo(630), "H1×2(*Un titulo largo\nque sigue*) P(" + refluSeguido + ")"},
		{"dos títulos de distinta letra", lineas("F2", 20, 50, 700, 24, "Un titulo") + lineas("F2", 15, 50, 676, 24, "Otro") + refluParrafo(630), "H1×2(*Un titulo*) H2×1.5(*Otro*) P(" + refluSeguido + ")"},
		{"dos títulos separados", lineas("F2", 20, 50, 700, 24, "Uno") + lineas("F2", 20, 50, 600, 24, "Dos") + refluParrafo(530), "H1×2(*Uno*) H1×2(*Dos*) P(" + refluSeguido + ")"},
		{"un título con su párrafo grande", lineas("F2", 20, 50, 700, 24, "Uno") + lineas("F1", 20, 50, 676, 24, "Dos") + refluParrafo(600), "H1×2(*Uno*) H1×2(Dos) P(" + refluSeguido + ")"},
		{"cinco renglones grandes", lineas("F2", 20, 50, 700, 24, "Uno", "Dos", "Tres", "Cuatro", "Cinco") + refluParrafo(530), "H1×2(*Uno\nDos\nTres\nCuatro*) H1×2(*Cinco*) P(" + refluSeguido + ")"},
		{"dos apartados seguidos", lineas("F2", 20, 50, 700, 24, "1. Uno", "2. Dos") + refluParrafo(630), "H1×2(*1. Uno*) H1×2(*2. Dos*) P(" + refluSeguido + ")"},
		{"un apartado y un párrafo", refluParrafo(700) + lineas("F1", 10, 50, 650, 12, "3.1 El plazo") + lineas("F1", 10, 50, 600, 12, "Otra cosa."), "P(" + refluSeguido + ") P(3.1 El plazo) P(Otra cosa.)"},
		{"una entrada suelta con puntos", refluParrafo(700) + lineas("F1", 10, 50, 650, 12, "Total ................ 12"), "P(" + refluSeguido + ") TOC(TOCI(Total\t12))"},
		{"una entrada en negrita no es un título", refluParrafo(700) + lineas("F2", 10, 50, 650, 12, "Total ................ 12"), "P(" + refluSeguido + ") TOC(TOCI(*Total\t12*))"},
		{"unos puntos sin página", refluParrafo(700) + lineas("F1", 10, 50, 650, 12, "Firma ................ y fecha"), "P(" + refluSeguido + ") P(Firma ................ y fecha)"},
		{"un índice", lineas("F1", 10, 50, 700, 14, "Uno", "Dos", "Tres") + lineas("F1", 10, 400, 700, 14, "1", "1", "4"), "TOC(TOCI(Uno\t1) TOCI(Dos\t1) TOCI(Tres\t4))"},
		{"un índice con puntos", lineas("F1", 10, 50, 700, 14, "Uno ........................ 1", "Dos ........................ 4", "Tres ....................... 12"), "TOC(TOCI(Uno\t1) TOCI(Dos\t4) TOCI(Tres\t12))"},
		{"un índice con la página de otra letra", lineas("F1", 10, 50, 700, 14, "Uno .......................", "Dos .......................", "Tres .......................") + lineas("F2", 10, 300, 700, 14, "1", "12", "24"), "TOC(TOCI(Uno*\t1*) TOCI(Dos*\t12*) TOCI(Tres*\t24*))"},
		{"espacios de más", lineas("F1", 10, 50, 700, 12, "Uno   dos ", " tres  cuatro "), "P(Uno dos) P(tres cuatro)"},
		{"solo rayas", "50 50 m 300 50 l S\n", "Figure[0 0 600 800]"},
		{"nada", "", ""},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if hay := comoSeRefluye(t, hojaDeTexto(t, c.contenido, "", ""), 0); hay != c.quiero {
				t.Errorf("se lee\n%q\ny tenía que ser\n%q", hay, c.quiero)
			}
		})
	}
}

func TestRefluirLoQueNoEsTexto(t *testing.T) {
	foto := func(x, y, w, h float64) string { return fmt.Sprintf("q %g 0 0 %g %g %g cm /Im Do Q\n", w, h, x, y) }
	texto := lineas("F1", 10, 50, 700, 12, "Arriba.") + lineas("F1", 10, 50, 400, 12, "Abajo.")
	for _, c := range []struct{ nombre, contenido, annot, quiero string }{
		{"una imagen", texto + foto(50, 450, 200, 100), "", "P(Arriba.) Figure[50 450 250 550] P(Abajo.)"},
		{"un campo", texto, "/Subtype /Widget /FT /Tx /T (nombre)", "P(Arriba.) Form[50 500 300 520] P(Abajo.)"},
		{"un texto puesto encima", texto, "/Subtype /FreeText /Contents (Hola) /DA (/Helv 12 Tf 0 g)", "P(Arriba.) Figure[50 500 300 520] P(Abajo.)"},
		{"un sello", texto, "/Subtype /Stamp /Name /Draft", "P(Arriba.) Figure[50 500 300 520] P(Abajo.)"},
		{"una nota", texto, "/Subtype /Text /Contents (Hola)", "P(Arriba.) P(Abajo.)"},
		{"un resaltado", texto, "/Subtype /Highlight /QuadPoints [50 520 300 520 50 500 300 500]", "P(Arriba.) P(Abajo.)"},
		{"un enlace sin texto", texto, "/Subtype /Link /A << /S /URI /URI (https://ejemplo.eu) >>", "P(Arriba.) P(Abajo.)"},
		{"solo dibujos", "50 50 m 300 300 l S 300 50 m 50 300 l S 400 400 100 100 re f\n", "", "Figure[50 50 300 300]"},
		{"letras que no se saben", texto + "BT /F1 10 Tf 50 550 Td (\\001\\002 y \\003\\004) Tj ET\n", "", "P(Arriba.) Figure[50 548 72 559] P(Abajo.)"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			extra := []string{unPixel()}
			annots := ""
			if c.annot != "" {
				annots = "/Annots [10 0 R]"
				extra = append(extra, "<< /Type /Annot /Rect [50 500 300 520] "+c.annot+" >>")
			}
			if hay := comoSeRefluye(t, hojaDeTexto(t, c.contenido, "/XObject << /Im 9 0 R >>", annots, extra...), 0); hay != c.quiero {
				t.Errorf("se lee\n%q\ny tenía que ser\n%q", hay, c.quiero)
			}
		})
	}
}

// tablaRefluida: la primera fila es una sola celda, y la primera columna, otra de dos filas.
var tablaRefluida = "50 660 300 60 re S 50 700 m 350 700 l S 150 700 m 150 660 l S 250 700 m 250 660 l S 150 680 m 350 680 l S\n" +
	lineas("F2", 10, 55, 705, 12, "Ventas") + lineas("F1", 10, 55, 675, 12, "Norte") +
	lineas("F1", 10, 155, 685, 12, "Enero") + lineas("F1", 10, 255, 685, 12, "Febrero") +
	lineas("F1", 10, 155, 665, 12, "10") + lineas("F1", 10, 255, 665, 12, "20")

func TestRefluirUnaTabla(t *testing.T) {
	const quiero = "Table(TR(TH0x3(*Ventas*)) TR(TD2x0(Norte) TD(Enero) TD(Febrero)) TR(TD(10) TD(20)))"
	if hay := comoSeRefluye(t, hojaDeTexto(t, tablaRefluida, "", ""), 0); hay != quiero {
		t.Errorf("se lee %q", hay)
	}
}

// graficoRefluido es una curva con las cifras de sus dos ejes, su título y su leyenda, en un
// recuadro.
func graficoRefluido() string {
	var b strings.Builder
	b.WriteString("50 400 300 200 re S 90 440 m 150 560 250 420 330 550 c S 90 440 m 200 500 260 460 330 520 c S\n")
	b.WriteString("90 440 m 90 560 l S 90 440 m 330 440 l S 280 580 10 10 re f\n")
	b.WriteString(lineas("F2", 12, 60, 582, 12, "Consumo") + lineas("F1", 8, 295, 581, 12, "Real"))
	for i := range 5 {
		b.WriteString(lineas("F1", 8, 70, 437+30*float64(i), 12, fmt.Sprint(10*i)) + lineas("F1", 8, 90+55*float64(i), 425, 12, fmt.Sprint(2020+i)))
	}
	return b.String()
}

func TestRefluirDibujos(t *testing.T) {
	curva := "50 500 m 100 600 200 400 300 550 c 300 600 200 640 50 500 c S\n"
	antes := refluParrafo(700)
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{"un gráfico con sus ejes", antes + graficoRefluido() + refluParrafo(350), "P(" + refluSeguido + ") Figure[50 400 350 600] P(" + refluSeguido + ")"},
		{"una curva sin texto", antes + curva, "P(" + refluSeguido + ") Figure[50 491 300 597]"},
		{"un adorno con su rótulo", antes + "60 500 m 70 520 90 520 100 500 c f\n" + lineas("F1", 10, 62, 503, 12, "Uno"), "P(" + refluSeguido + ") P(Uno)"},
		{"un recuadro redondo", antes + "60 480 m 340 480 l 345 480 350 485 350 490 c 350 590 l 350 595 345 600 340 600 c 60 600 l 55 600 50 595 50 590 c 50 490 l 50 485 55 480 60 480 c S\n" + lineas("F1", 10, 62, 540, 12, "Un aviso"), "P(" + refluSeguido + ") P(Un aviso)"},
		{"en una diapositiva", "40 380 400 400 re S " + lineas("F2", 24, 60, 740, 12, "Un titulo") + lineas("F1", 12, 60, 700, 12, "Lo que se dice de el") + curva + "120 520 60 20 re S 200 520 60 20 re S 60 480 m 300 480 l S\n", "H1×2(*Un titulo*) P(Lo que se dice de el) Figure[50 491 300 597]"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if hay := comoSeRefluye(t, hojaDeTexto(t, c.contenido, "", ""), 0); hay != c.quiero {
				t.Errorf("se lee\n%q\ny tenía que ser\n%q", hay, c.quiero)
			}
		})
	}
}

// Qué es un dibujo, qué se junta con él y cuándo lo que hay escrito al lado son sus ejes.
func TestRefluirDibujosSueltos(t *testing.T) {
	curva := func(x, y, w, h float64) string {
		return fmt.Sprintf("%g %g m %g %g %g %g %g %g c S\n", x, y, x, y+h/0.75, x+w, y+h/0.75, x+w, y)
	}
	cifras := func(x, y, dx, dy float64, ss ...string) string {
		var b strings.Builder
		for i, s := range ss {
			b.WriteString(lineas("F1", 8, x+dx*float64(i), y+dy*float64(i), 12, s))
		}
		return b.String()
	}
	grande := curva(50, 500, 200, 80)
	meses := cifras(50, 488, 60, 0, "ene", "feb", "mar", "abr")
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{"un adorno pequeño", curva(60, 500, 15, 20), ""},
		{"una raya ondulada", curva(60, 500, 200, 4), ""},
		{"dos partes cerca", curva(50, 500, 100, 80) + curva(155, 500, 100, 80), "Figure[50 500 256 580]"},
		{"dos lejos", curva(50, 500, 100, 80) + curva(170, 500, 100, 80), "Figure[50 500 150 580] Figure[170 500 270 580]"},
		{"dos que junta una tercera", curva(50, 500, 60, 80) + curva(180, 500, 60, 80) + curva(114, 500, 62, 80), "Figure[50 500 240 580]"},
		{"con una raya de la página", curva(50, 500, 100, 80) + "50 498 m 550 498 l S\n", "Figure[50 500 150 580]"},
		{"con una raya suya", curva(50, 500, 100, 80) + "50 498 m 180 498 l S\n", "Figure[50 498 180 580]"},
		{"con una raya de arriba abajo", curva(50, 500, 100, 80) + "48 100 m 48 580 l S\n", "Figure[50 500 150 580]"},
		{"un rótulo con muchos trazos", grande + curva(60, 500, 180, 70) + curva(70, 500, 160, 60) + curva(80, 500, 140, 50) + curva(90, 500, 120, 30) + lineas("F1", 10, 120, 505, 12, "Un rotulo"), "Figure[50 500 250 580]"},
		{"cifras a la derecha", grande + cifras(255, 498, 0, 25, "0", "10", "20", "30"), "Figure[50 496 264 580]"},
		{"cifras debajo, y su nombre", grande + meses + lineas("F1", 8, 110, 476, 12, "Meses del curso"), "Figure[50 474 250 580]"},
		{"un nombre en la esquina", grande + cifras(60, 488, 60, 0, "ene", "feb", "mar") + lineas("F1", 8, 255, 488, 12, "Meses"), "Figure[50 486 279 580]"},
		{"cifras mal repartidas", grande + cifras(50, 488, 60, 0, "ene", "feb") + cifras(190, 488, 30, 0, "mar", "abr"), "Figure[50 500 250 580] P×0.8(ene) P×0.8(feb) P×0.8(mar) P×0.8(abr)"},
		{"las mismas letras", grande + cifras(50, 488, 60, 0, "x", "x", "x", "x"), "Figure[50 500 250 580] P×0.8(x) P×0.8(x) P×0.8(x) P×0.8(x)"},
		{"solo dos cifras", grande + cifras(50, 488, 60, 0, "ene", "feb"), "Figure[50 500 250 580] P×0.8(ene) P×0.8(feb)"},
		{"en un recuadro mucho mayor", "40 300 510 280 re S\n" + curva(50, 500, 100, 60) + cifras(50, 488, 30, 0, "ene", "feb", "mar") + lineas("F1", 10, 60, 320, 12, "Otra cosa"), "Figure[50 486 150 560] P(Otra cosa)"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			quiero := strings.TrimSpace("P(" + refluSeguido + ") " + c.quiero)
			if hay := comoSeRefluye(t, hojaDeTexto(t, refluParrafo(740)+c.contenido, "", ""), 0); hay != quiero {
				t.Errorf("se lee\n%q\ny tenía que ser\n%q", hay, quiero)
			}
		})
	}
	// Lo de detrás de un párrafo es su fondo, y lo de dentro de una celda es de la tabla.
	fondo := "50 600 m 50 780 550 780 550 600 c f\n" + lineas("F1", 10, 200, 700, 12, refluLargo, refluLargo, refluLargo, "y se acaba aqui.")
	if hay := comoSeRefluye(t, hojaDeTexto(t, fondo, "", ""), 0); hay != "P("+refluLargo+" "+refluLargo+" "+refluSeguido[len(refluLargo)+1:]+")" {
		t.Errorf("con un fondo se lee %q", hay)
	}
	tabla := "50 600 300 60 re S 50 630 m 350 630 l S 200 600 m 200 660 l S\n" + lineas("F1", 10, 55, 640, 12, "Uno") + lineas("F1", 10, 205, 640, 12, "Dos") + lineas("F1", 10, 55, 610, 12, "Tres") + curva(210, 602, 30, 26)
	if hay := comoSeRefluye(t, hojaDeTexto(t, tabla, "", ""), 0); hay != "Table(TR(TH(Uno) TH(Dos)) TR(TD(Tres) TD))" {
		t.Errorf("con una tabla se lee %q", hay)
	}
}

func TestRefluirEnlaces(t *testing.T) {
	contenido := "BT /F1 10 Tf 50 700 Td (Mira ) Tj (la norma) Tj ( y https://sytue.eu/ayuda, o vuelve.) Tj ET\n"
	d := hojaDeTexto(t, contenido, "", "/Annots [9 0 R 10 0 R]",
		`<< /Type /Annot /Subtype /Link /Rect [72 696 111 710] /A << /S /URI /URI (https://ejemplo.eu/norma) >> >>`,
		`<< /Type /Annot /Subtype /Link /Rect [248 696 300 710] /Dest [3 0 R /Fit] >>`)
	const quiero = "P(Mira la norma→https://ejemplo.eu/norma y https://sytue.eu/ayuda→https://sytue.eu/ayuda, o vuelve.→0)"
	if hay := comoSeRefluye(t, d, 0); hay != quiero {
		t.Errorf("se lee %q", hay)
	}
}

func TestRefluirDeDerechaAIzquierda(t *testing.T) {
	for nombre, quiero := range map[string]string{
		"hebreo.pdf": "P(שלום עולם יפה) P(חוזה מספר 42 (סודי))",
		"arabe.pdf":  "P(مرحبا بالعالم) P(العقد السري لا يعلم به أحد)",
	} {
		d := leerRTL(t, nombre)
		if !d.PaginasRefluidas([]int{0})[0].RTL {
			t.Errorf("%s: no dice que se lee al revés", nombre)
		}
		if hay := comoSeRefluye(t, d, 0); hay != quiero {
			t.Errorf("%s: se lee %q", nombre, hay)
		}
	}
}

// Las cabeceras y los pies no se leen en cada página, salvo que no haya otra cosa; y las
// páginas salen en el orden en que se piden.
func TestRefluirVariasPaginas(t *testing.T) {
	paginas := make([]string, 0, 6)
	for i := range 6 {
		p := lineas("F1", 10, 50, 760, 12, "Informe anual") + lineas("F1", 10, 290, 30, 12, fmt.Sprintf("Pagina %d", 9+i))
		if i != 4 {
			p += lineas("F1", 10, 50, 600, 12, "Lo que dice la pagina "+[]string{"uno", "dos", "tres", "cuatro", "cinco", "seis"}[i]+" y solo ella")
		}
		paginas = append(paginas, p)
	}
	d := variasHojas(t, paginas...)
	const quiero = "3 P(Lo que dice la pagina cuatro y solo ella); 0 P(Lo que dice la pagina uno y solo ella); 4 P(Informe anual) P(Pagina 13)"
	hay := make([]string, 0, 3)
	for _, p := range d.PaginasRefluidas([]int{3, 0, 4, 77}) {
		hay = append(hay, fmt.Sprint(p.Pagina, " ", bloquesEnLinea(p.Bloques)))
	}
	if s := strings.Join(hay, "; "); s != quiero {
		t.Errorf("se lee %q", s)
	}
	muchas := make([]int, maxPaginasRefluidas+5)
	if n := len(d.PaginasRefluidas(muchas)); n != maxPaginasRefluidas {
		t.Errorf("salen %d de una vez", n)
	}
}

// El fondo de una diapositiva o un logotipo no se lee en cada página; una foto que solo está en
// ese sitio, o un gráfico con otras cifras, sí.
func TestRefluirSinLosAdornos(t *testing.T) {
	const (
		fondo = "q 0 0.5 0 rg 20 100 m 20 700 l 60 700 l 100 100 l f Q\n"
		solo  = "Figure[20 100 100 700]"
	)
	texto := func(s string) string { return lineas("F1", 10, 150, 500, 12, s) }
	conLetra := func(s string) string { return strings.Repeat(fondo, partesConTexto) + lineas("F1", 8, 30, 400, 12, s) }
	paginas := func(cs ...string) (out []string) {
		d := variasHojas(t, cs...)
		for i := range cs {
			out = append(out, comoSeRefluye(t, d, i))
		}
		return out
	}
	for _, c := range []struct {
		nombre string
		hojas  []string
		quiero []string
	}{
		{"en tres", []string{fondo + texto("Uno."), fondo + texto("Dos."), fondo + texto("Tres.")}, []string{"P(Uno.)", "P(Dos.)", "P(Tres.)"}},
		{"en dos", []string{fondo + texto("Uno."), fondo + texto("Dos."), texto("Tres.")}, []string{"P(Uno.) " + solo, "P(Dos.) " + solo, "P(Tres.)"}},
		{"la que no tiene más", []string{fondo + texto("Uno."), fondo, fondo + texto("Tres.")}, []string{"P(Uno.)", solo, "P(Tres.)"}},
		{"de otro color", []string{fondo + texto("Uno."), fondo + texto("Dos."), strings.Replace(fondo, "0.5", "0.6", 1) + texto("Tres.")}, []string{"P(Uno.) " + solo, "P(Dos.) " + solo, "P(Tres.) " + solo}},
		{"con otra cosa escrita", []string{conLetra("a") + texto("Uno."), conLetra("b") + texto("Dos."), conLetra("c") + texto("Tres.")}, []string{"P(Uno.) " + solo, "P(Dos.) " + solo, "P(Tres.) " + solo}},
	} {
		if hay := paginas(c.hojas...); !slices.Equal(hay, c.quiero) {
			t.Errorf("%s: se lee %q", c.nombre, hay)
		}
	}
}

// Lo mismo cuando su autor dijo que ese fondo es una figura, y no de qué.
func TestRefluirSinLosAdornosEtiquetados(t *testing.T) {
	hojas := func(alt string, cuantas int) *PDFDoc {
		objs := append(make([]string, 0, 4+4*cuantas), "<< /Type /Catalog /Pages 2 0 R /StructTreeRoot 4 0 R >>", "", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>", "")
		var paginas, elementos strings.Builder
		for i := range cuantas {
			n := len(objs) + 1
			fmt.Fprintf(&paginas, "%d 0 R ", n)
			fmt.Fprintf(&elementos, "%d 0 R %d 0 R ", n+2, n+3)
			contenido := "/Figure << /MCID 0 >> BDC 20 100 m 20 700 l 60 700 l 100 100 l f EMC /P << /MCID 1 >> BDC " + lineas("F1", 10, 150, 500, 12, fmt.Sprintf("Hoja %d.", i)) + "EMC\n"
			objs = append(
				objs,
				fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", n+1),
				flujoPDF("", []byte(contenido)),
				fmt.Sprintf("<< /Type /StructElem /S /Figure %s /P 4 0 R /Pg %d 0 R /K 0 >>", alt, n),
				fmt.Sprintf("<< /Type /StructElem /S /P /P 4 0 R /Pg %d 0 R /K 1 >>", n),
			)
		}
		objs[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", paginas.String(), cuantas)
		objs[3] = fmt.Sprintf("<< /Type /StructTreeRoot /K [%s] >>", elementos.String())
		return reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
	}
	for _, c := range []struct {
		alt     string
		cuantas int
		quiero  string
	}{
		{"", 3, "P(Hoja 1.)"},
		{"", 2, "Figure[20 100 100 700] P(Hoja 1.)"},
		{"/Alt (El sello)", 3, "Figure[20 100 100 700]«El sello» P(Hoja 1.)"},
	} {
		if hay := comoSeRefluye(t, hojas(c.alt, c.cuantas), 1); hay != c.quiero {
			t.Errorf("%q en %d hojas: se lee %q", c.alt, c.cuantas, hay)
		}
	}
}

func TestEnSusIndices(t *testing.T) {
	entrada := func(y float64) BloqueRefluido {
		return BloqueRefluido{Tipo: etEntrada, Caja: [4]float64{10, y, 50, y + 10}}
	}
	hay := enSusIndices([]BloqueRefluido{{Tipo: etLista, Bloques: []BloqueRefluido{entrada(80), entrada(60)}}, {Tipo: etIndice, Bloques: []BloqueRefluido{entrada(40)}}}, "")
	if len(hay) != 2 || len(hay[1].Bloques) != 1 || hay[1].Bloques[0].Tipo != etEntrada {
		t.Fatalf("%+v", hay)
	}
	if suyo := hay[0].Bloques; len(suyo) != 1 || suyo[0].Tipo != etIndice || len(suyo[0].Bloques) != 2 || suyo[0].Caja != [4]float64{10, 60, 50, 90} {
		t.Errorf("%+v", suyo)
	}
}

func TestSignoQueSeLee(t *testing.T) {
	for s, quiero := range map[string]string{"": "", "1.": "1.", "\uf06c": "•", "\uf0b7": "•", "\uf0fc": "✓", "●\u200b": "●", "\t" + "a) ": "a)", "\uf0b7\uf0b7": "•", "a\uf0b7": "a\uf0b7"} {
		if hay := signoQueSeLee(s); hay != quiero {
			t.Errorf("%q: %q", s, hay)
		}
	}
	for s, quiero := range map[string]bool{"●\u200b": true, "\u200b": false, "a\u200b": false, "1.\u200b": true, "\uf06c": true, "\uf03d": false, "\uf020": false, "\uf040": false, "\uf041": true, "\ue111": true} {
		if hay := esPunto(s); hay != quiero {
			t.Errorf("esPunto(%q) = %v", s, hay)
		}
	}
}

func variasHojas(t *testing.T, contenidos ...string) *PDFDoc {
	t.Helper()
	objs := append(make([]string, 0, 3+2*len(contenidos)), "<< /Type /Catalog /Pages 2 0 R >>", "", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	var kids strings.Builder
	for _, c := range contenidos {
		fmt.Fprintf(&kids, "%d 0 R ", len(objs)+1)
		objs = append(objs, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", len(objs)+2), flujoPDF("", []byte(c)))
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids.String(), len(contenidos))
	return reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
}

// refluEtiquetada es una hoja con su árbol de etiquetas: los elementos, y a cuál es cada marca
// del contenido, contadas desde el objeto 10.
func refluEtiquetada(t *testing.T, contenido, pagina string, elementos ...string) *PDFDoc {
	t.Helper()
	extra := append([]string{"<< /Type /StructTreeRoot /K 10 0 R >>"}, elementos...)
	return hojaCon(t, "/StructTreeRoot 9 0 R", contenido, "", pagina, extra...)
}

func TestRefluirPorSusEtiquetas(t *testing.T) {
	marca := func(n int, contenido string) string {
		return fmt.Sprintf("/P << /MCID %d >> BDC %sEMC\n", n, contenido)
	}
	elem := func(tipo, hijos string) string {
		return "<< /Type /StructElem /S /" + tipo + " /P 9 0 R /Pg 3 0 R /K [" + hijos + "] >>"
	}
	foto := "q 200 0 0 100 50 450 cm BI /W 1 /H 1 /BPC 8 /CS /G ID x EI Q\n"
	uno, dos := lineas("F1", 10, 50, 700, 12, "Lo de arriba."), lineas("F1", 10, 50, 650, 12, "Lo de abajo.")
	for _, c := range []struct {
		nombre, contenido, pagina string
		elementos                 []string
		quiero                    string
	}{
		{"el orden es el de su autor", marca(0, uno) + marca(1, dos), "", []string{elem("Document", "11 0 R 12 0 R"), elem("H2", "1"), elem("P", "0")}, "H2(Lo de abajo.) P(Lo de arriba.)"},
		{
			"lo de dentro de un párrafo", marca(0, "BT /F1 10 Tf 50 700 Td (Uno ) Tj ET\n") + marca(1, "BT /F2 10 Tf 72 700 Td (dos) Tj ET\n") + marca(2, "BT /F1 10 Tf 92 700 Td (tres.) Tj ET\n"), "",
			[]string{elem("P", "0 11 0 R 2"), elem("Span", "1")},
			"P(Uno *dos *tres.)",
		},
		{
			"una lista", marca(0, lineas("F1", 10, 50, 700, 12, "a\\)")) + marca(1, lineas("F1", 10, 70, 700, 12, "Uno")) + marca(2, lineas("F1", 10, 50, 680, 12, "Dos")), "",
			[]string{elem("L", "11 0 R 14 0 R"), elem("LI", "12 0 R 13 0 R"), elem("Lbl", "0"), elem("LBody", "1"), elem("LI", "2")},
			"L(LI(a)| Uno) LI(Dos))",
		},
		{
			"una tabla", marca(0, uno) + marca(1, dos), "",
			[]string{elem("Table", "11 0 R 13 0 R"), elem("TR", "12 0 R"), strings.Replace(elem("TH", "0"), "/S /T", "/A << /O /Table /ColSpan 2 >> /S /T", 1), elem("TR", "14 0 R 15 0 R"), elem("TD", "1"), elem("TD", "")},
			"Table(TR(TH0x2(Lo de arriba.)) TR(TD(Lo de abajo.) TD))",
		},
		{
			"una figura con su texto", marca(0, uno) + marca(1, foto+lineas("F1", 10, 60, 440, 12, "Un pie dibujado")), "",
			[]string{elem("Sect", "11 0 R 12 0 R"), elem("P", "0"), strings.Replace(elem("Figure", "1"), "/S /F", "/Alt (Un gato) /S /F", 1)},
			"P(Lo de arriba.) Figure[50 438 250 550]«Un gato»",
		},
		{"una imagen en el párrafo", marca(0, uno+foto), "", []string{elem("P", "0")}, "P(Lo de arriba. Figure[50 450 250 550])"},
		{"una imagen sin etiquetar", marca(0, uno) + foto + marca(1, lineas("F1", 10, 50, 400, 12, "Lo de abajo.")), "", []string{elem("Document", "11 0 R 12 0 R"), elem("P", "0"), elem("P", "1")}, "P(Lo de arriba.) Figure[50 450 250 550] P(Lo de abajo.)"},
		{"un adorno", marca(0, uno) + "/Artifact BMC " + dos + "EMC\n", "", []string{elem("P", "0")}, "P(Lo de arriba.)"},
		{"etiquetas a medias", marca(0, uno) + refluParrafo(600), "", []string{elem("H1", "0")}, "P(Lo de arriba.) P(" + refluSeguido + ")"},
		{
			"un campo y un texto puesto después", marca(0, uno), "/Annots [12 0 R 13 0 R]",
			[]string{elem("Document", "11 0 R 14 0 R"), elem("P", "0"), "<< /Type /Annot /Subtype /Widget /FT /Tx /T (a) /Rect [50 600 200 620] >>", "<< /Type /Annot /Subtype /FreeText /DA (/Helv 9 Tf) /Contents (x) /Rect [50 500 200 520] >>", elem("Form", "<< /Type /OBJR /Obj 12 0 R >>")},
			"P(Lo de arriba.) Form[50 600 200 620] Figure[50 500 200 520]",
		},
		{"un gráfico del que solo marcó el texto", marca(0, uno) + marca(1, graficoRefluido()) + marca(2, lineas("F1", 10, 50, 350, 12, "Detras.")), "", []string{elem("Document", "11 0 R 12 0 R 13 0 R"), elem("P", "0"), elem("P", "1"), elem("P", "2")}, "P(Lo de arriba.) Figure[50 400 350 600] P(Detras.)"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if hay := comoSeRefluye(t, refluEtiquetada(t, c.contenido, c.pagina, c.elementos...), 0); hay != c.quiero {
				t.Errorf("se lee\n%q\ny tenía que ser\n%q", hay, c.quiero)
			}
		})
	}
}

// Los árboles que se escriben de otra manera, o mal.
func TestRefluirEtiquetasRaras(t *testing.T) {
	marca := func(n int, contenido string) string {
		return fmt.Sprintf("/P << /MCID %d >> BDC %sEMC\n", n, contenido)
	}
	elem := func(tipo, hijos string) string {
		return "<< /Type /StructElem /S /" + tipo + " /P 9 0 R /Pg 3 0 R /K [" + hijos + "] >>"
	}
	con := func(que, elemento string) string { return strings.Replace(elemento, "/S /", que+" /S /", 1) }
	foto := func(x, y, w, h float64) string {
		return fmt.Sprintf("q %g 0 0 %g %g %g cm BI /W 1 /H 1 /BPC 8 /CS /G ID x EI Q\n", w, h, x, y)
	}
	r := func(y float64, s string) string { return lineas("F1", 10, 50, y, 12, s) }
	uno := marca(0, r(700, "Uno."))
	const fondoDeTexto = "0.9 g 45 690 m 75 690 l 75 710 l 45 715 l f 0 g\n"
	enlace := "<< /Type /Annot /Subtype /Link /A << /S /URI /URI (https://a.eu) >> /Rect [50 695 90 710] >>"
	casilla := "<< /Type /Annot /Subtype /Widget /FT /Tx /T (a) /Rect [100 695 200 710] >>"
	for _, c := range []struct {
		nombre, contenido, pagina string
		elementos                 []string
		quiero                    string
	}{
		{"un adorno en el árbol", uno + marca(1, r(650, "Dos.")) + marca(2, r(20, "Pie")), "", []string{elem("Document", "11 0 R 12 0 R 13 0 R"), elem("P", "0"), elem("P", "1"), elem("Artifact", "2")}, "P(Uno.) P(Dos.)"},
		{
			"una lista dentro de otra", marca(0, r(700, "1.")) + marca(1, lineas("F1", 10, 70, 700, 12, "Uno")) + marca(2, lineas("F1", 10, 90, 680, 12, "Dos")) + marca(3, r(660, "2. Tres")), "",
			[]string{elem("L", "11 0 R 17 0 R"), elem("LI", "12 0 R 13 0 R"), elem("Lbl", "0"), elem("LBody", "14 0 R 15 0 R"), elem("P", "1"), elem("L", "16 0 R"), elem("LI", "2"), elem("LI", "3")},
			"L(LI(1.| Uno L(LI(Dos))) LI(2.| Tres))",
		},
		{"una viñeta pegada a su texto", marca(0, r(700, "\225Uno")) + marca(1, r(680, "-Dos")) + marca(2, r(660, "- Tres")), "", []string{elem("L", "11 0 R 12 0 R 13 0 R"), elem("LI", "0"), elem("LI", "1"), elem("LI", "2")}, "L(LI(•| Uno) LI(-Dos) LI(-| Tres))"},
		{"una imagen en una lista", marca(0, r(700, "1.")) + marca(1, foto(70, 600, 100, 80)), "", []string{elem("L", "11 0 R"), elem("LI", "12 0 R 13 0 R"), elem("Lbl", "0"), elem("LBody", "14 0 R"), elem("Figure", "1")}, "L(LI(1.| Figure[70 600 170 680]))"},
		{"solo el signo", marca(0, r(700, "1.")) + marca(1, r(680, "Uno")), "", []string{elem("L", "11 0 R 13 0 R"), elem("LI", "12 0 R"), elem("Lbl", "0"), elem("LI", "1")}, "L(LI(1.|) LI(Uno))"},
		{
			"una celda con dos párrafos y otra con una imagen", uno + marca(1, r(680, "Dos.")) + marca(2, foto(200, 640, 60, 60)), "",
			[]string{elem("Table", "11 0 R"), elem("TR", "12 0 R 15 0 R"), elem("TD", "13 0 R 14 0 R"), elem("P", "0"), elem("P", "1"), elem("TD", "16 0 R"), elem("Figure", "2")},
			"Table(TR(TD(P(Uno.) P(Dos.)) TD(Figure[200 640 260 700])))",
		},
		{"una celda vacía", uno, "", []string{elem("Table", "11 0 R"), elem("TR", "12 0 R 13 0 R"), elem("TD", ""), elem("TD", "0")}, "Table(TR(TD TD(Uno.)))"},
		{"un índice", marca(0, r(700, "Uno ")+lineas("F1", 10, 300, 700, 12, "1")) + marca(1, r(680, "Dos .... 23")), "", []string{elem("TOC", "11 0 R 12 0 R"), elem("TOCI", "0"), elem("TOCI", "13 0 R"), elem("Reference", "1")}, "TOC(TOCI(Uno\t1) TOCI(Dos\t23))"},
		{"un índice etiquetado como párrafos", marca(0, r(700, "Lo que hay")) + marca(1, r(680, "Uno ........ 1")) + marca(2, r(660, "Dos ........ xii")) + marca(3, r(640, "Tres.")), "", []string{elem("Document", "11 0 R 12 0 R 13 0 R 14 0 R"), elem("P", "0"), elem("P", "1"), elem("P", "2"), elem("P", "3")}, "P(Lo que hay) TOC(TOCI(Uno\t1) TOCI(Dos\txii)) P(Tres.)"},
		{"un índice en su sección", marca(0, r(700, "Uno ........ 1")) + marca(1, r(680, "Dos ........ 2")), "", []string{elem("Sect", "11 0 R 12 0 R"), elem("P", "0"), elem("P", "1")}, "TOC(TOCI(Uno\t1) TOCI(Dos\t2))"},
		{"una figura que solo es texto", marca(0, r(700, "a + b")) + marca(1, r(680, "Dos.")), "", []string{elem("Document", "11 0 R 12 0 R"), elem("Figure", "0"), elem("P", "1")}, "Figure[50 698 73 709] P(Dos.)"},
		{"una entrada en una lista", marca(0, r(700, "Uno ........ 1")), "", []string{elem("L", "11 0 R"), elem("LI", "0")}, "L(LI(Uno\t1))"},
		{"dos que reclaman lo mismo", marca(0, r(700, "Uno.")+foto(50, 600, 80, 80)) + marca(1, r(550, "Dos.")), "", []string{elem("Document", "11 0 R 12 0 R 13 0 R"), elem("P", "0"), elem("H1", "0"), elem("P", "1")}, "P(Uno. Figure[50 600 130 680]) P(Dos.)"},
		{"el fondo de un texto", marca(1, fondoDeTexto) + uno, "", []string{elem("Document", "12 0 R 11 0 R"), elem("P", "0"), elem("Figure", "1")}, "P(Uno.)"},
		{"el fondo de un texto, si su autor lo describe", marca(1, fondoDeTexto) + uno, "", []string{elem("Document", "12 0 R 11 0 R"), elem("P", "0"), con("/Alt (Un marco)", elem("Figure", "1"))}, "Figure[45 690 75 715]«Un marco» P(Uno.)"},
		{"unos trazos con una letra", marca(1, strings.Replace(fondoDeTexto, "75", "275", 2)) + uno, "", []string{elem("Document", "12 0 R 11 0 R"), elem("P", "0"), elem("Figure", "1")}, "Figure[45 690 275 715] P(Uno.)"},
		{"una imagen detrás de un texto", marca(1, foto(45, 690, 30, 25)) + uno, "", []string{elem("Document", "12 0 R 11 0 R"), elem("P", "0"), elem("Figure", "1")}, "Figure[45 690 75 715] P(Uno.)"},
		{"una fórmula", uno + marca(1, r(650, "x = y")), "", []string{elem("Document", "11 0 R 12 0 R"), elem("P", "0"), con("/ActualText (equis igual a y)", elem("Formula", "1"))}, "P(Uno.) Figure[50 648 71 659]«equis igual a y»"},
		{"una figura que no está", uno, "", []string{elem("Document", "11 0 R 12 0 R"), elem("P", "0"), con("/Alt (Nada)", elem("Figure", "9"))}, "P(Uno.)"},
		{"una figura que se sale", uno + marca(1, foto(-50, 500, 300, 100)), "", []string{elem("Document", "11 0 R 12 0 R"), elem("P", "0"), elem("Figure", "1")}, "P(Uno.) Figure[0 500 250 600]"},
		{"un icono en el texto", marca(0, r(700, "Uno.")+foto(80, 700, 6, 6)), "", []string{elem("P", "0")}, "P(Uno.)"},
		{
			"un campo y un enlace en un párrafo", uno, "/Annots [12 0 R 13 0 R]",
			[]string{elem("P", "0 << /Type /OBJR /Obj 12 0 R >> 11 0 R << /Type /OBJR /Obj 13 0 R >>"), elem("Span", "<< /Type /OBJR /Obj 13 0 R >>"), casilla, enlace},
			"P(Uno.→https://a.eu) Form[100 695 200 710]",
		},
		{"un campo con su nombre", uno, "/Annots [12 0 R]", []string{elem("Document", "11 0 R"), elem("Form", "0 << /Type /OBJR /Obj 12 0 R >>"), casilla}, "P(Uno.) Form[100 695 200 710]"},
		{
			"una figura que es un botón", uno, "/Annots [12 0 R 13 0 R]",
			[]string{elem("Document", "11 0 R 14 0 R"), elem("P", "0"), "<< /Type /Annot /Subtype /Widget /FT /Btn /T (a) /Rect [100 595 200 610] >>", "<< /Type /Annot /Subtype /Link /Rect [0 0 600 800] /A << /S /URI /URI (https://a.eu) >> >>", elem("Figure", "<< /Type /OBJR /Obj 12 0 R >> << /Type /OBJR /Obj 13 0 R >>")},
			"P(Uno.→https://a.eu) Form[100 595 200 610]",
		},
		{"una figura por partes", uno + marca(1, foto(50, 500, 100, 100)) + marca(2, foto(150, 500, 100, 50)+r(480, "Pie")), "", []string{elem("Document", "11 0 R 12 0 R"), elem("P", "0"), elem("Figure", "1 13 0 R"), elem("Span", "2")}, "P(Uno.) Figure[50 478 250 600]"},
		{"un fondo", foto(0, 0, 600, 800) + uno, "", []string{elem("P", "0")}, "P(Uno.)"},
		{"solo el fondo", marca(0, foto(0, 0, 600, 800)), "", []string{elem("Figure", "0")}, "Figure[0 0 600 800]"},
		{"un párrafo en otro orden", marca(0, r(700, "Uno")) + marca(1, r(500, "Dos")) + marca(2, r(600, "Tres")), "", []string{elem("P", "2 0 1")}, "P(Tres Uno Dos)"},
		{"una palabra partida en dos columnas", marca(0, r(700, "Una pala-")) + marca(1, lineas("F1", 10, 320, 700, 12, "bra y otra")), "", []string{elem("P", "0 1")}, "P(Una palabra y otra)"},
		{"un gráfico sin etiquetar", marca(0, r(780, "Uno.")) + graficoRefluido(), "", []string{elem("P", "0")}, "P(Uno.) Figure[50 400 350 600]"},
		{"lo de otra página", uno, "", []string{elem("Document", "11 0 R 12 0 R 13 0 R"), elem("P", "0"), "<< /Type /StructElem /S /P /P 9 0 R /Pg 4 0 R /K 0 >>", "<< /Type /StructElem /S /TD /P 9 0 R /Pg 4 0 R /K 0 >>"}, "P(Uno.)"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if hay := comoSeRefluye(t, refluEtiquetada(t, c.contenido, c.pagina, c.elementos...), 0); hay != c.quiero {
				t.Errorf("se lee\n%q\ny tenía que ser\n%q", hay, c.quiero)
			}
		})
	}
}

// Los trozos de un renglón de derecha a izquierda se juntan los pinte como los pinte quien
// lo escribió: seguidos, uno a uno hacia la izquierda o letra a letra dentro de cada palabra.
func TestLosTrozosDeDerechaAIzquierda(t *testing.T) {
	// «שלום עולם»: a es la mem final, b la vav, c la lamed, d la shin, e la ayin.
	fuente := []string{
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 97 /LastChar 101 /Widths [600 600 600 600 600] /ToUnicode 10 0 R >>",
		flujoPDF("", []byte("1 begincodespacerange <00> <ff> endcodespacerange 5 beginbfchar <61> <05DD> <62> <05D5> <63> <05DC> <64> <05E9> <65> <05E2> endbfchar")),
	}
	en := func(x, y float64, s string) string { return fmt.Sprintf("BT /F5 10 Tf %g %g Td (%s) Tj ET\n", x, y, s) }
	const saludo = "שלום עולם"
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{"de una vez", en(300, 700, "acbe abcd"), "P(" + saludo + ")"},
		{"palabra a palabra", en(327.5, 700, "abcd") + en(300, 700, "acbe"), "P(" + saludo + ")"},
		{"letra a letra dentro de cada una", en(327.5, 700, "ab") + en(339.5, 700, "c") + en(345.5, 700, "d") + en(300, 700, "a") + en(306, 700, "cb") + en(318, 700, "e"), "P(" + saludo + ")"},
		{"de un color cada palabra", "1 0 0 rg " + en(327.5, 700, "abcd") + "0 g " + en(300, 700, "acbe"), "P(" + saludo + ")"},
		{"una con su sombra", en(327.8, 700, "abcd") + en(327.5, 700, "abcd") + en(300, 700, "acbe"), "P(" + saludo + ")"},
		{"en dos renglones", en(327.5, 700, "abcd") + en(300, 700, "acbe") + en(327.5, 688, "abcd") + en(300, 688, "acbe"), "P(" + saludo + " " + saludo + ")"},
		{"dos celdas lejos, la de la derecha antes", en(427.5, 700, "abcd") + en(400, 700, "acbe") + en(127.5, 700, "abcd"), "P(" + saludo + ") P(שלום)"},
		{"entre lo de la izquierda", lineas("F1", 10, 50, 700, 12, "Hello") + en(127.5, 660, "abcd") + en(100, 660, "acbe"), "P(Hello) P(" + saludo + ")"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if hay := comoSeRefluye(t, hojaDeTexto(t, c.contenido, "", "", fuente...), 0); hay != c.quiero {
				t.Errorf("se lee %q", hay)
			}
		})
	}
}

// Las marcas vocálicas combinantes de derecha a izquierda (niqqud hebreo y harakat árabe)
// conservan su orden detrás de su letra base, tanto si llegan en glifos separados como en
// un solo glifo o con otro color.
func TestRefluirMarcasVocalesRTL(t *testing.T) {
	// Glifos: a=mem final (05DD), b=vav (05D5), c=lamed (05DC), d=shin (05E9),
	// e=holam (05B9, ancho 0), f=qamats (05B8, ancho 0), g=shin-dot (05C1, ancho 0),
	// h=glifo único «שָׁ» (<05E9 05B8 05C1>), i=ligadura árabe con fatha «لَا» (<0644 064E 0627>).
	fuente := []string{
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 97 /LastChar 105 /Widths [600 600 600 600 0 0 0 600 600] /ToUnicode 10 0 R >>",
		flujoPDF("", []byte("1 begincodespacerange <00> <ff> endcodespacerange 9 beginbfchar "+
			"<61> <05DD> <62> <05D5> <63> <05DC> <64> <05E9> <65> <05B9> <66> <05B8> <67> <05C1> "+
			"<68> <05E905B805C1> <69> <0644064E0627> endbfchar")),
	}
	en := func(x, y float64, s string) string { return fmt.Sprintf("BT /F5 10 Tf %g %g Td (%s) Tj ET\n", x, y, s) }
	for _, c := range []struct{ nombre, contenido, quiero string }{
		// Visual de izquierda a derecha: ם, ו+ֹ, ל, ש+ׁ+ָ → lógico NFC: שָׁלוֹם (shin + qamats + shin-dot, lamed, vav + holam, mem final)
		{"hebreo con marcas en glifos separados", en(300, 700, "abecdgf"), "P(שָׁלוֹם)"},
		{"hebreo con marcas en un solo glifo", en(300, 700, "abech"), "P(שָׁלוֹם)"},
		{"marca combinante de otro color con desplazamiento negativo", "0 g " + en(300, 700, "ab") + "1 0 0 rg " + en(308, 700, "e") + "0 g " + en(312, 700, "cd"), "P(שלוֹם)"},
		{"ligadura arabe con vocal", en(300, 700, "i"), "P(لَا)"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			d := hojaDeTexto(t, c.contenido, "", "", fuente...)
			if hay := comoSeRefluye(t, d, 0); hay != c.quiero {
				t.Errorf("refluido: se lee %q (%x), quería %q (%x)", hay, []rune(hay), c.quiero, []rune(c.quiero))
			}
		})
	}
}

// Los escaneos reconocidos (3 Tr con ligera variación de alto/margen), los escaneos solo con
// pie de página y las páginas giradas en dos columnas se leen en orden correcto.
func TestRefluirEscaneoYHojaGirada(t *testing.T) {
	t.Run("escaneo con capa OCR de altura irregular", func(t *testing.T) {
		contenido := "q 600 0 0 800 0 0 cm /Im Do Q\n" +
			"BT 3 Tr /F1 11 Tf 50 700 Td (Primera linea del contrato de arrendamiento firmado hoy) Tj ET\n" +
			"BT 3 Tr /F1 9.5 Tf 52 686 Td (entre las dos partes comparecientes en este acto solemne de) Tj ET\n" +
			"BT 3 Tr /F1 10.5 Tf 49 672 Td (acuerdo con todas las clausulas redactadas por ambos.) Tj ET\n"
		hay := comoSeRefluye(t, hojaDeTexto(t, contenido, "/XObject << /Im 9 0 R >>", "", unPixel()), 0)
		quiero := "P(Primera linea del contrato de arrendamiento firmado hoy entre las dos partes comparecientes en este acto solemne de acuerdo con todas las clausulas redactadas por ambos.)"
		if hay != quiero {
			t.Errorf("el párrafo OCR se partió:\n%s", hay)
		}
	})
	t.Run("escaneo con solo numeracion al pie conserva la imagen", func(t *testing.T) {
		contenido := "q 600 0 0 800 0 0 cm /Im Do Q\n" + lineas("F1", 10, 290, 30, 12, "1")
		hay := comoSeRefluye(t, hojaDeTexto(t, contenido, "/XObject << /Im 9 0 R >>", "", unPixel()), 0)
		if !strings.Contains(hay, "Figure[") {
			t.Errorf("se perdió la imagen del escaneo:\n%s", hay)
		}
	})
	t.Run("hoja girada 90 con dos columnas pintadas al reves", func(t *testing.T) {
		// Con /Rotate 90, y=50..300 es la columna izquierda y y=400..650 la derecha;
		// el generador pinta primero la columna derecha y luego la izquierda.
		contenido := "BT /F1 10 Tf " +
			"0 1 -1 0 100 400 Tm (Derecha uno.) Tj " +
			"0 1 -1 0 116 400 Tm (Derecha dos.) Tj " +
			"0 1 -1 0 100 50 Tm (Izquierda uno.) Tj " +
			"0 1 -1 0 116 50 Tm (Izquierda dos.) Tj ET\n"
		d := hojaCon(t, "", contenido, "", "/Rotate 90")
		hay := comoSeRefluye(t, d, 0)
		iIzq, iDer := strings.Index(hay, "Izquierda uno"), strings.Index(hay, "Derecha uno")
		if iIzq < 0 || iDer < 0 || iIzq > iDer {
			t.Errorf("la hoja girada leyó la columna derecha antes que la izquierda: %s", hay)
		}
	})
}
