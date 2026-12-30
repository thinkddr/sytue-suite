//go:build !linux && !darwin

// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import "errors"

func enFichero(int) (datos []byte, soltar func(), err error) { return nil, nil, errors.ErrUnsupported }
