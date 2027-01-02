// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !(linux || darwin || windows)

package escritorio

func retirar(string, []string) error      { return ErrNoDisponible }
func programar(Programado) error          { return ErrNoDisponible }
func desprogramar(string, []string) error { return ErrNoDisponible }
func permisoDeAvisos() Permiso            { return PermisoDesconocido }
func abrirAjustesDeAvisos(string) error   { return ErrNoDisponible }
