// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func traductorMovilDePrueba(t *testing.T) func(string, i18n.Vars) string {
	t.Helper()
	tr, err := i18n.New("es", i18n.Common(), catalogos.Docs())
	if err != nil {
		t.Fatal(err)
	}
	return tr.T
}

func TestTokenAcentoPorTipo(t *testing.T) {
	if Documento.TokenAcento() != "product-docs" {
		t.Fatalf("Docus acento = %q", Documento.TokenAcento())
	}
	if Hoja.TokenAcento() != "product-sheets" {
		t.Fatalf("Calcus acento = %q", Hoja.TokenAcento())
	}
	if Presentacion.TokenAcento() != "product-slides" {
		t.Fatalf("Diapos acento = %q", Presentacion.TokenAcento())
	}
}

func TestDockMovilYFabLecturaEnTelefonoVertical(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	ctx := &Contexto{
		Tipo:   Documento,
		Titulo: "Acta móvil",
		Estado: Listo,
		Zoom:   100,
		T:      traductorMovilDePrueba(t),
		Lienzo: &lienzoDePrueba{},
	}
	m := NuevoMarco(ctx, Genericas(), func() {})
	w := test.NewTempWindow(t, m.Montado())
	w.Resize(fyne.NewSize(390, 844))

	if !m.dock.Visible() {
		t.Fatal("en teléfono vertical el dock inferior móvil debe estar visible")
	}
	if m.estado.Visible() {
		t.Fatal("en teléfono vertical el dock sustituye a la barra de estado de escritorio")
	}
	if m.dock.btnFormato.Size().Height < 44 || m.dock.btnInsertar.Size().Height < 44 || m.dock.btnMas.Size().Height < 44 {
		t.Fatalf("los disparadores del dock móvil deben medir ≥44 dp: fmt=%v ins=%v mas=%v",
			m.dock.btnFormato.Size(), m.dock.btnInsertar.Size(), m.dock.btnMas.Size())
	}

	// Abrir y cerrar la hoja inferior de Formato sobre el lienzo.
	test.Tap(m.dock.btnFormato)
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("pulsar Formato en el dock móvil debe desplegar la hoja inferior")
	}
	if m.dock.hojaAbierta != "formato" {
		t.Fatalf("hojaAbierta = %q, quiero formato", m.dock.hojaAbierta)
	}
	w.Canvas().Overlays().Top().Hide()

	// Modo lectura oculta el dock y muestra el FAB Editar de 56×56 dp.
	ctx.PonerModoLectura(true)
	if m.dock.Visible() {
		t.Fatal("en modo lectura móvil el dock de formato debe ocultarse")
	}
	if !m.fabEditar.Visible() {
		t.Fatal("en modo lectura móvil debe mostrarse el botón flotante Editar")
	}
	test.Tap(m.fabEditar)
	if ctx.ModoLectura {
		t.Fatal("pulsar el FAB Editar debe salir del modo lectura")
	}
	if !m.dock.Visible() {
		t.Fatal("al salir del modo lectura el dock de formato debe reaparecer")
	}
}

func TestCabeceraEscritorioMuestraAccesosRapidosYConmutaInspector(t *testing.T) {
	ctx := &Contexto{
		Tipo:   Documento,
		Titulo: "Memoria anual",
		Estado: Listo,
		Zoom:   100,
		T:      traductorMovilDePrueba(t),
		Lienzo: &lienzoDePrueba{},
	}
	m := NuevoMarco(ctx, Genericas(), func() {})
	w := test.NewTempWindow(t, m)
	w.Resize(fyne.NewSize(1280, 800))

	if !m.cabecera.comentarios.Visible() || !m.cabecera.inspector.Visible() {
		t.Fatal("en escritorio (>=768 dp) la cabecera debe mostrar accesos rápidos de Comentarios e Inspector")
	}
	test.Tap(m.cabecera.inspector)
	if !ctx.Ajustes || m.ajustes == nil {
		t.Fatal("pulsar el acceso rápido de Inspector debe abrir el panel derecho")
	}
	test.Tap(m.cabecera.comentarios)
	if ctx.Panel != PanelComentarios || m.panel == nil {
		t.Fatal("pulsar el acceso rápido de Comentarios debe abrir el panel de comentarios")
	}
}
