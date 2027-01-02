// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"cmp"
	"context"
	"path"
	"strings"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// maxRecientesPDF es lo que la portada de CertiPDF enseña: con más, el total no se da.
const maxRecientesPDF = 48

// CertiPDF lee las peticiones de firma recibidas (las pendientes, primero) del servicio,
// con `firmas`, y los PDF recientes de la carpeta «PDF» del Drive privado que la app tiene
// abierto, con `archivos` (api.PDF.WithPrivateDrive). Cada lectura falla por su lado. La
// monta la app con Privada: la registrada no lee el Drive congelado del servidor
// (privada.go). Peticiones: 1 y las lecturas locales.
//
// Sin cuenta (DeEquipo) no hay servicio que pida firmas: `firmas` es nil, salen solo los PDF
// y cada fila lleva la ruta de su fichero en el disco, esté en la carpeta «PDF» o no.
func CertiPDF(_ Comunes, archivos, firmas *api.PDF) widgets.Fuente {
	return func(ctx context.Context) (widgets.Detail, error) {
		if firmas == nil {
			lista, err := archivos.Lista(ctx)
			if err != nil {
				return widgets.Detail{}, err
			}
			items := itemsDePDF(lista, func(f api.File) string { return f.Path })
			return widgets.Detail{Counters: totalDePDF(lista), Items: widgets.SanitizeItems(items)}, nil
		}
		var (
			lecturas   sync.WaitGroup
			peticiones api.PDFPeticionesFirma
			errP       error
		)
		lecturas.Go(func() { peticiones, errP = firmas.PeticionesFirma(ctx) })
		lista, errL := archivos.Lista(ctx)
		lecturas.Wait()
		if err := todoFalla(errP, errL); err != nil {
			return widgets.Detail{}, err
		}
		var d widgets.Detail
		items := make([]widgets.Item, 0, 2*widgets.MaxItems)
		if errP == nil {
			firmas, pendientes := itemsDeFirmas(peticiones)
			d.Counters = append(d.Counters, widgets.Counter{Kind: "pending", Value: pendientes})
			items = append(items, firmas...)
		}
		if errL == nil {
			d.Counters = append(d.Counters, totalDePDF(lista)...)
			items = append(items, itemsDePDF(lista, enCarpetaPDF)...)
		}
		d.Items = widgets.SanitizeItems(items)
		return d, nil
	}
}

func itemsDeFirmas(ps api.PDFPeticionesFirma) ([]widgets.Item, int64) {
	var pendientes int64
	items := make([]widgets.Item, 0, widgets.MaxItems)
	for _, r := range ps.Recibidas {
		if r.Estado != "" && r.Estado != "pending" && r.Estado != "pendiente" {
			continue
		}
		pendientes++
		if llenos(items) {
			continue
		}
		titulo := strings.TrimSpace(path.Base(r.Ruta))
		if titulo == "" || titulo == "." || titulo == "/" {
			titulo = strings.TrimSpace(cmp.Or(r.NombrePide, r.Solicitante))
		}
		if titulo == "" {
			continue
		}
		items = append(items, widgets.Item{
			Title: titulo, Subtitle: r.NombrePide, Badge: "FIRMAR",
			StartAt: unix(r.Creada), Color: "#d83b35", Unread: true,
			// Una petición de fuera no tiene copia en mi unidad hasta abrirla (Ruta vacía).
			Route: RutaPDF(r.Ruta),
		})
	}
	return items, pendientes
}

// totalDePDF es cuántos hay, si la lista los trae todos.
func totalDePDF(lista []api.File) []widgets.Counter {
	if len(lista) >= maxRecientesPDF {
		return nil
	}
	return []widgets.Counter{{Kind: "files", Value: int64(len(lista))}}
}

// enCarpetaPDF es la ruta de un PDF de la carpeta de CertiPDF en Drive.
func enCarpetaPDF(f api.File) string { return pdfEnCarpeta(f.Name) }

// itemsDePDF son los PDF, cada uno con la ruta por la que lo abre CertiPDF (rutaDe).
func itemsDePDF(lista []api.File, rutaDe func(api.File) string) []widgets.Item {
	items := make([]widgets.Item, 0, min(len(lista), widgets.MaxItems))
	for _, f := range lista {
		if nombre := strings.TrimSpace(f.Name); nombre != "" {
			items = append(items, widgets.Item{Title: nombre, StartAt: unix(f.UpdatedAt), Route: RutaPDF(rutaDe(f))})
		}
		if llenos(items) {
			break
		}
	}
	return items
}
