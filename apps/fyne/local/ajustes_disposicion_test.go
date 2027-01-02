// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func TestAjustesLocalesCuentasAlGirar(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	correo := strings.Repeat("departamento.", 12) + "ana@ejemplo.es"
	volver := botonAjustes("Volver a iniciar sesión", nil)
	quitar := botonAjustes("Quitar esta cuenta", nil)
	acciones := accionesAjustes(volver, quitar)
	cuenta := filaAjustes(correo, "Calendarios y contactos", acciones)
	nombre := cuenta.Objects[0].(*ui.Parrafo)
	tab := pestanaAjustes("Cuentas", cuenta)
	s := tab.Content.(*container.Scroll)
	if s.MinSize().Width > 240 {
		t.Fatal("la dirección impone el ancho de la pestaña")
	}
	var altoEstrecho float32
	for _, ancho := range []float32{240, 650, 240} {
		s.Resize(fyne.NewSize(ancho, 120))
		alto := s.Content.MinSize().Height
		if alto != ui.AltoA(cuenta, ancho) || cuenta.Size().Width != ancho {
			t.Fatalf("con ancho %v, cuenta %v y alto desplazable %v", ancho, cuenta.Size(), alto)
		}
		if acciones.Position().Y < nombre.Size().Height || acciones.Position().Y+acciones.Size().Height > alto {
			t.Fatal("las acciones pisan el correo o salen del área desplazable")
		}
		if strings.Join(ui.LineasDe(nombre, ancho), "") != correo {
			t.Fatal("se pierde parte de la dirección larga")
		}
		if ancho == 240 {
			if quitar.Position().Y < volver.Size().Height {
				t.Fatal("las dos acciones no caben juntas en el teléfono")
			}
			altoEstrecho = alto
		} else if alto >= altoEstrecho || quitar.Position().Y != volver.Position().Y {
			t.Fatal("al ensanchar se conserva la distribución del teléfono")
		}
	}
}

func TestAjustesLocalesProveedoresSinDesbordes(t *testing.T) {
	test.NewTempApp(t)
	primero := botonAjustes("Correo", nil)
	segundo := botonAjustes("Calendarios y contactos", nil)
	grid := proveedoresAjustes(primero, segundo, botonAjustes("WebDAV", nil))
	for _, ancho := range []float32{260, 650} {
		alto := ui.AltoA(grid, ancho)
		grid.Resize(fyne.NewSize(ancho, alto))
		for _, o := range grid.Objects {
			if o.Position().X+o.Size().Width > ancho || o.Position().Y+o.Size().Height > alto {
				t.Fatalf("con %v de ancho se sale un proveedor en %v de tamaño %v", ancho, o.Position(), o.Size())
			}
		}
		if juntos := primero.Position().Y == segundo.Position().Y; juntos != (ancho == 650) {
			t.Fatalf("las columnas de proveedores no se adaptan a %v", ancho)
		}
	}
}

func TestAjustesLocalesPerfilConCamposAlineados(t *testing.T) {
	l, w := appConDatosDePrueba(t)
	p := l.ajustesPerfil(w).(*fyne.Container)
	p.Resize(fyne.NewSize(260, ui.AltoA(p, 260)))
	formularios := 0
	for _, objeto := range p.Objects {
		if f, ok := objeto.(*widget.Form); ok {
			formularios++
			if f.Orientation != widget.Vertical || f.Position().X != 0 || f.Size().Width != 260 {
				t.Fatalf("el formulario no aprovecha el ancho de la pestaña: %v en %v", f.Size(), f.Position())
			}
		}
	}
	if formularios != 2 {
		t.Fatalf("faltan campos de perfil o de apariencia: %d formularios", formularios)
	}
}
