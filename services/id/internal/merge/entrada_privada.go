// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"context"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// LA ENTRADA PRIVADA DEL HUB Y DE CALENDAR EN LA SUPRESIÓN (tanda 9, 2026-12-14).
//
// El Hub y Calendar montan la misma entrada privada que Mail (las nueve tablas
// private_ingress_*): las claves públicas de quien la preparó, sus aparatos, los
// avisos o invitaciones sellados para ella y su rastro. La supresión RGPD de una
// persona borraba sus avisos del Hub (DatosDeLaPersona) y lo privado de Mail
// (correo_privado.go), pero su entrada privada en el Hub y en Calendar se quedaba en
// la organización mientras esta siguiera: solo la purga del tenant la borraba.
//
// Se borra con la pieza común (pg.PurgarEntradaPrivadaDeUnaPersona): la misma
// puerta que abre la purga del tenant, armada para un producto y una persona. Con
// las mismas reglas que lo privado de Mail en la supresión, porque son las mismas
// tablas:
//
//   - solo en una supresión RGPD ya ejecutada (DecidirPurgaDeEntrada); la baja
//     propia no la toca;
//   - con una retención legal activa sobre la persona o sobre la organización no se
//     borra nada (pg.ErrPrivateStorageLegalHold), y la supresión no se da por
//     terminada hasta que se libere. Nada más vuelve a esta entrada después: si la
//     supresión terminara con ella retenida, se quedaría en el servidor para
//     siempre. Hoy ni el Hub ni Calendar tienen `legal_holds`, y la regla no se
//     ejerce;
//   - con la admisión del tenant cerrada por una fusión o retirada
//     (pg.ErrPrivateIngressPurgeScopeNotOpen), o con una base que aún no tiene la
//     puerta (pg.ErrPrivateIngressPurgeMissing: Sytue ID desplegado antes que la
//     0034 de Calendar), no se borra nada y la supresión tampoco se da por
//     terminada.
//
// Los avisos del Hub y las invitaciones de Calendar van sellados en la propia base
// (private_ingress_bodies), no en un almacén de objetos: borrar las filas no deja
// nada huérfano fuera.

// productosConEntradaPrivada son los productos, además de Mail, cuya base monta la
// entrada privada. Mail no está: su supresión la borra dentro de
// mail_private_purge. TestCadaEntradaPrivadaEstaEnLaSupresion falla si una base
// expande la purga de la entrada privada y no está aquí.
var productosConEntradaPrivada = []string{"hub", "calendar"}

// FuentesConEntradaPrivada devuelve, en el orden de FuentesRetenidas, la fuente de
// cada producto de productosConEntradaPrivada: su base y su tabla de estado, que es
// por donde se sabe en qué organizaciones tiene algo una persona.
func FuentesConEntradaPrivada() []FuenteRetenida {
	var fuentes []FuenteRetenida
	for _, f := range FuentesRetenidas {
		for _, p := range productosConEntradaPrivada {
			if f.Producto == p {
				fuentes = append(fuentes, f)
			}
		}
	}
	return fuentes
}

// DecidirPurgaDeEntrada dice si se puede borrar la entrada privada de una persona,
// mirando solo a su cuenta. Es la misma regla que el correo privado: una supresión
// RGPD ya ejecutada, y nada más.
func DecidirPurgaDeEntrada(q QuienSeFue) (string, bool) {
	return DecidirPurgaDeCorreo(q)
}

// EntradaPrivadaPurgada es lo que hizo la purga de la entrada privada de una persona
// en un producto y un tenant, solo con números.
type EntradaPrivadaPurgada struct {
	// Filas borradas en total, y por tabla (solo las que tenían alguna).
	Filas    int
	PorTabla map[string]int
}

// PurgarEntradaPrivada borra la entrada privada de `owner` en el producto `producto`
// del tenant `tenant`, en su propia transacción de la base del producto, como la
// suelta: con su tiempo máximo y la espera de cerrojo acotada. Los errores son los
// de pg.PurgarEntradaPrivadaDeUnaPersona, y con cualquiera no se ha borrado nada.
func PurgarEntradaPrivada(ctx context.Context, db pg.Database, producto, tenant, owner string) (EntradaPrivadaPurgada, error) {
	var r EntradaPrivadaPurgada
	err := enTxDeFuente(ctx, db, func(tx pgx.Tx) error {
		porTabla, err := pg.PurgarEntradaPrivadaDeUnaPersona(ctx, tx, producto, tenant, owner)
		if err != nil {
			return err
		}
		r = EntradaPrivadaPurgada{PorTabla: porTabla}
		for _, n := range porTabla {
			r.Filas += n
		}
		return nil
	})
	if err != nil {
		return EntradaPrivadaPurgada{}, err
	}
	return r, nil
}

// TenantsConEntradaPrivada lista los tenants donde `owner` tiene fila de estado en
// la fuente `f`. Toda escritura de la entrada privada del Hub y de Calendar la crea
// antes (EnsurePrivateStorageState), así que no hay entrada de una persona en un
// tenant sin ella. Lo que una fusión dejó bajo el nombre retirado del origen no
// aparece: la fila de estado se movió al destino y la entrada se quedó, y tampoco se
// podría borrar (la admisión del origen está retirada).
func TenantsConEntradaPrivada(ctx context.Context, db pg.Database, f FuenteRetenida, owner string) ([]string, error) {
	return tenantsConFilaDeEstado(ctx, db, f.Tabla, owner)
}

// tenantsConFilaDeEstado lista, hasta topeTenantsDeCorreo, los tenants donde `owner`
// tiene fila en la tabla de estado `tabla`. Con la fusión encendida, la única
// política que deja ver todos los tenants, y en READ ONLY. Sin la tabla, ninguno.
func tenantsConFilaDeEstado(ctx context.Context, db pg.Database, tabla, owner string) ([]string, error) {
	if owner == "" {
		return nil, pg.ErrPrivateStorageScope
	}
	var tenants []string
	err := db.InMergeTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET TRANSACTION READ ONLY`); err != nil {
			return err
		}
		var existe bool
		if err := tx.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, tabla).Scan(&existe); err != nil || !existe {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT DISTINCT tenant FROM `+pgx.Identifier{tabla}.Sanitize()+`
			WHERE owner_sub=$1 ORDER BY tenant LIMIT $2`, owner, topeTenantsDeCorreo)
		if err != nil {
			return err
		}
		tenants, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	return tenants, err
}
