// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// marcasDe son las marcas de una fila de la lista, con ratón, y su nombre ya colocado.
func marcasDe(t *testing.T, e *Explorador, el Elemento, ancho float32) (*marcasNombre, *canvas.Text) {
	t.Helper()
	a := &filaArrastrable{e: e, el: el}
	a.ExtendBaseWidget(a)
	w := test.NewWindow(a)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ancho, 53))
	e.ponerFila(&a.FilaDrive, el)
	r, ok := test.WidgetRenderer(a).(*filaConMarcas)
	if !ok || r.nombre == nil {
		t.Fatal("la fila de ui ya no pone el nombre donde se busca: se quedaría sin marcas")
	}
	return r.marcas, r.nombre
}

// TestLaEstrellaMarcadaVaRellena: un favorito lleva detrás del nombre la estrella RELLENA
// (`Glyph name="star" filled` de `FileRow`), y lo que no lo es, ninguna. Con el mismo dibujo
// en los dos estados, solo se distinguían por el color del filete. La pareja web es
// `estrella-rellena.test.tsx`.
//
// VISTO EN ROJO (27-12-2026) con `Ver(true)` en `marcasNombre.poner`.
func TestLaEstrellaMarcadaVaRellena(t *testing.T) {
	for _, s := range []Seccion{MiUnidad, Recientes, Favoritos} {
		e := NuevoExplorador(traductor(t))
		e.Plana, e.Ventana, e.Favoritos = s, 1280, map[string]bool{"fav": true}
		for id, quiero := range map[string]bool{"fav": true, "otro": false} {
			m, nombre := marcasDe(t, e, Elemento{ID: id, Nombre: id + ".md"}, 1000)
			o := m.estrella.Objeto()
			if o.Visible() != quiero {
				t.Errorf("sección %d, %q: estrella %v y tiene que ir %v", s, id, o.Visible(), quiero)
			}
			if fin := nombre.Position().X + nombre.MinSize().Width; quiero && (o.Position().X < fin || o.Position().X > fin+2*huecoMarca) {
				t.Errorf("la estrella va en %v y el nombre acaba en %v", o.Position().X, fin)
			}
		}
	}
}

// TestLaEtiquetaVaDetrasDelNombre: la de sensibilidad se lee en la lista sin abrir ningún
// menú; un nombre largo se recorta y le deja sitio, y en el teléfono no va (`sm:inline-block`).
//
// VISTO EN ROJO (27-12-2026) sin restar lo que ocupan en `marcasNombre.colocar`.
func TestLaEtiquetaVaDetrasDelNombre(t *testing.T) {
	e := NuevoExplorador(traductor(t))
	e.Ventana, e.Favoritos = 1280, map[string]bool{"f1": true}
	el := Elemento{ID: "f1", Nombre: "Informe de resultados del tercer trimestre con todos sus anexos y tablas.pdf", Etiqueta: &api.DriveLabel{Name: "Confidencial"}}
	const ancho = 700
	m, _ := marcasDe(t, e, el, ancho)
	if !m.chip.Visible() || m.texto.Text != "Confidencial" {
		t.Fatalf("la etiqueta no sale: visible %v, %q", m.chip.Visible(), m.texto.Text)
	}
	tope := ancho - ui.MargenFila - ui.LadoMasFila - ui.HuecoFila - ui.ColFecha - ui.HuecoFila - ui.ColTamano - ui.HuecoFila
	if fin := m.chip.Position().X + m.chip.Size().Width; fin > tope+0.5 {
		t.Errorf("la etiqueta acaba en %v y la columna del tamaño empieza en %v", fin, tope)
	}
	e.Ventana = 400
	if m, _ := marcasDe(t, e, el, 400); m.chip.Visible() {
		t.Error("en el teléfono sale la etiqueta")
	}
}
