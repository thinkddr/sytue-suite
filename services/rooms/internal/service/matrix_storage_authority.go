// SPDX-License-Identifier: Apache-2.0
package service

import (
	"context"
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

// productoConMatrix es la puerta del almacenamiento de Matrix por producto (ADR
// 0091): solo Mail y Rooms siguen en Matrix (storage.ProductosConMatrix). A los
// demás, Rooms no les crea ni reanuda usuario ni salas, no les inicia el login
// nativo, no les hace el corte de identidad ni ejerce de autoridad. Era la puerta
// por la que una app antigua volvía a meter a alguien en Matrix, y por la que el
// receptor antiguo del Hub confirmaba un aviso, que se borraba del servidor y
// quedaba solo en Matrix. Rechazado, el aviso se queda en el Hub y vuelve al soltar.
//
// Hay una excepción que no es de Matrix sino de las apps ya publicadas
// (storage.ProductosConMatrixEnAppsPublicadas: drive, docs, sheets y slides). La
// v4.0.26 los abre en Matrix en estados de los que no sale sin él, y nada del
// servidor la saca: el diario de Matrix de Drive del dispositivo, o la fuente
// congelada de la ofimática, cuya única salida es «Soltar» en el panel de Matrix.
// Cerrárselos dejaría ese dispositivo en «Reintentar» sin salida, y en Drive
// atascaría también lo pendiente de la bóveda, que no es de Matrix. Se les abre
// como antes hasta que esas apps se puedan actualizar a una versión con la fase A.
//
// Se llama antes de preguntar a Sytue ID, a la base o a Synapse. Cada rechazo, y
// cada paso por la excepción, se registra con el producto y la operación, sin la
// persona ni la organización: es la señal de que ya nadie llama y se puede retirar
// lo que queda (la excepción, y luego la fase C3). Un producto que no es del
// catálogo sigue siendo una entrada inválida.
func productoConMatrix(ctx context.Context, product, operacion string) error {
	if !storage.Product(product) {
		return domain.ErrInvalidInput
	}
	if storage.ProductoConMatrix(product) {
		return nil
	}
	if storage.ProductoConMatrixEnAppsPublicadas(product) {
		log.From(ctx).Info("rooms: almacenamiento de Matrix abierto solo por las apps ya publicadas", "product", product, "op", operacion)
		return nil
	}
	log.From(ctx).Info("rooms: almacenamiento de Matrix retirado para este producto", "product", product, "op", operacion)
	return domain.ErrMatrixStorageProductRetired
}

func (s *Service) matrixAuthorityScope(ctx context.Context, actor, product string) error {
	return s.ambitoDeAutoridad(ctx, actor, product, false)
}

// ambitoDeLaBoveda es matrixAuthorityScope para lo que también sirve a la bóveda
// del correo: la lectura de la autoridad y la verificación de sus pruebas y
// recibos. La comprobación en vivo contra Sytue ID corta igual (una cuenta de baja
// o fuera de la organización no pasa); el espejo de Matrix denegado no corta
// aquí, porque lo vuelve a mirar el store, que solo lo salta en lo que no es de
// Matrix (store/autoridad_sin_espejo.go).
func (s *Service) ambitoDeLaBoveda(ctx context.Context, actor, product string) error {
	return s.ambitoDeAutoridad(ctx, actor, product, true)
}

func (s *Service) ambitoDeAutoridad(ctx context.Context, actor, product string, espejoEnElStore bool) error {
	tenant, err := tenancy.From(ctx)
	scope := storage.Scope{Tenant: tenant.Slug, Subject: actor, Product: product}
	if s == nil || s.pstore == nil || s.matrix == nil {
		return domain.ErrMatrixUnavailable
	}
	if err != nil || !scope.Valid() {
		return domain.ErrInvalidInput
	}
	if err := productoConMatrix(ctx, product, "autoridad"); err != nil {
		return err
	}
	if err := s.matrixNativeActor(ctx, actor); err != nil {
		// matrixNativeActor mira el espejo después de Sytue ID: si lo que falla es
		// el espejo, Sytue ID ya dijo que sí.
		if espejoEnElStore && errors.Is(err, domain.ErrMatrixIdentityDenied) {
			return nil
		}
		return err
	}
	return nil
}

func (s *Service) MatrixStorageAuthority(ctx context.Context, actor, product string) (matrixproof.Authority, error) {
	if err := s.ambitoDeLaBoveda(ctx, actor, product); err != nil {
		return matrixproof.Authority{}, err
	}
	return s.pstore.MatrixStorageAuthority(ctx, actor, product)
}

func (s *Service) MatrixRootChallenge(ctx context.Context, actor, product, epoch string, target storage.PublicationTarget) (matrixproof.RootChallenge, error) {
	if err := s.matrixAuthorityScope(ctx, actor, product); err != nil {
		return matrixproof.RootChallenge{}, err
	}
	return s.pstore.MatrixRootChallenge(ctx, actor, product, epoch, target)
}

func (s *Service) ConfirmMatrixRoot(ctx context.Context, actor, product string, proof matrixproof.SignedAction) (matrixproof.Authority, error) {
	if err := s.matrixAuthorityScope(ctx, actor, product); err != nil {
		return matrixproof.Authority{}, err
	}
	return s.pstore.ConfirmMatrixRoot(ctx, actor, product, proof)
}

func (s *Service) VerifyMatrixStorageAction(ctx context.Context, actor, product string, expected matrixproof.Action, proof matrixproof.SignedAction) (matrixproof.Authorization, error) {
	// Una prueba de Matrix sigue pasando por el espejo en el store
	// (withMatrixAuthority); una de la bóveda, no.
	if err := s.ambitoDeLaBoveda(ctx, actor, product); err != nil {
		return matrixproof.Authorization{}, err
	}
	return s.pstore.VerifyMatrixStorageAction(ctx, actor, product, expected, proof)
}

func (s *Service) MatrixRootChangeChallenge(ctx context.Context, actor, product, kind, epoch string, target storage.PublicationTarget) (matrixproof.RootChallenge, error) {
	if err := s.matrixAuthorityScope(ctx, actor, product); err != nil {
		return matrixproof.RootChallenge{}, err
	}
	return s.pstore.MatrixRootChangeChallenge(ctx, actor, product, kind, epoch, target)
}
