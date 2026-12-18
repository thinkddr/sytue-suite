// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/soltarfuente"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// LAS FUENTES DE QUIEN SE VA SE SUELTAN SOLAS (D6, enmienda de la ADR 0091).
//
// Un reconciliador y no un evento por baja: mira el presente en cada pasada, así
// que no depende del outbox (que solo existe con el secreto de Matrix), no toca
// ninguna de las vías de baja y la primera pasada hace de relleno para todo lo
// que ya estaba retenido. Por cada fuente de merge.FuentesRetenidas lista las
// filas frozen o private, cruza el tenant con la organización y owner_sub con la
// cuenta, y decide con merge.DecidirSuelta. Mail no está en la lista.
//
// Lo de un ex miembro con la cuenta viva espera merge.GraciaExMiembro (30 días)
// desde que se le quitó: el recuento lo anota como «grace» y el log dice cuántas
// personas esperan (personas_en_gracia).
//
// Primero solo cuenta: con SYTUE_ID_RELEASE_DEPARTED_SOURCES apagado (el valor
// por defecto) escribe el recuento en el log y no suelta nada, salvo lo de una
// supresión RGPD ya ejecutada (merge.SueltaSinInterruptor, 2026-12-13): es una
// petición legal de la persona, que no vuelve, y con el interruptor apagado sus
// fuentes congeladas se quedaban ahí, con la supresión dada por terminada. Esa
// suelta respeta las retenciones legales (merge.SueltaRespetaRetencion). Cada
// suelta va en una transacción de Sytue ID con la cuenta bloqueada
// (store.SituacionDeDuena), que vuelve a decidir con lo que hay en ese momento:
// una reinvitación o un «Restaurar» que llegan a la vez esperan, y no se
// encuentran nada soltado.

const (
	// cerrojoFuentesDeBajas: una sola réplica barre a la vez.
	cerrojoFuentesDeBajas = "sytue:barrido-fuentes-de-bajas"
	// topeFilasPorFuente acota lo que se lee de cada tabla en una pasada; el orden
	// es aleatorio para que unas pocas filas que no se pueden soltar nunca no
	// tapen a las demás.
	topeFilasPorFuente = 500
	// topeSueltasPorPasada acota lo que se suelta en diez minutos.
	topeSueltasPorPasada = 50
)

// recuentoFuentes es lo que el barrido escribe en el log: cuántas fuentes de
// cada producto hay en cada caso y qué se hizo con ellas, y cuántas personas
// esperan la gracia de un ex miembro (merge.GraciaExMiembro) con algo que se
// soltaría sin ella.
type recuentoFuentes struct {
	casos            map[string]int
	soltadas, fallos int
	enGracia         map[[2]string]bool
}

// esperaGracia anota a la dueña de una fuente que espera la gracia.
func (r *recuentoFuentes) esperaGracia(tenant, owner string) {
	if r.enGracia == nil {
		r.enGracia = map[[2]string]bool{}
	}
	r.enGracia[[2]string{tenant, owner}] = true
}

func (r *recuentoFuentes) anotar(f merge.FuenteRetenida, caso, accion string) {
	if r.casos == nil {
		r.casos = map[string]int{}
	}
	r.casos[f.Producto+"/"+caso+"/"+accion]++
}

// personasEnGracia son las personas distintas que esperan la gracia, aunque tengan
// varias fuentes: es lo que el log dice como personas_en_gracia.
func (r recuentoFuentes) personasEnGracia() int { return len(r.enGracia) }

// decidir es lo que el barrido hace con UNA fila con la decisión `dec`, sin soltar
// nada todavía: lo que va al recuento y si hay que intentar soltarla
// (soltarFuenteDeBaja, que vuelve a decidir con la cuenta bloqueada). Anota a la
// dueña si espera la gracia de un ex miembro.
//
// Se suelta solo con el interruptor encendido, salvo la supresión RGPD
// (merge.SueltaSinInterruptor); con él apagado, lo demás se cuenta como se habría
// hecho. Una tabla sin la función, o la pasada que ya llegó a su tope, también se
// cuentan sin soltar.
func (r *recuentoFuentes) decidir(fila pg.RetainedPrivateStorage, clase merge.ClaseDeFuente, dec merge.Suelta,
	interruptor, releasable bool,
) (accion string, intentar bool) {
	accion = "keep"
	switch {
	case dec.Permite(clase):
		accion = dec.Motivo
	case dec.Espera(clase):
		// Se soltaría, pero se le quitó hace menos de la gracia: si vuelve, lo
		// encuentra como lo dejó.
		accion = "grace"
		r.esperaGracia(fila.Tenant, fila.Owner)
	}
	switch {
	case !dec.Permite(clase) || !sueltaEncendida(dec, interruptor):
		return accion, false
	case !releasable:
		// La tabla está y la función aún no: el servicio no ha migrado.
		return "no_function", false
	case r.soltadas >= topeSueltasPorPasada:
		return "next_pass", false
	}
	return accion, true
}

// sueltaEncendida dice si el barrido puede soltar lo que decide `dec`: con el
// interruptor encendido, todo; apagado, solo lo de una supresión
// (merge.SueltaSinInterruptor).
func sueltaEncendida(dec merge.Suelta, interruptor bool) bool {
	return interruptor || merge.SueltaSinInterruptor(dec)
}

func (r recuentoFuentes) String() string {
	partes := make([]string, 0, len(r.casos))
	for _, k := range slices.Sorted(maps.Keys(r.casos)) {
		partes = append(partes, fmt.Sprintf("%s=%d", k, r.casos[k]))
	}
	return strings.Join(partes, " ")
}

// BarrerFuentesDeBajas es una pasada del reconciliador. Si otra réplica está en
// ello, no hace nada.
func (s *Server) BarrerFuentesDeBajas(ctx context.Context) error {
	liberar, ok, err := s.store.CerrojoDeBarrido(ctx, cerrojoFuentesDeBajas)
	if err != nil || !ok {
		return err
	}
	defer liberar()
	abrir := s.abridor()
	soltar := s.cfg.ReleaseDepartedSources
	var r recuentoFuentes
	situaciones := map[[2]string]store.SituacionDeDuena{}
	for _, base := range basesConFuentes() {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		db, cerrar, err := abrir(ctx, base)
		if err != nil {
			if !baseInexistente(err) {
				r.fallos++
				s.log.WarnContext(ctx, "fuentes de quien se va: sin conexión", "servicio", base, "error", err)
			}
			continue
		}
		for _, f := range merge.FuentesRetenidas {
			if f.Base == base {
				s.barrerFuente(ctx, db, f, soltar, situaciones, &r)
			}
		}
		cerrar()
	}
	s.escribirRecuento(ctx, soltar, r)
	return nil
}

// escribirRecuento deja en el log lo que hizo una pasada, si hizo algo. Con el
// interruptor apagado el modo es «contar_salvo_supresiones»: solo se sueltan las
// fuentes de las supresiones RGPD (merge.SueltaSinInterruptor).
func (s *Server) escribirRecuento(ctx context.Context, soltar bool, r recuentoFuentes) {
	modo := "contar_salvo_supresiones"
	if soltar {
		modo = "soltar"
	}
	if len(r.casos) > 0 || r.fallos > 0 {
		s.log.InfoContext(ctx, "fuentes de quien se va", "modo", modo, "soltadas", r.soltadas, "fallos", r.fallos,
			"personas_en_gracia", r.personasEnGracia(), "recuento", r.String())
	}
}

// basesConFuentes son las bases de FuentesRetenidas, sin repetir y en orden.
func basesConFuentes() []string {
	var bases []string
	for _, f := range merge.FuentesRetenidas {
		if !slices.Contains(bases, f.Base) {
			bases = append(bases, f.Base)
		}
	}
	return bases
}

func (s *Server) barrerFuente(ctx context.Context, db pg.Database, f merge.FuenteRetenida, soltar bool,
	situaciones map[[2]string]store.SituacionDeDuena, r *recuentoFuentes,
) {
	rep, err := pg.ListRetainedPrivateStorage(ctx, db, f.Tabla, pg.RetainedFilter{Limit: topeFilasPorFuente, Shuffle: true})
	if err != nil {
		r.fallos++
		s.log.WarnContext(ctx, "fuentes de quien se va: no se pudo listar", "producto", f.Producto, "error", err)
		return
	}
	ahora := time.Now()
	for _, fila := range rep.Rows {
		clave := [2]string{fila.Tenant, fila.Owner}
		sit, ok := situaciones[clave]
		if !ok {
			if sit, err = s.store.SituacionDeDuena(ctx, nil, fila.Tenant, fila.Owner, false); err != nil {
				r.fallos++
				continue
			}
			situaciones[clave] = sit
		}
		dec := merge.DecidirSuelta(quienSeFue(sit), ahora, retencionBaja)
		accion, intentar := r.decidir(fila, f.Clase, dec, soltar, rep.Releasable)
		if intentar {
			accion = s.soltarFuenteDeBaja(ctx, db, f, fila, r)
		}
		r.anotar(f, dec.Caso, accion)
	}
}

// soltarFuenteDeBaja suelta UNA fuente con la cuenta bloqueada en Sytue ID y
// vuelve a decidir dentro, también si el interruptor la deja (una supresión no lo
// necesita). Devuelve lo que pasó, para el recuento: el motivo si se soltó,
// «legal_hold» si una retención legal la conserva (solo en una supresión,
// merge.SueltaRespetaRetencion), y «stale», «changed», «already_released» o
// «error».
func (s *Server) soltarFuenteDeBaja(ctx context.Context, db pg.Database, f merge.FuenteRetenida,
	fila pg.RetainedPrivateStorage, r *recuentoFuentes,
) string {
	var epoca uuid.UUID
	var motivo, caso, orgID string
	retenida := claveRetencion{accion: accionSueltaRetenida, producto: f.Producto, tenant: fila.Tenant, owner: fila.Owner}
	err := s.store.InTx(ctx, func(q pg.Querier) error {
		sit, err := s.store.SituacionDeDuena(ctx, q, fila.Tenant, fila.Owner, true)
		if err != nil {
			return err
		}
		dec := merge.DecidirSuelta(quienSeFue(sit), time.Now(), retencionBaja)
		if !dec.Permite(f.Clase) || !sueltaEncendida(dec, s.cfg.ReleaseDepartedSources) {
			return nil
		}
		motivo, caso, orgID = dec.Motivo, dec.Caso, sit.OrgID
		// La suelta del servicio se confirma ANTES que esta transacción: el
		// cerrojo de la cuenta sigue puesto hasta que ya está hecha.
		epoca, err = merge.SoltarFuente(ctx, db, f, pg.DepartedRelease{
			Tenant: fila.Tenant, Owner: fila.Owner, Reason: dec.Motivo, Expected: fila.Epoch,
		})
		return err
	})
	switch {
	case errors.Is(err, pg.ErrPrivateStorageReleaseStale):
		return "stale"
	case errors.Is(err, merge.ErrSueltaRetenida):
		// Como la purga de lo muerto con una retención: nada soltado ni borrado, y
		// dicho en el log y en la auditoría de esa organización, una vez
		// (anotarRetencion): se reintenta cada pasada mientras dure. No es un fallo:
		// la ley exceptúa de la supresión lo que hay que conservar (art. 17.3.e RGPD).
		s.anotarRetencion(ctx, retenida, orgID, motivo, "fuentes de quien se va: una retención legal conserva la fuente")
		return "legal_hold"
	case err != nil:
		r.fallos++
		s.log.WarnContext(ctx, "fuentes de quien se va: no se pudo soltar", "producto", f.Producto, "tenant", fila.Tenant, "error", err)
		return "error"
	case motivo == "":
		return "changed"
	case epoca == uuid.Nil:
		return "already_released"
	}
	r.soltadas++
	// Si una retención la conservaba, se ha levantado: otra que llegue después a lo
	// muerto de esta persona se vuelve a anotar.
	s.retenciones.olvidar(retenida)
	_ = s.store.Audit(ctx, nil, store.AuditEntry{
		OrgID: orgID, Action: "org.retained_source.released", Target: fila.Owner,
		Detail: map[string]any{"product": f.Producto, "epoch": epoca.String(), "reason": motivo, "tenant": fila.Tenant},
	})
	s.purgarLoMuertoTrasSoltar(ctx, db, f, fila.Tenant, fila.Owner)
	if caso == merge.CasoExMiembro {
		// El único caso con la cuenta viva: que lo sepa por la campana de una
		// organización suya, como cuando lo suelta administración, y no solo por la
		// auditoría de una organización a la que ya no pertenece. Las cuentas
		// borradas o cerradas no tienen campana.
		s.avisarALaPersona(ctx, "", soltarfuente.Aviso(storage.Scope{Subject: fila.Owner, Product: f.Producto}))
	}
	return motivo
}

// soltarFuentesDeLaSupresion suelta las fuentes retenidas de una persona suprimida
// por una solicitud RGPD, en todas las organizaciones y una a una con su cuenta
// bloqueada (soltarFuenteDeBaja), sin esperar al interruptor
// (merge.SueltaSinInterruptor); y después borra lo muerto que dejan, con la misma
// exigencia que el resto de sus datos (purgarLoMuertoDeLaCuenta, estricta).
//
// BarrerCuentasBorradas lo llama antes de anonimizar la ficha y de dar la supresión
// por terminada: si algo no se pudo soltar o borrar devuelve el error, la supresión
// sigue abierta y se reintenta en la pasada siguiente. Antes se daba por terminada
// con las fuentes congeladas ahí, y con el interruptor apagado se quedaban para
// siempre. Lo que una retención legal conserva no es un fallo: se anota
// (soltarFuenteDeBaja). Una base que tiene la tabla y aún no la función sí lo es: se
// arregla migrando ese servicio, y hasta entonces la supresión espera.
func (s *Server) soltarFuentesDeLaSupresion(ctx context.Context, bases *basesAbiertas, userID string) error {
	var fallos []error
	var r recuentoFuentes
	for _, f := range merge.FuentesRetenidas {
		db, hay, err := bases.base(ctx, f.Base)
		if err != nil {
			fallos = append(fallos, fmt.Errorf("fuentes de la supresión en %s: %w", f.Producto, err))
			continue
		}
		if !hay {
			continue
		}
		rep, err := pg.ListRetainedPrivateStorage(ctx, db, f.Tabla, pg.RetainedFilter{Owner: userID, Limit: topeFilasPorFuente})
		switch {
		case err != nil:
			fallos = append(fallos, fmt.Errorf("fuentes de la supresión en %s: %w", f.Producto, err))
			continue
		case rep.Missing || len(rep.Rows) == 0:
			continue
		case !rep.Releasable:
			fallos = append(fallos, fmt.Errorf("fuentes de la supresión en %s: la base aún no sabe soltarlas", f.Producto))
			continue
		}
		for _, fila := range rep.Rows {
			if s.soltarFuenteDeBaja(ctx, db, f, fila, &r) == "error" {
				fallos = append(fallos, fmt.Errorf("fuentes de la supresión en %s: no se pudo soltar la de %s", f.Producto, fila.Tenant))
			}
		}
	}
	// Lo muerto se intenta igual aunque algo no se haya soltado: lo ya soltado no
	// tiene por qué esperar.
	fallos = append(fallos, s.purgarLoMuertoDeLaCuenta(ctx, bases, userID, true))
	return errors.Join(fallos...)
}

// quienSeFue traduce lo que lee el store a la entrada de la regla.
func quienSeFue(s store.SituacionDeDuena) merge.QuienSeFue {
	return merge.QuienSeFue{
		OrgExiste: s.OrgExiste, CuentaExiste: s.CuentaExiste, Miembro: s.Miembro, Estado: s.Estado,
		BajaPropia: s.BajaPropia, Supresion: s.Supresion, CerradaEn: s.CerradaEn, DatosBorrados: s.DatosBorrados,
		Purgada:  s.Purgada,
		SalidaEn: s.SalidaEn, SalidasDesde: s.SalidasDesde,
	}
}
