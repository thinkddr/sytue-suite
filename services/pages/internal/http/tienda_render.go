// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pageshttp

import (
	"context"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/pages/internal/domain"
)

// construirTiendaRender reúne el catálogo que pinta la rejilla de productos. Un fallo al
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
	return tiendaRender(ajustes, productos, minimos), nil
}

// tiendaRender es el catálogo tal como sale a internet: solo los productos visibles, y de sus
// existencias únicamente si se pueden comprar. Sin ninguno devuelve nil, que es «no hay
// tienda». `minimos` trae el precio más bajo de los 30 días anteriores a la última rebaja.
func tiendaRender(ajustes *domain.StoreSettings, productos []domain.Product, minimos map[uuid.UUID]int) *domain.DatosTienda {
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
	return &domain.DatosTienda{
		// Prueba o producción depende de cada pasarela, y la web publicada no la usa hasta que
		// tenga carrito: sin él, lo prudente es no presentarla como abierta.
		Mode:           "test",
		Checkout:       ajustes.Enabled,
		Currency:       "EUR",
		Countries:      ajustes.Countries,
		PaymentOptions: []domain.OpcionPagoRender{},
		Shipping:       envios,
		Terms: domain.TerminosTienda{
			DeliveryTime:   ajustes.Terms.DeliveryTime,
			ReturnsAddress: ajustes.Terms.ReturnsAddress,
		},
		WithdrawalDays: 14,
		Products:       visibles,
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
