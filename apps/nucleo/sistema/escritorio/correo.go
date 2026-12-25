// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"path/filepath"
	"strings"
)

// # Los enlaces de correo
//
// Pulsar una dirección en una web abre el programa de correo de la persona. Instalada, Sytue
// Mail es solo una candidata (`esquemas_extra` de su FyneApp.toml); aquí se pone por defecto,
// y nunca sin que se lo pidan. Windows no lo deja hacer a un programa: se abre su página de
// Configuración, para un clic, y por eso se vuelve a mirar después.

// EnlacesDeCorreo dice si los enlaces `mailto:` los abre ya la app con ese identificador.
// [ErrNoDisponible]: no está instalada como candidata, o el sistema no deja cambiarlo desde
// aquí. Pregunta al sistema: no se llama en el hilo de la interfaz.
func EnlacesDeCorreo(id string) (bool, error) { return enlacesDeCorreo(id) }

// PedirEnlacesDeCorreo pide que los abra esta app, que se llama `nombre`.
func PedirEnlacesDeCorreo(id, nombre string) error { return pedirEnlacesDeCorreo(id, nombre) }

// carpetasDeDatos son las de la especificación XDG Base Directory, la de la persona primero;
// lo que no sea una ruta absoluta no cuenta.
func carpetasDeDatos(entorno func(string) string, casa string) []string {
	propia := entorno("XDG_DATA_HOME")
	if !filepath.IsAbs(propia) {
		propia = filepath.Join(casa, ".local", "share")
	}
	todas := entorno("XDG_DATA_DIRS")
	if todas == "" {
		todas = "/usr/local/share:/usr/share"
	}
	r := []string{propia}
	for d := range strings.SplitSeq(todas, ":") {
		if filepath.IsAbs(d) {
			r = append(r, d)
		}
	}
	return r
}

// ofreceCorreo dice si un `.desktop` se ofrece para los enlaces de correo.
func ofreceCorreo(entrada string) bool {
	for l := range strings.Lines(entrada) {
		if tipos, ok := strings.CutPrefix(strings.TrimSpace(l), "MimeType="); ok {
			return strings.Contains(";"+tipos+";", ";x-scheme-handler/mailto;")
		}
	}
	return false
}
