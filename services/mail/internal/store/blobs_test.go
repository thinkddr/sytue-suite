// SPDX-License-Identifier: Apache-2.0

package store

import (
	"slices"
	"testing"
)

// La purga de mensajes resta una referencia por mensaje: dos copias del mismo .eml
// purgadas juntas son dos (como resta la purga del tenant, 0041). Es lo correcto
// porque desde el 2026-12-14 una copia IMAP también suma la suya; las de antes no
// lo hicieron, y por eso un .eml que se queda en cero no se borra al purgar, sino
// que lo decide el trabajador contando los mensajes (soltarCompartida). Y las claves
// van en orden, el mismo en que el disparador de la captura toma los cerrojos.
//
// VISTO EN ROJO (2026-12-14): con cada clave contada una vez, como hacía
// soltarBlobs (se saltaba las repetidas), «b» salía con 1 y no con 3.
func TestClavesASoltarCuentaUnaReferenciaPorMensaje(t *testing.T) {
	got := clavesASoltar([]string{"shared/mensajes/b.eml", "messages/a.eml", "", "shared/mensajes/b.eml", "shared/mensajes/b.eml"})
	quiere := []claveASoltar{{clave: "messages/a.eml", veces: 1}, {clave: "shared/mensajes/b.eml", veces: 3}}
	if !slices.Equal(got, quiere) {
		t.Fatalf("%+v, quiero %+v", got, quiere)
	}
	if got := clavesASoltar(nil); len(got) != 0 {
		t.Fatalf("sin claves: %+v", got)
	}
}
