// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// cajaFlujo es un cuadro de tantos renglones, de 100 puntos y con un aire de 10 hacia el texto.
func cajaFlujo(renglones int, flota Flota) BloqueFlujo {
	borde := Borde{Grosor: 1, Color: "FF0000", Opacidad: 1}
	c := &CajaTexto{
		Recuadro: Recuadro{Relleno: [4]float64{8, 8, 8, 8}, Bordes: [4]Borde{borde, borde, borde, borde}, Fondo: "FFFF00"},
		Bloques:  []BloqueCuadro{parrafoFlujo(renglones).BloqueCuadro}, Ancho: 100, Flota: flota,
	}
	switch flota {
	case FlotaIzquierda:
		c.Margen[1] = 10
	case FlotaDerecha:
		c.Margen[3] = 10
	case SinFlotar:
	}
	return BloqueFlujo{Caja: c}
}

// seguido es un párrafo de tantas palabras de dos letras.
func seguido(palabras int) BloqueFlujo {
	b := parrafoFlujo(1)
	b.Fragmentos = []Fragmento{{Texto: strings.TrimSpace(strings.Repeat("ab ", palabras))}}
	return b
}

// equis es dónde empieza cada renglón de una página.
func equis(d *Doc, pagina int) []int {
	ts := textos(d, pagina)
	out := make([]int, 0, len(ts))
	for _, q := range ts {
		out = append(out, int(q.x+0.5))
	}
	return out
}

func TestElTextoRodeaUnCuadro(t *testing.T) {
	alto := hojaDePrueba
	alto.Alto = 500
	// Dos renglones y dos cantos de 9: 54 puntos, lo que ocupan tres renglones del texto.
	d := nuevoFlujo(t, flujoDePrueba(alto, cajaFlujo(2, FlotaIzquierda), seguido(40)))
	conforme(t, d)
	xs := equis(d, 0)
	igualEnteros(t, "a la izquierda", xs[:6], 59, 59, 160, 160, 160, 50)
	ts := textos(d, 0)
	if !casi(ts[2].y-ts[0].y, 9) {
		t.Errorf("el texto empieza %v por encima del del cuadro", ts[2].y-ts[0].y)
	}

	d = nuevoFlujo(t, flujoDePrueba(alto, cajaFlujo(2, FlotaDerecha), seguido(20), seguido(20)))
	conforme(t, d)
	if xs := equis(d, 0); xs[0] != 179 || slices.ContainsFunc(xs[2:], func(x int) bool { return x != 50 }) {
		t.Errorf("a la derecha: %v", xs)
	}
	// Los renglones de al lado son la mitad de largos.
	ls := letras(d, 0)[2:]
	if junto, solo := slices.Max(ls[:3]), slices.Max(ls[3:]); junto*2 > solo+4 || slices.Min(ls[:2])*3 < solo {
		t.Errorf("al lado caben %d letras y debajo %d", junto, solo)
	}

	// En su renglón no hay nada al lado, y centrado va en medio.
	centrado := cajaFlujo(2, SinFlotar)
	centrado.Caja.Centrada = true
	igualEnteros(t, "centrado", equis(nuevoFlujo(t, flujoDePrueba(alto, centrado, seguido(3))), 0), 50+60+9, 50+60+9, 50)
	// Dos a cada lado dejan el medio, y si no queda sitio para una palabra el texto baja.
	igualEnteros(t, "entre dos", equis(nuevoFlujo(t, flujoDePrueba(alto, cajaFlujo(1, FlotaIzquierda), cajaFlujo(1, FlotaDerecha), seguido(2))), 0), 59, 179, 50)
	// Una tabla no va al lado.
	tabla := BloqueFlujo{BloqueCuadro: BloqueCuadro{Tabla: &TablaCuadro{Columnas: []float64{1}, Filas: [][]CeldaCuadro{{{Bloques: []BloqueCuadro{seguido(1).BloqueCuadro}}}}}}}
	if ts := textos(nuevoFlujo(t, flujoDePrueba(alto, cajaFlujo(1, FlotaIzquierda), tabla)), 0); !casi(ts[0].y-ts[1].y, 18+9) {
		t.Errorf("la tabla empieza %v debajo del cuadro", ts[0].y-ts[1].y)
	}
}

var reCadena = regexp.MustCompile(`Td <([0-9A-F]*)> Tj`)

// letras son las que tiene cada renglón de una página.
func letras(d *Doc, pagina int) []int {
	cadenas := reCadena.FindAllStringSubmatch(string(d.pie(pagina)), -1)
	out := make([]int, 0, len(cadenas))
	for _, m := range cadenas {
		out = append(out, len(m[1])/4)
	}
	return out
}

// El cuadro que no cabe en lo que queda de página baja entero, y con él el texto que lo rodea; el más
// alto que la página se parte por sus renglones si va en el suyo.
func TestUnCuadroCambiaDePaginaConSuTexto(t *testing.T) {
	d := nuevoFlujo(t, flujoDePrueba(hojaDePrueba, parrafoFlujo(6), cajaFlujo(2, FlotaIzquierda), parrafoFlujo(2), parrafoFlujo(2)))
	conforme(t, d)
	igualEnteros(t, "por página", porPagina(d), 6, 6)
	igualEnteros(t, "en la segunda", equis(d, 1), 59, 59, 160, 160, 160, 50)
	if a, b := textos(d, 1), textos(nuevoFlujo(t, flujoDePrueba(hojaDePrueba, cajaFlujo(2, FlotaIzquierda), parrafoFlujo(2))), 0); a[0] != b[0] || a[2] != b[2] {
		t.Errorf("en la segunda empieza en %v y %v, y en la primera en %v y %v", a[0], a[2], b[0], b[2])
	}

	d = nuevoFlujo(t, flujoDePrueba(hojaDePrueba, cajaFlujo(12, SinFlotar), parrafoFlujo(1)))
	conforme(t, d)
	igualEnteros(t, "uno más alto que la página", porPagina(d), 7, 6)
	for i, p := range d.pages {
		if p.folio != hojaDePrueba {
			t.Errorf("la página %d mide %v", i+1, p.folio.Alto)
		}
		// Se queda abierto por donde se parte: tres lados en cada una.
		if n := strings.Count(string(d.pie(i)), " RG 1.00 w "); n != 3 {
			t.Errorf("en la página %d hay %d lados", i+1, n)
		}
		if n := strings.Count(string(d.pie(i)), "1.000 1.000 0.000 rg"); n != 1 {
			t.Errorf("en la página %d hay %d fondos", i+1, n)
		}
	}
}

func TestElTextoRodeaUnaImagen(t *testing.T) {
	alto := hojaDePrueba
	alto.Alto = 500
	imagen := func(ancho, alto float64, flota Flota) Fragmento {
		return Fragmento{Imagen: &Imagen{Datos: pngDePrueba(t, false), Ancho: ancho, Alto: alto, Flota: flota, Alt: "x"}}
	}
	con := func(b BloqueFlujo, antes []Fragmento) BloqueFlujo {
		b.Fragmentos = append(antes, b.Fragmentos...)
		return b
	}
	// 40 puntos y su aire: tres renglones, y los dos últimos son del párrafo siguiente.
	d := nuevoFlujo(t, flujoDePrueba(alto, con(seguido(1), []Fragmento{imagen(50, 40, FlotaIzquierda)}), seguido(30)))
	conforme(t, d)
	igualEnteros(t, "a la izquierda", equis(d, 0)[:4], 111, 111, 111, 50)
	// Sola en su párrafo, no ocupa.
	d = nuevoFlujo(t, flujoDePrueba(alto, parrafoFlujo(1), BloqueFlujo{BloqueCuadro: BloqueCuadro{
		Parrafo: Parrafo{Fragmentos: []Fragmento{imagen(50, 40, FlotaIzquierda)}, Tam: 12}, Interlinea: 1.5,
	}}, parrafoFlujo(1)))
	conforme(t, d)
	if ts := textos(d, 0); !casi(ts[0].y-ts[1].y, 18) || int(ts[1].x+0.5) != 111 {
		t.Errorf("el párrafo de detrás está en %v", ts[1])
	}
	// Al lado caben ocho palabras: con nueve escritas no tiene sitio en su renglón y va al lado del siguiente.
	d = nuevoFlujo(t, flujoDePrueba(alto, con(seguido(30), append(seguido(9).Fragmentos, imagen(80, 40, FlotaIzquierda), Fragmento{Texto: " "}))))
	// El primero va en tres trozos: antes de la imagen, el espacio y lo de detrás.
	igualEnteros(t, "en el siguiente", equis(d, 0)[:7], 50, 192, 195, 141, 141, 141, 50)
	// Al pie de la página, baja con su párrafo.
	d = nuevoFlujo(t, flujoDePrueba(hojaDePrueba, parrafoFlujo(6), con(seguido(1), []Fragmento{imagen(50, 40, FlotaIzquierda)})))
	igualEnteros(t, "por página", porPagina(d), 6, 1)
}
