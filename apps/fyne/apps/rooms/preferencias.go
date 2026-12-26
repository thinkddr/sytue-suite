// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"encoding/json"
	"slices"
)

// Lo que la web guarda en `localStorage` y aquí va al almacén POR PERSONA de la sesión
// (`sesion.PorPersona`): las secciones por defecto plegadas y si la barra de formato se
// ve. Las claves son las de la web.
const (
	ClavePlegadas = "sytue-rooms-collapsed-sections"
	ClaveFormato  = "sytue-rooms-formato"
	// ClaveSoloSinLeer es el filtro «Solo sin leer» del carril.
	ClaveSoloSinLeer = "sytue-rooms-solo-sin-leer"
)

// Almacen es donde se guardan; lo cumple `sesion.PorPersona`. Sin él, viven lo que dure
// la ventana.
type Almacen interface {
	Leer(clave string) string
	Poner(clave, valor string)
}

// restaurarPreferencias lee lo guardado al arrancar.
func (sa *Sala) restaurarPreferencias() {
	if sa.Almacen == nil {
		return
	}
	var plegadas []string
	if json.Unmarshal([]byte(sa.Almacen.Leer(ClavePlegadas)), &plegadas) == nil && len(plegadas) > 0 {
		l := sa.P.Lateral
		l.Plegadas = map[string]bool{}
		for _, k := range plegadas {
			l.Plegadas[k] = true
		}
	}
	if sa.Almacen.Leer(ClaveFormato) == "1" {
		sa.P.Canal.Compositor.FormatoVisible = true
		sa.P.Canal.Compositor.Refresh()
	}
	sa.leerJSON(ClaveRecientes, &sa.extras.Recientes)
	sa.leerJSON(ClaveRecordatorios, &sa.recordatorios)
	sa.leerJSON(ClaveRespuestas, &sa.respuestas)
	sa.leerJSON(ClaveSoloSinLeer, &sa.P.Lateral.SoloSinLeer)
	sa.leerJSON(ClaveCtrlIntro, &sa.P.Canal.Compositor.ConCtrl)
	sa.P.Lateral.Recordatorios = len(sa.recordatorios)
	sa.ponerSuyas()
}

// guardarPlegadas guarda las secciones por defecto plegadas, en orden estable.
func (sa *Sala) guardarPlegadas() {
	if sa.Almacen == nil {
		return
	}
	var ks []string
	for k, si := range sa.P.Lateral.Plegadas {
		if si {
			ks = append(ks, k)
		}
	}
	slices.Sort(ks)
	datos, _ := json.Marshal(ks)
	if len(ks) == 0 {
		datos = nil
	}
	sa.Almacen.Poner(ClavePlegadas, string(datos))
}

// guardarFormato es el `localStorage.setItem(FORMATO_KEY, …)` del «Aa».
func (sa *Sala) guardarFormato(visible bool) {
	if sa.Almacen == nil {
		return
	}
	v := "0"
	if visible {
		v = "1"
	}
	sa.Almacen.Poner(ClaveFormato, v)
}
