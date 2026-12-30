// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fuentes

import (
	"context"
	"path"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// paginaFotos es la primera página de la línea de tiempo.
const paginaFotos = 100

// maxAlbumesWidget son los álbumes que van delante de las fotos: con ocho álbumes o más
// las MaxItems filas eran todas de álbumes y no se veía ninguna foto reciente.
const maxAlbumesWidget = 3

// Photos lee la primera página de la línea de tiempo SIN filtros ni búsqueda y los
// álbumes, aunque la app esté en un álbum o filtrando. Sin los álbumes (salvo un
// 403/404) se conserva lo publicado. Peticiones: 2.
func Photos(c Comunes, ph *api.Photos) widgets.Fuente {
	return fotosDe(c, ph, enDrive)
}

// enDrive es el original de la foto en Drive.
func enDrive(f api.Photo) string { return f.DriveFileID }

// fotosDe es Photos con lo que identifica a cada foto en su enlace (RutaFoto): su original en
// Drive o, sin cuenta, la propia foto (DeEquipo).
func fotosDe(c Comunes, ph *api.Photos, idDe func(api.Photo) string) widgets.Fuente {
	return func(ctx context.Context) (widgets.Detail, error) {
		fotos, siguiente, err := ph.Timeline(ctx, "", paginaFotos, false, "")
		if err != nil {
			return widgets.Detail{}, err
		}
		var d widgets.Detail
		if siguiente == "" {
			d.Counters = []widgets.Counter{{Kind: "photos", Value: int64(len(fotos))}}
		}
		lista, err := ph.Albums(ctx)
		if err := secundaria(err); err != nil {
			return widgets.Detail{}, err
		}
		albumes := itemsDeAlbumes(c, lista)
		d.Items = widgets.SanitizeItems(append(albumes, itemsDeFotos(fotos, idDe)...))
		return d, nil
	}
}

// itemsDeFotos son las fotos recientes. La fecha NO va en la insignia: la pinta el widget
// desde StartAt en el formato del teléfono («6 dic», o la hora si es de hoy); antes iba
// «02/01» fijo, al revés para quien escribe el mes primero. Una favorita es Unread, y el
// widget le pone un corazón (antes, «★» delante de la fecha).
func itemsDeFotos(fotos []api.Photo, idDe func(api.Photo) string) []widgets.Item {
	items := make([]widgets.Item, 0, min(len(fotos), widgets.MaxItems))
	for _, f := range fotos {
		titulo := primero(f.Description, sinExtension(f.Name))
		if titulo == "" {
			continue
		}
		items = append(items, widgets.Item{
			Title: titulo, Subtitle: detalleDeFoto(f),
			StartAt: unix(f.TakenAt), Unread: f.Favorite, Route: RutaFoto(idDe(f)),
		})
		if llenos(items) {
			break
		}
	}
	return items
}

// sinExtension es el nombre de un fichero sin «.jpg»: «IMG_1234», no «IMG_1234.JPG». Un
// nombre que es solo la extensión («.jpg») se queda como está.
func sinExtension(nombre string) string {
	nombre = strings.TrimSpace(nombre)
	if base := strings.TrimSuffix(nombre, path.Ext(nombre)); strings.TrimSpace(base) != "" {
		return base
	}
	return nombre
}

// detalleDeFoto es la línea de debajo: la cámara y, sin ella, las dos primeras etiquetas
// que vio Sytue AI («playa · atardecer»).
func detalleDeFoto(f api.Photo) string {
	if camara := strings.TrimSpace(f.Camera); camara != "" {
		return camara
	}
	var etiquetas []string
	for _, e := range f.Tags {
		if e = strings.TrimSpace(e); e != "" {
			etiquetas = append(etiquetas, e)
		}
		if len(etiquetas) == 2 {
			break
		}
	}
	return strings.Join(etiquetas, " · ")
}

// itemsDeAlbumes son los primeros maxAlbumesWidget álbumes, con su número de fotos en el
// formato del idioma («1.234»).
func itemsDeAlbumes(c Comunes, lista []api.Album) []widgets.Item {
	items := make([]widgets.Item, 0, min(len(lista), maxAlbumesWidget))
	for _, a := range lista {
		if len(items) >= maxAlbumesWidget {
			break
		}
		if titulo := strings.TrimSpace(a.Title); titulo != "" {
			items = append(items, widgets.Item{
				Title: titulo, Badge: i18n.FormatNumber(c.idioma(), float64(a.Count)), Route: RutaAlbum(a.ID),
			})
		}
	}
	return items
}
