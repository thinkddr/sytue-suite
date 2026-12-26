// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestLaListaDelTelefonoEmpiezaDondeElTitulo: `marco:max-md:px-4` en la fila, la letra y
// el buscador. El avatar, la «A» y el campo van a 16, como «Contactos» en la barra.
//
// ROJO DEDUCIDO con el `px-3` del escritorio: título a 16 y todo lo demás a 12.
func TestLaListaDelTelefonoEmpiezaDondeElTitulo(t *testing.T) {
	tema.ElegirForma("marco")
	t.Cleanup(tema.FormaDeLosGuardianes)
	t.Cleanup(ui.TactilDePrueba(true))
	p := pantallaDeMuestra(t)
	p.Ventana = 360
	f := NuevaFilaContacto()
	p.rellenarFila(f, p.Contactos[0])
	r := test.WidgetRenderer(f).(*filaContactoRenderer)
	f.Resize(fyne.NewSize(360, f.MinSize().Height))
	if x := r.avatar.Position().X; x != tema.Espacio(4) {
		t.Errorf("el avatar empieza en %v", x)
	}
	p.ponerCabecera(f, "A")
	f.Resize(fyne.NewSize(360, AltoCabeceraLista))
	if x := r.cabecera.Position().X; x != tema.Espacio(4) {
		t.Errorf("la letra empieza en %v", x)
	}
	if got := p.anchoLista(); got != 360 {
		t.Errorf("la lista mide %v de los 360 de la pantalla", got)
	}
}

// TestSeleccionarTodoLlegaA44ConElDedo: el `pointer-coarse:p-3.5` de su `<label>`, sin
// mover el cuadradito.
//
// ROJO DEDUCIDO con la casilla a 16×16 en el Layout.
func TestSeleccionarTodoLlegaA44ConElDedo(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	todo := ui.NuevaCasilla("Seleccionar todo", nil)
	todo.SinEtiqueta = true
	fila := container.New(filaRecuento{}, todo, ui.NuevoRotulo("3 contactos", tema.TextoXS, ui.Normal, "text-subtle"))
	fila.Resize(fyne.NewSize(328, AltoRecuento))
	if got := todo.Size(); got != fyne.NewSquareSize(ui.SueloTactilBarra) {
		t.Errorf("la casilla mide %v", got)
	}
	if centro := todo.Position().X + todo.Size().Width/2; centro != ui.LadoEleccion/2 {
		t.Errorf("el cuadradito va centrado en x = %v", centro)
	}
}

// TestDosCorreosSeguidosNoSePisanConElDedo: el enlace y su botón de copiar miden 44, y los
// del segundo empiezan donde acaban los del primero.
//
// ROJO DEDUCIDO con los enlaces a los 22 de su renglón y las filas a 4: tocar el primer
// correo por abajo copiaba el segundo.
func TestDosCorreosSeguidosNoSePisanConElDedo(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	p := pantallaDeMuestra(t)
	p.Ventana = 360
	c := api.Contact{ID: "x", UID: "x", FormattedName: "Ana", Emails: []api.ContactEmail{{Email: "a@x.eu"}, {Email: "b@x.eu"}}}
	columna := p.valoresTipados(correosTipados(c), "primary-text", "mailto:", "detail.emailCopied").(*fyne.Container)
	columna.Resize(columna.MinSize())
	fin := map[int]float32{}
	for i, fila := range columna.Objects {
		for j, o := range fila.(*fyne.Container).Objects {
			if j == 1 {
				continue // la etiqueta no se toca
			}
			y := fila.Position().Y + o.Position().Y
			if o.Size().Height < ui.SueloTactilBarra {
				t.Errorf("la diana %d del correo %d mide %v de alto", j, i, o.Size().Height)
			}
			if i > 0 && y < fin[j]-0.01 {
				t.Errorf("la diana %d del segundo correo empieza en %v y la del primero acaba en %v", j, y, fin[j])
			}
			fin[j] = y + o.Size().Height
		}
	}
}

// TestLaFilaDelCorreoVaApiladaEnElTelefono: `max-sm:order-last max-sm:basis-full` en el
// valor y `max-sm:ml-auto` en el aspa.
//
// ROJO DEDUCIDO sin el lienzo en la fila: a 312 de cuerpo el aspa caía sola a una segunda
// línea, a la izquierda.
func TestLaFilaDelCorreoVaApiladaEnElTelefono(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	w := test.NewTempWindow(t, container.NewWithoutLayout())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(360, 780))
	tipo := ui.NuevoSelector([]string{"Casa"}, nil)
	tipo.Ancho = AnchoTipo
	valor, aspa := ui.NuevaEntrada(""), botonQuitar("Quitar", nil)
	fila := container.New(&filaFlexible{Hueco: HuecoFieldset, Crece: 1, Base: BaseValor, lienzo: w.Canvas()}, tipo, valor, aspa)
	fila.Resize(fyne.NewSize(312, fila.MinSize().Height))
	if valor.Size().Width != 312 || valor.Position().Y < tipo.Position().Y+tipo.Size().Height {
		t.Errorf("el valor va en %v con %v de ancho", valor.Position(), valor.Size().Width)
	}
	if fin := aspa.Position().X + aspa.Size().Width; fin != 312 || aspa.Position().Y >= valor.Position().Y {
		t.Errorf("el aspa va en %v y acaba en %v", aspa.Position(), fin)
	}
	if fin := valor.Position().Y + valor.Size().Height; fin > fila.Size().Height {
		t.Errorf("el valor acaba en %v y la fila mide %v", fin, fila.Size().Height)
	}
}

// TestLasCajasDeLosDialogosNoSeSalenEnElTelefono: a 360, las acciones de un grupo de
// duplicados en alemán y la pregunta de la papelera en francés parten de línea dentro de
// su caja.
//
// ROJO DEDUCIDO con las dos en una fila: «Nicht dieselbe Person» empezaba fuera de la caja
// y la pregunta seguía por debajo de sus botones.
func TestLasCajasDeLosDialogosNoSeSalenEnElTelefono(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	en := func(idioma i18n.Locale) *Pantalla {
		tr, err := i18n.New(idioma, i18n.Common(), catalogos.Contacts())
		if err != nil {
			t.Fatal(err)
		}
		p := pantallaDeMuestra(t)
		p.T = tr
		return p
	}
	w := test.NewTempWindow(t, container.NewWithoutLayout())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(360, 780))
	const cuerpo float32 = 312

	p := en("de")
	papelera := en("fr").nuevaPapelera(w.Canvas())
	papelera.confirmado = "1"
	for nombre, o := range map[string]fyne.CanvasObject{
		"duplicados": p.dialogoDuplicados(w.Canvas(), [][]api.Contact{p.Contactos[:2]}, nil, nil).Cuerpo,
		"papelera":   papelera.fila(api.TrashItem{ID: "1", FormattedName: "Ana"}, tema.Claro),
	} {
		o.Resize(fyne.NewSize(cuerpo, ui.AltoA(o, cuerpo)))
		botones := 0
		var mirar func(o fyne.CanvasObject, x float32)
		mirar = func(o fyne.CanvasObject, x float32) {
			x += o.Position().X
			switch h := o.(type) {
			case *fyne.Container:
				for _, hijo := range h.Objects {
					mirar(hijo, x)
				}
			case *ui.Rotulo: // no parte ni recorta: lo que no le cabe se pinta encima de lo de al lado
				if pide := h.MinSize().Width; pide > h.Size().Width+0.5 {
					t.Errorf("%s: %q pide %v y tiene %v", nombre, h.Texto, pide, h.Size().Width)
				}
			case *ui.Boton:
				botones++
				if fin := x + h.Size().Width; x < 0 || fin > cuerpo {
					t.Errorf("%s: %q va de %v a %v en un cuerpo de %v", nombre, h.Texto, x, fin, cuerpo)
				}
			}
		}
		mirar(o, 0)
		if botones < 2 {
			t.Errorf("%s: hay %d botones", nombre, botones)
		}
	}
}
