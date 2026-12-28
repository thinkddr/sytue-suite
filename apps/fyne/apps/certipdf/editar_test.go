// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// analisisDePrueba es el que el arnés de la web devuelve a `op: analizar-edicion`.
func analisisDePrueba() *AnalisisEdicion {
	return &AnalisisEdicion{
		Imagenes: 2,
		Capas:    []CapaDocumento{{ID: 1, Nombre: "Marca de agua", Visible: true}, {ID: 2}},
		Avisos:   []string{"avisoSinTexto", "avisoSubconjunto", "avisoImagenSinPintar", "avisoSinReflujo"},
	}
}

// panelEditarCon monta Editar a 1280×800 con ese análisis ya recibido.
func panelEditarCon(t *testing.T, a *AnalisisEdicion) (*panelEditar, fyne.Window) {
	t.Helper()
	p, w := pantallaConPanel(t, PanelEditar)
	e := p.panel.editarP
	if e == nil {
		t.Fatal("el panel de editar no se ha montado")
	}
	e.cargando, e.analisis = false, a
	e.rehacer()
	w.Resize(fyne.NewSize(1280, 801))
	w.Resize(fyne.NewSize(1280, 800))
	return e, w
}

// El panel dice lo que hay que saber de la página y lleva a las tres herramientas con las que se
// cambia en su sitio. Los avisos de cambiar el texto renglón a renglón ya no cuentan. Las casillas
// son las UA13 de Chromium, y el botón de su menú da el alto de la fila.
func TestElPanelDeEditarLlevaALaPagina(t *testing.T) {
	e, w := panelEditarCon(t, analisisDePrueba())
	defer w.Close()
	var avisos, textos []*ui.Parrafo
	var casillas []*casillaNativa
	todos(e.l.raiz, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Parrafo:
			if x.Tinta == tema.Color("warning-text", tema.Claro) {
				avisos = append(avisos, x)
			} else {
				textos = append(textos, x)
			}
		case *casillaNativa:
			casillas = append(casillas, x)
		}
	})
	if len(avisos) != 2 || avisos[0].Texto != e.t("pdf.edit.warn.noText") || avisos[1].Texto != e.t("pdf.edit.warn.imageFormat") {
		t.Errorf("hay %d avisos", len(avisos))
	}
	// La primera es la de las capas.
	if len(textos) != 4 || textos[0].Texto != e.t("pdf.layer.flattenHint") {
		t.Fatalf("hay %d filas", len(textos))
	}
	textos = textos[1:]
	if textos[0].Texto != e.t("pdf.block.hint") || textos[1].Texto != "Imágenes de esta página: 2" || textos[2].Texto != e.t("pdf.objects.hint") {
		t.Fatalf("hay %d filas", len(textos))
	}
	if len(casillas) != 2 {
		t.Fatalf("hay %d capas", len(casillas))
	}
	cerca(t, "de una capa a otra", absoluta(casillas[1]).Y-absoluta(casillas[0]).Y, 24)
	for i, nombre := range []string{"Editar texto", "Editar imágenes", "Editar objetos"} {
		b := accionDe(t, e.l.raiz, nombre)
		cerca(t, nombre+", el alto", b.Size().Height, 26)
		// Centrado en su fila.
		cerca(t, nombre+", el centro", absoluta(b).Y+13, absoluta(textos[i]).Y+textos[i].Size().Height/2)
	}
	accionDe(t, e.l.raiz, "Editar texto").AlPulsar()
	if p := e.l.pant; p.barra.Herramienta != EditarTexto || p.PanelAbierto {
		t.Error("no coge la herramienta")
	}
}

// TestLaLeyendaSeSientaSobreElBorde: el borde del `<fieldset>` va a media línea de la
// leyenda menos medio hairline: (16 - 1) / 2 = 7,5. El hueco empieza después del borde
// y p-2, en9. Paneles.tsx real en Chromium con Figtree y rem16 mide38,78125 px
// para la leyenda Capas, incluidos sus8 de px-1. No se mide contra ui.Medir.
func TestLaLeyendaSeSientaSobreElBorde(t *testing.T) {
	f := nuevaLeyenda("Capas", container.New(ui.Fila{}), 237)
	w := ventanaSinRelleno(f)
	defer w.Close()
	w.Resize(fyne.NewSize(237, 60))
	dentro := f.(*fyne.Container).Objects[0].(*fyne.Container)
	cerca(t, "el borde de arriba", dentro.Objects[0].Position().Y, 7.5)
	hueco := dentro.Objects[2]
	cerca(t, "el hueco empieza", hueco.Position().X, 9)
	casiTexto(t, "el hueco mide", hueco.Size().Width, 38.312)
}

// TestEditarVuelveAMirarAlCambiarDePagina: lo editable es de UNA página; pasar a otra
// con el panel abierto vuelve a preguntar por ella.
func TestEditarVuelveAMirarAlCambiarDePagina(t *testing.T) {
	e, w := panelEditarCon(t, analisisDePrueba())
	defer w.Close()
	e.l.PaginaActual = 2
	e.l.RefrescarActual()
	if e.pagina != 2 || e.analisis != nil {
		t.Errorf("tras pasar a la 2 el análisis es de la %d (%v)", e.pagina, e.analisis != nil)
	}
}

// TestSinImagenesNoEsUnaEscaneada: una página sin texto y sin imágenes está en blanco o es un
// dibujo, y no se dice que está escaneada.
func TestSinImagenesNoEsUnaEscaneada(t *testing.T) {
	for imagenes, clave := range map[int]string{0: "pdf.edit.noText", 1: "pdf.edit.warn.noText"} {
		e, w := panelEditarCon(t, &AnalisisEdicion{Imagenes: imagenes, Avisos: []string{"avisoSinTexto"}})
		var avisos []string
		todos(e.l.raiz, func(o fyne.CanvasObject) {
			if x, ok := o.(*ui.Parrafo); ok && x.Tinta == tema.Color("warning-text", tema.Claro) {
				avisos = append(avisos, x.Texto)
			}
		})
		if len(avisos) != 1 || avisos[0] != e.t(clave) {
			t.Errorf("con %d imágenes se avisa %q", imagenes, avisos)
		}
		w.Close()
	}
}
