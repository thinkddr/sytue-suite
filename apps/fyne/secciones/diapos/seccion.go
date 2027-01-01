// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package diapos es Sytue Diapos, el editor de presentaciones, como sección
// (`apps/fyne/conjunto`): lo que era `cmd/diapos/main.go` menos lo que es del proceso.
// `cmd/diapos` la ejecuta sola (`conjunto.Solo`); Sytue One, en las tiendas de Apple, la
// lleva dentro.
//
// Arranca en la portada de presentaciones (la de la web en `/diapos/`) y abre una
// presentación por su enlace (`sytue-slides:/edit?id=…`, el mismo documento que abre la
// web en `/diapos/edit?id=…`), que se lee y se guarda en el servicio; por un FICHERO del
// disco con el JSON de un registro `doc:slides`, que se guarda en ese mismo fichero; o
// convertida de Drive, en solo lectura.
//
// La portada y la papelera son las de `editor` (portada.go, papelera.go), compartidas por
// los tres editores; lo que las hace de este producto es montarlas aquí con su tipo, como
// las páginas de su app en la web montan las vistas comunes de `@sytue/office`.
//
// El cuerpo de Montar es el del `main` de antes, línea por línea, como en
// `secciones/bases`.
package diapos

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/anfitrion"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/diapos"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/diapos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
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

func init() { catalogos.Registrar("slides", catalogos.Docs) }

// Seccion es Sytue Diapos.
var Seccion = conjunto.Seccion{
	Producto: "slides",
	Marca:    iconos.Slides,
	// El catálogo es el MISMO que el de Docus y el de Calcus: en la web montan el mismo
	// paquete de la ofimática (`@sytue/office`).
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

// montar es el `main` de Sytue Diapos entre la ventana y la barra.
//
//nolint:gocognit,gocyclo // Es el cuerpo de cmd/diapos/main.go, que el lint exime (cmd/.*/main.go): su complejidad es de enumeración de receptores y partirlo repartiría el orden de arranque.
func montar(c *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, tr := c.Suite, c.App, c.Ventana, c.Traductor
	// Las macros grabadas son de quien ha entrado, como en la web (una clave por `sub`).
	editor.Personal = s.PorPersona()
	idioma := s.Idioma()

	// El Drive de la bóveda para «Guardar en Drive» (ADR 0086): no se abre hasta que
	// la persona lo pulsa con su Drive en la bóveda, y entonces se ofrece desbloquearlo
	// encima del editor.
	driveBoveda := cifrado.NuevoDriveOficina(s, a, w, func(key string) string { return tr.T(key, nil) })

	// La portada de presentaciones y el editor hablan con el repositorio privado
	// cifrado; nunca se entrega un cliente HTTP en claro a la vista.
	d := diapos.NuevaApp(tr.T, idioma, api.NewPrivateDocs(), api.NewPrivateSlides())
	setSlidesClient := func(client *api.Slides) {
		svc := client
		if svc == nil {
			svc = api.NewPrivateSlides()
		}
		docsClient := svc.Docs()
		if docsClient == nil {
			docsClient = api.NewPrivateDocs()
		}
		d.Slides = svc
		if p := d.Portada(); p != nil {
			p.Svc = docsClient
		}
		if d.AbrirArchivo != nil {
			if client != nil {
				d.AbrirArchivo.Svc = docsClient
			} else {
				d.AbrirArchivo.Svc = nil
			}
		}
	}
	d.Asistir = api.NewIA(s.URL("ai"), s.Sesion, nil).Asistir // el panel «Asistente»
	d.Almacen = s.PorPersona()                                // el tamaño de las notas del moderador
	// Lo que copia «Compartir», como en Docus y Calcus: el editor en la web bajo la
	// organización activa (ADR 0056) y el enlace público sin ella.
	org := s.Sesion.Organizacion
	d.EnlaceDoc = func(id string) string { return api.AppURL(s.Apex(), "slides", org(), "edit?id="+url.QueryEscape(id)) }
	d.EnlacePublico = func(token string) string { return api.AppURL(s.Apex(), "slides", "", "s/"+url.PathEscape(token)) }
	// «Presentar con Cast»: programa el directo en Sytue Cast y abre su página de emisión,
	// bajo la organización activa como la web (`urlDeEmision`).
	d.Cast = &diapos.Cast{
		Cliente: api.NewCast(s.URL("cast"), s.Sesion, nil),
		Abrir: func(id string) {
			_ = api.AbrirFuera(a, api.AppURL(s.Apex(), "cast", org(), "studio?live="+url.QueryEscape(id)))
		},
	}
	d.Directorio = api.NewDirectorio(s.URL("id"), s.Sesion, nil)
	// «Llamar desde el documento», en la ventana de Rooms de la web: el título va a Rooms, así que solo
	// con los documentos del servicio (los que tienen Destinos), no con la bóveda ni en local.
	llamadas := &editor.Llamadas{
		Rooms:   api.NewRooms(s.URL("rooms"), s.Sesion, nil),
		Ventana: func(q string) string { return api.AppURL(s.Apex(), "rooms", "", "pip?"+q) },
	}
	// El título es el NOMBRE del producto, que es marca y no se traduce (c.Nombre, el de
	// FyneApp.toml suelta), y con una presentación abierta su título.
	d.AlTitulo = func(t string) {
		if t == "" {
			t = c.Nombre
		}
		w.SetTitle(t)
	}
	// La galería de plantillas de «Crear nuevo» y su selector de tema (editor/plantillas.go).
	d.Portada().ConPlantillas = true
	d.Portada().AlEntrar = func() {
		go func() {
			if err := s.Entrar(context.Background()); err == nil {
				fyne.Do(d.Arrancar)
			}
		}()
	}
	// «Insertar → Imagen» y «Multimedia → Subir fichero…»: el selector de ficheros del
	// SISTEMA (elegirImagen, elegirMedio).
	d.ElegirImagen = editor.ElegirImagen
	d.ElegirMedio = elegirMedio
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
	mount := func(cuenta cifrado.Cuenta, facade *api.Slides, destinos *guardardrive.Destinos) cifrado.ApplicationView {
		d.Drive, d.Llamadas = destinos, llamadas.Si(destinos != nil)
		setSlidesClient(facade)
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
			App: a, Ventana: w, Idioma: tr.Locale(), Producto: "slides", Vida: cuenta.Context(), Alcance: cuenta.PrivateStorageScope(),
			AlFrente: c.Activa,
			Abrir: func(ctx context.Context, e *espacio.Espacio) (*subir.Lote, error) {
				return subir.Documentos(ctx, e, "slides", facade.Docs())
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
				setSlidesClient(nil)
			},
		}
	}

	private, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*office.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*office.Repository]{
			Suite:       s,
			Application: a,
			Window:      w,
			Product:     "slides",
			Translate:   func(key string) string { return tr.T(key, nil) },
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*office.Repository], error) {
				return diaposPlan(ctx, resources, s)
			},
			Mount: func(_ context.Context, resources *cifrado.Resources[*mx.Client], repository *office.Repository) (cifrado.ApplicationView, error) {
				facade, err := api.NewSlides(s.URL("slides"), resources.HTTP(), nil).WithPrivateData(repository)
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
		Soltar: cifrado.SoltarEn(s.URL("slides")),
		Modo: func(ctx context.Context, session api.Session, scope storage.Scope) (string, error) {
			state, err := api.NewSlides(s.URL("slides"), session, nil).PrivateStorageState(ctx, scope)
			return state.Mode, err
		},
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return mount(cuenta, api.NewSlides(s.URL("slides"), cuenta.HTTP(), s.ClienteConAviso(nil)), driveBoveda.Destinos(cuenta)), nil
		},
		// D5: modo local para abrir ficheros del equipo sin sesión o con la fuente retenida.
		Local:          func() (cifrado.ApplicationView, error) { return vistaLocalDiapos(d, setSlidesClient), nil },
		LocalSinSesion: true,
		EtiquetaLocal:  tr.T("list.new.open", nil),
	})
	if err != nil {
		return nil, err
	}

	// `sytue-slides:/edit?id=…` es el documento del servicio, el mismo que abre la web
	// en `/diapos/edit?id=…` (el Hub lo emite desde lo reciente y la búsqueda): se lee y se
	// guarda allí. Es ruta PROPIA: no es la página «no encontrada».
	s.RutaPropiaDe(c.Producto, func(u *url.URL) bool {
		return diapos.IDDeEnlace(u) != "" || api.LeerAccion("slides", u) == "create"
	})
	s.AlAbrirURLDe(c.Producto, func(u *url.URL) {
		// «Nueva presentación» del widget nativo (ADR 0078): la pregunta antes de crear, que espera a que
		// la portada tenga su lista (editor.Portada.PreguntarCrear).
		if api.LeerAccion("slides", u) == "create" {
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
		if id := diapos.IDDeEnlace(u); id != "" {
			montadoMu.Lock()
			if !montado && s.Estado().Dentro() {
				pendienteID = id
				montadoMu.Unlock()
				return
			}
			montadoMu.Unlock()
			fyne.Do(func() { d.AbrirID(id, "") })
		}
	})
	// La conversión en SOLO LECTURA, de reserva: sin sesión o con la fuente retenida,
	// un fichero del disco se convierte en el dispositivo (biblioteca.Importar) sin red.
	cargar := func(ctx context.Context, ap api.Apertura) error {
		imp, err := importarAperturaDiapos(ctx, s, ap)
		if err != nil {
			return err
		}
		if imp.Kind != api.DocSlides {
			return fmt.Errorf("diapos: %q no es una presentación (%s)", imp.Title, imp.Kind)
		}
		fyne.Do(func() { private.AbrirLocal() })
		return d.AbrirImportado(imp) //nolint:contextcheck // lo que el editor pida después (el asistente) lleva su propio plazo, no el de esta apertura
	}
	// «Abrir un archivo» del menú Archivo y de la portada: el selector del sistema y, con
	// lo elegido, lo de la portada de la web —una presentación NUEVA y editable con lo
	// convertido—; lo de otro editor lo abre el sistema con su app.
	d.AbrirArchivo = &editor.AbrirArchivo{
		Tipo:     editor.Presentacion,
		Importar: s.Importar,
		Svc:      nil,
		AbrirID:  d.AbrirID,
		Cargar:   cargar,
		Fuera:    ficheros.Abrir,
		AlFallar: func(string, error) {
			d.Avisar(tr.T("import.error.title", nil), tr.T("import.error.description", nil))
		},
	}
	d.Portada().AlAbrirArchivo = d.AbrirArchivo.Abrir
	// Una presentación pulsada en Drive (`sytue-slides:/open-from-drive?file=…`), soltada
	// en la ventana, abierta con «Abrir con» o en los argumentos se abre EDITABLE, como en
	// la web: la de Drive, en el documento anclado a ese fichero; la de la máquina, en una
	// presentación nueva. Si no se puede abrir, se dice.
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

	return &conjunto.Montada{
		Objeto: private.Objeto(),
		// Diapos sirve sin sesión (abre ficheros del equipo) y lo dice su portada, que
		// ofrece entrar donde iría la lista de recientes.
		Barra: func(b *ui.BarraSuite) { b.ConSinSesionPropia() },
		Arrancar: func() {
			// Con interfaz: lanzada por iOS solo para el widget no se pide la portada.
			private.Start()
			// El argumento es el JSON de un registro `doc:slides` del disco, que se guarda
			// en ese mismo fichero. Un `.pptx` o un `.odp` también llega como argumento,
			// pero ese lo convierte el servicio por `AceptarFicheros`, arriba; y en Linux y
			// en Windows el sistema arranca también así las aperturas por esquema, que
			// atienden los receptores. Es una carga: con escena, que en escritorio es ya.
			if len(os.Args) > 1 && strings.EqualFold(filepath.Ext(os.Args[1]), ".json") {
				private.AbrirLocal()
				abrirJSON(d, os.Args[1])
			}
		},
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

func vistaLocalDiapos(d *diapos.App, setSlidesClient func(*api.Slides)) cifrado.ApplicationView {
	d.Drive, d.Llamadas = nil, nil
	setSlidesClient(nil)
	if p := d.Portada(); p != nil {
		p.Estado = editor.SinSesion
		p.Repintar()
	}
	return cifrado.ApplicationView{
		Object: d.Objeto(),
		Detach: func() {
			d.Drive, d.Llamadas = nil, nil
			setSlidesClient(nil)
		},
	}
}

func importarAperturaDiapos(ctx context.Context, s *sesion.Suite, ap api.Apertura) (api.Importado, error) {
	if ap.Local != "" {
		nombre, datos, err := anfitrion.LeerLocal(ap.Local)
		if err != nil {
			return api.Importado{}, err
		}
		return biblioteca.Importar(nombre, datos, false)
	}
	return s.Importar(ctx, ap)
}

// elegirMedio es «Multimedia → Subir fichero…»: un audio o un vídeo pequeño, que se
// incrusta. Uno grande no se lee: se dice que no cabe.
func elegirMedio(listo func(string, []byte, bool)) {
	editor.ElegirDelSistema(func(rutas []string) {
		ruta, nombre := rutas[0], filepath.Base(rutas[0])
		if diapos.TipoMedio(nombre) == "" {
			return
		}
		if st, err := os.Stat(ruta); err == nil && st.Size() > diapos.MaxMedioIncrustado {
			listo(nombre, nil, true)
			return
		}
		datos, err := os.ReadFile(ruta) //nolint:gosec // G304: la ruta la ha elegido la persona en el diálogo del sistema
		if err != nil {
			return
		}
		listo(nombre, datos, false)
	})
}

// abrirJSON abre un JSON del disco y lo guarda en el mismo sitio.
func abrirJSON(d *diapos.App, ruta string) {
	// La ruta la escribe quien lanza el programa en SU equipo: no cruza ninguna frontera
	// de confianza, que es lo que el análisis de gosec no puede saber.
	crudo, err := os.ReadFile(ruta) //nolint:gosec // G703: argumento de la línea de órdenes
	if err != nil {
		// El permiso denegado del sistema de ficheros es el mismo estado que el 403 del
		// servicio: no es un error, es que esta cuenta no puede ver esto.
		if os.IsPermission(err) {
			d.Fallo(editor.SinPermiso)
			return
		}
		d.Fallo(editor.Error)
		return
	}
	d.AbrirContenido(strings.TrimSuffix(filepath.Base(ruta), filepath.Ext(ruta)), string(crudo), true,
		func(modelo string) error {
			return os.WriteFile(ruta, []byte(modelo), 0o600) //nolint:gosec // G703: el mismo fichero de la línea de órdenes
		})
}
