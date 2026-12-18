// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync/atomic"

	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/paralelo"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

// # Notepads sobre otro almacén de filas
//
// La edición conectada guarda Notepads en el motor de registros (storage/records), y
// Sytue Office lo guardaba también ahí, en el almacén en claro de `local/almacen`. El
// plan B de §5.6 (PLAN-EDICION-LOCAL) es guardar las MISMAS filas en SQLite
// (local/cuadernos), como ya hicieron Photos, Contacts y Calendar: el motor lleva un
// diario con cada versión de cada fila, que hay que compactar para que lo borrado se vaya
// del disco, y que al abrir se lee entero.
//
// Lo que cambia es solo DÓNDE están las filas. El repositorio es el mismo, con las
// mismas reglas: cada consulta y cada escritura pasan por el mismo código que sobre el
// motor, que pide las filas de una clase (cabezas), una por su id y su JSON. Sobre filas,
// las da una instantánea de todo lo guardado (foto), validada entera al leerla con las
// reglas con las que el motor valida al abrir (cada fila, validatePersonal, y el grafo de
// cuadernos y grupos, validateRelations) y guardada mientras la revisión del almacén no
// cambie. Una escritura se prepara sobre esa foto, se valida igual y se guarda solo si
// nadie escribió entre medias; si no, se prepara otra vez sobre lo nuevo. Filas es lo que
// necesita de ese almacén.

// Fila es una fila de Notepads tal cual: su clase (`notebook`, `note`, `tag`…), su id,
// su estado (`live`, o `trash` si tiene deleted_at: el que le daría el motor) y su JSON.
type Fila struct {
	Kind, ID, State string
	JSON            []byte
}

// Filas es un almacén de las filas de Notepads que no es el motor de registros.
type Filas interface {
	// Revision cambia con cada escritura confirmada, de este proceso o de otro (el
	// «Traer» del Hub).
	Revision(ctx context.Context) (uint64, error)
	// Leer da todo lo guardado y la revisión de la que sale, de una vez.
	Leer(ctx context.Context) (Contenido, error)
	// Escribir guarda f —sustituye a la que tenga su misma clase e id— solo si la
	// revisión sigue siendo antes, y da la nueva. Si cambió, ErrOtraRevision y no guarda
	// nada.
	Escribir(ctx context.Context, antes uint64, f Fila) (uint64, error)
	// Close suelta el almacén.
	Close()
}

// Contenido es todo lo que hay en un almacén de filas: la última fila que se escribió
// de cada clase e id. Ninguna se quita: lo borrado lleva deleted_at, y lo «borrado del
// todo» (PurgeNote) es una lápida sin contenido, como en el motor.
type Contenido struct {
	Revision uint64
	Filas    []Fila
}

// ErrOtraRevision: el almacén cambió entre leerlo y escribir; se vuelve a preparar la
// escritura sobre lo nuevo.
var ErrOtraRevision = errors.New("notes: el almacén cambió mientras se preparaba la escritura")

// intentosDeEscribir es cuántas veces se prepara una escritura si otro proceso escribe
// entre medias. Con el «Traer» del Hub (el único otro que escribe, con Notepads cerrado)
// no debería pasar ni una.
const intentosDeEscribir = 5

// NewSobre es el repositorio de Notepads de Sytue Office (las reglas de NewLocal) sobre
// filas, con el alcance scope. El repositorio se queda con filas: cerrarlo las cierra.
func NewSobre(scope storage.Scope, filas Filas) (*Repository, error) {
	if !scope.Valid() || scope.Product != "notes" || filas == nil {
		return nil, ErrSource
	}
	return &Repository{cfg: Config{Scope: scope, Product: "notes"}, local: true, filas: filas}, nil
}

// Validar comprueba que c es un Notepads válido para el alcance scope con las reglas de
// NewSobre: lo que se comprueba de lo guardado al leerlo (cada fila y el grafo de
// cuadernos y grupos). Es lo que comprueba quien pasa a filas lo de otro almacén.
func Validar(scope storage.Scope, c Contenido) error {
	if !scope.Valid() || scope.Product != "notes" {
		return ErrSource
	}
	r := &Repository{cfg: Config{Scope: scope, Product: "notes"}, local: true}
	_, err := r.componer(c)
	return err
}

// TodasLasFilas es todo lo que guarda el repositorio, cada fila con su estado y por su
// clase e id: lo que pasa a otro almacén de filas (local/cuadernos) desde el motor.
// Quien la recibe es su dueño.
func (r *Repository) TodasLasFilas(parent context.Context) ([]Fila, error) {
	ctx, done, err := r.start(parent)
	if err != nil {
		return nil, err
	}
	defer done()
	if r.filas != nil {
		f, err := r.fotoActual(ctx)
		if err != nil {
			return nil, err
		}
		return f.todas(), nil
	}
	catalog, err := r.engine.Catalog()
	if err != nil {
		return nil, err
	}
	entries, err := catalog.Entries()
	if err != nil {
		return nil, err
	}
	out := make([]Fila, 0, len(entries))
	for _, e := range entries {
		if e.Binary {
			return nil, ErrSource // Notepads no guarda ficheros aparte
		}
		raw, err := catalog.ReadJSON(ctx, e)
		if err != nil {
			return nil, err
		}
		out = append(out, Fila{Kind: e.Kind, ID: e.ID, State: e.State, JSON: raw})
	}
	return out, nil
}

// cabeza es lo que el repositorio lee de una fila: la versión actual del motor o la
// fila de la foto. Una de las dos.
type cabeza struct {
	motor *storage.ObjectVersion
	fila  *filaDeFoto
}

// estado es el de la fila: `live` o `trash`.
func (c cabeza) estado() string {
	if c.fila != nil {
		return c.fila.estado
	}
	return c.motor.Commit.State
}

// foto es lo guardado en filas en una revisión, validado entero: por clase, sus filas
// en el orden en que las da el motor (por su objeto, una huella de la clase y el id),
// para que todo lo que sale en el orden de Selected salga igual. Una foto no cambia:
// una escritura propia hace otra (con).
type foto struct {
	clases map[string][]*filaDeFoto
}

// filaDeFoto es una fila de la foto. Sus bytes no salen de ella: readJSON da una copia.
type filaDeFoto struct {
	// objeto es la huella de la clase y el id con la que el motor nombra su objeto: da
	// su orden.
	objeto [sha256.Size]byte
	kind   string
	id     string
	estado string
	json   []byte
	// relacion es la de los cuadernos y las notas, descodificada al validar la foto:
	// checkNoteRelations la mira en cada escritura sin volver a leer cada nota.
	relacion rowRelation
	// buscable es lo que Search mira de una nota, guardado la primera vez que busca
	// (paraBuscar). La fila no cambia nunca: una nota que cambia es una fila nueva.
	buscable atomic.Pointer[notaBuscable]
}

// objetoDe es la huella con la que el motor nombra el objeto de esa clase y ese id
// (records.Repository.object, sin su prefijo, que es el mismo para todos).
func objetoDe(kind, id string) [sha256.Size]byte {
	return sha256.Sum256([]byte(kind + "\x00" + id))
}

// cabezas son las filas de la clase kind, en el orden del motor.
func (f *foto) cabezas(kind string) []cabeza {
	filas := f.clases[kind]
	out := make([]cabeza, len(filas))
	for i, fila := range filas {
		out[i] = cabeza{fila: fila}
	}
	return out
}

// buscar es la fila de la clase kind con ese id, y dónde está o iría.
func (f *foto) buscar(kind, id string) (*filaDeFoto, int) {
	filas := f.clases[kind]
	objeto := objetoDe(kind, id)
	i, ok := slices.BinarySearchFunc(filas, objeto, func(a *filaDeFoto, b [sha256.Size]byte) int {
		return bytes.Compare(a.objeto[:], b[:])
	})
	if !ok {
		return nil, i
	}
	return filas[i], i
}

// con es la foto con fila puesta (sustituye a la que tenga su clase e id). No toca f.
func (f *foto) con(fila *filaDeFoto) *foto {
	clases := make(map[string][]*filaDeFoto, len(f.clases)+1)
	for k, v := range f.clases {
		clases[k] = v
	}
	antes, i := f.buscar(fila.kind, fila.id)
	filas := slices.Clone(f.clases[fila.kind])
	if antes != nil {
		filas[i] = fila
	} else {
		filas = slices.Insert(filas, i, fila)
	}
	clases[fila.kind] = filas
	return &foto{clases: clases}
}

// todas son las filas de la foto por su clase e id, con sus bytes copiados.
func (f *foto) todas() []Fila {
	var out []Fila
	for _, filas := range f.clases {
		for _, fila := range filas {
			out = append(out, Fila{Kind: fila.kind, ID: fila.id, State: fila.estado, JSON: slices.Clone(fila.json)})
		}
	}
	slices.SortFunc(out, func(a, b Fila) int {
		if n := strings.Compare(a.Kind, b.Kind); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

// relaciones son los cuadernos (con su padre) y las notas (con su cuaderno y su grupo)
// de la foto, en cualquier estado: lo que comprueba validateRelations.
func (f *foto) relaciones() (map[string]*string, map[string]rowRelation) {
	books := make(map[string]*string, len(f.clases["notebook"]))
	for _, fila := range f.clases["notebook"] {
		books[fila.id] = fila.relacion.ParentID
	}
	notes := make(map[string]rowRelation, len(f.clases["note"]))
	for _, fila := range f.clases["note"] {
		notes[fila.id] = fila.relacion
	}
	return books, notes
}

// validarRelaciones es validateRelations sobre la foto.
func (f *foto) validarRelaciones() error {
	books, notes := f.relaciones()
	if err := validateNotebookParents(books); err != nil {
		return err
	}
	return validateNoteGroups(books, notes)
}

// filaValidada es fila como estará en la foto, si la cumple: las comprobaciones con las
// que el motor acepta una fila al leerla o al escribirla (validateMutation): clase e id
// válidos, JSON válido y no demasiado grande, las reglas de Notepads
// (validatePersonal) y el estado que da su deleted_at. La fila de la foto tiene su copia
// de los bytes.
func (r *Repository) filaValidada(fila Fila) (*filaDeFoto, error) {
	if !storage.SourceCursorValid(storage.LegacySourceCursor{Kind: fila.Kind, ID: fila.ID}) || len(fila.JSON) > MaxEntityJSON || !json.Valid(fila.JSON) {
		return nil, ErrSource
	}
	if err := r.validatePersonal(fila.Kind, fila.ID, fila.JSON); err != nil {
		return nil, err
	}
	if estado, err := records.EstadoDe(fila.JSON); err != nil || estado != fila.State {
		return nil, ErrSource
	}
	out := &filaDeFoto{objeto: objetoDe(fila.Kind, fila.ID), kind: fila.Kind, id: fila.ID, estado: fila.State, json: slices.Clone(fila.JSON)}
	if fila.Kind == "notebook" || fila.Kind == "note" {
		if json.Unmarshal(fila.JSON, &out.relacion) != nil || out.relacion.ID != fila.ID {
			return nil, ErrSource
		}
	}
	return out, nil
}

// componer es la foto de c, validada entera (filaValidada y validarRelaciones). Las
// filas se validan en paralelo; si varias fallan, el error es el de la primera.
func (r *Repository) componer(c Contenido) (*foto, error) {
	filas := make([]*filaDeFoto, len(c.Filas))
	errs := make([]error, len(c.Filas))
	paralelo.Repartir(len(c.Filas), func(i int) {
		filas[i], errs[i] = r.filaValidada(c.Filas[i])
	})
	for _, err := range errs {
		if err != nil {
			return nil, err // el primero, en el orden de las filas
		}
	}
	f := &foto{clases: map[string][]*filaDeFoto{}}
	for _, fila := range filas {
		f.clases[fila.kind] = append(f.clases[fila.kind], fila)
	}
	for _, de := range f.clases {
		slices.SortFunc(de, func(a, b *filaDeFoto) int { return bytes.Compare(a.objeto[:], b.objeto[:]) })
		for i := 1; i < len(de); i++ {
			if de[i].objeto == de[i-1].objeto {
				return nil, ErrSource // dos filas con la misma clase e id
			}
		}
	}
	if err := f.validarRelaciones(); err != nil {
		return nil, err
	}
	return f, nil
}

// fotoFijada es la foto sobre la que se prepara una escritura (mutarFilas): lo que lee
// prepare es exactamente aquello sobre lo que se escribe.
type fotoFijada struct {
	r *Repository
	f *foto
}

type fotoFijadaKey struct{}

// fotoActual es la foto de lo guardado: la fijada en ctx si se está preparando una
// escritura; si no, la de la revisión de ahora (fotoDeFilas).
func (r *Repository) fotoActual(ctx context.Context) (*foto, error) {
	if fijada, ok := ctx.Value(fotoFijadaKey{}).(fotoFijada); ok && fijada.r == r {
		return fijada.f, nil
	}
	_, f, err := r.fotoDeFilas(ctx)
	return f, err
}

// fotoDeFilas es la foto guardada si la revisión no ha cambiado; si no, se lee todo y se
// compone. Leer lo hace una sola goroutine a la vez: las primeras consultas de la
// pantalla llegan juntas y cada una lo leería entero.
func (r *Repository) fotoDeFilas(ctx context.Context) (uint64, *foto, error) {
	if r.cerrado.Load() {
		return 0, nil, ErrClosed
	}
	revision, err := r.filas.Revision(ctx)
	if err != nil {
		return 0, nil, err
	}
	if f, ok := r.fotos.De(revision); ok {
		return revision, f, nil
	}
	r.leyendo.Lock()
	defer r.leyendo.Unlock()
	if revision, err = r.filas.Revision(ctx); err != nil {
		return 0, nil, err
	}
	if f, ok := r.fotos.De(revision); ok {
		return revision, f, nil
	}
	c, err := r.filas.Leer(ctx)
	if err != nil {
		return 0, nil, err
	}
	f, err := r.componer(c)
	if err != nil {
		return 0, nil, err
	}
	if err := ctx.Err(); err != nil {
		return 0, nil, err
	}
	r.fotos.Poner(c.Revision, f)
	return c.Revision, f, nil
}

// mutarFilas es mutate sobre filas: prepara la fila sobre la foto (fijada en el
// contexto de prepare), la valida como el motor, comprueba que la foto con ella sigue
// siendo un grafo válido y la guarda si nadie escribió entre medias (si no, otra vez
// sobre lo nuevo). La foto con la fila es exactamente la que daría leer. Da el JSON
// guardado, de quien llama.
func (r *Repository) mutarFilas(ctx context.Context, prepare func(context.Context) (string, string, string, []byte, error)) ([]byte, error) {
	if r.cerrado.Load() {
		return nil, ErrClosed
	}
	r.escribiendo.Lock()
	defer r.escribiendo.Unlock()
	for intento := 1; ; intento++ {
		revision, f, err := r.fotoDeFilas(ctx)
		if err != nil {
			return nil, err
		}
		kind, id, state, raw, err := prepare(context.WithValue(ctx, fotoFijadaKey{}, fotoFijada{r: r, f: f}))
		if err != nil {
			return nil, err
		}
		fila := Fila{Kind: kind, ID: id, State: state, JSON: raw}
		puesta, err := r.filaValidada(fila)
		if err != nil {
			clear(raw)
			return nil, err
		}
		candidata := f.con(puesta)
		if kind == "notebook" || kind == "note" {
			if err := candidata.validarRelaciones(); err != nil {
				clear(raw)
				return nil, err
			}
		}
		nueva, err := r.filas.Escribir(ctx, revision, fila)
		if errors.Is(err, ErrOtraRevision) && intento < intentosDeEscribir {
			clear(raw)
			continue
		}
		if err != nil {
			clear(raw)
			return nil, err
		}
		r.fotos.Poner(nueva, candidata)
		return raw, nil
	}
}

// pendienteDeFilas: sobre filas no queda nada por subir ni a medias; cada escritura se
// confirma entera o no se hace.
func (r *Repository) pendienteDeFilas() offline.PendingWork {
	return offline.PendingWork{Scope: r.cfg.Scope}
}
