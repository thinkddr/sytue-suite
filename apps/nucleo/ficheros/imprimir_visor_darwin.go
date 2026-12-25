// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && (!cgo || tienda)

package ficheros

// En la Mac App Store el panel necesita un derecho que la app no declara
// (`com.apple.security.print`): sin él no imprime, y se va al visor.
func panelImprimir(string) bool { return false }
