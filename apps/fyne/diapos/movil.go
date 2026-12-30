// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"cmp"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

var (
	_ editor.ProveedorMovil  = (*Editor)(nil)
	_ editor.LienzoConFichas = (*Editor)(nil)
	_ editor.LienzoConVista  = (*Editor)(nil)
)

// BotonesDockMovil aporta formato rápido, alineación, caja de texto, formato del objeto,
// nueva diapositiva y notas para el dock móvil de Diapos (paridad con `MobileFormatDock.tsx`; «Presentar» vive
// en la cabecera superior de 52 px).
func (e *Editor) BotonesDockMovil(c *editor.Contexto) []fyne.CanvasObject {
	f := e.Formato()
	ro := c.SoloLectura
	caja := editor.NuevoBotonCinta(iconos.EdCajaTexto, c.Traducir("slides.textBox"), e.NuevaCajaTexto)
	caja.Inerte = ro
	nueva := editor.NuevoBotonCinta(iconos.EdDiapoNueva, c.Traducir("slides.new"), e.NuevaDiapositiva)
	nueva.Inerte = ro
	objeto := editor.NuevoBotonCinta(iconos.EdObjeto, c.Traducir("slides.object.format"), func() { e.alternarAbajo(abajoObjeto) })
	objeto.Activo, objeto.Inerte = e.abajo == abajoObjeto, ro
	notas := editor.NuevoBotonCinta(iconos.EdComentario, c.Traducir("slides.notes"), e.AlternarNotas)
	notas.Activo = e.abajo == abajoNotas
	return []fyne.CanvasObject{
		c.Boton(iconos.EdNegrita, "format.bold", f.Negrita, editor.Negrita),
		c.Boton(iconos.EdCursiva, "format.italic", f.Cursiva, editor.Cursiva),
		c.Boton(iconos.EdSubrayado, "format.underline", f.Subrayado, editor.Subrayado),
		editor.Divisor(),
		c.Boton(iconos.EdAlinearIzq, "align.left", f.Alineacion == editor.Izquierda, editor.AlinearIzq),
		c.Boton(iconos.EdAlinearCentro, "align.center", f.Alineacion == editor.Centro, editor.AlinearCen),
		c.Boton(iconos.EdAlinearDer, "align.right", f.Alineacion == editor.Derecha, editor.AlinearDer),
		editor.Divisor(),
		caja,
		objeto,
		nueva,
		notas,
	}
}

// PanelContextoMovil es la pestaña «Diapositiva» de la hoja Formato en Diapos móvil: el
// formato del objeto, copiarlo, la imagen de fondo, las herramientas de la tabla del cursor,
// disposición, fondo (muestras envolventes), tema, transición, notas y ocultar diapositiva.
func (e *Editor) PanelContextoMovil(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
	ro := c.SoloLectura
	diapo := e.m.Diapos[e.activa]

	disenos := e.m.Disenos(e.t)
	dispBtns := make([]fyne.CanvasObject, 0, len(disenos))
	for _, d := range disenos {
		id := d.ID
		b := editor.NuevoBotonFichaMovil(iconos.EdNinguno, cmp.Or(d.Nombre, id), diapo.Diseno == id, func() {
			e.AplicarDisposicion(id)
			cerrar()
		})
		b.Inerte = ro
		dispBtns = append(dispBtns, b)
	}

	fondos := make([]fyne.CanvasObject, 0, len(paletaFondo))
	for _, hex := range paletaFondo {
		h := hex
		rot := c.Traducir("palette.color", i18n.Vars{"hex": h})
		if h == "transparent" {
			rot = c.Traducir("palette.none")
		}
		activo := (h == "transparent" && diapo.Fondo == "") || diapo.Fondo == h
		m := editor.NuevaMuestraColorMovil(h, rot, activo, func() {
			e.cambiar(func() { e.m.PonerFondo(e.activa, h) }, true)
		})
		m.Inerte = ro
		fondos = append(fondos, m)
	}

	opciones := e.opcionesTema()
	temas := make([]fyne.CanvasObject, 0, len(opciones))
	for _, o := range opciones {
		id := o.Valor
		b := editor.NuevoBotonFichaMovil(iconos.EdNinguno, o.Rotulo, e.m.Tema == id, func() {
			if id == valorPersonalizar { // su panel está debajo de esta hoja
				cerrar()
			}
			e.ElegirTema(id)
		})
		b.Inerte = ro
		temas = append(temas, b)
	}

	trans := make([]fyne.CanvasObject, 0, len(transiciones))
	for _, tr := range transiciones {
		id := tr.ID
		actual := diapo.Transicion
		if actual == "" {
			actual = "none"
		}
		b := editor.NuevoBotonFichaMovil(iconos.EdNinguno, c.Traducir(tr.Clave), actual == id, func() {
			e.cambiar(func() { e.m.PonerTransicion(e.activa, id) }, true)
		})
		b.Inerte = ro
		trans = append(trans, b)
	}

	ocultaAct := diapo.Oculta != nil && *diapo.Oculta
	oculta := editor.NuevoBotonFichaMovil(iconos.EdEyeOff, c.Traducir("slides.hideSlide"), ocultaAct, func() {
		e.AlternarOculta(e.activa)
	})
	oculta.Inerte = ro

	ladoMuestra := max(ui.SueloTactil(tema.Espacio(9)), editor.LadoBotonMovil)
	bloques := []fyne.CanvasObject{editor.RejillaMovil(2, e.fichasDeObjeto(c, cerrar)...)}
	if f := e.Folio(); f != nil && f.Formato().EnTabla {
		bloques = append(bloques, editor.SeccionHojaMovil(c.Traducir("insert.table")),
			editor.RejillaMovil(2, f.FichasDeTabla(c, true, cerrar)...))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, append(bloques,
		editor.SeccionHojaMovil(c.Traducir("slides.layout")),
		editor.RejillaMovil(3, dispBtns...),
		editor.SeccionHojaMovil(c.Traducir("slides.background")),
		editor.RejillaMovilAuto(ladoMuestra, fondos...),
		editor.SeccionHojaMovil(c.Traducir("slides.theme")),
		editor.RejillaMovil(2, temas...),
		editor.SeccionHojaMovil(c.Traducir("slides.transition")),
		editor.RejillaMovil(2, trans...),
		editor.RejillaMovil(2,
			editor.NuevoBotonFichaMovil(iconos.EdComentario, c.Traducir("slides.notes"), e.abajo == abajoNotas, func() {
				e.AlternarNotas()
				cerrar()
			}),
			oculta,
			editor.NuevoBotonFichaMovil(iconos.EdCandado, c.Traducir("slides.protect"), e.abajo == abajoProteger, func() {
				cerrar()
				e.alternarAbajo(abajoProteger)
			}),
		),
	)...)
}

// FichasMovil es [editor.LienzoConFichas]: los efectos del texto de la caja en la que se escribe
// y, en «Más», la vista de esquema.
func (e *Editor) FichasMovil(pestana string, cerrar func()) []fyne.CanvasObject {
	switch pestana {
	case "texto":
		return []fyne.CanvasObject{docus.FichaEfectos(e.ctx, e.Folio(), cerrar)}
	case "mas":
		return []fyne.CanvasObject{editor.NuevoBotonFichaMovil(iconos.EdEsquema, e.t("slides.outline.view"), e.esquema,
			func() { cerrar(); e.AlternarEsquema() })}
	}
	return nil
}

// fichasDeObjeto son el formato del objeto elegido, copiarlo y la imagen de fondo.
func (e *Editor) fichasDeObjeto(c *editor.Contexto, cerrar func()) []fyne.CanvasObject {
	ficha := func(ic iconos.Ed, clave string, activa, inerte bool, f func()) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), activa, func() { cerrar(); f() })
		b.Inerte = c.SoloLectura || inerte
		return b
	}
	pincel := "format.painter"
	if e.pincel != nil {
		pincel = "slides.painter.on"
	}
	fichas := []fyne.CanvasObject{
		ficha(iconos.EdObjeto, "slides.object.format", e.abajo == abajoObjeto, false, func() { e.alternarAbajo(abajoObjeto) }),
		ficha(iconos.EdBrocha, pincel, e.pincel != nil, false, func() { c.Mandar(editor.CopiarFormato, "") }),
		ficha(iconos.EdCambiarImagen, "slides.bgImage", false, e.ElegirImagen == nil, func() { e.elegirImagen(e.ponerImagenFondo) }),
	}
	if e.medioElegido() != nil {
		fichas = append(fichas, ficha(iconos.EdLeyenda, "slides.subs", e.abajo == abajoSubtitulos, false,
			func() { e.alternarAbajo(abajoSubtitulos) }))
	}
	if e.m.Diapos[e.activa].ImagenFondo != "" {
		fichas = append(fichas, ficha(iconos.EdCerrar, "slides.bgImage.remove", false, false, func() { e.ponerImagenFondo("") }))
	}
	return fichas
}

// PanelInsertarMovil es la cuadrícula táctil de inserción en Diapos móvil (paridad con
// `MobileInspectorSheet.tsx`: seis acciones principales, las ocho formas básicas y los
// cuatro diagramas SmartArt).
func (e *Editor) PanelInsertarMovil(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
	ro := c.SoloLectura
	ficha := func(ic iconos.Ed, clave string, fn func()) *editor.BotonFichaMovil {
		b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), false, func() {
			fn()
			cerrar()
		})
		b.Inerte = ro
		return b
	}
	img := ficha(iconos.EdImagen, "insert.image", e.pedirImagen)
	img.Inerte = ro || e.ElegirImagen == nil

	// Pregunta el nombre: la hoja se cierra antes, para que el diálogo no quede debajo.
	seccion := editor.NuevoBotonFichaMovil(iconos.EdSeccionDiapos, c.Traducir("slides.section.add"), false, func() {
		cerrar()
		e.NombrarSeccion(e.activa)
	})
	seccion.Inerte = ro || e.patron
	reutil := editor.NuevoBotonFichaMovil(iconos.EdReutilizar, c.Traducir("slides.reuse"), false, func() {
		cerrar()
		e.ReutilizarDiapositivas()
	})
	reutil.Inerte = ro || e.patron

	// Tiene su cuadro, que se abre donde estaba la hoja.
	ecuacion := editor.NuevoBotonFichaMovil(iconos.EdEcuacion, c.Traducir("insert.equation"), false, func() {
		cerrar()
		e.Ecuacion()
	})
	ecuacion.Inerte = ro

	formas := editor.GaleriaFormas{Movil: true, Inerte: ro, AlElegir: func(id string) {
		e.NuevaForma(id)
		cerrar()
	}}

	smarts := make([]fyne.CanvasObject, 0, len(disposicionesSmartUI))
	for _, sm := range disposicionesSmartUI {
		id := sm.ID
		smarts = append(smarts, ficha(sm.Icono, sm.Clave, func() { e.NuevoDiagrama(id) }))
	}

	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		editor.RejillaMovil(2,
			ficha(iconos.EdDiapoNueva, "slides.new", e.NuevaDiapositiva),
			ficha(iconos.EdCopiar, "slides.duplicate", e.Duplicar),
			reutil,
			seccion,
			ficha(iconos.EdCajaTexto, "slides.textBox", e.NuevaCajaTexto),
			img,
			ficha(iconos.EdGrafico, "data.chart.insert", e.NuevoGrafico),
			ecuacion,
			ficha(iconos.EdComentarioNuevo, "insert.comment", func() { c.AbrirPanel(editor.PanelComentarios) }),
		),
		formas.Pintar(c),
		editor.SeccionHojaMovil(c.Traducir("slides.box.smartart")),
		editor.RejillaMovil(2, smarts...),
	)
}
