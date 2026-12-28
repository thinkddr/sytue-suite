// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// AnalisisEdicion es lo que `op: analizar` dice que se puede editar en una página.
type AnalisisEdicion struct {
	// Imagenes son cuántas se ven en la página.
	Imagenes int             `json:"num_imagenes"`
	Capas    []CapaDocumento `json:"capas"`
	Avisos   []string        `json:"avisos"`
}

// panelEditar es `Editar` de `Paneles.tsx`: lo editable de la página que se mira.
type panelEditar struct {
	l *PanelLateral
	// de y pagina son el documento y la página analizados: si cambian, se vuelve a
	// analizar.
	de       *Contenido
	pagina   int
	doc      *Documento
	cargando bool
	// analisis es, mientras se vuelve a leer la misma página tras un cambio, el de antes.
	analisis *AnalisisEdicion
	vista    *fyne.Container
	mandos   mandos
	seVa     capaQueSeVa
}

func (l *PanelLateral) editar() fyne.CanvasObject {
	if l.editarP == nil {
		l.editarP = &panelEditar{l: l, vista: container.New(ui.Columna{})}
	}
	e := l.editarP
	if e.de != l.c || e.pagina != l.PaginaActual {
		e.analizar()
	}
	e.rehacer()
	return e.vista
}

func (e *panelEditar) t(clave string) string { return e.l.t(clave, nil) }

// alCambiarPagina vuelve a analizar si el panel está a la vista.
func (e *panelEditar) alCambiarPagina() {
	if e.pagina != e.l.PaginaActual {
		e.analizar()
		e.rehacer()
	}
}

// analizar pide `op: analizar` de la página que se mira. Una respuesta que llega
// cuando ya se mira otra se tira (el `vivo` de la web).
func (e *panelEditar) analizar() {
	if !e.empezarALeer() {
		return
	}
	p := e.l.pant
	doc, pagina, de := p.doc, e.pagina, e.de
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var a AnalisisEdicion
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "analizar", "pagina": strconv.Itoa(pagina)}, &a)
		fyne.Do(func() {
			defer p.avisarRed()
			if e.pagina != pagina || e.de != de {
				return
			}
			e.cargando, e.analisis = false, nil
			if err == nil {
				e.analisis = &a
			}
			if e.l.on == PanelEditar {
				e.rehacer()
			}
		})
	}()
}

// empezarALeer apunta qué se va a leer, si hay de dónde. Lo de antes solo se sigue viendo si es de
// la misma página del mismo documento.
func (e *panelEditar) empezarALeer() bool {
	p := e.l.pant
	if p == nil || p.doc == nil || p.doc != e.doc || e.pagina != e.l.PaginaActual {
		e.analisis = nil
	}
	e.de, e.pagina, e.cargando = e.l.c, e.l.PaginaActual, true
	if p == nil || p.doc == nil {
		e.cargando = false
		return false
	}
	e.doc = p.doc
	return true
}

func (e *panelEditar) rehacer() {
	e.vista.Objects = []fyne.CanvasObject{e.cuerpo()}
	e.vista.Refresh()
	e.recogerFoco()
}

// cuerpo es el `<div class="flex flex-col gap-3">`, o el párrafo de «mirando» o de
// «no se pudo».
func (e *panelEditar) cuerpo() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := anchoUtil()
	e.mandos.empezar()
	if e.analisis == nil {
		clave := "pdf.edit.failed"
		if e.cargando {
			clave = "pdf.edit.loading"
		}
		m := tema.Espacio(3)
		return container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m},
			ui.NuevoParrafo(e.t(clave), tema.TextoXS, ui.Normal, "text-subtle", v).A(ancho-2*m))
	}
	a := e.analisis
	var partes []fyne.CanvasObject
	for _, aviso := range a.Avisos {
		clave := avisosDeEdicion[aviso]
		if aviso == "avisoSinTexto" && a.Imagenes == 0 {
			clave = "pdf.edit.noText" // sin imágenes no es una escaneada: está en blanco, o es un dibujo
		}
		if clave != "" {
			partes = append(partes, avisoAmbar(e.t(clave), ancho))
		}
	}
	if len(a.Capas) > 0 {
		partes = append(partes, e.capas(ancho))
	}
	pistaBloque := "pdf.block.hint"
	if ui.EsTactil() {
		pistaBloque = "pdf.block.hint.touch"
	}
	partes = append(partes,
		e.enLaPagina(e.t(pistaBloque), "pdf.tool.block", EditarTexto, ancho),
		e.enLaPagina(e.t("pdf.edit.images")+": "+strconv.Itoa(a.Imagenes), "pdf.tool.image", EditarImagenes, ancho),
		e.enLaPagina(e.t("pdf.objects.hint"), "pdf.tool.objects", EditarObjetos, ancho))
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, partes...)
}

// avisosDeEdicion son los del motor que cuentan aquí: los demás son de cambiar el texto renglón a
// renglón.
var avisosDeEdicion = map[string]string{
	"avisoSinTexto":        "pdf.edit.warn.noText",
	"avisoImagenSinPintar": "pdf.edit.warn.imageFormat",
}

// enLaPagina dice qué se cambia en la propia página, y lleva a su herramienta.
func (e *panelEditar) enLaPagina(que, clave string, hm Herramienta, ancho float32) fyne.CanvasObject {
	dentro := ancho - 2*tema.Borde - 2*tema.Espacio(2)
	editar := botonPanel(e.t(clave), tema.Texto2XS, tema.Espacio(1), func() {
		if p := e.l.pant; p != nil {
			p.barra.Herramienta, p.PanelAbierto = hm, false
			p.Recomponer()
		}
	})
	return nuevoRecuadroDe(container.New(aLosLados{},
		ui.NuevoParrafo(que, tema.TextoXS, ui.Normal, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).A(dentro-editar.MinSize().Width-tema.Espacio(2)), editar), ancho)
}

// ---- El `<fieldset>` con su `<legend>` ----

// leyenda es `<fieldset class="border-border rounded-md border p-2">` con `<legend
// class="text-text-muted text-2xs px-1">`: la leyenda se sienta SOBRE el borde de
// arriba, que va a media altura de su línea y se corta donde está ella. Medido en
// Chromium a rem16: borde en7,5, leyenda en9 (con px-1) y contenido24 px más abajo
// (línea16 y p-2 de8).
type leyenda struct {
	caja   *ui.Caja
	hueco  *canvas.Rectangle
	rotulo *ui.Rotulo
	dentro fyne.CanvasObject
	// sobre es el token de lo que tiene debajo: el panel o, en un diálogo, su papel.
	sobre string
	// papel y borde son los colores con que se pintó la última vez (ver pintar).
	papel, borde color.NRGBA
}

func nuevaLeyenda(texto string, dentro fyne.CanvasObject, ancho float32) fyne.CanvasObject {
	l := &leyenda{
		caja:   ui.NuevaCaja(color.NRGBA{}, color.NRGBA{A: 1}, tema.RadioMD),
		hueco:  canvas.NewRectangle(color.Transparent),
		rotulo: ui.NuevoRotulo(texto, tema.Texto2XS, ui.Normal, "text-muted"),
		dentro: dentro,
		sobre:  "surface",
	}
	l.pintar()
	objs := append(l.caja.Objetos(), l.hueco, l.rotulo, dentro)
	return container.New(anchoFijo{ancho: ancho}, container.New(l, objs...))
}

// pintar resuelve el papel y el borde con la variante en vigor. Va también en Layout,
// que es lo que Fyne vuelve a llamar en cada contenedor al cambiar el tema: resueltos
// solo al componer el panel, se quedaban en el tema en que nació.
func (l *leyenda) pintar() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	papel, borde := tema.Color(l.sobre, v), tema.Color("border", v)
	if papel == l.papel && borde == l.borde {
		return
	}
	l.papel, l.borde = papel, borde
	l.caja.Pintar(papel, borde)
	l.hueco.FillColor = papel
	l.hueco.Refresh()
}

// Las medidas del `<fieldset>`: el borde a media línea de la leyenda y la leyenda a
// `p-2` del borde izquierdo.
var (
	bordeLeyenda = (tema.Texto2XS.Linea - tema.Borde) / 2
	xLeyenda     = tema.Borde + tema.Espacio(2)
)

func (l *leyenda) MinSize([]fyne.CanvasObject) fyne.Size {
	m := l.dentro.MinSize()
	p := tema.Espacio(2)
	return fyne.NewSize(m.Width+2*p+2*tema.Borde, tema.Texto2XS.Linea+2*p+m.Height+tema.Borde)
}

func (l *leyenda) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	l.pintar()
	l.caja.Redimensionar(fyne.NewSize(t.Width, t.Height-bordeLeyenda))
	// Redimensionar coloca en (0,0): se baja la caja entera a la altura del borde.
	caja := l.caja.Objetos()
	caja[0].Move(fyne.NewPos(0, bordeLeyenda))
	caja[1].Move(fyne.NewPos(tema.Borde, bordeLeyenda+tema.Borde))
	r := l.rotulo.MinSize()
	px := tema.Espacio(1)
	l.hueco.Move(fyne.NewPos(xLeyenda, bordeLeyenda))
	l.hueco.Resize(fyne.NewSize(r.Width+2*px, tema.Borde))
	l.rotulo.Move(fyne.NewPos(xLeyenda+px, 0))
	l.rotulo.Resize(r)
	p := tema.Espacio(2)
	l.dentro.Move(fyne.NewPos(tema.Borde+p, tema.Texto2XS.Linea+p))
	l.dentro.Resize(fyne.NewSize(t.Width-2*tema.Borde-2*p, t.Height-tema.Texto2XS.Linea-2*p-tema.Borde))
}
