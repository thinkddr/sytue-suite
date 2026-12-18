// SPDX-License-Identifier: Apache-2.0
package cifrado

import (
	"context"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateCalendar "git.sytue.eu/sytue/one/apps/nucleo/calendar"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// El calendario privado lo abren dos binarios: la app de Calendar y One, cuya tarjeta
// «Hoy» y cuyo widget enseñan la agenda del día. Los dos tienen que decidir igual entre
// la API y Matrix y abrir el mismo repositorio, o One leería la agenda que el servidor
// dejó congelada mientras Calendar escribe en la otra. Por eso viven aquí, como los de
// la libreta (contacts_application.go).

// ModoCalendar lee el modo de la fuente de Calendar de la cuenta: el Modo de
// AplicacionRegistros para el calendario.
func ModoCalendar(suite *sesion.Suite) ModoFuente {
	return func(ctx context.Context, session api.Session, scope storage.Scope) (string, error) {
		state, err := api.NewCalendars(suite.URL("calendar"), session, nil).PrivateStorageState(ctx, scope)
		return state.Mode, err
	}
}

// NewCalendarApplicationPlan es el plan del calendario en Matrix. `onWrite` es el
// Suite.AvisarEscritura de la app que publica el widget de Calendar; quien solo lo lee
// (One) pasa nil, porque el widget de Calendar no es suyo.
func NewCalendarApplicationPlan(ctx context.Context, resources *Resources[*mx.Client], suite *sesion.Suite, onWrite func()) (ApplicationPlan[*privateCalendar.Repository], error) {
	var empty ApplicationPlan[*privateCalendar.Repository]
	if resources == nil || suite == nil || resources.PrivateStorageScope().Product != "calendar" {
		return empty, ErrPrivateResources
	}
	source, err := privateCalendar.NewSource(api.NewCalendars(suite.URL("calendar"), resources.HTTP(), nil))
	if err != nil {
		return empty, err
	}
	return NewRecordApplicationPlan(ctx, resources, RecordApplicationConfig[*privateCalendar.Repository]{
		Gateway: api.NewDrive(suite.URL("drive"), resources.HTTP(), nil), Source: source,
		Service: api.NewRooms(suite.URL("rooms"), resources.HTTP(), nil), New: privateCalendar.New,
		Historical: privateCalendar.NewHistoricalSource, OnWrite: onWrite,
	})
}
