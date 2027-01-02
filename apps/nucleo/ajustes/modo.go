// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ajustes

import "encoding/json"

// # Con cuenta o sin ella
//
// Las apps de la suite funcionan enteras sin cuenta, sin registro y sin hablar con ningún
// servidor de Sytue; conectarse es una opción (ADR 0116). Cómo trabaja este equipo es UNA
// decisión para todas, así que va con los demás ajustes transversales.

const (
	// ModoEquipo: sin cuenta. Todo se queda en este equipo.
	ModoEquipo = "equipo"
	// ModoCuenta: con la cuenta de Sytue, como siempre.
	ModoCuenta = "cuenta"
)

// SinCuenta dice si las apps de la suite trabajan aquí sin cuenta. Lo pregunta cada app UNA
// vez, al arrancar y antes de abrir la sesión: de eso depende todo lo que monta.
//
// Manda lo que la persona eligió. Sin elegir, sin cuenta: salvo que en este equipo ya se
// haya entrado alguna vez, porque a quien usa la suite con su cuenta no se le cambia nada
// al actualizar.
//
// Con los ajustes ilegibles es que no: en iOS con el teléfono bloqueado no se dejan leer, y
// una app que se lanzara así sin saberlo le enseñaría un espacio vacío a quien tiene cuenta.
func SinCuenta() bool {
	e, ok := LeerSiLegible()
	return ok && sinCuenta(e.Modo, func() bool { return huboCuenta(e) })
}

func sinCuenta(modo string, hubo func() bool) bool {
	switch modo {
	case ModoEquipo:
		return true
	case ModoCuenta:
		return false
	}
	return !hubo()
}

// PonerModo guarda cómo trabajan las apps de la suite en este equipo. Vale para la próxima
// vez que se abra cada una; los widgets dejan de enseñar lo de este equipo ya.
func PonerModo(modo string) error {
	if modo == ModoCuenta {
		if err := CerrarEpocaEquipo(); err != nil {
			return err
		}
	}
	return Cambiar(func(a *Ajustes) { a.Modo = modo })
}

// cuentaEnBroker lee del estado del broker de Android si alguna vez se guardó en él una
// sesión (`con_cuenta`, SesionBoveda.conCuenta). Sin el dato, que sí.
func cuentaEnBroker(estado string) bool {
	var e struct {
		ConCuenta *bool `json:"con_cuenta"`
	}
	return json.Unmarshal([]byte(estado), &e) != nil || e.ConCuenta == nil || *e.ConCuenta
}
