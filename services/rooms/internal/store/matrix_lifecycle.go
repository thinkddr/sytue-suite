// SPDX-License-Identifier: Apache-2.0
package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

type matrixTxKey struct{}

func matrixContext(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, matrixTxKey{}, tx)
}

// A personal block affects every two-person DM across organizations. The same
// maintenance transaction updates Matrix's write policy before committing it.
func (s *Store) reconcileMatrixBlockPairTx(ctx context.Context, tx pgx.Tx, actor, other string) error {
	type binding struct {
		tenant string
		id     uuid.UUID
	}
	var bindings []binding
	rows, err := tx.Query(ctx, `SELECT c.tenant,c.id FROM channels c WHERE c.kind='direct'
 AND EXISTS(SELECT 1 FROM channel_members cm WHERE cm.tenant=c.tenant AND cm.channel_id=c.id AND cm.subject=$1)
 AND EXISTS(SELECT 1 FROM channel_members cm WHERE cm.tenant=c.tenant AND cm.channel_id=c.id AND cm.subject=$2)
 AND (EXISTS(SELECT 1 FROM matrix_channel_rooms mr WHERE mr.tenant=c.tenant AND mr.channel_id=c.id)
 OR EXISTS(SELECT 1 FROM rooms r WHERE r.tenant=c.tenant AND r.status<>'ended' AND r.metadata->'source'->>'kind'='chat' AND r.metadata->'source'->>'ref_id'=c.id::text))
 ORDER BY c.tenant,c.id`, actor, other)
	if err != nil {
		return err
	}
	for rows.Next() {
		var b binding
		if err := rows.Scan(&b.tenant, &b.id); err != nil {
			rows.Close()
			return err
		}
		bindings = append(bindings, b)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, b := range bindings {
		if err := pg.SetTenant(ctx, tx, b.tenant); err != nil {
			return err
		}
		var pair bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM channels c WHERE c.tenant=$1 AND c.id=$2 AND c.kind='direct'
 AND (SELECT count(*) FROM channel_members cm WHERE cm.tenant=c.tenant AND cm.channel_id=c.id)=2
 AND EXISTS(SELECT 1 FROM channel_members cm WHERE cm.tenant=c.tenant AND cm.channel_id=c.id AND cm.subject=$3)
 AND EXISTS(SELECT 1 FROM channel_members cm WHERE cm.tenant=c.tenant AND cm.channel_id=c.id AND cm.subject=$4))`, b.tenant, b.id, actor, other).Scan(&pair); err != nil {
			return err
		}
		if !pair {
			continue
		}
		if err := lockMatrixChannelTx(ctx, tx, b.tenant, b.id); err != nil {
			return err
		}
		if err := s.revokeMatrixTx(ctx, tx, b.tenant, b.id); err != nil {
			return err
		}
	}
	if t, err := tenancy.From(ctx); err == nil {
		return pg.SetTenant(ctx, tx, t.Slug)
	}
	return nil
}

// WithMatrixIdentity shares the channel transaction when provisioning invites.
// This avoids acquiring a second pool connection while a channel is locked.
//
// Toma las filas del espejo con filaParaEscribir: espera a quien marca o
// confirma una orden, pero no a una llamada del ciclo a Synapse en curso (R2).
func (s *Store) WithMatrixIdentity(ctx context.Context, subject string, fn func(context.Context) error) error {
	apply := func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO matrix_identity_access(subject) VALUES($1) ON CONFLICT DO NOTHING`, subject); err != nil {
			return err
		}
		var status string
		if err := tx.QueryRow(ctx, `SELECT status FROM matrix_identity_access WHERE subject=$1 `+filaParaEscribir, subject).Scan(&status); err != nil {
			return err
		}
		if status != "active" {
			return domain.ErrMatrixIdentityDenied
		}
		// Serialize provisioning with organization revocation too. Otherwise a
		// room created after the revoker's mapping snapshot could retain access.
		if tenant, err := tenancy.From(ctx); err == nil {
			if err := pg.SetTenant(ctx, tx, tenant.Slug); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO matrix_tenant_access(tenant,subject,status,version,applied) VALUES($1,$2,'active',0,true) ON CONFLICT DO NOTHING`, tenant.Slug, subject); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT status FROM matrix_tenant_access WHERE tenant=$1 AND subject=$2 `+filaParaEscribir, tenant.Slug, subject).Scan(&status); err != nil {
				return err
			}
			if status != "active" {
				return domain.ErrMatrixIdentityDenied
			}
		}
		return fn(ctx)
	}
	if tx, ok := ctx.Value(matrixTxKey{}).(pgx.Tx); ok {
		return apply(tx)
	}
	return s.pool.InMaintenanceTx(ctx, apply)
}

// Las órdenes del ciclo de vida se aplican en tres pasos, y la llamada remota
// (Synapse, o Sytue ID para la prueba de una activación) no se hace nunca con la
// fila del espejo tomada (R2). Antes se hacía con la fila tomada con FOR UPDATE:
// hasta diez segundos —lo que Sytue ID espera la respuesta— en los que la puerta
// (WithMatrixIdentity) y la vía sin espejo de la bóveda esperaban ese cerrojo.
//
//  1. Marcar, en una transacción corta con la fila tomada: se decide la orden
//     (ordenCiclo.decidir) y, si retira el acceso, se escribe ya —denegada y con
//     applied=false, «pendiente de aplicar»—. Tomar la fila espera a quien tenga
//     la puerta abierta; al soltarla, la puerta ve la denegación y falla cerrada
//     sin esperar a Synapse. Una activación no marca nada: el espejo sigue
//     denegado (sobrebloqueo seguro) hasta que Synapse confirme.
//  2. Llamar con el cerrojo del ciclo de esa persona (cerrojoDelCicloTx) y la
//     fila sostenida solo para las réplicas anteriores (filaParaLlamar): solo
//     toman ese cerrojo las órdenes del ciclo, así que dos de la misma persona no
//     se cruzan en Synapse y la que llama después es la que termina después. La
//     puerta y la vía sin espejo no esperan ninguno de los dos.
//  3. Confirmar, con la fila tomada solo un instante y solo si sigue como estaba
//     al llamar (confirmable). Si entró una orden más nueva, no se pisa: manda
//     ella, que espera el cerrojo y llama a Synapse después de esta.
//
// Un fallo remoto no confirma nada. Una activación deja el espejo como estaba.
// Una retirada que Sytue ID ya decidió (OrdenDecidida: la del outbox) queda
// denegada y pendiente, y Sytue ID la repite. Si Sytue ID la espera para decidir
// (OrdenSincrona: suspender o cerrar por administración una cuenta activa; quitar
// a alguien de una organización, suspenderla o fusionarla), su marca se deshace
// (deshacerMarca) si Synapse no la aplicó —la llamada falló o no se llegó a
// hacer—: Sytue ID no cambia nada y la compensa, y mantenerla dejaba a la persona
// sin Rooms hasta que llegara la compensación, o para siempre si no llegaba a
// encolarse. Mientras la llamada dura, la marca niega igual: lo que se acorta es
// el hueco de después. Y no se deshace si una retirada decidida se dio por
// entregada sobre ella (cedeSobreMarca): se perdería con ella.
//
// Cada marca guarda en su fila de dónde viene y a qué fila vuelve (Rooms 0089),
// y solo se deshace mientras nadie la haya escrito (su huella es el xmin de la
// fila): así dos retiradas síncronas seguidas que fallan vuelven a lo que había
// antes de la primera, y ninguna escritura que no conozca estas columnas
// —una réplica anterior, la fusión— deja una marca deshacible por error. Si la
// retirada llegó a cerrar la cuenta en Synapse, deshacerla la vuelve a abrir
// antes; si no puede, la marca se queda.
//
// Lo demás de una retirada —consentimientos, autoridades y, con un borrado de
// la cuenta, lo que se custodia— se hace al confirmar, como antes se hacía
// después de Synapse: si Synapse falla y Sytue ID compensa, nada de eso se ha
// tocado. Con una excepción: al marcar, el cambio de status dispara los triggers
// que retiran los tickets de los consumidores nativos y de los recursos (0068 y
// 0074), y esos no vuelven con la compensación ni al deshacer la marca. Son
// tickets de diez minutos de un alta o una aprobación nativa en curso, que se
// repite; no se pierde ningún dato. Es a propósito: con una retirada pendiente
// no se sabe si se aplicará, y un ticket emitido antes no debe sobrevivirla.

// Los cerrojos de fila del espejo (matrix_identity_access, matrix_tenant_access).
//
// Quien decide o escribe con la fila —la puerta, marcar, confirmar y la barrera
// de la retirada de almacenamiento— la toma con FOR NO KEY UPDATE: se excluyen
// entre sí igual que con FOR UPDATE, y el UPDATE de la marca toma ese mismo.
//
// La llamada remota del ciclo (paso 2) la sostiene con FOR KEY SHARE, que no
// choca con ninguno de esos —la puerta no la espera, y una orden más nueva se
// marca durante la llamada— y sí con FOR UPDATE: el cerrojo con el que las
// réplicas anteriores a R2 aplicaban una orden entera, llamada incluida. Sin
// él, en un despliegue gradual una réplica vieja y una nueva llamaban a la vez a
// Synapse por la misma persona (ninguna mira el cerrojo de la otra) y los PUT de
// bloquear y desbloquear podían llegar en cualquier orden: espejo activo con la
// cuenta de Synapse bloqueada, o al revés. Con él, la vieja espera a que la
// nueva termine de llamar y la nueva espera a que la vieja confirme. Las
// puertas de las réplicas viejas (FOR UPDATE) también esperan la llamada, como
// antes de R2, solo mientras dura el despliegue.
const (
	filaParaEscribir = "FOR NO KEY UPDATE"
	filaParaLlamar   = "FOR KEY SHARE"
)

// cerrojoDelCicloTx serializa, hasta el final de tx, las órdenes del ciclo de
// vida de una persona: la de su cuenta y las de sus organizaciones, que tocan las
// mismas cuentas de Synapse. Es un advisory lock y no la fila del espejo para que
// esperarlo no frene a nadie más que a otra orden del ciclo.
func cerrojoDelCicloTx(ctx context.Context, tx pgx.Tx, subject string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('matrix_lifecycle:'||$1, 0))`, subject)
	return err
}

// llamarYConfirmarTx son los pasos 2 y 3 dentro de una transacción: toma el
// cerrojo del ciclo, vuelve a decidir con la fila sostenida para llamar (entre el
// paso 1 y el cerrojo pudo entrar otra orden), llama y, si la fila sigue como
// estaba, confirma con ella tomada. Devuelve si confirmó.
//
// Si la orden cede ante una más nueva —ya no hace falta, o la fila cambió
// mientras llamaba—, llama a ceder con la fila que vio, todavía con el cerrojo
// del ciclo: así, lo que haga ceder (espejoCiclo.cederTx) llega antes de que nadie
// pueda deshacer esa fila, que también lo toma.
func llamarYConfirmarTx(ctx context.Context, tx pgx.Tx, subject string, orden ordenCiclo, llamar func(context.Context) error,
	leer func(cerrojo string) (filaCiclo, error), confirmar func() error, ceder func(filaCiclo) error,
) (bool, error) {
	if err := cerrojoDelCicloTx(ctx, tx, subject); err != nil {
		return false, err
	}
	alLlamar, err := leer(filaParaLlamar)
	if err != nil {
		return false, err
	}
	switch orden.decidir(alLlamar) {
	case cicloNada:
		return false, ceder(alLlamar)
	case cicloConflicto:
		return false, domain.ErrConflict
	case cicloAplicar:
	}
	if err := llamar(ctx); err != nil {
		return false, err
	}
	ahora, err := leer(filaParaEscribir)
	if err != nil {
		return false, err
	}
	if !confirmable(alLlamar, ahora) {
		return false, ceder(ahora)
	}
	return true, confirmar()
}

// ApplyMatrixAccountAccess aplica una orden de Sytue ID sobre la cuenta entera,
// en los tres pasos de arriba. Las salas de una retirada se revocan después, sin
// ningún cerrojo de la identidad tomado mientras se esperan los de los canales.
// origen dice qué se hace con la marca de una retirada si Synapse falla.
func (s *Store) ApplyMatrixAccountAccess(ctx context.Context, subject, status string, version int64, origen OrigenOrden, apply func(context.Context) error) error {
	orden := ordenCiclo{estado: status, version: version}
	espejo := espejoDeCuenta(subject)
	seguir := false
	var marca marcaHecha
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		var err error
		seguir, marca, err = marcarTx(ctx, tx, espejo, orden, origen)
		return err
	})
	if err != nil || !seguir {
		return err
	}
	confirmada := false
	// paso dice si se llegó a llamar a Synapse y cómo acabó la llamada: un fallo
	// de la base después de una llamada que salió bien no dice que Synapse no
	// aplicara la retirada. cierre, si la llamada llegó a cerrar la cuenta humana,
	// que es lo que habría que volver a abrir al deshacer la marca.
	var paso pasoLlamar
	var cierre domain.CierreEnSynapse
	llamar := func(ctx context.Context) error {
		paso.llamo = true
		paso.remoto = apply(domain.ConCierreEnSynapse(ctx, &cierre))
		return paso.remoto
	}
	paso.err = s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		var err error
		confirmada, err = llamarYConfirmarTx(ctx, tx, subject, orden, llamar,
			func(cerrojo string) (filaCiclo, error) { return espejo.filaTx(ctx, tx, cerrojo) },
			func() error { return confirmarCuentaTx(ctx, tx, espejo, subject, orden) },
			func(f filaCiclo) error { return espejo.cederTx(ctx, tx, orden, origen, f) })
		return err
	})
	if orden.marcaDeshacible(origen) && paso.sinAplicar() {
		s.deshacerMarca(ctx, espejo, subject, s.pool.InMaintenanceTx, origen, orden, marca, cierre.Cerro())
	}
	if err := paso.err; err != nil || !confirmada || !orden.retira() {
		return err
	}
	if err := s.revokeMatrixIdentityRooms(ctx, subject); err != nil {
		return err
	}
	if err := s.revokeSubjectCalls(ctx, subject, ""); err != nil {
		return err
	}
	if err := s.revokeMatrixPrivateRooms(ctx, subject, ""); err != nil {
		return err
	}
	return s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE matrix_identity_access SET applied=true WHERE subject=$1 AND version=$2`, subject, version)
		return err
	})
}

// confirmarCuentaTx es el paso 3 de la cuenta entera, con Synapse ya hecho. Una
// activación abre el espejo y olvida cualquier marca. Una retirada retira lo que
// guarda Rooms de ella, deja de poder deshacerse y queda con applied=false hasta
// que se revoquen sus salas.
func confirmarCuentaTx(ctx context.Context, tx pgx.Tx, espejo espejoCiclo, subject string, orden ordenCiclo) error {
	if !orden.retira() {
		return espejo.activarTx(ctx, tx, orden)
	}
	if err := espejo.confirmarRetiradaTx(ctx, tx); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM matrix_native_consents WHERE subject=$1`, subject); err != nil {
		return err
	}
	// Con la cuenta borrada, su clave de recuperación custodiada no sirve a nadie.
	if orden.estado == "deleted" {
		if _, err := tx.Exec(ctx, `DELETE FROM matrix_recovery_keys WHERE subject=$1`, subject); err != nil {
			return err
		}
		// Y sus envoltorios (ADR 0082), de todas sus cuentas de Matrix.
		if _, err := tx.Exec(ctx, `DELETE FROM matrix_recovery_wrappers WHERE subject=$1`, subject); err != nil {
			return err
		}
	}
	return revokeMatrixAuthoritiesTx(ctx, tx, subject, "", "identity", orden.version)
}

func (s *Store) revokeMatrixIdentityRooms(ctx context.Context, subject string) error {
	type binding struct {
		tenant string
		id     uuid.UUID
	}
	var bindings []binding
	if err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT mr.tenant,mr.channel_id FROM matrix_channel_rooms mr JOIN channels c ON c.tenant=mr.tenant AND c.id=mr.channel_id
 WHERE EXISTS(SELECT 1 FROM channel_members cm WHERE cm.tenant=mr.tenant AND cm.channel_id=mr.channel_id AND cm.subject=$1)
 OR (c.kind='public' AND EXISTS(SELECT 1 FROM team_members tm WHERE tm.tenant=c.tenant AND tm.team_id=c.team_id AND tm.subject=$1))
 ORDER BY mr.tenant,mr.channel_id`, subject)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var b binding
			if err := rows.Scan(&b.tenant, &b.id); err != nil {
				return err
			}
			bindings = append(bindings, b)
		}
		return rows.Err()
	}); err != nil {
		return err
	}
	for _, b := range bindings {
		err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
			if err := pg.SetTenant(ctx, tx, b.tenant); err != nil {
				return err
			}
			if err := lockMatrixChannelTx(ctx, tx, b.tenant, b.id); err != nil {
				if errors.Is(err, domain.ErrNotFound) {
					return nil
				}
				return err
			}
			var status string
			if err := tx.QueryRow(ctx, `SELECT status FROM matrix_identity_access WHERE subject=$1`, subject).Scan(&status); err != nil {
				return err
			}
			if status == "active" {
				return nil
			}
			return s.revokeMatrixTx(ctx, tx, b.tenant, b.id)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// ApplyMatrixTenantAccess aplica una orden de Sytue ID sobre el paso de una
// persona por una organización, en los mismos tres pasos que la de la cuenta.
//
// Una retirada marca la fila y nada más, como la de la cuenta: sus
// consentimientos y autoridades se retiran al confirmar, con Synapse ya hecho
// (confirmarOrganizacionTx). Si es síncrona (quitar a alguien de la
// organización, suspenderla o fusionarla) y Synapse no la aplica, su marca se
// deshace (deshacerMarca) y no se ha tocado nada más; Sytue ID tampoco cambió
// nada y la compensa. Con eso no hay nada en Synapse que volver a abrir: la
// retirada de una organización solo cierra cuentas de almacenamiento, que la
// puerta vuelve a abrir al usarlas.
//
// La prueba de una activación (Sytue ID) va fuera de la fila, con el cerrojo del
// ciclo: así no se confirma mientras una retirada de almacenamiento sigue
// llamando a Synapse.
func (s *Store) ApplyMatrixTenantAccess(ctx context.Context, subject, status string, version int64, origen OrigenOrden, proof func(context.Context) error) error {
	t := tenancy.MustFrom(ctx)
	orden := ordenCiclo{estado: status, version: version}
	espejo := espejoDeOrganizacion(t.Slug, subject)
	seguir := false
	var marca marcaHecha
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		var err error
		seguir, marca, err = marcarTx(ctx, tx, espejo, orden, origen)
		return err
	})
	if err != nil || !seguir {
		return err
	}
	if !orden.retira() {
		return s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			_, err := llamarYConfirmarTx(ctx, tx, subject, orden, proof,
				func(cerrojo string) (filaCiclo, error) { return espejo.filaTx(ctx, tx, cerrojo) },
				func() error { return espejo.activarTx(ctx, tx, orden) },
				func(f filaCiclo) error { return espejo.cederTx(ctx, tx, orden, origen, f) })
			return err
		})
	}
	confirmada, paso := s.retirarDeOrganizacion(ctx, espejo, subject, orden, origen)
	if orden.marcaDeshacible(origen) && paso.sinAplicar() {
		// Sin cerrar nada en Synapse que haya que volver a abrir (cerro=false).
		s.deshacerMarca(ctx, espejo, subject, s.pool.InTenantTx, origen, orden, marca, false)
	}
	if err := paso.err; err != nil || !confirmada {
		return err
	}
	err = s.enMantenimientoDe(ctx, func(tx pgx.Tx, _ string) error {
		rows, err := tx.Query(ctx, `SELECT c.id FROM channels c JOIN matrix_channel_rooms m ON m.tenant=c.tenant AND m.channel_id=c.id WHERE c.tenant=$1 ORDER BY c.id FOR UPDATE OF c`, t.Slug)
		if err != nil {
			return err
		}
		var ids []uuid.UUID
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		var status string
		if err := tx.QueryRow(ctx, `SELECT status FROM matrix_tenant_access WHERE tenant=$1 AND subject=$2`, t.Slug, subject).Scan(&status); err != nil {
			return err
		}
		if status == "active" {
			return nil
		}
		for _, id := range ids {
			if err := s.revokeMatrixTx(ctx, tx, t.Slug, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := s.revokeSubjectCalls(ctx, subject, t.Slug); err != nil {
		return err
	}
	if err := s.revokeMatrixPrivateRooms(ctx, subject, t.Slug); err != nil {
		return err
	}
	return s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE matrix_tenant_access SET applied=true WHERE tenant=$1 AND subject=$2 AND version=$3`, t.Slug, subject, version)
		return err
	})
}

// confirmarOrganizacionTx es el paso 3 de una retirada de organización, con
// Synapse ya hecho: retira los consentimientos de sus consumidores nativos y sus
// autoridades de almacenamiento en esa organización, y la marca deja de poder
// deshacerse. Antes se retiraban al marcar, y una retirada síncrona que fallaba
// los perdía aunque Sytue ID no la llevara a cabo.
//
// Los envoltorios de recuperación de sus cuentas de producto (ADR 0082) no se
// borran aquí. El borrado que hacía la marca nunca borró nada: corría en una
// transacción de la organización y matrix_recovery_wrappers solo deja ver sus
// filas en mantenimiento (Rooms 0077). Moverlo a esta transacción, que sí es de
// mantenimiento, empezaría a borrar claves de recuperación que hoy se conservan,
// y eso lo decide el dueño, no un cambio de orden: en la duda no se borra.
func confirmarOrganizacionTx(ctx context.Context, tx pgx.Tx, espejo espejoCiclo, tenant, subject string, orden ordenCiclo) error {
	if err := espejo.confirmarRetiradaTx(ctx, tx); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM matrix_native_consents WHERE tenant=$1 AND subject=$2`, tenant, subject); err != nil {
		return err
	}
	return revokeMatrixAuthoritiesTx(ctx, tx, subject, tenant, "tenant", orden.version)
}
