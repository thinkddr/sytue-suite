// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// vectoresDeFunciones son los que comparten la web y la app nativa.
type vectoresDeFunciones struct {
	Expresiones []struct {
		Patron, Texto, Error string
		Distinguir           bool
		Casa                 [][2]int
		Grupos               [][]string
		Con                  *string
		Sale                 []string
	}
	OrdenTabla []struct {
		Idioma    string
		Tipo      rico.TipoDeOrden
		Valores   []string
		Asc, Desc []int
	}
	Autocorreccion struct {
		Lista [][2]string
		Casos []struct {
			Idioma, Antes, Tecla string
			Sale                 *struct {
				Quitar int
				Poner  string
				Tecla  bool
			}
		}
	}
	Accesibilidad []struct {
		HTML string
		Sale [][2]string
	}
	Listas []struct {
		ID, CSS string
		Sale    []string
	}
	Paginas []struct {
		Valor string
		Sale  []string
	}
	Marcadores []struct {
		Nombre string
		Sale   *string
	}
	Secciones []struct{ HTML, Orden, Sale string }
	Escrito   struct {
		Antes, Despues string
		Ordenes        []struct{ En, Hasta, Orden, Valor string }
	}
	Citas struct {
		Fuentes []rico.Fuente
		Citadas []string
		Estilos map[string]struct {
			Cita, Entrada []string
			Lista         string
		}
	}
}

func leerVectores(t *testing.T) (v vectoresDeFunciones) {
	t.Helper()
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/docus-funciones.json")), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func utf16De(texto string, runas int) int { return len(utf16.Encode([]rune(texto)[:runas])) }

// Las funciones de Docus dan lo mismo aquí que en la web, con sus mismos casos.
func TestLasFuncionesDanLoMismoQueLaWeb(t *testing.T) {
	v := leerVectores(t)
	for _, c := range v.Expresiones {
		re, err := compilarExpresion(c.Patron, c.Distinguir)
		if err != nil || c.Error != "" {
			if err == nil || err.Error() != c.Error {
				t.Errorf("expresión %q: error %v, quiero %q", c.Patron, err, c.Error)
			}
			continue
		}
		casa, grupos, sale := [][2]int{}, [][]string{}, []string{}
		for _, x := range casarExpresion(re, c.Texto) {
			casa = append(casa, [2]int{utf16De(c.Texto, x.desde), utf16De(c.Texto, x.hasta)})
			grupos = append(grupos, x.grupos)
			if c.Con != nil {
				sale = append(sale, x.sustitutoDe(*c.Con))
			}
		}
		if !reflect.DeepEqual(casa, c.Casa) || !reflect.DeepEqual(grupos, c.Grupos) || !slices.Equal(sale, c.Sale) {
			t.Errorf("expresión %q en %q:\n  hay    %v %q %q\n  quiero %v %q %q\n  re %s", c.Patron, c.Texto, casa, grupos, sale, c.Casa, c.Grupos, c.Sale, re)
		}
	}
	for _, c := range v.OrdenTabla {
		asc := rico.OrdenDeFilas(c.Valores, c.Tipo, false, language.Make(c.Idioma))
		desc := rico.OrdenDeFilas(c.Valores, c.Tipo, true, language.Make(c.Idioma))
		if !slices.Equal(asc, c.Asc) || !slices.Equal(desc, c.Desc) {
			t.Errorf("orden %s %s %q: %v y %v, quiero %v y %v", c.Idioma, c.Tipo, c.Valores, asc, desc, c.Asc, c.Desc)
		}
	}
	for _, c := range v.Accesibilidad {
		sale := [][2]string{}
		for _, h := range rico.Parse(c.HTML).RevisarAccesibilidad() {
			sale = append(sale, [2]string{string(h.Tipo), h.Texto})
		}
		if !reflect.DeepEqual(sale, c.Sale) {
			t.Errorf("accesibilidad de %s:\n  hay    %q\n  quiero %q", c.HTML, sale, c.Sale)
		}
	}
	for _, c := range v.Listas {
		for i, n := range []int{1, 2, 4, 26, 27, 53, 1999, 4000} {
			if got := rico.RotuloDeLista(n, c.ID); got != c.Sale[i] {
				t.Errorf("lista %s, %d: %q, quiero %q", c.ID, n, got, c.Sale[i])
			}
		}
		if c.CSS == "" {
			continue
		}
		if b := rico.Parse(fmt.Sprintf(`<ol style="list-style-type: %s;"><li value="4">x</li></ol>`, c.CSS)).Bloques(); b[0].Marca != c.Sale[2] {
			t.Errorf("la lista %s de la web se pinta con %q, quiero %q", c.CSS, b[0].Marca, c.Sale[2])
		}
	}
	for _, c := range v.Paginas {
		for i, p := range []int{1, 2, 9} {
			if got := rico.LeerFormatoPagina(c.Valor).Escrito(p); got != c.Sale[i] {
				t.Errorf("página %d con %q: %q, quiero %q", p, c.Valor, got, c.Sale[i])
			}
		}
	}
	for _, c := range v.Marcadores {
		got, ok := rico.NombreDeMarcador(c.Nombre)
		if ok != (c.Sale != nil) || ok && got != *c.Sale {
			t.Errorf("marcador %q: %q %v", c.Nombre, got, ok)
		}
	}
	for estilo, c := range v.Citas.Estilos {
		for i, f := range v.Citas.Fuentes {
			if got := rico.TextoCita(f, estilo, i+1); got != c.Cita[i] {
				t.Errorf("cita %s de %s: %q, quiero %q", estilo, f.ID, got, c.Cita[i])
			}
			if got := rico.Entrada(f, estilo, i+1); got != c.Entrada[i] {
				t.Errorf("entrada %s de %s:\n  hay    %s\n  quiero %s", estilo, f.ID, got, c.Entrada[i])
			}
		}
		if got := rico.ListaBibliografia(v.Citas.Fuentes, v.Citas.Citadas, estilo); got != c.Lista {
			t.Errorf("lista %s:\n  hay    %s\n  quiero %s", estilo, got, c.Lista)
		}
	}
}

func TestLaAutocorreccionDaLoMismoQueLaWeb(t *testing.T) {
	v := leerVectores(t).Autocorreccion
	pref := AutocorreccionDeFabrica()
	pref.Lista = v.Lista
	for _, c := range v.Casos {
		got, ok := corregir(c.Antes, primeraRuna(c.Tecla), c.Idioma, pref)
		if ok != (c.Sale != nil) {
			t.Errorf("%s %q + %q: %+v %v, quiero %+v", c.Idioma, c.Antes, c.Tecla, got, ok, c.Sale)
			continue
		}
		if ok && (got.Quitar != c.Sale.Quitar || got.Poner != c.Sale.Poner || got.Tecla != c.Sale.Tecla) {
			t.Errorf("%s %q + %q: %+v, quiero %+v", c.Idioma, c.Antes, c.Tecla, got, *c.Sale)
		}
	}
	pref.Activa = false
	if _, ok := corregir("", '"', "es", pref); ok {
		t.Error("apagada no corrige")
	}
	if p := leerAutocorreccion(`{"activa":false,"lista":[["a","b"],["",""],[1,2],["c"]]}`); p.Activa || !p.Comillas || !slices.Equal(p.Lista, [][2]string{{"a", "b"}}) {
		t.Errorf("la preferencia guardada: %+v", p)
	}
}

// Una expresión que en otros motores se dispara, aquí se resuelve en un instante; y una enorme
// se rechaza en vez de compilarse.
func TestUnaExpresionCostosaNoCuelga(t *testing.T) {
	re, err := compilarExpresion(`(a+)+$`, false)
	if err != nil || len(casarExpresion(re, strings.Repeat("a", 200_000)+"b")) != 0 {
		t.Errorf("«(a+)+$»: %v", err)
	}
	if _, err := compilarExpresion(`((a{100}){100}){100}`, false); err == nil || err.Error() != "larga" {
		t.Errorf("una expresión enorme: %v", err)
	}
}

// TestLasVersalitasNoCambianElAltoDelRenglon: la letra se encoge, y ni el espacio ni la línea
// se agrandan para compensarlo.
func TestLasVersalitasNoCambianElAltoDelRenglon(t *testing.T) {
	f := folioCon(t, `<p>en su caja</p><p><span style="font-variant-caps:small-caps">en su caja</span></p>`)
	if a, b := f.cajas[0].alto, f.cajas[1].alto; a != b {
		t.Errorf("el renglón mide %v y con versalitas %v", a, b)
	}
}

// bloqueDe es el puesto del bloque con ese texto.
func bloqueDe(t *testing.T, f *Folio, texto string) int {
	t.Helper()
	i := slices.IndexFunc(f.bloques, func(b rico.Bloque) bool { return b.Texto() == texto })
	if i < 0 {
		t.Fatalf("no hay un bloque %q", texto)
	}
	return i
}

func ponerCursor(t *testing.T, f *Folio, texto string, pos int) {
	t.Helper()
	f.mover(punto{bloqueDe(t, f, texto), pos}, false)
}

func elegirTexto(t *testing.T, f *Folio, desde, hasta string) {
	t.Helper()
	a, b := bloqueDe(t, f, desde), bloqueDe(t, f, hasta)
	f.mover(punto{a, 0}, false)
	f.mover(punto{b, len([]rune(hasta))}, true)
}

// unPaso corre una orden, mira que cambie el documento y que Ctrl+Z la deshaga entera, y la
// deja puesta.
func unPaso(t *testing.T, f *Folio, c editor.Comando, valor string) string {
	t.Helper()
	antes := f.Serializar()
	f.Mandar(c, valor)
	despues := f.Serializar()
	if despues == antes {
		t.Fatalf("%s %q no ha cambiado nada en %s", c, valor, antes)
	}
	f.deshacer()
	if got := f.Serializar(); got != antes {
		t.Fatalf("%s %q no se deshace en un paso:\n  hay    %s\n  quiero %s", c, valor, got, antes)
	}
	f.rehacer()
	if got := f.Serializar(); got != despues {
		t.Fatalf("%s %q no se rehace: %s", c, valor, got)
	}
	return despues
}

// comoLaWeb deja igual lo que solo se escribe distinto: aquí los colores van como los escribe
// Chrome (`rgb()`) y cada marca en su `span`; las pruebas de la web los dejan como se los dan.
func comoLaWeb(h string) string {
	h = regexp.MustCompile(`rgb\((\d+), (\d+), (\d+)\)`).ReplaceAllStringFunc(h, func(c string) string {
		var r, g, b int
		_, _ = fmt.Sscanf(c, "rgb(%d, %d, %d)", &r, &g, &b)
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	})
	return regexp.MustCompile(`<span style="([^"]*)"><span style="([^"]*)">([^<]*)</span></span>`).
		ReplaceAllString(h, `<span style="$1 $2">$3</span>`)
}

// Las mismas órdenes, en el mismo documento, escriben lo que escribe la web.
func TestLasOrdenesDanElDocumentoDeLaWeb(t *testing.T) {
	v := leerVectores(t).Escrito
	f := folioCon(t, v.Antes)
	for _, o := range v.Ordenes {
		if o.Hasta != "" {
			elegirTexto(t, f, o.En, o.Hasta)
		} else {
			ponerCursor(t, f, o.En, 0)
		}
		unPaso(t, f, editor.Comando(o.Orden), o.Valor)
	}
	if got := comoLaWeb(f.Serializar()); got != v.Despues {
		t.Errorf("\n  hay    %s\n  quiero %s", got, v.Despues)
	}
}

// Lo que escribe la web se abre para editar, vuelve byte a byte si no se toca, y editarlo solo
// cambia lo editado.
func TestLoEscritoPorLaWebSeEditaSinPerderNada(t *testing.T) {
	web := leerVectores(t).Escrito.Despues
	d := rico.Parse(web)
	if !d.Editable() {
		t.Fatalf("en solo lectura por %q", d.NoEntendido())
	}
	if len(d.Ignorado()) != 0 {
		t.Errorf("sin pintar: %q", d.Ignorado())
	}
	if d.HTML() != web {
		t.Fatalf("sin tocar cambia:\n  hay    %s\n  quiero %s", d.HTML(), web)
	}
	f := folioCon(t, web)
	quiero := web
	for _, texto := range []string{"La obra", "Una bajada", "versal", "en su caja", "Tres", "e", "quinto", "fin", "b", "otra", "la web"} {
		ponerCursor(t, f, texto, 0)
		f.escribir("ñ")
		quiero = strings.Replace(quiero, ">"+texto+"<", ">ñ"+texto+"<", 1)
	}
	if got := f.Serializar(); got != quiero || !f.doc.Guardable() {
		t.Errorf("tras teclear en cada bloque:\n  hay    %s\n  quiero %s", got, quiero)
	}
}

// Un enlace solo lleva a http(s), a un correo o a un punto del documento.
func TestUnEnlaceSeEditaYNoAdmiteCodigo(t *testing.T) {
	f := folioCon(t, `<p>ve <a href="https://uno.test">https://uno.test</a> ya</p>`)
	ponerCursor(t, f, "ve https://uno.test ya", 5)
	if got := unPaso(t, f, editor.EditarEnlace, "dos.test"); got != `<p>ve <a href="https://dos.test">https://dos.test</a> ya</p>` {
		t.Errorf("la dirección que se enseña cambia con ella: %s", got)
	}
	antes := f.Serializar()
	for _, malo := range []string{"javascript:alert(1)", " JavaScript:alert(1)", "java\tscript:alert(1)", "data:text/html,x", "file:///etc/passwd"} {
		f.Mandar(editor.EditarEnlace, malo)
		if got := f.Serializar(); strings.Contains(strings.ToLower(got), `href="java`) || strings.Contains(got, `href="data`) || strings.Contains(got, `href="file`) {
			t.Fatalf("admite %q: %s", malo, got)
		}
	}
	if f.Serializar() != antes {
		for f.Serializar() != antes && len(f.hist.atras) > 0 {
			f.deshacer()
		}
	}
	ponerCursor(t, f, "ve https://dos.test ya", 5)
	if got := unPaso(t, f, editor.QuitarEnlace, ""); got != `<p>ve https://dos.test ya</p>` {
		t.Errorf("quitarlo deja el texto: %s", got)
	}
}

// Un marcador se pone, un enlace lleva a él, y quitarlo no deja enlaces a ninguna parte.
func TestLosMarcadores(t *testing.T) {
	f := folioCon(t, `<p>destino</p><p>ir <a href="#Mi_sitio">allí</a></p>`)
	ponerCursor(t, f, "destino", 0)
	if got := unPaso(t, f, editor.PonerMarcador, "Mi sitio"); !strings.HasPrefix(got, `<p id="Mi_sitio">destino</p>`) {
		t.Fatalf("ponerlo: %s", got)
	}
	ponerCursor(t, f, "ir allí", 0)
	f.abrirDestino("#Mi_sitio")
	if f.cur.b != 0 {
		t.Errorf("el enlace lleva al bloque %d", f.cur.b)
	}
	if got := unPaso(t, f, editor.QuitarMarcador, "Mi_sitio"); got != `<p>destino</p><p>ir allí</p>` {
		t.Errorf("quitarlo: %s", got)
	}
}

// Mover una sección se lleva todo lo suyo —también un título de dentro de una tabla, que no es
// un sitio por donde partirla— y el pliegue sigue siendo de la misma.
func TestMoverYPlegarSecciones(t *testing.T) {
	const antes = `<p>antes</p><h1>A</h1><p>a</p><h2>A.1</h2><table><tbody><tr><td><h1>dentro</h1><p>x</p></td></tr></tbody></table><h1>B</h1><p>b</p>`
	f := folioCon(t, antes)
	filas := func() (out []string) {
		f.PanelEsquema(nil)
		for _, x := range f.esquema.filas {
			out = append(out, x.texto.Texto)
		}
		return out
	}
	if got := filas(); !slices.Equal(got, []string{"A", "A.1", "dentro", "B"}) {
		t.Fatalf("el esquema: %q", got)
	}
	f.esquema.plegados = map[any]bool{f.doc.Secciones()[0].Clave(): true}
	if got := filas(); !slices.Equal(got, []string{"A", "dentro", "B"}) {
		t.Errorf("plegada A: %q", got)
	}
	quiero := `<p>antes</p><h1>B</h1><p>b</p><h1>A</h1><p>a</p><h2>A.1</h2><table><tbody><tr><td><h1>dentro</h1><p>x</p></td></tr></tbody></table>`
	f.Mandar(editor.MoverSeccion, "3:up")
	if got := f.Serializar(); got != quiero {
		t.Fatalf("subir B:\n  hay    %s\n  quiero %s", got, quiero)
	}
	if got := filas(); !slices.Equal(got, []string{"B", "A", "dentro"}) {
		t.Errorf("A sigue plegada tras moverse: %q", got)
	}
	// La de la celda no tiene vecina con la que cambiarse, y la primera no sube.
	for _, orden := range []string{"3:up", "3:down", "0:up", "9:up", "x"} {
		f.Mandar(editor.MoverSeccion, orden)
		if got := f.Serializar(); got != quiero {
			t.Fatalf("%q no mueve nada: %s", orden, got)
		}
	}
	f.deshacer()
	if got := f.Serializar(); got != antes {
		t.Errorf("deshacer en un paso: %s", got)
	}
}

// Los mismos casos que la web: una sección con una tabla o unas columnas dentro se mueve entera, y
// un título de dentro no sale de su celda ni de su columna.
func TestMoverSeccionesComoLaWeb(t *testing.T) {
	for i, c := range leerVectores(t).Secciones {
		f := folioCon(t, c.HTML)
		f.Mandar(editor.MoverSeccion, c.Orden)
		if got := f.Serializar(); got != c.Sale {
			t.Errorf("caso %d, %s:\n  hay    %s\n  quiero %s", i, c.Orden, got, c.Sale)
		}
		if c.Sale != c.HTML {
			f.deshacer()
			if got := f.Serializar(); got != c.HTML {
				t.Errorf("caso %d, deshacer en un paso: %s", i, got)
			}
		}
	}
}

// Texto y tabla, ida y vuelta, con su formato; una lista dentro de una celda no se pierde.
func TestTextoYTabla(t *testing.T) {
	f := folioCon(t, `<p>uno; <b>dos</b></p><p>tres;cuatro; cinco</p>`)
	elegirTexto(t, f, "uno; dos", "tres;cuatro; cinco")
	got := unPaso(t, f, editor.TextoATabla, "auto")
	if strings.Count(got, "<td>") != 6 || !strings.Contains(got, "<td><b>dos</b></td>") {
		t.Fatalf("texto en tabla: %s", got)
	}
	ponerCursor(t, f, "uno", 0)
	if got := unPaso(t, f, editor.TablaATexto, ";"); !strings.HasPrefix(got, `<p>uno;<b>dos</b>`) || strings.Contains(got, "table") {
		t.Errorf("tabla en texto: %s", got)
	}
	f = folioCon(t, `<table><tbody><tr><td><ul><li>a</li><li>b</li></ul></td><td>c</td></tr></tbody></table>`)
	ponerCursor(t, f, "c", 0)
	if got := unPaso(t, f, editor.TablaATexto, ";"); !strings.Contains(got, `<ul><li>a</li><li>b</li></ul>`) || !strings.Contains(got, "c") {
		t.Errorf("con una lista dentro: %s", got)
	}
}

// Buscar con una expresión: casa como en la web, reemplaza con sus grupos en un paso, y una que
// no vale lo dice y no toca nada.
func TestBuscarConUnaExpresion(t *testing.T) {
	const antes = `<p>el 01/<b>02</b>/2026</p><p>y 3/4/2025</p>`
	f := folioCon(t, antes)
	f.PonerExpresion(true)
	const re = `(\d+)/(\d+)/(\d{4})`
	if n := f.Buscar(re, false, false); n != 2 || f.FalloDeExpresion() != "" {
		t.Fatalf("%d coincidencias, fallo %q", n, f.FalloDeExpresion())
	}
	f.ReemplazarTodo("$3-$2-$1", re, false, false)
	if got := f.TextoPlano(); !strings.Contains(got, "el 2026-02-01") || !strings.Contains(got, "y 2025-4-3") {
		t.Errorf("reemplazar todo: %q", got)
	}
	f.deshacer()
	if got := f.Serializar(); got != antes {
		t.Fatalf("deshacer en un paso: %s", got)
	}
	for _, mala := range []string{"(", "[a-", `(a)\1`, "(?<=a)b", "a**"} {
		if n := f.Buscar(mala, false, false); n != 0 || f.FalloDeExpresion() == "" {
			t.Errorf("%q: %d coincidencias, fallo %q", mala, n, f.FalloDeExpresion())
		}
		f.ReemplazarTodo("x", mala, false, false)
		if got := f.Serializar(); got != antes {
			t.Fatalf("%q ha cambiado el documento: %s", mala, got)
		}
	}
	f.PonerExpresion(false)
	if n := f.Buscar("(", false, false); n != 0 || f.FalloDeExpresion() != "" {
		t.Errorf("sin expresión, un paréntesis es un paréntesis: %d %q", n, f.FalloDeExpresion())
	}
}

// Lo que corrige al escribir va en su propio paso: el primer Ctrl+Z devuelve lo tecleado. El
// texto de un enlace no se toca, y apagada no corrige nada.
func TestLaAutocorreccionSeDeshaceSola(t *testing.T) {
	personal := editor.Personal
	editor.Personal = almacenDePrueba{}
	t.Cleanup(func() { editor.Personal = personal })
	f := folioCon(t, `<p>Va</p>`)
	ponerCursor(t, f, "Va", 2)
	for _, r := range ` "a -> b` {
		f.teclear(r)
	}
	if got := f.TextoPlano(); !strings.HasPrefix(got, "Va «a → b") {
		t.Fatalf("no ha corregido: %q", got)
	}
	f = folioCon(t, `<p>Va</p>`)
	ponerCursor(t, f, "Va", 2)
	f.teclear(' ')
	f.teclear('"')
	f.deshacer()
	if got := f.TextoPlano(); !strings.HasPrefix(got, `Va "`) {
		t.Errorf("el primer Ctrl+Z devuelve lo tecleado: %q", got)
	}
	f.deshacer()
	if got := f.TextoPlano(); strings.Contains(got, `"`) {
		t.Errorf("el segundo quita la tecla: %q", got)
	}

	f = folioCon(t, `<p><a href="https://uno.test">uno</a></p>`)
	ponerCursor(t, f, "uno", 2)
	f.teclear('"')
	if got := f.TextoPlano(); !strings.HasPrefix(got, `un"o`) {
		t.Errorf("dentro de un enlace no corrige: %q", got)
	}
	pref := AutocorreccionDeFabrica()
	pref.Activa = false
	GuardarAutocorreccion(pref)
	f = folioCon(t, `<p>x</p>`)
	ponerCursor(t, f, "x", 1)
	f.teclear(' ')
	f.teclear('"')
	if got := f.TextoPlano(); !strings.HasPrefix(got, `x "`) {
		t.Errorf("apagada no corrige: %q", got)
	}
}

// Un hallazgo del comprobador lleva a su sitio.
func TestElComprobadorLlevaAlSitio(t *testing.T) {
	f := folioCon(t, `<h1>Uno</h1><p>a</p><h3>Tres</h3><p>b <a href="https://uno.test">aquí</a></p>`)
	hs := f.doc.RevisarAccesibilidad()
	if len(hs) == 0 {
		t.Fatal("un salto de título 1 a 3 es un hallazgo")
	}
	l, p, ok := hs[0].Lugar(f.doc)
	if !ok {
		t.Fatal("sin lugar")
	}
	f.saltarA(l, p)
	if f.cur.b != 2 {
		t.Errorf("lleva al bloque %d y el título está en el 2", f.cur.b)
	}
}

// El modo concentración es de la vista: apaga lo de alrededor y no toca el documento.
func TestElModoConcentracion(t *testing.T) {
	const h = `<p>uno</p><p>dos</p><p>tres</p>`
	f := folioCon(t, h)
	ponerCursor(t, f, "dos", 1)
	velos := func() int { return len(f.atenuar(nil, 0, 0, 1, 0, f.alto)) }
	if velos() != 0 {
		t.Error("apagado no pinta velo")
	}
	f.AlternarConcentracion()
	if velos() != 2 {
		t.Errorf("con el cursor en medio, velo arriba y abajo: %d", velos())
	}
	if f.Serializar() != h || len(f.hist.atras) != 0 {
		t.Error("ha tocado el documento")
	}
}

func primeraRuna(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}
