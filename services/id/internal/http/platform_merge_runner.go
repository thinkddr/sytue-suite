// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Ejecución de una fusión. Se lanza en segundo plano porque mueve las filas de
// diez bases y puede tardar minutos: dejar la petición HTTP abierta ataría el
// resultado a que no se caiga la conexión del navegador. El estado vive en
// `org_merges`, así que la consola pregunta por él y un fallo se reanuda.
//
// NO se hereda el contexto de la petición: cancelarlo al responder 202 abortaría
// la fusión a mitad. Se usa un contexto propio con un tope generoso.
const mergeTimeout = 30 * time.Minute

// wakeMergeRunner coalesces requests for already persisted intents. Requests
// never start an additional acquisition/worker goroutine in this replica.
func (s *Server) wakeMergeRunner() {
	if s.mergeRunner == nil {
		return
	}
	select {
	case s.mergeRunner.wake <- struct{}{}:
	default:
	}
}

func (s *Server) runOwnedMerge(ctx context.Context, mergeID, sourceSlug, targetSlug, sourceOrgID, targetOrgID string) {
	owner, err := merge.AcquireOwnership(ctx, s.cfg.DatabaseDSN, mergeID)
	if errors.Is(err, pg.ErrSessionLockBusy) {
		return
	}
	if err != nil {
		s.log.Error("merge: cannot acquire job ownership", "merge_id", mergeID, "error", err)
		return
	}
	defer closeMergeOwnership(ctx, s.log, owner)
	execution := &mergeExecution{Server: s, store: s.store.WithDatabase(owner.Identity()), owner: owner}
	if err := execution.store.StartOwnedOrgMerge(ctx, mergeID); err != nil {
		s.log.Warn("merge: cannot start owned job", "merge_id", mergeID, "error", err)
		return
	}
	if err := execution.executeMerge(ctx, mergeID, sourceSlug, targetSlug, sourceOrgID, targetOrgID); err != nil {
		s.log.Error("merge: fallo", "merge_id", mergeID, "error", err)
		if err := execution.store.FinishOrgMerge(ctx, mergeID, err.Error()); err != nil {
			s.log.Error("merge: cannot persist owned failure; recovery remains pending", "merge_id", mergeID, "error", err)
		}
		return
	}
	if err := execution.store.FinishOrgMerge(ctx, mergeID, ""); err != nil {
		s.log.Error("merge: cannot complete owned job; recovery remains pending", "merge_id", mergeID, "error", err)
		return
	}
	s.log.Info("merge: completada", "merge_id", mergeID, "origen", sourceSlug, "destino", targetSlug)
}

type mergeExecution struct {
	*Server
	store *store.Store
	owner *merge.Ownership
}

func closeMergeOwnership(ctx context.Context, logger *slog.Logger, owner *merge.Ownership) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := owner.Close(cleanup); err != nil {
		logger.Warn("merge: closing ownership sessions", "error", err)
	}
}

// auditMerge deja constancia de UN paso de la fusión en el registro de
// plataforma. Va sin actor a propósito: no lo decidió una persona en esta
// petición, lo decidió la regla que ese servicio tiene escrita, y quién pidió la
// fusión ya consta en `platform.merge.requested` con el mismo identificador
// (`target` = id de la fusión, que es lo que ata todas estas filas entre sí).
//
// No se puede reutilizar auditPlatform: la fusión corre en segundo plano, sin
// `*http.Request` del que sacar la IP.
//
// Un fallo al auditar NO aborta la fusión: dejar los datos a medias por no poder
// escribir una fila de registro sería peor que la fusión sin registro, y el
// progreso real se puede reconstruir desde `org_merges`. Queda en el log a nivel
// error, que es lo que dispara la alerta.
func (s *mergeExecution) auditMerge(ctx context.Context, mergeID, orgID, action, service string, detail map[string]any) {
	d := map[string]any{
		"at":      time.Now().UTC().Format(time.RFC3339),
		"service": service,
	}
	for k, v := range detail {
		d[k] = v
	}
	err := s.store.Audit(ctx, nil, store.AuditEntry{
		OrgID:  orgID,
		Action: action,
		Target: mergeID,
		Detail: d,
	})
	if err != nil {
		s.log.Error("merge: no se pudo auditar el paso",
			"merge_id", mergeID, "accion", action, "servicio", service, "error", err)
	}
}

// executeMerge mueve primero los DATOS de los diez servicios y solo al final la
// IDENTIDAD. El orden importa: mientras el origen siga existiendo como
// organización activa, un fallo a mitad deja a sus usuarios entrando en una
// organización con parte de sus datos ya movidos, pero SIGUEN pudiendo entrar y
// la fusión se reanuda. Al revés —identidad primero— un fallo dejaría a esos
// usuarios en el destino sin sus datos y sin forma de volver.
func (s *mergeExecution) executeMerge(ctx context.Context, mergeID, sourceSlug, targetSlug, sourceOrgID, targetOrgID string) (resultErr error) {
	committed, err := s.mergeIdentityCommitted(ctx, sourceOrgID, targetOrgID)
	if err != nil {
		return err
	}
	if committed {
		if err := merge.CompleteOwnedAdmission(ctx, s.owner, sourceSlug, targetSlug); err != nil {
			return err
		}
		return s.store.MarkMergeService(ctx, mergeID, "identity", "completed")
	}
	admission, err := merge.PrepareOwnedAdmission(ctx, s.owner, sourceSlug, targetSlug)
	if err != nil {
		return err
	}
	defer func() {
		if resultErr != nil {
			resultErr = s.settleFailedMergeAdmission(ctx, admission, sourceOrgID, targetOrgID, resultErr)
		}
	}()
	return s.executePreparedMerge(ctx, mergeID, sourceSlug, targetSlug, sourceOrgID, targetOrgID, admission)
}

func (s *mergeExecution) mergeIdentityCommitted(ctx context.Context, sourceOrgID, targetOrgID string) (bool, error) {
	return s.store.MergeIdentityOutcome(ctx, sourceOrgID, targetOrgID)
}

func (s *mergeExecution) settleFailedMergeAdmission(ctx context.Context, admission *merge.Admission, sourceOrgID, targetOrgID string, cause error) error {
	// A lost ID COMMIT ACK is not proof of rollback. Observe the authoritative
	// identity on a fresh read before deciding whether source can reopen.
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	committed, err := s.mergeIdentityCommitted(cleanup, sourceOrgID, targetOrgID)
	if err != nil {
		return errors.Join(cause, fmt.Errorf("merge: identity outcome unknown; admission remains closed: %w", err))
	}
	if committed {
		return errors.Join(cause, admission.Complete(cleanup))
	}
	// Sin identidad confirmada: se reabre solo si no se ha movido nada. Con datos ya
	// en el destino se queda cerrada hasta reanudar (merge.ErrFusionDetenida).
	return admission.Detener(cleanup, cause)
}

func (s *mergeExecution) executePreparedMerge(ctx context.Context, mergeID, sourceSlug, targetSlug, sourceOrgID, targetOrgID string, admission *merge.Admission) error {
	mover := func(ctx context.Context, svc string) error {
		return s.moverServicio(ctx, mergeID, svc, sourceSlug, targetSlug, sourceOrgID, admission)
	}
	for _, svc := range merge.Services {
		if err := mover(ctx, svc); err != nil {
			return err
		}
	}
	// VERIFICACIÓN ANTES DE LA IDENTIDAD, que es el punto de no retorno.
	//
	// Aquí los datos ya se movieron pero el origen SIGUE siendo una organización
	// operativa: sus usuarios entran, y la fusión se puede reanudar o dejar
	// parada sin que nadie se quede fuera. En cuanto se mueve la identidad, esos
	// usuarios pasan al destino y el origen queda 'merged'; descubrir entonces
	// que quedaron filas detrás significa tener datos de un cliente en una
	// organización a la que ya no pertenece nadie.
	//
	// Que los diez MoveService no dieran error no demuestra que no quede nada:
	// declaran movido lo que vieron al abrir su transacción, y el origen estuvo
	// escribiendo todo el rato. Por eso se cuenta, y por eso se cuenta aquí.
	verificar := func(ctx context.Context) ([]merge.Leftover, error) {
		return merge.VerifyOwned(ctx, s.owner, sourceSlug)
	}
	restos, err := verificar(ctx)
	if err != nil {
		return err
	}
	// Lo que llegó tarde se barre antes de parar (merge.Barrer): se vuelven a mover
	// solo los servicios con restos, con su gancho platform_merge_prepare, que junta
	// lo que el servicio crea solo (la cuota y la raíz de Drive, el calendario por
	// defecto, la presencia del Hub), y se vuelve a verificar entero. Cada ronda
	// queda en el registro con lo que encontró.
	restos, err = merge.Barrer(ctx, restos, mover, verificar, func(ronda int, restos []merge.Leftover) {
		s.auditMerge(ctx, mergeID, sourceOrgID, "platform.merge.leftover", "verify",
			map[string]any{"leftovers": detalleDeRestos(restos), "sweep": ronda})
	})
	if err != nil {
		return err
	}
	if len(restos) > 0 {
		s.auditMerge(ctx, mergeID, sourceOrgID, "platform.merge.leftover", "verify",
			map[string]any{"leftovers": detalleDeRestos(restos)})
		// Se para SIN tocar la identidad, y con la admisión cerrada: ya se han movido
		// datos (merge.ErrFusionDetenida). Reanudar vuelve a mover los servicios —el
		// criterio es `tenant = origen`—, a barrer y a verificar. Lo que choca y
		// ningún gancho sabe juntar lo dice el preflight de la reanudación, como
		// choque, antes de mover nada. Y si tras las rondas del barrido sigue
		// habiendo restos, hay algo escribiendo en el origen todo el rato: eso lo
		// tiene que mirar una persona, no un reintento.
		return merge.LeftoversError(restos)
	}
	s.auditMerge(ctx, mergeID, sourceOrgID, "platform.merge.verified", "verify",
		map[string]any{"leftovers": 0})

	if err := s.store.MarkMergeService(ctx, mergeID, "identity", "running"); err != nil {
		return err
	}
	moved, err := s.store.MergeIdentity(ctx, sourceOrgID, targetOrgID)
	if err != nil {
		_ = s.store.MarkMergeService(ctx, mergeID, "identity", "failed")
		return err
	}
	if err := admission.Complete(ctx); err != nil {
		return err
	}
	s.log.Info("merge: identidad movida", "merge_id", mergeID, "miembros", moved)
	s.auditMerge(ctx, mergeID, sourceOrgID, "platform.merge.moved", "identity",
		map[string]any{"members": moved})
	return s.store.MarkMergeService(ctx, mergeID, "identity", "completed")
}

// moverServicio mueve UN servicio y deja constancia: es el paso de la pasada
// principal y el de cada ronda del barrido, que tienen que anotar, marcar el
// progreso y auditar exactamente igual.
func (s *mergeExecution) moverServicio(ctx context.Context, mergeID, svc, sourceSlug, targetSlug, sourceOrgID string, admission *merge.Admission) error {
	if err := s.store.MarkMergeService(ctx, mergeID, svc, "running"); err != nil {
		return err
	}
	database := s.owner.Service(svc)
	if database == nil {
		return fmt.Errorf("merge: service %s not owned", svc)
	}
	res, err := merge.MoveService(ctx, database, sourceSlug, targetSlug, s.documentCallRevoker())
	admission.Anotar(err)
	if err != nil {
		_ = s.store.MarkMergeService(ctx, mergeID, svc, "failed")
		return err
	}
	if err := s.store.MarkMergeService(ctx, mergeID, svc, "completed"); err != nil {
		return err
	}
	// Lo que el gancho de la base decidió descartar se registra con nombre y
	// motivo. Es material de un cliente: que la decisión sea correcta no la
	// hace invisible.
	if res.Prepared != "" {
		s.log.Warn("merge: material descartado antes de mover", "merge_id", mergeID,
			"servicio", svc, "detalle", res.Prepared)
		s.auditMerge(ctx, mergeID, sourceOrgID, "platform.merge.discarded", svc,
			map[string]any{"reason": res.Prepared})
	}
	// Lo muerto del origen que la fusión ha borrado para poder mover la fila de
	// estado: capturas de una época que ningún lector sirve ya. Nadie podía
	// leerlas, pero eran material de un cliente y la fusión las ha borrado, así
	// que queda escrito por tabla, con cuántas filas y de cuántas personas, y
	// sin quién: el registro de plataforma no es sitio para identificadores
	// de personas de una organización que deja de existir.
	if len(res.Purged) > 0 {
		purgadas := make([]map[string]any, 0, len(res.Purged))
		for _, p := range res.Purged {
			purgadas = append(purgadas, map[string]any{
				"table": p.Table, "rows": p.Rows, "people": p.People,
			})
		}
		s.log.Info("merge: borrado lo que nadie podía leer", "merge_id", mergeID,
			"servicio", svc, "tablas", len(res.Purged))
		s.auditMerge(ctx, mergeID, sourceOrgID, "platform.merge.purged", svc,
			map[string]any{"tables": purgadas})
	}
	// Las filas de estado sin historia que sobraban porque la persona ya tenía
	// la suya en el destino. No llevan nada, pero la fusión las ha borrado y eso
	// queda escrito: solo recuentos, sin quién. El nombre de la acción dice lo
	// que pasó (una fila de estado repetida que se quita) y no cómo.
	if len(res.Joined) > 0 {
		s.auditMerge(ctx, mergeID, sourceOrgID, "platform.merge.state_deduplicated", svc,
			map[string]any{"rows": res.Joined})
	}
	// QUÉ se movió y CUÁNDO, tabla a tabla, en el registro de plataforma y no
	// solo en el log de la aplicación. El log rota y no es consultable desde la
	// consola; a quien fusiona le van a preguntar meses después cuántas filas de
	// qué se reetiquetaron, y `org_merges` solo guarda un estado por servicio.
	//
	// Se escribe también cuando no se movió nada: un cero es la prueba de que el
	// servicio se visitó, y es justo lo que hay que poder distinguir de «no se
	// intentó» cuando se investiga una fusión reanudada.
	//
	// `releases` es cuántas constancias de «soltó la fuente» viajan con las
	// filas de estado, por tabla: la historia se mueve con la persona y aquí
	// consta que se movió, sin su contenido.
	movido := map[string]any{"rows": res.Rows, "total": res.Total}
	if len(res.Releases) > 0 {
		movido["releases"] = res.Releases
	}
	s.auditMerge(ctx, mergeID, sourceOrgID, "platform.merge.moved", svc, movido)
	s.log.Info("merge: servicio movido", "merge_id", mergeID, "servicio", svc,
		"filas", res.Total)
	return nil
}

// detalleDeRestos es lo que el registro guarda de unos restos: servicio, tabla y
// cuántas filas, sin nada de dentro.
func detalleDeRestos(restos []merge.Leftover) []map[string]any {
	detalle := make([]map[string]any, 0, len(restos))
	for _, r := range restos {
		detalle = append(detalle, map[string]any{
			"service": r.Service, "table": r.Table, "rows": r.Rows,
		})
	}
	return detalle
}
