// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// CANCELAR UNA FUSIÓN DETENIDA — operación de plataforma (decisión D2, cabos).
//
//	id cancel-merge <id-de-la-fusión> --motivo "<por qué>" [--dry]
//
// Una fusión detenida (`failed`) solo se podía reanudar. Si lo que la paró no
// tiene arreglo, se quedaba ahí, y si un intento la dejó con la admisión cerrada
// (merge.ErrAdmisionIncierta tras un corte), las dos organizaciones sin poder
// congelar fuentes ni estrenar la bóveda, Matrix o la entrada privada, sin plazo.
// Esto la cancela, pero SOLO si no ha pasado el punto sin vuelta
// (merge.PuedeCancelarse): detenida, con la identidad sin mover y sin que ningún
// servicio haya llegado a marcarse nunca. Entonces reabre la admisión de las dos y
// la deja en `aborted` con su motivo, auditado (`platform.merge.cancelled`). No
// borra nada.
//
// Lo que NO cancela es la detenida típica, la de merge.ErrFusionDetenida tras
// mover servicios (una clave que choca y ningún gancho junta, restos tras el
// barrido): esa ya marcó servicios. Ahí se niega y dice qué hacer, que es lo del
// runbook (docs/operations.md#fusion-antes-de-firmar): reanudar o resolverlo a mano
// en la base de ese servicio.
//
// Subcomando y no botón de la consola: es el último recurso de quien opera la
// plataforma, y tiene que poder coger el mismo cerrojo que el ejecutor de la fusión
// en las diecisiete bases (merge.AcquireOwnership). Ese cerrojo es uno para todas
// las operaciones de organización (fusiones y renombrados): mientras haya otra en
// marcha, esta o cualquiera, no se cancela; se repite cuando acabe.
//
// Con --dry solo dice qué haría y en qué bases sigue cerrada la admisión, sin
// cambiar nada y SIN coger ese cerrojo, que pararía mientras tanto cualquier otra
// operación de organización; sale con el mismo código que la orden de verdad.
// Repetirla sobre una fusión ya cancelada solo vuelve a reabrir la admisión, que es
// lo que hay que hacer si la primera vez una base no contestó.
//
// Solo necesita SYTUE_ID_DATABASE_DSN: el de cada base de servicio se deriva de él.
const usoCancelMerge = `uso: id cancel-merge <id-de-la-fusión> --motivo "<por qué>" [--dry]`

// ordenCancelMerge es lo que pide la línea de órdenes.
type ordenCancelMerge struct {
	id     string
	motivo string
	seco   bool
}

// leerCancelMerge lee los argumentos. El motivo es obligatorio salvo con --dry: una
// fusión cancelada sin decir por qué no se distingue, meses después, de un error.
func leerCancelMerge(args []string) (ordenCancelMerge, error) {
	var o ordenCancelMerge
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--dry":
			o.seco = true
		case a == "--motivo":
			if i+1 == len(args) {
				return o, errors.New("falta el texto de --motivo")
			}
			i++
			o.motivo = args[i]
		case strings.HasPrefix(a, "--motivo="):
			o.motivo = strings.TrimPrefix(a, "--motivo=")
		case strings.HasPrefix(a, "-"):
			return o, fmt.Errorf("opción desconocida: %s", a)
		case o.id != "":
			return o, errors.New("solo se cancela una fusión cada vez")
		default:
			o.id = a
		}
	}
	o.motivo = strings.TrimSpace(o.motivo)
	id, err := uuid.Parse(o.id)
	if err != nil || id == uuid.Nil {
		return o, errors.New("falta el identificador de la fusión, o no es un UUID")
	}
	o.id = id.String()
	if o.motivo == "" && !o.seco {
		return o, errors.New("falta --motivo: una fusión se cancela diciendo por qué")
	}
	return o, nil
}

func runCancelMerge(args []string) int {
	orden, err := leerCancelMerge(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, usoCancelMerge)
		return 2
	}
	dsn := os.Getenv("SYTUE_ID_DATABASE_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "falta SYTUE_ID_DATABASE_DSN")
		return 2
	}
	ctx := context.Background()
	pool, err := pg.Connect(ctx, pg.Config{DSN: dsn, MaxConns: 2})
	if err != nil {
		fmt.Fprintf(os.Stderr, "conexión: %v\n", err)
		return 1
	}
	defer pool.Close()
	return cancelarFusion(ctx, os.Stdout, os.Stderr, store.New(pool), dsn, orden)
}

// cancelarFusion lee la fusión y, salvo en seco, coge el cerrojo del trabajo de
// principio a fin: lo que se lee para decidir es lo que se escribe, y ningún
// ejecutor la reanuda a la vez.
func cancelarFusion(ctx context.Context, out, errOut io.Writer, st *store.Store, dsn string, orden ordenCancelMerge) int {
	// Una lectura barata antes de conectar con las diecisiete bases: un
	// identificador mal copiado no tiene por qué cerrojar nada.
	m, err := st.GetOrgMerge(ctx, orden.id)
	if err != nil {
		fmt.Fprintf(errOut, "no se encuentra la fusión %s: %v\n", orden.id, err)
		return 1
	}
	if orden.seco {
		source, target, err := slugsDeLaFusion(ctx, st, m)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return decidirCancelacion(ctx, out, errOut, pasosEnSeco{st: st, dsn: dsn, m: m, source: source, target: target}, m, source, target, orden)
	}
	owner, err := merge.AcquireOwnership(ctx, dsn, orden.id)
	if errors.Is(err, pg.ErrSessionLockBusy) {
		fmt.Fprintln(errOut, cerrojoOcupado(m))
		return 1
	}
	if err != nil {
		fmt.Fprintf(errOut, "no se ha podido coger el cerrojo de la fusión en todas las bases: %v\n", err)
		return 1
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if err := owner.Close(cleanup); err != nil {
			fmt.Fprintf(errOut, "aviso: al soltar el cerrojo: %v\n", err)
		}
	}()
	st = st.WithDatabase(owner.Identity())
	// Se vuelve a leer con el cerrojo cogido: antes podía estar en marcha.
	if m, err = st.GetOrgMerge(ctx, orden.id); err != nil {
		fmt.Fprintf(errOut, "no se ha podido leer la fusión: %v\n", err)
		return 1
	}
	source, target, err := slugsDeLaFusion(ctx, st, m)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return decidirCancelacion(ctx, out, errOut, pasosConCerrojo{st: st, owner: owner, m: m, source: source, target: target}, m, source, target, orden)
}

// cerrojoOcupado es lo que se dice cuando el cerrojo no se puede coger. Es UNO por
// base para todas las operaciones de organización (pg.OrganizationOperationLockGroup),
// no uno por fusión: lo puede tener esta fusión, si alguien la reanudó, u otra
// fusión o un renombrado de organizaciones que no tienen nada que ver. Decir «la
// está ejecutando una réplica» de una fusión detenida hacía creer que se había
// reanudado sola.
func cerrojoOcupado(m store.OrgMerge) string {
	quien := "otra operación de organización (otra fusión o un renombrado: comparten un cerrojo en cada base)"
	if m.Status == "pending" || m.Status == "running" {
		quien = fmt.Sprintf("esta misma fusión, que según la última lectura está %s, u otra operación de organización "+
			"(otra fusión o un renombrado: comparten un cerrojo en cada base)", m.Status)
	}
	return fmt.Sprintf("no se cancela ahora la fusión %s: el cerrojo de las operaciones de organización lo tiene %s. "+
		"No se ha cambiado nada; repite la orden cuando esa operación acabe", m.ID, quien)
}

// slugsDeLaFusion: la admisión va por slug, como en el ejecutor
// (RecoverableMergeIntentsPage).
func slugsDeLaFusion(ctx context.Context, st *store.Store, m store.OrgMerge) (source, target string, err error) {
	o, err := st.GetOrgByID(ctx, m.SourceOrgID)
	if err != nil {
		return "", "", fmt.Errorf("no se ha podido leer la organización de origen: %w", err)
	}
	d, err := st.GetOrgByID(ctx, m.TargetOrgID)
	if err != nil {
		return "", "", fmt.Errorf("no se ha podido leer la organización de destino: %w", err)
	}
	return o.Slug, d.Slug, nil
}

// pasosDeCancelar es lo que la cancelación lee y escribe fuera de sí misma, aparte
// para poder probar su orden sin bases: decidirCancelacion es la que decide.
type pasosDeCancelar interface {
	// identidadMovida: ¿se movió ya la identidad del origen al destino?
	identidadMovida(context.Context) (bool, error)
	// admisionCerrada: las bases donde este trabajo tiene cerrada la admisión.
	admisionCerrada(context.Context) ([]string, error)
	// cancelar deja la fusión en `aborted` con su motivo, auditado.
	cancelar(ctx context.Context, motivo string) (store.OrgMerge, error)
	// reabrir reabre la admisión que este trabajo dejó cerrada.
	reabrir(context.Context) error
}

// pasosConCerrojo: los de verdad, con el cerrojo del trabajo cogido en las
// diecisiete bases.
type pasosConCerrojo struct {
	st             *store.Store
	owner          *merge.Ownership
	m              store.OrgMerge
	source, target string
}

func (p pasosConCerrojo) identidadMovida(ctx context.Context) (bool, error) {
	return p.st.MergeIdentityOutcome(ctx, p.m.SourceOrgID, p.m.TargetOrgID)
}

func (p pasosConCerrojo) admisionCerrada(ctx context.Context) ([]string, error) {
	return merge.AdmisionCerradaPor(ctx, p.owner, p.source, p.target)
}

func (p pasosConCerrojo) cancelar(ctx context.Context, motivo string) (store.OrgMerge, error) {
	return p.st.CancelOwnedOrgMerge(ctx, p.m.ID, motivo)
}

func (p pasosConCerrojo) reabrir(ctx context.Context) error {
	return merge.ReabrirAdmision(ctx, p.owner, p.source, p.target)
}

// pasosEnSeco: solo leen, sin cerrojo. Escribir en seco es un fallo de programación,
// y se dice como tal en vez de hacerlo.
type pasosEnSeco struct {
	st             *store.Store
	dsn            string
	m              store.OrgMerge
	source, target string
}

var errEnSeco = errors.New("id cancel-merge: en seco no se escribe nada")

func (p pasosEnSeco) identidadMovida(ctx context.Context) (bool, error) {
	return p.st.MergeIdentityOutcome(ctx, p.m.SourceOrgID, p.m.TargetOrgID)
}

func (p pasosEnSeco) admisionCerrada(ctx context.Context) ([]string, error) {
	return merge.AdmisionCerradaSinCerrojo(ctx, p.dsn, p.m.ID, p.source, p.target)
}

func (pasosEnSeco) cancelar(context.Context, string) (store.OrgMerge, error) {
	return store.OrgMerge{}, errEnSeco
}

func (pasosEnSeco) reabrir(context.Context) error { return errEnSeco }

// decidirCancelacion es la secuencia entera, en este orden:
//
//  1. si la identidad ya se movió, o no se sabe, no se cancela;
//  2. merge.PuedeCancelarse decide con lo leído; si se niega, dice qué hacer;
//  3. se mira en qué bases sigue cerrada la admisión (en seco, aquí se acaba);
//  4. se escribe `aborted` con su motivo, ANTES de reabrir;
//  5. se reabre la admisión, y se vuelve a mirar que no quede cerrada en ninguna.
//
// Repetirla sobre una cancelada se salta el paso 4 y solo reabre.
func decidirCancelacion(
	ctx context.Context, out, errOut io.Writer, p pasosDeCancelar,
	m store.OrgMerge, source, target string, orden ordenCancelMerge,
) int {
	movida, err := p.identidadMovida(ctx)
	if err != nil {
		// En la duda no se cancela: sin saber si la identidad se movió, no se sabe
		// si la fusión está hecha.
		fmt.Fprintf(errOut, "no se ha podido saber si la identidad del origen ya se movió, así que no se cancela: %v\n", err)
		return 1
	}
	decision := merge.PuedeCancelarse(m.Status, m.Services, m.FirstMoveAt, movida)
	if no, ok := errors.AsType[*merge.NoCancelable](decision); ok {
		fmt.Fprintf(errOut, "no se cancela la fusión %s (%s → %s): %s\n", m.ID, source, target,
			strings.ReplaceAll(no.Motivo, "{id}", m.ID))
		return 1
	}
	cerradas, err := p.admisionCerrada(ctx)
	if err != nil {
		fmt.Fprintf(errOut, "no se ha podido leer la admisión en todas las bases; no se ha cambiado nada: %v\n", err)
		return 1
	}
	if orden.seco {
		escribirCancelacionEnSeco(out, m, source, target, decision, cerradas)
		return 0
	}
	if decision == nil {
		if m, err = p.cancelar(ctx, orden.motivo); err != nil {
			fmt.Fprintf(errOut, "no se ha podido cancelar; no se ha cambiado nada: %v\n", err)
			return 1
		}
	}
	// La admisión se reabre después de dejar escrita la cancelación: si una base no
	// contesta, la fusión ya es terminal y repetir la orden solo vuelve a reabrir.
	// Al revés, una fusión con la admisión reabierta y sin cancelar se podría
	// reanudar con alguien congelando una fuente a medias.
	if err := p.reabrir(ctx); err != nil {
		fmt.Fprintf(errOut, "la fusión %s queda cancelada, pero la admisión no se ha podido reabrir en todas las bases: %v\n"+
			"repetir `id cancel-merge %s --motivo …` vuelve a intentarlo, y no cambia nada más\n", m.ID, err, m.ID)
		return 1
	}
	if cerradas, err = p.admisionCerrada(ctx); err != nil || len(cerradas) > 0 {
		fmt.Fprintf(errOut, "la fusión %s queda cancelada, pero la admisión sigue cerrada en %s (%v): repite la orden\n",
			m.ID, strings.Join(cerradas, ", "), err)
		return 1
	}
	escribirCancelacion(out, m, source, target, errors.Is(decision, merge.ErrYaCancelada))
	return 0
}

// escribirCancelacionEnSeco dice lo que haría la orden, sin haber cambiado nada.
func escribirCancelacionEnSeco(w io.Writer, m store.OrgMerge, source, target string, decision error, cerradas []string) {
	admision := "abierta en todas las bases"
	if len(cerradas) > 0 {
		admision = "cerrada por esta fusión en " + strings.Join(cerradas, ", ")
	}
	if errors.Is(decision, merge.ErrYaCancelada) {
		fmt.Fprintf(w, "en seco: la fusión %s (%s → %s) ya estaba cancelada (%s); la admisión está %s, "+
			"y repetir la orden solo la reabriría. No se ha cambiado nada.\n", m.ID, source, target, m.CancelReason, admision)
		return
	}
	fmt.Fprintf(w, "en seco: la fusión %s (%s → %s) está detenida antes del punto sin vuelta y se puede cancelar "+
		"si nadie la reanuda antes; la admisión está %s. No se ha cambiado nada.\n", m.ID, source, target, admision)
}

// escribirCancelacion dice lo que ha hecho.
func escribirCancelacion(w io.Writer, m store.OrgMerge, source, target string, yaLoEstaba bool) {
	if yaLoEstaba {
		fmt.Fprintf(w, "la fusión %s (%s → %s) ya estaba cancelada (%s); la admisión vuelve a estar abierta en todas las bases.\n",
			m.ID, source, target, m.CancelReason)
		return
	}
	fmt.Fprintf(w, "cancelada la fusión %s (%s → %s): %s. La admisión de las dos vuelve a estar abierta y no se ha borrado nada.\n",
		m.ID, source, target, m.CancelReason)
}
