// SPDX-License-Identifier: Apache-2.0
package ajustes

// Separate Android app UIDs require the trusted session broker's witness and
// work leases when shared session is enabled. When disabled (`runtime_enabled: false`),
// each app has its own isolated session and local witness/locks.
func TrabajoSesionCompartidoDisponible() bool {
	disponible, err := EstadoTrabajoSesionCompartido()
	return err == nil && disponible
}
