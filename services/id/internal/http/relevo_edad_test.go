// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Desde D20 la sesión que abre el paso del segundo factor conserva el `auth_time`
// de su origen. Para el relevo del desbloqueo eso convertía a quien acababa de dar
// el código sobre una sesión SSO de días en «no recién identificada»: el guion
// pedía otro SSO (`login`) y, con el Acceso Condicional que exige segundo factor,
// otro código, para acabar en el mismo aviso. El relevo pregunta por la sesión de
// este navegador, que se acaba de abrir; la frescura de verdad sigue en AuthTime.
//
// VISTO EN ROJO (2026-12-13): con la edad de antes (la de su auth_time), «el código
// de hace diez segundos sobre un SSO de hace tres días cuenta 72h0m0s para el
// relevo».
func TestElRelevoCuentaLaSesionQueAcabaDeAbrirElCodigo(t *testing.T) {
	ahora := time.Now()
	paso := domain.Session{AuthTime: ahora.Add(-72 * time.Hour), CreatedAt: ahora.Add(-10 * time.Second), AMR: []string{"federated", "mfa"}}
	if edad := edadParaElRelevo(paso, ahora); edad > 2*time.Minute {
		t.Errorf("el código de hace diez segundos sobre un SSO de hace tres días cuenta %v para el relevo", edad)
	}
	// Una sesión de días sin paso nuevo sigue siendo vieja: el relevo pide teclear.
	vieja := domain.Session{AuthTime: ahora.Add(-72 * time.Hour), CreatedAt: ahora.Add(-72 * time.Hour)}
	if edad := edadParaElRelevo(vieja, ahora); edad != 72*time.Hour {
		t.Errorf("una sesión de hace tres días cuenta %v para el relevo", edad)
	}
	// Sin CreatedAt (una sesión que no se leyó de la base), la de siempre.
	sinLeer := domain.Session{AuthTime: ahora.Add(-time.Hour)}
	if edad := edadParaElRelevo(sinLeer, ahora); edad != time.Hour {
		t.Errorf("sin CreatedAt cuenta %v, quiero la hora de su auth_time", edad)
	}
}
