// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// colocada es una página de 600 por 800 puesta en una columna de ese ancho, con la letra de
// ese tamaño.
func colocada(bs []motor.BloqueRefluido, ancho, letra float32, rtl bool) ([]*pieza, float32) {
	pag := Pagina{Numero: 1, Ancho: 600, Alto: 800, Caja: Rect{0, 0, 600, 800}}
	q := maqueta{m: &medidor{}, cuerpo: letra * cuerpoColumna, numero: 1, alReves: rtl, deLaHoja: func(c [4]float64) CajaSVG { return RectEnSVG(pag, c) }}
	return q.pagina(&motor.PaginaRefluida{RTL: rtl, Bloques: bs}, ancho, "")
}

// comoSeVen son los renglones de una pieza, cada uno con sus trazos de izquierda a derecha.
func comoSeVen(z *pieza) (out []string) {
	for _, r := range z.renglones {
		trazos := slices.Clone(r.trazos)
		slices.SortFunc(trazos, func(a, b trazo) int { return int(a.x*8) - int(b.x*8) })
		var s []string
		for _, x := range trazos {
			s = append(s, string(z.texto.runas[x.desde:x.hasta]))
		}
		out = append(out, strings.Join(s, "|"))
	}
	return out
}

const (
	enLatin  = "Las palabras de este párrafo caben unas detrás de otras hasta el borde. "
	enArabe  = "يوضح هذا القسم أهمية دراسة الجغرافيا في العالم اليوم. "
	enHebreo = "הטקסט הזה נקרא מימין לשמאל ולא להפך. "
	enChino  = "这一段文字没有空格，可以在任何两个字之间换行。"
)

// Ningún renglón se sale de la columna ni se pierde nada, con cualquier letra, ancho y escritura.
func TestLosRenglonesCabenYNoPierdenNada(t *testing.T) {
	largo := func(s string) string { return strings.Repeat(s, 6) }
	textos := map[string]string{
		"latín": largo(enLatin), "árabe": largo(enArabe), "hebreo": largo(enHebreo), "chino": largo(enChino),
		"mezcla":        largo(enLatin + enArabe + "12/7/2026 " + enHebreo),
		"una palabra":   strings.Repeat("electroencefalografista", 9),
		"con acentos":   strings.Repeat("e\u0301", 200),
		"con saltos":    "uno\ndos\n\ncuatro " + enLatin,
		"con blancos":   "  delante   en   medio   y detrás   ",
		"sin nada":      " ",
		"una dirección": "https://ejemplo.eu/" + strings.Repeat("carpeta/", 30),
	}
	sinBlancos := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				return -1
			}
			return r
		}, s)
	}
	for nombre, s := range textos {
		for _, ancho := range []float32{280, 576, 900} {
			for _, letra := range []float32{0.5, 1, 4} {
				for _, rtl := range []bool{false, true} {
					caso := fmt.Sprintf("%s a %v con letra %v, rtl %v", nombre, ancho, letra, rtl)
					zs, alto := colocada([]motor.BloqueRefluido{{Tipo: "P", Trozos: trozos(s)}}, ancho, letra, rtl)
					if len(zs) != 1 || alto != zs[0].alto || alto != float32(len(zs[0].renglones))*zs[0].linea {
						t.Fatalf("%s: %d piezas, %v de alto", caso, len(zs), alto)
					}
					leido := ""
					for i, r := range zs[0].renglones {
						leido += string(zs[0].texto.runas[r.desde:r.hasta])
						for _, x := range r.trazos {
							if x.x < -1 || x.x+x.ancho > ancho+1 {
								t.Fatalf("%s: el renglón %d va de %v a %v", caso, i, x.x, x.x+x.ancho)
							}
						}
						if r.y != float32(i)*zs[0].linea {
							t.Fatalf("%s: el renglón %d está en %v", caso, i, r.y)
						}
						if r.desde < r.hasta && unicode.Is(unicode.Mn, zs[0].texto.runas[r.desde]) {
							t.Fatalf("%s: el renglón %d empieza por un acento suelto", caso, i)
						}
					}
					if sinBlancos(leido) != sinBlancos(s) {
						t.Fatalf("%s: se lee %q", caso, leido)
					}
				}
			}
		}
	}
}

// Los renglones van llenos: la palabra siguiente no cabía.
func TestLosRenglonesVanLlenos(t *testing.T) {
	zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "P", Trozos: trozos(strings.Repeat(enLatin, 5))}}, 400, 1, false)
	m := &medidor{}
	z := zs[0]
	for i, r := range z.renglones[:len(z.renglones)-1] {
		siguiente := strings.Fields(string(z.texto.runas[z.renglones[i+1].desde:]))[0]
		if w := m.de(z.texto, r.desde, r.hasta, z.tam) + m.em(" "+siguiente, letraDeTrozo{}.cara())*z.tam; w < 399 {
			t.Errorf("en el renglón %d cabía %q: llegaba a %v", i, siguiente, w)
		}
	}
	zs, _ = colocada([]motor.BloqueRefluido{{Tipo: "P", Trozos: trozos(strings.Repeat("a", 200))}}, 400, 1, false)
	for i, r := range zs[0].renglones[:len(zs[0].renglones)-1] {
		if w := r.trazos[0].ancho; w < 385 {
			t.Errorf("una palabra que no cabe se corta en %v (renglón %d)", w, i)
		}
	}
}

// Cada trozo con su letra y en su sitio, y lo que se lee al revés, al revés.
func TestElOrdenDeLosTrazos(t *testing.T) {
	n := func(s string) motor.TrozoRefluido { return motor.TrozoRefluido{Texto: s, Negrita: true} }
	c := func(s string) motor.TrozoRefluido { return motor.TrozoRefluido{Texto: s} }
	for _, x := range []struct {
		que    string
		trozos []motor.TrozoRefluido
		rtl    bool
		quiere string
	}{
		{"latín con negrita", []motor.TrozoRefluido{c("uno "), n("dos"), c(" tres")}, false, "uno |dos| tres"},
		{"árabe con negrita", []motor.TrozoRefluido{c("هذا "), n("نص"), c(" عربي")}, true, " عربي|نص|هذا "},
		{"árabe entre latín", []motor.TrozoRefluido{c("la palabra هذا نص y sigue")}, false, "la palabra |هذا نص| y sigue"},
		{"latín entre árabe", []motor.TrozoRefluido{c("هذا PDF نص")}, true, " نص|PDF|هذا "},
		{"un número entre árabe", []motor.TrozoRefluido{c("هذا 1997 نص")}, true, " نص|1997|هذا "},
		{"árabe con un número, entre latín", []motor.TrozoRefluido{c("en هذا 1997 نص y sigue")}, false, "en | نص|1997|هذا | y sigue"},
		{"un párrafo en latín de una página árabe", []motor.TrozoRefluido{c("solo latín")}, true, "solo latín"},
		{"un párrafo árabe de una página en latín", []motor.TrozoRefluido{c("هذا PDF نص")}, false, " نص|PDF|هذا "},
		{"uno árabe que empieza por un número", []motor.TrozoRefluido{c("1997 هذا نص")}, false, " هذا نص|1997"},
		{"un número y más texto tras el árabe", []motor.TrozoRefluido{c("en هذا 1997 o 2026 y sigue")}, false, "en |1997|هذا | o 2026 y sigue"},
		{"árabe, latín y árabe entre latín", []motor.TrozoRefluido{c("la هذا y نص z")}, false, "la |هذا| y |نص| z"},
		{"latín con negrita entre árabe", []motor.TrozoRefluido{c("هذا uno "), n("dos"), c(" نص")}, true, " نص|uno |dos|هذا "},
		{"uno de una página árabe que empieza en latín", []motor.TrozoRefluido{c("PDF هذا نص")}, true, " هذا نص|PDF"},
		{"signos que no se ven", []motor.TrozoRefluido{c("uno\x07dos\u2028tres\tcuatro")}, false, "uno dos tres cuatro"},
		{"árabe con sus signos", []motor.TrozoRefluido{c("هَذا، (نص).")}, true, ").|نص|، (|هَذا"},
		{"una fecha tras el árabe", []motor.TrozoRefluido{c("en هذا 12/7/2026 y sigue")}, false, "en |12/7/2026|هذا | y sigue"},
	} {
		zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "P", Trozos: x.trozos}}, 500, 1, x.rtl)
		if got := comoSeVen(zs[0]); len(got) != 1 || got[0] != x.quiere {
			t.Errorf("%s: se ve %q", x.que, got)
		}
		// Lo que se lee de derecha a izquierda empieza en el borde derecho.
		ultimo := slices.MaxFunc(zs[0].renglones[0].trazos, func(a, b trazo) int { return int(a.x - b.x) })
		if pegado := ultimo.x+ultimo.ancho > 499; pegado != zs[0].alReves {
			t.Errorf("%s: acaba en %v", x.que, ultimo.x+ultimo.ancho)
		}
	}
	// Sin ninguna letra va hacia donde vaya la página.
	for _, rtl := range []bool{false, true} {
		if zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "P", Trozos: trozos("12/7/2026")}}, 500, 1, rtl); zs[0].alReves != rtl {
			t.Errorf("rtl %v: una fecha va al otro lado", rtl)
		}
	}
}

// Cada trozo va con su cara y su tamaño, y los que son iguales, con el mismo enlace, van juntos.
func TestLaLetraDeCadaTrozo(t *testing.T) {
	for _, x := range []struct {
		tipo string
		z    motor.TrozoRefluido
		cara fyne.Resource
		tam  float32
	}{
		{"P", motor.TrozoRefluido{}, tema.Regular, 1},
		{"P", motor.TrozoRefluido{Negrita: true}, tema.Negra, 1},
		{"P", motor.TrozoRefluido{Cursiva: true}, tema.Cursiva, 1},
		{"P", motor.TrozoRefluido{Negrita: true, Cursiva: true}, tema.NegraCursiva, 1},
		{"P", motor.TrozoRefluido{AnchoFijo: true}, tema.Mono, letraFija},
		{"P", motor.TrozoRefluido{Sube: 1}, tema.Regular, letraDeNota},
		{"P", motor.TrozoRefluido{Sube: -1, Cursiva: true}, tema.Cursiva, letraDeNota},
		{"H2", motor.TrozoRefluido{}, tema.SemiNegra, 1},
		{"H2", motor.TrozoRefluido{Cursiva: true}, tema.NegraCursiva, 1},
	} {
		x.z.Texto = "texto"
		zs, _ := colocada([]motor.BloqueRefluido{{Tipo: x.tipo, Trozos: []motor.TrozoRefluido{x.z}}}, 500, 1, false)
		if l := zs[0].renglones[0].trazos[0].letra; l.cara() != x.cara || l.escala() != x.tam {
			t.Errorf("%s con %+v va en %s a %v", x.tipo, x.z, l.cara().Name(), l.escala())
		}
	}
	a, b := &motor.AdondeLleva{Destino: 2}, &motor.AdondeLleva{Destino: 3}
	zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "P", Trozos: []motor.TrozoRefluido{
		{Texto: "uno "}, {Texto: "dos "}, {Texto: "va ", Enlace: a}, {Texto: "allí ", Enlace: &motor.AdondeLleva{Destino: 2}}, {Texto: "y allá", Enlace: b}, {Texto: " y nada"},
	}}}, 500, 1, false)
	if got := comoSeVen(zs[0]); got[0] != "uno dos |va allí |y allá| y nada" {
		t.Errorf("se junta como %q", got)
	}
}

// Un renglón de un párrafo en latín que empieza por árabe sigue yendo de izquierda a derecha.
func TestElRenglonQueEmpiezaPorArabe(t *testing.T) {
	zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "P", Trozos: trozos("uno\nهذا نص dos")}}, 500, 1, false)
	if got := comoSeVen(zs[0]); !slices.Equal(got, []string{"uno", "هذا نص| dos"}) {
		t.Errorf("se ve %q", got)
	}
}

// En una columna más estrecha que una letra va cada una en su renglón.
func TestNiUnaLetraCabe(t *testing.T) {
	zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "P", Trozos: trozos("nada")}}, 3, 1, false)
	if n := len(zs[0].renglones); n != 4 {
		t.Errorf("sale en %d renglones", n)
	}
}

// Un programa va con letra de ancho fijo, más pequeña, y sus tabuladores ocupan lo suyo.
func TestLosProgramasDeLaColumna(t *testing.T) {
	zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "Code", Trozos: trozos("si\n\tno")}}, 500, 1, false)
	z := zs[0]
	if got := comoSeVen(z); !slices.Equal(got, []string{"si", "    no"}) || !z.renglones[1].trazos[0].letra.fija {
		t.Errorf("sale %q con %+v", got, z.renglones[1].trazos[0].letra)
	}
	m := &medidor{}
	if w := m.de(z.texto, 0, 2, 100); abs32(w-90*m.em("si", tema.Mono)) > 0.01 {
		t.Errorf("con la letra a 100 mide %v", w)
	}
}

// Un título, más grande y separado; una nota, más pequeña, y ni un tamaño disparatado se obedece.
func TestLosTamanosDeLaColumna(t *testing.T) {
	zs, _ := colocada([]motor.BloqueRefluido{
		{Tipo: "P", Trozos: trozos("texto")},
		{Tipo: "H1", Tam: 9, Trozos: trozos("Título")},
		{Tipo: "P", Trozos: trozos("texto")},
		{Tipo: "P", Tam: 0.1, Trozos: trozos("diminuto")},
		{Tipo: "H2", Tam: 2, Trozos: trozos("Electroencefalografista")},
	}, 300, 1, false)
	tams := make([]float32, len(zs))
	for i, z := range zs {
		tams[i] = z.tam
	}
	if !slices.Equal(tams[:4], []float32{16, 2.2 * 16, 16, 0.75 * 16}) {
		t.Errorf("miden %v", tams)
	}
	// Un título que no cabe encoge antes que partir una palabra.
	if z := zs[4]; len(z.renglones) != 1 || z.tam >= 32 || z.tam < 16 {
		t.Errorf("el título va a %v en %d renglones", z.tam, len(z.renglones))
	}
	antes, despues := zs[1].y-zs[0].y-zs[0].alto, zs[2].y-zs[1].y-zs[1].alto
	if antes <= despues || despues <= 0 {
		t.Errorf("el título deja %v delante y %v detrás", antes, despues)
	}
	if !zs[1].renglones[0].trazos[0].letra.titulo || zs[1].linea != zs[1].tam*altoTitulo {
		t.Error("el título no va en su letra, o con sus renglones")
	}
	zs, _ = colocada([]motor.BloqueRefluido{
		{Tipo: "H1", Tam: 2, Trozos: trozos(strings.Repeat("a", 90))},
		{Tipo: "H3", Trozos: trozos("Título")},
		{Tipo: "Caption", Trozos: trozos("un pie")},
		{Tipo: "Note", Tam: 1, Trozos: trozos("una nota que dice su tamaño")},
	}, 300, 1, false)
	if zs[0].y != 0 || zs[0].tam != 16 {
		t.Errorf("el primero empieza en %v y encoge hasta %v", zs[0].y, zs[0].tam)
	}
	if d := separa(zs, 1); abs32(d-trasTitulo*16) > 0.01 {
		t.Errorf("un título pequeño deja %v detrás", d)
	}
	if zs[2].tam != letraMenor*16 || zs[3].tam != 16 {
		t.Errorf("el pie va a %v y la nota, a %v", zs[2].tam, zs[3].tam)
	}
	zs, _ = colocada([]motor.BloqueRefluido{
		{Tipo: "Note", Trozos: trozos("una nota")},
		{Tipo: "P", Trozos: trozos("un párrafo"), Bloques: []motor.BloqueRefluido{{Tipo: "P", Trozos: trozos("lo suyo")}}},
	}, 300, 1, false)
	if zs[0].tam != letraMenor*16 || zs[1].linea != 16*altoRenglon {
		t.Errorf("la nota va a %v y un renglón mide %v", zs[0].tam, zs[1].linea)
	}
	if a, b := separa(zs, 0), separa(zs, 1); abs32(a-entreBloques*16) > 0.01 || abs32(b-entrePuntos*16) > 0.01 {
		t.Errorf("entre bloques hay %v, y entre un párrafo y lo suyo, %v", a, b)
	}
}

// separa es lo que hay entre una pieza y la siguiente.
func separa(zs []*pieza, i int) float32 { return zs[i+1].y - zs[i].y - zs[i].alto }

// Los puntos de una lista empiezan todos a la misma altura, que da el más ancho de sus signos.
func TestLosPuntosDeUnaListaVanAlineados(t *testing.T) {
	li := func(rotulo string) motor.BloqueRefluido {
		return motor.BloqueRefluido{Tipo: "LI", Rotulo: rotulo, Trozos: trozos("texto")}
	}
	pequeno := li("1.")
	pequeno.Tam = 0.8
	zs, _ := colocada([]motor.BloqueRefluido{
		{Tipo: "L", Bloques: []motor.BloqueRefluido{li("1."), li("1000."), pequeno, {Tipo: "L", Bloques: []motor.BloqueRefluido{li("-")}}}},
		li("a)"),
		{Tipo: "LI", Bloques: []motor.BloqueRefluido{{Tipo: "Figure", Caja: [4]float64{0, 0, 90, 60}}}},
		{Tipo: "L", Bloques: []motor.BloqueRefluido{{Tipo: "Figure", Caja: [4]float64{0, 0, 90, 60}}}},
	}, 500, 1, false)
	if len(zs) != 7 || zs[5].clase != piezaFigura || zs[6].clase != piezaFigura {
		t.Fatalf("salen %d piezas", len(zs))
	}
	m := &medidor{}
	quiere := (m.em("1000.", tema.Regular) + aireRotulo) * 16
	for i, z := range zs[:5] {
		texto, signo := z.x+z.renglones[0].trazos[0].x, z.x+z.rotuloX+m.em(z.rotulo, tema.Regular)*z.tam
		if abs32(texto-signo-aireRotulo*16) > 0.01 {
			t.Errorf("el signo %d acaba en %v y su texto empieza en %v", i, signo, texto)
		}
		if i < 3 && abs32(texto-quiere) > 0.01 || i == 3 && texto <= quiere || i == 4 && texto != 24 || z.x+z.ancho != 500 {
			t.Errorf("el punto %d empieza en %v y su pieza acaba en %v", i, texto, z.x+z.ancho)
		}
	}
	if zs[2].tam != 0.8*16 {
		t.Errorf("el pequeño va a %v", zs[2].tam)
	}
	for i := range 3 {
		if d := separa(zs, i); abs32(d-entrePuntos*16) > 0.01 {
			t.Errorf("tras el punto %d hay %v", i, d)
		}
	}
}

// El signo de una lista va fuera del texto, y los renglones siguientes, debajo del primero.
func TestLasListasDeLaColumna(t *testing.T) {
	li := func(rotulo, s string, dentro ...motor.BloqueRefluido) motor.BloqueRefluido {
		return motor.BloqueRefluido{Tipo: "LI", Rotulo: rotulo, Trozos: trozos(s), Bloques: dentro}
	}
	lista := func(ps ...motor.BloqueRefluido) motor.BloqueRefluido {
		return motor.BloqueRefluido{Tipo: "L", Bloques: ps}
	}
	doc := []motor.BloqueRefluido{lista(
		li("1.", strings.Repeat(enLatin, 2), lista(li("•", "dentro"))),
		li("Artículo primero:", "con un signo largo"),
		li("2.", ""),
		motor.BloqueRefluido{Tipo: "LI", Rotulo: "3.", Bloques: []motor.BloqueRefluido{{Tipo: "Figure", Caja: [4]float64{0, 0, 90, 4}}}},
		li("4.", strings.Repeat(enArabe, 4)),
		motor.BloqueRefluido{Tipo: "LI", Rotulo: "5."},
		motor.BloqueRefluido{Tipo: "LI", Rotulo: "6.", Bloques: []motor.BloqueRefluido{lista(li("•", "solo una lista"))}},
	)}
	for _, rtl := range []bool{false, true} {
		zs, _ := colocada(doc, 500, 1, rtl)
		uno, dentro, largo, tres := zs[0], zs[1], zs[2], slices.IndexFunc(zs, func(z *pieza) bool { return z.rotulo == "3." })
		primero := uno.renglones[0].trazos[0].x + uno.x
		if uno.rotulo != "1." || len(uno.renglones) < 2 || uno.renglones[1].trazos[0].x+uno.x != primero {
			t.Fatalf("rtl %v: el primer punto es %+v", rtl, uno)
		}
		finDelSigno := uno.x + uno.rotuloX + (&medidor{}).em("1.", letraDeTrozo{}.cara())*uno.tam
		if fuera := finDelSigno <= primero; !rtl && !fuera {
			t.Errorf("el signo llega a %v y el texto empieza en %v", finDelSigno, primero)
		}
		if rtl && (uno.x+uno.rotuloX < primero || finDelSigno > 500) {
			t.Errorf("de derecha a izquierda, el signo va de %v a %v", uno.x+uno.rotuloX, finDelSigno)
		}
		if d := dentro.renglones[0].trazos[0].x + dentro.x; dentro.rotulo != "•" || !rtl && d <= primero {
			t.Errorf("rtl %v: lo de dentro empieza en %v", rtl, d)
		}
		if largo.rotulo != "" || !strings.HasPrefix(string(largo.texto.runas), "Artículo") {
			t.Errorf("rtl %v: el signo largo sale como %q", rtl, largo.dicho())
		}
		if n := slices.IndexFunc(zs, func(z *pieza) bool { return z.rotulo == "2." }); n < 0 {
			t.Errorf("rtl %v: el punto vacío pierde su signo", rtl)
		}
		if tres < 0 || zs[tres+1].clase != piezaFigura || zs[tres+1].y != zs[tres].y {
			t.Errorf("rtl %v: el signo de la figura no está a su altura", rtl)
		}
		conSigno := func(s string) *pieza {
			for _, z := range zs {
				if z.rotulo == s {
					return z
				}
			}
			t.Fatalf("rtl %v: falta el signo %q", rtl, s)
			return nil
		}
		if cinco, seis := conSigno("5."), conSigno("6."); seis.y <= cinco.y || zs[len(zs)-1].y != seis.y {
			t.Errorf("rtl %v: el punto que solo lleva una lista no la tiene a su altura", rtl)
		}
		if cuatro := conSigno("4."); cuatro.y < zs[tres].y+zs[tres].alto {
			t.Errorf("rtl %v: lo que sigue a la figura pisa su signo", rtl)
		}
		for _, z := range zs {
			for _, r := range z.renglones {
				for _, x := range r.trazos {
					a, b := z.x+x.x, z.x+x.x+x.ancho
					if a < -1 || b > 501 || z.rotulo != "" && (rtl && b > z.x+z.rotuloX || !rtl && a < z.x+z.rotuloX) {
						t.Errorf("rtl %v: en %q, un trazo va de %v a %v y el signo está en %v", rtl, z.dicho()[:9], a, b, z.x+z.rotuloX)
					}
				}
			}
		}
		if primero-uno.x > 60 && !rtl {
			t.Errorf("el signo largo aparta a los demás: el texto empieza en %v", primero)
		}
		if s := uno.dicho(); !strings.HasPrefix(s, "1. Las palabras") {
			t.Errorf("se lee %q", s)
		}
	}
}

// En un índice el número de la página va pegado al otro borde.
func TestElIndiceDeLaColumna(t *testing.T) {
	entrada := motor.BloqueRefluido{Tipo: "TOCI", Trozos: trozos(strings.Repeat("Un capítulo con un título largo ", 4) + "\t12")}
	for _, rtl := range []bool{false, true} {
		zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "TOC", Bloques: []motor.BloqueRefluido{entrada}}}, 400, 1, rtl)
		z := zs[0]
		r := z.renglones[len(z.renglones)-1]
		numero := r.trazos[len(r.trazos)-1]
		if s := string(z.texto.runas[numero.desde:numero.hasta]); s != "12" || abs32(numero.x+numero.ancho-400) > 1 {
			t.Errorf("rtl %v: el número es %q y acaba en %v", rtl, s, numero.x+numero.ancho)
		}
		if r.hasta != len(z.texto.runas) {
			t.Errorf("rtl %v: el último renglón acaba en la runa %d", rtl, r.hasta)
		}
		for i, r := range z.renglones {
			if x := r.trazos[0]; x.x+x.ancho > numero.x-15 {
				t.Errorf("rtl %v: el renglón %d llega a %v, encima del número (%v)", rtl, i, x.x+x.ancho, numero.x)
			}
		}
	}
	// De derecha a izquierda, el otro borde es el izquierdo. Un tabulador que no es el del número
	// es un espacio, y una entrada sin número, un texto más.
	zs, _ := colocada([]motor.BloqueRefluido{
		{Tipo: "TOCI", Trozos: trozos("هذا نص\t12")},
		{Tipo: "TOCI", Trozos: trozos("1.\tUno\t7")},
		{Tipo: "TOCI", Trozos: trozos("Prólogo\t")},
		{Tipo: "TOCI", Trozos: trozos("Dos\t9\n")},
	}, 400, 1, true)
	if d := separa(zs, 0); abs32(d-entrePuntos*16) > 0.01 {
		t.Errorf("entre dos entradas hay %v", d)
	}
	arabe, dos, sin := zs[0].renglones[0].trazos, zs[1].renglones[0].trazos, zs[2].renglones[0].trazos
	if n := arabe[len(arabe)-1]; n.x != 0 || arabe[0].x+arabe[0].ancho < 399 {
		t.Errorf("en árabe el número está en %v y el texto acaba en %v", n.x, arabe[0].x+arabe[0].ancho)
	}
	if a, b := dos[0].escrito(zs[1].texto), zs[3].renglones[0].trazos[1].escrito(zs[3].texto); a != "1. Uno" || b != "9 " {
		t.Errorf("se escribe %q y %q", a, b)
	}
	if len(sin) != 1 || sin[0].escrito(zs[2].texto) != "Prólogo" {
		t.Errorf("sin número salen %d trazos", len(sin))
	}
}

// Una cita lleva un filo a su lado, tan alto como ella.
func TestLasCitasDeLaColumna(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		zs, _ := colocada([]motor.BloqueRefluido{
			{Tipo: "P", Trozos: trozos("antes")},
			{Tipo: "BlockQuote", Bloques: []motor.BloqueRefluido{{Tipo: "P", Trozos: trozos("uno")}, {Tipo: "P", Trozos: trozos("dos")}}},
			{Tipo: "BlockQuote"},
		}, 400, 1, rtl)
		if len(zs) != 4 || zs[3].clase != piezaFilo {
			t.Fatalf("rtl %v: salen %d piezas", rtl, len(zs))
		}
		uno, dos, filo := zs[1], zs[2], zs[3]
		if filo.y != uno.y || filo.y+filo.alto != dos.y+dos.alto {
			t.Errorf("rtl %v: el filo va de %v a %v, y la cita, de %v a %v", rtl, filo.y, filo.y+filo.alto, uno.y, dos.y+dos.alto)
		}
		if fuera := filo.x+filo.ancho <= uno.x && filo.x == 0; !rtl && !fuera {
			t.Errorf("el filo está en %v y la cita en %v", filo.x, uno.x)
		}
		if fuera := uno.x+uno.ancho <= filo.x && filo.x+filo.ancho == 400; rtl && !fuera {
			t.Errorf("de derecha a izquierda el filo está en %v y la cita acaba en %v", filo.x, uno.x+uno.ancho)
		}
	}
}

// ---- Las tablas ----

func fila(tipo string, celdas ...string) motor.BloqueRefluido {
	tr := motor.BloqueRefluido{Tipo: "TR"}
	for _, s := range celdas {
		tr.Bloques = append(tr.Bloques, motor.BloqueRefluido{Tipo: tipo, Trozos: trozos(s)})
	}
	return tr
}

// Ninguna celda pisa a otra y el texto de cada una cae dentro de la suya.
func comprobarTabla(t *testing.T, que string, zs []*pieza) (celdas []*pieza) {
	t.Helper()
	for i, z := range zs {
		if z.clase == piezaCelda || z.clase == piezaCabecera {
			celdas = append(celdas, z)
			continue
		}
		c := celdas[len(celdas)-1]
		if z.x < c.x || z.x+z.ancho > c.x+c.ancho || z.y < c.y || z.y+z.alto > c.y+c.alto {
			t.Errorf("%s: la pieza %d (%v,%v %vx%v) se sale de su celda (%v,%v %vx%v)", que, i, z.x, z.y, z.ancho, z.alto, c.x, c.y, c.ancho, c.alto)
		}
	}
	for i, a := range celdas {
		for _, b := range celdas[:i] {
			// Los bordes sí se pisan.
			if a.x+1.01 < b.x+b.ancho && b.x+1.01 < a.x+a.ancho && a.y+1.01 < b.y+b.alto && b.y+1.01 < a.y+a.alto {
				t.Errorf("%s: dos celdas se pisan: %+v y %+v", que, a, b)
			}
		}
	}
	return celdas
}

func TestUnaTablaQueCabeVaALoAncho(t *testing.T) {
	tabla := motor.BloqueRefluido{Tipo: "Table", Bloques: []motor.BloqueRefluido{
		{Tipo: "THead", Bloques: []motor.BloqueRefluido{fila("TH", "Año", "Qué pasó")}},
		{Tipo: "TBody", Bloques: []motor.BloqueRefluido{fila("TD", "1997", strings.Repeat(enLatin, 3)), fila("TD", "2026", "poco")}},
	}}
	zs, _ := colocada([]motor.BloqueRefluido{tabla}, 500, 1, false)
	cs := comprobarTabla(t, "sencilla", zs)
	if len(cs) != 6 || cs[0].clase != piezaCabecera || cs[2].clase != piezaCelda {
		t.Fatalf("hay %d celdas", len(cs))
	}
	if cs[1].x+cs[1].ancho > 500 || cs[1].x+cs[1].ancho < 490 {
		t.Errorf("la tabla acaba en %v", cs[1].x+cs[1].ancho)
	}
	if cs[0].ancho > 90 || cs[1].ancho < 4*cs[0].ancho {
		t.Errorf("las columnas miden %v y %v: la del año ocupa de más", cs[0].ancho, cs[1].ancho)
	}
	// De derecha a izquierda, la primera columna es la de la derecha.
	zs, _ = colocada([]motor.BloqueRefluido{tabla}, 500, 1, true)
	if cs = comprobarTabla(t, "rtl", zs); cs[0].x < cs[1].x || cs[0].x+cs[0].ancho < 499 {
		t.Errorf("de derecha a izquierda la primera celda está en %v y la segunda en %v", cs[0].x, cs[1].x)
	}
}

func TestUnaTablaAnchaSeDesplazaEnSuCaja(t *testing.T) {
	celdas := make([]string, 14)
	for i := range celdas {
		celdas[i] = fmt.Sprintf("columna%d", i)
	}
	zs, alto := colocada([]motor.BloqueRefluido{{Tipo: "Table", Bloques: []motor.BloqueRefluido{fila("TD", celdas...)}}}, 300, 1, false)
	if len(zs) != 1 || zs[0].clase != piezaTabla || zs[0].ancho != 300 || zs[0].anchoDentro < 900 {
		t.Fatalf("sale %+v", zs[0])
	}
	comprobarTabla(t, "ancha", zs[0].dentro)
	if alto != zs[0].alto || zs[0].orden != -1 || len(lasQueSeLeen(zs)) != 14 || lasQueSeLeen(zs)[3].en != zs[0] {
		t.Errorf("lo de dentro no se lee: %d piezas", len(lasQueSeLeen(zs)))
	}
	for i, z := range lasQueSeLeen(zs) {
		if len(z.renglones) != 1 || z.orden != i {
			t.Errorf("la celda %d parte su palabra o pierde el turno (%d)", i, z.orden)
		}
	}
}

// Una celda que ocupa varias columnas o filas deja a las demás en su sitio.
func TestLasCeldasQueOcupanVarias(t *testing.T) {
	alta := fila("TD", "alta", "b1", "c1")
	alta.Bloques[0].Filas = 2
	ancha := fila("TD", "ancha", "d3")
	ancha.Bloques[0].Columnas = 2
	disparatada := fila("TD", "x")
	disparatada.Bloques[0].Columnas, disparatada.Bloques[0].Filas = 1<<30, 1<<30
	zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "Table", Bloques: []motor.BloqueRefluido{alta, fila("TD", "b2", "c2"), ancha}}}, 500, 1, false)
	cs := comprobarTabla(t, "con varias", zs)
	en := func(i int) string { return fmt.Sprintf("%.0f,%.0f", cs[i].x, cs[i].y) }
	if len(cs) != 7 || cs[1].x != cs[3].x || cs[2].x != cs[4].x || cs[6].x != cs[2].x || cs[0].alto < cs[1].alto+cs[3].alto-2 || cs[5].ancho < cs[0].ancho+cs[1].ancho-2 {
		t.Errorf("b1 en %s, b2 en %s, c1 en %s, c2 en %s, d3 en %s", en(1), en(3), en(2), en(4), en(6))
	}
	if zs, _ = colocada([]motor.BloqueRefluido{{Tipo: "Table", Bloques: []motor.BloqueRefluido{disparatada}}}, 500, 1, false); len(lasQueSeLeen(zs)) != 1 {
		t.Error("una celda con medidas disparatadas no sale")
	}
}

// Una tabla va entre lo de antes y lo de después; su pie, si lo lleva dentro, no se pierde; y cada
// celda lleva lo que diga: listas, figuras, letra pequeña.
func TestLoQueLlevaUnaTabla(t *testing.T) {
	celda := func(tipo string, b motor.BloqueRefluido) motor.BloqueRefluido {
		return motor.BloqueRefluido{Tipo: tipo, Bloques: []motor.BloqueRefluido{b}}
	}
	grande := motor.BloqueRefluido{Tipo: "TD", Tam: 1.3, Trozos: trozos("mayor y sin partir por ningún sitio")}
	tabla := motor.BloqueRefluido{Tipo: "Table", Bloques: []motor.BloqueRefluido{
		{Tipo: "Caption", Trozos: trozos("el pie")},
		{Tipo: "TR", Bloques: []motor.BloqueRefluido{celda("TH", motor.BloqueRefluido{Tipo: "P", Trozos: trozos("cabecera sin partir")}), {Tipo: "TD"}}},
		{Tipo: "TR", Bloques: []motor.BloqueRefluido{
			celda("TD", motor.BloqueRefluido{Tipo: "LI", Rotulo: "1000.", Trozos: trozos("punto sin partir")}),
			{Tipo: "TD", Caja: [4]float64{0, 0, 600, 60}, Bloques: []motor.BloqueRefluido{{Tipo: "Figure", Caja: [4]float64{0, 0, 90, 60}}}},
		}},
		{Tipo: "TR", Bloques: []motor.BloqueRefluido{grande, celda("TD", motor.BloqueRefluido{Tipo: "P", Trozos: trozos("corriente")})}},
	}}
	doc := []motor.BloqueRefluido{{Tipo: "P", Trozos: trozos("antes")}, tabla, {Tipo: "P", Trozos: trozos("después")}}
	for _, rtl := range []bool{false, true} {
		zs, _ := colocada(doc, 600, 1, rtl)
		fin := zs[len(zs)-1]
		dentro := zs[2 : len(zs)-1]
		cs := comprobarTabla(t, "con de todo", dentro)
		if len(cs) != 6 || zs[1].dicho() != "el pie" || fin.dicho() != "después" {
			t.Fatalf("rtl %v: salen %d celdas y %q", rtl, len(cs), zs[1].dicho())
		}
		ultima := cs[5]
		if d := cs[0].y - zs[1].y - zs[1].alto; abs32(d-entreBloques*16) > 0.01 {
			t.Errorf("rtl %v: antes de la tabla hay %v", rtl, d)
		}
		if d := fin.y - ultima.y - ultima.alto; abs32(d-entreBloques*16) > 0.01 {
			t.Errorf("rtl %v: después de la tabla hay %v", rtl, d)
		}
		if izq, der := min(cs[0].x, cs[1].x), max(cs[0].x+cs[0].ancho, cs[1].x+cs[1].ancho); der-izq > 500 || !rtl && izq != 0 || rtl && der != 600 {
			t.Errorf("rtl %v: la tabla va de %v a %v", rtl, izq, der)
		}
		for _, z := range dentro {
			quiere := float32(letraMenor * 16)
			switch {
			case z.clase == piezaFigura:
				if abs32(z.dibujo.Width-120) > 0.01 {
					t.Errorf("rtl %v: la figura mide %v", rtl, z.dibujo.Width)
				}
				continue
			case z.texto == nil:
				continue
			case strings.HasPrefix(z.dicho(), "mayor"):
				quiere = 1.3 * 16
			}
			if titulo := z.renglones[0].trazos[0].letra.titulo; titulo != (z.dicho() == "cabecera sin partir") {
				t.Errorf("rtl %v: en %q, letra de cabecera %v", rtl, z.dicho(), titulo)
			}
			if len(z.renglones) != 1 || abs32(z.tam-quiere) > 0.01 {
				t.Errorf("rtl %v: %q va a %v en %d renglones", rtl, z.dicho(), z.tam, len(z.renglones))
			}
		}
	}
	// Con el signo de una lista delante, va a su lado; con otra letra dicha, con esa; y una palabra
	// disparatada no ensancha la tabla.
	mayor := motor.BloqueRefluido{Tipo: "Table", Tam: 1.2, Bloques: []motor.BloqueRefluido{fila("TD", strings.Repeat("a", 90), "poco")}}
	zs, _ := colocada([]motor.BloqueRefluido{
		{Tipo: "LI", Rotulo: "1.", Bloques: []motor.BloqueRefluido{{Tipo: "Table", Bloques: []motor.BloqueRefluido{fila("TD", "x")}}}},
		mayor,
	}, 400, 1, false)
	if zs[0].rotulo != "1." || zs[1].y != zs[0].y || zs[1].x != 24 {
		t.Errorf("la de una lista está en %v,%v y su signo en %v", zs[1].x, zs[1].y, zs[0].y)
	}
	cs := comprobarTabla(t, "con una palabra larga", zs[3:])
	if z := zs[4]; zs[6].tam != 1.2*16 || len(z.renglones) < 3 || cs[1].x+cs[1].ancho > 401 {
		t.Errorf("la palabra sale en %d renglones, la otra celda va a %v y la tabla acaba en %v", len(z.renglones), zs[6].tam, cs[1].x+cs[1].ancho)
	}
	if zs, alto := colocada([]motor.BloqueRefluido{{Tipo: "Table"}}, 400, 1, false); len(zs) != 0 || alto != 0 {
		t.Errorf("una tabla vacía deja %d piezas y %v de alto", len(zs), alto)
	}
}

// Lo que ocupa varias columnas solo las ensancha con lo que les falte.
func TestLaCeldaAnchaNoSeLlevaElSitio(t *testing.T) {
	titulo := fila("TD", "un título sobre las dos columnas de debajo")
	titulo.Bloques[0].Columnas = 2
	zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "Table", Bloques: []motor.BloqueRefluido{titulo, fila("TD", "x", strings.Repeat("ocho mil ", 5))}}}, 600, 1, false)
	cs := comprobarTabla(t, "con título", zs)
	if cs[1].ancho > cs[2].ancho/3 {
		t.Errorf("la corta mide %v y la larga, %v", cs[1].ancho, cs[2].ancho)
	}
}

// Con poco sitio cede el texto, y no la figura que lleva al lado; y lo que ocupa varias filas no las
// estira si no hace falta.
func TestElSitioDeUnaTabla(t *testing.T) {
	figura := motor.BloqueRefluido{Tipo: "TD", Bloques: []motor.BloqueRefluido{{Tipo: "Figure", Caja: [4]float64{0, 0, 90, 60}}}}
	texto := motor.BloqueRefluido{Tipo: "TD", Trozos: trozos(strings.Repeat(enLatin, 5))}
	zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "Table", Bloques: []motor.BloqueRefluido{{Tipo: "TR", Bloques: []motor.BloqueRefluido{figura, texto}}}}}, 300, 1, false)
	comprobarTabla(t, "con poco sitio", zs)
	if abs32(zs[1].dibujo.Width-120) > 0.01 {
		t.Errorf("la figura encoge a %v", zs[1].dibujo.Width)
	}
	for _, b := range []motor.BloqueRefluido{
		{Tipo: "TH", Bloques: []motor.BloqueRefluido{{Tipo: "P", Trozos: trozos("una cabecera bien larga")}}},
		{Tipo: "TD", Bloques: []motor.BloqueRefluido{{Tipo: "LI", Rotulo: "1000.", Trozos: trozos("un punto")}}},
	} {
		zs, _ = colocada([]motor.BloqueRefluido{{Tipo: "Table", Bloques: []motor.BloqueRefluido{{Tipo: "TR", Bloques: []motor.BloqueRefluido{b}}}}}, 500, 1, false)
		if n := len(zs[1].renglones); n != 1 {
			t.Errorf("con sitio de sobra, %q va en %d renglones", zs[1].dicho(), n)
		}
	}
	alta := fila("TD", "1\n2\n3\n4\n5\n6", "1\n2\n3\n4")
	alta.Bloques[0].Filas = 2
	zs, _ = colocada([]motor.BloqueRefluido{{Tipo: "Table", Bloques: []motor.BloqueRefluido{alta, fila("TD", "1")}}}, 300, 1, false)
	cs := comprobarTabla(t, "con una alta", zs)
	if quiere := zs[1].alto + 2*aireCeldaY*16 + tema.Borde; abs32(cs[0].alto-quiere) > 0.01 {
		t.Errorf("la alta mide %v y no %v", cs[0].alto, quiere)
	}
}

// Una página que no es la primera va tras una raya y su rótulo, que ni es del documento ni se lee.
func TestElRotuloDeUnaPagina(t *testing.T) {
	q := maqueta{m: &medidor{}, cuerpo: 16, numero: 2}
	zs, _ := q.pagina(&motor.PaginaRefluida{Bloques: []motor.BloqueRefluido{{Tipo: "P", Trozos: trozos("texto")}}}, 300, "Página 2")
	if len(zs) != 3 || zs[0].clase != piezaRaya || zs[0].y != 0 || zs[0].ancho != 300 || zs[1].dicho() != "Página 2" {
		t.Fatalf("salen %d piezas", len(zs))
	}
	if r := zs[1]; !r.tenue || r.orden != -1 || abs32(r.tam-0.8*16) > 0.01 || zs[2].tenue || zs[2].orden != 0 || len(lasQueSeLeen(zs)) != 1 {
		t.Errorf("el rótulo es %+v", r)
	}
	if a, b := separa(zs, 0), separa(zs, 1); a < 4 || b < 2*a {
		t.Errorf("el rótulo está a %v de la raya y a %v del texto", a, b)
	}
}

// ---- Lo que no es texto ----

// Lo que no se puede leer se enseña recortado: a su tamaño, sin pasar del de la columna; y lo que
// no lleva nada no deja un hueco.
func TestLoQueNoEsTextoSeEnsena(t *testing.T) {
	for _, x := range []struct {
		que         string
		b           motor.BloqueRefluido
		ancho, alto float32 // 0, no sale nada
	}{
		{"una figura pequeña", motor.BloqueRefluido{Tipo: "Figure", Caja: [4]float64{100, 100, 250, 190}}, 200, 120},
		{"una más ancha que la columna", motor.BloqueRefluido{Tipo: "Figure", Caja: [4]float64{0, 0, 600, 300}}, 400, 200},
		{"un campo", motor.BloqueRefluido{Tipo: "Form", Caja: [4]float64{0, 0, 90, 60}}, 120, 80},
		{"una fórmula sin texto", motor.BloqueRefluido{Tipo: "Formula", Caja: [4]float64{0, 0, 90, 60}}, 120, 80},
		{"algo que no se conoce", motor.BloqueRefluido{Tipo: "Holograma", Caja: [4]float64{0, 0, 90, 60}}, 120, 80},
		{"una figura sin caja", motor.BloqueRefluido{Tipo: "Figure"}, 0, 0},
		{"una sin alto", motor.BloqueRefluido{Tipo: "Figure", Caja: [4]float64{0, 0, 90, 0}}, 0, 0},
		{"una sin ancho", motor.BloqueRefluido{Tipo: "Figure", Caja: [4]float64{0, 0, 0, 90}}, 0, 0},
		{"un párrafo vacío", motor.BloqueRefluido{Tipo: "P", Caja: [4]float64{0, 0, 90, 60}}, 0, 0},
		{"un título vacío", motor.BloqueRefluido{Tipo: "H1", Caja: [4]float64{0, 0, 90, 60}}, 0, 0},
	} {
		zs, alto := colocada([]motor.BloqueRefluido{x.b}, 400, 1, false)
		if x.ancho == 0 {
			if len(zs) != 0 || alto != 0 {
				t.Errorf("%s deja %d piezas y %v de alto", x.que, len(zs), alto)
			}
			continue
		}
		if len(zs) != 1 || zs[0].clase != piezaFigura || abs32(zs[0].dibujo.Width-x.ancho) > 0.1 || abs32(zs[0].dibujo.Height-x.alto) > 0.1 {
			t.Errorf("%s sale como %+v", x.que, zs)
		}
	}
	// Una fórmula o un tipo raro con texto se leen, y lo que lleva dentro un párrafo va detrás.
	zs, _ := colocada([]motor.BloqueRefluido{
		{Tipo: "Formula", Trozos: trozos("a + b")},
		{Tipo: "Rareza", Caja: [4]float64{0, 0, 90, 60}, Bloques: []motor.BloqueRefluido{{Tipo: "P", Trozos: trozos("dentro")}}},
		{Tipo: "P", Trozos: trozos("fuera"), Bloques: []motor.BloqueRefluido{{Tipo: "Figure", Caja: [4]float64{0, 0, 90, 60}}}},
		{Tipo: "Figure", Caja: [4]float64{0, 0, 90, 60}, Bloques: []motor.BloqueRefluido{{Tipo: "Caption", Trozos: trozos("pie")}}},
	}, 400, 1, false)
	if len(zs) != 6 || zs[0].dicho() != "a + b" || zs[1].dicho() != "dentro" || zs[2].dicho() != "fuera" || zs[3].clase != piezaFigura || zs[4].clase != piezaFigura || zs[5].dicho() != "pie" {
		t.Errorf("salen %d piezas", len(zs))
	}
	// Con más letra, la figura crece con ella, y la columna le pone tope.
	zs, _ = colocada([]motor.BloqueRefluido{{Tipo: "Figure", Caja: [4]float64{100, 100, 250, 190}}}, 400, 1.5, false)
	if zs[0].dibujo.Width != 300 || zs[0].x != 0 {
		t.Errorf("al 150 %% mide %v y está en %v", zs[0].dibujo.Width, zs[0].x)
	}
	defer ui.TactilDePrueba(true)()
	if zs, _ = colocada([]motor.BloqueRefluido{{Tipo: "Figure", Caja: [4]float64{0, 0, 15, 9}}}, 400, 1, false); zs[0].ancho != 44 || zs[0].alto != 44 || zs[0].dibujo.Width != 20 {
		t.Errorf("con el dedo, una pequeña se pulsa en %v por %v", zs[0].ancho, zs[0].alto)
	}
	if zs, _ = colocada([]motor.BloqueRefluido{{Tipo: "Figure", Caja: [4]float64{100, 100, 250, 190}}}, 400, 1, true); zs[0].x != 200 {
		t.Errorf("de derecha a izquierda está en %v", zs[0].x)
	}
}
