// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"sync"

	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// LO QUE UNA RETENCIÓN LEGAL CONSERVA SE ANOTA UNA VEZ (2026-12-13).
//
// La suelta de una supresión (soltarFuenteDeBaja) y la purga de lo muerto
// (purgarLoMuertoDeBaja) se detienen ante una retención legal y lo dicen en el log
// y en la auditoría de la organización. Pero se vuelven a intentar, y está bien que
// así sea, porque es lo que ve que la retención se ha levantado: el barrido de D6
// encuentra la fuente congelada de una persona suprimida cada diez minutos
// mientras dure la retención, y BarrerCuentasBorradas repite la supresión mientras
// espera a Rooms. Una retención de un litigio dura meses, y eran 144 filas iguales
// al día por persona, producto y organización en la auditoría que lee quien
// administra (y que exporta el sink), más un WARN por cada una.
//
// Se anota solo la primera vez que este proceso ve cada retención, y se olvida
// cuando la suelta o la purga se hacen, para que una retención posterior vuelva a
// anotarse. El recuento de cada pasada la sigue contando («legal_hold»), en una
// sola línea.
//
// En memoria y no en la base: preguntar a audit_log por persona y producto en cada
// pasada recorrería el registro entero de la organización (solo tiene índices por
// organización y fecha). Lo que cuesta es una fila más por réplica tras cada
// reinicio.

// claveRetencion es una anotación: la acción de auditoría y de quién, dónde.
type claveRetencion struct {
	accion, producto, tenant, owner string
}

const (
	// accionSueltaRetenida: una retención conserva la fuente congelada de una
	// persona suprimida (soltarFuenteDeBaja).
	accionSueltaRetenida = "org.retained_source.release_held"
	// accionPurgaRetenida: una retención conserva lo muerto de quien no vuelve
	// (purgarLoMuertoDeBaja).
	accionPurgaRetenida = "org.retained_source.dead_purge_held"
)

// retencionesAnotadas son las claves ya anotadas por este proceso.
type retencionesAnotadas struct {
	mu     sync.Mutex
	vistas map[claveRetencion]bool
}

// nueva anota `k` y dice si es la primera vez.
func (r *retencionesAnotadas) nueva(k claveRetencion) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.vistas[k] {
		return false
	}
	if r.vistas == nil {
		r.vistas = map[claveRetencion]bool{}
	}
	r.vistas[k] = true
	return true
}

// olvidar quita `k`: lo que retenía ya se soltó o se borró, o no se pudo anotar.
func (r *retencionesAnotadas) olvidar(k claveRetencion) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.vistas, k)
}

// anotarRetencion dice en el log (`mensaje`) y en la auditoría de `orgID` que una
// retención legal conserva lo de k.owner, si este proceso no lo ha dicho ya. Si la
// auditoría falla, lo olvida, para que la pasada siguiente lo vuelva a intentar.
func (s *Server) anotarRetencion(ctx context.Context, k claveRetencion, orgID, motivo, mensaje string) {
	if !s.retenciones.nueva(k) {
		return
	}
	s.log.WarnContext(ctx, mensaje, "producto", k.producto, "tenant", k.tenant, "motivo", motivo)
	if err := s.store.Audit(ctx, nil, store.AuditEntry{
		OrgID: orgID, Action: k.accion, Target: k.owner,
		Detail: map[string]any{"product": k.producto, "reason": motivo, "tenant": k.tenant},
	}); err != nil {
		s.retenciones.olvidar(k)
	}
}
