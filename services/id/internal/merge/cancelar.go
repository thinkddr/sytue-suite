// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package merge

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// CANCELAR UNA FUSIÓN DETENIDA (decisión D2, cabos de la tanda 9).
//
// Una fusión detenida (`failed`) solo tenía una salida: reanudar. Si lo que la
// paró no tiene arreglo —dos empresas que al final no se juntan, un bloqueo que
// nadie va a soltar— se quedaba ahí, y si un intento la dejó con la admisión
// cerrada (ErrAdmisionIncierta tras un corte), las dos organizaciones sin poder
// congelar fuentes ni estrenar la bóveda, Matrix o la entrada privada.
// `id cancel-merge` la cancela, pero solo antes del punto de no retorno:
//
//   - detenida (`failed`): una en marcha o esperando a reanudarse sola puede estar
//     moviendo datos ahora mismo;
//   - con la identidad sin mover: movida, la fusión está hecha y solo falta cerrarla;
//   - y sin haber intentado nunca mover un servicio. Cada servicio se marca
//     `running` ANTES de su MoveService (moverServicio), y la primera marca deja
//     puesto `first_move_at`, que la base guarda aparte y no deja quitar (migración
//     0136). Con una marca, la que sea, ya no se sabe: un MoveService que falla al
//     confirmar puede haberse confirmado, y un gancho puede haber renombrado o
//     descartado algo. En la duda no se cancela.
//
//     No basta con mirar que `services` esté vacío (revisión de D2, 2026-12-14):
//     eso daba por hecho que nadie lo vacía nunca, y un ejecutor que lo limpiara al
//     arrancar un intento dejaría cancelable una fusión con datos ya en el destino.
//     Se miran las dos cosas.
//
// Cancelar no borra nada: reabre la admisión y deja la fusión en `aborted` con su
// motivo. La base vuelve a comprobar las tres condiciones al escribir `aborted`
// (migración 0136 de Sytue ID).
//
// LO QUE NO CANCELA. Una fusión parada DESPUÉS de mover algún servicio —la típica
// ErrFusionDetenida: servicios movidos y una clave que choca y ningún gancho junta,
// o restos tras el barrido— ya marcó servicios, así que no se cancela: se reanuda
// o se resuelve a mano en la base de ese servicio, como dice el runbook
// (docs/operations.md#fusion-antes-de-firmar). Lo que sí cancela es la que se paró
// en el preflight o al cerrar la admisión, antes de marcar el primer servicio.

// ErrYaCancelada: la fusión ya estaba cancelada. Repetir la orden solo vuelve a
// reabrir la admisión, que no cambia nada si ya está abierta.
var ErrYaCancelada = errors.New("merge: la fusión ya estaba cancelada")

// NoCancelable es la negativa a cancelar, con el motivo y qué hacer.
type NoCancelable struct{ Motivo string }

func (e *NoCancelable) Error() string { return e.Motivo }

// PuedeCancelarse decide si una fusión se puede cancelar: nil si sí, ErrYaCancelada
// si ya lo estaba y *NoCancelable si no. primerMovimiento es `first_move_at`: cuándo
// se marcó el primer servicio, o nil si nunca.
func PuedeCancelarse(status string, services map[string]string, primerMovimiento *time.Time, identidadMovida bool) error {
	const queHacer = "reanúdala (POST /api/v1/platform/merges/{id}/resume) y, si vuelve a pararse en lo mismo, " +
		"resuélvelo en la base de ese servicio como dice docs/operations.md#fusion-antes-de-firmar"
	switch {
	case status == "aborted":
		return ErrYaCancelada
	case status == "completed":
		return &NoCancelable{Motivo: "la fusión terminó: no hay nada que cancelar"}
	case identidadMovida:
		return &NoCancelable{Motivo: "la identidad del origen ya se movió al destino: la fusión está hecha y solo falta " +
			"cerrarla, así que no se cancela; reanúdala (POST /api/v1/platform/merges/{id}/resume) y terminará"}
	case status != "failed":
		return &NoCancelable{Motivo: fmt.Sprintf("la fusión está %s: en marcha o esperando a reanudarse sola, y puede "+
			"estar moviendo datos ahora mismo. Solo se cancela una fusión detenida (failed)", status)}
	case len(services) > 0:
		return &NoCancelable{Motivo: fmt.Sprintf("ya se ha intentado mover %s: con una sola marca no se puede saber qué "+
			"llegó a confirmarse, así que está pasado el punto de no retorno y no se cancela; %s",
			strings.Join(slices.Sorted(maps.Keys(services)), ", "), queHacer)}
	case primerMovimiento != nil:
		return &NoCancelable{Motivo: fmt.Sprintf("ya se intentó mover algún servicio (el %s), aunque su marca no esté: "+
			"está pasado el punto de no retorno y no se cancela; %s",
			primerMovimiento.UTC().Format(time.RFC3339), queHacer)}
	}
	return nil
}

// AdmisionCerradaPor dice en qué bases sigue cerrada la admisión del par por este
// trabajo: lo que cancelar reabriría, y lo que se comprueba después.
func AdmisionCerradaPor(ctx context.Context, owner *Ownership, source, target string) ([]string, error) {
	if owner == nil {
		return nil, fmt.Errorf("merge: missing ownership")
	}
	a, err := admisionDelTrabajo(ctx, "", owner, owner.JobID(), source, target)
	if err != nil {
		return nil, err
	}
	return a.cerradas(ctx)
}

// AdmisionCerradaSinCerrojo es AdmisionCerradaPor para `id cancel-merge --dry`, que
// solo lee: sin coger el cerrojo de las operaciones de organización, que es uno por
// base para todas ellas y pararía mientras tanto cualquier otra fusión o renombrado.
// Lo que diga puede cambiar en cuanto alguien reanude la fusión; la orden de verdad
// lo vuelve a leer con el cerrojo cogido.
func AdmisionCerradaSinCerrojo(ctx context.Context, idDSN, jobID, source, target string) ([]string, error) {
	if idDSN == "" {
		return nil, fmt.Errorf("merge: missing identity database")
	}
	a, err := admisionDelTrabajo(ctx, idDSN, nil, jobID, source, target)
	if err != nil {
		return nil, err
	}
	return a.cerradas(ctx)
}

func (a *Admission) cerradas(ctx context.Context) ([]string, error) {
	var cerradas []string
	for _, service := range a.services {
		pool, closeDatabase, err := serviceDatabase(ctx, a.dsn, a.owner, service)
		if err != nil {
			return nil, err
		}
		var cerrada bool
		err = pool.InTx(ctx, func(tx pgx.Tx) error {
			var e error
			cerrada, e = pg.ScopeAdmissionHeldBy(ctx, tx, a.job, a.source, a.target)
			return e
		})
		closeDatabase()
		if err != nil {
			return nil, fmt.Errorf("merge admission %s: %w", service, err)
		}
		if cerrada {
			cerradas = append(cerradas, service)
		}
	}
	return cerradas, nil
}

// ReabrirAdmision reabre, en cada base, la admisión que este trabajo dejó cerrada.
// Es la misma transición que Abort: donde no la cerró este trabajo no hace nada,
// así que repetirla es seguro. No borra ni mueve datos.
func ReabrirAdmision(ctx context.Context, owner *Ownership, source, target string) error {
	if owner == nil {
		return fmt.Errorf("merge: missing ownership")
	}
	a, err := admisionDelTrabajo(ctx, "", owner, owner.JobID(), source, target)
	if err != nil {
		return err
	}
	return a.Abort(ctx)
}

func admisionDelTrabajo(ctx context.Context, idDSN string, owner *Ownership, jobID, source, target string) (*Admission, error) {
	job, err := uuid.Parse(jobID)
	if err != nil || job == uuid.Nil {
		return nil, fmt.Errorf("merge: invalid admission intent")
	}
	services, err := admissionServices(ctx, idDSN, owner)
	if err != nil {
		return nil, err
	}
	return &Admission{dsn: idDSN, owner: owner, job: job, source: source, target: target, services: services}, nil
}
