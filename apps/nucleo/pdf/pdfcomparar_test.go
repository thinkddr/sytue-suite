// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

// palabrasSueltas son n palabras distintas.
func palabrasSueltas(raiz string, n int) []string {
	out := make([]string, 0, n)
	for i := range n {
		out = append(out, fmt.Sprintf("%s%d", raiz, i))
	}
	return out
}

// enHojas reparte las palabras en renglones de ocho y hojas de diez renglones.
func enHojas(t *testing.T, cabecera string, palabras []string) *PDFDoc {
	t.Helper()
	return enHojasDe(t, 8, cabecera, palabras)
}

func enHojasDe(t *testing.T, porRenglon int, cabecera string, palabras []string) *PDFDoc {
	t.Helper()
	var hojas []string
	for n := 1; len(palabras) > 0; n++ {
		var rs []string
		for len(palabras) > 0 && len(rs) < 10 {
			k := min(porRenglon, len(palabras))
			rs, palabras = append(rs, strings.Join(palabras[:k], " ")), palabras[k:]
		}
		hoja := lineas("F1", 10, 50, 600, 12, rs...)
		if cabecera != "" {
			hoja += lineas("F1", 10, 50, 760, 12, cabecera) + lineas("F1", 10, 290, 30, 12, fmt.Sprintf("Pagina %d", n))
		}
		hojas = append(hojas, hoja)
	}
	return variasHojas(t, hojas...)
}

// resumenDe son las filas —con una «n» las nuevas y sus cambios entre paréntesis— y los cambios.
func resumenDe(c *ComparacionLado) string {
	var b strings.Builder
	for i, f := range c.Filas {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%d-%d", f.A, f.B)
		if f.Nueva {
			b.WriteByte('n')
		}
		if f.Cambios > 0 {
			fmt.Fprintf(&b, "(%d)", f.Cambios)
		}
	}
	for _, x := range c.Cambios {
		fmt.Fprintf(&b, " | %s %s", x.Tipo, x.Hace)
		if de := x.Campo + x.Clase; de != "" {
			b.WriteString(" " + de)
		}
		if x.A.Texto+x.B.Texto != "" {
			fmt.Fprintf(&b, " «%s»→«%s»", x.A.Texto, x.B.Texto)
		}
		if x.Adorno {
			b.WriteString(" adorno")
		}
	}
	return b.String()
}

func ladoALado(t *testing.T, a, b *PDFDoc) *ComparacionLado {
	t.Helper()
	c, err := CompararLado(a, b)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func sale(t *testing.T, a, b *PDFDoc, espera string) *ComparacionLado {
	t.Helper()
	c := ladoALado(t, a, b)
	if s := resumenDe(c); s != espera {
		t.Fatalf("sale\n%s\ny se esperaba\n%s", s, espera)
	}
	if iguales := !strings.ContainsAny(espera, "|n") && c.SinDibujos == 0; c.Iguales != iguales {
		t.Fatalf("iguales: %v", c.Iguales)
	}
	return c
}

// conPalabras mete unas palabras delante de la i.
func conPalabras(ps []string, i int, mas ...string) []string {
	return slices.Concat(ps[:i], mas, ps[i:])
}

func TestCompararElTexto(t *testing.T) {
	t.Parallel()
	uno := palabrasSueltas("uno", 240)
	base := enHojas(t, "Informe 2025", uno)
	otra := func(ps []string) *PDFDoc { return enHojas(t, "Informe 2025", ps) }

	sale(t, base, otra(uno), "1-1 2-2 3-3")
	// Una palabra más corre todas las demás, y solo cambia una cosa.
	sale(t, base, otra(conPalabras(uno, 3, "nueva")), "1-1(1) 2-2 3-3 0-4 | texto anadido «»→«nueva»")
	sale(t, base, otra(slices.Concat(uno[:3], uno[4:])), "1-1(1) 2-2 3-3 | texto quitado «uno3»→«»")
	c := sale(t, base, otra(slices.Concat(uno[:90], []string{"distinta"}, uno[91:])), "1-1 2-2(1) 3-3 | texto cambiado «uno90»→«distinta»")
	x := c.Cambios[0]
	if x.Antes != "uno85 uno86 uno87 uno88 uno89" || x.Despues != "uno91 uno92 uno93 uno94 uno95" {
		t.Errorf("lo que lo rodea: %q y %q", x.Antes, x.Despues)
	}
	// La palabra 90 es la tercera del segundo renglón de la segunda página.
	for lado, l := range map[string]LadoDelCambio{"uno90": x.A, "distinta": x.B} {
		if len(l.Sitios) != 1 || l.Sitios[0].Pagina != 2 || len(l.Sitios[0].Zonas) != 1 {
			t.Fatalf("%s: %+v", lado, l)
		}
		z := l.Sitios[0].Zonas[0]
		if z[0] < 100 || z[0] > 120 || z[1] > 588 || z[3] < 588 || z[3] > 600 {
			t.Errorf("%s: %v", lado, z)
		}
	}
	// Lo que no está es una raya, donde iría.
	c = ladoALado(t, base, otra(conPalabras(uno, 3, "nueva")))
	if z := c.Cambios[0].A.Sitios[0].Zonas[0]; z[0] != z[2] || z[1] >= z[3] || c.Cambios[0].A.Sitios[0].Pagina != 1 || z[0] < 118 || z[0] > 126 {
		t.Errorf("el hueco: %v", z)
	}
	c = ladoALado(t, base, otra(conPalabras(uno, 0, "nueva")))
	if z := c.Cambios[0].A.Sitios[0].Zonas[0]; z[0] != z[2] || math.Abs(z[0]-50) > 1 {
		t.Errorf("el hueco del principio: %v", z)
	}
	// El mismo texto en renglones de otro ancho no cambia, y la última página no es nueva.
	c = sale(t, base, enHojasDe(t, 6, "Informe 2025", uno), "1-1 0-2 2-3 3-4")
	if c.SinDibujos != 3 {
		t.Errorf("sin comparar los dibujos: %d", c.SinDibujos)
	}
	// Lo que va a otro sitio se dice una vez.
	sale(t, base, otra(slices.Concat(uno[:20], uno[40:100], uno[20:40], uno[100:])),
		"1-1(1) 2-2(1) 3-3 | texto movido «"+strings.Join(uno[20:40], " ")+"»→«"+strings.Join(uno[20:40], " ")+"»")
}

func TestCompararConPaginasDeMasYDeMenos(t *testing.T) {
	t.Parallel()
	uno, mas := palabrasSueltas("uno", 240), palabrasSueltas("mas", 80)
	base, larga := enHojas(t, "", uno), enHojas(t, "", conPalabras(uno, 80, mas...))
	dice := strings.Join(mas, " ")
	dice = Excerpt(dice, letrasDeUnCambio)
	sale(t, base, larga, "1-1 0-2n(1) 2-3 3-4 | texto anadido «»→«"+dice+"»")
	sale(t, larga, base, "1-1 2-0n(1) 3-2 4-3 | texto quitado «"+dice+"»→«»")

	// Hojas que solo cambian de número: se sabe cuál falta.
	fichas := func(ns ...int) *PDFDoc {
		hojas := make([]string, 0, len(ns))
		for _, n := range ns {
			hojas = append(hojas, lineas("F1", 10, 50, 600, 12, "Ficha de inscripcion del alumno en el curso", "Nombre y apellidos del alumno que se inscribe")+
				lineas("F1", 10, 290, 30, 12, fmt.Sprintf("Pagina %d", n)))
		}
		return variasHojas(t, hojas...)
	}
	sale(t, fichas(1, 2, 3, 4, 5), fichas(1, 2, 4, 5),
		"1-1 2-2 3-0n(1) 4-3 5-4 | texto quitado «Ficha de inscripcion del alumno en el curso Nombre y apellidos del alumno que se inscribe»→«»")
	// Y si no hay manera, la que sobra es una entera y no el final de una y el principio de otra.
	iguales := func(n int) *PDFDoc {
		return variasHojas(t, slices.Repeat([]string{lineas("F1", 10, 50, 600, 12, "Hoja de firmas", "Hoja de firmas")}, n)...)
	}
	c := ladoALado(t, iguales(4), iguales(3))
	if len(c.Cambios) != 1 || len(c.Cambios[0].A.Sitios) != 1 || len(c.Filas) != 4 {
		t.Errorf("iguales entre sí: %s", resumenDe(c))
	}

	// Una página con pocas palabras que cambia de sitio.
	cortas := func(ns ...int) *PDFDoc {
		hojas := make([]string, 0, len(ns))
		for _, n := range ns {
			hojas = append(hojas, lineas("F1", 10, 50, 600, 12, fmt.Sprintf("Anexo %d", n)))
		}
		return variasHojas(t, hojas...)
	}
	sale(t, cortas(1, 2, 3, 4), cortas(1, 3, 2, 4), "1-1 2-0n(1) 3-2 0-3n(1) 4-4 | texto movido «Anexo 2»→«Anexo 2»")
}

// La palabra puesta al final de una página no es el cambio de la que se ha quitado detrás.
func TestCompararNoMezclaPaginas(t *testing.T) {
	t.Parallel()
	const uno, dos = "Se firma por duplicado en la ciudad de Soria", "Anexo segundo que se quita entero"
	hoja := func(s string) string { return lineas("F1", 10, 50, 600, 12, s) }
	sale(t, variasHojas(t, hoja(uno), hoja(dos)), variasHojas(t, hoja(uno+" capital")),
		"1-1(1) 2-0n(1) | texto anadido «»→«capital» | texto quitado «"+dos+"»→«»")
	sale(t, variasHojas(t, hoja(uno+" capital")), variasHojas(t, hoja(uno), hoja(dos)),
		"1-1(1) 0-2n(1) | texto quitado «capital»→«» | texto anadido «»→«"+dos+"»")
}

func TestCompararCabecerasYPies(t *testing.T) {
	t.Parallel()
	uno := palabrasSueltas("uno", 240)
	base := enHojas(t, "Informe 2025", uno)
	c := sale(t, base, enHojas(t, "Informe 2026", uno), "1-1(1) 2-2(1) 3-3(1) | texto cambiado «2025»→«2026» adorno")
	if x := c.Cambios[0]; len(x.A.Sitios) != 3 || len(x.B.Sitios) != 3 || x.B.Sitios[2].Pagina != 3 {
		t.Errorf("sitios: %+v", x)
	}
	// El número de la página se corre con ella, y no es un cambio.
	mas := palabrasSueltas("mas", 80)
	c = ladoALado(t, base, enHojas(t, "Informe 2025", conPalabras(uno, 80, mas...)))
	if len(c.Cambios) != 1 {
		t.Errorf("con una página más: %s", resumenDe(c))
	}
	// Ni el total.
	deTantas := func(total int, hojas ...int) *PDFDoc {
		cs := make([]string, 0, len(hojas))
		for i, n := range hojas {
			cs = append(cs, lineas("F1", 10, 50, 600, 12, palabrasSueltas(fmt.Sprintf("hoja%d.", n), 8)...)+
				lineas("F1", 10, 290, 30, 12, fmt.Sprintf("Pagina %d de %d", i+1, total)))
		}
		return variasHojas(t, cs...)
	}
	c = ladoALado(t, deTantas(4, 1, 2, 3, 4), deTantas(3, 1, 3, 4))
	if len(c.Cambios) != 1 || c.Cambios[0].Adorno {
		t.Errorf("con el total: %s", resumenDe(c))
	}
}

// Lo que cambia de un programa a otro sin que el texto diga otra cosa.
func TestCompararLoQueDiceLoMismo(t *testing.T) {
	t.Parallel()
	hoja := func(rs ...string) *PDFDoc { return variasHojas(t, lineas("F1", 10, 50, 600, 12, rs...)) }
	for _, c := range []struct{ a, b []string }{
		{[]string{"El arrendatario responde de los desper-", "fectos que se produzcan"}, []string{"El arrendatario responde de los", "desperfectos que se produzcan"}},
		{[]string{"Capitulo primero .......... 12"}, []string{"Capitulo primero ................. 12"}},
		{[]string{"La re nta mensual asciende a mil euros"}, []string{"La renta mensual asciende a mil euros"}},
		{[]string{`La o\002cina del arrendador`}, []string{`La o\002cina del arrendador`}},
	} {
		if r := ladoALado(t, hoja(c.a...), hoja(c.b...)); len(r.Cambios) > 0 {
			t.Errorf("%q y %q: %s", c.a, c.b, resumenDe(r))
		}
	}
	r := ladoALado(t, hoja("La renta es de 1.200 euros"), hoja("La renta es de 1.300 euros"))
	if s := resumenDe(r); s != "1-1(1) | texto cambiado «1.200»→«1.300»" {
		t.Errorf("la renta: %s", s)
	}
	// Dos frases que solo coinciden en palabras cortas son una que cambia entera.
	r = ladoALado(t, hoja("Primero. El inmueble objeto de este contrato se destina a vivienda habitual. Fin"),
		hoja("Primero. La plaza numero siete de la segunda planta queda excluida del uso comun. Fin"))
	if len(r.Cambios) != 1 {
		t.Errorf("una frase por otra: %s", resumenDe(r))
	}
}

func TestCompararImagenes(t *testing.T) {
	t.Parallel()
	const w, h = 480, 360
	foto := fotoDePrueba(w, h)
	jpg := func(calidad int) *PDFDoc {
		return reabrir(t, pdfConImagenEn(t, w, h, "/ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode", jpegDe(t, foto, calidad)))
	}
	retocada := fotoDePrueba(w, h)
	for y := range 60 {
		for x := range 80 {
			i := retocada.PixOffset(x, 300+y)
			for k := range 3 {
				retocada.Pix[i+k] ^= 0x80
			}
		}
	}
	sale(t, jpg(98), jpg(98), "1-1")
	sale(t, jpg(98), jpg(85), "1-1") // la misma, guardada otra vez
	c := sale(t, jpg(98), reabrir(t, pdfConImagenEn(t, w, h, "/ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode", jpegDe(t, retocada, 98))),
		"1-1(1) | imagen cambiado")
	// La esquina de abajo a la izquierda de una imagen de 200×200, de la que se ve un cuarto.
	for _, l := range []LadoDelCambio{c.Cambios[0].A, c.Cambios[0].B} {
		if z := l.Sitios[0].Zonas; len(z) != 1 || !cajasIguales(z[0], [4]float64{0, 0, 33, 33}) {
			t.Errorf("zonas: %v", z)
		}
	}
	gris := reabrir(t, pdfConImagenEn(t, w, h, "/ColorSpace /DeviceGray /BitsPerComponent 8", strings.Repeat("\x20", w*h)))
	c = sale(t, jpg(98), gris, "1-1(1) | imagen cambiado")
	if z := c.Cambios[0].A.Sitios[0].Zonas; len(z) != 1 || z[0] != [4]float64{0, 0, 100, 100} {
		t.Errorf("otra imagen: %v", z)
	}
	vacia := reabrir(t, pdfConContenido(t, "", "/Resources << >>"))
	sale(t, jpg(98), vacia, "1-1(1) | imagen quitado")
	sale(t, vacia, jpg(98), "1-1(1) | imagen anadido")
}

func TestCompararDibujosYComentarios(t *testing.T) {
	t.Parallel()
	texto := lineas("F1", 10, 50, 600, 12, "La renta mensual asciende a mil doscientos euros", "y se paga por adelantado")
	base := variasHojas(t, texto, texto)
	c := sale(t, base, variasHojas(t, texto, texto+"1 0 0 rg 300 300 100 50 re f\n"), "1-1 2-2(1) | dibujo cambiado")
	for _, l := range []LadoDelCambio{c.Cambios[0].A, c.Cambios[0].B} {
		if len(l.Sitios) != 1 || l.Sitios[0].Pagina != 2 || len(l.Sitios[0].Zonas) != 1 || !cajasIguales(l.Sitios[0].Zonas[0], [4]float64{300, 300, 400, 350}) {
			t.Errorf("el recuadro: %+v", l)
		}
	}
	// El color de la letra también, y no lo que ya se ha dicho.
	sale(t, base, variasHojas(t, "1 0 0 rg "+texto, texto), "1-1(1) 2-2 | dibujo cambiado")
	sale(t, base, variasHojas(t, strings.Replace(texto, "euros", "liras", 1), texto), "1-1(1) 2-2 | texto cambiado «euros»→«liras»")
	// Una hoja de otro tamaño no se compara, y se dice.
	corta, err := RecortarPDF(base, [4]float64{0, 0, 0, 100}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if c = ladoALado(t, base, reabrir(t, corta)); len(c.Cambios) != 0 || c.SinDibujos != 1 || c.Iguales {
		t.Errorf("recortada: %s, sin dibujos %d, iguales %v", resumenDe(c), c.SinDibujos, c.Iguales)
	}

	nota := Anotacion{Pagina: 1, Tipo: AnotRectangulo, Rect: [4]float64{100, 100, 200, 200}, Color: [3]float64{1, 0, 0}, Grosor: 2, Opacidad: 1, Texto: "Revisar"}
	con := func(as ...Anotacion) *PDFDoc {
		datos, err := AnadirAnotacionesPDF(base, as)
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, datos)
	}
	sale(t, base, con(nota), "1-1 2-2(1) | comentario anadido Square «»→«Revisar»")
	sale(t, con(nota), base, "1-1 2-2(1) | comentario quitado Square «Revisar»→«»")
	sale(t, con(nota), con(nota), "1-1 2-2")
	otra := nota
	otra.Texto = "Revisado"
	sale(t, con(nota), con(otra), "1-1 2-2(1) | comentario cambiado Square «Revisar»→«Revisado»")
	azul := nota
	azul.Color = [3]float64{0, 0, 1}
	sale(t, con(nota), con(azul), "1-1 2-2(1) | comentario cambiado Square «Revisar»→«Revisar»")
	movida := nota
	movida.Rect = [4]float64{300, 100, 400, 200}
	c = sale(t, con(nota), con(movida), "1-1 2-2(1) | comentario cambiado Square «Revisar»→«Revisar»")
	if a, b := c.Cambios[0].A.Sitios[0].Zonas[0], c.Cambios[0].B.Sitios[0].Zonas[0]; b[0]-a[0] != 200 {
		t.Errorf("movida: %v y %v", a, b)
	}
}

func TestCompararCampos(t *testing.T) {
	t.Parallel()
	doc := func(nombre, clave, pais string) *PDFDoc {
		datos, err := AnadirCamposPDF(variasHojas(t, ""), []CampoNuevo{
			{Tipo: CampoTexto, Nombre: "nombre", Etiqueta: "Nombre del inquilino", Rect: [4]float64{50, 700, 250, 720}, Valor: nombre},
			{Tipo: CampoTexto, Nombre: "clave", Rect: [4]float64{50, 670, 250, 690}, Valor: clave, Contrasena: true},
			{Tipo: CampoDesplegable, Nombre: "pais", Rect: [4]float64{50, 640, 250, 660}, Opciones: []string{"ES", "FR"}, Valor: pais},
		})
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, datos)
	}
	base := doc("Ana", "secreta", "ES")
	sale(t, base, doc("Ana", "secreta", "ES"), "1-1")
	sale(t, base, doc("Eva", "secreta", "FR"), "1-1(2) | campo cambiado Nombre del inquilino «Ana»→«Eva» | campo cambiado pais «ES»→«FR»")
	sale(t, base, doc("", "secreta", "ES"), "1-1(1) | campo quitado Nombre del inquilino «Ana»→«»")
	c := sale(t, base, doc("Ana", "distinta", "ES"), "1-1(1) | campo cambiado clave")
	crudo, err := json.Marshal(c)
	if err != nil || strings.Contains(string(crudo), "secreta") || strings.Contains(string(crudo), "distinta") {
		t.Errorf("la contraseña sale: %s %v", crudo, err)
	}
}

// Una página girada: las zonas van en puntos de la página, sin girar.
func TestCompararPaginasGiradas(t *testing.T) {
	t.Parallel()
	texto := lineas("F1", 10, 50, 600, 12, "La renta mensual asciende a mil doscientos euros")
	giradas := func(d *PDFDoc) *PDFDoc {
		datos, err := RotarPaginasPDF(d, map[int]int{0: 90})
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, datos)
	}
	c := ladoALado(t, giradas(variasHojas(t, texto)), giradas(variasHojas(t, strings.Replace(texto, "euros", "liras", 1)+"300 300 100 50 re f\n")))
	if s := resumenDe(c); s != "1-1(2) | texto cambiado «euros»→«liras» | dibujo cambiado" {
		t.Fatal(s)
	}
	if z := c.Cambios[0].A.Sitios[0].Zonas[0]; z[1] > 600 || z[3] < 600 || z[0] < 200 || z[2] > 300 {
		t.Errorf("la palabra: %v", z)
	}
	if z := c.Cambios[1].B.Sitios[0].Zonas[0]; !cajasIguales(z, [4]float64{300, 300, 400, 350}) {
		t.Errorf("el dibujo: %v", z)
	}
}

// Lo que no se puede leer se dice, y lo que no ha dado tiempo a leer también.
func TestCompararLoQueNoSeLee(t *testing.T) {
	uno := palabrasSueltas("uno", 240)
	antes := plazoDeComparacion
	plazoDeComparacion = time.Nanosecond
	c := ladoALado(t, enHojas(t, "", uno), enHojas(t, "", uno))
	plazoDeComparacion = antes
	if c.Leidas != 1 || len(c.Filas) != 1 || len(c.Cambios) != 0 || c.Iguales || c.PaginasA != 3 {
		t.Errorf("a medias: leídas %d, iguales %v, %s", c.Leidas, c.Iguales, resumenDe(c))
	}
	if _, err := CompararLado(nil, enHojas(t, "", uno)); err == nil {
		t.Error("con un documento de menos")
	}
}

func TestEmparejarSecuencias(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // una prueba que se repite igual
	largo := func(a, b []int32) int {
		return len(mejorCamino(len(a), len(b), func(i, j int) int32 {
			if a[i] == b[j] {
				return 1
			}
			return 0
		}))
	}
	for range 200 {
		a := make([]int32, r.IntN(40))
		for i := range a {
			a[i] = r.Int32N(12)
		}
		b := slices.Clone(a)
		for range r.IntN(8) {
			if k := r.IntN(len(b) + 1); r.IntN(2) == 0 || k == len(b) {
				b = slices.Insert(b, k, r.Int32N(12))
			} else {
				b = slices.Delete(b, k, k+1)
			}
		}
		antes, n := -1, 0
		for i, j := range emparejar(a, b) {
			if j < 0 {
				continue
			}
			if a[i] != b[j] || j <= antes {
				t.Fatalf("%v y %v: %d con %d", a, b, i, j)
			}
			antes, n = j, n+1
		}
		if n != largo(a, b) {
			t.Fatalf("%v y %v: %d de %d", a, b, n, largo(a, b))
		}
	}
	// Uno largo, que se parte por lo que solo está una vez.
	a := make([]int32, 6000)
	for i := range a {
		a[i] = int32(i % 5000) //nolint:gosec // cabe
	}
	b := slices.Concat(a[:100], a[300:4000], []int32{-1, -2, -3}, a[4000:])
	quedan := 0
	for i, j := range emparejar(a, b) {
		if j >= 0 && a[i] == b[j] {
			quedan++
		}
	}
	if quedan != len(a)-200 {
		t.Errorf("de %d quedan %d", len(a)-200, quedan)
	}
	// Y lo que se repite miles de veces no se atasca.
	if n := len(emparejar(make([]int32, 50000), make([]int32, 40001))); n != 50000 {
		t.Error(n)
	}
}

func TestCompararPorLaOperacion(t *testing.T) {
	t.Parallel()
	a, b := enHojas(t, "", palabrasSueltas("uno", 20)), enHojas(t, "", palabrasSueltas("uno", 21))
	crudo, err := ApplyCompareOperation(t.Context(), a, b, map[string]string{"modo": "lado"})
	if err != nil {
		t.Fatal(err)
	}
	var c ComparacionLado
	if err := json.Unmarshal(crudo, &c); err != nil || len(c.Cambios) != 1 || c.Cambios[0].B.Texto != "uno20" || c.Cambios[0].B.Sitios[0].Pagina != 1 {
		t.Errorf("%s %v", crudo, err)
	}
	if _, err := ApplyCompareOperation(t.Context(), a, b, map[string]string{"modo": "otro"}); err == nil {
		t.Error("un modo que no hay")
	}
}
