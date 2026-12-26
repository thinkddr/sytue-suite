// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La papelera (Papelera.tsx): encontrar una nota, leerla sin sacarla, restaurarla o eliminarla
// para siempre. La página es `Papelera` (paneles.go).

// sinFiltroPapelera es hasta cuántas notas se ven sin campo para filtrarlas.
const sinFiltroPapelera = 8

// filtrarPapelera son las que llevan `q` en el título, el texto o el cuaderno. De una cifrada
// solo se mira el cuaderno: lo demás es lo que la clave protege.
func filtrarPapelera(notas []Nota, q string) []Nota {
	return slices.DeleteFunc(slices.Clone(notas), func(n Nota) bool {
		if n.Papelera != nil && buscar.Contiene(n.Papelera.Cuaderno, q) {
			return false
		}
		return n.Cifrada || !buscar.Contiene(n.Titulo, q) && !buscar.Contiene(resumenNota("", n.Contenido, len(n.Contenido)), q)
	})
}

// nadaConElFiltro es una página con notas que el filtro esconde todas: se dice y se ofrece
// quitarlo.
func nadaConElFiltro(tr *i18n.Translator, frase string, quitar func()) fyne.CanvasObject {
	e := ui.NuevoVacio(tr.T(frase, nil), "")
	e.Compacto = true
	e.Accion = ui.NuevoBoton(tr.T("filter.clear", nil), quitar).Con(ui.Secundario, ui.TallaSM)
	return e
}

func (p *Papelera) campoFiltro() *ui.Entrada {
	if p.campo == nil {
		p.campo = campoDeFiltro(p.tr.T("trash.filter", nil), &p.filtro, func() { llamar0(p.AlFiltrar) })
	}
	return p.campo
}

func (p *Papelera) vaciarFiltro() {
	p.filtro = ""
	if p.campo != nil {
		p.campo.PonerTexto("")
	}
	llamar0(p.AlFiltrar)
}

// nombre es el título de una nota o cómo empieza.
func (p *Papelera) nombre(n Nota) string {
	return cmp.Or(n.Titulo, resumenNota("", n.Contenido, maxResumen), p.tr.T("note.untitled", nil))
}

// leerDeLaPapelera abre una nota en solo lectura, con sus dos salidas. Una cifrada se lee si su
// cuaderno está abierto: en memoria, como las demás suyas.
func (p *Pantalla) leerDeLaPapelera(n Nota) {
	v, t := p.variante(), p.tr.T
	if n.Cifrada && n.Cuaderno == p.activo.ID && p.clave != nil {
		abierta := p.deNota(n.Crudo)
		abierta.Papelera = n.Papelera
		n = abierta
	}
	nombre := p.papelera.nombre(n)
	var cuerpo fyne.CanvasObject
	if n.Cifrada && n.Contenido == "" {
		nombre = t("crypto.locked", nil)
		cuerpo = ui.NuevoParrafo(t("crypto.unlockHint", nil), tema.TextoBase, ui.Normal, "text-muted", v)
	} else {
		tj := NuevaTarjeta(p.tr, n)
		tj.SoloLectura, tj.SinAcciones, tj.Tamano = true, true, p.lienzo.Tamano
		tj.Imagen, tj.Documento = p.lienzo.Imagen, p.lienzo.Documento
		tj.ImagenAdjunta, tj.SinBajar = p.lienzo.ImagenAdjunta, p.lienzo.SinBajar
		tj.AlDescargar = p.descargarAdjunto
		cuerpo = tj.cuerpoContenido(v)
		if len(n.Adjuntos) > 0 {
			cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(2)}, cuerpo, tj.bloqueAdjuntos(v))
		}
	}
	var d *ui.Dialogo
	restaurar := ui.NuevoBoton(t("trash.restore", nil), func() { d.Cerrar(); llamar1(p.papelera.AlRestaurar, n) })
	purgar := ui.NuevoBoton(t("trash.purge", nil), func() { d.Cerrar(); llamar1(p.papelera.AlPurgar, n) }).Con(ui.Fantasma, ui.TallaMD)
	d = ui.NuevoDialogo(nombre, container.New(ui.Columna{Hueco: tema.Espacio(3)},
		ui.NuevoParrafo(p.papelera.meta(n), tema.TextoXS, ui.Normal, "text-subtle", v), cuerpo)).
		Con(ui.DialogoLG, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, purgar, restaurar))
	p.mostrar(d)
}

// restaurar la devuelve a su cuaderno, y lo dice con el camino hasta ella. Fuera del hilo.
func (p *Pantalla) restaurar(n Nota) {
	if p.svc == nil {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	if err := p.svc.RestoreNote(ctx, n.ID); err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("trash.restoreFailed", nil), Motivo(err))
		return
	}
	cuaderno := ""
	if n.Papelera != nil {
		cuaderno = n.Papelera.Cuaderno
	}
	p.enHilo(func() {
		p.papelera.sacar(n.ID)
		p.Repintar()
		p.avisarConAccion(p.tr.T("trash.restored", i18n.Vars{"name": cmp.Or(cuaderno, p.tr.T("notebook.untitled", nil))}), "common.open", func() {
			p.abrirResultado(api.NoteHit{ID: n.ID, NotebookID: n.Cuaderno})
		})
	})
	p.cargarPapelera()
	// Vuelve a su cuaderno: si es el abierto, que se vea ya.
	p.releerNotas(ctx)
}

// sacar quita una nota de la lista sin esperar a volver a leerla.
func (p *Papelera) sacar(id string) {
	p.Notas = slices.DeleteFunc(slices.Clone(p.Notas), func(n Nota) bool { return n.ID == id })
	if len(p.Notas) == 0 {
		p.Fase = Vacia
	}
}

// purgar borra para siempre, con su confirmación: no hay vuelta atrás.
func (p *Pantalla) purgar(n Nota) {
	t := p.tr.T
	p.confirmar(t("trash.purge", nil), t("trash.purgeConfirm", nil), t("trash.purge", nil), func() {
		p.iniciar(func() { p.purgarYa(n) })
	})
}

// vecina es la nota de la fila siguiente a esa, o la anterior si es la última.
func (p *Papelera) vecina(id string) string {
	vistas := p.vistas()
	i := slices.IndexFunc(vistas, func(n Nota) bool { return n.ID == id })
	switch {
	case i < 0 || len(vistas) < 2:
		return ""
	case i+1 < len(vistas):
		return vistas[i+1].ID
	}
	return vistas[i-1].ID
}

// vistas son las que deja el filtro.
func (p *Papelera) vistas() []Nota {
	if p.filtrando() {
		return filtrarPapelera(p.Notas, p.filtro)
	}
	return p.Notas
}

func (p *Papelera) filtrando() bool { return p.filtro != "" && len(p.Notas) > sinFiltroPapelera }

func (p *Pantalla) purgarYa(n Nota) {
	if p.svc == nil {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	if err := p.svc.PurgeNote(ctx, n.ID); err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("trash.emptyFailed", i18n.Vars{"count": 1}), Motivo(err))
		return
	}
	p.enHilo(func() {
		vecina := p.papelera.vecina(n.ID)
		p.papelera.sacar(n.ID)
		p.Repintar()
		// La fila que tenía el foco ya no está: pasa a la que ocupa su sitio.
		if b := p.papelera.purgas[vecina]; b != nil && p.win != nil && p.win.Canvas().Overlays().Top() == nil {
			p.enfocar(b)
		}
		p.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito, p.tr.T("trash.emptied", i18n.Vars{"count": 1}), ""))
	})
}
