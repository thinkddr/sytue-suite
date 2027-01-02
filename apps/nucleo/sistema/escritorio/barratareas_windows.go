// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"fmt"
	"image"
	"sync"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/com"
)

// # El botón de la barra de tareas: ITaskbarList3
//
// El número y el progreso se piden desde el hilo de la ventana oculta (com.Encolar): la
// llamada espera al Explorador, y no puede ser en el de la interfaz. Los botones de la
// miniatura van en el de la ventana, que es donde los pone la documentación.
//
// El botón es de la VENTANA y no de la app: al esconderla en la bandeja desaparece, y al
// volver es otro, sin número ni progreso ni botones. Windows avisa a la ventana con el
// mensaje `TaskbarButtonCreated`, y por eso se la vigila (vigilarVentana).

var (
	clsidTaskbarList = windows.GUID{Data1: 0x56fdf344, Data2: 0xfd6d, Data3: 0x11d0, Data4: [8]byte{0x95, 0x8a, 0x00, 0x60, 0x97, 0xc9, 0xa0, 0x90}}
	iidTaskbarList3  = windows.GUID{Data1: 0xea1afb91, Data2: 0x9e28, Data3: 0x4b86, Data4: [8]byte{0x90, 0xe9, 0x9e, 0x9f, 0x8a, 0x5e, 0xef, 0xaf}}
)

// Los métodos de ITaskbarList3 que se usan, por su número en la tabla: tres de IUnknown,
// cinco de ITaskbarList y uno de ITaskbarList2 van delante.
const (
	barraHrInit                = 3
	barraSetProgressValue      = 9
	barraSetProgressState      = 10
	barraThumbBarAddButtons    = 15
	barraThumbBarUpdateButtons = 16
	barraSetOverlayIcon        = 18
)

// TBPFLAG.
const (
	progresoNinguno = 0
	progresoNormal  = 2
)

// THUMBBUTTONMASK, THUMBBUTTONFLAGS y la notificación de WM_COMMAND.
const (
	conIcono          = 0x2
	conTitulo         = 0x4
	conEstado         = 0x8
	botonNormal       = 0x0
	botonOculto       = 0x8
	pulsadaMiniatura  = 0x1800 // THBN_CLICKED
	wmCommand         = 0x0111
	wmNcDestroy       = 0x0082
	smCxSmIcon        = 49
	versionIcono      = 0x00030000
	vigilanciaDeSytue = 0x5359 // el número de nuestra vigilancia en la ventana
)

// botonDeMiniatura es THUMBBUTTON.
type botonDeMiniatura struct {
	mascara uint32
	numero  uint32
	mapa    uint32
	icono   uintptr
	titulo  [260]uint16
	estado  uint32
}

var (
	comctl32 = windows.NewLazySystemDLL("comctl32.dll")

	fSetWindowSubclass        = com.NuevaFuncion(comctl32, "SetWindowSubclass")
	fRemoveWindowSubclass     = com.NuevaFuncion(comctl32, "RemoveWindowSubclass")
	fDefSubclassProc          = com.NuevaFuncion(comctl32, "DefSubclassProc")
	fRegisterWindowMessage    = com.NuevaFuncion(user32, "RegisterWindowMessageW")
	fCreateIconFromResourceEx = com.NuevaFuncion(user32, "CreateIconFromResourceEx")
	fDestroyIcon              = com.NuevaFuncion(user32, "DestroyIcon")
	fGetSystemMetrics         = com.NuevaFuncion(user32, "GetSystemMetrics")
)

// enBarra es lo que tiene que enseñar el botón de la ventana de la app: se guarda para
// volver a ponerlo cuando Windows hace otro.
var enBarra = struct {
	mu       sync.Mutex
	numero   int
	progreso float64
}{progreso: -1}

// fijarVentana vigila la ventana nueva y le pone lo que tuviera la de antes.
func fijarVentana(h uintptr) {
	if h == 0 {
		return
	}
	vigilarVentana(h)
	reponerBarra()
}

func reponerBarra() {
	_ = com.Encolar(func(uintptr) {
		enBarra.mu.Lock()
		numero, fraccion := enBarra.numero, enBarra.progreso
		enBarra.mu.Unlock()
		if numero > 0 {
			_ = pintarInsignia()
		}
		if fraccion >= 0 {
			_ = pintarProgreso()
		}
	})
}

func insignia(_ string, n int) error {
	enBarra.mu.Lock()
	enBarra.numero = n
	enBarra.mu.Unlock()
	return com.Encolar(func(uintptr) { _ = pintarInsignia() })
}

// pintarInsignia pone el número de ahora, y no el de cuando se encoló.
func pintarInsignia() error {
	h := ventanaPrincipal.Load()
	if h == 0 {
		return nil // aún no hay botón: lo pondrá fijarVentana
	}
	enBarra.mu.Lock()
	n := enBarra.numero
	enBarra.mu.Unlock()
	icono := uintptr(0) // sin icono, quita el que hubiera
	if img := dibujarInsignia(n, ladoDeIcono()); img != nil {
		if icono = crearIcono(img); icono == 0 {
			return ErrNoDisponible
		}
		// La barra se queda con una copia.
		defer func() { _, _ = fDestroyIcon.Llamar(icono) }()
	}
	leer, err := windows.UTF16PtrFromString(descripcionInsignia(n))
	if err != nil {
		return err
	}
	return conBarra(func(b *com.Objeto) error {
		return com.HR(b.Llamar(barraSetOverlayIcon, h, icono, uintptr(unsafe.Pointer(leer))), "SetOverlayIcon")
	})
}

func progreso(_ string, f float64) error {
	enBarra.mu.Lock()
	enBarra.progreso = f
	enBarra.mu.Unlock()
	return com.EnVentana(func(uintptr) error { return pintarProgreso() })
}

func pintarProgreso() error {
	h := ventanaPrincipal.Load()
	if h == 0 {
		return nil
	}
	const partes = 1000 // la barra tiene menos píxeles
	enBarra.mu.Lock()
	f := enBarra.progreso
	enBarra.mu.Unlock()
	return conBarra(func(b *com.Objeto) error {
		if f < 0 {
			return com.HR(b.Llamar(barraSetProgressState, h, progresoNinguno), "SetProgressState")
		}
		if err := com.HR(b.Llamar(barraSetProgressState, h, progresoNormal), "SetProgressState"); err != nil {
			return err
		}
		return com.HR(b.Llamar(barraSetProgressValue, h, uintptr(f*partes), partes), "SetProgressValue")
	})
}

// conBarra hace f con la barra de tareas. Se crea en cada vez: es del propio proceso, cuesta
// poco, y guardada se quedaría apuntando a una barra muerta si el Explorador se reinicia.
func conBarra(f func(*com.Objeto) error) error {
	b, err := com.Crear(&clsidTaskbarList, &iidTaskbarList3)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNoDisponible, err)
	}
	defer b.Soltar()
	if err := com.HR(b.Llamar(barraHrInit), "ITaskbarList.HrInit"); err != nil {
		return err
	}
	return f(b)
}

// ladoDeIcono es lo que mide un icono pequeño con la escala de esta pantalla.
func ladoDeIcono() int {
	if n, err := fGetSystemMetrics.Llamar(smCxSmIcon); err == nil && n >= 16 && n <= 256 {
		return int(n)
	}
	return 16
}

// crearIcono es un HICON con ese dibujo, que hay que destruir, o cero.
func crearIcono(img image.Image) uintptr {
	datos := iconoRecurso(img)
	r := img.Bounds()
	h, err := fCreateIconFromResourceEx.Llamar(uintptr(unsafe.Pointer(&datos[0])), uintptr(len(datos)), 1, versionIcono,
		uintptr(r.Dx()), uintptr(r.Dy()), 0)
	if err != nil {
		return 0
	}
	return h
}

// ---- Lo que Windows le dice a la ventana ----

// avisoDeBoton es el mensaje «hay botón nuevo en la barra de tareas»; cero si no se ha
// podido registrar.
var avisoDeBoton = sync.OnceValue(func() uint32 {
	n, err := windows.UTF16PtrFromString("TaskbarButtonCreated")
	if err != nil {
		return 0
	}
	r, err := fRegisterWindowMessage.Llamar(uintptr(unsafe.Pointer(n)))
	if err != nil {
		return 0
	}
	return uint32(r) //nolint:gosec // G115: el número de un mensaje
})

// vigilante es la dirección de alMensajeDeVentana para Windows. Una sola para todas las
// ventanas: cada `NewCallback` ocupa un sitio que no se devuelve, y hay un tope por proceso.
var (
	vigilante       atomic.Uintptr
	unSoloVigilante sync.Once
)

// vigilarVentana se pone delante de los mensajes de una ventana (en el hilo que la creó, que
// es el único en el que se deja) y dice si ha podido. Repetirlo no hace nada.
func vigilarVentana(h uintptr) bool {
	if !fSetWindowSubclass.Esta() || !fDefSubclassProc.Esta() || !fRemoveWindowSubclass.Esta() {
		return false
	}
	unSoloVigilante.Do(func() { vigilante.Store(windows.NewCallback(alMensajeDeVentana)) })
	r, err := fSetWindowSubclass.Llamar(h, vigilante.Load(), vigilanciaDeSytue, 0)
	return err == nil && r != 0
}

// alMensajeDeVentana es un SUBCLASSPROC. Corre en el hilo de la interfaz.
func alMensajeDeVentana(h, msg, w, l, id, _ uintptr) uintptr {
	switch m := uint32(msg); { //nolint:gosec // G115: el mensaje son 32 bits
	case m == wmNcDestroy:
		delete(miniaturas, h)
		_, _ = fRemoveWindowSubclass.Llamar(h, vigilante.Load(), id)
	case m == avisoDeBoton() && m != 0:
		if h == ventanaPrincipal.Load() {
			reponerBarra()
		}
		if x := miniaturas[h]; x != nil {
			x.puesta = false
			_ = x.pintar(h)
		}
	case m == wmCommand && w>>16&0xffff == pulsadaMiniatura:
		if x := miniaturas[h]; x != nil {
			if cual, ok := pulsadoEnMiniatura(x.botones, int(w&0xffff)); ok {
				go x.al(cual)
				return 0
			}
		}
	}
	r, _ := fDefSubclassProc.Llamar(h, msg, w, l)
	return r
}

// ---- Los botones de la miniatura ----

type miniaturaPuesta struct {
	botones []BotonMiniatura
	al      func(id string)
	// puesta: el botón de ahora ya los tiene. Se añaden UNA vez por botón de la barra, y
	// desde ahí solo se cambian: por eso se piden los siete y los que sobran van ocultos.
	puesta bool
}

// miniaturas son las de cada ventana. Solo se toca en el hilo de la interfaz.
var miniaturas = map[uintptr]*miniaturaPuesta{}

func ponerMiniatura(h uintptr, b []BotonMiniatura, al func(string)) error {
	x := miniaturas[h]
	if x == nil {
		if len(b) == 0 {
			return nil
		}
		if !vigilarVentana(h) {
			return ErrNoDisponible
		}
		x = &miniaturaPuesta{}
		miniaturas[h] = x
	}
	x.botones, x.al = b, al
	return x.pintar(h)
}

func (x *miniaturaPuesta) pintar(h uintptr) error {
	var iconos []uintptr
	defer func() {
		for _, i := range iconos {
			_, _ = fDestroyIcon.Llamar(i)
		}
	}()
	var bs [maxMiniatura]botonDeMiniatura
	for i := range bs {
		bs[i] = botonDeMiniatura{mascara: conEstado, numero: uint32(primerBotonMiniatura + i), estado: botonOculto} //nolint:gosec // G115: siete
		if i >= len(x.botones) {
			continue
		}
		u, err := windows.UTF16FromString(x.botones[i].Titulo)
		if err != nil {
			continue
		}
		icono := crearIcono(x.botones[i].Icono)
		if icono == 0 {
			continue
		}
		iconos = append(iconos, icono)
		bs[i].mascara |= conIcono | conTitulo
		bs[i].icono, bs[i].titulo, bs[i].estado = icono, tituloMiniatura(u), botonNormal
	}
	metodo, que := barraThumbBarUpdateButtons, "ThumbBarUpdateButtons"
	if !x.puesta {
		metodo, que = barraThumbBarAddButtons, "ThumbBarAddButtons"
	}
	err := conBarra(func(b *com.Objeto) error {
		return com.HR(b.Llamar(metodo, h, uintptr(len(bs)), uintptr(unsafe.Pointer(&bs[0]))), que)
	})
	x.puesta = x.puesta || err == nil
	return err
}
