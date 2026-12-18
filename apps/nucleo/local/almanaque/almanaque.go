// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package almanaque es Calendar de Sytue Office sobre SQLite: el plan B de
// PLAN-EDICION-LOCAL §5.6, como la libreta de Contacts (`local/libreta`) y la fototeca de
// Photos (`local/fototeca`). La prueba de carga dio, con 20.000 eventos en el almacén de
// registros, de 2,1 a 2,2 s para abrir en el runner del CI (frente a 2 s): casi todo se
// iba en leer el motor —su diario entero, cada registro en base64 dentro de su línea, el
// JSON de cada agregado en base64 dentro del registro y la validación del motor— antes
// de que Calendar validara lo suyo.
//
// # Qué hay en la base
//
// `Datos/calendar/almanaque.sqlite`, en claro y en modo WAL (el Hub lee mientras
// Calendar escribe), con un solo escritor:
//
//   - `fila`: cada fila de Calendar (`calendar/model`) con su JSON tal cual —el
//     calendario, el objeto con su iCalendar entero, cada evento, asistente y
//     recordatorio…—, por su clase e id. Es la verdad: una escritura sustituye las
//     filas de su agregado y añade las nuevas, y ninguna se quita (lo borrado lleva su
//     deleted_at), así que a qué agregado es cada una lo sabe la instantánea.
//   - `meta`: la versión del esquema, la revisión (sube con cada escritura) y la marca de
//     la migración.
//
// # Las mismas reglas que Calendar
//
// No hay otra lógica que la del repositorio de Calendar: [Almanaque] es su almacén de
// filas (`calendar.Filas`) y el repositorio se monta encima (`calendar.NewSobre`,
// [AbrirRepositorio]). Abrir lee todas las filas de una consulta y las valida enteras
// como hasta ahora, como un grafo (`calendar.Componer`); cada escritura se prepara, se
// compone y se valida igual, y aquí solo se guardan las filas del agregado que cambia,
// si nadie escribió entre medias (la revisión).
//
// La edición conectada no cambia: sigue con el repositorio sobre el motor.
package almanaque

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/model"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/basesqlite"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Fichero es el nombre de la base dentro de la carpeta del producto «calendar».
const Fichero = "almanaque.sqlite"

// ErrSoloLectura es lo que contesta cualquier escritura en un almanaque abierto para leer.
var ErrSoloLectura = errors.New("almanaque: abierto en solo lectura")

// ErrSinMigrar: en esa carpeta no hay almanaque, o aún no tiene lo del almacén de antes
// (Calendar no se ha abierto desde que lo hay). Quien lee desde otra app sigue con el
// almacén de registros.
var ErrSinMigrar = errors.New("almanaque: todavía no hay almanaque SQLite en esta carpeta")

// Almanaque es la base de Calendar de este equipo. Es el almacén de filas del
// repositorio de Calendar (calendar.Filas).
type Almanaque struct {
	ruta  string
	scope storage.Scope
	// db es el escritor: una conexión, BEGIN IMMEDIATE. Nil en solo lectura.
	db *sql.DB
	// leer son las conexiones de las consultas: en WAL no esperan al escritor.
	leer *sql.DB
	// ahora es el reloj de la marca de la migración; las pruebas lo fijan.
	ahora func() time.Time
	// vaciado vacía el diario poco después de escribir: lo que se reescribe o se borra
	// se va del disco sin esperar a cerrar (almacen.Vaciado). Era la compactación en el
	// acto que el almacén hacía al borrar un evento o un calendario.
	vaciado almacen.Vaciado
}

var _ calendar.Filas = (*Almanaque)(nil)

// Alcance es el de los calendarios de la persona sujeto en Sytue Office: el mismo con el
// que los guardaba el almacén de registros.
func Alcance(sujeto string) storage.Scope {
	return storage.Scope{Tenant: "local", Subject: sujeto, Product: "calendar"}
}

// Opciones de AbrirCon y AbrirRepositorio.
type Opciones struct {
	// Avance, si no es nil, dice cómo va el paso del almacén de antes a la base
	// (migrar.go). Sin almacén de antes, o con el almanaque ya migrado, no se llama.
	Avance func(almacen.Avance)
}

// Abrir abre (o crea) el almanaque de la carpeta dir (la del producto «calendar») de la
// persona sujeto y, la primera vez, pasa a él lo que hubiera en el almacén de registros
// de esa carpeta (migrar.go). Quien llama se asegura de que nadie más escribe en
// Calendar mientras tanto: Calendar es de una sola copia y el Hub trae con las apps
// cerradas.
func Abrir(ctx context.Context, dir, sujeto string) (*Almanaque, error) {
	return AbrirCon(ctx, dir, sujeto, Opciones{})
}

// AbrirCon es Abrir con sus opciones: Calendar enseña así cómo va la migración
// (HayQueMigrar dice antes si la habrá).
func AbrirCon(ctx context.Context, dir, sujeto string, o Opciones) (*Almanaque, error) {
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

// AbrirRepositorio es el repositorio de Calendar sobre el almanaque de dir (AbrirCon),
// como lo usa Sytue Office: con ConservarRespuestas, ConservarForma y
// SerieALasExcepciones. Cerrar el repositorio cierra la base.
func AbrirRepositorio(ctx context.Context, dir, sujeto string, o Opciones) (*calendar.Repository, error) {
	x, err := AbrirCon(ctx, dir, sujeto, o)
	if err != nil {
		return nil, err
	}
	return x.Repositorio()
}

// Repositorio es el repositorio de Calendar sobre x, con las opciones de Sytue Office
// (AbrirRepositorio). Se queda con x: cerrarlo la cierra.
//
// Las opciones son lo que solo pide la edición local: guardar un evento —o partir su
// serie con «solo este» o «este y los siguientes»— no pisa lo que contestaron los
// invitados mientras el formulario estaba abierto (la respuesta que llega por correo o la
// que baja de la cuenta), ni sube su SEQUENCE si no cambia lo que ellos ven
// (ConservarRespuestas); lo que no cambió se queda escrito como vino de la cuenta
// (ConservarForma), y lo que la persona cambia en la serie llega a sus excepciones
// (SerieALasExcepciones).
func (x *Almanaque) Repositorio() (*calendar.Repository, error) {
	repo, err := calendar.NewSobre(x.scope, x)
	if err != nil {
		x.Close()
		return nil, err
	}
	repo.ConservarRespuestas = true
	repo.ConservarForma = true
	repo.SerieALasExcepciones = true
	return repo, nil
}

// AbrirLectura abre en SOLO LECTURA el almanaque de la carpeta dir para otra app (el
// Hub): no crea nada, no escribe nada y lee lo último que Calendar confirmó mientras
// sigue escribiendo. ErrSinMigrar si aún no hay almanaque (o no tiene lo de antes).
func AbrirLectura(ctx context.Context, dir, sujeto string) (*Almanaque, error) {
	ruta := filepath.Join(dir, Fichero)
	leer, err := basesqlite.Lectura(ruta, 5*time.Second, 2)
	if errors.Is(err, basesqlite.ErrSinBase) {
		return nil, ErrSinMigrar
	}
	if err != nil {
		return nil, err
	}
	x := &Almanaque{ruta: ruta, scope: Alcance(sujeto), leer: leer, ahora: time.Now}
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
func abrirBase(ctx context.Context, dir string, scope storage.Scope) (*Almanaque, error) {
	if !scope.Valid() || scope.Product != "calendar" {
		return nil, model.ErrSnapshot
	}
	ruta := filepath.Join(dir, Fichero)
	// secure_delete: lo que una edición sustituye (el título de antes, una descripción)
	// se sobrescribe con ceros en la base, como en la libreta.
	db, leer, err := basesqlite.Abrir(ctx, ruta, esquema)
	if err != nil {
		return nil, fmt.Errorf("almanaque: preparar la base: %w", err)
	}
	return &Almanaque{ruta: ruta, scope: scope, db: db, leer: leer, ahora: time.Now}, nil
}

// Cerrar suelta la base. SQLite vuelca y borra su diario al cerrarse la última conexión
// (si el Hub la tiene abierta, lo hará él al cerrar).
func (x *Almanaque) Cerrar() error {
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

// Close es Cerrar sin error (calendar.Filas, y quien cierra repositorios).
func (x *Almanaque) Close() { _ = x.Cerrar() }

// Ruta es el fichero de la base.
func (x *Almanaque) Ruta() string { return x.ruta }

// Scope es el alcance de los calendarios de la base.
func (x *Almanaque) Scope() storage.Scope { return x.scope }

// CopiarEnCaliente deja en destino una copia coherente de la base abierta (`VACUUM
// INTO`), sin cerrarla: la copia de seguridad (`copia.BaseAbierta`).
func (x *Almanaque) CopiarEnCaliente(ctx context.Context, destino string) error {
	db := x.db
	if db == nil {
		db = x.leer
	}
	_, err := db.ExecContext(ctx, "VACUUM INTO ?", destino)
	return err
}

// Revision es la de la base: sube con cada escritura, de este proceso o de otro
// (calendar.Filas).
func (x *Almanaque) Revision(ctx context.Context) (uint64, error) {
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
// (calendar.Filas).
func (x *Almanaque) Leer(ctx context.Context) (calendar.Contenido, error) {
	// Una transacción de lectura: en WAL, las dos consultas ven la misma base aunque
	// Calendar confirme otra escritura entre medias.
	tx, err := x.leer.BeginTx(ctx, nil)
	if err != nil {
		return calendar.Contenido{}, err
	}
	defer func() { _ = tx.Rollback() }()
	return leerTodo(ctx, tx)
}

// leerTodo es Leer sobre q, ya dentro de una transacción.
func leerTodo(ctx context.Context, q consulta) (calendar.Contenido, error) {
	revision, err := revisionDe(ctx, q)
	if err != nil {
		return calendar.Contenido{}, err
	}
	var n int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM fila`).Scan(&n); err != nil {
		return calendar.Contenido{}, err
	}
	c := calendar.Contenido{Revision: revision, Filas: make([]model.Row, 0, n)}
	rs, err := q.QueryContext(ctx, `SELECT clase, id, json FROM fila`)
	if err != nil {
		return calendar.Contenido{}, err
	}
	defer func() { _ = rs.Close() }()
	for rs.Next() {
		var f model.Row
		if err := rs.Scan(&f.Kind, &f.ID, &f.JSON); err != nil {
			return calendar.Contenido{}, err
		}
		c.Filas = append(c.Filas, f)
	}
	return c, rs.Err()
}

// Escribir guarda las filas del agregado a si la revisión sigue siendo antes, y da la
// nueva (calendar.Filas): sustituyen a las que tenían su misma clase e id.
func (x *Almanaque) Escribir(ctx context.Context, antes uint64, a model.Aggregate) (uint64, error) {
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
		return 0, calendar.ErrOtraRevision
	}
	poner, err := tx.PrepareContext(ctx, sqlPonerFila)
	if err != nil {
		return 0, err
	}
	defer func() { _ = poner.Close() }()
	for _, f := range a.Rows {
		if err := ponerFila(ctx, poner, f); err != nil {
			return 0, err
		}
	}
	nueva := actual + 1
	if _, err := tx.ExecContext(ctx, `UPDATE meta SET valor = ? WHERE clave = 'revision'`, strconv.FormatUint(nueva, 10)); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	// Lo de antes de estas filas sigue en el diario hasta vaciarlo (almacen.Vaciado).
	x.vaciado.Pronto(ctx, x.vaciar)
	return nueva, nil
}

// vaciar vuelca el diario a la base y lo deja vacío. Va por el escritor, que es una sola
// conexión: no pisa ninguna escritura a medias.
func (x *Almanaque) vaciar(ctx context.Context) bool {
	return almacen.VaciarDiario(ctx, x.db, "almanaque")
}

// sqlPonerFila escribe una fila, o sustituye la que tenga su clase e id.
const sqlPonerFila = `INSERT INTO fila (clase, id, json) VALUES (?, ?, ?)
	ON CONFLICT (clase, id) DO UPDATE SET json = excluded.json`

// ponerFila escribe f con la sentencia sqlPonerFila ya preparada.
func ponerFila(ctx context.Context, poner *sql.Stmt, f model.Row) error {
	// Como texto: es JSON, y así se lee y se compara en la base.
	_, err := poner.ExecContext(ctx, f.Kind, f.ID, string(f.JSON))
	return err
}
