// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package docus es Sytue Docus como sección (`apps/fyne/conjunto`): lo que era
// `cmd/docus/main.go` menos lo que es del proceso. `cmd/docus` la ejecuta sola
// (`conjunto.Solo`); Sytue One, en las tiendas de Apple, la lleva dentro.
//
// La portada y la papelera son las de `editor` (portada.go, papelera.go), compartidas por
// los tres editores; lo que las hace de este producto es montarlas aquí con su tipo, como
// las páginas de su app en la web montan las vistas comunes de `@sytue/office`.
//
// El cuerpo de Montar es el del `main` de antes, línea por línea, como en
// `secciones/bases`: lo que el `main` hacía con la ventana y la barra antes y después lo
// hace conjunto.Solo.
package docus

import (
	"context"
	"fmt"
	"net/url"
	"sync"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/anfitrion"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/docus"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/subida"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/biblioteca"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/subir"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/office"
	"git.sytue.eu/sytue/one/apps/nucleo/office/guardardrive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

func init() { catalogos.Registrar("docs", catalogos.Docs) }

// Seccion es Sytue Docus.
var Seccion = conjunto.Seccion{
	Producto: "docs",
	Marca:    iconos.Docs,
	// El catálogo es el MISMO para Docus, Calcus y Diapos: en la web montan el mismo
	// paquete de la ofimática (`@sytue/office`) y comparten los 2.195 mensajes. Una copia
	// por binario dejaría la primera corrección en dos de los tres.
	Traductor: func(l i18n.Locale) (*i18n.Translator, error) {
		return i18n.New(l, i18n.Common(), catalogos.Docs())
	},
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente, sin depender de la pantalla, y se
		// vuelve a publicar tras cada escritura del cliente de arriba (ClienteConAviso).
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar:    montar,
	SinCuenta: enlocal.Ejecutar,
}

// montar es el `main` de Sytue Docus entre la ventana y la barra.
//
//nolint:gocognit,gocyclo // Es el cuerpo de cmd/docus/main.go, que el lint exime (cmd/.*/main.go): su complejidad es de enumeración de receptores y partirlo repartiría el orden de arranque.
func montar(c *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, tr := c.Suite, c.App, c.Ventana, c.Traductor
	// Las macros grabadas son de quien ha entrado, como en la web (una clave por `sub`).
	editor.Personal = s.PorPersona()

	// El Drive de la bóveda para «Guardar en Drive» (ADR 0086): no se abre hasta que
	// la persona lo pulsa con su Drive en la bóveda, y entonces se ofrece desbloquearlo
	// encima del editor.
	driveBoveda := cifrado.NuevoDriveOficina(s, a, w, func(key string) string { return tr.T(key, nil) })
	// La portada y el editor hablan con el repositorio privado cifrado; nunca se
	// entrega un cliente HTTP en claro a la vista.
	docs := api.NewPrivateDocs()
	d := docus.NuevaApp(tr.T, tr.Locale(), docs)
	setDocsClient := func(client *api.Docs) {
		svc := client
		if svc == nil {
			svc = api.NewPrivateDocs()
		}
		d.Svc = svc
		if p := d.Portada(); p != nil {
			p.Svc = svc
		}
		if d.AbrirArchivo != nil {
			d.AbrirArchivo.Svc = client
		}
	}
	d.Ventana = w                  // «Pantalla completa» de Vista
	d.Reclamos = s.Sesion.Reclamos // quién firma las marcas del control de cambios
	// Lo que copia «Compartir»: la página del documento en la web y la de un enlace
	// público, `/s/<token>` bajo el prefijo de Docs (la vista de solo lectura de la web).
	// La organización activa encabeza el enlace al editor (ADR 0056); el del enlace
	// PÚBLICO va sin org a propósito: es para quien no tiene sesión, como en la web.
	org := s.Sesion.Organizacion
	d.EnlaceDoc = func(id string) string { return api.AppURL(s.Apex(), "docs", org(), "edit?id="+url.QueryEscape(id)) }
	d.EnlacePublico = func(token string) string { return api.AppURL(s.Apex(), "docs", "", "s/"+url.PathEscape(token)) }
	d.Directorio = api.NewDirectorio(s.URL("id"), s.Sesion, nil)
	// Las conexiones de la organización, para insertar un informe de Power BI.
	d.Integraciones = api.NewIntegraciones(s.URL("integrations"), s.Sesion, nil)
	// «Llamar desde el documento», en la ventana de Rooms de la web: el título va a Rooms, así que solo
	// con los documentos del servicio (los que tienen Destinos), no con la bóveda ni en local.
	llamadas := &editor.Llamadas{
		Rooms:   api.NewRooms(s.URL("rooms"), s.Sesion, nil),
		Ventana: func(q string) string { return api.AppURL(s.Apex(), "rooms", "", "pip?"+q) },
	}
	// El título es el NOMBRE del producto (FyneApp.toml, c.Nombre), y con un documento
	// abierto su título, como Calcus y Diapos. Antes decía «Edit — Sytue Docus» también en
	// la portada.
	d.AlTitulo = func(t string) {
		if t == "" {
			t = c.Nombre
		}
		w.SetTitle(t)
	}
	d.Asistir, d.Idioma = api.NewIA(s.URL("ai"), s.Sesion, nil).Asistir, string(s.Idioma()) // el panel «Asistente»
	// La galería de plantillas de «Crear nuevo» y su selector de tema (editor/plantillas.go).
	d.Portada().ConPlantillas = true
	d.Portada().AlEntrar = func() {
		go func() {
			if err := s.Entrar(context.Background()); err == nil {
				fyne.Do(d.Arrancar)
			}
		}()
	}
	var (
		montadoMu     sync.Mutex
		montado       bool
		montadoCh     = make(chan struct{})
		cerradoCh     = make(chan struct{})
		pendienteID   string
		pendienteCrea bool
	)
	// mount monta la vista sobre la cuenta que toque: la API del servicio, como la web,
	// o los datos ya migrados a Matrix (ADR 0086, «clientes nativos»).
	// Con la API del servicio, «Guardar en Drive» tiene sus dos Drive; con los datos en
	// Matrix no hay servicio al que anclar y la entrada no sale.
	mount := func(cuenta cifrado.Cuenta, facade *api.Docs, destinos *guardardrive.Destinos) cifrado.ApplicationView {
		d.Drive, d.Llamadas = destinos, llamadas.Si(destinos != nil)
		setDocsClient(facade)
		d.Arrancar()
		montadoMu.Lock()
		montado = true
		select {
		case <-montadoCh:
		default:
			close(montadoCh)
		}
		idPendiente, crearPendiente := pendienteID, pendienteCrea
		pendienteID, pendienteCrea = "", false
		montadoMu.Unlock()
		if crearPendiente {
			d.Portada().PreguntarCrear(w.Canvas())
		} else if idPendiente != "" {
			d.AbrirID(idPendiente, "")
		}
		// Lo que se guardó en este equipo sin cuenta, para quien quiera tenerlo también en ella.
		subida.Ofrecer(subida.Oferta{
			App: a, Ventana: w, Idioma: tr.Locale(), Producto: "docs", Vida: cuenta.Context(), Alcance: cuenta.PrivateStorageScope(),
			AlFrente: c.Activa,
			Abrir: func(ctx context.Context, e *espacio.Espacio) (*subir.Lote, error) {
				return subir.Documentos(ctx, e, "docs", facade)
			},
			AlCopiar: d.Portada().Cargar,
		})
		return cifrado.ApplicationView{
			Object: driveBoveda.Envolver(d.Objeto()),
			Detach: func() {
				montadoMu.Lock()
				montado = false
				montadoCh = make(chan struct{})
				montadoMu.Unlock()
				d.Desconectar()
				d.Drive, d.Llamadas = nil, nil
				setDocsClient(nil)
			},
		}
	}

	private, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*office.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*office.Repository]{
			Suite:       s,
			Application: a,
			Window:      w,
			Product:     "docs",
			Translate:   func(key string) string { return tr.T(key, nil) },
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*office.Repository], error) {
				return docusPlan(ctx, resources, s)
			},
			Mount: func(_ context.Context, resources *cifrado.Resources[*mx.Client], repository *office.Repository) (cifrado.ApplicationView, error) {
				facade, err := api.NewDocs(s.URL("docs"), resources.HTTP(), nil).WithPrivateData(repository)
				if err != nil {
					return cifrado.ApplicationView{}, err
				}
				// El widget lee este repositorio mientras esté montado: el servidor de esta
				// cuenta está congelado desde que pasó a Matrix (ADR 0078). Vive lo que la cuenta
				// montada, no esta petición de montaje.
				//nolint:contextcheck // la vida es la de la cuenta (resources.Context).
				s.WidgetDesdeRegistrosPrivados(resources.Context(), resources.HTTP(), facade)
				return mount(resources, facade, nil), nil //nolint:contextcheck // The presenter retains its own mounted lifetime, not this short mount request.
			},
		},
		Soltar: cifrado.SoltarEn(s.URL("docs")),
		Modo: func(ctx context.Context, session api.Session, scope storage.Scope) (string, error) {
			state, err := api.NewDocs(s.URL("docs"), session, nil).PrivateStorageState(ctx, scope)
			return state.Mode, err
		},
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return mount(cuenta, api.NewDocs(s.URL("docs"), cuenta.HTTP(), s.ClienteConAviso(nil)), driveBoveda.Destinos(cuenta)), nil
		},
		// D5: modo local para abrir ficheros del equipo sin sesión o con la fuente retenida.
		Local:          func() (cifrado.ApplicationView, error) { return vistaLocalDocus(d, setDocsClient), nil },
		LocalSinSesion: true,
		EtiquetaLocal:  tr.T("list.new.open", nil),
	})
	if err != nil {
		return nil, err
	}

	// `sytue-docs:/docus/edit?id=…` es el documento del servicio, el mismo que abre la web:
	// llega de «Abrir en la aplicación» del editor web, de la búsqueda y de los avisos.
	// Se lee y se guarda allí. Es ruta PROPIA: no es la página «no encontrada».
	s.RutaPropiaDe(c.Producto, func(u *url.URL) bool {
		return api.IDDeEdicion("docs", u) != "" || api.LeerAccion("docs", u) == "create"
	})
	s.AlAbrirURLDe(c.Producto, func(u *url.URL) {
		// «Nuevo documento» del widget nativo (ADR 0078): la pregunta antes de crear, que espera a que
		// la portada tenga su lista (editor.Portada.PreguntarCrear).
		if api.LeerAccion("docs", u) == "create" {
			montadoMu.Lock()
			if !montado && s.Estado().Dentro() {
				pendienteCrea = true
				montadoMu.Unlock()
				return
			}
			montadoMu.Unlock()
			fyne.Do(func() { d.Portada().PreguntarCrear(w.Canvas()) })
			return
		}
		if id := api.IDDeEdicion("docs", u); id != "" {
			montadoMu.Lock()
			if !montado && s.Estado().Dentro() {
				pendienteID = id
				montadoMu.Unlock()
				return
			}
			montadoMu.Unlock()
			go fyne.Do(func() { d.AbrirID(id, "") }) // puede llegar antes de arrancar el bucle
		}
	})

	// La conversión en SOLO LECTURA, de reserva: sin sesión o con la fuente retenida,
	// un fichero del disco se convierte en el dispositivo (biblioteca.Importar) sin red.
	cargar := func(ctx context.Context, ap api.Apertura) error {
		imp, err := importarAperturaDocus(ctx, s, ap)
		if err != nil {
			return err
		}
		if imp.Kind != api.DocText {
			return fmt.Errorf("docus: %q no es un documento de texto (%s)", imp.Title, imp.Kind)
		}
		fyne.Do(func() {
			private.AbrirLocal()
			d.AbrirConvertido(imp.Title, imp.Content)
			w.SetTitle(imp.Title)
		})
		return nil
	}
	// «Abrir un archivo» del menú Archivo: el selector del sistema y, con lo elegido, lo
	// de la portada de la web —un documento NUEVO y editable con lo convertido—; lo de
	// otro editor lo abre el sistema con su app. El `.txt`, el `.md` y el `.html` no son
	// de ninguna app, pero el `accept` de la portada de la web los admite.
	d.AbrirArchivo = &editor.AbrirArchivo{
		Tipo:     editor.Documento,
		Importar: s.Importar,
		// Un documento nuevo con lo convertido: con los comentarios del fichero.
		ImportarGuardando: s.ImportarGuardando,
		Svc:               nil,
		AbrirID:           d.AbrirID,
		Cargar:            cargar,
		Fuera:             ficheros.Abrir,
		Importa:           []string{"txt", "md", "markdown", "html", "htm"},
		AlFallar: func(string, error) {
			d.Avisar(tr.T("import.error.title", nil), tr.T("import.error.description", nil))
		},
	}
	// Y el mismo, en «Abrir un archivo» de la portada, como en la web.
	d.Portada().AlAbrirArchivo = d.AbrirArchivo.Abrir
	// Un `.docx` pulsado en Drive (`sytue-docs:/open-from-drive?file=…`), soltado en la
	// ventana, abierto con «Abrir con» o en los argumentos se abre EDITABLE, como en la
	// web: el de Drive, en el documento anclado a ese fichero; el de la máquina, en un
	// documento nuevo. Si no se puede abrir, se dice.
	s.AlAbrirFicheroDe(c.Producto, func(ctx context.Context, ap api.Apertura) error {
		if ap.Local == "" && s.Estado().Dentro() {
			montadoMu.Lock()
			listo, ch := montado, montadoCh
			montadoMu.Unlock()
			if !listo {
				select {
				case <-ch:
				case <-cerradoCh:
					return context.Canceled
				case <-ctx.Done():
					return ctx.Err()
				}
			}
		}
		return d.AbrirArchivo.AbrirApertura(ctx, ap)
	})
	s.AceptarFicheros(w, tr.T("import.error.title", nil), tr.T("open.error.description", nil))
	// Y el texto o el enlace soltado sobre la página entra donde cae, como en la web.
	soltar.AlSoltar(w, func(x soltar.Soltado) { d.Soltar(x.ComoTexto(), x.Posicion) })

	return &conjunto.Montada{
		Objeto: private.Objeto(),
		// Docus sirve sin sesión (abre ficheros del equipo) y lo dice su portada, que
		// ofrece entrar donde iría la lista de recientes.
		Barra: func(b *ui.BarraSuite) { b.ConSinSesionPropia() },
		// Con interfaz: lanzada por iOS solo para el widget no se pide la portada.
		Arrancar: private.Start,
		// Lo último que se ha escrito se guarda antes de cerrar.
		AntesDeCerrar: func() bool { return d.AntesDeCerrar(c.Cerrar) },
		Cerrar: func() {
			montadoMu.Lock()
			select {
			case <-cerradoCh:
			default:
				close(cerradoCh)
			}
			montadoMu.Unlock()
			d.Desconectar()
			private.Close()
			driveBoveda.Close()
		},
	}, nil
}

func vistaLocalDocus(d *docus.App, setDocsClient func(*api.Docs)) cifrado.ApplicationView {
	d.Drive, d.Llamadas = nil, nil
	setDocsClient(nil)
	if p := d.Portada(); p != nil {
		p.Estado = editor.SinSesion
		p.Repintar()
	}
	return cifrado.ApplicationView{
		Object: d.Objeto(),
		Detach: func() {
			docus.CallarVoz()
			d.Drive, d.Llamadas = nil, nil
			setDocsClient(nil)
		},
	}
}

func importarAperturaDocus(ctx context.Context, s *sesion.Suite, ap api.Apertura) (api.Importado, error) {
	if ap.Local != "" {
		nombre, datos, err := anfitrion.LeerLocal(ap.Local)
		if err != nil {
			return api.Importado{}, err
		}
		return biblioteca.Importar(nombre, datos, false)
	}
	return s.Importar(ctx, ap)
}
