// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// lectorEnVentana abre el primer hilo del servicio de ejemplo en una ventana de ese
// ancho y devuelve el renderer del lector ya colocado.
func lectorEnVentana(t *testing.T, ancho float32) (*Lector, *lectorRenderer) {
	t.Helper()
	b, w, _ := buzonConVentana(t, servicioDeEjemplo(), fyne.NewSize(ancho, 800))
	b.Abrir(b.P.Bandeja.Conversaciones[0])
	b.P.Refrescar()
	w.Canvas().Capture()
	l := b.P.Lector
	return l, test.WidgetRenderer(l).(*lectorRenderer)
}

// TestElLectorCambiaDeBarraConLaVentana: al ensanchar la ventana (o girar el teléfono) con un
// correo abierto y la lista sin poder cargar, la barra de arriba no salía y se quedaba la de
// abajo, y al revés: quien cambia el tamaño recoloca, y la barra solo se elegía al repintar.
func TestElLectorCambiaDeBarraConLaVentana(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioDeEjemplo(), fyne.NewSize(390, 800))
	b.Abrir(b.P.Bandeja.Conversaciones[0])
	b.P.Refrescar()
	r := test.WidgetRenderer(b.P.Lector).(*lectorRenderer)
	b.P.Bandeja.Estado = Error
	for _, ancho := range []float32{390, 1280, 700, 1024, 390} {
		w.Resize(fyne.NewSize(ancho, 800))
		arriba, abajo := r.barra.Visible(), r.dock != nil && r.dock.Visible()
		if quiero := ancho >= ui.Estrecho; arriba != quiero || abajo == quiero {
			t.Errorf("a %v: barra de arriba %v, muelle de abajo %v", ancho, arriba, abajo)
		}
	}
}

// TestElLectorDelTelefonoLlevaElCanalonDeLaLista: `px-4 py-3 sm:px-6 sm:py-4` en la
// cabecera y `px-4 sm:px-6` en el hilo. Por debajo de `sm:` (640) el asunto, la barra y
// las tarjetas empiezan a 16 del borde, como la lista; desde ahí, a 24 como estaban.
//
// VISTO EN ROJO con MargenDelLector devolviendo siempre los 24: el asunto y la barra
// empezaban en x = 24 en un teléfono de 390.
func TestElLectorDelTelefonoLlevaElCanalonDeLaLista(t *testing.T) {
	for _, c := range []struct{ ancho, margen, relleno float32 }{
		{390, 16, 12}, {360, 16, 12}, {700, 24, 16}, {1280, 24, 16},
	} {
		_, r := lectorEnVentana(t, c.ancho)
		if len(r.titulo) == 0 {
			t.Fatalf("a %v el lector no tiene asunto", c.ancho)
		}
		if x := r.titulo[0].Position().X; x != c.margen {
			t.Errorf("a %v el asunto empieza en x = %v y su canalón son %v", c.ancho, x, c.margen)
		}
		// La caja de la letra es más alta que su línea (`leading-[1.25]`): se mira el centro.
		medio := r.titulo[0].Position().Y + r.titulo[0].MinSize().Height/2
		if quiero := c.relleno + letraAsunto(c.ancho).Linea/2; medio < quiero-1.5 || medio > quiero+1.5 {
			t.Errorf("a %v el asunto va centrado en y = %v y con su `py` de %v son %v", c.ancho, medio, c.relleno, quiero)
		}
		if c.ancho >= ui.Estrecho {
			if !r.barra.Visible() {
				t.Errorf("a %v la barra superior debería verse", c.ancho)
			}
			if x := r.barra.Position().X; x != c.margen {
				t.Errorf("a %v la barra empieza en x = %v y su canalón son %v", c.ancho, x, c.margen)
			}
			if fin := r.barra.Position().X + r.barra.Size().Width; fin > r.x.Size().Width-c.margen+0.01 {
				t.Errorf("a %v la barra acaba en x = %v, fuera del canalón de %v", c.ancho, fin, c.margen)
			}
		} else {
			if r.barra.Visible() {
				t.Errorf("a %v la barra superior debe ocultarse (`max-md:hidden`)", c.ancho)
			}
			if r.dock == nil || !r.dock.Visible() {
				t.Errorf("a %v debe verse el muelle inferior de pulgar (`md:hidden`)", c.ancho)
			}
		}
	}
	// El hilo: de borde a borde (`px-0 py-3`) en móvil (<640); lo demás, como estaba.
	for ventana, quiero := range map[float32]float32{390: 0, 639: 0, 640: 24, 1279: 24, 1280: 32, 1536: 32} {
		if got := margenHilo(ventana); got != quiero {
			t.Errorf("margenHilo(%v) = %v y son %v", ventana, got, quiero)
		}
	}
	if cuerpoHilo(390) != 12 || cuerpoHilo(1280) != CuerpoLector {
		t.Errorf("el `py` del hilo es %v en el teléfono y %v en escritorio", cuerpoHilo(390), cuerpoHilo(1280))
	}
}

// TestLaCuentaDeMensajesBajaBajoElAsuntoEnElTelefono: en el teléfono la cuenta va en su
// renglón, bajo el asunto y en su columna, y el asunto se queda con todo el ancho que
// dejan las flechas; desde `sm:` va a su lado, apoyada en su línea base, como estaba.
//
// VISTO EN ROJO con cuentaDebajo a false: en un teléfono de 390 la cuenta iba a la
// derecha del asunto, quitándole un tercio del ancho.
func TestLaCuentaDeMensajesBajaBajoElAsuntoEnElTelefono(t *testing.T) {
	_, r := lectorEnVentana(t, 390)
	if !r.cuenta.Visible() {
		t.Fatal("el hilo de ejemplo tiene varios mensajes y no enseña la cuenta")
	}
	margen := MargenDelLector(390)
	ultima := r.titulo[len(r.titulo)-1]
	if x := r.cuenta.Position().X; x != margen {
		t.Errorf("en el teléfono la cuenta empieza en x = %v y va en la columna del asunto (%v)", x, margen)
	}
	if y, fin := r.cuenta.Position().Y, ultima.Position().Y+letraAsunto(390).Linea; y < fin {
		t.Errorf("en el teléfono la cuenta va en y = %v, encima del asunto (que acaba en %v)", y, fin)
	}
	if r.barra.Visible() {
		t.Error("en el teléfono la barra superior tiene que estar oculta (`max-md:hidden`)")
	}
	if fin := r.cuenta.Position().Y + tema.TextoXS.Linea; r.banda.Size().Height < fin+RellenoDelLector(390) {
		t.Errorf("la banda acaba en %v y la cuenta en %v: falta el relleno inferior", r.banda.Size().Height, fin)
	}
	// El asunto dispone de todo menos las flechas.
	cabe := r.x.Size().Width - 2*margen - r.nav.MinSize().Width - HuecoAcciones
	if got := len(r.lineasAsunto(r.x.Size().Width)); got != len(repartirPre(r.x.asunto(), letraAsunto(390), ui.PesoTitulo(3), cabe)) {
		t.Errorf("el asunto se reparte en %d líneas y con %v de ancho son otras", got, cabe)
	}

	_, r = lectorEnVentana(t, 1280)
	if y, base := r.cuenta.Position().Y, r.titulo[0].Position().Y; y > base+letraAsunto(1280).Linea {
		t.Errorf("en escritorio la cuenta va en y = %v, bajo el asunto (y = %v), y va a su lado", y, base)
	}
	if r.cuenta.Position().X <= r.titulo[0].Position().X {
		t.Error("en escritorio la cuenta va a la derecha del asunto")
	}
}

// TestGuardarEnDriveBajaDeRenglonSiNoCabe: `flex-wrap` en un adjunto. Los botones van al
// lado del enlace mientras a este le queden sus 12 rem (`basis-48`); si no, bajan de
// renglón, el enlace se queda con el ancho y la tarjeta crece lo que ocupan.
//
// VISTO EN ROJO con repartoAdjunto dejando siempre el botón al lado: en un teléfono de
// 360 «presupuesto.pdf» se quedaba en «presup…».
func TestGuardarEnDriveBajaDeRenglonSiNoCabe(t *testing.T) {
	if enlace, baja := repartoAdjunto(120, baseEnlace+huecoAdjuntos+120); baja || enlace != baseEnlace {
		t.Errorf("con sitio el botón va al lado y el enlace se queda con el resto: %v, baja=%v", enlace, baja)
	}
	if enlace, baja := repartoAdjunto(120, baseEnlace+100); !baja || enlace != baseEnlace+100 {
		t.Errorf("sin sitio el botón baja y el enlace se queda con el ancho: %v, baja=%v", enlace, baja)
	}

	for _, c := range []struct {
		ancho float32
		baja  bool
	}{{360, true}, {1900, false}} {
		s := servicioConTodas()
		s.paginas[""][0].HasAttachment = true
		s.crudo["m1"] = conAdjuntos
		b := buzonConAvisos(t, s)
		b.ConDrive(&driveFalso{})
		w := test.NewWindow(b.P.Objeto())
		w.SetPadded(false)
		w.Resize(fyne.NewSize(c.ancho, 740))
		b.Arrancar(context.Background())
		b.Abrir(b.P.Bandeja.Conversaciones[0])
		b.P.Refrescar()
		w.Canvas().Capture()

		lr := test.WidgetRenderer(b.P.Lector).(*lectorRenderer)
		var tarjeta *TarjetaMensaje
		for _, o := range lr.pila.Objects {
			if tj, es := o.(*TarjetaMensaje); es && tj.Expandida {
				tarjeta = tj
			}
		}
		if tarjeta == nil {
			t.Fatalf("a %v no hay tarjeta desplegada", c.ancho)
		}
		tr := test.WidgetRenderer(tarjeta).(*tarjetaRenderer)
		if len(tr.filasAdj) != 1 || len(tr.filasAdj[0].acciones) != 2 {
			t.Fatalf("a %v la tarjeta no tiene su adjunto con «Ver» y «Guardar en Drive»", c.ancho)
		}
		f := tr.filasAdj[0]
		drive := f.acciones[1]
		if pintado := test.WidgetRenderer(f.enlace).(*enlaceAdjuntoRenderer).nombre.Text; pintado != f.enlace.nombre {
			t.Errorf("a %v el nombre sale %q, y es %q", c.ancho, pintado, f.enlace.nombre)
		}
		debajo := drive.Position().Y >= f.enlace.Position().Y+f.enlace.Size().Height
		if debajo != c.baja {
			t.Errorf("a %v «Guardar en Drive» va debajo=%v y tocaba %v", c.ancho, debajo, c.baja)
		}
		if fin, tope := drive.Position().X+drive.Size().Width, tarjeta.Size().Width; fin > tope {
			t.Errorf("a %v «Guardar en Drive» acaba en x = %v y la tarjeta mide %v", c.ancho, fin, tope)
		}
		// Nada de dentro se sale de la tarjeta: el pie acaba antes de su relleno de abajo.
		if fin, tope := tr.pie.Position().Y+tr.pie.Size().Height, tarjeta.Size().Height-RellenoCuerpoAbajo+0.01; fin > tope {
			t.Errorf("a %v el pie acaba en y = %v y la tarjeta deja hasta %v", c.ancho, fin, tope)
		}
		w.Close()
	}
}
