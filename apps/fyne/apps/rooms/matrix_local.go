// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build edicionlocal

package rooms

// Sytue Office no tiene el cifrado de extremo a extremo de la suite: sus cuentas Matrix
// van sin cifrar por `nucleo/local/chat` y `local/apps/rooms` deja `Sala.Cifrado` en nil.
// Esto es lo que la pantalla compartida nombra de matrix.go, sin el panel de dispositivos
// (`cifrado`), la sesión de la suite, el cliente de Matrix ni `nucleo/auth`, que con él
// entrarían en el binario (TestLasAppsLocalesNoEnlazanCifradoNiMatrix y
// TestAuthNoEntraEnLasApps, en local/guardian_test.go).

// Cifrado no tiene nada en la edición: nadie lo crea.
type Cifrado struct{}

func (*Cifrado) siSinVerificar(error) {}

// Preparando es el del panel de dispositivos: sin él, nada se está abriendo.
func (*Cifrado) Preparando() bool { return false }

// AbrirPanel es el del panel de dispositivos, que en la edición no existe.
func (*Cifrado) AbrirPanel() {}

// rechazadoPorCifrado: sin el servicio cifrado de la suite, nadie rechaza una búsqueda
// por estar cifrada (el 409 del servicio lo sigue mirando cifradoImpideBuscar).
func rechazadoPorCifrado(error) bool { return false }
