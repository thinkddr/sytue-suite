// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// La creación rápida (`CreacionRapida.tsx`): pulsar un hueco de la rejilla abre junto a él
// el título y «Guardar», sin el formulario; «Más opciones» pasa a él con lo escrito. En una
// ventana estrecha, y desde el «+» o el teclado, se abre el formulario.

// Hueco es el rato pulsado.
type Hueco struct{ inicio, fin time.Time }

// anclaHueco es dónde se pulsó. La pone la rejilla justo antes de avisar y la recoge la App;
// sin ella no hay junto a qué abrir el panel.
type anclaHueco struct {
	pos fyne.Position
	tam fyne.Size
}

func (p *Pantalla) anclarEn(o fyne.CanvasObject) {
	p.ancla = &anclaHueco{fyne.CurrentApp().Driver().AbsolutePositionForObject(o), o.Size()}
}

// abrirHueco abre la creación rápida, o el formulario si no toca.
func (a *App) abrirHueco(inicio, fin time.Time) {
	ancla := a.P.ancla
	a.P.ancla = nil
	c := a.lienzo()
	if ancla == nil || c == nil || ui.AreaUtil(c).Width < ui.Estrecho {
		a.abrirFormulario(Edicion{Inicio: inicio, Fin: fin})
		return
	}
	a.creacionRapida(c, *ancla, Hueco{inicio, fin})
}

func (a *App) creacionRapida(c fyne.Canvas, ancla anclaHueco, h Hueco) {
	a.cerrarVistaRapida()
	p := a.P
	util := tema.Espacio(80) - 2*(espacio3+tema.Borde)
	var e *ui.Emergente
	var guardar, mas *ui.Boton
	titulo := ui.NuevaEntrada(p.t("event.titlePlaceholder", nil))
	titulo.Rotulo = p.t("event.title", nil)
	// Un clic fuera recoge el panel; lo escrito se queda para el siguiente hueco, que es
	// lo que se suele estar pulsando: la hora de al lado.
	titulo.PonerTexto(a.tituloRapido)
	titulo.AlCambiar(func(s string) {
		a.tituloRapido = recortar(s, 500)
		guardar.Inerte = strings.TrimSpace(s) == ""
		guardar.Refresh()
	})
	enviar := func() {
		if guardar.Cargando || guardar.Inerte {
			return
		}
		guardar.Cargando, mas.Inerte = true, true
		guardar.Refresh()
		mas.Refresh()
		a.guardarRapido(strings.TrimSpace(a.tituloRapido), h, func(ok bool) {
			if ok {
				a.tituloRapido = ""
				e.Cerrar()
				a.Recargar()
				return
			}
			// Sigue abierto con lo escrito.
			guardar.Cargando, mas.Inerte = false, false
			guardar.Refresh()
			mas.Refresh()
		})
	}
	titulo.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyEscape {
			a.tituloRapido = ""
			e.Cerrar()
			return true
		}
		return intro(enviar)(k)
	}
	mas = ui.NuevoBoton(p.t("quick.more", nil), func() {
		t := a.tituloRapido
		a.tituloRapido = ""
		e.Cerrar()
		a.abrirFormulario(Edicion{Titulo: t, Inicio: h.inicio, Fin: h.fin})
	}).Con(ui.Fantasma, ui.TallaSM)
	guardar = ui.NuevoBoton(p.t("common.save", nil), enviar).Con(ui.Primario, ui.TallaSM)
	guardar.Inerte = strings.TrimSpace(a.tituloRapido) == ""

	contenido := container.New(&anchoFijo{Ancho: util}, container.New(ui.Columna{Hueco: espacio2},
		titulo, container.New(ui.Columna{}, a.detalleRapido(h, util)...),
		container.New(ui.FilaAuto{Hueco: espacio2, Derecha: 0}, mas, guardar)))
	e = ui.MostrarEmergenteEn(c, contenido, espacio3, func(ventana, tam fyne.Size) (fyne.Position, fyne.Size) {
		tam.Width = min(tam.Width, ventana.Width-2*MargenVistaRapida)
		return ColocarVistaRapida(ancla.pos, ancla.tam, tam, ventana), tam
	})
	e.Rotulo = p.t("event.newTitle", nil)
	e.AlRecogerse = func() {
		if a.vista == e {
			a.vista = nil
		}
		a.pintarHueco(nil)
	}
	a.vista = e
	a.pintarHueco(&h)
	c.Focus(titulo)
}

// detalleRapido es cuándo, y en qué calendario si hay más de uno.
func (a *App) detalleRapido(h Hueco, util float32) []fyne.CanvasObject {
	p := a.P
	out := []fyne.CanvasObject{textoXS(p.Cuando(h.inicio, h.fin, false), "text-muted", util, 0)}
	destinos := a.destinos()
	if len(destinos) > 1 {
		id := p.calendarioNuevos(destinos)
		for _, c := range destinos {
			if c.ID == id {
				out = append(out, textoXS(c.Title(), "text-muted", util, 1))
			}
		}
	}
	return out
}

// pintarHueco enseña el rato en la rejilla horaria, o lo quita. No repinta la pantalla.
func (a *App) pintarHueco(h *Hueco) {
	a.P.hueco = h
	if c := a.P.cuerpoHorario; c != nil {
		c.Refresh()
	}
}

// guardarRapido crea el evento con lo que dicen los ajustes, como el formulario recién
// abierto.
func (a *App) guardarRapido(titulo string, h Hueco, listo func(ok bool)) {
	p := a.P
	cal := p.calendarioNuevos(a.destinos())
	if cal == "" {
		a.avisar(ui.AvisoPeligro, "toast.selectCalendar")
		listo(false)
		return
	}
	e := Edicion{Titulo: titulo, Inicio: h.inicio, Fin: h.fin, Zona: p.nombreZona(), Recordatorios: &[]int{}}
	if r := p.ajustes().Recordatorio; r != nil {
		e.Recordatorios = &[]int{*r}
	}
	in := e.EntradaDe(p)
	a.escribir(func(ctx context.Context) error {
		_, err := a.Cal.CreateEvent(ctx, cal, in)
		return err
	}, func(err error) {
		if err != nil {
			a.avisar(ui.AvisoPeligro, "cal.error.saveEvent")
		} else {
			a.avisar(ui.AvisoExito, "toast.eventCreated")
		}
		listo(err == nil)
	})
}
