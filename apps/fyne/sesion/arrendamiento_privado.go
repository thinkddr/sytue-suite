// SPDX-License-Identifier: Apache-2.0
package sesion

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// ArrendamientoTrabajoPrivado binds a single application cycle to the persistent
// native witness. A new Android broker always supplies durable dirty/reporting;
// no nil callback or per-app file can substitute for that authority.
func ArrendamientoTrabajoPrivado(witness auth.TestigoTrabajo, scope storage.Scope) offline.WorkLease {
	var initialize sync.Mutex
	var acquire offline.WorkLease
	return func(ctx context.Context) (func(), error) {
		if !scope.Valid() {
			return nil, auth.ErrTrabajoSesion
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := witness.Validar(); err != nil {
			return nil, err
		}
		initialize.Lock()
		if acquire == nil {
			control, native, err := ajustes.TrabajoSesionNativo(ctx, witness.Almacen, witness.Acceso)
			if err != nil {
				initialize.Unlock()
				return nil, err
			}
			if native && control == nil {
				initialize.Unlock()
				return nil, ajustes.ErrProtocoloTrabajoSesion
			}
			if native {
				acquire = control.ArrendamientoPrivado(scope, metadatosPrivadosUID())
			} else {
				acquire = witness.Compartido
			}
		}
		fixed := acquire
		initialize.Unlock()
		return fixed(ctx)
	}
}

// ArrendamientoTrabajoPrivado checks the original identity around the shared
// lease. It does not retain a Session mutex while waiting for work or doing IO.
func (s *Suite) ArrendamientoTrabajoPrivado(witness auth.TestigoTrabajo, scope storage.Scope) offline.WorkLease {
	acquire := ArrendamientoTrabajoPrivado(witness, scope)
	check := func() error {
		if s == nil || s.Sesion == nil || s.almacen == nil || witness.Almacen != s.almacen.Identificador() || !scope.Valid() {
			return auth.ErrTrabajoSesion
		}
		identity := s.Sesion.SnapshotActionIdentity().Identity
		if identity.Subject != scope.Subject || identity.Organization != scope.Tenant || identity.IdentidadSesion() != witness.Acceso.Identidad {
			return auth.ErrTrabajoSesion
		}
		return nil
	}
	return func(ctx context.Context) (func(), error) {
		if err := check(); err != nil {
			return nil, err
		}
		release, err := acquire(ctx)
		if err != nil {
			return nil, err
		}
		if err := check(); err != nil {
			release()
			return nil, err
		}
		return release, nil
	}
}

func metadatosPrivadosUID() ajustes.MetadatosTrabajoNativo {
	return ajustes.MetadatosTrabajoNativo{Contar: contarAmbitoPrivadoUID, Desechar: descartarAmbitoPrivadoUID}
}

func namespacesPrivadosUID(scope storage.Scope, staging bool) []string {
	namespaces := storage.PrivateJournalNamespaces(scope.Product)
	if staging {
		namespaces = append(namespaces, storage.PrivateStagingNamespaces(scope.Product)...)
	}
	return append(namespaces, storage.PendingUploadsNamespace)
}

// diariosAmbitoPrivadoUID son los diarios de esta app donde puede haber trabajo de
// `product`, para el intermediario de Android. En Android cada app tiene su carpeta, así
// que los de las demás apps no existen aquí y cuentan como vacíos; lo de cada una lo
// cuenta y lo borra ella.
//
//   - El de Matrix, al contar, solo si el producto sigue en él: lo de uno que ya no lo
//     usa no se enviará nunca, y para el intermediario no está pendiente, igual que para
//     pendientesPrivados (diario_matrix_retirado.go). Al desechar, siempre.
//   - Los de la bóveda directa, sueltos y de un conjunto (diario_boveda.go), solo con
//     `avisado` (D10) y si el producto la usa (ProductoConDiarioBoveda): al contar, si el
//     intermediario avisa de ese producto en cualquier salida; al desechar, si el
//     descarte lo pidió una salida que avisó de él y llegó a cerrarse
//     (ajustes.MetadatosTrabajoNativo). Uno anterior a D10 no avisa de Drive: contarle
//     las subidas de Photos dejaría que «Descartar» las borrara sin haber avisado.
func diariosAmbitoPrivadoUID(product string, avisado, desechar bool) ([]string, error) {
	var dirs []string
	if desechar || ProductoConMatrix(product) {
		dir, err := directorioAlmacen()
		if err != nil {
			return nil, err
		}
		dirs = append(dirs, dir)
	}
	if !avisado || !ProductoConDiarioBoveda(product) {
		return dirs, nil
	}
	boveda, err := directoriosDiarioBoveda()
	if err != nil {
		return nil, err
	}
	for _, diario := range boveda {
		if slices.Contains(diario.productos, product) {
			dirs = append(dirs, diario.ruta)
		}
	}
	return dirs, nil
}

// contarDiariosUID suma lo de `owner` en esos diarios. Lee solo rutas cifradas; un
// error es un error, nunca un cero.
func contarDiariosUID(dirs []string, owner string, namespaces []string) (int, error) {
	total := 0
	for _, dir := range dirs {
		count, err := offline.CountDirectoryOwner(dir, owner, namespaces...)
		if err != nil {
			return total, err
		}
		total += count
	}
	return total, nil
}

// contarAmbitoPrivadoUID es lo que esta app tiene pendiente de `scope`, para el
// intermediario de Android: su diario de Matrix y, si el intermediario avisa de ese
// producto (D10), los de la bóveda. Hasta D10 solo contaba el de Matrix, y las subidas
// de la bóveda de Photos, PDF, la ofimática, Mail o la app Drive no avisaban al salir
// desde otra app.
func contarAmbitoPrivadoUID(scope storage.Scope, avisado bool) (int, error) {
	if !scope.Valid() {
		return 0, auth.ErrTrabajoSesion
	}
	dirs, err := diariosAmbitoPrivadoUID(scope.Product, avisado, false)
	if err != nil {
		return 0, err
	}
	owner := scope.Tenant + "\x00" + scope.Subject + "\x00" + scope.Product
	return contarDiariosUID(dirs, owner, namespacesPrivadosUID(scope, false))
}

// descartarAmbitoPrivadoUID borra lo de `scope` de los diarios de esta app, también lo
// que guarda de paso, y comprueba que no queda nada. En Android lo llama la propia app
// al aplicar el descarte que pidió una salida desde otra (ajustes.PrepararAmbito), con
// `avisado` según lo que esa salida avisó; y al salir ella descartando, con todo, que su
// propio aviso cuenta sus diarios (pendientesPrivados).
func descartarAmbitoPrivadoUID(ctx context.Context, scope storage.Scope, avisado bool) error {
	if !scope.Valid() {
		return auth.ErrTrabajoSesion
	}
	dirs, err := diariosAmbitoPrivadoUID(scope.Product, avisado, true)
	if err != nil {
		return err
	}
	owner := scope.Tenant + "\x00" + scope.Subject + "\x00" + scope.Product
	namespaces := namespacesPrivadosUID(scope, true)
	for _, dir := range dirs {
		if err := offline.DiscardDirectoryOwnerContext(ctx, dir, owner, namespaces...); err != nil {
			return err
		}
	}
	count, err := contarDiariosUID(dirs, owner, namespaces)
	if err != nil || count != 0 {
		return errors.Join(ErrTrabajoPendiente, err)
	}
	return ctx.Err()
}

// pendientesTrabajoNativo reads only broker metadata. UI snapshots have no
// operation context and bound this local query to one second.
//
//nolint:contextcheck // Native UI counters have an independent bounded metadata deadline.
func (s *Suite) pendientesTrabajoNativo(identity auth.IdentitySnapshot) (int, bool, error) {
	if s.almacen == nil || identity.IdentidadSesion() == "" {
		return 0, false, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	access, err := ajustes.LeerAccesoSesionCon(ctx, s.almacen.Identificador())
	if err != nil {
		return 0, true, err
	}
	if !access.Activo || access.Identidad != identity.IdentidadSesion() {
		return 0, true, auth.ErrTrabajoSesion
	}
	control, native, err := ajustes.TrabajoSesionNativo(ctx, s.almacen.Identificador(), access)
	if err != nil || !native {
		return 0, native, err
	}
	state, err := control.Resumen(ctx, nil, identity.Organization != "")
	count := state.Pendientes
	if state.Incierto && count == 0 {
		count = 1
	}
	return count, true, err
}
