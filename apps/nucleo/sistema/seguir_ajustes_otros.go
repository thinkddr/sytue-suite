// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !(darwin && !ios && cgo) && !(linux && !android) && !windows

package sistema

import "errors"

func alCambiarAjustes(func()) (parar func(), err error) { return nil, errors.ErrUnsupported }

func escalaTexto() float32 { return 1 }
