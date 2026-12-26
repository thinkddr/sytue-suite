// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package galeriacifrada

import (
	"context"
	"errors"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # La papelera de Drive y los álbumes
//
// Una foto se manda a la PAPELERA de Drive, no se borra: vuelve desde allí. Su entrada y
// su miniatura se quedan donde están a propósito. [Galeria.Leer] parte de los ficheros
// vivos de «Fotos», así que una entrada sin foto no se enseña ni la nombra nadie, y al
// restaurar la foto desde Drive (que conserva su id) vuelve a la galería con su fecha,
// su favorita y sus álbumes. Tirar también la entrada perdería todo eso. Se van con la
// foto cuando se elimina del todo, en la misma operación (drive.Repository.Purge).
//
// Borrar un álbum tira su registro, nunca una foto ni sus entradas: el id del álbum que
// se queda en ellas no lo mira nadie sin su registro, ni aquí ni en un dispositivo sin
// actualizar, y así dos dispositivos a la vez no pierden fotos de ningún álbum.

// ErrSinPapelera: el almacén no sabe mandar a la papelera.
var ErrSinPapelera = errors.New("galeriacifrada: sin papelera")

// papelera es lo que hace falta del Drive para tirar y devolver. *api.Drive lo cumple.
type papelera interface {
	Delete(ctx context.Context, k api.DriveKind, id string) error
	Restore(ctx context.Context, k api.DriveKind, id string) error
}

// Tirar manda la foto a la papelera de Drive.
func (g *Galeria) Tirar(ctx context.Context, foto string) error {
	return g.mover(ctx, foto, papelera.Delete)
}

// Devolver la saca de la papelera, con la favorita y los álbumes que tenía.
func (g *Galeria) Devolver(ctx context.Context, foto string) error {
	return g.mover(ctx, foto, papelera.Restore)
}

func (g *Galeria) mover(ctx context.Context, id string, como func(papelera, context.Context, api.DriveKind, string) error) error {
	p, ok := g.a.(papelera)
	switch {
	case !ok:
		return ErrSinPapelera
	case !idValido(id):
		return ErrSinFoto
	}
	return como(p, ctx, api.DriveFile, id)
}

// registros son los ficheros `<id>.json` del álbum: uno o, si dos dispositivos lo
// crearon a la vez, más.
func (g *Galeria) registros(ctx context.Context, id string) ([]api.File, error) {
	carpeta, err := g.carpeta(ctx, CarpetaAlbumes, false)
	if err != nil {
		return nil, err
	}
	if carpeta == "" || !idValido(id) {
		return nil, ErrSinAlbum
	}
	_, ficheros, err := g.hijos(ctx, carpeta)
	if err != nil {
		return nil, err
	}
	var out []api.File
	for _, f := range ficheros {
		if f.Name == id+".json" {
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		return nil, ErrSinAlbum
	}
	return out, nil
}

// RenombrarAlbum relee el registro del álbum y le cambia solo el título. El registro no
// lleva la lista de fotos, así que no hay fotos que perder si otro dispositivo escribe a
// la vez.
func (g *Galeria) RenombrarAlbum(ctx context.Context, id, titulo string) (Album, error) {
	ficheros, err := g.registros(ctx, id)
	if err != nil {
		return Album{}, err
	}
	datos, err := g.leerFichero(ctx, porNombre(ficheros, ".json")[id].ID, MaxEntrada)
	if err != nil {
		return Album{}, err
	}
	a, err := DecodificarAlbum(datos)
	if err != nil {
		return Album{}, err
	}
	titulo = strings.TrimSpace(titulo)
	if titulo == a.Titulo {
		return a, nil
	}
	a.Titulo, a.Actualizado = titulo, g.ahora().UTC()
	return a, g.escribirAlbum(ctx, a)
}

// BorrarAlbum manda a la papelera el registro del álbum. Sus fotos se quedan en la
// galería. Un álbum que ya no está no es un fallo: repetirlo no hace daño.
func (g *Galeria) BorrarAlbum(ctx context.Context, id string) error {
	ficheros, err := g.registros(ctx, id)
	if errors.Is(err, ErrSinAlbum) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, f := range ficheros {
		if err := g.mover(ctx, f.ID, papelera.Delete); err != nil {
			return err
		}
	}
	return nil
}

// RecuperarAlbum vuelve a escribir el registro de un álbum recién borrado: con el mismo
// id, sus fotos siguen dentro. Es el «Deshacer» de [Galeria.BorrarAlbum].
func (g *Galeria) RecuperarAlbum(ctx context.Context, a Album) error {
	return g.escribirAlbum(ctx, a)
}
