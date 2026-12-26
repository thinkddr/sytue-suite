// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"regexp"
	"strings"
	"testing"
)

// celdaDe es una con un texto a 4 puntos de su izquierda y la base a 12 de arriba.
func celdaDe(columna, filas, columnas int, c Caja, texto string) Celda {
	return Celda{Columna: columna, Filas: filas, Columnas: columnas, Caja: c, Piezas: []Pieza{renglon(c[0]+4, c[0]+24, c[1]+12, texto)}}
}

func filasDe(tabla string) (out [][]string) {
	for _, f := range regexp.MustCompile(`(?s)<a:tr .*?</a:tr>`).FindAllString(tabla, -1) {
		out = append(out, regexp.MustCompile(`(?s)<a:tc[ >].*?</a:tc>`).FindAllString(f, -1))
	}
	return out
}

func TestPPTXTabla(t *testing.T) {
	raya := func(color string) Borde { return Borde{Grosor: 1, Color: color} }
	ancha := celdaDe(0, 1, 2, Caja{50, 400, 250, 420}, "Dos columnas")
	ancha.Fondo, ancha.Bordes = "ddeeff", [4]Borde{raya("a00000"), raya("b00000"), raya("c00000"), raya("d00000")}
	alta := celdaDe(2, 2, 1, Caja{250, 400, 350, 440}, "Dos filas")
	tabla := Pieza{Clase: Tabla, Caja: Caja{50, 405, 350, 460}, Anchos: []float64{100, 100, 100}, Filas: []Fila{
		{Alto: 20, Titulo: true, Celdas: []Celda{ancha, alta}},
		{Alto: 20, Celdas: []Celda{celdaDe(0, 1, 1, Caja{50, 420, 150, 440}, "Uno"), celdaDe(1, 1, 1, Caja{150, 420, 250, 440}, "Dos")}},
		{Celdas: []Celda{celdaDe(0, 1, 1, Caja{50, 440, 150, 460}, "Tres"), celdaDe(1, 9, 9, Caja{150, 440, 350, 460}, "Se sale")}},
	}}
	fs := formas(enPartes(t, hojaDe(tabla), Opciones{}), "1")
	if len(fs) != 1 {
		t.Fatalf("%d formas: todo cabe en su celda", len(fs))
	}
	// Empieza donde sus celdas, y la fila que no dice lo que mide se queda con lo que falta.
	lleva(t, fs[0], `<p:xfrm><a:off x="635000" y="5080000"/><a:ext cx="`+emu(310)+`" cy="`+emu(60)+`"/>`, `firstRow="1"`, `<a:gridCol w="1270000"/>`)
	c := filasDe(fs[0])
	if len(c) != 3 || len(c[0]) != 3 || len(c[1]) != 3 || len(c[2]) != 3 {
		t.Fatalf("la cuadrícula no está entera: %v", c)
	}
	for _, x := range []struct {
		fila, columna int
		quiere        []string
	}{
		{0, 0, []string{`<a:tc gridSpan="2">`, "Dos columnas", `<a:lnL w="12700"><a:solidFill><a:srgbClr val="d00000"/>`, `<a:lnR w="0"><a:noFill/>`, `<a:solidFill><a:srgbClr val="ddeeff"/></a:solidFill></a:tcPr>`}},
		{0, 1, []string{`<a:tc hMerge="1">`, `<a:lnL w="0"><a:noFill/>`, `<a:lnR w="12700"><a:solidFill><a:srgbClr val="b00000"/>`}},
		{0, 2, []string{`<a:tc rowSpan="2">`, "Dos filas", `<a:lnL w="12700"><a:solidFill><a:srgbClr val="b00000"/>`}}, // la raya entre dos la llevan las dos
		{1, 0, []string{"Uno", `<a:lnT w="12700"><a:solidFill><a:srgbClr val="c00000"/>`, `marL="50800"`, `marT="` + emu(2.1) + `"`, `anchor="t"`}},
		{1, 2, []string{`<a:tc vMerge="1">`}},
		{2, 1, []string{`<a:tc gridSpan="2">`, "Se sale"}},
	} {
		lleva(t, c[x.fila][x.columna], x.quiere...)
	}
	noLleva(t, c[1][2], "Dos filas")

	// En una sin rayas, la caja de una celda es la de su texto, y la columna sigue más allá.
	estrecha := celdaDe(1, 1, 1, Caja{170, 420, 200, 440}, "Dos")
	estrecha.Piezas[0].Alinear = Derecha
	tabla.Filas[1].Celdas[1] = estrecha
	lleva(t, filasDe(formas(enPartes(t, hojaDe(tabla), Opciones{}), "1")[0])[1][1], `marL="0" marR="`+emu(250-194)+`"`)

	// Si lo de la derecha se ve, la última columna acaba donde está.
	tabla.Filas[0].Celdas[1].Fondo = "eeeeee"
	lleva(t, formas(enPartes(t, hojaDe(tabla), Opciones{}), "1")[0], `<a:ext cx="`+emu(300)+`"`)
}

func TestPPTXDentroDeUnaCelda(t *testing.T) {
	caja := Caja{100, 100, 200, 160}
	con := func(vertical, alinear Alineacion, x0, x1, base float64) *Celda {
		z := renglon(x0, x1, base, "Hola")
		z.Alinear = alinear
		return &Celda{Filas: 1, Columnas: 1, Caja: caja, Vertical: vertical, Piezas: []Pieza{z}}
	}
	margenes := func(l, r, a, b float64, ancla string) string {
		return ` marL="` + emu(l) + `" marR="` + emu(r) + `" marT="` + emu(a) + `" marB="` + emu(b) + `" anchor="` + ancla + `"`
	}
	for _, x := range []struct {
		que    string
		c      *Celda
		quiere string
	}{
		// Con la base en 120, el renglón va de 110,1 a 122,1.
		{"arriba", con(Izquierda, Izquierda, 110, 150, 120), margenes(10, 0, 10.1, 0, "t")},
		{"abajo", con(Derecha, Izquierda, 110, 150, 150), margenes(10, 0, 0, 7.9, "b")},
		{"en medio, un poco más arriba", con(Centro, Izquierda, 110, 150, 120), margenes(10, 0, 0, 37.9-10.1, "ctr")},
		{"en medio, un poco más abajo", con(Centro, Izquierda, 110, 150, 150), margenes(10, 0, 40.1-7.9, 0, "ctr")},
		{"a la derecha", con(Izquierda, Derecha, 150, 190, 120), margenes(0, 10, 10.1, 0, "t")},
		{"centrado, no del todo", con(Izquierda, Centro, 120, 160, 120), margenes(0, 20, 10.1, 0, "t")},
		// Justo de sitio, se corre lo que necesita otra letra: el 6 % y un punto.
		{"justo a la izquierda", con(Izquierda, Izquierda, 110, 200, 120), margenes(10-6.4, 0, 10.1, 0, "t")},
		{"justo a la derecha", con(Izquierda, Derecha, 100, 190, 120), margenes(0, 10-6.4, 10.1, 0, "t")},
		{"justo centrado", con(Izquierda, Centro, 100, 190, 120), margenes(0, 10-6.4, 10.1, 0, "t")},
	} {
		t.Run(x.que, func(t *testing.T) {
			dentro, encima := x.c.repartir()
			if len(dentro) != 1 || len(encima) != 0 {
				t.Fatalf("dentro %d, encima %d", len(dentro), len(encima))
			}
			if _, m := (&diapositiva{k: 1}).dentroDeCelda(x.c, dentro); m != x.quiere {
				t.Errorf("%s\ny es %s", m, x.quiere)
			}
		})
	}

	// Dos párrafos, con el hueco que tenían y el segundo más adentro.
	c := con(Izquierda, Izquierda, 110, 150, 120)
	c.Piezas = append(c.Piezas, renglon(115, 150, 140, "Segundo"))
	b, _ := (&diapositiva{k: 1}).dentroDeCelda(c, c.Piezas)
	lleva(t, b, `<a:spcBef><a:spcPts val="800"/>`, `marL="63500" indent="0"`)

	// En una fila más baja que su letra los renglones se aprietan: si no, crecería.
	c = con(Izquierda, Izquierda, 110, 150, 110)
	c.Caja[3] = 110
	b, m := (&diapositiva{k: 1}).dentroDeCelda(c, c.Piezas)
	lleva(t, b+m, `<a:lnSpc><a:spcPts val="1000"/>`, `marT="0" marB="0"`)
}

func TestPPTXLoQueNoCabeEnLaCeldaVaEncima(t *testing.T) {
	caja := Caja{100, 100, 200, 160}
	girado := renglon(110, 150, 0, "Girado")
	girado.Giro, girado.Caja = 90, Caja{110, 110, 122, 150}
	figura := Pieza{Clase: Figura, Caja: Caja{110, 110, 122, 150}, Imagen: &Imagen{Datos: []byte("x"), Tipo: "png"}}
	largo := renglon(110, 150, 110, "Siete renglones")
	largo.Renglones, largo.Interlineado = 7, 12
	uno := renglon(110, 150, 120, "Uno")
	for _, x := range []struct {
		que            string
		piezas         []Pieza
		dentro, encima int
	}{
		{"cabe", []Pieza{uno, renglon(110, 150, 140, "Debajo")}, 2, 0},
		{"girado", []Pieza{uno, girado}, 1, 1},
		{"una imagen", []Pieza{uno, figura}, 1, 1},
		{"al lado", []Pieza{uno, renglon(160, 190, 121, "Al lado")}, 0, 2},
		{"más ancho", []Pieza{renglon(110, 230, 120, "Ancho")}, 0, 1},
		{"más alto", []Pieza{largo}, 0, 1},
		{"en blanco", []Pieza{renglon(110, 150, 120, " ")}, 0, 0},
	} {
		c := &Celda{Caja: caja, Piezas: x.piezas}
		if d, e := c.repartir(); len(d) != x.dentro || len(e) != x.encima {
			t.Errorf("%s: dentro %d, encima %d", x.que, len(d), len(e))
		}
	}
	tabla := Pieza{Clase: Tabla, Caja: caja, Anchos: []float64{100}, Filas: []Fila{{Alto: 60, Celdas: []Celda{{Filas: 1, Columnas: 1, Caja: caja, Piezas: []Pieza{uno, girado}}}}}}
	fs := formas(enPartes(t, hojaDe(tabla), Opciones{}), "1")
	if len(fs) != 2 || strings.Contains(fs[0], "Girado") || !strings.Contains(fs[1], "Girado") {
		t.Errorf("%d formas", len(fs))
	}
	// La que se escribe en una celda vacía es la letra de la tabla.
	tabla.Filas[0].Celdas[0].Piezas = nil
	tabla.Filas = append(tabla.Filas, Fila{Alto: 60, Celdas: []Celda{{Filas: 1, Columnas: 1, Caja: Caja{100, 160, 200, 220}, Piezas: []Pieza{renglon(110, 150, 180, "x")}}}})
	lleva(t, filasDe(formas(enPartes(t, hojaDe(tabla), Opciones{}), "1")[0])[0][0], `<a:endParaRPr sz="1000"/>`)
}
