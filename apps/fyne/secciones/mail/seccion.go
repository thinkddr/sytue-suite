// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package mail es Sytue Mail como sección (`apps/fyne/conjunto`): lo que era
// `cmd/mail/main.go` menos lo que es del proceso. `cmd/mail` la ejecuta sola
// (`conjunto.Solo`) en todas partes salvo en las tiendas de Apple, donde Sytue Mail la
// lleva como sección PRINCIPAL y a Contacts al lado (`cmd/mail/conjunto.go`, etiqueta
// `conjunto`).
//
// El correo privado (en la bóveda o en Matrix, según la autoridad del correo de cada
// cuenta), la libreta de Contacts del buzón, el Drive de la bóveda de «Guardar en
// Drive» y «Adjuntar de Drive» y las cuentas externas están en private.go y libreta.go.
// Aquí, lo que el `main` cableaba alrededor, línea por línea y en su orden: los enlaces
// que esperan al buzón, el fondo y la vuelta, lo que se suelta sobre el redactor, la
// insignia del icono y el inicio de sesión al abrir.
//
// # Los enlaces: `sytue-mail:` y `mailto:`
//
// Lo que entra por `sytue-mail:` es de Mail: el aviso de un correo (`?thread=`), el de
// una petición de acceso a un buzón compartido (`?mailbox=`) y «Redactar» desde otra app
// (`?action=compose`). Lo demás que traiga una ruta es «no encontrado».
//
// `mailto:` abre el redactor con sus destinatarios, su asunto y su cuerpo (api.LeerMailto):
// puede venir de cualquier web, así que ni envía ni adjunta nada. Un fichero de este equipo
// —«Abrir con» o «Enviar con Sytue Mail» del gestor de ficheros— va adjunto a un correo
// nuevo. Dentro de un conjunto la sesión reparte los enlaces por esquema
// (`sesion.Suite.ConSecciones`); lo que no es `sytue-<producto>:` de una de sus secciones es
// de Mail, la principal, y llega aquí. Lo vigila TestMailtoEsDeMail.
package mail

import (
	"net/url"
	"strings"

	"fyne.io/fyne/v2"

	mailUI "git.sytue.eu/sytue/one/apps/fyne/apps/mail"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/mail"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

func init() { catalogos.Registrar("mail", catalogos.Mail) }

// Seccion es Sytue Mail.
var Seccion = conjunto.Seccion{
	Producto:  "mail",
	Marca:     iconos.Mail,
	Traductor: mailUI.Traductor,
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente (siempre Recibidos) y se vuelve a
		// publicar tras cada escritura de Mail y con lo que traiga el vivo del buzón.
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar:    montar,
	SinCuenta: enlocal.Ejecutar,
}

// Ventana de Mail: la medida en la web (1280×744), no la de 1280×800 del resto de la
// suite. Es también la de las pruebas de `apps/mail`.
const (
	anchoVentana = 1280
	altoVentana  = 744
)

// montar es el `main` de Sytue Mail entre la ventana y la barra.
//
//nolint:gocognit,gocyclo // Es el `main` de antes, que .golangci.yml exime en `cmd/*/main.go`: enumera receptores y partirlo repartiría su orden en dos sitios.
func montar(c *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, t := c.Suite, c.App, c.Ventana, c.Traductor

	identidad := ""
	// Los enlaces entrantes esperan al montaje del buzón privado del mismo usuario.
	var pendiente *api.Redactar
	var hiloPendiente, buzonPendiente string
	var ficherosPendientes []string
	// insignia pone el número sobre el icono de la app. Es de la barra de la suite, que
	// se crea después de montar y se le da a Montada.Barra antes de que haya buzón.
	var insignia func(int)

	host, err := newMailStorage(s, a, w, t)
	if err != nil {
		return nil, err
	}
	// La señal del Hub no lleva mensajes. Avisa únicamente al receptor de
	// la identidad montada, que comprueba la entrega antes de anunciarla.
	s.AlCambiarDatos("mail", func() {
		if host.Current(identidad) != nil && host.despertarReceptor != nil {
			host.despertarReceptor()
		}
	})
	s.AlFondo(func() {
		if box := host.Current(identidad); box != nil {
			box.EnSegundoPlano()
		}
	})
	s.AlVolver(func() {
		if box := host.Current(identidad); box != nil {
			box.EnPrimerPlano()
		}
	})
	// El texto o el enlace soltado sobre el redactor entra en el campo donde cae.
	soltar.AlSoltar(w, func(x soltar.Soltado) {
		if box := host.Current(identidad); box != nil {
			box.Soltar(x.ComoTexto(), x.Posicion)
		}
	})
	// Los ficheros, al redactor abierto; el aviso de «Suelta para adjuntar» no llega en
	// Wayland, y soltarlos funciona igual.
	w.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		if box := host.Current(identidad); box != nil {
			box.SoltarFicheros(uris)
		}
	})
	soltar.AlArrastrar(w, func(encima bool) {
		if box := host.Current(identidad); box != nil {
			box.Arrastrar(encima)
		}
	})
	procesarPendientes := func(box *mailUI.Buzon) {
		if pendiente != nil {
			box.RedactarDesde(*pendiente)
			pendiente = nil
		}
		if hiloPendiente != "" {
			box.AbrirHilo(hiloPendiente)
			hiloPendiente = ""
		}
		if buzonPendiente != "" {
			box.AtenderBuzon(buzonPendiente)
			buzonPendiente = ""
		}
		if len(ficherosPendientes) > 0 {
			box.AdjuntarANuevo(ficherosPendientes...)
			ficherosPendientes = nil
		}
	}
	tituloBase := c.Nombre
	if tituloBase == "" {
		tituloBase = "Sytue Mail"
	}
	if host != nil {
		host.onMount = func(box *mailUI.Buzon) {
			// El icono y el título de la ventana llevan los no leídos de la Entrada, no los
			// avisos de correo del Hub (que eran uno y salía siempre un «1»).
			box.AlCambiarNoLeidos = func(n int) {
				w.SetTitle(mailUI.TituloConNoLeidos(tituloBase, n))
				if insignia != nil {
					insignia(n)
				}
			}
			box.Atajos(w.Canvas())
			if identidad != "" {
				procesarPendientes(box)
			}
		}
	}
	arrancar := func(e sesion.Estado) {
		actual := ""
		if e.Dentro() {
			actual = s.URL("id") + "\x00" + e.Sujeto + "\x00" + s.Sesion.Organizacion()
		}
		if actual == identidad {
			return
		}
		identidad = actual
		if actual == "" {
			w.SetTitle(tituloBase)
		}
		if actual != "" && host != nil {
			if box := host.Current(actual); box != nil {
				procesarPendientes(box)
			}
		}
	}
	// Los enlaces de Mail: los de `sytue-mail:`, `mailto:` y los ficheros de este equipo
	// (ver el comentario del paquete).
	s.AlAbrirURLDe(c.Producto, func(u *url.URL) {
		// El aviso de un correo nuevo abre su conversación (`hubnotify.EnlaceHilo`).
		if h, ok := api.LeerHilo(u); ok {
			fyne.Do(func() {
				if host != nil {
					if box := host.Current(identidad); box != nil {
						box.AbrirHilo(h)
						return
					}
				}
				hiloPendiente = h
			})
			return
		}
		// El de una petición de acceso abre el buzón compartido (`hubnotify.EnlaceBuzon`).
		if compartido, ok := api.LeerBuzon(u); ok {
			fyne.Do(func() {
				if host != nil {
					if box := host.Current(identidad); box != nil {
						box.AtenderBuzon(compartido)
						return
					}
				}
				buzonPendiente = compartido
			})
			return
		}
		if uri, ok := sesion.FicheroLocal(u); ok && uri.Scheme() == "file" {
			fyne.Do(func() {
				if host != nil {
					if box := host.Current(identidad); box != nil {
						box.AdjuntarANuevo(uri.Path())
						return
					}
				}
				ficherosPendientes = append(ficherosPendientes, uri.Path())
			})
			return
		}
		r, ok := api.LeerRedactar(u)
		if !ok {
			r, ok = api.LeerMailto(u)
		}
		if ok {
			fyne.Do(func() {
				if host != nil {
					if box := host.Current(identidad); box != nil {
						box.RedactarDesde(r)
						return
					}
				}
				pendiente = &r
			})
		} else if strings.Trim(u.Path, "/") != "" || strings.Trim(u.Opaque, "/") != "" {
			// Con un receptor apuntado, la sesión ya no sabe qué enlaces no son de
			// nadie: una ruta que Mail no atiende es «no encontrada», como antes.
			s.NoEncontrado()
		}
	})
	// Suelta, la ventana aún no se ve; en Sytue Mail, Mail es la principal y se monta al
	// abrir, también antes de enseñarla.
	ventana.PorDefecto(w, fyne.NewSize(anchoVentana, altoVentana))
	s.AlCambiar(arrancar)

	return &conjunto.Montada{
		Objeto: host.Objeto(),
		// La insignia del icono es la del BINARIO (`Metadata().ID`), y en Sytue Mail la
		// principal es Mail: el número es el suyo también con Contacts al frente.
		Barra: func(b *ui.BarraSuite) {
			insignia = b.PonerInsignia
			// «Archivar», «Marcar como leída» y «Responder» del aviso de un correo nuevo.
			b.AlActuarEnAviso("mail.message.received", func(n api.HubNotification, accion, _ string) bool {
				u, err := api.EnLaApp("mail", n.URL)
				if err != nil || host == nil {
					return false
				}
				hilo, _ := api.LeerHilo(u)
				box := host.Current(identidad)
				return box != nil && box.DesdeAviso(hilo, accion, w.RequestFocus)
			})
		},
		// Los servicios de macOS: un correo nuevo con el texto o con los ficheros, sin enviar.
		AlServicio: func(servicio, texto string, rutas []string) {
			box := host.Current(identidad)
			switch {
			case servicio == escritorio.ServicioAdjuntar && box != nil:
				box.AdjuntarANuevo(rutas...)
			case servicio == escritorio.ServicioAdjuntar:
				ficherosPendientes = append(ficherosPendientes, rutas...)
			case box != nil:
				box.RedactarDesde(api.Redactar{Cuerpo: texto})
			default:
				pendiente = &api.Redactar{Cuerpo: texto}
			}
		},
		// Con interfaz: lanzada por iOS solo para el widget, ni buzón ni cargas.
		// Sin sesión, la barra ofrece «Iniciar sesión» y «Usar sin cuenta» (ADR 0116).
		Arrancar: func() {
			host.Start() //nolint:contextcheck // El correo y la libreta viven lo que cada cuenta montada, no este arranque.
			if s.Estado().Dentro() {
				arrancar(s.Estado())
			}
		},
		Cerrar: host.Close,
	}, nil
}
