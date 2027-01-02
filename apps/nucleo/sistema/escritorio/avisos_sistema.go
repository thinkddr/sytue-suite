// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"time"
)

// # La vida de un aviso después de ponerlo
//
// Un aviso con [Aviso.Clave] se puede retirar cuando ya no hace falta —se leyó en la web, se
// descartó en la app—, y ponerlo otra vez lo sustituye en vez de apilar otro igual. Y un
// recordatorio se puede dejar PROGRAMADO: lo entrega el sistema a su hora aunque la app esté
// cerrada, que es lo único que funciona en un iPhone sin mandarle nada a Apple y en un
// Android sin Firebase (ADR 0039).
//
//	            retirar                               programar
//	macOS, iOS  removeDeliveredNotifications…         UNCalendarNotificationTrigger
//	Android     cancel(clave)                         AlarmManager (AvisosSistema.java)
//	Windows     ToastNotificationHistory.Remove       ScheduledToastNotification
//	Linux       RemoveNotification / CloseNotification  no hay: ErrNoDisponible

// Canal es la clase de un aviso. En Android es un canal, que la persona puede silenciar por
// separado en los ajustes del sistema; en Apple agrupa los avisos de la misma clase.
type Canal struct {
	// ID no se cambia nunca: con otro, Android olvida lo que la persona eligió.
	ID, Nombre string
	// Alta es lo que tiene hora —un recordatorio—: se enseña por encima y suena.
	Alta bool
}

// canalDefecto es el de quien no dice cuál, que es el de todos los avisos hasta 2026-12.
const canalDefecto = "sytue-avisos"

func (c Canal) conDefecto(nombre string) Canal {
	if c.ID == "" {
		c.ID = canalDefecto
	}
	if c.Nombre == "" {
		c.Nombre = nombre
	}
	return c
}

// ClaveDeAviso es la clave estable de un aviso, a partir de lo que lo distingue: 16 cifras
// hexadecimales, que caben en todos los sistemas y no dicen nada de la persona (el sistema
// las guarda, y entre apps se preguntan por ella).
func ClaveDeAviso(partes ...string) string {
	h := sha256.Sum256([]byte(strings.Join(partes, "\x00")))
	return hex.EncodeToString(h[:8])
}

// Retirar quita del sistema los avisos de esas claves que ya se enseñaron. Que no estén no
// es un error: la persona los pudo descartar.
func Retirar(id string, claves ...string) error {
	claves = clavesLimpias(claves)
	if id == "" || len(claves) == 0 {
		return nil
	}
	return retirar(id, claves)
}

func clavesLimpias(claves []string) []string {
	r := make([]string, 0, len(claves))
	for _, c := range claves {
		if c = etiquetaSegura(c); c != "" && !slices.Contains(r, c) {
			r = append(r, c)
		}
	}
	return r
}

// Programado es un aviso para más tarde.
type Programado struct {
	// ID y Nombre son los de la app, como en [Aviso]; Clave, la de [ClaveDeAviso].
	ID, Nombre, Clave string
	Titulo, Cuerpo    string
	Cuando            time.Time
	// Enlace es lo que abre pulsarlo, ya entero.
	Enlace string
	Canal  Canal
	// Posponer es el rótulo del botón que lo retrasa [Programado.Minutos], ya traducido; vacío,
	// sin botón. Lo hace el sistema (o su parte nativa), sin abrir la app. En Windows el
	// rótulo lo pone él.
	Posponer string
	Minutos  int
	// Exacto pide el minuto justo. En Android es un permiso, así que solo para lo que tiene
	// hora de verdad; sin él puede llegar unos minutos tarde con el teléfono en reposo.
	Exacto bool
}

// Programar deja el aviso al sistema para su hora; con la misma clave, sustituye al de
// antes. ErrNoDisponible donde el sistema no sabe (Linux).
func Programar(p Programado) error {
	p.Clave = etiquetaSegura(p.Clave)
	if p.ID == "" || p.Clave == "" {
		return ErrNoDisponible
	}
	p.Canal = p.Canal.conDefecto(p.Nombre)
	if p.Posponer == "" || p.Minutos <= 0 {
		p.Posponer, p.Minutos = "", 0
	}
	return programar(p)
}

// Desprogramar quita los que aún no han salido.
func Desprogramar(id string, claves ...string) error {
	claves = clavesLimpias(claves)
	if id == "" || len(claves) == 0 {
		return nil
	}
	return desprogramar(id, claves)
}

// Permiso es lo que la persona ha decidido sobre los avisos de esta app.
type Permiso uint8

// PermisoDesconocido es también «este sistema no lo dice» (Linux, Windows).
const (
	PermisoDesconocido Permiso = iota
	PermisoDado
	PermisoNegado
)

// PermisoDeAvisos pregunta al sistema si esta app puede avisar. Puede tardar: no se llama
// desde el hilo de la interfaz.
func PermisoDeAvisos() Permiso { return permisoDeAvisos() }

// AbrirAjustesDeAvisos abre la página del sistema donde se vuelven a permitir los avisos de
// la app `id`. ErrNoDisponible donde no hay una.
func AbrirAjustesDeAvisos(id string) error { return abrirAjustesDeAvisos(id) }
