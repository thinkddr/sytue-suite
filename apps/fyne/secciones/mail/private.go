// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"errors"
	"log/slog"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	mailUI "git.sytue.eu/sytue/one/apps/fyne/apps/mail"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateContacts "git.sytue.eu/sytue/one/apps/nucleo/contacts"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/ingress"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/office/guardardrive"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// mailStorage es el correo privado de la app: en la bóveda directa o en Matrix,
// según la autoridad del correo de cada cuenta (cifrado.AplicacionCorreo, ADR
// 0087). La vista y el receptor son los mismos en los dos.
//
// Al lado va la libreta de Contacts de la cuenta (libreta.go), con la misma
// aplicación de registros que la app de Contacts. No se ve: su panel sale encima del
// buzón solo cuando algo del buzón la necesitó y no estaba abierta, como el Drive de
// los originales en Photos.
type mailStorage struct {
	application *cifrado.AplicacionCorreo
	// drive es el Drive de la bóveda de «Guardar en Drive» y «Adjuntar de Drive»: no se
	// abre hasta que se pulsa uno de los dos, y entonces su puerta va encima del buzón.
	drive     *cifrado.DriveOficina
	contactos *cifrado.AplicacionRegistros[*privateContacts.Repository]
	libretas  libretas
	slot      *fyne.Container
	// libretaPedida: el buzón necesitó la libreta y no estaba abierta.
	libretaPedida     bool
	buzon             *mailUI.Buzon
	identity          string
	onMount           func(*mailUI.Buzon)
	despertarReceptor func()
}

func newMailStorage(s *sesion.Suite, application fyne.App, window fyne.Window, translator *i18n.Translator) (*mailStorage, error) {
	translate := func(key string) string { return translator.T(key, nil) }
	host := &mailStorage{drive: cifrado.NuevoDriveOficina(s, application, window, translate)}
	consent := cifrado.NewIngressConsent(s.URL("rooms"))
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
	host.slot = container.NewStack(privateApplication.Objeto())
	contactos, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*privateContacts.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*privateContacts.Repository]{
			Suite: s, Application: application, Window: window, Product: "contacts", Translate: translate,
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateContacts.Repository], error) {
				// Sin aviso de escritura: el widget de Contacts lo publica su app.
				return cifrado.NewContactsApplicationPlan(ctx, resources, s, nil)
			},
			Mount: func(_ context.Context, resources *cifrado.Resources[*mx.Client], repository *privateContacts.Repository) (cifrado.ApplicationView, error) {
				contactos, err := api.NewContacts(s.URL("contacts"), resources.HTTP(), nil).WithPrivateData(repository)
				if err != nil {
					return cifrado.ApplicationView{}, err
				}
				return host.montarLibreta(contactos, resources), nil
			},
		},
		// Sin Soltar: devolver la fuente al servidor es una decisión de la app de
		// Contacts, no algo que se ofrezca de paso desde el correo.
		Modo: cifrado.ModoContacts(s),
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return host.montarLibreta(api.NewContacts(s.URL("contacts"), cuenta.HTTP(), nil), cuenta), nil
		},
	})
	// Sin la libreta, el correo sigue: el buzón no sugiere ni da de alta contactos
	// (errLibretaCerrada) y no se pide su panel. Pasa cuando esta app no puede abrir el
	// almacenamiento privado de Contacts: la sesión solo deja que otra app consuma el
	// de Drive (`storage.NativeReturnApp`), así que un Mail suelto con la libreta en
	// Matrix no la abre. Antes ese error tiraba el montaje entero y Mail se quedaba en
	// «matrix.failed» en todos los sistemas.
	if err != nil {
		slog.Warn("mail: sin la libreta de Contacts; el buzón no sugerirá contactos", "error", err)
		return host, nil
	}
	host.contactos = contactos
	host.libretas.pedir = func() { fyne.Do(host.pedirLibreta) }
	return host, nil
}

// Objeto es lo que va en la ventana: el buzón y, si se pidió, el panel de la libreta.
func (h *mailStorage) Objeto() fyne.CanvasObject { return h.slot }

// Start arranca el correo y la libreta, que decide sola si va por la API o por Matrix.
func (h *mailStorage) Start() {
	h.application.Start()
	if h.contactos != nil {
		h.contactos.Start()
	}
}

// Close desmonta el correo privado, la libreta y el Drive de la bóveda: la ventana se
// cierra.
func (h *mailStorage) Close() {
	if h.contactos != nil {
		h.contactos.Close()
	}
	h.application.Close()
	h.drive.Close()
}

// montarLibreta deja abierta la libreta de una cuenta (por la API o por Matrix) y
// quita su panel. Su vista no enseña nada: la libreta solo se usa desde el buzón.
func (h *mailStorage) montarLibreta(contactos *api.Contacts, cuenta cifrado.Cuenta) cifrado.ApplicationView {
	cerrar := h.libretas.montar(contactos, cuenta.PrivateStorageScope())
	h.libretaPedida = false
	h.render()
	return cifrado.ApplicationView{Object: container.NewStack(), Detach: func() {
		cerrar()
		// Otra cuenta, o salir: lo que pidió el buzón de antes no es de la siguiente.
		h.libretaPedida = false
		h.render()
	}}
}

// pedirLibreta enseña el panel de la libreta (cargando, configurar el dispositivo o
// el fallo con «Reintentar») hasta que se monte. En el hilo de la interfaz.
func (h *mailStorage) pedirLibreta() {
	if h.contactos == nil || h.libretaPedida || h.libretas.abierta.Load() != nil {
		return
	}
	h.libretaPedida = true
	h.render()
}

func (h *mailStorage) render() {
	objeto := h.application.Objeto()
	if h.libretaPedida && h.libretas.abierta.Load() == nil {
		objeto = container.New(ui.Pila{Elastico: 1}, h.contactos.Objeto(), objeto)
	}
	h.slot.Objects = []fyne.CanvasObject{objeto}
	h.slot.Refresh()
	ui.RecolocarBarraSuite(h.slot)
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
	box := nuevoBuzon(s, application, screen, service, resources, &h.libretas, h.drive)
	scope := resources.PrivateStorageScope()
	identity := sesion.IdentidadDeCuenta(s.URL("id"), scope.Subject, scope.Tenant)
	box.CambiarSesion(ctx, identity)
	h.buzon, h.identity = box, identity
	h.despertarReceptor = repository.WakeReceiver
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
					//nolint:contextcheck // ComprobarLlegadasPrivadas y Refrescar usan el contexto de cuenta retenido por CambiarSesion.
					box.ComprobarLlegadasPrivadas()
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
		Object: h.drive.Envolver(screen.Objeto()),
		Detach: func() {
			stopReceiver()
			box.Parar()
			if h.buzon == box {
				h.buzon, h.identity = nil, ""
				h.despertarReceptor = nil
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
// Al montar el buzón privado se dejó de enchufar casi todo lo que no sale del propio
// correo, y el buzón calla sin ello: no ofrece la función y no avisa. Vuelve lo que la
// web de Mail ofrece con el correo en la bóveda (MailApp.tsx, ComposeModal.tsx) y
// FUNCIONA con él. Todo con la sesión ligada a la cuenta (`cuenta.HTTP()`), la del
// resto del buzón: tras cambiar de persona, una respuesta en camino no puede salir con
// el token de la otra. Y los enlaces, con la organización de la cuenta, no con la que
// tenga la suite en ese momento.
//
//   - Las cuentas externas (Gmail, Outlook, Yahoo, iCloud, IMAP y POP3): no viven en el
//     correo privado, las sirve la pasarela de integraciones, como a la web.
//   - «Crear evento» y «Compartir en Rooms», con el apex y la organización de sus
//     enlaces (sin apex, el de Rooms saldría con el dominio de producción). El Hub solo
//     compone el enlace a Calendar con el asunto, el extracto y los participantes —lo
//     mismo que le manda la web— y no guarda nada (services/hub/internal/intents); el
//     evento lo crea Calendar en su almacén. Compartir se compone aquí: asunto y
//     enlace, nunca el cuerpo.
//   - Las invitaciones de fuera, con «Sí / Quizá / No» (`ConInvitaciones`, invitaciones.go).
//   - Contactos: las sugerencias de Para, CC y CCO, «Elegir de Contactos» y «Añadir a
//     Contactos», sobre la libreta de la cuenta (`libretas`, libreta.go): la del
//     servicio de Contacts mientras su fuente siga en `legacy`, como la web, y la de
//     Matrix en cuanto no. Hasta que está abierta, el buzón no lee ni da de alta nada.
//   - El lector con formato (`ConFormato` + `ConImagenesRemotas`): el HTML del correo se
//     pinta con su maqueta, saneado (sin scripts ni formularios, con los `<style>` y
//     atributos clásicos traducidos a estilo en línea) y con las imágenes incrustadas
//     (`cid:` y `data:image/*`) del propio mensaje. Las remotas siguen bloqueadas por
//     defecto y se cargan al pulsar «Mostrar imágenes» (o siempre por remitente en este
//     dispositivo) con validación anti-SSRF HTTPS pública.
//   - El asistente de Sytue AI del redactor (`Asistir`), como en la web. Ojo: manda lo
//     escrito —en una respuesta, con la cita del correo recibido ya descifrado— al
//     servicio de IA, que se lo pasa a un proveedor de modelos. Es la persona quien lo
//     pide, texto a texto; nada sale si no lo usa.
//   - La copia local del redactor, cifrada en el equipo: el redactor privado la escribe
//     al autoguardar y la borra cuando el repositorio privado acepta el borrador.
//   - Drive («Guardar en Drive» y «Adjuntar de Drive»), pero el de la BÓVEDA de la
//     persona (`drive`, cifrado.DriveOficina, ADR 0086) y nunca el del servidor: guardar
//     ahí subiría en claro un adjunto que llegó cifrado, y con el Drive de la persona en
//     la bóveda ese Drive está congelado (rechaza la subida y lista una copia vieja).
//     Guardar deja el adjunto, ya descifrado en el lector, en «Attachments» de la
//     bóveda, con un nombre libre; adjuntar baja el fichero descifrado y lo adjunta con
//     sus bytes, como uno del equipo: un enlace a la bóveda no lo abriría nadie más, así
//     que no hay `URLDrive`. El Drive de la bóveda se abre SOLO al pulsar y la acción
//     espera a que abra —con la clave de Sytue ID del dispositivo la puerta abre sin
//     pedir nada— y se completa; volver a pulsar sería un paso de desbloqueo que no le
//     toca dar a nadie. Solo cuando no puede abrir (sin esa clave en el dispositivo, el
//     Drive aún sin pasar a la bóveda) dice por qué (motivoDriveMail).
//   - «Trae tus datos» (`ConImportar`, desde el 2026-12-06): la pasarela manda cada
//     correo a `POST /api/v1/messages/import` (services/mail), que con el correo en la
//     bóveda lo sella en la cola cifrada de esta cuenta, como el SMTP; el receptor lo
//     guarda en su carpeta con su fecha y sus marcas (apps/nucleo/mail/import_folder.go).
//
// Se queda fuera A PROPÓSITO, como en la web (`useCorreoEnBoveda`), porque con el
// correo en la bóveda no funciona (deuda `mail-privado-drive-importar-imap` en
// apps/frontend/packages/config/src/paridad.ts):
//
//   - «Clientes de correo» (`URLCuenta`, las contraseñas de aplicación de Sytue ID): un
//     cliente IMAP lee el buzón del servidor, y con el correo privado lo que llega va a
//     la cola cifrada de esta cuenta, no a él: el cliente no vería ningún correo nuevo,
//     y lo cifrado no lo puede leer sin un puente local que abra la bóveda.
//
// Va aparte de mount para que la prueba de cableado (private_test.go) lo recorra con
// la sesión y los clientes de verdad, sin bóveda ni Matrix.
// motivoDriveMail es la clave del texto que dice por qué no abrió el Drive de la bóveda:
// las mismas frases que la web (`claveDelMotivo`, apps/frontend/apps/mail/src/client/
// driveDeLaBoveda.ts) para volver a entrar en Sytue ID y para el Drive que aún no ha
// pasado a la bóveda; lo demás, el texto de la puerta (cifrado.MotivoDriveDePaso).
func motivoDriveMail(err error) string {
	switch {
	case errors.Is(err, guardardrive.ErrBovedaSinClave):
		return "drive.vaultSignIn"
	case errors.Is(err, guardardrive.ErrBovedaPendiente):
		return "drive.vaultPending"
	}
	return cifrado.MotivoDriveDePaso(err)
}

func nuevoBuzon(s *sesion.Suite, application fyne.App, screen *mailUI.Pantalla, service mailUI.Servicio, cuenta cifrado.Cuenta, libreta *libretas, drive driveDeLaBoveda) *mailUI.Buzon {
	prefs := s.PorPersona()
	box := mailUI.NuevoBuzon(screen, service).ConFormato().ConImagenesRemotas(nuevasImagenesRemotas(prefs))
	if drive != nil {
		box.ConDriveCifrado(func(ctx context.Context) (*api.Drive, error) {
			return drive.Abierto(ctx, cuenta)
		}, motivoDriveMail)
	}
	sesionCuenta, org := cuenta.HTTP(), cuenta.PrivateStorageScope().Tenant
	box.AlCambiarDatos = s.AvisarWidget
	box.Entrar = s.Entrar
	box.Nombre = func(ctx context.Context) (string, error) {
		yo, err := api.NewAccount(s.URL("id"), sesionCuenta, nil).Me(ctx)
		return yo.Name, err
	}
	// Incoming messages are processed by the authenticated private receiver,
	// not by the legacy plaintext SSE endpoint.
	box.Fondo = func(func()) {}
	box.Apex, box.Org = s.Apex(), func() string { return org }
	box.ConHub(api.NewHub(s.URL("hub"), sesionCuenta, nil), application)
	box.ConInvitaciones(invitaciones{correo: service, calendario: api.NewCalendars(s.URL("calendar"), sesionCuenta, nil)})
	contactos := libreta.de(cuenta.PrivateStorageScope())
	box.ConContactos(contactos).ConLibreta(contactos, s.URL("contacts"))
	box.Asistir = api.NewIA(s.URL("ai"), sesionCuenta, nil).Asistir
	// «Deshacer el envío» y «Lectura» se guardan en este dispositivo, por persona: el
	// servicio las tiene congeladas con el correo en la bóveda (mail/preferencias.go).
	box.Preferencias, box.AjustesDelDispositivo = prefs, true
	// «Clientes de correo» (IMAP/SMTP en Sytue ID) no funciona con el correo en la bóveda
	// (`enBoveda` en MailSettings.tsx): sin URLCuenta la fila sería un botón muerto.
	box.AjustesOcultos = map[string]bool{"mail-clients": true}
	// El mismo almacén cifrado de la suite donde cerrar sesión busca lo que no se subió.
	if almacen, err := sesion.Almacen(); err == nil {
		box.Almacen = almacen
	} else {
		slog.Warn("mail: sin almacén para la copia local del redactor", "error", err)
	}
	gateway := api.NewIntegraciones(s.URL("integrations"), sesionCuenta, nil)
	box.ConCorreoExterno(gateway, func(ctx context.Context, provider, instance string, services ...string) (string, error) {
		// El inicio de sesión en el proveedor vuelve a ESTA app por su esquema
		// (`sytue-mail://connect/callback`), que recoge la sesión de la suite.
		return s.AutorizarCorreo(ctx, gateway, provider, instance, services...)
	})
	box.ConImportar(gateway, func() {
		_ = api.AbrirFuera(application, ui.PoliticaDePrivacidad(s.Apex(), s.Idioma()))
	})
	box.ConNotificacionesSistema(func(av mailUI.AvisoCorreo) {
		destino := escritorio.Destino{Origen: "mail"}
		if av.HiloID != "" {
			destino.Ruta = "/mail/?thread=" + url.QueryEscape(av.HiloID)
		}
		ui.NotificarSistema(application, escritorio.Aviso{
			Titulo:  av.Titulo,
			Cuerpo:  av.Cuerpo,
			Clave:   av.Clave,
			Destino: destino,
			AlPulsar: func() {
				fyne.Do(func() {
					if application != nil && application.Driver() != nil {
						lienzo := screen.Lienzo()
						for _, win := range application.Driver().AllWindows() {
							if lienzo == nil || win.Canvas() == lienzo {
								win.RequestFocus()
								break
							}
						}
					}
					if av.AlAbrir != nil {
						av.AlAbrir()
					}
				})
			},
		})
	})
	return box
}

// driveDeLaBoveda es lo que nuevoBuzon usa de cifrado.DriveOficina: el Drive de la
// bóveda de la cuenta, abierto (esperando a que abra si hace falta). La prueba de
// cableado pone uno en memoria.
type driveDeLaBoveda interface {
	Abierto(ctx context.Context, cuenta cifrado.Cuenta) (*api.Drive, error)
}

func (h *mailStorage) Current(identity string) *mailUI.Buzon {
	if h == nil || h.identity != identity {
		return nil
	}
	return h.buzon
}
