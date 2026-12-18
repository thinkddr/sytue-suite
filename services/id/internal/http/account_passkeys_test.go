// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"strings"
	"testing"
)

// El alta de /account ante passkey_reauth enseñaba el aviso navegando a
// /account?pk=reauth#claves. Si la persona ya estaba en esa URL (el primer rechazo)
// y volvía a pulsar «Añadir» sin entrar otra vez, la URL nueva era la misma: el
// navegador no recargaba, el botón se quedaba deshabilitado en «Confirmando…» y no
// salía nada nuevo. Ahora el aviso, con su enlace, viaja oculto en la tarjeta y el
// script lo enseña en el sitio y devuelve el botón, sin navegar.
// VISTO EN ROJO (2026-12-07): con el script anterior seguía la navegación a /account?pk=reauth y no había ningún #pk-reauth que enseñar.
func TestAltaEnLaCuentaAvisaDeVolverAEntrarSinNavegar(t *testing.T) {
	if strings.Contains(passkeysScript, "pk=reauth") {
		t.Fatal("el script sigue navegando a ?pk=reauth: con la misma URL no recarga y el botón queda muerto")
	}
	// La rama de passkey_reauth enseña el aviso y devuelve el botón, como fail().
	for _, trozo := range []string{
		`v=document.getElementById('pk-reauth')`,
		`function reauth(){if(e){e.hidden=true;}if(v){v.hidden=false;}b.disabled=false;b.textContent=b.dataset.add;}`,
		`if(k==='reauth'){reauth();return;}`,
	} {
		if !strings.Contains(passkeysScript, trozo) {
			t.Errorf("al script le falta %q", trozo)
		}
	}
	// Cada pulsación empieza escondiéndolo, para que un segundo rechazo vuelva a
	// anunciarse (role=alert) en vez de quedarse en pantalla sin que nadie lo lea.
	if !strings.Contains(passkeysScript, `if(v){v.hidden=true;}`) {
		t.Error("el aviso no se esconde al volver a pulsar: el segundo rechazo no se anunciaría")
	}

	// El aviso es el mismo que el de la baja por formulario (?pk=reauth), con la salida.
	aviso := avisoVolverAEntrarPasskeys("es")
	if !strings.Contains(aviso, `href="/login/?return_to=%2Faccount%23claves"`) || !strings.Contains(aviso, `role="alert"`) {
		t.Fatalf("el aviso no lleva la salida a volver a entrar: %s", aviso)
	}
}
