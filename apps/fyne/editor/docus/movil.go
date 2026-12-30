// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

var (
	_ editor.ProveedorMovil    = (*Folio)(nil)
	_ editor.LienzoDeDocumento = (*Folio)(nil)
	_ editor.LienzoConFichas   = (*Folio)(nil)
)

// BotonesDockMovil aporta los mandos rápidos de Docus para el dock inferior móvil
// (paridad con `MobileFormatDock.tsx`: B/I/U/S | alineación | listas | sangría | limpiar).
func (f *Folio) BotonesDockMovil(c *editor.Contexto) []fyne.CanvasObject {
	fm := f.Formato()
	return []fyne.CanvasObject{
		c.Boton(iconos.EdNegrita, "format.bold", fm.Negrita, editor.Negrita),
		c.Boton(iconos.EdCursiva, "format.italic", fm.Cursiva, editor.Cursiva),
		c.Boton(iconos.EdSubrayado, "format.underline", fm.Subrayado, editor.Subrayado),
		c.Boton(iconos.EdTachado, "format.strike", fm.Tachado, editor.Tachado),
		editor.Divisor(),
		c.Boton(iconos.EdAlinearIzq, "align.left", fm.Alineacion == editor.Izquierda, editor.AlinearIzq),
		c.Boton(iconos.EdAlinearCentro, "align.center", fm.Alineacion == editor.Centro, editor.AlinearCen),
		c.Boton(iconos.EdAlinearDer, "align.right", fm.Alineacion == editor.Derecha, editor.AlinearDer),
		c.Boton(iconos.EdJustificar, "align.justify", fm.Alineacion == editor.Justificado, editor.Justificar),
		editor.Divisor(),
		c.Boton(iconos.EdListaPuntos, "list.bullet", fm.Puntos, editor.ListaPuntos),
		c.Boton(iconos.EdListaNumeros, "list.number", fm.Numeros, editor.ListaNumero),
		c.Boton(iconos.EdCasilla, "list.check", fm.Casillas, editor.ListaCasillas),
		editor.Divisor(),
		c.Boton(iconos.EdMenosSangria, "indent.decrease", false, editor.MenosSangria),
		c.Boton(iconos.EdMasSangria, "indent.increase", false, editor.MasSangria),
		editor.Divisor(),
		c.Boton(iconos.EdSinFormato, "format.clear", false, editor.SinFormato),
	}
}

// PanelContextoMovil es la tercera pestaña de Formato en Docus: Vista móvil (reflujo),
// modo lectura, márgenes, orientación y acciones de tabla si el cursor está en una.
func (f *Folio) PanelContextoMovil(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
	p := f.Pagina()
	ro := c.SoloLectura
	margen := func(px float32, clave string) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(iconos.EdNinguno, c.Traducir(clave), p.Margen == px, func() {
			np := f.Pagina()
			np.Margen, np.Margenes = px, [4]float32{}
			f.GuardarPagina(np)
		})
		b.Inerte = ro
		return b
	}
	orient := func(apaisada bool, ic iconos.Ed, clave string) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), p.Apaisada == apaisada, func() {
			np := f.Pagina()
			orientar(&np, apaisada)
			f.GuardarPagina(np)
		})
		b.Inerte = ro
		return b
	}

	bloques := []fyne.CanvasObject{
		editor.SeccionHojaMovil(c.Traducir("ribbon.tab.view")),
		editor.RejillaMovil(2,
			editor.NuevoBotonFichaMovil(iconos.EdLibro, c.Traducir("mobile.viewMode"), f.modoMovil, func() {
				c.AlternarModoMovil()
				cerrar()
			}),
			editor.NuevoBotonFichaMovil(iconos.EdEye, c.Traducir("mobile.readMode"), f.modoLectura, func() {
				c.PonerModoLectura(!f.modoLectura)
				cerrar()
			}),
		),
		editor.SeccionHojaMovil(c.Traducir("layout.margins")),
		editor.RejillaMovil(3,
			margen(48, "layout.margins.narrow"),
			margen(96, "layout.margins.normal"),
			margen(128, "layout.margins.wide"),
		),
		editor.SeccionHojaMovil(c.Traducir("layout.orientation")),
		editor.RejillaMovil(2,
			orient(false, iconos.EdVertical, "layout.orientation.portrait"),
			orient(true, iconos.EdApaisada, "layout.orientation.landscape"),
		),
		editor.SeccionHojaMovil(c.Traducir("layout.size")),
		editor.RejillaMovil(3, f.fichasDePapel(c)...),
		editor.RejillaMovil(2,
			f.fichaCuerpo(c, iconos.EdTamanoPagina, "layout.custom", cuerpoPapel, cerrar),
			f.fichaCuerpo(c, iconos.EdSaltoSeccion, "layout.sectionBreak", cuerpoSeccionMovil, cerrar),
			f.fichaCuerpo(c, iconos.EdNumerosDeLinea, "lineNumbers.title", cuerpoLineas, cerrar),
			f.fichaCuerpo(c, iconos.EdGuiones, "hyphenation.title", cuerpoGuiones, cerrar)),
	}

	if f.Formato().EnTabla {
		bloques = append(bloques,
			editor.SeccionHojaMovil(c.Traducir("insert.table")),
			editor.RejillaMovil(2, f.FichasDeTabla(c, false, cerrar)...))
	}

	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, bloques...)
}

// FichasDeTabla son las herramientas de la tabla del cursor en el teléfono: las de más uso, en
// Docus y en el texto de una caja de Diapos. `borrar` es como en [GrupoTabla].
func (f *Folio) FichasDeTabla(c *editor.Contexto, borrar bool, cerrar func()) []fyne.CanvasObject {
	acc := func(ic iconos.Ed, clave string, cmd editor.Comando) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), false, func() {
			c.Mandar(cmd, "")
			cerrar()
		})
		b.Inerte = c.SoloLectura
		return b
	}
	fichas := []fyne.CanvasObject{
		acc(iconos.EdFilaAbajo, "table.rowBelow", editor.TablaFilaDebajo),
		acc(iconos.EdColDer, "table.colRight", editor.TablaColDer),
	}
	if borrar {
		fichas = append(fichas,
			acc(iconos.EdBorrarFila, "table.deleteRows", editor.TablaBorrarFila),
			acc(iconos.EdBorrarColumna, "table.deleteCols", editor.TablaBorrarCol),
			acc(iconos.EdCombinar, "sheet.merge", editor.TablaCombinar),
			acc(iconos.EdDividirCeldas, "table.splitCell", editor.TablaDividir))
	} else {
		fichas = append(fichas, acc(iconos.EdPapelera, "table.deleteRows", editor.TablaBorrarFila))
	}
	return append(fichas,
		acc(iconos.EdPapelera, "table.delete", editor.TablaBorrar),
		f.fichaCuerpo(c, iconos.EdTabla, "data.table.style", cuerpoEstilosDeTabla, cerrar),
		acc(iconos.EdEncabezado, "table.header", editor.TablaCabecera),
		f.fichaCuerpo(c, iconos.EdOrdenAsc, "table.sortBy", cuerpoOrdenarTabla, cerrar),
		f.fichaCuerpo(c, iconos.EdTablaTexto, "table.toText", cuerpoConvertir(editor.TablaATexto), cerrar),
	)
}

// fichasDePapel son los tamaños de la cinta.
func (f *Folio) fichasDePapel(c *editor.Contexto) []fyne.CanvasObject {
	ops := tamanosDePapel(c)
	fichas := make([]fyne.CanvasObject, len(ops))
	for i, o := range ops {
		b := editor.NuevoBotonFichaMovil(iconos.EdNinguno, o.Rotulo, f.Pagina().Tamano == o.Valor && f.Pagina().Ancho == 0, func() {
			p := f.Pagina()
			p.Tamano, p.Ancho, p.Alto = o.Valor, 0, 0
			f.GuardarPagina(p)
		})
		b.Inerte = c.SoloLectura
		fichas[i] = b
	}
	return fichas
}

// PanelInsertarMovil es la cuadrícula táctil de inserción para Docus móvil (los ocho
// elementos de `MobileInspectorSheet.tsx`: tabla, imagen, enlace, salto, línea, comentario,
// índice y fecha) y las herramientas que en la cinta abren un desplegable.
func (f *Folio) PanelInsertarMovil(c *editor.Contexto, cerrar func()) fyne.CanvasObject {
	ro := c.SoloLectura
	ficha := func(ic iconos.Ed, clave string, fn func()) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(ic, c.Traducir(clave), false, func() {
			fn()
			cerrar()
		})
		b.Inerte = ro
		return b
	}
	elegirImg := func() {
		ElegirImagen(func(src string) {
			if len(src) > MaxImagen {
				if c.Avisar != nil {
					c.Avisar(c.Traducir("insert.msg.imageMax"), "")
				}
				return
			}
			c.Mandar(editor.InsertarImagen, src)
		})
	}
	fecha := func() {
		loc := c.Loc
		if loc == "" {
			loc = "es"
		}
		c.Mandar(editor.InsertarTexto, i18n.FormatDate(loc, time.Now()))
	}
	enlace := "insert.link"
	if f.Formato().Enlace {
		enlace = "link.edit"
	}
	numero := f.fichaCuerpo(c, iconos.EdNumeroPagina, "pagenum.format", cuerpoNumeroPagina, cerrar)
	numero.Rotulo = c.Traducir("insert.pageNumber") // el nombre entero no cabe en media fila
	dibujo := editor.NuevoBotonFichaMovil(iconos.EdDraw, c.Traducir("drawing.title"), false, func() {
		cerrar() // antes: el editor se abre donde estaba la hoja
		f.AbrirDibujo()
	})
	dibujo.Inerte = ro
	ecuacion := editor.NuevoBotonFichaMovil(iconos.EdEcuacion, c.Traducir("insert.equation"), false, func() {
		cerrar()
		abrirEcuacion(c, f)
	})
	ecuacion.Inerte = ro
	sobres := editor.NuevoBotonFichaMovil(iconos.EdSobre, c.Traducir("mail.envelopesLabels"), false, func() {
		cerrar()
		abrirPieza(c, f)
	})
	sobres.Inerte = ro
	fichas := []fyne.CanvasObject{
		ficha(iconos.EdTabla, "insert.table", func() { c.Mandar(editor.InsertarTabla, "3x3") }),
		ficha(iconos.EdImagen, "insert.image", elegirImg),
		f.fichaCuerpo(c, iconos.EdEnlace, enlace, cuerpoEnlace, cerrar),
		ficha(iconos.EdSaltoPagina, "insert.pageBreak", func() { c.Mandar(editor.SaltoPagina, "") }),
		ficha(iconos.EdSeparador, "insert.horizontalRule", func() { c.Mandar(editor.InsertarRegla, "") }),
		ficha(iconos.EdComentarioNuevo, "insert.comment", func() { c.AbrirPanel(editor.PanelComentarios) }),
		ficha(iconos.EdIndice, "ref.toc", func() { c.Mandar(editor.InsertarIndice, c.Traducir("ref.toc")) }),
		ficha(iconos.EdHistorial, "insert.dateTime", fecha),
		f.fichaCuerpo(c, iconos.EdMarcador, "bookmark.title", cuerpoMarcadores, cerrar),
		f.fichaCuerpo(c, iconos.EdSimbolo, "insert.symbol", cuerpoSimbolos, cerrar),
		f.fichaCuerpo(c, iconos.EdPortada, "cover.title", cuerpoPortada, cerrar),
		f.fichaCuerpo(c, iconos.EdLetraCapital, "dropCap.title", cuerpoCapital, cerrar),
		ecuacion,
		sobres,
		numero,
		ficha(iconos.EdIndice, "ref.figureIndex", func() { c.Mandar(editor.IndiceDeLeyendas, "figura") }),
		ficha(iconos.EdTabla, "ref.tableIndex", func() { c.Mandar(editor.IndiceDeLeyendas, "tabla") }),
		dibujo,
		f.fichaCuadro(c, cerrar),
	}
	columna := []fyne.CanvasObject{editor.RejillaMovil(2, fichas...)}
	// A todo lo ancho: estos dos no caben en media fila.
	if !f.Formato().EnTabla {
		columna = append(columna, f.fichaCuerpo(c, iconos.EdTablaTexto, "table.fromText", cuerpoConvertir(editor.TextoATabla), cerrar))
	}
	if c.ConexionesPowerBI != nil {
		columna = append(columna, f.fichaCuerpo(c, iconos.EdGrafico, "insert.powerBi", cuerpoInforme, cerrar))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, columna...)
}

// fichaCuerpo abre un formulario de la cinta: recoge la hoja y lo enseña en un diálogo.
func (f *Folio) fichaCuerpo(c *editor.Contexto, i iconos.Ed, clave string, cuerpo fabricaCuerpo, cerrar func()) *editor.BotonFichaMovil {
	b := editor.NuevoBotonFichaMovil(i, c.Traducir(clave), false, func() {
		cerrar()
		abrirCuerpo(c, f, clave, cuerpo)
	})
	b.Inerte = c.SoloLectura
	return b
}

// FichasMovil es [editor.LienzoConFichas]: lo que en la cinta va en desplegables, repartido
// por las pestañas de las hojas del teléfono.
func (f *Folio) FichasMovil(pestana string, cerrar func()) []fyne.CanvasObject {
	c := f.ctx
	switch pestana {
	case "texto":
		return []fyne.CanvasObject{
			f.fichaCuerpo(c, iconos.EdMayusculas, "format.changeCase", cuerpoMayusculas, cerrar),
			FichaEfectos(c, f, cerrar),
		}
	case "parrafo":
		bordes := f.fichaCuerpo(c, iconos.EdTabla, "paragraph.borders", cuerpoBordeParrafo, cerrar)
		bordes.Rotulo = c.Traducir("sheet.borders.heading")
		estilos := editor.NuevoBotonFichaMovil(iconos.EdEstilos, c.Traducir("style.custom"), false, func() {
			cerrar()
			abrirEstilos(c, f, f)
		})
		estilos.Inerte = c.SoloLectura
		return []fyne.CanvasObject{f.fichaCuerpo(c, iconos.EdListaNumeros, "list.style", cuerpoLista, cerrar), bordes, estilos}
	case "mas":
		marcas := editor.NuevoBotonFichaMovil(iconos.EdMarcasOcultas, c.Traducir("view.hiddenMarks"), c.Marcas, func() {
			cerrar()
			f.AlternarMarcas()
		})
		concentrado := editor.NuevoBotonFichaMovil(iconos.EdConcentracion, c.Traducir("view.focusMode"), c.Concentracion, func() {
			cerrar()
			f.AlternarConcentracion()
		})
		leer := editor.NuevoBotonFichaMovil(iconos.EdVolumen, c.Traducir("pdf.speak.start"), f.Leyendo(), func() {
			cerrar()
			f.AlternarVoz()
		})
		recuento := editor.NuevoBotonFichaMovil(iconos.EdFormatoNumero, c.Traducir("wordcount.title"), false, func() {
			cerrar()
			if c.AbrirRecuento != nil {
				c.AbrirRecuento()
			}
		})
		recuento.Inerte = c.AbrirRecuento == nil
		corregir := f.fichaCuerpo(c, iconos.EdAutocorreccion, "autocorrect.title", cuerpoAutocorreccion, cerrar)
		corregir.Inerte = false // es de quien escribe, no del documento
		proteger := f.fichaCuerpo(c, iconos.EdCandado, "section.protect", cuerpoProtegerSeccion, cerrar)
		comparar := editor.NuevoBotonFichaMovil(iconos.EdComparar, c.Traducir("compare.title"), false, func() {
			cerrar()
			c.AbrirComparar(f)
		})
		comparar.Inerte = c.SoloLectura || c.SinRed || c.Comparar == nil
		return []fyne.CanvasObject{marcas, concentrado, leer, recuento, corregir, proteger, comparar, f.fichaCuerpo(c, iconos.EdCita, "bib.style", cuerpoEstiloCita, cerrar)}
	}
	return nil
}

// cuerpoEstiloCita son los estilos de cita, uno por fila.
func cuerpoEstiloCita(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	_, actual := f.doc.Bibliografia()
	fichas := make([]fyne.CanvasObject, len(rico.EstilosCita))
	for i, e := range rico.EstilosCita {
		fichas[i] = fichaElegible(rico.NombresEstiloCita[e], e == actual, func() { cerrar(); c.Mandar(editor.EstiloCita, e) })
	}
	o, _ := formulario(rejilla(1, fichas...))
	return o
}
