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

// separado es lo que se lee del espaciado del único texto de una hoja.
func separado(t *testing.T, d *PDFDoc) string {
	t.Helper()
	b := unTexto(t, d)
	return fmt.Sprintf("renglones %.4g, párrafos %.4g, letras %.4g, palabras %.4g, ancho %.4g",
		b.Interlineado, b.EntreParrafos, b.EntreLetras, b.EntrePalabras, b.AnchoLetra)
}

// bases son las líneas base de lo que se pinta, de arriba abajo.
func bases(t *testing.T, d *PDFDoc) string {
	t.Helper()
	rs := renglonesPintados(t, d, 0)
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = fmt.Sprintf("%.4g", math.Round(r.b*100)/100)
	}
	return strings.Join(out, " ")
}

func TestComoVaSeparadoUnTexto(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ nombre, contenido, quiere string }{
		{"sin nada", lineas("F1", 12, 50, 700, 15, "Uno dos tres", "cuatro cinco"), "renglones 15, párrafos 0, letras 0, palabras 0, ancho 0"},
		{"con sus operadores", "BT /F1 10 Tf 2 Tc 3 Tw 80 Tz 50 700 Td (Uno dos tres) Tj ET", "renglones 12, párrafos 0, letras 1.6, palabras 2.4, ancho 80"},
		{"con el TJ", "BT /F1 10 Tf 50 700 Td [(U) -100 (n) -100 (o) -100 ( ) -100 (d) -100 (o) -100 (s) -100 (t)] TJ ET", "renglones 12, párrafos 0, letras 1, palabras 0, ancho 0"},
		{"los huecos no se saben", "BT /F1 10 Tf 50 700 Td [(Uno) -500 (dos) -500 (tres)] TJ ET", "renglones 12, párrafos 0, letras 0, palabras 0, ancho 0"},
		{"el ajuste entre pares no es espaciado", "BT /F1 10 Tf 50 700 Td [(A) 80 (V) 80 (entana)] TJ ET", "renglones 12, párrafos 0, letras 0, palabras 0, ancho 0"},
		{"con dos letras no se sabe", "BT /F1 10 Tf 50 700 Td [(A) 80 (V)] TJ ET", "renglones 12, párrafos 0, letras 0, palabras 0, ancho 0"},
		{"casi nada no es nada", "BT /F1 10 Tf 0.1 Tw 50 700 Td (Uno dos tres) Tj ET", "renglones 12, párrafos 0, letras 0, palabras 0, ancho 0"},
		{"los espacios no son letras", "BT /F1 10 Tf 50 700 Td [(a ) -300 (b ) -300 (c ) -300 (d ) -300 (e)] TJ ET", "renglones 12, párrafos 0, letras 0, palabras 3, ancho 0"},
		{"ni lo que hay delante de ellos", "BT /F1 10 Tf 50 700 Td [(a) -300 ( b) -300 ( c) -300 ( d) -300 ( e)] TJ ET", "renglones 12, párrafos 0, letras 0, palabras 0, ancho 0"},
		{"apuntado por otro, los párrafos", renglonesMarcados(1, 12, 22), "renglones 12, párrafos 10, letras 0, palabras 0, ancho 0"},
		{"apuntado por otro, casi seguidos", renglonesMarcados(1, 12, 12.4), "renglones 12, párrafos 0, letras 0, palabras 0, ancho 0"},
		{"apuntado por otro, solo un párrafo", renglonesMarcados(1, 12), "renglones 12, párrafos 0, letras 0, palabras 0, ancho 0"},
		{"apuntado por otro, solo párrafos", renglonesMarcados(0, 20, 20), "renglones 20, párrafos 0, letras 0, palabras 0, ancho 0"},
		{"apuntado sin sentido", "/SytueTexto << /Alinear /izquierda /Bloque 1 /Renglon 0 /Entre 5000 /Parrafos -2 >> BDC BT /F1 10 Tf 50 700 Td (Uno) Tj ET EMC", "renglones 12, párrafos 0, letras 0, palabras 0, ancho 0"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			if hay := separado(t, hojaDeTexto(t, c.contenido, "", "")); hay != c.quiere {
				t.Errorf("hay %s\ny no %s", hay, c.quiere)
			}
		})
	}
}

// renglonesMarcados son los renglones de un bloque que se numeró sin decir cómo va separado: los que siguen
// en el mismo párrafo hasta ese y, desde él, cada uno el suyo.
func renglonesMarcados(suaves int, baja ...float64) string {
	var b strings.Builder
	y := 700.0
	for i := range len(baja) + 1 {
		if i > 0 {
			y -= baja[i-1]
		}
		sigue := ""
		if i < len(baja) {
			sigue = fmt.Sprintf("/Sigue %d", map[bool]salto{true: saltoSuave, false: saltoDuro}[i < suaves])
		}
		fmt.Fprintf(&b, "/SytueTexto << /Alinear /izquierda /Bloque 1 /Renglon %d %s >> BDC BT /F1 10 Tf 50 %g Td (Un renglon) Tj ET EMC\n", i, sigue, y)
	}
	return b.String()
}

// Lo que se separa se vuelve a leer igual, y volviendo a lo de antes, el texto queda como estaba.
func TestSepararUnTexto(t *testing.T) {
	t.Parallel()
	parrafos := lineas("F1", 10, 50, 700, 12, "Este primer parrafo llega hasta aqui y sigue mas", "debajo de lo de antes hasta que", "desaparece. Se acaba.", "Y este otro parrafo tambien llega hasta aqui", "con sorprendente tranquilidad.")
	for _, c := range []struct {
		nombre, contenido string
		como              EspaciadoDeTexto
		quiere, bases     string
	}{
		{"los renglones", parrafos, EspaciadoDeTexto{Renglones: 2}, "renglones 20, párrafos 0, letras 0, palabras 0, ancho 0", "700 680 660 640 620"},
		{"mucho", parrafos, EspaciadoDeTexto{Renglones: 5}, "renglones 50, párrafos 0, letras 0, palabras 0, ancho 0", "700 650 600 550 500"},
		{"los párrafos", parrafos, EspaciadoDeTexto{Parrafos: new(30.0)}, "renglones 12, párrafos 30, letras 0, palabras 0, ancho 0", "700 688 646 604 562"},
		{"los dos", parrafos, EspaciadoDeTexto{Renglones: 1, Parrafos: new(5.0)}, "renglones 10, párrafos 5, letras 0, palabras 0, ancho 0", "700 690 675 660 645"},
		{"las letras", "BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj ET", EspaciadoDeTexto{Letras: new(4.0)}, "renglones 12, párrafos 0, letras 4, palabras 0, ancho 0", "700"},
		{"las palabras", "BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj ET", EspaciadoDeTexto{Palabras: new(60.0)}, "renglones 12, párrafos 0, letras 0, palabras 60, ancho 0", "700"},
		{"el ancho", "BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj ET", EspaciadoDeTexto{AnchoDeLetra: 150}, "renglones 12, párrafos 0, letras 0, palabras 0, ancho 150", "700"},
		{"todo", "BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj ET", EspaciadoDeTexto{Letras: new(-0.5), Palabras: new(2.0), AnchoDeLetra: 80}, "renglones 12, párrafos 0, letras -0.5, palabras 2, ancho 80", "700"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaDeTexto(t, c.contenido, "", "")
			texto, antes := unTexto(t, d).Texto, separado(t, d)
			otro := cambiadoTexto(t, d, 0, CambioDeTextoPuesto{EspaciadoDeTexto: c.como})
			if hay := separado(t, otro); hay != c.quiere {
				t.Errorf("queda %s\ny no %s", hay, c.quiere)
			}
			if hay := bases(t, otro); hay != c.bases {
				t.Errorf("los renglones van a %s y no a %s", hay, c.bases)
			}
			if hay := unTexto(t, otro).Texto; hay != texto {
				t.Errorf("dice %q", hay)
			}
			vuelta := cambiadoTexto(t, otro, 0, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{
				Renglones: 1.2, Parrafos: new(0.0), Letras: new(0.0), Palabras: new(0.0), AnchoDeLetra: 100,
			}})
			if hay := separado(t, vuelta); hay != antes {
				t.Errorf("al volver queda %s\ny no %s", hay, antes)
			}
			igualALaVista(t, "al volver", d, vuelta)
		})
	}
}

// Lo que ya está separado sigue así al escribir en él, al crecer y al cambiar de letra.
func TestLoSeparadoSigueSeparado(t *testing.T) {
	t.Parallel()
	const dos = "Uno dos"
	conTJ := "BT /F1 10 Tf 50 700 Td [(U) -100 (n) -100 (o) -100 ( ) -100 (d) -100 (o) -100 (s)] TJ ET"
	conTc := "BT /F1 10 Tf 1 Tc 5 Tw 50 700 Td (Uno dos) Tj ET"
	justas := lineas("F1", 10, 50, 700, 12, "Un texto justificado de los que llegan al", "borde por los dos lados, y que se acaba", "en este otro.")
	for _, c := range []struct {
		nombre, contenido string
		antes, c          CambioDeTextoPuesto
		quiere            string
	}{
		{"al escribir, con el TJ", conTJ, CambioDeTextoPuesto{}, CambioDeTextoPuesto{Texto: new("Uno dos tres")}, "renglones 12, párrafos 0, letras 1, palabras 0, ancho 0"},
		{"al escribir, con Tc y Tw", conTc, CambioDeTextoPuesto{}, CambioDeTextoPuesto{Texto: new("Uno dos tres cuatro")}, "renglones 12, párrafos 0, letras 1, palabras 5, ancho 0"},
		{"más grande", conTJ, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Renglones: 1.5, Palabras: new(3.0)}}, CambioDeTextoPuesto{Tamano: 20}, "renglones 30, párrafos 0, letras 2, palabras 6, ancho 0"},
		{"en negrita", conTc, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{AnchoDeLetra: 90}}, CambioDeTextoPuesto{Negrita: new(true)}, "renglones 12, párrafos 0, letras 1, palabras 5, ancho 90"},
		{"y otro ancho", conTJ, CambioDeTextoPuesto{}, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{AnchoDeLetra: 200}}, "renglones 12, párrafos 0, letras 1, palabras 0, ancho 200"},
		{"justificado", justas, CambioDeTextoPuesto{Alinear: justificado, EspaciadoDeTexto: EspaciadoDeTexto{Palabras: new(2.0)}}, CambioDeTextoPuesto{Alinear: alinearIzquierda}, "renglones 12, párrafos 0, letras 0, palabras 2, ancho 0"},
		{"justificado y escrito", justas, CambioDeTextoPuesto{Alinear: justificado, EspaciadoDeTexto: EspaciadoDeTexto{Palabras: new(2.0)}}, CambioDeTextoPuesto{Texto: new("Un texto justificado de los que llegan al borde por los dos lados, y que no se acaba ni en este otro.")}, "renglones 12, párrafos 0, letras 0, palabras 2, ancho 0"},
		{"justificado, solo una parte", justas, CambioDeTextoPuesto{Alinear: justificado}, CambioDeTextoPuesto{Desde: 0, Hasta: 9, EspaciadoDeTexto: EspaciadoDeTexto{Palabras: new(4.0)}}, "renglones 12, párrafos 0, letras 0, palabras 0, ancho 0"},
		{"más grande, en varios renglones", justas, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Renglones: 2, Parrafos: new(5.0), Palabras: new(1.0)}}, CambioDeTextoPuesto{Tamano: 20}, "renglones 40, párrafos 10, letras 0, palabras 2, ancho 0"},
		{"separado y escrito a la vez", conTc, CambioDeTextoPuesto{}, CambioDeTextoPuesto{Texto: new("Uno dos tres cuatro cinco"), EspaciadoDeTexto: EspaciadoDeTexto{Palabras: new(2.0)}}, "renglones 12, párrafos 0, letras 1, palabras 2, ancho 0"},
		{"separada una parte y escrito el resto", conTc, CambioDeTextoPuesto{}, CambioDeTextoPuesto{Texto: new("Uno dos tres cuatro cinco"), Desde: 0, Hasta: 5, EspaciadoDeTexto: EspaciadoDeTexto{Palabras: new(2.0)}}, "renglones 12, párrafos 0, letras 1, palabras 5, ancho 0"},
		{"con dos letras", "BT /F1 10 Tf 50 700 Td [(U) -100 (n) -100 (o) -100 ( ) -100 (d) -100 (o) -100 (s) -100 ( ) -100 (y) -100 ( )] TJ /F2 10 Tf [(o) -200 (c) -200 (h) -200 (o)] TJ ET", CambioDeTextoPuesto{}, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Palabras: new(2.0), AnchoDeLetra: 50}}, "renglones 12, párrafos 0, letras 1, palabras 2, ancho 50"},
		{"solo movido", conTJ, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Renglones: 3}}, CambioDeTextoPuesto{Mover: [2]float64{10, 10}}, "renglones 30, párrafos 0, letras 1, palabras 0, ancho 0"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaDeTexto(t, c.contenido, "", "")
			if c.antes.recompone() {
				d = cambiadoTexto(t, d, 0, c.antes)
			}
			d = cambiadoTexto(t, d, 0, c.c)
			if hay := separado(t, d); hay != c.quiere {
				t.Errorf("queda %s\ny no %s", hay, c.quiere)
			}
			if hay := unTexto(t, d).Texto; !strings.HasPrefix(hay, dos) && c.contenido != justas {
				t.Errorf("dice %q", hay)
			}
		})
	}
}

// Los espacios que son un hueco también se separan, crecen con las letras y no se vuelven letras; y
// lo que se escribe va tan separado como lo demás, aunque lo separe el TJ.
func TestSepararLosHuecos(t *testing.T) {
	t.Parallel()
	const conHuecos = "BT /F1 12 Tf 50 700 Td [(Uno) -300 (dos) -300 (tres)] TJ ET"
	letras := anchoDe(t, "Uno") + anchoDe(t, "dos") + anchoDe(t, "tres")
	for _, c := range []struct {
		nombre string
		c      CambioDeTextoPuesto
		quiere float64
	}{
		{"como estaba", CambioDeTextoPuesto{Color: "#ff0000"}, letras + 2*3.6},
		{"más", CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Palabras: new(10.0)}}, letras + 2*13.6},
		{"el doble de anchos", CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{AnchoDeLetra: 200}}, 2 * (letras + 2*3.6)},
	} {
		d := cambiadoTexto(t, hojaDeTexto(t, conHuecos, "", ""), 0, c.c)
		if r := renglonesPintados(t, d, 0)[0]; math.Abs(r.hasta-r.a-c.quiere) > 0.05 {
			t.Errorf("%s, mide %.3f y no %.3f", c.nombre, r.hasta-r.a, c.quiere)
		}
		if b := unTexto(t, d); c.c.Palabras != nil {
			// Al volver a escribir se separa igual.
			escrito := cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Texto: new(b.Texto + " y")})
			r := renglonesPintados(t, escrito, 0)[0]
			if quiere := c.quiere + 13.6 + anchoDe(t, "y"); math.Abs(r.hasta-r.a-quiere) > 0.05 {
				t.Errorf("al escribir mide %.3f y no %.3f", r.hasta-r.a, quiere)
			}
			// Y lo que se puso de más no era suyo.
			d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Palabras: new(0.0)}})
			if r := renglonesPintados(t, d, 0)[0]; math.Abs(r.hasta-r.a-letras-2*3.6) > 0.05 {
				t.Errorf("al quitarlo mide %.3f", r.hasta-r.a)
			}
		}
	}
	conTJ := func(s string) *PDFDoc {
		var b strings.Builder
		for _, r := range s {
			fmt.Fprintf(&b, "(%c) -100 ", r)
		}
		return hojaDeTexto(t, "BT /F1 10 Tf 50 700 Td ["+b.String()+"] TJ ET", "", "")
	}
	igualALaVista(t, "lo escrito", conTJ("Uno dos tres"), cambiadoTexto(t, conTJ("Uno dos"), 0, CambioDeTextoPuesto{Texto: new("Uno dos tres")}))
}

// Partir un texto, o enlazarlo con otro y soltarlo, no cambia cómo va separado.
func TestLoSeparadoAlPartirYEnlazar(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, lineas("F1", 10, 50, 700, 12, "Un texto con dos", "Parrafos.")+lineas("F1", 10, 300, 700, 12, "Y otro al lado"), "", "")
	como := EspaciadoDeTexto{Renglones: 4, Palabras: new(1.0)}
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{EspaciadoDeTexto: como})
	junto := unTextoLlamado(t, d, "Un texto")
	enlazado := hecho(t, d, hacerEnlazar, nil, junto.Texto, "Y otro al lado")
	suelto := hecho(t, enlazado, hacerSoltar, nil, "Y otro al lado")
	for que, e := range map[string]*PDFDoc{"enlazado": enlazado, "y suelto": suelto} {
		b := unTextoLlamado(t, e, "Un texto")
		if b.Texto != junto.Texto || b.Interlineado != 40 || b.EntrePalabras != 1 {
			t.Errorf("%s queda %+v", que, b)
		}
		if b := unTextoLlamado(t, e, "Y otro"); b.EntrePalabras != 0 || b.Interlineado != 12 {
			t.Errorf("%s, el otro queda %+v", que, b)
		}
	}
	partido := hecho(t, d, hacerPartir, []int{3}, junto.Texto)
	if b := unTextoLlamado(t, partido, "texto con dos"); b.Interlineado != 40 || b.EntrePalabras != 1 {
		t.Errorf("partido queda %+v", b)
	}
	if b := unTextoLlamado(t, partido, "Un"); b.Interlineado != 40 { // aunque ya no tenga dos renglones
		t.Errorf("lo de delante queda %+v", b)
	}
}

func unTextoLlamado(t *testing.T, d *PDFDoc, empieza string) TextoDePagina {
	t.Helper()
	ts := bloquesDe(t, d)
	k := slices.IndexFunc(ts, func(b TextoDePagina) bool { return strings.HasPrefix(b.Texto, empieza) })
	if k < 0 {
		t.Fatalf("no está %q en %q", empieza, losTextos(ts))
	}
	return ts[k]
}

// Las letras de una parte se pueden separar sin que se muevan las demás.
func TestSepararUnaParte(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, "BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj ET", "", "")
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Desde: 4, Hasta: 7, EspaciadoDeTexto: EspaciadoDeTexto{Letras: new(3.0), AnchoDeLetra: 120}})
	b := unTexto(t, d)
	hay := make([]string, 0, len(b.Tramos))
	for _, x := range b.Tramos {
		hay = append(hay, fmt.Sprintf("%d: %g %g", x.Hasta, x.EntreLetras, x.AnchoLetra))
	}
	if s := strings.Join(hay, ", "); s != "4: 0 0, 8: 3 120, 12: 0 0" || b.EntreLetras != 0 || b.EntrePalabras != 0 {
		t.Errorf("los tramos son %s, y el texto, %+v", s, b)
	}
	r := renglonesPintados(t, d, 0)[0]
	if ancho := r.hasta - r.a; math.Abs(ancho-anchoDe(t, "Uno  tres")*10/12-1.2*anchoDe(t, "dos")*10/12-9) > 0.05 {
		t.Errorf("mide %.3f", ancho)
	}
}

func TestSepararTextosEnlazados(t *testing.T) {
	t.Parallel()
	d := enlazados(t)
	texto := strings.Join(cadenasDe(t, d), " ")
	// En la primera ya no caben más que dos renglones.
	d = cambiadoEnCadena(t, d, 1, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Renglones: 2}})
	if hay := bases(t, d); hay != "700 676 650 636 622 700 684 668 652 750" {
		t.Errorf("van a %s", hay)
	}
	// Y al escribir en otra, sigue así.
	d = cambiadoEnCadena(t, d, 3, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Renglones: 1, Letras: new(1.0), Palabras: new(2.0)}})
	if hay := bases(t, d); hay != "700 676 650 636 622 700 688 676 664 652 750" {
		t.Errorf("van a %s", hay)
	}
	if hay := strings.ReplaceAll(strings.Join(cadenasDe(t, d), " "), "\n", " "); hay != texto {
		t.Errorf("dice %q", hay)
	}
	for i, quiere := range []string{"24 0 0", "14 0 0", "12 1 2"} {
		b := bloquesDe(t, d)[i]
		if hay := fmt.Sprintf("%g %g %g", b.Interlineado, b.EntreLetras, b.EntrePalabras); hay != quiere {
			t.Errorf("el %d va a %s", i, hay)
		}
	}
}

// Los párrafos de uno enlazado se separan donde empiezan, y no en cada renglón.
func TestSepararLosParrafosEnlazados(t *testing.T) {
	t.Parallel()
	d := cambiadoEnCadena(t, enlazados(t), 3, CambioDeTextoPuesto{Texto: new("la tercera.\nOtro parrafo que es largo, de tres renglones, el ultimo.")})
	antes := bases(t, d)
	d = cambiadoEnCadena(t, d, 3, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Parrafos: new(7.0)}})
	if hay := antes + " | " + bases(t, d); hay != "700 686 672 650 636 622 700 684 668 750 | 700 686 672 650 636 622 700 677 661 750" {
		t.Errorf("van a %s", hay)
	}
	k := slices.IndexFunc(bloquesDe(t, d), func(b TextoDePagina) bool { return b.Lugar == 3 })
	if b := bloquesDe(t, d)[k]; b.EntreParrafos != 7 || math.Abs(b.Interlineado-16) > 0.001 {
		t.Errorf("queda %+v", b)
	}
}

// Lo que se escribe en uno enlazado va tan separado como lo que ya había, y con un solo renglón no se
// olvida lo que se le puso.
func TestEscribirEnEnlazadosSeparados(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, "BT /F1 10 Tf 5 Tw 50 700 Td [(U) -100 (n) -100 (o) -100 ( ) -100 (d) -100 (o) -100 (s)] TJ ET\n"+
		"BT /F1 10 Tf 5 Tw 300 700 Td [(y) -100 ( ) -100 (l) -100 (u) -100 (e) -100 (g) -100 (o)] TJ ET", "", "")
	d = hecho(t, d, hacerEnlazar, nil, "Uno dos", "y luego")
	d = cambiadoEnCadena(t, d, 2, CambioDeTextoPuesto{Texto: new("y luego mucho mas de lo que ya habia"), EspaciadoDeTexto: EspaciadoDeTexto{Renglones: 3}})
	b := unTextoLlamado(t, d, "y luego")
	if hay := fmt.Sprintf("%.4g %g %g", b.Interlineado, b.EntreLetras, b.EntrePalabras); hay != "30 1 5" {
		t.Errorf("va a %s", hay)
	}
}

// Una marca que va encima de su letra sigue encima, por mucho que se separen.
func TestSepararLetrasConAcentosSueltos(t *testing.T) {
	t.Parallel()
	lejos := func(d *PDFDoc) string {
		var out []string
		for _, r := range renglonesPintados(t, d, 0) {
			x := 0.0
			for i, l := range r.letras {
				if l.pegada {
					out = append(out, fmt.Sprintf("%.1f", x))
				}
				if x += l.ancho + l.tras; i+1 < len(r.letras) && !r.letras[i+1].pegada {
					x = 0
				}
			}
		}
		return strings.Join(out, " ")
	}
	d := hojaDeTexto(t, "BT /F1 12 Tf 50 700 Td [(na\\250) 305 (ive)] TJ ET BT /F1 12 Tf 50 600 Td [(Fran) (c) 416 (\\270) 84 (ais)] TJ ET", "", "")
	antes := lejos(d)
	for i := range 2 {
		d = cambiadoTexto(t, d, i, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Letras: new(4.0)}})
	}
	if hay := lejos(d); hay != antes || antes == "" {
		t.Errorf("van a %q de su letra, y no a %q", hay, antes)
	}
	for _, b := range bloquesDe(t, d) {
		if b.EntreLetras != 4 || b.Texto != "naïve" && b.Texto != "Français" {
			t.Errorf("queda %+v", b)
		}
	}
}

func TestPonerUnTextoSeparado(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, "BT /F1 10 Tf 50 100 Td (Lo que habia) Tj ET", "", "")
	out, err := PonerTextoPDF(d, TextoNuevo{
		Rect: [4]float64{50, 600, 300, 720}, Texto: "Un titulo\ncon dos renglones", Tamano: 20,
		EspaciadoDeTexto: EspaciadoDeTexto{Renglones: 1.5, Parrafos: new(10.0), Letras: new(2.0), Palabras: new(5.0), AnchoDeLetra: 80},
	})
	if err != nil {
		t.Fatal(err)
	}
	ts := bloquesDe(t, reabrir(t, out))
	if len(ts) != 2 {
		t.Fatalf("hay %q", losTextos(ts))
	}
	b := ts[1]
	if b.Interlineado != 30 || b.EntreParrafos != 10 || b.EntreLetras != 2 || b.EntrePalabras != 5 || b.AnchoLetra != 80 {
		t.Errorf("queda %+v", b)
	}
}

func TestLosEspaciadosQueNoValen(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, "BT /F1 10 Tf 50 700 Td (Uno dos) Tj ET", "", "")
	ids := []string{unTexto(t, d).ID}
	for _, s := range []EspaciadoDeTexto{
		{Renglones: 0.4},
		{Renglones: 11},
		{Renglones: math.NaN()},
		{Parrafos: new(-1.0)},
		{Parrafos: new(1001.0)},
		{Letras: new(-201.0)},
		{Letras: new(201.0)},
		{Palabras: new(-201.0)},
		{Palabras: new(math.Inf(1))},
		{AnchoDeLetra: 9},
		{AnchoDeLetra: 501},
		{AnchoDeLetra: -100},
	} {
		if _, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{IDs: ids, EspaciadoDeTexto: s}); err == nil {
			t.Errorf("se cambia con %+v", s)
		}
		if _, err := PonerTextoPDF(d, TextoNuevo{Texto: "a", Tamano: 10, EspaciadoDeTexto: s}); err == nil {
			t.Errorf("se pone con %+v", s)
		}
	}
	// Ni las letras se montan ni las palabras se juntan.
	junto := cambiadoTexto(t, d, 0, CambioDeTextoPuesto{EspaciadoDeTexto: EspaciadoDeTexto{Letras: new(-200.0), Palabras: new(-200.0)}})
	if hay := separado(t, junto); hay != "renglones 12, párrafos 0, letras -2, palabras 0.22, ancho 0" || unTexto(t, junto).Texto != "Uno dos" {
		t.Errorf("queda %s, y dice %q", hay, unTexto(t, junto).Texto)
	}
}
