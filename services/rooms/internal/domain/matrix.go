// SPDX-License-Identifier: Apache-2.0
package domain

import (
	"errors"
	"fmt"
)

const MatrixControllerLocalpart = "rooms_controller"

const (
	MatrixEncryption = "m.megolm.v1.aes-sha2"
	LegacyEncryption = "legacy"
)

var (
	ErrMatrixUnavailable = errors.New("rooms: encrypted messaging unavailable")
	ErrEncryptedRequired = errors.New("rooms: client-side encrypted event required")
	// ErrRecoveryEscrowRetired: la custodia en claro con KEK (ADR 0081) ya no
	// admite claves nuevas; las claves van envueltas en el dispositivo (ADR 0082).
	ErrRecoveryEscrowRetired = errors.New("rooms: recovery key escrow retired")
	// ErrMatrixStorageRetired: Rooms ya no honra la autoridad de Matrix de este
	// producto (ADR 0087, entrega 5: hoy solo `mail`, detrás de
	// SYTUE_MAIL_SIN_MATRIX). Un ámbito que solo tiene la de Matrix tiene que pasar
	// a la bóveda; en la API es el 409 `storage_matrix_retired`.
	ErrMatrixStorageRetired = errors.New("rooms: Matrix storage authority retired for this product")
	// ErrMatrixStorageProductRetired: el producto dejó Matrix (ADR 0091) y Rooms ya
	// no le abre su almacenamiento: ni usuario ni salas, ni login nativo, ni corte de
	// identidad, ni autoridad. Solo siguen Mail y Rooms (storage.ProductosConMatrix)
	// y, mientras las apps nativas ya publicadas no tengan otra salida, drive, docs,
	// sheets y slides (storage.ProductosConMatrixEnAppsPublicadas).
	// En la API es el 410 `private_storage_matrix_retired`, el mismo que el comienzo
	// de la copia en los servicios de registros.
	//
	// No envuelve a ErrMatrixStorageRetired a propósito: esa es la retirada de Mail
	// por la bóveda, con su 409 y su mensaje («vacía y pasa a la bóveda»), que a un
	// producto retirado no le sirve de nada.
	ErrMatrixStorageProductRetired = errors.New("rooms: Matrix storage retired for this product")
	// ErrMatrixIdentityDenied: el espejo que Rooms guarda del ciclo de vida de la
	// cuenta (matrix_identity_access, matrix_tenant_access) la tiene denegada. Es
	// un ErrForbidden (errors.Is) para todo lo de Matrix; tiene nombre propio
	// porque la autoridad del correo de la bóveda no depende de ese espejo, sino de
	// la comprobación en vivo contra Sytue ID (store/autoridad_sin_espejo.go).
	ErrMatrixIdentityDenied = fmt.Errorf("rooms: Matrix identity denied by the account lifecycle mirror: %w", ErrForbidden)
)

// MatrixEventRef identifies ciphertext in Matrix. It contains no content or keys.
type MatrixEventRef struct {
	RoomID  string `json:"room_id"`
	EventID string `json:"event_id"`
}
