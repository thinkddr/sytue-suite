// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

// NoMolestar dice si la persona ha pedido al sistema silencio: No molestar de GNOME y
// Plasma, el Asistente de concentración de Windows o una presentación en marcha. El sistema
// ya se calla los avisos él solo; esto es para lo que suena por su cuenta, como el timbre
// de una llamada. Ante la duda, no: es peor perder una llamada que oírla.
func NoMolestar() bool { return noMolestar() }
