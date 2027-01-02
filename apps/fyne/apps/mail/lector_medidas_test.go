// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Las medidas del lector son las clases de MessageReader.tsx, que van al lado de cada una.

// «Responder» es el único botón con caja y ninguno es primario: ese es el «Enviar» de la
// respuesta rápida.
//
// VISTO EN ROJO: «Responder» iba macizo y los otros dos, con borde.
func TestLosBotonesDelLectorNoCompitenConEnviar(t *testing.T) {
	_, r := lectorEnVentana(t, 1280)
	variantes := make([]ui.Variante, 0, 3)
	for _, o := range r.barra.Objects[:3] {
		variantes = append(variantes, o.(*ui.Boton).Variante)
	}
	if !slices.Equal(variantes, []ui.Variante{ui.Secundario, ui.Fantasma, ui.Fantasma}) {
		t.Errorf("Responder, Responder a todos y Reenviar van con %v", variantes)
	}
	if h := r.barra.Layout.(ui.Flujo).Hueco; h != 6 { // `gap-1.5`
		t.Errorf("van a %v", h)
	}
	if y := r.barra.Position().Y; y != 16+32+12 { // `sm:py-4`, las flechas `h-8` y `mt-3`
		t.Errorf("la fila de botones empieza en y = %v", y)
	}
	if r.cuenta.Texto != "· "+r.x.T.T("reader.messageCount", map[string]any{"count": len(r.x.Conversacion.Mensajes)}) {
		t.Errorf("la cuenta dice %q", r.cuenta.Texto)
	}
}

// Dos mensajes del hilo van a `sm:gap-2` más el conector (`h-3 w-0.5 ms-8 bg-border-subtle`);
// en el teléfono, pegados.
//
// VISTO EN ROJO: iban a 12 y sin nada entre ellos.
func TestElConectorEntreMensajes(t *testing.T) {
	for ventana, quiero := range map[float32]float32{1280: 8 + 12, 390: 0} {
		_, r := lectorEnVentana(t, ventana)
		n := 0
		for i, o := range r.pila.Objects {
			raya, es := o.(*canvas.Rectangle)
			if !es {
				continue
			}
			n++
			antes, despues := r.pila.Objects[i-1], r.pila.Objects[i+1]
			if hueco := despues.Position().Y - antes.Position().Y - antes.Size().Height; hueco != quiero {
				t.Errorf("a %v hay %v entre dos mensajes", ventana, hueco)
			}
			if ventana < ui.CorteSM {
				continue
			}
			if x := raya.Position().X - despues.Position().X; x != 32 || raya.Size() != fyne.NewSize(2, 12) {
				t.Errorf("la raya va en x = %v y mide %v", x, raya.Size())
			}
		}
		if n == 0 {
			t.Fatalf("a %v no hay ninguno en %d objetos", ventana, len(r.pila.Objects))
		}
	}
}

func tarjetaSuelta(t *testing.T, x api.MailMessage, expandida bool, ancho float32) (*TarjetaMensaje, *tarjetaRenderer) {
	t.Helper()
	b, _ := buzonDePrueba(t, servicioDeEjemplo())
	m := MensajeDe(x)
	m.Autenticacion = Autenticacion{SPF: "pass", DKIM: "pass", DMARC: "pass"}
	tj := nuevaTarjetaMensaje(b.P.Lector, m, expandida)
	w := test.NewTempWindow(t, tj)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ancho, 600))
	return tj, test.WidgetRenderer(tj).(*tarjetaRenderer)
}

// La cabecera de una tarjeta: el nombre en `text-[15px] font-medium`, y la dirección y los
// destinatarios en `text-xs text-subtle`.
//
// VISTO EN ROJO: iban a 16 regular y a 13, y la dirección en `text-muted`.
func TestLaLetraDeLaTarjeta(t *testing.T) {
	x := api.MailMessage{ID: "m1", From: "ana@ejemplo.eu", To: []string{"yo@ejemplo.eu"}, Keywords: []string{api.MailFlagSeen}}
	tj, r := tarjetaSuelta(t, x, true, 800)
	if r.nombre.TextSize != 15 || r.nombre.FontSource != ui.Medio.Cara() {
		t.Errorf("el nombre va a %v", r.nombre.TextSize)
	}
	sub := tema.Color("text-subtle", tema.Claro)
	for i, l := range r.sub {
		if l.TextSize != 12 || l.Color != sub {
			t.Errorf("la línea %d va a %v de %v", i, l.TextSize, l.Color)
		}
	}
	if r.fecha.TextSize != 13 {
		t.Errorf("la fecha va a %v", r.fecha.TextSize)
	}
	// `pt-4`, el avatar o el texto, y una línea `leading-5` por lista.
	if h := tj.altoCabecera(); h != 16+22.5+2+16+20 {
		t.Errorf("la cabecera mide %v", h)
	}
	if _, movil := tarjetaSuelta(t, x, true, 390); movil.fecha.TextSize != 12 {
		t.Errorf("la fecha del teléfono va a %v (`text-xs sm:text-sm`)", movil.fecha.TextSize)
	}
}

// Plegada: `py-3` y, si trae adjuntos, su clip junto a la fecha.
//
// VISTO EN ROJO: no se sabía cuál de los mensajes de un hilo traía el fichero sin abrirlos.
func TestLaPlegadaDiceQueTraeAdjuntos(t *testing.T) {
	for con, trae := range map[bool]bool{true: true, false: false} {
		tj, r := tarjetaSuelta(t, api.MailMessage{ID: "m1", From: "ana@ejemplo.eu", Preview: "Hola", HasAttachment: trae}, false, 800)
		if r.clip.Objeto().Visible() != con {
			t.Errorf("con adjuntos %v, el clip se ve %v", trae, !con)
		}
		if h := tj.altoCabecera(); h != 12+22.5+18+12 {
			t.Errorf("plegada mide %v", h)
		}
	}
	if _, r := tarjetaSuelta(t, api.MailMessage{ID: "m1", From: "ana@ejemplo.eu", HasAttachment: true}, true, 800); r.clip.Objeto().Visible() {
		t.Error("desplegada, los adjuntos ya están abajo")
	}
}

// El detalle de «Verificado» es una línea discreta (`text-xs text-subtle`) y va antes de «Ver
// como texto sin formato»; el pie lleva su filete (`border-t`) encima.
//
// VISTO EN ROJO: era un botón de 13 en semi negrita, detrás del conmutador, y el pie iba suelto.
func TestVerificadoEsDiscretoYElPieLlevaFilete(t *testing.T) {
	b, _ := buzonDePrueba(t, servicioDeEjemplo())
	b.ConFormato()
	b.P.Lector.Cuerpo = func(string) (Cuerpo, bool) {
		return Cuerpo{Texto: "Hola", TextoPropio: true, HTML: "<p>Hola</p>", ConFormato: true}, true
	}
	m := MensajeDe(api.MailMessage{ID: "m1", From: "ana@ejemplo.eu"})
	m.Autenticacion = Autenticacion{SPF: "pass", DKIM: "pass", DMARC: "pass"}
	tj := nuevaTarjetaMensaje(b.P.Lector, m, true)
	w := test.NewTempWindow(t, tj)
	w.Resize(fyne.NewSize(800, 600))
	r := test.WidgetRenderer(tj).(*tarjetaRenderer)
	linea, es := tj.avisos.bloques[0].objeto.(*enlaceSuave)
	if !es || linea.texto != b.P.T.T("reader.senderVerified", nil) {
		t.Fatalf("el primer aviso es %T", tj.avisos.bloques[0].objeto)
	}
	if !r.botonPlano.Visible() || linea.Position().Y+linea.Size().Height > r.botonPlano.Position().Y {
		t.Errorf("«Verificado» va en y = %v y el conmutador en %v", linea.Position().Y, r.botonPlano.Position().Y)
	}
	if !r.filetePie.Visible() || r.pie.Position().Y-r.filetePie.Position().Y != tema.Borde+12 { // `pt-3`
		t.Errorf("el filete (se ve %v) va en y = %v y el pie en %v", r.filetePie.Visible(), r.filetePie.Position().Y, r.pie.Position().Y)
	}
}

// Con «Posponer» en el muelle o si toca «Responder a todos», en un teléfono el botón principal
// se queda en su icono (`max-[26rem]:sr-only`), aunque el rótulo quepa.
//
// VISTO EN ROJO: a 390 llevaba el rótulo.
func TestElPrincipalDelMuelleSoloConIcono(t *testing.T) {
	for _, c := range []struct {
		ancho float32
		mudo  bool
		texto string
	}{{366, true, ""}, {366, false, "Responder"}, {500, true, "Responder"}} {
		x := ui.NuevoBoton("Responder", nil).Con(ui.Primario, ui.TallaMD)
		x.Rotulo = "Responder"
		filaDock{hueco: 4, derecha: 0, mudo: c.mudo}.Layout([]fyne.CanvasObject{x}, fyne.NewSize(c.ancho, 44))
		if x.Texto != c.texto {
			t.Errorf("a %v, mudo=%v: %q", c.ancho, c.mudo, x.Texto)
		}
	}
}
