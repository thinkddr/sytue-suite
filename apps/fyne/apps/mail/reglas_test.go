// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLasFrasesDeLaReglaSonLasDeLaWeb: condición, acción y la frase entera, con la
// enumeración del idioma.
func TestLasFrasesDeLaReglaSonLasDeLaWeb(t *testing.T) {
	tr := traductor(t)
	carpeta := func(string) string { return "Archivo" }
	if got := CondicionRegla(tr, "es", "newsletter@", "factura"); got != "Remitente contiene «newsletter@» y Asunto contiene «factura»" {
		t.Errorf("condición: %q", got)
	}
	if got := CondicionRegla(tr, "es", "", ""); got != tr.T("rules.conditionAny", nil) {
		t.Errorf("sin condición: %q", got)
	}
	if got := AccionRegla(tr, "es", carpeta, "ar", true, true); got != "Mover a Archivo, Marcar como leído y Destacar" {
		t.Errorf("acción: %q", got)
	}
	d := BorradorRegla{De: "banco@", MoverA: "ar", Leido: true}
	if got := FraseRegla(tr, "es", carpeta, d); got != "A los correos de «banco@»: voy a moverlos a Archivo y marcarlos como leídos." {
		t.Errorf("frase: %q", got)
	}
	if got := FraseRegla(tr, "es", carpeta, BorradorRegla{Asunto: "x"}); got != tr.T("rules.sentenceNothing", map[string]any{"who": tr.T("rules.whoSubject", map[string]any{"subject": "x"})}) {
		t.Errorf("sin acción: %q", got)
	}
}

// TestLasReglasSeCreanConElAsistente: sin condición no se sigue; «otra carpeta» sin
// elegir tampoco; al crear, la regla va activa con lo elegido y se vuelve a la lista.
func TestLasReglasSeCreanConElAsistente(t *testing.T) {
	s := servicioConTodas()
	s.reglas = []api.MailFilter{{ID: "r1", Name: "Boletines", Enabled: true, MatchFrom: "newsletter@", MoveTo: "ar"}}
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	tr := traductor(t)
	g := b.verReglas(nil)
	if !hayDialogo(w.Canvas(), tr.T("rules.title", nil)) || len(g.lista) != 1 {
		t.Fatalf("la lista: %v %+v", g.estado, g.lista)
	}
	g.empezar(BorradorRegla{})
	if !hayDialogo(w.Canvas(), tr.T("rules.newTitle", nil)) || hayDialogo(w.Canvas(), tr.T("rules.title", nil)) {
		t.Fatal("el asistente no sustituye a la lista")
	}
	if g.puedeSeguir() {
		t.Fatal("sin condición se deja seguir")
	}
	g.de.PonerTexto("banco@")
	g.irA(1)
	if g.puedeSeguir() {
		t.Fatal("sin acción se deja seguir")
	}
	g.borrador.Leido = true
	if !g.puedeSeguir() {
		t.Fatal("con «marcar como leído» no se deja seguir")
	}
	g.otra = true
	if g.puedeSeguir() {
		t.Fatal("con «otra carpeta» sin elegir se deja seguir")
	}
	g.borrador.MoverA = "pr"
	if !g.puedeSeguir() {
		t.Fatal("con destino y acción no se deja seguir")
	}
	g.irA(2)
	g.crear()
	if !slices.Contains(s.llamadas, "CreateFilter(,banco@,,pr,true,false)") {
		t.Fatalf("crear: %v", s.llamadas)
	}
	if g.paso != -1 || len(g.lista) != 2 || !hayDialogo(w.Canvas(), tr.T("rules.title", nil)) {
		t.Errorf("tras crear: paso %d, %d reglas", g.paso, len(g.lista))
	}
}

// TestLasReglasSeActivanYSeBorranConVuelta: el interruptor manda la regla entera y
// vuelve si el servidor dice que no; borrar también.
func TestLasReglasSeActivanYSeBorranConVuelta(t *testing.T) {
	s := servicioConTodas()
	s.reglas = []api.MailFilter{{ID: "r1", Enabled: true, MatchFrom: "a@"}}
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	g := b.verReglas(nil)
	g.alternar(g.lista[0])
	if g.lista[0].Enabled || !slices.Contains(s.llamadas, "UpdateFilter(r1,false)") {
		t.Fatalf("desactivar: %+v %v", g.lista[0], s.llamadas)
	}
	s.errTriaje = api.ErrMailTooLarge
	g.alternar(g.lista[0])
	if g.lista[0].Enabled {
		t.Error("el cambio rechazado se ha quedado puesto")
	}
	g.borrar(g.lista[0])
	if len(g.lista) != 1 {
		t.Error("el borrado rechazado ha quitado la regla")
	}
	if _, titulo := ultimoAviso(b); titulo != traductor(t).T("rules.deleteFailed", nil) {
		t.Errorf("aviso: %q", titulo)
	}
}

// TestCrearReglaDesdeUnCorreoAbreElAsistente: con el remitente como condición y nombre.
func TestCrearReglaDesdeUnCorreoAbreElAsistente(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	c := b.P.Bandeja.Conversaciones[0]
	if b.P.Acciones.CrearRegla == nil {
		t.Fatal("«Crear regla» no se ofrece")
	}
	g := b.crearReglaDesde(c)
	de := c.Ultimo.De[0].Correo
	if !hayDialogo(w.Canvas(), traductor(t).T("rules.newTitle", nil)) || g.paso != 0 {
		t.Fatal("no se abre el asistente")
	}
	if g.de.Texto() != de || g.borrador.De != de || g.borrador.Nombre != de || !g.puedeSeguir() {
		t.Errorf("el remitente no está puesto: campo %q, borrador %+v", g.de.Texto(), g.borrador)
	}
}

// TestEnElMovilElAsistenteNoEnsanchaElDialogo: a 360 la botonera se sale por la
// derecha, como en la web, en vez de ensanchar el diálogo entero; y la fila de una
// regla recorta por letras.
func TestEnElMovilElAsistenteNoEnsanchaElDialogo(t *testing.T) {
	s := servicioConTodas()
	s.reglas = []api.MailFilter{{ID: "r1", Enabled: true, MatchFrom: "newsletter@example.org"}}
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(360, 740))
	g := b.verReglas(nil)
	if w := g.caja.MinSize().Width; w > g.ancho {
		t.Errorf("la lista pide %g y el cuerpo mide %g", w, g.ancho)
	}
	g.empezar(BorradorRegla{De: "newsletter@", MoverA: "ar"})
	g.irA(2)
	if w := g.caja.MinSize().Width; w > g.ancho {
		t.Errorf("el resumen pide %g y el cuerpo mide %g: la botonera ensancha el diálogo", w, g.ancho)
	}
}

// TestLaBotoneraDelAsistenteSeVe: «Continuar» y «Crear regla» están dentro del diálogo,
// en escritorio y en el teléfono, en los tres pasos. El pie (`anchoLibre`) no declara
// ancho para no ensanchar el diálogo, y el diálogo, que pega el pie a la derecha con su
// ancho mínimo, lo ponía en el canto derecho con ancho 0: la botonera entera se pintaba
// fuera y solo asomaba la «V» de «Volver a las reglas». No había forma de avanzar.
//
// Visto en ROJO a mano el 2026-12-22 con el pie de antes: «Continuar» empezaba en x=1132
// a 1280 (el diálogo acaba en 1000) y en x=493 a 360; y con el pie a todo el ancho pero
// sin partir, a 360 los pasos 2 y 3 sacaban «Continuar» y «Crear regla» 18 y 26 px.
func TestLaBotoneraDelAsistenteSeVe(t *testing.T) {
	tr := traductor(t)
	for _, tam := range []fyne.Size{fyne.NewSize(1280, 800), fyne.NewSize(360, 740)} {
		b, _, _ := buzonConVentana(t, servicioConTodas(), tam)
		g := b.verReglas(nil)
		g.empezar(BorradorRegla{De: "newsletter@", MoverA: "ar"})
		d := fyne.CurrentApp().Driver()
		for paso, rotulo := range []string{tr.T("ui.wizard.next", nil), tr.T("ui.wizard.next", nil), tr.T("rules.create", nil)} {
			g.irA(paso)
			x0 := d.AbsolutePositionForObject(g.d).X
			x1 := x0 + g.d.Size().Width
			var hallado *ui.Boton
			var buscar func(fyne.CanvasObject)
			buscar = func(o fyne.CanvasObject) {
				if bt, ok := o.(*ui.Boton); ok && bt.Texto == rotulo {
					hallado = bt
				}
				for _, h := range hijos(o) {
					buscar(h)
				}
			}
			buscar(g.d.Pie)
			if hallado == nil {
				t.Fatalf("a %v, paso %d: no hay «%s» en el pie", tam.Width, paso+1, rotulo)
			}
			x := d.AbsolutePositionForObject(hallado).X
			if x < x0 || x+hallado.Size().Width > x1+0.5 {
				t.Errorf("a %v, paso %d: «%s» va de %.1f a %.1f y el diálogo de %.1f a %.1f",
					tam.Width, paso+1, rotulo, x, x+hallado.Size().Width, x0, x1)
			}
		}
	}
}

// TestLaCapturaDeReglasSeGuarda (SYTUE_CAPTURAS): la lista y los tres pasos, en
// escritorio, y la lista y el primer paso en el móvil.
func TestLaCapturaDeReglasSeGuarda(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	for _, tam := range []fyne.Size{fyne.NewSize(1280, 800), fyne.NewSize(360, 740)} {
		pre := "reglas"
		if tam.Width < 400 {
			pre = "movil-reglas"
		}
		s := servicioConTodas()
		s.reglas = []api.MailFilter{
			{ID: "r1", Name: "Boletines", Enabled: true, MatchFrom: "newsletter@", MoveTo: "ar", MarkRead: true},
			{ID: "r2", Enabled: false, MatchSubject: "factura", MarkFlagged: true},
		}
		b, w, _ := buzonConVentana(t, s, tam)
		g := b.verReglas(nil)
		guardar(t, filepath.Join(dir, pre+".png"), w.Canvas().Capture())
		g.empezar(BorradorRegla{})
		g.de.PonerTexto("newsletter@")
		guardar(t, filepath.Join(dir, pre+"-paso1.png"), w.Canvas().Capture())
		g.irA(1)
		g.borrador.MoverA = "tr"
		g.pintar()
		guardar(t, filepath.Join(dir, pre+"-paso2.png"), w.Canvas().Capture())
		g.borrador.MoverA = "ar"
		g.irA(2)
		guardar(t, filepath.Join(dir, pre+"-paso3.png"), w.Canvas().Capture())
	}
}

// TestElResumenLlevaEditar: las dos primeras filas del resumen llevan «Editar» (del
// catálogo común, no escrito a mano) y vuelven a su paso; la de «Cuándo» no lleva.
// Medido en la web a 1280: con «Editar» la fila mide 37,75 con su filete (36,75 sin
// él), el texto baja 3 px y la última, sin filete, 33,25.
func TestElResumenLlevaEditar(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	tr := traductor(t)
	g := b.verReglas(nil)
	g.empezar(BorradorRegla{De: "banco@", Leido: true})
	g.irA(2)
	var editar []*ui.Enlace
	var resumen *ui.Resumen
	var mirar func(fyne.CanvasObject)
	mirar = func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Enlace); ok && e.Texto == tr.T("ui.review.edit", nil) {
			editar = append(editar, e)
		}
		if r, ok := o.(*ui.Resumen); ok {
			resumen = r
		}
		for _, h := range hijos(o) {
			mirar(h)
		}
	}
	mirar(g.caja)
	if resumen == nil || len(editar) != 2 || len(resumen.Filas) != 3 {
		t.Fatalf("«Editar» en %d filas; quiero 2 de 3 en el `ReviewSummary` de la suite", len(editar))
	}
	if editar[0].Texto != "Editar" || editar[0].Nombre != "Editar "+tr.T("rules.summaryWhich", nil) {
		t.Errorf("«Editar»: %q, nombre accesible %q", editar[0].Texto, editar[0].Nombre)
	}
	// Las filas, con su `py-2.5`: el resumen es el borde, las tres y sus dos filetes.
	altos := []float32{42, 42, 38}
	if alto, quiero := resumen.Size().Height, 2*tema.Borde+altos[0]+altos[1]+altos[2]+2*tema.Borde; alto != quiero {
		t.Errorf("el resumen mide %g de alto y en la web %g (filas de %v)", alto, quiero, altos)
	}
	if y := editar[0].Position().Y - tema.Borde - ui.MargenResumenY; y != 3 {
		t.Errorf("«Editar» en y=%g de su fila y el texto en la web a 3", y)
	}
	if y := editar[1].Position().Y - tema.Borde - ui.MargenResumenY - altos[0] - tema.Borde; y != 3 {
		t.Errorf("el segundo «Editar» en y=%g de su fila y en la web a 3", y)
	}
	editar[1].AlPulsar()
	if g.paso != 1 {
		t.Errorf("«Editar» de «Qué hago» lleva al paso %d", g.paso)
	}
}

// Con el teclado, el botón de «Continuar» se rehacía en cada paso y el foco se quedaba en
// el viejo: el segundo Intro volvía a avanzar sin mirar si se podía, y el cuarto se salía
// de los tres pasos.
//
// VISTO EN ROJO (2026-12-29) antes de usar `ui.Asistente`: panic: runtime error: index out
// of range [3] with length 3, en `asistente`.
func TestIntroSeguidoNoSeSaleDelAsistente(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	g := b.verReglas(nil)
	g.empezar(BorradorRegla{De: "banco@"})
	c := w.Canvas()
	intro := func() {
		if f := c.Focused(); f != nil {
			f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		}
	}
	c.Focus(ofrece(w, traductor(t).T("ui.wizard.next", nil)))
	for range 5 { // la tecla mantenida repite
		intro()
	}
	if g.paso != 1 {
		t.Fatalf("Intro mantenido lleva al paso %d; quiero que se pare en el 1, que no tiene acción elegida", g.paso)
	}
	// El foco se va al encabezado del paso, como en la web: Intro ahí no hace nada.
	g.borrador.Leido = true
	g.pintar()
	intro()
	if g.paso != 1 {
		t.Errorf("Intro en el encabezado ha llevado al paso %d", g.paso)
	}
	if b, es := c.Focused().(*ui.Boton); es {
		t.Errorf("tras cambiar de paso el foco sigue en «%s»", b.Texto)
	}
}
