// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// En el teléfono las dos tiras de la cinta se quedan donde estaban al rehacerla, y la pestaña
// que se abre se ve entera con su banda por el principio.
//
// ROJO DEDUCIDO con las dos tiras volviendo al principio a cada cambio: elegir un color de
// «Anotar» escondía los colores, y «Vista», abierta, quedaba fuera de la pantalla.
func TestLaCintaDelTelefonoNoVuelveAlPrincipio(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, w := documentoDeRecorrido(t)
	w.Resize(fyne.NewSize(390, 844))
	fyne.DoAndWait(func() {}) // el ancho nuevo recompone fuera de su pasada
	fyne.DoAndWait(func() {})
	b := p.barra
	b.Elegir(PestAnotar)
	b.tiraBanda.Mostrar(200, b.tiraBanda.Size().Width)
	x := b.tiraBanda.X()
	if x <= 0 {
		t.Fatalf("la banda de «Anotar» cabe en %g: no prueba nada", b.tiraBanda.Size().Width)
	}
	p.Recomponer()
	if !cerca32(b.tiraBanda.X(), x) {
		t.Errorf("al rehacer la cinta, la banda pasa de %g a %g", x, b.tiraBanda.X())
	}
	aLaVista := func(cuando string) {
		t.Helper()
		desde := b.abierta.Position().X - b.tiraPestanas.X()
		if fin := desde + b.abierta.Size().Width; desde < 0 || fin > b.tiraPestanas.Size().Width {
			t.Errorf("%s, «Vista» va de %g a %g en una tira de %g", cuando, desde, fin, b.tiraPestanas.Size().Width)
		}
	}
	b.Elegir(PestVer)
	if b.tiraPestanas.AnchoContenido() <= b.tiraPestanas.Size().Width {
		t.Fatal("las pestañas caben: no prueba nada")
	}
	aLaVista("al abrirla")
	if b.tiraBanda.X() != 0 {
		t.Errorf("la banda de «Vista» empieza en %g", b.tiraBanda.X())
	}
	p.Recomponer()
	aLaVista("al rehacer la cinta")
}

// El aviso largo se reparte en renglones al lado de «Cerrar aviso».
//
// ROJO DEDUCIDO con la acción en su propia línea: con el dedo, unos 50 px más de franja sobre la hoja.
func TestElAvisoComparteLineaConSuCierre(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p := NuevaPantalla(traductorES(t))
	p.ancho, p.Aviso = 393, strings.Repeat("Guardado en Drive ", 4)
	f, ok := p.franjaAviso().(*franja)
	if !ok {
		t.Fatal("el aviso no es una franja")
	}
	lineas, juntas, alto := f.reparto(393)
	if !juntas || len(lineas) < 2 || len(f.acciones) != 1 {
		t.Fatalf("juntas %v, en %d renglones y con %d acciones", juntas, len(lineas), len(f.acciones))
	}
	tope := 393 - 2*franjaPX - franjaHueco - f.acciones[0].MinSize().Width
	for _, l := range lineas {
		if mide := ui.Medir(l, tema.TextoSM, ui.Normal).Width; mide > tope {
			t.Errorf("%q mide %g y junto a la acción caben %g", l, mide, tope)
		}
	}
	if mide := f.MinSize().Height; mide >= alto+franjaHueco+2*franjaPY {
		t.Errorf("la franja mide %g", mide)
	}
	// Sin sitio para 10 rem de texto, o para el nombre de un fichero, la acción baja.
	if _, juntas, _ := f.reparto(200); juntas {
		t.Error("a 200 no caben los dos")
	}
	f.texto = "Guardado como " + strings.Repeat("contrato_", 5) + ".pdf"
	if _, juntas, _ := f.reparto(393); juntas {
		t.Error("el nombre del fichero pisa la acción")
	}
}

// El nombre de un certificado se recorta antes de su aspa.
//
// ROJO DEDUCIDO con el nombre entero: pasaba por debajo de la diana y se salía de la caja.
func TestElNombreDelCertificadoNoPisaSuAspa(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, _, _ := dialogoDePrueba(t, DialogoProteger)
	d := nuevoDialogoProteger(p.dialogo)
	d.anadirDestinatarios([]destinatario{{strings.Repeat("certificado-de-firma-", 5) + ".cer", "a"}}, "")
	if ancho := d.vistaDestinatarios(312).MinSize().Width; ancho > 312 {
		t.Errorf("la lista mide %g y caben 312", ancho)
	}
}
