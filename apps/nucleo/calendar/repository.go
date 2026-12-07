// SPDX-License-Identifier: Apache-2.0
package calendar

import (
	"context"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/model"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/paralelo"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

type Config = records.Config

type Repository struct {
	core  *records.Repository
	scope storage.Scope
	// filas es el almacén cuando no es el motor de registros (filas.go, Sytue Office):
	// con él, core es nil.
	filas Filas
	// leyendo pone en fila las lecturas enteras de filas, y escribiendo, las escrituras.
	leyendo, escribiendo sync.Mutex
	// fotos guarda la última instantánea con la revisión del catálogo de la que salió
	// (foto.go): mientras no cambie, no se vuelve a leer el almacén.
	fotos records.PorRevision[*model.Snapshot]

	// Correo es la dirección de la persona: con ella contesta a una invitación
	// (ResponderPorUID, SetPartStat). Vacío, contestar falla cerrado.
	Correo string
	// Descargar trae el `.ics` de una suscripción por URL. Es red que la persona pide;
	// nil, suscribirse falla cerrado. Se fija antes de usar el repositorio.
	Descargar func(ctx context.Context, url string) ([]byte, error)
	// ConservarRespuestas (Sytue Office): al sustituir un evento (UpdateEvent), lo que
	// contestaron los invitados y cambió en el almacén desde que se leyó lo que se guarda
	// —la respuesta que llegó por correo, la que bajó de la cuenta— se queda, salvo de
	// quien la persona tocó (`ical.ConservarRespuestas`); y la SEQUENCE solo sube si cambia
	// lo que ven los invitados (`ical.CambiaLaInvitacion`), para que una respuesta a lo de
	// antes no pase a ser «de una versión anterior» por cambiar un recordatorio. false (la
	// edición conectada): manda lo que llega, como siempre.
	//
	// También al partir una serie (DividirSerie, «solo este» y «este y los siguientes»):
	// el evento nuevo lleva lo que contestaron los invitados a esa ocurrencia (o a la
	// serie, y sus excepciones desde ella) según lo que hay al guardar
	// (`ical.DividirConRespuestas`), y recortar la serie (AmendRecurrence) quita las
	// excepciones de lo recortado, que se quedaban sueltas y se seguían viendo.
	ConservarRespuestas bool
	// ConservarForma (Sytue Office): al sustituir un evento, lo que no cambió se queda
	// escrito como estaba —la EXDATE en la hora de su zona, sin el STATUS que no traía, el
	// fin con DURATION, la regla en su orden…— (`ical.ConservarForma`), y la EXDATE de
	// «solo este» se escribe como el DTSTART. false: el formulario lo reescribe todo,
	// como siempre.
	ConservarForma bool
	// SerieALasExcepciones (Sytue Office): lo que la persona cambia en la serie (el
	// título, el lugar, la descripción…) llega a cada excepción que lo tenía como la serie;
	// la que lo tenía cambiado lo conserva (`ical.LlevarALasExcepciones`). false: las
	// excepciones se quedan como estaban, como siempre.
	SerieALasExcepciones bool
}

var (
	_ api.CalendarData    = (*Repository)(nil)
	_ offline.PrivateWork = (*Repository)(nil)
)

func New(cfg Config) (*Repository, error) {
	cfg, err := recordsConfiguration(cfg)
	if err != nil {
		return nil, err
	}
	repo := &Repository{scope: cfg.Scope}
	// Abrir ya lee y valida el calendario entero: lo leído es la primera instantánea
	// guardada, y la primera pantalla no vuelve a leerlo (foto.go).
	cfg.ValidateCatalog = func(ctx context.Context, catalog records.Catalog) error {
		s, err := readCatalog(ctx, repo.scope, catalog)
		if err != nil {
			return err
		}
		if owner, ok := catalog.(records.CatalogOwner); ok {
			if core, revision := owner.CatalogOwner(); core != nil && core == repo.core {
				repo.fotos.Poner(revision, s)
			}
		}
		return nil
	}
	core, err := records.New(cfg)
	if err != nil {
		return nil, err
	}
	repo.core = core
	return repo, nil
}

func recordsConfiguration(cfg Config) (Config, error) {
	scope := cfg.Scope
	if !scope.Valid() || scope.Product != "calendar" {
		return cfg, model.ErrSnapshot
	}
	cfg.Product = "calendar"
	cfg.EntityKind = "org.sytue.calendar.entity.v1"
	cfg.ReceiptKind = "org.sytue.calendar.snapshot.v1"
	cfg.ValidateRow = func(ctx context.Context, kind, id string, raw []byte) error {
		return validateEntity(ctx, scope, kind, id, raw)
	}
	cfg.ValidateCatalog = func(ctx context.Context, catalog records.Catalog) error {
		_, err := readCatalog(ctx, scope, catalog)
		return err
	}
	return cfg, nil
}

func (r *Repository) PrivateStorageScope() storage.Scope { return r.scope }

// Initialize prepara el motor. Sobre filas no hay nada que preparar.
func (r *Repository) Initialize(ctx context.Context) error {
	if r.filas != nil {
		return nil
	}
	return r.core.Initialize(ctx)
}

// ImportLegacySnapshot trae al motor la instantánea de la edición conectada. Sobre
// filas no hay de dónde: lo de antes lo pasa a la base quien la abre (local/almanaque).
func (r *Repository) ImportLegacySnapshot(ctx context.Context) error {
	if r.filas != nil {
		return nil
	}
	return r.core.ImportLegacySnapshot(ctx)
}

func (r *Repository) Close() {
	if r.filas != nil {
		// Que no quede ninguna escritura a medias.
		r.escribiendo.Lock()
		r.filas.Close()
		r.escribiendo.Unlock()
	} else {
		r.core.Close()
	}
	r.fotos.Olvidar()
}

// RefreshPrivateData vuelve a leer el catálogo del almacén: tras compactarlo con el
// repositorio abierto (Sytue Office), para que no recuerde versiones que ya no están.
// Sobre filas no hace falta: cada consulta mira la revisión.
func (r *Repository) RefreshPrivateData(ctx context.Context) error {
	if r.filas != nil {
		return nil
	}
	return r.core.RefreshPrivateData(ctx)
}

// Drain espera a lo que el motor tenga a medias; sobre filas no hay nada a medias.
func (r *Repository) Drain(ctx context.Context) error {
	if r.filas != nil {
		return nil
	}
	return r.core.Drain(ctx)
}

func (r *Repository) Resume() error {
	if r.filas != nil {
		return nil
	}
	return r.core.Resume()
}

func (r *Repository) Pending(ctx context.Context) (offline.PendingWork, error) {
	if r.filas != nil {
		return r.pendienteDeFilas(), nil
	}
	return r.core.Pending(ctx)
}

func validateEntity(ctx context.Context, scope storage.Scope, kind, id string, raw []byte) error {
	if model.SourceKind(kind) {
		return model.ValidateRow(scope, model.Row{Kind: kind, ID: id, JSON: raw})
	}
	v, err := model.ValidarAgregado(scope, kind, id, raw)
	if err != nil {
		return err
	}
	if b, ok := ctx.Value(buzonKey{}).(*buzon); ok {
		b.dejar(&v, raw)
	} else {
		v.Soltar()
	}
	return nil
}

// buzon es donde validateEntity deja el agregado que acaba de validar, si quien lee lo
// pide en el contexto (leerEntrada): el motor valida cada fila que lee con ValidateRow y
// devuelve esos mismos bytes, así que readCatalog no tiene que volver a descodificarlos
// (antes, abrir descodificaba cada objeto dos veces).
type buzon struct {
	validado *model.Validado
	raw      []byte // los bytes que se validaron: el mismo búfer, no una copia
}

func (b *buzon) dejar(v *model.Validado, raw []byte) {
	b.soltar()
	b.validado, b.raw = v, raw
}

func (b *buzon) soltar() {
	if b.validado != nil {
		b.validado.Soltar()
	}
	b.validado, b.raw = nil, nil
}

// de es lo validado si se validó exactamente raw —el mismo búfer, que el motor devuelve
// tal cual tras validarlo—; si el motor validó otra fila con este contexto, o copió los
// bytes, no hay nada y se valida otra vez.
func (b *buzon) de(raw []byte) *model.Validado {
	if b.validado == nil || len(raw) == 0 || len(b.raw) != len(raw) || &b.raw[0] != &raw[0] {
		b.soltar()
		return nil
	}
	v := b.validado
	b.validado, b.raw = nil, nil
	return v
}

type buzonKey struct{}

func readCatalog(ctx context.Context, scope storage.Scope, catalog records.Catalog) (*model.Snapshot, error) {
	entries, err := catalog.Entries()
	if err != nil {
		return nil, err
	}
	rows := []model.Row{}
	changes := []model.Validado{}
	defer func() {
		for _, row := range rows {
			clear(row.JSON)
		}
		for _, v := range changes {
			v.Soltar()
		}
	}()
	// Leer y validar cada entrada no depende de las demás: se reparten entre los núcleos
	// (paralelo.Repartir) y se juntan después en su orden, con el primer error en ese orden,
	// como cuando se leían una a una.
	leidas := make([]entradaLeida, len(entries))
	paralelo.Repartir(len(entries), func(i int) { leidas[i] = leerEntrada(ctx, scope, catalog, entries[i]) })
	var primero error
	for _, l := range leidas {
		switch {
		case l.row != nil:
			rows = append(rows, *l.row)
		case l.change != nil:
			changes = append(changes, *l.change)
		}
		if l.err != nil && primero == nil {
			primero = l.err
		}
	}
	if primero != nil {
		return nil, primero
	}
	baseline, err := model.NewSnapshot(scope, rows)
	if err != nil {
		return nil, err
	}
	result, err := baseline.WithValidados(changes)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// entradaLeida es una entrada del catálogo leída: una fila de la fuente o un agregado
// validado, o su error.
type entradaLeida struct {
	row    *model.Row
	change *model.Validado
	err    error
}

func leerEntrada(ctx context.Context, scope storage.Scope, catalog records.Catalog, entry records.Entry) entradaLeida {
	var b buzon
	raw, err := catalog.ReadJSON(context.WithValue(ctx, buzonKey{}, &b), entry)
	if err != nil {
		b.soltar()
		return entradaLeida{err: err}
	}
	if model.SourceKind(entry.Kind) {
		b.soltar()
		if err := model.ValidateRow(scope, model.Row{Kind: entry.Kind, ID: entry.ID, JSON: raw}); err != nil {
			clear(raw)
			return entradaLeida{err: err}
		}
		return entradaLeida{row: &model.Row{Kind: entry.Kind, ID: entry.ID, JSON: raw}}
	}
	// Lo validó el motor al leerlo (validateEntity, con esos mismos bytes); si no lo
	// validó (ya lo había comprobado antes), se valida aquí. Una vez, no dos.
	v := b.de(raw)
	if v == nil {
		validado, err := model.ValidarAgregado(scope, entry.Kind, entry.ID, raw)
		if err != nil {
			clear(raw)
			validado.Soltar()
			return entradaLeida{err: err}
		}
		v = &validado
	}
	clear(raw)
	state := "live"
	if v.Borrado() {
		state = "trash"
	}
	if entry.State != state {
		return entradaLeida{change: v, err: model.ErrSnapshot}
	}
	return entradaLeida{change: v}
}

// Snapshot es el calendario entero, validado: el guardado si el catálogo no ha cambiado
// desde que se leyó (foto.go); si no, se lee. No cambia nunca: quien lo recibe lo
// consulta o deriva otro (WithAggregates).
func (r *Repository) Snapshot(parent context.Context) (*model.Snapshot, error) {
	_, s, err := r.foto(parent)
	return s, err
}
