// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package commerce

import "testing"

// Los precios y las cuotas son el contrato: si cambian sin querer, se cobra o se
// concede lo que no es. Este test los clava a los números publicados el
// 2026-09-13 (ADR 0038) para que cambiarlos sea un acto consciente.
func TestPlanes(t *testing.T) {
	casos := []struct {
		plan    Plan
		precio  int
		almacen int64
		buzon   int64
	}{
		{PlanPersonalFree, 0, 5 << 30, 1 << 30},
		{PlanPro, 500, 200 << 30, 10 << 30},
		{PlanEnterprise, 2500, 1 << 40, 25 << 30},
	}
	for _, c := range casos {
		if !ValidPlan(c.plan) {
			t.Fatalf("%s: no es válido", c.plan)
		}
		if c.plan.PriceCents() != c.precio || c.plan.StorageBytes() != c.almacen || c.plan.MailboxBytes() != c.buzon {
			t.Fatalf("%s: precio=%d almacén=%d buzón=%d", c.plan, c.plan.PriceCents(), c.plan.StorageBytes(), c.plan.MailboxBytes())
		}
	}
	if ValidPlan("suite_one") || Plan("suite_one").PriceCents() != 0 {
		t.Fatal("un plan desconocido no es válido y no cuesta nada")
	}
	if !PlanPersonalFree.Free() || PlanPro.Free() {
		t.Fatal("solo el personal gratuito es gratis")
	}
	// El descuento educativo es solo del Pro, y la pasarela lo reconoce.
	if PlanPro.UnitPriceCents(true) != 250 || PlanEnterprise.UnitPriceCents(true) != 2500 {
		t.Fatalf("descuento educativo: pro=%d enterprise=%d", PlanPro.UnitPriceCents(true), PlanEnterprise.UnitPriceCents(true))
	}
	if !ValidSeatPriceCents(250) || !ValidSeatPriceCents(500) || !ValidSeatPriceCents(2500) || ValidSeatPriceCents(600) {
		t.Fatal("los precios válidos son 250, 500 y 2500")
	}
}

// Un contrato vivo se comprueba contra lo que se firmó: la tarifa de hoy, con o sin
// descuento educativo, o una anterior del MISMO plan. Si se comprobara contra la
// tarifa de hoy, subir Enterprise de 20 a 25 EUR (o marcar a una organización como
// educativa) dejaría sin acceso a quien ya paga.
func TestPrecioDeContrato(t *testing.T) {
	validos := []struct {
		plan  Plan
		cents int
	}{
		{PlanPro, 500},
		{PlanPro, 250},
		{PlanEnterprise, 2500},
		{PlanEnterprise, 2000}, // la tarifa de Enterprise hasta el 2026-09-22
	}
	for _, c := range validos {
		if !c.plan.PrecioDeContrato(c.cents) || !ValidSeatPriceCents(c.cents) {
			t.Errorf("%s a %d céntimos es un contrato que pudo firmarse", c.plan, c.cents)
		}
	}
	invalidos := []struct {
		plan  Plan
		cents int
	}{
		{PlanEnterprise, 500}, {PlanEnterprise, 250}, // Enterprise a precio de Pro
		{PlanPro, 2500}, {PlanPro, 2000}, // y al revés
		{PlanPro, 600}, {PlanPro, 1}, {PlanPro, 0}, {PlanPersonalFree, 0}, {Plan("suite_one"), 500},
	}
	for _, c := range invalidos {
		if c.plan.PrecioDeContrato(c.cents) {
			t.Errorf("%s a %d céntimos no lo ha firmado nadie", c.plan, c.cents)
		}
	}
}
