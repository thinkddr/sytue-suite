// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// PEDIDO (2026-12-24): dianas de 44 en el teléfono sin estropear el reparto. Con el ratón
// las medidas son las de siempre y las vigilan los demás guardianes del paquete.
//
// Los «ROJO DEDUCIDO» de este fichero salen de leer el código anterior y de la auditoría de
// las capturas: se escribieron sin ejecutar las pruebas, que van en el CI.

// formularioDePrueba es el formulario de un evento de las 9 a las 10.
func formularioDePrueba(t *testing.T) *formulario {
	t.Helper()
	a, _ := appConVentana(t, &escrituras{})
	inicio := time.Date(2026, 9, 21, 9, 0, 0, 0, time.UTC)
	return a.P.nuevoFormulario(Edicion{Inicio: inicio, Fin: inicio.Add(time.Hour), Zona: "UTC"}, a.destinos(), AccionesFormulario{})
}

// TestConElDedoElMiniMesNoSeparaLasSemanas: las semanas van juntas también con el dedo.
// Separarlas hasta los 44 dejaba huecos de 16 y deshacía el bloque del mes: se probó y se
// descartó el 2026-12-24.
//
// ROJO DEDUCIDO con aquel paso de 44.
func TestConElDedoElMiniMesNoSeparaLasSemanas(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	r := miniColocado(t, &MiniMes{Cursor: time.Date(2026, 3, 11, 12, 0, 0, 0, time.UTC), Zona: time.UTC, Semana: true})
	lunes, siguiente := diaDeMarzo(t, r, 9), diaDeMarzo(t, r, 16)
	if paso := siguiente.Position().Y - lunes.Position().Y; !cerca(paso, AltoDiaMini, 0.1) {
		t.Errorf("de una semana a la siguiente van %v y tocan %v", paso, AltoDiaMini)
	}
}

// Las muestras de color tampoco se separan: el blanco se reparte el hueco.
//
// ROJO DEDUCIDO con la celda de 44.
func TestConElDedoLasMuestrasDeColorNoSeSeparan(t *testing.T) {
	conRaton := LadoMuestra + HuecoMuestras
	t.Cleanup(ui.TactilDePrueba(true))
	if paso := celdaMuestra() + huecoMuestras(); paso != conRaton {
		t.Errorf("con el dedo las muestras van a %v y con el ratón a %v", paso, conRaton)
	}
}

// ROJO DEDUCIDO con los altos fijos: la fila del calendario medía 38, la del alcance 34,
// la campana y las invitaciones 32, los filtros del buscador 24 y el asa del mes 32.
func TestConElDedoLosControlesDelCalendarioMiden44(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	p := pantallaDeMuestra(t)
	filtros, _ := p.filtrosBusqueda(func() {})
	mes := nuevoMesCompacto(p, nil)
	mes.Resize(fyne.NewSize(393, mes.MinSize().Height))
	for nombre, alto := range map[string]float32{
		"la fila de un calendario": AltoFilaCalendario(),
		"la opción del alcance":    nuevaFilaAlcance("Este evento", true).MinSize().Height,
		"la campana":               p.nuevaCampana().MinSize().Height,
		"«Invitaciones»":           MedidaBotonInvitaciones("Invitaciones", 2).Height,
		"los filtros del buscador": filtros.MinSize().Height,
		"el asa del mes":           mes.asa.Size().Height,
	} {
		if alto < ui.SueloTactilBarra {
			t.Errorf("%s mide %v de alto", nombre, alto)
		}
	}
	if fin := mes.asa.Position().Y + mes.asa.Size().Height; !cerca(fin, mes.Size().Height, 0.1) {
		t.Errorf("el asa acaba en %v y la hoja en %v", fin, mes.Size().Height)
	}
}

// ROJO DEDUCIDO sin el ancho mínimo: «1 h» medía 33. Y con él, las cinco siguen cabiendo en
// los 345 que deja el formulario en un iPhone de 393.
func TestConElDedoLasDuracionesRapidasLleganA44YCabenEnUnaLinea(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	f := formularioDePrueba(t)
	for _, b := range f.duraciones {
		if w := b.MinSize().Width; w < ui.SueloTactilBarra {
			t.Errorf("«%s» mide %v de ancho", b.Texto, w)
		}
	}
	bloque := f.bloqueDuracion().(*fyne.Container)
	if alto, fila := ui.AltoFlujo(bloque, 345), f.duraciones[0].MinSize().Height; alto != fila {
		t.Errorf("la fila de duraciones mide %v y un botón %v", alto, fila)
	}
}

// ROJO DEDUCIDO con el margen pensado para el botón de 24: al crecer a 44, el icono se
// metía 10 hacia dentro y dejaba de ir en la vertical de los chevrones de los selectores.
func TestElIconoDeLaFechaNoSeMueveConElDedo(t *testing.T) {
	for _, tactil := range []bool{false, true} {
		quitar := ui.TactilDePrueba(tactil)
		f := formularioDePrueba(t)
		caja := f.inicioCaja.(*fyne.Container)
		caja.Resize(fyne.NewSize(345, 44))
		b := f.iconosFecha[0]
		centro := b.Position().X + b.Size().Width/2
		if quiero := 345 - tema.Borde - tema.Espacio(3) - 8; !cerca(centro, quiero, 0.1) {
			t.Errorf("con dedo=%v el icono va centrado en %v, no en %v", tactil, centro, quiero)
		}
		quitar()
	}
}

// ROJO DEDUCIDO con el `py-2` entero alrededor del botón de 44: la fila pasaba a 62.
func TestConElDedoQuitarUnaSalaNoEstiraSuFila(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	f := formularioDePrueba(t)
	if h := f.filaRecurso("sala", nil).MinSize().Height; h < ui.SueloTactilBarra || h > ui.SueloTactilBarra+2*tema.Borde {
		t.Errorf("la fila de una sala mide %v de alto", h)
	}
}

// ROJO DEDUCIDO con `ui.Fila`: en el panel de 320, «1 h» acababa 12 px más allá del borde
// en español y 55 en alemán («Zurückstellen um»). La web lleva `flex-wrap`.
func TestPosponerParteSusOpcionesAntesQueSalirseDelPanel(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	for _, locale := range []i18n.Locale{"es", "de"} {
		tr, err := i18n.New(locale, i18n.Common(), catalogos.Calendar())
		if err != nil {
			t.Fatal(err)
		}
		p := pantallaDeMuestra(t)
		p.T = tr
		r := api.Reminder{ID: "r1", Summary: "Comité", DTStart: p.Cursor}
		f := p.nuevaFilaRecordatorio(r, false, func() {}, func() {})
		f.ponerPosponer(p, r, true)
		ancho := AnchoPanelRecordatorios - 2*tema.Borde
		f.Resize(fyne.NewSize(ancho, f.AltoPara(ancho)))
		for _, o := range f.opciones.Objects {
			if fin := o.Position().X + o.Size().Width; fin > f.opciones.Size().Width+0.1 {
				t.Errorf("%s: una opción acaba en %v y la fila mide %v", locale, fin, f.opciones.Size().Width)
			}
		}
		if fin := f.opciones.Position().Y + f.opciones.Size().Height; fin > f.Size().Height {
			t.Errorf("%s: las opciones acaban en %v y el recordatorio en %v", locale, fin, f.Size().Height)
		}
	}
}
