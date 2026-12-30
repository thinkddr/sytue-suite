// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ventana

import (
	"errors"
	"log/slog"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// accionRapida es una fila de las tablas: la clave del texto y la ruta del enlace propio.
type accionRapida struct{ clave, ruta string }

// accionesSuite es lo que ofrece el icono de cada app. Son los enlaces de los widgets
// ([api.LeerAccion]), que abren un formulario o un selector y nunca escriben nada solos.
// Bases, Cast, CertiPDF y ERP no tienen ninguno, y no se inventa.
var accionesSuite = map[string][]accionRapida{
	"mail":     {{"widgets.compose", "/?action=compose"}},
	"notes":    {{"widgets.newNote", "/?action=create"}},
	"calendar": {{"widgets.create", "/?action=create"}},
	"contacts": {{"widgets.newContact", "/?action=create"}},
	"docs":     {{"widgets.newDocument", "/?action=create"}},
	"sheets":   {{"widgets.newSpreadsheet", "/?action=create"}},
	"slides":   {{"widgets.newPresentation", "/?action=create"}},
	"photos":   {{"widgets.addPhotos", "/?action=upload"}},
	"drive":    {{"shortcuts.upload", "/?action=upload"}},
	"rooms":    {{"sidebar.createChannel", "/?action=create"}},
	"one":      {{"shell.shortcuts.search", "/?action=search"}},
}

// accionesOffice son las de Sytue Office: solo Mail y Calendar crean algo por un enlace.
var accionesOffice = map[string][]accionRapida{
	"mail":     {{"widgets.compose", "/redactar"}},
	"calendar": {{"widgets.create", "/events/new?action=create"}},
}

// PonerAccionesRapidas las deja en el icono de la app. Se llama al arrancar, con la ventana
// ya creada; no espera al sistema.
func PonerAccionesRapidas(a fyne.App, producto string, office bool, t *i18n.Translator) {
	id := a.Metadata().ID
	if id == "" || a.Driver().Device().IsMobile() {
		return // en el móvil van en el paquete, y sin identificador no hay icono de quién
	}
	acciones := AccionesRapidas(producto, office, t)
	go func() {
		if err := escritorio.PonerAccionesRapidas(id, acciones); err != nil && !errors.Is(err, escritorio.ErrNoDisponible) {
			slog.Info("ventana: el icono se queda sin acciones rápidas", "error", err)
		}
	}()
}

// AccionesRapidas son las entradas del icono de la app de `producto` (`mail`, `docs`,
// `one`), con el texto en el idioma de `t`, que tiene que llevar también el catálogo de la
// app. Vacía si no tiene ninguna.
func AccionesRapidas(producto string, office bool, t *i18n.Translator) []escritorio.AccionRapida {
	tabla, esquema := accionesSuite, api.Esquema(producto)
	if office {
		tabla, esquema = accionesOffice, api.EsquemaOfficeInstalado(producto)
	}
	r := make([]escritorio.AccionRapida, 0, len(tabla[producto]))
	for _, x := range tabla[producto] {
		r = append(r, escritorio.AccionRapida{Titulo: t.T(x.clave, nil), URL: esquema + ":" + x.ruta})
	}
	return r
}
