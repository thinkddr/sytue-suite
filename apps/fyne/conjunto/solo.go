// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package conjunto

import (
	"context"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/sincuenta"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	ventanas "git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Ventana inicial: la misma con la que se midió la web (1280×800), la de todos los
// `main` de la suite.
const (
	anchoInicial = 1280
	altoInicial  = 800
)

// Solo ejecuta la sección como su propia aplicación: lo que hacía su
// `cmd/<app>/main.go`. No vuelve hasta que se cierra la app.
func Solo(sec Seccion) { SoloCon(local.NuevaApp(""), sec) }

// SoloCon es [Solo] con la app ya creada: para el `main` que tiene que hacer algo con
// ella antes —`app.NewWithID` (Photos, Calendar, Contacts), la tarea en fondo de Photos
// con su `os.Exit`, `sesion.Traer` del Hub—. Eso se queda en el `main`, que es el único
// sitio donde se puede salir del proceso; una sección nunca lo hace.
//
// Es el esqueleto común de los `main`, en su orden, y cada paso está donde estaba:
//
//  1. el tema de la suite, la sesión (`sesion.Abrir`, que puede pasarle el enlace a la
//     copia ya abierta y salir) y el cromo «papel»;
//  2. el catálogo de la sección;
//  3. la ventana: con el nombre del `FyneApp.toml` (o el de la marca), sin relleno y donde
//     la persona la dejó (la primera vez, de 1280×800);
//  4. el widget nativo (Seccion.Widget);
//  5. la sección (Seccion.Montar). Si falla, el fallo del almacenamiento cifrado en lugar
//     de la app, bajo la barra como en el conjunto (antes iba sin ella, como hacía cada
//     `main`, y no se podía salir de la cuenta desde ahí);
//  6. la barra de la suite con su marca, configurada por la sección (Montada.Barra) y
//     montada sobre su contenido; el título si la sección trae uno; Montada.Cerrar al
//     cerrar la ventana;
//  7. con escena (`CuandoHayaEscena`, después de lo que apuntó la barra): el cierre
//     interceptado si la sección lo pide, Arrancar y AlActivar;
//  8. `Suite.Arrancar` y el bucle (Montada.Bucle o `ShowAndRun`).
//
// Lo que queda en la sección es todo lo demás: sus pantallas y clientes, su
// almacenamiento privado (`cifrado`), sus receptores de enlaces y ficheros
// (AlAbrirURL, RutaPropia, AlAbrirFichero, AceptarFicheros), lo que se suelta en la
// ventana (`SetOnDropped`, `soltar`) y lo que se pone en la barra.
//
// Antes de todo eso, si este equipo trabaja sin cuenta, la app es la de sin cuenta
// ([sincuenta.Correr]) y no hay sesión que abrir.
func SoloCon(a fyne.App, sec Seccion) {
	if sincuenta.Correr(a, sec.SinCuenta) {
		return
	}
	a.Settings().SetTheme(tema.Sytue{})
	// La sesión, la apariencia y el idioma son TRANSVERSALES a las apps de la suite: esto
	// lo lee de donde lo dejó la última que lo tocó. `Abrir` no habla con la red.
	s := sesion.Abrir(a, "")
	// El cromo «papel» de toda la suite (ADR 0080). Aquí y no en `sesion.Abrir`: las
	// pruebas que abren sesión comprueban también el cromo de color.
	tema.ElegirCromo(tema.CromoPapel)
	t, err := sec.Traductor(s.Idioma())
	if err != nil {
		panic(err) // el catálogo va embebido: si falla, es un error de compilación
	}

	// El título de la ventana es el NOMBRE DEL PRODUCTO y sale de `FyneApp.toml`, no del
	// catálogo: una marca no se traduce.
	nombre := nombreDe(a, sec)
	w := a.NewWindow(nombre)
	w.SetPadded(false)
	enMarcha(a, w, sec, t)

	// El widget nativo lo lee su propia Fuente, sin depender de la pantalla, y se
	// vuelve a publicar tras cada escritura del cliente de arriba (ClienteConAviso).
	if sec.Widget != nil {
		sec.Widget(s, t)
	}

	c := &Contexto{Suite: s, App: a, Traductor: t, Ventana: w, Producto: sec.Producto, Marca: sec.Marca, Nombre: nombre, cerrar: w.Close}
	m, err := sec.Montar(c)
	if err != nil || m == nil {
		m = nil
	}
	var pendienteSalir func()
	if m != nil && m.AntesDeCerrar != nil {
		c.cerrar = func() { intentarCerrarCon(w, m.AntesDeCerrar, &pendienteSalir) }
	}
	barra, contenido := contenidoSolo(t, s, sec, m)
	w.SetContent(contenido)
	barra.PonerMenu(w, sec.Producto, t)
	if m != nil {
		if m.Titulo != "" {
			w.SetTitle(m.Titulo)
		}
		w.SetOnClosed(func() {
			pendienteSalir = nil
			ventanas.AntesDeSalir(nil)
			if m.Cerrar != nil {
				m.Cerrar()
			}
		})
		atenderServicios(w, func(producto string) *Montada {
			if producto != sec.Producto {
				return nil
			}
			return m
		})
		// Con interfaz: lanzada por iOS solo para el widget no se carga nada.
		s.CuandoHayaEscena(func() { conEscenaCon(w, m, &pendienteSalir) })
	}
	s.Arrancar(context.Background())
	if m != nil && m.Bucle != nil {
		m.Bucle()
		return
	}
	w.ShowAndRun()
}

// enMarcha pone la ventana donde la persona la dejó, con sus teclas, y las acciones del
// icono. Con la ventana de VERDAD, la del driver: el apoderado de una sección no llega a la
// del sistema.
func enMarcha(a fyne.App, w fyne.Window, sec Seccion, t *i18n.Translator) {
	ventanas.Recordar(w, ventanas.Principal, fyne.NewSize(anchoInicial, altoInicial))
	ventanas.Teclas(w)
	ventanas.PonerAccionesRapidas(a, sec.Producto, false, t)
}

// contenidoSolo es lo que va en la ventana de la app suelta (pasos 5 y 6 de
// [SoloCon]): la sección montada (`m`) bajo la barra de la suite, configurada por la
// sección; sin montar (`m` nil), el fallo del almacenamiento cifrado bajo la MISMA
// barra, como en el conjunto (anfitrion.montar). Sin ella, desde una app que no
// montó no había forma de salir de la cuenta ni de cambiar de organización, y puede
// ser la única de la suite en el dispositivo.
func contenidoSolo(t *i18n.Translator, s *sesion.Suite, sec Seccion, m *Montada) (*ui.BarraSuite, fyne.CanvasObject) {
	barra := ui.NuevaBarraSuite(t, s, sec.Marca)
	if m == nil {
		contenido := barra.Montar(ui.NuevoVacioError(t.T("matrix.failed", nil), ""))
		return barra, contenido
	}
	if m.Barra != nil {
		m.Barra(barra)
	}
	contenido := barra.Montar(m.Objeto)
	return barra, contenido
}

// nombreDe es el nombre de la ventana de la app suelta: el de su `FyneApp.toml` y, sin
// él (`go run`), el de su marca.
func nombreDe(a fyne.App, sec Seccion) string {
	if n := a.Metadata().Name; n != "" {
		return n
	}
	return sec.Marca.Nombre()
}

// conEscena es el paso 7 de [SoloCon]: lo que espera a que haya interfaz.
func conEscena(w cerrable, m *Montada) { conEscenaCon(w, m, nil) }

func conEscenaCon(w cerrable, m *Montada, pendiente *func()) {
	if m.AntesDeCerrar != nil {
		w.SetCloseIntercept(func() {
			if pendiente != nil {
				*pendiente = nil
			}
			intentarCerrar(w, m.AntesDeCerrar)
		})
		ventanas.AntesDeSalir(func(salir func()) {
			if m.AntesDeCerrar() {
				if pendiente != nil {
					*pendiente = nil
				}
				salir()
				return
			}
			if pendiente != nil {
				*pendiente = salir
			}
		})
	}
	if m.Arrancar != nil {
		m.Arrancar()
	}
	if m.AlActivar != nil {
		m.AlActivar()
	}
}

// cerrable es lo de la ventana que tocan conEscena e interceptarCierre.
type cerrable interface {
	SetCloseIntercept(func())
	Close()
}

// interceptarCierre deja la ventana abierta mientras `preparar` diga que todavía no se
// puede cerrar —una edición cifrada que aún no ha llegado a su diario—: el siguiente
// gesto de cerrar vuelve a preguntar, y solo cuando dice que sí se quita la
// intercepción y se cierra.
func interceptarCierre(w cerrable, preparar func() bool) {
	w.SetCloseIntercept(func() { intentarCerrar(w, preparar) })
}

// intentarCerrar es ese gesto de cerrar.
func intentarCerrar(w cerrable, preparar func() bool) {
	intentarCerrarCon(w, preparar, nil)
}

func intentarCerrarCon(w cerrable, preparar func() bool, pendiente *func()) {
	if !preparar() {
		return
	}
	w.SetCloseIntercept(nil)
	if pendiente != nil && *pendiente != nil {
		salir := *pendiente
		*pendiente = nil
		salir()
		return
	}
	w.Close()
}
