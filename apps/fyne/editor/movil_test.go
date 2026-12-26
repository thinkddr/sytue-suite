// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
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

	if !m.cabecera.Visible() || m.cabecera.Size().Height != AltoCabeceraMovil {
		t.Fatalf("en <768 px la cabecera móvil de 52 px debe estar visible: vis=%v h=%g",
			m.cabecera.Visible(), m.cabecera.Size().Height)
	}
	if m.cinta.Visible() || m.carril.Visible() || m.estado.Visible() {
		t.Fatalf("en <768 px cinta, carril y estado deben ocultarse: cinta=%v carril=%v estado=%v",
			m.cinta.Visible(), m.carril.Visible(), m.estado.Visible())
	}
	if !m.dock.Visible() {
		t.Fatal("en <768 px el dock inferior móvil debe estar visible")
	}
	if !m.dock.btnFormato.Acento || !m.dock.btnInsertar.Acento {
		t.Fatal("los disparadores A y + del dock móvil deben ir teñidos con acento primary-text")
	}
	if m.dock.btnFormato.Size().Height < 44 || m.dock.btnInsertar.Size().Height < 44 || m.cabecera.mas.Size().Height < 44 {
		t.Fatalf("los disparadores móviles deben medir ≥44 dp: fmt=%v ins=%v mas=%v",
			m.dock.btnFormato.Size(), m.dock.btnInsertar.Size(), m.cabecera.mas.Size())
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

	// Abrir «Más opciones» desde la cabecera superior de 52 px.
	test.Tap(m.cabecera.mas)
	if w.Canvas().Overlays().Top() == nil || m.dock.hojaAbierta != "mas" {
		t.Fatalf("pulsar Más en la cabecera móvil debe abrir la hoja «mas», obtuve %q", m.dock.hojaAbierta)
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

func TestCromoMovilSoloDependeDeCorteMDYBotonesPorProducto(t *testing.T) {
	// Sin modo táctil (puntero fino) en <768 px: paridad con las clases `md:hidden` de la web.
	defer ui.TactilDePrueba(false)()
	for _, caso := range []struct {
		nombre                                      string
		tipo                                        Tipo
		deshacer, rehacer, vista, formato, pres, ms bool
	}{
		{"Docus", Documento, true, true, true, false, false, true},
		{"Calcus", Hoja, false, false, false, true, false, true},
		{"Diapos", Presentacion, true, true, false, false, true, true},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			ctx := &Contexto{
				Tipo:      caso.tipo,
				Titulo:    caso.nombre,
				Estado:    Listo,
				Zoom:      100,
				T:         traductorMovilDePrueba(t),
				Lienzo:    &lienzoDePrueba{},
				Presentar: func() {},
			}
			m := NuevoMarco(ctx, Genericas(), func() {})
			w := test.NewTempWindow(t, m)
			w.Resize(fyne.NewSize(390, 800))

			if m.cinta.Visible() || m.carril.Visible() || m.estado.Visible() || !m.dock.Visible() {
				t.Fatalf("%s a 390 px (no táctil): cinta=%v carril=%v estado=%v dock=%v",
					caso.nombre, m.cinta.Visible(), m.carril.Visible(), m.estado.Visible(), m.dock.Visible())
			}
			c := m.cabecera
			if c.Size().Height != AltoCabeceraMovil {
				t.Fatalf("%s: alto cabecera móvil = %g, quiero %g", caso.nombre, c.Size().Height, AltoCabeceraMovil)
			}
			if c.deshacer.Visible() != caso.deshacer || c.rehacer.Visible() != caso.rehacer ||
				c.vistaMovil.Visible() != caso.vista || c.formatoMovil.Visible() != caso.formato ||
				c.presentar.Visible() != caso.pres || c.mas.Visible() != caso.ms {
				t.Fatalf("%s: botones cabecera móvil = undo:%v redo:%v vista:%v fmt:%v pres:%v mas:%v",
					caso.nombre, c.deshacer.Visible(), c.rehacer.Visible(), c.vistaMovil.Visible(),
					c.formatoMovil.Visible(), c.presentar.Visible(), c.mas.Visible())
			}
		})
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

// TestLaFichaElegidaSeLee: `selected` lleva transparencia y debajo está la caja entera del
// borde, así que la ficha elegida salía del color primario con el rótulo encima, ilegible.
func TestLaFichaElegidaSeLee(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, variante := range []string{"claro", "oscuro"} {
		tema.Elegir(variante)
		b := NuevoBotonFichaMovil(iconos.EdNinguno, "Normal", true, func() {})
		cajas := 0
		for _, o := range test.TempWidgetRenderer(t, b).(*fichaMovilRenderer).caja.Objetos() {
			if r, ok := o.(*canvas.Rectangle); ok && r.FillColor != nil {
				cajas++
				if c := color.NRGBAModel.Convert(r.FillColor).(color.NRGBA); c.A != 0xff {
					t.Errorf("en %s la ficha elegida se pinta con %v: deja ver el borde de debajo", variante, c)
				}
			}
		}
		if cajas == 0 {
			t.Fatal("la ficha no pinta ninguna caja")
		}
	}
}

// TestLaAlineacionCabeEnElTelefono: cuatro fichas con rótulo no caben a 390 y se cortaban en
// «Alin…» dos veces; con el icono solo caben, y el lector de pantalla sigue diciendo cuál es.
func TestLaAlineacionCabeEnElTelefono(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	b := NuevoBotonFichaMovil(iconos.EdAlinearIzq, "Alinear a la izquierda", false, func() {})
	b.SoloIcono = true
	r := test.TempWidgetRenderer(t, b).(*fichaMovilRenderer)
	b.Resize(fyne.NewSize(85, 44))
	r.Layout(b.Size())
	if m := b.MinSize(); 4*m.Width+3*tema.Espacio(2) > 390-2*tema.Espacio(4) {
		t.Errorf("cuatro fichas de %g no caben a 390", m.Width)
	}
	if r.texto.Visible() {
		t.Error("el rótulo se sigue pintando y se corta")
	}
	if b.AccessibilityLabel() != "Alinear a la izquierda" {
		t.Errorf("al lector de pantalla le llega %q", b.AccessibilityLabel())
	}
}
