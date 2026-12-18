// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// LO PRIVADO DE MAIL, EN LA PURGA DEL TENANT Y EN LA SUPRESIÓN (H1, 2026-12-13).
//
// Mail no está en FuentesRetenidas: no suelta, y su salida para la propia persona
// es «Vaciar» (ADR 0087). Pero eso dejaba dos borrados ya decididos sin poder
// hacerse: la purga de un tenant se quedaba retenida para siempre en Mail (PTP01,
// porque la fila de estado congelada no se puede borrar) y una supresión RGPD se
// daba por terminada con el correo congelado, los envíos privados y la entrada
// privada de la persona todavía en el servidor.
//
// La base de Mail lo borra con mail_private_purge (mail 0047), con dos motivos y
// solo dos: tenant_purge (la organización desaparece entera) y erasure (una
// organización ejecutó una supresión RGPD). La baja propia no: ni account_deleted,
// que privacidad aún puede deshacer, ni account_purged; esa se queda como estaba.
// Con una retención legal activa sobre la persona o sobre el tenant no se borra
// nada (pg.ErrPrivateStorageLegalHold).
//
// Antes de borrar, en la misma transacción, la base cancela la cola de salida que
// se quedó congelada con la cuenta (D27): sin la fila de estado la cuenta deja de
// estar congelada y el QueueWorker mandaría lo que esperaba. De eso y de los envíos
// privados sin terminar solo vuelve el recuento.
//
// La entrada privada de Mail la abre la puerta común de la plataforma
// (platform/pkg/pg/private_ingress_purge_v1.sql), con la llave que la propia
// función arma para el producto `mail`. Esa puerta no deja borrar la entrada de una
// organización en una fusión (admisión cerrada) ni de un nombre retirado, y
// mail_private_purge, antes que borrar a medias, no borra nada:
// ErrCorreoPrivadoAmbitoNoAbierto. La purga del tenant se queda retenida y lo dice;
// la supresión no se da por terminada y se reintenta.

// motivosDePurgaDeCorreo es la lista cerrada que también exige el SQL.
var motivosDePurgaDeCorreo = []string{pg.DepartedTenantPurge, pg.DepartedErasure}

// MotivoDePurgaDeCorreo dice si `motivo` permite purgar lo privado de Mail.
func MotivoDePurgaDeCorreo(motivo string) bool {
	return slices.Contains(motivosDePurgaDeCorreo, motivo)
}

// DecidirPurgaDeCorreo dice si se puede borrar lo privado de Mail de una persona,
// mirando solo a su cuenta: únicamente una supresión RGPD ya ejecutada sobre una
// cuenta que existe (erasure_request_id solo lo pone IniciarSupresionRGPD, que cierra
// la cuenta en la misma transacción). Una baja propia, una baja por administración
// o SCIM, una cuenta viva o una que Sytue ID no conoce, no.
func DecidirPurgaDeCorreo(q QuienSeFue) (string, bool) {
	if q.CuentaExiste && q.Estado == domain.StatusDeleted && q.Supresion {
		return pg.DepartedErasure, true
	}
	return "", false
}

// CorreoPrivadoPurgado es lo que hizo una purga de lo privado de Mail, solo con
// números: nunca lleva contenido, asuntos ni direcciones.
type CorreoPrivadoPurgado struct {
	// Filas borradas en total, y por tabla.
	Filas    int
	PorTabla map[string]int
	// ColaCancelada: filas de `outbound` de las cuentas congeladas que se
	// cancelaron para que el QueueWorker no las mande.
	ColaCancelada int
	// EnviosSinTerminar: envíos privados con algún destinatario aún por mandar
	// cuando se borraron. Ya no los puede reclamar ningún dispositivo.
	EnviosSinTerminar int
	// CuentasCerradas: en una supresión, cuentas que estaban fuera de `legacy` y que
	// la entrada ya trata como dirección desconocida (accounts.erased_at): sin la
	// marca volverían a recibir en claro y a contestar sus vacaciones.
	CuentasCerradas int
	// ObjetosEncolados: en una supresión, cuerpos cifrados de la entrada privada que
	// quedan en la cola del almacén de Mail para que su trabajador los borre.
	ObjetosEncolados int
}

// Algo dice si la purga hizo algo que valga la pena registrar.
func (r CorreoPrivadoPurgado) Algo() bool {
	return r.Filas > 0 || r.ColaCancelada > 0 || r.EnviosSinTerminar > 0 || r.CuentasCerradas > 0 || r.ObjetosEncolados > 0
}

// Sumar acumula otra purga.
func (r *CorreoPrivadoPurgado) Sumar(o CorreoPrivadoPurgado) {
	r.Filas += o.Filas
	r.ColaCancelada += o.ColaCancelada
	r.EnviosSinTerminar += o.EnviosSinTerminar
	r.CuentasCerradas += o.CuentasCerradas
	r.ObjetosEncolados += o.ObjetosEncolados
	for t, n := range o.PorTabla {
		if r.PorTabla == nil {
			r.PorTabla = map[string]int{}
		}
		r.PorTabla[t] += n
	}
}

// ErrCorreoPrivadoSinPurga: la base de Mail aún no tiene mail_private_purge (el
// servicio no ha migrado a 0047). No se ha borrado nada.
var ErrCorreoPrivadoSinPurga = errors.New("merge: la base de Mail todavía no sabe purgar el correo privado")

// ErrCorreoPrivadoAmbitoNoAbierto: la admisión del tenant en la base de Mail está
// cerrada (una fusión en curso) o retirada (el origen de una fusión ya hecha), y la
// puerta común de la entrada privada no deja borrarla. No se ha borrado nada: ni la
// entrada ni el resto de lo privado. Con la fusión terminada se puede reintentar; lo
// que quede bajo un nombre retirado lo decide quien administra la plataforma.
var ErrCorreoPrivadoAmbitoNoAbierto = errors.New("merge: la organización está en una fusión o su nombre está retirado; lo privado de Mail no se borra")

// validarPurgaDeCorreo exige lo mismo que el SQL: un slug válido, un motivo de la
// lista, la persona en una supresión y ninguna en la purga del tenant.
func validarPurgaDeCorreo(tenant, owner, motivo string) error {
	switch {
	case !tenancy.ValidSlug(tenant), !MotivoDePurgaDeCorreo(motivo):
		return pg.ErrPrivateStorageScope
	case motivo == pg.DepartedTenantPurge && owner != "":
		return pg.ErrPrivateStorageScope
	case motivo == pg.DepartedErasure && (owner == "" || len(owner) > 1024):
		return pg.ErrPrivateStorageScope
	}
	return nil
}

// filaDePurgaDeCorreo es una fila de lo que devuelve mail_private_purge.
type filaDePurgaDeCorreo struct {
	accion, tabla string
	filas         int64
}

// resumirPurgaDeCorreo junta lo que devolvió la base. Una acción que no conoce
// hace fallar la purga: si el SQL cambiara sin este lado, mejor no borrar que
// borrar sin saber qué contar.
func resumirPurgaDeCorreo(filas []filaDePurgaDeCorreo) (CorreoPrivadoPurgado, error) {
	r := CorreoPrivadoPurgado{PorTabla: map[string]int{}}
	for _, f := range filas {
		n := int(f.filas)
		switch f.accion {
		case "borrada":
			r.Filas += n
			r.PorTabla[f.tabla] += n
		case "cancelada":
			r.ColaCancelada += n
		case "sin_terminar":
			r.EnviosSinTerminar += n
		case "cerrada":
			r.CuentasCerradas += n
		case "encolada":
			r.ObjetosEncolados += n
		default:
			return CorreoPrivadoPurgado{}, fmt.Errorf("merge: la purga del correo privado devolvió una acción desconocida %q", f.accion)
		}
	}
	return r, nil
}

// mapearErrorDePurgaDeCorreo traduce los errores propios de mail_private_purge: la
// retención legal, un ámbito que la base rechaza, la admisión del tenant cerrada o
// retirada (con su detalle, «<tenant>: <estado>») y una base sin la función. Los
// demás, como vienen.
func mapearErrorDePurgaDeCorreo(err error) error {
	var pge *pgconn.PgError
	if !errors.As(err, &pge) {
		return err
	}
	switch {
	case pge.Code == "PST03" && pge.Message == "mail_private_purge_held":
		return pg.ErrPrivateStorageLegalHold
	case pge.Code == "22023" && pge.Message == "mail_private_purge_scope_invalid":
		return pg.ErrPrivateStorageScope
	case pge.Code == "55000" && pge.Message == "private_ingress_purge_scope_not_open":
		return fmt.Errorf("%w (%s)", ErrCorreoPrivadoAmbitoNoAbierto, pge.Detail)
	case pge.Code == "42883":
		return ErrCorreoPrivadoSinPurga
	}
	return err
}

// PurgarCorreoPrivadoEn borra en `tx` (de la base de Mail) lo privado de `owner` en
// `tenant` con el motivo erasure, o de todo el tenant con tenant_purge y `owner`
// vacío. Sin nada que borrar, devuelve cero sin preguntar por retenciones. Con una
// retención legal activa, pg.ErrPrivateStorageLegalHold y nada borrado; con la
// admisión del tenant cerrada o retirada, ErrCorreoPrivadoAmbitoNoAbierto y nada
// borrado.
//
// Con una base de Mail que aún no tiene mail_private_purge (Sytue ID desplegado
// antes que la 0047 de Mail), ver sinPurgaEnLaBase.
//
// Un error de SQL deja `tx` abortada: quien purga dentro de otra operación (la del
// tenant) lo hace en un SAVEPOINT.
func PurgarCorreoPrivadoEn(ctx context.Context, tx pgx.Tx, tenant, owner, motivo string) (CorreoPrivadoPurgado, error) {
	if err := validarPurgaDeCorreo(tenant, owner, motivo); err != nil || tx == nil {
		return CorreoPrivadoPurgado{}, pg.ErrPrivateStorageScope
	}
	// Antes de llamarla: una función que no existe dejaría `tx` abortada, y la purga
	// del tenant con ella.
	var tiene bool
	if err := tx.QueryRow(ctx, `SELECT to_regprocedure('mail_private_purge(text,text,text)') IS NOT NULL`).Scan(&tiene); err != nil {
		return CorreoPrivadoPurgado{}, fmt.Errorf("merge: ¿sabe Mail purgar el correo privado?: %w", err)
	}
	if !tiene {
		return CorreoPrivadoPurgado{}, sinPurgaEnLaBase(ctx, tx, tenant, owner)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.private_storage_departed','on',true)`); err != nil {
		return CorreoPrivadoPurgado{}, fmt.Errorf("merge: armar la purga del correo privado: %w", err)
	}
	var persona *string
	if owner != "" {
		persona = &owner
	}
	rows, err := tx.Query(ctx, `SELECT accion,tabla,filas FROM mail_private_purge($1,$2,$3)`, tenant, persona, motivo)
	if err != nil {
		return CorreoPrivadoPurgado{}, mapearErrorDePurgaDeCorreo(err)
	}
	filas, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (filaDePurgaDeCorreo, error) {
		var f filaDePurgaDeCorreo
		return f, row.Scan(&f.accion, &f.tabla, &f.filas)
	})
	if err != nil {
		return CorreoPrivadoPurgado{}, mapearErrorDePurgaDeCorreo(err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.private_storage_departed','',true)`); err != nil {
		return CorreoPrivadoPurgado{}, fmt.Errorf("merge: desarmar la purga del correo privado: %w", err)
	}
	return resumirPurgaDeCorreo(filas)
}

// sinPurgaEnLaBase decide qué hacer con una base de Mail que aún no tiene
// mail_private_purge. Si ninguna cuenta del tenant (o de la persona) está fuera de
// `legacy`, no hay correo congelado, ni captura, ni envíos privados, ni entrada
// privada con contenido (sus tareas solo se crean con la cuenta congelada, y Mail no
// vuelve a `legacy`): no es un fallo y la supresión o la purga siguen como antes de
// H1. Casi todas las personas con buzón tienen fila de estado `legacy` (la admisión
// la crea en cada entrega), así que sin esto cualquier supresión y cualquier purga
// con Mail se quedaban paradas hasta que Mail migrara. Lo que sí queda sin borrar en
// ese caso es la inscripción de la entrada privada (claves públicas y aparatos de
// quien la preparó sin llegar a congelar), que Sytue ID no puede ver sin 0047.
//
// Con alguna cuenta fuera de `legacy`, ErrCorreoPrivadoSinPurga: se reintenta cuando
// Mail migre. La consulta va con la fusión encendida, que es como Sytue ID ve las
// filas de estado de todo el tenant, y luego se deja como estaba.
func sinPurgaEnLaBase(ctx context.Context, tx pgx.Tx, tenant, owner string) error {
	var tabla bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('mail_private_storage_states') IS NOT NULL`).Scan(&tabla); err != nil {
		return err
	}
	if !tabla {
		return nil
	}
	var antes string
	if err := tx.QueryRow(ctx, `SELECT coalesce(current_setting('app.merge',true),'')`).Scan(&antes); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.merge','on',true)`); err != nil {
		return err
	}
	var congelada bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM mail_private_storage_states
		WHERE tenant=$1 AND ($2='' OR owner_sub=$2) AND mode<>'legacy')`, tenant, owner).Scan(&congelada); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.merge',$1,true)`, antes); err != nil {
		return err
	}
	if congelada {
		return ErrCorreoPrivadoSinPurga
	}
	return nil
}

// PurgarCorreoPrivado es PurgarCorreoPrivadoEn en su propia transacción de la base
// de Mail, como la suelta: con su tiempo máximo y la espera de cerrojo acotada.
func PurgarCorreoPrivado(ctx context.Context, db pg.Database, tenant, owner, motivo string) (CorreoPrivadoPurgado, error) {
	var r CorreoPrivadoPurgado
	err := enTxDeFuente(ctx, db, func(tx pgx.Tx) error {
		var err error
		r, err = PurgarCorreoPrivadoEn(ctx, tx, tenant, owner, motivo)
		return err
	})
	if err != nil {
		return CorreoPrivadoPurgado{}, err
	}
	return r, nil
}

// topeTenantsDeCorreo acota cuántas organizaciones se miran de una persona.
const topeTenantsDeCorreo = 1000

// TenantsConCorreoPrivado lista los tenants donde `owner` tiene fila de estado de
// Mail: toda persona con algo privado en Mail la tiene, porque la captura y los
// envíos cuelgan de ella por FK y la inscripción en la entrada privada la crea
// (EnsurePrivateStorageState). La consulta es la de la entrada privada del Hub y de
// Calendar (tenantsConFilaDeEstado).
func TenantsConCorreoPrivado(ctx context.Context, db pg.Database, owner string) ([]string, error) {
	return tenantsConFilaDeEstado(ctx, db, "mail_private_storage_states", owner)
}

// CorreoPrivadoEnPurga es lo que pasó con lo privado de Mail dentro de la purga de
// un tenant.
type CorreoPrivadoEnPurga struct {
	Resultado CorreoPrivadoPurgado
	Err       error
}

// ContratoPurgarCorreoPrivadoDelTenant es el contrato que pg.PurgarTenant corre en
// la base de Mail: borra, con el motivo tenant_purge, lo privado de todo el tenant
// que se purga. Sin ello, la fila de estado congelada hace que el gancho de la purga
// (mail 0041) la retenga para siempre con PTP01.
//
// Como los de soltar y de lo muerto, NUNCA aborta la purga: va en su SAVEPOINT y lo
// que pasó se anota. Con una retención legal se anota, y la purga entera se detiene
// después por ella. Lo borrado solo cuenta si la purga confirma; si no, el ROLLBACK
// lo deshace con ella.
func ContratoPurgarCorreoPrivadoDelTenant(slug string, anotar func(CorreoPrivadoEnPurga)) func(context.Context, pgx.Tx) error {
	if anotar == nil {
		anotar = func(CorreoPrivadoEnPurga) {}
	}
	return func(ctx context.Context, tx pgx.Tx) error {
		r, err := purgarCorreoPrivadoEnSavepoint(ctx, tx, slug)
		anotar(CorreoPrivadoEnPurga{Resultado: r, Err: err})
		return nil
	}
}

// purgarCorreoPrivadoEnSavepoint es la purga del tenant en un SAVEPOINT de `tx`: si
// falla, se deshace solo ella y la transacción de la purga sigue viva.
func purgarCorreoPrivadoEnSavepoint(ctx context.Context, tx pgx.Tx, slug string) (CorreoPrivadoPurgado, error) {
	sp, err := tx.Begin(ctx)
	if err != nil {
		return CorreoPrivadoPurgado{}, err
	}
	r, err := PurgarCorreoPrivadoEn(ctx, sp, slug, "", pg.DepartedTenantPurge)
	if err != nil {
		_ = sp.Rollback(ctx)
		return CorreoPrivadoPurgado{}, err
	}
	if err := sp.Commit(ctx); err != nil {
		return CorreoPrivadoPurgado{}, err
	}
	return r, nil
}
