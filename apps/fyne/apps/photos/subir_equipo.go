// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"errors"
	"sync"
)

// DestinoDelEquipo es a dónde se copia lo que Photos guardó aquí sin cuenta (paquete subida):
// el mismo sitio que «Añadir fotos», elegido una vez al empezar. Cumple
// `subir.CarpetaDeFotos`.
type DestinoDelEquipo struct {
	a *App

	mu sync.Mutex
	d  *destinoDrive
}

// DestinoDelEquipo es el de la cuenta abierta.
func (a *App) DestinoDelEquipo() *DestinoDelEquipo { return &DestinoDelEquipo{a: a} }

func (x *DestinoDelEquipo) destino(ctx context.Context) (*destinoDrive, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.d == nil {
		d, err := x.a.destinoSubida(ctx)
		if err != nil {
			return nil, err
		}
		x.d = d
	}
	return x.d, nil
}

// Contenido son los ficheros que ya hay, por su SHA-256. Una galería que importa ella misma
// no tiene carpeta que leer.
func (x *DestinoDelEquipo) Contenido(ctx context.Context) (map[string]string, error) {
	d, err := x.destino(ctx)
	if err != nil || (d.fotos != nil && d.fotos.CanImportPrivatePhotos()) {
		return nil, err
	}
	sumas, _, err := d.Contenido(ctx)
	return sumas, err
}

// Subir deja un fichero sin sustituir ninguno y da su identificador.
func (x *DestinoDelEquipo) Subir(ctx context.Context, ruta, nombre, tipo string) (string, error) {
	d, err := x.destino(ctx)
	if err != nil {
		return "", err
	}
	s, err := d.Subir(ctx, ruta, nombre, tipo)
	return s.ID, err
}

// Apuntar pone el fichero en la galería y da el identificador de la foto; vacío si esa galería
// se ordena sola (la cifrada de la bóveda) o no sabe enseñarlo: el fichero ya está en la cuenta.
func (x *DestinoDelEquipo) Apuntar(ctx context.Context, fichero string) (string, error) {
	d, err := x.destino(ctx)
	if err != nil {
		return "", err
	}
	foto, err := d.apuntar(ctx, fichero)
	if errors.Is(err, ErrNoIndexable) {
		return "", nil
	}
	return foto, err
}
