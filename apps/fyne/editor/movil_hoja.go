// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office"
)

// AbrirHojaFormato despliega la hoja inferior inspectora de formato con tres pestañas
// (Texto · Párrafo/Alineación · Diseño/Celda/Diapositiva) sobre `ui.Flotante.MostrarEnHoja`.
func (d *DockMovil) AbrirHojaFormato() {
	d.abrirHoja("formato", func(cerrar func()) fyne.CanvasObject {
		c := d.ctx
		segunda := "group.paragraph"
		tercera := "ribbon.tab.layout"
		switch c.Tipo {
		case Hoja:
			segunda = "group.alignment"
			tercera = "mobile.cell"
		case Presentacion:
			tercera = "group.slide"
		case Documento:
		}
		pestana := 0
		var cuerpo *container.Scroll
		construir := func() fyne.CanvasObject {
			switch pestana {
			case 0:
				return d.pestanaTextoMovil()
			case 1:
				return d.pestanaParrafoMovil()
			default:
				if prov, ok := c.Lienzo.(ProveedorMovil); ok {
					if p := prov.PanelContextoMovil(c, cerrar); p != nil {
						return p
					}
				}
				return d.pestanaContextoGenerica(cerrar)
			}
		}
		cuerpo = container.NewVScroll(construir())
		seg := ui.NuevoSegmentado(c.Traducir("mobile.format"), []string{
			c.Traducir("mobile.text"),
			c.Traducir(segunda),
			c.Traducir(tercera),
		}, func(i int) {
			pestana = i
			cuerpo.Content = construir()
			cuerpo.Refresh()
		})
		seg.Talla = ui.SegmentoMD
		seg.Rejilla = 3
		return d.envolverHoja(seg, cuerpo, cerrar)
	})
}

// AbrirHojaInsertar despliega la hoja inferior táctil de inserción de objetos.
func (d *DockMovil) AbrirHojaInsertar() {
	d.abrirHoja("insertar", func(cerrar func()) fyne.CanvasObject {
		c := d.ctx
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		titulo := ui.NuevoParrafo(c.Traducir("ribbon.tab.insert"), tema.TextoBase, ui.SemiNegrita, "text", v)
		var contenido fyne.CanvasObject
		if prov, ok := c.Lienzo.(ProveedorMovil); ok {
			contenido = prov.PanelInsertarMovil(c, cerrar)
		}
		if contenido == nil {
			contenido = d.insertarGenerico(cerrar)
		}
		return d.envolverHoja(titulo, container.NewVScroll(contenido), cerrar)
	})
}

// AbrirHojaMas despliega la hoja «Más opciones» (estado, zoom, vista móvil / lectura,
// paneles laterales, compartir y exportación).
func (d *DockMovil) AbrirHojaMas() {
	d.abrirHoja("mas", func(cerrar func()) fyne.CanvasObject {
		c := d.ctx
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		titulo := ui.NuevoParrafo(c.Traducir("mobile.more"), tema.TextoBase, ui.SemiNegrita, "text", v)
		return d.envolverHoja(titulo, container.NewVScroll(d.cuerpoMasMovil(cerrar)), cerrar)
	})
}

func (d *DockMovil) abrirHoja(clave string, construir func(cerrar func()) fyne.CanvasObject) {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(d)
	if lienzo == nil {
		return
	}
	d.hojaAbierta = clave
	d.Reconstruir()
	var fl *ui.Flotante
	cerrar := func() {
		if fl != nil {
			fl.Hide()
		}
	}
	panel := construir(cerrar)
	fl = ui.NuevoFlotante(panel, lienzo)
	fl.AlCerrar(func() {
		d.hojaAbierta = ""
		d.Reconstruir()
	})
	fl.MostrarEnHoja(func(tam fyne.Size) (fyne.Position, fyne.Size) {
		alto := min(tam.Height*0.64, max(tam.Height*0.52, 340))
		return fyne.NewPos(0, tam.Height-alto), fyne.NewSize(tam.Width, alto)
	})
}

// envolverHoja arma el contenedor de hoja inferior con asa `36 × 4 dp`, cabecera y cierre.
func (d *DockMovil) envolverHoja(cabecera, cuerpo fyne.CanvasObject, cerrar func()) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := canvas.NewRectangle(tema.Color("surface", v))
	fondo.CornerRadius = tema.RadioXL
	filete := canvas.NewRectangle(tema.Color("border", v))
	asa := canvas.NewRectangle(tema.Color("border-strong", v))
	asa.CornerRadius = 2

	btnCerrar := NuevoBotonCinta(iconos.EdCerrar, d.ctx.Traducir("rail.close"), cerrar)
	return container.New(&layoutHojaMovil{
		fondo:    fondo,
		filete:   filete,
		asa:      asa,
		cabecera: cabecera,
		cerrar:   btnCerrar,
		cuerpo:   cuerpo,
	}, fondo, filete, asa, cabecera, btnCerrar, cuerpo)
}

type layoutHojaMovil struct {
	fondo, filete, asa       *canvas.Rectangle
	cabecera, cerrar, cuerpo fyne.CanvasObject
}

func (l *layoutHojaMovil) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(280, 260) }

func (l *layoutHojaMovil) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	l.fondo.Move(fyne.NewPos(0, 0))
	l.fondo.Resize(t)

	// Asa superior centrada (36 × 4 dp)
	asaW, asaH := float32(36), float32(4)
	l.asa.Move(fyne.NewPos((t.Width-asaW)/2, tema.Espacio(2)))
	l.asa.Resize(fyne.NewSize(asaW, asaH))

	pad := tema.Espacio(3)
	yCab := tema.Espacio(2) + asaH + tema.Espacio(2)
	ladoCerrar := ui.SueloTactil(LadoBotonCinta)
	cabH := max(l.cabecera.MinSize().Height, ladoCerrar)

	l.cerrar.Move(fyne.NewPos(t.Width-pad-ladoCerrar, yCab+(cabH-ladoCerrar)/2))
	l.cerrar.Resize(fyne.NewSize(ladoCerrar, ladoCerrar))

	cabW := max(t.Width-2*pad-ladoCerrar-tema.Espacio(2), 0)
	l.cabecera.Move(fyne.NewPos(pad, yCab+(cabH-l.cabecera.MinSize().Height)/2))
	l.cabecera.Resize(fyne.NewSize(cabW, l.cabecera.MinSize().Height))

	yFil := yCab + cabH + tema.Espacio(2)
	l.filete.Move(fyne.NewPos(0, yFil))
	l.filete.Resize(fyne.NewSize(t.Width, tema.Borde))

	yCuerpo := yFil + tema.Borde + tema.Espacio(2)
	l.cuerpo.Move(fyne.NewPos(pad, yCuerpo))
	l.cuerpo.Resize(fyne.NewSize(max(t.Width-2*pad, 0), max(t.Height-yCuerpo-pad, 0)))
}

// ---- Pestaña 1: Texto ----

var fuentesMovil = []string{"Inter", "Arial", "Georgia", "Times New Roman", "Courier New", "JetBrains Mono"}

var tallasPtMovil = []struct {
	valor string
	pt    int
}{
	{"1", 8}, {"2", 10}, {"3", 12}, {"4", 14}, {"5", 18}, {"6", 24}, {"7", 36},
}

func (d *DockMovil) pestanaTextoMovil() fyne.CanvasObject {
	c := d.ctx
	f := c.formato()
	ro := c.SoloLectura
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())

	fuente := f.Fuente
	if fuente == "" {
		fuente = "Inter"
	}
	opsFuente := make([]Opcion, len(fuentesMovil))
	for i, n := range fuentesMovil {
		opsFuente[i] = Opcion{Valor: n, Rotulo: n}
	}
	selFuente := NuevoSelectorCinta(c.Traducir("font.family"), 160, opsFuente, fuente, func(val string) {
		c.Mandar(Fuente, val)
	})
	selFuente.Inerte = ro

	ptActual := 12
	for _, t := range tallasPtMovil {
		if t.valor == f.Tamano {
			ptActual = t.pt
			break
		}
	}
	txtPt := ui.NuevoParrafo(fmt.Sprintf("%d pt", ptActual), tema.TextoSM, ui.SemiNegrita, "text", v)
	btnMenos := NuevoBotonCinta(iconos.EdMenos, c.Traducir("format.fontShrink"), func() {
		c.Mandar(ReducirLetra, "")
	})
	btnMas := NuevoBotonCinta(iconos.EdMas, c.Traducir("format.fontGrow"), func() {
		c.Mandar(AumentarLetra, "")
	})
	btnMenos.Inerte, btnMas.Inerte = ro, ro
	stepper := container.New(ui.Fila{Hueco: tema.Espacio(1)}, btnMenos, txtPt, btnMas)

	estilos := RejillaMovil(4,
		NuevoBotonFichaMovil(iconos.EdNegrita, c.Traducir("format.bold"), f.Negrita, func() { c.Mandar(Negrita, "") }),
		NuevoBotonFichaMovil(iconos.EdCursiva, c.Traducir("format.italic"), f.Cursiva, func() { c.Mandar(Cursiva, "") }),
		NuevoBotonFichaMovil(iconos.EdSubrayado, c.Traducir("format.underline"), f.Subrayado, func() { c.Mandar(Subrayado, "") }),
		NuevoBotonFichaMovil(iconos.EdTachado, c.Traducir("format.strike"), f.Tachado, func() { c.Mandar(Tachado, "") }),
	)

	muestrasTexto := make([]fyne.CanvasObject, 0, len(PaletaContenido))
	for _, hex := range PaletaContenido {
		h := hex
		m := NuevaMuestraColorMovil(h, c.Traducir("palette.color", i18n.Vars{"hex": h}), false, func() {
			c.Mandar(ColorTexto, h)
		})
		m.Inerte = ro
		muestrasTexto = append(muestrasTexto, m)
	}

	muestrasResalte := make([]fyne.CanvasObject, 0, len(PaletaResaltado))
	for _, hex := range PaletaResaltado {
		h := hex
		rot := c.Traducir("palette.color", i18n.Vars{"hex": h})
		if h == "transparent" {
			rot = c.Traducir("palette.none")
		}
		m := NuevaMuestraColorMovil(h, rot, false, func() {
			c.Mandar(Resaltado, h)
		})
		m.Inerte = ro
		muestrasResalte = append(muestrasResalte, m)
	}

	limpiar := NuevoBotonFichaMovil(iconos.EdSinFormato, c.Traducir("format.clear"), false, func() {
		c.Mandar(SinFormato, "")
	})
	limpiar.Inerte = ro

	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		SeccionHojaMovil(c.Traducir("font.family")),
		container.New(ui.Fila{Hueco: tema.Espacio(2)}, selFuente, stepper),
		estilos,
		SeccionHojaMovil(c.Traducir("format.textColor")),
		RejillaMovil(6, muestrasTexto...),
		SeccionHojaMovil(c.Traducir("format.highlight")),
		RejillaMovil(6, muestrasResalte...),
		limpiar,
	)
}

// ---- Pestaña 2: Párrafo / Alineación ----

func (d *DockMovil) pestanaParrafoMovil() fyne.CanvasObject {
	c := d.ctx
	f := c.formato()
	ro := c.SoloLectura

	btn := func(i iconos.Ed, clave string, act bool, cmd Comando, val string) fyne.CanvasObject {
		b := NuevoBotonFichaMovil(i, c.Traducir(clave), act, func() { c.Mandar(cmd, val) })
		b.Inerte = ro
		return b
	}

	alineacion := RejillaMovil(4,
		btn(iconos.EdAlinearIzq, "align.left", f.Alineacion == Izquierda, AlinearIzq, ""),
		btn(iconos.EdAlinearCentro, "align.center", f.Alineacion == Centro, AlinearCen, ""),
		btn(iconos.EdAlinearDer, "align.right", f.Alineacion == Derecha, AlinearDer, ""),
		btn(iconos.EdJustificar, "align.justify", f.Alineacion == Justificado, Justificar, ""),
	)

	if c.Tipo == Hoja {
		return container.New(ui.Columna{Hueco: tema.Espacio(3)},
			SeccionHojaMovil(c.Traducir("group.alignment")),
			RejillaMovil(3,
				btn(iconos.EdAlinearIzq, "align.left", false, Comando("align"), "left"),
				btn(iconos.EdAlinearCentro, "align.center", false, Comando("align"), "center"),
				btn(iconos.EdAlinearDer, "align.right", false, Comando("align"), "right"),
			),
			SeccionHojaMovil(c.Traducir("sheet.borders.heading")),
			RejillaMovil(2,
				btn(iconos.EdTabla, "sheet.borders.all", false, Comando("border"), "all"),
				btn(iconos.EdTabla, "sheet.borders.outer", false, Comando("border"), "outer"),
				btn(iconos.EdTabla, "sheet.borders.bottom", false, Comando("border"), "bottom"),
				btn(iconos.EdCerrar, "sheet.borders.none", false, Comando("border"), "none"),
			),
			SeccionHojaMovil(c.Traducir("group.merge")),
			RejillaMovil(2,
				btn(iconos.EdCombinar, "sheet.merge.center", false, Comando("merge"), "center"),
				btn(iconos.EdDividirCeldas, "sheet.unmerge", false, Comando("merge"), "unmerge"),
			),
		)
	}

	estilos := RejillaMovil(3,
		btn(iconos.EdNinguno, "style.normal", f.Titulo == "" || f.Titulo == "p", Titulo, "p"),
		btn(iconos.EdNinguno, "style.h1", f.Titulo == "h1", Titulo, "h1"),
		btn(iconos.EdNinguno, "style.h2", f.Titulo == "h2", Titulo, "h2"),
		btn(iconos.EdNinguno, "style.h3", f.Titulo == "h3", Titulo, "h3"),
		btn(iconos.EdNinguno, "style.quote", f.Titulo == "blockquote", Titulo, "blockquote"),
	)

	listas := RejillaMovil(2,
		btn(iconos.EdListaPuntos, "list.bullet", f.Puntos, ListaPuntos, ""),
		btn(iconos.EdListaNumeros, "list.number", f.Numeros, ListaNumero, ""),
		btn(iconos.EdMenosSangria, "indent.decrease", false, MenosSangria, ""),
		btn(iconos.EdMasSangria, "indent.increase", false, MasSangria, ""),
	)

	interl := RejillaMovil(4,
		btn(iconos.EdNinguno, "1", false, Interlineado, "1"),
		btn(iconos.EdNinguno, "1.15", false, Interlineado, "1.15"),
		btn(iconos.EdNinguno, "1.5", false, Interlineado, "1.5"),
		btn(iconos.EdNinguno, "2", false, Interlineado, "2"),
	)

	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		SeccionHojaMovil(c.Traducir("group.styles")),
		estilos,
		SeccionHojaMovil(c.Traducir("group.alignment")),
		alineacion,
		SeccionHojaMovil(c.Traducir("group.paragraph")),
		listas,
		SeccionHojaMovil(c.Traducir("paragraph.lineHeight")),
		interl,
	)
}

func (d *DockMovil) pestanaContextoGenerica(cerrar func()) fyne.CanvasObject {
	c := d.ctx
	return container.New(ui.Columna{Hueco: tema.Espacio(2)},
		SeccionHojaMovil(c.Traducir("ribbon.tab.view")),
		RejillaMovil(2,
			NuevoBotonFichaMovil(iconos.EdLibro, c.Traducir("mobile.viewMode"), c.ModoMovil, func() {
				c.AlternarModoMovil()
				cerrar()
			}),
			NuevoBotonFichaMovil(iconos.EdEye, c.Traducir("mobile.readMode"), c.ModoLectura, func() {
				c.PonerModoLectura(!c.ModoLectura)
				cerrar()
			}),
		),
	)
}

func (d *DockMovil) insertarGenerico(cerrar func()) fyne.CanvasObject {
	c := d.ctx
	ro := c.SoloLectura
	ficha := func(i iconos.Ed, clave string, fn func()) fyne.CanvasObject {
		b := NuevoBotonFichaMovil(i, c.Traducir(clave), false, func() {
			fn()
			cerrar()
		})
		b.Inerte = ro
		return b
	}
	return RejillaMovil(2,
		ficha(iconos.EdTabla, "insert.table", func() { c.Mandar(InsertarTabla, "3x3") }),
		ficha(iconos.EdSeparador, "insert.horizontalRule", func() { c.Mandar(InsertarRegla, "") }),
		ficha(iconos.EdIndice, "ref.toc", func() { c.Mandar(InsertarIndice, "") }),
		ficha(iconos.EdComentarioNuevo, "insert.comment", func() { c.AbrirPanel(PanelComentarios) }),
	)
}

// ---- Hoja «Más opciones» (⋯) ----

func (d *DockMovil) cuerpoMasMovil(cerrar func()) fyne.CanvasObject {
	c := d.ctx
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())

	unidad, total, palabras := 1, 1, 0
	if c.Lienzo != nil {
		unidad, total, palabras = c.Lienzo.Estadisticas()
	}
	clavePos := "status.page"
	switch c.Tipo {
	case Hoja:
		clavePos = "status.sheet"
	case Presentacion:
		clavePos = "status.slide"
	case Documento:
	}
	resumen := c.Traducir(clavePos, i18n.Vars{"page": unidad, "pages": total})
	if c.Tipo == Documento {
		resumen += " · " + c.Traducir("status.words", i18n.Vars{"count": palabras})
	}
	lblResumen := ui.NuevoParrafo(resumen, tema.TextoXS, ui.Medio, "text-muted", v)

	zoomMenos := NuevoBotonCinta(iconos.EdMenos, c.Traducir("status.zoom.out"), func() {
		c.AjustarZoom(-ZoomPaso)
	})
	zoomReset := NuevoBotonFichaMovil(iconos.EdNinguno, strconv.Itoa(c.Zoom)+" %", false, func() {
		c.PonerZoom(100)
	})
	zoomMas := NuevoBotonCinta(iconos.EdMas, c.Traducir("status.zoom.in"), func() {
		c.AjustarZoom(+ZoomPaso)
	})
	filaZoom := container.New(ui.Fila{Hueco: tema.Espacio(1)}, zoomMenos, zoomReset, zoomMas)

	var bloques []fyne.CanvasObject
	bloques = append(bloques,
		container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, lblResumen, filaZoom),
	)

	if c.Tipo == Documento {
		bloques = append(bloques,
			SeccionHojaMovil(c.Traducir("ribbon.tab.view")),
			RejillaMovil(2,
				NuevoBotonFichaMovil(iconos.EdLibro, c.Traducir("mobile.viewMode"), c.ModoMovil, func() {
					c.AlternarModoMovil()
					cerrar()
				}),
				NuevoBotonFichaMovil(iconos.EdEye, c.Traducir("mobile.readMode"), c.ModoLectura, func() {
					c.PonerModoLectura(!c.ModoLectura)
					cerrar()
				}),
			),
		)
	}

	abrirPanel := func(p Panel) func() {
		return func() {
			cerrar()
			c.AbrirPanel(p)
		}
	}
	paneles := []fyne.CanvasObject{
		NuevoBotonFichaMovil(iconos.EdBuscar, c.Traducir("rail.search.title"), c.Panel == PanelBuscar, abrirPanel(PanelBuscar)),
		NuevoBotonFichaMovil(iconos.EdEsquema, c.Traducir("rail.outline.title"), c.Panel == PanelEsquema, abrirPanel(PanelEsquema)),
		NuevoBotonFichaMovil(iconos.EdComentarios, c.Traducir("rail.comments.title"), c.Panel == PanelComentarios, abrirPanel(PanelComentarios)),
		NuevoBotonFichaMovil(iconos.EdRevision, c.Traducir("rail.review.title"), c.Panel == PanelRevision, abrirPanel(PanelRevision)),
	}
	if c.IA {
		paneles = append(paneles, NuevoBotonFichaMovil(iconos.EdIA, c.Traducir("rail.ai.title"), c.Panel == PanelIA, abrirPanel(PanelIA)))
	}
	paneles = append(paneles, NuevoBotonFichaMovil(iconos.EdAjustes, c.Traducir("view.settingsPanel"), c.Ajustes, func() {
		cerrar()
		c.Ajustes = !c.Ajustes
		if c.Refrescar != nil {
			c.Refrescar()
		}
	}))
	bloques = append(bloques, SeccionHojaMovil(c.Traducir("mobile.panels")), RejillaMovil(2, paneles...))

	var herr []fyne.CanvasObject
	if c.Compartir != nil {
		b := NuevoBotonFichaMovil(iconos.EdCompartir, c.Traducir("header.share"), false, func() {
			cerrar()
			c.Compartir(d.btnMas)
		})
		b.Inerte = c.SinRed
		herr = append(herr, b)
	}
	if c.GuardarEnDrive != nil {
		b := NuevoBotonFichaMovil(iconos.EdDescargar, c.Traducir("file.saveToDrive"), false, func() {
			cerrar()
			c.GuardarEnDrive()
		})
		b.Inerte = c.SinRed
		herr = append(herr, b)
	}
	if len(herr) > 0 {
		bloques = append(bloques, SeccionHojaMovil(c.Traducir("mobile.tools")), RejillaMovil(2, herr...))
	}

	if c.Exportar != nil {
		var exports []fyne.CanvasObject
		for _, cmd := range office.Exports() {
			fmtID := cmd.ID
			clave := rotuloFormato(c.Tipo, fmtID)
			if clave == "" {
				continue
			}
			b := NuevoBotonFichaMovil(iconos.EdDescargar, c.Traducir(clave), false, func() {
				cerrar()
				c.Exportar(fmtID)
			})
			b.Inerte = !cmd.Available(c.SinRed, c.Exportando != "")
			exports = append(exports, b)
		}
		if len(exports) > 0 {
			bloques = append(bloques, SeccionHojaMovil(c.Traducir("mobile.export")), RejillaMovil(2, exports...))
		}
	}

	return container.New(layout.NewVBoxLayout(), container.New(ui.Columna{Hueco: tema.Espacio(3)}, bloques...))
}
