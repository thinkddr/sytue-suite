// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// bandejaConTriaje es la bandeja de ejemplo con todas las acciones puestas.
func bandejaConTriaje(t *testing.T, etiquetas []Etiqueta) (*Bandeja, fyne.Window) {
	t.Helper()
	b := NuevaBandeja(traductor(t), "es")
	b.Ahora = reloj()
	b.Titulo, b.Estado = "Recibidos", Listo
	b.Conversaciones = ejemplo()
	nada := func(Conversacion) {}
	b.Acciones = &Acciones{Destacar: nada, Leido: nada, Archivar: nada, Papelera: nada, Spam: nada}
	b.Etiquetas = etiquetas
	w := test.NewWindow(b)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ui.AnchoPanel, 744))
	w.Canvas().Capture()
	return b, w
}

// TestElTriajeFlotaSobreElRemitente: al pasar por encima salen los cinco botones de
// Recibidos —destacar, leído, archivar, papelera, spam— de 24 × 24 con el `gap-0.5`, en una
// caja centrada en la línea del remitente y pegada al margen derecho. Las tres líneas de
// texto se quedan donde estaban: antes el extracto se escondía para dejarles sitio y no se
// podía leer justo la fila que se estaba mirando. Y pasar del hueco de la fila a uno de sus
// botones NO la apaga.
//
// VISTO EN ROJO (2026-09-23): con un `ui.Boton` que no avisa a su fila, el
// `MouseOut` que la fila recibe al entrar el puntero en el botón esconde la tira
// entera, y el botón se queda sin poder pulsarse. Y (2026-12-29) con la tira en la línea
// del extracto: «la línea 3 no se ve».
func TestElTriajeFlotaSobreElRemitente(t *testing.T) {
	b, _ := bandejaConTriaje(t, nil)
	f := primeraFila(t, b)
	r := test.WidgetRenderer(f).(*filaRenderer)
	lineas := func() (p [3]fyne.Position) {
		for i, l := range []*canvas.Text{r.nombre, r.asunto, r.extracto} {
			if !l.Visible() || l.Text == "" {
				t.Errorf("la línea %d no se ve", i+1)
			}
			p[i] = l.Position()
		}
		return p
	}
	reposo := lineas()
	if visibles(r.triaje) != 0 {
		t.Fatalf("en reposo hay %d botones", visibles(r.triaje))
	}

	f.MouseIn(nil)
	if visibles(r.triaje) != 5 {
		t.Fatalf("encima hay %d botones y tenían que ser 5", visibles(r.triaje))
	}
	if got := lineas(); got != reposo {
		t.Errorf("al pasar por encima el texto pasa de %v a %v", reposo, got)
	}
	// La caja: borde 1 + `px-0.5` a cada lado de los cinco botones, contra el `px-3`.
	const ancho = 5*24 + 4*2 + 2*2 + 2
	x := f.Size().Width - MargenFila - ancho + 1 + 2
	y := RellenoFila + (tema.TextoBase.Linea-24)/2
	for _, bt := range r.triaje {
		if !bt.Visible() {
			continue
		}
		if p, s := bt.Position().Add(r.tira.Position()), bt.Size(); p.X != x || p.Y != y || s.Width != 24 || s.Height != 24 {
			t.Errorf("el botón %q está en %v con %v; tocaba (%v, %v) y 24 × 24", bt.Rotulo, p, s, x, y)
		}
		x += 24 + HuecoTriaje
	}

	// Del hueco de la fila al primer botón: Fyne le da el hover al botón y se lo quita
	// a la fila, en ese orden.
	var primero *botonTriaje
	for _, bt := range r.triaje {
		if bt.Visible() {
			primero = bt
			break
		}
	}
	f.MouseOut()
	primero.MouseIn(nil)
	if visibles(r.triaje) != 5 {
		t.Error("al llegar al botón, la tira se ha escondido")
	}
	primero.MouseOut()
	if visibles(r.triaje) != 0 || r.tira.Visible() {
		t.Error("al salir del todo, la tira sigue puesta")
	}
}

// TestLasMarcasDeLaFilaVanDondeEnLaWeb: tras el remitente, a `gap-1.5`, la de importante y
// la pastilla del número (18 de lado, con su filete); a la derecha la chincheta, la flecha,
// la estrella de 15 y la fecha, en ese orden. El nombre cede el sitio y se trunca.
//
// VISTO EN ROJO (2026-12-29) con todas las marcas detrás del nombre, a 4, y el número
// suelto: la estrella quedaba en 212 y tocaba en 346.
func TestLasMarcasDeLaFilaVanDondeEnLaWeb(t *testing.T) {
	c := ejemplo()[0]
	c.Importante, c.Respondida, c.Destacada, c.Total = true, true, true, 3
	f := NuevaFilaConversacion()
	f.Fijada = true
	f.Poner(c, "Sofía Nogueira", "Calendario de despliegues", "11 sept")
	const ancho float32 = 420
	f.Resize(fyne.NewSize(ancho, AltoFilaConversacion()))
	r := test.WidgetRenderer(f).(*filaRenderer)
	f.Refresh()

	x := r.nombre.Position().X + ui.Medir("Sofía Nogueira", tema.TextoBase, r.peso()).Width + 6
	if got := r.importante.Objeto().Position().X; got != x {
		t.Errorf("la marca de importante está en %v y tocaba en %v", got, x)
	}
	x += 14 + 6
	caja := r.cajaCuantos.Objetos()[0]
	if p, s := caja.Position(), caja.Size(); p.X != x || s != fyne.NewSize(18, 18) {
		t.Errorf("la pastilla del número está en %v con %v; tocaba x=%v y 18 × 18", p, s, x)
	}
	x = r.fecha.Position().X
	for _, m := range []struct {
		nombre string
		o      fyne.CanvasObject
		talla  float32
	}{{"la estrella", r.estrella.Objeto(), 15}, {"la flecha", r.respondida.Objeto(), 14}, {"la chincheta", r.chincheta.Objeto(), 14}} {
		x -= 6 + m.talla
		if d := m.o.Position().X - x; d > 0.01 || d < -0.01 {
			t.Errorf("%s está en %v y tocaba en %v", m.nombre, m.o.Position().X, x)
		}
	}
	// Con un nombre que no cabe, la pastilla queda a `gap-1.5` + `pl-2` de la chincheta.
	f.Poner(c, strings.Repeat("Sofía Nogueira ", 6), "Calendario de despliegues", "11 sept")
	if fin := caja.Position().X + 18; fin > x-14+0.01 {
		t.Errorf("la pastilla acaba en %v y la chincheta empieza en %v: se pisan", fin, x)
	}
	if v := tema.De(fyne.CurrentApp().Settings().ThemeVariant()); r.filete.FillColor != tema.Color("border-subtle", v) {
		t.Errorf("el filete es %v y la web pinta `border-subtle`", r.filete.FillColor)
	}
}

func visibles(bs []*botonTriaje) int {
	n := 0
	for _, b := range bs {
		if b.Visible() {
			n++
		}
	}
	return n
}

// TestUnaFilaConEtiquetasCrece: los chips van debajo del extracto, con el `gap-0.5` y el
// `mt-0.5`, y la fila crece lo que miden (16,03 de chip: `text-2xs leading-tight`,
// `py-px` y el borde). Sin etiquetas mide lo de siempre.
func TestUnaFilaConEtiquetasCrece(t *testing.T) {
	obra := Etiqueta{ID: "e1", Nombre: "Obra", Color: "teal"}
	cs := ejemplo()
	cs[0].Mensajes[0].Etiquetas = map[string]bool{"e1": true}
	b := NuevaBandeja(traductor(t), "es")
	b.Ahora = reloj()
	b.Titulo, b.Estado, b.Conversaciones, b.Etiquetas = "Recibidos", Listo, cs, []Etiqueta{obra}
	w := test.NewWindow(b)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ui.AnchoPanel, 744))
	w.Canvas().Capture()
	w.Canvas().Capture()

	const chip = 1.25*11 + 2 + 2
	want := float32(filaMedida + 2*2 + chip)
	if got := AltoFilaCon([]Etiqueta{obra}, 120); got != want {
		t.Errorf("una fila con una línea de chips mide %v y la hoja da %v", got, want)
	}
	f := primeraFila(t, b)
	if got := f.Size().Height; got != want {
		t.Errorf("la fila pintada con chips mide %v y tenía que medir %v", got, want)
	}
	if got := AltoFilaCon(nil, 120); got != filaMedida {
		t.Errorf("sin chips la fila mide %v: tiene que seguir en los %v medidos", got, filaMedida)
	}
	// Tres chips largos en una columna estrecha parten línea (`flex-wrap`).
	largas := []Etiqueta{{Nombre: "Presupuestos 2026"}, {Nombre: "Proveedores"}, {Nombre: "Urgente"}}
	if _, _, alto := ColocarChips(largas, 120); alto <= chip {
		t.Errorf("tres chips en 120 px caben en una línea de %v: no se reparten", alto)
	}
}

// TestLaCabeceraDelLectorOcultaBarraEnMovilYEnseñaMuelle: por debajo de 768 px de ventana
// (`max-md:hidden`), la barra de acciones superior se oculta y el triaje + responder pasan
// al muelle inferior de pulgar (`sytue-mail-mobile-dock`, 61 px base); desde 768 px la
// barra superior conserva sus rótulos y su hueco `gap-1`.
func TestLaCabeceraDelLectorSeQuedaEnGlifosEnElMovil(t *testing.T) {
	for _, c := range []struct {
		ancho          float32
		conBarra       bool
		descripcionCas string
	}{
		{360, false, "teléfono"},
		{700, false, "tableta estrecha"},
		{1280, true, "escritorio"},
	} {
		x := NuevoLector(traductor(t), "es")
		x.Ahora = reloj()
		x.Estado, x.Conversacion = Listo, ejemplo()[0]
		nada := func(Conversacion) {}
		x.Acciones = &Acciones{
			Destacar: nada, Leido: nada, Archivar: nada, Papelera: nada, Spam: nada,
			Etiquetar: func(Conversacion, string, bool) {}, Etiquetas: []Etiqueta{{ID: "e1", Nombre: "Obra"}},
		}
		w := test.NewWindow(x)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(c.ancho, 740))
		x.Refresh()
		w.Canvas().Capture()
		r := test.WidgetRenderer(x).(*lectorRenderer)
		if !c.conBarra {
			if r.barra.Visible() {
				t.Errorf("%s: la barra superior sigue visible por debajo de 768 px", c.descripcionCas)
			}
			if r.dock == nil || !r.dock.Visible() {
				t.Errorf("%s: falta el muelle inferior de pulgar", c.descripcionCas)
			}
			if r.dockFondo.Size().Height != AltoDockMovil {
				t.Errorf("%s: el muelle mide %v y la base es %v", c.descripcionCas, r.dockFondo.Size().Height, AltoDockMovil)
			}
			w.Close()
			continue
		}
		if !r.barra.Visible() || (r.dock != nil && r.dock.Visible()) {
			t.Errorf("%s: en escritorio debe verse la barra superior y no el muelle", c.descripcionCas)
		}
		todos := r.barra.Objects[1].(*ui.Boton)
		grupo := r.barra.Objects[len(r.barra.Objects)-1].(*fyne.Container)
		var etiq *ui.Boton
		for _, o := range grupo.Objects {
			if b, ok := o.(*ui.Boton); ok && b.Rotulo == traductor(t).T("action.label", nil) {
				etiq = b
			}
		}
		if etiq == nil {
			t.Fatalf("%s: no hay botón «Etiquetar»", c.descripcionCas)
		}
		if todos.Texto == "" || etiq.Texto == "" {
			t.Errorf("%s: los rótulos se han quedado en `sr-only`", c.descripcionCas)
		}
		if hueco := grupo.Layout.(ui.Flujo).Hueco; hueco != HuecoTriajeLector {
			t.Errorf("%s: el triaje lleva %v de hueco y su `gap-1` son %v", c.descripcionCas, hueco, HuecoTriajeLector)
		}
		w.Close()
	}
}

// TestLasCapturasDelTriajeSeGuardan deja los PNG del triaje cuando se pide
// (SYTUE_CAPTURAS=directorio): escritorio y móvil, con el hilo abierto, la fila con
// el puntero encima y el menú «Más acciones» abierto.
func TestLasCapturasDelTriajeSeGuardan(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	for _, c := range []struct {
		nombre string
		tam    fyne.Size
	}{{"escritorio", fyne.NewSize(1280, 744)}, {"movil", fyne.NewSize(360, 740)}} {
		s := servicioConTodas()
		s.baja = api.MailBaja{OneClick: true}
		m1 := s.paginas[""][0]
		m1.Keywords = append(m1.Keywords, "e1")
		s.paginas[""][0] = m1
		s.hilo = []api.MailMessage{m1, s.paginas[""][2]}
		b := buzonConAvisos(t, s)
		w := test.NewWindow(b.P.Objeto())
		w.SetPadded(false)
		w.Resize(c.tam)
		b.Arrancar(context.Background())
		b.Abrir(b.P.Bandeja.Conversaciones[0])
		b.P.Refrescar()
		guardar(t, filepath.Join(dir, "lector-"+c.nombre+".png"), w.Canvas().Capture())

		r := test.WidgetRenderer(b.P.Lector).(*lectorRenderer)
		if r.barra.Visible() {
			grupo := r.barra.Objects[len(r.barra.Objects)-1].(*fyne.Container)
			for _, o := range grupo.Objects {
				if bt, ok := o.(*ui.Boton); ok && bt.Icono == iconos.Puntos {
					bt.Tapped(nil) // «Más acciones»
				}
			}
			guardar(t, filepath.Join(dir, "lector-menu-"+c.nombre+".png"), w.Canvas().Capture())
		}
		w.Close()
	}
	b, w := bandejaConTriaje(t, []Etiqueta{{ID: "e1", Nombre: "Obra", Color: "teal"}})
	primeraFila(t, b).MouseIn(nil)
	guardar(t, filepath.Join(dir, "fila-encima.png"), w.Canvas().Capture())
}

func guardar(t *testing.T, ruta string, img image.Image) {
	t.Helper()
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("captura en %s", ruta)
}

// TestLoQueNoCabeSeDesplazaYNoSeEsconde: con seis acciones en el panel de 280 la tira
// de triaje no cabe; el último botón no se esconde —antes se escondía y no había forma
// de llegar a él—: se recorta y el tabulador lo trae a la vista. La barra de lote, con
// siete acciones, igual. `overflow-x-auto` sin barra en los dos casos.
func TestLoQueNoCabeSeDesplazaYNoSeEsconde(t *testing.T) {
	b, _ := bandejaConTriaje(t, nil)
	nada := func(Conversacion) {}
	b.Acciones.NoSpam = nada
	b.Refresh()
	f := primeraFila(t, b)
	// 220 px fija una columna donde seis acciones24 + cinco gaps2 (154 px) desbordan. Era
	// 250 mientras la casilla ocupaba columna propia delante del avatar; ahora la casilla
	// va sobre el avatar (`AvatarSM`, paridad con MessageList.tsx) y a 250 ya cabía (168).
	f.Resize(fyne.NewSize(220, f.Size().Height))
	r := test.WidgetRenderer(f).(*filaRenderer)
	f.MouseIn(nil)
	if visibles(r.triaje) != 6 {
		t.Fatalf("encima hay %d botones y tenían que ser 6", visibles(r.triaje))
	}
	if r.tira.AnchoContenido() <= r.tira.Size().Width {
		t.Fatalf("la tira cabe (%g en %g): el caso no prueba nada", r.tira.AnchoContenido(), r.tira.Size().Width)
	}
	var ultimo *botonTriaje
	for _, bt := range r.triaje {
		if bt.Visible() {
			ultimo = bt
		}
	}
	ultimo.FocusGained()
	if x := ultimo.Position().X + LadoBotonTriaje; r.tira.Desplazamiento() == 0 || x > r.tira.Size().Width+0.01 {
		t.Errorf("el último enfocado acaba en %g de una tira de %g (desplazada %g)", x, r.tira.Size().Width, r.tira.Desplazamiento())
	}

	barra := nuevaBarraSeleccion(traductor(t), &Lote{
		Leer: func() {}, NoLeer: func() {}, Archivar: func() {}, Papelera: func() {}, Spam: func() {}, Purgar: func() {},
		Etiquetar: func(string) {}, Etiquetas: []Etiqueta{{ID: "e1", Nombre: "Obra"}},
	})
	barra.Cuantas = 3
	rb := test.WidgetRenderer(barra).(*barraSeleccionRenderer)
	barra.Resize(fyne.NewSize(ui.AnchoPanel, AltoBarraSeleccion))
	rb.Layout(barra.Size())
	if len(rb.acciones) != 7 || rb.tira.AnchoContenido() <= rb.tira.Size().Width {
		t.Fatalf("la barra: %d acciones, %g en %g", len(rb.acciones), rb.tira.AnchoContenido(), rb.tira.Size().Width)
	}
	etiquetar := rb.acciones[6]
	if !etiquetar.Visible() {
		t.Fatal("«Etiquetar» se esconde")
	}
	etiquetar.FocusGained()
	if x := etiquetar.Position().X + etiquetar.Size().Width; x > rb.tira.Size().Width+0.01 {
		t.Errorf("«Etiquetar» enfocado acaba en %g de una tira de %g", x, rb.tira.Size().Width)
	}
}
