// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cuadernos

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

// # Pasar a la base lo del almacén de antes
//
// Hasta esta base, Notepads de Sytue Office guardaba sus cuadernos en el almacén de
// registros (`registros.jsonl` y compañía, `local/almacen`) de la MISMA carpeta. La
// primera vez que se abre la base con un almacén al lado, se lee entero con el
// repositorio de Notepads (que valida todo, como al abrirlo) y se pasan sus filas, tal
// cual y con su estado, en UNA transacción. Antes de confirmarla se lee la base otra vez
// y se comprueba que tiene exactamente lo leído: cuántas filas hay de cada clase y la
// huella de todas, y que lo que sale de ella es un Notepads válido. Si algo no cuadra no
// se confirma nada.
//
// Solo entonces se apunta la marca (`meta.migrada`, con lo que se pasó), y desde ahí la
// base es Notepads: nadie vuelve a leer ni a escribir el almacén viejo, que se queda
// donde estaba, sin tocar, y NUNCA se borra solo (lo borra la persona: antes.go). Un
// corte a mitad deja la base sin marca y sin nada de lo de antes (la transacción no
// llegó a confirmarse): la próxima vez se repite entera. Una base con marca no se vuelve
// a migrar. Es lo mismo que hacen la libreta, la fototeca y el almanaque.

// Informe es lo que dice la marca de la migración.
type Informe struct {
	Fecha time.Time `json:"fecha"`
	// Origen es de dónde vino: «registros» (el almacén de antes) o «ninguno» (no había).
	Origen string `json:"origen"`
	// Filas son cuántas filas pasaron de cada clase.
	Filas map[string]int `json:"filas,omitempty"`
	// Huella es la de todas las filas, en orden (huellaDeFilas).
	Huella string `json:"huella,omitempty"`
}

// Migracion es la marca de la migración, si la hay (false si aún no se migró).
func (x *Cuadernos) Migracion(ctx context.Context) (Informe, bool, error) {
	var valor string
	err := x.leer.QueryRowContext(ctx, `SELECT valor FROM meta WHERE clave = ?`, claveMigrada).Scan(&valor)
	if errors.Is(err, sql.ErrNoRows) {
		return Informe{}, false, nil
	}
	if err != nil {
		return Informe{}, false, err
	}
	var inf Informe
	if err := json.Unmarshal([]byte(valor), &inf); err != nil {
		return Informe{}, true, err
	}
	return inf, true, nil
}

// HayQueMigrar dice si en dir hay un almacén de registros de Notepads que aún no ha
// pasado a la base: abrirla lo pasará (migrar), y con muchas notas tarda.
func HayQueMigrar(dir string) bool {
	if !almacen.EsAlmacen(dir) {
		return false
	}
	ctx, fin := context.WithTimeout(context.Background(), 5*time.Second)
	defer fin()
	x, err := AbrirLectura(ctx, dir, "lector")
	if err != nil {
		return true
	}
	x.Close()
	return false
}

// migrar pasa a la base lo del almacén de registros de dir, si aún no se hizo, diciendo
// a avance (si no es nil) cómo va.
func (x *Cuadernos) migrar(ctx context.Context, dir string, avance func(almacen.Avance)) error {
	if ok, err := migrada(ctx, x.db); err != nil || ok {
		return err
	}
	if avance == nil {
		avance = func(almacen.Avance) {}
	}
	inf := Informe{Origen: "ninguno"}
	var antes []notes.Fila
	if almacen.EsAlmacen(dir) {
		var hay bool
		var err error
		avance(almacen.Avance{Fase: almacen.FaseAbrir})
		if antes, hay, err = leerAlmacen(ctx, dir, x.scope.Subject); err != nil {
			return fmt.Errorf("cuadernos: leer el almacén de antes: %w", err)
		}
		if hay {
			inf.Origen = "registros"
		}
	}
	inicio := time.Now()
	hecho := false
	err := x.enTransaccion(ctx, func(tx *sql.Tx) error {
		if ok, err := migrada(ctx, tx); err != nil || ok {
			return err // otro proceso acaba de migrar
		}
		var filas int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM fila`).Scan(&filas); err != nil {
			return err
		}
		if filas > 0 {
			// Sin marca y con filas no debería pasar nunca (la migración es una sola
			// transacción): no se mezcla nada.
			return errors.New("cuadernos: la base tiene filas sin la marca de la migración")
		}
		if err := ponerTodo(ctx, tx, antes, avance); err != nil {
			return err
		}
		if len(antes) > 0 {
			avance(almacen.Avance{Fase: almacen.FaseComprobar})
		}
		if err := comprobar(ctx, tx, x.scope.Subject, antes, &inf); err != nil {
			return err
		}
		inf.Fecha = x.ahora().UTC()
		valor, err := json.Marshal(inf)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO meta (clave, valor) VALUES (?, ?)`, claveMigrada, string(valor)); err != nil {
			return err
		}
		hecho = true
		return nil
	})
	if err != nil {
		return fmt.Errorf("cuadernos: pasar las notas a la base: %w", err)
	}
	if hecho && inf.Origen == "registros" {
		slog.Info("cuadernos: notas pasadas del almacén de registros a SQLite", "filas", len(antes),
			"notas", inf.Filas["note"], "duracion", time.Since(inicio).Round(time.Millisecond))
	}
	return nil
}

// enTransaccion hace f en una transacción del escritor (BEGIN IMMEDIATE) que sube la
// revisión. Si f falla, no queda nada.
func (x *Cuadernos) enTransaccion(ctx context.Context, f func(*sql.Tx) error) error {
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
	if _, err := tx.ExecContext(ctx, `UPDATE meta SET valor = CAST(valor AS INTEGER) + 1 WHERE clave = 'revision'`); err != nil {
		return err
	}
	return tx.Commit()
}

// leerAlmacen lee entero el almacén de registros de Notepads de dir con su repositorio
// (el de Sytue Office, notes.NewLocal): todas las filas, en cualquier estado, validadas
// como al abrirlo. hay es falso si el almacén nunca llegó a prepararse (no tiene notas).
func leerAlmacen(ctx context.Context, dir, sujeto string) ([]notes.Fila, bool, error) {
	rec, err := almacen.Abrir(ctx, dir, "notes", sujeto)
	if err != nil {
		return nil, false, err
	}
	defer rec.Cerrar() //nolint:contextcheck // cerrar no se cancela; y sin compactar: el almacén se queda como estaba
	repo, err := notes.NewLocal(rec.Config)
	if err != nil {
		return nil, false, err
	}
	defer repo.Close() //nolint:contextcheck // cerrar no se cancela
	if err := repo.Initialize(ctx); err != nil {
		if errors.Is(err, records.ErrNotReady) {
			return nil, false, nil
		}
		return nil, false, err
	}
	filas, err := repo.TodasLasFilas(ctx)
	if err != nil {
		return nil, false, err
	}
	return filas, true, nil
}

// ponerTodo escribe en tx las filas de antes, diciendo a avance cómo va (como mucho cada
// 100 ms, y al acabar).
func ponerTodo(ctx context.Context, tx *sql.Tx, antes []notes.Fila, avance func(almacen.Avance)) error {
	if len(antes) == 0 {
		return nil
	}
	poner, err := tx.PrepareContext(ctx, sqlPonerFila)
	if err != nil {
		return err
	}
	defer func() { _ = poner.Close() }()
	total := len(antes)
	avance(almacen.Avance{Fase: almacen.FaseCopiar, Total: total})
	paso := time.Now()
	for i, f := range antes {
		if _, err := poner.ExecContext(ctx, argumentos(f)...); err != nil {
			return err
		}
		if i+1 == total || time.Since(paso) > 100*time.Millisecond {
			paso = time.Now()
			avance(almacen.Avance{Fase: almacen.FaseCopiar, Hechas: i + 1, Total: total})
		}
	}
	return nil
}

// comprobar lee la base de tx y comprueba que tiene exactamente las filas de antes (las
// mismas, byte a byte y con su estado) y que son un Notepads válido; lo apunta en inf.
func comprobar(ctx context.Context, tx *sql.Tx, sujeto string, antes []notes.Fila, inf *Informe) error {
	c, err := leerTodo(ctx, tx, "")
	if err != nil {
		return err
	}
	ordenar(c.Filas)
	quiero := slices.Clone(antes)
	ordenar(quiero)
	inf.Filas = porClase(quiero)
	if huella := huellaDeFilas(c.Filas); len(c.Filas) != len(quiero) || huella != huellaDeFilas(quiero) {
		return fmt.Errorf("cuadernos: la base no tiene lo mismo que el almacén de antes (filas %v, quería %v)", porClase(c.Filas), inf.Filas)
	} else if len(quiero) > 0 {
		inf.Huella = huella
	}
	if len(c.Filas) == 0 {
		return nil
	}
	if err := notes.Validar(Alcance(sujeto), c); err != nil {
		return fmt.Errorf("cuadernos: lo pasado no es un Notepads válido: %w", err)
	}
	return nil
}

// ordenar pone las filas por su clase y su id.
func ordenar(filas []notes.Fila) {
	slices.SortFunc(filas, func(a, b notes.Fila) int {
		if n := strings.Compare(a.Kind, b.Kind); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
}

// porClase son cuántas filas hay de cada clase.
func porClase(filas []notes.Fila) map[string]int {
	n := map[string]int{}
	for _, f := range filas {
		n[f.Kind]++
	}
	return n
}

// huellaDeFilas es la huella de las filas en su orden: la clase, el id, el estado y el
// JSON de cada una, con sus longitudes (una fila no se puede confundir con el final de
// otra).
func huellaDeFilas(filas []notes.Fila) string {
	h := sha256.New()
	var b bytes.Buffer
	for _, f := range filas {
		b.Reset()
		_, _ = fmt.Fprintf(&b, "%d:%s%d:%s%d:%s%d:", len(f.Kind), f.Kind, len(f.ID), f.ID, len(f.State), f.State, len(f.JSON))
		_, _ = h.Write(b.Bytes())
		_, _ = h.Write(f.JSON)
	}
	return hex.EncodeToString(h.Sum(nil))
}
