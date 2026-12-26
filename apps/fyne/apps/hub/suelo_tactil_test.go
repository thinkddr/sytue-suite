// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLosAccesosDelTelefonoLlenanSusLineas: por debajo de `sm`, la principal va a todo el
// ancho y las demás por parejas que llenan la línea, y las apps quedan a los 32 que separan
// las demás secciones.
//
// ROJO DEDUCIDO con las píldoras a su ancho natural: «Más» sola en la tercera línea y
// «Aplicaciones» a 12 de ella.
func TestLosAccesosDelTelefonoLlenanSusLineas(t *testing.T) {
	enMarco(t)
	t.Cleanup(ui.TactilDePrueba(true))
	for _, ancho := range []float32{393, 360} {
		l := lanzadorDePrueba(t)
		l.T = castellano(t)
		_, r := pinta(t, l, ancho)
		_, pagina := CajaContenido(ancho)
		if quiero := 3*ui.SueloTactilBarra + 2*HuecoPildoras; !cerca(r.altoPildoras, quiero) {
			t.Errorf("a %v los accesos ocupan %v y son tres líneas, %v", ancho, r.altoPildoras, quiero)
		}
		fin := map[float32]float32{}
		for _, p := range r.pildoras {
			fin[p.Position().Y] = max(fin[p.Position().Y], p.Position().X+p.Size().Width)
			if p.Size().Width < p.MinSize().Width-0.01 {
				t.Errorf("a %v una píldora mide %v y su rótulo pide %v", ancho, p.Size().Width, p.MinSize().Width)
			}
		}
		for y, x := range fin {
			if !cerca(x, pagina) {
				t.Errorf("a %v la línea de y=%v acaba en %v y la página en %v", ancho, y, x, pagina)
			}
		}
		abajo := r.tiraPildoras.Position().Y + r.altoPildoras
		if got := r.teselas[0].Position().Y - r.altoRotuloApps(pagina) - MargenRotulo - abajo; !cerca(got, MargenSeccion) {
			t.Errorf("a %v «Aplicaciones» queda a %v de los accesos y son %v", ancho, got, MargenSeccion)
		}
	}
}

// TestLosEnlacesDeLasTarjetasLleganA44 sin que la cabecera pase de su `min-h-12`; si el
// enlace baja a su línea, que recorta, los 44 son de ella. Y el pie del correo y el «…» de
// «Reciente», cuyo glifo se queda a 12 del borde como con el ratón.
//
// ROJO DEDUCIDO con el enlace suelto en la cabecera (26), el pie de 37 y el «…» a 8 del borde.
func TestLosEnlacesDeLasTarjetasLleganA44(t *testing.T) {
	enMarco(t)
	t.Cleanup(ui.TactilDePrueba(true))
	var r *lanzadorRenderer
	for _, ancho := range []float32{360, 393} {
		l := lanzadorDePrueba(t)
		l.T = castellano(t)
		_, r = pinta(t, l, ancho)
		for _, tj := range []*tarjeta{r.hoy, r.recientes} {
			sitio := tj.cabecera.Acciones[0].(*fyne.Container)
			if got := sitio.Objects[0].Size().Height; got != ui.SueloTactilBarra {
				t.Errorf("a %v el enlace de %q mide %v de alto", ancho, tj.cabecera.Titulo, got)
			}
			if tj.accion.enSuLinea {
				if got := sitio.Size().Height; got != ui.SueloTactilBarra {
					t.Errorf("a %v el de %q va en su línea con %v de sitio y se recorta", ancho, tj.cabecera.Titulo, got)
				}
			} else if got := tj.altoCabecera(); got != ui.MinCabeceraApp {
				t.Errorf("a %v la cabecera de %q mide %v y no crece con el dedo", ancho, tj.cabecera.Titulo, got)
			}
		}
	}
	if got := MedidaCorreo(); got != ui.SueloTactilBarra {
		t.Errorf("el pie del correo mide %v de alto", got)
	}
	fila := r.conMenu[0].(*fyne.Container)
	if fin := fila.Objects[1].Position().X + fila.Objects[1].Size().Width; !cerca(fin, fila.Size().Width) {
		t.Errorf("el «…» acaba en %v y la fila mide %v", fin, fila.Size().Width)
	}
}

// TestLosFiltrosYElBuscadorLleganA44: las píldoras de «Actividad» y de la bandeja, el campo
// de la búsqueda con su botón, y los enlaces y desplegables sueltos.
//
// ROJO DEDUCIDO con las medidas de la web de escritorio: 32, 40, 26 y 34.
func TestLosFiltrosYElBuscadorLleganA44(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	b := NuevoBuscar(castellano(t))
	b.Termino, b.App, b.Apps = "acta", "mail", AppsBuscables
	b.Resize(fyne.NewSize(360, 800))
	r := test.WidgetRenderer(b).(*buscarRenderer)
	r.Layout(fyne.NewSize(360, 800))
	for que, got := range map[string]float32{
		"la píldora de filtro":  MedidaPildora("Todo").Height,
		"el campo":              r.campo.Size().Height,
		"«Buscar»":              r.boton.Size().Height,
		"«Quitar los filtros»":  r.quitar.Size().Height,
		"la franja del detalle": altoResumen(),
	} {
		if got != ui.SueloTactilBarra {
			t.Errorf("%s mide %v de alto", que, got)
		}
	}
	if fin := r.boton.Position().X + r.boton.Size().Width; fin > 360-MargenX+0.01 {
		t.Errorf("«Buscar» acaba en %v, fuera de la página", fin)
	}
}

// TestLaHuellaDeUnaDescargaVaEnSuLineaEnElTelefono: junto al botón dejaba el nombre del
// instalador en tres letras; en la web es `basis-full`.
//
// ROJO DEDUCIDO con la huella entre el nombre y el botón: a 360 queda «Sy…».
func TestLaHuellaDeUnaDescargaVaEnSuLineaEnElTelefono(t *testing.T) {
	d := NuevasDescargas(castellano(t))
	d.Estado, d.Catalogo, d.Suya = Listo, catalogoDeEjemplo, ""
	d.AlCopiarHuella = func(api.Instalador) {}
	r := test.WidgetRenderer(d).(*descargasRenderer)
	r.Layout(fyne.NewSize(360, r.alto(360)))
	if len(r.filas) == 0 {
		t.Fatal("el catálogo de ejemplo no deja ninguna fila en la lista")
	}
	for _, f := range r.filas {
		if f.huella.Position().Y < f.meta.Position().Y+tema.TextoXS.Linea {
			t.Errorf("%q: la huella está en %v, a la altura del nombre", f.completo, f.huella.Position())
		}
		if fin := f.enlace.Position().X + f.enlace.Size().Width; fin > 360 {
			t.Errorf("%q: «Descargar» acaba en %v", f.completo, fin)
		}
	}
}
