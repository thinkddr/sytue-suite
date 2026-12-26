// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"encoding/json"
)

// Almacen es donde esta app guarda lo de ESTE dispositivo y cada persona: los gustos del
// reproductor, la cola de «Ver después» y las notas. Lo cumplen `sesion.PorPersona` y
// `local.Personal`; sin él no se recuerda nada y lo que lo necesita no se ofrece. Es lo
// que la web guarda en `localStorage` (lib/almacen.ts), con la misma forma.
type Almacen interface {
	Leer(clave string) string
	Poner(clave, valor string)
}

// Con guiones y no con puntos: así no se confunden con claves del catálogo.
const (
	claveGustos  = "cast-gustos"
	claveDespues = "cast-despues"
	claveNotas   = "cast-notas"
)

// recuerda dice si hay dónde guardar: con almacén y con alguien dentro.
func (a *App) recuerda() bool { return a.Almacen != nil && a.persona() != "" }

func (a *App) leerDe(clave string) string {
	if !a.recuerda() {
		return ""
	}
	return a.Almacen.Leer(clave)
}

// guardarEn lo guarda; nil lo borra.
func (a *App) guardarEn(clave string, valor any) {
	if !a.recuerda() {
		return
	}
	datos, err := json.Marshal(valor)
	if err != nil {
		return
	}
	a.Almacen.Poner(clave, string(datos))
}
