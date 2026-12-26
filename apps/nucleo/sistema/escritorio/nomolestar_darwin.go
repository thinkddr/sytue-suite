// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

// Saber si hay un modo de Concentración puesto pide un derecho que da de alta Apple
// (`INFocusStatusCenter`) y el permiso de la persona. Sin él se contesta que no: los avisos
// los calla el sistema igual, y solo suena lo que suena por su cuenta.
func noMolestar() bool { return false }
