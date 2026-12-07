// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package tablas es Bases de Sytue Office sobre SQLite: el plan B de
// PLAN-EDICION-LOCAL §5.6, como el almanaque de Calendar (`local/almanaque`), la libreta
// de Contacts (`local/libreta`) y la fototeca de Photos (`local/fototeca`). Con 20.000
// registros en el almacén de registros, abrir una base se iba en leer el motor —su
// diario entero, cada registro en base64 dentro de su línea y la validación de todo el
// catálogo— antes de que Bases leyera lo suyo (la prueba de carga, `bases/carga_test.go`).
//
// # Qué hay en la base
//
// `Datos/bases/tablas.sqlite`, en claro y en modo WAL (el Hub lee mientras Bases
// escribe), con un solo escritor:
//
//   - `fila`: cada fila de Bases (la base, sus tablas, campos, vistas, registros,
//     comentarios y fichas de adjunto) con su JSON tal cual, por su clase e id, con su
//     estado (viva o en la papelera) y, la ficha de un adjunto, la huella del fichero que
//     cita. Es la verdad: una escritura sustituye una fila o añade una nueva, y ninguna se
//     quita (lo borrado lleva su deleted_at), como en el motor.
//   - `de_antes` y `por_borrar`: qué ficheros de `objetos/` son también del almacén de
//     antes y cuáles han dejado de citarse (objetos.go).
//   - `meta`: la versión del esquema, la revisión (sube con cada escritura) y la marca de
//     la migración.
//
// Los bytes de los adjuntos son ficheros de `objetos/<ab>/<sha>`, en claro y por la
// huella de sus bytes: el mismo sitio y la misma forma que en el almacén de registros y
// en la fototeca, así que migrar no copia ni un byte (objetos.go).
//
// # Las mismas reglas que Bases
//
// No hay otra lógica que la del repositorio de Bases: [Tablas] es su almacén de filas
// (`bases.Filas`) y el repositorio se monta encima (`bases.NewSobre`, [AbrirRepositorio]):
// lo leído se guarda por revisión y cada escritura se prepara y se comprueba igual que
// sobre el motor; aquí solo se guarda la fila que cambia, si nadie escribió entre medias
// (la revisión).
//
// La edición conectada no cambia: sigue con el repositorio sobre el motor.
package tablas

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/basesqlite"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

// Fichero es el nombre de la base dentro de la carpeta del producto «bases».
const Fichero = "tablas.sqlite"

// ErrSoloLectura es lo que contesta cualquier escritura en unas tablas abiertas para leer.
var ErrSoloLectura = errors.New("tablas: abiertas en solo lectura")

// ErrSinMigrar: en esa carpeta no hay base SQLite de Bases, o aún no tiene lo del almacén
// de antes (Bases no se ha abierto desde que la hay). Quien lee desde otra app sigue con
// el almacén de registros.
var ErrSinMigrar = errors.New("tablas: todavía no hay base SQLite de Bases en esta carpeta")

// Tablas es la base de Bases de este equipo. Es el almacén de filas del repositorio de
// Bases (bases.Filas).
type Tablas struct {
	ruta  string
	dir   string
	scope storage.Scope
	// db es el escritor: una conexión, BEGIN IMMEDIATE. Nil en solo lectura.
	db *sql.DB
	// leer son las conexiones de las consultas: en WAL no esperan al escritor.
	leer *sql.DB
	// ahora es el reloj de la marca de la migración y de barrer; las pruebas lo fijan.
	ahora func() time.Time
	// vaciado vacía el diario poco después de escribir: lo que se reescribe se va del
	// disco sin esperar a cerrar (almacen.Vaciado), como en el almanaque.
	vaciado almacen.Vaciado
}

var _ bases.Filas = (*Tablas)(nil)

// Alcance es el de las bases de la persona sujeto en Sytue Office: el mismo con el que
// las guardaba el almacén de registros.
func Alcance(sujeto string) storage.Scope {
	return storage.Scope{Tenant: "local", Subject: sujeto, Product: "bases"}
}

// Opciones de AbrirCon y AbrirRepositorio.
type Opciones struct {
	// Avance, si no es nil, dice cómo va el paso del almacén de antes a la base
	// (migrar.go). Sin almacén de antes, o con la base ya migrada, no se llama.
	Avance func(almacen.Avance)
}

// Abrir abre (o crea) las tablas de la carpeta dir (la del producto «bases») de la
// persona sujeto y, la primera vez, pasa a ellas lo que hubiera en el almacén de
// registros de esa carpeta (migrar.go). Quien llama se asegura de que nadie más escribe
// en Bases mientras tanto: Bases es de una sola copia y nadie más lo escribe.
func Abrir(ctx context.Context, dir, sujeto string) (*Tablas, error) {
	return AbrirCon(ctx, dir, sujeto, Opciones{})
}

// AbrirCon es Abrir con sus opciones: Bases enseña así cómo va la migración
// (HayQueMigrar dice antes si la habrá).
func AbrirCon(ctx context.Context, dir, sujeto string, o Opciones) (*Tablas, error) {
	x, err := abrirBase(ctx, dir, Alcance(sujeto))
	if err != nil {
		return nil, err
	}
	if err := x.migrar(ctx, dir, o.Avance); err != nil {
		x.Close()
		return nil, err
	}
	// Lo que un corte dejó a medias en objetos/ (objetos.go). No impide abrir: lo que no
	// se pueda quitar ahora se queda para la próxima vez.
	x.borrarPendientes(ctx)
	if _, _, err := x.barrer(ctx); err != nil {
		slog.Debug("tablas: no se pudo barrer objetos/; otra vez será", "error", err)
	}
	return x, nil
}

// AbrirRepositorio es el repositorio de Bases sobre las tablas de dir (AbrirCon). Cerrar
// el repositorio cierra la base.
func AbrirRepositorio(ctx context.Context, dir, sujeto string, o Opciones) (*bases.Repository, error) {
	x, err := AbrirCon(ctx, dir, sujeto, o)
	if err != nil {
		return nil, err
	}
	return x.Repositorio()
}

// Repositorio es el repositorio de Bases sobre x. Se queda con x: cerrarlo la cierra. Lo
// que solo pide Sytue Office (la actividad local, SoltarAdjuntos) lo pone la app.
func (x *Tablas) Repositorio() (*bases.Repository, error) {
	repo, err := bases.NewSobre(x.scope, x)
	if err != nil {
		x.Close()
		return nil, err
	}
	return repo, nil
}

// AbrirLectura abre en SOLO LECTURA las tablas de la carpeta dir para otra app (el Hub,
// «Exportar todo»): no crea nada, no escribe nada y lee lo último que Bases confirmó
// mientras sigue escribiendo. ErrSinMigrar si aún no hay base (o no tiene lo de antes).
func AbrirLectura(ctx context.Context, dir, sujeto string) (*Tablas, error) {
	ruta := filepath.Join(dir, Fichero)
	leer, err := basesqlite.Lectura(ruta, 5*time.Second, 2)
	if errors.Is(err, basesqlite.ErrSinBase) {
		return nil, ErrSinMigrar
	}
	if err != nil {
		return nil, err
	}
	x := &Tablas{ruta: ruta, dir: dir, scope: Alcance(sujeto), leer: leer, ahora: time.Now}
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
func abrirBase(ctx context.Context, dir string, scope storage.Scope) (*Tablas, error) {
	if !scope.Valid() || scope.Product != "bases" {
		return nil, bases.ErrBases
	}
	if err := os.MkdirAll(filepath.Join(dir, "objetos"), 0o700); err != nil {
		return nil, err
	}
	ruta := filepath.Join(dir, Fichero)
	// secure_delete: lo que una edición sustituye (el valor de antes de una celda) se
	// sobrescribe con ceros en la base, como en el almanaque.
	db, leer, err := basesqlite.Abrir(ctx, ruta, esquema)
	if err != nil {
		return nil, fmt.Errorf("tablas: preparar la base: %w", err)
	}
	return &Tablas{ruta: ruta, dir: dir, scope: scope, db: db, leer: leer, ahora: time.Now}, nil
}

// Cerrar suelta la base. SQLite vuelca y borra su diario al cerrarse la última conexión
// (si el Hub la tiene abierta, lo hará él al cerrar).
func (x *Tablas) Cerrar() error {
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

// Close es Cerrar sin error (bases.Filas, y quien cierra repositorios).
func (x *Tablas) Close() { _ = x.Cerrar() }

// Ruta es el fichero de la base.
func (x *Tablas) Ruta() string { return x.ruta }

// Scope es el alcance de las bases de la base.
func (x *Tablas) Scope() storage.Scope { return x.scope }

// CopiarEnCaliente deja en destino una copia coherente de la base abierta (`VACUUM
// INTO`), sin cerrarla: la copia de seguridad (`copia.BaseAbierta`). Los ficheros de
// objetos/ los copia ella como los demás: no cambian nunca (su nombre es su huella).
func (x *Tablas) CopiarEnCaliente(ctx context.Context, destino string) error {
	db := x.db
	if db == nil {
		db = x.leer
	}
	_, err := db.ExecContext(ctx, "VACUUM INTO ?", destino)
	return err
}

// Revision es la de la base: sube con cada escritura, de este proceso o de otro
// (bases.Filas).
func (x *Tablas) Revision(ctx context.Context) (uint64, error) {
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

// Fila es el JSON de la fila kind/id, viva o en la papelera; records.ErrNotFound si no
// está (bases.Filas).
func (x *Tablas) Fila(ctx context.Context, kind, id string) ([]byte, error) {
	var raw []byte
	err := x.leer.QueryRowContext(ctx, `SELECT json FROM fila WHERE clase = ? AND id = ?`, kind, id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, records.ErrNotFound
	}
	return raw, err
}

// Vivas son las filas vivas de esas clases (sin ninguna, de todas), por su clase y su
// id, y la revisión de la que salen, de una vez (bases.Filas).
func (x *Tablas) Vivas(ctx context.Context, kinds ...string) (uint64, []bases.Fila, error) {
	// Una transacción de lectura: en WAL, las dos consultas ven la misma base aunque
	// Bases confirme otra escritura entre medias.
	tx, err := x.leer.BeginTx(ctx, nil)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = tx.Rollback() }()
	revision, err := revisionDe(ctx, tx)
	if err != nil {
		return 0, nil, err
	}
	filas, err := leerFilas(ctx, tx, "estado = 'live'", kinds)
	return revision, filas, err
}

// leerFilas son las filas de q que cumplen donde y son de esas clases (sin ninguna, de
// todas), por su clase y su id: el orden del catálogo del motor, que es el que deja
// igual lo que ordena Bases con empates.
func leerFilas(ctx context.Context, q consulta, donde string, kinds []string) ([]bases.Fila, error) {
	consultaSQL := `SELECT clase, id, estado, json, COALESCE(fichero, '') FROM fila WHERE ` + donde
	args := make([]any, len(kinds))
	if len(kinds) > 0 {
		marcas := make([]string, len(kinds))
		for i, k := range kinds {
			marcas[i], args[i] = "?", k
		}
		consultaSQL += ` AND clase IN (` + strings.Join(marcas, ", ") + `)`
	}
	rs, err := q.QueryContext(ctx, consultaSQL+` ORDER BY clase, id`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rs.Close() }()
	var out []bases.Fila
	for rs.Next() {
		var f bases.Fila
		if err := rs.Scan(&f.Kind, &f.ID, &f.Estado, &f.JSON, &f.Fichero); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rs.Err()
}

// Escribir guarda f si la revisión sigue siendo antes, y da la nueva (bases.Filas):
// sustituye a la que tenga su clase e id. datos, si no es nil, son los bytes del fichero
// que cita f, que se ponen en objetos/ con ella; el que deja de citar se quita del disco
// si ya no lo cita nadie (objetos.go).
func (x *Tablas) Escribir(ctx context.Context, antes uint64, f bases.Fila, datos []byte) (uint64, error) {
	if x.db == nil {
		return 0, ErrSoloLectura
	}
	if f.Fichero != "" && !esHuella(f.Fichero) || datos != nil && f.Fichero == "" {
		return 0, bases.ErrBases
	}
	var s *subida
	if datos != nil {
		// Fuera de la transacción: escribir un adjunto grande no retiene el cerrojo.
		var err error
		if s, err = x.subir(ctx, datos); err != nil {
			return 0, err
		}
		defer s.tirar()
		if s.sha != f.Fichero {
			return 0, bases.ErrBases
		}
	}
	var nueva uint64
	var suelto bool
	err := x.tx(ctx, func(tx *sql.Tx) error {
		var err error
		nueva, suelto, err = x.ponerFila(ctx, tx, antes, f, s)
		return err
	})
	if err != nil {
		return 0, err
	}
	if suelto {
		x.borrarPendientes(ctx)
	}
	// Lo de antes de esta fila sigue en el diario hasta vaciarlo (almacen.Vaciado).
	x.vaciado.Pronto(ctx, x.vaciar)
	return nueva, nil
}

// ponerFila escribe f en tx (BEGIN IMMEDIATE: una escritura a la vez, también entre
// procesos) si la revisión sigue siendo antes, con el fichero de s si lo trae. Da la
// revisión nueva y si la fila ha dejado de citar un fichero, que queda apuntado para
// borrar.
func (x *Tablas) ponerFila(ctx context.Context, tx *sql.Tx, antes uint64, f bases.Fila, s *subida) (uint64, bool, error) {
	actual, err := revisionDe(ctx, tx)
	if err != nil {
		return 0, false, err
	}
	if actual != antes {
		return 0, false, bases.ErrOtraRevision
	}
	var viejo string
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(fichero, '') FROM fila WHERE clase = ? AND id = ?`, f.Kind, f.ID).Scan(&viejo)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, false, err
	}
	switch {
	case s != nil:
		if err := x.colocar(ctx, tx, s); err != nil {
			return 0, false, err
		}
	case f.Fichero != "" && f.Fichero != viejo:
		// Citar un fichero que no se trae: tiene que estar ya.
		if err := x.existe(f.Fichero); err != nil {
			return 0, false, err
		}
	}
	if _, err := tx.ExecContext(ctx, sqlPonerFila, f.Kind, f.ID, f.Estado, string(f.JSON), nulo(f.Fichero)); err != nil {
		return 0, false, err
	}
	suelto := viejo != "" && viejo != f.Fichero
	if suelto {
		if err := apuntarParaBorrar(ctx, tx, viejo); err != nil {
			return 0, false, err
		}
	}
	nueva := actual + 1
	if _, err := tx.ExecContext(ctx, `UPDATE meta SET valor = ? WHERE clave = 'revision'`, strconv.FormatUint(nueva, 10)); err != nil {
		return 0, false, err
	}
	return nueva, suelto, nil
}

// vaciar vuelca el diario a la base y lo deja vacío. Va por el escritor, que es una sola
// conexión: no pisa ninguna escritura a medias.
func (x *Tablas) vaciar(ctx context.Context) bool {
	return almacen.VaciarDiario(ctx, x.db, "tablas")
}

// sqlPonerFila escribe una fila, o sustituye la que tenga su clase e id.
const sqlPonerFila = `INSERT INTO fila (clase, id, estado, json, fichero) VALUES (?, ?, ?, ?, ?)
	ON CONFLICT (clase, id) DO UPDATE SET estado = excluded.estado, json = excluded.json, fichero = excluded.fichero`

// nulo es s, o NULL si está vacía: una fila que no cita ningún fichero.
func nulo(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// LeerFichero copia a out el fichero de esa huella, de tamano bytes, comprobando que
// sigue siendo él (bases.Filas).
func (x *Tablas) LeerFichero(ctx context.Context, sha string, tamano int64, out io.Writer) error {
	return x.copiarObjeto(ctx, sha, tamano, out)
}
