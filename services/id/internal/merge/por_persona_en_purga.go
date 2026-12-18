// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
)

// LO COMÚN A SOLTAR Y A BORRAR LO MUERTO, persona a persona.
//
// Las dos cosas se hacen igual en dos sitios: dentro de la purga de un tenant (sus
// contratos, que nunca la abortan) y fuera, de una persona, desde Sytue ID con la
// cuenta bloqueada. Eran dos copias de cada, y una espera de cerrojo o el contrato
// de escritura de Notepads cambiado en una se habría quedado atrás en la otra.

// paginaEnPurga es cuántas personas se listan y se tratan de una vez dentro de la
// purga de un tenant.
const paginaEnPurga = 1000

// enTxDeFuente corre `fn` en una transacción propia de la base del servicio, como
// la suelta: con su tiempo máximo, la espera de cerrojo acotada y el contrato de
// escritura de Notepads (inocuo en las demás bases).
func enTxDeFuente(ctx context.Context, db pg.Database, fn func(pgx.Tx) error) error {
	ctx, cancel := context.WithTimeout(ctx, tiempoMaxSuelta)
	defer cancel()
	return db.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('lock_timeout',$1,true)`, strconv.FormatInt(EsperaCerrojoSuelta.Milliseconds(), 10)+"ms"); err != nil {
			return err
		}
		if err := notesdb.MarkWriteTransaction(ctx, tx); err != nil {
			return err
		}
		return fn(tx)
	})
}

// recorridoEnPurga es lo que hace un contrato de la purga con cada persona de UNA
// fuente.
type recorridoEnPurga[R any] struct {
	// listar devuelve, en orden, hasta `pagina` personas después de `despues` ("" es
	// el principio). Una lista vacía sin error es que no hay nada que hacer en esta
	// fuente (la tabla no existe, o no queda nadie).
	listar func(ctx context.Context, tx pgx.Tx, despues string, pagina int) ([]string, error)
	// una hace lo suyo con una persona. Un error deja `tx` abortada.
	una func(ctx context.Context, tx pgx.Tx, owner string) (R, error)
	// anotar recibe lo que pasó con cada persona; fallo, lo que falló sin persona
	// (el SAVEPOINT de la fuente, un listado).
	anotar func(owner string, r R, err error)
	fallo  func(err error)
	pagina int
}

// recorrer recorre en `tx` (la transacción de la purga) a todas las personas de la
// fuente, por páginas, y NUNCA aborta la purga: todo va en SAVEPOINT y cualquier
// error se anota.
//
// Cada página va entera en un SAVEPOINT. Si alguien falla, la página se deshace y
// se repite persona a persona, cada una en el suyo, para que lo que falla no se
// lleve lo demás. Así, sin fallos, son una subtransacción por página y no una por
// persona: con miles de personas, más de 64 subtransacciones en una transacción
// desbordan su caché y frenan las instantáneas de toda la instancia. Y por páginas
// y no con un tope, quien queda detrás del tope también se trata.
func (r recorridoEnPurga[R]) recorrer(ctx context.Context, tx pgx.Tx) {
	pagina := r.pagina
	if pagina <= 0 {
		pagina = paginaEnPurga
	}
	sp, err := tx.Begin(ctx)
	if err != nil {
		r.fallo(err)
		return
	}
	defer func() { _ = sp.Rollback(ctx) }()
	despues := ""
	for {
		owners, sigue := r.unaPagina(ctx, sp, despues, pagina)
		if !sigue {
			break
		}
		despues = owners[len(owners)-1]
		if len(owners) < pagina {
			break
		}
	}
	if err := sp.Commit(ctx); err != nil {
		r.fallo(err)
	}
}

// unaPagina lista y trata una página. Devuelve las personas listadas y si hay que
// seguir: no, si el listado falló o vino vacío.
func (r recorridoEnPurga[R]) unaPagina(ctx context.Context, sp pgx.Tx, despues string, pagina int) ([]string, bool) {
	lote, err := sp.Begin(ctx)
	if err != nil {
		r.fallo(err)
		return nil, false
	}
	owners, err := r.listar(ctx, lote, despues, pagina)
	if err != nil || len(owners) == 0 {
		_ = lote.Rollback(ctx)
		if err != nil {
			r.fallo(err)
		}
		return nil, false
	}
	hechos := make([]R, 0, len(owners))
	for _, owner := range owners {
		var hecho R
		if hecho, err = r.una(ctx, lote, owner); err != nil {
			break
		}
		hechos = append(hechos, hecho)
	}
	if err == nil {
		err = lote.Commit(ctx)
	}
	if err == nil {
		for i, owner := range owners {
			r.anotar(owner, hechos[i], nil)
		}
		return owners, true
	}
	_ = lote.Rollback(ctx)
	for _, owner := range owners {
		hecho, err := r.unaEnSuSavepoint(ctx, sp, owner)
		r.anotar(owner, hecho, err)
	}
	return owners, true
}

func (r recorridoEnPurga[R]) unaEnSuSavepoint(ctx context.Context, sp pgx.Tx, owner string) (R, error) {
	var nada R
	una, err := sp.Begin(ctx)
	if err != nil {
		return nada, err
	}
	hecho, err := r.una(ctx, una, owner)
	if err != nil {
		_ = una.Rollback(ctx)
		return nada, err
	}
	return hecho, una.Commit(ctx)
}
