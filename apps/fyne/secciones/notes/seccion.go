// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package notes es Sytue Notepads como sección (`apps/fyne/conjunto`): lo que era
// `cmd/notes/main.go` menos lo que es del proceso. `cmd/notes` la ejecuta sola
// (`conjunto.Solo`); Sytue One, en las tiendas de Apple, la lleva dentro.
//
// El contenido de la cuenta vive en el repositorio PRIVADO del dispositivo verificado:
// aquí ya no se construye el cliente HTTP legible del servicio. Sin dispositivo
// verificado no se ve contenido —los paneles de cifrado piden verificar y recuperar—
// y ninguna operación cae al texto en claro. Las funciones que necesitan contenido
// legible en el servidor (previsualizar un `doc`, el asistente de IA, compartir) no se
// ofrecen: la fachada privada las rechaza y no existe un interruptor que las simule.
//
// El cuerpo de Montar es el del `main` de antes, línea por línea. Lo que el `main` hacía
// con la barra de la suite al montar la pantalla (⌘K y la hoja de «?») va en
// Montada.Barra, que mira la pantalla en curso al llamarse; y su intercepción del cierre
// —no cerrar con una edición cifrada que aún no ha llegado a su diario— es
// Montada.AntesDeCerrar.
package notes

import (
	"context"
	"net/url"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/notes"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/subida"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/vinculados"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/subir"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

func init() { catalogos.Registrar("notes", catalogos.Notes) }

// Seccion es Sytue Notepads.
var Seccion = conjunto.Seccion{
	Producto:  "notes",
	Marca:     iconos.Notes,
	Traductor: traductor,
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente, SIN la caché de trabajar sin conexión,
		// y se vuelve a publicar tras cada escritura de Notepads.
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar:    montar,
	SinCuenta: enlocal.Ejecutar,
}

// traductor es el catálogo de Notepads sobre el común, en el idioma de la suite.
func traductor(l i18n.Locale) (*i18n.Translator, error) {
	return i18n.New(l, i18n.Common(), catalogos.Notes())
}

// montarNotepads es el camino REAL de arranque de la app: arma el presentador sobre el
// dueño registrado —el mismo que cuenta y drena las fuentes locales— y nunca construye
// el servicio HTTP legible. Las funciones que mandarían contenido al servidor
// (previsualizar un `doc`, el asistente de IA, compartir, enlaces públicos) se quedan
// sin cablear hasta que exista su versión privada: no se simulan.
func montarNotepads(ctx context.Context, repository *notepadsRepository, tr *i18n.Translator, l i18n.Locale, red *offline.Monitor, win fyne.Window, abrirCalendar func(string)) (*notes.Pantalla, error) {
	if repository == nil {
		return nil, cifrado.ErrPrivateResources
	}
	p, err := notes.NuevaPantallaPrivada(ctx, repository.local, tr, l, repository, red, win)
	if err != nil {
		return nil, err
	}
	p.AbrirCalendar = abrirCalendar
	recordadasConBiometria(p, tr)
	return p, nil
}

// montarNotepadsAPI es la app sobre la API del servicio, como la web (ADR 0086,
// «clientes nativos»): para la cuenta cuya fuente de Notes sigue `legacy`. Sin
// almacén local: la cola y los borradores sin conexión son del diario cifrado, que
// esta cuenta no usa.
func montarNotepadsAPI(ctx context.Context, svc *api.Notes, llaves notes.Llaves, tr *i18n.Translator, l i18n.Locale, red *offline.Monitor, win fyne.Window, abrirCalendar func(string)) *notes.Pantalla {
	p := notes.NuevaPantallaConContexto(ctx, tr, l, svc, red, win)
	p.AbrirCalendar = abrirCalendar
	p.Llaves = llaves
	recordadasConBiometria(p, tr)
	return p
}

// recordadasConBiometria: lo que se guardó con Touch ID, Face ID o Windows Hello antes del
// llavero de la suite (ADR 0100) se abre una última vez así y pasa a él.
func recordadasConBiometria(p *notes.Pantalla, tr *i18n.Translator) {
	if metodo, _ := escritorio.Biometria(); metodo != "" {
		p.Recordar = &notes.Recordador{
			Motivo:    tr.T("shell.lock.reasonNotebook", nil),
			Verificar: escritorio.Verificar,
			Leer:      auth.LeerSecreto, Borrar: auth.BorrarSecreto,
		}
	}
}

// seguirPrimerPlano atiende lo que pide irse al fondo y volver, sobre la pantalla en curso.
func seguirPrimerPlano(s *sesion.Suite, enCurso func() *notes.Pantalla) {
	// El bloqueo por inactividad se mira al volver: con el equipo en suspensión, o la app al
	// fondo, sus relojes no corren.
	s.AlVolver(func() {
		if p := enCurso(); p != nil {
			p.ComprobarInactividad()
		}
	})
	// Lo que se esté escribiendo se guarda sin esperar a la pausa: en el móvil, el sistema
	// puede no volver a dejar correr la app.
	s.AlFondo(func() {
		if p := enCurso(); p != nil {
			p.GuardarYa()
		}
	})
}

// montar es el `main` de Sytue Notepads entre la ventana y la barra.
//
//nolint:gocognit // Es el cuerpo de cmd/notes/main.go, que el lint exime (cmd/.*/main.go): su complejidad es de enumeración —cada receptor de la app—, y partirlo repartiría el orden de arranque.
func montar(c *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, tr := c.Suite, c.App, c.Ventana, c.Traductor
	l := s.Idioma()
	// El cliente HTTP de la suite y su MONITOR de conectividad. Con la cuenta en Matrix
	// solo se usa el monitor (el contenido va cifrado por el repositorio del dispositivo
	// verificado); con la cuenta en la API, el cliente es el de la web.
	red, cliente := s.Conexion("notes")
	s.ConRecordatorios(tr, false)

	// El presentador privado en curso y el enlace que llegó antes de montarse: se
	// atiende al montar, como las props `notebookInicial`/`vinculoInicial` de la isla.
	var current *notes.Pantalla
	var pendiente *url.URL
	// anotar es el texto que otra app mandó antes de montarse la pantalla (AlServicio).
	var anotar string
	// noEncontrado es la página «no encontrada» que se pidió cuando aún no había quien
	// la pusiera. Suelta, la barra de la suite —que es quien la pone— se monta DESPUÉS
	// de Montar (conjunto.Solo), y el enlace con el que se lanzó la app llega en cuanto
	// se apunta el receptor, aquí abajo. Se pone al arrancar: el `main` de antes montaba
	// la barra primero, y ese enlace ya salía «no encontrado».
	noEncontrado := false

	// vista engancha lo común de las dos formas de montar: la suite, los servicios
	// vinculados y el enlace que llegó antes de montarse. Lo de la barra (⌘K y los
	// atajos de «?») lo pone Montada.Barra con la pantalla en curso.
	vista := func(p *notes.Pantalla, cuenta cifrado.Cuenta, svc *api.Notes) cifrado.ApplicationView {
		p.VincularAutorizacionSuite(s.Sesion.WithAuthorizationIntent, cuenta.Check)
		// Las páginas del proveedor sin copiarlas ni convertirlas a notas nativas.
		p.ConServiciosVinculados(vinculados.Nuevo(s, w, tr, "notes").Abrir)
		current = p
		p.Arrancar()
		if u := pendiente; u != nil {
			pendiente = nil
			p.AtenderEnlace(u)
		}
		p.Anotar(anotar)
		anotar = ""
		// Lo que se guardó en este equipo sin cuenta, para quien quiera tenerlo también en ella.
		subida.Ofrecer(subida.Oferta{
			App: a, Ventana: w, Idioma: l, Producto: "notes", Vida: cuenta.Context(), Alcance: cuenta.PrivateStorageScope(),
			AlFrente: c.Activa,
			Abrir: func(ctx context.Context, e *espacio.Espacio) (*subir.Lote, error) {
				return subir.Cuadernos(ctx, e, svc)
			},
			AlCopiar: p.Recargar,
		})
		return cifrado.ApplicationView{
			Object: p.Objeto(),
			Detach: func() {
				p.Cerrar()
				if current == p {
					current = nil
				}
			},
			Join: p.Join,
		}
	}
	private, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*notepadsRepository]{
		Matrix: cifrado.PrivateApplicationConfig[*notepadsRepository]{
			Suite: s, Application: a, Window: w, Product: "notes",
			Translate: func(key string) string { return tr.T(key, nil) },
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*notepadsRepository], error) {
				return notesPlan(ctx, resources, s)
			},
			//nolint:contextcheck // The presenter retains its own mounted lifetime, not this short mount request.
			Mount: func(ctx context.Context, resources *cifrado.Resources[*mx.Client], repository *notepadsRepository) (cifrado.ApplicationView, error) {
				organization := repository.PrivateStorageScope().Tenant
				// El widget lee este repositorio mientras esté montado: el servidor de esta
				// cuenta está congelado desde que pasó a Matrix (ADR 0078).
				facade, err := api.NewNotes(s.URL("notes"), resources.HTTP(), nil).WithPrivateData(repository)
				if err != nil {
					return cifrado.ApplicationView{}, err
				}
				s.WidgetDesdeRegistrosPrivados(resources.Context(), resources.HTTP(), facade)
				recordar(resources.Context(), s, tr, facade, true)
				p, err := montarNotepads(ctx, repository, tr, l, red, w, func(ruta string) { _ = api.AbrirEn(a, s.Apex(), "calendar", organization, ruta) }) //nolint:contextcheck // The presenter retains its own mounted lifetime; future gestures must not inherit the mount request.
				if err != nil {
					return cifrado.ApplicationView{}, err
				}
				return vista(p, resources, facade), nil
			},
		},
		Soltar: cifrado.SoltarEn(s.URL("notes")),
		Modo:   cifrado.ModoNotes(s),
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			organization := cuenta.PrivateStorageScope().Tenant
			svc := api.NewNotes(s.URL("notes"), cuenta.HTTP(), s.ClienteConAviso(cliente))
			recordar(cuenta.Context(), s, tr, svc, false)
			p := montarNotepadsAPI(cuenta.Context(), svc, cifrado.NuevasLlavesCuaderno(s, cuenta), tr, l, red, w, func(ruta string) { _ = api.AbrirEn(a, s.Apex(), "calendar", organization, ruta) })
			return vista(p, cuenta, svc), nil
		},
	})
	// Soltar texto o un enlace sobre el cuaderno crea la nota, como en la web.
	soltar.AlSoltar(w, func(x soltar.Soltado) {
		if current != nil {
			current.Soltar(x.Texto, x.URLs, x.Posicion)
		}
	})
	seguirPrimerPlano(s, func() *notes.Pantalla { return current })
	// Los enlaces entrantes: `?notebook=&note=&h=` y `/notebooks/<id>` abren esa nota, y
	// `?link=<tipo>:<id>&label=` crea la nota vinculada, como `pages/index.astro`.
	// Antes del montaje se quedan pendientes y sacan los paneles de verificación al
	// frente, que el buzón de Mail también espera al suyo.
	s.AlAbrirURLDe(c.Producto, func(u *url.URL) {
		fyne.Do(func() {
			if current != nil && current.AtenderEnlace(u) {
				return
			}
			if current == nil {
				if _, ok := notes.LeerEntrante(u); ok {
					pendiente = u
					private.Show()
					return
				}
			}
			if strings.Trim(u.Path, "/") != "" || strings.Trim(u.Opaque, "/") != "" {
				// con un receptor apuntado, la sesión ya no sabe qué no es de nadie
				if !s.NoEncontrado() {
					noEncontrado = true
				}
			}
		})
	})
	if err != nil {
		return nil, err
	}
	return &conjunto.Montada{
		Objeto: private.Objeto(),
		Barra: func(b *ui.BarraSuite) {
			// ⌘K va a la captura del día abierto, si lo hay; si no, la paleta de la suite.
			b.CederAtajoSi(func() bool { return current != nil && current.EnfocarCaptura() })
			// La hoja de «?» de la suite con los atajos de Notepads (atajos_app.go).
			b.ConAtajosDeApp(func() []ui.GrupoDeAtajos {
				if current == nil {
					return nil
				}
				return current.GruposDeAtajos()
			})
		},
		// Con interfaz: lanzada por iOS solo para el widget no se pide nada.
		Arrancar: func() {
			if noEncontrado {
				noEncontrado = false
				s.NoEncontrado()
			}
			private.Start()
		},
		// El menú Servicios de macOS: el texto elegido en otra app, a una nota.
		AlServicio: func(_, texto string, _ []string) {
			if current != nil {
				current.Anotar(texto)
				return
			}
			anotar = texto
			private.Show()
		},
		// Lo recién escrito se guarda antes de cerrar; la ventana espera a que llegue y
		// repite el gesto. Una edición cifrada que no ha llegado a su diario la deja abierta.
		AntesDeCerrar: func() bool { return current == nil || current.AntesDeCerrar(c.Cerrar) },
		Cerrar:        private.Close,
	}, nil
}
