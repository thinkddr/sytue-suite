// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// LO MUERTO DE QUIEN NO VUELVE (D2, tanda 2, segunda parte; 2026-12-13).
//
// Soltar (D6) devuelve la fila de estado a `legacy`, pero las capturas de la época
// soltada se quedaban para siempre: inmutables y con una FK sin cascada hacia esa
// fila. Lo mismo el preflight abandonado de Photos, que se escribe antes de
// congelar. La purga del tenant fallaba con 23503 al borrar la fila, y las copias
// de una cuenta borrada o suprimida se quedaban en el servidor sin que nadie
// pudiera leerlas. Aquí se borran, con la misma regla de lo muerto que la fusión
// (pg.PurgeDepartedDeadPrivateStorage), en tres vías:
//
//   - la purga de un tenant (ContratoPurgarLoMuertoDelTenant), con el motivo
//     tenant_purge: nadie va a volver a él;
//   - la cuenta borrada por su titular o suprimida por una solicitud RGPD
//     (DecidirPurgaDeLoMuerto), persona a persona, con la cuenta bloqueada; y otra
//     vez cuando la baja propia ya está anonimizada, que es cuando nadie puede
//     volver a lo que `alive_if` da por vivo;
//   - justo después de soltar la fuente de esa misma cuenta en el barrido de D6.
//
// Solo lo muerto, y nunca suelta nada: lo vigente se suelta antes, por su vía.
// Nada con una retención legal activa sobre la persona o sobre el tenant
// (pg.ErrPrivateStorageLegalHold). Mail no está en FuentesRetenidas ni tiene
// reglas: su salida es «Vaciar».

// DecidirPurgaDeLoMuerto dice si se pueden borrar las capturas muertas de una
// persona y con qué motivo, mirando solo a la cuenta: una baja propia o una
// supresión RGPD (con su solicitud ya ejecutada: erasure_request_id solo lo pone
// IniciarSupresionRGPD, que cierra la cuenta en la misma transacción). Lo muerto
// no lo lee nadie, así que no espera a la ventana de restauración: restaurar la
// cuenta no lo devolvería. Lo demás —cuenta viva, baja por administración o SCIM,
// cuenta que Sytue ID no conoce— no, aunque ya no sea miembro.
//
// Con erasure y con account_purged (la baja propia ya anonimizada), la base borra
// también lo que daría por vivo (el plan aceptado de Photos): por eso solo salen de
// una supresión confirmada o de una ficha que ya no se puede recuperar. Mientras la
// baja propia no está anonimizada, el equipo de privacidad aún puede deshacerla, y
// en la duda eso sigue vivo (account_deleted).
func DecidirPurgaDeLoMuerto(q QuienSeFue) (string, bool) {
	switch {
	case !q.CuentaExiste || q.Estado != domain.StatusDeleted:
		return "", false
	case q.Supresion:
		return pg.DepartedErasure, true
	case q.BajaPropia && q.Purgada:
		return pg.DepartedAccountPurged, true
	case q.BajaPropia:
		return pg.DepartedAccountDeleted, true
	default:
		return "", false
	}
}

// PurgarLoMuertoDeFuente borra en la base del servicio, en su propia transacción,
// las capturas muertas de `owner` en `tenant` que cuelgan de la tabla de estado de
// `f`. Devuelve cuántas filas. Con la fuente aún retenida,
// pg.ErrPrivateStorageStillRetained y nada borrado.
func PurgarLoMuertoDeFuente(ctx context.Context, db pg.Database, f FuenteRetenida, tenant, owner, motivo string) (int, error) {
	if _, ok := FuentePorProducto(f.Producto); !ok {
		return 0, fmt.Errorf("merge: fuente desconocida %q", f.Producto)
	}
	filas := 0
	err := enTxDeFuente(ctx, db, func(tx pgx.Tx) error {
		var err error
		filas, err = purgarLoMuertoEn(ctx, tx, f, tenant, owner, motivo)
		return err
	})
	if err != nil {
		return 0, err
	}
	return filas, nil
}

func purgarLoMuertoEn(ctx context.Context, tx pgx.Tx, f FuenteRetenida, tenant, owner, motivo string) (int, error) {
	borradas, err := pg.PurgeDepartedDeadPrivateStorage(ctx, tx, pg.DepartedPurge{Table: f.Tabla, Tenant: tenant, Owner: owner, Reason: motivo})
	filas := 0
	for _, b := range borradas {
		filas += b.Rows
	}
	return filas, err
}

// LoMuertoEnPurga es lo que pasó con lo muerto de una persona dentro de la purga de
// un tenant.
type LoMuertoEnPurga struct {
	Producto string
	Owner    string
	Filas    int
	Err      error
}

// ContratoPurgarLoMuertoDelTenant es el contrato que pg.PurgarTenant corre en la
// base `base` DESPUÉS del de soltar (ContratoSoltarDelTenant): borra, con el motivo
// tenant_purge, las capturas muertas de cada persona del tenant que se purga. Sin
// ellas, la fila de estado ya soltada se puede borrar y la purga deja de quedarse
// retenida con 23503.
//
// Como el de soltar, NUNCA aborta la purga, y recorre igual a todas las personas
// del tenant en `legacy` (recorridoEnPurga): por páginas, cada una en su SAVEPOINT,
// y persona a persona si alguien falla; cualquier error se anota y se traga. Una
// fuente que sigue retenida (la suelta falló o el interruptor está apagado) no es
// un error: se salta, y su fila de estado retiene la purga como antes. Con una
// retención legal se anota, y la purga entera se detiene después por ella. Lo
// borrado solo cuenta si la purga confirma; si no, el ROLLBACK lo deshace con ella.
//
// No depende del interruptor de D6: no suelta nada, y lo que borra no lo puede leer
// nadie de una organización que desaparece entera.
func ContratoPurgarLoMuertoDelTenant(base, slug string, anotar func(LoMuertoEnPurga)) func(context.Context, pgx.Tx) error {
	if anotar == nil {
		anotar = func(LoMuertoEnPurga) {}
	}
	return func(ctx context.Context, tx pgx.Tx) error {
		for _, f := range FuentesRetenidas {
			if f.Base == base {
				purgarLoMuertoEnPurga(ctx, tx, f, slug, anotar)
			}
		}
		return nil
	}
}

func purgarLoMuertoEnPurga(ctx context.Context, tx pgx.Tx, f FuenteRetenida, slug string, anotar func(LoMuertoEnPurga)) {
	recorridoEnPurga[int]{
		listar: func(ctx context.Context, tx pgx.Tx, despues string, pagina int) ([]string, error) {
			rep, err := pg.DeadPrivateStorageIn(ctx, tx, f.Tabla, pg.RetainedFilter{Tenant: slug, AfterOwner: despues, Limit: pagina})
			switch {
			case err != nil:
				return nil, err
			case rep.Missing || len(rep.Rows) == 0:
				return nil, nil
			case !rep.Purgeable:
				return nil, errSinPurga
			}
			return duenas(rep.Rows), nil
		},
		una: func(ctx context.Context, tx pgx.Tx, owner string) (int, error) {
			return purgarLoMuertoEn(ctx, tx, f, slug, owner, pg.DepartedTenantPurge)
		},
		anotar: func(owner string, filas int, err error) {
			// Una fuente que sigue retenida no es un fallo: su fila de estado retiene
			// la purga como antes, y eso ya lo dice la purga.
			if !errors.Is(err, pg.ErrPrivateStorageStillRetained) {
				anotar(LoMuertoEnPurga{Producto: f.Producto, Owner: owner, Filas: filas, Err: err})
			}
		},
		fallo: func(err error) { anotar(LoMuertoEnPurga{Producto: f.Producto, Err: err}) },
	}.recorrer(ctx, tx)
}

// errSinPurga: la base tiene la tabla pero aún no la función (el servicio no ha
// migrado). Lo muerto se queda y la purga sigue retenida como antes.
var errSinPurga = errors.New("merge: la base todavía no sabe borrar lo muerto de quien no vuelve")
