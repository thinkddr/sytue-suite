// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

// Lo que la web y esta app calculan por separado y tiene que salir igual. Los casos son los
// mismos JSON que lee `client/casos-comunes.test.ts`.

func casosDe[T any](t *testing.T, fichero string) T {
	t.Helper()
	crudo, err := os.ReadFile("testdata/" + fichero + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var v T
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestDatosDeTabla(t *testing.T) {
	c := casosDe[struct {
		Numeros []struct {
			Texto, Decimal string
			N              *float64
			Decimales      int
		}
		Orden []struct {
			Nombre  string
			Textos  []string
			Desc    bool
			Decimal string
			Quiere  []int
		}
		Totales []struct {
			Op, Rotulo, Decimal string
			Filas               [][]string
			Quiere              []string
		}
		CSV []struct {
			Filas  [][]string
			Quiere string
		}
		Pegado []struct {
			Nombre, Texto string
			Quiere        [][]string
		}
	}](t, "tabla_datos")
	if len(c.Numeros) < 10 || len(c.Orden) < 5 || len(c.Totales) < 5 || len(c.CSV) == 0 || len(c.Pegado) < 5 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range c.Numeros {
		n, ok := numeroDe(x.Texto, x.Decimal)
		if ok != (x.N != nil) || ok && (n.n != *x.N || n.decimales != x.Decimales) {
			t.Errorf("numeroDe(%q, %q) = %+v, %v", x.Texto, x.Decimal, n, ok)
		}
	}
	comparar := comparadorDe("es")
	for _, x := range c.Orden {
		if got := ordenDeFilas(x.Textos, x.Desc, x.Decimal, comparar); !slices.Equal(got, x.Quiere) {
			t.Errorf("%s: %v, quiero %v", x.Nombre, got, x.Quiere)
		}
	}
	for _, x := range c.Totales {
		got, ok := filaDeTotales(x.Filas, x.Op, x.Rotulo, x.Decimal)
		if ok != (x.Quiere != nil) || ok && !slices.Equal(got, x.Quiere) {
			t.Errorf("%s de %v: %q (%v), quiero %q", x.Op, x.Filas, got, ok, x.Quiere)
		}
	}
	for _, x := range c.CSV {
		if got := csvDe(x.Filas); got != x.Quiere {
			t.Errorf("CSV: %q, quiero %q", got, x.Quiere)
		}
	}
	for _, x := range c.Pegado {
		if got := tablaDeTexto(x.Texto); !slices.EqualFunc(got, x.Quiere, slices.Equal[[]string]) {
			t.Errorf("%s: %q, quiero %q", x.Nombre, got, x.Quiere)
		}
	}
}

func TestCambiarCaja(t *testing.T) {
	for _, x := range casosDe[[]struct {
		Texto, Caja, Quiere string
		Seguido             bool
	}](t, "caja") {
		if got := cambiarCaja(x.Texto, x.Caja, language.Spanish, x.Seguido); got != x.Quiere {
			t.Errorf("%s de %q: %q, quiero %q", x.Caja, x.Texto, got, x.Quiere)
		}
	}
	// En el documento: solo lo seleccionado, sin perder el formato, y la selección con él.
	d := Leer(`<p>ho<b>la mun</b>do straße</p>`)
	a, b := d.CambiarCaja(Pos{0, 9}, Pos{0, 2}, cajaTitulo, language.Spanish)
	if got := d.HTML(); got != `<p>ho<b>la Mun</b>do straße</p>` {
		t.Errorf("título: %s", got)
	}
	if a != (Pos{0, 2}) || b != (Pos{0, 9}) {
		t.Errorf("la selección queda en %v-%v", a, b)
	}
	if _, b = d.CambiarCaja(Pos{0, 0}, Pos{0, 17}, cajaMayusculas, language.German); b.O != 18 {
		t.Errorf("«ß» son dos letras: acaba en %d", b.O)
	}
}

func TestOrdenarLista(t *testing.T) {
	for _, x := range casosDe[[]struct {
		Nombre, HTML, Accion, Quiere string
		Bloque                       int
	}](t, "listas") {
		d := Leer(x.HTML)
		d.OrdenarLista(Pos{x.Bloque, 0}, x.Accion, comparadorDe("es"))
		if got := normalizar(d.HTML()); got != normalizar(x.Quiere) {
			t.Errorf("%s:\n %s\nquiero\n %s", x.Nombre, got, normalizar(x.Quiere))
		}
	}
	// El cursor va con su elemento.
	d := Leer(`<ul><li>b</li><li>a</li></ul>`)
	if p := d.OrdenarLista(Pos{0, 1}, listaAZ, comparadorDe("es")); p != (Pos{1, 1}) {
		t.Errorf("el cursor queda en %v", p)
	}
	if e, _ := Leer(`<p>a</p>`).listaEn(0); e != nil {
		t.Error("un párrafo no es una lista")
	}
}

func TestHTMLAMarkdown(t *testing.T) {
	for _, x := range casosDe[[]struct{ Nombre, HTML, Md string }](t, "a_markdown") {
		if got := htmlAMarkdown(x.HTML); got != x.Md {
			t.Errorf("%s: %q, quiero %q", x.Nombre, got, x.Md)
		}
	}
}

func TestMencionesSinEnlazar(t *testing.T) {
	casos := casosDe[[]struct {
		Nombre, Titulo, HTML, Quiere string
		Veces                        int
	}](t, "menciones")
	if len(casos) < 5 {
		t.Fatal("faltan casos comunes")
	}
	for _, x := range casos {
		d := Leer(x.HTML)
		if got := d.vecesNombrada(x.Titulo); got != x.Veces {
			t.Errorf("%s: %d veces, quiero %d", x.Nombre, got, x.Veces)
		}
		if got := d.enlazarMenciones(x.Titulo, "https://n.es/?note=1"); got != x.Veces {
			t.Errorf("%s: enlaza %d, quiero %d", x.Nombre, got, x.Veces)
		}
		if got, quiero := d.HTML(), Leer(x.Quiere).HTML(); got != quiero {
			t.Errorf("%s:\n %s\nquiero\n %s", x.Nombre, got, quiero)
		}
	}
}

func TestAtrasYAdelante(t *testing.T) {
	casos := casosDe[[]struct {
		Nombre, Quiere, Atras, Adelante string
		Pasos, Borrados                 []string
	}](t, "recorrido")
	if len(casos) < 5 {
		t.Fatal("faltan casos comunes")
	}
	donde := func(r camino, ok bool) string {
		if !ok || len(r.lugares) == 0 {
			return ""
		}
		l := r.lugares[r.i]
		return strings.TrimSuffix(l.cuaderno+"/"+l.nota, "/")
	}
	for _, x := range casos {
		existe := func(l lugar) bool { return !slices.Contains(x.Borrados, l.cuaderno) }
		var r camino
		for _, p := range x.Pasos {
			switch p {
			case "<":
				r, _ = r.paso(-1, existe)
			case ">":
				r, _ = r.paso(1, existe)
			default:
				cuaderno, nota, _ := strings.Cut(strings.TrimSuffix(p, "."), "/")
				r = r.visitar(lugar{cuaderno, nota}, strings.HasSuffix(p, "."))
			}
		}
		got := []string{donde(r, true), donde(r.paso(-1, existe)), donde(r.paso(1, existe))}
		if !slices.Equal(got, []string{x.Quiere, x.Atras, x.Adelante}) {
			t.Errorf("%s: %q, quiero %q", x.Nombre, got, []string{x.Quiere, x.Atras, x.Adelante})
		}
	}
}
