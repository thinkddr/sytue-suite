// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package tablas

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

// # Pasar a la base lo del almacén de antes
//
// Hasta esta base, Bases de Sytue Office guardaba sus bases en el almacén de registros
// (`registros.jsonl` y compañía, `local/almacen`) de la MISMA carpeta. La primera vez que
// se abre la base con un almacén al lado, se lee entero con el repositorio de Bases (que
// valida el catálogo como siempre) y se pasan todas sus filas —también las de la
// papelera—, tal cual, en UNA transacción. Antes de confirmarla se lee la base otra vez y
// se comprueba que tiene exactamente lo leído: cuántas filas hay de cada clase y la
// huella de todas (con su estado y el fichero que citan), que cada una es una fila que
// escribiría Bases (`bases.Comprobar`) y que cada adjunto vivo tiene su fichero en
// `objetos/`. Si algo no cuadra no se confirma nada.
//
// Los ficheros de `objetos/` no se copian: son los mismos (objetos.go). Los que hay al
// migrar se apuntan como del almacén de antes, que los sigue citando, y no se borran
// hasta que se borre él.
//
// Solo entonces se apunta la marca (`meta.migrada`, con lo que se pasó), y desde ahí la
// base es Bases: nadie vuelve a leer ni a escribir el almacén viejo, que se queda donde
// estaba, sin tocar, y NUNCA se borra solo (lo borra la persona: antes.go). Un corte a
// mitad deja la base sin marca y sin nada de lo de antes (la transacción no llegó a
// confirmarse): la próxima vez se repite entera. Una base con marca no se vuelve a
// migrar. Es lo mismo que hace el almanaque de Calendar.

// Informe es lo que dice la marca de la migración.
type Informe struct {
	Fecha time.Time `json:"fecha"`
	// Origen es de dónde vino: «registros» (el almacén de antes) o «ninguno» (no había).
	Origen string `json:"origen"`
	// Filas son cuántas filas pasaron de cada clase.
	Filas map[string]int `json:"filas,omitempty"`
	// Ficheros son cuántos ficheros de objetos/ eran del almacén de antes.
	Ficheros int `json:"ficheros,omitempty"`
	// Huella es la de todas las filas, en orden (huellaDeFilas).
	Huella string `json:"huella,omitempty"`
}

// Migracion es la marca de la migración, si la hay (false si aún no se migró).
func (x *Tablas) Migracion(ctx context.Context) (Informe, bool, error) {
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

// HayQueMigrar dice si en dir hay un almacén de registros de Bases que aún no ha pasado
// a la base: abrirla lo pasará (migrar), y con muchos registros tarda.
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
func (x *Tablas) migrar(ctx context.Context, dir string, avance func(almacen.Avance)) error {
	if ok, err := migrada(ctx, x.db); err != nil || ok {
		return err
	}
	if avance == nil {
		avance = func(almacen.Avance) {}
	}
	inf := Informe{Origen: "ninguno"}
	antes, deAntes, err := x.leerLoDeAntes(ctx, dir, avance, &inf)
	if err != nil {
		return err
	}
	inicio := time.Now()
	hecho := false
	err = x.enTransaccion(ctx, func(tx *sql.Tx) error {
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
			return errors.New("tablas: la base tiene filas sin la marca de la migración")
		}
		if err := ponerTodo(ctx, tx, antes, avance); err != nil {
			return err
		}
		for _, sha := range deAntes {
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO de_antes (sha) VALUES (?)`, sha); err != nil {
				return err
			}
		}
		inf.Ficheros = len(deAntes)
		if len(antes) > 0 {
			avance(almacen.Avance{Fase: almacen.FaseComprobar})
		}
		if err := x.comprobar(ctx, tx, antes, &inf); err != nil {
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
		return fmt.Errorf("tablas: pasar las bases a la base SQLite: %w", err)
	}
	if hecho && inf.Origen == "registros" {
		slog.Info("tablas: bases pasadas del almacén de registros a SQLite", "filas", len(antes),
			"registros", inf.Filas["record"], "ficheros", inf.Ficheros, "duracion", time.Since(inicio).Round(time.Millisecond))
	}
	return nil
}

// leerLoDeAntes lee lo que hay que pasar a la base: las filas del almacén de antes de
// dir, si lo hay (y apunta en inf que vienen de él), y los ficheros de su objetos/.
func (x *Tablas) leerLoDeAntes(ctx context.Context, dir string, avance func(almacen.Avance), inf *Informe) ([]bases.Fila, []string, error) {
	if !almacen.EsAlmacen(dir) {
		return nil, nil, nil
	}
	avance(almacen.Avance{Fase: almacen.FaseAbrir})
	antes, hay, err := leerAlmacen(ctx, dir, x.scope.Subject)
	if err != nil {
		return nil, nil, fmt.Errorf("tablas: leer el almacén de antes: %w", err)
	}
	if hay {
		inf.Origen = "registros"
	}
	// Lo que hay en objetos/ es del almacén, lo cite o no Bases.
	deAntes, err := huellasEnObjetos(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("tablas: mirar los ficheros del almacén de antes: %w", err)
	}
	return antes, deAntes, nil
}

// enTransaccion hace f en una transacción del escritor (BEGIN IMMEDIATE) que sube la
// revisión. Si f falla, no queda nada.
func (x *Tablas) enTransaccion(ctx context.Context, f func(*sql.Tx) error) error {
	return x.tx(ctx, func(tx *sql.Tx) error {
		if err := f(tx); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE meta SET valor = CAST(valor AS INTEGER) + 1 WHERE clave = 'revision'`)
		return err
	})
}

// leerAlmacen lee entero el almacén de registros de Bases de dir con su repositorio:
// todas las filas, vivas y en la papelera (bases.Repository.Volcar). hay es falso si el
// almacén nunca llegó a prepararse (no tiene bases).
func leerAlmacen(ctx context.Context, dir, sujeto string) ([]bases.Fila, bool, error) {
	rec, err := almacen.Abrir(ctx, dir, "bases", sujeto)
	if err != nil {
		return nil, false, err
	}
	defer rec.Cerrar() //nolint:contextcheck // cerrar no se cancela; y sin compactar: el almacén se queda como estaba
	repo, err := bases.New(rec.Config)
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
	filas, err := repo.Volcar(ctx)
	return filas, err == nil, err
}

// huellasEnObjetos son los ficheros de objetos/ de dir que tienen una huella por nombre.
func huellasEnObjetos(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(filepath.Join(dir, "objetos"), func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.Type().IsRegular() && esHuella(d.Name()) {
			out = append(out, d.Name())
		}
		return nil
	})
	return out, err
}

// ponerTodo escribe en tx las filas de antes, diciendo a avance cómo va (como mucho cada
// 100 ms, y al acabar).
func ponerTodo(ctx context.Context, tx *sql.Tx, antes []bases.Fila, avance func(almacen.Avance)) error {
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
		// Como texto: es JSON, y así se lee y se compara en la base.
		if _, err := poner.ExecContext(ctx, f.Kind, f.ID, f.Estado, string(f.JSON), nulo(f.Fichero)); err != nil {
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
// mismas, byte a byte, con su estado y su fichero), que cada una es una fila de Bases y
// que cada adjunto vivo tiene su fichero; lo apunta en inf.
func (x *Tablas) comprobar(ctx context.Context, tx *sql.Tx, antes []bases.Fila, inf *Informe) error {
	escritas, err := leerFilas(ctx, tx, "1 = 1", nil)
	if err != nil {
		return err
	}
	ordenar(escritas)
	quiero := slices.Clone(antes)
	ordenar(quiero)
	inf.Filas = porClase(quiero)
	if huella := huellaDeFilas(escritas); len(escritas) != len(quiero) || huella != huellaDeFilas(quiero) {
		return fmt.Errorf("tablas: la base no tiene lo mismo que el almacén de antes (filas %v, quería %v)", porClase(escritas), inf.Filas)
	} else if len(quiero) > 0 {
		inf.Huella = huella
	}
	for _, f := range escritas {
		if err := bases.Comprobar(f); err != nil {
			return fmt.Errorf("tablas: la fila %s %s no es de Bases: %w", f.Kind, f.ID, err)
		}
		if f.Fichero != "" && f.Estado == "live" {
			if err := x.existe(f.Fichero); err != nil {
				return fmt.Errorf("tablas: el adjunto %s: %w", f.ID, err)
			}
		}
	}
	return nil
}

// ordenar pone las filas por su clase y su id, el orden del catálogo del motor.
func ordenar(filas []bases.Fila) {
	slices.SortFunc(filas, func(a, b bases.Fila) int {
		if n := strings.Compare(a.Kind, b.Kind); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
}

// porClase son cuántas filas hay de cada clase.
func porClase(filas []bases.Fila) map[string]int {
	n := map[string]int{}
	for _, f := range filas {
		n[f.Kind]++
	}
	return n
}

// huellaDeFilas es la huella de las filas en su orden: la clase, el id, el estado, el
// fichero y el JSON de cada una, con sus longitudes (una fila no se puede confundir con
// el final de otra).
func huellaDeFilas(filas []bases.Fila) string {
	h := sha256.New()
	var b bytes.Buffer
	for _, f := range filas {
		b.Reset()
		_, _ = fmt.Fprintf(&b, "%d:%s%d:%s%d:%s%d:%s%d:", len(f.Kind), f.Kind, len(f.ID), f.ID, len(f.Estado), f.Estado, len(f.Fichero), f.Fichero, len(f.JSON))
		_, _ = h.Write(b.Bytes())
		_, _ = h.Write(f.JSON)
	}
	return hex.EncodeToString(h.Sum(nil))
}
