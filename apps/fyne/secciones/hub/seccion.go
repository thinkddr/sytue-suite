// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package hub es Sytue Hub, la puerta de entrada de la suite, como sección
// (`apps/fyne/conjunto`): lo que era `cmd/hub/main.go` menos lo que es del proceso.
// `cmd/hub` lo ejecuta suelto (`conjunto.SoloCon`, como siempre en Android, el .dmg,
// Linux y Windows) y, en las tiendas de Apple, como la sección PRINCIPAL de Sytue One:
// Inicio, con Docus, Calcus, Diapos, CertiPDF, Notes, Drive, Photos, Bases y ERP al lado
// (`conjunto.Ejecutar`).
//
// Es la sección del armazón: la que pone el menú de la ventana, la bandeja del sistema y
// el atajo global, y la que trae la copia ya abierta (`sesion.Traer`, en el `main`). Lo
// que el `main` hacía con la app, la sesión, la ventana, la barra y el bucle lo hace
// quien la ejecuta.
//
// Para VERLO hace falta una máquina con pantalla; el piloto no la tiene. Lo que sí
// corre en cualquier sitio, sin CGO y sin servidor gráfico, es
// `go test ./apps/hub/...`, que pinta las mismas pantallas con el pintor de software y
// comprueba los píxeles.
//
// # La barra de la suite, y lo que pone el menú de la ventana
//
// Arriba a la derecha van las tres piezas transversales —buscador, avisos y cuenta—,
// que es la barra de `ui.BarraSuite` (§13.6, corregido por el dueño el 2026-09-22).
// Lo que NO lleva es el selector de aplicaciones: ir de un producto a otro es cosa del
// sistema, no de una ventana. Aquí lo que la web pone en ese selector lo pone el MENÚ
// de la ventana, que es lo que un usuario de escritorio espera.
//
// # Dentro de Sytue One
//
// La rejilla de Inicio enseña solo los productos que el binario lleva dentro ([Nueva]):
// Mail, Calendar, Contacts, Cast y Rooms son apps aparte en la tienda, y una tesela que
// las abriera haría de la portada un lanzador (App Review 4.2). Lo que va dentro se abre
// por el camino de siempre (`api.AbrirEn`), que el conjunto recoge antes de que llegue
// al sistema (`api.EnElConjunto`).
package hub

import (
	"context"
	"log/slog"
	"net/url"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/apps/hub"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/hub"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateCalendar "git.sytue.eu/sytue/one/apps/nucleo/calendar"
	privateHub "git.sytue.eu/sytue/one/apps/nucleo/hub"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets/fuentes"
)

func init() { catalogos.Registrar("one", catalogos.Console, catalogos.Portal) }

// Seccion es Sytue Hub suelto: la rejilla de Inicio con todo lo que la instalación
// presenta, como siempre.
var Seccion = Nueva(nil)

// Nueva es Sytue Hub con la rejilla de Inicio limitada a `contenidos`, las claves de
// producto que el binario lleva dentro ("docs", "sheets", "pdf"…: el Producto de cada
// conjunto.Seccion). Es la principal de Sytue One (`cmd/hub` con la etiqueta
// `conjunto`). nil es el Hub suelto ([Seccion]): todos los productos, como siempre.
func Nueva(contenidos []string) conjunto.Seccion {
	h := &inicio{contenidos: slices.Clone(contenidos)}
	return conjunto.Seccion{
		// La clave técnica del Hub es `one` (`sytue-one`, `eu.sytue.one`): ver su
		// `FyneApp.toml`.
		Producto:  "one",
		Marca:     iconos.One,
		Traductor: traductor,
		Widget:    widget,
		Montar:    h.montar,
		SinCuenta: enlocal.Ejecutar,
	}
}

// traductor carga los catálogos del Hub: el común, Console (el catálogo OAuth nativo
// compartido) y Portal.
//
// El idioma lo decide el SISTEMA, con la misma pieza que el móvil y el resto de la
// suite: `sistema.Idioma()` pregunta al sistema operativo y cae al entorno POSIX (es lo
// que da `Suite.Idioma`). No se usa `lang.SystemLocale()` de Fyne porque eso sería una
// segunda respuesta a la misma pregunta, y la otra es la que también sabe contestar en
// Android, donde no hay variables de entorno.
func traductor(idioma i18n.Locale) (*i18n.Translator, error) {
	return i18n.New(idioma, i18n.Common(), catalogos.Console(), catalogos.Portal())
}

// widget publica el widget de One: junta lo de hoy de la suite con su propia Fuente;
// además de sus disparadores, se entera de los avisos del Hub de los productos que
// enseña (fuentes.ProductosDeHub: el correo, la agenda y la actividad reciente).
func widget(s *sesion.Suite, t *i18n.Translator) {
	s.PublicadorWidget(s.FuenteWidget(t), fuentes.ProductosDeHub...)
}

// inicio es lo que [Nueva] sabe antes de montar: qué productos lleva dentro el binario.
type inicio struct {
	// contenidos son las claves de producto de la rejilla; nil, todas.
	contenidos []string
}

// correoEnBoveda es la condición con la que el servidor de Mail rechaza IMAP y SMTP: el
// buzón antiguo de esta persona ya no está en `legacy`. Es la misma pregunta que hace el
// portal (`clientesDeCorreoCortados`).
func correoEnBoveda(ctx context.Context, correo *api.Mail, organizacion, persona string) bool {
	estado, err := correo.PrivateStorageCapabilities(ctx, storage.Scope{Tenant: organizacion, Subject: persona, Product: "mail"})
	return err == nil && estado.Mode != "legacy"
}

// montar es el `main` de Sytue Hub entre la ventana y la barra.
//
// Su complejidad es la de ENUMERACIÓN del `main` de antes, que `.golangci.yml` exime
// por ruta (`cmd/.*/main.go`): cada pieza opcional del Hub (perfil de Apple, clientes,
// bandeja, actualizador, bloqueo, atajo) añade su `if`, y partirla dejaría el orden de
// arranque contado en dos sitios.
//
//nolint:gocognit,gocyclo // el `main` del Hub, pieza a pieza (ver arriba).
func (h *inicio) montar(c *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, t := c.Suite, c.App, c.Ventana, c.Traductor

	// La agenda de «Hoy» espera al calendario que se abre más abajo (calendarioDeLaCuenta).
	agenda := hub.NuevaAgendaDeLaSuite(api.NewMail(s.URL("mail"), s.Sesion, nil))
	// La actividad reciente es la del Hub con la de los repositorios privados que One
	// abre más abajo (lectoresDeLaCuenta): al abrir o cerrar uno, la portada la vuelve a
	// pedir.
	actividad := api.NewHubConPrivados(s.Hub)
	v := hub.NuevaVista(t, a, time.Now()).
		Con(actividad). // el cliente del Hub ya viene con la sesión compartida
		ConBuzon(s.Hub).
		ConCuenta(s.Sesion).
		ConAlmacenamiento(api.NewDrive(s.URL("drive"), s.Sesion, nil)).
		ConAlta(api.NewAccount(s.URL("id"), s.Sesion, nil).AltaCompletada).
		ConExportador(s.Hub).
		ConDescargas(s.Hub).
		ConOrganizaciones(s).
		ConAltaGuiada(api.NewAlta(s.URL("id"), s.Sesion, nil), s.Entrar).
		ConIntegraciones(api.NewIntegraciones(s.URL("integrations"), s.Sesion, nil)).
		ConAgenda(agenda).
		ConApex(s.Apex()).
		// El espacio usado se lee; la facturación es de Admin.
		ConCuota(api.NewDrive(s.URL("drive"), s.Sesion, nil).Quota).
		// Dentro de Sytue One, solo las teselas de lo que va dentro; suelto, todas.
		ConContenidos(h.contenidos)
	v.ConDriveEnSistema(s.DriveEnSistema, s.PonerDriveEnSistema, s.AbrirDriveEnSistema)
	v.ConReidentificarDriveEnSistema(s.DriveEnSistemaPideVolverAEntrar, s.Reidentificar)
	v.ConReidentificarClientesExternos(s.Reidentificar)
	s.AlCambiar(func(sesion.Estado) {
		fyne.Do(func() {
			v.RefrescarDriveEnSistema(s.DriveEnSistema())
			v.RefrescarReauthDriveEnSistema(s.DriveEnSistemaPideVolverAEntrar())
			v.RefrescarSesionClientesExternos()
		})
	})
	v.ConCoordenadasClientesExternos(func(ctx context.Context) (api.Coordenadas, error) {
		return api.CoordenadasDe(ctx, s.URL("id"), nil)
	})
	v.ConCorreoEnBoveda(func(ctx context.Context) bool {
		quien := s.Sesion.SnapshotIdentity()
		return correoEnBoveda(ctx, api.NewMail(s.URL("mail"), s.Sesion, nil), quien.Organization, quien.Subject)
	})
	v.ConAutorizacionClientesExternos(s.Sesion.SnapshotIdentity, s.Sesion.WithAuthorizationIntent)
	// El Hub no aloja el dominio Apple ni un selector Android ligado al dueño.
	// Esos clientes conservan los pasos WebDAV manuales; One primario sigue igual.
	if runtime.GOOS == "linux" || runtime.GOOS == "windows" {
		v.ConMontaje(func(ctx context.Context, _ string) error { return s.AbrirDriveEnSistemaCon(ctx) })
	}
	// El perfil de Apple con su propia contraseña de aplicación: correo, calendario y
	// contactos sin escribir nada. En el Mac se le da al sistema aquí mismo; en el iPhone,
	// que solo instala perfiles desde Safari, se abre allí un enlace de un solo uso.
	cuenta := api.NewAccount(s.URL("id"), s.Sesion, nil)
	v.ConEnlacePerfilApple(cuenta.EnlacePerfilApple)
	// «Primeros pasos» en la portada: lo que a esta persona le queda por dejar listo.
	// Instalada siempre: es la app instalada.
	v.ConPrimerosPasos(s.URL("id"), func(ctx context.Context) ([]api.PasoPendiente, bool) {
		return cuenta.PrimerosPasos(ctx, true)
	})
	switch runtime.GOOS {
	case "darwin":
		v.ConPerfilApple(hub.Mac, func(ctx context.Context) (func() error, error) {
			perfil, err := cuenta.PerfilApple(ctx, sistema.EtiquetaEquipo())
			if err != nil {
				return nil, err
			}
			return func() error { return instalarPerfilApple(ctx, perfil) }, nil
		})
	case "ios":
		v.ConPerfilApple(hub.IPhone, func(ctx context.Context) (func() error, error) {
			enlace, err := cuenta.EnlacePerfilApple(ctx, sistema.EtiquetaEquipo())
			if err != nil {
				return nil, err
			}
			return func() error { return abrirEnSafari(a, enlace) }, nil
		})
	}
	// Thunderbird, Outlook y Android en un clic: la contraseña de aplicación del cliente,
	// copiada y a la vista, y el programa abierto si está en este equipo.
	v.ConClientes(func(ctx context.Context, p hub.Plataforma) (string, error) {
		nueva, err := cuenta.CreateAppPassword(ctx, etiquetaCliente(p))
		return nueva.Password, err
	}, func(p hub.Plataforma) error { return escritorio.AbrirPrograma(string(p)) })
	if runtime.GOOS == "android" {
		v.ConDAVx5()
	}
	integraciones := api.NewIntegraciones(s.URL("integrations"), s.Sesion, nil)
	v.ConConexiones(w, integraciones, func(ctx context.Context, plantilla, instancia string) (string, error) {
		return s.AutorizarApp(ctx, integraciones, plantilla, instancia, "native-apps")
	})
	// El título de la ventana es el de la pantalla. Dentro de un conjunto lo guarda el
	// apoderado de la ventana para cuando el Hub esté al frente (conjunto.Ventana).
	v.AlMostrar = func(d hub.Destino) { w.SetTitle(t.T(d.ClaveTitulo(), nil)) }
	// mount monta la vista sobre la cuenta que toque: la API del servicio, como la web,
	// o los datos ya migrados a Matrix (ADR 0086, «clientes nativos»).
	mount := func(_ cifrado.Cuenta, facade *api.Hub) cifrado.ApplicationView {
		v.ConBuzon(facade)
		v.Arrancar()
		return cifrado.ApplicationView{
			// Los avisos flotantes van por ENCIMA del desplazador: dentro se irían al bajar.
			Object: container.NewStack(v.Desplazable(), v.Avisos()),
			Detach: func() {
				v.ConBuzon(s.Hub)
			},
		}
	}

	// La entrada privada de avisos (ADR 0086): con la fuente de One congelada, lo que
	// mandan los servicios llega cifrado a la cola del Hub; este aparato da de alta su
	// clave de entrada (consentimiento de Rooms, como Mail), lo reclama, lo guarda en el
	// almacén privado y lo confirma.
	consent := cifrado.NewIngressConsent(s.URL("rooms"))
	receivers := &hubReceivers{}
	private, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*privateHub.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*privateHub.Repository]{
			Suite:       s,
			Application: a,
			Window:      w,
			Product:     "hub",
			Translate:   func(key string) string { return t.T(key, nil) },
			BeforeOpen: func(ctx context.Context, resources *cifrado.Resources[*mx.Client], approve cifrado.StorageApproval) error {
				return consent.BeforeOpen(ctx, resources, approve)
			},
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateHub.Repository], error) {
				return hubPlan(ctx, resources, s, consent, receivers)
			},
			Mount: func(ctx context.Context, resources *cifrado.Resources[*mx.Client], repository *privateHub.Repository) (cifrado.ApplicationView, error) {
				facade, err := api.NewHub(s.URL("hub"), resources.HTTP(), nil).WithPrivateData(repository)
				if err != nil {
					return cifrado.ApplicationView{}, err
				}
				view := mount(resources, facade) //nolint:contextcheck // The presenter retains its own mounted lifetime, not this short mount request.
				stop, join := runHubReceiver(ctx, receivers.get(repository), v.RecargarAvisos)
				detach := view.Detach
				view.Detach = func() {
					stop()
					detach()
				}
				view.Join = join
				return view, nil
			},
		},
		Soltar: cifrado.SoltarEn(s.URL("hub")),
		Modo: func(ctx context.Context, session api.Session, scope storage.Scope) (string, error) {
			state, err := api.NewHub(s.URL("hub"), session, nil).PrivateStorageState(ctx, scope)
			return state.Mode, err
		},
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return mount(cuenta, api.NewHub(s.URL("hub"), cuenta.HTTP(), s.ClienteConAviso(nil))), nil
		},
		// La fuente retenida (y el fallo) tapan el Hub entero: lo que no depende de sus
		// avisos se abre en la web, que no está retenida (decisión del dueño, 2026-12-07).
		// «Mi cuenta», abierta en sus sesiones: ahí se revoca un aparato perdido, y sus
		// contraseñas de aplicación están en la tarjeta de al lado. Y «Tus datos», la
		// copia de todo, con la ruta de la tabla que casa las pantallas del Hub con las
		// de la web (hub.Destino.Ruta), no escrita aquí otra vez.
		Atajos: []cifrado.AtajoRetenida{
			{Etiqueta: t.T("account.myAccount", nil), Abrir: func() { _ = api.AbrirFuera(a, s.URL("id")+"/account#sesiones") }},
			{Etiqueta: etiquetaMenu(t.T(hub.ADatos.ClaveTitulo(), nil)), Abrir: func() {
				_ = api.AbrirFuera(a, api.AppURL(s.Apex(), "one", s.Organizacion(), hub.ADatos.Ruta()))
			}},
		},
	})
	if err != nil {
		return nil, err
	}
	calendario := calendarioDeLaCuenta(s, a, w, t, agenda, v, actividad)
	lectores, driveLector := lectoresDeLaCuenta(s, a, w, t, actividad)
	v.Atajos(w.Canvas())
	// ir lleva a una pantalla del Hub desde fuera de su contenido: el menú de la ventana,
	// la bandeja y el atajo global. Dentro de un conjunto, con otra sección al frente,
	// primero trae al Hub (volver a sí misma es Contexto.Abrir de su producto); suelto,
	// el Hub está siempre al frente y es v.Ir sin más.
	ir := func(d hub.Destino) {
		if !c.Activa() {
			_ = c.Abrir(c.Producto, "")
		}
		v.Ir(d)
	}
	// El Hub se queda en la bandeja al cerrar la ventana: es la bandeja de avisos de la
	// suite, y así sigue avisando de lo de las apps cerradas (regla 4 de
	// `ui/avisosistema.go`). Arriba lo de hoy (`hub.MenuBandeja`: avisos sin leer,
	// acciones del día y recientes); debajo la misma lista de pantallas, que además trae
	// la ventana, y los ajustes del sistema.
	traer := func(d hub.Destino) {
		ir(d)
		sesion.MostrarVentana(w)
	}
	ponerMenu(w, runtime.GOOS, menu(t, traer))
	pantallas := menu(t, traer)
	bandeja := fyne.NewMenu(pantallas.Label)
	var delSistema []*fyne.MenuItem
	sinLeer := 0
	firmaAnterior := ""
	montarBandeja := func() {
		hoy := hub.MenuBandeja(t, sinLeer, v.AccesosBandeja(), v.RecientesBandeja(), hub.AccionesBandeja{
			Ir: traer, Saltar: v.Saltar, AbrirURL: v.AbrirURL, AbrirHit: v.AbrirHit,
		})
		items := make([]*fyne.MenuItem, 0, len(hoy.Items)+1+len(pantallas.Items)+len(delSistema)+2)
		items = append(items, hoy.Items...)
		items = append(items, fyne.NewMenuItemSeparator())
		items = append(items, pantallas.Items...)
		items = append(items, delSistema...)
		items = conservarSalirBandeja(items, bandeja.Items)
		firma := firmaMenuBandeja(items)
		if firma == firmaAnterior && len(bandeja.Items) > 0 {
			return
		}
		firmaAnterior = firma
		bandeja.Items = items
		bandeja.Refresh()
	}
	if m := a.Metadata(); m.ID != "" && !a.Driver().Device().IsMobile() {
		// Y el actualizador propio: el Hub es la app que se queda en la bandeja, así que
		// es quien mira si hay versión nueva (`sesion.ElementoActualizar`).
		// En la variante de la Mac App Store no: ahí actualiza la tienda, y un actualizador
		// propio está prohibido.
		delSistema = append(delSistema, fyne.NewMenuItemSeparator(), alIniciarSesion(t, m, bandeja))
		if !escritorio.DeTienda {
			delSistema = append(delSistema, s.ElementoActualizar(t, bandeja))
			if sola := s.ElementoActualizarSola(t, bandeja); sola != nil {
				delSistema = append(delSistema, sola)
			}
		}
		// «Pedir Touch ID al abrir» (o Windows Hello): bloquea la sesión de las trece.
		if b := s.ElementoBloqueo(t, bandeja); b != nil {
			delSistema = append(delSistema, b)
		}
	}
	montarBandeja()
	enBandeja := sesion.Residente(a, w, bandeja)
	if enBandeja {
		// Se vuelve a montar cuando cambia lo de hoy (y el contador, en Barra); llega en el
		// hilo de la interfaz.
		v.AlCambiarHoy(montarBandeja)
	}

	// Las demás apps llaman al Hub por su esquema: «Ver todas» del panel de avisos
	// lanza `sytue-one:/notificaciones`. Una ruta que no es de aquí abre la portada.
	s.AlAbrirURL(func(u *url.URL) {
		if api.LeerAccion("one", u) == "search" {
			traer(hub.ABuscar) // «Buscar en Sytue One» del icono de la app
			return
		}
		if strings.Trim(u.Path, "/") == "" {
			return // «ábrete» (`sesion.Traer`): la ventana ya sale, y se queda donde estaba
		}
		// La fila de la agenda de hoy del widget: su día en Calendar, como en «Hoy».
		if ruta, ok := hub.DiaDeAgenda(u); ok {
			v.AbrirDiaDeAgenda(ruta)
			return
		}
		d, ok := hub.DestinoDeRuta(u.Path)
		v.Ir(d)
		if !ok {
			// Una ruta que el Hub no tiene: la página «no encontrada», y debajo ya el
			// inicio, que es a donde lleva su botón.
			s.NoEncontrado()
		}
	})
	// Quien entra DESPUÉS de abrir la ventana —desde el menú de cuenta o desde otra de
	// las apps— tiene que ver su portada, no el fallo de antes de entrar.
	// conEscena: hasta que corre Arrancar, el AlCambiar solo apunta quién está
	// (sesion.CuandoHayaEscena).
	dentro, conEscena := s.Estado().Dentro(), false
	persona := ""
	s.AlCambiar(func(e sesion.Estado) {
		// Otra persona, otra organización o nadie: lo suyo de este equipo, y al salir se
		// olvidan las búsquedas.
		if p := s.PorPersona().Persona(); conEscena && p != persona {
			persona = p
			v.RecargarPersonal()
		}
		if e.Dentro() && !dentro && conEscena {
			v.Arrancar()
		}
		if e.Dentro() != dentro && conEscena {
			avisosEnSegundoPlano(a, t, e.Dentro())
		}
		dentro = e.Dentro()
	})

	var barra *ui.BarraSuite
	desactivada := false
	m := &conjunto.Montada{
		Objeto: private.Objeto(),
		Titulo: t.T(hub.AInicio.ClaveTitulo(), nil),
		Barra: func(b *ui.BarraSuite) {
			barra = b
			// El canal en directo de la barra es quien dice que el contador ha cambiado: con
			// él se vuelven a montar la bandeja y las insignias de las teselas, sin sondeo.
			b.AlCambiarSinLeer(func(n int) {
				sinLeer = n
				if enBandeja {
					montarBandeja()
				}
				v.RecargarPendientes()
			})
		},
		// Con interfaz: lanzada por iOS solo para el widget no se pide la portada.
		Arrancar: func() {
			if enBandeja {
				// Y, como el sistema en el móvil, despierta el trabajo de las apps
				// cerradas: la copia de seguridad de Photos (sesion.DespertarTareasEnFondo).
				s.DespertarTareasEnFondo(context.Background())
			}
			// Y el atajo global de la suite (Ctrl+Alt+Espacio; ⌃⌥⌘Espacio en macOS) trae
			// su buscador desde cualquier sitio. Sin él —otro programa tiene la
			// combinación, o el escritorio no ofrece atajos— la suite sigue igual.
			if !a.Driver().Device().IsMobile() {
				if _, err := escritorio.Atajo(a.Metadata().ID, t.T(hub.ABuscar.ClaveTitulo(), nil), func() {
					fyne.Do(func() { traer(hub.ABuscar) })
				}); err != nil {
					slog.Info("hub: sin atajo global", "motivo", err)
				}
			}
			conEscena = true
			if barra != nil {
				v.EnPaleta(barra.Paleta(), ir)
			}
			// El orden de las apps, lo fijado, los relojes y las búsquedas: de este equipo y
			// de quien está dentro. Los lee v.Arrancar.
			persona = s.PorPersona().Persona()
			v.ConPersonal(hub.Personal{
				Guardado: s.PorPersona(), Prefs: a.Preferences(),
				Sujeto: func() string { return s.Sesion.SnapshotIdentity().Subject },
			})
			go func() { // la cuenta atrás de «Hoy» y los relojes, a cada minuto en punto
				for {
					time.Sleep(time.Until(time.Now().Truncate(time.Minute).Add(time.Minute)))
					v.Minuto(time.Now())
				}
			}()
			private.Start()
			if calendario != nil {
				calendario.Start()
			}
			// Con la escena, y no antes: lanzada solo para el widget no hay portada que
			// recargar ni repositorios que abrir.
			actividad.AlCambiar(v.RecargarReciente)
			for _, l := range lectores {
				l.Start()
			}
			v.Arrancar()
			if dentro {
				avisosEnSegundoPlano(a, t, true)
			}
		},
		AlDesactivar: func() {
			desactivada = true
		},
		AlActivar: func() {
			if !desactivada {
				return
			}
			desactivada = false
			if driveLector != nil {
				driveLector.Revisar()
				if driveLector.Activo() {
					v.RecargarReciente()
				}
			}
		},
		Cerrar: func() {
			actividad.AlCambiar(nil)
			for _, l := range lectores {
				l.Close()
			}
			if calendario != nil {
				calendario.Close()
			}
			private.Close()
		},
	}
	// Arrancado al iniciar sesión: en la bandeja, sin ventana (`a.Run` en vez de
	// `ShowAndRun`), suelto o de principal de un conjunto.
	if enBandeja && escritorio.ArrancadaAlEntrar() {
		m.Bucle = a.Run
	}
	return m, nil
}

// avisosEnSegundoPlano arranca en Android, con alguien dentro, el servicio en primer
// plano que mantiene vivo al Hub con la app cerrada, y lo para al salir: es el papel que
// en escritorio hace la bandeja (regla 4 de `ui/avisosistema.go`). En los demás
// sistemas no hace nada.
func avisosEnSegundoPlano(a fyne.App, t *i18n.Translator, dentro bool) {
	if !a.Driver().Device().IsMobile() {
		return
	}
	nombre, titulo := a.Metadata().Name, t.T("notifications.title", nil)
	avisosFondo.Lock()
	avisosFondo.vez++
	vez := avisosFondo.vez
	avisosFondo.Unlock()
	go func() {
		// De uno en uno y solo el último: entrar y salir seguidos lanzaban dos rutinas
		// que podían llegar al revés y dejar el servicio arrancado sin nadie dentro.
		avisosFondo.Lock()
		defer avisosFondo.Unlock()
		if vez != avisosFondo.vez {
			return
		}
		var err error
		if dentro {
			err = escritorio.MantenerAvisos(nombre, titulo)
		} else {
			err = escritorio.SoltarAvisos()
		}
		if err != nil {
			slog.Info("hub: el servicio de avisos en segundo plano no ha cambiado", "dentro", dentro, "error", err)
		}
	}()
}

var avisosFondo struct {
	sync.Mutex
	vez uint64
}

// alIniciarSesion es la casilla «Abrir al iniciar sesión» del menú de la bandeja. El Hub
// es la bandeja de avisos de la suite: si arranca solo, los avisos de las apps cerradas
// llegan también antes de abrir ninguna (`escritorio.AlIniciarSesion`).
func alIniciarSesion(t *i18n.Translator, m fyne.AppMetadata, menu *fyne.Menu) *fyne.MenuItem {
	item := fyne.NewMenuItem(t.T("shell.launchAtLogin", nil), nil)
	item.Checked = escritorio.ArrancaAlIniciarSesion(m.ID)
	item.Action = func() {
		exe, err := os.Executable()
		if err == nil {
			err = escritorio.AlIniciarSesion(m.ID, m.Name, exe, !item.Checked)
		}
		if err != nil {
			slog.Warn("hub: no se ha podido cambiar el arranque al iniciar sesión", "error", err)
			return
		}
		// La de la App Store puede quedarse pendiente de que la persona la apruebe en Ajustes.
		item.Checked = escritorio.ArrancaAlIniciarSesion(m.ID)
		menu.Refresh()
	}
	return item
}

// menu es lo que sustituye al selector de aplicaciones: las ocho pantallas del portal,
// en el menú de la ventana y en el de la bandeja.
// ponerMenu pone el menú principal SOLO en macOS, que es donde vive en la barra del
// sistema. En Linux y Windows Fyne lo DIBUJA dentro de la ventana, encima de la barra de la
// suite: una franja clara de 20 px con «Sytue One apps» que la web no tiene (visto en una
// ventana real el 2026-09-27). Allí las mismas pantallas ya están en la bandeja.
func ponerMenu(w fyne.Window, goos string, m *fyne.Menu) {
	if goos == "darwin" {
		w.SetMainMenu(fyne.NewMainMenu(m))
	}
}

func menu(t *i18n.Translator, ir func(hub.Destino)) *fyne.Menu {
	// Solo las pantallas PORTADAS. Un menú con entradas que no llevan a ninguna
	// parte es peor que un menú corto: las que faltan siguen contadas como deuda en
	// el gate de paridad, que es donde se ven.
	destinos := hub.Portadas()
	elementos := make([]*fyne.MenuItem, 0, len(destinos))
	for _, d := range destinos {
		elementos = append(elementos, fyne.NewMenuItem(etiquetaMenu(t.T(d.ClaveTitulo(), nil)), func() { ir(d) }))
	}
	return fyne.NewMenu(t.T("shell.apps", nil), elementos...)
}

// etiquetaMenu quita la marca del título de una pantalla: en el menú de Sytue One,
// «Notificaciones — Sytue One» repite lo que ya dice el propio menú (medido en la bandeja
// de Windows). «Sytue One — Inicio» se queda en «Inicio».
func etiquetaMenu(titulo string) string {
	partes := strings.Split(titulo, " — ")
	quedan := partes[:0]
	for _, p := range partes {
		if strings.TrimSpace(p) != "Sytue One" {
			quedan = append(quedan, p)
		}
	}
	if len(quedan) == 0 {
		return titulo
	}
	return strings.Join(quedan, " — ")
}

// etiquetaCliente es el nombre con el que sale en Mi cuenta la contraseña de `p`:
// «Thunderbird · <equipo>». La de Android es la de un teléfono, que casi nunca es este
// equipo, así que va sin él.
func etiquetaCliente(p hub.Plataforma) string {
	nombre := strings.ToUpper(string(p)[:1]) + string(p)[1:]
	if p == hub.Android {
		return nombre
	}
	return sistema.EtiquetaCliente(nombre)
}

// calendarioDeLaCuenta abre el calendario de la cuenta para la agenda de «Hoy» y del
// widget, como Mail abre la libreta: por la API o, con la cuenta de Calendar en Matrix, su
// repositorio privado (cifrado.NewCalendarApplicationPlan, el mismo que abre Calendar).
// Uno fijo del servidor enseñaba, con la cuenta en Matrix, la agenda congelada (ADR 0078,
// enmienda del 2026-12-05).
//
// No se ve: si su repositorio pide configurar el dispositivo, eso se hace en Calendar, y
// aquí la agenda no está disponible y el widget conserva lo que publicó. nil si no se
// puede preparar; la portada sigue sin agenda.
//
// El widget de One se monta con este calendario y con `actividad`, por la API y por
// Matrix (fuentes.DeOne): así su actividad reciente es la que One lee de los repositorios
// privados que tiene abiertos aunque Calendar siga en el servidor.
func calendarioDeLaCuenta(s *sesion.Suite, a fyne.App, w fyne.Window, t *i18n.Translator, agenda *hub.AgendaDeLaSuite, v *hub.Vista, actividad *api.HubConPrivados) *cifrado.AplicacionRegistros[*privateCalendar.Repository] {
	montar := func(cuenta cifrado.Cuenta, cal *api.Calendars) cifrado.ApplicationView {
		// El widget de One lee esta agenda mientras la cuenta siga montada.
		//nolint:contextcheck // la vida es la de la cuenta (cuenta.Context).
		s.WidgetDesdeRegistrosPrivados(cuenta.Context(), cuenta.HTTP(), fuentes.DeOne{Calendario: cal, Recientes: actividad})
		quitar := agenda.PonerCalendario(cal)
		v.RecargarAgenda()
		return cifrado.ApplicationView{Object: container.NewStack(), Detach: quitar}
	}
	calendario, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*privateCalendar.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*privateCalendar.Repository]{
			Suite: s, Application: a, Window: w, Product: "calendar",
			Translate: func(key string) string { return t.T(key, nil) },
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateCalendar.Repository], error) {
				// Sin aviso de escritura: One no escribe en el calendario, y el widget de
				// Calendar lo publica su app.
				return cifrado.NewCalendarApplicationPlan(ctx, resources, s, nil)
			},
			Mount: func(_ context.Context, resources *cifrado.Resources[*mx.Client], repository *privateCalendar.Repository) (cifrado.ApplicationView, error) {
				cal, err := api.NewCalendars(s.URL("calendar"), resources.HTTP(), nil).WithPrivateData(repository)
				if err != nil {
					return cifrado.ApplicationView{}, err
				}
				return montar(resources, cal), nil
			},
		},
		// Sin Soltar: devolver la fuente al servidor es una decisión de la app de Calendar,
		// no algo que se ofrezca de paso desde One.
		Modo: cifrado.ModoCalendar(s),
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return montar(cuenta, api.NewCalendars(s.URL("calendar"), cuenta.HTTP(), nil)), nil
		},
	})
	if err != nil {
		slog.Warn("hub: sin el calendario de la cuenta; la agenda de «Hoy» no estará disponible", "error", err)
		return nil
	}
	return calendario
}

// conservarSalirBandeja conserva al final el ítem «Salir» (`IsQuit`) que Fyne añadió
// al menú de la bandeja al registrarlo: sustituir `bandeja.Items` por completo lo
// borraba en el primer refresco y dejaba el menú sin opción de salir.
func conservarSalirBandeja(nuevos, anteriores []*fyne.MenuItem) []*fyne.MenuItem {
	for _, it := range nuevos {
		if it != nil && it.IsQuit {
			return nuevos
		}
	}
	var prev *fyne.MenuItem
	for _, it := range anteriores {
		if it != nil && it.IsQuit {
			if prev != nil && prev.IsSeparator {
				nuevos = append(nuevos, prev)
			} else {
				nuevos = append(nuevos, fyne.NewMenuItemSeparator())
			}
			return append(nuevos, it)
		}
		prev = it
	}
	return nuevos
}

// firmaMenuBandeja resume el contenido visible del menú de la bandeja para evitar
// reconstruirlo (`bandeja.Refresh()`) cuando nada ha cambiado.
func firmaMenuBandeja(items []*fyne.MenuItem) string {
	var partes []string
	var escribir func([]*fyne.MenuItem)
	escribir = func(lista []*fyne.MenuItem) {
		for _, it := range lista {
			if it == nil {
				partes = append(partes, "nil")
				continue
			}
			if it.IsSeparator {
				partes = append(partes, "---")
				continue
			}
			et := it.Label
			if it.Checked {
				et += "[c]"
			}
			if it.Disabled {
				et += "[d]"
			}
			if it.IsQuit {
				et += "[q]"
			}
			partes = append(partes, et)
			if it.ChildMenu != nil {
				partes = append(partes, "{")
				escribir(it.ChildMenu.Items)
				partes = append(partes, "}")
			}
		}
	}
	escribir(items)
	return strings.Join(partes, ";")
}
