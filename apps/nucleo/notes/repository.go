// SPDX-License-Identifier: Apache-2.0
// Package notes owns Notepads domain rules on the shared private record engine.
package notes

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

const (
	entityKind    = "org.sytue.notes.entity.v1"
	receiptKind   = "org.sytue.notes.snapshot.v1"
	MaxEntityJSON = records.MaxEntityJSON
)

var (
	ErrSource   = records.ErrSource
	ErrNotReady = records.ErrNotReady
	ErrClosed   = records.ErrClosed
	ErrConflict = records.ErrConflict
	ErrNotFound = records.ErrNotFound
	ErrShared   = records.ErrShared
)

type (
	Crypto = records.Crypto
	Config = records.Config
)

type Repository struct {
	engine *records.Repository
	cfg    Config
	// local es la edición local (NewLocal).
	local bool
	// relaciones es lo que checkNoteRelations ya leyó de cada nota (relations.go).
	relaciones relacionesLeidas

	// filas es el almacén cuando no es el motor de registros (filas.go, Sytue Office):
	// entonces engine es nil.
	filas Filas
	// leyendo pone en fila las lecturas enteras de filas, y escribiendo, las escrituras.
	leyendo, escribiendo sync.Mutex
	// fotos guarda la última foto validada con la revisión de filas de la que salió.
	fotos records.PorRevision[*foto]
	// cerrado: Close ya soltó filas.
	cerrado atomic.Bool
}

var _ api.NotesData = (*Repository)(nil)

func New(cfg Config) (*Repository, error) { return nuevo(cfg, false) }

// NewLocal abre el repositorio de Sytue Office, la edición local sin servidor (§6.5 del
// plan): el mismo que New y además, porque las notas solo existen en este equipo y no las
// pinta el navegador de nadie más, admite notas de IMAGEN que no apuntan fuera, con la
// imagen dentro de la nota (un adjunto en `data.attachments` y sin `data.url`, N-06), y
// enlaces a ficheros de este equipo en el cuerpo (`file:///…`, N-07). Un almacén con esas
// notas se abre con NewLocal.
func NewLocal(cfg Config) (*Repository, error) { return nuevo(cfg, true) }

func nuevo(cfg Config, local bool) (*Repository, error) {
	configuration, err := recordsConfiguration(cfg, local)
	if err != nil {
		return nil, err
	}
	r := &Repository{cfg: configuration, local: local}
	engine, err := records.New(configuration)
	if err != nil {
		return nil, err
	}
	r.engine = engine
	return r, nil
}

// Both identity paths use the same domain validation. Callers cannot opt out
// of private ownership, relationships or the attachment-content boundary.
func recordsConfiguration(cfg Config, local bool) (Config, error) {
	if !cfg.Scope.Valid() || cfg.Scope.Product != "notes" {
		return cfg, ErrSource
	}
	validator := &Repository{cfg: cfg, local: local}
	cfg.Product = "notes"
	cfg.EntityKind = entityKind
	cfg.ReceiptKind = receiptKind
	cfg.BinaryKind, cfg.ValidateBinary = nil, nil
	cfg.ValidateRow = func(_ context.Context, kind, id string, raw []byte) error {
		return validator.validatePersonal(kind, id, raw)
	}
	cfg.ValidateCatalog = validator.validateRelations
	return cfg, nil
}
func (r *Repository) PrivateStorageScope() storage.Scope { return r.cfg.Scope }

func (r *Repository) Close() {
	if r.filas != nil {
		// Que no quede ninguna escritura a medias.
		r.cerrado.Store(true)
		r.escribiendo.Lock()
		r.filas.Close()
		r.escribiendo.Unlock()
		r.fotos.Olvidar()
		return
	}
	r.engine.Close()
}

// Initialize prepara el motor. Sobre filas no hay nada que preparar.
func (r *Repository) Initialize(ctx context.Context) error {
	if r.filas != nil {
		return nil
	}
	return r.engine.Initialize(ctx)
}

// RefreshPrivateData vuelve a leer el catálogo del almacén: tras compactarlo con el
// repositorio abierto (Sytue Office), para que no recuerde versiones que ya no están.
// Sobre filas no hace falta: cada consulta mira la revisión.
func (r *Repository) RefreshPrivateData(ctx context.Context) error {
	if r.filas != nil {
		return nil
	}
	return r.engine.RefreshPrivateData(ctx)
}

// ImportLegacySnapshot trae al motor la instantánea de la edición conectada. Sobre filas
// no hay de dónde: lo de antes lo pasa a la base quien la abre (local/cuadernos).
func (r *Repository) ImportLegacySnapshot(ctx context.Context) error {
	if r.filas != nil {
		return nil
	}
	return r.engine.ImportLegacySnapshot(ctx)
}

func (r *Repository) ReadRaw(ctx context.Context, kind, id string) ([]byte, error) {
	if r.filas != nil {
		c, err := r.readyVersion(ctx, kind, id)
		if err != nil {
			return nil, err
		}
		return r.readJSON(ctx, c)
	}
	return r.engine.ReadRaw(ctx, kind, id)
}

func (r *Repository) start(ctx context.Context) (context.Context, func(), error) {
	if r.filas != nil {
		if r.cerrado.Load() {
			return nil, nil, ErrClosed
		}
		return ctx, func() {}, nil
	}
	return r.engine.Start(ctx)
}

// selected son las filas de la clase kind, en el orden del motor (por su objeto).
func (r *Repository) selected(ctx context.Context, kind string) ([]cabeza, error) {
	if r.filas != nil {
		f, err := r.fotoActual(ctx)
		if err != nil {
			return nil, err
		}
		return f.cabezas(kind), nil
	}
	versions, err := r.engine.Selected(kind)
	if err != nil {
		return nil, err
	}
	out := make([]cabeza, len(versions))
	for i := range versions {
		out[i] = cabeza{motor: &versions[i]}
	}
	return out, nil
}

// readyVersion es la fila de la clase kind con ese id, en cualquier estado.
func (r *Repository) readyVersion(ctx context.Context, kind, id string) (cabeza, error) {
	if r.filas != nil {
		f, err := r.fotoActual(ctx)
		if err != nil {
			return cabeza{}, err
		}
		fila, _ := f.buscar(kind, id)
		if fila == nil {
			return cabeza{}, ErrNotFound
		}
		return cabeza{fila: fila}, nil
	}
	version, err := r.engine.ReadyVersion(kind, id)
	if err != nil {
		return cabeza{}, err
	}
	return cabeza{motor: &version}, nil
}

// readJSON es el JSON de la fila c, de quien llama (lo borra al acabar).
func (r *Repository) readJSON(ctx context.Context, c cabeza) ([]byte, error) {
	if c.fila != nil {
		return slices.Clone(c.fila.json), nil
	}
	return r.engine.ReadJSON(ctx, *c.motor)
}

func (r *Repository) mutate(ctx context.Context, operation string, input any, prepare func(context.Context) (string, string, string, []byte, error)) ([]byte, error) {
	if r.filas != nil {
		return r.mutarFilas(ctx, prepare)
	}
	return r.engine.Mutate(ctx, operation, input, prepare)
}
