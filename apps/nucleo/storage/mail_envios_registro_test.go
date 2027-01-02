// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"slices"
	"testing"
)

// El registro de los envíos que no salieron y lo que la persona quitó de «Del
// servidor, sin enviar» se conservan al cerrar sesión, con el MIME al que apunta el
// registro (MailOutboundStagingNamespace), y no cuentan como trabajo pendiente.
//
// VISTO EN ROJO (2026-12-07), sin los dos en privateStagingNamespaces("mail"): «al
// cerrar sesión se borra mail-private-outbound-canceled-v1 y su MIME se queda» y lo
// mismo con mail-private-retained-dismissed-v1.
func TestRegistrosDeEnviosSeConservanSinSerPendientes(t *testing.T) {
	t.Parallel()
	for _, namespace := range []string{MailOutboundCanceledNamespace, MailRetainedDismissedNamespace} {
		if !slices.Contains(PrivateStagingNamespaces("mail"), namespace) || !slices.Contains(PrivateStagingNamespaces("mail"), MailOutboundStagingNamespace) {
			t.Errorf("al cerrar sesión se borra %s y su MIME se queda", namespace)
		}
		if slices.Contains(AllPrivateJournalNamespaces(), namespace) {
			t.Errorf("%s cuenta como trabajo pendiente", namespace)
		}
		for _, product := range Products() {
			if product != "mail" && slices.Contains(PrivateStagingNamespaces(product), namespace) {
				t.Errorf("%s se conserva también en %s", namespace, product)
			}
		}
	}
}
