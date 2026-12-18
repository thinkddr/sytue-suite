// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// LO PRIVADO DE MAIL EN LA PURGA DEL TENANT Y EN LA SUPRESIÓN (H1, 2026-12-13).
//
// Mail retenía dos borrados ya decididos (ver merge/correo_privado.go): la purga de
// un tenant se quedaba retenida para siempre (PTP01) y una supresión RGPD se daba
// por terminada con el correo congelado, los envíos privados y la entrada privada
// de la persona en el servidor. Aquí se llaman las dos vías:
//
//   - en la purga del tenant, un contrato más, solo en la base de Mail
//     (contratoDeCorreoPrivado, que purgarEnServicio añade con contratosDeLaBase).
//     Si no puede borrar, la base no se da por vacía: la entrada privada solo la ve
//     su dueña y la purga terminaría dejándola atrás;
//   - en la supresión (borrarDatosPersonales con supresion), tenant a tenant, con
//     la cuenta bloqueada y decidiendo dentro (merge.DecidirPurgaDeCorreo). Si no se
//     puede, la supresión no se da por terminada y el barrido la reintenta, como lo
//     muerto que no se pudo borrar (lo_muerto_de_bajas.go).
//
// Con una retención legal activa no se borra nada (pg.ErrPrivateStorageLegalHold):
// en la purga del tenant la retiene entera, como siempre; en la supresión se dice en
// el log y se reintenta hasta que se libere. Tampoco con la admisión del tenant
// cerrada por una fusión o retirada (merge.ErrCorreoPrivadoAmbitoNoAbierto): la
// entrada privada solo se abre con su tenant abierto, y antes que borrar a medias no
// se borra nada; la purga del tenant lo anota y se queda retenida, y la supresión no
// se da por terminada. Lo que se cancela y se borra va al log y a la auditoría de la
// organización solo como recuento.

// baseDeCorreo es la de merge.Services que guarda el correo.
const baseDeCorreo = "mail"

// contratoDeCorreoPrivado es lo que la purga del tenant añade a contratosDePurga en
// la base `svc`: en la de Mail, el que borra lo privado de todo el tenant; en las
// demás, nada.
func contratoDeCorreoPrivado(svc, slug string, anotar func(merge.CorreoPrivadoEnPurga)) []func(context.Context, pgx.Tx) error {
	if svc != baseDeCorreo {
		return nil
	}
	return []func(context.Context, pgx.Tx) error{merge.ContratoPurgarCorreoPrivadoDelTenant(slug, anotar)}
}

// contratosDeLaBase son TODOS los contratos que purgarEnServicio pasa a
// pg.PurgarTenant en la base `svc`: los de contratosDePurga y, al final, el del
// correo privado. El de Mail va el último porque los anteriores no tocan nada suyo.
func contratosDeLaBase(svc, slug string, soltar bool, anotar func(merge.SueltaEnPurga), anotarMuerto func(merge.LoMuertoEnPurga), anotarCorreo func(merge.CorreoPrivadoEnPurga)) []func(context.Context, pgx.Tx) error {
	return append(contratosDePurga(svc, slug, soltar, anotar, anotarMuerto), contratoDeCorreoPrivado(svc, slug, anotarCorreo)...)
}

// anotarCorreoPrivadoEnPurga deja en el progreso lo que pasó con lo privado de Mail
// en un intento. Las filas solo cuentan si la purga confirmó; por qué no se pudo
// borrar se anota siempre, porque explica la retención que viene después (el PTP01
// del gancho de 0041 no dice por qué la purga del correo privado falló).
func anotarCorreoPrivadoEnPurga(e *store.ProgresoServicio, correo []merge.CorreoPrivadoEnPurga, confirmada bool) {
	var fallos []string
	for _, c := range correo {
		if c.Err != nil {
			fallos = append(fallos, motivoCorreoSinBorrar(c.Err))
			continue
		}
		if confirmada {
			e.CorreoPrivado += c.Resultado.Filas
			e.EnviosCancelados += c.Resultado.ColaCancelada
			e.EnviosPrivadosSinTerminar += c.Resultado.EnviosSinTerminar
		}
	}
	slices.Sort(fallos)
	e.CorreoPrivadoSinBorrar = strings.Join(slices.Compact(fallos), "; ")
}

// motivoCorreoSinBorrar dice en prosa por qué no se borró lo privado de Mail.
func motivoCorreoSinBorrar(err error) string {
	switch {
	case errors.Is(err, pg.ErrPrivateStorageLegalHold):
		return "una retención legal activa lo conserva"
	case errors.Is(err, merge.ErrCorreoPrivadoSinPurga):
		return "la base de Mail aún no tiene la purga del correo privado (mail 0047)"
	case errors.Is(err, merge.ErrCorreoPrivadoAmbitoNoAbierto):
		// Sin el tenant ni el estado: el motivo se anota una vez por causa, y la
		// causa es la misma en una fusión en curso que con el nombre retirado.
		return "la organización está en una fusión o su nombre está retirado: no se borra nada de lo privado de Mail hasta que la fusión termine o lo decida quien administra la plataforma"
	}
	return err.Error()
}

// correoDelIntento es lo que la purga del correo privado hizo en un intento: la
// diferencia del progreso antes y después.
func correoDelIntento(antes, despues store.ProgresoServicio) merge.CorreoPrivadoPurgado {
	return merge.CorreoPrivadoPurgado{
		Filas:             despues.CorreoPrivado - antes.CorreoPrivado,
		ColaCancelada:     despues.EnviosCancelados - antes.EnviosCancelados,
		EnviosSinTerminar: despues.EnviosPrivadosSinTerminar - antes.EnviosPrivadosSinTerminar,
	}
}

// registrarCorreoPrivado deja en el log y en la auditoría de la organización lo que
// hizo una purga del correo privado, SOLO con números: ni contenido, ni asuntos, ni
// direcciones. `objetivo` es la persona en una supresión y vacío en la purga del
// tenant.
func registrarCorreoPrivado(ctx context.Context, log *slog.Logger, auditar func(store.AuditEntry) error, orgID, objetivo, tenant, motivo string, r merge.CorreoPrivadoPurgado) {
	if log != nil {
		log.InfoContext(ctx, "correo privado de Mail purgado", "motivo", motivo, "tenant", tenant, "objetivo", objetivo,
			"filas", r.Filas, "envios_cancelados", r.ColaCancelada, "envios_privados_sin_terminar", r.EnviosSinTerminar,
			"cuentas_cerradas", r.CuentasCerradas, "objetos_encolados", r.ObjetosEncolados)
	}
	if auditar != nil {
		_ = auditar(store.AuditEntry{
			OrgID: orgID, Action: "org.private_mail.purged", Target: objetivo,
			Detail: map[string]any{
				"reason": motivo, "tenant": tenant, "rows": r.Filas,
				"cancelled_sends": r.ColaCancelada, "unfinished_private_sends": r.EnviosSinTerminar,
				// En una supresión: la cuenta que ya no recibe y los cuerpos cifrados
				// que el trabajador de Mail borrará del almacén.
				"closed_accounts": r.CuentasCerradas, "queued_objects": r.ObjetosEncolados,
			},
		})
	}
}

// auditarConElStore es registrarCorreoPrivado escribiendo en la auditoría de Sytue
// ID.
func (s *Server) auditarConElStore(ctx context.Context) func(store.AuditEntry) error {
	return func(e store.AuditEntry) error { return s.store.Audit(ctx, nil, e) }
}

// purgarCorreoPrivadoDeLaSupresion borra lo privado de Mail de `userID` en cada
// tenant donde lo tiene. Sin la base de Mail en este despliegue, nada. Devuelve lo
// que no se pudo, para que la supresión no se dé por terminada.
func (s *Server) purgarCorreoPrivadoDeLaSupresion(ctx context.Context, bases *basesAbiertas, userID string) error {
	db, hay, err := bases.base(ctx, baseDeCorreo)
	switch {
	case err != nil:
		return fmt.Errorf("correo privado de la supresión: %w", err)
	case !hay:
		return nil
	}
	tenants, err := merge.TenantsConCorreoPrivado(ctx, db, userID)
	if err != nil {
		return fmt.Errorf("correo privado de la supresión: %w", err)
	}
	var fallos []error
	for _, tenant := range tenants {
		if err := s.purgarCorreoPrivadoDeUnaSupresion(ctx, db, tenant, userID); err != nil {
			fallos = append(fallos, fmt.Errorf("correo privado de la supresión en %s: %w", tenant, err))
		}
	}
	return errors.Join(fallos...)
}

// purgarCorreoPrivadoDeUnaSupresion borra lo privado de Mail de UNA persona en UN
// tenant con su cuenta bloqueada, si merge.DecidirPurgaDeCorreo lo permite con lo
// que hay en ese momento, por la vía común de lo privado de una supresión.
func (s *Server) purgarCorreoPrivadoDeUnaSupresion(ctx context.Context, db pg.Database, tenant, userID string) error {
	return s.purgarLoPrivadoDeUnaSupresion(ctx, tenant, userID, purgaPrivadaDeUnaSupresion{
		que:     "el correo privado de Mail",
		decidir: merge.DecidirPurgaDeCorreo,
		purgar: func(motivo string) (func(orgID, motivo string), error) {
			r, err := merge.PurgarCorreoPrivado(ctx, db, tenant, userID, motivo)
			if err != nil || !r.Algo() {
				return nil, err
			}
			return func(orgID, motivo string) {
				registrarCorreoPrivado(ctx, s.log, s.auditarConElStore(ctx), orgID, userID, tenant, motivo, r)
			}, nil
		},
	})
}

// purgaPrivadaDeUnaSupresion es lo que cambia entre las purgas de lo privado de una
// persona suprimida (el correo de Mail y la entrada privada del Hub y de Calendar):
// qué se borra, con qué regla y cómo se registra. Lo demás —la cuenta bloqueada, el
// orden de los commits y qué se hace con una retención legal— es uno solo
// (purgarLoPrivadoDeUnaSupresion), para que una vía no cambie de regla sin la otra.
type purgaPrivadaDeUnaSupresion struct {
	// que nombra lo que se borra, en el aviso de la retención legal.
	que string
	// attrs son los campos de ese aviso además del tenant y la persona.
	attrs []any
	// decidir es la regla, con lo que hay de la cuenta en ese momento.
	decidir func(merge.QuienSeFue) (motivo string, ok bool)
	// purgar borra en la base del servicio, en su propia transacción, y devuelve con
	// qué registrar lo borrado (nil si no había nada).
	purgar func(motivo string) (registrar func(orgID, motivo string), err error)
}

// purgarLoPrivadoDeUnaSupresion borra lo privado de UNA persona en UN tenant con su
// cuenta bloqueada en una transacción de Sytue ID, si p.decidir lo permite con lo que
// hay en ese momento. Como la suelta, el borrado del servicio se confirma ANTES que
// esa transacción, con la cuenta aún bloqueada.
func (s *Server) purgarLoPrivadoDeUnaSupresion(ctx context.Context, tenant, userID string, p purgaPrivadaDeUnaSupresion) error {
	var registrar func(orgID, motivo string)
	var orgID, motivo string
	err := s.store.InTx(ctx, func(q pg.Querier) error {
		sit, err := s.store.SituacionDeDuena(ctx, q, tenant, userID, true)
		if err != nil {
			return err
		}
		m, ok := p.decidir(quienSeFue(sit))
		if !ok {
			return nil
		}
		orgID, motivo = sit.OrgID, m
		registrar, err = p.purgar(m)
		return err
	})
	switch {
	case errors.Is(err, pg.ErrPrivateStorageLegalHold):
		// La supresión se queda abierta (personal_data_erased_at sin marcar) hasta
		// que la retención se libere, y entonces este barrido borra y la cierra: es
		// lo que pidió el encargo de H1 («fallo o retención, no se da por
		// terminada»), y lo único que no deja lo privado en el servidor para
		// siempre una vez liberada, porque nada más vuelve a ello después. Lo
		// muerto de B2 hace lo contrario (audita y deja terminar, art. 17.3.e);
		// cuál de los dos vale para todas las vías lo decide el dueño.
		//
		// Sin auditoría: se repetiría en cada pasada del barrido mientras dure la
		// retención, que ya está en la auditoría del servicio desde que se creó.
		s.log.WarnContext(ctx, "supresión: una retención legal conserva "+p.que+"; no se da por terminada",
			append([]any{"tenant", tenant, "user_id", userID}, p.attrs...)...)
		return err
	case err != nil:
		return err
	case registrar != nil:
		registrar(orgID, motivo)
	}
	return nil
}

// soloPorRetencionLegal dice si TODO lo que falló fue una retención legal: entonces
// no es un fallo que haya que arreglar, es la ley exceptuando lo que hay que
// conservar, y va al log como aviso y no como error.
func soloPorRetencionLegal(err error) bool {
	if err == nil {
		return false
	}
	var varios interface{ Unwrap() []error }
	if errors.As(err, &varios) {
		hijos := varios.Unwrap()
		for _, h := range hijos {
			if !soloPorRetencionLegal(h) {
				return false
			}
		}
		return len(hijos) > 0
	}
	return errors.Is(err, pg.ErrPrivateStorageLegalHold)
}
