// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// Pantalla es Sytue ERP entero: el menú y lo que ocupe el panel principal.
//
// Es ESTADO, no vista: la app cambia sus campos y llama a Repintar. Todo lo que hay
// aquí son datos y punteros a funciones; el armazón y las vistas ya saben pintarse, y
// por eso los guardianes de píxel no necesitan ni red ni servicio.
//
// La TOPBAR no está, y no es un olvido: es una de las dos exclusiones de paridad
// escritas en `docs/CONVENTIONS.md` §13.6.
type Pantalla struct {
	svc *api.ERP
	tr  *i18n.Translator
	red *offline.Monitor

	// Catalogo es lo que publica el servicio y Permisos lo que esta persona alcanza.
	Catalogo Catalogo
	Permisos Permisos
	// SabePermisos distingue «todavía no se sabe» de «no tiene ninguno». Sin él, el
	// menú saldría vacío mientras llega la respuesta, que es distinto de estar vacío.
	SabePermisos bool
	// Fase es la del CATÁLOGO: sin él no hay ni menú ni lista.
	Fase Fase
	// Recientes son las claves de los últimos modelos abiertos, el más reciente
	// primero y como mucho seis. En la web viven en `sessionStorage` —duran lo que la
	// pestaña—, y aquí lo que dura el proceso, que es lo mismo: no se guarda nada de
	// negocio ni cruza sesiones.
	Recientes []string

	menu   *Menu
	lista  *Lista
	inicio *Bienvenida
	// paleta es la de la suite: la de la barra en cuanto la hay (`Atajos`, `UsarPaleta`)
	// y, en una pantalla suelta (los guardianes) o con otra sección al frente
	// (`SoltarPaleta`), la propia. Ver paleta.go.
	paleta      *ui.PaletaDeLaSuite
	propia      *ui.PaletaDeLaSuite
	dejarPaleta func()
	// pantallasPaleta son los destinos fijos del menú, que la paleta ofrece en «Ir a»;
	// registrosPaleta, lo que contestó el servicio a `consultaRegistros`, y
	// buscandoRegistros, que aún no ha contestado.
	pantallasPaleta   []Destino
	registrosPaleta   []Registro
	consultaRegistros string
	buscandoRegistros bool
	// ficha es el panel del registro abierto; nil, ninguno.
	ficha *Ficha
	altas []*altaRapida
	// avisos es la pila de avisos de la ventana (el `ToastProvider` de la web).
	avisos *ui.PilaAvisos
	// cajon es el menú de módulos abierto: es un cajón a cualquier ancho.
	cajon bool
	// arm es el armazón, UNO para toda la vida de la pantalla: el cajón abierto es suyo
	// —la entrada, el velo, el teclado—, y uno nuevo en cada repintado lo dejaba abierto
	// sin dueño (Escape cerraba el anterior, que ya no estaba en pantalla).
	arm *ui.Armazon
	// Organizacion es el perfil de la organización: decide Facturae y VERI*FACTU.
	// SabeOrg distingue «no hay perfil» (404) de «no se sabe» (un corte).
	Organizacion *api.ERPOrganizacion
	SabeOrg      bool
	// Requisitos es lo que tiene que llevar una factura en el país.
	Requisitos *api.ERPRequisitosFactura
	// revision sube con cada escritura: la lista vuelve a pedir su recuento.
	revision int
	// Vista es lo que ocupa el panel principal cuando no es la lista de un modelo ni la
	// portada: «tareas», «libro» o «balance» (el `vista` de la web).
	Vista string
	// peticiones son las franjas de «Pedir acceso de edición» (peticiones.go).
	peticiones modoPeticiones
	// TareasHoy son las tareas propias que vencen hoy o ya vencieron: la insignia del
	// menú.
	TareasHoy int
	tareas    *Tareas
	// AprobacionesPendientes son las que quien mira puede resolver: la insignia de
	// «Aprobaciones» en el menú. Las suyas esperan a otra persona y no cuentan.
	AprobacionesPendientes int
	aprob                  *Aprobaciones
	// Yo devuelve el `sub` de quien ha entrado (nil o "", no se sabe): para no
	// ofrecerle aprobar lo que pidió o creó.
	Yo    func() string
	libro *Libro
	// oblig es la pantalla de Obligaciones y asistente el de arranque (nil, cerrado).
	oblig     *Obligaciones
	asistente *Asistente
	banco     *Banco
	// tpv es el punto de venta: vive lo que la pantalla, con su cesta.
	tpv *TPV
	// CobrosTPV es donde el punto de venta guarda el cobro enviado y sin confirmar
	// (AlmacenCobroTPVDe); nil, solo en memoria.
	CobrosTPV AlmacenCobroTPV
	// AparcadasTPV es donde guarda las ventas dejadas a un lado (NuevasAparcadasTPV); nil, no
	// se ofrece aparcar.
	AparcadasTPV *AparcadasTPV
	// AbrirApp abre otra app de la suite por su esquema (o la web): el correo que pide
	// una factura se escribe en Sytue Mail. nil, no se ofrece.
	AbrirApp func(producto, ruta string)
	// ElegirFicheros abre el selector de ficheros DEL SISTEMA y le pasa a `listo` las
	// rutas elegidas en el hilo de la interfaz. nil: no hay selector (el móvil, un Linux
	// sin zenity ni kdialog) y no se ofrece ni subir ni importar.
	ElegirFicheros func(listo func(rutas []string))
	// OcultarSinVerbo oculta los gestos cuyo verbo el servicio no concede, en vez de
	// ofrecerlos y dejar que conteste que no (Sytue Office: «Llevar al libro» sin
	// `asentar`). Falso, lo de siempre.
	OcultarSinVerbo bool
	// Salida son el PDF de la factura y su envío por correo (enviar_factura.go). Su valor
	// cero es lo de siempre: la ficha no los ofrece.
	Salida SalidaFactura
	// ComprobarVIES pregunta a VIES, el servicio de la Comisión Europea, por un NIF-IVA
	// (con el país del contacto para el que no lleve prefijo) y devuelve lo que contesta
	// o un FalloVIES (vies.go). Con él, la ficha de un contacto y los contactos nuevos del
	// plan de Sytue AI ofrecen «Comprobar en VIES»; solo se llama al pulsarlo. Nil, no se
	// ofrece: lo de siempre.
	ComprobarVIES func(ctx context.Context, nif, pais string) (ComprobacionVIES, error)
	// ComprobarWebCorreo comprueba la web de un contacto (si contesta, adónde lleva y su
	// título) y si el dominio de cada uno de sus correos recibe correo (webcorreo.go). Con
	// él, la ficha de un contacto y los contactos nuevos del plan de Sytue AI ofrecen
	// «Comprobar la web y el correo»; solo se llama al pulsarlo. Nil, no se ofrece.
	ComprobarWebCorreo func(ctx context.Context, web string, correos []string) ComprobacionWebCorreo
	// verifactu es el estado de VERI*FACTU de la tarjeta de las facturas de cliente;
	// nil, no se sabe (y no se pinta).
	verifactu   *api.ERPEstadoVerifactu
	vfActivando bool
	// Tableros son los guardados de Sytue AI, el más reciente primero; tablero, el que
	// se está viendo (nil, ninguno).
	Tableros []api.ERPTablero
	tablero  *Tablero
	// repintarIA repinta el diálogo de Sytue AI abierto (nil, ninguno): su cuerpo se
	// reparte al ancho de la ventana.
	repintarIA func()
	// facturas es el asistente de facturas abierto (nil, ninguno).
	facturas *AsistenteFacturas
	// importando es el asistente de «Importar desde otro programa» abierto (nil, ninguno).
	importando *ImportarDesde
	// PoliticaURL es la política de privacidad del sitio público, el enlace del
	// `DataFlow` del asistente de importar. Vacía, sin enlace.
	PoliticaURL string
	// panelIA es el panel de Sytue AI abierto por última vez (para los guardianes).
	panelIA *PanelIA
	// envio es el diálogo de enviar la factura abierto por última vez (ídem).
	envio *EnviarFactura
	// scrollMain es el desplazador de `main`: se lleva lo vertical de lo que se desplaza
	// de lado dentro de él.
	scrollMain *container.Scroll
	// contada es lo que contó el último recuento pedido (pedirEstadisticas).
	contada string
	// alPonerMas se llama una vez, cuando llegue la página que se ha pedido (`vecina`).
	alPonerMas func()
	// Recuerdos es donde se guardan las vistas y las columnas de cada lista: de la persona,
	// de su organización y de este dispositivo. nil, no se ofrecen.
	Recuerdos Recuerdos
	// peticionesLista includes cached background refreshes, whose visible phase is
	// already Listo. A pull must not duplicate any of those requests.
	peticionesLista int

	// cache es lo ya visto por (modelo, búsqueda, estado, orden, papelera). Volver a
	// una lista la pinta AL INSTANTE con lo que había y la refresca por detrás, que es
	// lo que hace la web con su `Map`: es la diferencia entre una app que se siente
	// instantánea y una que parpadea en cada clic. Vive lo que el proceso y se olvida
	// entera de un modelo en cuanto se escribe en él.
	cache map[string]Pagina
	// mu guarda `cache` y `espera`: el reloj de la búsqueda dispara en otra rutina.
	mu     sync.Mutex
	espera *time.Timer
	// esperaPaleta y cancelarPaleta son la búsqueda de registros de la paleta que
	// espera a que se deje de teclear y la petición en vuelo.
	esperaPaleta   *time.Timer
	cancelarPaleta context.CancelFunc

	// Ventana es el tamaño del lienzo. Decide el reparto del contenido y dónde cae la
	// paleta.
	Ventana fyne.Size
	// Plazo es cuánto se espera a una petición. Se deja abierto para el guardián.
	Plazo time.Duration

	raiz *fyne.Container
	// fondo lanza el trabajo que habla con la red. Es `go f()`; los guardianes lo
	// cambian por `f()` para que la carga entera ocurra en su rutina y en orden, sin
	// relojes ni carreras.
	fondo func(func())
	// lienzo es el de la ventana, para mover el foco (la paleta al abrirse, «/»). Nil
	// hasta `Atajos`, y en los guardianes.
	lienzo fyne.Canvas
}

// NuevaPantalla monta la aplicación. `svc` puede ser nil: la pantalla se pinta igual y
// se queda en la fase que se le ponga, que es lo que hace el guardián.
func NuevaPantalla(tr *i18n.Translator, svc *api.ERP, red *offline.Monitor) *Pantalla {
	p := &Pantalla{
		svc: svc, tr: tr, red: red,
		Plazo:   30 * time.Second,
		Ventana: fyne.NewSize(1280, 800),
		lista:   NuevaLista(tr),
		inicio:  NuevaBienvenida(tr),
		menu:    &Menu{Plegadas: map[string]bool{}},
		cache:   map[string]Pagina{},
		fondo:   func(f func()) { go f() },
		avisos:  ui.NuevaPilaAvisos(),
		tareas:  NuevaTareas(tr),
		aprob:   NuevaAprobaciones(tr),
		libro:   &Libro{tr: tr, loc: tr.Locale()},
		oblig:   NuevaObligaciones(tr),
		banco:   NuevoBanco(tr),
		tpv:     NuevoTPV(tr),
	}
	p.enganchar()
	p.propia = ui.NuevaPaletaDeLaSuite(tr)
	p.usarPaleta(p.propia)
	return p
}

func (p *Pantalla) t(clave string, vars ...i18n.Vars) string {
	var v i18n.Vars
	if len(vars) > 0 {
		v = vars[0]
	}
	return p.tr.T(clave, v)
}

// PuedeLeer es `puedeLeer` de ErpApp.tsx: mientras no se sepan los permisos se enseña
// todo y manda el servicio, que es quien responde 403. En cuanto se saben, un módulo
// sin nivel concedido NO se ofrece: enseñar un área que va a dar 403 es prometer algo
// que no se puede cumplir.
func (p *Pantalla) PuedeLeer(modulo string) bool {
	return !p.SabePermisos || p.Permisos.Alcanza(modulo, api.ERPLectura)
}

// AreasVisibles son los módulos ENCENDIDOS en los que esta persona tiene lectura, que
// es exactamente lo que la web pone en la barra.
func (p *Pantalla) AreasVisibles() []Modulo {
	var out []Modulo
	for _, m := range p.Catalogo.Modulos {
		if slices.Contains(p.Catalogo.Activos, m.Clave) && p.PuedeLeer(m.Clave) {
			out = append(out, m)
		}
	}
	return out
}

// Modelos son todos los del catálogo, encendidos o no: es lo que ve la paleta.
func (p *Pantalla) Modelos() []Modelo {
	var out []Modelo
	for _, m := range p.Catalogo.Modulos {
		out = append(out, m.Modelos...)
	}
	return out
}

// Objeto arma el armazón con el menú y la vista, y la paleta por encima. Vigila su
// propio tamaño: el reparto (móvil, columnas, ficha a pantalla completa) sale de él.
func (p *Pantalla) Objeto() fyne.CanvasObject {
	p.raiz = container.New(&vigia{p: p}, p.marco())
	return p.raiz
}

// esMovil es la ventana por debajo de `md` (768).
func (p *Pantalla) esMovil() bool { return p.Ventana.Width < ui.Estrecho }

func (p *Pantalla) marco() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p.rellenarMenu()
	if p.arm == nil {
		p.arm = ui.NuevoArmazon(nil)
		// El cajón se abre con el botón del carril en ancho y, por debajo de 768, con el
		// «☰» de la barra móvil del armazón, que en el teléfono va DENTRO de la barra de
		// la suite. Era un botón propio en una caja sobre la vista (`#erp-cajon-boton`):
		// dos barras, una con la marca y otra solo con el «☰».
		p.arm.AlCajon = func(abierto bool) { p.cajon = abierto }
		p.arm.AlPulsar = func() { p.cajon = false; p.Repintar() }
	}
	arm := p.arm
	arm.DetalleAbierto = p.ficha != nil
	// La carcasa de ErpApp.tsx: el carril de iconos (`.erp-rail`) y el `main` al lado, sobre
	// el fondo que pinta el armazón. El menú de módulos
	// (`#erp-cajon`) es un cajón a cualquier ancho; su `<nav>` desplaza lo suyo.
	arm.Contenido = p.principal(v)
	arm.Menu = desplazable(p.menu.Objeto(v))
	arm.Carril = p.carril().Objeto(v)
	if p.cajon {
		arm.AbrirCajon()
	} else {
		arm.CerrarCajon()
	}
	arm.Refresh()
	return container.NewStack(arm, p.avisos)
}

// principal es `main` —desplazable, con el botón del cajón arriba en el móvil— y, a su
// derecha, la ficha abierta. En el móvil la ficha va ENCIMA y a pantalla completa.
func (p *Pantalla) principal(v tema.Variante) fyne.CanvasObject {
	movil := p.esMovil()
	ancho := max(p.Ventana.Width-ocupaCarcasa(p.Ventana.Width), 0)
	var ficha fyne.CanvasObject
	anchoFicha := float32(0)
	if p.ficha != nil && p.lista.Modelo.Clave != "" {
		anchoFicha = min(AnchoFicha, max(ancho, 0))
		if movil {
			anchoFicha = ancho
		}
		p.ficha.Movil = movil
		p.ficha.Ventana = p.Ventana.Width
		ficha = p.ficha.Objeto(v, anchoFicha)
	}
	if !movil {
		p.lista.Ocupado = anchoFicha
	} else {
		p.lista.Ocupado = 0
	}
	contenido := p.vista(v)
	if fs := p.franjasPeticion(); len(fs) > 0 {
		contenido = container.New(ui.Columna{}, append(fs, contenido)...)
	}
	m := &mainERP{contenido: contenido}
	hijos := []fyne.CanvasObject{contenido}
	// ERP usa el lienzo del armazón compartido: bg en claro/oscuro y el fondo
	// canónico traslúcido, como .erp-main de app.css.
	p.scrollMain = container.NewVScroll(container.New(m, hijos...))
	desplaza := ui.RefrescarAlTirar(container.NewThemeOverride(p.scrollMain, temaSinSombra{}), &ui.RefrescoLista{
		Arriba:     func() bool { return p.scrollMain.Offset.Y <= 0.5 },
		Puede:      p.puedeRefrescarLista,
		Actualizar: func() { p.contada = ""; p.recargar() },
	})
	if p.Vista == VistaTPV && p.tpv != nil {
		if barra := p.tpv.BarraTicketMovil(p.irAlTicketTPV); barra != nil {
			desplaza = container.New(&conBarraFija{base: desplaza, barra: barra}, desplaza, barra)
		}
	}
	return container.New(&conFicha{main: desplaza, ficha: ficha, ancho: anchoFicha, movil: movil},
		quitarNil(desplaza, ficha)...)
}

// irAlTicketTPV desplaza `main` hasta la cabecera del ticket del TPV.
func (p *Pantalla) irAlTicketTPV() {
	if p.scrollMain == nil || p.tpv == nil {
		return
	}
	p.scrollMain.Offset.Y = p.tpv.yTicket
	p.scrollMain.Refresh()
}

// conBarraFija coloca la barra de salto al ticket fija abajo (`bottom: 1rem; inset-inline:
// 1rem; max-width: 40rem; margin-inline: auto`) sobre la vista desplazable.
type conBarraFija struct {
	base  fyne.CanvasObject
	barra fyne.CanvasObject
}

func (c *conBarraFija) MinSize([]fyne.CanvasObject) fyne.Size { return c.base.MinSize() }

func (c *conBarraFija) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	c.base.Move(fyne.NewPos(0, 0))
	c.base.Resize(t)
	margen := float32(tema.Rem)
	w := min(max(t.Width-2*margen, 0), 40*tema.Rem)
	h := c.barra.MinSize().Height
	x := (t.Width - w) / 2
	y := max(t.Height-margen-h, 0)
	c.barra.Move(fyne.NewPos(x, y))
	c.barra.Resize(fyne.NewSize(w, h))
}

// desplazadorMain es el desplazador de `main`, o nil si todavía no hay.
func (p *Pantalla) desplazadorMain() Desplazador {
	if p.scrollMain == nil {
		return nil
	}
	return p.scrollMain
}

// objetoObligaciones es el calendario fiscal; sin perfil no hay calendario que enseñar
// y lo que toca es el asistente.
func (p *Pantalla) objetoObligaciones(v tema.Variante) fyne.CanvasObject {
	if p.SabeOrg && p.Organizacion == nil {
		return p.objetoAsistente(v)
	}
	o := p.oblig
	o.Ventana, o.SoloLectura = p.Ventana.Width, !p.PuedeEscribir("obligaciones")
	if p.Organizacion != nil {
		o.Pais = p.Organizacion.Pais
	}
	return o.Objeto(v)
}

// vista es lo que ocupa el panel principal: la lista de un modelo, o la portada.
func (p *Pantalla) vista(v tema.Variante) fyne.CanvasObject {
	p.conFicheros()
	switch p.Vista {
	case VistaTareas:
		p.tareas.Ventana = p.Ventana.Width
		return p.tareas.Objeto(v)
	case VistaAprobaciones:
		a := p.aprob
		a.Ventana, a.Yo = p.Ventana.Width, p.yo()
		a.PuedeAprobar, a.PuedeAdministrar = p.PuedeAprobar(), p.PuedeUmbrales()
		return a.Objeto(v)
	case VistaLibro:
		p.libro.Ventana = p.Ventana.Width
		return p.libro.ObjetoLibro(v)
	case VistaBalance:
		p.libro.Ventana = p.Ventana.Width
		return p.libro.ObjetoBalance(v)
	case VistaResultados:
		p.libro.Ventana = p.Ventana.Width
		return p.libro.ObjetoResultados(v)
	case VistaAsistente:
		return p.objetoAsistente(v)
	case VistaBanco:
		b := p.banco
		b.Ventana, b.SoloLectura = p.Ventana.Width, !p.PuedeEscribir("contabilidad")
		return b.Objeto(v)
	case VistaTPV:
		return p.objetoTPV(v)
	case VistaTablero:
		if p.tablero != nil {
			p.tablero.Ventana = p.Ventana.Width
			p.tablero.Afuera = p.desplazadorMain
			return p.tablero.Objeto(v)
		}
	case VistaObligaciones:
		return p.objetoObligaciones(v)
	}
	if p.lista.Modelo.Clave != "" {
		p.lista.Ventana = p.Ventana.Width
		p.prepararLista()
		p.engancharAsistenteFacturas()
		lista := p.lista.Objeto(v)
		if p.lista.Modelo.Clave == api.ERPFacturaVenta && p.facturae() && !p.lista.Papelera && p.verifactu != nil {
			return p.conTarjetaVF(v, lista)
		}
		return lista
	}
	b := p.inicio
	b.Modulos, b.Activos, b.Ventana, b.Fase = p.Catalogo.Modulos, p.Catalogo.Activos, p.Ventana.Width, p.Fase
	b.Tareas, b.ConPerfil, b.SabePerfil = p.TareasHoy, p.Organizacion != nil, p.SabeOrg
	b.VerObligaciones = p.PuedeLeer("obligaciones")
	b.Recientes = b.Recientes[:0]
	for _, clave := range p.Recientes {
		if m, ok := p.modeloPorClave(clave); ok {
			b.Recientes = append(b.Recientes, m)
		}
	}
	return b.Objeto(v)
}

// abrirCajon y cerrarCajon mueven el cajón de módulos por el armazón, que es quien le
// pone la entrada, el velo y el teclado.
func (p *Pantalla) abrirCajon() {
	if p.arm != nil {
		p.arm.AbrirCajon()
	}
}

func (p *Pantalla) cerrarCajon() {
	if p.arm != nil {
		p.arm.CerrarCajon()
	}
}

// ocupaCarcasa es lo que `main` no tiene de la ventana en ancho: el carril de iconos a
// su izquierda.
func ocupaCarcasa(ventana float32) float32 {
	return ventana - ui.AnchoHoja(ventana, ui.AnchoMenu(false), AnchoCarril)
}

// radioTarjeta es el `rounded-card` de las cajas del contenido.
func radioTarjeta() float32 { return tema.Forma("radius-card") }

// carril arma el carril de iconos con los destinos de arriba del menú que llevan icono
// —los mismos, con los mismos permisos— y, abajo, el buscador y Sytue AI.
func (p *Pantalla) carril() *CarrilIconos {
	c := &CarrilIconos{Arriba: []*AccionCarril{NuevaAccionCarril(iconos.Menu, p.t("nav.menu"), false, p.abrirCajon)}}
	for _, d := range p.menu.Fijas {
		if d.Icono == iconos.Ninguno {
			continue
		}
		a := NuevaAccionCarril(d.Icono, d.Rotulo, d.Activa, d.AlPulsar)
		if a.Contador = d.Contador; d.Contador > 0 && d.Nombre != "" {
			a.Nombre = d.Nombre
		}
		c.Arriba = append(c.Arriba, a)
	}
	c.Abajo = []*AccionCarril{
		NuevaAccionCarril(iconos.Buscar, p.t("palette.placeholder"), false, p.AbrirPaleta),
		NuevaAccionCarril(iconos.IA, p.menu.RotuloIA, false, p.AbrirIA),
	}
	return c
}

func (p *Pantalla) rellenarMenu() {
	m := p.menu
	m.Areas = p.AreasVisibles()
	m.ModeloActivo = p.lista.Modelo.Clave
	m.RotuloPaleta = p.t("palette.placeholder")
	// El atajo, con la tecla del sistema: «⌘K» en un Mac y «Ctrl K» en lo demás. El
	// nombre accesible lo lleva también (VoiceOver lee «⌘» como «comando»).
	m.AtajoPaleta = ui.AtajoDelSistema("Ctrl K")
	m.NombrePaleta = m.RotuloPaleta + " — " + p.t("palette.hint", i18n.Vars{"keys": ui.AtajoDelSistema("Ctrl+K")})
	m.RotuloIA = "Sytue AI"
	m.RotuloCerrar = p.t("action.close")
	m.TituloTableros = p.t("nav.dashboards")
	m.Tableros = p.destinosTableros()
	// Arriba y fuera de los módulos: son el trabajo de cada semana de quien lleva un
	// negocio, y el libro y el balance no pertenecen a ninguno. Los que llevan Icono
	// van además en el carril de iconos (`.erp-rail`), con ese.
	m.Fijas = []Destino{
		{
			Rotulo: p.t("nav.home"), Activa: p.Vista == "" && p.lista.Modelo.Clave == "",
			Icono:    iconos.Rejilla,
			AlPulsar: func() { p.Abrir(Modelo{}) },
		},
		{
			Rotulo: p.t("nav.tasks"), Activa: p.Vista == VistaTareas, Contador: p.TareasHoy,
			Icono:    iconos.Tic,
			Nombre:   p.t("nav.tasks") + " — " + p.t("nav.tasksDue", i18n.Vars{"count": p.TareasHoy}),
			AlPulsar: func() { p.IrA(VistaTareas) },
		},
	}
	// Las aprobaciones las resuelve quien tiene `aprobar` en contabilidad y los umbrales
	// los pone quien tiene `administrar`: a nadie más se le ofrece la cola, que para él
	// sería una lista sin botones.
	if p.PuedeAprobar() || p.PuedeUmbrales() {
		m.Fijas = append(m.Fijas, Destino{
			Rotulo: p.t("nav.approvals"), Activa: p.Vista == VistaAprobaciones, Contador: p.AprobacionesPendientes,
			Nombre:   p.t("nav.approvals") + " — " + p.t("nav.approvalsWaiting", i18n.Vars{"count": p.AprobacionesPendientes}),
			AlPulsar: func() { p.IrA(VistaAprobaciones) },
		})
	}
	// El punto de venta, entre las aprobaciones y el banco, como en la web.
	if p.VeTPV() {
		m.Fijas = append(m.Fijas, Destino{
			Rotulo: p.t("pos.title"), Activa: p.Vista == VistaTPV, AlPulsar: func() { p.IrA(VistaTPV) },
			Icono: iconos.Recibo,
		})
	}
	if p.PuedeLeer("contabilidad") {
		m.Fijas = append(m.Fijas, Destino{
			Rotulo: p.t("nav.bank"), Activa: p.Vista == VistaBanco, AlPulsar: func() { p.IrA(VistaBanco) },
			Icono: iconos.Edificio,
		})
	}
	if p.PuedeLeer("obligaciones") {
		m.Fijas = append(m.Fijas, Destino{
			Rotulo: p.t("nav.obligations"), Activa: p.Vista == VistaObligaciones || p.Vista == VistaAsistente,
			Icono:    iconos.Auditoria,
			AlPulsar: func() { p.IrA(VistaObligaciones) },
		})
	}
	if p.PuedeLeer("contabilidad") {
		m.Fijas = append(m.Fijas,
			Destino{Rotulo: p.t("nav.ledger"), Activa: p.Vista == VistaLibro, AlPulsar: func() { p.IrA(VistaLibro) }},
			Destino{Rotulo: p.t("nav.balance"), Activa: p.Vista == VistaBalance, AlPulsar: func() { p.IrA(VistaBalance) }},
			Destino{Rotulo: p.t("nav.results"), Activa: p.Vista == VistaResultados, AlPulsar: func() { p.IrA(VistaResultados) }},
		)
	}
	// ⌘K lleva a las mismas pantallas que el menú, con sus mismas condiciones: la
	// paleta no ofrece lo que el menú esconde.
	p.pantallasPaleta = m.Fijas
	if p.paleta != nil {
		p.ponerCapaVistas()
	}
}

// Las vistas que no son la lista de un modelo ni la portada.
const (
	VistaTareas       = "tareas"
	VistaAprobaciones = "aprobaciones"
	VistaLibro        = "libro"
	VistaBalance      = "balance"
	VistaResultados   = "resultados"
	VistaObligaciones = "obligaciones"
	VistaAsistente    = "onboarding"
	VistaBanco        = "banco"
	VistaTPV          = "tpv"
)

// IrA abre una de las vistas de arriba del menú y pide lo suyo. La ficha solo se
// pinta en la lista de un modelo: si tiene cambios sin guardar, pregunta antes.
func (p *Pantalla) IrA(vista string) { p.dejarFicha(func() { p.irA(vista) }) }

func (p *Pantalla) irA(vista string) {
	p.pararEspera()
	p.Vista, p.ficha, p.cajon = vista, nil, false
	p.lista.Modelo = Modelo{}
	switch vista {
	case VistaTareas:
		p.tareas.Lista = nil
		p.cargarTareas()
	case VistaAprobaciones:
		p.aprob.Lista, p.aprob.Umbrales = nil, nil
		p.cargarAprobaciones()
		p.contarAprobaciones()
	case VistaLibro:
		// Cada pantalla abre sin corte, como en la web, que la monta de nuevo.
		p.abrirContabilidad("")
		p.cargarLibro()
		p.prepararCierre()
	case VistaBalance:
		p.abrirContabilidad("")
		p.cargarBalance()
	case VistaResultados:
		p.abrirContabilidad("anio")
		p.cargarResultados()
	case VistaObligaciones:
		if p.SabeOrg && p.Organizacion == nil {
			p.abrirAsistente()
		} else {
			p.cargarObligaciones()
		}
	case VistaAsistente:
		p.abrirAsistente()
	case VistaBanco:
		p.banco.Datos, p.banco.Fallo, p.banco.pistas = nil, "", false
		p.cargarBanco()
	case VistaTPV:
		p.cargarTPV()
	}
	p.Repintar()
}

// MaxRecientes es el `.slice(0, 6)` de `recordarModelo`.
const MaxRecientes = 6

// recordar pone un modelo el primero de los recientes, sin repetirlo.
func (p *Pantalla) recordar(clave string) {
	p.Recientes = append([]string{clave}, slices.DeleteFunc(p.Recientes, func(c string) bool {
		return c == clave
	})...)
	if len(p.Recientes) > MaxRecientes {
		p.Recientes = p.Recientes[:MaxRecientes]
	}
}

// Abrir cambia el modelo que se está mirando. Con el modelo cero se vuelve a la
// portada, que es lo que hace «Inicio».
//
// Los filtros NO pasan de un modelo a otro: los estados los declara CADA modelo, y
// arrastrar «pagado» a una lista de vehículos pediría un estado que ese modelo no tiene
// —el servicio contestaría 400 con un error que nadie sabría de dónde sale—.
//
// Cambiar de modelo cierra la ficha: si tiene cambios sin guardar, pregunta antes.
func (p *Pantalla) Abrir(m Modelo) { p.dejarFicha(func() { p.abrir(m) }) }

// AntesDeCerrar pregunta antes de cerrar la ventana si hay una ficha con cambios sin
// guardar; devuelve true si se puede cerrar ya o false si queda a la espera de `seguir`.
func (p *Pantalla) AntesDeCerrar(seguir func()) bool {
	if p.ficha == nil || !p.ficha.Cambiada() || p.lienzo == nil {
		return true
	}
	p.dejarFicha(seguir)
	return false
}

// AbrirEnlaceModelo navega a un modelo (y opcionalmente a un registro concreto) llegado
// por enlace (`/?m=…&r=…`). Devuelve si el modelo existe.
func (p *Pantalla) AbrirEnlaceModelo(modelo, id string) bool {
	m, ok := p.modeloPorClave(modelo)
	if !ok {
		return false
	}
	if id != "" {
		p.abrirRegistro(modelo, id)
		return true
	}
	p.Abrir(m)
	return true
}

func (p *Pantalla) abrir(m Modelo) { p.abrirCon(m, FiltroCampo{}) }

// abrirCon abre la lista de un modelo ya acotada por un campo («Ver todos» de una ficha).
func (p *Pantalla) abrirCon(m Modelo, filtro FiltroCampo) {
	l := p.lista
	p.pararEspera()
	l.Modelo = m
	l.Busqueda, l.Estado, l.Papelera, l.Filtro = "", "", false, filtro
	l.limpiarBuscador()
	l.Orden = Orden{}
	l.Total, l.Todos, l.SumaDinero, l.PorEstado = -1, -1, 0, nil
	l.Columnas = ColumnasGuardadas(p.recuerdo("columnas", m.Clave))
	p.contada = ""
	l.CargandoMas = false
	l.Marcadas = map[string]bool{}
	p.cajon, p.ficha, p.Vista = false, nil, ""
	// Lo de ESTE modelo, o nada: sin esto se quedaban en pantalla las filas del modelo
	// anterior, pintadas con las columnas del nuevo, mientras llegaba la lista.
	l.Pagina, l.HayMas, l.Aviso = Pagina{}, false, ""
	if m.Clave == "" {
		p.cargarPortada()
		p.Repintar()
		return
	}
	p.recordar(m.Clave)
	if m.Clave == api.ERPFacturaVenta && p.facturae() {
		p.cargarVerifactu()
	}
	p.pedirLista()
}

// enganchar conecta las vistas con el servicio. Es la ÚNICA costura: ni el menú ni la
// lista saben que existe una API.
func (p *Pantalla) enganchar() {
	p.menu.AlElegir = p.Abrir
	p.menu.AlPlegar = func(clave string) {
		p.menu.Plegadas[clave] = !p.menu.Plegadas[clave]
		p.Repintar()
	}
	// Desde el cajón, las dos lo cierran antes, como en la web (`setCajon(false)`).
	p.menu.AlPaleta = func() { p.cerrarCajon(); p.AbrirPaleta() }
	p.menu.AlIA = func() { p.cerrarCajon(); p.AbrirIA() }
	p.menu.AlCerrar = p.cerrarCajon

	l := p.lista
	l.AlBuscar = p.buscar
	l.AlEstado = func(e string) { l.Estado = e; p.recargar() }
	l.AlPapelera = func(b bool) { l.Papelera = b; p.recargar() }
	l.AlOrdenar = func(o Orden) { l.Orden = o; p.recargar() }
	l.AlLimpiar = func() {
		l.Estado, l.Papelera, l.Busqueda, l.Filtro = "", false, "", FiltroCampo{}
		l.limpiarBuscador()
		p.recargar()
	}
	l.AlReintentar = p.recargar
	l.AlMas = p.pedirMas
	l.AlAbrir = p.AbrirFicha
	l.AlNueva = func() { p.NuevaFicha(nil) }
	l.AlDuplicar = p.duplicarDeLista
	l.AlMarcar = func(id string) {
		if l.Marcadas[id] {
			delete(l.Marcadas, id)
		} else {
			l.Marcadas[id] = true
		}
		p.Repintar()
	}
	l.AlMarcarTodas = func() {
		if len(l.Marcadas) == len(l.registros()) {
			l.Marcadas = map[string]bool{}
		} else {
			for _, r := range l.registros() {
				l.Marcadas[r.ID] = true
			}
		}
		p.Repintar()
	}
	l.AlDesmarcar = func() { l.Marcadas = map[string]bool{}; p.Repintar() }
	l.AlLote = p.lote
	p.engancharVistas()
	l.AlExportar = p.exportar
	p.tareas.AlMias = func(mias bool) { p.tareas.Mias, p.tareas.Lista = mias, nil; p.Repintar(); p.cargarTareas() }
	p.tareas.AlCerrar = p.cerrarTareaDeLista
	p.tareas.AlAbrir = p.abrirRegistro
	p.tareas.AlCrear = p.nuevaTarea
	p.engancharAprobaciones()
	o := p.oblig
	o.AlCambio = p.Repintar
	o.AlAnio = func(a int) { o.Anio = a; p.cargarObligaciones() }
	o.AlICS = p.icsObligaciones
	o.AlPortal = abrirURL
	o.AlPreparar = p.prepararObligacion
	o.AlProceso = p.AbrirProcesoObligacion
	o.AlDocumentos = p.documentosObligacion
	o.AlAbrirAdjunto = p.abrirAdjunto
	o.AlBorrarAdj = p.borrarAdjuntoObligacion
	o.AlEditarPerfil = func() { p.IrA(VistaAsistente) }
	o.AlBanco = func() { p.IrA(VistaBanco) }
	b := p.inicio
	b.AlAbrirModelo = p.Abrir
	b.AlPaleta = p.AbrirPaleta
	b.AlVista = p.IrA
	b.AlNuevaFicha = func(m Modelo) { p.dejarFicha(func() { p.abrir(m); p.abrirFicha(nil, nil) }) }
	b.AlCambiar = p.cambiarModulo
	b.AlEncenderYAbrir = p.encenderYAbrir
	b.AlSaldo = p.ponerSaldo
	b.AlVerProductos = func() {
		if m, hay := p.modeloVisible("producto"); hay {
			p.Abrir(m)
		}
	}
	b.AlConfigurar = func() { p.IrA(VistaAsistente) }
	b.AlBanco = func() { p.IrA(VistaBanco) }
	b.AlImportar = func() { p.AbrirImportarDesde() }
	b.PuedeImportar = p.PuedeImportarDesde
}

// AbrirPaleta abre la paleta de la suite: la piden el botón «Ir a…» del carril, el del
// cajón y el de la portada (⌘K lo atiende la barra). CerrarPaleta la retira.
func (p *Pantalla) AbrirPaleta() { p.paleta.Abrir() }

// CerrarPaleta la esconde sin elegir nada.
func (p *Pantalla) CerrarPaleta() { p.paleta.Cerrar() }

// EsperaBusqueda es lo que la web espera a que se deje de teclear antes de pedir la
// lista: una lista por pulsación es una consulta por pulsación contra la base de datos
// de la organización. Con el campo vacío no se espera.
const EsperaBusqueda = 220 * time.Millisecond

// buscar recoge una pulsación en el buscador de la lista.
//
// NO repinta: el campo es el mismo widget de una pintada a otra (`Lista.buscador`), y
// rehacer el árbol en cada letra es lo que se llevaba el foco a la segunda pulsación.
// Lo que se repinta es la respuesta, y solo si sigue siendo la de lo escrito.
func (p *Pantalla) buscar(q string) {
	l := p.lista
	if q == l.Busqueda {
		return
	}
	l.Busqueda = q
	p.pararEspera()
	if p.svc == nil {
		return // sin servicio no hay nada que pedir, ni reloj que dejar vivo
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	espera := EsperaBusqueda
	if q == "" {
		espera = 0
	}
	p.espera = time.AfterFunc(espera, func() {
		enHilo(func() {
			if l.Busqueda == q {
				p.pedirLista()
			}
		})
	})
}

// EsperaBusquedaPaleta es el `ESPERA_BUSQUEDA_PALETA` de la web: los registros de la
// paleta se piden cuando se deja de teclear, no con cada letra.
const EsperaBusquedaPaleta = 200 * time.Millisecond

// buscarEnPaleta pide al servicio los registros de lo escrito en la paleta. Suelta la
// espera y la petición anteriores: una respuesta lenta de «ac» no debe llegar después
// de la de «acme», y aunque llegara `Encontrados` la descarta.
func (p *Pantalla) buscarEnPaleta(q string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.esperaPaleta != nil {
		p.esperaPaleta.Stop()
		p.esperaPaleta = nil
	}
	if p.cancelarPaleta != nil {
		p.cancelarPaleta()
		p.cancelarPaleta = nil
	}
	if len([]rune(q)) < MinimoBusquedaRegistros {
		return
	}
	if p.svc == nil {
		return
	}
	// La cancelación es de la consulta y el plazo, de la petición: si contara desde la
	// tecla, la espera del antirrebote se comería parte del plazo.
	ctx, cancelar := context.WithCancel(context.Background())
	p.cancelarPaleta = cancelar
	p.esperaPaleta = time.AfterFunc(EsperaBusquedaPaleta, func() {
		pidiendo, fin := context.WithTimeout(ctx, p.Plazo)
		regs, err := p.svc.Buscar(pidiendo, q, MaxRegistrosPaleta)
		fin()
		// Cancelada es abandonada: ya se escribió otra cosa o se cerró la paleta. Pero un
		// plazo agotado SÍ tiene que llegar a la paleta, o se quedaría en «Buscando…».
		if ctx.Err() != nil {
			return
		}
		cancelar()
		//nolint:contextcheck // la petición ya acabó; lo que sigue es pintar, y si lleva a abrir algo, eso abre su propio plazo
		enHilo(func() {
			// Una búsqueda que no llega no es un error que haya que contar: quedan las
			// pantallas y las áreas, y la paleta sigue sirviendo para ir a ellas.
			if err != nil {
				regs = nil
			}
			p.encontrados(q, regs)
		})
	})
}

// pararEspera suelta la búsqueda que estuviera esperando a que se dejara de teclear.
func (p *Pantalla) pararEspera() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.espera != nil {
		p.espera.Stop()
		p.espera = nil
	}
}

// recargar vuelve a pedir la lista tras cambiar un filtro o el orden.
func (p *Pantalla) recargar() { p.pedirLista() }

// Repintar rehace el árbol con el estado de ahora. Se llama SIEMPRE desde la rutina
// principal: quien venga de otra pasa por `enHilo`.
func (p *Pantalla) Repintar() {
	for _, alta := range p.altas {
		alta.repintar()
	}
	if p.raiz == nil {
		return
	}
	p.raiz.Objects[0] = p.marco()
	p.raiz.Refresh()
	if p.repintarIA != nil {
		p.repintarIA()
	}
}

// enHilo ejecuta algo en la rutina de la interfaz. `fyne.Do` es obligatorio desde Fyne
// 2.6 para tocar la interfaz desde otra rutina.
func enHilo(f func()) { fyne.Do(f) }

func (p *Pantalla) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), p.Plazo)
}

// hayRed dice si el monitor ve red. Sin monitor se asume que sí: no tenerlo no es estar
// desconectado.
func (p *Pantalla) hayRed() bool {
	return p.red == nil || p.red.State() != offline.Offline
}

// Arrancar hace la primera carga: el catálogo y los permisos. Se puede volver a llamar
// —al entrar, tras haber arrancado sin sesión— y vuelve a pedirlo todo.
func (p *Pantalla) Arrancar() {
	p.fondo(p.cargarCatalogo)
	p.contarTareas()
}

func (p *Pantalla) cargarCatalogo() {
	if p.svc == nil {
		return
	}
	if !p.hayRed() {
		enHilo(func() { p.Fase = SinConexion; p.Repintar() })
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	cat, err := p.svc.Catalogo(ctx)
	// Los permisos son una petición aparte y su fallo NO tumba la pantalla: sin
	// saberlos se enseña todo y manda el servicio, igual que en la web.
	permisos, errPerm := p.svc.MisPermisos(ctx)
	// El perfil y los requisitos de factura tampoco tumban nada: sin ellos no hay
	// Facturae ni VERI*FACTU, que es lo que hace la web.
	org, errOrg := p.svc.Organizacion(ctx)
	req, errReq := p.svc.RequisitosFactura(ctx)
	p.cargarTableros(ctx)
	enHilo(func() {
		p.Catalogo = cat
		if errPerm == nil {
			p.Permisos, p.SabePermisos = permisos, true
			// Con los permisos se sabe si hay cola de aprobaciones que contar.
			p.contarAprobaciones()
		}
		switch {
		case errOrg == nil:
			p.Organizacion, p.SabeOrg = &org, true
		case api.EsNoEncontrado(errOrg):
			p.Organizacion, p.SabeOrg = nil, true
		}
		if errReq == nil {
			p.Requisitos = &req
		}
		p.ponerCapaAreas()
		p.ponerCapaRegistros()
		p.Fase = FaseDe(err, p.hayRed(), len(cat.Modulos))
		if p.Vista == "" && p.lista.Modelo.Clave == "" {
			// Primera vez: sin perfil y sin ningún área encendida, lo que toca es el
			// asistente, no una cuadrícula de treinta y tres tarjetas apagadas.
			if p.SabeOrg && p.Organizacion == nil && len(cat.Activos) == 0 && err == nil {
				p.IrA(VistaAsistente)
				return
			}
			p.cargarPortada()
		}
		p.Repintar()
	})
}

// LimitePagina es el `limite` que la web pide por página. Cincuenta es lo que sirve el
// servicio por defecto y lo que la web enseña antes de «Ver más».
const LimitePagina = 50

// filtro es lo que se le pide al servicio con los filtros de ahora.
func (l *Lista) filtro(cursor string) api.ERPFiltro {
	f := l.acota()
	f.Papelera, f.Cursor, f.Limite = l.Papelera, cursor, LimitePagina
	return f
}

// pedirLista pinta la lista del modelo abierto con los filtros de ahora y la pide al
// servicio. Va en la rutina de la interfaz; la petición, en otra.
//
// Si esa lista ya se vio, se pinta en el acto y sin rueda —la petición sigue, por
// detrás—; si no, la rueda. Con algo ya pintado, un fallo NO borra la pantalla: se
// avisa en la banda y se deja lo que había, que seguía siendo cierto hace un momento.
func (p *Pantalla) pedirLista() {
	l := p.lista
	if l.Modelo.Clave == "" {
		return
	}
	clave := l.clave()
	p.mu.Lock()
	pag, visto := p.cache[clave]
	p.mu.Unlock()
	if visto {
		l.Pagina, l.HayMas, l.Fase = pag, pag.Siguiente != "", FaseDe(nil, true, len(pag.Registros))
	} else {
		l.Fase = Cargando
	}
	p.pedirForma()
	p.Repintar()
	if p.svc == nil {
		return
	}
	p.pedirEstadisticas()
	if !p.hayRed() {
		if !visto {
			l.Fase = SinConexion
			p.Repintar()
		}
		return
	}
	modelo, f := l.Modelo.Clave, l.filtro("")
	p.peticionesLista++
	p.fondo(func() { p.traerLista(modelo, clave, f, visto) })
}

func (p *Pantalla) traerLista(modelo, clave string, f api.ERPFiltro, visto bool) {
	ctx, cancelar := p.ctx()
	defer cancelar()
	pag, err := p.svc.ListarCon(ctx, modelo, f)
	enHilo(func() {
		p.peticionesLista--
		p.ponerLista(clave, pag, err, visto)
	})
}

func (p *Pantalla) puedeRefrescarLista() bool {
	l := p.lista
	return p.svc != nil && p.hayRed() && p.Vista == "" && p.ficha == nil && !p.paleta.Abierta() && len(p.altas) == 0 &&
		l.Modelo.Clave != "" && l.Fase != Cargando && !l.CargandoMas && !l.EnLote && len(l.Marcadas) == 0 && p.peticionesLista == 0
}

// ponerLista pinta lo que contestó el servicio a la lista `clave`.
func (p *Pantalla) ponerLista(clave string, pag Pagina, err error, visto bool) {
	l := p.lista
	// Entre que se pidió y llegó pudo cambiarse de modelo o de filtro: lo de OTRA lista
	// no se pinta aquí. Sin esto se quedan las filas del anterior bajo las columnas del
	// nuevo, que es una tabla de guiones con pinta de error de datos.
	if l.clave() != clave {
		return
	}
	fase, aviso := FaseDeLista(err, p.hayRed(), len(pag.Registros), p.tr)
	if err != nil && visto {
		if aviso == "" {
			aviso = textoDeFase(fase, p.tr)
		}
		l.Aviso = aviso
		p.Repintar()
		return
	}
	if err == nil {
		p.mu.Lock()
		p.cache[clave] = pag
		p.mu.Unlock()
	}
	l.Pagina, l.HayMas, l.Aviso = pag, pag.Siguiente != "", aviso
	l.Fase = fase
	p.Repintar()
}

// pedirMas pide la página siguiente por el cursor keyset y la AÑADE a lo que hay:
// quien pide «ver más» quiere más, no otra pantalla. Hasta ahora una lista se acababa
// en cincuenta filas —en un ERP, las facturas del mes pasado—.
func (p *Pantalla) pedirMas() {
	l := p.lista
	if l.CargandoMas || l.Pagina.Siguiente == "" || p.svc == nil {
		return
	}
	l.CargandoMas = true
	p.Repintar()
	modelo, clave, f := l.Modelo.Clave, l.clave(), l.filtro(l.Pagina.Siguiente)
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		mas, err := p.svc.ListarCon(ctx, modelo, f)
		enHilo(func() { p.ponerMas(clave, mas, err) })
	})
}

// vecina es abrir el registro de al lado en la lista de detrás, con la misma pregunta que
// cerrar la ficha; nil, no hay. Al final de lo cargado se trae la página siguiente: la lista
// sigue aunque no se vea.
func (p *Pantalla) vecina(paso int) func() {
	f, l := p.ficha, p.lista
	if f == nil || f.Registro == nil {
		return nil
	}
	id := f.Registro.ID
	i := slices.IndexFunc(l.registros(), func(r Registro) bool { return r.ID == id })
	switch otra := i + paso; {
	case i < 0 || otra < 0:
		return nil
	case otra < len(l.registros()):
		r := l.registros()[otra]
		return func() { p.AbrirFicha(r) }
	case l.Pagina.Siguiente == "" || l.CargandoMas:
		return nil
	default:
		return func() {
			p.dejarFicha(func() {
				p.alPonerMas = func() {
					if p.esta(f) && otra < len(l.registros()) {
						r := l.registros()[otra]
						p.abrirFicha(&r, nil)
					}
				}
				p.pedirMas()
			})
		}
	}
}

func (p *Pantalla) ponerMas(clave string, mas Pagina, err error) {
	l := p.lista
	if l.clave() != clave {
		return
	}
	l.CargandoMas = false
	if err != nil {
		p.alPonerMas = nil
		l.Aviso = textoDeFase(FaseDe(err, p.hayRed(), 0), p.tr)
		p.Repintar()
		return
	}
	l.Pagina = unirPaginas(l.Pagina, mas)
	l.HayMas = l.Pagina.Siguiente != ""
	p.mu.Lock()
	p.cache[clave] = l.Pagina
	p.mu.Unlock()
	if al := p.alPonerMas; al != nil {
		p.alPonerMas = nil
		al()
	}
	p.Repintar()
}

// unirPaginas añade `mas` detrás de `pag`. Las etiquetas de las relaciones se
// ACUMULAN: las de la página anterior siguen haciendo falta para pintar sus filas.
func unirPaginas(pag, mas Pagina) Pagina {
	out := Pagina{
		Registros: append(slices.Clone(pag.Registros), mas.Registros...),
		Etiquetas: make(map[string]string, len(pag.Etiquetas)+len(mas.Etiquetas)),
		Siguiente: mas.Siguiente,
	}
	maps.Copy(out.Etiquetas, pag.Etiquetas)
	maps.Copy(out.Etiquetas, mas.Etiquetas)
	return out
}

// pedirEstadisticas pide el recuento del servidor de lo que acota la lista de ahora: el
// número de la cabecera, el de cada píldora y el importe acumulado. Ordenar no lo cambia,
// así que no lo vuelve a pedir. Su fallo no se enseña: queda lo que hay a la vista.
func (p *Pantalla) pedirEstadisticas() {
	l := p.lista
	modelo, f := l.Modelo.Clave, l.acota()
	f.Orden, f.Asc = "", false
	clave := fmt.Sprint(modelo, f, l.Papelera, p.revision)
	if p.svc == nil || modelo == "" || p.contada == clave {
		return
	}
	p.contada = clave
	if l.Papelera {
		// El servicio cuenta lo que no está en la papelera: ahí se cuenta lo que se ve.
		l.Total, l.Todos, l.SumaDinero, l.PorEstado = -1, -1, 0, nil
		return
	}
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		st, err := p.svc.EstadisticasDe(ctx, modelo, f)
		enHilo(func() {
			// Entre que se pidió y llegó pudo cambiarse de filtro: ese recuento ya es de otra.
			if err != nil || p.contada != clave {
				return
			}
			l.Total, l.Todos, l.PorEstado, l.SumaDinero = st.Total, st.Total, st.PorEstado, st.SumaDinero
			if f.Estado != "" {
				l.Total = st.PorEstado[f.Estado]
			}
			p.Repintar()
		})
	})
}

// Atajos engancha el teclado de la web al lienzo de la ventana: «/» lleva al buscador
// de la lista, «n» abre una ficha nueva y «?» enseña todos los atajos (`atajos.go`).
//
// ⌘K es de la barra, que abre la paleta de la SUITE (`pa`, la de `BarraSuite.Paleta`): el
// ERP le pone sus capas (`usarPaleta`) en vez de tener la suya, igual que en la web. Se
// le da la paleta y no la barra porque la barra no es suya: dentro de un conjunto
// (`apps/fyne/conjunto`) es de todas las secciones. Sin ella (nil), la propia.
//
// Las teclas sueltas van por `SetOnTypedRune`, que Fyne solo dispara cuando NO hay
// nada enfocado: es exactamente `esAtajoDeApp` de la web —teclear «/» en el nombre de
// un cliente no puede saltar al buscador—.
func (p *Pantalla) Atajos(c fyne.Canvas, pa *ui.PaletaDeLaSuite) {
	p.lienzo = c
	if pa != nil {
		p.usarPaleta(pa)
	} else {
		p.paleta.EnLienzo(c)
	}
	// Ctrl+S sin un campo enfocado (con él, lo atiende el campo: `Ficha.atajoGuardar`).
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierShortcutDefault}, func(s fyne.Shortcut) {
		if f := p.ficha; f != nil && c.Overlays().Top() == nil {
			f.atajoGuardar(s)
		}
	})
	// Alt+flechas, el registro de al lado: con una capa delante son suyas.
	for _, k := range []fyne.KeyName{fyne.KeyUp, fyne.KeyDown} {
		c.AddShortcut(&desktop.CustomShortcut{KeyName: k, Modifier: fyne.KeyModifierAlt}, func(s fyne.Shortcut) {
			if f := p.ficha; f != nil && c.Overlays().Top() == nil {
				f.atajo(s)
			}
		})
	}
	c.SetOnTypedRune(func(r rune) {
		// La hoja de atajos no depende de tener una lista abierta: se pide también
		// desde la bienvenida, que es donde más falta hace.
		if r == '?' {
			p.verAtajos()
			return
		}
		if p.lista.Modelo.Clave == "" || p.paleta.Abierta() {
			return
		}
		switch r {
		case '/':
			p.lista.enfocarBuscador(c)
		case 'n':
			// «n» abre una ficha nueva, como en la web (y como allí, no con el foco en
			// un campo: `SetOnTypedRune` solo llega sin nada enfocado).
			p.NuevaFicha(nil)
		}
	})
	ui.AlAtras(c, p.atras)
}

// olvidar tira lo cacheado de un modelo —todas sus búsquedas—: servir una lista vieja
// justo después de escribir es la forma más rápida de que alguien crea que no se ha
// guardado.
func (p *Pantalla) olvidar(modelo string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for k := range p.cache {
		if claveDeModelo(k) == modelo {
			delete(p.cache, k)
		}
	}
}
