// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build unix

package main

import "syscall"

// cambiarUmask pone la umask del proceso y devuelve la anterior.
func cambiarUmask(mascara int) int { return syscall.Umask(mascara) }
