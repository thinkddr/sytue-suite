// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package cuadernos es Notepads de Sytue Office sobre SQLite: el plan B de
// PLAN-EDICION-LOCAL §5.6, como la libreta de Contacts (`local/libreta`), la fototeca de
// Photos (`local/fototeca`) y el almanaque de Calendar (`local/almanaque`). En el almacén
// de registros, cada versión de cada nota quedaba en su diario: lo borrado del todo solo
// se iba del disco compactándolo (al «Eliminar para siempre» y al cerrar), y abrir leía el
// diario entero, que crece con cada guardado (con 5.000 notas guardadas cien veces, 60 s
// y 4,2 GB sin compactar).
//
// # Qué hay en la base
//
// `Datos/notes/cuadernos.sqlite`, en claro y en modo WAL (el Hub lee mientras Notepads
// escribe), con un solo escritor:
//
//   - `fila`: cada fila de Notepads (el cuaderno, la nota con su imagen dentro, la
//     etiqueta, su marca, el recordatorio…) con su JSON tal cual, por su clase e id, y su
//     estado (`live`, o `trash` si tiene deleted_at). Una escritura sustituye la fila de
//     su clase e id; ninguna se quita (lo borrado del todo es una lápida sin contenido,
//     como en el motor).
//   - `meta`: la versión del esquema, la revisión (sube con cada escritura) y la marca de
//     la migración.
//
// Al lado sigue `diario` (con su clave en `diario.clave`): el diario sellado donde la
// pantalla de Notepads guarda los borradores del editor y la cola de capturas. No es de
// la base ni del almacén de antes, y no se toca.
//
// # Las mismas reglas que Notepads
//
// No hay otra lógica que la del repositorio de Notepads: [Cuadernos] es su almacén de
// filas (`notes.Filas`) y el repositorio se monta encima (`notes.NewSobre`,
// [AbrirRepositorio]). Abrir lee todas las filas de una consulta y las valida enteras como
// el motor al abrir; cada escritura se prepara y se valida igual, y aquí solo se guarda
// la fila que cambia, si nadie escribió entre medias (la revisión).
//
// La edición conectada no cambia: sigue con el repositorio sobre el motor.
package cuadernos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/basesqlite"
	"git.sytue.eu/sytue/one/apps/nucleo/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Fichero es el nombre de la base dentro de la carpeta del producto «notes».
const Fichero = "cuadernos.sqlite"

// ErrSoloLectura es lo que contesta cualquier escritura en una base abierta para leer.
var ErrSoloLectura = errors.New("cuadernos: abierta en solo lectura")

// ErrSinMigrar: en esa carpeta no hay base de cuadernos, o aún no tiene lo del almacén de
// antes (Notepads no se ha abierto desde que la hay). Quien lee desde otra app sigue con
// el almacén de registros.
var ErrSinMigrar = errors.New("cuadernos: todavía no hay base SQLite en esta carpeta")

// Cuadernos es la base de Notepads de este equipo. Es el almacén de filas del
// repositorio de Notepads (notes.Filas).
type Cuadernos struct {
	ruta  string
	scope storage.Scope
	// db es el escritor: una conexión, BEGIN IMMEDIATE. Nil en solo lectura.
	db *sql.DB
	// leer son las conexiones de las consultas: en WAL no esperan al escritor.
	leer *sql.DB
	// ahora es el reloj de la marca de la migración; las pruebas lo fijan.
	ahora func() time.Time
	// vaciado vacía el diario de la base poco después de escribir: lo que se reescribe o
	// se borra del todo se va del disco sin esperar a cerrar (almacen.Vaciado). Era la
	// compactación en el acto que el almacén hacía al «Eliminar para siempre».
	vaciado almacen.Vaciado
}

var _ notes.Filas = (*Cuadernos)(nil)

// Alcance es el de las notas de la persona sujeto en Sytue Office: el mismo con el que
// las guardaba el almacén de registros.
func Alcance(sujeto string) storage.Scope {
	return storage.Scope{Tenant: "local", Subject: sujeto, Product: "notes"}
}

// Opciones de AbrirCon y AbrirRepositorio.
type Opciones struct {
	// Avance, si no es nil, dice cómo va el paso del almacén de antes a la base
	// (migrar.go). Sin almacén de antes, o con la base ya migrada, no se llama.
	Avance func(almacen.Avance)
}

// Abrir abre (o crea) la base de la carpeta dir (la del producto «notes») de la persona
// sujeto y, la primera vez, pasa a ella lo que hubiera en el almacén de registros de esa
// carpeta (migrar.go). Quien llama se asegura de que nadie más escribe en Notepads
// mientras tanto: Notepads es de una sola copia y el Hub trae con las apps cerradas.
func Abrir(ctx context.Context, dir, sujeto string) (*Cuadernos, error) {
	return AbrirCon(ctx, dir, sujeto, Opciones{})
}

// AbrirCon es Abrir con sus opciones: Notepads enseña así cómo va la migración
// (HayQueMigrar dice antes si la habrá).
func AbrirCon(ctx context.Context, dir, sujeto string, o Opciones) (*Cuadernos, error) {
	x, err := abrirBase(ctx, dir, Alcance(sujeto))
	if err != nil {
		return nil, err
	}
	if err := x.migrar(ctx, dir, o.Avance); err != nil {
		x.Close()
		return nil, err
	}
	return x, nil
}

// AbrirRepositorio es el repositorio de Notepads sobre la base de dir (AbrirCon), como
// lo usa Sytue Office. Cerrar el repositorio cierra la base.
func AbrirRepositorio(ctx context.Context, dir, sujeto string, o Opciones) (*notes.Repository, error) {
	x, err := AbrirCon(ctx, dir, sujeto, o)
	if err != nil {
		return nil, err
	}
	return x.Repositorio()
}

// Repositorio es el repositorio de Notepads sobre x, con las reglas de Sytue Office (las
// de notes.NewLocal: la nota de imagen con la imagen dentro y los enlaces a ficheros del
// equipo). Se queda con x: cerrarlo la cierra.
func (x *Cuadernos) Repositorio() (*notes.Repository, error) {
	repo, err := notes.NewSobre(x.scope, x)
	if err != nil {
		x.Close()
		return nil, err
	}
	return repo, nil
}

// AbrirLectura abre en SOLO LECTURA la base de la carpeta dir para otra app (el Hub): no
// crea nada, no escribe nada y lee lo último que Notepads confirmó mientras sigue
// escribiendo. ErrSinMigrar si aún no hay base (o no tiene lo de antes).
func AbrirLectura(ctx context.Context, dir, sujeto string) (*Cuadernos, error) {
	ruta := filepath.Join(dir, Fichero)
	leer, err := basesqlite.Lectura(ruta, 5*time.Second, 2)
	if errors.Is(err, basesqlite.ErrSinBase) {
		return nil, ErrSinMigrar
	}
	if err != nil {
		return nil, err
	}
	x := &Cuadernos{ruta: ruta, scope: Alcance(sujeto), leer: leer, ahora: time.Now}
	if ok, err := migrada(ctx, leer); err != nil || !ok {
		_ = leer.Close()
		if err == nil || errors.Is(err, errSinEsquema) {
			err = ErrSinMigrar
		}
		return nil, err
	}
	return x, nil
}

// abrirBase abre (o crea) la base de dir y su esquema, sin migrar nada.
func abrirBase(ctx context.Context, dir string, scope storage.Scope) (*Cuadernos, error) {
	if !scope.Valid() || scope.Product != "notes" {
		return nil, notes.ErrSource
	}
	ruta := filepath.Join(dir, Fichero)
	// secure_delete: lo que una edición sustituye (el texto de antes de una nota, la
	// nota borrada del todo) se sobrescribe con ceros en la base, como en la libreta.
	db, leer, err := basesqlite.Abrir(ctx, ruta, esquema)
	if err != nil {
		return nil, fmt.Errorf("cuadernos: preparar la base: %w", err)
	}
	return &Cuadernos{ruta: ruta, scope: scope, db: db, leer: leer, ahora: time.Now}, nil
}

// Cerrar suelta la base. SQLite vuelca y borra su diario al cerrarse la última conexión
// (si el Hub la tiene abierta, lo hará él al cerrar).
func (x *Cuadernos) Cerrar() error {
	if x == nil {
		return nil
	}
	var errs []error
	if x.leer != nil {
		errs = append(errs, x.leer.Close())
	}
	if x.db != nil {
		// El escritor, el último: es el que vuelca el diario al cerrarse.
		x.vaciado.Parar()
		errs = append(errs, x.db.Close())
	}
	return errors.Join(errs...)
}

// Close es Cerrar sin error (notes.Filas, y quien cierra repositorios).
func (x *Cuadernos) Close() { _ = x.Cerrar() }

// Ruta es el fichero de la base.
func (x *Cuadernos) Ruta() string { return x.ruta }

// Scope es el alcance de las notas de la base.
func (x *Cuadernos) Scope() storage.Scope { return x.scope }

// CopiarEnCaliente deja en destino una copia coherente de la base abierta (`VACUUM
// INTO`), sin cerrarla: la copia de seguridad (`copia.BaseAbierta`).
func (x *Cuadernos) CopiarEnCaliente(ctx context.Context, destino string) error {
	db := x.db
	if db == nil {
		db = x.leer
	}
	_, err := db.ExecContext(ctx, "VACUUM INTO ?", destino)
	return err
}

// Revision es la de la base: sube con cada escritura, de este proceso o de otro
// (notes.Filas).
func (x *Cuadernos) Revision(ctx context.Context) (uint64, error) {
	return revisionDe(ctx, x.leer)
}

// consulta es lo que tienen en común una base y una transacción.
type consulta interface {
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
}

func revisionDe(ctx context.Context, q consulta) (uint64, error) {
	var valor string
	if err := q.QueryRowContext(ctx, `SELECT valor FROM meta WHERE clave = 'revision'`).Scan(&valor); err != nil {
		return 0, err
	}
	return strconv.ParseUint(valor, 10, 64)
}

// Leer da todas las filas de la base y la revisión de la que salen, de una vez
// (notes.Filas).
func (x *Cuadernos) Leer(ctx context.Context) (notes.Contenido, error) {
	// Una transacción de lectura: en WAL, las dos consultas ven la misma base aunque
	// Notepads confirme otra escritura entre medias.
	tx, err := x.leer.BeginTx(ctx, nil)
	if err != nil {
		return notes.Contenido{}, err
	}
	defer func() { _ = tx.Rollback() }()
	return leerTodo(ctx, tx, "")
}

// Vivas son las filas vivas (las que no están en la papelera), en el orden de la base:
// lo que lee el Hub para buscar, «Hoy» y los avisos.
func (x *Cuadernos) Vivas(ctx context.Context) ([]notes.Fila, error) {
	tx, err := x.leer.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	c, err := leerTodo(ctx, tx, "live")
	return c.Filas, err
}

// leerTodo es Leer sobre q, ya dentro de una transacción: las filas con ese estado, o
// todas si es "".
func leerTodo(ctx context.Context, q consulta, estado string) (notes.Contenido, error) {
	revision, err := revisionDe(ctx, q)
	if err != nil {
		return notes.Contenido{}, err
	}
	var n int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM fila WHERE ? = '' OR estado = ?`, estado, estado).Scan(&n); err != nil {
		return notes.Contenido{}, err
	}
	c := notes.Contenido{Revision: revision, Filas: make([]notes.Fila, 0, n)}
	rs, err := q.QueryContext(ctx, `SELECT clase, id, estado, json FROM fila WHERE ? = '' OR estado = ?`, estado, estado)
	if err != nil {
		return notes.Contenido{}, err
	}
	defer func() { _ = rs.Close() }()
	for rs.Next() {
		var f notes.Fila
		if err := rs.Scan(&f.Kind, &f.ID, &f.State, &f.JSON); err != nil {
			return notes.Contenido{}, err
		}
		c.Filas = append(c.Filas, f)
	}
	return c, rs.Err()
}

// Escribir guarda la fila f si la revisión sigue siendo antes, y da la nueva
// (notes.Filas): sustituye a la que tenga su misma clase e id.
func (x *Cuadernos) Escribir(ctx context.Context, antes uint64, f notes.Fila) (uint64, error) {
	if x.db == nil {
		return 0, ErrSoloLectura
	}
	tx, err := x.db.BeginTx(ctx, nil) // BEGIN IMMEDIATE: una a la vez, también entre procesos
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	actual, err := revisionDe(ctx, tx)
	if err != nil {
		return 0, err
	}
	if actual != antes {
		return 0, notes.ErrOtraRevision
	}
	if _, err := tx.ExecContext(ctx, sqlPonerFila, argumentos(f)...); err != nil {
		return 0, err
	}
	nueva := actual + 1
	if _, err := tx.ExecContext(ctx, `UPDATE meta SET valor = ? WHERE clave = 'revision'`, strconv.FormatUint(nueva, 10)); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	// Lo de antes de esta fila sigue en el diario hasta vaciarlo (almacen.Vaciado).
	x.vaciado.Pronto(ctx, x.vaciar)
	return nueva, nil
}

// vaciar vuelca el diario a la base y lo deja vacío. Va por el escritor, que es una sola
// conexión: no pisa ninguna escritura a medias.
func (x *Cuadernos) vaciar(ctx context.Context) bool {
	return almacen.VaciarDiario(ctx, x.db, "cuadernos")
}

// sqlPonerFila escribe una fila, o sustituye la que tenga su clase e id.
const sqlPonerFila = `INSERT INTO fila (clase, id, estado, json) VALUES (?, ?, ?, ?)
	ON CONFLICT (clase, id) DO UPDATE SET estado = excluded.estado, json = excluded.json`

// argumentos son los de sqlPonerFila para f: el JSON, como texto (así se lee y se
// compara en la base).
func argumentos(f notes.Fila) []any {
	return []any{f.Kind, f.ID, f.State, string(f.JSON)}
}
