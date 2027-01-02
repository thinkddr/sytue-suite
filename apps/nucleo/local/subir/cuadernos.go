// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	privateNotes "git.sytue.eu/sytue/one/apps/nucleo/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

// notas son los cuadernos de este equipo camino de los de la cuenta.
type notas struct {
	aqui         *privateNotes.Repository
	destino      *api.Notes
	traidos      *privateNotes.Traidos
	recordatorio map[string]api.NoteReminder

	alla      map[string]bool // los cuadernos que la cuenta tiene
	etiquetas []api.Tag
}

// cuaderno es uno de este equipo con lo suyo.
type cuaderno struct {
	api.Notebook
	notas   []api.Note
	huellas []string
}

// Cuadernos son los cuadernos de este equipo: cada uno sube con su sitio en el árbol, y sus
// notas con sus etiquetas, sus imágenes y su recordatorio. El diario de un día va al diario
// de ese día.
//
// La memoria es por nota: a un cuaderno que ya subió solo van las que faltan, y una que ha
// cambiado desde entonces va como otra nota, porque la de allí puede haber cambiado también.
// Un cuaderno que vino de Sytue («Traer desde Sytue») vuelve al suyo si sigue estando.
func Cuadernos(ctx context.Context, e *espacio.Espacio, destino *api.Notes) (*Lote, error) {
	x, err := cuadernos.AbrirLectura(ctx, e.Rutas.Producto("notes"), e.ID)
	if errors.Is(err, cuadernos.ErrSinMigrar) {
		return nil, nil //nolint:nilnil // nunca se usó sin cuenta
	}
	if err != nil {
		return nil, err
	}
	repo, err := x.Repositorio()
	if err != nil {
		return nil, err
	}
	c := &notas{aqui: repo, destino: destino, recordatorio: map[string]api.NoteReminder{}, alla: map[string]bool{}}
	es, err := c.leer(ctx)
	if err != nil {
		repo.Close() //nolint:contextcheck // cerrar no depende de ctx
		return nil, err
	}
	return &Lote{Elementos: es, Antes: c.antes, Cerrar: repo.Close}, nil
}

func (c *notas) leer(ctx context.Context) ([]Elemento, error) {
	libros, err := c.aqui.ListNotebooks(ctx)
	if err != nil {
		return nil, err
	}
	if c.traidos, err = c.aqui.LoTraido(ctx); err != nil {
		return nil, err
	}
	recordatorios, err := c.aqui.ListReminders(ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range recordatorios {
		c.recordatorio[r.NoteID] = r
	}
	porID := map[string]*cuaderno{}
	for _, nb := range libros {
		l := &cuaderno{Notebook: nb}
		if l.notas, err = c.aqui.ListNotes(ctx, nb.ID); err != nil {
			return nil, err
		}
		for _, n := range l.notas {
			l.huellas = append(l.huellas, huellaDeNota(n))
		}
		porID[nb.ID] = l
	}
	var es []Elemento
	for _, l := range conAlgo(porID) {
		es = append(es, Elemento{
			Clave: l.ID, Huella: Huella(l.huellas...), Nombre: l.Title,
			Plazo: time.Minute + time.Duration(len(l.notas))*2*time.Second,
			Falta: func(m *Memoria) bool { return l.falta(m) },
			Subir: func(ctx context.Context, m *Memoria) (Resultado, error) { return c.subir(ctx, m, l) },
		})
	}
	return es, nil
}

// conAlgo son los cuadernos con notas y aquellos de los que cuelgan, los de fuera antes que
// los de dentro. Uno vacío no es nada que subir.
func conAlgo(libros map[string]*cuaderno) []*cuaderno {
	hondo := map[string]int{}
	for _, l := range libros {
		if len(l.notas) == 0 {
			continue
		}
		var rama []string
		for x := l; x != nil && !slices.Contains(rama, x.ID); {
			rama = append(rama, x.ID)
			if x.ParentID == nil {
				break
			}
			x = libros[*x.ParentID]
		}
		for i, id := range rama {
			hondo[id] = len(rama) - 1 - i
		}
	}
	out := make([]*cuaderno, 0, len(hondo))
	for id := range hondo {
		out = append(out, libros[id])
	}
	slices.SortFunc(out, func(a, b *cuaderno) int {
		return cmp.Or(cmp.Compare(hondo[a.ID], hondo[b.ID]), cmp.Compare(a.Position, b.Position), cmp.Compare(a.ID, b.ID))
	})
	return out
}

// falta dice si hay alguna nota por subir, o si no ha subido nunca.
func (l *cuaderno) falta(m *Memoria) bool {
	if _, ya := m.Apunte(l.ID); !ya {
		return true
	}
	for i, n := range l.notas {
		if a, ya := m.Apunte(n.ID); !ya || a.Huella != l.huellas[i] {
			return true
		}
	}
	return false
}

// huellaDeNota es la de lo que la persona escribe en ella: ni dónde está ni cuándo se tocó.
func huellaDeNota(n api.Note) string {
	return Huella(n.Kind, n.Title, n.Content, string(n.Data), strconv.FormatBool(n.Checked), strconv.FormatBool(n.CancelledAt != nil))
}

func (c *notas) antes(ctx context.Context) error {
	libros, err := c.destino.ListNotebooks(ctx)
	if err != nil {
		return err
	}
	for _, nb := range libros {
		c.alla[nb.ID] = true
	}
	c.etiquetas, err = c.destino.ListTags(ctx)
	return err
}

func (c *notas) subir(ctx context.Context, m *Memoria, l *cuaderno) (Resultado, error) {
	alla, nuevo, err := c.libroAlla(ctx, m, l)
	if err != nil {
		return Resultado{}, err
	}
	r := Resultado{Destino: alla, YaEstaba: !nuevo}
	// El sitio donde seguir si esto se corta.
	r.Tambien = append(r.Tambien, Apunte{Clave: l.ID, Destino: alla})
	deAlla := map[string]api.Note{}
	if alla == c.traidos.Origen(l.ID) {
		hay, err := c.destino.ListNotes(ctx, alla)
		if err != nil {
			return r, err
		}
		for _, n := range hay {
			deAlla[n.ID] = n
		}
	}
	for i, n := range l.notas {
		if a, ya := m.Apunte(n.ID); ya && a.Huella == l.huellas[i] {
			continue
		}
		if suya, ya := deAlla[c.traidos.Origen(n.ID)]; ya && !n.UpdatedAt.After(suya.UpdatedAt.Add(time.Second)) {
			r.Tambien = append(r.Tambien, Apunte{Clave: n.ID, Huella: l.huellas[i], Destino: suya.ID})
			continue
		}
		id, err := c.nota(ctx, alla, n, l.huellas[i])
		if err != nil && !noAdmitida(err) {
			return r, err
		}
		if err != nil {
			r.Sin++
		}
		r.YaEstaba = false
		r.Tambien = append(r.Tambien, Apunte{Clave: n.ID, Huella: l.huellas[i], Destino: id})
	}
	if nuevo && l.ArchivedAt != nil {
		// Si no se archiva se queda a la vista, que no es perder nada.
		_ = c.destino.ArchiveNotebook(ctx, alla, true)
	}
	return r, nil
}

// noAdmitida dice si err es que la cuenta no puede tener esa nota, y no que algo haya fallado.
func noAdmitida(err error) bool {
	if e, ok := errors.AsType[*api.Error](err); ok {
		return e.Status == http.StatusBadRequest || e.Status == http.StatusRequestEntityTooLarge || e.Status == http.StatusUnprocessableEntity
	}
	return errors.Is(err, model.ErrInvalidInput) || errors.Is(err, model.ErrEncryptedMigrationRequired)
}

// libroAlla es el cuaderno de la cuenta al que van las notas de l, y si se ha creado ahora.
func (c *notas) libroAlla(ctx context.Context, m *Memoria, l *cuaderno) (id string, nuevo bool, err error) {
	if a, ya := m.Apunte(l.ID); ya && c.alla[a.Destino] {
		return a.Destino, false, nil
	}
	if o := c.traidos.Origen(l.ID); c.alla[o] {
		return o, false, nil
	}
	var nb api.Notebook
	switch {
	case l.Encrypted:
		return "", false, model.ErrEncryptedMigrationRequired
	case l.DailyDate != "":
		nb, err = c.destino.DailyNotebook(ctx, l.DailyDate, l.Title, false)
	default:
		in := l.Input()
		in.ExpectedUpdatedAt, in.ParentID, in.Visibility, in.RoomID, in.Crypto = nil, nil, "", "", nil
		if l.ParentID != nil {
			if a, ya := m.Apunte(*l.ParentID); ya && c.alla[a.Destino] {
				in.ParentID = &a.Destino
			}
		}
		nb, err = c.destino.CreateNotebook(ctx, in)
	}
	if err != nil {
		return "", false, err
	}
	nuevo = !c.alla[nb.ID]
	c.alla[nb.ID] = true
	return nb.ID, nuevo, nil
}

func (c *notas) nota(ctx context.Context, cuaderno string, n api.Note, huella string) (string, error) {
	in, err := privateNotes.ParaLaCuenta(n, n.ID+"-"+huella[:8])
	if err != nil {
		return "", errors.Join(model.ErrInvalidInput, err)
	}
	creada, err := c.destino.CreateNote(ctx, cuaderno, in)
	if err != nil {
		return "", err
	}
	// La nota ya está: un estado o un aviso que no entre no la vuelve a subir.
	for _, e := range n.States {
		if etiqueta, estado := c.etiqueta(ctx, e); etiqueta != "" {
			_ = c.destino.SetNoteState(ctx, creada.ID, etiqueta, estado)
		}
	}
	if r, hay := c.recordatorio[n.ID]; hay && (r.RRule != "" || r.AfterDays > 0 || r.DueAt.After(time.Now())) {
		_, _ = c.destino.SetReminder(ctx, creada.ID, api.NoteReminderInput{DueAt: r.DueAt, AllDay: r.AllDay, RRule: r.RRule, AfterDays: r.AfterDays, TZID: r.TZID})
	}
	return creada.ID, nil
}

// etiqueta es la etiqueta y el estado de la cuenta que se llaman como el de una nota de aquí;
// lo que falte se crea con su emoji y su color.
func (c *notas) etiqueta(ctx context.Context, e api.NoteState) (etiqueta, estado string) {
	i := slices.IndexFunc(c.etiquetas, func(t api.Tag) bool { return igual(t.Name, e.TagName) })
	in := api.TagInput{Name: e.TagName}
	id := ""
	if i >= 0 {
		t := c.etiquetas[i]
		for _, s := range t.States {
			if igual(s.Name, e.Name) {
				return t.ID, s.ID
			}
			in.States = append(in.States, api.TagStateInput{ID: &s.ID, Name: s.Name, Emoji: s.Emoji, Color: s.Color, Shortcut: s.Shortcut})
		}
		in.Name, id = t.Name, t.ID
	}
	in.States = append(in.States, api.TagStateInput{Name: e.Name, Emoji: e.Emoji, Color: e.Color})
	t, err := c.destino.SaveTag(ctx, id, in)
	if err != nil {
		return "", ""
	}
	if i >= 0 {
		c.etiquetas[i] = t
	} else {
		c.etiquetas = append(c.etiquetas, t)
	}
	for _, s := range t.States {
		if igual(s.Name, e.Name) {
			return t.ID, s.ID
		}
	}
	return "", ""
}
