// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Los comentarios de una presentación, como `slides/anclaDiapo.ts` de la web: cada hilo va con su
// diapositiva, que se guarda por su id para que la siga aunque cambie de sitio. El panel es el
// de los tres editores (`editor.Comentarios`).

// rotuloDiapo es «Diapositiva n».
func (e *Editor) rotuloDiapo(n int) string { return e.ctx.Traducir("slides.number", i18n.Vars{"n": n}) }

// anclaActiva es la diapositiva en la que se está.
func (e *Editor) anclaActiva() api.AnclaDiapo {
	if !e.m.valida(e.activa) {
		return api.AnclaDiapo{}
	}
	return api.AnclaDiapo{Diapo: e.m.Diapos[e.activa].ID, Text: e.rotuloDiapo(e.activa + 1)}
}

// indiceDe es el sitio de la diapositiva con ese id, o -1.
func (m *Modelo) indiceDe(id string) int {
	return slices.IndexFunc(m.Diapos, func(d Diapo) bool { return id != "" && d.ID == id })
}

// panelComentarios monta, la primera vez, los hilos de la presentación; después, si las
// diapositivas han cambiado de sitio, pone al día en cuál está cada uno.
func (a *App) panelComentarios(ab *abierta) fyne.CanvasObject {
	ed := ab.ed
	orden := make([]string, len(ed.m.Diapos))
	for i, d := range ed.m.Diapos {
		orden[i] = d.ID
	}
	if ab.comentarios == nil {
		ab.comentarios = editor.NuevosComentarios(editor.FuenteComentarios{
			T: ed.t, Loc: a.Idioma, Svc: a.portada.Svc, ID: ab.id, Lanzar: a.lanzar, Plazo: a.Plazo,
			Avisos: a.avisos, Dir: a.Directorio, SinRed: func() bool { return ab.ctx.SinRed },
			Diapo: func(x api.AnclaDiapo) string {
				if i := ed.m.indiceDe(x.Diapo); i >= 0 {
					return ed.rotuloDiapo(i + 1)
				}
				return ""
			},
			IrADiapo:    func(x api.AnclaDiapo) { ed.irADiapo(x.Diapo) },
			DiapoActiva: ed.anclaActiva,
		})
	} else if !slices.Equal(orden, ab.orden) {
		ab.comentarios.Repintar()
	}
	ab.orden = orden
	return ab.comentarios.Objeto()
}

// preguntarComentario es «Nuevo comentario» de la cinta: va a la diapositiva en la que se estaba al
// preguntar, y abre el panel para verlo.
func (a *App) preguntarComentario(ab *abierta) {
	ancla := ab.ed.anclaActiva()
	nuevo := editor.NuevoComentario{
		Ctx: ab.ctx, Avisos: a.avisos, Lanzar: a.lanzar, Plazo: a.Plazo,
		Recomponer: ab.marco.Recomponer, Panel: func() *editor.Comentarios { return ab.comentarios },
	}
	nuevo.Preguntar(ab.marco, func(cuerpo string) {
		nuevo.Mandar(func(c context.Context) error {
			_, err := a.portada.Svc.CreateSlideComment(c, ab.id, cuerpo, ancla)
			return err
		}, nil)
	})
}

// conAutoria es el texto con quién lo escribió y cuándo delante: los que vienen de otro sitio
// los guarda quien los trae, como los de un fichero (`commentText` del núcleo).
func conAutoria(c api.DocComment) string {
	fecha := ""
	if !c.CreatedAt.IsZero() {
		fecha = c.CreatedAt.UTC().Format("2006-01-02")
	}
	de := strings.Join(slices.DeleteFunc([]string{c.AuthorName, fecha}, func(s string) bool { return s == "" }), ", ")
	if de == "" {
		return c.Body
	}
	return de + ": " + c.Body
}

// comentariosDeFichero son los de un fichero como los de una presentación de la suite: su autoría ya
// va delante del texto.
func comentariosDeFichero(cs []model.ImportedComment) []api.DocComment {
	out := make([]api.DocComment, len(cs))
	for i, c := range cs {
		out[i] = api.DocComment{ID: c.ID, ParentID: c.ParentID, Body: c.Text, Resolved: c.Resolved}
		if c.Slide != "" {
			out[i].Anchor, _ = json.Marshal(api.AnclaDiapo{Diapo: c.Slide, Text: c.Quote})
		}
	}
	return out
}

// comentariosParaLlevar es la función del mismo nombre de `anclaDiapo.ts`: los hilos abiertos de las
// diapositivas que se llevan, con sus respuestas. `nuevas` dice en cuál se ha convertido cada una.
func comentariosParaLlevar(comentarios []api.DocComment, nuevas map[string]string, rotulo func(id string) string) []api.ImportadoComentario {
	hilos := map[string]string{}
	var out []api.ImportadoComentario
	for _, c := range comentarios {
		a, _ := c.AnclaDiapo()
		slide := nuevas[a.Diapo]
		if c.ParentID != "" || c.Resolved || slide == "" {
			continue
		}
		hilos[c.ID] = strconv.Itoa(len(out) + 1)
		out = append(out, api.ImportadoComentario{ID: hilos[c.ID], Text: conAutoria(c), Quote: rotulo(slide), Slide: slide})
	}
	for _, c := range comentarios {
		if hilo := hilos[c.ParentID]; hilo != "" {
			out = append(out, api.ImportadoComentario{ID: strconv.Itoa(len(out) + 1), ParentID: hilo, Text: conAutoria(c)})
		}
	}
	return out
}
