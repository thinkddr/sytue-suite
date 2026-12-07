// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendar

import (
	"context"
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/model"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// # Calendar sobre otro almacén de filas
//
// La edición conectada guarda Calendar en el motor de registros (storage/records). Sytue
// Office lo guardaba también ahí, y abrir 20.000 eventos se iba en leer el motor: su
// diario entero, cada registro en base64 dentro de su línea, el JSON de cada agregado
// en base64 dentro del registro y la validación del motor antes que la de Calendar
// (PLAN-EDICION-LOCAL §5.6, «Abrir Calendar y Bases en frío»). El plan B de §5.6 es
// guardar las mismas filas en SQLite (local/almanaque) y leerlas de una consulta.
//
// Lo que cambia es solo DÓNDE están las filas: el repositorio es el mismo, con las
// mismas reglas, la misma instantánea validada entera al abrir (ahora, de lo que da
// Leer) y las mismas escrituras, que componen y validan el cambio sobre ella antes de
// guardarlo. Filas es lo que necesita de ese almacén.

// Filas es un almacén de las filas de Calendar que no es el motor de registros.
type Filas interface {
	// Revision cambia con cada escritura confirmada, de este proceso o de otro (el
	// «Traer» del Hub).
	Revision(ctx context.Context) (uint64, error)
	// Leer da todo lo guardado y la revisión de la que sale, de una vez.
	Leer(ctx context.Context) (Contenido, error)
	// Escribir guarda las filas del agregado a —sustituyen a las que tenían esas mismas
	// clase e id— solo si la revisión sigue siendo antes, y da la nueva. Si cambió,
	// ErrOtraRevision y no guarda nada.
	Escribir(ctx context.Context, antes uint64, a model.Aggregate) (uint64, error)
	// Close suelta el almacén.
	Close()
}

// Contenido es todo lo que hay en un almacén de filas: cada fila de Calendar, la última
// que se escribió con su clase e id. Una escritura sustituye las filas de su agregado
// y añade las nuevas, pero nunca quita ninguna (lo borrado lleva deleted_at:
// model.Snapshot.WithAggregates no deja que un agregado pierda filas), así que las filas
// bastan: a qué agregado es cada una lo sabe la instantánea.
type Contenido struct {
	Revision uint64
	Filas    []model.Row
}

// ErrOtraRevision: el almacén cambió entre leerlo y escribir; se vuelve a preparar la
// escritura sobre lo nuevo.
var ErrOtraRevision = errors.New("calendar: el almacén cambió mientras se preparaba la escritura")

// intentosDeEscribir es cuántas veces se prepara una escritura si otro proceso escribe
// entre medias. Con el «Traer» del Hub (el único otro que escribe, con Calendar
// cerrado) no debería pasar ni una.
const intentosDeEscribir = 5

// NewSobre es el repositorio de Calendar sobre filas, con el alcance scope. El
// repositorio se queda con filas: cerrarlo las cierra.
func NewSobre(scope storage.Scope, filas Filas) (*Repository, error) {
	if !scope.Valid() || scope.Product != "calendar" || filas == nil {
		return nil, model.ErrSnapshot
	}
	return &Repository{scope: scope, filas: filas}, nil
}

// Componer es la instantánea de c, validada entera como un grafo (model.NewSnapshot).
func Componer(scope storage.Scope, c Contenido) (*model.Snapshot, error) {
	return model.NewSnapshot(scope, c.Filas)
}

// fotoDeFilas es foto sobre filas: la guardada si la revisión no ha cambiado; si no, se
// lee todo y se compone. Leer lo hace una sola goroutine: la primera pantalla pide las
// semanas de todos los calendarios a la vez, y cada una lo leería entero.
func (r *Repository) fotoDeFilas(ctx context.Context) (uint64, *model.Snapshot, error) {
	revision, err := r.filas.Revision(ctx)
	if err != nil {
		return 0, nil, err
	}
	if s, ok := r.fotos.De(revision); ok {
		return revision, s, nil
	}
	r.leyendo.Lock()
	defer r.leyendo.Unlock()
	if revision, err = r.filas.Revision(ctx); err != nil {
		return 0, nil, err
	}
	if s, ok := r.fotos.De(revision); ok {
		return revision, s, nil
	}
	c, err := r.filas.Leer(ctx)
	if err != nil {
		return 0, nil, err
	}
	s, err := Componer(r.scope, c)
	if err != nil {
		return 0, nil, err
	}
	if err := ctx.Err(); err != nil {
		return 0, nil, err
	}
	r.fotos.Poner(c.Revision, s)
	return c.Revision, s, nil
}

// mutarFilas es mutate sobre filas: prepara el cambio sobre la instantánea, lo compone
// y valida, y lo guarda si nadie escribió entre medias (si no, otra vez sobre lo
// nuevo). La compuesta es la instantánea de después: es exactamente la que daría leer.
func (r *Repository) mutarFilas(ctx context.Context, prepare func(*model.Snapshot) (model.Aggregate, error)) (model.Aggregate, error) {
	r.escribiendo.Lock()
	defer r.escribiendo.Unlock()
	for intento := 1; ; intento++ {
		revision, s, err := r.fotoDeFilas(ctx)
		if err != nil {
			return model.Aggregate{}, err
		}
		a, err := prepare(s)
		if err != nil {
			return model.Aggregate{}, err
		}
		candidate, err := s.WithAggregates([]model.Aggregate{a})
		if err != nil {
			return model.Aggregate{}, err
		}
		nueva, err := r.filas.Escribir(ctx, revision, a)
		if errors.Is(err, ErrOtraRevision) && intento < intentosDeEscribir {
			continue
		}
		if err != nil {
			return model.Aggregate{}, err
		}
		r.fotos.Poner(nueva, candidate)
		return a, nil
	}
}

// pendienteDeFilas: sobre filas no queda nada por subir ni a medias; cada escritura se
// confirma entera o no se hace.
func (r *Repository) pendienteDeFilas() offline.PendingWork {
	return offline.PendingWork{Scope: r.scope}
}
