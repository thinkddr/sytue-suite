// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// paridad-web: apps/frontend/apps/photos/src/pages/edit.astro

package photos

import (
	"context"
	"image"
	"math"
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
)

// El editor vivo: el estado que en la web vive en los `useState` de Editor.tsx. Se abre a
// pantalla completa sobre la app, como la página `/edit` de la web, y al salir vuelve a
// la galería (o a la carpeta de Drive de la que se vino).

// maxPrevia es lo más que se acepta de la previa (2048 px de lado, unos 2 MB en JPEG).
const maxPrevia = 32 << 20

type estadoEditor struct {
	foto      api.Photo
	volver    string // la carpeta de Drive de la que se vino; vacía, el álbum o la galería
	album     string // el álbum del que se vino, propio o cifrado; vacío, la galería
	base      string
	pendiente *api.EdicionPhotos
	*loEditado
	// deFrente es la vista abierta, si se está editando una y no la foto (defrente_editor.go).
	deFrente *vistaDeFrente
	abriendo bool // esa vista, que aún no está

	cargando, guardando bool
	fallo               bool // la foto no ha llegado
	comparar            bool
	// Lo del panel (mandos_editor.go).
	equilibrada bool
	cortina     bool
	enderezando bool // se mueve el deslizador: el lienzo enseña su cuadrícula
	aviso       string
	pestana     pestana
	plegados    map[int]bool // los grupos de ajustes cerrados
	otras       *otrasFotos  // las que llevan sus capas (otras_fotos.go)
	recortando  bool
	recorte     recorteVivo // lo que se elige recortando (recorte_editor.go)

	iaCargando  bool
	iaError     string
	iaResultado *api.EdicionIA

	lienzo   *LienzoEditor
	taller   *taller
	mandos   map[string]*ui.Deslizador
	hayMarco bool
	peticion *AreaFicha
	capa     *capaVisor
	atajos   []fyne.Shortcut

	// cifrada es la foto de la galería cifrada que se edita (editor_cifrado.go); nil,
	// una del servidor.
	cifrada *galeriacifrada.Foto
}

// loEditado es lo que se edita, con lo que se le ha hecho: la foto o una vista de ella.
type loEditado struct {
	historial                    // la receta de ahora y lo que se puede rehacer (ajustes.go)
	eleccion                     // las capas elegidas (lista_capas.go)
	guardada, abierta api.Receta // y con la que se empezó
	// conHistoriaGuardada es si con la guardada va lo que se fue haciendo.
	conHistoriaGuardada bool
	original            *image.NRGBA
	// real es lo que mide la foto de verdad, de la que original es una copia más pequeña.
	real    image.Point
	retoque retoqueHecho    // retocada.go
	detalle *detalleDeCerca // detalle_editor.go
	// fijada es la receta a la que vuelve el pincel de deshacer, si se ha dicho cuál.
	fijada  *partida
	cuadros losCuadros // las miniaturas del historial (panel_historial.go)
	// fuente es lo que se ve sin las capas: la geometría de claveGeo sobre retocada.
	fuente, retocada *image.NRGBA
	claveGeo         string
	// talla es lo que mide de verdad lo que se ve.
	talla image.Point
	// aprisa es que se está arrastrando algo que rehace la foto entera —licuar, la lente—:
	// mientras, sobre una copia pequeña.
	aprisa   bool
	pequenya *image.NRGBA
}

// nuevoEditado empieza con esa receta, y sin ninguna capa elegida.
func nuevoEditado(r api.Receta) *loEditado {
	return &loEditado{historial: historialDe(r), guardada: r.Clonar(), conHistoriaGuardada: r.Historia != nil, abierta: r.Clonar(), eleccion: eleccion{capaElegida: -1}}
}

// parteDe le da la foto que se edita, según llegó, y lo que mide la de verdad.
func (e *estadoEditor) parteDe(m *image.NRGBA, entera image.Point) {
	e.original, e.real = m, encuadrar.Real(entera, m.Rect.Size())
	e.otras.mu.Lock()
	e.otras.partida = m
	e.otras.mu.Unlock()
}

// AbrirEditor abre el editor con esa foto. `volver` es la carpeta de Drive de la que se
// vino, si se vino de allí.
func (a *App) AbrirEditor(f api.Photo, volver string) { a.abrirEditorCon(f, volver, nil) }

func (a *App) abrirEditorCon(f api.Photo, volver string, cifrada *galeriacifrada.Foto) {
	album := ""
	if a.vis != nil && a.vis.origen == desdeAlbum {
		album = a.uno.id
	} else if a.vis != nil && a.vis.origen == desdeAlbumCifrado {
		album = a.cif.album
	}
	a.cerrarVisor()
	a.cerrarEditor()
	e := &estadoEditor{
		foto: f, volver: volver, album: album, loEditado: nuevoEditado(api.RecetaVacia()),
		cargando: true, lienzo: NuevoLienzoEditor(), taller: nuevoTaller(a), cifrada: cifrada,
		plegados: map[int]bool{grupoDetalle: true, grupoEfectos: true, grupoLente: true}, otras: nuevasOtrasFotos(),
	}
	e.recorte = nuevoRecorte()
	e.lienzo.ConOtras(e.otras.buscar)
	e.peticion = NuevaAreaPeticion(a.v)
	// «Editar con IA» se enciende al escribir: se repinta solo cuando cambia si hay
	// algo o no, no a cada letra.
	vacia := true
	e.peticion.AlCambiar = func(s string) {
		if nueva := strings.TrimSpace(s) == ""; nueva != vacia {
			vacia = nueva
			a.pintarEditor()
		}
	}
	e.mandos = map[string]*ui.Deslizador{}
	for _, tipo := range mandosDelEditor() {
		lo, hi := rangoAjuste(tipo)
		m := ui.NuevoDeslizador(lo, hi, 0, func(x float64) { a.moverAjuste(tipo, x) }).Con(a.v.Traduce(claveAjuste(tipo)))
		// `onDblClick`: el doble clic devuelve el ajuste a 0 (y quita su paso).
		m.AlDobleClic = func() {
			if !e.editable() {
				return
			}
			m.Valor = 0
			a.moverAjuste(tipo, 0)
		}
		if tipo == api.PasoEnderezar {
			m.Paso = pasoGrados
		}
		m.AlSoltar = func() {
			e.lienzo.PonerDeprisa(false)
			a.enderezar(false)
		}
		e.mandos[tipo] = m
	}
	// Arrastrar el marco no rehace la pantalla a cada píxel: solo sus medidas, y todo cuando
	// «Aplicar» pasa de apagado a encendido (o al revés).
	e.lienzo.AlMarco = func() {
		if e.aplicable() != e.hayMarco {
			a.pintarEditor()
		} else {
			e.taller.medirRecorte(a.v)
		}
	}
	e.lienzo.AlAplicar, e.lienzo.Obra, e.lienzo.alColocar = a.aplicarRecorte, e.taller, e.taller.alColocarse
	e.lienzo.Cerca, e.lienzo.AlMirar = a.mirarDeCerca, e.taller.alMirar
	e.lienzo.alRastro, e.lienzo.alRepintar = e.taller.informar, e.taller.informarLuego
	e.lienzo.Rotulo = func(cortina bool, division float64) string {
		if cortina {
			return a.v.Traduce("editor.splitHandle") + ": " + i18n.FormatPercent(a.v.T.Locale(), division)
		}
		return a.v.Traduce("editor.cropFrame")
	}
	e.capa = nuevaCapaVisor(a.atrasDelEditor)
	a.ed = e
	a.prestarAvisos(e.capa)
	a.pintarEditor()
	if a.w != nil {
		c := a.w.Canvas()
		e.capa.mostrar(c)
		c.Unfocus()
		e.taller.escucharTeclas(c)
		for _, x := range a.atajosDelEditor() {
			e.atajos = append(e.atajos, x.teclas)
			c.AddShortcut(x.teclas, func(fyne.Shortcut) {
				if a.ed != nil {
					x.hacer()
				}
			})
		}
	}
	a.cargarEditor(e)
}

type atajoDelEditor struct {
	teclas fyne.Shortcut
	hacer  func()
}

// atajosDelEditor son los que llevan modificador (Ctrl o Cmd, según el sistema). Ctrl+Z, Ctrl+Y y
// Ctrl+A no le llegan a la ventana como tecla: Fyne los traduce. Con Mayús, Ctrl+Z sí, y ese es el
// otro rehacer.
func (a *App) atajosDelEditor() []atajoDelEditor {
	con := func(tecla fyne.KeyName, mas fyne.KeyModifier) fyne.Shortcut {
		return &desktop.CustomShortcut{KeyName: tecla, Modifier: fyne.KeyModifierShortcutDefault | mas}
	}
	const mayus = fyne.KeyModifierShift
	t := a.ed.taller
	return []atajoDelEditor{
		{&fyne.ShortcutUndo{}, a.deshacerEditor},
		{&fyne.ShortcutRedo{}, a.rehacerEditor},
		{con(fyne.KeyZ, mayus), a.rehacerEditor},
		{con(fyne.KeyS, 0), func() {
			if a.ed.deFrente != nil {
				a.terminarDeFrente()
			} else if a.ed.sucia() && !a.ed.guardando && !a.ed.cargando {
				a.guardarEdicion()
			}
		}},
		{&fyne.ShortcutSelectAll{}, func() { t.seleccionar(seleccion.Toda(), "") }},
		{con(fyne.KeyD, 0), func() { t.seleccionar(nil, "") }},
		{con(fyne.KeyD, mayus), t.volverASeleccionar},
		{con(fyne.KeyI, mayus), t.invertirSeleccion},
		{con(fyne.KeyJ, 0), t.otraIgual},
		{con(fyne.KeyJ, mayus), func() { t.copiarSeleccion(quedaRelleno) }},
		{con(fyne.KeyG, 0), t.agrupar},
		{con(fyne.KeyG, mayus), t.desagrupar},
		{con(fyne.KeySemicolon, 0), func() { t.alternarAyuda(verGuias) }},
		{con(fyne.KeySemicolon, mayus), t.alternarIman},
		{con(fyne.KeyApostrophe, 0), func() { t.alternarAyuda(verCuadricula) }},
		{con(fyne.Key0, 0), func() { verEntera(a.ed.lienzo) }},
		{con(fyne.Key0, fyne.KeyModifierAlt), func() { verA(a.ed.lienzo, 100) }},
		{&fyne.ShortcutCopy{}, func() {
			if portapapeles.CopiaImagenes {
				t.alPortapapeles()
			}
		}},
	}
}

// sucia dice si hay algo sin guardar, de la foto o de la vista de ella que se esté editando.
func (e *estadoEditor) sucia() bool {
	foto := e.loEditado
	if v := e.deFrente; v != nil {
		if foto = v.fuera; e.vistaSucia() {
			return true
		}
	}
	return e.pendiente != nil || !foto.igualQue(foto.guardada)
}

func (e *estadoEditor) editable() bool {
	return e.original != nil && !e.cargando && !e.guardando && !e.abriendo && e.pendiente == nil
}

// cargarEditor trae, a la vez, la receta guardada y la previa del ORIGINAL ([previaSinEditar]).
func (a *App) cargarEditor(e *estadoEditor) {
	if e.cifrada != nil {
		a.cargarEditorCifrado(e)
		return
	}
	if a.cli == nil {
		return
	}
	gen := a.gen
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		var receta api.Receta
		var pendiente *api.EdicionPhotos
		errReceta := make(chan error, 1)
		go func() {
			var err error
			receta, err = a.cli.LeerReceta(c, e.foto.ID)
			if err == nil {
				pendiente, err = a.cli.EdicionPendiente(c, e.foto.ID)
			}
			errReceta <- err
		}()
		original, err := previaSinEditar(c, a.cli, e.foto.ID)
		if e2 := <-errReceta; err == nil {
			err = e2
		}
		var hecho retoqueHecho
		if err == nil {
			suya := receta
			if pendiente != nil {
				suya = pendiente.Receta
			}
			hecho = conRetoque(vida, original, suya)
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if a.ed != e {
				return
			}
			e.cargando = false
			if e.fallo = err != nil; e.fallo {
				a.pintarEditor()
				return
			}
			e.parteDe(original, image.Pt(e.foto.Width, e.foto.Height))
			e.retoque = hecho
			e.historial, e.conHistoriaGuardada = historialDe(receta), receta.Historia != nil
			e.guardada, e.abierta = receta.Clonar(), receta.Clonar()
			e.base, e.pendiente = receta.Huella(), pendiente
			if pendiente != nil {
				e.historial, e.base = historialDe(pendiente.Receta.Clonar()), pendiente.Base
				e.aviso = a.v.Traduce("editor.saveFailed")
			}
			a.pintarEditor()
		})
	})
}

// cerrarEditor retira la capa y los atajos.
func (a *App) cerrarEditor() {
	e := a.ed
	if e == nil {
		return
	}
	e.retoque.pararReloj()
	e.detalle.dejar()
	if e.deFrente != nil {
		e.deFrente.fuera.retoque.pararReloj()
	}
	e.otras.cerrarEleccion()
	e.taller.pintura.editando.cerrar()
	e.taller.tamanyos.cerrar()
	e.taller.figuras.midiendo.cerrar()
	a.ed = nil
	a.recogerAvisos(e.capa)
	if a.w != nil {
		c := a.w.Canvas()
		c.Overlays().Remove(e.capa)
		for _, s := range e.atajos {
			c.RemoveShortcut(s)
		}
		if conTeclas, hay := c.(desktop.Canvas); hay {
			conTeclas.SetOnKeyDown(nil)
			conTeclas.SetOnKeyUp(nil)
		}
	}
}

// reintentarEditor vuelve a pedir la foto que no llegó.
func (a *App) reintentarEditor() {
	if e := a.ed; e != nil && e.fallo {
		e.cargando, e.fallo = true, false
		a.pintarEditor()
		a.cargarEditor(e)
	}
}

// atrasDelEditor es Escape y el gesto de atrás: antes de salir sueltan la herramienta y la capa
// elegida.
func (a *App) atrasDelEditor() {
	e := a.ed
	switch {
	case e == nil || e.taller.dejarDeDibujar() || e.taller.dejarDeLlevar() || e.taller.anularPintura():
	case e.taller.soltarLazo() || e.taller.soltarNivel() || !e.recortando && e.taller.soltarMedida():
		a.pintarEditor()
	case !e.recortando && e.editable() && e.taller.dejarLaHerramienta():
	case e.deFrente != nil:
		a.cancelarDeFrente()
	default:
		a.salirDelEditor()
	}
}

// dejarLaHerramienta acaba lo que tenga a medias, vuelve a la de mover o suelta la capa: lo primero que haya.
func (t *taller) dejarLaHerramienta() bool {
	e := t.a.ed
	switch {
	case t.terminarCurva() || t.soltarLosNudos():
		t.a.pintarEditor()
	case t.puesta != herramientaMover:
		t.usar(herramientaMover)
	case e.pestana == pestanaDeCapas && e.capaElegida >= 0:
		t.elegir()
	default:
		return false
	}
	return true
}

// salirDelEditor es «← Volver a la galería» (o al álbum, o a Drive), salvo que se esté
// recortando: ahí cancela el recorte. Con cambios sin guardar, pregunta antes.
func (a *App) salirDelEditor() {
	e := a.ed
	if e == nil {
		return
	}
	if e.recortando {
		a.cancelarRecorte()
		return
	}
	if !e.sucia() {
		a.volverDelEditor(e)
		return
	}
	a.confirmar(a.v.Traduce("editor.leave"), a.v.Traduce("editor.leaveConfirm"), a.v.Traduce("editor.leave"), func() {
		if a.ed == e {
			a.volverDelEditor(e)
		}
	})
}

// volverDelEditor lo cierra y deja a quien edita donde estaba: en la carpeta de Drive, en
// el álbum con la foto a la vista, o en la galería. Lo que se ve se pide otra vez: lo
// editado sale con su derivada nueva.
func (a *App) volverDelEditor(e *estadoEditor) {
	a.cerrarEditor()
	switch {
	case e.volver != "" && a.AbrirApp != nil:
		a.AbrirApp("drive", "?path="+url.QueryEscape(e.volver))
	case e.album == "":
		a.Ir(RutaFotos)
	case e.cifrada == nil:
		a.AbrirAlbum(e.album)
		a.uno.buscada = e.foto.ID
		a.enfocarBuscada() // si ya ha llegado
	default: // el álbum cifrado sigue abierto debajo, con sus fotos en memoria
		a.pintar()
		a.enfocarFoto(e.foto.ID)
	}
	if len(e.otras.subidas) > 0 { // desde el editor: el índice aún no las tiene
		a.cargarCifradas(false)
	}
}

// fuenteAhora es la foto con el retoque que haya y la geometría de esa receta, y si es nueva.
func (a *App) fuenteAhora(vista api.Receta) bool {
	e := a.ed
	foto, sitio := a.retocar(vista), soloGeometria(vista)
	k := sitio.Canonica()
	if e.fuente != nil && foto == e.retocada && k == e.claveGeo {
		return false
	}
	previa := render.Previa{Origen: e.real, Lado: ladoFuente}
	pequenya := foto.Rect.Dx() < e.original.Rect.Dx() || e.aprisa && e.deFrente != nil
	if pequenya {
		previa.Lado = ladoAprisa
	}
	e.fuente, e.retocada, e.claveGeo = fuenteDe(foto, sitio, previa), foto, k
	e.talla = encuadrar.Medidas(model.Receta(vista), e.real)
	e.lienzo.PonerTalla(e.talla) // en la pantalla ocupa lo que la de verdad, y no lo que su copia
	return true
}

// pintarLienzo repinta la foto con su receta, y lo que va encima. Devuelve la receta que
// enseña: comparando, sin ajustes de color.
func (a *App) pintarLienzo() api.Receta {
	e := a.ed
	vista := e.receta
	if e.comparar {
		vista = sinCapas(e.receta)
	} else if e.aislando {
		vista = api.Receta(arbol.Aislar(model.Receta(e.receta), e.capaElegida))
	}
	e.lienzo.Recortando, e.lienzo.Proporcion, e.lienzo.Cuadricula = e.recortando, e.proporcion(), e.enderezando
	e.lienzo.Recta, e.lienzo.Lupa, e.lienzo.Pixeles = e.taller.nivel, e.taller.puesta == herramientaAmpliar, e.taller.seVe(verPixeles)
	if e.original == nil {
		return vista
	}
	nueva := a.fuenteAhora(vista)
	e.lienzo.PonerCortina(e.cortina)
	e.lienzo.PonerEncima(e.taller.encima())
	aplicada := vista
	aplicada.Ayudas = nil // no cambian la foto: moverlas no la rehace
	e.lienzo.Poner(e.fuente, e.origenDe(vista), aplicada, a.fondoLienzo())
	e.taller.medirReglas()
	if nueva && e.recortando {
		e.lienzo.AjustarProporcion(e.proporcion())
	}
	a.pedirOtras()
	return vista
}

// pintarEncima repinta solo lo que va encima de la foto.
func (a *App) pintarEncima() {
	if e := a.ed; e != nil {
		e.lienzo.PonerEncima(e.taller.encima())
		e.taller.medirReglas()
	}
}

// pintarEditor rehace el editor con su estado. El color lo pone el lienzo al pintar.
func (a *App) pintarEditor() {
	e := a.ed
	if e == nil {
		return
	}
	recetaVista := a.pintarLienzo()
	e.hayMarco = e.aplicable()
	e.taller.contarLaLuz(recetaVista)
	d := Editor{
		Foto: e.foto, Receta: e.receta, Sucia: e.sucia(), Lienzo: e.lienzo,
		Cargando: e.cargando, Guardando: e.guardando, Pendiente: e.pendiente != nil, Aviso: e.aviso,
		Fallo: e.fallo, AlReintentar: a.reintentarEditor, Tarda: e.retoque.tarda || e.abriendo,
		DeFrente: e.deFrente != nil, AlTerminarDeFrente: a.terminarDeFrente, AlCancelarDeFrente: a.cancelarDeFrente,
		VolverDrive: e.volver != "", VolverAlbum: e.album != "", Pestana: e.pestana, Cifrada: e.cifrada != nil,
		Comparar: e.comparar, Cortina: e.cortina, Deshacible: e.deshacible(), Rehacible: e.rehacible(),
		Equilibrada: e.equilibrada, Propios: a.filtrosPropios(),
		Recortando: e.recortando, HayMarco: e.hayMarco,
		Fondo:    a.fondoLienzo(),
		Peticion: e.peticion, Mandos: e.mandos, Taller: e.taller, IACargando: e.iaCargando, IAError: e.iaError, IAResultado: e.iaResultado,

		AlVolver:   a.salirDelEditor,
		AlDeshacer: a.deshacerEditor, AlRehacer: a.rehacerEditor, AlHistorial: e.taller.alternarHistorial,
		AlGuardar:  a.guardarEdicion,
		AlComparar: a.alternarComparar, AlCortina: a.alternarCortina,
		AlHistograma: a.alternarHistograma, AlAutomatico: a.equilibrar,
		AlGuardarFiltro: a.guardarFiltro, AlQuitarFiltro: a.quitarFiltro,
		AlAjuste:  a.moverAjuste,
		AlFiltro:  func(f Filtro) { a.cambiarReceta(conFiltro(e.receta, f)) },
		AlPestana: func(p pestana) { e.pestana = p; a.pintarEditor() },
		Plegados:  e.plegados, AlPlegar: func(g int) { e.plegados[g] = !e.plegados[g]; a.pintarEditor() },
		eleccion:   e.eleccion,
		AlRecortar: a.alternarRecorte,
		AlRestablecer: func() {
			if e.editable() {
				a.ponerHistorial(e.restablecer())
			}
		},
		AlAplicarRecorte:  a.aplicarRecorte,
		AlCancelarRecorte: a.cancelarRecorte,
		AlFondo: func(f FondoLienzo) {
			a.ponerFondo(f)
			a.pintarEditor()
		},
		AlIA: a.editarConIA,
	}
	e.capa.poner(PantallaEditor(a.v, d))
	e.taller.enfocarTexto()
	e.taller.pintura.editando.pintar()
	e.taller.tamanyos.pintar()
	e.taller.figuras.midiendo.pintar()
	e.taller.trasPintar()
}

// ponerHistorial es por donde pasa todo cambio de la receta.
func (a *App) ponerHistorial(h historial) {
	e := a.ed
	e.historial, e.equilibrada = h, false
	e.hasta(len(capasDe(h.receta)))
	hayColor := tieneCapas(h.receta)
	e.comparar, e.cortina = e.comparar && hayColor, e.cortina && hayColor
	if e.taller.gesto != nil { // el panel, al soltar
		a.pintarLienzo()
		return
	}
	a.pintarEditor()
}

// cambiarReceta es un cambio de quien edita.
func (a *App) cambiarReceta(r api.Receta) {
	if e := a.ed; e != nil && e.editable() {
		a.ponerHistorial(e.editar(r, ""))
	}
}

// pasoGrados es de cuánto en cuánto se endereza.
const pasoGrados = 0.5

// moverAjuste es mover un deslizador. Los que cambian la geometría enseñan su cuadrícula
// mientras se mueven.
func (a *App) moverAjuste(tipo string, x float64) {
	e := a.ed
	if e == nil {
		return
	}
	if !e.editable() {
		a.pintarEditor() // el pulgar vuelve a su sitio
		return
	}
	_, lente := deLente(tipo)
	arrastrando := e.mandos[tipo].Arrastrando()
	e.enderezando, e.aprisa = conCuadricula(tipo), lente && arrastrando
	e.lienzo.PonerDeprisa(arrastrando)
	if lente {
		a.cambiarReceta(conLente(e.receta, tipo, x))
		return
	}
	switch tipo {
	case api.PasoEnderezar:
		a.cambiarReceta(conGrados(e.receta, math.Round(x/pasoGrados)*pasoGrados))
	case ejeVertical, ejeHorizontal:
		a.cambiarReceta(conPerspectiva(e.receta, tipo, x))
	default:
		a.cambiarReceta(conValor(e.receta, tipo, x))
	}
}

// enderezar enseña o retira la cuadrícula. Soltar el deslizador rehace además la foto entera,
// si se movía sobre una copia.
func (a *App) enderezar(moviendo bool) {
	if e := a.ed; e != nil && (e.enderezando != moviendo || e.aprisa) {
		e.enderezando, e.aprisa = moviendo, false
		a.pintarEditor()
	}
}

// deshacerEditor vuelve a lo de antes; rehacerEditor, a lo de después.
func (a *App) deshacerEditor() {
	if e := a.ed; e != nil && e.editable() && e.deshacible() {
		a.ponerHistorial(e.deshacer())
	}
}

func (a *App) rehacerEditor() {
	if e := a.ed; e != nil && e.editable() && e.rehacible() {
		a.ponerHistorial(e.rehacer())
	}
}

// alternarComparar enseña la foto sin ajustes de color («Comparar con el original»).
// La tecla `\` y el botón con el icono de ojo también la alternan.
func (a *App) alternarComparar() {
	e := a.ed
	if e == nil || e.cargando || !tieneCapas(e.receta) {
		return
	}
	e.comparar, e.cortina = !e.comparar, false
	a.pintarEditor()
}

// alternarCortina pone la mitad de cada una, con la línea que se arrastra. Recortando no:
// el marco se arrastra en el mismo sitio.
func (a *App) alternarCortina() {
	e := a.ed
	if e == nil || e.cargando || e.recortando || !tieneCapas(e.receta) {
		return
	}
	e.cortina, e.comparar = !e.cortina, false
	a.pintarEditor()
}

// guardarEdicion manda la receta ENTERA. La galería verá lo editado al volver a pedirla.
func (a *App) guardarEdicion() {
	e := a.ed
	if e == nil || e.cargando || e.original == nil || e.guardando || a.cli == nil && e.cifrada == nil || !e.sucia() || e.deFrente != nil {
		return
	}
	if e.cifrada != nil {
		a.guardarEdicionCifrada(e)
		return
	}
	e.guardando = true
	a.pintarEditor()
	receta, gen := e.paraGuardar().Clonar(), a.gen
	base := e.base
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		huella, err := a.cli.GuardarRecetaDesde(c, e.foto.ID, receta, base)
		var pendiente *api.EdicionPhotos
		if err != nil {
			var pendingErr error
			pendiente, pendingErr = a.cli.EdicionPendiente(c, e.foto.ID)
			if pendingErr != nil {
				pendiente = &api.EdicionPhotos{Receta: receta.Clonar(), Base: base}
			}
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if a.ed != e {
				return
			}
			e.guardando = false
			if err != nil {
				e.pendiente = pendiente
				e.aviso = a.v.Traduce("editor.saveFailed")
				if noLaEntiende(err) {
					e.aviso = a.v.Traduce("editor.unsupported")
				}
			} else {
				e.base, e.pendiente = huella, nil
				e.guardada, e.conHistoriaGuardada = receta, e.conHistoria
				e.aviso = a.v.Traduce("editor.saved")
				// Lo que la galería y el visor tenían de esta foto ya no es lo que el
				// servicio sirve.
				a.huellas.Store(e.foto.ID, huella)
				for _, t := range []*Fototeca{a.v.Teca, a.v.TecaGrande} {
					if t != nil {
						t.Tirar(e.foto.ID)
					}
				}
			}
			a.pintarEditor()
		})
	})
}

// editarConIA pide a Sytue AI un revelado (un preajuste o lo escrito) y aplica lo que
// propone a la receta: el recorte y cada ajuste en su deslizador.
func (a *App) editarConIA(accion string) {
	e := a.ed
	// Sytue AI no ve las fotos cifradas: su editor no tiene esa pestaña.
	if e == nil || !e.editable() || e.iaCargando || a.cli == nil || e.cifrada != nil || e.deFrente != nil {
		return
	}
	peticion := strings.TrimSpace(e.peticion.Texto())
	if accion == "" && peticion == "" {
		return
	}
	if a.IA == nil {
		e.iaError = a.v.Traduce("editor.aiFailed")
		a.pintarEditor()
		return
	}
	e.iaCargando, e.iaError = true, ""
	a.pintarEditor()
	gen := a.gen
	a.enSesion(func(vida context.Context) {
		c, fin := ctxIA(vida)
		defer fin()
		r, err := a.cli.EditarConIA(c, a.IA, e.foto.ID, accion, peticion, a.idioma())
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if a.ed != e {
				return
			}
			e.iaCargando = false
			if !e.editable() {
				return
			}
			if err != nil {
				e.iaError = a.v.Traduce("editor.aiFailed")
				a.pintarEditor()
				return
			}
			e.iaResultado = &r
			nueva := e.receta
			// En el orden de DESLIZADORES: el orden de los pasos de color cambia la foto.
			for i, v := range [...]*float64{r.Ajustes.Exposicion, r.Ajustes.Contraste, r.Ajustes.Saturacion, r.Ajustes.Temperatura} {
				if v != nil {
					nueva = conValor(nueva, Deslizadores[i], *v)
				}
			}
			e.aviso = a.v.Traduce("editor.aiResultTitle")
			if rc := r.Recorte; rc != nil {
				a.enmarcar(encuadrar.Ventana(model.Receta(nueva), e.real, enPixeles(Marco{rc.X, rc.Y, rc.Ancho, rc.Alto}, e.mide()), nil))
			} else {
				a.cambiarReceta(nueva)
			}
		})
	})
}

// teclaEditor: Escape cancela el recorte, suelta la herramienta o sale.
func (a *App) teclaEditor(k *fyne.KeyEvent) {
	if k.Name == fyne.KeyEscape {
		a.atrasDelEditor()
	} else {
		a.ed.taller.tecla(k.Name)
	}
}

// runaEditor: «r» gira —con Mayúsculas, a la izquierda—, «c» entra o sale del recorte y cada
// herramienta tiene su letra, como en la web; recortando, la «o» cambia la guía. Sin modificador, y
// nunca escribiendo en un campo (a un campo enfocado no le llega la runa suelta).
func (a *App) runaEditor(r rune) {
	if a.ed == nil || a.ed.taller.dibuja() { // mientras se dibuja, las letras son del gesto
		return
	}
	if (r == 'o' || r == 'O') && a.ed.recortando {
		a.ed.taller.otraGuia()
		return
	}
	if h := laDeTecla(r); h != nil {
		a.ed.taller.usar(h.id)
		return
	}
	switch r {
	case '[':
		a.ed.taller.engordar(1 / escalonRadio)
	case ']':
		a.ed.taller.engordar(escalonRadio)
	case '+', '=':
		ampliar(a.ed.lienzo, deUnaVez, punto{})
	case '-':
		ampliar(a.ed.lienzo, 1/deUnaVez, punto{})
	case ',':
		girar(a.ed.lienzo, -giroDeCadaVez, punto{})
	case '.':
		girar(a.ed.lienzo, giroDeCadaVez, punto{})
	case ';':
		a.ed.taller.alternarIman()
	case 'x', 'X':
		a.ed.taller.coloresAlReves()
	case 'r':
		a.girarMarco(90)
	case 'R':
		a.girarMarco(-90)
	case 'c', 'C':
		a.alternarRecorte()
	case 'q', 'Q':
		a.ed.taller.mascaraRapida()
	case '\\':
		a.alternarComparar()
	}
}
