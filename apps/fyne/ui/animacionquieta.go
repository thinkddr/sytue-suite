// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"time"

	"fyne.io/fyne/v2"
)

// AnimacionQuieta se llama desde el paso de una animación para decir que en ese rato no va
// a cambiar nada: el bucle de la app puede dormir en vez de despertar en cada fotograma del
// monitor. Es para el parpadeo de un cursor, que cambia dos veces por segundo y dura lo que
// dure el foco: sin esto, una app en la que se está escribiendo despertaba 60 veces por
// segundo (o las de un monitor de 144 Hz) para no pintar nada.
//
// No hace falta acertar: como mucho se queda corto, y entonces hay un paso de más. Pasarse
// retrasa el cambio, así que se redondea hacia abajo.
//
// Lo ofrece el driver de nuestro Fyne (`HoldAnimation`), que no es parte de `fyne.Driver`;
// con uno que no lo tenga —el de las pruebas— la animación sigue a cada fotograma.
func AnimacionQuieta(d time.Duration) {
	if quieta, ok := fyne.CurrentApp().Driver().(interface{ HoldAnimation(time.Duration) }); ok {
		quieta.HoldAnimation(d)
	}
}
