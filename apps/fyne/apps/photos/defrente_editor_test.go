// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// VISTAS EN ROJO (2026-12-29), una a una: con lo de dentro ya pintado debajo, dejando guardar o recortar
// desde la vista, sin volver a la foto de partida, sin preguntar al salir, y mirando sin encoger ni
// quedarse donde se suelta.

func redonda() api.PasoReceta {
	return deformar.ConModo(capaNueva(model.PasoProyeccion), model.ProyeccionEsfera)
}

// deFrente abre la capa elegida, y espera a que esté.
func (x *seleccionando) deFrente() {
	x.t.Helper()
	pulsarEditor(x.t, x.a, "editor.editFlat")
	if x.e.deFrente == nil {
		x.t.Fatal("no se abre")
	}
}

func (x *seleccionando) seDice(clave string) bool { return seLee(x.e.capa, x.a.v.Traduce(clave)) }

func (x *seleccionando) inerte(clave string) bool {
	x.t.Helper()
	return mandoDelEditor(x.t, x.a, clave).(*ui.Boton).Inerte
}

func (x *seleccionando) hay(clave string) bool {
	return mandoCon(x.e.capa, x.a.v.Traduce(clave)) != nil
}

func TestLoHechoDeFrenteSeQuedaEnLaCapa(t *testing.T) {
	luz := deAjuste()
	x := conForma(t, luz, redonda())
	x.a.moverAjuste(api.PasoContraste, 0.1) // ya hay algo que guardar
	x.e.taller.elegir(1)
	foto, fuera := x.e.original, x.e.receta
	lanzar := x.a.lanzar
	var enVuelo func()
	x.a.lanzar = func(f func()) { enVuelo = f }
	pulsarEditor(t, x.a, "editor.editFlat")
	if !x.e.abriendo || !x.seDice("editor.working") || x.e.editable() {
		t.Error("mientras se abre no lo dice, o deja tocar la foto")
	}
	x.a.lanzar = lanzar
	enVuelo()
	if x.e.deFrente == nil || x.e.original == foto || len(x.e.receta.Pasos) != 0 || !x.seDice("editor.editingFlat") {
		t.Fatal("lo que se edita no es la vista")
	}
	if !x.e.sucia() {
		t.Error("abierta la vista, lo cambiado en la foto ya no cuenta")
	}
	// Se ve lo que hay debajo: la foto gris, con su exposición.
	if c := x.seVe(200, 150); c.R <= 120 || c.R != c.G {
		t.Errorf("de frente se ve %v", c)
	}
	if partida, err := x.e.otras.buscar(t.Context(), ""); err != nil || partida.Imagen != x.e.original {
		t.Error("el pincel de deshacer vuelve a otra foto")
	}
	// Sin lo que es de la foto entera.
	if x.hay("editor.crop") || x.hay("editor.states") || !x.inerte("editor.save") {
		t.Error("queda algo de la foto entera")
	}
	x.a.alternarRecorte()
	x.a.runaEditor('r')
	lanzados := 0
	x.a.lanzar = func(f func()) { lanzados++; f() }
	x.a.guardarEdicion()
	x.a.lanzar = lanzar
	if x.e.recortando || lanzados > 0 || x.e.guardando || len(x.e.receta.Pasos) != 0 {
		t.Errorf("una tecla hace algo de la foto entera: %+v", x.e.receta.Pasos)
	}
	pulsarEditor(t, x.a, "editor.addLayer")
	enElMenu := func(clave string) (hay bool) {
		recorrer(x.w.Canvas().Overlays().Top(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			m, es := o.(*ui.ElementoMenu)
			hay = hay || es && m.Texto == x.a.v.Traduce(clave)
		})
		return hay
	}
	if enElMenu("editor.projection") || !enElMenu("editor.meshWarp") {
		t.Error("deja poner una vista dentro de otra")
	}
	x.w.Canvas().Overlays().Remove(x.w.Canvas().Overlays().Top())
	x.e.pestana = pestanaDeSeleccion
	x.a.pintarEditor()
	if x.seDice("editor.selSaved") {
		t.Error("deja guardar una selección que se perdería")
	}
	x.e.pestana = pestanaDeAjustes
	x.a.pintarEditor()
	if !x.seDice("editor.groupLight") || x.seDice("editor.groupGeometry") || x.seDice("editor.lens") || x.hay("editor.tabAi") {
		t.Error("los ajustes no son los de una vista")
	}

	// Dos pinceladas y un paso atrás: es otro deshacer.
	x.a.runaEditor('b')
	x.trazar(40, 30, 80, 30)
	x.trazar(40, 90, 80, 90)
	x.a.deshacerEditor()
	x.conCtrl(fyne.KeyS, 0)
	if x.e.deFrente != nil || x.e.original != foto || x.e.capaElegida != 1 || x.e.taller.puesta != herramientaMover {
		t.Fatal("al terminar no se vuelve a la foto, con la capa elegida")
	}
	if partida, err := x.e.otras.buscar(t.Context(), ""); err != nil || partida.Imagen != foto {
		t.Error("de vuelta, el pincel de deshacer sigue en la vista")
	}
	p := x.capa().Pasos
	if len(p) != 1 || p[0].Tipo != model.PasoPintura || len(p[0].Trazos) != 1 {
		t.Fatalf("en la capa queda %+v", p)
	}
	// Y fuera, un solo paso atrás lo quita entero.
	x.a.deshacerEditor()
	if !x.e.receta.Igual(fuera) {
		t.Errorf("deshecho queda %+v", x.e.receta.Pasos)
	}
	validaLaReceta(t, x.e)
}

// Lo de dentro puede volver a abrirse, y lo que se calculó a medias en un sitio no acaba en el otro.
func TestSeSigueConLoQueYaTeniaLaVista(t *testing.T) {
	suya := capaNueva(model.PasoProyeccion)
	suya.Pasos = []api.PasoReceta{pintadita()}
	x := conForma(t, suya)
	x.deFrente()
	if len(x.e.receta.Pasos) != 1 || x.e.vistaSucia() {
		t.Fatalf("se abre con %+v", x.e.receta.Pasos)
	}
	if c := x.e.original.NRGBAAt(40, 30); c.R != c.G {
		t.Errorf("lo de dentro está pintado en la foto de la vista: %v", c)
	}
	x.a.runaEditor('m')
	x.arrastrar(punto{0.1, 0.1}, punto{0.3, 0.3}, punto{0.5, 0.5})
	x.e.taller.rellenarSeleccion()
	if len(x.e.receta.Pasos) != 2 {
		t.Fatal("en la vista no se rellena")
	}
	x.e.pestana = pestanaDeCapas
	x.a.pintarEditor()
	if !x.hay("editor.layerFilter") || x.hay("editor.states") {
		t.Error("deja guardar qué capas se ven, y se perdería")
	}
	sigue := x.e.taller.siSigue()
	if !sigue() {
		t.Error("en la misma vista no sigue")
	}
	x.a.terminarDeFrente()
	if sigue() || !x.e.taller.siSigue()() {
		t.Error("lo empezado en la vista sigue en la foto")
	}
	if p := x.capa().Pasos; len(p) != 2 || x.e.receta.Seleccion != nil {
		t.Errorf("en la capa queda %+v", p)
	}
	// Vaciarla la deja sin pasos.
	x.deFrente()
	x.a.cambiarReceta(api.RecetaVacia())
	pulsarEditor(t, x.a, "editor.flatDone")
	if p := x.capa().Pasos; p != nil {
		t.Errorf("vaciada queda %+v", p)
	}
	validaLaReceta(t, x.e)
}

func TestSalirDeFrenteSinTerminar(t *testing.T) {
	x := conForma(t, capaNueva(model.PasoProyeccion))
	x.e.guardada = x.e.receta.Clonar()
	pregunta := func() bool { return x.w.Canvas().Overlays().Top() != x.e.capa }
	x.deFrente()
	pulsarEditor(t, x.a, "common.cancel")
	if x.e.deFrente != nil || pregunta() {
		t.Fatal("sin haber hecho nada, no sale o pregunta")
	}
	x.deFrente()
	x.a.runaEditor('b')
	x.trazar(40, 30, 80, 30)
	// Escape suelta primero la herramienta y la capa.
	x.tecla(fyne.KeyEscape)
	x.tecla(fyne.KeyEscape)
	if x.e.deFrente == nil || pregunta() || x.e.taller.puesta != herramientaMover {
		t.Fatal("Escape no suelta primero la herramienta")
	}
	x.tecla(fyne.KeyEscape)
	if !pregunta() || x.e.deFrente == nil {
		t.Fatal("con algo hecho no pregunta")
	}
	aceptar := mandoCon(x.w.Canvas().Overlays().Top(), x.a.v.Traduce("editor.leave"))
	aceptar.Tapped(&fyne.PointEvent{})
	if x.e.deFrente != nil || x.capa().Pasos != nil || x.e.sucia() {
		t.Errorf("salir sin terminar deja %+v", x.capa())
	}
	// Y del editor tampoco se sale sin preguntar, aunque solo haya algo en la vista.
	x.deFrente()
	x.a.runaEditor('b')
	x.trazar(40, 30, 80, 30)
	if !x.e.sucia() {
		t.Error("con algo hecho en la vista no hay nada que guardar")
	}
	x.a.salirDelEditor()
	if x.a.ed == nil || !pregunta() {
		t.Error("se sale sin preguntar")
	}
}

func TestMirarAOtroLado(t *testing.T) {
	x := conForma(t, redonda())
	x.e.guardada = x.e.receta.Clonar()
	x.deFrente()
	mando := x.e.lienzo.mando
	if !mando.Visible() || mando.AccessibilityLabel() != x.a.v.Traduce("editor.lookAround") {
		t.Fatal("no se puede mirar a otro lado con el teclado")
	}
	giro := func() float64 { return x.e.deFrente.paso.Params["giro"] }
	mando.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	con := giro()
	if con <= 0 {
		t.Errorf("a la derecha mira a %v", con)
	}
	mando.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	mando.TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	if giro() != 0 || x.e.deFrente == nil {
		t.Errorf("de vuelta mira a %v", giro())
	}
	// Tirando de la foto hacia la izquierda se ve lo de la derecha; mientras, en pequeño y sin encoger.
	mide, talla := x.e.original.Rect, x.e.talla
	x.llevar(300, 150, 200, 150)
	if x.e.original.Rect.Dx() > ladoAprisa || x.e.talla != talla {
		t.Errorf("arrastrando mide %v y ocupa %v", x.e.original.Rect, x.e.talla)
	}
	tirado := giro()
	if tirado <= 0 {
		t.Errorf("tirando hacia la izquierda mira a %v", tirado)
	}
	x.e.lienzo.CancelarArrastre()
	if giro() != 0 || x.e.original.Rect != mide {
		t.Errorf("anulado mira a %v", giro())
	}
	x.e.lienzo.DragEnd()
	x.trazar(300, 150, 200, 150)
	if giro() != tirado || x.e.original.Rect != mide || x.e.aprisa {
		t.Errorf("soltado mira a %v, y mide %v", giro(), x.e.original.Rect)
	}
	// Solo con mirar ya hay algo que guardar.
	x.a.terminarDeFrente()
	if p := x.capa(); p.Params["giro"] != tirado || p.Pasos != nil {
		t.Errorf("queda %+v", p)
	}
	x.deFrente()
	x.a.runaEditor('b')
	if x.e.lienzo.sobre.Mirando != "" {
		t.Error("pintando se mira a otro lado")
	}
	x.trazar(40, 30, 80, 30)
	x.a.runaEditor('v')
	if x.e.lienzo.sobre.Mirando != "" || mando.Visible() {
		t.Error("con algo puesto se mira a otro lado, y se quedaría en el sitio de antes")
	}
	x.a.terminarDeFrente()
	if p := x.capa(); p.Params["giro"] != tirado || len(p.Pasos) != 1 {
		t.Errorf("pintada queda %+v", p)
	}
	validaLaReceta(t, x.e)
}

// En una foto grande, mientras se mira alrededor se pinta en pequeño y ocupa lo mismo.
func TestMirarEnUnaFotoGrande(t *testing.T) {
	x := conForma(t, redonda())
	ponerFoto(x.a, lisa(4000, 2000, color.NRGBA{R: 100, G: 100, B: 100, A: 255}))
	x.deFrente()
	mide, talla := x.e.original.Rect.Dx(), x.e.talla
	if mide <= ladoAprisa {
		t.Fatalf("la vista mide %d: no se nota", mide)
	}
	x.llevar(300, 150, 200, 150)
	if n := x.e.original.Rect.Dx(); n != ladoAprisa || x.e.talla != talla {
		t.Errorf("arrastrando mide %d y ocupa %v, y no %v", n, x.e.talla, talla)
	}
	x.e.lienzo.DragEnd()
	if n := x.e.original.Rect.Dx(); n != mide || x.e.talla != talla {
		t.Errorf("soltada mide %d y ocupa %v", n, x.e.talla)
	}
}

func TestLoQueNoSePuedeEditarDeFrente(t *testing.T) {
	x := conForma(t, capaNueva(model.PasoProyeccion))
	con := func(bloqueo bool) {
		p := x.capa()
		p.Bloqueo = bloqueo
		x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{p}})
	}
	con(true)
	x.a.editarDeFrente()
	x.quiereAviso("editor.layerIsLocked")
	if x.e.abriendo || x.e.deFrente != nil {
		t.Error("una bloqueada se abre")
	}
	con(false)
	x.e.iaCargando = true
	x.a.pintarEditor()
	if !x.inerte("editor.editFlat") {
		t.Error("lo que traiga Sytue AI acabaría en la vista")
	}
	x.e.iaCargando = false
	x.a.pintarEditor()

	// Entre lo de dentro y lo de fuera tienen que caber.
	x.deFrente()
	muchos := make([]float64, 0, 2*1500)
	for i := range 1500 {
		muchos = append(muchos, float64(i%100)/100, float64(i/100)/20)
	}
	suya := pintadita()
	suya.Trazos = []model.Trazo{{Radio: 0.01, Dureza: 1, Puntos: muchos}}
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{suya}})
	fuera := x.e.deFrente.fuera
	r := fuera.receta
	r.Pasos = slices.Insert(slices.Clone(r.Pasos), 0, suya)
	fuera.historial = fuera.editar(r, "")
	x.e.deFrente.n = 1
	x.a.terminarDeFrente()
	x.quiereAviso("editor.tooManyPoints")
	if x.e.deFrente == nil || len(x.e.receta.Pasos) != 1 {
		t.Error("lo que no cabe se pierde")
	}
}

// Si no cabe, encoge el texto y no los botones.
func TestLosBotonesDeLaBarraNoEncogen(t *testing.T) {
	texto, boton := canvas.NewRectangle(nil), canvas.NewRectangle(nil)
	texto.SetMinSize(fyne.NewSize(200, 10))
	boton.SetMinSize(fyne.NewSize(60, 20))
	objs := []fyne.CanvasObject{texto, boton}
	hueco := tema.Espacio(2)
	for _, c := range []struct{ ancho, texto float32 }{{260 + hueco, 200}, {160 + hueco, 100}, {40, 0}} {
		textoYBotones{}.Layout(objs, fyne.NewSize(c.ancho, 20))
		if texto.Size().Width != c.texto || texto.Position().X != 0 || boton.Size().Width != 60 || boton.Position().X != c.ancho-60 {
			t.Errorf("en %v, el texto mide %v y el botón está en %v", c.ancho, texto.Size(), boton.Position())
		}
	}
}

// La barra dice todo lo que cabe, y no se sale de la foto.
func TestLaBarraDeFrenteCabe(t *testing.T) {
	x := conForma(t, capaNueva(model.PasoProyeccion))
	x.deFrente()
	for _, ancho := range []float32{1280, 360, 200} {
		x.w.Resize(fyne.NewSize(ancho, 800))
		x.a.pintarEditor()
		var barra, hecho fyne.Position
		var mide fyne.Size
		recorrer(x.e.capa, fyne.Position{}, func(o fyne.CanvasObject, en fyne.Position) {
			if b, es := o.(*ui.Boton); es && b.Texto == x.a.v.Traduce("editor.flatDone") {
				hecho, mide = en, b.Size()
			}
			if c, es := o.(*fyne.Container); es {
				if _, suya := c.Layout.(textoYBotones); suya {
					barra = en
				}
			}
		})
		if barra.X < RellenoEditor || hecho.X+mide.Width > ancho-RellenoEditor || hecho.X <= barra.X {
			t.Errorf("con %v, la barra va de %v a %v", ancho, barra.X, hecho.X+mide.Width)
		}
	}
}
