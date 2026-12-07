// SPDX-License-Identifier: Apache-2.0
package cifrado

import (
	"context"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateContacts "git.sytue.eu/sytue/one/apps/nucleo/contacts"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// La libreta privada de Contacts la abren dos binarios: la app de Contacts y Mail,
// que sugiere, elige y da de alta contactos desde el redactor y el lector. Los dos
// tienen que decidir igual entre la API y Matrix y abrir el mismo repositorio, o
// Mail leería la copia que el servidor dejó congelada mientras Contacts escribe en
// la otra. Por eso viven aquí y no en el `main` de cada uno.

// ModoContacts lee el modo de la fuente de Contacts de la cuenta: el Modo de
// AplicacionRegistros para la libreta.
func ModoContacts(suite *sesion.Suite) ModoFuente {
	return func(ctx context.Context, session api.Session, scope storage.Scope) (string, error) {
		return api.NewContacts(suite.URL("contacts"), session, nil).PrivateStorageMode(ctx, scope)
	}
}

// NewContactsApplicationPlan es el plan de la libreta en Matrix. `onWrite` es el
// Suite.AvisarEscritura de la app que publica el widget de Contacts; quien solo la
// usa de paso (Mail) pasa nil, porque el widget de Contacts no es suyo.
func NewContactsApplicationPlan(ctx context.Context, resources *Resources[*mx.Client], suite *sesion.Suite, onWrite func()) (ApplicationPlan[*privateContacts.Repository], error) {
	var empty ApplicationPlan[*privateContacts.Repository]
	if resources == nil || resources.PrivateStorageScope().Product != "contacts" {
		return empty, ErrPrivateResources
	}
	source, err := privateContacts.NewSource(api.NewContacts(suite.URL("contacts"), resources.HTTP(), nil))
	if err != nil {
		return empty, err
	}
	return NewRecordApplicationPlan(ctx, resources, RecordApplicationConfig[*privateContacts.Repository]{
		Gateway: api.NewDrive(suite.URL("drive"), resources.HTTP(), nil), Source: source,
		Service: api.NewRooms(suite.URL("rooms"), resources.HTTP(), nil), New: privateContacts.New, Historical: privateContacts.NewHistoricalSource,
		OnWrite: onWrite,
	})
}
