// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"regexp"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
)

func columnasFlujo(n int, bs ...BloqueFlujo) BloqueFlujo {
	c := &ColumnasFlujo{N: n, Hueco: 20}
	for _, b := range bs {
		c.Bloques = append(c.Bloques, b.BloqueCuadro)
	}
	return BloqueFlujo{Columnas: c}
}

// enCada son los renglones de cada columna de una página.
func enCada(d *Doc, pagina int) []int {
	grupos := strings.Split(string(d.pie(pagina)), "q\n")[1:]
	out := make([]int, 0, len(grupos))
	for _, g := range grupos {
		out = append(out, strings.Count(g, " Td "))
	}
	return out
}

func TestLasColumnasAcabanALaPar(t *testing.T) {
	alto := hojaDePrueba
	alto.Alto = 500
	titulo := parrafoFlujo(1)
	titulo.Rol = "H1"
	alLado := cajaFlujo(3, FlotaIzquierda)
	alLado.Caja.Ancho = 50
	for nombre, c := range map[string]struct {
		n      int
		bs     []BloqueFlujo
		quiero []int
	}{
		"dos":                          {2, []BloqueFlujo{parrafoFlujo(10)}, []int{5, 5}},
		"tres":                         {3, []BloqueFlujo{parrafoFlujo(10)}, []int{4, 4, 2}},
		"una de más":                   {2, []BloqueFlujo{parrafoFlujo(5)}, []int{3, 2}},
		"tres renglones no se parten":  {2, []BloqueFlujo{parrafoFlujo(3)}, []int{3}},
		"ni queda uno solo":            {2, []BloqueFlujo{parrafoFlujo(1), parrafoFlujo(4)}, []int{3, 2}},
		"el título va con lo que abre": {2, []BloqueFlujo{parrafoFlujo(3), titulo, parrafoFlujo(4)}, []int{3, 5}},
		"un cuadro va entero":          {2, []BloqueFlujo{parrafoFlujo(1), cajaFlujo(6, SinFlotar)}, []int{1, 6}},
		"y con lo que lo rodea":        {2, []BloqueFlujo{alLado, parrafoFlujo(8)}, []int{3 + 4, 4}},
	} {
		d := nuevoFlujo(t, flujoDePrueba(alto, columnasFlujo(c.n, c.bs...)))
		conforme(t, d)
		igualEnteros(t, nombre, enCada(d, 0), c.quiero...)
	}

	// Cada una empieza a su distancia: 220 de ancho, dos columnas de 100 y 20 de hueco.
	d := nuevoFlujo(t, flujoDePrueba(alto, parrafoFlujo(1), columnasFlujo(2, parrafoFlujo(4)), parrafoFlujo(1)))
	if s := string(d.pie(0)); strings.Count(s, " cm\n") != 1 || !strings.Contains(s, "1.00000 0.00000 0.00000 1.00000 120.00 0.00 cm") {
		t.Errorf("la segunda columna no está a 120:\n%s", s)
	}
	// Lo de debajo empieza donde acaban: un renglón, dos de columnas y otro.
	if ts := textos(d, 0); len(ts) != 6 || !casi(ts[0].y-ts[5].y, 3*18) || !casi(ts[1].y, ts[3].y) {
		t.Errorf("los renglones están en %v", ts)
	}
}

// Las que no caben en una página la llenan y siguen en la otra, donde acaban a la par.
func TestLasColumnasSiguenEnOtraPagina(t *testing.T) {
	d := nuevoFlujo(t, flujoDePrueba(hojaDePrueba, columnasFlujo(2, parrafoFlujo(40)), parrafoFlujo(1)))
	conforme(t, d)
	igualEnteros(t, "la primera", enCada(d, 0), 8, 8)
	igualEnteros(t, "la segunda", enCada(d, 1), 8, 8)
	igualEnteros(t, "la tercera", enCada(d, 2), 4, 4+1)
}

func TestElBordeDeUnParrafo(t *testing.T) {
	borde := Borde{Grosor: 1, Color: "FF0000", Opacidad: 1}
	b := parrafoFlujo(12)
	b.Recuadro = &Recuadro{Relleno: [4]float64{8, 8, 8, 8}, Bordes: [4]Borde{borde, borde, borde, borde}, Fondo: "FFFF00"}
	b.Sangria = 20
	// Se parte entre páginas, y queda abierto por donde se parte: con un canto caben siete.
	d := nuevoFlujo(t, flujoDePrueba(hojaDePrueba, b))
	conforme(t, d)
	igualEnteros(t, "por página", porPagina(d), 7, 5)
	for i := range d.pages {
		s := string(d.pie(i))
		if lados, fondos := strings.Count(s, " RG 1.00 w "), strings.Count(s, "1.000 1.000 0.000 rg"); lados != 3 || fondos != 1 {
			t.Errorf("en la página %d hay %d lados y %d fondos", i+1, lados, fondos)
		}
		if x := textos(d, i)[0].x; !casi(x, 50+20+9) {
			t.Errorf("en la página %d el texto empieza en %v", i+1, x)
		}
	}
	// Y entre columnas.
	d = nuevoFlujo(t, flujoDePrueba(hojaDePrueba, columnasFlujo(2, b)))
	igualEnteros(t, "en columnas", enCada(d, 0), 6, 6)
	if n := strings.Count(string(d.pie(0)), " RG 1.00 w "); n != 6 {
		t.Errorf("en columnas hay %d lados", n)
	}
}

func TestIrAUnSitioDelDocumento(t *testing.T) {
	enlace := parrafoFlujo(1)
	enlace.Fragmentos = []Fragmento{{Texto: "ir", Destino: "aqui"}, {Texto: " y "}, {Texto: "nada", Destino: "no está"}}
	titulo := func(rol, texto string) BloqueFlujo {
		b := parrafoFlujo(1)
		b.Rol, b.Destino, b.Fragmentos = rol, "aqui", []Fragmento{{Texto: texto}}
		return b
	}
	d := nuevoFlujo(t, flujoDePrueba(hojaDePrueba, enlace, titulo("H1", "Uno"), titulo("H2", "Uno A"), parrafoFlujo(3), titulo("H2", "Uno B"), titulo("H1", "Dos")))
	conforme(t, d)
	pdf, err := d.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	s := string(pdf)
	pagina := regexp.MustCompile(`/Kids \[(\d+ 0 R)`).FindStringSubmatch(s)[1]
	// El enlace va al primero con ese nombre, que es el segundo renglón; el que no lleva a nada, al principio.
	arriba := hojaDePrueba.Alto - hojaDePrueba.Arriba
	for _, quiero := range []string{
		"/Contents (ir) /StructParent 1 /Dest [" + pagina + " /XYZ 50.00 " + ftoa(arriba-18) + " null]",
		"/Contents (nada) /StructParent 2 /Dest [" + pagina + " /XYZ 0.00 " + ftoa(hojaDePrueba.Alto) + " null]",
	} {
		if !strings.Contains(s, quiero) {
			t.Errorf("falta %s en %q", quiero, regexp.MustCompile(`/Contents \(.*`).FindAllString(s, -1))
		}
	}
	// El panel: Uno, con Uno A y Uno B dentro, y Dos.
	num := func(texto string) string {
		return regexp.MustCompile(`(\d+ 0) obj\n<< /Title \(` + texto + `\)`).FindStringSubmatch(s)[1] + " R"
	}
	uno, a, b, dos := num("Uno"), num("Uno A"), num("Uno B"), num("Dos")
	for _, quiero := range []string{
		"/Type /Outlines /First " + uno + " /Last " + dos + " /Count 2 >>",
		"/First " + a + " /Last " + b + " /Count -2 /Next " + dos + " >>",
		"/Parent " + uno + " /Next " + b + " >>",
		"/Parent " + uno + " /Prev " + a + " >>",
	} {
		if !strings.Contains(s, quiero) {
			t.Errorf("en el panel falta %s", quiero)
		}
	}
}

func TestElEspaciadoYLasVersalitas(t *testing.T) {
	con := func(f Fragmento) *Doc {
		b := parrafoFlujo(1)
		b.Fragmentos = []Fragmento{f, {Texto: "|"}}
		d := nuevoFlujo(t, flujoDePrueba(hojaDePrueba, b))
		conforme(t, d)
		return d
	}
	sigue := func(d *Doc) float64 { ts := textos(d, 0); return ts[len(ts)-1].x }
	normal, ancho := sigue(con(Fragmento{Texto: "abcd"})), con(Fragmento{Texto: "abcd", Espaciado: 3})
	if !casi(sigue(ancho)-normal, 12) {
		t.Errorf("cuatro letras a 3 puntos ocupan %v de más", sigue(ancho)-normal)
	}
	if s := string(ancho.pie(0)); !strings.Contains(s, " 3.00 Tc <") || !strings.Contains(s, "Tj 0 Tc ET") {
		t.Errorf("el espaciado no se pone y se quita: %s", s)
	}
	// «Aßb» son una A del cuerpo y S, S y B al 70 %.
	ts := textos(con(Fragmento{Texto: "Aßb", Versalitas: true}), 0)
	if len(ts) != 3 || !casi(ts[0].tam, 12) || !casi(ts[1].tam, 8.4) {
		t.Fatalf("los trozos son %v", ts)
	}
	if grandes := sigue(con(Fragmento{Texto: "ASSB"})); !casi(ts[2].x-ts[1].x, (grandes-ts[1].x)*parteVersalitas) {
		t.Errorf("las pequeñas ocupan %v", ts[2].x-ts[1].x)
	}
}

// Los efectos van debajo de su letra, como artefactos y sin nada que leer: el texto está una sola vez en
// lo que se copia y se oye.
func TestLosEfectosDeUnaLetra(t *testing.T) {
	cuenta := func(f Fragmento) (*Doc, string) {
		d := Nuevo(Opciones{Titulo: "x"})
		f.Texto = "Aro"
		d.Parrafo(Parrafo{Fragmentos: []Fragmento{f}, Tam: 12})
		conforme(t, d)
		return d, d.cur.contenido.String()
	}
	_, nada := cuenta(Fragmento{})
	if strings.Count(nada, " Tj") != 1 {
		t.Fatalf("sin efectos se escribe una vez:\n%s", nada)
	}
	d, con := cuenta(Fragmento{
		Color: "FFFFFF", Contorno: efectos.Contorno{Px: 1.5, Color: "DC2626"},
		Sombra: efectos.Sombra{X: 1.5, Y: 1.5, Desenfoque: 2, Color: "94A3B8"},
	})
	if n := strings.Count(con, " Tj"); n != capasDeSombra+3 {
		t.Errorf("cuatro capas, la sombra, el contorno y la letra; hay %d", n)
	}
	if n := strings.Count(con, "/Span <</ActualText <FEFF>>> BDC"); n != capasDeSombra+2 {
		t.Errorf("las copias no se leen; hay %d de %d", n, capasDeSombra+2)
	}
	letra := strings.LastIndex(con, " Tj")
	if fin := strings.LastIndex(con, "/Artifact BMC"); fin < 0 || strings.LastIndex(con[:letra], "EMC") < fin {
		t.Errorf("la letra va encima y fuera del artefacto:\n%s", con)
	}
	if !strings.Contains(con, "0.863 0.149 0.149 RG 1.50 w 1 j 2 Tr") {
		t.Errorf("el contorno se traza entero y la letra tapa su mitad:\n%s", con)
	}
	if len(d.estados) != 2 {
		t.Errorf("dos opacidades, la de las capas y la de la sombra: %v", d.estados)
	}
}
