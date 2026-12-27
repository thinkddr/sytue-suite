// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pageshttp

import (
	"context"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/pages/internal/domain"
)

// construirTiendaRender reúne el catálogo y los ajustes de compra de la tienda. Un fallo al
// leerlo corta la publicación: seguir cambiaría una web con productos por otra sin ellos.
func (h *Handlers) construirTiendaRender(ctx context.Context, sitio domain.SitioCompleto) (*domain.DatosTienda, error) {
	productos, err := h.Store.ListarProductos(ctx, sitio.Tenant, sitio.ID)
	if err != nil {
		return nil, err
	}
	ajustes, err := h.Store.ObtenerAjustesTienda(ctx, sitio.Tenant, sitio.ID)
	if err != nil {
		return nil, err
	}
	minimos, err := h.Store.PreciosMinimos30Dias(ctx, sitio.Tenant, sitio.ID)
	if err != nil {
		return nil, err
	}
	pasarelas, err := h.Store.ListarPasarelas(ctx, sitio.Tenant, sitio.ID)
	if err != nil {
		return nil, err
	}
	return tiendaRender(ajustes, productos, minimos, pasarelas), nil
}

// tiendaRender es el catálogo tal como sale a internet: solo los productos visibles, sus
// existencias únicamente como disponibilidad booleana y las pasarelas activas sin credenciales.
// Sin productos visibles devuelve nil, que es «no hay tienda». `minimos` trae el precio más bajo
// de los 30 días anteriores a la última rebaja.
func tiendaRender(ajustes *domain.StoreSettings, productos []domain.Product, minimos map[uuid.UUID]int, pasarelas []domain.Gateway) *domain.DatosTienda {
	visibles := make([]domain.ProductoRender, 0, len(productos))
	for i := range productos {
		if productos[i].Active {
			visibles = append(visibles, productoRender(&productos[i], minimos))
		}
	}
	if len(visibles) == 0 {
		return nil
	}
	envios := make([]domain.EnvioRender, 0, len(ajustes.Shipping))
	for i := range ajustes.Shipping {
		e := &ajustes.Shipping[i]
		var gratisDesde *int64
		if e.FreeOverCents != nil {
			v := int64(*e.FreeOverCents)
			gratisDesde = &v
		}
		envios = append(envios, domain.EnvioRender{
			ID: e.ID, Name: e.Name, PriceCents: int64(e.PriceCents), VATRate: e.VATRate,
			FreeOverCents: gratisDesde, Countries: e.Countries, Pickup: e.Pickup,
		})
	}
	opcionesPago, modo := opcionesPagoRender(pasarelas)
	termsVersion := ajustes.TermsVersion
	if termsVersion < 1 {
		termsVersion = 1
	}
	currency := ajustes.Currency
	if currency == "" {
		currency = "EUR"
	}
	return &domain.DatosTienda{
		Mode:           modo,
		Checkout:       ajustes.Enabled && len(opcionesPago) > 0 && len(envios) > 0,
		Currency:       currency,
		Countries:      ajustes.Countries,
		PaymentOptions: opcionesPago,
		Shipping:       envios,
		Terms: domain.TerminosTienda{
			DeliveryTime:   ajustes.Terms.DeliveryTime,
			ReturnsAddress: ajustes.Terms.ReturnsAddress,
		},
		TermsVersion:   termsVersion,
		WithdrawalDays: 14,
		Products:       visibles,
	}
}

func opcionesPagoRender(pasarelas []domain.Gateway) ([]domain.OpcionPagoRender, string) {
	opciones := make([]domain.OpcionPagoRender, 0, len(pasarelas))
	modo := "test"
	todasLive := true
	hayActiva := false
	for i := range pasarelas {
		g := &pasarelas[i]
		if !g.Active {
			continue
		}
		hayActiva = true
		if g.Mode != "live" {
			todasLive = false
		}
		opciones = append(opciones, domain.OpcionPagoRender{
			Gateway: g.Provider,
			Method:  "",
			Label:   etiquetaPasarela(g.Provider),
		})
	}
	if hayActiva && todasLive {
		modo = "live"
	}
	return opciones, modo
}

func etiquetaPasarela(provider string) map[string]string {
	switch provider {
	case "mollie":
		return map[string]string{"es": "Tarjeta y pago online (Mollie)", "en": "Card and online payment (Mollie)"}
	case "adyen":
		return map[string]string{"es": "Tarjeta (Adyen)", "en": "Card (Adyen)"}
	case "redsys":
		return map[string]string{"es": "Tarjeta bancaria (Redsys)", "en": "Bank card (Redsys)"}
	case "stripe":
		return map[string]string{"es": "Tarjeta (Stripe)", "en": "Card (Stripe)"}
	default:
		return map[string]string{"es": provider, "en": provider}
	}
}

func productoRender(p *domain.Product, minimos map[uuid.UUID]int) domain.ProductoRender {
	imagenes := make([]string, 0, len(p.Images))
	for _, id := range p.Images {
		imagenes = append(imagenes, id.String())
	}
	opciones := make([]domain.OpcionProducto, 0, len(p.Options))
	for _, eje := range p.Options {
		valores := make([]domain.ValorOpcionProducto, 0, len(eje.Values))
		for _, v := range eje.Values {
			valores = append(valores, domain.ValorOpcionProducto(v))
		}
		opciones = append(opciones, domain.OpcionProducto{Key: eje.Key, Name: eje.Name, Values: valores})
	}
	variantes := make([]domain.VarianteProducto, 0, len(p.Variants))
	for i := range p.Variants {
		v := &p.Variants[i]
		minimo, hay := minimos[v.ID]
		if !hay {
			minimo = v.PriceCents
		}
		var tachado *int64
		if v.CompareAtCents != nil {
			c := int64(*v.CompareAtCents)
			tachado = &c
		}
		variantes = append(variantes, domain.VarianteProducto{
			SKU: v.SKU, Options: v.Options, PriceCents: int64(v.PriceCents),
			CompareAtCents: tachado, Lowest30dCents: int64(minimo),
			Available: v.Stock == nil || *v.Stock > v.Reserved,
		})
	}
	return domain.ProductoRender{
		ID: p.ID.String(), Slug: p.Slug, Name: p.Name, Description: p.Description,
		Category: p.Category, Images: imagenes, VATRate: p.VATRate, Kind: p.Kind,
		MaxPerOrder: p.MaxPerOrder, WithdrawalExempt: p.WithdrawalExempt, Options: opciones,
		GPSR: (*domain.GPSRProducto)(p.GPSR), Food: (*domain.AlimentoProducto)(p.Food),
		Variants: variantes,
	}
}
