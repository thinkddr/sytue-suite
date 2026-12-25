// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// enIdioma pone la región de ese idioma mientras dura la prueba.
func enIdioma(t *testing.T, idioma string) {
	t.Helper()
	antes := region
	region = formula.RegionDe(idioma)
	t.Cleanup(func() { region = antes })
}

// TestLoTecleadoSeEntiendeEnElIdioma: la coma decimal, la fecha y la fórmula se guardan en su
// forma de siempre y se enseñan y se corrigen como se escribieron.
func TestLoTecleadoSeEntiendeEnElIdioma(t *testing.T) {
	for _, x := range []struct{ idioma, texto, crudo, seVe, alEditar, formato string }{
		{"es", "1,5", "1.5", "1,5", "1,5", ""},
		{"en", "1.5", "1.5", "1.5", "1.5", ""},
		{"es", "1.5", "1.5", "1,5", "1,5", ""}, // el punto del teclado numérico
		{"es", "15/3/2024", "45366", "15/3/2024", "15/3/2024", "date"},
		{"es", "12,5 %", "0.125", "12,50 %", "12,5%", "percent"},
		{"es", "=SUMA(1,5;2)", "=SUM(1.5,2)", "3,5", "=SUMA(1,5;2)", ""},
		{"de", "=WENN(WAHR;1,5;0)", "=IF(TRUE,1.5,0)", "1,5", "=WENN(WAHR;1,5;0)", ""},
		{"es", "'007", "'007", "007", "'007", ""},
	} {
		enIdioma(t, x.idioma)
		r := lienzoDePrueba().Rejilla
		if !r.Escribir(x.texto) {
			t.Fatalf("%s: «%s» no se ha escrito", x.idioma, x.texto)
		}
		crudo, seVe, alEditar := r.L.Crudo(0, 0), sinNBSP(r.L.Texto(0, 0)), sinNBSP(r.L.Edicion(0, 0))
		if crudo != x.crudo || seVe != x.seVe || alEditar != x.alEditar || r.L.FormatoNumero(0, 0).ID != porDefecto(x.formato) {
			t.Errorf("%s «%s»: guarda %q, se ve %q, se edita %q y lleva %+v",
				x.idioma, x.texto, crudo, seVe, alEditar, r.L.FormatoNumero(0, 0))
		}
		// Volver a confirmar lo mismo no cambia nada ni añade un paso de deshacer.
		v := r.L.version
		r.Editar("")
		r.Confirmar(0, 0)
		if r.L.version != v {
			t.Errorf("%s «%s»: abrir y cerrar la celda la ha cambiado a %q", x.idioma, x.texto, r.L.Crudo(0, 0))
		}
	}
}

func porDefecto(id string) string {
	if id == "" {
		return "general"
	}
	return id
}

func teclaEd(r *Rejilla, k fyne.KeyName) { r.ed.TypedKey(&fyne.KeyEvent{Name: k}) }

// TestLasFlechasSalenOSeñalan: al introducir, las cuatro salen de la celda; al corregir, las
// de los lados mueven el cursor; y en una fórmula que espera una referencia la señalan.
func TestLasFlechasSalenOSeñalan(t *testing.T) {
	c := lienzoDePrueba()
	r := c.Rejilla
	r.Seleccionar(1, 1, false)
	r.Editar("x")
	teclaEd(r, fyne.KeyRight)
	if r.Editando() || r.L.Crudo(1, 1) != "x" || r.Seleccion() != (Celda{C: 2, F: 1}) {
		t.Fatalf("→ al introducir deja %q y %+v", r.L.Crudo(1, 1), r.Seleccion())
	}
	r.Seleccionar(1, 1, false)
	r.Editar("")
	teclaEd(r, fyne.KeyLeft)
	if !r.Editando() {
		t.Fatal("← corrigiendo ha salido de la celda")
	}
	teclaEd(r, fyne.KeyDown)
	if r.Editando() || r.Seleccion() != (Celda{C: 1, F: 2}) {
		t.Fatalf("↓ corrigiendo una línea deja %+v", r.Seleccion())
	}

	for f, v := range []string{"1", "2", "3"} {
		r.L.Escribir(0, f, v)
	}
	r.Seleccionar(0, 4, false)
	r.Editar("=")
	teclear(r, "SUMA(")
	teclaEd(r, fyne.KeyUp)
	teclaEd(r, fyne.KeyUp)
	if got := r.ed.Texto(); got != "=SUMA(A3" {
		t.Fatalf("dos ↑ señalando dejan %q", got)
	}
	r.ed.TypedShortcut(&desktop.CustomShortcut{
		KeyName: fyne.KeyUp, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift,
	})
	if got := r.ed.Texto(); got != "=SUMA(A1:A3" {
		t.Fatalf("Ctrl+Mayús+↑ deja %q", got)
	}
	teclear(r, ")")
	teclaEd(r, fyne.KeyReturn)
	if r.L.Crudo(0, 4) != "=SUM(A1:A3)" || r.L.Texto(0, 4) != "6" {
		t.Errorf("la fórmula señalada queda %q = %q", r.L.Crudo(0, 4), r.L.Texto(0, 4))
	}
	// Con F2 se corrige: las flechas ya no señalan.
	r.Seleccionar(0, 5, false)
	r.Editar("=")
	teclaEd(r, fyne.KeyF2)
	teclaEd(r, fyne.KeyUp)
	if got := r.ed.Texto(); got != "=" || !r.Editando() {
		t.Errorf("tras F2, ↑ deja %q", got)
	}
	r.Cancelar()
}

// TestAltIntroAbreOtraLinea: la celda la guarda, la enseña y hace crecer la fila, y volver a
// abrirla no la pierde.
func TestAltIntroAbreOtraLinea(t *testing.T) {
	c := lienzoDePrueba()
	pinta(t, 560, 300, c)
	r := c.Rejilla
	r.Editar("a")
	r.ed.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierAlt})
	teclear(r, "b")
	teclaEd(r, fyne.KeyReturn)
	if got := r.L.Crudo(0, 0); got != "a\nb" {
		t.Fatalf("Alt+Intro guarda %q", got)
	}
	if e := r.L.Estilo(0, 0); !e.Ajustar {
		t.Error("la celda no enseña sus líneas")
	}
	if alto := r.L.MedidaDe(false, 0); alto != altoDeLineas(2, EscalonCelda.Tam) {
		t.Errorf("la fila mide %v", alto)
	}
	cp := r.r.celdas[0]
	if cp.texto.Text != "a" || len(cp.mas) != 1 || cp.mas[0].Text != "b" || !cp.mas[0].Visible() {
		t.Errorf("se pintan %q y %d líneas más", cp.texto.Text, len(cp.mas))
	}
	r.Seleccionar(0, 0, false)
	r.Editar("")
	teclaEd(r, fyne.KeyEnd)
	teclear(r, "c")
	r.Confirmar(0, 0)
	if got := r.L.Crudo(0, 0); got != "a\nbc" {
		t.Errorf("al corregirla queda %q", got)
	}
	l := r.L
	for l.Deshacer() { //nolint:revive // hasta el principio
	}
	if l.MedidaDe(false, 0) != AltoCelda || l.Crudo(0, 0) != "" {
		t.Error("deshacer no devuelve la fila a su alto")
	}
}

// TestAjustarTextoHaceCrecerLaFila: por los espacios, y una palabra que no cabe, por donde
// toque.
func TestAjustarTextoHaceCrecerLaFila(t *testing.T) {
	c := lienzoDePrueba()
	r := c.Rejilla
	r.L.Escribir(0, 0, "Un texto que no cabe en una columna de noventa y seis")
	r.L.Escribir(0, 1, strings.Repeat("Largo", 12))
	r.Seleccionar(0, 0, false)
	r.Seleccionar(0, 1, true)
	c.Mandar(CmdEstilo, `{"wrap":true}`)
	for f := range 2 {
		if alto := r.L.MedidaDe(false, f); alto < altoDeLineas(3, EscalonCelda.Tam) {
			t.Errorf("la fila %d mide %v", f+1, alto)
		}
	}
}

// TestLoEscritoEnLaBarraSeGuardaAlSalir: pulsar otra celda, cambiar de hoja o mandar algo desde
// la cinta guarda lo que se estaba escribiendo donde se estaba escribiendo.
func TestLoEscritoEnLaBarraSeGuardaAlSalir(t *testing.T) {
	sinPreferencias(t)
	c := lienzoTraducido(t)
	w := test.NewTempWindow(t, c)
	w.Resize(fyne.NewSize(700, 400))
	r := c.Rejilla
	c.Libro.Anadir("Otra")
	c.Libro.Activar(0)

	escribe := func(texto string) {
		w.Canvas().Focus(c.Barra.ed)
		c.Barra.ed.PonerTexto(texto)
	}
	escribe("uno")
	c.Rejilla.AlEditar() // un cambio de otro sitio no pisa lo que se escribe
	if got := c.Barra.ed.Texto(); got != "uno" {
		t.Fatalf("un cambio ha pisado la barra: %q", got)
	}
	r.Seleccionar(1, 1, false)
	w.Canvas().Focus(r)
	if c.Libro.Crudo(0, 0) != "uno" || c.Libro.Crudo(1, 1) != "" || c.Barra.ed.Texto() != "" {
		t.Fatalf("al pulsar B2 queda A1 %q, B2 %q y la barra %q", c.Libro.Crudo(0, 0), c.Libro.Crudo(1, 1), c.Barra.ed.Texto())
	}

	escribe("dos")
	c.CambiarHoja(1)
	if c.Libro.Crudo(1, 1) != "" || c.Libro.f.hojas[0].celdas[Celda{C: 1, F: 1}] != "dos" {
		t.Errorf("al cambiar de hoja, la barra guarda en %+v", c.Libro.f.hojas)
	}
	c.CambiarHoja(0)
	r.Seleccionar(2, 0, false)
	r.Editar("tres")
	c.CambiarHoja(1)
	if got := c.Libro.f.hojas[0].celdas[Celda{C: 2}]; got != "tres" {
		t.Errorf("al cambiar de hoja con la celda abierta queda %q", got)
	}
	c.CambiarHoja(0)
	r.Seleccionar(0, 3, false)
	r.Editar("cuatro")
	c.Mandar(CmdInsFila, "above")
	if c.Libro.Crudo(0, 4) != "cuatro" || c.Libro.Crudo(0, 3) != "" {
		t.Errorf("insertar una fila con la celda abierta deja %q y %q", c.Libro.Crudo(0, 3), c.Libro.Crudo(0, 4))
	}

	// Escape no guarda.
	r.Seleccionar(3, 3, false)
	escribe("nada")
	c.Barra.ed.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	w.Canvas().Focus(r)
	if got := c.Libro.Crudo(3, 3); got != "" {
		t.Errorf("Escape en la barra ha guardado %q", got)
	}
}

// TestPegarComoExcel: el portapapeles de verdad, entre la rejilla y otro programa.
func TestPegarComoExcel(t *testing.T) {
	c := lienzoDePrueba()
	r := c.Rejilla
	r.Seleccionar(0, 0, false)
	r.Pegar("a\t\"dos\nlíneas\"\t\"hola\"\r\n1,5\t15/3/2024\t\"con \"\"comillas\"\"\ty\"\r\n", false)
	for k, quiere := range map[Celda]string{
		{C: 0, F: 0}: "a", {C: 1, F: 0}: "dos\nlíneas", {C: 2, F: 0}: `"hola"`,
		{C: 0, F: 1}: "1.5", {C: 1, F: 1}: "45366", {C: 2, F: 1}: "con \"comillas\"\ty", {C: 0, F: 2}: "",
	} {
		if got := r.L.Crudo(k.C, k.F); got != quiere {
			t.Errorf("%s: %q y es %q", Ref(k.C, k.F), got, quiere)
		}
	}
	if r.L.FormatoNumero(1, 1).ID != "date" {
		t.Error("la fecha pegada no lleva su formato")
	}
	r.Seleccionar(0, 0, false)
	r.Seleccionar(2, 1, true)
	p := test.NewClipboard()
	r.Copiar(p, false)
	if got := p.Content(); got != "a\t\"dos\nlíneas\"\t\"hola\"\n1,5\t15/3/2024\t\"con \"\"comillas\"\"\ty\"" {
		t.Errorf("se copia %q", got)
	}
	// Una celda copiada rellena todo lo elegido.
	r.Seleccionar(0, 0, false)
	r.Copiar(p, false)
	r.Seleccionar(4, 4, false)
	r.Seleccionar(5, 6, true)
	r.Pegar(p.Content(), false)
	if r.L.Crudo(4, 4) != "a" || r.L.Crudo(5, 6) != "a" {
		t.Error("una celda copiada no rellena el rango elegido")
	}
}

// TestCopiarUnaListaFiltrada no se lleva las filas que no se ven.
func TestCopiarUnaListaFiltrada(t *testing.T) {
	c := lienzoDePrueba()
	r := c.Rejilla
	for i, v := range []string{"Fruta", "pera", "uva", "pera"} {
		r.L.Escribir(0, i, v)
	}
	r.Seleccionar(0, 0, false)
	r.L.AlternarAutofiltro(0, 0, 0, 3)
	if !r.L.Filtrar(0, []string{"uva"}, true) {
		t.Fatal("no filtra")
	}
	r.Seleccionar(0, 3, true)
	p := test.NewClipboard()
	r.Copiar(p, false)
	if p.Content() != "Fruta\npera\npera" {
		t.Errorf("%q", p.Content())
	}
	r.Seleccionar(3, 0, false)
	r.Pegar(p.Content(), false)
	if r.L.Texto(3, 1) != "pera" || r.L.Texto(3, 3) != "" {
		t.Errorf("%q %q", r.L.Texto(3, 1), r.L.Texto(3, 3))
	}
}

// TestCortarYPegarMueve: a otra hoja también, y lo que la citaba la sigue.
func TestCortarYPegarMueve(t *testing.T) {
	c := lienzoDePrueba()
	r := c.Rejilla
	r.L.Escribir(0, 0, "7")
	r.L.Escribir(1, 0, "=A1*2")
	r.L.Escribir(2, 0, "=B1+1")
	c.Libro.Anadir("Otra")
	c.Libro.Activar(0)
	p := test.NewClipboard()
	r.Seleccionar(1, 0, false)
	r.Copiar(p, true)
	c.CambiarHoja(1)
	r.Seleccionar(3, 3, false)
	r.Pegar(p.Content(), false)
	if got := c.Libro.Crudo(3, 3); !strings.Contains(got, "!A1*2") || c.Libro.Texto(3, 3) != "14" {
		t.Errorf("lo cortado llega como %q = %q", got, c.Libro.Texto(3, 3))
	}
	c.CambiarHoja(0)
	if c.Libro.Crudo(1, 0) != "" || c.Libro.Crudo(2, 0) != "=Otra!D4+1" || c.Libro.Texto(2, 0) != "15" {
		t.Errorf("en la hoja de antes queda B1 %q y C1 %q = %q", c.Libro.Crudo(1, 0), c.Libro.Crudo(2, 0), c.Libro.Texto(2, 0))
	}
	r.Seleccionar(5, 5, false)
	r.Pegar(p.Content(), false) // ya movido, lo que queda es una copia
	if got := c.Libro.Crudo(5, 5); got != "=E6*2" {
		t.Errorf("pegarlo otra vez deja %q", got)
	}
}

// TestLosRotulosDelGraficoSeLeenComoEnLaHoja: una fecha de rótulo sale como fecha y no como
// su número de serie, y los números del eje llevan los separadores de aquí.
func TestLosRotulosDelGraficoSeLeenComoEnLaHoja(t *testing.T) {
	lz := lienzoDePrueba()
	lz.Cargar(`{"active":0,"sheets":[{"name":"H","cells":{"A1":"45366","B1":"1.5","A2":"45367","B2":"2"},` +
		`"formats":{"A1":{"id":"date"},"A2":{"id":"date"}},"charts":[{"id":"g","type":"bar","range":"A1:B2"}]}]}`)
	g := lz.Libro.Graficos()[0]
	todo := ""
	for _, m := range (&TarjetaGrafico{lz: lz, id: "g"}).vista(g).Escena.Marcas {
		todo += m.Text + "|" + m.Title + "|"
	}
	if !strings.Contains(todo, "15/3/2024") || strings.Contains(todo, "45366") || !strings.Contains(todo, "1,5") {
		t.Errorf("los textos del gráfico: %s", todo)
	}
}

// TestCtrlMasYMenosInsertanYEliminan es «con filas o columnas enteras, Ctrl++…» de
// sheets-entrada.test.tsx.
func TestCtrlMasYMenosInsertanYEliminan(t *testing.T) {
	lz := lienzoDePrueba()
	lz.Cargar(`{"active":0,"sheets":[{"name":"H","cells":{"A1":"a","B1":"b","A2":"c"}}]}`)
	r, l := lz.Rejilla, lz.Libro
	ctrl := fyne.KeyModifierShortcutDefault
	hay := func(que string) {
		t.Helper()
		if s := l.Crudo(0, 0) + "|" + l.Crudo(1, 0) + "|" + l.Crudo(2, 0) + "|" + l.Crudo(0, 1); s != que {
			t.Errorf("queda %s, y tiene que quedar %s", s, que)
		}
	}
	r.Seleccionar(0, 0, false)
	if r.insertarOEliminar(fyne.KeyPlus, ctrl) {
		t.Error("con una celda, Ctrl++ es el zoom del editor")
	}
	r.SeleccionarEnteras(true)
	r.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyEqual, Modifier: ctrl | fyne.KeyModifierShift})
	hay("|||a")
	r.SeleccionarEnteras(true)
	r.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyMinus, Modifier: ctrl})
	hay("a|b||c")
	r.SeleccionarEnteras(false)
	r.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyPlus, Modifier: ctrl})
	hay("|a|b|")
	r.SeleccionarEnteras(false)
	r.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyMinus, Modifier: ctrl})
	hay("a|b||c")
}
