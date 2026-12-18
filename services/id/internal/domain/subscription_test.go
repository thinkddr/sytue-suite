// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/commerce"
)

// Una cuenta personal nunca se queda fuera, y sin pagar vuelve al plan gratuito:
// lo que cambia es la cuota, no la puerta.
func TestPersonalNuncaSeQuedaFuera(t *testing.T) {
	ahora := time.Now()
	gratis := OrgSubscription{Personal: true, Plan: commerce.PlanPersonalFree, Status: SubscriptionPending, Seats: 1}
	if !gratis.Entitled(ahora, 1, 0) || gratis.EffectivePlan(ahora) != commerce.PlanPersonalFree {
		t.Fatal("la gratuita entra sin pagar")
	}
	if gratis.StorageBytes(ahora) != commerce.PersonalFreeStorageBytes || gratis.MailboxBytes(ahora) != commerce.PersonalFreeMailboxBytes {
		t.Fatalf("cuotas de la gratuita: %d %d", gratis.StorageBytes(ahora), gratis.MailboxBytes(ahora))
	}
	pro := OrgSubscription{
		Personal: true, Plan: commerce.PlanEnterprise, Status: SubscriptionActive, Seats: 1,
		UnitPriceCents: commerce.EnterpriseSeatPriceCents, Currency: SuiteCurrency, PaidUntil: ahora.Add(24 * time.Hour),
	}
	if !pro.Paid(ahora) || pro.EffectivePlan(ahora) != commerce.PlanEnterprise || pro.StorageBytes(ahora) != commerce.EnterpriseStorageBytes {
		t.Fatalf("pro pagado: %+v", pro)
	}
	pro.PaidUntil = ahora.Add(-time.Hour)
	if pro.Paid(ahora) || pro.EffectivePlan(ahora) != commerce.PlanPersonalFree || !pro.Entitled(ahora, 1, 0) {
		t.Fatalf("pro caducado vuelve a gratuito y sigue entrando: %+v", pro)
	}
	// Una institución educativa paga el Pro a mitad, y ese es el precio que se comprueba.
	edu := OrgSubscription{
		Education: true, Plan: commerce.PlanPro, Status: SubscriptionActive, Seats: 30,
		UnitPriceCents: commerce.PlanPro.UnitPriceCents(true), Currency: SuiteCurrency, PaidUntil: ahora.Add(time.Hour),
	}
	if !edu.Paid(ahora) || edu.UnitPriceCents != 250 {
		t.Fatalf("educativa: %+v", edu)
	}
	// Marcar o desmarcar a la organización como educativa no toca un contrato vivo:
	// sigue pagando lo que firmó, y sigue dentro.
	edu.Education = false
	if !edu.Paid(ahora) {
		t.Fatal("desmarcar a una educativa con el contrato vivo le cerraba el acceso")
	}
	edu.Education, edu.UnitPriceCents = true, commerce.ProSeatPriceCents
	if !edu.Paid(ahora) {
		t.Fatal("marcar como educativa a quien firmó a precio completo le cerraba el acceso")
	}
	// Un precio manipulado no es un pago.
	pro.PaidUntil = ahora.Add(time.Hour)
	pro.UnitPriceCents = 1
	if pro.Paid(ahora) {
		t.Fatal("el precio se comprueba contra el del plan")
	}
	// Ni el de otro plan: un Enterprise a precio de Pro daría 1 TB a 5 EUR.
	pro.UnitPriceCents = commerce.ProSeatPriceCents
	if pro.Paid(ahora) {
		t.Fatal("un Enterprise a precio de Pro no es su contrato")
	}
}

// Una tarifa que cambia no toca los contratos vivos: Enterprise subió de 20 a 25 EUR
// el 2026-09-22, y quien lo firmó a 20 sigue dentro pagando 20.
func TestUnContratoVivoConservaSuPrecio(t *testing.T) {
	ahora := time.Now()
	firmado := OrgSubscription{
		Plan: commerce.PlanEnterprise, Status: SubscriptionActive, Seats: 10,
		UnitPriceCents: 2000, Currency: SuiteCurrency, PaidUntil: ahora.Add(time.Hour),
	}
	if !firmado.Paid(ahora) || !firmado.Entitled(ahora, 10, 0) {
		t.Fatalf("el Enterprise firmado a 20 EUR se quedaba fuera al subir la tarifa: %+v", firmado)
	}
	if firmado.ImporteContratado() != 20000 {
		t.Fatalf("importe contratado = %d, quiero 10 × 2000", firmado.ImporteContratado())
	}
}

// Marcar como educativa a una organización con un contrato vivo le baja el Pro a
// mitad desde su próxima mensualidad; Enterprise no tiene descuento, uno que aún
// no ha pagado se queda como está, y lo que ya va a mitad no baja más.
func TestLaRebajaEducativaSoloBajaUnProVivo(t *testing.T) {
	vivo := OrgSubscription{
		Plan: commerce.PlanPro, Status: SubscriptionActive, Seats: 4, UnitPriceCents: commerce.ProSeatPriceCents,
		Currency: SuiteCurrency, ProviderCustomerID: "cst_colegio01", ProviderSubscriptionID: "sub_colegio01",
	}
	if precio, baja := vivo.RebajaEducativa(); !baja || precio != 250 {
		t.Fatalf("un Pro vivo a 5 EUR baja a 2,50: %d %v", precio, baja)
	}
	pendiente := vivo
	pendiente.Status, pendiente.ProviderSubscriptionID = SubscriptionPending, ""
	enterprise := vivo
	enterprise.Plan, enterprise.UnitPriceCents = commerce.PlanEnterprise, 2000
	yaRebajado := vivo
	yaRebajado.UnitPriceCents = 250
	for nombre, s := range map[string]OrgSubscription{
		"pendiente de su primer pago": pendiente, "Enterprise": enterprise, "ya a mitad": yaRebajado,
	} {
		if _, baja := s.RebajaEducativa(); baja {
			t.Errorf("%s: no se rebaja", nombre)
		}
	}
}

// Tras la rebaja, la mensualidad que Mollie creó antes (un adeudo SEPA tarda días)
// cobra el precio de antes y se acepta; una creada después, solo el de ahora.
func TestCobraLoFirmadoJuzgaPorCuandoSeCreo(t *testing.T) {
	rebaja := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	s := OrgSubscription{
		Plan: commerce.PlanPro, Status: SubscriptionActive, Seats: 4, UnitPriceCents: 250, Currency: SuiteCurrency,
		PrecioAnteriorCents: commerce.ProSeatPriceCents, PrecioRebajadoEn: rebaja,
	}
	antes, despues := rebaja.Add(-48*time.Hour), rebaja.Add(time.Hour)
	if !s.CobraLoFirmado(1000, despues) || !s.CobraLoFirmado(1000, antes) {
		t.Fatal("el precio de ahora siempre vale")
	}
	if !s.CobraLoFirmado(2000, antes) {
		t.Fatal("la mensualidad creada antes de la rebaja se rechazaba")
	}
	if s.CobraLoFirmado(2000, despues) || s.CobraLoFirmado(2000, time.Time{}) {
		t.Fatal("el precio de antes no vale para lo creado después, ni sin fecha")
	}
	if s.CobraLoFirmado(3000, antes) {
		t.Fatal("un importe que el contrato nunca tuvo no vale")
	}
	// Sin rebaja, el de antes no existe.
	s.PrecioAnteriorCents, s.PrecioRebajadoEn = 0, time.Time{}
	if s.CobraLoFirmado(2000, antes) {
		t.Fatal("sin rebaja solo vale el precio de ahora")
	}
}

// Una organización paga por usuario y su pool es la suma de los asientos.
func TestOrganizacionPagaPorAsientos(t *testing.T) {
	ahora := time.Now()
	org := OrgSubscription{
		Plan: commerce.PlanPro, Status: SubscriptionActive, Seats: 20,
		UnitPriceCents: commerce.ProSeatPriceCents, Currency: SuiteCurrency, PaidUntil: ahora.Add(time.Hour),
	}
	if !org.Entitled(ahora, 20, 0) || org.Entitled(ahora, 21, 0) {
		t.Fatal("los asientos tienen que cubrir a la plantilla")
	}
	if org.StorageBytes(ahora) != 20*commerce.ProStorageBytes || org.MailboxBytes(ahora) != commerce.ProMailboxBytes {
		t.Fatalf("pool: %d buzón: %d", org.StorageBytes(ahora), org.MailboxBytes(ahora))
	}
	org.PaidUntil = ahora.Add(-time.Hour)
	if org.Entitled(ahora, 20, 0) {
		t.Fatal("una organización sin pagar se queda fuera; no baja a gratuito")
	}
	if org.EffectivePlan(ahora) != commerce.PlanPro {
		t.Fatal("el plan contratado no cambia por no pagar")
	}
	// Las concesiones dan acceso sin pago.
	if !org.Entitled(ahora, 20, 20) {
		t.Fatal("20 plazas concedidas cubren a 20 personas")
	}
	// Sin plan (suscripciones anteriores a los planes) se lee como estándar.
	vieja := OrgSubscription{
		Status: SubscriptionActive, Seats: 3, UnitPriceCents: commerce.ProSeatPriceCents,
		Currency: SuiteCurrency, PaidUntil: ahora.Add(time.Hour),
	}
	if vieja.EffectivePlan(ahora) != commerce.PlanPro || !vieja.Entitled(ahora, 3, 0) {
		t.Fatalf("sin plan = estándar: %+v", vieja)
	}
}

func TestPersonalSlugEsEstableYValido(t *testing.T) {
	a, b := PersonalSlug("Carla@Ejemplo.com"), PersonalSlug("carla@ejemplo.com")
	if a != b || len(a) != len(PersonalSlugPrefix)+16 || !SlugAllowedForOrg("acme") || SlugAllowedForOrg(a) {
		t.Fatalf("slug personal: %q %q", a, b)
	}
}
