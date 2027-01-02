// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"slices"
	"strconv"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// # El panel «Proteger»
//
// Es `ProteccionPanel.tsx`: qué se bloquea —la diapositiva activa, el objeto elegido, el patrón
// con el tema— y con qué contraseña. La regla la cumple el servidor; aquí está el estado de la
// sesión, que en la web reparten `claveRef` y `state/proteccion.ts`.
//
// La contraseña no entra en el modelo —se guarda, se sirve a todo el que lee y queda en el
// historial—: viaja aparte con el guardado (`Sobre`), y el servidor guarda solo su hash.

// anchoClave es el `w-40` del campo de contraseña.
var anchoClave = tema.Espacio(40)

// alternarID añade el identificador a la lista o lo quita; vacía, sin campo (`alternarId`).
func alternarID(lista []string, id string) []string {
	if !slices.Contains(lista, id) {
		return append(slices.Clone(lista), id)
	}
	fuera := slices.DeleteFunc(slices.Clone(lista), func(x string) bool { return x == id })
	if len(fuera) == 0 {
		return nil
	}
	return fuera
}

// Sobre son las contraseñas que lleva el siguiente guardado (`sobreProteccion`): la vigente,
// que se vuelve a presentar en cada uno mientras dura la sesión, y la nueva, si se ha puesto.
func (e *Editor) Sobre() model.Proteccion {
	s := e.sobre.Copia()
	if s.Clave == "" {
		s.Clave = e.clave
	}
	return s
}

// presentarVigente deja en el siguiente guardado la contraseña con la que se autoriza un cambio
// que la sustituye o la quita. La primera que se dejó manda: es la que tiene el servidor.
func (e *Editor) presentarVigente() {
	if e.sobre.Clave == "" {
		e.sobre.Clave = e.clave
	}
}

// ponerClave cambia la contraseña de la protección: el servidor la recibe con la vigente.
func (e *Editor) ponerClave(clave string) {
	e.presentarVigente()
	e.sobre.PresentarNueva(model.AmbitoDiapos, clave)
	e.clave = clave
	e.m.Proteccion.TieneClave = siCierto(true)
}

// Proteger es `onProtect`: protege la presentación, con contraseña o sin ella. Sin contraseña,
// solo la salta su dueño.
func (e *Editor) Proteger(clave string) {
	if e.m.Proteccion != nil {
		return
	}
	e.cambiar(func() {
		e.m.Proteccion = &Proteccion{}
		if clave != "" {
			e.ponerClave(clave)
		}
	}, true)
}

// CambiarClave es `onPassword`.
func (e *Editor) CambiarClave(clave string) {
	if clave == "" || e.m.Proteccion == nil || !e.autorizado() {
		return
	}
	e.cambiar(func() { e.ponerClave(clave) }, true)
}

// Desbloquear es `onUnlock`: da por buena la contraseña hasta que el servidor diga lo
// contrario, que es quien la comprueba al guardar.
func (e *Editor) Desbloquear(clave string) {
	if clave == "" || e.ctx.SoloLectura {
		return
	}
	e.clave = clave
	e.anotarBase()
	e.recomponer()
	e.refrescarCinta()
}

// QuitarProteccion es `onOff`.
func (e *Editor) QuitarProteccion() {
	if e.m.Proteccion == nil || !e.autorizado() {
		return
	}
	e.cambiar(func() {
		e.presentarVigente()
		e.clave, e.sobre.Nuevas = "", nil
		e.m.Proteccion = nil
	}, true)
}

// cambiarProteccion aplica `f` a la protección, si quien edita puede.
func (e *Editor) cambiarProteccion(f func(p *Proteccion)) {
	if e.m.Proteccion == nil || !e.autorizado() {
		return
	}
	e.cambiar(func() { f(e.m.Proteccion) }, true)
}

// Adoptar vuelve a lo que tiene el servidor tras un cambio que ha rechazado. La contraseña se
// olvida: si no era esa, lo bloqueado vuelve a estarlo también aquí.
func (e *Editor) Adoptar(contenido string) {
	activa := e.activa
	e.clave, e.sobre = "", model.Proteccion{}
	if !e.Cargar(contenido) {
		e.ctx.SoloLectura = true
	}
	e.Elegir(min(activa, len(e.m.Diapos)-1))
}

// claveProteger es la forma del panel.
func (e *Editor) claveProteger() string {
	return "protect:" + comoJSON(e.m.Proteccion) + ":" + e.m.Diapos[e.activa].ID + ":" + e.sel + ":" +
		strconv.FormatBool(e.autorizado()) + ":" + strconv.FormatBool(e.ctx.SoloLectura || e.patron)
}

// campoClave es `Clave`: un campo de contraseña que entrega lo escrito con Intro o al salir de
// él, y se vacía.
func (e *Editor) campoClave(rotulo string, entregar func(string)) fyne.CanvasObject {
	campo := ui.NuevaEntrada(rotulo).ConPropia(editor.CampoCelda(ui.SueloTactil(altoCelda), tema.Espacio(1)))
	campo.Rotulo, campo.Ancho, campo.Radio = rotulo, anchoClave, tema.RadioSM
	campo.Contrasena(true)
	if e.ctx.SoloLectura {
		campo.Inerte(true)
		return campo
	}
	dar := func() {
		clave := campo.Texto()
		if clave == "" {
			return
		}
		campo.PonerTexto("") // antes de entregar: rehacer el panel le quita el foco y volvería aquí
		entregar(clave)
	}
	campo.AlEnfocar = func(enfocado bool) {
		if !enfocado {
			dar()
		}
	}
	campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		dar()
		return true
	}
	return campo
}

// panelProteger es el panel.
func (e *Editor) panelProteger() fyne.CanvasObject {
	ro, p := e.ctx.SoloLectura, e.m.Proteccion
	objs := []fyne.CanvasObject{ui.NuevoRotulo(e.t("slides.protect"), tema.TextoXS, ui.SemiNegrita, "text")}
	boton := func(clave string, f func()) *editor.BotonPanel {
		b := editor.NuevoBotonPanel(iconos.EdNinguno, e.t(clave), e.t(clave), f)
		b.Inerte = ro
		return b
	}
	if p == nil {
		return editor.PanelEnFila(append(objs, e.campoClave(e.t("slides.protect.password"), e.Proteger),
			boton("slides.protect.on", func() { e.Proteger("") }))...)
	}
	puede := e.autorizado() && !ro
	casilla := func(clave string, marcada, activa bool, f func(p *Proteccion)) *ui.Eleccion {
		c := ui.NuevaCasilla(e.t(clave), func(bool) { e.cambiarProteccion(f) })
		c.Marcada, c.Escalon = marcada, tema.TextoXS
		if !activa {
			c.Disable()
		}
		return c
	}
	diapo, sel := e.m.Diapos[e.activa].ID, e.sel
	objs = append(objs,
		casilla("slides.protect.slide", e.m.DiapoBloqueada(diapo), puede,
			func(p *Proteccion) { p.Diapos = alternarID(p.Diapos, diapo) }),
		casilla("slides.protect.box", sel != "" && e.m.CajaBloqueada(sel), puede && sel != "" && !e.patron,
			func(p *Proteccion) { p.Cajas = alternarID(p.Cajas, sel) }),
		casilla("slides.protect.master", verdad(p.Marco), puede,
			func(p *Proteccion) { p.Marco = siCierto(!verdad(p.Marco)) }))
	switch {
	case e.autorizado():
		objs = append(objs, e.campoClave(e.t("slides.protect.password"), e.CambiarClave),
			boton("slides.protect.off", e.QuitarProteccion))
	case verdad(p.TieneClave):
		objs = append(objs, e.campoClave(e.t("slides.protect.unlock"), e.Desbloquear))
	}
	return editor.PanelEnFila(objs...)
}
