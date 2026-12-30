// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

import (
	"context"
	"errors"
	"slices"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/fototeca"
)

// CarpetaDeFotos es a dónde sube Photos, que sabe si ese Drive es el de siempre o el privado:
// lo mismo que usa «Añadir fotos».
type CarpetaDeFotos interface {
	// Contenido son los ficheros que ya hay, por su SHA-256.
	Contenido(ctx context.Context) (map[string]string, error)
	// Subir deja un fichero sin sustituir ninguno y da su identificador.
	Subir(ctx context.Context, ruta, nombre, tipo string) (string, error)
	// Apuntar pone un fichero en la galería y da el identificador de la foto; vacío si esa
	// galería se hace sola (la del Drive privado).
	Apuntar(ctx context.Context, fichero string) (string, error)
}

// fotos es la fototeca de este equipo camino de la galería de la cuenta.
type fotos struct {
	aqui    *fototeca.Fototeca
	destino *api.Photos
	carpeta CarpetaDeFotos

	hay    map[string]string // SHA-256 de lo que la cuenta ya tiene, y su fichero
	nuevas map[string]string // foto de aquí → foto de allí de las de esta vuelta
}

// Fotos es la fototeca de este equipo: el original de cada foto y cada vídeo sube tal cual,
// con su estrella, su descripción y sus retoques, y los álbumes se rehacen con las que suben.
// Lo que la cuenta ya tenga no se repite. No sube lo que está en la papelera ni un original
// enlazado que ya no está en su sitio.
func Fotos(ctx context.Context, e *espacio.Espacio, destino *api.Photos, carpeta CarpetaDeFotos) (*Lote, error) {
	aqui, err := fototeca.AbrirLectura(ctx, e.Rutas.Producto(fototeca.Producto), e.ID)
	if errors.Is(err, fototeca.ErrSinFototeca) {
		return nil, nil //nolint:nilnil // nunca se usó sin cuenta
	}
	if err != nil {
		return nil, err
	}
	f := &fotos{aqui: aqui, destino: destino, carpeta: carpeta, nuevas: map[string]string{}}
	var es []Elemento
	for cursor := ""; ; {
		pagina, siguiente, err := aqui.Timeline(ctx, cursor, 200, false, "")
		if err != nil {
			aqui.Close() //nolint:contextcheck // cerrar no depende de ctx
			return nil, err
		}
		for _, x := range pagina {
			if x.EstadoExterno != "" {
				continue
			}
			es = append(es, Elemento{
				Clave: x.ID, Nombre: x.Name, Plazo: PlazoDe(x.SizeBytes),
				Subir: func(ctx context.Context, _ *Memoria) (Resultado, error) { return f.subir(ctx, x) },
			})
		}
		if cursor = siguiente; cursor == "" {
			break
		}
	}
	return &Lote{Elementos: es, Antes: f.antes, Despues: f.albumes, Cerrar: aqui.Close}, nil
}

func (f *fotos) antes(ctx context.Context) (err error) {
	f.hay, err = f.carpeta.Contenido(ctx)
	return err
}

func (f *fotos) subir(ctx context.Context, x api.Photo) (Resultado, error) {
	suma, err := f.aqui.HuellaOriginal(ctx, x.ID)
	if err != nil {
		return Resultado{}, err
	}
	fichero, ya := f.hay[suma]
	if !ya || suma == "" {
		ruta, err := f.aqui.FicheroOriginal(ctx, x.ID)
		if err != nil {
			return Resultado{}, err
		}
		if fichero, err = f.carpeta.Subir(ctx, ruta, x.Name, x.ContentType); err != nil {
			return Resultado{}, err
		}
		if suma != "" && f.hay != nil {
			f.hay[suma] = fichero
		}
	}
	foto, err := f.carpeta.Apuntar(ctx, fichero)
	if err != nil {
		// El fichero está arriba: la próxima vez se reconoce por su suma y solo se apunta.
		return Resultado{}, err
	}
	if foto != "" {
		f.nuevas[x.ID] = foto
		if !ya {
			f.vestir(ctx, x, foto)
		}
	}
	return Resultado{Destino: fichero, YaEstaba: ya}, nil
}

// vestir pone en la foto recién subida lo que la persona le había puesto aquí. Nada de esto
// es la foto: si algo no entra, no se vuelve a subir por ello.
func (f *fotos) vestir(ctx context.Context, x api.Photo, foto string) {
	if x.Favorite {
		_ = f.destino.SetFavorite(ctx, foto, true)
	}
	if x.Description != "" || len(x.Tags) > 0 {
		_ = f.destino.SetDescription(ctx, foto, x.Description, x.Tags)
	}
	if r, err := f.aqui.LeerReceta(ctx, x.ID); err == nil && len(r.Pasos) > 0 {
		_, _ = f.destino.GuardarRecetaDesde(ctx, foto, r, "")
	}
}

// albumes mete lo de esta vuelta en los álbumes que tenía aquí. Uno que ya esté en la cuenta
// con ese título se reutiliza.
func (f *fotos) albumes(ctx context.Context) error {
	if len(f.nuevas) == 0 {
		return nil
	}
	aqui, err := f.aqui.Albums(ctx)
	if err != nil || len(aqui) == 0 {
		return err
	}
	pedir, soltar := context.WithTimeout(ctx, time.Minute)
	alla, err := f.destino.Albums(pedir)
	soltar()
	if err != nil {
		return err
	}
	var errs []error
	for _, a := range slices.Backward(aqui) { // el más nuevo, el último: arriba, como aquí
		suyas, err := f.aqui.AlbumPhotos(ctx, a.ID)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		var ids []string
		for _, x := range suyas {
			if id := f.nuevas[x.ID]; id != "" {
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			errs = append(errs, f.album(ctx, a.Title, ids, alla))
		}
	}
	return errors.Join(errs...)
}

func (f *fotos) album(ctx context.Context, titulo string, ids []string, alla []api.Album) error {
	ctx, soltar := context.WithTimeout(ctx, 3*time.Minute)
	defer soltar()
	var id string
	if i := slices.IndexFunc(alla, func(a api.Album) bool { return igual(a.Title, titulo) }); i >= 0 {
		id = alla[i].ID
	} else {
		a, err := f.destino.CreateAlbum(ctx, titulo)
		if err != nil {
			return err
		}
		id = a.ID
	}
	for lote := range slices.Chunk(ids, 200) {
		if _, err := f.destino.AddToAlbum(ctx, id, lote); err != nil {
			return err
		}
	}
	return nil
}
