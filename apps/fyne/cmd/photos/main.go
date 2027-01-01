// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command photos es Sytue Photos de escritorio y móvil.
//
// Es SU PROPIA aplicación (`docs/CONVENTIONS.md` §13.6): habla con syphotos en directo
// y con el token de la sesión transversal, sin pasar por el BFF de la web, y a Drive
// —donde viven los originales— para subir. Lo que monta es la sección de
// `secciones/photos` —la misma que Sytue One lleva dentro en las tiendas de Apple—, y
// lo que es de la app suelta (sesión, ventana, barra de la suite y bucle) lo pone
// `conjunto.SoloCon`. Aquí se queda solo lo que es de este proceso: su identificador y
// la copia de seguridad en fondo que lanza el Hub.
//
// Para VERLA hace falta una máquina con pantalla. Lo que corre en cualquier sitio, sin
// CGO y sin servidor gráfico, es `go test ./apps/photos/...`, que pinta las mismas
// pantallas con el pintor de software y comprueba los píxeles —y que con
// `SYTUE_CAPTURA=/ruta` deja las capturas en disco—.
// paridad-web: apps/frontend/apps/photos/src/pages/auth/matrix/callback.astro
package main

import (
	"os"
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/photos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/sincuenta"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// bundle es el identificador de la app, el de FyneApp.toml.
const bundle = "eu.sytue.photos"

func main() {
	// Lanzada por el programador nativo del sistema (LaunchAgent, temporizador de systemd,
	// Programador de tareas de Windows) o por el Hub: la copia de seguridad con la app
	// cerrada corre sin arrancar Fyne ni abrir ventana ni saltar en el Dock, y sale.
	if slices.Contains(os.Args[1:], escritorio.ArgTareaEnFondo) {
		if sincuenta.Toca() {
			return // sin cuenta no hay adónde subir la copia
		}
		os.Exit(sesion.TareaEnFondoEscritorio(bundle, "photos"))
	}
	a := local.NuevaApp(bundle)
	conjunto.SoloCon(a, photos.Seccion)
}
