// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"

	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/paralelo"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

// # Bases sobre otro almacén de filas
//
// La edición conectada guarda Bases en el motor de registros (storage/records). Sytue
// Office lo guardaba también ahí, y con 20.000 registros abrir se iba en leer el motor
// —su diario entero, cada registro en base64 dentro de su línea y la validación del
// catálogo— antes de que Bases leyera lo suyo (PLAN-EDICION-LOCAL §5.6, «Abrir Calendar
// y Bases en frío»). El plan B de §5.6 es guardar las mismas filas en SQLite
// (local/tablas), como Calendar (calendar/filas.go).
//
// Lo que cambia es solo DÓNDE están las filas: el repositorio es el mismo, con las mismas
// reglas, las mismas lecturas (lo leído se guarda por revisión, foto.go) y las mismas
// escrituras, que se preparan igual y escriben una fila con las comprobaciones que hace
// el motor antes de publicarla (filaPreparada). Filas es lo que necesita de ese almacén.
//
// Lo que no hay sobre filas es lo que el motor hace por la red: retomar una operación que
// un corte dejó a medias (cada escritura se confirma entera o no se hace, así que no
// queda ninguna pendiente) y refrescar desde otro dispositivo. Lo que escribe otro
// proceso (el «Traer» del Hub) se ve en la siguiente lectura: la revisión es la del
// almacén.

// Fila es una fila de Bases en un almacén de filas.
type Fila struct {
	// Kind e ID son su clase (SourceKind) y su identificador.
	Kind, ID string
	// Estado es «live» o «trash», el de su JSON (records.EstadoDe).
	Estado string
	// JSON es la fila tal cual la escribe el repositorio.
	JSON []byte
	// Fichero es la huella SHA-256 del fichero que cita, en hexadecimal: el de la ficha de
	// un adjunto mientras lo retiene; "" en las demás.
	Fichero string
}

// Filas es un almacén de las filas de Bases que no es el motor de registros.
type Filas interface {
	// Revision cambia con cada escritura confirmada, de este proceso o de otro.
	Revision(ctx context.Context) (uint64, error)
	// Fila es el JSON de la fila kind/id, viva o en la papelera; records.ErrNotFound si
	// no está (records.Repository.ReadRaw).
	Fila(ctx context.Context, kind, id string) ([]byte, error)
	// Vivas son las filas vivas de esas clases, por su clase y su id (el orden del
	// catálogo del motor), y la revisión de la que salen, de una vez.
	Vivas(ctx context.Context, kinds ...string) (uint64, []Fila, error)
	// Escribir guarda f —sustituye a la que tenga su clase e id— solo si la revisión
	// sigue siendo antes, y da la nueva. datos, si no es nil, son los bytes del fichero
	// que cita f (un adjunto nuevo), que se guardan con ella. Si la revisión cambió,
	// ErrOtraRevision y no guarda nada.
	Escribir(ctx context.Context, antes uint64, f Fila, datos []byte) (uint64, error)
	// LeerFichero copia a out el fichero de esa huella, de tamano bytes, comprobando que
	// sigue siendo él.
	LeerFichero(ctx context.Context, sha string, tamano int64, out io.Writer) error
	// Close suelta el almacén.
	Close()
}

// ErrOtraRevision: el almacén cambió entre leerlo y escribir; se vuelve a preparar la
// escritura sobre lo nuevo.
var ErrOtraRevision = errors.New("bases: el almacén cambió mientras se preparaba la escritura")

// intentosDeEscribir es cuántas veces se prepara una escritura si otro proceso escribe
// entre medias. Con el «Traer» del Hub (el único otro que escribe, con Bases cerrado) no
// debería pasar ni una.
const intentosDeEscribir = 5

// NewSobre es el repositorio de Bases sobre filas, con el alcance scope. El repositorio
// se queda con filas: cerrarlo las cierra.
func NewSobre(scope storage.Scope, filas Filas) (*Repository, error) {
	if !scope.Valid() || scope.Product != "bases" || filas == nil {
		return nil, ErrBases
	}
	return &Repository{scope: scope, filas: filas}, nil
}

// leerCrudo es el JSON de la fila kind/id, viva o en la papelera.
func (r *Repository) leerCrudo(ctx context.Context, kind, id string) ([]byte, error) {
	if r.filas != nil {
		return r.filas.Fila(ctx, kind, id)
	}
	return r.core.ReadRaw(ctx, kind, id)
}

// vivasDeFilas es readByKind sobre filas.
func (r *Repository) vivasDeFilas(ctx context.Context, kind string) ([][]byte, error) {
	_, filas, err := r.filas.Vivas(ctx, kind)
	if err != nil {
		return nil, err
	}
	out := make([][]byte, len(filas))
	for i, f := range filas {
		out[i] = f.JSON
	}
	return out, ctx.Err()
}

// leidaDeFilas es leida sobre filas: lo guardado si la revisión no ha cambiado (con sus
// escrituras pendientes ya aplicadas) o lo que se lee ahora, que se guarda. Leer lo hace
// una sola goroutine: la primera pantalla pide a la vez las bases, las tablas y la
// primera página, y cada una lo leería entero.
func (r *Repository) leidaDeFilas(ctx context.Context) (foto, error) {
	if f, ok, err := r.guardadaDeFilas(ctx); err != nil || ok {
		return f, err
	}
	r.leyendo.Lock()
	defer r.leyendo.Unlock()
	if f, ok, err := r.guardadaDeFilas(ctx); err != nil || ok {
		return f, err
	}
	revision, filas, err := r.filas.Vivas(ctx, "field", "file", "record")
	if err != nil {
		return foto{}, err
	}
	leidas := make([]filaDeFoto, len(filas))
	paralelo.Repartir(len(filas), func(i int) { leidas[i] = descodificarFila(filas[i].Kind, filas[i].JSON, nil) })
	f, err := componerFoto(ctx, leidas)
	if err != nil {
		return foto{}, err
	}
	// Con la revisión de lo leído (la de la misma lectura), no la de antes de leer: si
	// otro escribió entre medias, lo leído ya lo tiene.
	r.fotos.Poner(revision, f)
	return f, nil
}

// guardadaDeFilas es lo guardado de la revisión actual del almacén, con sus escrituras
// pendientes ya aplicadas; false si no hay.
func (r *Repository) guardadaDeFilas(ctx context.Context) (foto, bool, error) {
	revision, err := r.filas.Revision(ctx)
	if err != nil {
		return foto{}, false, err
	}
	f, ok := r.fotos.De(revision)
	if ok && f.pendientes != nil {
		f = f.aplicar()
		r.fotos.Poner(revision, f)
	}
	return f, ok, nil
}

// mutarFilas es la mutación del motor sobre filas: prepara la fila con fn y la guarda si
// nadie escribió entre medias (si no, otra vez sobre lo nuevo). datos son los bytes del
// fichero que cita, si es un adjunto nuevo. Da la clase, el id y el JSON escritos.
//
// Lo de después de escribir es lo de antes con esa fila (foto.con), como tras una
// escritura propia que el motor confirma como el único cambio: aquí lo confirma la
// revisión, que solo sube en uno si nadie más escribió.
func (r *Repository) mutarFilas(ctx context.Context, fn prepararFila, datos []byte) (string, string, []byte, error) {
	r.escribiendo.Lock()
	defer r.escribiendo.Unlock()
	for intento := 1; ; intento++ {
		revision, err := r.filas.Revision(ctx)
		if err != nil {
			return "", "", nil, err
		}
		kind, id, estado, raw, err := fn(ctx)
		if err != nil {
			return "", "", nil, err
		}
		f, err := filaPreparada(kind, id, estado, raw, datos)
		if err != nil {
			return "", "", nil, err
		}
		// Lo leído al preparar, si es de la revisión sobre la que se escribe.
		leido, hay := r.fotos.De(revision)
		nueva, err := r.filas.Escribir(ctx, revision, f, datos)
		if errors.Is(err, ErrOtraRevision) && intento < intentosDeEscribir {
			continue
		}
		if err != nil {
			return "", "", nil, err
		}
		if hay {
			if despues, ok := leido.con(kind, id, raw); ok {
				r.fotos.Poner(nueva, despues)
			}
		}
		return kind, id, raw, nil
	}
}

// filaPreparada es la fila que prepara una operación con las comprobaciones que hace el
// motor antes de publicarla (ValidateRow de recordsConfiguration, el tamaño y que su
// estado sea el de su JSON) y el fichero que cita. datos, si los hay, tienen que ser los
// del fichero que cita, con su huella y su tamaño.
func filaPreparada(kind, id, estado string, raw, datos []byte) (Fila, error) {
	if !SourceKind(kind) || !storage.Identifier(id) || len(raw) > records.MaxEntityJSON || !json.Valid(raw) {
		return Fila{}, ErrBases
	}
	if e, err := records.EstadoDe(raw); err != nil || e != estado {
		return Fila{}, ErrBases
	}
	fichero, tamano, err := ficheroDe(kind, raw)
	if err != nil {
		return Fila{}, err
	}
	if datos != nil {
		suma := sha256.Sum256(datos)
		if fichero == "" || hex.EncodeToString(suma[:]) != fichero || int64(len(datos)) != tamano {
			return Fila{}, ErrBases
		}
	}
	return Fila{Kind: kind, ID: id, Estado: estado, JSON: raw, Fichero: fichero}, nil
}

// Comprobar falla si f no es una fila que escribiría el repositorio: su clase, su id, su
// JSON, su estado y el fichero que cita (filaPreparada). Es lo que comprueba quien pasa
// las filas de un almacén a otro (local/tablas, al migrar).
func Comprobar(f Fila) error {
	g, err := filaPreparada(f.Kind, f.ID, f.Estado, f.JSON, nil)
	if err != nil {
		return err
	}
	if g.Fichero != f.Fichero {
		return ErrBases
	}
	return nil
}

// ficheroDe es la huella y el tamaño del fichero que cita la fila: el de la ficha de un
// adjunto que lo retiene; "" si no cita ninguno (una ficha soltada, SoltarAdjuntos).
func ficheroDe(kind string, raw []byte) (string, int64, error) {
	if kind != "file" {
		return "", 0, nil
	}
	var f fichaAdjunto
	if json.Unmarshal(raw, &f) != nil {
		return "", 0, ErrBases
	}
	row := f.Retenido.Row
	if row == (records.SnapshotRow{}) {
		return "", 0, nil
	}
	if row.Kind != binarioAdjunto || row.ID != f.ID || row.Validate() != nil {
		return "", 0, ErrBases
	}
	return row.SHA256, row.Size, nil
}

// pendienteDeFilas: sobre filas no queda nada por subir ni a medias; cada escritura se
// confirma entera o no se hace.
func (r *Repository) pendienteDeFilas() offline.PendingWork {
	return offline.PendingWork{Scope: r.scope}
}

// Volcar son todas las filas del motor —vivas y en la papelera—, por su clase y su id,
// con el fichero que cita cada una: lo que hay que pasar a otro almacén de filas para
// que el repositorio sobre él enseñe lo mismo (local/tablas, la primera vez). Sobre
// filas, lo mismo de ese almacén no hace falta: ErrBases.
func (r *Repository) Volcar(parent context.Context) ([]Fila, error) {
	if r.core == nil {
		return nil, ErrBases
	}
	ctx, done, err := r.core.Start(parent)
	if err != nil {
		return nil, err
	}
	defer done()
	catalog, err := r.core.Catalog()
	if err != nil {
		return nil, err
	}
	entries, err := catalog.Entries()
	if err != nil {
		return nil, err
	}
	out := make([]Fila, len(entries))
	fallos := make([]error, len(entries))
	paralelo.Repartir(len(entries), func(i int) {
		e := entries[i]
		raw, err := catalog.ReadJSON(ctx, e)
		if err != nil {
			fallos[i] = err
			return
		}
		fichero, _, err := ficheroDe(e.Kind, raw)
		out[i], fallos[i] = Fila{Kind: e.Kind, ID: e.ID, Estado: e.State, JSON: raw, Fichero: fichero}, err
	})
	for i, err := range fallos {
		if err != nil {
			return nil, err
		}
		if out[i].Estado != "live" && out[i].Estado != "trash" {
			return nil, ErrBases
		}
	}
	return out, ctx.Err()
}
