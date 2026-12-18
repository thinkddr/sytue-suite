// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateBases "git.sytue.eu/sytue/one/apps/nucleo/bases"
	privateERP "git.sytue.eu/sytue/one/apps/nucleo/erp"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	privateNotes "git.sytue.eu/sytue/one/apps/nucleo/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

// Los repositorios privados de Bases, el ERP y Notes los abren dos binarios: su app y
// One, que lee de ellos la actividad reciente de su portada y de su widget cuando la
// fuente de la cuenta ya no está en el servidor (ADR 0078, enmienda del 2026-12-06). Los
// dos tienen que decidir igual entre la API y Matrix y abrir el mismo repositorio, como
// el calendario de la agenda (calendar_application.go): por eso sus planes viven aquí.
//
// `onWrite` es el Suite.AvisarEscritura de la app que publica el widget de ese producto;
// One pasa nil, porque no escribe en ellos y su widget no es el suyo.

// ModoBases lee el modo de la fuente de Bases de la cuenta.
func ModoBases(suite *sesion.Suite) ModoFuente {
	return func(ctx context.Context, session api.Session, scope storage.Scope) (string, error) {
		state, err := api.NewBases(suite.URL("bases"), session, nil).PrivateStorageState(ctx, scope)
		return state.Mode, err
	}
}

// NewBasesApplicationPlan es el plan de Bases en Matrix.
func NewBasesApplicationPlan(ctx context.Context, resources *Resources[*mx.Client], suite *sesion.Suite, onWrite func()) (ApplicationPlan[*privateBases.Repository], error) {
	var empty ApplicationPlan[*privateBases.Repository]
	if resources == nil || suite == nil || resources.PrivateStorageScope().Product != "bases" {
		return empty, ErrPrivateResources
	}
	source, err := privateBases.NewSource(api.NewBases(suite.URL("bases"), resources.HTTP(), nil))
	if err != nil {
		return empty, err
	}
	return NewRecordApplicationPlan(ctx, resources, RecordApplicationConfig[*privateBases.Repository]{
		Gateway: api.NewDrive(suite.URL("drive"), resources.HTTP(), nil), Source: source,
		Service: api.NewRooms(suite.URL("rooms"), resources.HTTP(), nil), New: privateBases.New,
		Historical: privateBases.NewHistoricalSource, OnWrite: onWrite,
	})
}

// ModoERP lee el modo de la fuente del ERP de la cuenta. `idioma` es el de los rótulos
// que pide la app; para el modo no cuenta, pero es el mismo cliente.
func ModoERP(suite *sesion.Suite, idioma string) ModoFuente {
	return func(ctx context.Context, session api.Session, scope storage.Scope) (string, error) {
		state, err := api.NewERP(suite.URL("erp"), session, nil, idioma).PrivateStorageState(ctx, scope)
		return state.Mode, err
	}
}

// NewERPApplicationPlan es el plan del ERP en Matrix.
func NewERPApplicationPlan(ctx context.Context, resources *Resources[*mx.Client], suite *sesion.Suite, idioma string, onWrite func()) (ApplicationPlan[*privateERP.Repository], error) {
	var empty ApplicationPlan[*privateERP.Repository]
	if resources == nil || suite == nil || resources.PrivateStorageScope().Product != "erp" {
		return empty, ErrPrivateResources
	}
	source, err := privateERP.NewSource(api.NewERP(suite.URL("erp"), resources.HTTP(), nil, idioma))
	if err != nil {
		return empty, err
	}
	return NewRecordApplicationPlan(ctx, resources, RecordApplicationConfig[*privateERP.Repository]{
		Gateway: api.NewDrive(suite.URL("drive"), resources.HTTP(), nil), Source: source,
		Service: api.NewRooms(suite.URL("rooms"), resources.HTTP(), nil), New: privateERP.New,
		Historical: privateERP.NewHistoricalSource, OnWrite: onWrite,
	})
}

// ModoNotes lee el modo de la fuente de Notes de la cuenta.
func ModoNotes(suite *sesion.Suite) ModoFuente {
	return func(ctx context.Context, session api.Session, scope storage.Scope) (string, error) {
		state, err := api.NewNotes(suite.URL("notes"), session, nil).PrivateStorageState(ctx, scope)
		return state.Mode, err
	}
}

// NewNotesApplicationPlan es el plan de Notes en Matrix con el repositorio que construye
// `nuevo`: Notes lo envuelve con su trabajo local (cmd/notes), y One se queda con
// privateNotes.Repository tal cual (privateNotes.New), que es lo que lee.
func NewNotesApplicationPlan[R RecordApplicationRepository](ctx context.Context, resources *Resources[*mx.Client], suite *sesion.Suite, onWrite func(), nuevo func(records.Config) (R, error)) (ApplicationPlan[R], error) {
	var empty ApplicationPlan[R]
	if resources == nil || suite == nil || nuevo == nil || resources.PrivateStorageScope().Product != "notes" {
		return empty, ErrPrivateResources
	}
	source, err := privateNotes.NewHTTPSource(api.NewNotes(suite.URL("notes"), resources.HTTP(), nil))
	if err != nil {
		return empty, err
	}
	return NewRecordApplicationPlan(ctx, resources, RecordApplicationConfig[R]{
		Gateway: api.NewDrive(suite.URL("drive"), resources.HTTP(), nil), Source: source,
		Service: api.NewRooms(suite.URL("rooms"), resources.HTTP(), nil), New: nuevo,
		Historical: privateNotes.NewHistoricalSource, OnWrite: onWrite,
	})
}
