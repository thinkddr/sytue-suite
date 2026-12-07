// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package tablas

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/bases"
)

// # Los ficheros de los adjuntos
//
// Los bytes de cada adjunto van a `objetos/<ab>/<sha>`, en claro y por la huella SHA-256
// de sus bytes: el mismo sitio y la misma forma que en el almacén de registros, así que
// migrar no copia ni un byte. Dos adjuntos con los mismos bytes comparten el fichero.
// Es lo mismo que hace la fototeca (`local/fototeca`), y por las mismas razones poner y
// quitar van con el cerrojo de escritura de SQLite, para que otro proceso no borre un
// fichero que esta escritura está a punto de citar ni cite uno que otro está borrando:
//
//   - un fichero nuevo se escribe a un temporal (`objetos/.subida-*`), se sincroniza y,
//     DENTRO de la transacción que escribe su ficha, se renombra a su sitio (colocar);
//   - un fichero que deja de citarse (una ficha soltada al borrar su adjunto: Bases de
//     Sytue Office no los recupera) se apunta en `por_borrar` en la misma transacción, y
//     después se borra, de uno en uno y con el cerrojo, si sigue sin citarlo nadie
//     (borrarPendientes). Era lo que hacía la compactación del almacén al cerrar;
//   - lo que un corte deja sin citar —un temporal, o un fichero ya en su sitio cuya
//     transacción no llegó a confirmarse— lo barre la siguiente apertura (barrer).
//
// Lo que había en `objetos/` al migrar es también del almacén de antes, que se conserva
// sin tocar: se apunta en `de_antes` y no se borra hasta que la persona borre lo de antes
// (antes.go), aunque Bases deje de citarlo.

const prefijoSubida = ".subida-"

// esHuella dice si s es una huella SHA-256 en hexadecimal y en minúsculas, como las
// guarda el almacén: el nombre de un fichero de objetos/, nunca una ruta.
func esHuella(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == sha256.Size && hex.EncodeToString(b) == s
}

// rutaObjeto es dónde va el fichero de esa huella.
func (x *Tablas) rutaObjeto(sha string) string {
	return filepath.Join(x.dir, "objetos", sha[:2], sha)
}

// subida es un fichero escrito a su temporal, que aún no está en su sitio.
type subida struct {
	tmp   string
	sha   string
	bytes int64
}

// tirar quita el temporal, si sigue ahí (no llegó a colocarse).
func (s *subida) tirar() {
	if s != nil && s.tmp != "" {
		_ = os.Remove(s.tmp)
		s.tmp = ""
	}
}

// subir escribe datos a un temporal de objetos/, sincronizado, con su huella.
func (x *Tablas) subir(ctx context.Context, datos []byte) (*subida, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(filepath.Join(x.dir, "objetos"), prefijoSubida+"*")
	if err != nil {
		return nil, err
	}
	s := &subida{tmp: tmp.Name(), bytes: int64(len(datos))}
	_, err = tmp.Write(datos)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		s.tirar()
		return nil, err
	}
	suma := sha256.Sum256(datos)
	s.sha = hex.EncodeToString(suma[:])
	return s, nil
}

// colocar pone en su sitio el temporal de s, dentro de la transacción tx que lo cita: si
// ya había un fichero con esa huella, se queda el que había (son los mismos bytes) y se
// tira el temporal. Lo quita de lo que queda por borrar.
func (x *Tablas) colocar(ctx context.Context, tx *sql.Tx, s *subida) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM por_borrar WHERE sha = ?`, s.sha); err != nil {
		return err
	}
	destino := x.rutaObjeto(s.sha)
	if info, err := os.Stat(destino); err == nil && info.Mode().IsRegular() && info.Size() == s.bytes {
		s.tirar()
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(destino), 0o700); err != nil {
		return err
	}
	if err := os.Rename(s.tmp, destino); err != nil {
		return err
	}
	s.tmp = ""
	return nil
}

// apuntarParaBorrar anota en tx que ese fichero puede haber dejado de citarse.
func apuntarParaBorrar(ctx context.Context, tx *sql.Tx, sha string) error {
	if !esHuella(sha) {
		return nil
	}
	_, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO por_borrar (sha) VALUES (?)`, sha)
	return err
}

// citado dice si alguna fila cita el fichero sha, o si es del almacén de antes.
func citado(ctx context.Context, q consulta, sha string) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM fila WHERE fichero = ?)
		OR EXISTS (SELECT 1 FROM de_antes WHERE sha = ?)`, sha, sha).Scan(&n)
	return n != 0, err
}

// tx hace f en una transacción del escritor (BEGIN IMMEDIATE), sin subir la revisión:
// lo que cambia es objetos/, no lo que ve Bases.
func (x *Tablas) tx(ctx context.Context, f func(*sql.Tx) error) error {
	if x.db == nil {
		return ErrSoloLectura
	}
	tx, err := x.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// borrarPendientes borra los ficheros apuntados en por_borrar que ya no cita nadie, cada
// uno con el cerrojo de escritura. Lo que no puede, lo deja para la próxima vez.
func (x *Tablas) borrarPendientes(ctx context.Context) {
	if x.db == nil {
		return
	}
	shas, err := columna(ctx, x.db, `SELECT sha FROM por_borrar`)
	if err != nil {
		return
	}
	for _, sha := range shas {
		err := x.tx(ctx, func(tx *sql.Tx) error {
			en, err := citado(ctx, tx, sha)
			if err != nil {
				return err
			}
			if !en && esHuella(sha) {
				if err := os.Remove(x.rutaObjeto(sha)); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
			_, err = tx.ExecContext(ctx, `DELETE FROM por_borrar WHERE sha = ?`, sha)
			return err
		})
		if err != nil {
			slog.Debug("tablas: no se pudo borrar un fichero; otra vez será", "sha", sha, "error", err)
			return
		}
	}
}

// edadParaBarrer es lo que tiene que tener un fichero sin citar para que barrer lo quite:
// uno más nuevo puede ser de una escritura en curso en otro proceso.
const edadParaBarrer = 10 * time.Minute

// barrer quita de objetos/ los ficheros que no cita nadie (ni Bases ni el almacén de
// antes) y los temporales viejos: lo que dejó un corte (ver arriba). Va con el cerrojo de
// escritura. Devuelve cuántos y cuánto.
func (x *Tablas) barrer(ctx context.Context) (int, int64, error) {
	var n int
	var liberados int64
	err := x.tx(ctx, func(tx *sql.Tx) error {
		vivos, err := citados(ctx, tx, true)
		if err != nil {
			return err
		}
		n, liberados, err = x.barrerCarpeta(ctx, vivos, nil, true)
		return err
	})
	return n, liberados, err
}

// sqlDeAntes son los ficheros del almacén de antes, apuntados al migrar.
const sqlDeAntes = `SELECT sha FROM de_antes`

// citados son los ficheros que cita q: los de las fichas y, con deAntes, los del almacén
// de antes.
func citados(ctx context.Context, q consulta, deAntes bool) (map[string]bool, error) {
	consultas := []string{`SELECT DISTINCT fichero FROM fila WHERE fichero IS NOT NULL`}
	if deAntes {
		consultas = append(consultas, sqlDeAntes)
	}
	return conjunto(ctx, q, consultas...)
}

// conjunto son las huellas que dan las consultas, juntas.
func conjunto(ctx context.Context, q consulta, consultas ...string) (map[string]bool, error) {
	vivos := map[string]bool{}
	for _, c := range consultas {
		shas, err := columna(ctx, q, c)
		if err != nil {
			return nil, err
		}
		for _, sha := range shas {
			vivos[sha] = true
		}
	}
	return vivos, nil
}

// barrerCarpeta quita de objetos/ lo que sobra (sobra) de entre lo que no es de los
// últimos edadParaBarrer, salvo lo que está en deAntes: un fichero del almacén de antes
// no es de ninguna subida en curso, por nuevo que parezca (una migración recién hecha).
// Sin quitar, solo lo cuenta.
func (x *Tablas) barrerCarpeta(ctx context.Context, vivos, deAntes map[string]bool, quitar bool) (int, int64, error) {
	var n int
	var liberados int64
	limite := x.ahora().Add(-edadParaBarrer)
	err := filepath.WalkDir(filepath.Join(x.dir, "objetos"), func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() || !d.Type().IsRegular() || !sobra(d.Name(), vivos) {
			return nil
		}
		info, err := d.Info()
		if err != nil || (info.ModTime().After(limite) && !deAntes[d.Name()]) {
			return nil //nolint:nilerr // un fichero que no se deja mirar, o nuevo, se deja estar
		}
		// G122: objetos/ es de Bases; si entretanto algo pone ahí un enlace, Remove quita
		// el enlace, nunca lo que apunta.
		if !quitar || os.Remove(ruta) == nil { //nolint:gosec // G122: ver arriba
			n++
			liberados += info.Size()
		}
		return nil
	})
	return n, liberados, err
}

// sobra dice si un fichero de objetos/ con ese nombre no lo cita nadie: una huella que no
// está entre las vivas o un temporal (de una subida, o de compactar el almacén de antes).
func sobra(nombre string, vivos map[string]bool) bool {
	if esHuella(nombre) {
		return !vivos[nombre]
	}
	return strings.HasPrefix(nombre, prefijoSubida) || strings.HasPrefix(nombre, ".compactando-")
}

// existe falla si no está en su sitio el fichero de esa huella.
func (x *Tablas) existe(sha string) error {
	if !esHuella(sha) {
		return fmt.Errorf("%w: huella %q", bases.ErrBases, sha)
	}
	if info, err := os.Stat(x.rutaObjeto(sha)); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("tablas: falta el fichero %s", sha)
	}
	return nil
}

// copiarObjeto copia a out el fichero de esa huella, de tamano bytes, comprobando que
// sigue siendo él: si sus bytes ya no son los de su huella, falla (lo copiado ya está en
// out).
func (x *Tablas) copiarObjeto(ctx context.Context, sha string, tamano int64, out io.Writer) error {
	if !esHuella(sha) || tamano < 0 {
		return bases.ErrBases
	}
	o, err := os.Open(x.rutaObjeto(sha))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("tablas: falta el fichero %s", sha)
	}
	if err != nil {
		return err
	}
	defer func() { _ = o.Close() }()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(lectorConContexto{ctx, o}, tamano+1))
	if err != nil {
		return err
	}
	if n != tamano || hex.EncodeToString(h.Sum(nil)) != sha {
		return fmt.Errorf("tablas: el fichero %s no coincide con su huella", sha)
	}
	return nil
}

// lectorConContexto corta una lectura larga si se cancela.
type lectorConContexto struct {
	ctx context.Context
	r   io.Reader
}

func (c lectorConContexto) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// columna es la primera columna de cada fila de una consulta.
func columna(ctx context.Context, q consulta, consultaSQL string, args ...any) ([]string, error) {
	rs, err := q.QueryContext(ctx, consultaSQL, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rs.Close() }()
	var out []string
	for rs.Next() {
		var s string
		if err := rs.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rs.Err()
}
