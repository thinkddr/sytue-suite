// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"image"
	"image/jpeg"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/historia"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Lo que `editor-historial.test.tsx`, con la app nativa.

func unFondo() api.PasoReceta {
	return api.PasoReceta{Tipo: model.PasoRelleno, Nombre: "Fondo", Params: map[string]float64{"r": 1, "g": 0, "b": 0, "opacidad": 1}}
}

func unNegativo() api.PasoReceta {
	return api.PasoReceta{Tipo: model.PasoInvertir, Nombre: "Negativo", Params: map[string]float64{"opacidad": 1}}
}

// conHistorial lo abre con esa receta guardada.
func conHistorial(t *testing.T, r api.Receta) *conPinceles {
	t.Helper()
	x := aMirar(t, 'v')
	r.Version = 1
	x.e.loEditado = nuevoEditado(r)
	ponerFoto(x.a, lisa(400, 300, gris))
	x.pulsar("editor.history")
	return x
}

// momentos son los de la lista, de arriba abajo; el de ahora, entre corchetes.
func (x *conPinceles) momentos() (dichos []string) {
	x.t.Helper()
	listas := x.e.taller.pasado.listas
	if x.e.taller.ayuda.panel != panelDeHistorial || len(listas) == 0 {
		return nil
	}
	for _, o := range listas[len(listas)-1].caja.Objects {
		var rotulo string
		recorrer(o, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			if f, es := o.(*ui.FilaPulsable); es {
				rotulo = f.Nombre
			}
		})
		if o == x.e.taller.pasado.actual {
			rotulo = "[" + rotulo + "]"
		}
		dichos = append(dichos, rotulo)
	}
	return dichos
}

func (x *conPinceles) quiereMomentos(que string, dichos ...string) {
	x.t.Helper()
	if hay := x.momentos(); !slices.Equal(hay, dichos) {
		x.t.Fatalf("%s: %q, y no %q", que, hay, dichos)
	}
}

func (x *conPinceles) tipos() string {
	tipos := make([]string, len(x.e.receta.Pasos))
	for i, p := range x.e.receta.Pasos {
		tipos[i] = p.Tipo
	}
	return strings.Join(tipos, " ")
}

func (x *conPinceles) diciendo(clave string, vars i18n.Vars) string {
	return x.a.v.Traduce(clave, vars)
}

func TestElHistorialVaACualquierMomento(t *testing.T) {
	x := conHistorial(t, api.Receta{Pasos: []api.PasoReceta{unFondo(), unNegativo()}})
	const inicio, uno, dos = "Punto de partida", "Añadir: Fondo", "Añadir: Negativo"
	x.quiereMomentos("al abrirlo", "["+dos+"]", uno, inicio)
	x.pulsar(uno)
	x.quiereMomentos("en el de en medio", dos, "["+uno+"]", inicio)
	if x.tipos() != model.PasoRelleno {
		t.Fatalf("deja %q", x.tipos())
	}
	x.mover("editor.position", 1)
	x.quiereMomentos("al principio", dos, uno, "["+inicio+"]")
	x.mover("editor.position", 3)
	if x.tipos() != model.PasoRelleno+" "+model.PasoInvertir {
		t.Fatalf("al final deja %q", x.tipos())
	}
	if s := x.deslizador("editor.position"); s.Max != 3 || s.TextoValor != "3 / 3" {
		t.Fatalf("dice %q de %v", s.TextoValor, s.Max)
	}
	x.a.espejarMarco("h")
	if s := x.deslizador("editor.position"); s.Max != 4 || s.Valor != 4 {
		t.Fatalf("con otro más va por %v de %v", s.Valor, s.Max)
	}
	x.pulsar("editor.history")
	x.quiereMomentos("cerrado")
}

func TestLoDeAntesDeCambiarDeIdeaSigueAhi(t *testing.T) {
	x := conHistorial(t, api.Receta{})
	x.a.espejarMarco("h")
	x.a.deshacerEditor()
	x.a.espejarMarco("v")
	x.quiereMomentos("con otro futuro", "[Voltear en vertical]", "Punto de partida")
	otro := x.diciendo("editor.historyFutures", i18n.Vars{"name": "Punto de partida", "count": 2})
	x.pulsar(otro)
	x.quiereMomentos("con el primero", "[Voltear en horizontal]", "Punto de partida")
	x.pulsar(otro)
	x.quiereMomentos("y otra vez", "[Voltear en vertical]", "Punto de partida")
}

func TestElHistorialSoloSeGuardaSiSeDice(t *testing.T) {
	a, s, w, e := editorEnVentana(t)
	x := &conPinceles{&seleccionando{t: t, a: a, w: w, e: e}, ""}
	guardada := func() api.Receta {
		t.Helper()
		x.pulsar("editor.save")
		llegar()
		return s.receta(t, e.foto.ID)
	}
	a.espejarMarco("h")
	a.espejarMarco("v")
	a.deshacerEditor()
	if r := guardada(); r.Historia != nil || e.sucia() {
		t.Fatalf("se guarda %+v, y queda por guardar: %v", r.Historia, e.sucia())
	}
	x.pulsar("editor.history")
	if x.seDice("editor.historyKeepHint") {
		t.Fatal("dice que se guarda")
	}
	x.pulsar("editor.historyKeep")
	if !x.seDice("editor.historyKeepHint") || !e.sucia() {
		t.Fatalf("no lo dice, o no hay nada que guardar: %v", e.sucia())
	}
	suya := guardada()
	if suya.Historia == nil || len(suya.Historia.Momentos) != 3 || e.sucia() {
		t.Fatalf("se guarda %+v, y queda por guardar: %v", suya.Historia, e.sucia())
	}
	a.AbrirEditor(e.foto, "")
	llegar()
	e, x.e = a.ed, a.ed
	x.pulsar("editor.history")
	if e.sucia() {
		t.Fatal("recién abierta ya hay algo que guardar")
	}
	x.quiereMomentos("al abrirla otra vez", "Voltear en vertical", "[Voltear en horizontal]", "Punto de partida")
	x.pulsar("editor.historyKeep")
	if r := guardada(); r.Historia != nil {
		t.Fatal("se sigue guardando")
	}
}

func TestUnaCapturaGuardaLaEdicionYSeVuelveAElla(t *testing.T) {
	x := conHistorial(t, api.Receta{})
	x.a.espejarMarco("h")
	x.pulsar("editor.snapshotAdd")
	x.responder("  De lado ")
	x.mover("editor.position", 1)
	volver := x.diciendo("editor.snapshotRestore", i18n.Vars{"name": "De lado"})
	x.pulsar(volver)
	x.quiereMomentos("al volver a ella", "[Captura: De lado]", "Punto de partida")
	suya := x.e.paraGuardar()
	if len(suya.Capturas) != 1 || suya.Capturas[0].Nombre != "De lado" || !reflect.DeepEqual(suya.Capturas[0].Pasos, suya.Pasos) || x.tipos() != api.PasoEspejo {
		t.Fatalf("se guarda %+v", suya)
	}
	x.a.deshacerEditor()
	if !x.hayMando(volver) {
		t.Fatal("deshacer se la lleva")
	}
	x.pulsar("editor.snapshotAdd")
	x.responder(strings.Repeat("largo ", 30))
	if err := model.Receta(x.e.paraGuardar()).Valida(); err != nil || len(x.e.todo.Capturas) != 2 {
		t.Fatalf("con un nombre largo no se puede guardar: %v", err)
	}
}

func TestUnaCapturaSinNombreSeLlamaComoSuHora(t *testing.T) {
	cuando := time.Date(2026, 1, 5, 10, 30, 0, 0, time.Local).UnixMilli()
	x := conHistorial(t, api.Receta{Capturas: []model.Captura{{Cuando: cuando}}})
	const nombre = "5 ene 2026, 10:30"
	volver := x.diciendo("editor.snapshotRestore", i18n.Vars{"name": nombre})
	x.menu(x.diciendo("editor.snapshotOptions", i18n.Vars{"name": nombre}), "editor.layerDelete")
	if x.hayMando(volver) || !x.e.sucia() {
		t.Fatal("no se quita")
	}
	deshacerUltimo(t, x.a)
	if !x.hayMando(volver) || x.e.sucia() {
		t.Fatal("no se puede deshacer")
	}
}

func TestSinSitioNoSeAnyadenMasCapturas(t *testing.T) {
	llenas := make([]model.Captura, model.MaxCapturas)
	for i := range llenas {
		llenas[i].Cuando = int64(i + 1)
	}
	x := conHistorial(t, api.Receta{Capturas: llenas})
	if !x.inerte("editor.snapshotAdd") || !x.seDice("editor.snapshotsFull") {
		t.Fatal("se puede añadir otra, o no se dice")
	}
	x = conHistorial(t, api.Receta{Capturas: llenas[1:]})
	if x.inerte("editor.snapshotAdd") || x.seDice("editor.snapshotsFull") {
		t.Fatal("cabe una y no se deja")
	}
}

func TestElPincelDeDeshacerVuelveADondeSeLeDiga(t *testing.T) {
	x := conHistorial(t, api.Receta{
		Pasos:    []api.PasoReceta{unFondo(), unNegativo()},
		Capturas: []model.Captura{{Nombre: "Rara", Cuando: 5, Pasos: []model.Paso{unNegativo()}}},
	})
	partida := func(nombre string) string { return x.diciendo("editor.historySource", i18n.Vars{"name": nombre}) }
	x.pulsar(partida("Añadir: Fondo"))
	x.a.espejarMarco("h") // lo de ahora ya es otra cosa
	x.a.runaEditor('e')
	x.elegirEntre("editor.eraseUndo")
	x.trazar(100, 100, 200, 100)
	ultima := x.e.receta.Pasos[len(x.e.receta.Pasos)-1]
	if ultima.Tipo != model.PasoAntes || len(ultima.Edicion) != 1 || ultima.Edicion[0].Nombre != "Fondo" {
		t.Fatalf("pinta %+v", ultima)
	}
	x.pulsar("editor.history")
	x.pulsar(partida("Rara"))
	if f := x.e.fijada; f.de != "c5" || len(f.receta.Pasos) != 1 || f.receta.Pasos[0].Nombre != "Negativo" {
		t.Fatalf("vuelve a %+v", f)
	}
}

func TestUnaCapturaEnUnaCapa(t *testing.T) {
	x := conHistorial(t, api.Receta{
		Pasos:    []api.PasoReceta{unNegativo()},
		Capturas: []model.Captura{{Nombre: "Roja", Cuando: 5, Pasos: []model.Paso{unFondo()}}},
	})
	x.menu(x.diciendo("editor.snapshotOptions", i18n.Vars{"name": "Roja"}), "editor.snapshotLayer")
	pasos := x.e.receta.Pasos
	if x.tipos() != model.PasoInvertir+" "+model.PasoAntes || pasos[1].Nombre != "Roja" || pasos[1].Edicion[0].Nombre != "Fondo" {
		t.Fatalf("deja %+v", pasos)
	}
	if x.e.taller.ayuda.panel != "" || x.e.pestana != pestanaDeCapas || x.e.capaElegida != 1 {
		t.Fatal("no se queda en ella")
	}
}

func TestUnaCapturaEnOtraFoto(t *testing.T) {
	a, s, w, e := editorEnVentana(t)
	x := &conPinceles{&seleccionando{t: t, a: a, w: w, e: e}, ""}
	e.loEditado = nuevoEditado(api.Receta{Version: 1, Capturas: []model.Captura{{Nombre: "Roja", Cuando: 5, Pasos: []model.Paso{unFondo()}}}})
	ponerFoto(a, lisa(400, 300, gris))
	x.pulsar("editor.history")
	menu := x.diciendo("editor.snapshotOptions", i18n.Vars{"name": "Roja"})
	e.foto.DriveFileID = ""
	x.menu(menu, "editor.snapshotPhoto")
	llegar()
	if !x.seDice("editor.snapshotPhotoFailed") {
		t.Fatal("no dice que no se ha podido")
	}
	e.foto.DriveFileID = "d1"
	x.menu(menu, "editor.snapshotPhoto")
	llegar()
	if !x.seDice("editor.snapshotPhotoDone") {
		t.Fatalf("dice %q", e.aviso)
	}
	if r := s.receta(t, "otra"); len(r.Pasos) != 1 || r.Pasos[0].Nombre != "Fondo" {
		t.Fatalf("lleva %+v", r)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if suya := s.fotos[len(s.fotos)-1]; suya.DriveFileID != "copia-de-d1" {
		t.Fatalf("es de %q", suya.DriveFileID)
	}
}

func TestLasCapturasDeUnaCifradaDuranLoQueElEditor(t *testing.T) {
	x := aMirar(t, 'v')
	almacen, _ := galeriaDePrueba(t, x.a)
	x.a.cerrarEditor()
	x.a.abrirEditorCifrado(x.a.cif.indice.Fotos[0])
	x.e = x.a.ed
	habia := len(almacen.ficheros)
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{unFondo()}})
	x.pulsar("editor.history")
	if x.hayMando("editor.historyKeep") || !x.seDice("editor.snapshotsLost") {
		t.Fatal("ofrece guardar el historial, o no dice que las capturas se pierden")
	}
	x.pulsar("editor.snapshotAdd")
	x.responder("Roja")
	x.menu(x.diciendo("editor.snapshotOptions", i18n.Vars{"name": "Roja"}), "editor.snapshotPhoto")
	llegar()
	if !x.seDice("editor.snapshotPhotoDone") || len(almacen.ficheros) == habia {
		t.Fatalf("dice %q, y hay %d ficheros", x.e.aviso, len(almacen.ficheros))
	}
	suya := x.e.cifrada.Fichero
	for id, f := range almacen.ficheros {
		if f.FolderID != suya.FolderID { // una miniatura
			continue
		}
		if img, err := jpeg.Decode(bytes.NewReader(almacen.contenido[id])); err == nil && id != suya.ID {
			if r, g, _, _ := img.At(5, 5).RGBA(); r > 0xf000 && g < 0x1000 {
				if _, err := x.a.galeriaDelEditor(x.e).(galeriaDeLaBoveda).hallar(id); err != nil {
					t.Error("no se puede poner de capa hasta volver a leer la galería")
				}
				return
			}
		}
	}
	t.Fatal("ninguna es la de la captura")
}

func TestLasMiniaturasYLaHoraSeRecuerdan(t *testing.T) {
	cuando := time.Date(2026, 1, 5, 10, 30, 0, 0, time.Local).UnixMilli()
	guardada := api.Receta{Capturas: []model.Captura{{Cuando: cuando}}, Pasos: []api.PasoReceta{unFondo()}, Historia: &model.Historia{
		Pasos: []model.Paso{unFondo()}, Momentos: []model.Momento{{Sigue: 1}, {Pasos: []int{0}, Cuando: cuando}}, Ahora: 1,
	}}
	x := conHistorial(t, guardada)
	const fue = "5 ene 2026, 10:30"
	if x.e.taller.pasado.listas[0].cuadros[0] != nil {
		t.Fatal("ya se ven")
	}
	x.pulsar("editor.historyThumbs")
	veces := 0
	recorrer(x.e.capa, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if escrito, es := o.(*canvas.Text); es && escrito.Text == fue {
			veces++
		}
	})
	if veces != 2 || !x.a.ed.taller.ayuda.Momentos { // el momento, y la captura, que se llama así
		t.Fatalf("se dice cuándo %d veces", veces)
	}
	cuadros := x.e.taller.pasado.listas[1].cuadros
	colores := make([]string, 0, len(cuadros))
	for _, c := range cuadros {
		if !c.hecho {
			t.Fatal("falta una")
		}
		r, g, b, _ := c.img.Image.At(20, 20).RGBA()
		colores = append(colores, map[bool]string{true: "roja", false: "gris"}[r > 0xf000 && g < 0x1000 && b < 0x1000])
	}
	if !slices.Equal(colores, []string{"roja", "gris"}) {
		t.Fatalf("se ven %v", colores)
	}
	// Al repintar son las mismas, y con otra foto, otras.
	suya := cuadros[0]
	x.a.pintarEditor()
	if x.e.taller.pasado.listas[1].cuadros[0] != suya {
		t.Fatal("se rehacen")
	}
	for _, cuanto := range []float64{0.2, 1} { // el mismo momento, que sigue cambiando
		x.a.moverAjuste(api.PasoExposicion, cuanto)
		if c := x.e.taller.pasado.listas[1].cuadros[0]; !c.hecho || valorDe(c.receta, api.PasoExposicion) != cuanto {
			t.Fatalf("a %v se ve la de %+v", cuanto, c.receta.Pasos)
		}
	}
	ponerFoto(x.a, lisa(300, 300, azul))
	if c := x.e.taller.pasado.listas[1].cuadros[2]; !c.hecho || c.img.Image.Bounds().Size() != image.Pt(ladoDeCuadro, ladoDeCuadro) {
		t.Fatal("con otra foto no cambian")
	}
	if !leerAyudas(x.a.leerPersonal(claveAyudas)).Momentos {
		t.Fatal("no se recuerda")
	}
}

// muchos son cambios de sobra para que no quepan en el panel.
func (x *conPinceles) muchos() {
	for i := range 40 {
		r := api.RecetaVacia()
		if i%2 == 0 {
			r.Pasos = []api.PasoReceta{unFondo()}
		}
		x.e.historial = x.e.editar(r, "")
	}
	x.a.pintarEditor()
}

func TestSoloSePintanLasMiniaturasQueSeVen(t *testing.T) {
	x := conHistorial(t, api.Receta{})
	x.muchos()
	x.pulsar("editor.historyThumbs")
	hechas := func() (cuales []int) {
		for i, c := range x.e.taller.pasado.listas[0].cuadros {
			if c.hecho {
				cuales = append(cuales, i)
			}
		}
		return cuales
	}
	if h := hechas(); len(h) == 0 || h[0] != 0 || len(h) > 20 {
		t.Fatalf("se hacen %v", h)
	}
	x.e.taller.panel.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -1e5)})
	if h := hechas(); h[len(h)-1] != 40 || len(h) == 41 {
		t.Fatalf("al bajar se hacen %v", h)
	}
}

func TestElPanelNoSaltaAlRepintarse(t *testing.T) {
	x := conHistorial(t, api.Receta{})
	x.muchos()
	x.e.taller.panel.ScrollToOffset(fyne.NewPos(0, 60))
	x.a.pintarEditor()
	if y := x.e.taller.panel.Offset.Y; y != 60 {
		t.Fatalf("se va a %v", y)
	}
	// El momento en el que se está queda a la vista.
	x.mover("editor.position", 1)
	p := x.e.taller
	if y := p.enElPanel(p.pasado.actual); y < 0 || y+p.pasado.actual.Size().Height > p.panel.Size().Height+0.5 {
		t.Fatalf("está a %v de %v", y, p.panel.Size().Height)
	}
	abajo := p.panel.Offset.Y
	x.e.taller.panel.ScrollToOffset(fyne.NewPos(0, abajo-100)) // y si se mira otra cosa, no se vuelve
	x.a.pintarEditor()
	if y := x.e.taller.panel.Offset.Y; y != abajo-100 {
		t.Fatalf("vuelve a %v", y)
	}
	x.pulsar("viewer.close") // que no se ha ido con lo demás
	if y := x.e.taller.panel.Offset.Y; y != 0 {
		t.Fatalf("otra pestaña empieza en %v", y)
	}
}

func TestDeFrenteNoHayCapturasNiNadaQueGuardar(t *testing.T) {
	x := &conPinceles{conForma(t, capaNueva(model.PasoProyeccion)), ""}
	x.deFrente()
	x.pulsar("editor.history")
	x.quiereMomentos("de frente", "[Punto de partida]")
	if x.hayMando("editor.snapshotAdd") || x.hayMando("editor.historyKeep") {
		t.Fatal("se ofrece lo que es de la foto")
	}
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{unNegativo()}})
	x.pulsar("gallery.options")
	recorrer(x.w.Canvas().Overlays().Top(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if e, es := o.(*ui.ElementoMenu); es && e.Texto == x.a.v.Traduce("editor.reset") && !e.Inerte {
			t.Error("se ofrece restablecer la foto")
		}
	})
}

// En un teléfono el reloj echaría «Guardar» de la pantalla: al historial se va por el menú, con el fondo
// y el volver a empezar.
func TestElMenuDeLaCabeceraDelEditor(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	x := &conPinceles{conForma(t, unNegativo()), ""}
	x.w.Resize(fyne.NewSize(390, 844))
	x.a.v.Ventana = 390
	x.a.pintarEditor()
	recorrer(x.e.capa, fyne.Position{}, func(o fyne.CanvasObject, p fyne.Position) {
		if b, es := o.(*ui.Boton); es && b.Texto == x.a.v.Traduce("editor.save") && p.X+b.Size().Width > 390 {
			t.Errorf("«Guardar» acaba en %v", p.X+b.Size().Width)
		}
	})
	if x.hayMando("editor.history") {
		t.Error("el reloj sigue en la cabecera")
	}
	x.menu("gallery.options", "editor.history")
	if x.e.taller.ayuda.panel != panelDeHistorial {
		t.Error("no abre el historial")
	}
	x.w.Resize(fyne.NewSize(390, 1400)) // con sitio, cabe entero
	if p := x.e.taller.panel; p.Size().Height < p.Content.MinSize().Height {
		t.Errorf("mide %v y pide %v", p.Size().Height, p.Content.MinSize().Height)
	}
	x.menu("gallery.options", FondosLienzo[len(FondosLienzo)-1].clave())
	if f := x.a.fondoLienzo(); f != FondosLienzo[len(FondosLienzo)-1] {
		t.Errorf("el fondo es %v", f)
	}
	x.menu("gallery.options", "editor.reset")
	if len(x.e.receta.Pasos) != 0 || !x.e.deshacible() {
		t.Errorf("quedan %+v", x.e.receta.Pasos)
	}
}

func TestCtrlGAgrupaLasElegidas(t *testing.T) {
	x := aMirar(t, 'v', unFondo(), unNegativo())
	x.conCtrl(fyne.KeyG, 0) // sin ninguna elegida, nada
	x.e.taller.elegir(1)
	x.conCtrl(fyne.KeyG, 0)
	if x.tipos() != model.PasoRelleno+" "+model.PasoGrupo {
		t.Fatalf("deja %q", x.tipos())
	}
	x.conCtrl(fyne.KeyG, fyne.KeyModifierShift)
	if x.tipos() != model.PasoRelleno+" "+model.PasoInvertir {
		t.Fatalf("al soltarlas deja %q", x.tipos())
	}
	x.e.taller.elegir(1)
	x.conCtrl(fyne.KeyG, 0)
	x.e.taller.conCapas([]int{1}, func(p *api.PasoReceta) { p.Bloqueo = true })
	x.e.taller.elegir(1)
	x.conCtrl(fyne.KeyG, fyne.KeyModifierShift)
	if x.tipos() != model.PasoRelleno+" "+model.PasoGrupo || !x.seDice("editor.layerIsLocked") {
		t.Fatalf("bloqueado deja %q", x.tipos())
	}
}

func TestCasosDeDecirMomento(t *testing.T) {
	var c struct {
		Momentos []struct {
			Dice, Captura string
			Antes, Ahora  []model.Paso
			Seleccion     *model.Mascara
		}
	}
	casosDe(t, "historial.json", &c)
	v := vistaDePrueba(t, nil)
	if len(c.Momentos) == 0 {
		t.Fatal("no hay ninguno")
	}
	for _, x := range c.Momentos {
		var antes *historia.Momento
		if x.Antes != nil {
			antes = &historia.Momento{Receta: recetaCon(x.Antes)}
		}
		m := historia.Momento{Receta: recetaCon(x.Ahora), Captura: x.Captura}
		m.Receta.Seleccion = x.Seleccion
		if dice := decirMomento(v, antes, m); dice != x.Dice {
			t.Errorf("dice %q, y no %q", dice, x.Dice)
		}
	}
}
