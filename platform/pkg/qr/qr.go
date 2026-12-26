// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package qr da el QR en PNG a los servicios: el URI otpauth:// del enrolamiento TOTP de
// Sytue ID y el QR tributario de VERI*FACTU del ERP. El codificador es el del núcleo
// (apps/nucleo/codigos), que lo comparte con los campos de código de barras de CertiPDF.
package qr

import "git.sytue.eu/sytue/one/apps/nucleo/codigos"

// PNG es codigos.PNG: nivel M y hasta la versión 10. Si el texto no cabe, da error.
func PNG(text string) ([]byte, error) { return codigos.PNG(text) }
