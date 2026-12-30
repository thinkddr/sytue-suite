// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # El panel «Formato del objeto»
//
// Es `ObjetoPanel.tsx`: lo que tiene cada clase de caja —trazo, volteo, opacidad, sombra,
// texto, recorte, enlace—. Enseña lo de la caja principal y lo que se cambia va a toda la
// selección. Las reglas de cada valor están en estilo.go.

// aplicarAspecto cambia el aspecto de lo elegido, con los grupos enteros. `grupo` junta en un
// solo paso de deshacer lo que se arrastra; vacío, cada cambio es un paso.
func (e *Editor) aplicarAspecto(grupo string, f func(c *Caja)) {
	e.aplicarAspectoEn(e.objetivo(), e.efectiva(), grupo, f)
}

// aplicarAspectoEn es lo mismo sobre las cajas `ids` de `obj`: un campo de texto se confirma al
// perder el foco, y para entonces lo elegido puede ser otra cosa.
func (e *Editor) aplicarAspectoEn(obj int, ids []string, grupo string, f func(c *Caja)) {
	if len(ids) == 0 {
		return
	}
	if grupo != "" {
		grupo = "aspecto:" + grupo + ":" + ids[0]
	}
	e.cambiarEn(grupo, func() {
		for _, id := range ids {
			if c := e.m.caja(obj, id); c != nil {
				f(c)
			}
		}
		e.panelAlDia()
	}, true)
}

// panelAlDia da por enseñado lo que el propio panel acaba de cambiar: no hay que rehacerlo, y
// el campo o el deslizador que se está usando sigue siendo el mismo objeto.
func (e *Editor) panelAlDia() {
	if clave, _ := e.panelDe(); clave != "" {
		e.clavePanel = clave
	}
}

// ponerTrazo cambia el grosor o el tipo de trazo del conector elegido o de las formas de la
// selección. El grosor igual al de serie se quita.
func (e *Editor) ponerTrazo(grosor *float64, raya *string) {
	poner := func(g **float64, r *string, serie float64) {
		if grosor != nil {
			*g = grosor
			if *grosor == serie {
				*g = nil
			}
		}
		if raya != nil {
			*r = *raya
		}
	}
	if id := e.selCon; id != "" {
		e.cambiar(func() {
			if c := e.m.conector(e.activa, id); c != nil {
				poner(&c.Grosor, &c.Raya, 2)
			}
			e.panelAlDia()
		}, true)
		return
	}
	e.aplicarAspecto("", func(c *Caja) {
		if c.Tipo == "shape" {
			poner(&c.Grosor, &c.Raya, dibujo.GrosorDeSerie(c.Forma))
		}
	})
}

// claveObjeto es la forma del panel: lo elegido y sus valores. Lo que el propio panel cambia
// no lo rehace —un deslizador que se arrastra no puede cambiar de objeto debajo del dedo—;
// lo que cambia por otro lado, deshacer incluido, sí.
func (e *Editor) claveObjeto() string {
	if c := e.m.conector(e.activa, e.selCon); c != nil && !e.patron {
		return "objeto:con:" + c.ID + ":" + strconv.FormatFloat(dibujo.GrosorDe(c.Grosor, 2), 'f', -1, 64) + ":" + c.Raya +
			":" + strconv.FormatBool(e.ctx.SoloLectura)
	}
	p := e.Primaria()
	if p == nil {
		return "objeto:"
	}
	h, v := VolteoDe(*p)
	margen, propio := MargenDe(*p)
	partes := []string{
		"objeto", p.ID, p.Tipo, p.Raya, verticalDe(p.Vertical), p.Enlace, strconv.FormatBool(e.patron),
		strconv.FormatBool(h), strconv.FormatBool(v), strconv.FormatBool(cierto(p.Sombra)), strconv.FormatBool(propio),
		strconv.FormatBool(e.ctx.SoloLectura), strconv.FormatBool(e.estrecho()), AltDe(*p), strconv.FormatBool(esAdorno(*p)),
		p.Tono, p.Resplandor, p.Reflejo, p.Interior, p.Bisel, strconv.FormatFloat(p.Suave, 'f', -1, 64),
	}
	ini, fin := RecorteDeMedio(*p)
	for _, n := range []float64{dibujo.GrosorDe(p.Grosor, dibujo.GrosorDeSerie(p.Forma)), OpacidadDe(*p), margen, ini, fin} {
		partes = append(partes, strconv.FormatFloat(n, 'f', -1, 64))
	}
	if r := RecorteDe(*p); r != nil {
		for _, n := range []float64{r.T, r.R, r.B, r.L} {
			partes = append(partes, strconv.FormatFloat(n, 'f', -1, 64))
		}
	}
	return strings.Join(partes, ":")
}

// controlesTextoCaja son la alineación vertical y el margen interior de una caja de texto.
func (e *Editor) controlesTextoCaja(c Caja) []fyne.CanvasObject {
	actual := verticalDe(c.Vertical)
	if actual == "" {
		actual = "top"
	}
	esTextoSinTipo := func(f func(*Caja)) func(*Caja) {
		return func(c *Caja) {
			if claseDe(*c) == "text" {
				f(c)
			}
		}
	}
	selVert := e.piezas().Vertical(actual,
		func(v string) { e.aplicarAspecto("", esTextoSinTipo(func(c *Caja) { c.Vertical = verticalDe(v) })) })

	margen, propio := MargenDe(c)
	ops := append([]editor.Opcion{{Valor: "", Rotulo: e.t("layout.margins.normal")}}, editor.OpcionesPx(Margenes, margen, propio)...)
	valor := ""
	if propio {
		valor = strconv.FormatFloat(margen, 'f', -1, 64)
	}
	selMargen := e.selectorPanel(e.t("slides.text.margin"), editor.AnchoNativo(ops), ops, valor, false,
		func(v string) {
			e.aplicarAspecto("", esTextoSinTipo(func(c *Caja) {
				c.Margen = nil
				if n, err := strconv.ParseFloat(v, 64); err == nil {
					c.Margen = &n
				}
			}))
		})
	return []fyne.CanvasObject{
		selVert, editor.CampoRotulado(e.t("slides.text.margin"), selMargen),
	}
}

// confirmarPendiente guarda lo que quedaba escrito en un campo de un panel que ya no es el que
// toca: se ha elegido otra caja, y al quitarlo de la vista no pierde el foco solo.
func (e *Editor) confirmarPendiente() {
	c := e.pendiente
	if c == nil {
		return
	}
	if clave, _ := e.panelDe(); clave == e.clavePanel {
		return
	}
	e.pendiente = nil
	c.Confirmar()
}

// controlesImagen son «Reemplazar imagen…», el recorte, en % de cada lado, y las correcciones.
func (e *Editor) controlesImagen(c Caja) []fyne.CanvasObject {
	id := c.ID
	cambiar := editor.NuevoBotonPanel(iconos.EdCambiarImagen, e.t("slides.image.replace"), e.t("slides.image.replace"), func() {
		e.elegirImagen(func(src string) { e.reemplazarImagen(id, src) })
	})
	cambiar.Inerte = e.ctx.SoloLectura || e.ElegirImagen == nil
	obj := e.objetivo()
	objs := append([]fyne.CanvasObject{cambiar}, e.piezas().Recorte(func() dibujo.Recorte {
		if c := e.m.caja(obj, id); c != nil {
			if r := RecorteDe(*c); r != nil {
				return *r
			}
		}
		return dibujo.Recorte{}
	}, func(r dibujo.Recorte) { e.recortarImagen(obj, id, r) })...)
	return append(objs, e.piezas().Correcciones(c.Tono, func(tono string) {
		e.aplicarAspectoEn(obj, []string{id}, "", func(c *Caja) { c.Tono = tono })
	})...)
}

// campoEnlace es el enlace web del objeto.
func (e *Editor) campoEnlace(c Caja) fyne.CanvasObject {
	obj, ids := e.objetivo(), e.efectiva()
	return e.piezas().Enlace(c.Enlace, e.zona.Refresh, func(href string) {
		e.aplicarAspectoEn(obj, ids, "", func(c *Caja) { c.Enlace = href })
	})
}

// panelObjeto es el panel entero.
func (e *Editor) panelObjeto() fyne.CanvasObject {
	titulo := ui.NuevoRotulo(e.t("slides.object.format"), tema.TextoXS, ui.SemiNegrita, "text")
	objs := []fyne.CanvasObject{titulo}
	con, p := e.m.conector(e.activa, e.selCon), e.Primaria()
	switch {
	case con != nil && !e.patron:
		objs = append(objs, e.piezas().Trazo(dibujo.GrosorDe(con.Grosor, 2), con.Raya, e.ponerTrazo)...)
	case p == nil:
		objs = append(objs, ui.NuevoRotulo(e.t("slides.object.pick"), tema.TextoXS, ui.Normal, "text-subtle"))
	default:
		objs = append(objs, e.controlesDeCaja(*p)...)
	}
	return editor.PanelEnFila(objs...)
}

// controlesDeCaja son los de la clase de la caja principal y los que tienen todas.
func (e *Editor) controlesDeCaja(p Caja) []fyne.CanvasObject {
	z := e.piezas()
	var objs []fyne.CanvasObject
	switch claseDe(p) {
	case "shape":
		objs = z.Trazo(dibujo.GrosorDe(p.Grosor, dibujo.GrosorDeSerie(p.Forma)), p.Raya, e.ponerTrazo)
	case "text":
		objs = e.controlesTextoCaja(p)
	case "image":
		objs = e.controlesImagen(p)
	case "media":
		objs = e.controlesMedio(p)
	}
	if conAlternativa(p) && e.estrecho() {
		objs = append([]fyne.CanvasObject{e.campoAltEnPanel(p)}, objs...)
	}
	if seVoltea(p) {
		h, v := VolteoDe(p)
		objs = append(objs, z.Voltear(h, v, func(eje string) { e.Organizar("flip-" + eje) }))
	}
	objs = append(objs,
		z.Opacidad(OpacidadDe(p), func(v *float64) { e.aplicarAspecto("opacidad", func(c *Caja) { c.Opacidad = v }) }),
		z.Sombra(cierto(p.Sombra), func(v bool) { e.aplicarAspecto("", func(c *Caja) { c.Sombra = siCierto(v) }) }))
	if seVoltea(p) {
		objs = append(objs, z.Efectos(p.Resplandor, p.Suave,
			func(r string) { e.aplicarAspecto("", func(c *Caja) { ponerSi(seVoltea(*c), &c.Resplandor, r) }) },
			func(n float64) { e.aplicarAspecto("", func(c *Caja) { ponerSi(seVoltea(*c), &c.Suave, n) }) })...)
		objs = append(objs, z.Reflejo(p.Reflejo, func(r string) { e.aplicarAspecto("", func(c *Caja) { ponerSi(seVoltea(*c), &c.Reflejo, r) }) }),
			z.Interior(p.Interior, func(v string) { e.aplicarAspecto("", func(c *Caja) { ponerSi(seVoltea(*c), &c.Interior, v) }) }),
			z.Bisel(p.Bisel, func(v string) { e.aplicarAspecto("", func(c *Caja) { ponerSi(seVoltea(*c), &c.Bisel, v) }) }))
	}
	if !e.patron { // las cajas del patrón no se pulsan al presentar
		objs = append(objs, e.campoEnlace(p))
	}
	return objs
}

// ponerSi pone un valor si se puede: en una selección mezclada, los efectos solo van a lo que los lleva.
func ponerSi[T any](si bool, donde *T, v T) {
	if si {
		*donde = v
	}
}

// ---- imágenes ----

// elegirImagen abre el selector del sistema y pasa a `usar` la imagen ya reducida como al
// insertarla; lo que no se puede leer o no cabe, se dice y no se toca nada.
func (e *Editor) elegirImagen(usar func(src string)) {
	if e.ElegirImagen == nil || e.ctx.SoloLectura {
		return
	}
	editor.PedirImagen(e.ElegirImagen, func(src string, err error) {
		switch {
		case errors.Is(err, editor.ErrImagenGrande):
			e.avisar("slides.msg.imageTooBig", "insert.msg.imageTooBig.detail")
		case err != nil:
			e.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, e.t("insert.msg.imageReadFailed"), ""))
		default:
			usar(src)
		}
	})
}

// cambiarSiCabe aplica `f` si con él la presentación sigue cabiendo en un guardado.
func (e *Editor) cambiarSiCabe(f func(m *Modelo)) {
	if !e.cabeCon(f) {
		e.avisar("slides.msg.imageTooBig", "slides.msg.imageTooBig.detail")
		return
	}
	e.cambiar(func() { f(e.m) }, true)
}

// reemplazarImagen cambia la imagen de una caja sin tocar su sitio, su tamaño, su enlace ni
// sus animaciones. El recorte era de la otra imagen, y el texto alternativo también.
func (e *Editor) reemplazarImagen(id, src string) {
	obj := e.objetivo()
	e.cambiarSiCabe(func(m *Modelo) {
		m.cambiarCajas(obj, false, func(cs []Caja) []Caja {
			cs = slices.Clone(cs)
			for i := range cs {
				if cs[i].ID == id && cs[i].Tipo == "image" {
					cs[i].Src, cs[i].Recorte, cs[i].Alt, cs[i].Decorativa = src, nil, "", nil
				}
			}
			return cs
		})
	})
}

// recortarImagen recorta la imagen de una caja: solo cambia lo que se enseña, el original se
// queda entero en el documento.
func (e *Editor) recortarImagen(obj int, id string, r dibujo.Recorte) {
	c := e.m.caja(obj, id)
	if c == nil {
		return
	}
	img, ok := dibujo.Imagen(c.Src)
	if !ok {
		return
	}
	b := img.Bounds()
	e.cambiar(func() {
		*c = recortarCaja(*c, float64(b.Dx()), float64(b.Dy()), r, float64(AnchoEscenario), float64(e.m.AltoEscenario()))
		e.panelAlDia()
	}, true)
}

// ponerImagenFondo pone (o, con "", quita) la imagen de fondo de la diapositiva activa.
func (e *Editor) ponerImagenFondo(src string) {
	i := e.activa
	e.cambiarSiCabe(func(m *Modelo) {
		if m.valida(i) {
			m.Diapos[i].ImagenFondo = src
		}
	})
}

// segundosDe es un tiempo en ms como lo enseña el campo: en segundos, con dos decimales; sin
// tiempo propio (0), vacío.
func (e *Editor) segundosDe(ms int) string {
	if ms <= 0 {
		return ""
	}
	return e.piezas().Numero(dibujo.Redondo(float64(ms)/10) / 100)
}

// campoSegundos es `CampoSegundos`: un tiempo que se escribe en segundos y se guarda en ms.
// Vacío es lo de serie (0).
func (e *Editor) campoSegundos(rotulo, accesible string, ms, maximo int, inerte bool, poner func(ms int)) fyne.CanvasObject {
	campo := e.piezas().CampoCorto(accesible, "", e.segundosDe(ms), tema.Espacio(12), inerte, func(s string) (string, bool) {
		if s == "" {
			poner(0)
			return "", true
		}
		n, ok := editor.NumeroEscrito(s)
		if !ok {
			return "", false
		}
		nuevo := int(dibujo.Redondo(acotar(n*1000, 0, float64(maximo))))
		poner(nuevo)
		return e.segundosDe(nuevo), true
	})
	return editor.CampoRotulado(rotulo, campo.Campo)
}
