// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"path/filepath"
	"runtime"
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// ConsumidorAlmacenamiento derives the recipient from this installed app's
// registered return scheme. It does not grant a foreign Android UID authority.
//
// The scheme is this view's (secciones.go): inside a bundle, a section's Suite
// consumes as its own product, ConsumidorAlmacenamientoDe(section, product).
func (s *Suite) ConsumidorAlmacenamiento(product string) (string, error) {
	if s == nil || s.compartida == nil {
		return "", auth.ErrTrabajoSesion
	}
	return s.ConsumidorAlmacenamientoDe(s.producto, product)
}

// sistemaOperativo es runtime.GOOS. Las pruebas lo cambian para ver en el escritorio
// lo que esta regla hace en Android, que en la máquina de pruebas no existe.
var sistemaOperativo = runtime.GOOS

// consumidorDe is ConsumidorAlmacenamiento's rule for the native app whose return
// scheme is `scheme`: "" for its own data, the app for the Drive another app
// consumes, and ErrTrabajoCompartidoNoDisponible otherwise.
//
// También en Android (decisión del dueño, 2026-12-07; punto 8 de la ADR 0086). Lo que
// lo cerraba allí era el diario de Matrix del consumidor, que el intermediario de la
// sesión no delega, y ese sigue cerrado en AlmacenConsumidor. El Drive de la bóveda
// no lo necesita: su diario es de cada app (DiarioBoveda, `private-work/<app>/pq-vault`)
// y su código es Go sin etiquetas de sistema. Lo que en Android queda por hacer es que el
// intermediario cuente esos diarios al salir desde otra app: hoy no los cuenta ni los
// descarta, como ya pasaba con la app Drive. No retienen esa salida ni se pierden, pero
// tampoco se quedan «cerrados»: el diario se cifra con la clave de esa app en ese
// aparato (`offline-cache-<id>`, en su llavero, que ninguna salida borra), así que la
// propia app los sigue leyendo sin sesión, separados por dueño, y los reanuda si esa
// persona vuelve a entrar. «Descartar» desde otra app no los quita del aparato; desde la
// propia app sí se cuentan y se descartan (pendientesPrivados, discardPrivateOwner).
//
// No mira el sistema, y TestConsumidorDeNoMiraElSistemaOperativo lo vigila.
func consumidorDe(scheme, product string) (string, error) {
	if !storage.Product(product) {
		return "", auth.ErrTrabajoSesion
	}
	app, err := aplicacionDeEsquema(scheme)
	if err != nil {
		return "", err
	}
	if app == product {
		return "", nil
	}
	if storage.NativeReturnApp(product, app) == "" {
		return "", ajustes.ErrTrabajoCompartidoNoDisponible
	}
	return app, nil
}

func productoAplicacionNativa(app fyne.App) (string, error) {
	if app == nil {
		return "", auth.ErrTrabajoSesion
	}
	return aplicacionDeEsquema(app.Metadata().Custom["esquema"])
}

// aplicacionNativa is the storage product of this view's native app: the binary's,
// or the section's inside a bundle (secciones.go).
func (s *Suite) aplicacionNativa() (string, error) {
	if s == nil || s.compartida == nil || s.app == nil {
		return "", auth.ErrTrabajoSesion
	}
	return aplicacionDeEsquema(s.esquemaPropio())
}

// aplicacionDeEsquema is the storage product whose native app returns by `scheme`
// (the Hub's data are "hub" and return by `sytue-one`).
func aplicacionDeEsquema(scheme string) (string, error) {
	for _, product := range storage.Products() {
		if scheme == api.Esquema(storage.NativeApp(product)) {
			return product, nil
		}
	}
	return "", auth.ErrTrabajoSesion
}

// AlmacenConsumidor opens only this consumer's encrypted journal. iOS requires
// the approved suite App Group; a per-app preference fallback cannot represent
// closed apps during global logout.
//
// Es el diario de Matrix del consumidor, y en Android sigue cerrado: el intermediario de
// la sesión no lo delega. El Drive de la bóveda, que sí se abre allí desde el
// 2026-12-07 (consumidorDe), no pasa por aquí: su diario es de cada app (DiarioBoveda).
func AlmacenConsumidor(ctx context.Context, consumer string) (*offline.Store, error) {
	if sistemaOperativo == "android" {
		return nil, ajustes.ErrTrabajoCompartidoNoDisponible
	}
	available, err := ajustes.EstadoTrabajoSesionCompartido()
	if err != nil {
		return nil, err
	}
	if !available {
		return nil, ajustes.ErrTrabajoCompartidoNoDisponible
	}
	dir, err := directorioAlmacenConsumidor(consumer)
	if err != nil {
		return nil, err
	}
	return offline.OpenContext(ctx, dir)
}

func directorioAlmacenConsumidor(consumer string) (string, error) {
	if storage.NativeReturnApp("drive", consumer) == "" || consumer == "" {
		return "", auth.ErrTrabajoSesion
	}
	return directorioAlmacenAplicacion(consumer)
}

// Every native app owns one journal directory and its private OS key. This
// registry grants metadata enumeration only, never another app/UID's key access.
func directorioAlmacenAplicacion(app string) (string, error) {
	if !storage.Product(app) {
		return "", auth.ErrTrabajoSesion
	}
	base, err := ajustes.Carpeta()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "private-work", app, "offline"), nil
}

// This catalog enumerates only authorized suite-owned directories. Callers use
// offline metadata operations, without loading another app's encrypted store.

// The process may follow an app-wide physical relocation without keeping old
// HTTP transports pointed at the retired inode. This contains no SDK identity.
type almacenCache struct {
	store       *offline.Store
	dir, source string
}

type almacenPrivado struct {
	ruta      string
	productos []string
	// boveda: es el diario propio de la bóveda directa (diario_boveda.go), no
	// uno de los de Matrix.
	boveda bool
}

// directoriosAlmacenPrivado son todos los diarios privados del dispositivo: los
// de Matrix y, detrás, los de la bóveda directa. Contar pendientes antes de salir
// y descartar con permiso explícito pasan por aquí, así que el diario de la
// bóveda bloquea la salida y se borra con el descarte igual que los de Matrix.
func (s *Suite) directoriosAlmacenPrivado(ctx context.Context) ([]almacenPrivado, error) {
	dirs, err := s.directoriosDiarioMatrix(ctx)
	if err != nil {
		return nil, err
	}
	boveda, err := directoriosDiarioBoveda()
	if err != nil {
		return nil, err
	}
	return append(dirs, boveda...), nil
}

// estadoTrabajoCompartido es ajustes.EstadoTrabajoSesionCompartido. Las pruebas lo
// cambian para ver la salida de un iOS sin App Group, que en el escritorio no existe.
var estadoTrabajoCompartido = ajustes.EstadoTrabajoSesionCompartido

func (s *Suite) directoriosDiarioMatrix(ctx context.Context) ([]almacenPrivado, error) {
	legacy, err := s.directorioCacheActual(ctx)
	if err != nil {
		return nil, err
	}
	dirs := []almacenPrivado{{ruta: legacy, productos: storage.Products()}}
	if sistemaOperativo == "android" {
		return dirs, nil
	}
	available, err := estadoTrabajoCompartido()
	if err != nil {
		return nil, err
	}
	if !available {
		// iOS sin App Group: como Android sin intermediario, los diarios que esta app
		// ve son los suyos. Los de otras apps no los escribe nadie sin el grupo
		// (AlmacenPrivadoAplicacion y AlmacenConsumidor lo exigen), y con el error la
		// salida legada fallaba siempre, también descartando.
		return dirs, nil
	}
	for _, app := range storage.Products() {
		dir, err := directorioAlmacenAplicacion(app)
		if err != nil {
			return nil, err
		}
		if dir == legacy {
			continue
		}
		products := []string{app}
		for _, product := range storage.Products() {
			if storage.NativeReturnApp(product, app) != "" {
				products = append(products, product)
			}
		}
		if _, err := offline.JournalRelocationVisible(ctx, dir); err != nil && slices.ContainsFunc(products, ProductoConMatrix) {
			return nil, err
		}
		// La reubicación del diario de una app que ya no usa Matrix solo la terminaba
		// su fábrica nativa de Matrix (AlmacenPrivadoAplicacion), que desde la 0091 no
		// arranca nadie. Si se quedó a medias o se dañó, no la va a resolver nadie, y
		// con el error cada Salir de cualquier app fallaba, también descartando. Su
		// destino se cuenta y se limpia como un directorio más: lo de Matrix que haya
		// no cuenta y se borra al salir (diario_matrix_retirado.go). Lo de Mail y
		// Rooms sí se termina, y su duda sigue reteniendo la salida.
		if dir != legacy {
			dirs = append(dirs, almacenPrivado{ruta: dir, productos: products})
		}
	}
	return dirs, nil
}

func (s *Suite) contarAlmacenPrivado(ctx context.Context, namespaces ...string) (int, error) {
	dirs, err := s.directoriosAlmacenPrivado(ctx)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, dir := range dirs {
		count, err := offline.CountDirectory(dir.ruta, namespaces...)
		if err != nil {
			return total, err
		}
		total += count
	}
	return total, nil
}

func (s *Suite) directorioCacheActual(ctx context.Context) (string, error) {
	if cached := s.cacheAlmacen.Load(); cached != nil {
		retired, err := offline.JournalRelocationRetired(ctx, cached.source, cached.dir)
		if err != nil {
			return "", err
		}
		if !retired {
			return "", offline.ErrPendingJournal
		}
		return cached.dir, nil
	}
	return directorioAlmacenActivo(ctx)
}

func (s *Suite) cacheReubicada(ctx context.Context) (bool, error) {
	if s.cacheAlmacen.Load() == nil && !almacenAplicacionSeparado {
		return false, nil
	}
	source, err := directorioAlmacen()
	if err != nil {
		return false, err
	}
	active, err := s.directorioCacheActual(ctx)
	return active != source, err
}

// espaciosSinSubir es lo que una persona ha creado y no está en ningún otro sitio: notas y
// grabaciones de Cast. Cerrar sesión lo cuenta y avisa antes de borrarlo.
var espaciosSinSubir = []string{notas.EspacioCapturas, notas.EspacioBorradores, api.EspacioGrabaciones}

// espaciosConTrozos son esos y lo que cuelga de ellos: se guardan y se borran a la vez, pero
// una grabación cuenta una vez y no una por trozo.
var espaciosConTrozos = append(slices.Clone(espaciosSinSubir), api.EspacioTrozosGrabacion)

// After relocation, legacy Notes queues follow the same account boundary as
// native journals. Another person's retained drafts are never a logout wipe.
//
// Sin organización también: las capturas de esa persona tienen dueño propio
// (`sujeto/`, dueñoNotas), y contar las de todas las cuentas retenía su salida por lo
// de otras (decisión del dueño, 2026-12-07). Sin persona no hay nada suyo que contar.
// Solo la cola de siempre sin reubicar se cuenta entera: no lleva dueño separable y
// vaciarAlmacenCon la borra al salir.
func (s *Suite) pendientesLegados(ctx context.Context, identity auth.IdentitySnapshot) (int, error) {
	moved, err := s.cacheReubicada(ctx)
	if err != nil {
		return 0, err
	}
	dirs, err := s.directoriosAlmacenPrivado(ctx)
	if err != nil {
		return 0, err
	}
	total := 0
	for index, dir := range dirs {
		var count int
		switch {
		case index == 0 && !moved:
			count, err = offline.CountDirectory(dir.ruta, espaciosSinSubir...)
		case identity.Subject == "":
			continue
		default:
			count, err = offline.CountDirectoryOwner(dir.ruta, identity.Subject+"/"+identity.Organization, espaciosSinSubir...)
		}
		if err != nil {
			return total, err
		}
		total += count
	}
	return total, nil
}
