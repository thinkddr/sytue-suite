// SPDX-License-Identifier: Apache-2.0
package notes

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

const prefijoEdicion = "edicion:"

var (
	errBorradorEdicion = errors.New("notes: an editor draft cannot be authenticated")
	errBorradorUTF8    = errors.New("notes: editor text contains invalid UTF-8")
)

type borradorEdicion = notas.EditorDraft

//nolint:gocognit,gocyclo // una rama por destino del borrador (compartida, sin almacén, almacén sin cifrar, diario durable), cada una con su bloqueo.
func (p *Pantalla) conservarEdicion(s *sesionEdicion, html string) error {
	if !utf8.ValidString(html) {
		s.bloqueoBorrador = true
		s.errorBorrador = errBorradorUTF8
		s.borrador = nil
		s.durable = nil
		return errBorradorUTF8
	}
	if s.compartida {
		s.bloqueoBorrador = false
		s.errorBorrador = nil
		return nil
	}
	if p.Almacen == nil && !p.activo.Cifrado {
		s.bloqueoBorrador = false
		s.errorBorrador = nil
		return nil
	}
	if p.Almacen != nil && p.vida().work == nil && !p.Almacen.Encrypted() {
		if p.activo.Cifrado {
			s.bloqueoBorrador = true
			s.errorBorrador = offline.ErrEncryptedStore
		}
		return offline.ErrEncryptedStore
	}
	n, ok := p.nota(s.nota)
	if !ok {
		if p.activo.Cifrado {
			s.bloqueoBorrador = true
			s.errorBorrador = errBorradorEdicion
			s.borrador = nil
			s.durable = nil
		}
		return errBorradorEdicion
	}
	pa := Parche{Contenido: &html}
	if !p.activo.Cifrado {
		pa.Enlaces = enlacesSincronizados(n.Crudo, s.editor.Documento(), p.AppURL)
	}
	in, err := p.entradaEditada(n, pa)
	// If encryption fails, the separately retained HTML is still recoverable
	// from the encrypted local journal. Never replay the original input as if
	// it contained the new text.
	blocked := err != nil && p.activo.Cifrado
	blockingErr := err
	if blocked && p.Almacen == nil {
		s.bloqueoBorrador = true
		s.errorBorrador = offline.ErrEncryptedStore
		return s.errorBorrador
	}
	if err != nil && !blocked {
		return err
	}
	if blocked {
		// Preserve the edited HTML only in the encrypted local journal. The
		// original input is never replayed while the migration gate is absent.
		in = n.Crudo.Input()
		in.ExpectedCrypto = p.activo.Crudo.Crypto
	}
	if p.Almacen == nil {
		return nil
	}
	if s.borradorID == "" {
		s.borradorID = prefijoEdicion + rand.Text()
	}
	draft := &borradorEdicion{Version: 2, NoteID: s.nota, NotebookID: n.Cuaderno, Revision: rand.Text(), HTML: html, Input: in, ExpectedUpdatedAt: n.Crudo.UpdatedAt, Blocked: blocked}
	if !s.sobre.IsZero() {
		// Se sigue escribiendo sobre un borrador de una versión anterior a la que se ve: el
		// servicio tiene que decir que choca, y no dar por buena la que nadie ha mirado.
		draft.ExpectedUpdatedAt = s.sobre
	}
	if blocked {
		// Older clients reject this version instead of replaying the original
		// input and deleting the separately retained edited HTML.
		draft.Version = 3
	}
	if !blocked && soloEnElCuerpo(in, html) {
		draft.HTML = ""
		draft.FromInput = true
	}
	s.borrador = draft
	s.bloqueoBorrador = blocked
	p.apuntarRevision(s.borradorID, draft.Revision)
	ctx, _ := p.contextoTrabajo()
	if work := p.vida().work; work != nil {
		receipt, err := work.QueueEditor(ctx, s.borradorID, *draft)
		s.errorBorrador = err
		if err != nil {
			s.durable = nil
			return err
		}
		s.durable = receipt

		p.observarEdicionDurable(ctx, s, receipt)
		if blocked {
			return blockingErr
		}
		return nil
	}
	s.errorBorrador = p.escribirEdicion(ctx, s.borradorID, *draft)
	if p.vida().work == nil && s.errorBorrador != nil {
		if p.erroresEdiciones == nil {
			p.erroresEdiciones = map[string]borradorEdicion{}
		}
		p.erroresEdiciones[s.borradorID] = *draft
	} else {
		delete(p.erroresEdiciones, s.borradorID)
	}
	if s.errorBorrador == nil && blocked {
		return blockingErr
	}
	return s.errorBorrador
}

// The notification only schedules autosave after the original source is durable;
// it never publishes from the IO worker or revives an old presenter phase.
func (p *Pantalla) observarEdicionDurable(ctx context.Context, s *sesionEdicion, receipt *notas.DraftReceipt) {
	p.iniciar(func() {
		select {
		case <-receipt.Done():
		case <-ctx.Done():
			return
		}
		durable, err := receipt.Status()
		p.enHilo(func() { //nolint:contextcheck // Rendering schedules future autosave with the retained presenter phase.
			if s.borrador == nil || s.borrador.Revision != receipt.Revision {
				return
			}
			s.errorBorrador = err
			if err != nil {
				p.fallo("note.saveFailed", err)
				return
			}
			if durable && s.esperaDurable {
				p.guardarEdicion(s)
			}
		})
	})
}

func (p *Pantalla) escribirEdicion(ctx context.Context, id string, d borradorEdicion) error {
	if !d.Valid() || !strings.HasPrefix(id, prefijoEdicion) {
		return errBorradorEdicion
	}
	return p.escribirLocal(ctx, espacioBorradores, id, d)
}

func (p *Pantalla) leerEdicion(id string) (borradorEdicion, bool, error) {
	var d borradorEdicion
	found, err := p.Almacen.Read(p.claveAlmacen(), espacioBorradores, id, &d)
	if err == nil && found && !d.Valid() {
		err = errBorradorEdicion
	}
	return d, found, err
}

// Acknowledging an older revision never removes newer keystrokes. If this exact
// write succeeded, a later edit may advance only to its returned version, keeping
// the optimistic precondition against concurrent remote edits.
func (p *Pantalla) confirmarEdicion(ctx context.Context, id string, sent borradorEdicion, updated api.Note) error {
	if work := p.vida().work; work != nil {
		return work.AcknowledgeEditor(ctx, id, sent, updated)
	}
	if updated.ID != sent.NoteID || updated.NotebookID != sent.NotebookID {
		return errBorradorEdicion
	}
	return p.Almacen.Exclusive(ctx, p.claveAlmacen(), espacioBorradores, id, func() error {
		current, found, err := p.leerEdicion(id)
		if err != nil || !found {
			return err
		}
		if current.NoteID != sent.NoteID || current.NotebookID != sent.NotebookID {
			return errBorradorEdicion
		}
		if current.Revision == sent.Revision {
			return p.Almacen.Delete(p.claveAlmacen(), espacioBorradores, id)
		}
		if current.ExpectedUpdatedAt.Equal(sent.ExpectedUpdatedAt) && !updated.UpdatedAt.IsZero() {
			current.ExpectedUpdatedAt = updated.UpdatedAt
			return p.Almacen.Write(p.claveAlmacen(), espacioBorradores, id, current)
		}
		return nil
	})
}

func (p *Pantalla) enviarEdicion(ctx context.Context, id string, send func(context.Context, borradorEdicion) (api.Note, error)) error {
	if p.vida().work != nil {
		return api.ErrPrivateNotesOperation
	}
	return p.enviarEdicionConfirmada(ctx, id, func(ctx context.Context, d borradorEdicion, _ func(context.Context, api.Note) error) (api.Note, error) {
		return send(ctx, d)
	})
}

func (p *Pantalla) enviarEdicionConfirmada(ctx context.Context, id string, send func(context.Context, borradorEdicion, func(context.Context, api.Note) error) (api.Note, error)) error {
	return p.conTurnoDeEnvio(ctx, id, func() error {
		d, found, err := p.borradorListo(ctx, id)
		if errors.Is(err, notas.ErrEditorPending) {
			return nil
		}
		if err != nil || !found {
			return err
		}
		_, err = p.entregarBorrador(ctx, id, d, send)
		return err
	})
}

// This separate sender lock never blocks a keystroke's short record lock on IO.
func (p *Pantalla) conTurnoDeEnvio(ctx context.Context, id string, f func() error) error {
	return p.Almacen.Exclusive(ctx, p.claveAlmacen(), espacioBorradores, id+":envio", f)
}

// borradorListo es el borrador `id` tal como está en el diario, listo para mandarse: con lo
// que quedara a medias de antes ya acabado. Con el turno de envío cogido.
func (p *Pantalla) borradorListo(ctx context.Context, id string) (borradorEdicion, bool, error) {
	if work := p.vida().work; work != nil {
		deliveries, err := work.EditorDeliveries(ctx, id)
		if err != nil {
			return borradorEdicion{}, false, err
		}
		for _, delivery := range deliveries {
			if err := p.reanudarEntregaEdicion(ctx, delivery); err != nil {
				return borradorEdicion{}, false, err
			}
		}
	}
	d, found, err := p.edicionParaEnvio(ctx, id)
	if err != nil || !found {
		return d, found, err
	}
	if d.Blocked {
		return d, true, api.ErrDatosCifradosNotas
	}
	return d, true, d.Input.ValidarEnlacesCifrados()
}

// entregarBorrador manda el borrador y, solo cuando el servicio lo tiene, lo quita del diario.
func (p *Pantalla) entregarBorrador(ctx context.Context, id string, d borradorEdicion, send func(context.Context, borradorEdicion, func(context.Context, api.Note) error) (api.Note, error)) (api.Note, error) {
	if !d.ExpectedUpdatedAt.IsZero() && (d.Input.ExpectedUpdatedAt == nil || p.vida().work != nil) {
		expected := d.ExpectedUpdatedAt
		d.Input.ExpectedUpdatedAt = &expected
	}
	if p.vida().work != nil {
		return p.entregarEdicionPrivada(ctx, id, d, send)
	}
	acknowledge := func(ctx context.Context, updated api.Note) error { return p.confirmarEdicion(ctx, id, d, updated) }
	updated, err := send(ctx, d, acknowledge)
	if err != nil {
		return api.Note{}, err
	}
	return updated, acknowledge(ctx, updated)
}

func (p *Pantalla) edicionParaEnvio(ctx context.Context, id string) (borradorEdicion, bool, error) {
	if work := p.vida().work; work != nil {
		return work.DurableEditor(ctx, id)
	}
	return p.leerEdicion(id)
}

// apuntarRevision recuerda la última revisión de un borrador que ha salido de esta pantalla.
func (p *Pantalla) apuntarRevision(id, revision string) {
	if p.revisiones == nil {
		p.revisiones = map[string]string{}
	}
	p.revisiones[id] = revision
}

// anunciarEnvio apunta que el borrador `id` sale con ese cambio: mientras no vuelva, la ronda
// de los pendientes no lo toca. En el hilo de la interfaz, y seguido de `mandarBorrador`.
func (p *Pantalla) anunciarEnvio(id string, g *cambioNota) {
	if p.enviando == nil {
		p.enviando = map[string]int{}
	}
	p.enviando[id]++
	if g != nil {
		g.borrador = id
	}
}

// mandarBorrador guarda el borrador `id` del equipo. `g` es su cambio si ya está pintado; con
// nil, la nota ya no estaba delante. Fuera del hilo y tras `anunciarEnvio`.
//
// Lo que sale es la nota de AHORA con el texto del borrador, y no el cuerpo que se compuso al
// teclear: entre los dos se le ha podido cambiar el título.
func (p *Pantalla) mandarBorrador(ctx context.Context, id string, g *cambioNota, conHistorial bool, fusion string) error {
	defer p.enHilo(func() { p.enviando[id]-- })
	if g != nil {
		// Primero el turno de la nota y luego el del borrador: al revés, dos guardados seguidos
		// se esperarían el uno al otro.
		if err := g.turno.esperar(ctx); err != nil {
			g.turno.soltar()
			_, err = p.acabarGuardado(ctx, g, api.Note{}, nil, err, conHistorial, fusion)
			return err
		}
	}
	return p.mandarBorradorDe(ctx, id, g, conHistorial, fusion)
}

// mandarBorradorPendiente es el de la ronda: uno que quedó y que nadie está mandando.
func (p *Pantalla) mandarBorradorPendiente(ctx context.Context, id string) error {
	return p.mandarBorradorDe(ctx, id, nil, false, "")
}

func (p *Pantalla) mandarBorradorDe(ctx context.Context, id string, g *cambioNota, conHistorial bool, fusion string) error {
	var actualizada api.Note
	var otra *api.Note
	yaEstaba := false
	err := p.conTurnoDeEnvio(ctx, id, func() error {
		d, found, err := p.borradorListo(ctx, id)
		if err != nil {
			return err
		}
		if !found {
			yaEstaba = true // lo ha llevado el guardado de delante, que leyó lo último
			return nil
		}
		if g, err = p.cambioDelBorrador(id, g, d); err != nil {
			return err
		}
		actualizada, otra, err = p.guardarAlTurno(ctx, g, func(ctx context.Context, in api.NoteInput) (api.Note, error) {
			lista, err := p.borradorPara(ctx, id, d, in)
			if err != nil {
				return api.Note{}, err
			}
			d = lista
			return p.entregarBorrador(ctx, id, d, func(ctx context.Context, d borradorEdicion, acknowledge func(context.Context, api.Note) error) (api.Note, error) {
				if p.vida().work != nil {
					return p.svc.UpdateNoteAcknowledged(ctx, d.NoteID, d.NotebookID, d.Input, acknowledge)
				}
				return p.svc.UpdateNote(ctx, d.NoteID, d.NotebookID, d.Input)
			})
		})
		return err
	})
	if g == nil {
		return err
	}
	if yaEstaba && err == nil {
		falta := false
		p.enHiloEsperar(func() {
			falta = !g.descartado && slices.ContainsFunc(p.cambios[g.id], func(c *cambioNota) bool { return c.fallido })
		})
		if falta { // el texto ya está, pero lleva encima otra cosa que no llegó
			_, err = p.mandarPintado(ctx, g, conHistorial, fusion)
			return err
		}
		if actualizada = p.versiones.base(g.de); actualizada.NotebookID == "" {
			actualizada = g.n.Crudo
		}
		conHistorial = false // el paso lo ha registrado quien lo ha llevado
	}
	g.turno.soltar()
	_, err = p.acabarGuardado(ctx, g, actualizada, otra, err, conHistorial, fusion)
	return err
}

// cambioDelBorrador es el cambio con el que sale un borrador: el ya pintado, con el texto que
// hay en el diario; uno nuevo, si la nota está delante; o uno suelto, si no lo está.
func (p *Pantalla) cambioDelBorrador(id string, g *cambioNota, d borradorEdicion) (*cambioNota, error) {
	html := d.EditorHTML()
	pa := Parche{Contenido: &html, Enlaces: d.Input.Links}
	if d.Input.ContentCipher != "" {
		pa.Enlaces = nil
	}
	err := offline.ErrWorkClosed
	p.enHiloEsperar(func() {
		err = nil
		if g != nil {
			if g.revision != d.Revision {
				g.pa, g.revision = g.pa.mas(pa), d.Revision
			}
			return
		}
		if p.enviando[id] > 0 || p.aplazados[d.NoteID] {
			err = notas.ErrEditorPending
			return
		}
		if p.activo.ID == d.NotebookID && !p.bloqueado {
			nuevo, fallo := p.pintarCambio(d.NoteID, pa, &d)
			if fallo == nil {
				g = nuevo
				g.callado, g.borrador = true, id
				return
			}
			if !errors.Is(fallo, errNotaFuera) {
				err = fallo
				return
			}
		}
		g = &cambioNota{
			id: d.NoteID, cuaderno: d.NotebookID, pa: pa, in: sinPosicion(d.Input), de: api.Note{ID: d.NoteID, UpdatedAt: d.ExpectedUpdatedAt},
			cifrada: d.Input.ContentCipher != "", epoch: p.cryptoEpoch, generacion: p.generacionCrypto(), borrador: id,
			suelto: true, callado: true, enDiario: true, revision: d.Revision,
			turno: p.versiones.pedirTurno(d.NoteID), hecho: make(chan struct{}),
		}
	})
	return g, err
}

// borradorPara es el borrador con el cuerpo que va a salir. En el diario de registros lo que
// se manda tiene que ser EXACTAMENTE lo apuntado —así se reconoce si llegó—: si ha cambiado,
// se apunta antes de mandarlo. Fuera del hilo.
func (p *Pantalla) borradorPara(ctx context.Context, id string, d borradorEdicion, in api.NoteInput) (borradorEdicion, error) {
	work := p.vida().work
	if work == nil {
		d.Input = in
		return d, nil
	}
	expected := d.ExpectedUpdatedAt
	if in.ExpectedUpdatedAt != nil {
		expected = *in.ExpectedUpdatedAt
	}
	var receipt *notas.DraftReceipt
	err := offline.ErrWorkClosed
	p.enHiloEsperar(func() {
		err = nil
		if !expected.Equal(d.ExpectedUpdatedAt) || !mismaEntrada(d.Input, in, p.clave) {
			receipt, err = p.reencolar(ctx, work, id, &d, in, expected)
		}
	})
	if err != nil || receipt == nil {
		return d, err
	}
	select {
	case <-receipt.Done():
	case <-ctx.Done():
		return d, ctx.Err()
	}
	if exacto, err := receipt.ExactStatus(); !exacto {
		return d, cmp.Or(err, notas.ErrEditorPending)
	}
	return d, nil
}

// reencolar sustituye en el diario el borrador `d` por el mismo texto con otro cuerpo u otra
// versión. En el hilo de la interfaz, donde nadie teclea entre medias.
func (p *Pantalla) reencolar(ctx context.Context, work *notas.LocalWork, id string, d *borradorEdicion, in api.NoteInput, expected time.Time) (*notas.DraftReceipt, error) {
	if ultima, ok := p.revisiones[id]; ok && ultima != d.Revision {
		return nil, notas.ErrEditorPending // hay texto más nuevo: saldrá con el suyo
	}
	html, vieja := d.EditorHTML(), d.Revision
	nuevo := d.Clone()
	nuevo.Version, nuevo.Revision, nuevo.Input, nuevo.ExpectedUpdatedAt = 2, rand.Text(), in, expected
	nuevo.HTML, nuevo.FromInput = html, false
	if soloEnElCuerpo(in, html) {
		nuevo.HTML, nuevo.FromInput = "", true
	}
	receipt, err := work.QueueEditor(ctx, id, nuevo)
	if err != nil {
		return nil, err
	}
	p.apuntarRevision(id, nuevo.Revision)
	if s := p.edicion; s != nil && s.borradorID == id && s.borrador != nil && s.borrador.Revision == vieja {
		s.borrador, s.durable = &nuevo, receipt
	}
	*d = nuevo
	return receipt, nil
}

// soloEnElCuerpo dice si el cuerpo ya lleva el texto tal cual, y no hay que apuntarlo dos veces.
func soloEnElCuerpo(in api.NoteInput, html string) bool {
	return in.Content == html && in.ContentCipher == "" && in.CipherVersion == 0 && len(in.ExpectedCrypto) == 0
}

// mismaEntrada dice si dos cuerpos guardan lo mismo. Cifrar dos veces da dos criptogramas: se
// compara lo de dentro.
func mismaEntrada(a, b api.NoteInput, clave []byte) bool {
	if a.ContentCipher != b.ContentCipher {
		for _, x := range []*api.NoteInput{&a, &b} {
			if x.ContentCipher == "" {
				continue
			}
			if clave == nil {
				return false
			}
			claro, _, err := api.AbrirContenidoNota(clave, api.Note{ContentCipher: x.ContentCipher, Data: x.Data})
			if err != nil {
				return false
			}
			x.Title, x.Content, x.Data, x.ContentCipher = claro.Title, claro.Content, claro.Data, ""
		}
	}
	a.ExpectedUpdatedAt, b.ExpectedUpdatedAt = nil, nil
	a.Data, b.Data = jsonCanonico(a.Data), jsonCanonico(b.Data)
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	return errX == nil && errY == nil && bytes.Equal(x, y)
}

// descartarBorradores quita del diario los borradores de una nota que se han dado por
// perdidos: si no, su texto volvía al abrirla otra vez, o a mandarse solo. En el hilo de la
// interfaz: hasta que no están fuera, abrir la nota los recuperaría.
func (p *Pantalla) descartarBorradores(nota, cuaderno string, cuales func(borradorEdicion) bool) {
	if p.Almacen == nil {
		return
	}
	ctx, done, err := p.admitir()
	if err != nil {
		return
	}
	defer done()
	if work := p.vida().work; work != nil {
		// El último es el que cuenta: uno anterior ya lo ha sustituido.
		if _, d, _, hay, fallo := p.recuperarEdicion(Nota{ID: nota, Cuaderno: cuaderno}); hay && fallo == nil && cuales(d) {
			err = work.DiscardEditor(ctx, nota, cuaderno)
		}
	} else {
		err = p.descartarDelAlmacen(ctx, nota, cuaderno, cuales)
	}
	if err != nil {
		slog.Warn("notes: no se ha podido quitar un borrador", "error", err)
	}
}

func (p *Pantalla) descartarDelAlmacen(ctx context.Context, nota, cuaderno string, cuales func(borradorEdicion) bool) error {
	filas, err := p.Almacen.List(p.claveAlmacen(), espacioBorradores)
	for _, fila := range filas {
		var d borradorEdicion
		if !strings.HasPrefix(fila.ID, prefijoEdicion) || json.Unmarshal(fila.Value, &d) != nil || d.NoteID != nota || d.NotebookID != cuaderno || !cuales(d) {
			continue
		}
		err = errors.Join(err, p.Almacen.Exclusive(ctx, p.claveAlmacen(), espacioBorradores, fila.ID, func() error {
			return p.Almacen.Delete(p.claveAlmacen(), espacioBorradores, fila.ID)
		}))
		delete(p.erroresEdiciones, fila.ID)
	}
	return err
}

// vaciarEdiciones manda los borradores que hayan quedado. Uno que no pasa —la nota ya no está,
// choca, no se puede cifrar— se queda, y no para a los demás; sin red no se insiste.
func (p *Pantalla) vaciarEdiciones() error {
	if p.Almacen == nil || p.svc == nil {
		return nil
	}
	var ids []string
	var errs error
	ctx, cancelar := p.ctx()
	defer cancelar()
	if work := p.vida().work; work != nil {
		deliveries, err := work.EditorDeliveries(ctx, "")
		errs = errors.Join(errs, err)
		for _, delivery := range deliveries {
			ids = append(ids, delivery.ID)
		}
	}
	records, err := p.Almacen.List(p.claveAlmacen(), espacioBorradores)
	errs = errors.Join(errs, err)
	for _, record := range records {
		if !strings.HasPrefix(record.ID, prefijoEdicion) || slices.Contains(ids, record.ID) {
			continue
		}
		var d borradorEdicion
		if err := json.Unmarshal(record.Value, &d); err != nil || !d.Valid() {
			errs = errors.Join(errs, errBorradorEdicion)
			continue
		}
		ids = append(ids, record.ID)
	}
	for _, id := range ids {
		abierto := false
		p.enHiloEsperar(func() {
			if s := p.edicion; s != nil && s.borradorID == id {
				// Es el de la nota que se está escribiendo: lo manda su editor, que sabe sobre qué
				// versión va lo siguiente.
				abierto = true
				p.guardarEdicion(s)
			}
		})
		if abierto {
			continue
		}
		suyo, soltar := p.ctx() // cada uno con su plazo: uno lento no se lo quita a los demás
		err := p.mandarBorradorPendiente(suyo, id)
		soltar()
		if errors.Is(err, errEnConflicto) || errors.Is(err, notas.ErrEditorPending) {
			continue
		}
		errs = errors.Join(errs, err)
		if esFalloDeRed(err) {
			break
		}
	}
	return errs
}

// recuperarEdicion restores a local source without replacing the remote original.
func (p *Pantalla) recuperarEdicion(n Nota) (string, borradorEdicion, *notas.DraftReceipt, bool, error) {
	if work := p.vida().work; work != nil {
		if id, draft, receipt, found := work.PendingEditor(n.ID, n.Cuaderno); found {
			return id, draft, receipt, true, nil
		}
	}
	if p.Almacen == nil {
		return "", borradorEdicion{}, nil, false, nil
	}
	rows, err := p.Almacen.List(p.claveAlmacen(), espacioBorradores)
	if err != nil {
		return "", borradorEdicion{}, nil, false, err
	}
	// Store.List returns the newest durable record first. One that cannot be read may
	// belong to any note: it is reported only when this one has no other.
	for _, row := range rows {
		if !strings.HasPrefix(row.ID, prefijoEdicion) {
			continue
		}
		var d borradorEdicion
		if json.Unmarshal(row.Value, &d) != nil || !d.Valid() {
			err = errBorradorEdicion
			continue
		}
		if d.NoteID == n.ID && d.NotebookID == n.Cuaderno {
			return row.ID, d, nil, true, nil
		}
	}
	return "", borradorEdicion{}, nil, false, err
}
