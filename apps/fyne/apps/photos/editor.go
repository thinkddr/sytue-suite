// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Contrapartida de apps/frontend/apps/photos/src/components/Editor.tsx. La pantalla
// completa queda declarada en app_editor.go (pages/edit.astro).

package photos

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Las medidas del editor, de Editor.tsx.
const (
	// AnchoPanelEditor es el `md:w-80` del `<aside>`.
	AnchoPanelEditor = 20 * tema.Rem
	RellenoEditor    = 3 * 0.25 * tema.Rem // `p-3` del lienzo
	RellenoPanel     = 4 * 0.25 * tema.Rem // `p-4` del panel
	// HuecoPanel es el `gap-4` entre los bloques del panel.
	HuecoPanel = 4 * 0.25 * tema.Rem
)

// AltoPestanaEditor es py-2.5 text-xs border-b-2: la línea compartida y sus bordes.
var AltoPestanaEditor = 2*tema.Espacio(2.5) + tema.TextoXS.Linea + 2*tema.Borde

// altoPestanaEditor es ese alto, y con el dedo los 44 de la web.
func altoPestanaEditor() float32 { return ui.SueloTactil(AltoPestanaEditor) }

// margenOpcion es el `px-2 pointer-coarse:px-3` de un filtro o una proporción.
func margenOpcion() float32 {
	if ui.EsTactil() {
		return tema.Espacio(3)
	}
	return tema.Espacio(2)
}

// Editor son los datos del espacio de trabajo de edición.
type Editor struct {
	Foto api.Photo
	// Receta es la de ahora; Sucia, que no es la guardada.
	Receta api.Receta
	Sucia  bool
	// Lienzo es el lienzo vivo, que la app conserva entre repintados para no perder la
	// fuente ni el marco a medio dibujar; nil, uno vacío.
	Lienzo *LienzoEditor
	// Cargando es «todavía no ha llegado la foto»: la rueda en el hueco del lienzo.
	Cargando, Guardando bool
	// Pendiente keeps the captured attempt available for exact retry before editing.
	Pendiente bool
	// Aviso es el `role="status"` del pie del panel.
	Aviso string
	// Fallo es que la foto no ha llegado: se dice en el hueco del lienzo, con
	// AlReintentar, y el panel se apaga.
	Fallo        bool
	AlReintentar func()
	// Tarda es que se está retocando la foto, o abriendo una vista de ella, y se ve la de antes.
	Tarda bool
	// DeFrente es que lo que se edita es una vista de otra foto: sin marco propio y sin nada que guardar
	// con ella (defrente_editor.go).
	DeFrente                               bool
	AlTerminarDeFrente, AlCancelarDeFrente func()
	// VolverDrive cambia «Volver a la galería» por «Volver a Sytue Drive»: la foto se
	// abrió desde una carpeta de Drive y la salida devuelve a donde se entró. VolverAlbum,
	// lo mismo con un álbum.
	VolverDrive, VolverAlbum bool
	// Pestana es la del panel que se ve.
	Pestana pestana
	// Plegados son los grupos de ajustes cerrados.
	Plegados map[int]bool
	eleccion
	// Cifrada es una foto de la galería cifrada (ADR 0086): sin la pestaña de Sytue AI
	// (que no la ve), y guardar sube una versión nueva cifrada de la foto, como la web.
	Cifrada bool
	// Recortando enciende el modo recorte; HayMarco, que ya hay uno que aplicar.
	Recortando, HayMarco bool
	Fondo                FondoLienzo

	// Peticion es el área de texto de Sytue AI, que vive fuera para no perder lo escrito.
	Peticion *AreaFicha
	// Mandos son los deslizadores, que también viven fuera: la pantalla se rehace
	// a cada movimiento y el que se está arrastrando tiene que seguir siendo el mismo.
	// nil: se crean aquí (lo que hacen los guardianes).
	Mandos map[string]*ui.Deslizador
	// Taller son las herramientas que se usan sobre la foto y sus mandos; nil, sin estrenar.
	Taller *taller
	// Comparar enseña la foto sin los ajustes de color («Comparar con el original») y
	// Cortina, la mitad de cada una. Encender una apaga la otra.
	Comparar, Cortina bool
	// Equilibrada es que «Ajuste automático» no ha encontrado nada que mejorar.
	Equilibrada bool
	// Propios son los filtros de quien edita.
	Propios []filtroGuardado
	// Deshacible y Rehacible dicen si queda algo que quitar o que volver a poner.
	Deshacible, Rehacible bool
	// IACargando, IAError y IAResultado son la llamada a Sytue AI en curso, su fallo y
	// lo que contestó.
	IACargando  bool
	IAError     string
	IAResultado *api.EdicionIA

	AlVolver, AlDeshacer, AlRehacer     func()
	AlHistorial                         func()
	AlGuardar, AlComparar, AlCortina    func()
	AlHistograma, AlAutomatico          func()
	AlGuardarFiltro                     func()
	AlQuitarFiltro                      func(filtroGuardado)
	AlAjuste                            func(tipo string, valor float64)
	AlFiltro                            func(Filtro)
	AlPestana                           func(pestana)
	AlPlegar                            func(int)
	AlRecortar, AlRestablecer           func()
	AlAplicarRecorte, AlCancelarRecorte func()
	AlFondo                             func(FondoLienzo)
	// AlIA pide a Sytue AI un preajuste (su clave de api.PreajustesIA) o, con "", lo
	// escrito en Peticion.
	AlIA func(accion string)
}

// apagado es que todavía no hay foto que tocar, o que no ha llegado: lo que se moviera en
// el panel se perdería.
func (d Editor) apagado() bool { return d.Cargando || d.Fallo }

// PantallaEditor monta el editor. NO lleva el marco de la suite: es un espacio de
// trabajo a pantalla completa, y en la web tampoco usa `Marco`.
func PantallaEditor(v Vista, d Editor) *fyne.Container {
	if d.Fondo == "" {
		d.Fondo = FondoCrema
	}
	lienzo := d.Lienzo
	if lienzo == nil {
		lienzo = NuevoLienzoEditor()
	}
	hueco, sobreEl := []fyne.CanvasObject{lienzo}, huecoLienzo{}
	switch {
	case d.Cargando:
		r := ui.NuevaRueda(ui.LadoRueda, "text", v.Variante)
		r.Rotulo = v.Traduce("editor.loading")
		hueco = append(hueco, r)
	case d.Fallo:
		f := v
		f.Estado, f.Detalle, f.AlReintentar = Error, v.Traduce("editor.loadFailed"), d.AlReintentar
		hueco = append(hueco, CuerpoDeEstado(f, nil))
	default:
		if d.DeFrente {
			hueco = append(hueco, barraDeFrente(v, d))
		}
		if d.Tarda {
			hueco = append(hueco, trabajando(v))
		}
	}
	d.taller().mirando.alDia, d.taller().mirando.reglas = nil, false
	if t := d.taller(); !d.Cargando && !d.Fallo && !d.Pendiente && t.a != nil && t.a.ed != nil && t.a.ed.original != nil {
		if !d.Recortando || !ui.EsTactil() { // en un teléfono taparía el asa de la esquina
			sobreEl.barra = t.barraDeLaMesa(v)
			hueco = append(hueco, sobreEl.barra)
		}
		if t.conReglas() {
			sobreEl.reglas, t.mirando.reglas = t.lasReglas(), true
			for _, x := range sobreEl.reglas {
				hueco = append(hueco, x)
			}
		}
		if sobreEl.tarjetas = t.lasTarjetas(v, d); sobreEl.tarjetas != nil {
			hueco = append(hueco, sobreEl.tarjetas)
		}
	}
	movil := v.Ventana < ui.CorteMD
	panel := container.NewVScroll(ui.AlAnchoFluido(anchoPanel(v), panelEditor(v, d)))
	d.taller().ponerPanel(panel, d.pestana())
	barra := d.taller().barraDeHerramientas(v, d, movil)
	// El hueco del lienzo va el ÚLTIMO: el velo del recorte se sale de él y tiene que
	// quedar encima de la cabecera y del panel (ver lienzoEditorRenderer.Layout).
	encabezado := encabezadoDelPanel(v, d)
	return container.New(&editorLayout{movil: movil, panel: panel, encabezado: encabezado},
		canvas.NewRectangle(tema.Color("bg", v.Variante)),
		cabeceraEditor(v, d),
		canvas.NewRectangle(tema.Color("border", v.Variante)),
		canvas.NewRectangle(tema.Color("bg-subtle", v.Variante)),
		canvas.NewRectangle(tema.Color("border", v.Variante)),
		container.New(conEncabezado{}, encabezado, panel),
		barra,
		container.New(sobreEl, hueco...),
	)
}

// cabeceraEditor es el `<header>`: la salida, el nombre, el motor y los pasos, deshacer
// y guardar.
func cabeceraEditor(v Vista, d Editor) fyne.CanvasObject {
	clave := "editor.back"
	if d.VolverDrive {
		clave = "editor.backToDrive"
	} else if d.VolverAlbum {
		clave = "editor.backToAlbum"
	}
	// El `Button` de la casa y no un enlace de texto: medía 18 de alto, por debajo de los
	// 24 de WCAG 2.5.8 y de los 44 del dedo.
	volver := ui.EsAtras(ui.NuevoBoton(v.Traduce(clave), d.AlVolver).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.ChevronIzquierda, 0))
	if v.Ventana < ui.CorteMD { // `max-md:sr-only`: el rótulo echaba «Guardar» de la pantalla
		volver.Rotulo, volver.Texto = volver.Texto, ""
	}
	// Solo los pasos: «CPU» era un dato del motor, no de la foto.
	estado := v.T.T("editor.steps", i18n.Vars{"count": len(d.Receta.Pasos)})
	// Sin ajustes de color, las dos fotos que se comparan serían la misma. Y la cortina se
	// arrastra donde el marco del recorte.
	sinColores := !tieneCapas(d.Receta)
	alternable := func(ic iconos.Icono, clave string, puesto, inerte bool, al func()) *ui.BotonIcono {
		b := ui.NuevoBotonIcono(ic, v.Traduce(clave), al)
		b.Lado, b.TamIcono, b.Pulsado, b.Inerte = ui.LadoIconoMD, IconoMando, puesto, inerte
		if puesto {
			b.Trazo = "text" // `bg-selected text-text`
		}
		return b
	}
	comparar := alternable(iconos.Ojo, "editor.compare", d.Comparar, sinColores, d.AlComparar)
	cortina := alternable(iconos.DosPaginas, "editor.split", d.Cortina, sinColores || d.Recortando, d.AlCortina)
	deshacer := ui.NuevoBotonIcono(iconos.Deshacer, v.Traduce("editor.undo"), d.AlDeshacer)
	deshacer.Lado, deshacer.TamIcono = ui.LadoIconoMD, IconoMando
	deshacer.Inerte = d.Pendiente || d.Guardando || !d.Deshacible
	rehacer := ui.NuevoBotonIcono(iconos.Rehacer, v.Traduce("editor.redo"), d.AlRehacer)
	rehacer.Lado, rehacer.TamIcono = ui.LadoIconoMD, IconoMando
	rehacer.Inerte = d.Pendiente || d.Guardando || !d.Rehacible
	pasado := alternable(iconos.Reloj, "editor.history", d.taller().ayuda.panel == panelDeHistorial, d.Pendiente, d.AlHistorial)
	claveGuardar := "editor.save"
	if d.Cifrada {
		claveGuardar = "gallery.encrypted.saveVersion"
	}
	guardar := ui.NuevoBoton(v.Traduce(claveGuardar), d.AlGuardar).Con(ui.Primario, ui.TallaSM)
	guardar.Cargando, guardar.Inerte = d.Guardando, !d.Sucia || d.DeFrente
	textoEstado := ParrafoEn(estado, tema.TextoXS, ui.Normal, "text-muted", v.Variante)
	// El nombre es `truncate`: en un teléfono encoge hasta lo que dejan los demás.
	nombre := ParrafoEn(d.Foto.Name, tema.TextoSM, ui.Medio, "text", v.Variante)
	derecha := []fyne.CanvasObject{textoEstado, comparar, cortina, deshacer, rehacer, pasado, opcionesDelEditor(v, d), guardar}
	movil := v.Ventana < ui.CorteMD
	hueco, relleno := tema.Espacio(2), rellenoCabecera(movil)
	if movil { // `max-md:gap-0`: sin los pasos, y al historial, desde el menú
		derecha, hueco = slices.Delete(derecha[1:], 4, 5), 0
	}
	if v.Ventana > 0 {
		libre := v.Ventana - 2*relleno - volver.MinSize().Width - hueco
		for _, o := range derecha {
			libre -= o.MinSize().Width + hueco
		}
		ui.Truncar(nombre, d.Foto.Name, tema.TextoSM, ui.Medio, max(libre, 0))
	}
	fila := container.New(ui.FilaAuto{Hueco: hueco, Derecha: 2}, append([]fyne.CanvasObject{volver, nombre}, derecha...)...)
	// En retrato los mandos de texto pueden pedir más que el ancho disponible.
	// La tira compartida los alcanza con el gesto y al enfocarlos con el teclado.
	if v.Ventana > 0 && fila.MinSize().Width > max(v.Ventana-2*relleno, 0) {
		tira := ui.NuevaTiraDeslizable(ui.SueloTactil(LadoMandoVisor), hueco, fila.Objects...)
		tira.AnchoPropio = true
		tira.Difuminar = "bg"
		return tira
	}
	return fila
}

// rellenoCabecera es su `px-3 max-md:px-1`.
func rellenoCabecera(movil bool) float32 {
	if movil {
		return tema.Espacio(1)
	}
	return RellenoVisorX
}

// opcionesDelEditor es el «…» de la cabecera: el fondo del lienzo, el historial y volver a empezar.
func opcionesDelEditor(v Vista, d Editor) *ui.BotonIcono {
	b := menuDeOpciones(v, func() []fyne.CanvasObject {
		restablecer := ui.NuevoElementoMenu(v.Traduce("editor.reset"), iconos.Deshacer, d.AlRestablecer)
		restablecer.Inerte = d.apagado() || d.DeFrente || len(d.Receta.Pasos) == 0
		return gruposConFilete(
			append([]fyne.CanvasObject{rotuloDeMenu(v, "editor.canvasBackground")}, opcionesDeFondo(v, d.Fondo, d.AlFondo)...),
			[]fyne.CanvasObject{ui.NuevoElementoMenu(v.Traduce("editor.history"), iconos.Reloj, d.AlHistorial), restablecer},
		)
	})
	b.Lado, b.TamIcono, b.Inerte = ui.LadoIconoMD, IconoMando, d.Pendiente
	return b
}

// encabezadoDelPanel son sus pestañas, o lo que esté abierto en su lugar. No se desplaza con lo demás.
func encabezadoDelPanel(v Vista, d Editor) fyne.CanvasObject {
	switch {
	case d.Pendiente:
		return container.NewStack()
	case d.taller().hayPanel():
		return d.taller().cabeceraDelPanel(v)
	}
	return pestanasEditor(v, d)
}

// conEncabezado es lo primero arriba, a su alto, y lo segundo en lo que quede, sin el hueco de NewBorder.
type conEncabezado struct{}

func (conEncabezado) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (conEncabezado) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	alto := objs[0].MinSize().Height
	objs[0].Resize(fyne.NewSize(t.Width, alto))
	objs[1].Move(fyne.NewPos(0, alto))
	objs[1].Resize(fyne.NewSize(t.Width, max(t.Height-alto, 0)))
}

// panelEditor es el `<aside class="flex flex-col gap-4 p-4">`: lo que toque, el aviso y los atajos.
func panelEditor(v Vista, d Editor) fyne.CanvasObject {
	var cuerpo []ui.Bloque
	switch {
	case d.Pendiente:
		cuerpo = nil
	case d.pestana() == pestanaDeIA:
		cuerpo = pestanaIA(v, d)
	case d.pestana() == pestanaDeCapas:
		cuerpo = pestanaCapas(v, d)
	case d.pestana() == pestanaDeSeleccion:
		cuerpo = pestanaSeleccion(v, d)
	default:
		cuerpo = pestanaAjustes(v, d)
	}
	if t := d.taller(); !d.Pendiente && t.hayPanel() {
		cuerpo = t.panelAbierto(v, d)
	}
	bloques := append(make([]ui.Bloque, 0, 1+len(cuerpo)+3),
		ui.Bloque{Obj: container.NewStack(), Margen: tema.Espacio(1) + HuecoPanel})
	if d.Cifrada {
		// Dónde va la edición de una foto que el servidor no ve.
		pista := ui.NuevoParrafo(v.Traduce("gallery.encrypted.editHint"), tema.TextoXS, ui.Normal, "text-muted", v.Variante)
		bloques = append(bloques, dentro(bloqueLargo(pista, HuecoPanel)))
	}
	if d.Recortando && !d.Pendiente { // en cualquier pestaña: se recorta sin cambiar de ella
		cuerpo = slices.Insert(cuerpo, 0, ui.Bloque{Obj: cajaRecorte(v, d)})
	}
	for _, b := range cuerpo {
		b.Margen += HuecoPanel
		bloques = append(bloques, dentro(b))
	}
	// `min-h-5`: el aviso ocupa su renglón aunque esté vacío, y uno largo, los suyos.
	aviso := ui.NuevoParrafo(d.Aviso, tema.TextoXS, ui.Normal, "text-muted", v.Variante)
	bloques = append(bloques,
		dentro(ui.Bloque{
			Obj:  aviso,
			Alto: func(ancho float32) float32 { return max(ui.AltoParrafo(aviso, ancho), 5*0.25*tema.Rem) }, Margen: HuecoPanel,
		}),
		dentro(bloqueLargo(ui.NuevoParrafo(ui.AtajoDelSistema(v.Traduce("editor.shortcuts")), tema.TextoXS, ui.Normal, "text-muted", v.Variante), RellenoPanel)),
	)
	return ui.PilaBloques(bloques...)
}

// dentro mete un bloque en el `p-4` del panel. Las pestañas no lo llevan: van a sangre
// con su `-mx-4 -mt-4`.
func dentro(b ui.Bloque) ui.Bloque {
	o := container.New(ui.Margen{Izq: RellenoPanel, Der: RellenoPanel}, b.Obj)
	alto := b.Alto
	if alto == nil {
		alto = func(ancho float32) float32 { return ui.AltoA(b.Obj, ancho) }
	}
	return ui.Bloque{Obj: o, Margen: b.Margen, Alto: func(ancho float32) float32 { return alto(ancho - 2*RellenoPanel) }}
}

// pestana es una de las del panel.
type pestana int

const (
	pestanaDeAjustes pestana = iota
	pestanaDeCapas
	pestanaDeSeleccion
	pestanaDeIA
)

// taller son las herramientas, o unas sin estrenar.
func (d Editor) taller() *taller {
	if d.Taller == nil {
		return nuevoTaller(nil)
	}
	return d.Taller
}

// pestana es la que se ve: la de Sytue AI no está en una foto cifrada.
func (d Editor) pestana() pestana {
	if !slices.Contains(d.pestanas(), d.Pestana) {
		return pestanaDeAjustes
	}
	return d.Pestana
}

func (d Editor) pestanas() []pestana {
	hay := []pestana{pestanaDeAjustes, pestanaDeCapas, pestanaDeSeleccion}
	if !d.Cifrada && !d.DeFrente {
		hay = append(hay, pestanaDeIA)
	}
	return hay
}

// pestanasEditor son las de la cabecera del panel —«Ajustes», «Capas», «Selección» y «Sytue AI»—, a partes
// iguales y con el filete del panel debajo.
func pestanasEditor(v Vista, d Editor) fyne.CanvasObject {
	objs := append(make([]fyne.CanvasObject, 0, 1+len(d.pestanas())), canvas.NewRectangle(tema.Color("border", v.Variante)))
	for _, p := range d.pestanas() {
		clave, icono := "editor.tabAdjustments", iconos.Ninguno
		switch p {
		case pestanaDeAjustes:
		case pestanaDeCapas:
			clave = "editor.tabLayers"
		case pestanaDeSeleccion:
			clave = "editor.tabSelection"
		case pestanaDeIA:
			clave, icono = "editor.tabAi", iconos.IA
		}
		objs = append(objs, NuevaPestanaEditor(v.Traduce(clave), icono, d.pestana() == p, func() {
			if d.AlPestana != nil {
				d.AlPestana(p)
			}
		}))
	}
	return container.New(tiraEditor{}, objs...)
}

// tiraEditor reparte las pestañas a partes iguales (`flex-1`) con el `border-b` de la tira
// debajo.
type tiraEditor struct{}

func (tiraEditor) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, altoPestanaEditor()+tema.Borde)
}

func (tiraEditor) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	alto := altoPestanaEditor()
	objs[0].Move(fyne.NewPos(0, alto))
	objs[0].Resize(fyne.NewSize(t.Width, tema.Borde))
	parte := t.Width / float32(len(objs)-1)
	for i, o := range objs[1:] {
		o.Move(fyne.NewPos(float32(i)*parte, 0))
		o.Resize(fyne.NewSize(parte, alto))
	}
}

// pestanaAjustes: los filtros, el ajuste automático, los deslizadores por
// grupos —el último, la geometría— y el fondo.
func pestanaAjustes(v Vista, d Editor) []ui.Bloque {
	var bloques []ui.Bloque
	if d.Receta.Seleccion != nil {
		bloques = append(bloques, ui.Bloque{Obj: pistaDeSeleccion(v, d)})
	}
	bloques = append(bloques, ui.Bloque{Obj: filaFiltros(v, d)}, ui.Bloque{Obj: botonAutomatico(v, d)})
	for g, rotulo := range rotulosDeGrupo {
		if d.DeFrente && (g == grupoLente || g == grupoGeometria) {
			continue
		}
		var cuerpo []ui.Bloque
		if !d.Plegados[g] {
			if g == grupoGeometria {
				cuerpo = append(cuerpo, ui.Bloque{Obj: herramientasEditor(v, d), Margen: tema.Espacio(3)})
			}
			for _, tipo := range mandosDeGrupo(g) {
				cuerpo = append(cuerpo, ui.Bloque{Obj: filaAjuste(v, d, tipo), Margen: tema.Espacio(3)})
			}
			if g == grupoGeometria {
				cuerpo = append(cuerpo, ui.Bloque{Obj: d.taller().medidasDeLaFoto(v, d), Margen: tema.Espacio(3)})
			}
		}
		bloques = append(bloques, ui.Bloque{Obj: grupoPlegable(v, v.Traduce(rotulo), d.Plegados[g], func() {
			if d.AlPlegar != nil {
				d.AlPlegar(g)
			}
		}, cuerpo)})
	}
	return bloques
}

// filaAjuste es un deslizador con su rótulo y su valor, escrito como en su idioma. Doble clic
// lo devuelve a 0, como `onDblClick` en la web.
func filaAjuste(v Vista, d Editor, tipo string) fyne.CanvasObject {
	rotulo := v.Traduce(claveAjuste(tipo))
	minimo, maximo := rangoAjuste(tipo)
	valor, escrito := d.valorDelMando(v, tipo)
	s := d.Mandos[tipo]
	if s == nil {
		s = ui.NuevoDeslizador(minimo, maximo, valor, func(x float64) {
			if d.AlAjuste != nil {
				d.AlAjuste(tipo, x)
			}
		}).Con(rotulo)
		s.AlDobleClic = func() {
			if d.AlAjuste != nil {
				d.AlAjuste(tipo, 0)
			}
		}
	}
	return filaDeslizador(v, d, rotulo, escrito, valor, s)
}

// altoRango es la caja del `<input type="range">` del editor, medida en Chromium.
const altoRango = 16

// estiloOpcion es el de una opción que se elige (proporción y fondo): la elegida en
// `border-primary bg-selected text-primary-text`, las demás en `border-border` y
// `hover:bg-bg-subtle`.
//
// Los fondos se componen sobre el `bg` del panel: `selected` es un tinte translúcido, y
// la caja de `ui` pinta el borde DEBAJO del relleno, así que un relleno transparente
// dejaría ver el color del borde entero.
func estiloOpcion(v tema.Variante, b *BotonEditor) (fondo, borde, tinta color.NRGBA) {
	panel := tema.Color("bg", v)
	if b.Debajo != "" {
		panel = tema.Color(b.Debajo, v)
	}
	if b.Inerte {
		return panel, tema.Color("border", v), sobre(conAlfa(tema.Color("text-muted", v), 0.4), panel)
	}
	if b.Elegido {
		return sobre(tema.Color("selected", v), panel), tema.Color("primary", v), tema.Color("primary-text", v)
	}
	fondo = panel
	if b.Encima() {
		fondo = tema.Color("bg-subtle", v)
	}
	tinta = tema.Color("text-muted", v)
	if b.TintaNormal != "" {
		tinta = tema.Color(b.TintaNormal, v)
	}
	return fondo, tema.Color("border", v), tinta
}

// ---- El fondo del lienzo ----

// bordeMuestra es el borde de la muestra de cada fondo y cuadroDamero, los cuadros de la
// del damero: los de `clasesMuestraFondo`, de la escala de neutros como el relleno. Los
// cuadros van un escalón más oscuros que los del lienzo (neutral-300 y no 200): con
// baldosas de 6 px en un círculo de 12, los del lienzo apenas se verían.
func bordeMuestra(f FondoLienzo) color.NRGBA {
	if f == FondoOscuro {
		return tema.Color("neutral-700", tema.Claro)
	}
	return tema.Color("neutral-300", tema.Claro)
}

func cuadroDamero() color.NRGBA { return tema.Color("neutral-300", tema.Claro) }

// muestraFondo es el círculo de color de un fondo (`rounded-full border`), de ese lado
// y con la baldosa del damero de `baldosa` px (`bg-[length:…]`): la de la barra
// flotante (h-6, 8), la del panel (h-3,5, 6) y la del menú del visor (h-3, 6).
//
// Es un SVG por `iconos.DeSVG`, que se pinta a los píxeles del dispositivo y se deja
// estirar (el `scale-110` de la elegida), y porque es lo que `ui.ElementoMenu` acepta
// como glifo propio. Se pinta en el orden de CSS: el relleno, los cuadros del damero
// —con la baldosa empezando en la caja de relleno, 1 px dentro— y el borde encima.
// `oksvg` no sabe de `clipPath` ni de `pattern`, así que los cuadros se recortan aquí
// al círculo de dentro del borde.
func muestraFondo(f FondoLienzo, lado, baldosa float32) *iconos.Dibujo {
	hex := func(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
	l, r, paso := float64(lado), float64(lado)/2, float64(baldosa)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %[1]g %[1]g" width="%[1]g" height="%[1]g">`, l)
	fmt.Fprintf(&b, `<circle cx="%[1]g" cy="%[1]g" r="%[1]g" fill="%[2]s"/>`, r, hex(bordeMuestra(f)))
	fmt.Fprintf(&b, `<circle cx="%[1]g" cy="%[1]g" r="%[2]g" fill="%[3]s"/>`, r, r-1, hex(f.colorFondo()))
	if f == FondoDamero {
		// El 0 %–25 % del gradiente cónico es el cuarto de arriba a la derecha de cada
		// baldosa, y el 50 %–75 %, el de abajo a la izquierda.
		for y := 1.0; y < l-1; y += paso {
			for x := 1.0; x < l-1; x += paso {
				for _, o := range [][2]float64{{x + paso/2, y}, {x, y + paso/2}} {
					q := paso / 2
					cuadro := [][2]float64{{o[0], o[1]}, {o[0] + q, o[1]}, {o[0] + q, o[1] + q}, {o[0], o[1] + q}}
					p := recortarACirculo(cuadro, r, r-1)
					if len(p) < 3 {
						continue
					}
					fmt.Fprintf(&b, `<path fill="%s" d="M`, hex(cuadroDamero()))
					for i, v := range p {
						if i > 0 {
							b.WriteString(" L")
						}
						fmt.Fprintf(&b, "%.3f %.3f", v[0], v[1])
					}
					b.WriteString(` Z"/>`)
				}
			}
		}
	}
	b.WriteString(`</svg>`)
	return iconos.DeSVG([]byte(b.String()), fyne.NewSize(lado, lado))
}

// recortarACirculo es Sutherland–Hodgman del polígono contra el círculo de centro
// (c, c) y radio r, hecho un polígono de 64 lados: a 24 px la diferencia con el arco no
// llega a un píxel de dispositivo.
func recortarACirculo(poli [][2]float64, c, r float64) [][2]float64 {
	const lados = 64
	cruz := func(a, b [2]float64) float64 { return a[0]*b[1] - a[1]*b[0] }
	resta := func(a, b [2]float64) [2]float64 { return [2]float64{a[0] - b[0], a[1] - b[1]} }
	for i := 0; i < lados && len(poli) > 0; i++ {
		a0, a1 := 2*math.Pi*float64(i)/lados, 2*math.Pi*float64(i+1)/lados
		p := [2]float64{c + r*math.Cos(a0), c + r*math.Sin(a0)}
		e := resta([2]float64{c + r*math.Cos(a1), c + r*math.Sin(a1)}, p)
		dentro := func(v [2]float64) bool { return cruz(e, resta(v, p)) >= 0 }
		var sale [][2]float64
		for j, cur := range poli {
			prev := poli[(j+len(poli)-1)%len(poli)]
			if dentro(cur) != dentro(prev) {
				d := resta(cur, prev)
				t := -cruz(e, resta(prev, p)) / cruz(e, d)
				sale = append(sale, [2]float64{prev[0] + t*d[0], prev[1] + t*d[1]})
			}
			if dentro(cur) {
				sale = append(sale, cur)
			}
		}
		poli = sale
	}
	return poli
}

// fondosFlotantes es la barra que flota sobre el lienzo, abajo a la izquierda:
// `bg-surface/90 border-border/80 rounded-full border px-2.5 py-1.5 shadow-md gap-1.5`,
// el rótulo (`max-sm:hidden`) y las cuatro muestras de `h-6 w-6`. En traslúcido
// conserva el papel opaco de los paneles de opciones, para leer sobre cualquier foto.
func fondosFlotantes(v Vista, d Editor) fyne.CanvasObject {
	hijos := []fyne.CanvasObject{iconos.Trazo(iconos.Rejilla, 13, "text-muted", v.Variante).Objeto()}
	if v.Ventana >= ui.CorteSM {
		hijos = append(hijos, ParrafoEn(v.Traduce("editor.canvasBackground"), tema.TextoXS, ui.Medio, "text-muted", v.Variante))
	}
	rotulo := container.New(ui.Margen{Der: tema.Espacio(1)}, container.New(ui.Fila{Hueco: tema.Espacio(1)}, hijos...))
	muestras := make([]fyne.CanvasObject, 0, 1+len(FondosLienzo))
	muestras = append(muestras, rotulo)
	for _, f := range FondosLienzo {
		muestras = append(muestras, NuevaMuestraFondo(v, f, f == d.Fondo, func() {
			if d.AlFondo != nil {
				d.AlFondo(f)
			}
		}))
	}
	// Placa OPACA en los tres temas y con la esquina de un panel (ADR 0092). Fue una
	// píldora de `bg-surface/90` con `backdrop-blur-md`: una barra por la que se
	// transparenta la foto se lee peor que una que la tapa, y el desenfoque se pagaba
	// en cada fotograma.
	barra := recuadroCon(tema.Color("menu-surface", v.Variante), tema.Color("border", v.Variante), tema.RadioLG,
		ui.Margen{Izq: tema.Espacio(2.5), Der: tema.Espacio(2.5), Arr: tema.Espacio(1.5), Abj: tema.Espacio(1.5)},
		container.New(ui.Fila{Hueco: tema.Espacio(1.5)}, muestras...))
	return conSombra(tema.SombraMD, tema.RadioLG, barra)
}

// huecoLienzo coloca el lienzo en todo el hueco (ya con su `p-3`) y, encima, la rueda mientras
// llega la foto o que no ha llegado; o, arriba, la barra de una vista y que se está trabajando. Las
// reglas van por el borde, y la barra de las ayudas, en la esquina de abajo.
type huecoLienzo struct {
	reglas          *reglasDelLienzo
	barra, tarjetas fyne.CanvasObject
}

func (huecoLienzo) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (h huecoLienzo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	desde := float32(RellenoEditor)
	if h.reglas != nil {
		desde += anchoDeRegla
		h.reglas[laDeArriba].Resize(fyne.NewSize(t.Width, anchoDeRegla))
		h.reglas[laDelLado].Resize(fyne.NewSize(anchoDeRegla, t.Height))
		h.reglas[laEsquina].Resize(fyne.NewSquareSize(anchoDeRegla))
	}
	cabe := fyne.NewSize(max(t.Width-desde-RellenoEditor, 0), max(t.Height-desde-RellenoEditor, 0))
	objs[0].Move(fyne.NewPos(desde, desde))
	objs[0].Resize(cabe)
	arriba := RellenoEditor + tema.Espacio(3)
	for _, o := range objs[1:] {
		m := o.MinSize()
		if _, regla := o.(*reglaDelLienzo); regla {
			continue
		}
		if o == h.tarjetas {
			o.Resize(t)
			continue
		}
		if o == h.barra {
			o.Move(fyne.NewPos(t.Width-m.Width-RellenoEditor, t.Height-m.Height-RellenoEditor))
			o.Resize(m)
			continue
		}
		if _, fallo := o.(*ui.Vacio); fallo { // la rueda mide lo suyo; un texto, lo que haya
			m = fyne.NewSize(cabe.Width, ui.AltoA(o, cabe.Width))
		}
		m.Width = min(m.Width, cabe.Width)
		y := (t.Height - m.Height) / 2
		if _, encima := o.(*fyne.Container); encima { // arriba: la foto se sigue viendo
			y = arriba
			arriba += m.Height + tema.Espacio(3)
		}
		o.Move(fyne.NewPos((t.Width-m.Width)/2, y))
		o.Resize(m)
	}
}

// ---- La pestaña de Sytue AI ----

// NuevaAreaPeticion es el `<textarea rows={3} class="rounded-sm border p-2 text-xs
// bg-surface">` de la petición libre a Sytue AI.
func NuevaAreaPeticion(v Vista) *AreaFicha {
	return NuevaAreaFicha(v.Traduce("editor.aiPromptPlaceholder"), tema.TextoXS, 3,
		tema.Espacio(2), tema.Espacio(2), tema.RadioSM, "surface")
}

// clavesPreajuste son los ocho de `PREAJUSTES_IA`, en su orden: la clave que se le manda
// al servicio y su rótulo.
var clavesPreajuste = [...][2]string{
	{"mejora-auto", "editor.aiPresetAuto"},
	{"atardecer", "editor.aiPresetGolden"},
	{"cinematografico", "editor.aiPresetCinematic"},
	{"bn-dramatico", "editor.aiPresetBw"},
	{"vivido", "editor.aiPresetVivid"},
	{"vintage", "editor.aiPresetVintage"},
	{"reencuadre", "editor.aiPresetCrop"},
	{"noche", "editor.aiPresetNight"},
}

// pestanaIA: el título, la petición libre, los preajustes y lo que contesta.
func pestanaIA(v Vista, d Editor) []ui.Bloque {
	titulo := container.New(ui.Fila{Hueco: tema.Espacio(1.5)},
		iconos.Trazo(iconos.IA, iconos.TallaSM, "text", v.Variante).Objeto(),
		ParrafoEn(v.Traduce("editor.aiTitle"), tema.TextoSM, ui.SemiNegrita, "text", v.Variante))
	campo := d.Peticion
	if campo == nil {
		campo = NuevaAreaPeticion(v)
	}
	// `<Icon name="ai" class="size-3.5" />` y apagado sin petición o mientras contesta.
	aplicar := ui.NuevoBoton(v.Traduce("editor.aiApply"), func() {
		if d.AlIA != nil {
			d.AlIA("")
		}
	}).Con(ui.Primario, ui.TallaSM).ConIcono(iconos.IA, 3.5*0.25*tema.Rem)
	aplicar.Cargando = d.IACargando
	aplicar.Inerte = d.apagado() || d.IACargando || strings.TrimSpace(campo.Texto()) == ""
	preajustes := make([]fyne.CanvasObject, len(clavesPreajuste))
	for i, p := range clavesPreajuste {
		b := NuevoBotonEditor(v.Traduce(p[1]), func() {
			if d.AlIA != nil {
				d.AlIA(p[0])
			}
		})
		// `bg-surface border-border rounded-sm border px-2.5 py-2 text-left text-xs`.
		b.MargenX, b.MargenY, b.Radio, b.Inerte = tema.Espacio(2.5), tema.Espacio(2), tema.RadioSM, d.apagado() || d.IACargando
		b.Estilo = func(v tema.Variante, b *BotonEditor) (color.NRGBA, color.NRGBA, color.NRGBA) {
			fondo := tema.Color("surface", v)
			if b.Encima() {
				fondo = tema.Color("bg-subtle", v)
			}
			tinta := tema.Color("text", v)
			if b.Inerte {
				tinta = conAlfa(tinta, 0.4) // `disabled:opacity-40`
			}
			return fondo, tema.Color("border", v), tinta
		}
		preajustes[i] = b
	}
	bloques := []ui.Bloque{
		{Obj: ui.PilaBloques(
			ui.Bloque{Obj: titulo, Margen: tema.Espacio(0.5)},
			bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.aiDescription"), tema.TextoXS, ui.Normal, "text-muted", v.Variante), 0),
		)},
		{Obj: ui.PilaBloques(ui.Bloque{Obj: campo, Margen: tema.Espacio(2)}, ui.Bloque{Obj: aplicar})},
		{Obj: ui.PilaBloques(
			ui.Bloque{Obj: versalEn(v.Traduce("editor.aiPresets"), "text-muted", v.Variante), Margen: tema.Espacio(1.5)},
			ui.Bloque{Obj: container.New(ui.Rejilla{Fijas: 2, Hueco: tema.Espacio(1.5)}, preajustes...)},
		)},
	}
	if d.IACargando {
		r := ui.NuevaRueda(ui.LadoRueda, "text-muted", v.Variante)
		r.Rotulo = v.Traduce("editor.aiProcessing")
		fila := container.NewCenter(container.New(ui.Fila{Hueco: tema.Espacio(2)}, r,
			ParrafoEn(v.Traduce("editor.aiProcessing"), tema.TextoXS, ui.Normal, "text-muted", v.Variante)))
		bloques = append(bloques, ui.Bloque{Obj: recuadro(v, "bg-subtle", "", tema.RadioSM,
			ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(3), Abj: tema.Espacio(3)}, fila)})
	}
	if d.IAError != "" {
		// `text-danger-text bg-danger-bg rounded-sm p-2`: la pareja de error de la suite.
		// El rojo de relleno sobre su velo al 10 % medía 4,42:1 en claro y 2,96 en oscuro
		// (web, PR #840).
		bloques = append(bloques, ui.Bloque{Obj: recuadro(v, "danger-bg", "", tema.RadioSM,
			ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(2), Abj: tema.Espacio(2)},
			ui.PilaBloques(bloqueLargo(ui.NuevoParrafo(d.IAError, tema.TextoXS, ui.Normal, "danger-text", v.Variante), 0)))})
	}
	if d.IAResultado != nil {
		bloques = append(bloques, ui.Bloque{Obj: tarjetaResultadoIA(v, d)})
	}
	return bloques
}

// tarjetaResultadoIA es la tarjeta de lo que hizo Sytue AI: `bg-bg-subtle border
// rounded-sm p-3 gap-2 text-xs`, el título con el enlace a los ajustes, la explicación
// en cursiva y una píldora por ajuste.
func tarjetaResultadoIA(v Vista, d Editor) fyne.CanvasObject {
	r := d.IAResultado
	titulo := container.New(ui.Fila{Hueco: tema.Espacio(1)},
		iconos.Trazo(iconos.IA, 12.25, "text", v.Variante).Objeto(),
		ParrafoEn(v.Traduce("editor.aiResultTitle"), tema.TextoXS, ui.Medio, "text", v.Variante))
	ver := NuevoEnlace(v.Traduce("editor.aiViewManual")+" →", func() {
		if d.AlPestana != nil {
			d.AlPestana(pestanaDeAjustes)
		}
	})
	// Hereda el `text-xs` de la tarjeta, con `hover:underline`.
	ver.Con(tema.TextoXS, ui.Normal)
	ver.Tinta, ver.SubrayadoEncima, ver.Tactil = "primary", true, true
	// `italic`, con la Figtree Italic de verdad (ui.Cursiva), la misma que carga la web
	// desde `@sytue/ui/styles.css`.
	explicacion := ui.NuevoParrafo("«"+r.Explicacion+"»", tema.Escalon{Tam: tema.TextoXS.Tam, Linea: 1.625 * tema.TextoXS.Tam}, ui.Cursiva, "text-muted", v.Variante)
	var pildoras []fyne.CanvasObject
	for i, valor := range [...]*float64{r.Ajustes.Exposicion, r.Ajustes.Contraste, r.Ajustes.Saturacion, r.Ajustes.Temperatura} {
		if valor == nil || *valor == 0 {
			continue
		}
		pildoras = append(pildoras, pildoraIA(v, v.Traduce(claveAjuste(Deslizadores[i]))+": "+conSigno(v.T.Locale(), *valor)))
	}
	if r.Recorte != nil {
		pildoras = append(pildoras, pildoraIA(v, v.Traduce("editor.crop")))
	}
	bloques := []ui.Bloque{
		{Obj: container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 1, Partir: true, SaltoFila: tema.Espacio(1)}, titulo, ver), Margen: tema.Espacio(2)},
		{Obj: explicacion, Alto: func(a float32) float32 { return ui.AltoParrafo(explicacion, a) }, Margen: tema.Espacio(2)},
	}
	if len(pildoras) > 0 {
		bloques = append(bloques, ui.Bloque{Obj: container.New(ui.Margen{Arr: tema.Espacio(1)}, enFlujo(tema.Espacio(1), pildoras...))})
	}
	return recuadro(v, "bg-subtle", "border", tema.RadioSM,
		ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(3), Abj: tema.Espacio(3)}, ui.PilaBloques(bloques...))
}

// conSigno es el «+0,5» / «-0,3» de las píldoras: el número como se escribe en ese idioma,
// con su signo delante también si es positivo.
func conSigno(l i18n.Locale, x float64) string {
	s := i18n.FormatNumber(l, x)
	if x > 0 {
		return "+" + s
	}
	return s
}

// pildoraIA es `bg-surface border-border rounded border px-1.5 py-0.5 text-[11px]`.
func pildoraIA(v Vista, texto string) fyne.CanvasObject {
	return recuadro(v, "surface", "border", tema.RadioSM,
		ui.Margen{Izq: tema.Espacio(1.5), Der: tema.Espacio(1.5), Arr: tema.Espacio(0.5), Abj: tema.Espacio(0.5)},
		ParrafoEn(texto, escalon11, ui.Normal, "text", v.Variante))
}

// ---- El reparto de la pantalla ----

// editorLayout: la cabecera con su filete, y debajo el lienzo sobre `bg-subtle` y el
// panel. Desde `md:` el panel va a la derecha con `w-80` y su filete a la izquierda; por
// debajo va DEBAJO, a todo el ancho y con el filete arriba, y el lienzo se queda con al
// menos el 40 % del alto de la ventana (`max-md:min-h-[40dvh]`).
//
// La barra de herramientas va a la izquierda del lienzo, o entre él y el panel en un teléfono.
type editorLayout struct {
	movil      bool
	panel      *container.Scroll
	encabezado fyne.CanvasObject
}

func (*editorLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (l *editorLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	alto := AltoCabeceraVisor()
	relleno := rellenoCabecera(l.movil)
	objs[1].Move(fyne.NewPos(relleno, RellenoVisorY))
	objs[1].Resize(fyne.NewSize(max(t.Width-2*relleno, 0), ui.SueloTactil(LadoMandoVisor)))
	objs[2].Move(fyne.NewPos(0, alto-tema.Borde))
	objs[2].Resize(fyne.NewSize(t.Width, tema.Borde))

	resto := max(t.Height-alto, 0)
	var lienzo, filete, panel, barra fyne.Position
	var tamLienzo, tamFilete, tamPanel, tamBarra fyne.Size
	if l.movil {
		// El panel mide lo que pide su contenido, pero cede hasta dejarle al lienzo su
		// 40 % de la ventana (`max-md:shrink max-md:min-h-0 overflow-y-auto`).
		pide := l.encabezado.MinSize().Height + l.panel.Content.MinSize().Height + tema.Borde
		altoPanel := min(pide, max(resto-0.4*t.Height, 0))
		altoLienzo := resto - altoPanel
		tamBarra = fyne.NewSize(t.Width, min(anchoBarra(), altoLienzo))
		barra = fyne.NewPos(0, alto+altoLienzo-tamBarra.Height)
		lienzo, tamLienzo = fyne.NewPos(0, alto), fyne.NewSize(t.Width, altoLienzo-tamBarra.Height)
		filete, tamFilete = fyne.NewPos(0, alto+altoLienzo), fyne.NewSize(t.Width, tema.Borde)
		panel, tamPanel = fyne.NewPos(0, alto+altoLienzo+tema.Borde), fyne.NewSize(t.Width, max(altoPanel-tema.Borde, 0))
	} else {
		ancho := max(t.Width-AnchoPanelEditor, 0)
		barra, tamBarra = fyne.NewPos(0, alto), fyne.NewSize(min(anchoBarra()+tema.Borde, ancho), resto)
		lienzo, tamLienzo = fyne.NewPos(tamBarra.Width, alto), fyne.NewSize(ancho-tamBarra.Width, resto)
		filete, tamFilete = fyne.NewPos(ancho, alto), fyne.NewSize(tema.Borde, resto)
		panel, tamPanel = fyne.NewPos(ancho+tema.Borde, alto), fyne.NewSize(AnchoPanelEditor-tema.Borde, resto)
	}
	for i, p := range [...]struct {
		pos fyne.Position
		tam fyne.Size
	}{{lienzo, tamLienzo}, {filete, tamFilete}, {panel, tamPanel}, {barra, tamBarra}, {lienzo, tamLienzo}} {
		objs[3+i].Move(p.pos)
		objs[3+i].Resize(p.tam)
	}
}
