// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/videoteca"
)

// Videos es la videoteca de este equipo: cada vídeo sube con su título, su descripción y su
// carátula, y solo lo ven las personas a quienes se dé acceso, que al principio no es nadie:
// aquí no lo veía nadie más, y publicarlo lo decide quien lo sube.
func Videos(e *espacio.Espacio, destino *api.Cast) (*Lote, error) {
	datos := e.Rutas.Producto("cast")
	entradas, err := videoteca.LeerSinAbrir(datos)
	if err != nil {
		return nil, err
	}
	var es []Elemento
	for _, v := range entradas {
		info, err := os.Stat(v.Ruta)
		if err != nil {
			continue // el fichero ya no está: no hay nada que subir
		}
		es = append(es, Elemento{
			Clave: v.ID, Nombre: v.Titulo, Plazo: PlazoDe(info.Size()),
			Subir: func(ctx context.Context, m *Memoria) (Resultado, error) {
				return subirVideo(ctx, m, destino, v, filepath.Join(datos, "posters"))
			},
		})
	}
	return &Lote{Elementos: es}, nil
}

func subirVideo(ctx context.Context, m *Memoria, destino *api.Cast, v videoteca.Entrada, posters string) (Resultado, error) {
	f, err := os.Open(v.Ruta)
	if err != nil {
		return Resultado{}, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return Resultado{}, err
	}
	// La ficha que dejó sin vídeo un cierre a medias no sirve de nada.
	if a, ya := m.Apunte(v.ID + medias); ya {
		if vieja, err := destino.Video(ctx, a.Destino); err == nil && vieja.Status == api.CastStatusUploading {
			_ = destino.Delete(ctx, vieja.ID)
		}
	}
	nuevo, err := destino.Create(ctx, api.CastNew{Title: v.Titulo, Description: v.Descripcion, Visibility: api.CastPeople})
	if err != nil {
		return Resultado{}, err
	}
	if err := m.apuntar(Apunte{Clave: v.ID + medias, Destino: nuevo.ID}); err != nil {
		return Resultado{}, err
	}
	if _, err := destino.Upload(ctx, nuevo.ID, f, info.Size(), api.CastTipoOriginal(v.Ruta)); err != nil {
		// Una ficha sin vídeo no sirve de nada, y gasta sitio.
		limpiar, soltar := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer soltar()
		_ = destino.Delete(limpiar, nuevo.ID)
		return Resultado{}, err
	}
	if v.Poster != "" {
		// La carátula es un adorno: sin ella, la cuenta pone la suya.
		if raw, err := os.ReadFile(filepath.Join(posters, filepath.Base(v.Poster))); err == nil {
			_, _ = destino.UploadPoster(ctx, nuevo.ID, raw, http.DetectContentType(raw))
		}
	}
	return Resultado{Destino: nuevo.ID}, nil
}
