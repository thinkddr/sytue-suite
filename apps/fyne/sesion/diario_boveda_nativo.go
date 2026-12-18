// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//go:build !js

package sesion

import (
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// DiarioBoveda abre el diario de la bóveda de `product` de esta app instalada,
// con el mismo testigo de trabajo que el de Matrix: si la sesión ya no es la del
// testigo, no abre nada. Es un almacén cifrado aparte del de Matrix
// (diario_boveda.go); nunca comparte fichero ni espacio de nombres con él.
//
// La app es la de esta suite: dentro de un conjunto, la de su sección (secciones.go),
// así que el Drive de la bóveda que abre Photos va al diario de Photos, no al del Hub.
func (s *Suite) DiarioBoveda(ctx context.Context, product string, witness auth.TestigoTrabajo) (*offline.Store, error) {
	// Solo los productos que el intermediario de Android cuenta y borra al salir desde
	// otra app (ProductoConDiarioBoveda): lo de cualquier otro se quedaría sin avisar.
	if s == nil || !ProductoConDiarioBoveda(product) {
		return nil, auth.ErrTrabajoSesion
	}
	app, err := s.aplicacionNativa()
	if err != nil {
		return nil, err
	}
	if app != product && storage.NativeReturnApp(product, app) == "" {
		return nil, auth.ErrTrabajoSesion
	}
	if err := s.validarAlmacenAplicacion(ctx, witness); err != nil {
		return nil, err
	}
	host, err := productoAplicacionNativa(s.app)
	if err != nil {
		return nil, err
	}
	var dir string
	if host != app {
		// En un conjunto (Sytue One, Sytue Mail…), la clave del diario vive en el
		// grupo privado del Keychain del BINARIO anfitrión (p. ej. eu.sytue.one),
		// distinto del de las apps sueltas (eu.sytue.drive, eu.sytue.photos,
		// eu.sytue.certipdf). Usar el mismo directorio del App Group que la app
		// suelta provocaría `offline.ErrCacheKey` al cambiar de una a otra.
		dir, err = directorioDiarioBovedaConjunto(host, app)
	} else {
		dir, err = directorioDiarioBoveda(app)
	}
	if err != nil {
		return nil, err
	}
	journal, err := offline.OpenContext(ctx, dir)
	if err != nil {
		return nil, err
	}
	if !journal.Encrypted() {
		return nil, offline.ErrEncryptedStore
	}
	// Abrir no es permiso: la sesión puede haber cambiado mientras.
	if err := s.validarAlmacenAplicacion(ctx, witness); err != nil {
		return nil, err
	}
	return journal, nil
}
