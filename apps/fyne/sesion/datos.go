// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"slices"

	"fyne.io/fyne/v2"
)

// # La pantalla abierta se pone al día sola
//
// La señal de cambios del Hub (`api.EventoDatos`) nació para los widgets, y la pantalla
// abierta de la misma app seguía enseñando lo de antes hasta que alguien la recargaba.
// Aquí se apunta la pantalla. La señal no trae datos: quien la recibe vuelve a leer.

// oyenteDatos es una pantalla apuntada con AlCambiarDatos. `espera`: hubo un cambio con
// la app fuera de la vista, y se le dice al volver.
type oyenteDatos struct {
	producto string
	f        func()
	espera   bool
}

// enMovil dice si «segundo plano» es que la app no se ve. Las pruebas lo cambian.
var enMovil = func(a fyne.App) bool { return a.Driver().Device().IsMobile() }

// Oculta dice si la app no se ve: en el móvil, en segundo plano. En el escritorio eso es
// solo perder el foco, y la ventana sigue a la vista.
func (s *Suite) Oculta() bool { return s.enFondo.Load() && enMovil(s.app) }

// AlCambiarDatos apunta a quien enseña datos de `producto` y quiere saber que pueden haber
// cambiado: por la señal o un aviso del Hub, o porque el flujo ha vuelto tras un corte. Se
// le llama en el hilo de la interfaz. En el móvil, con la app en segundo plano, una sola
// vez y al volver: allí nadie mira, y pedir gasta batería y datos.
func (s *Suite) AlCambiarDatos(producto string, f func()) {
	if f == nil {
		return
	}
	s.mu.Lock()
	s.alDatos = append(s.alDatos, &oyenteDatos{producto: producto, f: f})
	s.mu.Unlock()
}

// FlujoReabierto es la barra diciendo que el flujo del Hub ha vuelto tras un corte: lo que
// cambió entretanto, de lo que fuera, no lo ha dicho nadie.
func (s *Suite) FlujoReabierto() { s.avisarDatos("") }

// avisarDatos avisa a las pantallas de `producto`, o a todas si está vacío.
func (s *Suite) avisarDatos(producto string) {
	if !s.hayOyentesDe(producto) {
		return
	}
	fyne.Do(func() {
		s.llamarOyentes(s.Oculta(), func(o *oyenteDatos) bool { return producto == "" || o.producto == producto })
	})
}

// datosPendientes avisa, al volver, de lo que cambió con la app fuera de la vista.
func (s *Suite) datosPendientes() {
	s.llamarOyentes(false, func(o *oyenteDatos) bool { return o.espera })
}

func (s *Suite) hayOyentesDe(producto string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.ContainsFunc(s.alDatos, func(o *oyenteDatos) bool { return producto == "" || o.producto == producto })
}

// llamarOyentes llama, sin el cerrojo, a los que cumplan `quiere`; con `oculta`, solo lo
// deja apuntado.
func (s *Suite) llamarOyentes(oculta bool, quiere func(*oyenteDatos) bool) {
	var quienes []func()
	s.mu.Lock()
	for _, o := range s.alDatos {
		if !quiere(o) {
			continue
		}
		if o.espera = oculta; !oculta {
			quienes = append(quienes, o.f)
		}
	}
	s.mu.Unlock()
	for _, f := range quienes {
		f()
	}
}
