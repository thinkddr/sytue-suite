// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !cgo

package matrix

import (
	"errors"

	"go.mau.fi/util/dbutil"
)

// openDeviceStore needs SQLite, and with it cgo, as every app does. Without cgo the package
// is only type-checked (`make fyne-cmd-check`).
func openDeviceStore(string) (*dbutil.Database, error) {
	return nil, errors.New("matrix: the device store needs cgo")
}
