// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"encoding/json"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/services/pages/internal/domain"
)

func TestLegalParaActivarTienda(t *testing.T) {
	mustJSON := func(v any) []byte {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}

	casos := []struct {
		nombre string
		raw    []byte
		valido bool
	}{
		{
			nombre: "vacío",
			raw:    nil,
			valido: false,
		},
		{
			nombre: "json roto",
			raw:    []byte("{no-json"),
			valido: false,
		},
		{
			nombre: "formato legado con name y dirección en texto",
			raw:    []byte(`{"tax_id":"B12345678","name":"Tienda SL","address":"Calle Mayor 1"}`),
			valido: false,
		},
		{
			nombre: "sociedad española sin registro mercantil",
			raw: mustJSON(domain.DatosLegales{
				HolderName: "Tienda Demo SL",
				TaxID:      "B12345678",
				Country:    "ES",
				Address: domain.DireccionLegal{
					Street:     "Calle Mayor 1",
					PostalCode: "28013",
					City:       "Madrid",
				},
				Email: "legal@demo.example",
			}),
			valido: false,
		},
		{
			nombre: "falta código postal en dirección estructurada",
			raw: mustJSON(domain.DatosLegales{
				HolderName: "Tienda Demo SL",
				TaxID:      "B12345678",
				Country:    "ES",
				Address: domain.DireccionLegal{
					Street: "Calle Mayor 1",
					City:   "Madrid",
				},
				Email:    "legal@demo.example",
				Registry: "RM Madrid Tomo 1",
			}),
			valido: false,
		},
		{
			nombre: "sociedad española completa con holder_name y dirección estructurada",
			raw: mustJSON(domain.DatosLegales{
				HolderName: "Tienda Demo SL",
				TaxID:      "B12345678",
				Country:    "ES",
				Address: domain.DireccionLegal{
					Street:     "Calle Mayor 1",
					PostalCode: "28013",
					City:       "Madrid",
					Region:     "Madrid",
				},
				Email:    "legal@demo.example",
				Registry: "RM Madrid Tomo 1, Folio 2, Hoja M-3",
			}),
			valido: true,
		},
		{
			nombre: "autónomo español sin registro mercantil",
			raw: mustJSON(domain.DatosLegales{
				HolderName: "Laura Gómez",
				TaxID:      "12345678Z",
				Country:    "ES",
				Address: domain.DireccionLegal{
					Street:     "Avenida del Mar 4",
					PostalCode: "46001",
					City:       "Valencia",
				},
				Email: "hola@laura.example",
			}),
			valido: true,
		},
		{
			nombre: "empresa de otro país UE sin registro español",
			raw: mustJSON(domain.DatosLegales{
				HolderName: "Boutique Paris SAS",
				TaxID:      "FR12345678901",
				Country:    "FR",
				Address: domain.DireccionLegal{
					Street:     "10 Rue de Rivoli",
					PostalCode: "75001",
					City:       "Paris",
				},
				Email: "bonjour@paris.example",
			}),
			valido: true,
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			if got := legalParaActivarTienda(tc.raw); got != tc.valido {
				t.Errorf("legalParaActivarTienda = %v; quiero %v", got, tc.valido)
			}
		})
	}
}

func TestRequisitosActivarTienda(t *testing.T) {
	legalValido, err := json.Marshal(domain.DatosLegales{
		HolderName: "Tienda Demo SL",
		TaxID:      "B12345678",
		Country:    "ES",
		Address: domain.DireccionLegal{
			Street:     "Calle Mayor 1",
			PostalCode: "28013",
			City:       "Madrid",
		},
		Email:    "legal@demo.example",
		Registry: "RM Madrid Tomo 1",
	})
	if err != nil {
		t.Fatal(err)
	}
	envios := []domain.ShippingMethod{{ID: "std", PriceCents: 490}}
	avisos := []domain.StoreNotifyPerson{{Email: "pedidos@demo.example"}}

	if err := requisitosActivarTienda(legalValido, 1, []string{"ES"}, envios, nil, "tienda@demo.example"); err != nil {
		t.Fatalf("requisitos completos deberían aprobar: %v", err)
	}
	if err := requisitosActivarTienda(legalValido, 1, []string{"ES"}, envios, avisos, ""); err != nil {
		t.Fatalf("requisitos completos con notify deberían aprobar: %v", err)
	}

	invalidos := []struct {
		nombre    string
		legal     []byte
		pasarelas int
		paises    []string
		shipping  []domain.ShippingMethod
		notify    []domain.StoreNotifyPerson
		replyTo   string
	}{
		{"datos legales incompletos", []byte(`{"holder_name":"Solo nombre"}`), 1, []string{"ES"}, envios, nil, "a@b.test"},
		{"sin pasarela activa", legalValido, 0, []string{"ES"}, envios, nil, "a@b.test"},
		{"sin países", legalValido, 1, nil, envios, nil, "a@b.test"},
		{"sin envíos", legalValido, 1, []string{"ES"}, nil, nil, "a@b.test"},
		{"sin reply_to ni notify", legalValido, 1, []string{"ES"}, envios, nil, "   "},
	}
	for _, tc := range invalidos {
		t.Run(tc.nombre, func(t *testing.T) {
			err := requisitosActivarTienda(tc.legal, tc.pasarelas, tc.paises, tc.shipping, tc.notify, tc.replyTo)
			if !errors.Is(err, domain.ErrTiendaNoLista) {
				t.Errorf("err = %v; quiero domain.ErrTiendaNoLista", err)
			}
		})
	}
}
