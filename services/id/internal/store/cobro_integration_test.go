// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// El cobro con Mollie contra PostgreSQL real: lo que el webhook lee del primer
// pago. Sin estas pruebas, el JOIN de SubscriptionForPayment pedía columnas sin
// alias que las dos tablas tienen (org_id, status, currency, created_at…) y
// PostgreSQL contestaba «ambiguous»: el primer pago nunca activaba nada, y nadie
// lo veía porque el cobro sigue en «próximamente».
package store_test

import (
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/commerce"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

func TestElWebhookLeeElContratoDelPrimerPago(t *testing.T) {
	t.Parallel()
	st, ctx := newStore(t)
	org, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	// Un centro educativo compra 4 plazas del Pro: 4 × 250.
	if err := st.RegisterSubscriptionCheckout(ctx, org.ID, "cst_acme01", "tr_primero01", 4, 1000, commerce.PlanPro); err != nil {
		t.Fatalf("RegisterSubscriptionCheckout: %v", err)
	}
	sub, importe, estado, err := st.SubscriptionForPayment(ctx, "tr_primero01")
	if err != nil {
		t.Fatalf("SubscriptionForPayment: %v", err)
	}
	if sub.OrgID != org.ID || sub.ProviderCustomerID != "cst_acme01" || sub.Seats != 4 ||
		sub.UnitPriceCents != 250 || sub.Plan != commerce.PlanPro || sub.Currency != domain.SuiteCurrency {
		t.Fatalf("el contrato leído no es el del checkout: %+v", sub)
	}
	if importe != 1000 || estado != "pending" {
		t.Fatalf("el pago leído no es el del checkout: importe %d, estado %q", importe, estado)
	}
}
