// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"fmt"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/com"
)

// # Los mandos de reproducción: SMTC (SystemMediaTransportControls)
//
// Son los de una VENTANA, y aquí los de la oculta: los de la app valen esté la suya a la
// vista o en la bandeja. Hay unos por proceso, se preparan la primera vez que algo suena y
// se quedan; lo que cambia es quién los usa (`suena`), y sin nadie no se enrecibon.
//
// Todo se toca en el hilo de la ventana oculta (com.EnVentana). Las pulsaciones pueden
// llegar por cualquier otro: ahí solo se mira `suena` y se sigue en otra rutina.

var (
	iidInteropSMTC   = windows.GUID{Data1: 0xddb0472d, Data2: 0xc911, Data3: 0x4a1f, Data4: [8]byte{0x86, 0xd9, 0xdc, 0x3d, 0x71, 0xa9, 0x5f, 0x5a}}
	iidSMTC          = windows.GUID{Data1: 0x99fa3ff4, Data2: 0x1742, Data3: 0x42a6, Data4: [8]byte{0x90, 0x2e, 0x08, 0x7d, 0x41, 0xf9, 0x65, 0xec}}
	iidSMTC2         = windows.GUID{Data1: 0xea98d2f6, Data2: 0x7f3c, Data3: 0x4af2, Data4: [8]byte{0xa5, 0x86, 0x72, 0x88, 0x98, 0x08, 0xef, 0xb1}}
	iidLineaDeTiempo = windows.GUID{Data1: 0x5125316a, Data2: 0xc3a2, Data3: 0x475b, Data4: [8]byte{0x85, 0x07, 0x93, 0x53, 0x4d, 0xc8, 0x8f, 0x15}}

	// Los manejadores: TypedEventHandler<SMTC, …>. Su identificador sale de los de sus tipos.
	iidAlPulsar = windows.GUID{Data1: 0x0557e996, Data2: 0x7b23, Data3: 0x5bae, Data4: [8]byte{0xaa, 0x81, 0xea, 0x0d, 0x67, 0x11, 0x43, 0xa4}}
	iidAlBuscar = windows.GUID{Data1: 0x44e34f15, Data2: 0xbdc0, Data3: 0x50a7, Data4: [8]byte{0xac, 0xe4, 0x39, 0xe9, 0x1f, 0xb7, 0x53, 0xf1}}

	iidDesconocido = windows.GUID{Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}} // IUnknown
	iidAgil        = windows.GUID{Data1: 0x94ea2b94, Data2: 0xe9cc, Data3: 0x49e0, Data4: [8]byte{0xc0, 0xff, 0xee, 0x64, 0xca, 0x8f, 0x5b, 0x90}}
)

const (
	claseSMTC          = "Windows.Media.SystemMediaTransportControls"
	claseLineaDeTiempo = "Windows.Media.SystemMediaTransportControlsTimelineProperties"
)

// Los métodos, por su número en la tabla: las de WinRT llevan seis delante.
const (
	// ISystemMediaTransportControlsInterop.
	interopGetForWindow = 6
	// ISystemMediaTransportControls.
	smtcPutPlaybackStatus = 7
	smtcGetDisplayUpdater = 8
	smtcPutIsEnabled      = 11
	smtcPutIsPlayEnabled  = 13
	smtcPutIsPauseEnabled = 17
	smtcAddButtonPressed  = 32
	// ISystemMediaTransportControls2.
	smtcUpdateTimeline           = 12
	smtcAddPositionChangeRequest = 13
	// ISystemMediaTransportControlsDisplayUpdater.
	fichaPutType            = 7
	fichaGetVideoProperties = 13
	fichaClearAll           = 16
	fichaUpdate             = 17
	// IVideoDisplayProperties.
	videoPutTitle    = 7
	videoPutSubtitle = 9
	// ISystemMediaTransportControlsTimelineProperties.
	tiempoPutStart    = 7
	tiempoPutEnd      = 9
	tiempoPutMinSeek  = 11
	tiempoPutMaxSeek  = 13
	tiempoPutPosition = 15
	// Lo que trae cada suceso: get_Button y get_RequestedPlaybackPosition.
	sucesoValor = 6
)

const (
	tipoVideo     = 2 // MediaPlaybackType_Video
	estadoSuena   = 3 // MediaPlaybackStatus_Playing
	estadoPausado = 4 // MediaPlaybackStatus_Paused
)

// suena es quien tiene los mandos: el último que los abrió.
var suena atomic.Pointer[sesionSMTC]

type sesionSMTC struct {
	mandos MandosDeMedio
	poned  chan Medio
	fin    chan struct{}
}

func abrirMedios(_, _ string, m MandosDeMedio) (mediosDelSistema, error) {
	if !com.HayWinRT() {
		return nil, ErrNoDisponible
	}
	// Preparar los mandos tarda, y esto se llama en el hilo de la interfaz: se hace al poner
	// lo primero.
	s := &sesionSMTC{mandos: m, poned: make(chan Medio, 1), fin: make(chan struct{})}
	suena.Store(s)
	go s.atender()
	return s, nil
}

// poner deja lo último: si lo anterior aún no se ha enrecibodo, ya no interesa. Quien llama lo
// hace con un cerrojo (Medios.Poner), así que en el canal siempre cabe.
func (s *sesionSMTC) poner(m Medio) {
	select {
	case <-s.poned:
	default:
	}
	s.poned <- m
}

func (s *sesionSMTC) cerrar() { close(s.fin) }

// cadaPosicion es cada cuánto se le recuerda a Windows por dónde va: no lo cuenta él solo, y
// la documentación pide que sea cada cinco segundos.
const cadaPosicion = 5 * time.Second

func (s *sesionSMTC) atender() {
	reloj := time.NewTicker(cadaPosicion)
	defer reloj.Stop()
	var actual Medio
	var desde time.Time
	for {
		select {
		case m := <-s.poned:
			titulos := desde.IsZero() || m.Titulo != actual.Titulo || m.Autor != actual.Autor
			actual, desde = m, time.Now()
			s.conMandos(func(c *controlesSMTC) error { return c.ensenar(s.mandos, m, titulos) })
			reloj.Reset(cadaPosicion)
		case <-reloj.C:
			if desde.IsZero() || actual.Pausado || actual.EnDirecto {
				continue
			}
			p := posicionTras(actual, time.Since(desde))
			s.conMandos(func(c *controlesSMTC) error { return c.ponerTiempo(actual, p) })
		case <-s.fin:
			// Solo los quita quien los tiene: cerrar un vídeo después de abrir otro no puede
			// llevarse los del nuevo.
			if suena.CompareAndSwap(s, nil) {
				_ = com.EnVentana(func(uintptr) error {
					if losSMTC != nil && suena.Load() == nil {
						losSMTC.quitar()
					}
					return nil
				})
			}
			return
		}
	}
}

// conMandos hace f con los mandos si siguen siendo de esta sesión. Un fallo no se cuenta:
// el vídeo suena igual, sin salir en el sistema.
func (s *sesionSMTC) conMandos(f func(*controlesSMTC) error) {
	_ = com.EnVentana(func(h uintptr) error {
		if suena.Load() != s {
			return nil
		}
		if losSMTC == nil {
			c, err := prepararSMTC(h)
			if err != nil {
				return err
			}
			losSMTC = c
		}
		return f(losSMTC)
	})
}

// ---- Los controles, en el hilo de la ventana oculta ----

// losSMTC son los del proceso. Solo se toca en el hilo de la ventana oculta.
var losSMTC *controlesSMTC

type controlesSMTC struct {
	mandos *com.Objeto // ISystemMediaTransportControls
	tiempo *com.Objeto // ISystemMediaTransportControls2; nil en un Windows 10 de los primeros
	ficha  *com.Objeto // el título y el autor
}

func prepararSMTC(h uintptr) (c *controlesSMTC, err error) {
	interop, err := com.Fabrica(claseSMTC, &iidInteropSMTC)
	if err != nil {
		return nil, err
	}
	defer interop.Soltar()
	c = &controlesSMTC{}
	defer func() {
		if err != nil {
			c.ficha.Soltar()
			c.tiempo.Soltar()
			c.mandos.Soltar()
		}
	}()
	if err := com.HR(interop.Llamar(interopGetForWindow, h, uintptr(unsafe.Pointer(&iidSMTC)), uintptr(unsafe.Pointer(&c.mandos))), "GetForWindow"); err != nil {
		return nil, err
	}
	if err := com.HR(c.mandos.Llamar(smtcGetDisplayUpdater, uintptr(unsafe.Pointer(&c.ficha))), "get_DisplayUpdater"); err != nil {
		return nil, err
	}
	pulsar, buscar, err := manejadoresSMTC()
	if err != nil {
		return nil, err
	}
	var recibo int64 // EventRegistrationToken: no se guarda, porque no se quitan nunca
	if err := com.HR(c.mandos.Llamar(smtcAddButtonPressed, pulsar, uintptr(unsafe.Pointer(&recibo))), "add_ButtonPressed"); err != nil {
		return nil, err
	}
	// Sin la segunda interfaz no hay barra de tiempo, pero sí teclas y título.
	if t, err := c.mandos.Pedir(&iidSMTC2); err == nil {
		c.tiempo = t
		t.Llamar(smtcAddPositionChangeRequest, buscar, uintptr(unsafe.Pointer(&recibo)))
	}
	return c, nil
}

func (c *controlesSMTC) ensenar(m MandosDeMedio, x Medio, titulos bool) error {
	estado := uintptr(estadoSuena)
	if x.Pausado {
		estado = estadoPausado
	}
	c.mandos.Llamar(smtcPutIsPlayEnabled, siONo(m.Reproducir != nil))
	c.mandos.Llamar(smtcPutIsPauseEnabled, siONo(m.Pausar != nil))
	if err := com.HR(c.mandos.Llamar(smtcPutIsEnabled, 1), "put_IsEnabled"); err != nil {
		return err
	}
	if err := com.HR(c.mandos.Llamar(smtcPutPlaybackStatus, estado), "put_PlaybackStatus"); err != nil {
		return err
	}
	if titulos {
		if err := c.ponerTitulos(x); err != nil {
			return err
		}
	}
	return c.ponerTiempo(x, x.Posicion)
}

func (c *controlesSMTC) ponerTitulos(x Medio) error {
	if err := com.HR(c.ficha.Llamar(fichaPutType, tipoVideo), "put_Type"); err != nil {
		return err
	}
	var video *com.Objeto
	if err := com.HR(c.ficha.Llamar(fichaGetVideoProperties, uintptr(unsafe.Pointer(&video))), "get_VideoProperties"); err != nil {
		return err
	}
	defer video.Soltar()
	for _, y := range []struct {
		metodo int
		texto  string
	}{{videoPutTitle, x.Titulo}, {videoPutSubtitle, x.Autor}} {
		h, err := com.CrearCadena(y.texto)
		if err != nil {
			return err
		}
		err = com.HR(video.Llamar(y.metodo, h), "put_Title")
		com.SoltarCadena(h)
		if err != nil {
			return err
		}
	}
	return com.HR(c.ficha.Llamar(fichaUpdate), "Update")
}

// ponerTiempo dice cuánto dura y por dónde va. En un directo se queda a cero, que es sin
// barra. Cada tiempo va por valor, en 64 bits: caben en un argumento porque la suite para
// Windows es de 64.
func (c *controlesSMTC) ponerTiempo(x Medio, posicion time.Duration) error {
	if c.tiempo == nil {
		return nil
	}
	duracion := x.Duracion
	if x.EnDirecto {
		duracion, posicion = 0, 0
	}
	t, err := com.Activar(claseLineaDeTiempo, &iidLineaDeTiempo)
	if err != nil {
		return err
	}
	defer t.Soltar()
	for _, y := range []struct {
		metodo int
		valor  time.Duration
	}{{tiempoPutStart, 0}, {tiempoPutMinSeek, 0}, {tiempoPutEnd, duracion}, {tiempoPutMaxSeek, duracion}, {tiempoPutPosition, posicion}} {
		if err := com.HR(t.Llamar(y.metodo, uintptr(tics(y.valor))), "TimelineProperties"); err != nil { //nolint:gosec // G115: tics no da negativos
			return err
		}
	}
	return com.HR(c.tiempo.Llamar(smtcUpdateTimeline, uintptr(unsafe.Pointer(t))), "UpdateTimelineProperties")
}

func (c *controlesSMTC) quitar() {
	c.ficha.Llamar(fichaClearAll)
	c.ficha.Llamar(fichaUpdate)
	c.mandos.Llamar(smtcPutIsEnabled, 0)
}

func siONo(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// ---- Los manejadores ----

// Un manejador es un objeto COM hecho a mano: su tabla de métodos y su identificador. Vive
// en memoria del sistema y lo que el proceso —nadie lo libera, así que contar referencias
// sobra—, y no lleva ni un puntero de Go: a quién avisar lo dice `suena`.
type manejador struct {
	tabla   uintptr
	iid     windows.GUID
	metodos [4]uintptr // QueryInterface, AddRef, Release, Invoke
}

// manejadoresHechos se queda con los dos: cada función para Windows ocupa un sitio que no se
// devuelve. Solo se toca en el hilo de la ventana oculta.
var manejadoresHechos [2]uintptr

func manejadoresSMTC() (pulsar, buscar uintptr, err error) {
	if manejadoresHechos[0] != 0 {
		return manejadoresHechos[0], manejadoresHechos[1], nil
	}
	const ceros = 0x40 // LMEM_ZEROINIT | LMEM_FIXED
	tam := unsafe.Sizeof(manejador{})
	p, err := windows.LocalAlloc(ceros, uint32(2*tam))
	if err != nil {
		return 0, 0, fmt.Errorf("LocalAlloc: %w", err)
	}
	pedir, contar := windows.NewCallback(manejadorPedir), windows.NewCallback(manejadorContar)
	m := unsafe.Slice(*(**manejador)(unsafe.Pointer(&p)), 2)
	for i, x := range []struct {
		iid     windows.GUID
		invocar uintptr
	}{{iidAlPulsar, windows.NewCallback(alPulsarSMTC)}, {iidAlBuscar, windows.NewCallback(alBuscarSMTC)}} {
		m[i].iid = x.iid
		m[i].metodos = [4]uintptr{pedir, contar, contar, x.invocar}
		m[i].tabla = uintptr(unsafe.Pointer(&m[i].metodos))
		manejadoresHechos[i] = uintptr(unsafe.Pointer(&m[i]))
	}
	return manejadoresHechos[0], manejadoresHechos[1], nil
}

const (
	sinInterfaz = 0x80004002 // E_NOINTERFACE
	malPuntero  = 0x80004003 // E_POINTER
)

func manejadorPedir(este *manejador, iid *windows.GUID, sale *uintptr) uintptr {
	if sale == nil || iid == nil {
		return malPuntero
	}
	if *iid != este.iid && *iid != iidDesconocido && *iid != iidAgil {
		*sale = 0
		return sinInterfaz
	}
	*sale = uintptr(unsafe.Pointer(este))
	return 0
}

// manejadorContar es AddRef y Release: siempre hay uno.
func manejadorContar(uintptr) uintptr { return 1 }

func alPulsarSMTC(_, _ uintptr, suceso *com.Objeto) uintptr {
	var boton int32
	if com.HR(suceso.Llamar(sucesoValor, uintptr(unsafe.Pointer(&boton))), "get_Button") != nil {
		return 0
	}
	if s := suena.Load(); s != nil {
		if f := mandoDeBoton(s.mandos, boton); f != nil {
			go f()
		}
	}
	return 0
}

func alBuscarSMTC(_, _ uintptr, suceso *com.Objeto) uintptr {
	var donde int64
	if com.HR(suceso.Llamar(sucesoValor, uintptr(unsafe.Pointer(&donde))), "get_RequestedPlaybackPosition") != nil {
		return 0
	}
	if s := suena.Load(); s != nil && s.mandos.Buscar != nil {
		go s.mandos.Buscar(deTics(donde))
	}
	return 0
}
