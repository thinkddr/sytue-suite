// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package contacts es Sytue Contacts como sección (`apps/fyne/conjunto`): lo que era
// `cmd/contacts/main.go` menos lo que es del proceso. `cmd/contacts` la ejecuta sola
// (`conjunto.SoloCon`, con su identificador); Sytue One, en las tiendas de Apple, la
// lleva dentro.
//
// Comparte con las demás los estados de pantalla y el catálogo de `apps/fyne/ui`, y con
// Mail la libreta (cifrado.NewContactsApplicationPlan). El cuerpo de Montar es el del
// `main` de antes, línea por línea, con `s`, `a`, `w` y `t` sacados del Contexto.
package contacts

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/contactos"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/vinculados"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateContacts "git.sytue.eu/sytue/one/apps/nucleo/contacts"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
)

// Seccion es Sytue Contacts.
var Seccion = conjunto.Seccion{
	Producto:  "contacts",
	Marca:     iconos.Contacts,
	Traductor: traductor,
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente, SIN la caché de trabajar sin
		// conexión: lo que enseña tiene que ser lo que hay en el servicio.
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar: montar,
}

// traductor carga el catálogo de Contacts en el idioma de la suite.
func traductor(l i18n.Locale) (*i18n.Translator, error) {
	return i18n.New(l, i18n.Common(), catalogos.Contacts())
}

// montar es el `main` de Sytue Contacts entre la ventana y la barra.
func montar(cx *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, t := cx.Suite, cx.App, cx.Ventana, cx.Traductor

	var current *contactos.App
	var pendingID string
	// pendingNuevo: la acción «Nuevo contacto» del widget llegó sin vista montada.
	var pendingNuevo bool
	// mount monta la vista sobre la cuenta que toque: la API del servicio, como la web,
	// o los datos ya migrados a Matrix (ADR 0086, «clientes nativos»).
	mount := func(resources cifrado.Cuenta, facade *api.Contacts) cifrado.ApplicationView {
		c := contactos.NuevaApp(t, facade)
		subject := resources.PrivateStorageScope().Subject
		c.Directorio, c.Yo = api.NewDirectorio(s.URL("id"), resources.HTTP(), nil), func() string { return subject }
		c.Hub = api.NewHub(s.URL("hub"), resources.HTTP(), nil) // «Interacciones recientes»
		c.Apex = s.Apex()
		c.Almacen = s.PorPersona() // el orden de la libreta, por persona
		organization := resources.PrivateStorageScope().Tenant
		c.Org = func() string { return organization }
		if runtime.GOOS != "js" {
			c.ElegirFichero = elegirFichero
		}
		c.ConServiciosVinculados(vinculados.Nuevo(s, w, t, "contacts").Abrir)
		// Private contacts are never sent to the server-side AI/import endpoint.
		// The verified repository is the only personal data client in this view.
		current = c
		c.IniciarCarga()
		if pendingID != "" {
			id := pendingID
			pendingID = ""
			c.SolicitarContacto(id)
		}
		if pendingNuevo {
			pendingNuevo = false
			c.PedirNuevo()
		}
		return cifrado.ApplicationView{Object: c.Objeto(), Detach: func() {
			c.Cerrar()
			if current == c {
				current = nil
			}
		}, Join: c.Esperar}
	}
	private, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*privateContacts.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*privateContacts.Repository]{
			Suite: s, Application: a, Window: w, Product: "contacts", Translate: func(key string) string { return t.T(key, nil) },
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateContacts.Repository], error) {
				return cifrado.NewContactsApplicationPlan(ctx, resources, s, s.AvisarEscritura)
			},
			Mount: func(_ context.Context, resources *cifrado.Resources[*mx.Client], repository *privateContacts.Repository) (cifrado.ApplicationView, error) {
				facade, err := api.NewContacts(s.URL("contacts"), resources.HTTP(), nil).WithPrivateData(repository)
				if err != nil {
					return cifrado.ApplicationView{}, err
				}
				// El widget lee este repositorio mientras esté montado: el servidor de esta
				// cuenta está congelado desde que pasó a Matrix (ADR 0078). Vive lo que la cuenta
				// montada, no esta petición de montaje.
				//nolint:contextcheck // la vida es la de la cuenta (resources.Context).
				s.WidgetDesdeRegistrosPrivados(resources.Context(), resources.HTTP(), facade)
				return mount(resources, facade), nil //nolint:contextcheck // This view retains its own presenter/resource lifetime; future gestures must not inherit the mount request.
			},
		},
		Soltar: cifrado.SoltarEn(s.URL("contacts")),
		Modo:   cifrado.ModoContacts(s),
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return mount(cuenta, api.NewContacts(s.URL("contacts"), cuenta.HTTP(), s.ClienteConAviso(nil))), nil
		},
	})
	if err != nil {
		return nil, err
	}
	// Las letras de la web (n, j, k, /, e, s, x, ?). Llegan sin nada enfocado o desde
	// la fila de la lista, que las deja subir.
	// Sin vista montada (la bóveda cerrada) «?» es de la suite (`ui.RanuraDeRunas`), que
	// va detrás de la app aunque la barra se monte después.
	ui.RanuraDeRunas(w.Canvas(), func(r rune) {
		if current != nil {
			current.Atajo(r)
		}
	})
	s.RutaPropiaDe(cx.Producto, func(u *url.URL) bool { return contactos.IDDeEnlace(u) != "" })
	s.AlAbrirURLDe(cx.Producto, func(u *url.URL) {
		// «Nuevo contacto» del widget: el formulario de crear, que se guarda a mano.
		if api.LeerAccion("contacts", u) == "create" {
			fyne.Do(func() {
				if current != nil {
					current.PedirNuevo()
				} else {
					pendingNuevo = true
				}
			})
			return
		}
		if id := contactos.IDDeEnlace(u); id != "" {
			fyne.Do(func() {
				if current != nil {
					current.SolicitarContacto(id)
				} else {
					pendingID = id
				}
			})
		}
	})
	return &conjunto.Montada{
		Objeto: private.Objeto(),
		// Con interfaz: lanzada por iOS solo para el widget, ni se carga ni se abre el
		// navegador para entrar.
		Arrancar: private.Start,
		Cerrar:   private.Close,
	}, nil
}

// elegirFichero es App.ElegirFichero con el selector del sistema: se queda con el primer
// fichero elegido de esas extensiones —el `accept` del `<input type="file">` de la web—
// y le pasa su contenido a `listo` en el hilo de la interfaz. Cancelar no hace nada.
func elegirFichero(extensiones []string, listo func(datos []byte)) {
	go func() {
		rutas, err := ficheros.Elegir()
		if err != nil {
			if !errors.Is(err, ficheros.ErrNoDisponible) {
				slog.Warn("contacts: el selector de ficheros ha fallado", "error", err)
			}
			return
		}
		for _, r := range rutas {
			if !slices.Contains(extensiones, strings.ToLower(filepath.Ext(r))) {
				continue
			}
			datos, err := os.ReadFile(r)
			if err != nil {
				slog.Warn("contacts: no se puede leer el fichero elegido", "error", err)
				return
			}
			fyne.Do(func() { listo(datos) })
			return
		}
	}()
}
