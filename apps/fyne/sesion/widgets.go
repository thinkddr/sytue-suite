// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/lienzo"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets/fuentes"
)

// VistaWidget binds a pending data request to this app and its adopted identity.
// It contains no token, identity, network client or configurable destination.
type VistaWidget = widgets.View

// esBusquedaAntigua reconoce la acción «Buscar» de los widgets de búsqueda global,
// retirados (ADR 0078, 2026-11-24: no aportaban). Uno que siga en una pantalla de
// inicio hasta que el sistema lo quite aún la puede mandar: abre la app y nada más,
// sin llegar a los receptores de rutas del producto. Vale para el esquema del binario y,
// en un conjunto, para el de cada sección (secciones.go): su widget también la tenía.
func (s *Suite) esBusquedaAntigua(u *url.URL) bool {
	if s.compartida == nil || s.app == nil || u == nil {
		return false
	}
	esquema := u.Scheme
	if !api.EsProducto(strings.TrimPrefix(esquema, "sytue-")) || !strings.HasPrefix(esquema, "sytue-") ||
		!s.esEsquemaDelBinario(esquema) || u.Host != "" || u.User != nil || u.Opaque != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return false
	}
	q, err := url.ParseQuery(u.RawQuery)
	return err == nil && len(q) == 1 && len(q["action"]) == 1 && q.Get("action") == "search"
}

// capturarWidget es la Vista de los publicadores: la sesión y la ÉPOCA adoptadas por
// esta app, nunca una lectura nueva del disco. Se llama al empezar cada ronda. La de una
// sección de un conjunto escribe en el snapshot de su sección (widgets.FicheroSnapshot).
func (s *Suite) capturarWidget() VistaWidget {
	state := s.Estado()
	if !state.Dentro() || s.app == nil {
		return VistaWidget{}
	}
	bundle, alcance := s.app.Metadata().ID, widgets.Capture(state.EpocaSesion)
	if s.producto != "" {
		return widgets.NewViewSeccion(bundle, s.producto, alcance)
	}
	return widgets.NewView(bundle, s.productoWidget(), alcance)
}

// productoWidget es el producto del widget de esta suite: el del binario o, en la de una
// sección, el de la sección.
func (s *Suite) productoWidget() string { return s.productoPropio() }

// widgetsSuite son los publicadores de los widgets de esta app y de qué avisos del Hub
// se entera cada uno. Una app suelta tiene uno, el de su producto; un conjunto, uno por
// sección (secciones.go); sin lector nativo, ninguno.
type widgetsSuite struct {
	mu     sync.Mutex
	prueba *widgets.OpcionesPublicador
	// productos es el widget de cada producto, por su clave (productoWidget), y orden
	// las claves en el orden en que se crearon.
	productos map[string]*widgetProducto
	orden     []string
}

// widgetProducto es el widget de UN producto del binario.
type widgetProducto struct {
	// seccion es la sección del conjunto cuyo snapshot escribe (widgets.FicheroSnapshot);
	// vacía, el producto principal del binario, en `<bundle>.json`.
	seccion string
	pub     *widgets.Publicador
	avisos  []string
	// privada es la Fuente de los productos que leen el repositorio privado que la app
	// tenga abierto (WidgetDesdeDrivePrivado, WidgetDesdeRegistrosPrivados); comunes, los
	// de su FuenteWidget.
	privada fuentes.Privada
	comunes fuentes.Comunes
	// hacer y pintor son lo interactivo y lo diseñado con Fyne (ADR 0096), si este producto
	// los tiene: quién hace lo que se pide desde el widget y quién dibuja su lienzo.
	hacer  widgets.Ejecutor
	pintor widgets.Pintor
}

// widgetLocked es el widget del producto de esta suite, creado si aún no lo hay. Con
// s.widgets.mu.
func (s *Suite) widgetLocked() *widgetProducto {
	clave := s.productoWidget()
	w := s.widgets.productos[clave]
	if w == nil {
		if s.widgets.productos == nil {
			s.widgets.productos = map[string]*widgetProducto{}
		}
		w = &widgetProducto{seccion: s.producto}
		s.widgets.productos[clave] = w
		s.widgets.orden = append(s.widgets.orden, clave)
	}
	return w
}

// publicadoresWidget son los publicadores de TODOS los productos del binario: lo que
// pasa a la sesión (entrar, salir, el bloqueo, volver, el refresco en fondo) les pasa a
// todos.
func (s *Suite) publicadoresWidget() []*widgets.Publicador {
	ws := s.widgetsDelBinario()
	pubs := make([]*widgets.Publicador, 0, len(ws))
	for _, w := range ws {
		pubs = append(pubs, w.pub)
	}
	return pubs
}

// aCadaWidget hace `f` con el publicador de cada producto del binario.
func (s *Suite) aCadaWidget(f func(*widgets.Publicador)) {
	for _, pub := range s.publicadoresWidget() {
		f(pub)
	}
}

// widgetPublicado es un publicador del binario y la sección cuyo snapshot escribe.
type widgetPublicado struct {
	pub     *widgets.Publicador
	seccion string
}

// widgetsDelBinario son los publicadores de todos los productos del binario, en el orden
// en que se crearon, cada uno con su sección.
func (s *Suite) widgetsDelBinario() []widgetPublicado {
	s.widgets.mu.Lock()
	defer s.widgets.mu.Unlock()
	var ws []widgetPublicado
	for _, clave := range s.widgets.orden {
		if w := s.widgets.productos[clave]; w.pub != nil {
			ws = append(ws, widgetPublicado{w.pub, w.seccion})
		}
	}
	return ws
}

// hayPublicadorWidget dice si algún producto del binario publica su widget.
func (s *Suite) hayPublicadorWidget() bool { return len(s.publicadoresWidget()) > 0 }

// esWidgetPrivado: los productos cuyos datos viven, o pueden vivir, en el repositorio
// privado del dispositivo: el Drive en la bóveda o en Matrix (Drive y CertiPDF) y las
// apps de registros con la cuenta en Matrix. Con ellos ahí, su fuente del servidor está
// congelada. Y One, cuya agenda es la de Calendar: la lee del calendario que abre.
func esWidgetPrivado(producto string) bool {
	return producto == "drive" || producto == "pdf" || producto == "one" || fuentes.DeRegistros(producto)
}

// PublicadorWidget crea el publicador del widget de esta app con su Fuente y lo
// engancha a los disparadores comunes (ADR 0078, enmienda del 2026-11-06): entrar y
// salir, el bloqueo, la renovación, volver a primer plano, recuperar la red, las
// escrituras de los clientes de ClienteConAviso, los avisos del Hub de su producto (y
// de `otrosProductos`: One, de los de fuentes.ProductosDeHub), AvisarWidget, el
// latido y la medianoche. Devuelve nil sin lector (Windows, Linux, Apple sin WidgetKit).
// Se llama antes de Arrancar.
//
// Es el de su producto: en la suite de una sección de un conjunto (Seccion), el de esa
// sección, que publica en `<bundle>.<producto>.json` (PublicadorWidgetDe).
func (s *Suite) PublicadorWidget(f widgets.Fuente, otrosProductos ...string) *widgets.Publicador {
	if f == nil || s.app == nil || s.app.Metadata().ID == "" || !widgets.Disponible() {
		return nil
	}
	s.widgets.mu.Lock()
	defer s.widgets.mu.Unlock()
	o := widgets.OpcionesPublicador{}
	if s.widgets.prueba != nil {
		o = *s.widgets.prueba
	}
	w := s.widgetLocked()
	o.Vista, o.Fuente, o.Ejecutor, o.Pintor = s.capturarWidget, f, w.hacer, w.pintor
	w.pub = widgets.NuevoPublicador(o)
	w.avisos = append([]string{s.productoWidget()}, otrosProductos...)
	return w.pub
}

// FuenteWidget es la Fuente del widget de esta app (fuentes.Registrada de su producto),
// con los Comunes de su traductor y la sesión y el apex de la suite: la misma que
// construye el refresco sin ventana de Android, que no corre el `main` (fondo_sinventana.go).
// nil para una app sin widget (la demo).
func (s *Suite) FuenteWidget(t *i18n.Translator) widgets.Fuente {
	if s.app == nil {
		return nil
	}
	fabrica, ok := fuentes.Registrada(s.productoWidget())
	if !ok {
		return nil
	}
	comunes := s.ComunesWidget(t)
	if esWidgetPrivado(s.productoWidget()) {
		// Lo que la app monte al abrir su repositorio privado y, sin él, la registrada: en
		// Drive y CertiPDF falla con fuentes.ErrSinDatosPrivados (se conserva lo publicado);
		// en una app de registros lee el servidor solo si la fuente de la cuenta sigue
		// `legacy`.
		producto := s.productoWidget()
		hacer := fuentes.EjecutorDe(producto, comunes, s.URL, s.Sesion)
		s.widgets.mu.Lock()
		w := s.widgetLocked()
		w.comunes = comunes
		w.pintor = lienzo.PintorDe(producto, lienzo.Contexto{Nombre: fuentes.NombreApp(producto), T: comunes.T})
		if hacer != nil {
			w.hacer = w.privada.Ejecutor()
		}
		s.widgets.mu.Unlock()
		w.privada.Respaldar(fabrica(comunes, s.URL, s.Sesion), hacer)
		return w.privada.Fuente()
	}
	return fabrica(comunes, s.URL, s.Sesion)
}

// WidgetDesdeDrivePrivado hace que el widget de Drive lea, mientras dure `vida`, el
// Drive privado que la app acaba de abrir (`datos`, api.Drive.WithPrivateData) y la cuota
// de la cuenta con `cuenta`, su cliente del servidor; y lo publica ya. Sin ello, la
// fuente del servidor de esa cuenta está congelada y lo nuevo no salía nunca (ADR 0078,
// enmienda del 2026-11-24).
func (s *Suite) WidgetDesdeDrivePrivado(vida context.Context, datos, cuenta *api.Drive) {
	s.montarWidgetPrivado(vida, func(c fuentes.Comunes) widgets.Fuente { return fuentes.Drive(c, datos, cuenta) }, nil)
}

// WidgetDesdePDFPrivado es WidgetDesdeDrivePrivado de CertiPDF: los PDF de su carpeta en
// el Drive privado (`archivos`, api.PDF.WithPrivateDrive) y las peticiones de firma del
// servicio (`firmas`).
func (s *Suite) WidgetDesdePDFPrivado(vida context.Context, archivos, firmas *api.PDF) {
	s.montarWidgetPrivado(vida, func(c fuentes.Comunes) widgets.Fuente { return fuentes.CertiPDF(c, archivos, firmas) }, nil)
}

// WidgetDesdeRegistrosPrivados es WidgetDesdeDrivePrivado de una app de registros
// (Calendar, Contacts, Notes, Photos, Bases, ERP, Cast y la ofimática) con la cuenta en
// Matrix: mientras dure `vida`, su widget lee `datos`, la fachada que la vista acaba de
// montar sobre el repositorio privado (el *api.Calendars, *api.Notes… de WithPrivateData),
// y lo que no es dato privado (la cuota de Cast) con `cuenta`, la sesión de esa cuenta.
// Sin ello leía la fuente del servidor, congelada desde que la cuenta pasó a Matrix
// (ADR 0078, enmienda del 2026-11-24). Una fachada que no es la de su producto no monta
// nada.
//
// En One, `datos` es fuentes.DeOne: el calendario que abre para su agenda (por la API o
// en Matrix) y la actividad del servidor con la de los repositorios privados que One
// tiene abiertos; su widget lo junta con el correo.
func (s *Suite) WidgetDesdeRegistrosPrivados(vida context.Context, cuenta api.Session, datos any) {
	if s.app == nil {
		return
	}
	producto := s.productoWidget()
	s.montarWidgetPrivado(vida, func(c fuentes.Comunes) widgets.Fuente {
		f, _ := fuentes.Privados(producto, c, datos, s.URL, cuenta)
		return f
	}, fuentes.EjecutorPrivado(producto, datos))
}

func (s *Suite) montarWidgetPrivado(vida context.Context, f func(fuentes.Comunes) widgets.Fuente, hacer widgets.Ejecutor) {
	if vida == nil || vida.Err() != nil || s.app == nil || !esWidgetPrivado(s.productoWidget()) {
		return
	}
	s.widgets.mu.Lock()
	w := s.widgetLocked()
	comunes := w.comunes
	s.widgets.mu.Unlock()
	fuente := f(comunes)
	if fuente == nil {
		return
	}
	context.AfterFunc(vida, w.privada.Montar(fuente, hacer))
	s.AvisarWidget()
}

// ProbarWidgetsCon es SOLO para tests: el reloj, el Programar y los plazos de los
// publicadores que cree esta suite después.
func (s *Suite) ProbarWidgetsCon(o widgets.OpcionesPublicador) {
	s.widgets.mu.Lock()
	defer s.widgets.mu.Unlock()
	s.widgets.prueba = &o
}

// publicadorWidget es el publicador del producto de esta suite, o nil.
func (s *Suite) publicadorWidget() *widgets.Publicador {
	s.widgets.mu.Lock()
	defer s.widgets.mu.Unlock()
	if w := s.widgets.productos[s.productoWidget()]; w != nil {
		return w.pub
	}
	return nil
}

// AvisarWidget dice que algo de esta app ha cambiado por una vía que no es una
// escritura propia: el vivo de Mail y de Rooms (SSE, WebSocket). Es seguro llamarlo
// sin publicador.
func (s *Suite) AvisarWidget() {
	if p := s.publicadorWidget(); p != nil {
		p.Avisar()
	}
}

// AvisoDelHub es la barra diciendo que ha llegado un aviso del Hub de `producto`, o
// su señal de cambios (`datos`: algo de ese producto cambió en el servidor).
//
// Del producto propio va con AvisarDelServidor: la señal de una escritura de esta
// misma app vuelve como eco y no debe saltarse el mínimo de AvisarEscritura.
//
// Llega a TODOS los publicadores del binario que se enteran de `producto`: en un
// conjunto, el de su sección y el del principal si lo sigue (One). Y a la pantalla abierta
// que se haya apuntado a él (AlCambiarDatos).
func (s *Suite) AvisoDelHub(producto string) {
	if producto != "" { // vacío sería «todas»: eso es FlujoReabierto
		s.avisarDatos(producto)
	}
	s.relevar(producto) // en Android, One se lo pasa a la app cerrada (relevo.go)
	if producto == s.productoPropio() {
		s.recordatorios.Load().despertar()
	}
	type aviso struct {
		pub    *widgets.Publicador
		propio bool
	}
	var avisos []aviso
	s.widgets.mu.Lock()
	for _, clave := range s.widgets.orden {
		w := s.widgets.productos[clave]
		if w.pub != nil && slices.Contains(w.avisos, producto) {
			avisos = append(avisos, aviso{w.pub, w.avisos[0] == producto})
		}
	}
	s.widgets.mu.Unlock()
	for _, a := range avisos {
		if a.propio {
			a.pub.AvisarDelServidor()
		} else {
			a.pub.Avisar()
		}
	}
}

func (s *Suite) avisarEscrituraWidget() {
	s.recordatorios.Load().despertar()
	if p := s.publicadorWidget(); p != nil {
		p.AvisarEscritura()
	}
}

// AvisarEscritura dice que esta app acaba de escribir por una vía que no es HTTP: el
// Drive privado de Drive y de CertiPDF, en la bóveda o en Matrix (api.Drive.ConAviso,
// api.PDF.ConAviso). Cuenta como una escritura de ClienteConAviso, con su intervalo
// mínimo. Es seguro llamarlo sin publicador.
func (s *Suite) AvisarEscritura() { s.avisarEscrituraWidget() }

// ClienteConAviso envuelve el cliente HTTP de los clientes `api` del PROPIO producto
// (nil: el de siempre): cada escritura con éxito avisa al widget, con el intervalo
// mínimo de AvisarEscritura. Los clientes de presencia, avisos, preferencias y de
// otros productos no se envuelven.
func (s *Suite) ClienteConAviso(base *http.Client) *http.Client {
	return api.ConAvisoDeEscritura(base, s.avisarEscrituraWidget)
}

// ComunesWidget es lo que las Fuentes necesitan de la app: su traductor (el de sus
// pantallas: «Sin título» se dice igual en el widget), la zona y la hora locales y el
// idioma de la suite.
func (s *Suite) ComunesWidget(t *i18n.Translator) fuentes.Comunes {
	var traducir func(string) string
	if t != nil {
		traducir = func(clave string) string { return t.T(clave, nil) }
	}
	return fuentes.Comunes{
		T:      traducir,
		Zona:   func() *time.Location { return time.Local },
		Ahora:  time.Now,
		Idioma: s.Idioma,
	}
}

// plazoCerrarEquipo es lo más que se espera, al abrir, al cerrojo de la suite.
const plazoCerrarEquipo = 2 * time.Second

func (s *Suite) iniciarWidgets(ctx context.Context) {
	// Sin widget nativo que lea (Windows, Linux, Apple sin WidgetKit) no hay nada que
	// avisar ni borrar en cada cambio de sesión.
	if s.app == nil || s.app.Metadata().ID == "" || !widgets.Disponible() {
		return
	}
	// Lo que esta app publicara sin cuenta no es de la cuenta, y con su época puesta no se
	// enseñaría nada de la sesión (ADR 0116). Antes de la primera ronda.
	cerrar, basta := context.WithTimeout(ctx, plazoCerrarEquipo)
	if err := widgets.CerrarEquipo(cerrar); err != nil {
		slog.Warn("sesion: no se ha podido retirar lo publicado sin cuenta", "error", err)
	}
	basta()
	var mu sync.Mutex
	var generation, epoch, subject string
	var locked, initialized bool
	update := func(state Estado) {
		blocked := ajustes.Leer().Bloqueo
		mu.Lock()
		primero := !initialized
		otroQuien := !initialized || epoch != state.EpocaSesion || subject != state.Sujeto || locked != blocked
		renovada := !otroQuien && generation != state.GeneracionSesion
		generation, epoch, subject, locked, initialized = state.GeneracionSesion, state.EpocaSesion, state.Sujeto, blocked, true
		mu.Unlock()
		// Lo que pasa a la sesión les pasa a todos los widgets del binario: en un
		// conjunto, el de cada sección (secciones.go).
		switch {
		case otroQuien && (!state.Dentro() || blocked):
			s.aCadaWidget((*widgets.Publicador).Pausar)
			// Fuera porque Abrir no pudo leer la sesión (iOS la lanza en frío para el
			// refresco con el teléfono bloqueado) no es saber que no hay nadie: lo
			// publicado se queda, con su antigüedad, y los lectores siguen comprobando la
			// época y el bloqueo. Lo borra quien sí lo sabe: salir, el bloqueo, otra
			// identidad.
			if primero && s.fueIlegibleAlAbrir() && !blocked {
				return
			}
			// The provider checks lock/generation even when deleting fails. ClearIf
			// también borra los snapshots de las secciones (widgets.FicheroSnapshot).
			go func() { _ = widgets.ClearIf(ctx, state.EpocaSesion) }()
		case otroQuien:
			go widgets.Notify("")
			s.aCadaWidget((*widgets.Publicador).Reanudar)
		case renovada:
			// La misma persona con otra marca: se reescribe lo último con la marca nueva,
			// sin red si nada ha cambiado desde entonces.
			s.aCadaWidget((*widgets.Publicador).Republicar)
		}
	}
	// También sin escena: lanzada por iOS solo para refrescar el widget, la app sigue
	// a la sesión para pausar, borrar o reanudar (fondo.go).
	s.alCambiarSinEscena(update)
	s.AlVolver(func() {
		update(s.Estado())
		s.aCadaWidget((*widgets.Publicador).Avisar)
	})
	// Al salir a la pantalla de inicio es cuando se mira el widget, y iOS suspende la
	// app segundos después: lo que el antirrebote o la ventana de escrituras tuvieran
	// aplazado se publica ya, con un plazo que cabe en esos segundos.
	s.AlFondo(func() {
		s.aCadaWidget(func(pub *widgets.Publicador) {
			go func() {
				c, parar := context.WithTimeout(ctx, widgets.PlazoAlFondo)
				defer parar()
				_ = pub.PublicarPendiente(c)
			}()
		})
	})
	update(s.Estado())
}
