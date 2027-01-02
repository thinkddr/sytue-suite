// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/nucleo/office/folio"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestSeccionesDeHoja pasa los casos de la web (docus-secciones.json).
func TestSeccionesDeHoja(t *testing.T) {
	crudo, err := os.ReadFile("../../../../frontend/packages/office/test/vectores/docus-secciones.json")
	if err != nil {
		t.Fatal(err)
	}
	type lado struct {
		Distinta            bool
		Primera, Impar, Par *string
	}
	type seccion struct {
		Salto           *string
		Papel           [2]float32
		Margenes        [4]float32
		Desde           *int
		Formato, Texto  string
		Encabezado, Pie lado
	}
	var v struct {
		Casos []struct {
			Nombre, HTML string
			Secciones    []seccion
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Casos) < 15 {
		t.Fatalf("solo hay %d casos", len(v.Casos))
	}
	for _, c := range v.Casos {
		t.Run(c.Nombre, func(t *testing.T) {
			d := Parse(c.HTML)
			ss := d.SeccionesDeHoja()
			textos := make([][]string, len(ss))
			for _, b := range d.Bloques() {
				if txt := b.TextoLeido(0, 1000); b.Region == "" && txt != "" {
					textos[b.Seccion] = append(textos[b.Seccion], txt)
				}
			}
			salen := make([]seccion, len(ss))
			for i := range ss {
				s := &ss[i]
				de := func(clase string, primera, par bool) *string {
					r := s.Region(clase, primera, par)
					if !r.Hay() {
						return nil
					}
					txt := textoDe(r.nodo)
					return &txt
				}
				mira := func(clase string) lado {
					return lado{s.distinta[indiceDeClase(clase)], de(clase, true, false), de(clase, false, false), de(clase, false, true)}
				}
				salen[i] = seccion{
					Papel: [2]float32{s.Pagina.Ancho, s.Pagina.Alto}, Margenes: s.Pagina.Margenes, Desde: s.Desde, Formato: s.Formato(),
					Texto: strings.Join(textos[i], " "), Encabezado: mira(Encabezado), Pie: mira(Pie),
				}
				if s.Salto != "" {
					salto := string(s.Salto)
					salen[i].Salto = &salto
				}
			}
			if !reflect.DeepEqual(salen, c.Secciones) {
				a, _ := json.Marshal(salen)
				b, _ := json.Marshal(c.Secciones)
				t.Errorf("salen\n%s\ny son\n%s", a, b)
			}
		})
	}
}

// corto es el folio en corto, como en las pruebas de la web: `p uno | #pagina 1123x794 | H first …`.
func corto(d *Documento) string {
	var out []string
	for n := d.raiz.FirstChild; n != nil; n = n.NextSibling {
		texto := textoDe(n)
		switch {
		case tieneMarcaDeHoja(n):
			s := "#" + atributo(n, "data-sytue-hoja") + " " + atributo(n, "data-width") + "x" + atributo(n, "data-height")
			if v := atributo(n, "data-desde"); v != "" {
				s += " desde " + v
			}
			out = append(out, s)
		case regionDe(n) != "":
			s := map[string]string{Encabezado: "H", Pie: "F"}[regionDe(n)]
			if tieneAtributo(n, "data-first-page-different") {
				s += "*"
			}
			if v := cualDe(n, regionDe(n)).valor(); v != "" {
				s += " " + v
			}
			if texto != "" {
				s += ": " + texto
			}
			out = append(out, s)
		default:
			out = append(out, strings.TrimSpace(n.Data+" "+texto))
		}
	}
	return strings.Join(out, " | ")
}

// en es el bloque cuyo texto contiene eso, y dónde.
func en(t *testing.T, d *Documento, busca string) (bs []Bloque, i, pos int) {
	t.Helper()
	bs = d.Bloques()
	i = slices.IndexFunc(bs, func(b Bloque) bool { return b.Region == "" && strings.Contains(b.Texto(), busca) })
	if i < 0 {
		t.Fatalf("no está «%s»", busca)
	}
	antes, _, _ := strings.Cut(bs[i].Texto(), busca)
	return bs, i, len([]rune(antes))
}

func queda(t *testing.T, d *Documento, quiero string) {
	t.Helper()
	if got := corto(d); got != quiero {
		t.Errorf("queda\n%s\ny se esperaba\n%s", got, quiero)
	}
	if !d.Editable() || !d.Guardable() {
		t.Errorf("no se puede guardar: %s", d.HTML())
	}
}

func TestPartirEnSecciones(t *testing.T) {
	partir := func(d *Documento, busca string, tras int, salto folio.Salto) Lugar {
		t.Helper()
		bs, i, pos := en(t, d, busca)
		l, ok := d.PartirSeccion(bs, i, pos+tras, salto)
		if !ok {
			t.Fatal("no se ha partido")
		}
		return l
	}
	d := Parse(`<p>uno dos</p><p>tres</p>`)
	l := partir(d, "dos", 0, folio.EnImpar)
	queda(t, d, "p uno | #impar 794x1123 | p dos | p tres")
	if i := indice(d.Bloques(), l); i != 2 {
		t.Errorf("el cursor queda en el bloque %d", i)
	}
	if ss := d.SeccionesDeHoja(); len(ss) != 2 || !ss[1].Vinculada() || ss[0].Vinculada() {
		t.Errorf("las secciones: %+v", ss)
	}
	// En un extremo del párrafo no deja uno vacío, y al final abre uno donde escribir.
	d = Parse(`<p>uno</p><p>dos</p>`)
	partir(d, "dos", 0, folio.EnPagina)
	queda(t, d, "p uno | #pagina 794x1123 | p dos")
	partir(d, "dos", 3, folio.EnPar)
	queda(t, d, "p uno | #pagina 794x1123 | p dos | #par 794x1123 | p")
	// Una tabla no se parte: la sección empieza detrás.
	d = Parse(`<table><tbody><tr><td><p>celda</p></td></tr></tbody></table><p>dos</p>`)
	partir(d, "celda", 0, folio.EnPagina)
	queda(t, d, "table celda | #pagina 794x1123 | p dos")
	// El pie del final sigue siendo de lo de delante, y lo de detrás lo hereda.
	d = Parse(`<div data-doc-header="">A</div><p>uno</p><p>dos</p><div data-doc-footer="">Pie</div>`)
	partir(d, "dos", 0, folio.EnPagina)
	queda(t, d, "H: A | F: Pie | p uno | #pagina 794x1123 | p dos")
	// Desde una nota al pie o un encabezado, detrás del último texto.
	d = Parse(`<p>uno</p><section data-footnotes=""><hr><ol><li id="fn-1" value="1">nota</li></ol></section>`)
	partir(d, "nota", 0, folio.EnPagina)
	queda(t, d, "p uno | #pagina 794x1123 | p | section nota")
	// El papel es el de la sección en la que se parte, y el de una se cambia sin tocar las demás.
	d = Parse(`<p>uno</p><p>dos</p>`)
	partir(d, "dos", 0, folio.EnPagina)
	d.PonerPapel(1, &PaginaDoc{Ancho: 1123, Alto: 794, Margenes: [4]float32{40, 50, 60, 70}})
	partir(d, "dos", 3, folio.EnPagina)
	queda(t, d, "p uno | #pagina 1123x794 | p dos | #pagina 1123x794 | p")
	if m := d.SeccionesDeHoja()[2].Pagina.Margenes; m != [4]float32{40, 50, 60, 70} {
		t.Errorf("los márgenes de la nueva: %v", m)
	}
	// Borrarla junta las dos.
	d = Parse(`<p>uno</p><p>dos</p>`)
	partir(d, "dos", 0, folio.EnPagina)
	bs, i, _ := en(t, d, "dos")
	if _, _, ok := d.Fundir(bs, i); !ok {
		t.Error("Retroceso al principio de la sección la quita")
	}
	queda(t, d, "p uno | p dos")
}

func TestEncabezadosDeSeccion(t *testing.T) {
	marca := renderizar(nuevaMarcaDeHoja(folio.EnPagina, &PaginaDoc{Ancho: 794, Alto: 1123, Margenes: [4]float32{96, 96, 96, 96}}))
	d := Parse(`<div data-doc-header="">A</div><p>uno</p>`)
	d.AlternarPrimeraDistinta(0)
	queda(t, d, "H*: A | H first | p uno")
	d.AlternarPrimeraDistinta(0)
	queda(t, d, "H: A | p uno")
	d = Parse(`<div data-doc-header="" data-first-page-different="">A</div><div data-doc-header="first">Portada</div><p>uno</p>`)
	d.AlternarPrimeraDistinta(0)
	queda(t, d, "H: A | H first: Portada | p uno")

	d = Parse(`<div data-doc-header="">A</div><p>uno</p>` + marca + `<div data-doc-header="">B</div><p>dos</p>`)
	d.AlternarPares()
	queda(t, d, "H: A | H even | p uno | #pagina 794x1123 | H: B | H even | p dos")
	d.AlternarPares()
	queda(t, d, "H: A | p uno | #pagina 794x1123 | H: B | p dos")

	d = Parse(`<div data-doc-header="">A</div><p>uno</p>` + marca + `<p>dos</p>`)
	if d.AlternarVinculo(0) {
		t.Error("la primera no tiene anterior")
	}
	d.AlternarVinculo(1)
	queda(t, d, "H: A | p uno | #pagina 794x1123 | H: A | p dos")
	d.AlternarVinculo(1)
	queda(t, d, "H: A | p uno | #pagina 794x1123 | p dos")
	// Pedir el encabezado de una que usa el de la anterior lleva a ese; el pie, si no hay, va a la primera.
	if l, ok := d.Region(Encabezado, 1); !ok || indice(d.Bloques(), l) != 0 {
		t.Error("el encabezado de la segunda es el de la primera")
	}
	if _, ok := d.Region(Pie, 1); !ok {
		t.Error("no se ha creado el pie")
	}
	queda(t, d, "H: A | F | p uno | #pagina 794x1123 | p dos")
}

// TestQuitarElSaltoDeSeccion: Retroceso al principio de una sección, o Suprimir al final de la de delante,
// quita su marca con los encabezados que tuviera; en la primera, bajo su encabezado, no hace nada.
// Los mismos casos que `borrarSalto` (docus-salto-seccion.json).
func TestQuitarElSaltoDeSeccion(t *testing.T) {
	var casos []struct {
		Que, HTML, Tecla string
		En               int
		Queda            string
	}
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/docus-salto-seccion.json")), &casos); err != nil {
		t.Fatal(err)
	}
	for _, c := range casos {
		d := Parse(c.HTML)
		bs := d.Bloques()
		i := slices.IndexFunc(bs, func(b Bloque) bool {
			return b.Region == "" && b.Tipo.EsTexto() && string(b.Editar().runas) == strconv.Itoa(c.En)
		})
		if c.Tecla == "Backspace" {
			d.Fundir(bs, i)
		} else {
			d.Unir(bs, i+1)
		}
		if got := d.HTML(); got != c.Queda {
			t.Errorf("%s: queda %s y se esperaba %s", c.Que, got, c.Queda)
		}
	}
}

func TestNumerarSeccion(t *testing.T) {
	marca := renderizar(nuevaMarcaDeHoja(folio.EnPagina, &PaginaDoc{Ancho: 794, Alto: 1123, Margenes: [4]float32{96, 96, 96, 96}}))
	d := Parse(`<div data-doc-footer=""><span data-page-field="lower-roman 1" style="white-space:nowrap">i</span></div><p>uno</p>` + marca + `<p>dos</p>`)
	d.Numerar(1, "lower-roman 4") // con el mismo formato no hace falta un pie propio
	queda(t, d, "F: i | p uno | #pagina 794x1123 desde 4 | p dos")
	d.Numerar(1, "upper-roman 1")
	queda(t, d, "F: i | p uno | #pagina 794x1123 desde 1 | F: I | p dos")
	d.Numerar(1, "upper-roman sigue")
	queda(t, d, "F: i | p uno | #pagina 794x1123 | F: I | p dos")
	if ss := d.SeccionesDeHoja(); ss[0].Formato() != "lower-roman" || ss[1].Formato() != "upper-roman" || !ss[1].ConNumero() {
		t.Errorf("los formatos: %s y %s", ss[0].Formato(), ss[1].Formato())
	}
}

func renderizar(n *html.Node) string {
	var b strings.Builder
	escribir(&b, n)
	return b.String()
}
