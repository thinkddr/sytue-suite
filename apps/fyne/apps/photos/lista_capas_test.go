// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

func llamada(nombre string, dentro ...api.PasoReceta) api.PasoReceta {
	p := capaNueva(model.PasoRelleno)
	if dentro != nil {
		p = capaNueva(model.PasoGrupo)
		p.Pasos = dentro
	}
	p.Nombre = nombre
	return p
}

// conLasCapas es el editor en su pestaña, con esas: 0 «fondo», 1 «grupo» con 2 «dentro» y
// 3 «encima», y 4 «arriba».
func conLasCapas(t *testing.T) (*App, fyne.Window, *estadoEditor) {
	t.Helper()
	a, _, w, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(200, 100)))
	e.pestana = pestanaDeCapas
	a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{
		llamada("fondo"), llamada("grupo", llamada("dentro"), llamada("encima")), llamada("arriba"),
	}})
	return a, w, e
}

// enPantalla son los nombres de la lista, de arriba abajo, con un punto por cada grupo en el que
// están.
func enPantalla(e *estadoEditor) (nombres []string) {
	capas := capasDe(e.receta)
	for _, f := range e.taller.filas {
		nombres = append(nombres, strings.Repeat("·", capas[f.n].Nivel)+capas[f.n].Paso.Nombre)
	}
	return nombres
}

func filaCon(t *testing.T, e *estadoEditor, nombre string) *filaArrastrable {
	t.Helper()
	return enElEditor(t, e, func(f *filaArrastrable) bool { return strings.HasPrefix(f.Nombre, nombre) })
}

// elegirDelMenu abre el de una capa y pulsa esa opción.
func elegirDelMenu(t *testing.T, a *App, w fyne.Window, capa, opcion string) {
	t.Helper()
	rotulo := a.v.Traduce("editor.layerOptions", i18n.Vars{"name": capa})
	enElEditor(t, a.ed, func(b *ui.BotonIcono) bool { return b.Rotulo == rotulo }).Tapped(&fyne.PointEvent{})
	pulsarEnElMenu(t, a, w, opcion)
}

func pulsarEnElMenu(t *testing.T, a *App, w fyne.Window, clave string) {
	t.Helper()
	var x *ui.ElementoMenu
	recorrer(w.Canvas().Overlays().Top(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if m, es := o.(*ui.ElementoMenu); es && x == nil && (m.Texto == a.v.Traduce(clave) || m.Texto == clave) {
			x = m
		}
	})
	if x == nil {
		t.Fatalf("el menú no tiene %q", clave)
	}
	if x.Inerte {
		t.Fatalf("%q no se puede pulsar", clave)
	}
	x.Tapped(&fyne.PointEvent{})
}

// Las de este fichero, VISTAS EN ROJO (2026-12-28) quitando lo que vigilan: el orden, los grupos
// cerrados, el bloqueo en cada sitio, la marca donde no cabe, Escape, la parte que se pinta, las
// luces de un relieve, la fusión que no hace nada, la recta y los topes de un degradado.

// TestLaListaEsUnArbol: arriba lo de encima, lo de un grupo debajo de él, y cerrado no se ve.
// Buscar las enseña sueltas.
func TestLaListaEsUnArbol(t *testing.T) {
	a, _, e := conLasCapas(t)
	comprobar := func(que string, quiero ...string) {
		t.Helper()
		if got := enPantalla(e); !slices.Equal(got, quiero) {
			t.Errorf("%s se ve %v y toca %v", que, got, quiero)
		}
	}
	comprobar("abierto", "arriba", "grupo", "·encima", "·dentro", "fondo")
	cerrar := a.v.Traduce("editor.groupCollapse", i18n.Vars{"name": "grupo"})
	enElEditor(t, e, func(b *ui.BotonIcono) bool { return b.Rotulo == cerrar }).Tapped(&fyne.PointEvent{})
	comprobar("cerrado", "arriba", "grupo", "fondo")

	buscar := enElEditor(t, e, func(c *ui.Entrada) bool { return c.Rotulo == a.v.Traduce("editor.layerSearch") })
	buscar.PonerTexto("EN")
	comprobar("buscando", "·encima", "·dentro")
	if enElEditor(t, e, func(c *ui.Entrada) bool { return c.Rotulo == a.v.Traduce("editor.layerSearch") }) != buscar {
		t.Error("escribir cambia el campo por otro: se pierde el foco")
	}
	buscar.PonerTexto("nada de esto")
	if !seLee(e.capa, a.v.Traduce("editor.layersNone")) {
		t.Error("no dice que no hay ninguna")
	}
	buscar.PonerTexto("")
	comprobar("sin buscar", "arriba", "grupo", "fondo")
	// El retoque va siempre debajo de las capas, aunque esté después en la receta.
	retoque := api.PasoReceta{Tipo: model.PasoOjosRojos, Params: map[string]float64{"x": 0.5, "y": 0.5, "radio": 0.1}, Nombre: "retoque"}
	r := e.receta.Clonar()
	r.Pasos = append(r.Pasos, retoque)
	a.cambiarReceta(r)
	comprobar("con un retoque", "arriba", "grupo", "fondo", "retoque")
}

// TestElMenuDeUnaCapa: lo que se hace con ella, desde su menú y de una vez al deshacer.
func TestElMenuDeUnaCapa(t *testing.T) {
	a, w, e := conLasCapas(t)
	antes := e.receta
	for _, c := range []struct {
		capa, opcion string
		quiero       []string
		vale         func(p api.PasoReceta) bool // la elegida, o la del menú si no hay
	}{
		{"fondo", "editor.layerIntoGroup", []string{"arriba", "grupo", "·fondo", "·encima", "·dentro"}, nil},
		{"dentro", "editor.layerOutOfGroup", []string{"arriba", "dentro", "grupo", "·encima", "fondo"}, nil},
		{"grupo", "editor.ungroup", []string{"arriba", "encima", "dentro", "fondo"}, nil},
		{"arriba", "editor.groupLayers", []string{"", "·arriba", "grupo", "·encima", "·dentro", "fondo"}, nil},
		{"arriba", "editor.layerClip", nil, func(p api.PasoReceta) bool { return p.Recorta }},
		{"arriba", "editor.layerLock", nil, func(p api.PasoReceta) bool { return p.Bloqueo }},
		{"arriba", "editor.layerDelete", []string{"grupo", "·encima", "·dentro", "fondo"}, nil},
	} {
		elegirDelMenu(t, a, w, c.capa, c.opcion)
		if got := enPantalla(e); c.quiero != nil && !slices.Equal(got, c.quiero) {
			t.Errorf("%s en «%s» deja %v y toca %v", c.opcion, c.capa, got, c.quiero)
		}
		if c.vale != nil && !slices.ContainsFunc(capasDe(e.receta), func(s arbol.Suelta) bool { return s.Paso.Nombre == c.capa && c.vale(s.Paso) }) {
			t.Errorf("%s no hace nada en «%s»", c.opcion, c.capa)
		}
		if err := model.Receta(e.receta).Valida(); err != nil {
			t.Error(err)
		}
		a.deshacerEditor()
		if !e.receta.Igual(antes) {
			t.Fatalf("deshacer %s deja %v", c.opcion, enPantalla(e))
		}
		e.elegir()
		a.pintarEditor()
	}
	// La etiqueta va en su propio menú, y se ve en la fila.
	elegirDelMenu(t, a, w, "arriba", "editor.layerTag")
	pulsarEnElMenu(t, a, w, catalogo().Etiquetas[2].Rotulo)
	if p := e.receta.Pasos[2]; p.Etiqueta != 3 {
		t.Errorf("la etiqueta es la %d", p.Etiqueta)
	}
	if n := filaCon(t, e, "arriba").Nombre; !strings.Contains(n, a.v.Traduce(catalogo().Etiquetas[2].Rotulo)) {
		t.Errorf("la fila se lee %q", n)
	}
}

// TestVariasCapasALaVez: elegidas con Ctrl y con Mayúsculas, lo del menú es para todas; y las
// enlazadas cambian juntas, menos en lo que una se queda para sí.
func TestVariasCapasALaVez(t *testing.T) {
	a, w, e := conLasCapas(t)
	orden := []int{4, 1, 3, 2, 0}
	e.taller.pulsar(orden, 4, false, false)
	e.taller.pulsar(orden, 0, true, false)
	if got := e.elegidas(); !slices.Equal(got, []int{4, 0}) {
		t.Fatalf("con Ctrl quedan %v", got)
	}
	elegirDelMenu(t, a, w, "fondo", "editor.layerLink")
	e.elegir(0)
	e.taller.conCapa("", func(p *api.PasoReceta) { *p = conParams(*p, map[string]float64{mandoOpacidad: 0.4}) })
	if o := e.receta.Pasos[2].Params[mandoOpacidad]; o != 0.4 {
		t.Errorf("la enlazada se queda con %v", o)
	}
	e.elegir()
	a.pintarEditor()
	elegirDelMenu(t, a, w, "arriba", "editor.opacity")
	e.elegir(0)
	e.taller.conCapa("", func(p *api.PasoReceta) { *p = conParams(*p, map[string]float64{mandoOpacidad: 0.7}) })
	if o := e.receta.Pasos[2].Params[mandoOpacidad]; o != 0.4 {
		t.Errorf("la suya, que no comparte, pasa a %v", o)
	}

	e.elegir()
	e.taller.pulsar(orden, 1, false, false)
	e.taller.pulsar(orden, 0, false, true)
	if got := e.elegidas(); !slices.Equal(got, []int{1, 3, 2, 0}) {
		t.Fatalf("con Mayúsculas quedan %v", got)
	}
	e.taller.borrarCapa()
	if got := enPantalla(e); !slices.Equal(got, []string{"arriba"}) {
		t.Errorf("Supr deja %v", got)
	}
}

// TestUnaCapaBloqueadaNoSeToca: ni sus mandos, ni sus asas, ni Supr; desbloqueada, sí.
func TestUnaCapaBloqueadaNoSeToca(t *testing.T) {
	a, w, e := conLasCapas(t)
	e.taller.anyadir(model.PasoTrazado)
	if len(e.taller.encima().Asas) == 0 {
		t.Fatal("una forma no tiene asas")
	}
	nombre := a.v.Traduce("editor.rectangle")
	elegirDelMenu(t, a, w, nombre, "editor.layerLock")
	antes := e.receta
	if s := e.taller.encima(); len(s.Asas) != 0 || s.Marco != nil {
		t.Error("bloqueada, se sigue agarrando")
	}
	if !seLee(e.capa, a.v.Traduce("editor.layerIsLocked")) || seLee(e.capa, a.v.Traduce("editor.blend")) {
		t.Error("bloqueada, enseña sus mandos y no por qué no")
	}
	e.taller.empujar(0.1, 0)
	e.taller.borrarCapa()
	if !e.receta.Igual(antes) {
		t.Error("bloqueada, ha cambiado")
	}
	if e.aviso != a.v.Traduce("editor.layerIsLocked") {
		t.Errorf("avisa %q", e.aviso)
	}
	elegirDelMenu(t, a, w, nombre, "editor.layerLock")
	e.taller.empujar(0.1, 0)
	if e.receta.Igual(antes) {
		t.Error("desbloqueada, no se mueve")
	}
}

// TestSoloEsaCapa: aislada se ve sola, y sin guardar nada en la receta.
func TestSoloEsaCapa(t *testing.T) {
	a, w, e := conLasCapas(t)
	antes := e.receta
	elegirDelMenu(t, a, w, "dentro", "editor.layerIsolate")
	if !e.receta.Igual(antes) {
		t.Fatal("aislar cambia la receta")
	}
	vista := a.pintarLienzo()
	if model.Receta(vista).Valida() != nil || vista.Igual(antes) || !api.Receta(arbol.Aislar(model.Receta(antes), 2)).Igual(vista) {
		t.Errorf("se pinta %+v", vista.Pasos)
	}
	e.taller.elegir()
	if !a.pintarLienzo().Igual(antes) {
		t.Error("sin elegir ninguna, sigue aislada")
	}
	e.taller.elegir(0)
	if !a.pintarLienzo().Igual(antes) {
		t.Error("la siguiente que se elige sale aislada")
	}
}

// TestLosEstadosDeCapas: se guarda qué se ve y vuelve; buscando, se guarda la búsqueda.
func TestLosEstadosDeCapas(t *testing.T) {
	a, w, e := conLasCapas(t)
	abrir := func() {
		t.Helper()
		enElEditor(t, e, func(b *ui.BotonIcono) bool { return b.Rotulo == a.v.Traduce("editor.states") }).Tapped(&fyne.PointEvent{})
	}
	guardar := func(clave, nombre string) {
		t.Helper()
		abrir()
		pulsarEnElMenu(t, a, w, clave)
		var campo *ui.Entrada
		recorrer(w.Canvas().Overlays().Top(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			if c, es := o.(*ui.Entrada); es {
				campo = c
			}
		})
		if campo == nil {
			t.Fatal("no pregunta el nombre")
		}
		campo.PonerTexto(nombre)
		mandoCon(w.Canvas().Overlays().Top(), a.v.Traduce("ui.save")).Tapped(&fyne.PointEvent{})
	}
	guardar("editor.stateSave", "todas")
	e.taller.ocultar([]int{0}, true)
	e.taller.ajustar(func() { e.taller.buscada.Nombre = "arriba" })
	guardar("editor.stateSaveQuery", "la de arriba")
	e.taller.ajustar(func() { e.taller.buscada = model.Consulta{} })

	vistas := func() (n []bool) {
		for _, s := range capasDe(e.receta) {
			n = append(n, !s.Paso.Oculto)
		}
		return n
	}
	abrir()
	pulsarEnElMenu(t, a, w, "todas")
	if got := vistas(); !slices.Equal(got, []bool{true, true, true, true, true}) {
		t.Errorf("«todas» enseña %v", got)
	}
	abrir()
	pulsarEnElMenu(t, a, w, "la de arriba")
	if got := vistas(); !got[4] || got[0] {
		t.Errorf("«la de arriba» enseña %v", got)
	}
	abrir()
	pulsarEnElMenu(t, a, w, a.v.Traduce("editor.stateDelete", i18n.Vars{"name": "todas"}))
	if len(e.receta.Estados) != 1 {
		t.Errorf("quedan %v", e.receta.Estados)
	}
	if err := model.Receta(e.receta).Valida(); err != nil {
		t.Error(err)
	}
	// «Volver al original» se los lleva también, y se deshace de una vez.
	con := e.receta
	h := e.restablecer()
	if len(h.receta.Pasos)+len(h.receta.Estados) != 0 {
		t.Errorf("restablecida queda %+v", h.receta)
	}
	if h = h.deshacer(); !h.receta.Igual(con) {
		t.Errorf("vuelve %+v", h.receta)
	}
}

// TestUnaCapaSeArrastraASuSitio: encima, debajo o dentro de un grupo, según por dónde se deje.
// Con el dedo no: arrastrar es mover el panel.
func TestUnaCapaSeArrastraASuSitio(t *testing.T) {
	_, _, e := conLasCapas(t)
	antes := e.receta
	llevar := func(cual, junto string, por float32) {
		t.Helper()
		f := filaCon(t, e, cual)
		capas := capasDe(e.receta)
		i := slices.IndexFunc(e.taller.filas, func(x filaDeCapa) bool { return capas[x.n].Paso.Nombre == junto })
		o := e.taller.filas[i].obj
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(o).AddXY(o.Size().Width/2, o.Size().Height*por)
		test.WidgetRenderer(f)
		if f.alArrastrar == nil {
			t.Fatal("no se arrastra")
		}
		f.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{AbsolutePosition: pos}})
	}
	marcas := func() (n int) {
		for _, f := range e.taller.filas {
			for _, m := range f.marca {
				if m.Visible() {
					n++
				}
			}
		}
		return n
	}
	for _, c := range []struct {
		cual, junto string
		por         float32
		quiero      []string
	}{
		{"arriba", "fondo", 0.9, []string{"grupo", "·encima", "·dentro", "fondo", "arriba"}},
		{"arriba", "fondo", 0.1, []string{"grupo", "·encima", "·dentro", "arriba", "fondo"}},
		{"fondo", "grupo", 0.5, []string{"arriba", "grupo", "·fondo", "·encima", "·dentro"}},
		{"dentro", "arriba", 0.1, []string{"dentro", "arriba", "grupo", "·encima", "fondo"}},
	} {
		llevar(c.cual, c.junto, c.por)
		if marcas() != 1 {
			t.Errorf("mientras se arrastra hay %d marcas", marcas())
		}
		e.taller.soltarCapa()
		if got := enPantalla(e); !slices.Equal(got, c.quiero) {
			t.Errorf("«%s» junto a «%s» al %v deja %v y toca %v", c.cual, c.junto, c.por, got, c.quiero)
		}
		e.taller.conLista(func(model.Receta) (model.Receta, int) { return model.Receta(antes), -1 })
	}
	// Escape la deja donde estaba, y un grupo no cabe dentro de sí.
	llevar("arriba", "fondo", 0.9)
	if !e.taller.dejarDeLlevar() || !e.receta.Igual(antes) || e.taller.llevada != nil {
		t.Error("Escape la suelta donde no era")
	}
	llevar("grupo", "dentro", 0.1)
	if marcas() != 0 {
		t.Error("enseña una marca donde no cabe")
	}
	e.taller.soltarCapa()
	if !e.receta.Igual(antes) {
		t.Errorf("un grupo dentro de sí deja %v", enPantalla(e))
	}
	t.Cleanup(ui.TactilDePrueba(true))
	e.taller.a.pintarEditor()
	if filaCon(t, e, "arriba").alArrastrar != nil {
		t.Error("con el dedo se arrastra la capa y no el panel")
	}
}

// TestLasRutasDistinguenLosGrupos: dos grupos en el mismo puesto de grupos distintos se pliegan
// cada uno por su cuenta.
func TestLasRutasDistinguenLosGrupos(t *testing.T) {
	r := model.Receta{Version: 1, Pasos: []model.Paso{
		llamada("a", llamada("b", llamada("c")), llamada("d", llamada("e"))),
		llamada("f", llamada("g", llamada("h"))),
	}}
	vistas := map[string]bool{}
	for _, x := range rutas(arbol.Sueltas(r)) {
		if vistas[x] {
			t.Errorf("la ruta %s está repetida", x)
		}
		vistas[x] = true
	}
	if len(vistas) != 8 {
		t.Errorf("hay %d rutas", len(vistas))
	}
}

// ---- El inspector ----

// TestUnaMascaraDePartes: la que había es la primera; se pinta en la elegida, se juntan como se
// diga y quitarlas no rompe nada.
func TestUnaMascaraDePartes(t *testing.T) {
	a, w, e := conLasCapas(t)
	e.elegir(4)
	e.taller.ponerMascara(model.MascaraLineal)
	e.taller.ponerMascara(model.MascaraCompuesta)
	k := e.elegida().Mascara
	if k.Tipo != model.MascaraCompuesta || len(k.Partes) != 1 || k.Partes[0].Tipo != model.MascaraLineal {
		t.Fatalf("queda %+v", k)
	}
	if len(e.taller.encima().Asas) != 2 {
		t.Error("la parte lineal no enseña sus dos asas")
	}
	pulsarEditor(t, a, "editor.maskPartAdd")
	pulsarEnElMenu(t, a, w, "editor.maskBrush")
	if e.parte != 1 || e.taller.puesta != herramientaPincel {
		t.Fatalf("la parte es la %d y la herramienta, %s", e.parte, e.taller.puesta)
	}
	arrastrarFoto(e.lienzo, punto{0.2, 0.2}, punto{0.6, 0.6})
	e.lienzo.DragEnd()
	if k = e.elegida().Mascara; len(k.Partes) != 2 || len(k.Partes[1].Trazos) != 1 || len(capasDe(e.receta)) != 5 {
		t.Fatalf("pintar en la segunda parte deja %+v", k)
	}
	enElEditor(t, e, func(b *ui.Boton) bool { return strings.HasPrefix(b.Rotulo, a.v.Traduce("editor.maskOperation")) }).Tapped(&fyne.PointEvent{})
	resta := catalogo().Operaciones[1]
	pulsarEnElMenu(t, a, w, resta.Signo+"  "+a.v.Traduce(resta.Rotulo))
	if op := e.elegida().Mascara.Partes[1].Op; op != resta.ID {
		t.Errorf("la operación es %q", op)
	}
	if err := model.Receta(e.receta).Valida(); err != nil {
		t.Error(err)
	}
	for range 2 {
		quitar, _, _ := strings.Cut(a.v.Traduce("editor.maskPartDelete", i18n.Vars{"name": "#"}), "#")
		enElEditor(t, e, func(b *ui.BotonIcono) bool { return strings.HasPrefix(b.Rotulo, quitar) }).Tapped(&fyne.PointEvent{})
	}
	if k = e.elegida().Mascara; len(k.Partes) != 0 {
		t.Errorf("quedan %d partes", len(k.Partes))
	}
}

// TestLosEfectosDeUnaCapa: todos se añaden, enseñan sus mandos, que valen, y se quitan. Un
// relieve lleva hasta tres luces.
func TestLosEfectosDeUnaCapa(t *testing.T) {
	a, w, e := conLasCapas(t)
	e.elegir(4)
	a.pintarEditor()
	pulsarEditor(t, a, "editor.layerEffects")
	for i, x := range catalogo().EfectosDeCapa {
		pulsarEditor(t, a, "editor.effectAdd")
		pulsarEnElMenu(t, a, w, x.Rotulo)
		if p := e.elegida(); len(p.Efectos) != i+1 || p.Efectos[i].Tipo != x.ID {
			t.Fatalf("%s: quedan %+v", x.ID, p.Efectos)
		}
		if err := model.Receta(e.receta).Valida(); err != nil {
			t.Errorf("%s: %v", x.ID, err)
		}
		for _, m := range x.Formas[0] {
			if m.Rotulo != "" && !seLee(e.capa, a.v.Traduce(m.Rotulo)) && m.Que != mandoInterruptor {
				t.Errorf("%s: no se ve %s", x.ID, m.Rotulo)
			}
		}
	}
	// Mover un mando del último cambia el último, y de una vez.
	radio := enElEditor(t, e, func(s *ui.Deslizador) bool {
		return s.Rotulo == a.v.Traduce("editor.blur") || s.Rotulo == a.v.Traduce("editor.radius") || s.Max < 0.2
	})
	pasos := e.hechos()
	radio.AlCambiar(0.011)
	radio.AlCambiar(0.012)
	n := len(catalogo().EfectosDeCapa)
	if ef := e.elegida().Efectos[n-1]; ef.Params["radio"] != 0.012 || e.hechos() != pasos+1 {
		t.Errorf("el desenfoque queda en %v con %d cambios", ef.Params, e.hechos()-pasos)
	}

	relieve := slices.IndexFunc(catalogo().EfectosDeCapa, func(x efectoDelCatalogo) bool { return x.ID == model.EfectoRelieve })
	e.taller.ajustar(func() { e.taller.efectoAbierto = relieve })
	luces := func() int { return lucesDe(e.elegida().Efectos[relieve]) }
	for quiero := 1; quiero <= 2; quiero++ {
		pulsarEditor(t, a, "editor.lightAdd")
		if luces() != quiero {
			t.Fatalf("hay %d luces de más y tocan %d", luces(), quiero)
		}
		elevaciones := 0
		recorrer(e.capa, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			if s, es := o.(*ui.Deslizador); es && s.Min == 0 && s.Max == 90 {
				elevaciones++
			}
		})
		if elevaciones != quiero+1 {
			t.Errorf("con %d luces hay mandos para %d", quiero+1, elevaciones)
		}
	}
	if mandoCon(e.capa, a.v.Traduce("editor.lightAdd")) != nil {
		t.Error("ofrece una cuarta luz")
	}
	if err := model.Receta(e.receta).Valida(); err != nil {
		t.Error(err)
	}
	pulsarEditor(t, a, "editor.lightRemove")
	if luces() != 1 {
		t.Errorf("quitar una deja %d", luces())
	}
	for range n {
		enElEditor(t, e, func(b *ui.BotonIcono) bool {
			return slices.ContainsFunc(catalogo().EfectosDeCapa, func(x efectoDelCatalogo) bool {
				return b.Rotulo == a.v.Traduce("editor.effectDelete", i18n.Vars{"name": a.v.Traduce(x.Rotulo)})
			})
		}).Tapped(&fyne.PointEvent{})
	}
	if ef := e.elegida().Efectos; len(ef) != 0 {
		t.Errorf("quedan %+v", ef)
	}
}

// TestLaFusionAFondo: la gamma y las curvas se guardan, y lo que no hace nada no se escribe.
func TestLaFusionAFondo(t *testing.T) {
	a, _, e := conLasCapas(t)
	e.elegir(4)
	a.pintarEditor()
	pulsarEditor(t, a, "editor.blendOptions")
	gamma := enElEditor(t, e, func(s *ui.Deslizador) bool { return s.Rotulo == a.v.Traduce("editor.blendGamma") })
	gamma.AlCambiar(1)
	if e.elegida().Fusion == nil || e.elegida().Fusion.Gamma != 1 {
		t.Fatalf("la fusión queda en %+v", e.elegida().Fusion)
	}
	gamma.AlDobleClic()
	if e.elegida().Fusion != nil {
		t.Errorf("la gamma de siempre se escribe: %+v", e.elegida().Fusion)
	}
	rango := func() *CurvaEditable { return enElEditor(t, e, func(c *CurvaEditable) bool { return c.Recta }) }
	rango().AlCambiar([]float64{0, 0, 0.5, 1, 1, 1}, "punto1")
	de := func(i int) {
		t.Helper()
		enElEditor(t, e, func(s *ui.Segmentado) bool { return s.Rotulo == a.v.Traduce("editor.blendRange") }).AlElegir(i)
	}
	de(1)
	rango().AlCambiar([]float64{0, 1, 1, 0}, "punto1")
	if f := e.elegida().Fusion; len(f.Rangos) != 1 || len(f.Rangos[0].Fondo) != 6 || len(f.Rangos[0].Capa) != 4 {
		t.Fatalf("los tonos quedan en %+v", f)
	}
	if err := model.Receta(e.receta).Valida(); err != nil {
		t.Error(err)
	}
	pulsarEditor(t, a, "editor.blendSmooth")
	if !e.elegida().Fusion.Rangos[0].Suave {
		t.Error("no se suaviza")
	}
	curva := enElEditor(t, e, func(c *CurvaEditable) bool { return len(c.Puntos) == 4 && c.Puntos[1] == 1 && c.Puntos[3] == 0 })
	curva.AlCambiar(slices.Clone(curvaLlena), "punto1")
	de(0)
	curva = enElEditor(t, e, func(c *CurvaEditable) bool { return len(c.Puntos) == 6 })
	curva.AlCambiar(slices.Clone(curvaLlena), "punto1")
	if f := e.elegida().Fusion; f != nil {
		t.Errorf("sin nada que hacer se escribe %+v", f)
	}
}

// TestLaCurvaDeTonosVaRecta: la de una fusión une sus puntos con rectas, y suavizada, no.
func TestLaCurvaDeTonosVaRecta(t *testing.T) {
	puntos := []float64{0, 0, 0.5, 1, 1, 0}
	tinta := func(m image.Image) int { _, _, _, a := m.At(20, 60).RGBA(); return int(a) }
	if tinta(dibujarCurva(puntos, true, 100, 100)) == 0 {
		t.Error("la recta no pasa por donde toca")
	}
	if tinta(dibujarCurva([]float64{0, 0, 0.5, 1, 1, 0}, false, 100, 100)) != 0 {
		t.Error("la suavizada pasa por la recta")
	}
}

// ---- El degradado ----

// TestLosColoresDeUnDegradado: los dos de siempre van en sus parámetros, y con otro o movidos,
// en su lista; volver a los dos deja de escribirla.
func TestLosColoresDeUnDegradado(t *testing.T) {
	params := capaNueva(model.PasoRampa).Params
	paradas := paradasDe(params, nil, 2)
	if len(paradas) != 2 || paradas[0][0] != 0 || paradas[1][0] != 1 {
		t.Fatalf("empieza en %v", paradas)
	}
	otras := []parada{paradas[0], colorEntre(paradas, 0.25), paradas[1]}
	_, lista := conParadas(params, otras, 2)
	if len(lista) != 3*model.NumerosPorParada || !slices.Equal(paradasDe(params, lista, 2), otras) {
		t.Fatalf("tres se escriben %v", lista)
	}
	otras = []parada{paradas[0], {0.7, 1, 1, 1, 1}}
	if _, lista = conParadas(params, otras, 2); !slices.Equal(paradasDe(params, lista, 2), otras) {
		t.Errorf("una movida de su sitio se escribe %v", lista)
	}
	otras = []parada{{0, 0.1, 0.2, 0.3, 0.4}, {1, 0.5, 0.6, 0.7, 0.8}}
	nuevos, lista := conParadas(params, otras, 2)
	if lista != nil || !slices.Equal(paradasDe(nuevos, nil, 2), otras) {
		t.Errorf("los dos de siempre se escriben %v y %v", nuevos, lista)
	}
	if c := colorEntre([]parada{{0, 0, 0, 0, 0}, {1, 1, 0.5, 0, 1}}, 0.5); c != (parada{0.5, 0.5, 0.25, 0, 0.5}) {
		t.Errorf("a la mitad hay %v", c)
	}
}

// TestElDegradadoSeEditaConPunterosYTeclas: un toque añade el color que ya había, arrastrar no
// pasa de los de al lado, las flechas lo mueven y Supr lo quita, menos los dos últimos.
func TestElDegradadoSeEditaConPunterosYTeclas(t *testing.T) {
	a, w, e := conLasCapas(t)
	e.taller.anyadir(model.PasoRampa)
	g := enElEditor(t, e, func(*Degradado) bool { return true })
	en := func(x float64) fyne.Position {
		return fyne.NewPos(margenCurva+float32(x)*(g.Size().Width-2*margenCurva), 8)
	}
	g.Tapped(&fyne.PointEvent{Position: en(0.5)})
	paradas := func() []parada {
		p := e.elegida()
		return paradasDe(p.Params, p.Paradas, 2)
	}
	if p := paradas(); len(p) != 3 || !casi(p[1][0], 0.5) || g.Elegida != 1 {
		t.Fatalf("un toque deja %v con el %d", p, g.Elegida)
	}
	g.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: en(1.4)}, Dragged: fyne.NewDelta(en(1.4).X-en(0.5).X, 0)})
	g.DragEnd()
	if p := paradas(); p[1][0] != 1 {
		t.Errorf("arrastrado más allá del último queda en %v", p)
	}
	g.mover(0, 0.2)
	g.mover(1, 0.1)
	if p := paradas(); p[1][0] != 0.2 {
		t.Errorf("llevado antes del primero queda en %v", p)
	}
	g.mover(1, 1)
	g.mover(0, 0)
	m, es := w.Canvas().Focused().(*puntoConFoco)
	if !es || m.i != 1 {
		t.Fatalf("el foco está en %T", w.Canvas().Focused())
	}
	m.KeyDown(&fyne.KeyEvent{Name: "LeftShift"})
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	m.KeyUp(&fyne.KeyEvent{Name: "LeftShift"})
	if p := paradas(); p[1][0] != 0.95 || w.Canvas().Focused() != m {
		t.Errorf("con Mayúsculas y la flecha queda en %v", p)
	}
	if n := m.AccessibilityLabel(); !strings.Contains(n, "95") {
		t.Errorf("se lee %q", n)
	}
	// Su color y su opacidad son los del elegido.
	enElEditor(t, e, func(s *ui.Deslizador) bool { return s.Rotulo == a.v.Traduce("editor.opacity") }).AlCambiar(0.25)
	if p := paradas(); p[1][4] != 0.25 || p[0][4] != 0.8 {
		t.Errorf("la opacidad queda en %v", p)
	}
	for range 3 {
		m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	}
	if p := paradas(); len(p) != 2 {
		t.Errorf("Supr deja %v", p)
	}
	if err := model.Receta(e.receta).Valida(); err != nil {
		t.Error(err)
	}
}

// TestLaBarraDelDegradado: los colores donde tocan y, por lo transparente, el damero.
func TestLaBarraDelDegradado(t *testing.T) {
	m := dibujarDegradado([]parada{{0, 1, 0, 0, 1}, {1, 0, 0, 1, 1}}, 101, 10, 101)
	if c := m.At(50, 5).(color.NRGBA); c.R < 125 || c.R > 130 || c.B < 125 || c.B > 130 {
		t.Errorf("en medio hay %v", c)
	}
	m = dibujarDegradado([]parada{{0, 0, 0, 0, 0}, {1, 0, 0, 0, 0}}, 100, 10, 100)
	if m.At(1, 1) == m.At(6, 1) || m.At(1, 1) != m.At(6, 6) {
		t.Error("no hay damero detrás")
	}
	if s := fmt.Sprint(m.At(6, 1)); s != "{255 255 255 255}" {
		t.Errorf("el cuadro claro es %s", s)
	}
}
