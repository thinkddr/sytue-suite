// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import "time"

// PonerHoraLocal pone en `time.Local` la zona horaria del teléfono. Se llama al abrir la app,
// antes de enseñar o leer una hora, y al volver a ella: entretanto se puede haber viajado.
//
// En un escritorio Go la lee sola y esto no hace nada. En un teléfono no:
//
//   - en iOS `time.Local` es UTC (`initLocal` de Go no pregunta a nadie), así que toda hora
//     salía con el desfase de menos y un recordatorio «a las 9:00» avisaba a las 10:00 o a las
//     11:00 de Madrid;
//   - en Android Fyne pone el desfase que hubiera AL ARRANCAR, con un nombre que no es el de
//     una zona («CEST», «GMT-03:00»): sin el cambio de hora, lo apuntado en marzo para abril
//     salía una hora corrido, y el servicio no entendía la zona de una repetición.
func PonerHoraLocal() { ponerZona(zonaDelTelefono()) }

// ponerZona pone la zona de ese nombre o, si no se conoce, la fija de `desfase` segundos: las
// horas de hoy bien, sin su cambio de hora. Sin nombre se queda la que hubiera.
func ponerZona(nombre string, desfase int) {
	if nombre == "" || nombre == time.Local.String() {
		return
	}
	zona, err := time.LoadLocation(nombre)
	if err != nil {
		zona = time.FixedZone("Local", desfase) // «Local»: su nombre lo busca ZonaIANA
	}
	time.Local = zona
}
