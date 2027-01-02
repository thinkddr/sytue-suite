// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/color"
	"maps"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El panel «Actividad» (`ActividadPanel.tsx`), solo del propietario: quién cambió qué y
// cuándo en el documento. Una página de operaciones a la vez, con «Cargar más», y filtros por
// persona y por tipo sobre lo ya cargado. Nunca enseña el contenido de lo escrito: el
// servicio no lo manda.

// tiposActividad son los tipos de operación que enseña el filtro, en el orden del selector
// (`TIPOS_ACTIVIDAD`).
var tiposActividad = []string{"insert", "delete", "set", "patch"}

// panelActividad es lo cargado y lo elegido desde que se abrió el panel: cerrarlo y
// volverlo a abrir pide la lista de nuevo, como en la web.
type panelActividad struct {
	c *Contexto

	entradas  []api.DocActividad
	nombres   map[string]string
	siguiente int64
	cargando  bool
	fallo     bool
	persona   string // el `sub` elegido; vacío, todas
	tipo      string // vacío, todos

	porPersona, porTipo *ui.Selector
	columna             *fyne.Container
	desliz              *container.Scroll
	objeto              fyne.CanvasObject
}

// panelDeActividad es el del contexto: se monta, y pide la primera página, la primera vez que
// se pinta desde que se abrió ([Contexto.AbrirPanel] lo suelta).
func (c *Contexto) panelDeActividad() fyne.CanvasObject {
	if c.actividad == nil {
		c.actividad = nuevoPanelActividad(c)
	}
	return c.actividad.objeto
}

func nuevoPanelActividad(c *Contexto) *panelActividad {
	p := &panelActividad{c: c, nombres: map[string]string{}}
	p.porPersona = ui.NuevoSelector(nil, func(i int) {
		p.persona = ""
		if autores := api.Autores(p.entradas); i > 0 && i <= len(autores) {
			p.persona = autores[i-1]
		}
		p.pintar()
	})
	tipos := make([]string, 0, 1+len(tiposActividad))
	tipos = append(tipos, c.Traducir("activity.allKinds"))
	for _, k := range tiposActividad {
		tipos = append(tipos, c.Traducir("activity.kind."+k))
	}
	p.porTipo = ui.NuevoSelector(tipos, func(i int) {
		p.tipo = ""
		if i > 0 {
			p.tipo = tiposActividad[i-1]
		}
		p.pintar()
	})
	p.porPersona.Talla, p.porTipo.Talla = ui.CampoSM, ui.CampoSM
	p.porPersona.Rotulo, p.porTipo.Rotulo = c.Traducir("activity.person"), c.Traducir("activity.kind")
	p.columna = container.New(ui.Columna{Hueco: tema.Espacio(3)})
	p.desliz = container.NewVScroll(nil)
	p.desliz.Content = container.New(cuerpoHoja{ui.MargenXY(MargenPanel, MargenPanel), p.desliz}, p.columna)
	// Las cajas llevan el color ya resuelto: al cambiar de tema en caliente se rehacen.
	p.objeto = ui.RehacerConElTema(p.desliz, p.pintar)
	p.cargar(0)
	return p
}

// cargar pide la página de detrás de `antesDe`; 0, la primera.
func (p *panelActividad) cargar(antesDe int64) {
	p.cargando, p.fallo = true, false
	p.pintar()
	p.c.Actividad(antesDe, func(pag api.PaginaActividad, err error) {
		p.cargando, p.fallo = false, err != nil
		if err == nil {
			p.entradas, p.siguiente = append(p.entradas, pag.Entradas...), pag.Siguiente
			maps.Copy(p.nombres, pag.Nombres)
		}
		p.pintar()
	})
}

// visibles son las entradas de la persona y el tipo elegidos (`filtrarActividad`).
func (p *panelActividad) visibles() []api.DocActividad {
	var out []api.DocActividad
	for _, e := range p.entradas {
		if (p.persona == "" || e.AuthorSub == p.persona) && (p.tipo == "" || e.Kind == p.tipo) {
			out = append(out, e)
		}
	}
	return out
}

// pintar rehace la columna con el estado de ahora; los dos selectores son siempre los mismos.
func (p *panelActividad) pintar() {
	t, v := p.c.Traducir, tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	autores := api.Autores(p.entradas)
	personas := make([]string, 0, 1+len(autores))
	personas = append(personas, t("activity.allPeople"))
	for _, sub := range autores {
		personas = append(personas, api.AutorActividad(sub, p.nombres))
	}
	if !slices.Equal(personas, p.porPersona.Opciones) {
		p.porPersona.Opciones = personas
		p.porPersona.Refresh()
	}
	parrafo := func(clave, token string) fyne.CanvasObject {
		return ui.NuevoParrafo(t(clave), tema.TextoSM, ui.Normal, token, v)
	}
	bloques := []fyne.CanvasObject{container.New(ui.Columna{Hueco: tema.Espacio(2)},
		ui.GrupoCampo(t("activity.person"), false, p.porPersona, "", ""),
		ui.GrupoCampo(t("activity.kind"), false, p.porTipo, "", ""))}
	switch visibles := p.visibles(); {
	case p.fallo:
		bloques = append(bloques, parrafo("audit.error", "danger-text"))
	case len(visibles) > 0:
		tarjetas := make([]fyne.CanvasObject, len(visibles))
		for i, e := range visibles {
			tarjetas[i] = p.tarjeta(e, v)
		}
		bloques = append(bloques, container.New(ui.Columna{Hueco: tema.Espacio(2)}, tarjetas...))
	case p.cargando:
		bloques = append(bloques, parrafo("activity.loading", "text-muted"))
	case len(p.entradas) == 0:
		bloques = append(bloques, parrafo("audit.empty", "text-muted"))
	default:
		bloques = append(bloques, parrafo("activity.noMatch", "text-muted"))
	}
	pedir := func(clave string) *ui.Boton {
		return ui.NuevoBoton(t(clave), func() { p.cargar(p.siguiente) }).Con(ui.Fantasma, ui.TallaSM)
	}
	switch {
	case p.fallo: // vuelve a pedir la página que falló, sin perder lo ya cargado
		bloques = append(bloques, pedir("activity.retry"))
	case p.siguiente > 0 && p.cargando:
		mas := pedir("activity.loading")
		mas.Inerte = true
		bloques = append(bloques, mas)
	case p.siguiente > 0:
		bloques = append(bloques, pedir("activity.more"))
	}
	p.columna.Objects = bloques
	p.desliz.Refresh()
}

// tarjeta es una entrada (`rounded-md border p-2`): quién y cuándo y, debajo, qué tocó.
func (p *panelActividad) tarjeta(e api.DocActividad, v tema.Variante) fyne.CanvasObject {
	autor := ui.NuevoRotulo(api.AutorActividad(e.AuthorSub, p.nombres), tema.TextoXS, ui.SemiNegrita, "text")
	autor.Truncar = true
	fecha := ui.NuevoRotulo(i18n.FormatDateTime(p.c.Loc, e.At.Local()), tema.Texto2XS, ui.Normal, "text-subtle")
	tipo := e.Kind
	if slices.Contains(tiposActividad, tipo) {
		tipo = p.c.Traducir("activity.kind." + tipo)
	}
	que := tipo + " · " + e.QueToco() + " ×" + strconv.Itoa(e.Count)
	return TarjetaComentario(ui.NuevaCaja(color.NRGBA{}, tema.Color("border", v), tema.RadioMD).ConTrazo(),
		container.New(ui.Columna{Hueco: tema.Espacio(1)},
			// `items-baseline gap-1.5` con la fecha a la derecha (`ml-auto pl-1.5`).
			container.New(ui.FilaAuto{Hueco: tema.Espacio(3), Partir: true, Elastico: 1, Derecha: 2}, autor,
				ConArriba(LineaBase(tema.TextoXS)-LineaBase(tema.Texto2XS), fecha)),
			ui.NuevoParrafo(que, tema.TextoXS, ui.Normal, "text-muted", v)))
}
