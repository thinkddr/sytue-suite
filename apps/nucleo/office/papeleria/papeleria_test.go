// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package papeleria

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const vectores = "../../../frontend/packages/office/test/vectores/docus-papeleria.json"

// casoPieza es una pieza y todo lo que se calcula de ella: lo mismo aquí y en la web.
type casoPieza struct {
	Valor     string     `json:"valor"`
	Pieza     *Pieza     `json:"pieza,omitempty"` // sin ella, no se entiende
	Canonico  string     `json:"canonico,omitempty"`
	Anchos    []float64  `json:"anchos,omitempty"`
	Altos     []float64  `json:"altos,omitempty"`
	Margenes  [4]float64 `json:"margenes"`
	PorHoja   int        `json:"porHoja,omitempty"`
	Tabla     string     `json:"tabla,omitempty"`
	Impresion string     `json:"impresion,omitempty"`
}

type casoTexto struct {
	Texto string `json:"texto"`
	HTML  string `json:"html"`
}

type casoCelda struct {
	HTML  string `json:"html"`
	Texto string `json:"texto"`
}

type casoCombinar struct {
	Valor     string              `json:"valor"`
	Celdas    []string            `json:"celdas"`
	Registros []map[string]string `json:"registros"`
	HTML      string              `json:"html"`
}

type fichero struct {
	Medidas  []string       `json:"medidas"`
	Sobres   []string       `json:"sobres"`
	Piezas   []casoPieza    `json:"piezas"`
	Campos   []string       `json:"campos"`
	Textos   []casoTexto    `json:"textos"`
	Celdas   []casoCelda    `json:"celdas"`
	Combinar []casoCombinar `json:"combinar"`
}

var valores = []string{
	"etiquetas 210 297 70 37 3 8 0 0 0 0.5", "etiquetas 210 297 63.5 38.1 3 7 2.5 0 7.25 15.15",
	"etiquetas 210 297 52.5 29.7 4 10 0 0 0 0", "etiquetas 215.9 279.4 66.7 25.4 3 10 3.2 1.5 4.8 5",
	"etiquetas 210 297 105 148.5 2 2 0 0 0 0", "etiquetas 100 150 90 140 1 1 0 0 5 5",
	"sobre 220 110 110 55", "sobre 162 114 70.25 50", " sobre  324 229 162 114.5 ",
	// Lo que no se entiende o no cabe.
	"", "sobre", "sobre 220 110", "sobre 220 110 10 55", "sobre 220 110 110 95", "sobre 20 110 10 55", "carta 1 2 3 4",
	"etiquetas 210 297 70 37 4 8 0 0 0 0", "etiquetas 210 297 70 37 3 9 0 0 0 0", "etiquetas 210 297 70 37 3.5 8 0 0 0 0",
	"etiquetas 210 297 70 37 0 8 0 0 0 0", "etiquetas 210 297 70 37 3 8 0 0 0 -1", "etiquetas 210 297 7e1 37 3 8 0 0 0 0",
	"etiquetas 210 297 NaN 37 3 8 0 0 0 0", "etiquetas 9999 297 70 37 3 8 0 0 0 0", "etiquetas 210 297 70 37 3 8 0 0 0 0.5 1",
	"etiquetas 210 297 5 5 3 8 0 0 0 0",
}

var (
	campos = []string{"Nombre", "Dirección", `R&D <"x">`}
	textos = []string{
		"", " \n ", "Ana", "Ana López\nCalle Mayor, 1\n28001 Madrid\n", "«Nombre»\n«Dirección»\n\n«Otro» & «R&D <\"x\">»",
		"a «Nombre» b", "<b>no</b>\r\n'x'", "«Nombre", "««Nombre»»",
	}
	celdas = []string{
		"<br>", "Ana", "Ana<br>Calle 1<br>", "<p>Ana</p><p><br></p><p>28001&nbsp;<b>Madrid</b></p><p><br></p>",
		"<p>a<br>b</p>c", "<ul><li>uno</li><li>dos</li></ul>", "<p>1 &lt; 2 " + Ficha("Nombre") + "</p>",
	}
	registros = []map[string]string{
		{"Nombre": "Ana & Cía", "Dirección": "Calle 1"},
		{"Nombre": "<b>Luis</b>", "Dirección": ""},
		{"Nombre": "Eva", "Dirección": "Calle 3"},
		{"Nombre": " ", "Dirección": ""},
		{"Dirección": "Calle 5"},
	}
	plantilla = Lineas("«Nombre»\n«Dirección»\nEspaña", campos)
	combinar  = []casoCombinar{
		{Valor: "etiquetas 210 297 105 148.5 2 2 0 0 0 0", Celdas: []string{plantilla, plantilla, plantilla, plantilla}, Registros: registros},
		// Cada etiqueta con lo suyo, sin campos en una y con el campo suelto en otra.
		{Valor: "etiquetas 210 297 210 148.5 1 2 0 0 0 0", Celdas: []string{"<b>" + Ficha("Nombre") + "</b>", "Fija"}, Registros: registros[:3]},
		{Valor: "etiquetas 210 297 210 148.5 1 2 0 0 0 0", Celdas: []string{Lineas("«Dirección»", campos), ""}, Registros: registros[1:2]},
		// Una hoja empezada: la primera ya está gastada, y en la segunda hoja no falta ninguna.
		{Valor: "etiquetas 210 297 105 148.5 2 2 0 0 0 0", Celdas: []string{"", plantilla, "<b>" + Ficha("Nombre") + "</b>", plantilla}, Registros: registros},
		// Toda en blanco: no hay ninguna gastada.
		{Valor: "etiquetas 210 297 210 148.5 1 2 0 0 0 0", Celdas: []string{"", "<p><br></p>"}, Registros: registros[:3]},
		{Valor: "sobre 220 110 110 55", Celdas: []string{Lineas("Sytue\nMadrid", nil), plantilla}, Registros: registros[:2]},
		// Un origen vacío deja lo que hay: dos sobres y un remite.
		{Valor: "sobre 220 110 110 55", Celdas: []string{"a", "b", "c", "d", "e"}, Registros: []map[string]string{}},
	}
)

func calcular(valor string) casoPieza {
	c := casoPieza{Valor: valor}
	p, ok := Leer(valor)
	if !ok {
		return c
	}
	c.Pieza, c.Canonico, c.Anchos, c.Altos, c.Margenes, c.PorHoja = &p, p.String(), p.Anchos(), p.Altos(), p.Margenes(), p.PorHoja()
	if p.PorHoja() < 30 {
		c.Tabla = p.Tabla([]string{"uno", "", "tres"})
	}
	c.Impresion = p.EstiloDeImpresion()
	return c
}

func arbol(t *testing.T, s string) *html.Node {
	t.Helper()
	ns, err := html.ParseFragment(strings.NewReader(s), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		t.Fatal(err)
	}
	raiz := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	for _, n := range ns {
		raiz.AppendChild(n)
	}
	return raiz
}

func dentro(t *testing.T, raiz *html.Node) string {
	t.Helper()
	var b strings.Builder
	for h := range raiz.ChildNodes() {
		if err := html.Render(&b, h); err != nil {
			t.Fatal(err)
		}
	}
	return b.String()
}

func combinado(t *testing.T, c casoCombinar) string {
	t.Helper()
	p, ok := Leer(c.Valor)
	if !ok {
		t.Fatal(c.Valor)
	}
	raiz := arbol(t, p.Tabla(c.Celdas))
	tabla, q, ok := En(raiz)
	if !ok || q != p {
		t.Fatalf("la tabla no se reconoce: %+v", q)
	}
	Combinar(tabla, q, c.Registros)
	if _, ok := DeTabla(tabla); !ok {
		t.Fatal("combinada, deja de ser la pieza")
	}
	if hay := len(Celdas(tabla, p)); hay%p.PorHoja() != 0 || p.Sobre && hay%2 != 0 {
		t.Fatalf("%d celdas con texto", hay)
	}
	return dentro(t, raiz)
}

// Los vectores que comparte con `test/docs-papeleria.test.ts`. Con SYTUE_ACTUALIZAR=1 se reescriben.
func TestVectores(t *testing.T) {
	es := fichero{Campos: campos}
	for _, m := range Medidas {
		es.Medidas = append(es.Medidas, m.String())
	}
	for _, s := range Sobres {
		es.Sobres = append(es.Sobres, s.Nombre+"|"+SobreDe(s.Ancho, s.Alto).String())
	}
	for _, v := range valores {
		es.Piezas = append(es.Piezas, calcular(v))
	}
	for _, x := range textos {
		es.Textos = append(es.Textos, casoTexto{x, Lineas(x, campos)})
	}
	for _, x := range celdas {
		es.Celdas = append(es.Celdas, casoCelda{x, Texto(arbol(t, x))})
	}
	for _, c := range combinar {
		c.HTML = combinado(t, c)
		es.Combinar = append(es.Combinar, c)
	}
	if os.Getenv("SYTUE_ACTUALIZAR") != "" {
		var b strings.Builder
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		e.SetIndent("", "  ")
		if err := e.Encode(es); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.FromSlash(vectores), []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	datos, err := os.ReadFile(filepath.FromSlash(vectores))
	if err != nil {
		t.Fatal(err)
	}
	var no fichero
	if err := json.Unmarshal(datos, &no); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(es, no) {
		t.Error("los vectores no son los de hoy: SYTUE_ACTUALIZAR=1 go test los reescribe")
	}
}

// Las medidas que se ofrecen caben, y se leen como se escriben.
func TestLasMedidasQueSeOfrecen(t *testing.T) {
	piezas := append([]Pieza{}, Medidas...)
	for _, s := range Sobres {
		piezas = append(piezas, SobreDe(s.Ancho, s.Alto))
	}
	for _, p := range piezas {
		q, ok := Leer(p.String())
		if !ok || q != p {
			t.Errorf("%s: %v %+v", p, ok, q)
		}
		m := p.Margenes()
		// Las filas de una página caben en ella y dejan sitio al párrafo de detrás, y una más no entra.
		util := p.PapelAlto - m[0] - m[2]
		if alto := suma(p.Altos()); util-alto < holgura-1e-6 || util-alto >= p.Altos()[0] {
			t.Errorf("%s: sobran %.2f mm", p, util-alto)
		}
		if ancho := suma(p.Anchos()); ancho > p.PapelAncho-m[1]-m[3]+0.05 {
			t.Errorf("%s: %.2f mm de ancho", p, ancho)
		}
	}
}

// Una tabla a la que le han cambiado la rejilla ya no es la pieza.
func TestUnaTablaCambiadaEsUnaTabla(t *testing.T) {
	p, _ := Leer("etiquetas 210 297 105 148.5 2 2 0 0 0 0")
	buena := p.Tabla(nil)
	for nombre, s := range map[string]string{
		"sin el atributo": strings.Replace(buena, Atributo, "data-otro", 1),
		"una fila menos":  buena[:strings.LastIndex(buena, "<tr")] + "</tbody></table>",
		"una celda menos": strings.Replace(buena, "</td></tr>", "</td></tr><tr><td></td></tr><tr><td></td></tr>", 1),
		"combinada":       strings.Replace(buena, "<td ", `<td colspan="2" `, 1),
		"vacía":           `<table ` + Atributo + `="` + p.String() + `"></table>`,
	} {
		if _, _, ok := En(arbol(t, s)); ok {
			t.Errorf("%s: sigue siendo la pieza", nombre)
		}
	}
	if _, _, ok := En(arbol(t, buena)); !ok {
		t.Error("la buena no se reconoce")
	}
	tabla, _, _ := En(arbol(t, buena))
	Combinar(tabla, p, nil) // sin registros no toca nada
	if _, ok := DeTabla(tabla); !ok {
		t.Error("sin registros, la tabla se queda como estaba")
	}
}
