// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package avisos

import (
	"runtime"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// DelSistema es el [Sistema] de macOS, iOS, Android y Windows: el aviso lo entrega el
// sistema a su hora con la app cerrada, al pulsarlo abre [Aviso.Enlace] y se puede posponer
// sin abrir nada (escritorio.Programar). En Linux devuelve escritorio.ErrNoDisponible.
type DelSistema struct {
	// AppID es el identificador de la app (`eu.sytue.calendar`), y Nombre como se ve.
	AppID, Nombre string
	Canal         escritorio.Canal
	// Posponer es el rótulo del botón, ya traducido, y Minutos lo que retrasa.
	Posponer string
	Minutos  int
	// Exacto pide el minuto justo (ver escritorio.Programado).
	Exacto bool
}

// MinutosPosponer es lo que retrasa «Posponer» sin preguntar: un aviso no tiene dónde elegir.
const MinutosPosponer = 10

// CanalRecordatorios es la clase de los avisos con hora: suenan y se enseñan por encima.
func CanalRecordatorios(nombre string) escritorio.Canal {
	return escritorio.Canal{ID: "sytue-recordatorios", Nombre: nombre, Alta: true}
}

// EsEtiqueta dice si ese identificador lo puso [DelSistema] y no Fyne.
func EsEtiqueta(id string) bool {
	return len(id) == 16 && strings.Trim(id, "0123456789abcdef") == ""
}

// HayDelSistema dice si este sistema operativo entrega avisos programados.
func HayDelSistema() bool {
	switch runtime.GOOS {
	case "darwin", "ios", "android", "windows":
		return true
	}
	return false
}

// Programar deja el aviso a su hora; el identificador es la etiqueta.
func (d DelSistema) Programar(etiqueta string, a Aviso) (string, error) {
	return etiqueta, escritorio.Programar(escritorio.Programado{
		ID: d.AppID, Nombre: d.Nombre, Clave: etiqueta, Titulo: a.Titulo, Cuerpo: a.Cuerpo, Cuando: a.Cuando,
		Enlace: api.EnlaceOfficeInstalado(a.Enlace), Canal: d.Canal, Posponer: d.Posponer, Minutos: d.Minutos, Exacto: d.Exacto,
	})
}

// Cancelar lo quita si aún no ha salido.
func (d DelSistema) Cancelar(id string) error { return escritorio.Desprogramar(d.AppID, id) }
