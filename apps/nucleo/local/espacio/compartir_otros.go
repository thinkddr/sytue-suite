// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android

package espacio

// paresMovil es nil fuera de Android: en el escritorio todas las apps leen la misma
// carpeta, y en iOS la comparten por el App Group (o, sin él, cada una tiene la suya).
func paresMovil() pares { return nil }
