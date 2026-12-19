// SPDX-License-Identifier: Apache-2.0

package pg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// PurgaDeEntradaPrivadaSettingKey es la llave que abre la entrada privada
// (private_ingress_*) a quien la borra, y solo a él (private_ingress_purge_v1.sql).
// Sin ella esas tablas solo las ve su dueño, y su guardián rechaza todo DELETE.
const PurgaDeEntradaPrivadaSettingKey = "app.private_ingress_purge"

// versionLlaveEntradaPrivada es el primer elemento de la llave; el SQL rechaza
// cualquier otro.
const versionLlaveEntradaPrivada = "sytue-private-ingress-purge-v1"

// LlaveDePurgaDeEntradaPrivada es el valor de PurgaDeEntradaPrivadaSettingKey para
// borrar la entrada privada del tenant `tenant`: de un solo producto si `producto`
// no está vacío, y de una sola persona si `persona` no lo está. Vacíos los dos, todo
// el tenant, que es lo que arma PurgarTenant. La purga de un producto en SQL (la
// supresión en Mail) arma el mismo valor con jsonb_build_array.
func LlaveDePurgaDeEntradaPrivada(producto, tenant, persona string) (string, error) {
	if !tenancy.ValidSlug(tenant) {
		return "", fmt.Errorf("pg: tenant inválido para purgar la entrada privada: %q", tenant)
	}
	nulo := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	b, err := json.Marshal([]any{versionLlaveEntradaPrivada, nulo(producto), tenant, nulo(persona)})
	return string(b), err
}

// ArmarPurgaDeEntradaPrivada fija la llave para el resto de la transacción, y solo
// para ella: set_config local, que se va con el COMMIT o el ROLLBACK. Si fuera de
// sesión, la conexión volvería al pool con la puerta abierta.
func ArmarPurgaDeEntradaPrivada(ctx context.Context, q Querier, producto, tenant, persona string) error {
	llave, err := LlaveDePurgaDeEntradaPrivada(producto, tenant, persona)
	if err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `SELECT set_config('`+PurgaDeEntradaPrivadaSettingKey+`', $1, true)`, llave); err != nil {
		return fmt.Errorf("pg: armar la purga de la entrada privada: %w", err)
	}
	return nil
}

// LA ENTRADA PRIVADA DE UNA PERSONA EN UN PRODUCTO (tanda 9, 2026-12-14).
//
// La llave admite una persona desde el principio, pero solo Mail la usaba, dentro de
// su propia función (mail_private_purge, mail 0047). La supresión de una persona en
// el Hub y en Calendar no tenía con qué borrar su entrada privada: las claves
// públicas, los aparatos, los avisos sellados y su rastro se quedaban en la
// organización mientras esta siguiera. PurgarEntradaPrivadaDeUnaPersona es esa vía,
// con la misma puerta y nada más.

// tablasDeEntradaPrivada son las nueve tablas de la entrada privada, las mismas en
// el Hub, en Mail y en Calendar, en el orden en que se borran: las hijas antes que
// las madres (handoffs → claim_history; handoffs, rechazos, claim_history y cuerpos
// → tareas; tareas → aparatos y planes de clave; planes → ámbitos). Es el orden de
// mail_private_purge. Que sean las mismas nueve que parte la pieza lo vigila
// TestLasTablasDeLaPurgaDeUnaPersonaSonLasDeLaPieza, y que cada FK de la DDL
// compartida vaya de una que se borra antes a una que se borra después,
// TestLaPurgaDeUnaPersonaBorraLasHijasAntes.
var tablasDeEntradaPrivada = []string{
	"private_ingress_handoffs", "private_ingress_handoff_rejections", "private_ingress_claim_history",
	"private_ingress_bodies", "private_ingress_tasks", "private_ingress_actions",
	"private_ingress_devices", "private_ingress_key_plans", "private_ingress_scopes",
}

// TablasDeEntradaPrivada devuelve las nueve tablas de la entrada privada en el orden
// en que se borran. Es una copia: quien la recorre no puede cambiar el orden de la
// purga.
func TablasDeEntradaPrivada() []string { return slices.Clone(tablasDeEntradaPrivada) }

// ErrPrivateIngressPurgeMissing: la base tiene entrada privada y todavía no tiene la
// puerta de su purga (el servicio no ha migrado a la pieza: Calendar 0034, Hub
// 0021, Mail 0047). Sin ella la entrada no se ve: no se ha borrado nada, y no se
// puede saber si había algo.
var ErrPrivateIngressPurgeMissing = errors.New("pg: la base aún no tiene la puerta de la purga de la entrada privada")

// ErrPrivateIngressPurgeScopeNotOpen: la admisión del tenant está cerrada (una
// fusión en curso) o retirada (el origen de una fusión ya hecha). No se ha borrado
// nada. Con la fusión terminada se puede reintentar; lo que quede bajo un nombre
// retirado lo decide quien administra la plataforma.
var ErrPrivateIngressPurgeScopeNotOpen = errors.New("pg: la organización está en una fusión o su nombre está retirado; la entrada privada no se borra")

// ErrPrivateIngressPurgeClosed: con la llave armada, la puerta no abre en esta
// transacción (la fusión o el mantenimiento encendidos, una fusión a medias, una
// sesión de dueño de la entrada). Es un fallo de quien llama; no se ha borrado nada.
var ErrPrivateIngressPurgeClosed = errors.New("pg: la puerta de la purga de la entrada privada no abre en este contexto")

const privateIngressPurgingSignature = `sytue_private_ingress_purging(text,text,text)`

// ComprobarPuertaDeEntradaPrivada dice si la base tiene entrada privada y, si la
// tiene, si tiene también la puerta de su purga. Con entrada y sin puerta,
// ErrPrivateIngressPurgeMissing: es cuando la purga del tenant la contaría como cero
// y daría la base por vacía, y cuando la supresión no puede saber si hay algo.
func ComprobarPuertaDeEntradaPrivada(ctx context.Context, q Querier) (entrada bool, err error) {
	var puerta bool
	if err := q.QueryRow(ctx, `SELECT to_regprocedure($1) IS NOT NULL, to_regclass('public.private_ingress_scopes') IS NOT NULL`,
		privateIngressPurgingSignature).Scan(&puerta, &entrada); err != nil {
		return false, fmt.Errorf("pg: ¿tiene la base la purga de la entrada privada?: %w", err)
	}
	if entrada && !puerta {
		return true, ErrPrivateIngressPurgeMissing
	}
	return entrada, nil
}

// PurgarEntradaPrivadaDeUnaPersona borra en `tx` la entrada privada de `persona` en
// el producto `producto` del tenant `tenant`, y dice cuántas filas por tabla (solo
// las que tenían alguna). En este orden:
//
//  1. Sin las tablas de la entrada en esta base, nada. Con las tablas y sin la
//     puerta, ErrPrivateIngressPurgeMissing.
//  2. Fija `app.tenant`, arma la llave (ArmarPurgaDeEntradaPrivada) y pregunta a la
//     puerta si abre, en vez de repetir aquí sus condiciones: si no,
//     ErrPrivateIngressPurgeClosed.
//  3. Sin nada de esa persona, vuelve sin preguntar por retenciones.
//  4. Con una retención legal activa sobre la persona o sobre todo el tenant en esta
//     base (ActiveLegalHolds), ErrPrivateStorageLegalHold y nada borrado.
//  5. Borra las hijas antes que las madres. Con la admisión del tenant cerrada o
//     retirada, el disparador de la pieza para el DELETE (55000):
//     ErrPrivateIngressPurgeScopeNotOpen, con el tenant y el estado.
//
// Desde que arma la llave, la desarma y deja `app.tenant` como estaba en TODAS las
// salidas, también con la puerta cerrada o una retención legal, que no son errores
// de SQL y no abortan `tx`: si no, quien siguiera en ella (un SAVEPOINT liberado en
// vez de deshecho, un contrato que anota y no aborta) tendría la puerta abierta para
// esa persona, y cualquier DELETE posterior en estas tablas pasaría por encima de la
// retención. Un error de SQL deja `tx` abortada y el desarme no se puede ejecutar:
// quien llama deshace la transacción o su SAVEPOINT (ROLLBACK TO), que devuelve
// también la llave y el tenant, y con ellos cualquier borrado anterior.
//
// Quién está de verdad en una supresión lo decide quien llama, con la cuenta
// bloqueada: la base de un servicio no sabe si una cuenta se suprimió.
func PurgarEntradaPrivadaDeUnaPersona(ctx context.Context, tx Querier, producto, tenant, persona string) (filas map[string]int, err error) {
	if tx == nil || !storage.Product(producto) || !tenancy.ValidSlug(tenant) || !validDepartedOwner(persona) {
		return nil, ErrPrivateStorageScope
	}
	if entrada, err := ComprobarPuertaDeEntradaPrivada(ctx, tx); err != nil || !entrada {
		if err != nil {
			return nil, err
		}
		return map[string]int{}, nil
	}
	var tenantAntes string
	if err := tx.QueryRow(ctx, `SELECT coalesce(current_setting('app.tenant',true),'')`).Scan(&tenantAntes); err != nil {
		return nil, err
	}
	defer func() {
		_, errDesarme := tx.Exec(ctx, `SELECT set_config('`+PurgaDeEntradaPrivadaSettingKey+`','',true), set_config('app.tenant',$1,true)`, tenantAntes)
		// Con otro error delante, ese es el que cuenta: si fue de SQL, `tx` está
		// abortada y el desarme no podía ejecutarse.
		if errDesarme != nil && err == nil {
			filas, err = nil, fmt.Errorf("pg: desarmar la purga de la entrada privada: %w", errDesarme)
		}
	}()
	if err := SetTenant(ctx, tx, tenant); err != nil {
		return nil, err
	}
	if err := ArmarPurgaDeEntradaPrivada(ctx, tx, producto, tenant, persona); err != nil {
		return nil, err
	}
	var abre bool
	if err := tx.QueryRow(ctx, `SELECT sytue_private_ingress_purging($1,$2,$3)`, producto, tenant, persona).Scan(&abre); err != nil {
		return nil, fmt.Errorf("pg: preguntar a la puerta de la entrada privada: %w", err)
	}
	if !abre {
		return nil, ErrPrivateIngressPurgeClosed
	}
	return borrarEntradaDeUnaPersona(ctx, tx, producto, tenant, persona)
}

// borrarEntradaDeUnaPersona son los pasos 3 a 5 de PurgarEntradaPrivadaDeUnaPersona,
// con la puerta ya abierta.
func borrarEntradaDeUnaPersona(ctx context.Context, tx Querier, producto, tenant, persona string) (map[string]int, error) {
	existe := make([]string, 0, len(tablasDeEntradaPrivada))
	for _, tabla := range tablasDeEntradaPrivada {
		existe = append(existe, `EXISTS(SELECT 1 FROM `+pgx.Identifier{"public", tabla}.Sanitize()+
			` WHERE tenant=$1 AND owner_sub=$2 AND product=$3)`)
	}
	var hay bool
	if err := tx.QueryRow(ctx, `SELECT `+strings.Join(existe, " OR "), tenant, persona, producto).Scan(&hay); err != nil {
		return nil, fmt.Errorf("pg: mirar la entrada privada de la persona: %w", err)
	}
	filas := map[string]int{}
	if !hay {
		return filas, nil
	}
	holds, err := ActiveLegalHolds(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	if holds.Covers(persona) {
		return nil, ErrPrivateStorageLegalHold
	}
	for _, tabla := range tablasDeEntradaPrivada {
		tag, err := tx.Exec(ctx, `DELETE FROM `+pgx.Identifier{"public", tabla}.Sanitize()+
			` WHERE tenant=$1 AND owner_sub=$2 AND product=$3`, tenant, persona, producto)
		if err != nil {
			return nil, mapearErrorDePurgaDeEntrada(err)
		}
		if n := int(tag.RowsAffected()); n > 0 {
			filas[tabla] = n
		}
	}
	return filas, nil
}

// mapearErrorDePurgaDeEntrada traduce el 55000 del disparador de la admisión de la
// pieza (private_ingress_purge_scope_not_open, con «<tenant>: <estado>» en el
// detalle). Los demás errores, como vienen.
func mapearErrorDePurgaDeEntrada(err error) error {
	if pge, ok := errors.AsType[*pgconn.PgError](err); ok && pge.Code == "55000" && pge.Message == "private_ingress_purge_scope_not_open" {
		return fmt.Errorf("%w (%s)", ErrPrivateIngressPurgeScopeNotOpen, pge.Detail)
	}
	return err
}
