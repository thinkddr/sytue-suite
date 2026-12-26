// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import (
	"math"
	"sync"
)

// SeguirEnFondo pide al sistema que deje terminar lo que la app tiene en marcha aunque
// pase a segundo plano: en iOS, `beginBackgroundTask` (unos 30 s, lo que iOS decida);
// en los demás, nada. Devuelve con qué avisar de que ya ha terminado, que se puede llamar
// más de una vez. Es para acabar UNA subida a medias, no para trabajar en segundo plano:
// eso es la tarea de refresco (apps/fyne/sesion).
func SeguirEnFondo(nombre string) (terminar func()) { return seguirEnFondo(nombre) }

// # Los ajustes del sistema que cambian con la app abierta
//
// Contraste, movimiento y tamaño de texto se preguntan una vez, y otra cada vez que el
// sistema avisa de un cambio ([AlCambiarAjustes] y, detrás, [Releer]).

var (
	contraste  = respuesta[bool]{preguntar: masContraste}
	movimiento = respuesta[bool]{preguntar: menosMovimiento}
	escala     = respuesta[float32]{preguntar: func() float32 { return acotarEscala(escalaTexto()) }}
)

// respuesta es lo que el sistema contesta a una pregunta, guardado: preguntarlo cuesta un
// proceso o una vuelta de D-Bus, y se mira en cada repintado.
type respuesta[T comparable] struct {
	preguntar func() T

	mu     sync.Mutex
	sabida bool
	// fijada la ha puesto una prueba: entonces el sistema no pinta nada.
	fijada bool
	valor  T
}

func (r *respuesta[T]) leer() T {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.sabida {
		r.valor, r.sabida = r.preguntar(), true
	}
	return r.valor
}

// releer vuelve a preguntar y dice si ha cambiado. Lo que nadie ha preguntado aún no
// cambia: nadie ha pintado con ello.
func (r *respuesta[T]) releer() bool {
	r.mu.Lock()
	callar := !r.sabida || r.fijada
	r.mu.Unlock()
	if callar {
		return false
	}
	// Sin el cerrojo: la respuesta puede tardar un segundo, y mientras se pinta con la vieja.
	v := r.preguntar()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.valor == v {
		return false
	}
	r.valor = v
	return true
}

func (r *respuesta[T]) fijar(v T) (restaurar func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	antes, fijada := r.valor, r.fijada
	r.valor, r.sabida, r.fijada = v, true, true
	return func() {
		// `sabida` se queda: si nadie había preguntado, vale el valor cero y no el de la
		// máquina que corre la prueba.
		r.mu.Lock()
		defer r.mu.Unlock()
		r.valor, r.fijada = antes, fijada
	}
}

// AlCambiarAjustes llama a `f`, en su propia rutina, cuando el sistema avisa de que ha
// cambiado alguno de esos ajustes. No dice cuál, ni asegura que sea uno de los nuestros:
// para eso está [Releer]. `parar` deja de escuchar.
func AlCambiarAjustes(f func()) (parar func(), err error) { return alCambiarAjustes(f) }

// EscalaTexto es cuánto más grande quiere la persona el texto en TODO el sistema: 1 es lo
// normal, y nunca más de 2. Windows: Accesibilidad → Tamaño del texto; Linux: el
// `text-scaling-factor` de GNOME. macOS no tiene ese ajuste y contesta 1.
func EscalaTexto() float32 { return escala.leer() }

// FijarEscalaTexto pone la respuesta de EscalaTexto en las pruebas, como
// [FijarMenosMovimiento].
func FijarEscalaTexto(v float32) (restaurar func()) { return escala.fijar(v) }

// acotarEscala no achica nunca (la suite ya mide sus textos al mínimo que se lee) ni pasa
// del doble, que es donde las barras dejan de caber en la ventana.
func acotarEscala(v float32) float32 {
	if math.IsNaN(float64(v)) || v < 1 {
		return 1
	}
	return min(v, 2)
}

// Releer vuelve a preguntar al sistema el contraste, el movimiento y el tamaño de texto, y
// dice si algo ha cambiado: solo entonces hace falta repintar.
func Releer() (cambio bool) {
	c, m, e := contraste.releer(), movimiento.releer(), escala.releer()
	return c || m || e
}
