// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// JUNTAR VARIAS NOTAS EN UNA (`juntarNotas` de la web, con los mismos casos en
// `testdata/juntar.json`). La primera en el orden en que se ven se queda, con su id, sus
// etiquetas y sus marcas; lo de las demás va detrás y ellas, a la papelera.

// notaAJuntar es lo que hace falta de cada una.
type notaAJuntar struct {
	Kind, Title, Content string
	Checked, Cancelled   bool
}

// juntarNotas son el título y el cuerpo de la nota junta: el título de las demás va de
// encabezado, y una tarea es una casilla.
func juntarNotas(notas []notaAJuntar) (titulo, contenido string) {
	if len(notas) == 0 {
		return "", ""
	}
	var b strings.Builder
	b.WriteString(enBloques(notas[0].Content))
	for _, n := range notas[1:] {
		t := strings.TrimSpace(n.Title)
		switch {
		case n.Kind == "todo":
			b.WriteString(casillaHTML(t, n.Checked || n.Cancelled, n.Cancelled))
		case t != "":
			b.WriteString("<h2>" + htmltext.Escape(t) + "</h2>")
		}
		b.WriteString(enBloques(n.Content))
	}
	return notas[0].Title, b.String()
}

// casillaHTML es una fila de tarea como la escribe el editor.
func casillaHTML(texto string, marcada, tachada bool) string {
	s := htmltext.Escape(texto)
	if tachada {
		s = "<s>" + s + "</s>"
	}
	c := ""
	if marcada {
		c = " checked"
	}
	return `<div class="task-row"><input type="checkbox"` + c + `> <span>` + s + `</span></div>`
}

// enBloques mete en un `<div>` el texto suelto de la raíz: pegado a otra nota se juntaría con
// la línea de al lado.
func enBloques(fuente string) string {
	nodos, err := fragmento(fuente)
	if err != nil {
		return fuente
	}
	var b strings.Builder
	suelto := false
	for _, n := range nodos {
		bloque := esBloqueMd(n)
		if !bloque && !suelto && n.Type == html.TextNode && strings.TrimSpace(n.Data) == "" {
			continue // el blanco entre dos bloques no es una línea
		}
		if bloque == suelto {
			b.WriteString(map[bool]string{true: "</div>", false: "<div>"}[suelto])
			suelto = !suelto
		}
		if html.Render(&b, n) != nil {
			return fuente
		}
	}
	if suelto {
		b.WriteString("</div>")
	}
	return b.String()
}

// sePuedenJuntar: dos o más, de texto o tareas, legibles y sin proteger.
func sePuedenJuntar(notas []Nota) bool {
	return len(notas) > 1 && !slices.ContainsFunc(notas, func(n Nota) bool {
		return n.Tipo != "text" && n.Tipo != "todo" || n.Cifrada || n.Protegida()
	})
}

// parcheDeJuntar es lo que cambia en la primera. `cabe` es falso si los adjuntos sumados no
// caben en una nota.
func (p *Pantalla) parcheDeJuntar(notas []Nota) (pa Parche, cabe bool, err error) {
	lista := make([]notaAJuntar, len(notas))
	adjuntos, enlaces := slices.Clone(notas[0].Adjuntos), slices.Clone(notas[0].Enlaces)
	for i, n := range notas {
		lista[i] = notaAJuntar{Kind: n.Tipo, Title: n.Titulo, Content: n.Contenido, Checked: n.Marcada, Cancelled: n.Cancelada}
		for _, a := range n.Adjuntos {
			if !slices.ContainsFunc(adjuntos, func(x Adjunto) bool { return x.ID == a.ID }) {
				adjuntos = append(adjuntos, a)
			}
		}
		for _, l := range n.Enlaces {
			if l.TargetKind != "note" && !slices.ContainsFunc(enlaces, func(x api.NoteLink) bool { return x.TargetID == l.TargetID }) {
				enlaces = append(enlaces, l)
			}
		}
	}
	titulo, contenido := juntarNotas(lista)
	pa = Parche{Tipo: new("text"), Titulo: &titulo, Contenido: &contenido}
	if notas[0].Tipo == "todo" { // un texto no tiene casilla
		pa.Marcada, pa.Cancelada = new(false), new(false)
	}
	if len(adjuntos) > len(notas[0].Adjuntos) {
		if pa.Datos, err = conAdjuntos(notas[0].Datos, adjuntos); err != nil {
			return pa, true, err
		}
		if len(pa.Datos) > MaxDatosNota {
			return pa, false, nil
		}
	}
	if !p.activo.Cifrado {
		pa.Enlaces = enlacesSincronizados(api.Note{ID: notas[0].ID, Links: enlaces}, Leer(contenido), p.AppURL)
	}
	return pa, true, nil
}

// regrupar es a dónde va lo agrupado bajo las que se van: bajo la primera. La primera, y lo
// que la lleva dentro, no pueden colgar de ella misma: suben a donde colgaba la que se va.
func regrupar(notas []Nota, primera string, quitadas map[string]bool) []posicionNota {
	padre := make(map[string]string, len(notas))
	for _, n := range notas {
		padre[n.ID] = n.Grupo
	}
	encima := map[string]bool{}
	for id := primera; id != "" && !encima[id]; id = padre[id] {
		encima[id] = true
	}
	var out []posicionNota
	for _, n := range notas {
		if quitadas[n.ID] || !quitadas[n.Grupo] {
			continue
		}
		destino := primera
		if encima[n.ID] {
			destino = padre[n.Grupo]
			for vueltas := 0; quitadas[destino] && vueltas < len(notas); vueltas++ {
				destino = padre[destino]
			}
		}
		pos := posicionDe(n.Crudo)
		pos.GroupID = nil
		if destino != "" {
			pos.GroupID = &destino
		}
		out = append(out, posicionNota{n.ID, pos})
	}
	return out
}

// juntarElegidas guarda primero la nota junta y, solo si ha salido, manda las demás a la
// papelera: un corte a mitad deja texto repetido, nunca perdido. Fuera del hilo.
func (p *Pantalla) juntarElegidas(l *loteNotas, elegidas []Nota) {
	var (
		pa   Parche
		cabe bool
		err  error
		mias []Nota
	)
	p.enHiloEsperar(func() {
		pa, cabe, err = p.parcheDeJuntar(elegidas)
		mias = p.notas
	})
	switch {
	case err != nil:
		p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), "")
		return
	case !cabe:
		p.avisar(ui.AvisoPeligro, p.tr.T("editor.attachTooLarge", nil), "")
		return
	}
	primera := elegidas[0]
	vuelta := previoConTipo(primera)
	ocupar := func(si bool) { p.enHilo(func() { l.ocupado = si; p.pintarLote() }) }
	ocupar(true)
	err = p.guardarNota(primera.ID, pa)
	ocupar(false)
	if err != nil {
		return // ya lo ha dicho quien guarda
	}
	hechas := p.enLote(l, elegidas[1:], p.aLaPapelera)
	quitadas := map[string]bool{}
	for _, n := range hechas {
		quitadas[n.ID] = true
	}
	destinos := regrupar(mias, primera.ID, quitadas)
	antes := make([]posicionNota, len(destinos))
	for i, d := range destinos {
		k := slices.IndexFunc(mias, func(n Nota) bool { return n.ID == d.id })
		antes[i] = posicionNota{d.id, posicionDe(mias[k].Crudo)}
	}
	if len(destinos) > 0 {
		_ = p.colocarVarias(destinos, false)
	}
	nombre := cmp.Or(strings.TrimSpace(primera.Titulo), p.tr.T("note.untitled", nil))
	p.registrarLote(l, "history.merge", p.tr.T("select.merged", i18n.Vars{"name": nombre}),
		func() error {
			if err := p.repetir(hechas, func(n Nota) error { return p.deLaPapelera(n.ID) }); err != nil {
				return err
			}
			if len(antes) > 0 {
				if err := p.colocarVarias(antes, false); err != nil {
					return err
				}
			}
			return p.guardarNota(primera.ID, vuelta)
		},
		func() error {
			if err := p.guardarNota(primera.ID, pa); err != nil {
				return err
			}
			if err := p.repetir(hechas, func(n Nota) error { return p.aLaPapelera(n.ID) }); err != nil {
				return err
			}
			if len(destinos) > 0 {
				return p.colocarVarias(destinos, false)
			}
			return nil
		})
}

// previoConTipo es el parche que devuelve la nota a como está, también su tipo.
func previoConTipo(n Nota) Parche {
	pa := previo(baseEnClaro(n))
	pa.Tipo = new(n.Tipo)
	if pa.Datos == nil {
		pa.Datos = json.RawMessage("{}") // nil sería «no lo toques», y puede haber ganado adjuntos
	}
	return pa
}
