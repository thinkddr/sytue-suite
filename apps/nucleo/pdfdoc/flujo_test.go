// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/office/folio"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/uacheck"
)

// Una hoja pequeña en la que caben justos ocho renglones de 18 puntos.
var hojaDePrueba = Folio{Ancho: 300, Alto: 8*18 + 60, Arriba: 40, Derecha: 30, Abajo: 20, Izquierda: 50}

func flujoDePrueba(f Folio, bloques ...BloqueFlujo) Flujo {
	return Flujo{Secciones: []SeccionFlujo{{Folio: f}}, Bloques: bloques}
}

// parrafoFlujo tiene tantos renglones, partidos a mano.
func parrafoFlujo(renglones int) BloqueFlujo {
	var b BloqueFlujo
	b.Tam, b.Interlinea = 12, 1.5
	b.Fragmentos = []Fragmento{{Texto: strings.TrimSuffix(strings.Repeat("fila\n", renglones), "\n")}}
	return b
}

func nuevoFlujo(t *testing.T, f Flujo) *Doc {
	t.Helper()
	d := Nuevo(Opciones{Titulo: "T", Idioma: "es", Fecha: time.Unix(0, 0)})
	d.Flujo(f)
	return d
}

func conforme(t *testing.T, d *Doc) {
	t.Helper()
	b, err := d.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if errs := uacheck.Verificar(b); len(errs) > 0 {
		t.Errorf("PDF/UA: %v", errs)
	}
}

var reTexto = regexp.MustCompile(`BT /F\d+ ([\d.]+) Tf ([\d.-]+) ([\d.-]+) Td`)

type puesto struct{ tam, x, y float64 }

// textos son los de una página, por orden: su cuerpo, dónde empiezan y su línea base.
func textos(d *Doc, i int) []puesto {
	ms := reTexto.FindAllStringSubmatch(string(d.pie(i)), -1)
	out := make([]puesto, 0, len(ms))
	for _, m := range ms {
		var q puesto
		q.tam, _ = strconv.ParseFloat(m[1], 64)
		q.x, _ = strconv.ParseFloat(m[2], 64)
		q.y, _ = strconv.ParseFloat(m[3], 64)
		out = append(out, q)
	}
	return out
}

func porPagina(d *Doc) []int {
	out := make([]int, 0, len(d.pages))
	for i := range d.pages {
		out = append(out, len(textos(d, i)))
	}
	return out
}

func igualEnteros(t *testing.T, que string, hay []int, quiero ...int) {
	t.Helper()
	if len(hay) != len(quiero) {
		t.Errorf("%s: %v, quería %v", que, hay, quiero)
		return
	}
	for i := range hay {
		if hay[i] != quiero[i] {
			t.Errorf("%s: %v, quería %v", que, hay, quiero)
			return
		}
	}
}

// Los renglones van donde dice folio, y la página mide lo que dice su sección.
func TestElFlujoRepartePorRenglones(t *testing.T) {
	d := nuevoFlujo(t, flujoDePrueba(hojaDePrueba, parrafoFlujo(20)))
	igualEnteros(t, "un párrafo de veinte", porPagina(d), 8, 8, 4)
	for i, p := range d.pages {
		if p.folio != hojaDePrueba {
			t.Errorf("la página %d mide %v", i+1, p.folio)
		}
		ts := textos(d, i)
		for k, q := range ts {
			if q.x != 50 || k > 0 && !casi(ts[k-1].y-q.y, 18) {
				t.Errorf("página %d, renglón %d en (%v, %v)", i+1, k+1, q.x, q.y)
			}
		}
		if ts[0].y != textos(d, 0)[0].y {
			t.Errorf("la página %d empieza en %v", i+1, ts[0].y)
		}
	}
	conforme(t, d)

	// Ni un renglón solo al pie ni uno solo en cabeza, y un título con lo que titula.
	igualEnteros(t, "uno solo al pie", porPagina(nuevoFlujo(t, flujoDePrueba(hojaDePrueba, parrafoFlujo(7), parrafoFlujo(4)))), 7, 4)
	igualEnteros(t, "uno solo en cabeza", porPagina(nuevoFlujo(t, flujoDePrueba(hojaDePrueba, parrafoFlujo(4), parrafoFlujo(5)))), 7, 2)
	titulo := parrafoFlujo(1)
	titulo.Rol, titulo.Unido, titulo.Entero = "H1", true, true
	igualEnteros(t, "un título", porPagina(nuevoFlujo(t, flujoDePrueba(hojaDePrueba, parrafoFlujo(6), titulo, parrafoFlujo(4)))), 6, 5)
	entero := parrafoFlujo(4)
	entero.Entero = true
	igualEnteros(t, "uno que no se parte", porPagina(nuevoFlujo(t, flujoDePrueba(hojaDePrueba, parrafoFlujo(5), entero))), 5, 4)

	// Entre dos párrafos hay el mayor de sus márgenes, no los dos.
	uno, otro := parrafoFlujo(1), parrafoFlujo(1)
	uno.Despues, otro.Antes = 10, 6
	if ts := textos(nuevoFlujo(t, flujoDePrueba(hojaDePrueba, uno, otro)), 0); !casi(ts[0].y-ts[1].y, 18+10) {
		t.Errorf("entre los dos hay %v", ts[0].y-ts[1].y)
	}
}

// Las filas combinadas van juntas a la página siguiente si caben en una; si no, cada una por su cuenta.
func TestElFlujoConFilasCombinadas(t *testing.T) {
	tabla := func(alta int) BloqueFlujo {
		celda := func(n, filas int) CeldaCuadro {
			return CeldaCuadro{RowSpan: filas, Bloques: []BloqueCuadro{parrafoFlujo(n).BloqueCuadro}}
		}
		return BloqueFlujo{BloqueCuadro: BloqueCuadro{Tabla: &TablaCuadro{Columnas: []float64{1, 1}, Filas: [][]CeldaCuadro{
			{celda(alta, 2), celda(1, 1)}, {{Cubierta: true}, celda(1, 1)},
		}}}}
	}
	d := nuevoFlujo(t, flujoDePrueba(hojaDePrueba, parrafoFlujo(5), tabla(4)))
	conforme(t, d)
	igualEnteros(t, "cuatro renglones", porPagina(d), 5, 4+2)
	if ts := textos(d, 1); len(ts) != 6 || ts[5].y <= ts[3].y { // la segunda fila, al lado del último renglón de la primera
		t.Errorf("las dos filas no van combinadas: %v", ts)
	}
	d = nuevoFlujo(t, flujoDePrueba(hojaDePrueba, tabla(12)))
	conforme(t, d)
	igualEnteros(t, "doce renglones", porPagina(d), 8+1, 4+1)
	if ts := textos(d, 1); !casi(ts[3].y-ts[4].y, 18) { // la segunda fila, debajo de lo de la primera
		t.Errorf("la segunda fila, a %v del último renglón de la primera", ts[3].y-ts[4].y)
	}
}

// Las secciones, con su papel; y la página que se salta para empezar en impar, en blanco.
func TestElFlujoCambiaDePapel(t *testing.T) {
	apaisada := Folio{Ancho: 400, Alto: 150, Arriba: 10, Derecha: 10, Abajo: 10, Izquierda: 10}
	f := flujoDePrueba(hojaDePrueba, parrafoFlujo(2), BloqueFlujo{Solo: true, Salto: folio.EnImpar, Seccion: 1}, parrafoFlujo(1),
		BloqueFlujo{Solo: true, Salto: folio.EnPagina}, BloqueFlujo{Solo: true, Salto: folio.EnPagina}, parrafoFlujo(1))
	f.Secciones = append(f.Secciones, SeccionFlujo{Folio: apaisada})
	var bandas []string
	for i := range f.Secciones {
		f.Secciones[i].Banda = func(pie bool, numero, total int, primera bool) *BloqueCuadro {
			if pie {
				return nil
			}
			bandas = append(bandas, strconv.Itoa(numero)+"/"+strconv.Itoa(total)+map[bool]string{true: " primera"}[primera])
			b := parrafoFlujo(1)
			b.Tam = 9
			return &b.BloqueCuadro
		}
	}
	f.Papel = "FFEEDD"
	d := Nuevo(Opciones{Titulo: "T", Idioma: "es"})
	f.Detras = func(f Folio) { d.Fondo(0, f.Alto, 1, 1, "FF0000") }
	d.Flujo(f)
	bandas = nil
	conforme(t, d)
	if got := strings.Join(bandas, ","); got != "1/5 primera,3/5 primera,4/5,5/5" {
		t.Errorf("encabezados en %q", got)
	}
	for i, quiero := range []Folio{hojaDePrueba, hojaDePrueba, apaisada, apaisada, apaisada} {
		p := d.pages[i]
		if p.folio != quiero {
			t.Errorf("la página %d mide %v", i+1, p.folio)
		}
		c := p.contenido.String()
		if !strings.Contains(c, "1.000 0.933 0.867 rg") {
			t.Errorf("la página %d, sin el color del papel", i+1)
		}
		if hay := strings.Contains(c, "1.000 0.000 0.000 rg"); hay != (i != 1) {
			t.Errorf("la página %d, con lo de detrás: %v", i+1, hay)
		}
	}
	if n := len(textos(d, 1)); n != 0 {
		t.Errorf("la página en blanco lleva %d textos", n)
	}
}

// Un encabezado que no cabe en el margen baja el texto, solo en sus páginas; y va pegado a él.
func TestElEncabezadoQueNoCabeBajaElTexto(t *testing.T) {
	f := flujoDePrueba(hojaDePrueba, parrafoFlujo(20))
	f.Secciones[0].Banda = func(pie bool, numero, _ int, primera bool) *BloqueCuadro {
		if pie || !primera && numero%2 == 1 {
			return nil
		}
		b := parrafoFlujo(map[bool]int{true: 4, false: 1}[primera])
		return &b.BloqueCuadro
	}
	d := nuevoFlujo(t, f)
	conforme(t, d)
	// 4 renglones, el aire de la raya y lo que lo separa del texto y del borde: 72 + 5,25 + 14,25.
	igualEnteros(t, "renglones", porPagina(d), 4+5, 1+8, 7)
	normal := textos(d, 2)[0].y
	if ts := textos(d, 0); !casi(ts[0].y, normal-51.5) {
		t.Errorf("el texto de la primera empieza en %v; el de una sin encabezado, en %v", ts[0].y, normal)
	} else if ultimo := ts[len(ts)-1].y; !casi(ultimo-ts[0].y, 18+2.25+5.25) {
		t.Errorf("del último renglón del encabezado al texto hay %v", ultimo-ts[0].y)
	}
	if ts := textos(d, 1); ts[0].y != normal {
		t.Errorf("el que cabe ha movido el texto: %v", ts[0].y)
	}
}

func casi(a, b float64) bool { return a-b < 0.02 && b-a < 0.02 }

// Una nota va al pie de la página de su llamada, bajo su raya y detrás de su párrafo para quien lee; una
// final, detrás del texto.
func TestLasNotasDelFlujo(t *testing.T) {
	llama := func(n int) BloqueFlujo {
		b := parrafoFlujo(1)
		b.Fragmentos = append(b.Fragmentos, Fragmento{Texto: strconv.Itoa(n), Indice: 1, Nota: n})
		return b
	}
	nota := func(renglones int, final bool) NotaFlujo {
		b := parrafoFlujo(renglones)
		b.Tam, b.Sangria, b.Etiqueta = 10, 20, "1."
		return NotaFlujo{BloqueCuadro: b.BloqueCuadro, Final: final}
	}
	f := flujoDePrueba(hojaDePrueba, parrafoFlujo(4), llama(2), llama(1), parrafoFlujo(2), llama(3))
	f.Notas = []NotaFlujo{nota(1, false), nota(2, false), nota(1, true), nota(1, false)}
	d := nuevoFlujo(t, f)
	conforme(t, d)
	// 144 de alto: cuatro renglones y el de la llamada (90) con dos de nota y su raya (42,75); la otra no cabe.
	igualEnteros(t, "textos", porPagina(d), 4+2+3, 2+2+2+2+2)
	for i, quiero := range [][]float64{{24, 39, 39}, {24, 24}} { // con su número, desde abajo
		ts := textos(d, i)
		for k, y := range quiero {
			if q := ts[len(ts)-1-k]; q.tam != 10 || !casi(q.y, y) {
				t.Errorf("página %d: la nota, en %v", i+1, q)
			}
		}
	}
	// Bajo el último renglón, el aire de la raya, ella y la nota: 92 − 12,75 − 11.
	if ts := textos(d, 1); ts[6].tam != 10 || !casi(ts[6].y, 68.25) {
		t.Errorf("la nota final, en %v", ts[6])
	}
	b, _ := d.Bytes()
	for _, quiero := range []string{"/IDTree << /Names [", "/S /Reference"} {
		if !strings.Contains(string(b), quiero) {
			t.Errorf("falta %s", quiero)
		}
	}
	if n := strings.Count(string(b), "/S /Note "); n != 3 { // a la cuarta no la llama nadie
		t.Errorf("%d notas", n)
	}
}

// TestElFlujoNoSeSale reparte documentos al azar: nada se pinta fuera de los márgenes de su página, ni
// se pierde, ni se repite, y la estructura es buena.
func TestElFlujoNoSeSale(t *testing.T) {
	for semilla := range uint64(150) {
		az := rand.New(rand.NewPCG(semilla, 7))
		var f Flujo
		for range 1 + az.IntN(3) {
			f.Secciones = append(f.Secciones, SeccionFlujo{Folio: Folio{
				Ancho: 200 + 200*az.Float64(), Alto: 200 + 200*az.Float64(),
				Arriba: 50 * az.Float64(), Derecha: 40 * az.Float64(), Abajo: 50 * az.Float64(), Izquierda: 40 * az.Float64(),
			}})
		}
		quiero := 0 // renglones
		parrafo := func(tope int) BloqueFlujo {
			n := 1 + az.IntN(tope)
			quiero += n
			b := parrafoFlujo(n)
			b.Despues, b.Unido, b.Entero = 6*az.Float64(), az.IntN(8) == 0, az.IntN(8) == 0
			if az.IntN(6) == 0 {
				f.Notas = append(f.Notas, NotaFlujo{BloqueCuadro: parrafoFlujo(1 + az.IntN(2)).BloqueCuadro, Final: az.IntN(4) == 0})
				quiero += 1 + strings.Count(f.Notas[len(f.Notas)-1].Fragmentos[0].Texto, "\n") + 1
				b.Fragmentos = append(b.Fragmentos, Fragmento{Texto: "*", Indice: 1, Nota: len(f.Notas)})
			}
			return b
		}
		repetidas := 0
		for seccion := range f.Secciones {
			if seccion > 0 {
				f.Bloques = append(f.Bloques, BloqueFlujo{Solo: true, Salto: []folio.Salto{folio.EnPagina, folio.EnImpar, folio.EnPar}[az.IntN(3)], Seccion: seccion})
			}
			for range 1 + az.IntN(12) {
				if az.IntN(4) > 0 {
					f.Bloques = append(f.Bloques, parrafo(12))
					continue
				}
				tabla := &TablaCuadro{Columnas: []float64{1, 2}}
				titulo := az.IntN(2) == 0
				for i := range 1 + az.IntN(12) {
					fila := make([]CeldaCuadro, 2)
					for j := range fila {
						fila[j] = CeldaCuadro{Encabezado: titulo && i == 0, Margen: [4]float64{3, 3, 3, 3}, Bordes: [4]Borde{{Grosor: 1, Color: "000000", Opacidad: 1}}}
						tope := 3
						if az.IntN(10) == 0 {
							tope = 30
						}
						fila[j].Bloques = []BloqueCuadro{parrafo(tope).BloqueCuadro}
					}
					if titulo && i == 0 {
						repetidas += len(fila)
					}
					tabla.Filas = append(tabla.Filas, fila)
				}
				f.Bloques = append(f.Bloques, BloqueFlujo{BloqueCuadro: BloqueCuadro{Tabla: tabla}})
			}
		}
		d := nuevoFlujo(t, f)
		hay := 0
		for i, p := range d.pages {
			for _, q := range textos(d, i) {
				hay++
				if q.y < p.folio.Abajo-1 || q.y > p.folio.Alto-p.folio.Arriba || q.x < p.folio.Izquierda-0.01 {
					t.Errorf("semilla %d, página %d: un renglón en (%v, %v) de %v", semilla, i+1, q.x, q.y, p.folio)
				}
			}
		}
		// Los títulos de una tabla se pueden pintar más de una vez; lo demás, una.
		if hay < quiero || repetidas == 0 && hay != quiero {
			t.Errorf("semilla %d: %d renglones, quería %d", semilla, hay, quiero)
		}
		conforme(t, d)
	}
}
