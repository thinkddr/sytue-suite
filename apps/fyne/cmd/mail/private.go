// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"errors"
	"log/slog"

	"fyne.io/fyne/v2"

	mailUI "git.sytue.eu/sytue/one/apps/fyne/apps/mail"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/ingress"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
)

// mailStorage es el correo privado de la app: en la bóveda directa o en Matrix,
// según la autoridad del correo de cada cuenta (cifrado.AplicacionCorreo, ADR
// 0087). La vista y el receptor son los mismos en los dos.
type mailStorage struct {
	application *cifrado.AplicacionCorreo
	buzon       *mailUI.Buzon
	identity    string
	onMount     func(*mailUI.Buzon)
}

func newMailStorage(s *sesion.Suite, application fyne.App, window fyne.Window, translator *i18n.Translator) (*mailStorage, error) {
	host := &mailStorage{}
	consent := cifrado.NewIngressConsent(s.URL("rooms"))
	translate := func(key string) string { return translator.T(key, nil) }
	mount := func(ctx context.Context, resources cifrado.Cuenta, repository *cifrado.MailApplicationRepository) (cifrado.ApplicationView, error) {
		return host.mount(ctx, s, application, translator, resources, repository)
	}
	privateApplication, err := cifrado.NuevaAplicacionCorreo(cifrado.AplicacionCorreoConfig{
		Matrix: cifrado.PrivateApplicationConfig[*cifrado.MailApplicationRepository]{
			Suite: s, Application: application, Window: window, Product: "mail", Translate: translate,
			BeforeOpen: func(ctx context.Context, resources *cifrado.Resources[*mx.Client], approve cifrado.StorageApproval) error {
				return consent.BeforeOpen(ctx, resources, approve)
			},
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*cifrado.MailApplicationRepository], error) {
				authority, err := consent.Authority(ctx, resources)
				if err != nil {
					return cifrado.ApplicationPlan[*cifrado.MailApplicationRepository]{}, err
				}
				return cifrado.NewMailApplicationPlan(ctx, resources, cifrado.MailApplicationConfig{
					Gateway:   api.NewDrive(s.URL("drive"), resources.HTTP(), nil),
					Source:    api.NewMail(s.URL("mail"), resources.HTTP(), nil),
					Rooms:     api.NewRooms(s.URL("rooms"), resources.HTTP(), nil),
					Authority: authority,
				})
			},
			Mount: func(ctx context.Context, resources *cifrado.Resources[*mx.Client], repository *cifrado.MailApplicationRepository) (cifrado.ApplicationView, error) {
				return mount(ctx, resources, repository)
			},
		},
		MontarBoveda: mount,
		PasarABoveda: func(confirmar, seguir func()) fyne.CanvasObject {
			return mailUI.NuevaPasarABoveda(translator, confirmar, seguir).Objeto()
		},
		OfertaTraspaso: func(confirmar func()) fyne.CanvasObject {
			return mailUI.NuevaOfertaTraspaso(translator, confirmar).Objeto()
		},
		SinComprobar: func(reintentar func()) fyne.CanvasObject {
			return mailUI.NuevaCorreoSinComprobar(translator, reintentar).Objeto()
		},
	})
	if err != nil {
		return nil, err
	}
	host.application = privateApplication
	return host, nil
}

// mount monta el buzón sobre el correo privado ya preparado de una cuenta, en la
// bóveda o en Matrix, y arranca su receptor.
func (h *mailStorage) mount(ctx context.Context, s *sesion.Suite, application fyne.App, translator *i18n.Translator, resources cifrado.Cuenta, repository *cifrado.MailApplicationRepository) (cifrado.ApplicationView, error) {
	data, err := repository.ReadyRepository(ctx)
	if err != nil {
		return cifrado.ApplicationView{}, err
	}
	service, err := api.NewMail(s.URL("mail"), resources.HTTP(), nil).WithPrivateData(data)
	if err != nil {
		return cifrado.ApplicationView{}, err
	}
	//nolint:contextcheck // Construction installs UI callbacks; account IO is bound by CambiarSesion below before mounting.
	screen := mailUI.NuevaPantalla(translator, s.Idioma())
	//nolint:contextcheck // Constructors install deferred UI events; CambiarSesion owns their authenticated lifetime.
	box := nuevoBuzon(s, application, screen, service, resources.HTTP())
	scope := resources.PrivateStorageScope()
	identity := s.URL("id") + "\x00" + scope.Subject + "\x00" + scope.Tenant
	box.CambiarSesion(ctx, identity)
	h.buzon, h.identity = box, identity
	if h.onMount != nil {
		h.onMount(box)
	}

	receiverCtx, stopReceiver := context.WithCancel(ctx)
	receiverDone := make(chan struct{})
	go func() {
		defer close(receiverDone)
		err := repository.RunReceiver(receiverCtx, func(result ingress.PollResult, _ error) {
			if result.Completed == 0 {
				return
			}
			fyne.Do(func() {
				if receiverCtx.Err() == nil && h.buzon == box {
					//nolint:contextcheck // Refrescar uses the current account context retained by CambiarSesion, after receiverCtx is checked.
					box.Refrescar()
				}
			})
		})
		if err != nil && !errors.Is(err, context.Canceled) && receiverCtx.Err() == nil {
			slog.Warn("mail: private ingress receiver stopped")
		}
	}()
	return cifrado.ApplicationView{
		Object: screen.Objeto(),
		Detach: func() {
			stopReceiver()
			box.Parar()
			if h.buzon == box {
				h.buzon, h.identity = nil, ""
			}
		},
		Join: func(ctx context.Context) error {
			select {
			case <-receiverDone:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}, nil
}

// nuevoBuzon cablea el buzón de una cuenta sobre su correo privado (`service`) y le
// da lo que no sale de él. No lo arranca: eso es CambiarSesion, y todo lo de aquí
// tiene que estar puesto antes, porque el arranque pide el resumen de las cuentas
// externas una sola vez.
//
// Las cuentas externas (Gmail, Outlook, Yahoo, iCloud, IMAP y POP3) no viven en el
// correo privado: las sirve la pasarela de integraciones, igual que a la web con el
// correo en la bóveda. Al montar el buzón privado se dejaron de enchufar, y sin
// pasarela el buzón calla: no pedía el resumen, así que las cuentas conectadas desde
// la web no salían en el lateral, y «Añadir cuenta de correo» no abría nada. Va con la
// sesión ligada a la cuenta (`cuenta`), la del resto del buzón: tras cambiar de
// persona, una respuesta en camino no puede salir con el token de la otra.
//
// El mismo cambio dejó fuera lo que el buzón toma de las otras apps. Vuelve lo que la
// web ofrece con el correo en la bóveda: sugerir y elegir direcciones de Contactos,
// «Crear evento» y «Compartir en Rooms», el asistente de Sytue AI, «Clientes de
// correo» y «Trae tu correo». Todo con la sesión de la cuenta, como la pasarela.
//
// Drive NO: «Guardar en Drive» subiría el adjunto, ya descifrado, al Drive del
// servidor sin cifrar, donde el Drive de la bóveda no lo ve, y «Adjuntar de Drive»
// navegaría ese mismo Drive. Vuelve cuando haya un Drive de la bóveda que enchufar.
//
// Va aparte de mount para que la prueba de cableado (private_test.go) lo recorra con
// la sesión, la pasarela y la vuelta del proveedor de verdad, sin bóveda ni Matrix.
func nuevoBuzon(s *sesion.Suite, application fyne.App, screen *mailUI.Pantalla, service mailUI.Servicio, cuenta api.Session) *mailUI.Buzon {
	box := mailUI.NuevoBuzon(screen, service)
	box.AlCambiarDatos = s.AvisarWidget
	box.Entrar = s.Entrar
	// Incoming messages are processed by the authenticated private receiver,
	// not by the legacy plaintext SSE endpoint.
	box.Fondo = func(func()) {}
	gateway := api.NewIntegraciones(s.URL("integrations"), cuenta, nil)
	box.ConCorreoExterno(gateway, func(ctx context.Context, provider, instance string, services ...string) (string, error) {
		// El inicio de sesión en el proveedor vuelve a ESTA app por su esquema
		// (`sytue-mail://connect/callback`), que recoge la sesión de la suite.
		return s.AutorizarCorreo(ctx, gateway, provider, instance, services...)
	})
	contactos := api.NewContacts(s.URL("contacts"), cuenta, nil)
	box.ConContactos(contactos).
		ConLibreta(contactos, s.URL("contacts")).
		ConHub(api.NewHub(s.URL("hub"), cuenta, nil), application).
		ConImportar(gateway, func() {
			_ = api.AbrirFuera(application, ui.PoliticaDePrivacidad(s.Apex(), s.Idioma()))
		})
	box.Asistir = api.NewIA(s.URL("ai"), cuenta, nil).Asistir
	box.URLCuenta = s.URL("id")
	return box
}

func (h *mailStorage) Current(identity string) *mailUI.Buzon {
	if h == nil || h.identity != identity {
		return nil
	}
	return h.buzon
}
