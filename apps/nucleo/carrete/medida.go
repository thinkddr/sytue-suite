// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package carrete

// esMedida lee la propiedad `Metered` de NetworkManager (`NMMetered`): 1 es sí y 3, que lo
// supone por cómo es la red —la que reparte un teléfono—. 0 es que no lo sabe, y 2 y 4, no.
func esMedida(n uint32) bool { return n == 1 || n == 3 }
