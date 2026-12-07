// SPDX-License-Identifier: Apache-2.0
package sesion

import (
	"context"
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
)

// AutorizacionSalida captures the account displayed when a native action opens.
// No credential read, token renewal or network request runs on the UI thread.
// A zero value cannot close a session or discard work.
type AutorizacionSalida struct {
	suite      *Suite
	witness    auth.TestigoTrabajo
	action     auth.ActionIdentity
	generation string
	private    bool
}

func (s *Suite) AutorizarSalida() (AutorizacionSalida, error) {
	if s == nil || s.Sesion == nil || s.almacen == nil {
		return AutorizacionSalida{}, auth.ErrTrabajoSesion
	}
	action := s.Sesion.SnapshotActionIdentity()
	access, err := ajustes.LeerAccesoSesion(s.almacen.Identificador())
	if err != nil {
		return AutorizacionSalida{}, err
	}
	private := access.Activo && ajustes.TrabajoSesionCompartidoDisponible()
	if private {
		// El testigo es la sesión (identidad y revisión), no su pausa: capturado en una,
		// tiene que seguir siendo el mismo con el que se registraron los trabajos de esta
		// sesión, o el cierre no los vaciaría ni los cerraría (trabajosDe).
		access.Suspendido = false
	}
	captured := AutorizacionSalida{suite: s, witness: auth.TestigoTrabajo{Almacen: s.almacen.Identificador(), Acceso: access}, action: action, generation: ajustes.Leer().Sesion, private: private}
	if err := captured.Vigente(); err != nil {
		return AutorizacionSalida{}, err
	}
	return captured, nil
}

func (a AutorizacionSalida) Vigente() error {
	if a.suite == nil {
		return auth.ErrTrabajoSesion
	}
	current := a.suite.Sesion.SnapshotActionIdentity()
	if a.private {
		if current.Identity.IdentidadSesion() != a.witness.Acceso.Identidad {
			return auth.ErrTrabajoSesion
		}
		// La pausa no impide salir: es la de un cierre, y si ese cierre murió a medias
		// (o la pausa no se pudo deshacer), con Validar Salir fallaba siempre y su
		// Reintentar volvía a fallar. Este cierre la termina o, si no sale, su abort la
		// levanta. Lo demás se exige igual: la misma persona, la misma sesión activa.
		return a.witness.ValidarCierre()
	}
	access, err := ajustes.LeerAccesoSesion(a.witness.Almacen)
	if err != nil || access != a.witness.Acceso || ajustes.Leer().Sesion != a.generation {
		return errors.Join(auth.ErrTrabajoSesion, err)
	}
	// A failed legacy persistence intentionally clears RAM. The same retained
	// credential can be retried, while a later interactive adoption is rejected.
	if current.Identity.Subject != "" && current != a.action {
		return auth.ErrTrabajoSesion
	}
	return nil
}

func (a AutorizacionSalida) Cerrar(ctx context.Context, discard bool) error {
	if err := a.Vigente(); err != nil {
		return err
	}
	if a.private {
		return a.suite.salirProtegidoConTestigo(ctx, discard, a.witness)
	}
	return a.suite.salirLegadoAutorizado(ctx, discard, a.action.Identity, a.Vigente)
}

func (a AutorizacionSalida) sesionVinculada(ctx context.Context) (api.Session, error) {
	if err := a.Vigente(); err != nil {
		return nil, err
	}
	if a.private {
		// Salir pasa por la pausa de un cierre (ValidarCierre), pero el envío no: va
		// enlazado a la sesión privada, que la rechaza. Si esa pausa es la de un cierre
		// que murió a medias y la persona viene de una app de la API (Notes en
		// `legacy`, Calendar, el Hub), nadie ha capturado testigo desde entonces para
		// levantarla, y «Subir» no enviaba nada: solo «Descartar» hacía algo, y borraba
		// notas que el servidor aceptaba. Se levanta aquí como al capturar el testigo
		// (auth.AlmacenSesion.TestigoTrabajo): la de un cierre vivo se queda, y entonces
		// no se sube mientras ese cierre vacía el trabajo. Si no se puede levantar, lo
		// dice SesionVinculadaPrivada, que valida la pausa de todos modos.
		_, _ = ajustes.LevantarPausaHuerfana(ctx, a.witness.Almacen, a.witness.Acceso)
		return a.suite.SesionVinculadaPrivada(ctx, a.witness)
	}
	bound := a.suite.autorizacionDriveSistema(a.action.Identity)
	current := bound.vigente
	bound.vigente = func(job context.Context) bool { return ctx.Err() == nil && a.Vigente() == nil && current(job) }
	return bound, nil
}
