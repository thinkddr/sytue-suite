// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// El editor de dibujo de Docus (`editor/dibujo/DibujoEditor.tsx`): un diálogo con la barra de
// herramientas, el lienzo y el panel de capas, objetos y propiedades. Todo se dibuja con
// punteros y también con el teclado: flechas para mover, «[» y «]» para recorrer, Intro para
// colocar la herramienta en el centro.

type editorDibujo struct {
	c      *editor.Contexto
	d      *estadoDibujo
	lienzo *lienzoDibujo
	panel  *panelDibujo
	pista  *ui.Parrafo
	dial   *ui.Dialogo
	// poner pone al día la barra: qué está inerte y qué herramienta está armada.
	poner []func()

	// aceptar es el rótulo del botón principal: «Insertar» o «Aplicar».
	aceptar string
	// alGuardar recibe la escena al aceptar.
	alGuardar func(*escena.Escena)
	// descargar deja un fichero en las descargas; nil, no se ofrece.
	descargar func(nombre string, datos []byte)
	// comentar manda un comentario anclado al dibujo; nil mientras no esté en el documento.
	comentar func(d destinoDibujo, cuerpo string, listo func(error))
}

// abrir enseña el editor sobre la ventana.
func (ed *editorDibujo) abrir(inicial *escena.Escena, ventana fyne.Canvas) {
	c := ed.c
	ed.d = nuevoEstadoDibujo(inicial, c.Traducir)
	ed.lienzo = nuevoLienzoDibujo(ed.d, c.Traducir("drawing.canvas"), ed.alDia)
	ed.panel = nuevoPanelDibujo(ed)
	cuerpo := ed.cuerpo(ventana)
	ed.alDia()

	var pie []fyne.CanvasObject
	if ed.descargar != nil {
		for _, ext := range []string{"svg", "pdf"} {
			pie = append(pie, ui.NuevoBoton(c.Traducir("drawing.export."+ext), func() { ed.exportar(ext) }).Con(ui.Secundario, ui.TallaSM))
		}
	}
	izquierda := len(pie)
	pie = append(pie,
		ui.NuevoBoton(c.Traducir("action.cancel"), ed.cancelar).Con(ui.Secundario, ui.TallaSM),
		ui.NuevoBoton(ed.aceptar, ed.guardar).Con(ui.Primario, ui.TallaSM))
	ed.dial = ui.NuevoDialogo(c.Traducir("drawing.edit"), cuerpo).
		Con(ui.DialogoXL, container.New(ui.PieAcciones{Izquierda: izquierda}, pie...))
	ed.dial.AlCerrar, ed.dial.RotuloCerrar = ed.cancelar, c.Traducir("ui.close")
	ed.dial.PieAncho = izquierda > 0
	ed.dial.Foco = ed.lienzo // las teclas son del dibujo, no del primer campo del panel
	ed.dial.Mostrar(ventana)
}

// hacer aplica antes lo que se estuviera escribiendo en un campo, y después la acción.
func (ed *editorDibujo) hacer(fn func()) {
	ed.panel.soltar()
	fn()
	ed.cambio()
}

// cambio repinta lo que depende de la sesión.
func (ed *editorDibujo) cambio() {
	ed.lienzo.Refresh()
	ed.alDia()
}

func (ed *editorDibujo) alDia() {
	for _, f := range ed.poner {
		f()
	}
	ed.panel.alDia()
	if ed.dial != nil {
		ed.dial.Cuerpo.Refresh() // el lienzo o el panel pueden pedir otro alto
		ed.dial.Recolocar()
	}
}

// ---- el pie ----

func (ed *editorDibujo) guardar() {
	ed.panel.soltar()
	ed.dial.Cerrar()
	ed.alGuardar(ed.d.presente)
}

// cancelar pregunta si hay cambios: Escape o un clic fuera no deben tirar un dibujo.
func (ed *editorDibujo) cancelar() {
	ed.panel.soltar()
	if len(ed.d.pasado) == 0 {
		ed.dial.Cerrar()
		return
	}
	c := ed.c
	ventana := fyne.CurrentApp().Driver().CanvasForObject(ed.lienzo)
	texto := ui.NuevoParrafo(c.Traducir("drawing.discard.message"), tema.TextoSM, ui.Normal, "text", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	var pregunta *ui.Dialogo
	pregunta = ui.Confirmacion(c.Traducir("drawing.discard.title"), c.Traducir("action.cancel"), c.Traducir("ai.result.discard"), true, texto, nil, func() {
		pregunta.Cerrar()
		ed.dial.Cerrar()
	})
	pregunta.RotuloCerrar = c.Traducir("ui.close")
	pregunta.Mostrar(ventana)
}

// exportar es `exportar` de `dibujo.ts`: el SVG suelto a su tamaño, o el PDF con los trazos.
func (ed *editorDibujo) exportar(ext string) {
	ed.panel.soltar()
	e := ed.d.presente
	datos := []byte(escena.SVG(e, escena.Opciones{}))
	if ext == "pdf" {
		datos = escena.PDF(e)
	}
	ed.descargar(rico.NombreDibujo(e.Titulo, ext), datos)
}

// ---- la barra ----

// herramientaBarra es una de las que se arman.
type herramientaBarra struct {
	h     herramienta
	icono iconos.Ed
	clave string
}

var herramientasBarra = []herramientaBarra{
	{herrSeleccionar, iconos.EdPointer, "drawing.tool.select"},
	{"rect", iconos.EdRect, clavesTipo["rect"]},
	{"ellipse", iconos.EdElipse, clavesTipo["ellipse"]},
	{"triangle", iconos.EdTriangulo, clavesTipo["triangle"]},
	{"diamond", iconos.EdRombo, clavesTipo["diamond"]},
	{"pentagon", iconos.EdPentagono, clavesTipo["pentagon"]},
	{"hexagon", iconos.EdHexagono, clavesTipo["hexagon"]},
	{"star", iconos.EdEstrella, clavesTipo["star"]},
	{"cylinder", iconos.EdCilindro, clavesTipo["cylinder"]},
	{"callout", iconos.EdBocadillo, clavesTipo["callout"]},
	{herrLinea, iconos.EdLinea, clavesTipo[herrLinea]},
	{herrFlecha, iconos.EdFlecha, clavesTipo[herrFlecha]},
	{herrTexto, iconos.EdCajaTexto, clavesTipo[herrTexto]},
	{herrLapiz, iconos.EdDraw, "drawing.tool.pencil"},
	{herrBorrador, iconos.EdEraser, "drawing.tool.eraser"},
}

// barra es la de herramientas: parte en las líneas que hagan falta.
func (ed *editorDibujo) barra() fyne.CanvasObject {
	d := ed.d
	icono := func(i iconos.Ed, clave string, fn func(), estado func(*editor.BotonCinta)) fyne.CanvasObject {
		b := editor.NuevoBotonCinta(i, ed.c.Traducir(clave), func() { ed.hacer(fn) })
		b.LadoMin = tema.Espacio(8)
		ed.poner = append(ed.poner, func() { estado(b); b.Refresh() })
		return ui.NuevaPista(b.Rotulo, b)
	}
	texto := func(clave string, fn func(), inerte func() bool) fyne.CanvasObject {
		b := editor.NuevoBotonPequeno(ed.c.Traducir(clave), func() { ed.hacer(fn) })
		b.SinBorde, b.Alto = true, ui.SueloTactil(tema.Espacio(8))
		ed.poner = append(ed.poner, func() { b.Inerte = inerte(); b.Refresh() })
		return b
	}
	elegidos := func(minimo int) func() bool { return func() bool { return len(d.seleccion()) < minimo } }
	raya := func() fyne.CanvasObject {
		r := canvas.NewRectangle(tema.Color("border", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
		r.SetMinSize(fyne.NewSize(tema.Borde, tema.Espacio(5)))
		return container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1)}, r)
	}

	piezas := make([]fyne.CanvasObject, 0, 16+len(herramientasBarra))
	piezas = append(piezas,
		icono(iconos.EdDeshacer, "action.undo", d.deshacer, func(b *editor.BotonCinta) { b.Inerte = len(d.pasado) == 0 }),
		icono(iconos.EdRehacer, "action.redo", d.rehacer, func(b *editor.BotonCinta) { b.Inerte = len(d.futuro) == 0 }),
		raya(),
	)
	for _, x := range herramientasBarra {
		piezas = append(piezas, icono(x.icono, x.clave, func() { d.herr = x.h }, func(b *editor.BotonCinta) { b.Activo = d.herr == x.h }))
	}
	mas := editor.NuevoBotonGaleria(ed.c, iconos.EdChevronAbajo, "slides.shape.more", editor.GaleriaFormas{AlElegir: func(id string) {
		ed.hacer(func() {
			switch id {
			case "line":
				d.herr = herrLinea
			case "arrow":
				d.herr = herrFlecha
			default:
				d.herr = herramienta(id)
			}
		})
	}})
	mas.LadoMin = tema.Espacio(8)
	ed.poner = append(ed.poner, func() {
		mas.Activo = escena.DeCatalogo(string(d.herr))
		mas.Refresh()
	})
	sinElegir := elegidos(1)
	piezas = append(piezas, ui.NuevaPista(mas.Rotulo, mas), raya(),
		icono(iconos.EdConRecto, "drawing.connect", d.conectar, func(b *editor.BotonCinta) { b.Inerte = len(d.seleccion()) != 2 }),
		texto("slides.group", d.agrupar, elegidos(2)),
		texto("slides.ungroup", d.desagrupar, func() bool {
			v, uno := d.unico()
			return !uno || v.Nodo.Tipo != escena.Grupo
		}),
		raya(),
		ed.menuBarra("group.arrange", 32, sinElegir, []opcionBarra{
			{"slides.order.front", func() { d.ordenar(escena.AlFrente) }},
			{"slides.order.forward", func() { d.ordenar(escena.Adelante) }},
			{"slides.order.backward", func() { d.ordenar(escena.Atras) }},
			{"slides.order.back", func() { d.ordenar(escena.AlFondo) }},
		}),
		ed.menuBarra("slides.arrange.align", 32, sinElegir, []opcionBarra{
			{"align.left", func() { d.alinear(escena.Izquierda) }},
			{"align.hcenter", func() { d.alinear(escena.CentroH) }},
			{"align.right", func() { d.alinear(escena.Derecha) }},
			{"align.top", func() { d.alinear(escena.Arriba) }},
			{"align.vmiddle", func() { d.alinear(escena.CentroV) }},
			{"align.bottom", func() { d.alinear(escena.Abajo) }},
		}),
		ed.menuBarra("slides.arrange.distribute", 36, elegidos(3), []opcionBarra{
			{"slides.distribute.h", func() { d.distribuir(false) }},
			{"slides.distribute.v", func() { d.distribuir(true) }},
		}),
		ed.menuBarra("drawing.diagram", 36, func() bool { return false }, ed.diagramas()),
		icono(iconos.EdPapelera, "action.removeItem", d.borrar, func(b *editor.BotonCinta) { b.Inerte = sinElegir() }),
	)
	return container.New(ui.Flujo{Hueco: tema.Espacio(0.5)}, piezas...)
}

func (ed *editorDibujo) diagramas() []opcionBarra {
	out := make([]opcionBarra, len(escena.Diagramas))
	for i, tipo := range escena.Diagramas {
		out[i] = opcionBarra{"drawing.diagram." + tipo, func() { ed.d.diagrama(tipo) }}
	}
	return out
}

type opcionBarra struct {
	clave string
	fn    func()
}

// menuBarra es un `<select>` de acciones: siempre enseña su nombre, y elegir hace algo en vez
// de quedarse puesto. `ancho` es su `w-*`.
func (ed *editorDibujo) menuBarra(clave string, ancho float32, inerte func() bool, opciones []opcionBarra) fyne.CanvasObject {
	rotulo := ed.c.Traducir(clave)
	lista := append(make([]editor.Opcion, 0, 1+len(opciones)), editor.Opcion{Rotulo: rotulo})
	for _, o := range opciones {
		lista = append(lista, editor.Opcion{Valor: o.clave, Rotulo: ed.c.Traducir(o.clave)})
	}
	var s *editor.SelectorCinta
	s = editor.NuevoSelectorCinta(rotulo, tema.Espacio(ancho), lista, "", func(v string) {
		s.Valor = ""
		for _, o := range opciones {
			if o.clave == v {
				ed.hacer(o.fn)
			}
		}
	})
	s.Alto = tema.Espacio(6)
	ed.poner = append(ed.poner, func() { s.Inerte = inerte(); s.Refresh() })
	return s
}

// ---- el cuerpo ----

// AnchoPanelDibujo es el `w-72` del panel lateral.
var AnchoPanelDibujo = tema.Espacio(72)

// cuerpo reparte la barra, el lienzo y el panel. En el teléfono va todo en una columna que se
// desplaza con la hoja; si no, el lienzo y el panel se desplazan cada uno por su lado.
func (ed *editorDibujo) cuerpo(ventana fyne.Canvas) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ed.pista = ui.NuevoParrafo("", tema.TextoXS, ui.Normal, "text-muted", v)
	ed.poner = append(ed.poner, func() {
		clave := "drawing.canvasHint"
		switch {
		case ed.d.herr == herrLapiz || ed.d.herr == herrBorrador:
			clave = "drawing.penHint"
		case ed.d.herr != herrSeleccionar:
			clave = "drawing.drawHint"
		}
		ed.pista.Texto = ed.c.Traducir(clave)
		ed.pista.Refresh()
	})
	fondo := canvas.NewRectangle(tema.Color("bg-subtle", v))
	fondo.CornerRadius = tema.RadioMD
	zona := container.New(zonaDibujo{}, ed.pista, ed.lienzo)
	l := &repartoDibujo{hoja: ventana.Size().Width < ui.Estrecho, ventana: ventana}
	raya := canvas.NewRectangle(tema.Color("border", v))
	if l.hoja {
		return container.New(l, ed.barra(), raya, fondo, zona, ed.panel.todo)
	}
	return container.New(l, ed.barra(), raya, fondo, desplazaFluido(zona), desplazaFluido(ed.panel.todo))
}

// desplazaFluido es un desplazamiento vertical cuyo contenido mide lo que pida AL ANCHO que
// tenga: el lienzo guarda su proporción y los textos parten.
func desplazaFluido(o fyne.CanvasObject) *container.ThemeOverride {
	s := container.NewVScroll(container.New(&altoAlAncho{}, o))
	return container.NewThemeOverride(s, tema.SinSombras{})
}

type altoAlAncho struct{ ancho float32 }

func (a *altoAlAncho) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, ui.AltoA(objs[0], a.ancho))
}

func (a *altoAlAncho) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	a.ancho = t.Width
	objs[0].Move(fyne.Position{})
	objs[0].Resize(fyne.NewSize(t.Width, max(t.Height, ui.AltoA(objs[0], t.Width))))
}

// repartoDibujo coloca la barra, su raya, el fondo del lienzo, el lienzo y el panel.
type repartoDibujo struct {
	hoja    bool
	ventana fyne.Canvas
}

// alto es el `h-[min(68dvh,720px)] min-h-[360px]` del cuerpo.
func (l *repartoDibujo) alto() float32 {
	return max(360, min(720, l.ventana.Size().Height*0.68))
}

func (l *repartoDibujo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, l.AltoCon(objs, 0))
}

func (l *repartoDibujo) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	if !l.hoja {
		return l.alto()
	}
	barra := ui.AltoA(objs[0], ancho) + tema.Espacio(2) + tema.Borde + tema.Espacio(2)
	return barra + ui.AltoA(objs[3], ancho) + tema.Espacio(3) + ui.AltoA(objs[4], ancho)
}

func (l *repartoDibujo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	poner := func(o fyne.CanvasObject, x, y, w, h float32) {
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(w, max(h, 0)))
	}
	y := ui.AltoA(objs[0], t.Width)
	poner(objs[0], 0, 0, t.Width, y)
	y += tema.Espacio(2)
	poner(objs[1], 0, y, t.Width, tema.Borde)
	y += tema.Borde + tema.Espacio(2)
	if l.hoja {
		h := ui.AltoA(objs[3], t.Width)
		poner(objs[2], 0, y, t.Width, h)
		poner(objs[3], 0, y, t.Width, h)
		y += h + tema.Espacio(3)
		poner(objs[4], 0, y, t.Width, t.Height-y)
		return
	}
	w := t.Width - AnchoPanelDibujo - tema.Espacio(3)
	poner(objs[2], 0, y, w, t.Height-y)
	poner(objs[3], 0, y, w, t.Height-y)
	poner(objs[4], w+tema.Espacio(3), y, AnchoPanelDibujo, t.Height-y)
}

// zonaDibujo es la pista y debajo el lienzo, centrado y sin pasar de su ancho máximo.
type zonaDibujo struct{}

func (zonaDibujo) lienzo(ancho float32) float32 {
	return max(1, min(ancho-2*tema.Espacio(2), AnchoMaxLienzoDibujo))
}

func (zonaDibujo) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (z zonaDibujo) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	m := tema.Espacio(2)
	return 2*m + ui.AltoA(objs[0], ancho-2*m) + tema.Espacio(1) + ui.AltoA(objs[1], z.lienzo(ancho))
}

func (z zonaDibujo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := tema.Espacio(2)
	pista := ui.AltoA(objs[0], t.Width-2*m)
	objs[0].Move(fyne.NewPos(m, m))
	objs[0].Resize(fyne.NewSize(t.Width-2*m, pista))
	w := z.lienzo(t.Width)
	objs[1].Move(fyne.NewPos((t.Width-w)/2, m+pista+tema.Espacio(1)))
	objs[1].Resize(fyne.NewSize(w, ui.AltoA(objs[1], w)))
}

// ---- abrirlo desde el documento (`DibujoHost.tsx`) ----

// Medidas de un dibujo nuevo: 16:10, cabe a lo ancho del folio.
const anchoDibujoNuevo, altoDibujoNuevo = 640, 400

// AbrirDibujo abre el editor con el dibujo de junto al cursor o, si no hay, con uno nuevo que
// se insertará en él.
func (f *Folio) AbrirDibujo() { f.abrirDibujo(f.figuraActiva(rico.ClaseDibujo)) }

// abrirDibujo devuelve el editor abierto, o nil si ese dibujo no se puede editar aquí.
func (f *Folio) abrirDibujo(il *rico.Ilustracion) *editorDibujo {
	c := f.ctx
	ventana := fyne.CurrentApp().Driver().CanvasForObject(f)
	if !f.editable() || c == nil || ventana == nil {
		return nil
	}
	ed := &editorDibujo{c: c, descargar: f.GuardarFichero}
	if il == nil {
		e := escena.Vacia(anchoDibujoNuevo, altoDibujoNuevo, c.Traducir("drawing.layer.default", i18n.Vars{"n": 1}))
		id := nuevoIDDibujo(e)
		ed.aceptar = c.Traducir("action.insert")
		ed.alGuardar = func(e *escena.Escena) { f.guardarDibujo(id, e, true) }
		ed.abrir(e, ventana)
		return ed
	}
	// Un dibujo de una versión más nueva no se abre: guardarlo borraría lo que este editor no
	// entiende. Se sigue viendo, pero no se edita.
	e := escenaLeida(il.Atomico.Escena)
	if e == nil {
		return nil
	}
	// Los de antes de los comentarios no tienen identificador: se les da al abrirlos.
	if f.doc.IdentificarDibujo(il, nuevoIDDibujo(e)) {
		f.cambiado()
	}
	id := il.Atomico.ID
	ed.aceptar = c.Traducir("action.apply")
	ed.alGuardar = func(e *escena.Escena) { f.guardarDibujo(id, e, false) }
	if f.ComentarDibujo != nil {
		ed.comentar = func(d destinoDibujo, cuerpo string, listo func(error)) { f.ComentarDibujo(id, d, cuerpo, listo) }
	}
	ed.abrir(e, ventana)
	return ed
}

// dibujoEn es el dibujo que hay en ese punto de la página, o nil.
func (f *Folio) dibujoEn(pos fyne.Position) *rico.Ilustracion {
	z := f.escala()
	ox, oy := f.pag.origen()
	x, y := (pos.X-ox)/z, (pos.Y-oy)/z
	for _, c := range f.cajas {
		il := c.b.Ilustracion
		if il == nil || il.Clase() != rico.ClaseDibujo {
			continue
		}
		if w, h := medidaFigura(il, c.ancho); x >= c.izq && x < c.izq+w && y >= c.y && y < c.y+h {
			return il
		}
	}
	return nil
}

func nuevoIDDibujo(e *escena.Escena) string { return "dib-" + escena.NuevoID(e, "") }

// guardarDibujo hornea la escena en su figura, que se busca por su identificador: mientras se
// dibujaba, otra persona ha podido mover el dibujo o cambiar lo que lo rodea. Si lo han
// borrado, se inserta de nuevo en el cursor antes que perder el trabajo.
func (f *Folio) guardarDibujo(id string, e *escena.Escena, nuevo bool) {
	if !f.editable() {
		return
	}
	d := rico.Dibujo{ID: id, Escena: e, Etiqueta: f.ctx.Traducir("drawing.title"), Respaldo: respaldoPNG(e)}
	if il := rico.DibujoPorID(f.bloques, id); il != nil && !nuevo {
		f.antesDeCambiar(false)
		if f.doc.HornearDibujo(il, d) {
			f.reestructurado()
		}
	} else {
		f.antesDeCambiar(false)
		f.borrarSeleccion()
		if l, ok := f.doc.InsertarHTML(f.doc.Bloques(), f.cur.b, f.cur.p, d.HTML()+"<p><br></p>"); ok {
			f.irA(l, 0)
		}
		f.reestructurado()
	}
	f.enfocar()
}
