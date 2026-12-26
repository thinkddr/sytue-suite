// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package codemagicpasos

import "strings"

// credencialesDelMac son LAS CREDENCIALES DE FIRMA DEL MAC PROPIO (decisión del
// dueño, 2026-12-21). Codemagic no encontraba ningún perfil de tienda (v4.0.43 y
// v4.0.44, «consulta_perfil_no_encontrado» ya en la primera app) que el Mac sí
// reutilizaba con la misma CLI 0.73.3: la CLI solo acepta perfiles con el
// certificado de la clave con que firma, y los perfiles los rehízo
// tools/apple-perfiles con la de los secretos de GitHub. El job que encarga manda
// esos secretos como SYTUE_MAC_PROPIO_<nombre> y aquí sustituyen a los de
// Codemagic, que quedan de reserva para un build lanzado a mano.
var credencialesDelMac = []string{
	"CERTIFICATE_PRIVATE_KEY", "APP_STORE_CONNECT_ISSUER_ID",
	"APP_STORE_CONNECT_KEY_IDENTIFIER", "APP_STORE_CONNECT_PRIVATE_KEY",
}

const prefijoDelMac = "SYTUE_MAC_PROPIO_"

// firmaDelMac pone en el entorno las credenciales del Mac propio que mandó el job
// que encarga y dice si las había.
//
// Todas o ninguna: mezclar la clave de un lado con la API del otro daría el mismo
// perfil que no aparece. Los SYTUE_MAC_PROPIO_* no siguen en el entorno de los pasos.
func firmaDelMac(entorno map[string]string) (bool, error) {
	mac := map[string]string{}
	var faltan []string
	for _, nombre := range credencialesDelMac {
		if v := entorno[prefijoDelMac+nombre]; v != "" {
			mac[nombre] = v
		} else {
			faltan = append(faltan, nombre)
		}
		delete(entorno, prefijoDelMac+nombre)
	}
	if len(mac) == 0 {
		return false, nil
	}
	if len(faltan) > 0 {
		return false, errorf("el job que encarga manda la firma del Mac sin ", strings.Join(faltan, ", "))
	}
	for nombre, v := range mac {
		entorno[nombre] = v
	}
	return true, nil
}
