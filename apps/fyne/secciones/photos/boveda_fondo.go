// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"errors"
	"sync"

	photoView "git.sytue.eu/sytue/one/apps/fyne/apps/photos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/vaultfiles"
)

// init registra el abridor sin ventana del Drive cifrado para la copia de seguridad en
// segundo plano: `cmd/photos` siempre importa este paquete (también cuando Android carga
// la biblioteca sin correr `main`, en iOS sin escena y en `--tarea-en-fondo` de escritorio).
func init() { photoView.RegistrarDriveFondo(abrirDriveFondo) }

// abrirDriveFondo abre el Drive cifrado de la bóveda para una ronda en segundo plano sin
// ventana ni interfaz (ADR 0086). Usa exactamente los mismos controles de la suite que la
// app abierta: testigo persistente, arrendamiento compartido, HTTP vinculado a ese
// testigo y diario cifrado de la bóveda de Photos. Nunca crea, reinicia, vacía ni congela
// una fuente: `ExistingOnly: true` en la bóveda y `DirectImport: false` en el repositorio.
func abrirDriveFondo(ctx context.Context, f sesion.EnFondo, scope storage.Scope) (*api.Drive, func(), error) {
	if f.Auth == nil {
		return nil, nil, photoView.ErrCopiaEsperaBoveda
	}
	clave, legado := f.Auth.Desbloqueo()
	defer func() {
		clear(clave)
		for _, l := range legado {
			clear(l.Salt)
			clear(l.IKM)
		}
	}()
	if len(clave) == 0 {
		return nil, nil, photoView.ErrCopiaEsperaBoveda
	}
	trabajo, err := f.AbrirTrabajoPrivado(ctx, "drive")
	if err != nil {
		return nil, nil, err
	}
	if trabajo.Scope != scope {
		return nil, nil, auth.ErrTrabajoSesion
	}
	servidor := api.NewDrive(f.URL("drive"), trabajo.HTTP, nil)
	vault, err := pqvault.Open(ctx, pqvault.Config{
		Scope:        trabajo.Scope,
		Server:       servidor,
		UnlockKey:    clave,
		Espejo:       sesion.DirectorioEspejoBoveda(),
		ExistingOnly: true,
	})
	clear(clave)
	if err != nil {
		if errors.Is(err, pqvault.ErrSignin) || errors.Is(err, pqvault.ErrWrong) || errors.Is(err, pqvault.ErrMissing) {
			return nil, nil, photoView.ErrCopiaEsperaBoveda
		}
		return nil, nil, err
	}
	store, err := vaultfiles.New(vault)
	if err != nil {
		vault.Close()
		return nil, nil, err
	}
	repo, err := privateDrive.New(privateDrive.Config{ //nolint:contextcheck // ctx va en privateDrive.Config.Context
		Context:      ctx,
		Scope:        trabajo.Scope,
		Crypto:       store,
		Gateway:      servidor,
		Source:       servidor,
		Journal:      trabajo.Journal,
		WorkLease:    trabajo.WorkLease,
		DirectImport: false,
	})
	if err != nil {
		vault.Close()
		return nil, nil, err
	}
	if err := repo.Initialize(ctx); err != nil {
		repo.Close() //nolint:contextcheck // Close drena y cierra el repositorio sin contexto
		vault.Close()
		if errors.Is(err, privateDrive.ErrNotReady) {
			return nil, nil, photoView.ErrCopiaEsperaBoveda
		}
		return nil, nil, err
	}
	privado, err := servidor.WithPrivateData(galeriaDriveData{
		resolve: func(context.Context) (*privateDrive.Repository, error) { return repo, nil },
		scope:   trabajo.Scope,
	})
	if err != nil {
		repo.Close() //nolint:contextcheck // Close drena y cierra el repositorio sin contexto
		vault.Close()
		return nil, nil, err
	}
	cerrar := sync.OnceFunc(func() { //nolint:contextcheck // Close drena y cierra el repositorio sin contexto
		repo.Close()
		vault.Close()
	})
	return privado, cerrar, nil
}
