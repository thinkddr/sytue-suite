// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"maps"
	"slices"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Paridad web: Recordatorios.tsx. Los míos en todas las notas: los que ya pasaron, los de hoy
// y los que vienen. El servicio solo sabe de qué nota es cada uno —una cifrada no le deja ver
// ni el título—, así que los nombres se ponen aquí, con las notas ya leídas.

// estadoRecordadas es lo de la vista «Recordatorios»; los recordatorios son `p.recordatorios`,
// los mismos que pintan las notas.
type estadoRecordadas struct {
	fase  Fase
	notas map[string]Nota
}

// grupoRecordadas es un tramo de la vista con su rótulo.
type grupoRecordadas struct {
	clave string
	lista []api.NoteReminder
}

// porCuando reparte los recordatorios: los que ya pasaron, los que quedan hoy y los que vienen,
// cada grupo del más cercano en el tiempo al que menos y sin los grupos vacíos. Uno de «todo el
// día» es de su día entero: no está vencido porque hayan dado las nueve.
func porCuando(rs []api.NoteReminder, ahora time.Time) []grupoRecordadas {
	enOrden := slices.SortedStableFunc(slices.Values(rs), func(a, b api.NoteReminder) int {
		return cmp.Or(a.DueAt.Compare(b.DueAt), cmp.Compare(a.NoteID, b.NoteID))
	})
	grupos := []grupoRecordadas{{clave: "reminders.overdue"}, {clave: "daily.today"}, {clave: "reminders.upcoming"}}
	hoy := ahora.Format(time.DateOnly)
	for _, r := range enOrden {
		dia, i := r.DueAt.In(ahora.Location()).Format(time.DateOnly), 2
		switch {
		case r.AllDay && dia < hoy, !r.AllDay && r.DueAt.Before(ahora):
			i = 0
		case dia == hoy:
			i = 1
		}
		grupos[i].lista = append(grupos[i].lista, r)
	}
	return slices.DeleteFunc(grupos, func(g grupoRecordadas) bool { return len(g.lista) == 0 })
}

// recargarRecordadas vuelve a pedir los recordatorios y las notas de las que son.
func (p *Pantalla) recargarRecordadas() {
	p.recordadas = estadoRecordadas{fase: Cargando}
	p.iniciar(p.cargarRecordadas)
}

// cargarRecordadas pide las notas de cada cuaderno UNA vez. Un cuaderno que no llega —dejaron
// de compartirlo— no tumba los demás; si no llega ninguno, sí se dice. Fuera del hilo.
func (p *Pantalla) cargarRecordadas() {
	poner := func(e estadoRecordadas) { p.enHilo(func() { p.recordadas = e; p.Repintar() }) }
	if p.svc == nil || !p.hayRed() {
		poner(estadoRecordadas{fase: SinConexion})
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	rs, err := p.svc.ListReminders(ctx)
	if err != nil {
		poner(estadoRecordadas{fase: FaseDe(err, p.hayRed(), 0)})
		return
	}
	mios, cuadernos := map[string]api.NoteReminder{}, map[string]bool{}
	for _, r := range rs {
		mios[r.NoteID], cuadernos[r.NotebookID] = r, true
	}
	var mu sync.Mutex
	notas := map[string]Nota{}
	var fallo error
	hechos, _ := ui.EnTandas(slices.Sorted(maps.Keys(cuadernos)), func(id string) error {
		ns, err := p.svc.ListNotes(ctx, id)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			fallo = err
			return err
		}
		for _, n := range ns {
			if _, ok := mios[n.ID]; ok {
				notas[n.ID] = DeNota(n)
			}
		}
		return nil
	}, ui.EnParalelo)
	if len(cuadernos) > 0 && len(hechos) == 0 {
		poner(estadoRecordadas{fase: FaseDe(fallo, p.hayRed(), 0)})
		return
	}
	p.enHilo(func() {
		p.ponerRecordatorios(mios)
		p.recordadas = estadoRecordadas{fase: Exito, notas: notas}
		p.Repintar()
	})
}

// notaRecordada es la nota de un recordatorio: la del cuaderno abierto si es de él, que además
// está descifrada, o la que se leyó al entrar.
func (p *Pantalla) notaRecordada(id string) (Nota, bool) {
	if n, ok := p.nota(id); ok {
		return n, true
	}
	n, ok := p.recordadas.notas[id]
	return n, ok
}

// vistaRecordatorios es la página.
func (p *Pantalla) vistaRecordatorios(v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	var cuerpo fyne.CanvasObject
	switch p.recordadas.fase {
	case Cargando:
		cuerpo = filasDeCarga(FilasEsqueletoTareas, 1)
	case Fallo:
		cuerpo = falloDePagina(p.tr, func() { p.recargarRecordadas(); p.Repintar() })
	case SinConexion:
		cuerpo = fraseVacia(t("offline.status", nil), v)
	case SinSesion:
		cuerpo = fraseVacia(t("error.sessionExpired", nil), v)
	case Prohibida:
		cuerpo = fraseVacia(t("forbidden.title", nil), v)
	case Exito, Vacia:
		if len(p.recordatorios) == 0 {
			cuerpo = vacioDePagina(p.tr, vacioPagina{
				glifo: iconos.Trazo(iconos.Campana, ui.LadoGlifoVacio, "text-subtle", v), frase: "reminders.empty", pista: "reminders.emptyHint",
			})
			break
		}
		grupos := porCuando(slices.Collect(maps.Values(p.recordatorios)), time.Now())
		bloques := make([]fyne.CanvasObject, 0, len(grupos))
		for _, g := range grupos {
			filas := make([]fyne.CanvasObject, len(g.lista))
			for i, r := range g.lista {
				filas[i] = p.filaRecordada(r, v)
			}
			rotulo := rotuloGrupo(t(g.clave, nil), v)
			if g.clave == "reminders.overdue" {
				rotulo = lineaTok(t(g.clave, nil), tema.TextoXS, ui.Medio, "warning-text", v)
			}
			bloques = append(bloques, container.New(ui.Columna{Hueco: tema.Espacio(1)}, rotulo, filasDePagina(filas...)))
		}
		cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(6)}, bloques...)
	}
	return paginaDe(t("reminders.title", nil), nil, cuerpo, v)
}

// filaRecordada es un recordatorio: la campana, la nota —que se abre— con su cuaderno debajo,
// y la fecha, que abre el diálogo para cambiarla o quitarla.
func (p *Pantalla) filaRecordada(r api.NoteReminder, v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	n, hay := p.notaRecordada(r.NoteID)
	titulo := t("note.untitled", nil)
	if hay && n.Cifrada {
		titulo = t("reminders.locked", nil)
	} else if s := p.resumenNota(n); hay && s != "" {
		titulo = s
	}
	boton := NuevoBotonTitulo(titulo, "text", titulo, func() {
		p.abrirResultado(api.NoteHit{ID: r.NoteID, NotebookID: r.NotebookID})
	}).ConLetra(tema.TextoBase, ui.Normal)
	texto := []fyne.CanvasObject{container.New(tituloDeFila{}, boton)}
	if i := slices.IndexFunc(p.cuadernos, func(c Cuaderno) bool { return c.ID == r.NotebookID }); i >= 0 {
		var de []fyne.CanvasObject
		if c, ok := p.colorDeCuaderno(r.NotebookID); ok {
			de = append(de, puntoCuaderno(c))
		}
		de = append(de, lineaTok(cmp.Or(p.cuadernos[i].Titulo, t("notebook.untitled", nil)), tema.TextoXS, ui.Normal, "text-subtle", v))
		texto = append(texto, container.New(&filaElastica{hueco: tema.Espacio(1.5), elastico: len(de) - 1, encoger: true}, de...))
	}
	var cambiar func()
	if hay && p.hayRed() {
		cambiar = func() { p.dialogoRecordatorio(n) }
	}
	return container.New(ui.Margen{Arr: tema.Espacio(1.5), Abj: tema.Espacio(1.5), Izq: tema.Espacio(2), Der: tema.Espacio(2)},
		container.New(&filaElastica{hueco: tema.Espacio(2), elastico: 1},
			celdaFila(Icono(iconos.Campana, GlifoLista, "text-subtle", v)),
			container.New(ui.Columna{}, texto...),
			indicadorRecordatorio(p.tr, r, cambiar, v)))
}
