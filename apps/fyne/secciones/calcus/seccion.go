// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package calcus es Sytue Calcus, la hoja de cálculo, como sección
// (`apps/fyne/conjunto`): lo que era `cmd/calcus/main.go` menos lo que es del proceso.
// `cmd/calcus` la ejecuta sola (`conjunto.Solo`); Sytue One, en las tiendas de Apple, la
// lleva dentro.
//
// Monta lo que la web: la portada con las hojas de cálculo (`/calcus/` en la web) y, al
// abrir una, el editor con el cromo compartido y el lienzo de la hoja, que se guarda en
// el servicio. Un fichero de fuera —de Drive o de la máquina— se enseña convertido y en
// solo lectura.
//
// La portada y la papelera son las de `editor` (portada.go, papelera.go), compartidas por
// los tres editores; lo que las hace de este producto es montarlas aquí con su tipo, como
// las páginas de su app en la web montan las vistas comunes de `@sytue/office`.
//
// El cuerpo de Montar es el del `main` de antes, línea por línea, como en
// `secciones/bases`; el contexto se llama `cx` porque `c` ya era la app de la hoja.
package calcus

import (
	"context"
	"fmt"
	"net/url"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/calcus"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/office"
	"git.sytue.eu/sytue/one/apps/nucleo/office/guardardrive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Seccion es Sytue Calcus.
var Seccion = conjunto.Seccion{
	Producto: "sheets",
	Marca:    iconos.Sheets,
	// El catálogo es el MISMO que el de Docus y el de Diapos: en la web montan el mismo
	// paquete de la ofimática (`@sytue/office`).
	Traductor: func(l i18n.Locale) (*i18n.Translator, error) {
		return i18n.New(l, i18n.Common(), catalogos.Docs())
	},
	Widget: func(s *sesion.Suite, t *i18n.Translator) {
		// El widget nativo lo lee su propia Fuente, sin depender de la pantalla, y se
		// vuelve a publicar tras cada escritura del cliente de arriba (ClienteConAviso).
		s.PublicadorWidget(s.FuenteWidget(t))
	},
	Montar: montar,
}

// montar es el `main` de Sytue Calcus entre la ventana y la barra.
func montar(cx *conjunto.Contexto) (*conjunto.Montada, error) {
	s, a, w, tr := cx.Suite, cx.App, cx.Ventana, cx.Traductor
	// Las macros grabadas son de quien ha entrado, como en la web (una clave por `sub`).
	editor.Personal = s.PorPersona()

	// El Drive de la bóveda para «Guardar en Drive» (ADR 0086): no se abre hasta que
	// la persona lo pulsa con su Drive en la bóveda, y entonces se ofrece desbloquearlo
	// encima del editor.
	driveBoveda := cifrado.NuevoDriveOficina(s, a, w, func(key string) string { return tr.T(key, nil) })
	// La portada y el editor hablan con el repositorio privado cifrado; nunca se
	// entrega un cliente HTTP en claro a la vista.
	c := calcus.NuevaApp(tr.T, tr.Locale(), api.NewPrivateDocs())
	setSheetsClient := func(client *api.Docs) {
		if client == nil {
			client = api.NewPrivateDocs()
		}
		c.Svc = client
		if p := c.Portada(); p != nil {
			p.Svc = client
		}
		c.ImportarAlAbrir(s.Importar)
	}
	// Lo que copia «Compartir»: la página del documento en la web y la de un enlace
	// público, `/s/<token>` bajo el prefijo de Docs (la vista de solo lectura de la web).
	// La organización activa encabeza el enlace al editor (ADR 0056); el del enlace
	// PÚBLICO va sin org a propósito: es para quien no tiene sesión, como en la web.
	org := s.Sesion.Organizacion
	c.EnlaceDoc = func(id string) string { return api.AppURL(s.Apex(), "sheets", org(), "edit?id="+url.QueryEscape(id)) }
	c.EnlacePublico = func(token string) string { return api.AppURL(s.Apex(), "sheets", "", "s/"+url.PathEscape(token)) }
	c.Directorio = api.NewDirectorio(s.URL("id"), s.Sesion, nil)
	c.Reclamos = s.Sesion.Reclamos // quién edita: sus rangos editables de una hoja protegida
	// «Rellenar con IA» va en directo al servicio de IA, por el ingress que el chart abre
	// a las apps nativas; la web pasa por su BFF, que solo reenvía.
	ia := api.NewIA(s.URL("ai"), s.Sesion, nil)
	c.IA = func(ctx context.Context, instruccion, contexto string) (string, error) {
		return ia.Asistir(ctx, api.PeticionIA{Accion: "rellenar", Tipo: "spreadsheet", Instruccion: instruccion, Contexto: contexto})
	}
	// El título es el NOMBRE del producto, que es marca y no se traduce (cx.Nombre, el de
	// FyneApp.toml suelta), y con una hoja abierta su título.
	c.AlTitulo = func(t string) {
		if t == "" {
			t = cx.Nombre
		}
		w.SetTitle(t)
	}
	// La galería de plantillas de «Crear nuevo» y su selector de tema (editor/plantillas.go).
	c.Portada().ConPlantillas = true
	c.Portada().AlEntrar = func() {
		go func() {
			if err := s.Entrar(context.Background()); err == nil {
				fyne.Do(c.Arrancar)
			}
		}()
	}
	// mount monta la vista sobre la cuenta que toque: la API del servicio, como la web,
	// o los datos ya migrados a Matrix (ADR 0086, «clientes nativos»).
	// Con la API del servicio, «Guardar en Drive» tiene sus dos Drive; con los datos en
	// Matrix no hay servicio al que anclar y la entrada no sale.
	mount := func(_ cifrado.Cuenta, facade *api.Docs, destinos *guardardrive.Destinos) cifrado.ApplicationView {
		c.Drive = destinos
		setSheetsClient(facade)
		c.Arrancar()
		return cifrado.ApplicationView{
			Object: driveBoveda.Envolver(c.Objeto()),
			Detach: func() {
				c.Drive = nil
				setSheetsClient(nil)
			},
		}
	}

	private, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[*office.Repository]{
		Matrix: cifrado.PrivateApplicationConfig[*office.Repository]{
			Suite:       s,
			Application: a,
			Window:      w,
			Product:     "sheets",
			Translate:   func(key string) string { return tr.T(key, nil) },
			Build: func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*office.Repository], error) {
				return calcusPlan(ctx, resources, s)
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
			state, err := api.NewDocs(s.URL("docs"), session, nil).SheetsSource().PrivateStorageState(ctx, scope)
			return state.Mode, err
		},
		API: func(cuenta cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return mount(cuenta, api.NewDocs(s.URL("docs"), cuenta.HTTP(), s.ClienteConAviso(nil)), driveBoveda.Destinos(cuenta)), nil
		},
	})

	// `sytue-sheets:/edit?id=…` es el documento del servicio, el mismo que abre la web en
	// `/calcus/edit?id=…` (el Hub lo emite desde lo reciente y la búsqueda): se lee y se
	// guarda allí. Es ruta PROPIA: no es la página «no encontrada».
	s.RutaPropiaDe(cx.Producto, func(u *url.URL) bool { return calcus.IDDeEnlace(u) != "" })
	s.AlAbrirURLDe(cx.Producto, func(u *url.URL) {
		// «Nueva hoja de cálculo» del widget nativo (ADR 0078): la pregunta antes de crear, que espera a que
		// la portada tenga su lista (editor.Portada.PreguntarCrear).
		if api.LeerAccion("sheets", u) == "create" {
			fyne.Do(func() { c.Portada().PreguntarCrear(w.Canvas()) })
			return
		}
		if id := calcus.IDDeEnlace(u); id != "" {
			go fyne.Do(func() { c.AbrirID(id, "") }) // puede llegar antes de arrancar el bucle
		}
	})
	// La conversión en SOLO LECTURA, de reserva: sin sesión o sin permiso para crear, un
	// fichero se enseña así. Lo que el lienzo no entiende, o cualquier fallo antes, sigue
	// en la web.
	cargar := func(ctx context.Context, ap api.Apertura) error {
		imp, err := s.Importar(ctx, ap)
		if err != nil {
			return err
		}
		if imp.Kind != api.DocSheet {
			return fmt.Errorf("calcus: %q no es una hoja de cálculo (%s)", imp.Title, imp.Kind)
		}
		entendida := make(chan bool, 1)
		//nolint:contextcheck // abrir monta el lienzo; lo que recarga luego (comentarios) lo lanza un clic con su propio plazo
		fyne.Do(func() { entendida <- c.AbrirConvertido(imp.Title, imp.Content) })
		select {
		case ok := <-entendida:
			if !ok {
				return fmt.Errorf("calcus: %q trae algo que la hoja nativa no sabe enseñar", imp.Title)
			}
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	// «Abrir un archivo» del menú Archivo y de la portada: el selector del sistema y, con
	// lo elegido, lo de la portada de la web —una hoja NUEVA y editable con lo
	// convertido—; lo de otro editor lo abre el sistema con su app.
	c.PonerAbrir(nil, cargar, ficheros.Abrir)
	c.ImportarAlAbrir(s.Importar)
	// Una hoja pulsada en Drive (`sytue-sheets:/open-from-drive?file=…`), soltada en la
	// ventana, abierta con «Abrir con» o en los argumentos se abre EDITABLE, como en la
	// web: la de Drive, en el documento anclado a ese fichero; la de la máquina, en una
	// hoja nueva. Si no se puede abrir, se dice.
	s.AlAbrirFicheroDe(cx.Producto, c.AbrirApertura)
	s.AceptarFicheros(w, tr.T("import.error.title", nil), tr.T("open.error.description", nil))

	if err != nil {
		return nil, err
	}
	return &conjunto.Montada{
		Objeto: private.Objeto(),
		// Calcus sirve sin sesión (abre ficheros del equipo) y lo dice su portada, que
		// ofrece entrar donde iría la lista de recientes.
		Barra: func(b *ui.BarraSuite) { b.ConSinSesionPropia() },
		// Con interfaz: lanzada por iOS solo para el widget no se pide la portada.
		Arrancar: private.Start,
		// Lo último que se ha escrito, y la celda que siga abierta, se guardan antes de cerrar.
		AntesDeCerrar: func() bool { return c.AntesDeCerrar(cx.Cerrar) },
		Cerrar: func() {
			private.Close()
			driveBoveda.Close()
		},
	}, nil
}
