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
	datos := tiendaRender(ajustes, productos, map[uuid.UUID]int{barata: 850})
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
	if d := tiendaRender(&domain.StoreSettings{}, []domain.Product{{ID: uuid.New()}}, nil); d != nil {
		t.Fatalf("tienda = %+v; quiero nil", d)
	}
}
