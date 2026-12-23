// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestCabeceraMovilColapsaEnMenuMasYSeleccionar verifica que bajo 768 px las acciones
// secundarias de la cabecera se colapsan en un único botón «⋯» con «Seleccionar».
func TestCabeceraMovilColapsaEnMenuMasYSeleccionar(t *testing.T) {
	p := pantallaDeMuestra(t)
	p.Ventana = 390
	p.Duplicados = 2
	p.EtiquetaActiva = "g1"
	p.Etiquetas = []api.ContactGroup{{ID: "g1", Name: "Equipo"}}

	acciones := p.accionesDeLista()
	botones := botonesDe(acciones[0])
	if len(botones) != 1 || botones[0].Icono != iconos.Puntos || botones[0].Rotulo != p.t("list.moreActions", nil) {
		t.Fatalf("a 390 la cabecera debe llevar solo el botón «⋯»; obtuvo %d botones", len(botones))
	}
	seleccionado := false
	p.AlSeleccionar = func() { seleccionado = true }
	elementos := p.elementosMasLista()
	if len(elementos) == 0 {
		t.Fatal("el menú «⋯» está vacío")
	}
	primero, ok := elementos[0].(*ui.ElementoMenu)
	if !ok || primero.Texto != p.t("list.selectMode", nil) {
		t.Fatalf("el primer elemento debe ser «%s» y es %#v", p.t("list.selectMode", nil), elementos[0])
	}
	primero.AlPulsar()
	if !seleccionado {
		t.Error("pulsar «Seleccionar» no disparó AlSeleccionar")
	}
}

// TestModoSeleccionMovilOcultaCasillasYMuestraCancelar comprueba el flujo móvil de
// selección: casillas ocultas en reposo, «Cancelar» al activar Seleccionando, y tocar
// una fila alterna su marca en vez de abrir la ficha.
func TestModoSeleccionMovilOcultaCasillasYMuestraCancelar(t *testing.T) {
	p := pantallaDeMuestra(t)
	p.Ventana = 390
	c := p.Contactos[0]

	// En reposo móvil: sin casilla en bloqueBuscador ni en la fila.
	if cas := todosLos[*ui.Eleccion](p.bloqueBuscador()); len(cas) != 0 {
		t.Errorf("en móvil fuera de selección hay %d casillas en el buscador; esperaba 0", len(cas))
	}
	f := NuevaFilaContacto()
	p.rellenarFila(f, c)
	rf := test.WidgetRenderer(f).(*filaContactoRenderer)
	if !f.OcultarCasilla || f.MarcaAlTocar || rf.casilla.Visible() {
		t.Fatalf("en reposo móvil la fila debe ocultar la casilla (OcultarCasilla=%v MarcaAlTocar=%v visible=%v)",
			f.OcultarCasilla, f.MarcaAlTocar, rf.casilla.Visible())
	}

	// Al activar Seleccionando sin marcados: aparece casilla global y botón «Cancelar».
	p.Seleccionando = true
	cancelado := false
	p.AlSoltarMarcados = func() { cancelado = true }
	bloque := p.bloqueBuscador()
	if cas := todosLos[*ui.Eleccion](bloque); len(cas) != 1 {
		t.Errorf("en Seleccionando debe verse la casilla global; obtuvo %d", len(cas))
	}
	var btnCancelar *ui.Boton
	for _, b := range botonesDe(bloque) {
		if b.Texto == p.t("common.cancel", nil) {
			btnCancelar = b
		}
	}
	if btnCancelar == nil {
		t.Fatal("falta el botón «Cancelar» en Seleccionando con 0 marcados")
	}
	btnCancelar.AlPulsar()
	if !cancelado {
		t.Error("pulsar «Cancelar» no llamó a AlSoltarMarcados")
	}

	// En modo selección móvil, tocar la fila alterna la marca y no abre la ficha.
	var abiertos, marcados int
	p.AlElegirContacto = func(api.Contact) { abiertos++ }
	p.AlMarcar = func(string) { marcados++ }
	p.rellenarFila(f, c)
	if f.OcultarCasilla || !f.MarcaAlTocar || !rf.casilla.Visible() {
		t.Fatalf("en Seleccionando la fila debe mostrar la casilla y marcar al tocar")
	}
	f.Tapped(&fyne.PointEvent{Position: fyne.NewPos(150, 20)})
	if abiertos != 0 || marcados != 1 {
		t.Errorf("en Seleccionando tocar la fila abrió %d y marcó %d; esperaba 0 y 1", abiertos, marcados)
	}
}

// TestFilaMarcadaPintaSeleccionYSueloTactil comprueba que una fila marcada pinta
// `selected` + galón `primary` y que en táctil la fila respeta `ui.SueloTactil`.
func TestFilaMarcadaPintaSeleccionYSueloTactil(t *testing.T) {
	f := NuevaFilaContacto()
	f.Nombre = "Ana"
	f.Marcada = true
	r := test.WidgetRenderer(f).(*filaContactoRenderer)
	if got, quiero := r.velo.FillColor, tema.Color("selected", tema.Claro); got != quiero {
		t.Errorf("fila marcada pinta velo %v; esperaba selected (%v)", got, quiero)
	}
	if got, quiero := r.galon.FillColor, tema.Color("primary", tema.Claro); got != quiero {
		t.Errorf("fila marcada pinta galón %v; esperaba primary (%v)", got, quiero)
	}

	defer ui.TactilDePrueba(true)()
	if got := MedidaFilaContacto(false); got != 2*ui.RellenoYFila()+ui.SueloTactilBarra {
		t.Errorf("MedidaFilaContacto táctil sin subtítulo = %v; esperaba %v", got, 2*ui.RellenoYFila()+ui.SueloTactilBarra)
	}
}

// TestFichaMovilEnvuelveAccionesYBarraConSombraXS comprueba que la cabecera de la ficha
// usa ui.Flujo, la barra rápida lleva sombra XS y los modales usan 2 columnas >= 640,
// tipo de dirección 96 px y ui.PieAcciones.
func TestFichaMovilEnvuelveAccionesYBarraConSombraXS(t *testing.T) {
	p := pantallaDeMuestra(t)
	p.Ventana = 390
	c := fichaDeMuestra()
	ac, ok := p.accionesFicha(c).(*fyne.Container)
	if !ok {
		t.Fatalf("accionesFicha devolvió %T", ac)
	}
	if _, ok := ac.Layout.(ui.Flujo); !ok {
		t.Errorf("accionesFicha usa %T; esperaba ui.Flujo", ac.Layout)
	}
	franja, ok := p.barraAccionesRapidas(c, tema.Claro).(*fyne.Container)
	if !ok {
		t.Fatal("falta barraAccionesRapidas")
	}
	cf, ok := franja.Layout.(*cajaFranja)
	if !ok || cf.sombra == nil {
		t.Fatal("barraAccionesRapidas debe llevar sombra XS")
	}

	// Formulario: tipo de dirección de 96 px (w-24) y pares de 2 columnas en >= 640 / 1 en < 640.
	if AnchoTipoDireccion != 96 {
		t.Errorf("AnchoTipoDireccion = %v; esperaba 96", AnchoTipoDireccion)
	}
	f := p.nuevoFormulario(&c)
	if len(f.direcciones) == 0 || f.direcciones[0].tipo.Ancho != AnchoTipoDireccion {
		t.Errorf("el selector de tipo de dirección mide %v; esperaba %v", f.direcciones[0].tipo.Ancho, AnchoTipoDireccion)
	}

	s := &servicioFalso{contactos: []api.Contact{c}}
	a := appDePrueba(t, s)
	a.Cargar()
	// PieAcciones en diálogos de nombre, duplicados, fusión y papelera.
	for nombre, d := range map[string]*ui.Dialogo{
		"etiqueta":   a.dialogoEtiqueta(nil),
		"duplicados": a.Pantalla.dialogoDuplicados(a.lienzo(), nil, nil, nil),
		"fusion":     a.Pantalla.nuevaFusion(a.lienzo(), c, nil).d,
		"papelera":   a.Pantalla.nuevaPapelera(a.lienzo()).d,
	} {
		cont, ok := d.Pie.(*fyne.Container)
		if !ok {
			t.Errorf("pie de %s es %T; esperaba *fyne.Container con ui.PieAcciones", nombre, d.Pie)
			continue
		}
		if _, ok := cont.Layout.(ui.PieAcciones); !ok {
			t.Errorf("pie de %s usa %T; esperaba ui.PieAcciones", nombre, cont.Layout)
		}
	}

	// parResponsive: 2 columnas en escritorio (1280) y 1 columna en teléfono (390).
	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 800))
	par := &parResponsive{lienzo: w.Canvas(), Hueco: HuecoGridFormulario}
	if !par.enDos() {
		t.Error("a 1280 parResponsive debe usar 2 columnas")
	}
	w.Resize(fyne.NewSize(390, 800))
	if par.enDos() {
		t.Error("a 390 parResponsive debe apilar en 1 columna")
	}
}
