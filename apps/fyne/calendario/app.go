// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"errors"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"time"
	"weak"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// AgendaDias es `AGENDA_DAYS` de dates.ts: la ventana rodante de la vista agenda.
const AgendaDias = 30

// Rango es `rangeFor(mode, cursor)` de CalendarApp.tsx: lo que se le pide al servicio
// para la vista activa, [desde, hasta). Mes y semana van de medianoche a medianoche
// igual que sus rejillas; la agenda son los treinta días desde el del cursor, y la vista
// de varios días, los de Ajustes desde él.
func Rango(v Vista, cursor time.Time, loc *time.Location) (desde, hasta time.Time) {
	dia := inicioDelDia(cursor, loc)
	switch v {
	case VistaAgenda:
		return dia, dia.AddDate(0, 0, AgendaDias)
	case VistaSemana:
		inicio := InicioSemana(dia)
		return inicio, inicio.AddDate(0, 0, 7)
	case VistaDias:
		return dia, dia.AddDate(0, 0, diasDeVista())
	case VistaDia:
		return dia, dia.AddDate(0, 0, 1)
	case VistaMes:
	}
	d := Dias(dia, loc)
	return d[0], d[len(d)-1].AddDate(0, 0, 1)
}

// rango es el de la vista en pantalla. En el teléfono la semana y el día son el mes plegado
// con el asa: piden el MES, que es lo que la hoja enseña al desplegarse con el dedo, y pasar
// de mes a semana, o de un día a otro, no vuelve a la red (`rangeFor(mode, cursor,
// compacto)` en la web).
func (p *Pantalla) rango() (desde, hasta time.Time) {
	if p.compacta() && (p.Vista == VistaSemana || p.Vista == VistaDia) {
		return Rango(VistaMes, p.Cursor, p.zona())
	}
	return Rango(p.Vista, p.Cursor, p.zona())
}

// Desplazar es `navigate(delta)`: un mes, una semana, un día, una ventana de agenda o los
// de la vista de varios días.
// El mes conserva el día recortado al último (MoverMes), como `addMonthsClamped`.
func Desplazar(v Vista, cursor time.Time, delta int) time.Time {
	switch v {
	case VistaAgenda:
		return cursor.AddDate(0, 0, delta*AgendaDias)
	case VistaSemana:
		return cursor.AddDate(0, 0, 7*delta)
	case VistaDias:
		return cursor.AddDate(0, 0, delta*diasDeVista())
	case VistaDia:
		return cursor.AddDate(0, 0, delta)
	case VistaMes:
	}
	return MoverMes(cursor, delta)
}

// MoverMes es `addMonthsClamped` de dates.ts: `delta` meses conservando el día,
// recortado al último del mes de destino, y la hora. `AddDate` desborda como `setMonth`
// de JS (31 de enero + 1 mes = 3 de marzo), que es el salto que esto evita.
func MoverMes(cursor time.Time, delta int) time.Time {
	primero := time.Date(cursor.Year(), cursor.Month()+time.Month(delta), 1,
		cursor.Hour(), cursor.Minute(), cursor.Second(), cursor.Nanosecond(), cursor.Location())
	ultimo := time.Date(primero.Year(), primero.Month()+1, 0, 0, 0, 0, 0, cursor.Location()).Day()
	return primero.AddDate(0, 0, min(cursor.Day(), ultimo)-1)
}

func inicioDelDia(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

// Fundir es `shownEvents` de la web: las ocurrencias de los calendarios VISIBLES, cada
// una con el color del evento si lo trae y si no el de su calendario, y de solo lectura
// cuando su calendario lo es o no hay red.
func Fundir(cals []api.Calendar, visibles map[string]bool, porCal map[string][]api.Instance, sinConexion bool) []Ocurrencia {
	var out []Ocurrencia
	for _, c := range cals {
		if visibles != nil && !visibles[c.ID] {
			continue
		}
		for _, inst := range porCal[c.ID] {
			tono := inst.Event.Color
			if tono == "" {
				tono = c.Color
			}
			out = append(out, Ocurrencia{
				Instance: inst, Color: colorDe(tono),
				CalendarioID: c.ID, SoloLectura: c.ReadOnly || sinConexion,
			})
		}
	}
	return out
}

// App es Sytue Calendar CONECTADO: la Pantalla, que no sabe de red, más quien le trae los
// datos del servicio y atiende sus avisos. Es `CalendarApp` de la web sin el pintado.
//
// Todo el estado se toca en el hilo de la interfaz: las cargas corren aparte y vuelven
// por `enUI`. Cada carga lleva su número de secuencia y una respuesta que llega después
// de otra más nueva se tira, que es el `calLoadSeq` de la web: sin él, un arranque en
// frío dejaba el nombre viejo de un calendario recién renombrado.
type App struct {
	// P es la pantalla. La App la reconstruye entera en cada cambio: 42 celdas y un
	// menú son baratos de rehacer, y así no hay dos verdades sobre qué se enseña.
	P *Pantalla
	// Cal es el cliente del servicio. nil: sin servicio (la pantalla se queda en carga).
	Cal          *api.Calendars
	importarVida context.Context
	vida         context.Context
	cancelarVida context.CancelFunc
	trabajos     *offline.WorkGate
	reloj        sync.Once
	epocaUI      atomic.Uint64
	cerrada      bool // solo se consulta y modifica en el hilo de interfaz
	dialogos     []weak.Pointer[ui.Dialogo]

	// Correo es el de quien ha entrado: decide si un evento es una invitación que
	// contestar (`meHanInvitado`). Vacío, nunca lo es.
	Correo string
	// Salas crea la videollamada de Sytue Rooms de un evento y devuelve su enlace. nil:
	// sin Rooms, el botón queda inerte.
	Salas func(ctx context.Context, uid, titulo string) (string, error)
	// Asistente es Sytue AI (`api.IA.Asistir`): el que propone un evento a partir de una
	// frase. nil: el formulario no lo ofrece.
	Asistente func(ctx context.Context, p api.PeticionIA) (string, error)
	// AbrirEnlace abre una URL en el sistema («Unirse» a la videollamada).
	AbrirEnlace func(url string)
	// Apex es el dominio de la suite, para los enlaces a su sitio público (la política
	// de privacidad). Vacío: el de producción.
	Apex string
	// Notas son las notas de Sytue Notepads que cuelgan de un evento, por su UID; y
	// AbrirNotas abre una ruta de Notepads (su app o, si no está, su web). nil: sin
	// Notepads, la vista rápida no enseña la sección.
	Notas      func(ctx context.Context, uid string) ([]api.Note, error)
	AbrirNotas func(ruta string)
	// AbrirCorreo abre una ruta de Sytue Mail (su app o, si no está, su web): el
	// redactor de «Escribir a las personas invitadas». nil: sin Mail, sin el botón.
	AbrirCorreo func(ruta string)
	// Contactos es la libreta de la persona, para sugerir a quién invitar. nil: el campo es
	// de texto y ya está.
	Contactos Libreta
	// ImportarObjeto guarda en un calendario un VCALENDAR de un solo evento o serie, y dice
	// si ya estaba. nil: por la API del servicio (importarfichero.go).
	ImportarObjeto func(ctx context.Context, calendario, ics string) (yaEstaba bool, err error)
	// Almacen guarda lo que la web deja en `localStorage` por persona: la vista y los
	// calendarios ocultos (preferencias.go). nil: viven lo que dure la ventana.
	Almacen Almacen

	// lanzar y enUI son `go f()` y `fyne.Do(f)`. Las pruebas los cambian por llamadas
	// directas para no depender de gorutinas.
	lanzar    func(func(context.Context)) bool
	enUI      func(func())
	despachar func(func())

	raiz   *fyne.Container
	avisos *ui.PilaAvisos
	vista  *ui.Emergente // la vista rápida o la creación rápida abierta, si la hay
	// tituloRapido es lo escrito en la creación rápida y aún sin guardar.
	tituloRapido string
	// elegirFichero abre el selector del sistema; las pruebas lo cambian.
	elegirFichero func(extensiones []string, listo func(nombre string, datos []byte, err error))
	// mini es lo que hay cargado del mes del mini-mes, si no es el de la vista (puntosmini.go).
	mini *miniCargado

	// El centro de recordatorios: su panel abierto, lo de dentro, y el estado del
	// sondeo. Los descartados se quitan YA, sin esperar a la ronda siguiente.
	recPanel       *ui.Emergente
	recContenido   *fyne.Container
	recCargando    bool
	recError       bool
	recDescartados map[string]bool
	// recReuniones es el enlace de la reunión de cada evento por el que ya se ha
	// preguntado, «» si no tiene (buscarReuniones, fuera del hilo de la interfaz).
	recReuniones sync.Map

	conocidos       map[string]bool           // `knownUrls`: los calendarios ya vistos
	ocultos         map[string]bool           // los que la persona dejó ocultos (Almacen)
	vistaDelEnlace  bool                      // un enlace profundo puso la vista: manda
	porCal          map[string][]api.Instance // la caché de eventos, válida para `clave`
	clave           string                    // el rango de la caché
	secCal, secEv   int                       // secuencias de carga
	cargandoCal     bool                      // `loadingCals`
	trasCalendarios func()                    // lo que espera a que se carguen (abrirEvento)
	cargandoEv      bool                      // `loadingEvents`
	tuvoEventos     bool                      // ya terminó al menos una carga de eventos (no volver al esqueleto al cambiar de mes)
	fallo           string                    // clave del error, o ""
	prohibido       bool                      // el error fue un 403

	// Ponerse al día sola (actualizar.go): cuándo se leyó lo que se ve, si hay una lectura
	// por detrás o una espera en marcha, y los eventos soltados que aún se guardan.
	leido                  time.Time
	actualizando, aplazada bool
	moviendo               int
	// Oculta dice si la app no se ve (en segundo plano en el móvil): entonces no se relee
	// por la edad. nil: se ve siempre.
	Oculta  func() bool
	esperar func(time.Duration, func())

	// fundidos es el último `Fundir` ya ordenado y huellaFundidos de qué salió: cada
	// repintado (una flecha, un día elegido, la campana) volvía a fundir y ordenar todas
	// las ocurrencias aunque no hubiera cambiado ninguna.
	fundidos       []Ocurrencia
	huellaFundidos []huellaCalendario
	sinRedFundidos bool
	// rechazadosFundidos es el ajuste con el que se fundió: cambiarlo rehace la lista.
	rechazadosFundidos bool
	// diaPintado es el día de hoy del último pintado: si el sondeo de recordatorios no
	// trae nada nuevo solo se repinta para que «hoy» pase al día siguiente.
	diaPintado time.Time
}

// huellaCalendario es lo que de un calendario decide sus ocurrencias en `Fundir`: si se
// ve, su color, si es de solo lectura y QUÉ lista de instancias tiene (la caché las
// sustituye al llegar, nunca las cambia en su sitio).
type huellaCalendario struct {
	id, color   string
	soloLectura bool
	visible     bool
	inst        *api.Instance
	n           int
}

// eventosFundidos es `Fundir` y `ordenar`, reutilizando el resultado anterior si nada de
// lo que lo decide ha cambiado, con las marcas de `apagados.go`: tachado lo que he
// rechazado y en tenue lo que ya terminó (`conPasadas` devuelve la misma lista mientras
// nada termine). Quien lo lee no lo modifica: el arrastre del mes copia.
func (a *App) eventosFundidos() []Ocurrencia {
	a.fundidos = conPasadas(a.fundirSiCambia(), a.P.ahora(), a.P.zona())
	return a.fundidos
}

// fundirSiCambia es la fusión, rehecha solo si cambia lo que la decide.
func (a *App) fundirSiCambia() []Ocurrencia {
	p := a.P
	cals := a.todos()
	huella := make([]huellaCalendario, 0, len(cals))
	for _, c := range cals {
		h := huellaCalendario{id: c.ID, color: c.Color, soloLectura: c.ReadOnly, visible: p.Visibles == nil || p.Visibles[c.ID]}
		if inst := a.porCal[c.ID]; len(inst) > 0 {
			h.inst, h.n = &inst[0], len(inst)
		}
		huella = append(huella, h)
	}
	rechazados := p.ajustes().Rechazados
	if a.huellaFundidos != nil && a.sinRedFundidos == p.SinConexion && a.rechazadosFundidos == rechazados && slices.Equal(huella, a.huellaFundidos) {
		return a.fundidos
	}
	eventos := Fundir(cals, p.Visibles, a.porCal, p.SinConexion)
	if !rechazados {
		eventos = slices.DeleteFunc(eventos, func(o Ocurrencia) bool { return OcultoPorRechazo(p.ajustes(), o, a.Correo) })
	}
	for i := range eventos {
		// Solo queda alguno con «Mostrar los eventos que he rechazado»: se ve, tachado.
		eventos[i].Rechazada = respuestaDe(eventos[i], a.Correo) == "declined"
	}
	ordenar(eventos)
	a.fundidos, a.huellaFundidos, a.sinRedFundidos, a.rechazadosFundidos = eventos, huella, p.SinConexion, rechazados
	return eventos
}

// NuevaApp conecta la pantalla con el servicio. Arranca en carga: hasta que no
// contesta el servicio no hay calendarios que enseñar.
func NuevaApp(p *Pantalla, cal *api.Calendars) *App {
	return NuevaAppConVida(context.Background(), p, cal)
}

// NuevaAppConVida binds one presenter to its original session lifetime. The
// presenter never closes the repository or grants another session access.
func NuevaAppConVida(parent context.Context, p *Pantalla, cal *api.Calendars) *App {
	if parent == nil {
		panic("calendar: missing presenter lifetime")
	}
	vida, cancelar := context.WithCancel(parent)
	a := &App{
		P: p, Cal: cal,
		vida:           vida,
		cancelarVida:   cancelar,
		trabajos:       offline.NewWorkGate(vida),
		despachar:      fyne.Do,
		conocidos:      map[string]bool{},
		porCal:         map[string][]api.Instance{},
		cargandoCal:    true,
		avisos:         ui.NuevaPilaAvisos(),
		recCargando:    true,
		recDescartados: map[string]bool{},
	}
	a.lanzar = a.iniciarTrabajo
	a.enUI = a.encolarUI
	a.esperar = a.esperarEnUI
	p.AlIrHoy = func() { a.cambiar(func() { p.Cursor = p.ahora() }) }
	p.AlNavegar = func(d int) { a.cambiar(func() { p.Cursor = Desplazar(p.Vista, p.Cursor, d) }) }
	p.AlDesplazarMes = func(d int) { a.cambiar(func() { p.Cursor = MoverMes(p.Cursor, d) }) }
	p.AlElegirDia = func(d time.Time) { a.cambiar(func() { p.Cursor = d }) }
	p.AlCambiarVista = func(v Vista) {
		// Lo que elige la persona deja de ser la vista del enlace: si luego entra otra,
		// recupera la suya.
		a.vistaDelEnlace = false
		a.guardarVista(v)
		a.cambiar(func() { p.Vista = v })
	}
	// Abrir un día es elegirlo y pasar a la vista de día de una vez: una sola carga.
	p.AlAbrirDia = func(d time.Time) {
		a.vistaDelEnlace = false
		a.guardarVista(VistaDia)
		a.cambiar(func() { p.Cursor, p.Vista = d, VistaDia })
	}
	p.AlConmutarCalendario = a.conmutar
	p.AlReintentar = a.reintentar
	p.AlAbrirEvento = a.abrirVistaRapida
	p.AlAbrirEnlace = a.abrirDestino
	p.AlCrearEvento = a.crearEn
	p.AlCrearRango = a.crearRango
	p.AlMoverEvento = a.mover
	p.AlMenuCalendario = a.menuCalendario
	p.AlCrearCalendario = func() { a.formularioCalendario(nil) }
	p.alCrearEnCuenta = func(g GrupoCuenta) { p.cajonAbierto = false; a.formularioCalendarioEn(g.CrearCalendario) }
	p.AlSuscribirse = a.formularioSuscripcion
	p.AlGestionarRecursos = a.gestionarRecursos
	p.AlVerInvitaciones = a.abrirInvitaciones
	p.AlBuscar = a.abrirBusqueda
	p.AlVerRecordatorios = a.abrirRecordatorios
	p.AlConmutarCajon = func() { p.cajonAbierto = !p.cajonAbierto; a.pintar() }
	p.AlCambiarAjustes = a.cambiarAjustes
	p.AlAbrirAjustes = func() { p.EnAjustes = true; a.pintar() }
	p.AlCerrarAjustes = func() { p.EnAjustes = false; a.pintar() }
	if a.Cal != nil {
		p.AlCompartirDisponibilidad = a.compartirDisponibilidad
	}
	p.AlPonerConjunto = a.ponerConjunto
	p.AlGuardarConjunto = func() { p.cajonAbierto = false; a.guardarConjunto() }
	p.AlQuitarConjunto = a.quitarConjunto
	a.elegirFichero = elegirICS
	if a.Cal != nil && hayFicheros {
		p.AlImportarICS = a.importarICS
		p.AlImprimir = a.imprimir
	}
	// El mes del teléfono: cruzar el corte de 640 reconstruye la pantalla, pero NO dentro
	// del Layout del armazón que lo mide; y la rama de recordatorios del
	// cajón salta y descarta como el panel de la campana.
	p.AlRehacer = func() { a.lanzar(func(context.Context) { a.enUI(a.pintar) }) }
	p.saltarRec, p.descartRec = a.saltarA, a.descartar
	p.posponerRec, p.alternarRec = a.posponer, a.alternarPosponer
	p.unirseRec = a.unirseDesde
	// En el teléfono, lo que se activa en el menú lo CIERRA (el `onClick` del `<aside>`
	// de AppShell): elegir un día, cambiar de mes, crear… Conmutar un calendario no,
	// que es una casilla y no un botón, y el kebab tampoco (`data-mantiene-nav`).
	cierra := func(f func()) func() {
		return func() { p.cajonAbierto = false; f() }
	}
	p.AlElegirDia = func(d time.Time) { p.cajonAbierto = false; a.cambiar(func() { p.Cursor = d }) }
	p.AlDesplazarMes = func(d int) { p.cajonAbierto = false; a.cambiar(func() { p.Cursor = MoverMes(p.Cursor, d) }) }
	p.AlCrearCalendario = cierra(p.AlCrearCalendario)
	p.AlSuscribirse = cierra(p.AlSuscribirse)
	a.raiz = container.NewStack()
	a.pintar()
	return a
}

// PonerGestorRecursos dice si quien ha entrado es `admin` u `owner`: solo entonces sale
// el botón de salas y recursos del menú.
func (a *App) PonerGestorRecursos(si bool) {
	if a.vida.Err() != nil {
		return
	}
	if a.P.PuedeGestionarRecursos != si {
		a.P.PuedeGestionarRecursos = si
		a.pintar()
	}
}

// Objeto es lo que la ventana enseña.
func (a *App) Objeto() fyne.CanvasObject { return a.raiz }

// Arrancar lee lo que recuerda quien ha entrado y pide los calendarios y el número de
// invitaciones pendientes.
func (a *App) Arrancar() {
	if a.vida.Err() != nil {
		return
	}
	a.restaurarPreferencias()
	a.restaurarAjustes()
	a.restaurarConjuntos()
	if d := a.P.Importar; d != nil && a.importarVida != nil && a.importarVida.Err() == nil {
		d.Cargar()
	}
	a.cargarCalendarios()
	a.contarInvitaciones()
}

// IniciarImportador liga sólo el importador a la identidad que adoptó el binario.
// Las operaciones de eventos y los formularios conservan su ciclo actual.
func (a *App) IniciarImportador(ctx context.Context) {
	if a.vida.Err() != nil {
		return
	}
	a.importarVida = ctx
	if d := a.P.Importar; d != nil {
		d.CargarCon(ctx)
	}
}

// PararImportador retira su contenido y evita que Arrancar reactive una vida cerrada.
func (a *App) PararImportador() {
	a.importarVida = nil
	if d := a.P.Importar; d != nil {
		d.Parar()
	}
}

// cambiar aplica un cambio de cursor o de vista y pide lo que falte del rango nuevo.
func (a *App) cambiar(f func()) {
	if a.vida.Err() != nil {
		return
	}
	// Moverse por el calendario es volver a él: los ajustes no tapan lo pedido.
	a.P.EnAjustes = false
	f()
	a.cargarEventos()
}

// conmutar es `toggleVisible`: un calendario ya cargado se enciende sin ir a la red.
func (a *App) conmutar(id string) {
	if a.vida.Err() != nil {
		return
	}
	p := a.P
	if p.Visibles == nil {
		p.Visibles = map[string]bool{}
	}
	p.Visibles[id] = !p.Visibles[id]
	a.guardarOcultos()
	a.cargarEventos()
}

// mostrarSolo es «Mostrar solo este calendario» del menú «⋮» (`mostrarSolo` de la
// web): deja a la vista ese y apaga los demás, también los compartidos. Con el id vacío
// es «Mostrar todos los calendarios». Se recuerda como cualquier casilla.
func (a *App) mostrarSolo(id string) {
	if a.vida.Err() != nil {
		return
	}
	p := a.P
	p.Visibles = map[string]bool{}
	for _, c := range a.todos() {
		p.Visibles[c.ID] = id == "" || c.ID == id
	}
	a.guardarOcultos()
	a.cargarEventos()
}

// verCalendarios es lo que decide `VerCalendarios` de la web: si ese calendario es el
// único a la vista y si falta alguno por ver. `conocido` es falso si no está en la
// lista, y entonces no se ofrece ninguna de las dos.
func (a *App) verCalendarios(id string) (unico, falta, conocido bool) {
	vistos := 0
	for _, c := range a.todos() {
		conocido = conocido || c.ID == id
		if a.P.visible(c.ID) {
			vistos++
		} else {
			falta = true
		}
	}
	return vistos == 1 && a.P.visible(id), falta, conocido
}

// reintentar es el botón del estado de error: sin calendarios, los calendarios; con
// ellos, los eventos.
func (a *App) reintentar() {
	if len(a.P.Calendarios) == 0 {
		a.cargarCalendarios()
		return
	}
	a.Recargar()
}

// Recargar invalida la caché y vuelve a pedir los eventos: es `reload()` de la web,
// lo que se hace tras guardar o borrar.
func (a *App) Recargar() {
	if a.vida.Err() != nil {
		return
	}
	a.porCal, a.clave, a.mini, a.tuvoEventos = map[string][]api.Instance{}, "", nil, false
	a.cargarEventos()
}

// RecargarCalendarios vuelve a pedir la lista, tras crear, renombrar o borrar uno.
func (a *App) RecargarCalendarios() { a.cargarCalendarios() }

func (a *App) todos() []api.Calendar {
	return append(append([]api.Calendar(nil), a.P.Calendarios...), a.P.Compartidos...)
}

// cargarCalendarios es `loadCalendars`: propios y compartidos, y que fallen los
// compartidos no tumba la vista (se quedan en lista vacía).
//
// Las dos lecturas independientes arrancan juntas, como en la web. Cada una conserva
// su error; no se comparte un primer fallo que cancele el resultado de la otra.
func (a *App) cargarCalendarios() {
	if a.vida.Err() != nil || a.Cal == nil {
		return
	}
	a.secCal++
	sec := a.secCal
	a.cargandoCal = true
	a.pintar()
	a.lanzar(func(vida context.Context) {
		ctx, parar := context.WithTimeout(vida, 20*time.Second)
		defer parar()
		var compartidos []api.Calendar
		var errC error
		var lecturas sync.WaitGroup
		if !a.P.SinPersonas {
			lecturas.Go(func() { compartidos, errC = a.Cal.SharedWithMe(ctx) })
		}
		propios, err := a.Cal.List(ctx)
		lecturas.Wait()
		if errC != nil {
			compartidos = nil
		}
		a.enUI(func() {
			if sec != a.secCal {
				return // llegó otra carga después: esta es rancia
			}
			a.cargandoCal = false
			if err != nil {
				a.fallar("cal.error.loadCalendars", err)
				return
			}
			a.P.Calendarios, a.P.Compartidos = propios, compartidos
			a.encender()
			a.engancharPeticiones()
			a.fallo = ""
			a.cargarEventos()
			if f := a.trasCalendarios; f != nil {
				a.trasCalendarios = nil
				f()
			}
		})
	})
}

// encender es la regla de visibilidad de la web: en la primera carga, todos menos los
// que la persona dejó ocultos; después se respeta lo que apagó y se encienden solo los
// recién llegados.
func (a *App) encender() {
	p := a.P
	primera := len(a.conocidos) == 0
	antes := p.Visibles
	ahora := map[string]bool{}
	conocidos := map[string]bool{}
	for _, c := range a.todos() {
		if (primera && !a.ocultos[c.ID]) || (!primera && (antes[c.ID] || !a.conocidos[c.ID])) {
			ahora[c.ID] = true
		}
		conocidos[c.ID] = true
	}
	p.Visibles, a.conocidos = ahora, conocidos
}

// cargarEventos es el efecto de eventos de la web: un `Instances` por calendario
// visible que no esté ya en la caché del rango, todos en paralelo.
//
// No publica el widget: lo que enseña el widget no depende de lo que se esté mirando,
// y lo lee su propia Fuente (apps/nucleo/widgets/fuentes, ADR 0078 enmendado).
func (a *App) cargarEventos() {
	if a.vida.Err() != nil {
		return
	}
	p := a.P
	desde, hasta := p.rango()
	clave := claveRango(desde, hasta)
	if clave != a.clave {
		a.porCal, a.clave = map[string][]api.Instance{}, clave
	}
	var faltan []string
	for _, c := range a.todos() {
		if p.visible(c.ID) {
			if _, ok := a.porCal[c.ID]; !ok {
				faltan = append(faltan, c.ID)
			}
		}
	}
	a.cargarMini()
	a.secEv++
	sec := a.secEv
	if len(faltan) == 0 || a.Cal == nil {
		a.cargandoEv = false
		a.pintar()
		return
	}
	a.cargandoEv = true
	a.pintar()
	a.lanzar(func(vida context.Context) {
		ctx, parar := context.WithTimeout(vida, 20*time.Second)
		defer parar()
		llegados := leerInstancias(ctx, a.Cal, faltan, desde, hasta)
		a.enUI(func() {
			if sec != a.secEv {
				return
			}
			a.cargandoEv = false
			// Un 403/404 de UN calendario —le han retirado la compartición, o lo
			// borraron en otro sitio— no es un fallo de la pantalla: ese se quita y se
			// avisa. Tumbarla entera por él la dejaba en «sin permiso» con todos los
			// demás calendarios a la vista del servicio.
			// Lo que sí llegó se guarda aunque otro falle: es válido, y «Reintentar»
			// pide entonces solo lo que falta.
			fuera := map[string]bool{}
			for _, r := range llegados {
				switch {
				case sinAcceso(r.err):
					fuera[r.id] = true
				case r.err != nil:
					a.fallar("cal.error.loadEvents", r.err)
					return
				default:
					a.porCal[r.id] = r.inst
				}
			}
			a.quitar(fuera)
			// Llegó lo guardado: el fantasma del bloque soltado ya no hace falta.
			a.P.pendiente = nil
			a.tuvoEventos = true
			a.fallo, a.leido = "", time.Now()
			a.pintar()
		})
	})
}

// sinAcceso: el servicio dice que ese calendario ya no es para esta persona (403) o
// que ya no existe (404).
func sinAcceso(err error) bool {
	var e *api.Error
	return errors.As(err, &e) && (e.Status == 403 || e.Status == 404)
}

// quitar saca de la vista los calendarios a los que ya no hay acceso y lo avisa, uno a
// uno y con su nombre. Si siguieran en la lista, cada cambio de rango los volvería a
// pedir para recibir el mismo 403.
func (a *App) quitar(fuera map[string]bool) {
	if len(fuera) == 0 {
		return
	}
	p := a.P
	quedan := func(cs []api.Calendar) []api.Calendar {
		var r []api.Calendar
		for _, c := range cs {
			if !fuera[c.ID] {
				r = append(r, c)
				continue
			}
			delete(p.Visibles, c.ID)
			a.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, p.t("cal.error.noAccess", i18n.Vars{"name": c.DisplayName}), ""))
		}
		return r
	}
	p.Calendarios, p.Compartidos = quedan(p.Calendarios), quedan(p.Compartidos)
}

// fallar deja la pantalla en su estado de error con el mensaje que toca.
func (a *App) fallar(clave string, err error) {
	var e *api.Error
	a.fallo, a.prohibido = clave, errors.As(err, &e) && e.Status == 403
	a.pintar()
}

// contarInvitaciones pone el número de la insignia de «Invitaciones». Falla en
// silencio, como en la web: sin número la cabecera sigue sirviendo.
func (a *App) contarInvitaciones() {
	if a.Cal == nil || a.P.SinPersonas {
		return
	}
	a.lanzar(func(vida context.Context) {
		ctx, parar := context.WithTimeout(vida, 20*time.Second)
		defer parar()
		inv, err := a.Cal.Invitations(ctx, true)
		if err != nil {
			return
		}
		a.enUI(func() {
			a.P.Invitaciones = len(inv)
			a.pintar()
		})
	})
}

// pintar deriva el estado de la pantalla de las cargas y la reconstruye. Es la
// condición de la web, literal: esqueleto mientras cargan los calendarios o mientras
// cargan eventos por primera vez sin ninguno que enseñar (tras la primera carga se
// mantiene la vista montada y atenuada para que el cambio de periodo no pase por el
// esqueleto); error si lo hay; y si no, la rejilla, atenuada mientras llega lo que falta.
func (a *App) pintar() {
	if a.vida.Err() != nil {
		return
	}
	p := a.P
	p.Eventos = a.eventosFundidos()
	a.ponerPuntosMini()
	a.diaPintado = inicioDelDia(p.ahora(), p.zona())
	p.CargandoCalendarios = a.cargandoCal
	p.Recargando = false
	p.Fallo = ""
	switch {
	case a.cargandoCal || (a.cargandoEv && len(p.Eventos) == 0 && !a.tuvoEventos):
		p.Estado = ui.EstadoCargando
	case a.fallo != "" && a.prohibido:
		p.Estado, p.Fallo = ui.EstadoSinPermiso, a.fallo
	case a.fallo != "":
		p.Estado, p.Fallo = ui.EstadoError, a.fallo
	default:
		p.Estado, p.Recargando = ui.EstadoExito, a.cargandoEv
	}
	p.recCargando, p.recFallo = a.recCargando, a.recError
	if a.raiz == nil {
		return
	}
	// Lo enfocado y sus parejas de antes, para devolver el foco al acabar (devolverFoco).
	c := a.lienzo()
	var foco fyne.Focusable
	if c != nil {
		foco = c.Focused()
	}
	grupoAntes, conmutadorAntes := p.grupoCajon, p.conmutadorDia
	p.gestoHoras = nil
	p.diaElegido, p.asaMes, p.grupoCajon, p.conmutadorDia = nil, nil, nil, nil // si ya no hay mes del teléfono, no hay adónde volver
	latidos := p.latidos
	p.latidos = nil
	var arm *ui.Armazon
	ok := false
	if len(a.raiz.Objects) > 0 {
		arm, ok = a.raiz.Objects[0].(*ui.Armazon)
	}
	// Lo que se descuelga —el menú, la vista y la barra de antes, la capa flotante— se
	// suelta en cuanto lo nuevo está colocado, en vez de quedarse un minuto en la caché
	// de Fyne: el mes del teléfono y la agenda se rehacen enteros en cada pintado.
	viejos := slices.Clone(a.raiz.Objects)
	if ok {
		viejos = append(viejos, arm.Contenido, arm.Menu, arm.BarraMovil)
		p.ConstruirEn(arm).Refresh()
	} else {
		arm = p.ConstruirEn(ui.NuevoArmazon(nil))
	}
	a.raiz.Objects = []fyne.CanvasObject{arm, a.capaFlotante(), a.avisos}
	a.raiz.Refresh()
	pararLatidos(latidos)
	// Se conservan, además del árbol nuevo, las piezas que la pantalla guarda para el
	// pintado siguiente aunque ahora no se vean (otra vista, el cajón cerrado).
	soltarArboles(viejos, a.raiz, p.mesObjeto, p.menuHecho, p.cabeceraHecha, p.buscadorAgenda, p.compactaHecha, p.agendaHecha)
	p.devolverFoco(c, foco, grupoAntes, conmutadorAntes)
}

// devolverFoco lleva el foco de antes de repintar a su pareja del árbol nuevo. Repintar
// rehace el árbol: si el foco estaba en un día o en el asa del mes del teléfono, el lienzo
// se quedaría enfocando un widget que ya no está (sin aro y con las flechas moviendo desde
// el día viejo). El día va al ELEGIDO —el foco sigue a la selección, venga de una flecha,
// de Intro o de `t`— y el asa, al asa. Es lo que hace la web al conservar el `<button>` del
// asa y con su `focus()` tras mover la selección. grupoAntes y conmutadorAntes son los del
// pintado anterior: otro selector u otro botón de icono no se tocan.
func (p *Pantalla) devolverFoco(c fyne.Canvas, foco fyne.Focusable, grupoAntes *ui.Segmentado, conmutadorAntes *ui.BotonIcono) {
	switch foco.(type) {
	case *diaCompacto:
		if p.diaElegido != nil {
			ui.Enfocar(c, p.diaElegido)
		}
	case *asaMes:
		if p.asaMes != nil {
			ui.Enfocar(c, p.asaMes)
		}
	case *ui.BotonIcono:
		// El botón del título del día: conmuta y el foco se queda en él.
		if foco == conmutadorAntes && p.conmutadorDia != nil {
			ui.Enfocar(c, p.conmutadorDia)
		}
	case *ui.Segmentado:
		// Una flecha en el selector del cajón cambia la vista y repinta con el cajón
		// abierto: el foco pasa al selector nuevo para que la siguiente flecha siga.
		if foco == grupoAntes && p.grupoCajon != nil {
			ui.Enfocar(c, p.grupoCajon)
		}
	}
}

// soltarArboles es `ui.SoltarArboles`; el guardián de la memoria retenida lo cambia para
// medir sin él.
var soltarArboles = ui.SoltarArboles

// ordenar deja las ocurrencias por inicio, ESTABLE: a igualdad manda el orden de los
// calendarios y el del servicio, que es lo que hace el `sort` de la web por día.
func ordenar(o []Ocurrencia) {
	sort.SliceStable(o, func(i, j int) bool { return o[i].Start.Before(o[j].Start) })
}

// ConImportar engancha «Trae tus calendarios» (`ImportData domains={['calendar']}`, la
// pieza común `ui.ImportarDatos`) al pie del menú. Al acabar una importación se recargan
// los calendarios, que es el `onFinished={loadCalendars}` de la web.
func (a *App) ConImportar(i *api.Integraciones) {
	d := ui.NuevoImportarDatos(a.P.T, i, "calendar")
	d.AlCambiar = a.pintar
	d.AlTerminar = a.RecargarCalendarios
	d.AlPolitica = a.abrirPolitica
	a.P.Importar = d
}

// ConServiciosVinculados muestra las cuentas del proveedor junto a los calendarios.
func (a *App) ConServiciosVinculados(abrir func()) {
	a.P.AlServiciosVinculados = nil
	if abrir != nil {
		a.P.AlServiciosVinculados = func() {
			if a.vida.Err() != nil {
				return
			}
			a.P.cajonAbierto = false
			a.pintar()
			abrir()
		}
	}
	a.pintar()
}
