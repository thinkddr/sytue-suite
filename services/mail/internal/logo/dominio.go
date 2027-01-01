// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package logo busca el logo de la web de un remitente para el avatar de la bandeja
// (como Proton o Apple Mail): el icono que declara su portada, o el
// `apple-touch-icon.png` o el `favicon.ico` de siempre.
//
// Lo busca el SERVICIO y no el cliente, y por DOMINIO: la web del remitente no sabe
// quién lee ni cuándo, solo que alguien de Sytue recibió correo suyo alguna vez. Las
// peticiones salen por la barrera de platform/pkg/ssrfhttp.
//
// La decisión de qué dominio se mira (`model.DominioRegistrable`) es la misma que la de
// la web (apps/frontend/apps/mail/src/lib/dominioRemitente.ts): las dos recorren
// testdata/dominios.json.
package logo

import (
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// DeCorreo es el dominio del que buscar el logo de una dirección, o "" si la fila se
// queda con las iniciales: dirección mal formada o buzón personal gratuito.
func DeCorreo(correo string) string {
	c := strings.TrimSpace(correo)
	if strings.HasPrefix(c, "<") && strings.HasSuffix(c, ">") {
		c = strings.TrimSpace(c[1 : len(c)-1])
	}
	i := strings.LastIndex(c, "@")
	if i < 1 {
		return ""
	}
	return Valido(c[i+1:])
}

// Valido es el dominio registrable sin los buzones personales: lo que el endpoint acepta.
func Valido(dominio string) string {
	d := model.DominioRegistrable(dominio)
	if d == "" || model.BuzonPersonal(d) {
		return ""
	}
	return d
}
