// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Los conjuntos de calendarios del menú (`Conjuntos.tsx`): una selección con nombre.
// Pulsarla enciende esos calendarios y apaga los demás; el «+» guarda los que hay a la
// vista.

// seccionConjuntos es la sección del menú.
func (p *Pantalla) seccionConjuntos() *ui.SeccionLateral {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	s := ui.NuevaSeccionLateral(p.t("sets.title", nil))
	visibles := p.aLaVista()
	guardar := ui.NuevaAccionLateralCon(p.t("sets.save", nil), iconos.Trazo(iconos.Mas, 16, "sidebar-fg-muted", v), p.AlGuardarConjunto)
	guardar.Inerte = len(visibles) == 0
	s.Acciones = append(s.Acciones, guardar)
	if len(p.Conjuntos) == 0 {
		s.Filas = []fyne.CanvasObject{container.New(ui.Margen{Izq: espacio2p5, Der: espacio2p5, Arr: espacio1, Abj: espacio1},
			ui.NuevoParrafo(p.t("sets.hint", nil), tema.TextoSM, ui.Normal, "sidebar-fg-muted", v))}
		return s
	}
	for _, c := range p.Conjuntos {
		f := ui.NuevaFilaLateral(c.Nombre, iconos.Trazo(iconos.Rejilla, ui.GlifoMenu, "sidebar-fg", v).Objeto(),
			func() { p.AlPonerConjunto(c.Calendarios) })
		// Es la selección de ahora: se marca, como la carpeta abierta de Mail.
		f.Activa = len(c.Calendarios) == len(visibles) && !slices.ContainsFunc(c.Calendarios, func(id string) bool { return !slices.Contains(visibles, id) })
		f.Accion = ui.NuevaAccionLateralCon(p.t("sets.remove", i18n.Vars{"name": c.Nombre}),
			iconos.Trazo(iconos.Papelera, 14, "sidebar-fg-muted", v), func() { p.AlQuitarConjunto(c.Nombre) })
		s.Filas = append(s.Filas, f)
	}
	return s
}

// aLaVista son los ids de los calendarios encendidos, propios y compartidos.
func (p *Pantalla) aLaVista() []string {
	var out []string
	for _, c := range slices.Concat(p.Calendarios, p.Compartidos) {
		if p.visible(c.ID) {
			out = append(out, c.ID)
		}
	}
	return out
}

// restaurarConjuntos lee los de quien acaba de entrar. Sin almacén no se ofrecen: guardar
// algo que se pierde al cerrar la ventana es peor que no poder.
func (a *App) restaurarConjuntos() {
	a.P.Conjuntos, a.P.ConConjuntos = nil, a.Almacen != nil
	if a.Almacen != nil {
		a.P.Conjuntos = LeerConjuntos(a.Almacen.Leer(ClaveConjuntos))
	}
}

func (a *App) ponerConjuntos(l []Conjunto) {
	if a.vida.Err() != nil || a.Almacen == nil {
		return
	}
	a.P.Conjuntos = l
	a.Almacen.Poner(ClaveConjuntos, textoLista(l))
	a.pintar()
}

// ponerConjunto enciende esos calendarios y apaga los demás. Se recuerda como cualquier
// casilla.
func (a *App) ponerConjunto(ids []string) {
	if a.vida.Err() != nil {
		return
	}
	p := a.P
	p.Visibles = map[string]bool{}
	for _, c := range a.todos() {
		p.Visibles[c.ID] = slices.Contains(ids, c.ID)
	}
	a.guardarOcultos()
	a.cargarEventos()
}

// quitarConjunto lo quita y deja volver: en el sitio donde estaba.
func (a *App) quitarConjunto(nombre string) {
	antes := a.P.Conjuntos
	a.ponerConjuntos(sinNombre(antes, nombre))
	a.avisarTextoConDeshacer(a.P.t("sets.removed", i18n.Vars{"name": nombre}), func() { a.ponerConjuntos(antes) })
}

// guardarConjunto pide el nombre y guarda los calendarios que hay a la vista.
func (a *App) guardarConjunto() {
	lienzo := a.lienzo()
	ids := a.P.aLaVista()
	if lienzo == nil || len(ids) == 0 {
		return
	}
	p := a.P
	p.cajonAbierto = false
	a.pintar()
	var d *ui.Dialogo
	var guardar *ui.Boton
	nombre := ui.NuevaEntrada("")
	grupo := nuevoGrupoVivo(p.t("sets.name", nil), true, nombre, "")
	enviar := func() {
		n := strings.TrimSpace(recortar(strings.TrimSpace(nombre.Texto()), MaxNombre))
		if n == "" {
			return
		}
		lista, ok := conNombre(p.Conjuntos, Conjunto{Nombre: n, Calendarios: ids}, MaxConjuntos)
		if !ok {
			nombre.Invalida = true
			grupo.poner(p.t("sets.full", nil))
			return
		}
		d.Cerrar()
		a.ponerConjuntos(lista)
	}
	nombre.AlCambiar(func(s string) {
		guardar.Inerte = strings.TrimSpace(s) == ""
		guardar.Refresh()
	})
	nombre.AlTeclear = intro(enviar)
	guardar = ui.NuevoBoton(p.t("common.save", nil), enviar).Con(ui.Primario, ui.TallaMD)
	guardar.Inerte = true
	cancelar := ui.NuevoBoton(p.t("common.cancel", nil), func() { d.Cerrar() }).Con(ui.Secundario, ui.TallaMD)
	d = ui.NuevoDialogo(p.t("sets.save", nil), grupo.c).
		Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, guardar))
	d.RotuloCerrar = p.t("common.close", nil)
	a.mostrarDialogo(d, lienzo)
	lienzo.Focus(nombre)
}
