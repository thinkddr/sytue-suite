// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"net/url"
	"slices"
	"strings"
)

// AccionRapida es una entrada del menú del icono: el del Dock en macOS y las tareas de la
// barra de Windows. En Linux las pone el paquete (`[Desktop Action]` del `.desktop`).
type AccionRapida struct {
	// Titulo es lo que se lee, ya traducido; URL, el enlace propio que se abre
	// (`sytue-mail:/?action=compose`), que entra por la misma puerta que los demás.
	Titulo, URL string
}

// PonerAccionesRapidas deja esas entradas en el icono de la app `id`, en ese orden, en
// lugar de las que hubiera.
func PonerAccionesRapidas(id string, a []AccionRapida) error {
	if id == "" {
		return nil
	}
	return ponerAccionesRapidas(id, accionesRapidasValidas(a))
}

// accionesRapidasValidas quita lo que no se lee y lo que no abre la propia suite: estas
// entradas las ejecuta el sistema, y un `https:` o un `file:` abriría otro programa.
func accionesRapidasValidas(a []AccionRapida) []AccionRapida {
	return slices.DeleteFunc(slices.Clone(a), func(x AccionRapida) bool {
		u, err := url.Parse(x.URL)
		return x.Titulo == "" || err != nil || !strings.HasPrefix(u.Scheme, "sytue")
	})
}
