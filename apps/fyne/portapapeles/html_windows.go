// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package portapapeles

import npp "git.sytue.eu/sytue/one/apps/nucleo/sistema/portapapeles"

// nombreHTML es el formato registrado con el que Windows lleva el HTML (CF_HTML), con una
// cabecera de desplazamientos.
const nombreHTML = "HTML Format"

func aHTMLDelSistema(html string) []byte { return npp.ACFHTML(html) }
