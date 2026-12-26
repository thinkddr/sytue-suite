// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Las tablas son las de entradasDeFormulario.test.ts: lo que se cambie aquí, se cambia allí.

func campoDeTexto(nombre string) Campo { return Campo{Nombre: nombre, Tipo: "texto"} }

func textosDe(e *entradas) []string {
	textos := make([]string, 0, len(e.Lista))
	for _, x := range e.Lista {
		textos = append(textos, x.Texto)
	}
	return textos
}

func esperaTextos(t *testing.T, que string, hay []string, quiero ...string) {
	t.Helper()
	if !slices.Equal(hay, quiero) {
		t.Errorf("%s: hay %q y quiero %q", que, hay, quiero)
	}
}

func TestApagadoHastaQueSePide(t *testing.T) {
	memoria := memoriaDePrueba{}
	p := &Pantalla{SitioPorRuta: true}
	p.Almacen = memoria
	if p.entradas() != nil {
		t.Error("se recuerda sin haberlo pedido")
	}
	p.ponerEntradas((&entradas{Lista: []entrada{}}).con([]Campo{campoDeTexto("ciudad")}, map[string]string{"ciudad": "Oviedo"}))
	if quiero := `{"numeros":false,"lista":[{"texto":"Oviedo","campos":["ciudad"]}]}`; memoria[claveEntradas] != quiero {
		t.Errorf("se guarda %s", memoria[claveEntradas])
	}
	if e := p.entradas(); e == nil || !reflect.DeepEqual(e.Lista, []entrada{{"Oviedo", []string{"ciudad"}}}) {
		t.Errorf("se lee %+v", e)
	}
	// Sin nada todavía sigue encendido, que no es lo mismo que apagado.
	p.ponerEntradas(p.entradas().sin("Oviedo"))
	if e := p.entradas(); e == nil || len(e.Lista) != 0 {
		t.Errorf("al quitar la última se lee %+v", e)
	}
	p.ponerEntradas(p.entradas().conNumeros(true))
	if e := p.entradas(); e == nil || !e.Numeros {
		t.Errorf("con los números y sin ninguna se lee %+v", e)
	}
	p.ponerEntradas(nil)
	if memoria[claveEntradas] != "" || p.entradas() != nil {
		t.Errorf("al apagarlo queda %q", memoria[claveEntradas])
	}
	for _, roto := range []string{`3`, `"x"`, `[]`, `{"lista":3}`, `{"lista":null}`, `{`} {
		if e := leerEntradas(roto); e != nil {
			t.Errorf("%s se lee como %+v", roto, e)
		}
	}
	e := leerEntradas(`{"numeros":1,"lista":[null,{"texto":3,"campos":[]},{"texto":"a","campos":"b"},{"texto":"a","campos":[3]},{"texto":"a"},{"texto":"","campos":[]},{"texto":"sí","campos":[]}]}`)
	if e == nil || e.Numeros || !reflect.DeepEqual(e.Lista, []entrada{{"sí", []string{}}}) {
		t.Errorf("de lo que está a medias se lee %+v", e)
	}
	if e := leerEntradas(`{"numeros":true,"lista":[]}`); e == nil || !e.Numeros {
		t.Errorf("con los números se lee %+v", e)
	}
}

func TestSoloSeRecuerdaLoQueSeEscribeAMano(t *testing.T) {
	if !seRecuerda(campoDeTexto("a")) {
		t.Error("un campo de texto no se recuerda")
	}
	for _, x := range []Campo{
		{Tipo: "desplegable", Editable: true},
		{Tipo: "texto", Contrasena: true},
		{Tipo: "texto", SoloLectura: true},
		{Tipo: "texto", Calculado: true},
		{Tipo: "texto", Peine: true},
		{Tipo: "texto", VariasLineas: true},
		{Tipo: "texto", Codigo: &motor.CodigoDeCampo{}},
	} {
		x.Nombre = "a"
		if seRecuerda(x) || len((&entradas{}).con([]Campo{x}, map[string]string{"a": "Oviedo"}).Lista) != 0 {
			t.Errorf("se recuerda %+v", x)
		}
	}
}

func TestLaUltimaQueSeUsaVaDelante(t *testing.T) {
	campos := []Campo{campoDeTexto("a"), campoDeTexto("b"), campoDeTexto("c")}
	e := (&entradas{}).con(campos, map[string]string{"a": "Ana  Prado ", "b": "Oviedo"})
	esperaTextos(t, "de dos campos", textosDe(e), "Oviedo", "Ana Prado")
	antes := e
	e = e.con(campos, map[string]string{"c": "ANA PRADO"})
	if quiero := []entrada{{"ANA PRADO", []string{"c", "a"}}, {"Oviedo", []string{"b"}}}; !reflect.DeepEqual(e.Lista, quiero) {
		t.Errorf("al repetirla queda %+v", e.Lista)
	}
	// Puesta otra vez en el mismo, y en uno que se llama como su rótulo, ese campo se apunta una vez.
	c := campoDeTexto("c")
	c.Etiqueta = "C"
	esperaTextos(t, "los campos", e.con([]Campo{c}, map[string]string{"c": "Ana Prado"}).Lista[0].Campos, "c", "a")
	esperaTextos(t, "la de antes no se toca", textosDe(antes), "Oviedo", "Ana Prado")
	esperaTextos(t, "al quitar una", textosDe(e.sin("Oviedo")), "ANA PRADO")
}

func TestLoQueCabeEnLoRecordado(t *testing.T) {
	de := func(v string) []string {
		return textosDe((&entradas{}).con([]Campo{campoDeTexto("a")}, map[string]string{"a": v}))
	}
	esperaTextos(t, "una letra", de("X"))
	esperaTextos(t, "una que ocupa dos", de("𝒳"))
	esperaTextos(t, "dos de fuera del plano básico", de("𝒳𝒳"), "𝒳𝒳")
	esperaTextos(t, "cien", de(strings.Repeat("b", 100)), strings.Repeat("b", 100))
	esperaTextos(t, "ciento una", de(strings.Repeat("b", 101)))

	e, letras := &entradas{}, func(n int) string { return string([]rune{rune('a' + n%26), rune('a' + n/26)}) }
	for n := range 201 {
		e = e.con([]Campo{campoDeTexto("a")}, map[string]string{"a": letras(n)})
	}
	if len(e.Lista) != 200 || slices.Contains(textosDe(e), letras(0)) {
		t.Errorf("de 201 quedan %d", len(e.Lista))
	}
	// De los campos en los que se puso, los seis últimos.
	una := &entradas{}
	for _, n := range []string{"c1", "c2", "c3", "c4", "c5", "c6", "c7"} {
		una = una.con([]Campo{campoDeTexto(n)}, map[string]string{n: "Oviedo"})
	}
	esperaTextos(t, "los campos", una.Lista[0].Campos, "c7", "c6", "c5", "c4", "c3", "c2")
}

func TestLosNumerosSoloSiSePiden(t *testing.T) {
	a, b := campoDeTexto("a"), campoDeTexto("b")
	esperaTextos(t, "una dirección", textosDe((&entradas{}).con([]Campo{a}, map[string]string{"a": "Bajo 2.º B"})), "Bajo 2.º B")
	for _, n := range []string{"2B", "A1", "--", "12345678Z", "ES91 2100 0418 4502 0005 1332", "+34 985 00 00 00", "٠١٢٣", "٠١٢٣ ab"} {
		datos := map[string]string{"a": n}
		esperaTextos(t, "sin pedirlos", textosDe((&entradas{}).con([]Campo{a}, datos)))
		esperaTextos(t, "pidiéndolos", textosDe((&entradas{Numeros: true}).con([]Campo{a}, datos)), n)
	}
	e := (&entradas{Numeros: true}).con([]Campo{a, b}, map[string]string{"a": "12345678Z", "b": "Calle Mayor 12"})
	if si := e.conNumeros(true); !si.Numeros || len(si.Lista) != 2 {
		t.Errorf("con los números queda %+v", si)
	}
	if no := e.conNumeros(false); no.Numeros || !reflect.DeepEqual(no.Lista, []entrada{{"Calle Mayor 12", []string{"b"}}}) {
		t.Errorf("sin los números queda %+v", no)
	}
}

func TestSeOfreceLoQueEmpiezaIgual(t *testing.T) {
	e := &entradas{}
	for _, texto := range []string{"Mario", "Marina", "Marta", "Ana María", "Mar", "Martín", "Marcos", "Marc"} {
		campo := "x"
		switch texto {
		case "Marcos":
			campo = "nombre"
		case "Marta":
			campo = "nom"
		}
		e.Lista = append(e.Lista, entrada{texto, []string{campo}})
	}
	// El de dentro de otro impreso se llama igual aunque cuelgue de otro sitio y lleve número.
	c := campoDeTexto("form1[0].Hoja.Nombre[0]")
	c.Etiqueta = " NOM "
	corto, conFormato := c, c
	corto.MaxLongitud = 4
	conFormato.Formato = &FormatoCampo{Clase: "especial", Admite: "^M.*a$"}
	for _, x := range []struct {
		campo   Campo
		escrito string
		quiero  []string
	}{
		{c, " mAr", []string{"Marta", "Marcos", "Mario", "Marina", "Martín"}},
		{c, "  ", nil},
		{c, "", nil},
		{c, "ana  ", []string{"Ana María"}},
		{c, "mar ", nil},
		{c, "aría", nil},
		{corto, "ma", []string{"Mar", "Marc"}},
		{conFormato, "ma", []string{"Marta", "Marina"}},
	} {
		esperaTextos(t, "con «"+x.escrito+"»", e.sugerencias(x.campo, x.escrito), x.quiero...)
	}
}

// ---- en el documento ----

func yaEscrito(textos ...string) string {
	e := &entradas{Lista: []entrada{}}
	for _, x := range textos {
		e.Lista = append(e.Lista, entrada{x, []string{}})
	}
	b, _ := json.Marshal(e)
	return string(b)
}

// casillasDelPanel son las de recordar que se ven, por su rótulo.
func casillasDelPanel(p *Pantalla) map[string]*casillaNativa {
	hay := map[string]*casillaNativa{}
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if c, ok := o.(*casillaNativa); ok && strings.HasPrefix(c.rotulo, "Recordar") || ok && c.rotulo == p.t("pdf.fields.remember.numbers") {
			hay[c.rotulo] = c
		}
	})
	return hay
}

// TestSeAutocompletaSobreLaPagina: lo que se guarda en un formulario se ofrece en el siguiente, y al
// elegirlo es como haberlo escrito.
func TestSeAutocompletaSobreLaPagina(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	memoria := memoriaDePrueba{claveEntradas: yaEscrito("Eva Prado", "Evaristo")}
	p.SitioPorRuta, p.Almacen = true, memoria // un fichero del disco, en la edición local
	p.abrirPanel(PanelCampos)

	uno := zona(t, p, "nombre", 0)
	test.Tap(uno)
	if p.sugeridas.Abiertas() {
		t.Error("se ofrece algo sin haber escrito")
	}
	uno.de.TypedShortcut(&fyne.ShortcutSelectAll{})
	teclear(w, "ev")
	if !p.sugeridas.Abiertas() || !uno.abierto || uno.de.Texto() != "ev" {
		t.Fatalf("con «ev» (%q) no se ofrece nada, o se sale del campo", uno.de.Texto())
	}
	tecla(w, fyne.KeyEscape)
	if p.sugeridas.Abiertas() || !uno.abierto || uno.de.Texto() != "ev" {
		t.Fatal("Escape no cierra solo la lista")
	}
	teclear(w, "a")
	tecla(w, fyne.KeyDown)
	tecla(w, fyne.KeyTab)
	if v := p.panel.respuestas().valor(uno.x); v != "Eva Prado" || enFoco(p) == "nombre" || p.sugeridas.Abiertas() {
		t.Fatalf("al elegirla el campo vale %q y se está en %q", v, enFoco(p))
	}
	// En otro campo, y sin guardar, no se ha apuntado nada.
	if memoria[claveEntradas] != yaEscrito("Eva Prado", "Evaristo") {
		t.Errorf("se apunta antes de guardar: %s", memoria[claveEntradas])
	}

	// Si no se puede guardar, tampoco.
	caja.falla = errors.New("no hay sitio")
	p.atajos[fyne.KeyS]()
	hasta(t, func() bool { return !p.Trabajando })
	if memoria[claveEntradas] != yaEscrito("Eva Prado", "Evaristo") {
		t.Errorf("se apunta lo que no se ha guardado: %s", memoria[claveEntradas])
	}
	caja.falla = nil

	// Guardado, va delante y con el nombre de su campo. Y la lista que hubiera se quita con el
	// campo del que colgaba, sin perder el sitio.
	test.Tap(zona(t, p, "nombre", 0))
	tecla(w, fyne.KeyBackspace)
	if !p.sugeridas.Abiertas() {
		t.Fatal("al corregir no se ofrece")
	}
	tecla(w, fyne.KeyReturn)
	teclear(w, "o")
	p.atajos[fyne.KeyS]()
	esperarQue(t, listo, "guardar y volver a leer", func() bool { return caja.guardados.Load() == 1 && !p.Trabajando })
	esperaTextos(t, "tras guardar", textosDe(p.entradas()), "Eva Prado", "Evaristo")
	if e := p.entradas(); !slices.Contains(e.Lista[0].Campos, "nombre") {
		t.Errorf("no se sabe de qué campo es: %+v", e.Lista[0])
	}
}

// TestLaListaNoSobreviveASuCampo: al volver a leer el documento los campos se hacen de nuevo.
func TestLaListaNoSobreviveASuCampo(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	p.SitioPorRuta, p.Almacen = true, memoriaDePrueba{claveEntradas: yaEscrito("Ana Pérez")}
	p.abrirPanel(PanelCampos)
	test.Tap(zona(t, p, "nombre", 0))
	teclear(w, " P")
	p.atajos[fyne.KeyS]()
	teclear(w, "é")
	if !p.sugeridas.Abiertas() {
		t.Fatal("mientras se guarda no se ofrece")
	}
	uno := p.hojas[0].campos[0]
	esperarQue(t, listo, "guardar y volver a leer", func() bool {
		return caja.guardados.Load() == 1 && len(p.hojas[0].campos) > 0 && p.hojas[0].campos[0] != uno
	})
	if p.sugeridas.Abiertas() || enFoco(p) != "nombre" {
		t.Errorf("la lista sigue abierta (%v) o se ha perdido el sitio: %q", p.sugeridas.Abiertas(), enFoco(p))
	}
	teclear(w, "r")
	if z := zona(t, p, "nombre", 0); z.de.Texto() != "Ana Pér" || !p.sugeridas.Abiertas() {
		t.Errorf("se sigue escribiendo %q, con la lista abierta: %v", z.de.Texto(), p.sugeridas.Abiertas())
	}
	p.dejarDocumento()
	if p.sugeridas.Abiertas() {
		t.Error("al dejar el documento la lista se queda")
	}
}

// TestDeLaBovedaNoSeRecuerdaNada: ni casilla, ni sugerencias, ni se apunta.
func TestDeLaBovedaNoSeRecuerdaNada(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	memoria := memoriaDePrueba{claveEntradas: yaEscrito("Ana Pérez")}
	p.Almacen = memoria
	p.abrirPanel(PanelCampos)
	if hay := casillasDelPanel(p); len(hay) != 0 {
		t.Errorf("en el panel salen %d casillas", len(hay))
	}
	test.Tap(zona(t, p, "nombre", 0))
	teclear(w, " Pé")
	if p.sugeridas.Abiertas() {
		t.Error("se ofrece lo de otros documentos")
	}
	teclear(w, "nido")
	p.atajos[fyne.KeyS]()
	esperarQue(t, listo, "guardar", func() bool { return caja.guardados.Load() == 1 && !p.Trabajando })
	if memoria[claveEntradas] != yaEscrito("Ana Pérez") {
		t.Errorf("se apunta: %s", memoria[claveEntradas])
	}
}

// TestSeAutocompletaEnElPanel, con un documento del servicio.
func TestSeAutocompletaEnElPanel(t *testing.T) {
	m := &motorDeRelleno{campos: []Campo{campoDeTexto("ciudad"), {Nombre: "pais", Tipo: "desplegable", Editable: true, Opciones: []string{"Portugal"}}}}
	p, w, listo := abrirFormulario(t, m)
	p.Almacen = memoriaDePrueba{claveEntradas: yaEscrito("Oviedo", "Oporto")}
	p.abrirPanel(PanelCampos)
	var campos []*ui.Entrada
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok {
			campos = append(campos, e)
		}
	})
	w.Canvas().Focus(campos[1])
	teclear(w, "O")
	if p.sugeridas.Abiertas() {
		t.Error("en un desplegable también se ofrece")
	}
	w.Canvas().Focus(campos[0])
	teclear(w, "O")
	if !p.sugeridas.Abiertas() || campos[0].Texto() != "O" {
		t.Fatal("no se ofrece nada")
	}
	tecla(w, fyne.KeyUp)
	tecla(w, fyne.KeyReturn)
	if len(m.hizo) != 0 || p.Trabajando || campos[0].Texto() != "Oporto" || p.sugeridas.Abiertas() {
		t.Fatalf("Intro en la lista guarda, o no la pone: %q", campos[0].Texto())
	}
	tecla(w, fyne.KeyReturn) // y ya en el campo, guarda
	esperarRed(t, listo)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ult["ciudad"] != "Oporto" {
		t.Errorf("se guarda %v", m.ult)
	}
}

// ---- lo recordado, en el panel ----

func aspasDe(p *Pantalla) (aspas []*ui.BotonIcono) {
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.BotonIcono); ok && strings.HasPrefix(b.Rotulo, "Olvidar") {
			aspas = append(aspas, b)
		}
	})
	return aspas
}

func listaDe(p *Pantalla) (d *detalles) {
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if x, ok := o.(*detalles); ok && strings.HasPrefix(x.resumen, p.t("pdf.fields.remember.list")) {
			d = x
		}
	})
	return d
}

// TestEncenderYApagarLoRecordado: se enciende sin nada, dice dónde se queda y al apagarlo se borra.
func TestEncenderYApagarLoRecordado(t *testing.T) {
	p, w, _ := abrirFormulario(t, &motorDeRelleno{campos: []Campo{campoDeTexto("ciudad")}})
	memoria := memoriaDePrueba{}
	p.Almacen = memoria
	p.abrirPanel(PanelCampos)
	recordar, numeros := p.t("pdf.fields.remember"), p.t("pdf.fields.remember.numbers")
	hay := casillasDelPanel(p)
	if c := hay[recordar]; len(hay) != 1 || c == nil || c.marcada || listaDe(p) != nil {
		t.Fatalf("apagado se ve %v", hay)
	}
	if !strings.Contains(hay[recordar].AccessibilityLabel(), p.t("pdf.fields.remember.note")) {
		t.Errorf("la casilla no dice dónde se queda: %q", hay[recordar].AccessibilityLabel())
	}
	w.Canvas().Focus(hay[recordar])
	teclear(w, " ")
	if memoria[claveEntradas] != `{"numeros":false,"lista":[]}` {
		t.Fatalf("al encenderlo se guarda %q", memoria[claveEntradas])
	}
	hay = casillasDelPanel(p)
	if !hay[recordar].marcada || hay[numeros] == nil || hay[numeros].marcada || !strings.HasSuffix(listaDe(p).resumen, "0") {
		t.Errorf("encendido se ve %v", hay)
	}
	if w.Canvas().Focused() != fyne.Focusable(hay[recordar]) {
		t.Error("al encenderlo se pierde el foco")
	}

	memoria[claveEntradas] = `{"numeros":true,"lista":[{"texto":"12345678Z","campos":[]},{"texto":"Oviedo","campos":[]}]}`
	p.panel.Recomponer()
	if !casillasDelPanel(p)[numeros].marcada {
		t.Error("los números salen sin marcar")
	}
	test.Tap(casillasDelPanel(p)[numeros])
	if memoria[claveEntradas] != `{"numeros":false,"lista":[{"texto":"Oviedo","campos":[]}]}` {
		t.Errorf("sin los números queda %s", memoria[claveEntradas])
	}
	test.Tap(casillasDelPanel(p)[numeros])
	if !p.entradas().Numeros {
		t.Error("los números no se vuelven a encender")
	}

	test.Tap(casillasDelPanel(p)[recordar])
	if hay = casillasDelPanel(p); memoria[claveEntradas] != "" || len(hay) != 1 || hay[recordar].marcada || listaDe(p) != nil {
		t.Errorf("al apagarlo queda %q y se ve %v", memoria[claveEntradas], hay)
	}
}

// TestLoRecordadoSeQuitaDeUnoEnUno, y el teclado sigue en el de al lado.
func TestLoRecordadoSeQuitaDeUnoEnUno(t *testing.T) {
	p, w, _ := abrirFormulario(t, &motorDeRelleno{campos: []Campo{campoDeTexto("ciudad")}})
	p.Almacen = memoriaDePrueba{claveEntradas: yaEscrito("Ana", "Eva", "Leo")}
	p.abrirPanel(PanelCampos)
	if len(aspasDe(p)) != 0 {
		t.Error("la lista sale abierta")
	}
	// Al abrirla, lo de debajo le hace sitio.
	campo := func() float32 {
		return fyne.CurrentApp().Driver().AbsolutePositionForObject(enElPanel(t, p, "ciudad").(fyne.CanvasObject)).Y
	}
	antes := campo()
	test.Tap(listaDe(p))
	if len(aspasDe(p)) != 3 || campo() <= antes {
		t.Fatalf("al abrirla se ven %d, y el campo pasa de %v a %v", len(aspasDe(p)), antes, campo())
	}
	p.panel.Recomponer()
	queda := func(cual int) string {
		w.Canvas().Focus(aspasDe(p)[cual])
		teclear(w, " ")
		switch f := w.Canvas().Focused().(type) {
		case *ui.BotonIcono:
			return f.Rotulo
		case *detalles:
			return f.resumen
		}
		return "nadie"
	}
	for _, x := range []struct {
		cual   int
		foco   string
		quedan []string
	}{{1, "Olvidar «Leo»", []string{"Ana", "Leo"}}, {1, "Olvidar «Ana»", []string{"Ana"}}, {0, "Lo recordado · 0", nil}} {
		if len(aspasDe(p)) <= x.cual {
			t.Fatalf("hay %d", len(aspasDe(p)))
		}
		if foco := queda(x.cual); foco != x.foco {
			t.Errorf("el teclado queda en %q, y quiero %q", foco, x.foco)
		}
		esperaTextos(t, "quedan", textosDe(p.entradas()), x.quedan...)
	}

	// Muchas no alargan el panel: se desplazan dentro.
	p.Almacen.Poner(claveEntradas, yaEscrito(strings.Fields(strings.Repeat("Ana Eva ", 100))...))
	p.panel.Recomponer()
	var dentro *container.Scroll
	todos(p.panel.camposP.vista, func(o fyne.CanvasObject) {
		if s, ok := o.(*container.Scroll); ok && (dentro == nil || s.Content.MinSize().Height > dentro.Content.MinSize().Height) {
			dentro = s
		}
	})
	if dentro == nil {
		t.Fatal("la lista larga no se desplaza por dentro")
	}
	if alto, todo := dentro.Size().Height, dentro.Content.MinSize().Height; alto > 200 || todo < 200*24 {
		t.Errorf("la lista larga mide %v de %v", alto, todo)
	}
}

// TestLoRecordadoConElDedo: 44 px, y en ningún idioma se sale del panel.
func TestLoRecordadoConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	idiomas := i18n.Locales
	if testing.Short() {
		idiomas = idiomas[:2]
	}
	for _, idioma := range idiomas {
		tr, err := i18n.New(idioma, i18n.Common(), catalogos.Docs())
		if err != nil {
			t.Fatal(err)
		}
		p := NuevaPantalla(tr.T)
		p.SitioPorRuta, p.Almacen = true, memoriaDePrueba{claveEntradas: yaEscrito("Una dirección bastante larga, número 14, escalera B, tercero izquierda, junto a la plaza", "Eva")}
		c := &panelCampos{l: &PanelLateral{pant: p, t: tr.T}, vista: container.NewWithoutLayout(), verRecordadas: true}
		ancho := anchoUtil()
		o := c.recordadas(p, ancho)
		o.Resize(o.MinSize())
		if m := o.MinSize().Width; m > ancho+0.1 {
			t.Errorf("%s: pide %v y el panel tiene %v", idioma, m, ancho)
		}
		mandos := 0
		for _, x := range objetosDe(o) {
			switch y := x.(type) {
			case *container.Scroll:
				if m := y.Content.MinSize().Width; m > y.Size().Width+0.1 {
					t.Errorf("%s: las aspas se salen: la lista pide %v y tiene %v", idioma, m, y.Size().Width)
				}
			case *casillaNativa:
				mandos++
				if s := y.Size(); s.Height < 44 {
					t.Errorf("%s: «%s» mide %v", idioma, y.rotulo, s)
				}
				for _, l := range y.lineasCasilla() {
					if m := ui.Medir(l, y.esc, ui.Normal).Width; m > y.ancho-ladoCasillaNativa-y.hueco+0.5 {
						t.Errorf("%s: «%s» se sale", idioma, l)
					}
				}
			case *detalles, *ui.BotonIcono:
				mandos++
				if s := x.Size(); s.Height < 44 {
					t.Errorf("%s: %T mide %v", idioma, x, s)
				}
			}
		}
		if mandos != 5 {
			t.Errorf("%s: hay %d mandos", idioma, mandos)
		}
	}
}
