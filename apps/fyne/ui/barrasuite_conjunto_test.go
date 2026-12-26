// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Lo que la barra de la suite aprende para un conjunto (apps/fyne/conjunto, ADR 0090):
// CambiarProducto, PonerContenido, ConNavegacion, AlPulsarMarca y la sección al frente.
// Una app suelta no llama a nada de eso, y su barra tiene que quedarse como estaba.

// montarConjunto monta la barra con `contenido` en una ventana de `ancho`.
func montarConjunto(t *testing.T, b *BarraSuite, contenido fyne.CanvasObject, ancho float32) fyne.Window {
	t.Helper()
	w := test.NewTempWindow(t, canvas.NewRectangle(color.NRGBA{}))
	w.SetPadded(false)
	w.SetContent(b.Montar(contenido))
	w.Resize(fyne.NewSize(ancho, 800))
	w.Canvas().Capture()
	return w
}

// recolocarVentana vuelve a colocar la barra y el montaje a otro ancho.
func recolocarVentana(w fyne.Window, ancho float32) {
	w.Resize(fyne.NewSize(ancho, 800))
	w.Canvas().Capture()
}

// TestLaBarraSueltaNoCambia: sin nada del conjunto, el montaje no lleva navegación, el
// contenido va bajo la barra a todo lo ancho, la marca no es un botón y la cara de la
// suite del teléfono sigue SIN MARCA.
func TestLaBarraSueltaNoCambia(t *testing.T) {
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.Mail)
	t.Cleanup(parar)
	contenido := canvas.NewRectangle(color.NRGBA{})
	w := montarConjunto(t, b, contenido, 1280)
	m := b.montado.Layout.(*montaje)
	if m.lateral != nil || m.inferior != nil || b.botonMarca != nil || b.DisparadorMarca() != nil {
		t.Fatal("una barra suelta lleva navegación o una marca que se pulsa")
	}
	if len(b.montado.Objects) != m.contenido+len(m.marco.delante())+2 {
		t.Fatalf("el montaje suelto tiene %d objetos", len(b.montado.Objects))
	}
	if p := contenido.Position(); p.X != 0 || p.Y != b.MinSize().Height || contenido.Size().Width != 1280 {
		t.Fatalf("el contenido suelto va en %v con %v", p, contenido.Size())
	}
	recolocarVentana(w, 390)
	b.suiteAbierta = true
	b.Refresh()
	if b.marca.Visible() {
		t.Fatal("la cara de la suite del teléfono suelta enseña la marca: es el selector que no existe en Fyne")
	}
}

// TestLaBarraDeUnConjuntoCambiaDeSeccion: CambiarProducto pone la marca y el producto del
// tema y devuelve lo de cada app a lo de serie; PonerContenido cambia lo de debajo, y
// volver a lo que se le dio a Montar lo devuelve tal cual.
func TestLaBarraDeUnConjuntoCambiaDeSeccion(t *testing.T) {
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.One)
	t.Cleanup(parar)
	inicio := canvas.NewRectangle(color.NRGBA{})
	montarConjunto(t, b, inicio, 1280)
	b.ConSinSesionPropia().ConHojaASangre()
	b.CederAtajoSi(func() bool { return true })

	b.CambiarProducto(iconos.Docs)
	if b.marca.producto != iconos.Docs || tema.AppElegida() != "docs" || b.tituloApp.Text != iconos.Docs.NombreCorto() {
		t.Fatalf("la barra no ha pasado a Docs: marca %v, app %q", b.marca.producto, tema.AppElegida())
	}
	if b.sinSesionPropia || b.hojaASangre || b.buscador.alAtajoSi != nil || b.atajosDeApp != nil {
		t.Fatal("lo que configuró la sección anterior sigue puesto")
	}
	docs := canvas.NewRectangle(color.NRGBA{})
	b.PonerContenido(docs)
	if ContenidoMontado(b.montado) != docs {
		t.Fatal("PonerContenido no ha puesto el de Docs")
	}
	b.CambiarProducto(iconos.One)
	b.PonerContenido(inicio)
	if ContenidoMontado(b.montado) != inicio {
		t.Fatal("volver a la principal no devuelve su contenido")
	}
}

// TestLaNavegacionDelConjuntoApartaElContenido: el carril va a la izquierda desde 768 y la
// hoja empieza en su borde; por debajo se esconde y las pestañas van abajo.
func TestLaNavegacionDelConjuntoApartaElContenido(t *testing.T) {
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.One)
	t.Cleanup(parar)
	lateral := canvas.NewRectangle(color.NRGBA{})
	lateral.SetMinSize(fyne.NewSize(72, 0))
	inferior := canvas.NewRectangle(color.NRGBA{})
	inferior.SetMinSize(fyne.NewSize(0, 56))
	b.ConNavegacion(lateral, inferior)
	contenido := canvas.NewRectangle(color.NRGBA{})
	w := montarConjunto(t, b, contenido, 1280)
	alto := b.MinSize().Height
	if !lateral.Visible() || inferior.Visible() || lateral.Position() != fyne.NewPos(0, alto) || lateral.Size().Width != 72 {
		t.Fatalf("carril en %v (%v), pestañas visibles %v", lateral.Position(), lateral.Size(), inferior.Visible())
	}
	if p := contenido.Position(); p.X != 72 || contenido.Size().Width != 1280-72 {
		t.Fatalf("el contenido no empieza tras el carril: %v %v", p, contenido.Size())
	}
	recolocarVentana(w, 390)
	if lateral.Visible() || !inferior.Visible() || inferior.Position().Y != 800-56 {
		t.Fatalf("teléfono: carril visible %v, pestañas en %v", lateral.Visible(), inferior.Position())
	}
	if p, s := contenido.Position(), contenido.Size(); p.X != 0 || p.Y+s.Height != 800-56 {
		t.Fatalf("teléfono: el contenido va en %v con %v, debajo de las pestañas", p, s)
	}
}

// TestLaMarcaDelConjuntoSePulsaEnElTelefono: con AlPulsarMarca la marca es un botón en
// el teléfono, en las dos caras, y en ancho no (ahí está el carril).
func TestLaMarcaDelConjuntoSePulsaEnElTelefono(t *testing.T) {
	defer TactilDePrueba(true)()
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.One)
	t.Cleanup(parar)
	pulsada := 0
	b.AlPulsarMarca("Secciones", func() { pulsada++ })
	w := montarConjunto(t, b, canvas.NewRectangle(color.NRGBA{}), 390)
	bm := b.botonMarca
	if bm == nil || !bm.Visible() || bm.AccessibilityLabel() != "Secciones" {
		t.Fatal("la marca no es un botón en la cara de la app del teléfono")
	}
	if s := bm.Size(); s.Width < 44 || s.Height < 44 {
		t.Fatalf("el botón de la marca mide %v: menos que el suelo táctil", s)
	}
	test.Tap(bm)
	if pulsada != 1 {
		t.Fatal("pulsar la marca no hace nada")
	}
	if !b.marca.Visible() || !bm.Visible() || !b.marca.circular || b.cerrarSuite.Visible() || b.buscador.campo.Visible() {
		t.Fatal("en el teléfono el conjunto debe mostrar el selector circular con icono de app sin buscador ni ✕")
	}
	if b.cuenta.boton.Position().X <= bm.Position().X+bm.Size().Width {
		t.Fatal("el selector circular de apps debe ir a la izquierda del avatar de cuenta")
	}
	recolocarVentana(w, 1280)
	if bm.Visible() {
		t.Fatal("en ancho la marca sigue siendo un botón")
	}
}

// TestLaMarcaEnBarraSePulsaEnTodosLosAnchos: con AlPulsarMarcaEnBarra la marca es un
// botón circular con el icono de la app en el teléfono (390 táctil, Opción A junto al
// avatar de cuenta, >=44×44) y un selector compacto con galón en escritorio (1280).
func TestLaMarcaEnBarraSePulsaEnTodosLosAnchos(t *testing.T) {
	restaurarTactil := TactilDePrueba(true)
	t.Cleanup(restaurarTactil)
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.Mail)
	t.Cleanup(parar)
	pulsada := 0
	b.AlPulsarMarcaEnBarra("Secciones", func() { pulsada++ })
	w := montarConjunto(t, b, canvas.NewRectangle(color.NRGBA{}), 390)

	disparador := b.DisparadorMarca()
	if disparador == nil || disparador != b.botonMarca {
		t.Fatal("DisparadorMarca no devuelve el botón de la marca")
	}
	bm := b.botonMarca
	if !bm.Visible() || bm.AccessibilityLabel() != "Secciones" {
		t.Fatal("a 390 la marca en barra no es un botón visible con su rótulo")
	}
	if s := bm.Size(); s.Width < 44 || s.Height < 44 {
		t.Fatalf("a 390 táctil el botón de la marca mide %v: menos que el suelo táctil", s)
	}
	if b.marca.conNombre || b.marca.conGalon || !b.marca.circular {
		t.Fatalf("a 390 en cabecera limpia: conNombre=%v conGalon=%v circular=%v; quiero false, false y true",
			b.marca.conNombre, b.marca.conGalon, b.marca.circular)
	}
	mr := test.WidgetRenderer(b.marca).(*marcaBarraRenderer)
	if mr.galon.Objeto().Visible() || mr.nombre.Visible() {
		t.Fatalf("a 390 circular: galón visible=%v nombre visible=%v", mr.galon.Objeto().Visible(), mr.nombre.Visible())
	}
	if b.marca.Position().X < bm.Position().X ||
		b.marca.Position().X+b.marca.Size().Width > bm.Position().X+bm.Size().Width {
		t.Fatalf("a 390 la marca (%v, %v) se sale de su botón (%v, %v)",
			b.marca.Position(), b.marca.Size(), bm.Position(), bm.Size())
	}
	if b.cuenta.boton.Position().X <= bm.Position().X+bm.Size().Width {
		t.Fatal("a 390 el selector circular de apps se solapa con el avatar de cuenta")
	}
	if got, want := medidaMarcaBarra(iconos.Mail, false, true).Width-MedidaMarcaBarra(iconos.Mail, false).Width, HuecoGalonMarca+TamGalonMarca; got != want {
		t.Fatalf("el galón añade %v al ancho de la marca; quiero %v", got, want)
	}
	test.Tap(bm)
	if pulsada != 1 {
		t.Fatalf("a 390 pulsar el selector llamó %d veces; quiero 1", pulsada)
	}

	// En escritorio (1280): sigue visible, pulsable, compacto (sin nombre) y con galón.
	restaurarTactil()
	recolocarVentana(w, 1280)
	if !bm.Visible() || !b.marca.Visible() {
		t.Fatal("a 1280 el selector en barra se ha escondido")
	}
	if b.marca.conNombre || !b.marca.conGalon {
		t.Fatalf("a 1280: conNombre=%v conGalon=%v; quiero false y true", b.marca.conNombre, b.marca.conGalon)
	}
	if !mr.galon.Objeto().Visible() || mr.nombre.Visible() {
		t.Fatalf("a 1280: galón visible=%v nombre visible=%v", mr.galon.Objeto().Visible(), mr.nombre.Visible())
	}
	if b.marca.Position().X < bm.Position().X ||
		b.marca.Position().X+b.marca.Size().Width > bm.Position().X+bm.Size().Width {
		t.Fatalf("a 1280 la marca (%v, %v) se sale de su botón (%v, %v)",
			b.marca.Position(), b.marca.Size(), bm.Position(), bm.Size())
	}
	if b.buscador.campo.Position().X <= bm.Position().X+bm.Size().Width {
		t.Fatal("a 1280 el buscador se solapa con el selector de la marca")
	}
	test.Tap(bm)
	if pulsada != 2 {
		t.Fatalf("a 1280 pulsar el selector llamó %d veces; quiero 2", pulsada)
	}
	if bm.pista == nil || !bm.pista.Abajo || bm.pista.Rotulo != "Secciones" {
		t.Fatalf("pista del selector: %+v", bm.pista)
	}
}

// lienzoDePrueba es el apoderado de una sección, como el de `conjunto`.
type lienzoDePrueba struct{ fyne.Canvas }

func (l *lienzoDePrueba) LienzoReal() fyne.Canvas { return l.Canvas }

// TestLoDeLaVentanaYLoDeLaSeccion: con un apoderado, lo que es de la ventana (la barra de
// «?») se encuentra con él igual que con el real; el «atrás» es de la sección al frente;
// y LienzoDeSeccion da su lienzo y no el real.
func TestLoDeLaVentanaYLoDeLaSeccion(t *testing.T) {
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.One)
	t.Cleanup(parar)
	contenido := canvas.NewRectangle(color.NRGBA{})
	w := montarConjunto(t, b, contenido, 1280)
	deVerdad := w.Canvas()
	docs, drive := &lienzoDePrueba{deVerdad}, &lienzoDePrueba{deVerdad}
	if ayudasDeSuite.de(docs) != b {
		t.Fatal("la barra de «?» no se encuentra con el lienzo de la sección")
	}
	if LienzoDeSeccion(contenido) != deVerdad {
		t.Fatal("sin sección al frente, el lienzo de la sección no es el de la ventana")
	}
	var idas []string
	AlAtras(docs, func() bool { idas = append(idas, "docs"); return true })
	AlAtras(drive, func() bool { idas = append(idas, "drive"); return true })
	b.PonerSeccionAlFrente(drive)
	if LienzoDeSeccion(contenido) != drive {
		t.Fatal("LienzoDeSeccion no da el de la sección al frente")
	}
	atras(deVerdad)
	b.PonerSeccionAlFrente(docs)
	atras(deVerdad)
	if len(idas) != 2 || idas[0] != "drive" || idas[1] != "docs" {
		t.Fatalf("el «atrás» ha ido a %v", idas)
	}
}
