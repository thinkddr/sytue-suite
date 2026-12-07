// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hubhttp

import (
	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
)

// mountHubPrivateIngress monta retiradas las rutas de aparato de la entrada privada
// de avisos (/private-storage/ingress/*, las mismas que Mail y Calendar): todas
// contestan 410 private_storage_matrix_retired (ADR 0091).
//
// Solo las usaba el receptor de Matrix de las apps antiguas (apps/nucleo/hub); las
// de ahora enseñan la fuente retenida y no lo arrancan. Y lo que hacía ya no le
// sirve a nadie, porque confirmar una entrega borraba la copia del aviso en el
// servidor: desde ahí el aviso solo vivía en el Matrix de ese aparato, y al soltar
// la fuente no volvía a `notifications`. Con las rutas en 410 ningún aparato
// confirma, cada aviso se queda en `hub_private_notices` y soltar los devuelve
// todos, también los críticos (correo aplazado, seguridad). Mientras tanto se ven
// en la campana web, que lee esa copia.
//
// Se montan siempre: ya no dependen de la autoridad de Rooms, que solo servía para
// verificar altas y recibos. En la app antigua el alta falla antes de guardar nada
// en su diario, así que no deja trabajo pendiente nuevo, y sus avisos ya guardados
// se abren igual (apps/fyne/secciones/hub, withHubReceiver).
func mountHubPrivateIngress(api chi.Router) {
	httpx.MountPrivateIngressRetired(api)
}
