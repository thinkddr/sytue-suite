// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestLasAccionesDeLaCabeceraBajanSiNoCaben: el título de `SettingsShell` pide una
// BASE (`grow basis-64`; `basis-48` en `SettingsSection`) y, si con ella no caben las
// acciones, la fila salta y las acciones bajan a su renglón (`flex-wrap`). Aquí la
// columna era `flex-1` con base 0, como la web antes: en el teléfono «Unidades de
// equipo» salía en dos renglones y su descripción en siete junto a «Nueva unidad»
// (auditoría del 2026-12-20, drive equipos-360). Con sitio, nada cambia.
// VISTO EN ROJO (2026-12-20) con la columna a base 0.
func TestLasAccionesDeLaCabeceraBajanSiNoCaben(t *testing.T) {
	boton := NuevoBoton("Nueva unidad", func() {}).Con(Primario, TallaMD)
	m := NuevoMarcoAjustes("Unidades de equipo",
		"En «Mi unidad» los archivos son tuyos y se van contigo. Aquí son de la organización.")
	m.Acciones = []fyne.CanvasObject{boton}
	test.WidgetRenderer(m)

	m.Resize(fyne.NewSize(360, m.AltoPara(360)))
	x, ancho := CajaAjustes(360)
	cab := m.cabecera()
	if w := cab.titulo.Size().Width; w != ancho {
		t.Errorf("a 360 el título mide %v; con el botón abajo quiero todo el ancho, %v", w, ancho)
	}
	finTexto := cab.desc.Position().Y + cab.desc.Size().Height
	if p := boton.Position(); p.X != x || p.Y < finTexto+HuecoCabeceraAjustes {
		t.Errorf("a 360 el botón está en %v; quiero %v, %v por debajo del texto (acaba en %v)",
			p, x, HuecoCabeceraAjustes, finTexto)
	}
	if alto := m.AltoPara(360); alto < finTexto+HuecoCabeceraAjustes+boton.MinSize().Height {
		t.Errorf("a 360 el marco mide %v: no cuenta el renglón del botón", alto)
	}

	m.Resize(fyne.NewSize(1280, m.AltoPara(1280)))
	if p := boton.Position(); p.Y != cab.titulo.Position().Y && p.Y > cab.titulo.Position().Y+HuecoCabeceraAjustes {
		t.Errorf("a 1280 el botón bajó (%v): con sitio va a la derecha del título", p)
	}
}

// El ancho del grupo puede superar incluso el de la fila entera. La altura
// que usa el desplazamiento debe incluir todas sus filas tras cada giro.
func TestAjustesReparteAccionesSinInvadirElCuerpo(t *testing.T) {
	for _, modo := range []string{"escritorio", "táctil"} {
		t.Run(modo, func(t *testing.T) {
			defer TactilDePrueba(modo == "táctil")()
			accion := func(texto string, ancho float32) *Boton {
				b := NuevoBoton(texto, nil)
				b.Ancho = ancho
				return b
			}
			primera, segunda := accion("Añadir cuenta", 168), accion("Importar datos", 160)
			larga := accion("Guardar las preferencias", 470)
			cuerpo := accion("Cambiar", 420)
			s := NuevaSeccionAjustes("Notificaciones", "Elige cuándo recibir avisos.", cuerpo)
			s.Acciones = []fyne.CanvasObject{larga}
			m := NuevoMarcoAjustes("Cuentas", "Administra tus cuentas.", s)
			m.Acciones = []fyne.CanvasObject{primera, segunda}
			test.WidgetRenderer(m)
			for _, ventana := range []float32{320, 1280, 320} {
				m.Resize(MedidaMarcoAjustes(m, ventana))
				x, ancho := CajaAjustes(ventana)
				if w := MedidaSeccionAjustes(s, ancho).Width; !igual(w, ancho) {
					t.Errorf("a %v la tarjeta exige %v en %v", ventana, w, ancho)
				}
				if ventana == 320 {
					if !igual(primera.Position().X, x) || !igual(segunda.Position().X, x) ||
						!igual(segunda.Position().Y, primera.Position().Y+primera.Size().Height+HuecoAccionesAjustes) {
						t.Errorf("acciones a %v: %v y %v", ventana, primera.Position(), segunda.Position())
					}
					if !igual(s.Position().Y, segunda.Position().Y+segunda.Size().Height+MargenMarcoAjustesY) ||
						!igual(larga.Size().Width, InteriorSeccionAjustes(ancho)) ||
						!igual(cuerpo.Position().Y, larga.Position().Y+larga.Size().Height+HuecoSeccionAjustes) {
						t.Errorf("la cabecera no deja sitio a la siguiente fila: tarjeta %v, acción %v, cuerpo %v", s.Position(), larga.Size(), cuerpo.Position())
					}
				} else if !igual(primera.Position().Y, segunda.Position().Y) || !igual(segunda.Position().X+segunda.Size().Width, x+ancho) {
					t.Error("con sitio, las acciones deben quedar a la derecha y en la misma fila")
				}
				if !igual(m.Size().Height, s.Position().Y+s.Size().Height+MargenMarcoAjustesY) ||
					!igual(s.Size().Height, cuerpo.Position().Y+cuerpo.Size().Height+s.marco()) {
					t.Errorf("a %v el alto medido no coincide con lo colocado", ventana)
				}
			}
		})
	}
}

func TestAjustesOcultarControlesNoDejaHuecos(t *testing.T) {
	accion, cuerpo := NuevoBoton("Guardar", nil), NuevoBoton("Editar", nil)
	s := NuevaSeccionAjustes("Avisos", "", cuerpo)
	s.Acciones = []fyne.CanvasObject{accion}
	otra := NuevaSeccionAjustes("Avanzado", "", nil)
	m := NuevoMarcoAjustes("Ajustes", "", s, otra)
	m.Aviso = NuevoBoton("Actualizar", nil)
	conTodo := m.AltoPara(320)
	for _, o := range []fyne.CanvasObject{m.Aviso, otra, accion, cuerpo} {
		o.Hide()
	}
	solo := NuevoMarcoAjustes("Ajustes", "", NuevaSeccionAjustes("Avisos", "", nil))
	if got, quiero := m.AltoPara(320), solo.AltoPara(320); !igual(got, quiero) || got >= conTodo {
		t.Errorf("ocultos mide %v, sin ellos %v, con ellos %v", got, quiero, conTodo)
	}
	for _, o := range []fyne.CanvasObject{m.Aviso, otra, accion, cuerpo} {
		o.Show()
	}
	if !igual(m.AltoPara(320), conTodo) {
		t.Error("al mostrarlos no recuperaron su espacio")
	}
}

func TestAjustesReparteNombresLargosEnElTelefono(t *testing.T) {
	defer TactilDePrueba(true)()
	nombre := strings.Repeat("CuentaDeEquipo", 8)
	s := NuevaSeccionAjustes(nombre, nombre, nil)
	m := NuevoMarcoAjustes(nombre, nombre, s)
	test.WidgetRenderer(m)
	m.Resize(MedidaMarcoAjustes(m, 320))
	if s.cabecera().desc.Escalon.Tam < baseRelajada.Tam {
		t.Error("la descripción táctil queda por debajo de la letra base")
	}
	for _, cab := range []*cabeceraAjustes{m.cabecera(), s.cabecera()} {
		for _, p := range []*Parrafo{cab.titulo, cab.desc} {
			lineas := LineasDe(p, p.Size().Width)
			if len(lineas) < 2 || strings.Join(lineas, "") != nombre || !igual(p.Size().Height, float32(len(lineas))*p.Escalon.Linea) {
				t.Fatalf("reparto a %v: %q", p.Size(), lineas)
			}
			for _, linea := range lineas {
				if Medir(linea, p.Escalon, p.Peso).Width > p.Size().Width+0.01 {
					t.Fatalf("%q desborda %v", linea, p.Size().Width)
				}
			}
		}
	}
}
