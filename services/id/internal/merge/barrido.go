// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package merge

import (
	"context"
	"slices"
)

// BARRER LO QUE LLEGÓ TARDE, ANTES DE PARAR (segunda revisión de D2, 2026-12-13).
//
// Mientras se mueven los dieciséis servicios, el origen sigue en uso: sus personas
// entran por él hasta que se mueve la identidad. Lo que escriben en un servicio ya
// movido se queda detrás, y la verificación final lo encuentra. Mucho de eso lo
// crean los propios servicios sin que nadie haga nada: la cuota y la raíz del Drive
// en cada petición de WebDAV, el calendario por defecto, la presencia del Hub en
// cada latido. Con alguien conectado, es casi seguro que algo nace en esos minutos.
//
// Antes, cualquier resto paraba la fusión en el acto y había que reanudarla a mano;
// y en la reanudación volvía a pasar lo mismo, porque mientras el origen siguiera en
// uso la fila volvía a nacer. Ahora, antes de parar, se vuelven a mover SOLO los
// servicios con restos —con su gancho platform_merge_prepare, que junta lo que el
// servicio crea solo— y se vuelve a verificar todo, hasta rondasDeBarrido veces. Cada
// ronda mueve muy poco, así que el hueco en el que algo puede volver a nacer es mucho
// más corto que la pasada entera.
//
// Lo que no cambia:
//   - la verificación que da paso a la identidad es siempre una entera (verificar),
//     justo antes de moverla: barrer no se salta ningún servicio;
//   - un choque que ningún gancho sabe juntar falla igual que en la primera pasada
//     (MoveService devuelve su 23505), y la fusión se para con la admisión cerrada;
//   - si tras las rondas sigue habiendo restos, algo escribe en el origen todo el
//     rato: la fusión se para y se dice qué queda, como antes. Eso lo tiene que mirar
//     una persona; repetir sin fin no lo arregla.

// rondasDeBarrido: cuántas veces se vuelve a mover y a verificar antes de parar.
const rondasDeBarrido = 3

// Barrer vuelve a mover los servicios con restos y vuelve a verificar, hasta
// rondasDeBarrido veces o hasta que no quede nada. Devuelve lo que sigue quedando
// tras la última verificación (vacío si se ha barrido todo).
//
// `mover` es lo mismo que la pasada principal hace con cada servicio (MoveService,
// con lo que el llamador anote, audite o imprima), y `verificar` la verificación
// entera (Verify o VerifyOwned). Van como funciones para que la fusión de la consola
// y `id rename-org` barran igual sin copiar el bucle, y para poder probarlo sin
// dieciséis bases.
//
// `antes`, si no es nil, recibe los restos de cada verificación antes de barrerlos:
// es lo que la fusión deja en el registro de plataforma, ronda a ronda.
func Barrer(ctx context.Context, restos []Leftover,
	mover func(ctx context.Context, svc string) error,
	verificar func(ctx context.Context) ([]Leftover, error),
	antes func(ronda int, restos []Leftover),
) ([]Leftover, error) {
	for ronda := 1; len(restos) > 0 && ronda <= rondasDeBarrido; ronda++ {
		if antes != nil {
			antes(ronda, restos)
		}
		for _, svc := range serviciosConRestos(restos) {
			if err := ctx.Err(); err != nil {
				return restos, err
			}
			if err := mover(ctx, svc); err != nil {
				return restos, err
			}
		}
		var err error
		if restos, err = verificar(ctx); err != nil {
			return nil, err
		}
	}
	return restos, nil
}

// serviciosConRestos son los servicios de `restos`, sin repetir y en el orden de
// Services: el mismo orden que la pasada principal, para que el progreso guardado y
// el registro cuenten la misma historia.
func serviciosConRestos(restos []Leftover) []string {
	out := []string{}
	for _, svc := range Services {
		if slices.ContainsFunc(restos, func(r Leftover) bool { return r.Service == svc }) {
			out = append(out, svc)
		}
	}
	return out
}
