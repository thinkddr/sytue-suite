// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Lo que se DECIDE con lo que dice Windows: qué significa cada mensaje y qué se le da. Va
// sin etiqueta de sistema para que se pruebe en cualquiera; los `*_windows.go` de al lado
// solo preguntan y ejecutan.

// argumentoDeEnlace es un enlace propio como argumento de un acceso directo: entre comillas
// y sin nada dentro que las cierre, para que llegue entero y no se parta en dos.
func argumentoDeEnlace(url string) string {
	return `"` + strings.NewReplacer(`"`, "%22", " ", "%20", `\`, "%5C").Replace(url) + `"`
}

// ---- Suspender y bloquear ----

// Los mensajes de Windows y lo que traen.
const (
	wmPowerBroadcast    = 0x0218
	wmWtsSessionChange  = 0x02B1
	pbtSuspend          = 0x4
	pbtResumeSuspend    = 0x7
	pbtResumeAutomatic  = 0x12
	wtsSessionBloqueada = 0x7
	wtsSessionLibre     = 0x8
)

// sucesoDeMensaje traduce un mensaje de Windows; `ok` es falso si no es de estos.
func sucesoDeMensaje(mensaje uint32, w uintptr) (s SucesoEquipo, ok bool) {
	switch {
	case mensaje == wmPowerBroadcast && w == pbtSuspend:
		return Suspende, true
	case mensaje == wmPowerBroadcast && (w == pbtResumeAutomatic || w == pbtResumeSuspend):
		return Reanuda, true
	case mensaje == wmWtsSessionChange && w == wtsSessionBloqueada:
		return Bloquea, true
	case mensaje == wmWtsSessionChange && w == wtsSessionLibre:
		return Desbloquea, true
	}
	return 0, false
}

// ---- No molestar ----

// callaEnWindows dice si con ese estado (QUERY_USER_NOTIFICATION_STATE) no se suena.
// `propia` es que la ventana de delante es de esta app: a pantalla completa está quien ve
// una reunión de Rooms, y a esa persona sí le suena la llamada que entra.
func callaEnWindows(estado int32, propia bool) bool {
	switch estado {
	case 4, 6: // configuración de presentación, y la primera hora de una cuenta nueva
		return true
	case 2, 3: // algo a pantalla completa: una presentación, una película o un juego
		return !propia
	}
	// Bloqueado o con salvapantallas (1) sí suena: quizá esté al lado.
	return false
}

// ---- Arrastrar fuera ----

// rutasParaSoltar son las de esos ficheros si están en el disco con el nombre que se les
// pide. El Explorador copia cada uno con el que tenga: si no coincide, no vale.
func rutasParaSoltar(f []FicheroFuera) ([]string, bool) {
	rutas := make([]string, 0, len(f))
	for _, x := range f {
		if !filepath.IsAbs(x.Ruta) || filepath.Base(x.Ruta) != x.nombreFuera() {
			return nil, false
		}
		if _, err := os.Stat(x.Ruta); err != nil {
			return nil, false
		}
		rutas = append(rutas, filepath.Clean(x.Ruta))
	}
	return rutas, len(rutas) > 0
}

// ---- Los mandos de reproducción ----

// Los botones de SMTC que se atienden (SystemMediaTransportControlsButton).
const (
	botonReproducir = 0
	botonPausar     = 1
	botonParar      = 2
)

// mandoDeBoton es lo que hace un botón de los mandos del sistema; nil si no hace nada.
// Parar es pausar: lo que se ve sigue ahí.
func mandoDeBoton(m MandosDeMedio, boton int32) func() {
	switch boton {
	case botonReproducir:
		return m.Reproducir
	case botonPausar, botonParar:
		return m.Pausar
	}
	return nil
}

// posicionTras es por dónde va lo que suena `paso` después de haberlo dicho.
func posicionTras(m Medio, paso time.Duration) time.Duration {
	p := m.Posicion
	if !m.Pausado {
		p += time.Duration(float64(paso) * m.Velocidad)
	}
	if m.Duracion > 0 {
		p = min(p, m.Duracion)
	}
	return max(p, 0)
}

// tics es una duración como la cuenta WinRT: en cientos de nanosegundos, y nunca negativa.
func tics(d time.Duration) int64 { return int64(max(d, 0) / 100) }

// deTics es la inversa. Una que no cabe en Duration se queda en el máximo: quien busca ya
// la acota a lo que dura.
func deTics(t int64) time.Duration {
	if t > math.MaxInt64/100 {
		return math.MaxInt64
	}
	return time.Duration(max(t, 0)) * 100
}
