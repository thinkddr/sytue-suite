// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/commerce"
)

// SuiteSeatPriceCents es el precio contractual de Sytue One: 6 EUR por usuario
// y mes. Es una constante deliberada: ni el navegador ni una variable de entorno
// pueden rebajarlo por error.
const (
	SuiteSeatPriceCents = commerce.ProSeatPriceCents
	SuiteCurrency       = commerce.SytueOneCurrency
)

type SubscriptionStatus string

const (
	SubscriptionPending  SubscriptionStatus = "pending"
	SubscriptionActive   SubscriptionStatus = "active"
	SubscriptionPastDue  SubscriptionStatus = "past_due"
	SubscriptionCanceled SubscriptionStatus = "canceled"
)

// OrgSubscription es el derecho de acceso central de una organización. Los IDs
// del proveedor son referencias opacas; el estado solo cambia tras consultar de
// nuevo la API autenticada de Mollie.
type OrgSubscription struct {
	OrgID                  string
	ProviderCustomerID     string
	ProviderSubscriptionID string
	Status                 SubscriptionStatus
	// Plan es el contrato (commerce.Plan): estándar o pro, por usuario, y en una
	// cuenta personal también el gratuito. Vacío se lee como estándar, que es lo
	// que eran todas las suscripciones antes de existir los planes.
	Plan commerce.Plan
	// Personal indica que la organización es una cuenta personal (organizations.kind):
	// nunca pierde el derecho de uso y, sin pagar, vuelve al plan gratuito.
	Personal bool
	// Education indica una institución educativa (organizations.education): el
	// checkout le cobra el Pro con descuento. Marcarla con un contrato vivo le
	// baja el precio (RebajaEducativa); desmarcarla no se lo sube (Paid).
	Education      bool
	Seats          int
	UnitPriceCents int
	Currency       string
	PaidUntil      time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	// PrecioAnteriorCents es el precio por usuario que tenía el contrato antes de
	// su última rebaja, y PrecioRebajadoEn, cuándo se rebajó (mig 0131). Una
	// mensualidad que Mollie creó antes sale con el precio de antes y hay que
	// seguir aceptándola (CobraLoFirmado).
	PrecioAnteriorCents int
	PrecioRebajadoEn    time.Time
}

// Entitled decide si una organización puede usar la suite.
//
// `grantedSeats` son las plazas CONCEDIDAS vigentes (mig 0031): gestos
// comerciales, pruebas, migraciones y las plazas de los empleados de Sytue. La
// migración ya definía que «el aforo efectivo es `seats + Σ(concesiones
// vigentes)`», pero esta función solo miraba `Seats` y exigía suscripción
// pagada, así que las concesiones no daban acceso a nada: existía la tabla,
// existía la API de plataforma para conceder, y el login seguía dejando la
// sesión SIN organización. Es lo que tenía a la propia Sytue fuera de su suite.
//
// Dos caminos al derecho de uso, y el orden importa:
//
//  1. Las concesiones vigentes cubren a toda la plantilla activa ⇒ derecho, sin
//     mirar el pago. Es el caso de un empleado y el de una prueba: se concedió a
//     propósito, con motivo y con caducidad, y exigirle además una suscripción
//     pagada haría la concesión inútil.
//  2. Si no llegan, hace falta la suscripción pagada y vigente, y el aforo
//     COMBINADO tiene que cubrir a la plantilla. Así una organización que compra
//     20 plazas y recibe 5 de regalo puede tener 25 personas, que es justo para
//     lo que se pensó sumarlas.
//
// El precio y la moneda se siguen comprobando en el camino de pago: son la
// defensa contra una suscripción manipulada, y una concesión no las necesita
// porque no factura nada.
func (s OrgSubscription) Entitled(now time.Time, activeMembers, grantedSeats int) bool {
	// Una cuenta personal NUNCA se queda fuera: la gratuita no paga, y la de pago
	// que deja de pagar vuelve a ser gratuita —lo que cambia es la cuota, que sale
	// de Paid(), no la puerta—. Cerrarle la sesión a alguien por un recibo
	// devuelto sería cerrarle su propio correo y sus propios ficheros.
	if s.Personal {
		return true
	}
	if activeMembers <= 0 {
		activeMembers = 1 // una organización sin miembros activos no deja de necesitar aforo
	}
	if grantedSeats < 0 {
		grantedSeats = 0
	}
	if grantedSeats >= activeMembers {
		return true
	}
	if s.Seats+grantedSeats < activeMembers || s.Seats <= 0 {
		return false
	}
	return s.Paid(now)
}

// EffectivePlan es el plan que rige AHORA: el contratado si está pagado, y el
// gratuito si es una cuenta personal y el pago no está al día. Para una
// organización devuelve siempre el contratado, porque ahí la falta de pago
// cierra la puerta (Entitled) en vez de rebajar la cuota.
func (s OrgSubscription) EffectivePlan(now time.Time) commerce.Plan {
	switch {
	case s.Personal && !s.Paid(now):
		return commerce.PlanPersonalFree
	default:
		return s.contratado()
	}
}

// Paid indica si el contrato está cobrado y vigente. El precio se comprueba
// contra los que pudo firmar ese plan (commerce.Plan.PrecioDeContrato): es la
// defensa contra una suscripción manipulada. Un plan gratuito nunca está «pagado».
//
// NO se compara con la tarifa de hoy ni con la marca educativa de hoy: el precio
// se fija al contratar, y subir una tarifa o marcar a la organización como
// educativa no puede dejar fuera a quien ya está pagando lo que firmó. Así se
// cerraba el acceso antes, en cuanto la plataforma cambiaba cualquiera de las dos.
func (s OrgSubscription) Paid(now time.Time) bool {
	return s.Status == SubscriptionActive && s.Currency == SuiteCurrency &&
		s.PrecioContratadoValido() && s.PaidUntil.After(now)
}

// PrecioContratadoValido dice si el precio por usuario del contrato es uno que
// pudo firmar su plan (commerce.Plan.PrecioDeContrato).
func (s OrgSubscription) PrecioContratadoValido() bool {
	return s.contratado().PrecioDeContrato(s.UnitPriceCents)
}

// ImporteContratado es lo que el contrato cobra cada mes: sus asientos por el
// precio por usuario que se firmó.
func (s OrgSubscription) ImporteContratado() int { return s.Seats * s.UnitPriceCents }

// Vivo dice si el contrato tiene una suscripción recurrente cobrando en Mollie:
// a ese el precio se le cambia allí, sin esperar a que vuelva a contratar. Uno
// pendiente de su primer pago no: ese pago ya se pidió con su importe, y el
// webhook lo compara con el contrato.
func (s OrgSubscription) Vivo() bool {
	return s.Status == SubscriptionActive && s.ProviderCustomerID != "" && s.ProviderSubscriptionID != ""
}

// RebajaEducativa es el precio por usuario al que baja un contrato vivo cuando
// la organización pasa a ser educativa, y si baja: solo si su plan tiene
// descuento (Enterprise no) y lo firmado es más caro. Desmarcarla no sube nada,
// porque lo único que puede subirle el precio a un contrato vivo es la
// revalorización comprometida (docs/business.md, ADR 0038).
func (s OrgSubscription) RebajaEducativa() (int, bool) {
	plan := s.contratado()
	nuevo := plan.UnitPriceCents(true)
	return nuevo, s.Vivo() && s.Currency == SuiteCurrency && s.PrecioContratadoValido() &&
		nuevo < s.UnitPriceCents && plan.PrecioDeContrato(nuevo)
}

// CobraLoFirmado dice si un cobro de `importe` que Mollie creó en `creado`
// cobra lo que pedía el contrato en ese momento: los asientos por el precio de
// hoy o, si se creó antes de la última rebaja, por el de antes. Un adeudo SEPA
// tarda días en cobrarse; sin esto, la mensualidad ya en curso de un centro que
// pasa a ser educativo se rechazaba y le cerraba la puerta. Una fecha
// desconocida no cuenta como anterior.
func (s OrgSubscription) CobraLoFirmado(importe int, creado time.Time) bool {
	if !s.PrecioContratadoValido() {
		return false
	}
	if importe == s.ImporteContratado() {
		return true
	}
	return s.PrecioAnteriorCents > 0 && !creado.IsZero() && creado.Before(s.PrecioRebajadoEn) &&
		s.contratado().PrecioDeContrato(s.PrecioAnteriorCents) && importe == s.Seats*s.PrecioAnteriorCents
}

// contratado es el plan contratado, leyendo el vacío —las suscripciones
// anteriores a los planes— como estándar.
func (s OrgSubscription) contratado() commerce.Plan {
	if s.Plan == "" {
		return commerce.PlanPro
	}
	return s.Plan
}

// StorageBytes es la cuota de almacenamiento que concede el plan vigente: por
// usuario en una cuenta personal y, en una organización, el pool de todos sus
// asientos. 0 si el plan no dice nada (la fija entonces el servicio).
func (s OrgSubscription) StorageBytes(now time.Time) int64 {
	return s.EffectivePlan(now).StorageBytes() * int64(s.asientos())
}

// MailboxBytes es la cuota del buzón POR USUARIO del plan vigente.
func (s OrgSubscription) MailboxBytes(now time.Time) int64 {
	return s.EffectivePlan(now).MailboxBytes()
}

// asientos es por cuántos usuarios se multiplica el pool: uno en una cuenta
// personal y, en una organización, los contratados (nunca menos de uno).
func (s OrgSubscription) asientos() int {
	if s.Personal || s.Seats < 1 {
		return 1
	}
	return s.Seats
}
