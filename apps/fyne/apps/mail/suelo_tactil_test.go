// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLasPiezasDeLaListaLleganA44ConElDedo: los chips de categoría, la casilla de la
// barra de selección, el enlace al original y la estrella de la fila, que crece hacia
// fuera sin mover su glifo.
//
// ROJO DEDUCIDO con el chip y el enlace a su alto a pelo (36), la casilla de 24×44 y la
// estrella de 34.
func TestLasPiezasDeLaListaLleganA44ConElDedo(t *testing.T) {
	test.NewTempApp(t)
	estrella := func() (centro fyne.Position, lado fyne.Size) {
		f := NuevaFilaConversacion()
		f.Movil, f.T = true, traductor(t)
		f.Acciones = &Acciones{Destacar: func(Conversacion) {}}
		f.Poner(Conversacion{HiloID: "h", Total: 1}, "Ana", "Acta", "9:30")
		r := test.WidgetRenderer(f).(*filaRenderer)
		f.Resize(fyne.NewSize(360, 84))
		p, s := r.btnEstrella.Position(), r.btnEstrella.Size()
		return p.AddXY(s.Width/2, s.Height/2), s
	}
	antes, _ := estrella()

	t.Cleanup(ui.TactilDePrueba(true))
	cuadrado := fyne.NewSquareSize(ui.SueloTactilBarra)
	if got := nuevoChipCategoriaIcono("Social", iconos.Usuarios, nil).MinSize().Height; got != ui.SueloTactilBarra {
		t.Errorf("el chip de categoría mide %v de alto", got)
	}
	if got := MedidaEnlaceOriginal("Original").Height; got != ui.SueloTactilBarra {
		t.Errorf("«Original» mide %v de alto", got)
	}
	if got := nuevaCasillaSeleccion("Todas", nil).MinSize(); got != cuadrado {
		t.Errorf("la casilla de la barra de selección mide %v", got)
	}
	if centro, lado := estrella(); lado != cuadrado || centro.Subtract(antes).X > 0.01 || centro.Subtract(antes).Y > 0.01 ||
		antes.Subtract(centro).X > 0.01 || antes.Subtract(centro).Y > 0.01 {
		t.Errorf("la estrella mide %v y va centrada en %v; con el ratón, en %v", lado, centro, antes)
	}
}

// TestElChipElegidoSeVeEnteroEnElTelefono: el filtro en vigor no se queda detrás del
// difuminado de la tira.
//
// ROJO DEDUCIDO sin el `Elegido` de la tira: «Con adjuntos», el último, empezaba más allá
// del canto de la pantalla y nada decía por qué faltaban conversaciones.
func TestElChipElegidoSeVeEnteroEnElTelefono(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	p := NuevaPantalla(traductor(t), "es")
	p.Bandeja.Rol, p.Bandeja.Estado = "inbox", Listo
	p.Bandeja.Conversaciones = ejemplo()
	w := test.NewTempWindow(t, p.Objeto())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(360, 780))
	p.Bandeja.Filtro = FiltroConAdjuntos
	p.Refrescar()

	r := p.Bandeja.r
	chip := r.chipsCat[len(r.chipsCat)-1]
	if x, fin := chip.Position().X, chip.Position().X+chip.Size().Width; x < 0 || fin > r.tiraCategorias.Size().Width {
		t.Errorf("el chip elegido va de %v a %v y la tira mide %v", x, fin, r.tiraCategorias.Size().Width)
	}
}

// TestElNumeroDeNoLeidosSeLeeConElFiltroPuesto: encendida, la insignia de la píldora se
// invierte (`bg-on-primary text-primary`).
//
// ROJO DEDUCIDO con el velo de `on-primary` al 22 % y el número blanco encima: 3,5:1.
func TestElNumeroDeNoLeidosSeLeeConElFiltroPuesto(t *testing.T) {
	test.NewTempApp(t)
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p := nuevaPildoraNoLeidos("No leídos", nil)
	p.NoLeidos, p.Activo = 7, true
	r := test.WidgetRenderer(p).(*pildoraNoLeidosRenderer)
	r.Refresh()
	if r.insignia.FillColor != tema.Color("on-primary", v) || r.numero.Color != tema.Color("primary", v) {
		t.Errorf("la insignia es %v con el número en %v", r.insignia.FillColor, r.numero.Color)
	}
}

// TestLaBarraDeFormatoNoRecortaSusControles: con el dedo, el renglón de la tira mide lo
// que sus botones y desplegables.
//
// ROJO DEDUCIDO con el renglón fijo de 28: la tira recortaba los filetes de los
// desplegables, de 44, por arriba y por abajo.
func TestLaBarraDeFormatoNoRecortaSusControles(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	boton := ui.NuevoBoton("Estilo", nil).Con(ui.Secundario, ui.TallaSM)
	f := nuevaFilaDeBarra(360, 0, boton)
	alto := f.alto(360)
	f.caja.Resize(fyne.NewSize(360, alto))
	if got := f.tira.Size().Height; got < boton.MinSize().Height {
		t.Errorf("la tira mide %v de alto y sus controles %v", got, boton.MinSize().Height)
	}
}

// TestResponderSeQuedaEnSuGlifoSiNoCabe: `max-[26rem]:sr-only` en el muelle del lector. A
// 360, tras los cinco iconos, el rótulo no cabe; con sitio, vuelve.
//
// ROJO DEDUCIDO sin `rotularSiCabe`: el botón decía «Respo…».
func TestResponderSeQuedaEnSuGlifoSiNoCabe(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))
	objs := make([]fyne.CanvasObject, 0, 6)
	for range 5 {
		objs = append(objs, botonIconoDock("Archivar", ArchivarD, "", false, nil))
	}
	responder := botonCabecera("Responder", ResponderD, ui.Primario, "", false, false, iconos.Ninguno, nil)
	responder.Talla = ui.TallaMD
	muelle := container.New(filaDock{hueco: tema.Espacio(1), derecha: 5}, append(objs, responder)...)
	muelle.Resize(fyne.NewSize(360-2*tema.Espacio(4), 44))
	if responder.Texto != "" || responder.AccessibilityLabel() != "Responder" {
		t.Errorf("a 360 el botón dice %q y se anuncia %q", responder.Texto, responder.AccessibilityLabel())
	}
	if fin := responder.Position().X + responder.Size().Width; fin > muelle.Size().Width {
		t.Errorf("«Responder» acaba en %v y el muelle en %v", fin, muelle.Size().Width)
	}
	muelle.Resize(fyne.NewSize(700, 44))
	if responder.Texto != "Responder" {
		t.Errorf("con sitio el botón dice %q", responder.Texto)
	}
}

// TestLoQueNoCabeEnUnaFilaBajaDeLinea: a lo ancho de un teléfono de 360, el botón de la
// franja del lector, la insignia de una fila de Ajustes y las respuestas de una invitación
// bajan de línea, y la fecha y la hora de «Reprogramar» caben juntas.
//
// ROJO DEDUCIDO con una sola fila en las tres: el aviso se leía a palabra por renglón, y la
// insignia y «No» se salían de su tarjeta. La fecha y la hora pedían 294 de los 286.
func TestLoQueNoCabeEnUnaFilaBajaDeLinea(t *testing.T) {
	test.NewTempApp(t)
	t.Cleanup(ui.TactilDePrueba(true))

	ayuda := ui.NuevaAyudaEnLinea("Mise en attente jusqu'au lundi 4 janvier à 8 h 00.")
	devolver := ui.NuevoBoton("Remettre dans la boîte de réception", nil).Con(ui.Secundario, ui.TallaSM)
	franja := nuevaFranja(ayuda, devolver)
	franja.Resize(fyne.NewSize(328, franjaLayout{}.alto(franja.Objects, 328)))
	if ayuda.Size().Width != 328 || devolver.Position().Y < ayuda.Size().Height {
		t.Errorf("el aviso mide %v de ancho y el botón va en %v", ayuda.Size().Width, devolver.Position())
	}
	if fin := devolver.Position().Y + devolver.Size().Height; fin > franja.Size().Height {
		t.Errorf("el botón acaba en %v y la franja mide %v", fin, franja.Size().Height)
	}

	v := tema.Claro
	fila := &filaAjuste{
		titulo:   textoAjuste("Respuesta automática de vacaciones", ui.SemiNegrita, v),
		insignia: ui.NuevaInsignia("En este dispositivo", ui.InsigniaNeutra),
		desc:     ui.NuevoParrafo("Contesta por ti mientras no estás.", tema.TextoSM, ui.Normal, "text-muted", v),
		control:  ui.NuevoBoton("Editar", nil).Con(ui.Secundario, ui.TallaSM),
	}
	const ancho float32 = 294
	fila.colocar(0, 0, ancho, fila.medir(ancho))
	p, s := fila.insignia.Position(), fila.insignia.Size()
	if p.X+s.Width > ancho || p.Y < fila.titulo.Size().Height || fila.desc.Position().Y < p.Y+s.Height {
		t.Errorf("la insignia va en %v con %v, el título mide %v y la descripción empieza en %v",
			p, s, fila.titulo.Size(), fila.desc.Position().Y)
	}

	// Al encoger otra vez, el título también puede ocupar más de una línea.
	fila.colocar(0, 0, 172, fila.medir(172))
	if fila.titulo.Size().Height <= tema.TextoSM.Linea || fila.insignia.Position().Y < fila.titulo.Position().Y+fila.titulo.Size().Height {
		t.Errorf("el título de %v se recorta o pisa la insignia en %v", fila.titulo.Size(), fila.insignia.Position())
	}

	if got := nuevoCampoCuando(time.Now()).objeto().MinSize().Width; got > 286 {
		t.Errorf("la fecha y la hora piden %v y la caja deja 286", got)
	}

	l := NuevoLector(traductor(t), "es")
	l.Cuerpo = func(string) (Cuerpo, bool) { return Cuerpo{Texto: "Te invito."}, true }
	l.Invitacion = func(Mensaje) (*ResumenInvitacion, string, bool, string) {
		return &ResumenInvitacion{Resumen: "Revisión", Organizador: "luis@ejemplo.eu", Contestable: true}, "", false, ""
	}
	l.AlContestar = func(Mensaje, string) {}
	f := nuevaTarjetaMensaje(l, MensajeDe(api.MailMessage{ID: "m1", From: "luis@ejemplo.eu"}), true).conFormato()
	const util float32 = 240
	f.invitacion.Resize(fyne.NewSize(util, f.altoTarjetaInvitacion(util)))
	caja := f.respuestas.Size()
	for _, o := range f.respuestas.Objects {
		if fin := o.Position().Add(o.Size()); fin.X > caja.Width+0.01 || fin.Y > caja.Height+0.01 {
			t.Errorf("una respuesta acaba en %v y su caja mide %v", fin, caja)
		}
	}
}

// TestUnaSugerenciaSeEligeConElDedo: en el teléfono no hay MouseDown, y Fyne le quita el
// foco al campo en cuanto se toca fuera de él.
//
// ROJO DEDUCIDO sin el TouchDown de la fila: con el foco se iba la lista, la pulsación no
// elegía a nadie y «gra» se quedaba de ficha.
func TestUnaSugerenciaSeEligeConElDedo(t *testing.T) {
	cf := &contactosFalsos{por: map[string][]api.Contact{"gra": {
		{FormattedName: "Grace Hopper", Emails: []api.ContactEmail{{Email: "grace@example.org"}}},
	}}}
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	t.Cleanup(ui.TactilDePrueba(true))
	pendientes := esperasDeSugerencias(b)
	b.ConContactos(cf)
	b.Redactar()
	campo := b.redaccion.r.para
	w.Canvas().Focus(campo.editor)
	campo.editor.PonerTexto("gra")
	(*pendientes)[len(*pendientes)-1]()
	if len(campo.filasSug) != 1 {
		t.Fatalf("hay %d sugerencias", len(campo.filasSug))
	}
	fila := campo.filasSug[0]
	fila.TouchDown(&mobile.TouchEvent{})
	w.Canvas().Unfocus()
	if !campo.SugerenciasAbiertas() {
		t.Fatal("al tocar una sugerencia se cierra la lista")
	}
	fila.TouchUp(&mobile.TouchEvent{})
	fila.Tapped(&fyne.PointEvent{})
	if got := b.redaccion.r.B.Para; !strings.HasPrefix(got, "Grace Hopper <grace@example.org>") {
		t.Errorf("Para dice %q", got)
	}
}
