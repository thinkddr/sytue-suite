// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestSeleccionarEnLaPapelera: restaurar varias no pregunta y se deshace; borrarlas para
// siempre pregunta con su número; la que falla se queda marcada.
func TestSeleccionarEnLaPapelera(t *testing.T) {
	s := &servicioFalso{papelera: fotosDePrueba(5), porPagina: 100}
	a, w := appDePrueba(t, s)
	a.Ir(RutaPapelera)
	ids := idsDe(a.pap.fotos)
	a.empezarSeleccion(a.pap.fotos[0]) // mantener pulsada
	a.alternar(a.pap.fotos[1])
	barra := barraSeleccion(a.v, a.datosPapelera().Teselas)
	if mandoCon(barra, a.v.Traduce("trash.restore")) == nil || mandoCon(barra, a.v.Traduce("trash.purge")) == nil {
		t.Fatal("la barra no ofrece «Restaurar» o «Borrar para siempre»")
	}
	if mandoCon(barra, a.v.Traduce("gallery.downloadSelected")) != nil || mandoCon(barra, a.v.Traduce("viewer.delete")) != nil {
		t.Fatal("la barra ofrece mandos que en la papelera no valen")
	}
	s.noRestaura = map[string]bool{ids[1]: true}
	a.restaurarSeleccion()
	fyne.DoAndWait(func() {})
	if w.Canvas().Overlays().Top() != nil || posicion(a.pap.fotos, ids[0]) >= 0 || !slices.Equal(idsDe(a.marcadas()), ids[1:2]) {
		t.Fatalf("en la papelera %v, marcadas %v", idsDe(a.pap.fotos), idsDe(a.marcadas()))
	}
	if !slices.Contains(titulos(a), a.v.T.T("gallery.batchFailed", i18n.Vars{"count": 1})) {
		t.Errorf("no se dice la que no salió: %q", titulos(a))
	}
	antes := contar(s, "GET /api/v1/trash")
	deshacerUltimo(t, a)
	if contar(s, "DELETE /api/v1/assets/"+ids[0]) != 1 || contar(s, "GET /api/v1/trash") != antes+1 {
		t.Fatalf("«Deshacer» no la devolvió a la papelera ni volvió a pedirla: %v", s.vistas())
	}

	a.salirDeSeleccion()
	marcar(a, ids[2], ids[3])
	a.purgarSeleccion()
	if contar(s, "DELETE /api/v1/trash") != 0 {
		t.Fatal("borrar para siempre no preguntó")
	}
	if !seLee(w.Canvas().Overlays().Top(), a.v.Traduce("trash.purgeSelectedConfirm", i18n.Vars{"count": 2})) {
		t.Error("la pregunta no dice cuántas son")
	}
	pulsarConfirmar(t, w)
	fyne.DoAndWait(func() {})
	if contar(s, "DELETE /api/v1/trash") != 2 || posicion(a.pap.fotos, ids[2]) >= 0 || a.marcas().seleccion != nil {
		t.Fatalf("quedan %v, pedido %v", idsDe(a.pap.fotos), s.vistas())
	}

	marcar(a, ids[4])
	a.teclaSuelta(&fyne.KeyEvent{Name: fyne.KeyDelete}) // aquí Supr no borra nada
	if w.Canvas().Overlays().Top() != nil {
		t.Error("Supr en la papelera abrió la pregunta de borrar")
	}
	a.teclaSuelta(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if a.marcas().seleccion != nil {
		t.Error("Escape no sale de la selección")
	}
}

// recorrer pasa por todo lo que hay montado, con su sitio en la pantalla.
func recorrer(o fyne.CanvasObject, p fyne.Position, f func(fyne.CanvasObject, fyne.Position)) {
	p = p.Add(o.Position())
	f(o, p)
	var hijos []fyne.CanvasObject
	switch x := o.(type) {
	case *fyne.Container:
		hijos = x.Objects
	case fyne.Widget:
		hijos = test.WidgetRenderer(x).Objects()
	}
	for _, h := range hijos {
		recorrer(h, p, f)
	}
}

// seLee dice si ese texto está a la vista, también dentro de un widget o de un diálogo.
func seLee(o fyne.CanvasObject, texto string) bool {
	hay := false
	recorrer(o, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		switch x := o.(type) {
		case *canvas.Text:
			hay = hay || x.Text == texto
		case *ui.Parrafo:
			hay = hay || x.Texto == texto
		}
	})
	return hay
}

// appConRepetidas la deja en «Repetidas» con dos grupos: tres fotos y dos.
func appConRepetidas(t *testing.T) (*App, *servicioVivo, [][]api.Photo) {
	t.Helper()
	a, s := appViva(t, 6)
	a.Ir(RutaRepetidas)
	fyne.DoAndWait(func() {})
	grupos := [][]api.Photo{slices.Clone(s.fotos[:3]), slices.Clone(s.fotos[3:5])}
	for _, g := range grupos {
		for i := range g {
			g[i].Favorite = i == 1 // la sugerida
		}
	}
	a.rep = estadoRepetidas{grupos: grupos}
	a.pintar()
	return a, s, grupos
}

func idsDeGrupos(g [][]api.Photo) [][]string {
	out := make([][]string, len(g))
	for i, x := range g {
		out[i] = idsDe(x)
	}
	return out
}

// TestQuedarseConUnaRepetidaSeDeshace: del grupo salen solo las que se tiraron, sigue si
// quedan dos y «Deshacer» lo repone donde estaba.
func TestQuedarseConUnaRepetidaSeDeshace(t *testing.T) {
	a, s, grupos := appConRepetidas(t)
	antes := idsDeGrupos(grupos)
	s.niega["DELETE "+grupos[0][2].ID] = true
	a.quedarse(grupos[0], grupos[0][0])
	fyne.DoAndWait(func() {})
	ver, _ := a.gruposRepetidos()
	if got := idsDeGrupos(ver); len(got) != 2 || !slices.Equal(got[0], []string{antes[0][0], antes[0][2]}) {
		t.Fatalf("con una que no se pudo tirar, los grupos son %v", got)
	}
	if a.rep.error == "" {
		t.Error("no se dice que una no se pudo tirar")
	}
	delete(s.niega, "DELETE "+grupos[0][2].ID)
	a.quedarse(ver[0], ver[0][0])
	fyne.DoAndWait(func() {})
	if ver, _ = a.gruposRepetidos(); len(ver) != 1 || a.rep.error != "" {
		t.Fatalf("grupos %v, error %q", idsDeGrupos(ver), a.rep.error)
	}
	for _, av := range slices.Clone(a.avisos.Avisos()) {
		if av.AlPulsarAccion != nil {
			av.AlPulsarAccion()
			fyne.DoAndWait(func() {})
		}
	}
	if ver, _ = a.gruposRepetidos(); !slices.EqualFunc(idsDeGrupos(ver), antes, slices.Equal[[]string]) {
		t.Fatalf("tras deshacer %v y eran %v", idsDeGrupos(ver), antes)
	}
}

// TestQuedarseConLasSugeridas: pregunta con el número, tira las demás de cada grupo que se
// ve —las de uno descartado, no— y un solo «Deshacer» las devuelve todas.
func TestQuedarseConLasSugeridas(t *testing.T) {
	a, s, grupos := appConRepetidas(t)
	a.rep.grupos = append(a.rep.grupos, []api.Photo{{ID: "x1"}, {ID: "x2"}})
	a.descartarGrupo(a.rep.grupos[2])
	d := a.datosRepetidas()
	pantalla := PantallaRepetidas(a.v, d)
	primarios := 0
	recorrer(pantalla, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if b, ok := o.(*ui.Boton); ok && b.Texto == a.v.Traduce("dup.keep") && b.Variante == ui.Primario {
			primarios++
		}
	})
	if primarios != 2 || !seLee(pantalla, a.v.Traduce("dup.best")) {
		t.Errorf("sugeridas en primario: %d", primarios)
	}
	a.w = test.NewWindow(nil)
	defer a.w.Close()
	a.quedarseConLasSugeridas()
	fyne.DoAndWait(func() {})
	if n := contar(s.servicioFalso, "DELETE /api/v1/assets/"); n != 0 {
		t.Fatal("no preguntó antes")
	}
	if !seLee(a.w.Canvas().Overlays().Top(), a.v.T.T("dup.keepAllConfirm", i18n.Vars{"count": 3})) {
		t.Error("la pregunta no dice cuántas van a la papelera")
	}
	pulsarConfirmar(t, a.w)
	fyne.DoAndWait(func() {})
	for _, f := range []api.Photo{grupos[0][0], grupos[0][2], grupos[1][0]} {
		if contar(s.servicioFalso, "DELETE /api/v1/assets/"+f.ID) != 1 {
			t.Errorf("no se tiró %s", f.ID)
		}
	}
	if ver, _ := a.gruposRepetidos(); len(ver) != 0 {
		t.Fatalf("quedan grupos: %v", idsDeGrupos(ver))
	}
	if !slices.Contains(textosDePantalla(a.scroll.Content), a.v.Traduce("dup.empty.title")) {
		t.Error("sin grupos a la vista no sale el estado vacío")
	}
	deshacerUltimo(t, a)
	if ver, _ := a.gruposRepetidos(); len(ver) != 2 || contar(s.servicioFalso, "POST /api/v1/assets/") != 3 {
		t.Fatalf("un «Deshacer» no las devolvió todas: %v", s.vistas())
	}
}

// TestDescartarUnGrupoDeRepetidas: no vuelve a proponerse en este dispositivo hasta que se
// pide, y un grupo con una foto menos es otro.
func TestDescartarUnGrupoDeRepetidas(t *testing.T) {
	a, _, grupos := appConRepetidas(t)
	a.descartarGrupo(grupos[0])
	ver, aparte := a.gruposRepetidos()
	if len(ver) != 1 || len(aparte) != 1 {
		t.Fatalf("se ven %d y hay %d aparte", len(ver), len(aparte))
	}
	mostrar := a.v.T.T("dup.showDismissed", i18n.Vars{"count": 1})
	pantalla := func() fyne.CanvasObject { return PantallaRepetidas(a.v, a.datosRepetidas()) }
	if botonDeLaPantalla(pantalla(), mostrar) == nil || botonDeLaPantalla(pantalla(), a.v.Traduce("dup.restoreGroup")) != nil {
		t.Fatal("los descartados se tienen que poder ver, y solo si se piden")
	}
	a.datosRepetidas().AlVerDescartados()
	if botonDeLaPantalla(pantalla(), a.v.Traduce("dup.restoreGroup")) == nil {
		t.Fatal("un grupo descartado no ofrece «Volver a proponer»")
	}
	a.rep = estadoRepetidas{grupos: [][]api.Photo{grupos[0][:2], grupos[0]}} // al volver a entrar
	if ver, aparte = a.gruposRepetidos(); len(ver) != 1 || len(ver[0]) != 2 || len(aparte) != 1 {
		t.Fatalf("al volver se ven %v y aparte %v", idsDeGrupos(ver), idsDeGrupos(aparte))
	}
	deshacerUltimo(t, a)
	if _, aparte = a.gruposRepetidos(); len(aparte) != 0 {
		t.Error("«Deshacer» no lo vuelve a proponer")
	}
}

// TestLasRepetidasCabenEnUnTelefono: a 390 px un grupo de tres envuelve en vez de salirse.
func TestLasRepetidasCabenEnUnTelefono(t *testing.T) {
	a, _, _ := appConRepetidas(t)
	a.v.Ventana = 390
	pantalla := PantallaRepetidas(a.v, a.datosRepetidas())
	pantalla.Resize(fyne.NewSize(390, ui.AltoA(pantalla, 390)))
	n := 0
	recorrer(pantalla, fyne.Position{}, func(o fyne.CanvasObject, p fyne.Position) {
		if _, ok := o.(*Miniatura); ok {
			n++
			if p.X < 0 || p.X+o.Size().Width > 390 {
				t.Errorf("una repetida va de %.0f a %.0f", p.X, p.X+o.Size().Width)
			}
		}
	})
	if n != 5 {
		t.Fatalf("se pintan %d repetidas de 5", n)
	}
}

// TestQuedarmeConEstaCabeEnTodosLosIdiomas: la columna mide lo que la miniatura.
//
// VISTO EN ROJO con el icono delante: en español salía «Quedarme con e…».
func TestQuedarmeConEstaCabeEnTodosLosIdiomas(t *testing.T) {
	a, _, _ := appConRepetidas(t)
	for _, l := range i18n.Locales {
		tr, err := Traductor(l)
		if err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		v := a.v
		v.T = tr
		vistos := 0
		recorrer(PantallaRepetidas(v, a.datosRepetidas()), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			b, ok := o.(*ui.Boton)
			if !ok || b.Texto != v.Traduce("dup.keep") {
				return
			}
			vistos++
			suelto := ui.NuevoBoton(b.Texto, nil).Con(b.Variante, ui.TallaSM).ConIcono(b.Icono, 0)
			if n := suelto.MinSize().Width; n > b.Ancho+ui.HolguraRotulo {
				t.Errorf("%s: %q pide %.0f y la columna deja %.0f", l, b.Texto, n, b.Ancho)
			}
		})
		if vistos == 0 {
			t.Fatalf("%s: no hay ningún «%s»", l, v.Traduce("dup.keep"))
		}
	}
}

func TestLaHoraConSegundosEsLaDelIdioma(t *testing.T) {
	momento := time.Date(2026, 7, 24, 18, 3, 22, 0, time.UTC)
	f := api.Photo{Width: 4032, Height: 3024, SizeBytes: 3_100_000}
	for _, l := range []i18n.Locale{"es", "da", "el"} {
		h := horaConSegundos(l, momento)
		if corta := i18n.FormatTimeDigits(l, momento); len(h) != len(corta)+3 {
			t.Errorf("%s: %q a partir de %q", l, h, corta)
		}
	}
	a, _ := appViva(t, 1)
	if got := datosDeRepetida(a.v, f)[0].Texto; got != "4032 × 3024 · "+i18n.FormatBytes(a.v.T.Locale(), 3_100_000) {
		t.Errorf("%q", got)
	}
}
