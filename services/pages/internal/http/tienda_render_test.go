// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pageshttp

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/pages/internal/domain"
)

// Lo publicado lo ve cualquiera: salen los productos visibles y nada de las existencias salvo
// si se puede comprar. Hasta ahora `store` era siempre nulo y la rejilla se publicaba vacía.
func TestElCatalogoPublicadoSoloLlevaLoVisible(t *testing.T) {
	siete, cero, antes := 7, 0, 1500
	barata, agotada, foto := uuid.New(), uuid.New(), uuid.New()
	productos := []domain.Product{
		{ID: uuid.New(), Name: map[string]string{"es": "Escondido"}, Active: false},
		{
			ID: uuid.New(), Name: map[string]string{"es": "Taza"}, Active: true, Images: []uuid.UUID{foto},
			Variants: []domain.Variant{
				{ID: barata, SKU: "T-1", PriceCents: 900, CompareAtCents: &antes, Stock: &siete, Reserved: 2},
				{ID: agotada, SKU: "T-2", PriceCents: 500, Stock: &cero},
				{ID: uuid.New(), SKU: "T-3", PriceCents: 800},
				{ID: uuid.New(), SKU: "T-4", PriceCents: 700, Stock: &siete, Reserved: 7},
			},
		},
	}
	ajustes := &domain.StoreSettings{Countries: []string{"ES"}}
	datos := tiendaRender(ajustes, productos, map[uuid.UUID]int{barata: 850}, nil)
	if datos == nil || len(datos.Products) != 1 {
		t.Fatalf("catálogo = %+v; quiero solo el producto visible", datos)
	}
	p := datos.Products[0]
	if p.Name["es"] != "Taza" || len(p.Images) != 1 || p.Images[0] != foto.String() {
		t.Fatalf("producto = %+v", p)
	}
	quiero := []struct {
		minimo     int64
		disponible bool
	}{{850, true}, {500, false}, {800, true}, {700, false}}
	for i, q := range quiero {
		if v := p.Variants[i]; v.Lowest30dCents != q.minimo || v.Available != q.disponible {
			t.Errorf("variante %s: mínimo %d, disponible %v; quiero %d y %v", v.SKU, v.Lowest30dCents, v.Available, q.minimo, q.disponible)
		}
	}
	crudo, err := json.Marshal(datos)
	if err != nil {
		t.Fatal(err)
	}
	if s := string(crudo); strings.Contains(s, "stock") || strings.Contains(s, "reserved") || strings.Contains(s, "Escondido") {
		t.Fatalf("el catálogo publicado cuenta más de la cuenta: %s", s)
	}
}

// Sin nada visible no hay tienda: es el valor que el renderizador entiende como apagada.
func TestSinProductosVisiblesNoHayTienda(t *testing.T) {
	if d := tiendaRender(&domain.StoreSettings{}, []domain.Product{{ID: uuid.New()}}, nil, nil); d != nil {
		t.Fatalf("tienda = %+v; quiero nil", d)
	}
}

// Las pasarelas activas abren el checkout y fijan el modo (live/test) sin exponer credenciales.
func TestTiendaRender_PasarelasYModo(t *testing.T) {
	gratis := 5000
	productos := []domain.Product{{
		ID: uuid.New(), Name: map[string]string{"es": "Libro"}, Active: true,
		Variants: []domain.Variant{{ID: uuid.New(), SKU: "LIB-1", PriceCents: 1800}},
	}}
	ajustes := &domain.StoreSettings{
		Enabled:      true,
		Currency:     "EUR",
		Countries:    []string{"ES", "FR"},
		TermsVersion: 3,
		Shipping: []domain.ShippingMethod{{
			ID: "std", Name: map[string]string{"es": "Estándar"}, PriceCents: 490,
			VATRate: 21, FreeOverCents: &gratis, Countries: []string{"ES"},
		}},
	}
	pasarelas := []domain.Gateway{
		{Provider: "mollie", Mode: "live", Active: true, CredentialsEnc: "encv1:secreto-mollie"},
		{Provider: "stripe", Mode: "test", Active: false, CredentialsEnc: "encv1:secreto-stripe"},
	}

	datos := tiendaRender(ajustes, productos, nil, pasarelas)
	if datos == nil {
		t.Fatal("esperaba DatosTienda no nulo")
	}
	if !datos.Checkout {
		t.Error("Checkout = false; quiero true con tienda activa, pasarela y envío")
	}
	if datos.Mode != "live" {
		t.Errorf("Mode = %q; quiero live", datos.Mode)
	}
	if datos.TermsVersion != 3 {
		t.Errorf("TermsVersion = %d; quiero 3", datos.TermsVersion)
	}
	if len(datos.PaymentOptions) != 1 || datos.PaymentOptions[0].Gateway != "mollie" {
		t.Fatalf("PaymentOptions = %+v; quiero solo mollie", datos.PaymentOptions)
	}
	if datos.Shipping[0].FreeOverCents == nil || *datos.Shipping[0].FreeOverCents != 5000 {
		t.Errorf("FreeOverCents = %v; quiero 5000", datos.Shipping[0].FreeOverCents)
	}
	crudo, err := json.Marshal(datos)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(crudo), "secreto") || strings.Contains(string(crudo), "encv1") {
		t.Fatalf("credenciales filtradas en DatosTienda: %s", string(crudo))
	}

	// Si hay una pasarela activa en modo test, el modo de la tienda baja a test.
	pasarelas[1].Active = true
	datosMix := tiendaRender(ajustes, productos, nil, pasarelas)
	if datosMix.Mode != "test" {
		t.Errorf("modo con pasarela test activa = %q; quiero test", datosMix.Mode)
	}

	// Sin pasarelas activas no se ofrece checkout aunque Enabled sea true.
	datosSinPasarela := tiendaRender(ajustes, productos, nil, nil)
	if datosSinPasarela.Checkout {
		t.Error("Checkout = true sin pasarelas activas; quiero false")
	}
}
