// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Los guardianes de este paquete corren en Carril (ver `tema.FormaDeLosGuardianes`): sus
// medidas se tomaron con esa forma. Los de este fichero son los de MARCO, la forma por
// defecto, y la eligen ellos.
func enMarco(t *testing.T) {
	t.Helper()
	tema.ElegirForma("marco")
	t.Cleanup(tema.FormaDeLosGuardianes)
}

// Las medidas de geometría usan un fondo uniforme conocido. Una sesión abierta
// por otro test puede haber aplicado «el de cada app», ahora predeterminado, y
// montar otra barra cambia entonces el color de producto durante la prueba.
func conPetroleoClaro(t *testing.T) {
	t.Helper()
	tema.Elegir("claro")
	tema.ElegirColor("petroleo")
	tema.ElegirApp("")
	t.Cleanup(func() { tema.Elegir(""); tema.ElegirColor(""); tema.ElegirApp("") })
}

// contenidoDePrueba es un rectángulo opaco de un color que no es de la hoja: lo que una
// app pinta de lado a lado, esquinas incluidas.
var magenta = color.NRGBA{R: 255, B: 255, A: 255}

func contenidoDePrueba() *canvas.Rectangle { return canvas.NewRectangle(magenta) }

// mira compara un píxel, en px de CSS, con un color.
func mira(t *testing.T, img image.Image, que string, x, y float32, quiero color.NRGBA) {
	t.Helper()
	r, g, b, a := img.At(int(x*escala), int(y*escala)).RGBA()
	got := color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
	// Con holgura: junto a la hoja el marco lleva encima su sombra (`shadow-md`), que lo
	// oscurece unos pocos niveles. Lo que se distingue aquí —marco, papel, contenido—
	// está a cientos.
	if !cercaDe(got, quiero, 8) {
		t.Errorf("%s: en (%v, %v) pinta %v y quiero %v", que, x, y, got, quiero)
	}
}

// TestLaHojaFlotaEnElMarco es la forma Marco de una app con menú: el marco de color
// continuo detrás del menú y, a su derecha, la HOJA —separada del borde derecho y del
// de abajo, con las cuatro esquinas redondeadas— en la que va el contenido. El
// contenido es un rectángulo que pinta hasta sus esquinas: el arco lo dan las máscaras.
//
// VISTO EN ROJO sin las máscaras en los objetos del armazón: la esquina de la hoja sale
// del color del contenido.
func TestLaHojaFlotaEnElMarco(t *testing.T) {
	conPetroleoClaro(t)
	enMarco(t)
	const ancho, alto = 1000, 600
	a := NuevoArmazon(contenidoDePrueba())
	a.Menu = NuevoLateral("Menú", nil)
	a.Resize(fyne.NewSize(ancho, alto))
	_ = test.WidgetRenderer(a)
	a.Refresh()
	img := pinta(t, ancho, alto, a)

	marco := tema.Color("frame-from", tema.Claro)
	separa, radio := tema.Forma("sheet-gap"), tema.Forma("radius-sheet")
	if separa != 10 || radio != 12 {
		t.Fatalf("la hoja se separa %v y redondea %v; la tabla de theme.css dice 10 y 12", separa, radio)
	}
	x0, x1, y1 := tema.AnchoLateral, ancho-separa, alto-separa
	mira(t, img, "el menú deja ver el marco", 5, 300, marco)
	mira(t, img, "el centro de la hoja es el contenido", (x0+x1)/2, y1/2, magenta)
	mira(t, img, "a la derecha de la hoja, el marco", x1+separa/2, 300, marco)
	mira(t, img, "debajo de la hoja, el marco", (x0+x1)/2, y1+separa/2, marco)
	// Las cuatro esquinas: a un píxel del vértice es marco; pasado el arco, contenido.
	for que, p := range map[string]fyne.Position{
		"arriba a la izquierda": {X: x0 + 1, Y: 1}, "arriba a la derecha": {X: x1 - 2, Y: 1},
		"abajo a la izquierda": {X: x0 + 1, Y: y1 - 2}, "abajo a la derecha": {X: x1 - 2, Y: y1 - 2},
	} {
		mira(t, img, "la esquina de "+que+" es del marco", p.X, p.Y, marco)
	}
	mira(t, img, "pasado el arco, la hoja", x0+radio, radio, magenta)
	if l := lateralEn(a.Menu); l == nil || !l.SinFondo {
		t.Error("en Marco el menú tiene que dejar ver el marco, que ya es de su color")
	}

	// En estrecho va a sangre bajo la barra móvil, sin separación y con las cuatro
	// esquinas. El menú deja ver también dentro del cajón el fondo de Marco que
	// el armazón pinta por encima del velo.
	a.Resize(fyne.NewSize(600, alto))
	a.Refresh()
	img = pinta(t, 600, alto, a)
	// Bajo la barra móvil, que prolonga el marco y deja la hoja debajo.
	mira(t, img, "a sangre, el borde derecho es contenido", 598, 300, magenta)
	mira(t, img, "a sangre, el borde de abajo es contenido", 300, alto-2, magenta)
	mira(t, img, "a sangre, la esquina de abajo es recta y de contenido", 1, alto-2, magenta)
	mira(t, img, "a sangre, la esquina superior de la hoja es del marco", 1, AltoBarraMovil+1, marco)
	mira(t, img, "a sangre, arriba sí", 1, 1, marco)
	if l := lateralEn(a.Menu); l == nil || !l.SinFondo {
		t.Error("en estrecho el menú deja ver el fondo de Marco del cajón")
	}

	// En Carril no hay nada de esto: el contenido llega a la esquina.
	tema.ElegirForma("carril")
	a.Resize(fyne.NewSize(ancho, alto))
	a.Refresh()
	img = pinta(t, ancho, alto, a)
	mira(t, img, "en Carril el contenido llega a su esquina", x0+1, 1, magenta)
	mira(t, img, "en Carril el contenido llega al borde derecho", ancho-2, 300, magenta)
	mira(t, img, "en Carril la esquina inferior sigue siendo contenido", x0+1, alto-2, magenta)
}

// La navegación móvil pertenece al marco de color. Se mira la unión real entre
// barra, navegación y hoja: ocultar solo el filete dejaba toda una banda blanca.
func TestElMarcoMovilProlongaLaBarraHastaLaHoja(t *testing.T) {
	enMarco(t)
	tactilAntes := tactilDePrueba
	tactil := true
	tactilDePrueba = &tactil
	t.Cleanup(func() {
		tactilDePrueba = tactilAntes
		tema.Elegir("")
		tema.ElegirColor("")
		tema.ElegirApp("")
	})
	for _, variante := range []string{"claro", "oscuro", "traslucido"} {
		tema.Elegir(variante)
		for _, colorSuite := range []string{"petroleo", "cobalto", "app"} {
			tema.ElegirColor(colorSuite)
			a := NuevoArmazon(contenidoDePrueba())
			a.Menu, a.Titulo = NuevoLateral("Menú", nil), "Bandeja"
			b := NuevaBarraSuite(traductorPrueba(t), nil, iconos.Mail)
			b.cabeceraMovilLimpia = false
			montado := b.Montar(a)
			montado.Resize(fyne.NewSize(390, 360))
			r := test.WidgetRenderer(a).(*armazonRenderer)
			nav := test.WidgetRenderer(a.barra).(*barraMovilRenderer)
			// La barra de la suite va arriba y la barra móvil de la app justo debajo,
			// compartiendo el marco continuo hasta la hoja.
			if r.marco.hoja.Position() != fyne.NewPos(0, AltoBarraMovil) || nav.fondo.Visible() {
				t.Fatalf("%s/%s: la hoja empieza en %v y el fondo opaco de navegación es visible=%v",
					variante, colorSuite, r.marco.hoja.Position(), nav.fondo.Visible())
			}
			v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
			_, tinta := nav.boton.colores(v)
			if tinta != tema.Color("sidebar-fg", v) || nav.boton.TokenAro != "sidebar-focus" ||
				nav.titulo.Text != "Bandeja" || nav.titulo.Color != tema.Color("sidebar-fg", v) {
				t.Error("la barra móvil no usa la tinta, el título y el foco del marco")
			}
			bordeHoja := AltoBarraSuite() + AltoBarraMovil
			for _, esc := range []float32{1, 2, 3} {
				img := pintaA(t, esc, 390, 360, montado)
				for _, x := range []float32{2, 195, 388} {
					quiero := r.marco.fondo.colorEn(x, 390)
					// Marco continuo desde la barra de la suite hasta la barra móvil, sin costura.
					for _, y := range []float32{1, AltoBarraSuite() - 2, AltoBarraSuite() - 1, AltoBarraSuite(), AltoBarraSuite() + 1, bordeHoja - 1} {
						got := px(img, int(x*esc), int(y*esc))
						if !cercaDe(got, quiero, 3) {
							t.Errorf("%s/%s ×%g: unión en (%g,%g): %v, quiero marco %v", variante, colorSuite, esc, x, y, got, quiero)
						}
					}
				}
				// La hoja empieza a sangre bajo la barra móvil con sus esquinas superiores redondeadas.
				for _, x := range []float32{1, 388} {
					y := bordeHoja + 1
					if got := px(img, int(x*esc), int(y*esc)); !cercaDe(got, r.marco.fondo.colorEn(x, 390), 3) {
						t.Errorf("la esquina superior de la hoja en x=%g no deja ver el marco: %v", x, got)
					}
				}
			}
			b.Parar()
		}
	}
}

// El lienzo móvil reserva las áreas seguras incluso con SetPadded(false). Solo
// extendemos el fondo; los controles conservan su posición y tamaño interactivos.
func TestElMarcoCubreLasAreasSegurasSinEstirarElDegradado(t *testing.T) {
	enMarco(t)
	tema.Elegir("traslucido")
	t.Cleanup(func() { tema.Elegir("") })
	for _, area := range []struct {
		pos          fyne.Position
		derecha, pie float32
	}{{fyne.NewPos(0, 24), 0, 34}, {fyne.NewPos(44, 0), 44, 34}, {fyne.NewPos(44, 0), 0, 16}, {fyne.NewPos(0, 0), 44, 16}} {
		segura := area.pos
		total := fyne.NewSize(480, 380)
		tam := fyne.NewSize(total.Width-segura.X-area.derecha, total.Height-segura.Y-area.pie)
		a := NuevoArmazon(contenidoDePrueba())
		a.Menu = NuevoLateral("Menú", nil)
		b := NuevaBarraSuite(traductorPrueba(t), nil, iconos.Mail)
		b.cabeceraMovilLimpia = false
		montado := b.Montar(a).(*fyne.Container)
		montado.Resize(tam)
		montado.Move(segura)
		m := montado.Layout.(*montaje)
		posBarra, tamBarra := b.Position(), b.Size()
		m.colocarFondo(tam, segura, total)
		if b.Position() != posBarra || b.Size() != tamBarra {
			t.Fatal("extender el fondo ha movido los controles")
		}
		for _, esc := range []float32{2, 3} {
			img := pintaA(t, esc, total.Width, total.Height, montado)
			for _, p := range []fyne.Position{{X: 1, Y: 1}, {X: 240, Y: 1}, {X: 478, Y: 1}, {X: 1, Y: 378}, {X: 240, Y: 378}, {X: 478, Y: 378}} {
				quiero := m.marco.fondo.colorEn(p.X-segura.X, tam.Width)
				if got := px(img, int(p.X*esc), int(p.Y*esc)); !cercaDe(got, quiero, 3) {
					t.Errorf("área segura %v ×%g en %v: %v, quiero %v", segura, esc, p, got, quiero)
				}
			}
		}
		tema.ElegirForma("carril")
		montado.Refresh()
		if m.marco.fondo.degradado.Visible() || m.laterales[0].Visible() || m.laterales[1].Visible() {
			t.Error("al elegir Carril sigue pintado el marco exterior")
		}
		tema.ElegirForma("marco")
		b.Parar()
	}
}

// El relleno testigo es ajeno al tema: un inset sin pintar no puede confundirse
// con el fondo del canvas. Las referencias son la barra sobre bg y el borde real
// de la hoja, no los colores ni los rectángulos de prolongación bajo prueba.
func TestCarrilProlongaLaBarraSobreElAreaSegura(t *testing.T) {
	tema.ElegirForma("carril")
	tema.ElegirColor("app")
	tema.ElegirApp(iconos.Mail.Clave()) // el de su barra: el carril se pinta antes de montarla
	antes := tactilDePrueba
	tactil := true
	tactilDePrueba = &tactil
	t.Cleanup(func() {
		tactilDePrueba = antes
		tema.Elegir("")
		tema.ElegirColor("")
		tema.ElegirApp("")
		tema.FormaDeLosGuardianes()
	})
	for _, variante := range []string{"claro", "oscuro", "traslucido"} {
		for _, navegacion := range []string{"sin-menu", "menu", "iconos"} {
			t.Run(fmt.Sprintf("%s/%s", variante, navegacion), func(t *testing.T) {
				tactil = true
				tema.Elegir(variante)
				v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
				var contenido fyne.CanvasObject = NuevoFondoSuite(v)
				if navegacion != "sin-menu" {
					a := NuevoArmazon(canvas.NewRectangle(color.NRGBA{}))
					a.SinBarraMovil = true
					if navegacion == "menu" {
						a.Menu = NuevoLateral("Menú", nil)
					} else {
						carril := canvas.NewRectangle(tema.Color("rail", v))
						carril.SetMinSize(fyne.NewSize(64, 0))
						a.Carril = carril
					}
					contenido = a
				}
				b := NuevaBarraSuite(traductorPrueba(t), nil, iconos.Mail)
				defer b.Parar()
				montado := b.Montar(contenido).(*fyne.Container)
				m := montado.Layout.(*montaje)
				for _, area := range []struct {
					nombre       string
					tactil       bool
					total        fyne.Size
					pos          fyne.Position
					derecha, pie float32
				}{
					{"retrato", true, fyne.NewSize(390, 260), fyne.NewPos(0, 24), 0, 34},
					{"paisaje", true, fyne.NewSize(844, 240), fyne.NewPos(44, 0), 44, 21},
					{"ancho-tactil", true, fyne.NewSize(1060, 260), fyne.NewPos(44, 20), 28, 16},
					{"vuelta", true, fyne.NewSize(390, 260), fyne.NewPos(0, 24), 0, 34},
					{"escritorio", false, fyne.NewSize(1280, 240), fyne.NewPos(0, 0), 0, 0},
				} {
					tactil = area.tactil
					tam := fyne.NewSize(area.total.Width-area.pos.X-area.derecha, area.total.Height-area.pos.Y-area.pie)
					montado.Resize(tam)
					montado.Move(area.pos)
					posBarra, tamBarra, posContenido, tamContenido := b.Position(), b.Size(), contenido.Position(), contenido.Size()
					m.colocarFondo(tam, area.pos, area.total)
					if b.Position() != posBarra || b.Size() != tamBarra || contenido.Position() != posContenido || contenido.Size() != tamContenido {
						t.Fatal("prolongar el fondo ha movido o redimensionado los controles")
					}
					if m.marco.hoja.Visible() || m.marco.fondo.degradado.Visible() || m.marco.fondo.liso.Visible() {
						t.Fatal("Carril ha incorporado la hoja o el fondo de Marco")
					}
					for _, esc := range []float32{2, 3} {
						testigo := canvas.NewRectangle(magenta)
						testigo.Resize(area.total)
						img := pintaA(t, esc, area.total.Width, area.total.Height, testigo, montado)
						baseBarra := canvas.NewRectangle(tema.Color("bg", v))
						baseBarra.Resize(b.Size())
						barra := pintaA(t, esc, tam.Width, b.Size().Height, baseBarra, b)
						comprobar := func(que string, p fyne.Position, quiero color.NRGBA) {
							t.Helper()
							if quiero == magenta || quiero.A != 255 {
								t.Fatalf("la referencia de %s no contiene pintura opaca del tema: %v", que, quiero)
							}
							if got := px(img, int(p.X*esc), int(p.Y*esc)); !cercaDe(got, quiero, 3) {
								t.Errorf("%s a %v ×%g en %v: %v, quiero continuidad con %v", que, area.pos, esc, p, got, quiero)
							}
						}
						for _, x := range []float32{1, area.pos.X + 20, area.total.Width / 2, area.total.Width - 2} {
							xBarra := min(max(int((x-area.pos.X)*esc), 0), barra.Bounds().Dx()-1)
							quiero := px(barra, xBarra, int(esc))
							if area.pos.Y > 0 {
								comprobar("techo adaptativo", fyne.NewPos(x, 1), quiero)
							}
							if x < area.pos.X || x >= area.pos.X+tam.Width {
								comprobar("lateral de la cabecera", fyne.NewPos(x, area.pos.Y+1), quiero)
							}
						}
						for _, p := range []fyne.Position{
							{X: 1, Y: area.total.Height - 2},
							{X: area.pos.X + 32, Y: area.total.Height - 2},
							{X: area.total.Width / 2, Y: area.total.Height - 2},
							{X: area.total.Width - 2, Y: area.total.Height - 2},
							{X: 1, Y: area.pos.Y + b.Size().Height + (tam.Height-b.Size().Height)/2},
							{X: area.total.Width - 2, Y: area.pos.Y + b.Size().Height + (tam.Height-b.Size().Height)/2},
						} {
							x := min(max(int(p.X*esc), int(area.pos.X*esc)), int((area.pos.X+tam.Width)*esc)-1)
							y := min(int(p.Y*esc), int((area.pos.Y+tam.Height)*esc)-1)
							comprobar("borde de la hoja", p, px(img, x, y))
						}
						// Quince muestras opt-in: teléfono en dos orientaciones a ×2/×3
						// y escritorio a ×2, en las tres apariencias. Reutilizan el PNG
						// ya medido; el resto de la matriz sigue comprobándose sin exportar.
						if base := os.Getenv("SYTUE_CAPTURA_CROMO"); base != "" && navegacion == "menu" &&
							(area.nombre == "retrato" || area.nombre == "paisaje" || (area.nombre == "escritorio" && esc == 2)) {
							nombre := fmt.Sprintf("%s-carril-segura-%s-%s-x%g.png", filepath.Base(base), variante, area.nombre, esc)
							guardarEn(t, base, nombre, img)
							t.Logf("pintor=software forma=carril modo=%s ventana=%v segura=%v tactil=%v escala=%g captura=%s",
								variante, area.total, area.pos, area.tactil, esc, nombre)
						}
					}
				}
			})
		}
	}
}

func TestElArmazonNoDaAlturasNegativasConTecladoAlGirar(t *testing.T) {
	a := NuevoArmazon(contenidoDePrueba())
	a.Panel = contenidoDePrueba()
	a.Resize(fyne.NewSize(700, 20))
	r := test.WidgetRenderer(a).(*armazonRenderer)
	r.Layout(a.Size())
	for _, o := range []fyne.CanvasObject{a.Panel, a.Contenido} {
		if o.Size().Height < 0 || o.Size().Width < 0 {
			t.Errorf("con teclado y poca altura el armazón asigna un tamaño negativo: %v", o.Size())
		}
	}
}

// TestElArmazonConCarrilDeIconos: el ERP lleva en la web un carril de iconos y el menú en
// un cajón también en ancho (`.erp-rail` y `#erp-cajon` de ErpApp.tsx). El carril va a
// la izquierda, sobre el marco; la hoja empieza donde él acaba y flota como la de todos;
// el menú no ocupa sitio: sale encima con su velo, sin mover el contenido, y no se cierra
// solo en ancho. Por debajo de 768 el carril no se pinta y la hoja va a sangre.
//
// VISTO EN ROJO sin el ramo de `Carril` en Layout: el contenido empieza en 260, a la
// derecha de un menú que no tendría que verse.
func TestElArmazonConCarrilDeIconos(t *testing.T) {
	enMarco(t)
	const ancho, alto, anchoCarril = 1000, 600, 72
	antes := SinMovimiento
	SinMovimiento = true // el cajón, ya en su sitio
	t.Cleanup(func() { SinMovimiento = antes })
	cian := color.NRGBA{G: 255, B: 255, A: 255}
	carril, menu, contenido := canvas.NewRectangle(color.NRGBA{}), canvas.NewRectangle(cian), contenidoDePrueba()
	carril.SetMinSize(fyne.NewSize(anchoCarril, 0))
	menu.SetMinSize(fyne.NewSize(tema.AnchoLateral, 0))
	a := NuevoArmazon(contenido)
	a.Carril, a.Menu = carril, menu
	a.SinBarraMovil = true // como el ERP: el cajón lo abre su propio botón
	a.Resize(fyne.NewSize(ancho, alto))
	_ = test.WidgetRenderer(a)
	a.Refresh()

	marco := tema.Color("frame-from", tema.Claro)
	separa := tema.Forma("sheet-gap")
	hoja := fyne.NewSize(ancho-anchoCarril-separa, alto-separa)
	if contenido.Position() != fyne.NewPos(anchoCarril, 0) || contenido.Size() != hoja {
		t.Errorf("la hoja está en %v y mide %v; empieza donde acaba el carril, (%v, 0), y mide %v", contenido.Position(), contenido.Size(), anchoCarril, hoja)
	}
	if !carril.Visible() || carril.Size() != fyne.NewSize(anchoCarril, alto) || menu.Visible() {
		t.Errorf("en ancho se ve el carril (%v, %v) y el menú, que es un cajón, no (%v)", carril.Visible(), carril.Size(), menu.Visible())
	}
	img := pinta(t, ancho, alto, a)
	mira(t, img, "el carril deja ver el marco", anchoCarril/2, 300, marco)
	mira(t, img, "la esquina de la hoja es del marco", anchoCarril+1, 1, marco)
	mira(t, img, "el centro de la hoja es el contenido", 500, 300, magenta)

	a.AbrirCajon()
	if !a.CajonAbierto || !menu.Visible() || menu.Position() != fyne.NewPos(0, 0) || menu.Size() != fyne.NewSize(tema.AnchoLateral, alto) {
		t.Errorf("el cajón abierto está en %v y mide %v (visible %v): sale desde el borde, sobre el carril", menu.Position(), menu.Size(), menu.Visible())
	}
	if contenido.Position() != fyne.NewPos(anchoCarril, 0) || contenido.Size() != hoja {
		t.Errorf("abrir el cajón ha movido la hoja a %v (%v)", contenido.Position(), contenido.Size())
	}
	a.Resize(fyne.NewSize(ancho+100, alto))
	if !a.CajonAbierto {
		t.Error("con carril el cajón no se cierra solo en ancho: es su menú también ahí")
	}
	a.CerrarCajon()

	a.Resize(fyne.NewSize(360, alto))
	a.Refresh()
	if carril.Visible() || contenido.Position() != fyne.NewPos(0, 0) || contenido.Size() != fyne.NewSize(360, alto) {
		t.Errorf("a 360 el carril de escritorio se ve (%v) y la hoja está en %v con %v; con SinBarraMovil va a sangre", carril.Visible(), contenido.Position(), contenido.Size())
	}
}

// TestMontarPintaLaHojaDeLoQueNoTraeArmazon: el Hub, los editores y la página «Iniciar
// sesión» no tienen armazón, así que la hoja se la pone Montar: separada de los tres
// bordes (sin menú a su izquierda, también de ese) o a sangre, que es como la piden los
// editores. Con armazón no la pinta: es suya.
//
// VISTO EN ROJO con `armazonEn` devolviendo siempre nil: con armazón el contenido
// arranca a 10 px del borde y salen dos hojas.
func TestMontarPintaLaHojaDeLoQueNoTraeArmazon(t *testing.T) {
	conPetroleoClaro(t)
	enMarco(t)
	const ancho, alto = 1000, 500
	marco := tema.Color("frame-from", tema.Claro)
	monta := func(b *BarraSuite, contenido fyne.CanvasObject) (fyne.CanvasObject, float32) {
		t.Cleanup(b.Parar)
		m := b.Montar(contenido)
		m.Resize(fyne.NewSize(ancho, alto))
		return m, AltoBarraSuite()
	}

	// Sin armazón: la hoja, con su separación.
	contenido := contenidoDePrueba()
	m, barra := monta(NuevaBarraSuite(traductorPrueba(t), nil, iconos.One), contenido)
	img := pinta(t, ancho, alto, m)
	if got := contenido.Position(); got != fyne.NewPos(10, barra) {
		t.Errorf("sin menú la hoja empieza en %v y se separa 10 del borde izquierdo: (10, %v)", got, barra)
	}
	if got := contenido.Size(); got != fyne.NewSize(ancho-20, alto-barra-10) {
		t.Errorf("la hoja mide %v y quiero %v", got, fyne.NewSize(ancho-20, alto-barra-10))
	}
	mira(t, img, "a la izquierda de la hoja, el marco", 5, 300, marco)
	mira(t, img, "la esquina de la hoja es del marco", 11, barra+1, marco)
	mira(t, img, "dentro, el contenido", 500, 300, magenta)

	// A sangre, como los editores: todo el sitio, con las cuatro esquinas.
	sangre := contenidoDePrueba()
	m, barra = monta(NuevaBarraSuite(traductorPrueba(t), nil, iconos.Docs).ConHojaASangre(), sangre)
	img = pinta(t, ancho, alto, m)
	if got := sangre.Position(); got != fyne.NewPos(0, barra) || sangre.Size() != fyne.NewSize(ancho, alto-barra) {
		t.Errorf("a sangre la hoja ocupa %v %v y quiero todo lo de debajo de la barra", got, sangre.Size())
	}
	mira(t, img, "a sangre, la esquina de arriba es del marco", 1, barra+1, marco)
	mira(t, img, "a sangre, la esquina de abajo es recta y de contenido", 1, alto-2, magenta)

	// Con armazón, la hoja es suya: Montar le da todo el sitio y no pinta nada.
	arm := NuevoArmazon(contenidoDePrueba())
	arm.Menu = NuevoLateral("Menú", nil)
	m, barra = monta(NuevaBarraSuite(traductorPrueba(t), nil, iconos.Mail), container.NewStack(arm))
	pinta(t, ancho, alto, m)
	if got := arm.Position(); got.X != 0 || arm.Size().Width != ancho {
		t.Errorf("con armazón el contenido va de %v con %v de ancho y quiero de lado a lado", got, arm.Size().Width)
	}
	if got := arm.Contenido.Position().X; got != tema.AnchoLateral {
		t.Errorf("la hoja del armazón empieza en x=%v y quiero donde acaba el menú, %v", got, tema.AnchoLateral)
	}
	_ = barra
}

// TestLaBarraEsParteDelMarco: en Marco la barra superior es de color de lado a lado, a
// cualquier ancho —la barra y el menú son un solo marco—, sin línea de abajo y con el
// buscador en velo oscuro. Es la misma barra entera de color que Carril lleva por debajo
// de 768.
//
// VISTO EN ROJO sin `tema.EsMarco()` en el corte de `Layout`: a 1440 la barra pinta
// `topbar-bg` fuera de la esquina de marca.
func TestLaBarraEsParteDelMarco(t *testing.T) {
	enMarco(t)
	b := barraPrueba(t)
	img := pinta(t, anchoPrueba, 120, b)
	marco := tema.Color("frame-from", tema.Claro)
	mira(t, img, "la barra, fuera de la esquina de marca", tema.AnchoLateral+4, 4, marco)
	mira(t, img, "la barra, junto al borde derecho", anchoPrueba-3, 4, marco)
	mira(t, img, "la barra no lleva línea de abajo", tema.AnchoLateral+4, AltoBarraSuite()-0.5, marco)
	if !b.buscador.campo.EnCarril {
		t.Error("el buscador de la barra de Marco va en velo, como el de la barra estrecha")
	}
	// Los botones de la barra son `rounded-control`: 8 px en Marco (estilos modernized).
	if got, quiero := b.avisos.boton.Radio, tema.Forma("radius-control"); got != quiero || quiero != 8 {
		t.Errorf("la campana redondea %v y `rounded-control` en Marco es %v (8)", got, quiero)
	}
}

// TestLasCabecerasDeMarcoNoLlevanFiletes mide las dos rayas decorativas que se
// retiraron de Marco: el divisor de la cuenta y el filete de la barra móvil. En Carril
// siguen pintadas. Se cambia la forma en caliente, sin mover los controles, y se
// compara el píxel de la raya con el fondo contiguo a varias escalas de dispositivo.
func TestLasCabecerasDeMarcoNoLlevanFiletes(t *testing.T) {
	tactilAntes := tactilDePrueba
	t.Cleanup(func() {
		tactilDePrueba = tactilAntes
		tema.Elegir("")
		tema.FormaDeLosGuardianes()
	})
	for _, variante := range []string{"claro", "traslucido", "oscuro"} {
		tema.Elegir(variante)
		for _, ancho := range []float32{390, 1280} {
			tactil := ancho == 390
			tactilDePrueba = &tactil
			b := barraPruebaA(t, ancho)
			b.cabeceraMovilLimpia = false
			b.Refresh()
			r := test.WidgetRenderer(b).(*barraSuiteRenderer)
			movil := NuevaBarraMovil()
			movil.AlMenu = func() {}
			movil.Move(fyne.NewPos(0, AltoBarraSuite()))
			movil.Resize(fyne.NewSize(ancho, MedidaBarraMovil().Height))
			antesPos, antesTam := r.divisor.Position(), r.divisor.Size()
			for _, esc := range []float32{1.25, 2, 3} {
				for _, forma := range []string{"marco", "carril", "marco"} {
					tema.ElegirForma(forma)
					b.Refresh()
					movil.Refresh()
					img := pintaA(t, esc, ancho, AltoBarraSuite()+MedidaBarraMovil().Height, b, movil)
					p, tam := r.divisor.Position(), r.divisor.Size()
					if p != antesPos || tam != antesTam {
						t.Errorf("%s %s %g: ocultar la raya ha movido el divisor de %v/%v a %v/%v", variante, forma, ancho,
							antesPos, antesTam, p, tam)
					}
					x := int((p.X + tam.Width/2) * esc)
					divisor, fondoBarra := px(img, x, int((p.Y+tam.Height/2)*esc)), px(img, x, 0)
					x = int(ancho / 2 * esc)
					ultima := int(math.Round(float64((movil.Position().Y+movil.Size().Height)*esc))) - 1
					filete := px(img, x, ultima)
					papel := px(img, x, int((movil.Position().Y+movil.Size().Height/2)*esc))
					for _, c := range []struct {
						nombre         string
						pintado, fondo color.NRGBA
					}{{"divisor de cuenta", divisor, fondoBarra}, {"filete móvil", filete, papel}} {
						iguales := cerca(c.pintado, c.fondo)
						if iguales != (forma == "marco") {
							t.Errorf("%s %s %g a ×%g: %s pinta %v sobre %v; Marco lo deja continuo y Carril conserva la raya",
								variante, forma, ancho, esc, c.nombre, c.pintado, c.fondo)
						}
					}
				}
			}
		}
	}
}

// TestElPuntoDeAvisoLlevaAroSobreLaBarraDeColor: sobre la barra de color el punto de la
// campana lleva un aro blanco, como una muestra de color. Se mide en los tres colores de
// la suite —con «el de cada app», en Mail, cuyo carril es ROJO, y en Drive— y en los tres
// modos: el punto contra su aro y el aro contra la barra, los dos a 3:1 (WCAG 1.4.11).
//
// VISTO EN ROJO con el rojo claro sin aro (el de antes): en cobalto queda a 2,6:1 de la
// barra, y en el de Mail, rojo sobre rojo.
func TestElPuntoDeAvisoLlevaAroSobreLaBarraDeColor(t *testing.T) {
	t.Cleanup(func() { tema.Elegir(""); tema.ElegirColor(""); tema.ElegirApp("") })
	enMarco(t)
	for _, c := range []struct{ color, app string }{{"", ""}, {"cobalto", ""}, {"app", "mail"}, {"app", "drive"}, {"app", "calendar"}} {
		tema.ElegirColor(c.color)
		tema.ElegirApp(c.app)
		for _, variante := range []string{"claro", "oscuro", "traslucido"} {
			tema.Elegir(variante)
			v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
			punto, aro := colorPuntoAviso(v, true)
			// La barra: los dos extremos del marco, que en el traslúcido es un degradado.
			for _, barra := range []color.NRGBA{tema.Color("frame-from", v), tema.Color("frame-to", v)} {
				if r := contraste(punto, aro); r < 3 {
					t.Errorf("%s %s %s: el punto contrasta %.2f:1 con su aro", c.color, c.app, variante, r)
				}
				if r := contraste(aro, barra); r < 3 {
					t.Errorf("%s %s %s: el aro contrasta %.2f:1 con la barra %v", c.color, c.app, variante, r, barra)
				}
			}
		}
	}
}

// TestElAvatarLlevaAroSobreLaBarraDeColor: el disco de la persona puede ser del tono de
// la barra, así que sobre la de color lleva el aro del texto del carril
// (`sytue-aro-carril` en AccountMenu.tsx); sobre la barra clara, no.
//
// VISTO EN ROJO sin el `esconder` del Refresh: el aro sale también en la barra clara.
func TestElAvatarLlevaAroSobreLaBarraDeColor(t *testing.T) {
	b := nuevoBotonAvatar("Ana Ruiz", "Cuenta", nil)
	r := test.WidgetRenderer(b).(*botonAvatarRenderer)
	b.Resize(b.MinSize())
	if r.anillo.Visible() {
		t.Error("sobre la barra clara el avatar no lleva aro")
	}
	b.carril = true
	b.Refresh()
	disco := MedidaAvatar(AvatarXS)
	if !r.anillo.Visible() || r.anillo.Size().Width != disco.Width+2*AroCarril {
		t.Errorf("sobre la barra de color el aro mide %v y se ve=%v; quiero el disco (%v) más %v por lado",
			r.anillo.Size(), r.anillo.Visible(), disco, AroCarril)
	}
	if quiero := tema.Color("sidebar-fg", tema.Claro); r.anillo.FillColor != quiero {
		t.Errorf("el aro es %v; quiero el texto del carril, %v", r.anillo.FillColor, quiero)
	}
}

// TestLaTeselaVaSobrePlacaBlancaConElColorDeCadaApp: con «el de cada app» el carril es
// del color de la propia tesela del producto, y la tesela va sobre una placa blanca
// redondeada, como el logo de una organización. Con los otros colores no la lleva.
func TestLaTeselaVaSobrePlacaBlancaConElColorDeCadaApp(t *testing.T) {
	conPetroleoClaro(t)
	b := barraPrueba(t)
	r := test.WidgetRenderer(b.marca).(*marcaBarraRenderer)
	if !r.placa.Hidden {
		t.Error("con el color de la casa la tesela no lleva placa")
	}
	tema.ElegirColor("app")
	b.marca.Refresh()
	if r.placa.Hidden || r.placa.FillColor != color.Color(color.NRGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Errorf("con «el de cada app» la tesela va sobre placa blanca: oculta=%v, color=%v", r.placa.Hidden, r.placa.FillColor)
	}
	if got, quiero := r.placa.Size().Width, iconos.MarcaMD+2*RebordePlacaMarca; got != quiero {
		t.Errorf("la placa mide %v y son la tesela y su `p-0.5`: %v", got, quiero)
	}
}

// TestElMenuLlevaVeloYBarraEnLasDosFormas: el ítem del menú sigue los tokens de su forma
// (`rounded-nav`: 12 en Marco modernized y 6 en Carril; `--sytue-nav-pad`: 12 en Marco y
// 10 en Carril), con el velo del menú, su texto (`--sytue-nav-active-*`) y la barra de
// «estás aquí» de 3 px en las dos formas. El botón usa `rounded-control` (8 en Marco, 4
// en Carril).
func TestElMenuLlevaVeloYBarraEnLasDosFormas(t *testing.T) {
	for _, forma := range []struct {
		nombre                         string
		activo                         Peso
		radioNav, navPad, radioControl float32
	}{
		{"marco", SemiNegrita, tema.RadioXL, 12, tema.RadioLG},
		{"carril", Medio, tema.RadioMD, 10, tema.RadioSM},
	} {
		tema.ElegirForma(forma.nombre)
		t.Cleanup(tema.FormaDeLosGuardianes)
		f := NuevaFilaLateral("Recibidos", iconoFalso(), nil)
		f.Activa = true
		m := MedidaFilaLateral(f)
		f.Resize(fyne.NewSize(AnchoUtilMenu, m.Height))
		r := test.WidgetRenderer(f).(*filaRenderer)
		f.Refresh()
		if got := f.radio(); got != forma.radioNav || r.caja.radio != forma.radioNav {
			t.Errorf("%s: la fila redondea %v (caja %v) y `rounded-nav` son %v", forma.nombre, got, r.caja.radio, forma.radioNav)
		}
		if RellenoNav() != forma.navPad {
			t.Errorf("%s: el relleno del ítem es %v y `--sytue-nav-pad` son %v", forma.nombre, RellenoNav(), forma.navPad)
		}
		if f.Icono.Position().X != RellenoNav() {
			t.Errorf("%s: el icono empieza en x=%v y quiero el relleno del ítem, %v", forma.nombre, f.Icono.Position().X, RellenoNav())
		}
		if r.barra == nil || r.barra.Hidden || r.barra.Size().Width != 3 || AnchoSenal() != 3 {
			t.Errorf("%s: el ítem activo lleva su barra de «estás aquí» de 3 px", forma.nombre)
		}
		fondo, texto := f.colores(tema.Claro)
		if fondo != tema.Color("nav-active-bg", tema.Claro) || texto != tema.Color("nav-active-fg", tema.Claro) {
			t.Errorf("%s: el activo pinta %v con texto %v y son `nav-active-bg` y `nav-active-fg`", forma.nombre, fondo, texto)
		}
		if PesoNavActivo() != forma.activo {
			t.Errorf("%s: el activo pesa %v y `--sytue-nav-active-weight` pide %v", forma.nombre, PesoNavActivo(), forma.activo)
		}
		// Los botones: `rounded-control`.
		b := NuevoBoton("Redactar", nil)
		rb := test.WidgetRenderer(b).(*botonRenderer)
		if radioTalla(b.Talla) != forma.radioControl || rb.caja.radio != forma.radioControl {
			t.Errorf("%s: el botón redondea %v y son %v px", forma.nombre, rb.caja.radio, forma.radioControl)
		}
	}
}

// TestElIconoDeLaFilaSigueAlRotulo: el icono de un destino del menú lleva la tinta de su
// rótulo —atenuada en reposo, clara al pasar y en el activo—, que es lo que hace
// `currentColor` en la web. La app lo pasa ya hecho, con una tinta fija: la fila lo
// encuentra por su primitiva (`iconos.De`). Uno que no es del menú no se toca.
//
// VISTO EN ROJO sin el teñido en el `Refresh` de la fila: al pasar el puntero el icono
// se queda atenuado.
func TestElIconoDeLaFilaSigueAlRotulo(t *testing.T) {
	v := tema.Claro
	d := iconos.Trazo(iconos.Buscar, GlifoMenu, "sidebar-fg-muted", v)
	if iconos.De(d.Objeto()) != d || iconos.De(canvas.NewRectangle(magenta)) != nil {
		t.Fatal("`iconos.De` no devuelve el dibujo de su primitiva, o se lo inventa")
	}
	f := NuevaFilaLateral("Recibidos", d.Objeto(), nil)
	f.Resize(fyne.NewSize(AnchoUtilMenu, MedidaFilaLateral(f).Height))
	test.WidgetRenderer(f)
	f.Refresh()
	tinta := d.Tinta
	if got := tinta(); got != tema.Color("sidebar-fg-muted", v) {
		t.Errorf("en reposo el icono lleva %v y es la tinta atenuada", got)
	}
	f.MouseIn(nil)
	if got := tinta(); got != tema.Color("sidebar-fg", v) {
		t.Errorf("al pasar el puntero el icono lleva %v y es `sidebar-fg`", got)
	}
	f.MouseOut()
	f.Activa = true
	f.Refresh()
	if got := tinta(); got != tema.Color("nav-active-fg", v) {
		t.Errorf("en el activo el icono lleva %v y es la tinta del activo", got)
	}
	// Un icono con color propio —el de un calendario, una estrella— no es del menú.
	propio := iconos.TrazoConTinta(iconos.Buscar, GlifoMenu, magenta)
	g := NuevaFilaLateral("Personal", propio.Objeto(), nil)
	g.Resize(fyne.NewSize(AnchoUtilMenu, MedidaFilaLateral(g).Height))
	test.WidgetRenderer(g)
	g.Refresh()
	if got := propio.Tinta(); got != magenta {
		t.Errorf("la fila ha teñido de %v un icono con color propio", got)
	}
}

// TestLosTitulosDeLaHoja: los títulos pesan lo mismo dentro y fuera de la hoja y en las dos
// formas —seminegra, 600— y van al cuerpo de la escala, de `--text-3xl` a `--text-lg`
// (`--sytue-title-scale: 1`). La jerarquía la da el tamaño, no el grosor. Hasta el ADR 0092
// Marco los subía un 10 % y un escalón de peso (800 y 700), con una cara ExtraBold que la
// familia de la interfaz ya no tiene.
func TestLosTitulosDeLaHoja(t *testing.T) {
	bases := []tema.Escalon{tema.Texto3XL, tema.Texto2XL, tema.TextoXL, tema.TextoLG}
	comprobar := func(forma string) {
		for i, base := range bases {
			if got := EscalonTitulo(i + 1); got != base {
				t.Errorf("%s, h%d: %v y quiero %v", forma, i+1, got, base)
			}
			if got := PesoTitulo(i + 1); got != SemiNegrita {
				t.Errorf("%s, h%d: pesa %v y los títulos son 600", forma, i+1, got)
			}
		}
	}
	comprobar("Carril")
	enMarco(t)
	comprobar("Marco")
	// IBM Plex Sans acaba en 700: quien pida el 800 recibe la negra, no una cara inventada.
	if ExtraNegrita.Cara() != Negrita.Cara() || ExtraNegrita.Cara() != tema.ExtraNegra {
		t.Error("el 800 se pinta con la negra: la familia de la interfaz no tiene ExtraBold")
	}
}

// TestLaFilaDeListaEnMarco: la fila de `ListItem` es en Marco (estilos modernized) dos
// píxeles más alta por arriba y por abajo, sin barra a la izquierda, y su velo —el de la
// elegida o el del cursor— un bloque de esquina 8 (`--radius-row`) que se separa 8 de los
// bordes. En Carril, lo de siempre.
func TestLaFilaDeListaEnMarco(t *testing.T) {
	velo, barra := canvas.NewRectangle(magenta), canvas.NewRectangle(magenta)
	ColocarVeloFila(velo, barra, 300, 50)
	if BarraFila() != 2 || RellenoYFila() != AltoFila || InicioFila() != 2+MargenFila ||
		velo.Position().X != 0 || velo.Size().Width != 300 || velo.CornerRadius != 0 || barra.Hidden || barra.Size().Width != 2 {
		t.Errorf("Carril: barra %v, relleno %v, inicio %v, velo en %v de %v con radio %v",
			BarraFila(), RellenoYFila(), InicioFila(), velo.Position().X, velo.Size().Width, velo.CornerRadius)
	}
	carril := MedidaFilaLista(true, 0)
	enMarco(t)
	ColocarVeloFila(velo, barra, 300, 50)
	if BarraFila() != 0 || RellenoYFila() != AltoFila+2 || InicioFila() != MargenFila ||
		velo.Position().X != 8 || velo.Size().Width != 284 || velo.CornerRadius != tema.RadioLG || !barra.Hidden {
		t.Errorf("Marco: barra %v, relleno %v, inicio %v, velo en %v de %v con radio %v",
			BarraFila(), RellenoYFila(), InicioFila(), velo.Position().X, velo.Size().Width, velo.CornerRadius)
	}
	if got := MedidaFilaLista(true, 0); got != carril+4 {
		t.Errorf("la fila mide %v en Marco y %v en Carril: tienen que ser cuatro píxeles más", got, carril)
	}
	if got, quiero := AltoFilaTabla(), 2*(AltoCelda+2)+tema.TextoBase.Linea+tema.Borde; got != quiero {
		t.Errorf("la fila de tabla mide %v y en Marco son %v", got, quiero)
	}
}

// TestLaTarjetaDeRecursoEsNeutraEnLasDosFormas: una tarjeta que dice su tono (`Card` con
// `tone`) es un panel como las demás —superficie blanca, tinta del texto y su filete—, en
// Marco igual que en Carril, y su esquina sigue `rounded-card` (12 en Marco modernized,
// 8 en Carril). El color del recurso va en su icono (`TonoSolido`), no en la tarjeta.
// Solo `Solida` la rellena, y eso lo pide quien la construye, no la forma.
func TestLaTarjetaDeRecursoEsNeutraEnLasDosFormas(t *testing.T) {
	v := tema.Claro
	for _, forma := range []struct {
		nombre string
		radio  float32
	}{{"carril", tema.RadioLG}, {"marco", tema.RadioXL}} {
		tema.ElegirForma(forma.nombre)
		t.Cleanup(tema.FormaDeLosGuardianes)
		panel, recurso := NuevaTarjeta("Resumen", nil), NuevaTarjeta("Resumen", nil)
		recurso.Tono = TarjetaVioleta
		for nombre, x := range map[string]*Tarjeta{"sin tono": panel, "con tono": recurso} {
			if x.rolFondo() != "surface" || x.ColorTexto(v) != tema.Color("text", v) || x.borde(v).A == 0 {
				t.Errorf("%s, %s: pinta `%s`, tinta %v y borde %v; quiero el panel blanco con su filete",
					forma.nombre, nombre, x.rolFondo(), x.ColorTexto(v), x.borde(v))
			}
		}
		if radioTarjeta() != forma.radio {
			t.Errorf("%s: `rounded-card` son %v y sale %v", forma.nombre, forma.radio, radioTarjeta())
		}
		solida := NuevaTarjeta("Resumen", nil)
		solida.Tono, solida.Solida = TarjetaVioleta, true
		if solida.rolFondo() != "card-solid-violet" || solida.ColorTexto(v) != tema.Color("on-card-solid-violet", v) {
			t.Errorf("%s: la tarjeta sólida pinta `%s`; quiero el relleno de su tono", forma.nombre, solida.rolFondo())
		}
	}
}

// TestElMarcoEsDeUnSoloColor: el marco del traslúcido fue un degradado horizontal del
// primario, de lado a lado de la ventana, y las máscaras de la hoja pintaban en cada
// esquina el color que el degradado tenía AHÍ. Desde el ADR 0092 es de un color en los tres
// temas —`--sytue-frame-from` y `--sytue-frame-to` valen lo mismo—, así que el degradado ni
// se genera y cualquier punto del marco es ese color. La maquinaria sigue leyendo los dos
// tokens: si una paleta vuelve a separarlos, este test lo dice antes que una captura.
func TestElMarcoEsDeUnSoloColor(t *testing.T) {
	enMarco(t)
	t.Cleanup(func() { tema.Elegir("") })
	for _, nombre := range []string{"claro", "oscuro", "traslucido"} {
		tema.Elegir(nombre)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		f := nuevoFondoMarco()
		f.pintar(v)
		desde, hasta := tema.Color("frame-from", v), tema.Color("frame-to", v)
		if desde != hasta || desde.A != 0xff {
			t.Errorf("en %s el marco va de %v a %v: es de un solo color, opaco (ADR 0092)", nombre, desde, hasta)
		}
		if f.degradado.Visible() || !f.liso.Visible() {
			t.Errorf("en %s el marco es de un color: sobra el degradado", nombre)
		}
		for _, x := range []float32{0, 500, 1000} {
			if c := f.colorEn(x, 1000); c != desde {
				t.Errorf("en %s el marco pinta %v a %v de su borde y es %v de lado a lado", nombre, c, x, desde)
			}
		}
	}
	if tokens.EsCarril() {
		t.Fatal("el test no está en Marco")
	}
}

// En móvil a sangre (< 768 px), igual que `rounded-b-none` en la web, las esquinas
// inferiores de la hoja son rectas: el contenido opaco llega hasta el borde inferior
// sin muescas del marco, sin añadir huecos ni sombras.
// SYTUE_CAPTURA_DIR guarda los seis retratos de 390 px, a ×2, con el helper común.
func TestLasEsquinasInferioresDeMarcoMovil(t *testing.T) {
	enMarco(t)
	tactilAntes, tactil := tactilDePrueba, true
	tactilDePrueba = &tactil
	t.Cleanup(func() {
		tactilDePrueba = tactilAntes
		tema.Elegir("")
		tema.ElegirColor("")
		tema.ElegirApp("")
	})
	const alto float32 = 420
	for _, variante := range []string{"claro", "oscuro", "traslucido"} {
		for _, ancho := range []float32{320, 390} {
			for _, tipo := range []string{"armazon", "editor"} {
				t.Run(fmt.Sprintf("%s-%s-%g", variante, tipo, ancho), func(t *testing.T) {
					tema.Elegir(variante)
					tema.ElegirColor("petroleo")
					var contenido fyne.CanvasObject = contenidoDePrueba()
					var a *Armazon
					if tipo == "armazon" {
						a = NuevoArmazon(contenido)
						a.Menu = NuevoLateral("Menú", nil)
						contenido = a
					}
					b := NuevaBarraSuite(traductorPrueba(t), nil, iconos.Mail)
					t.Cleanup(b.Parar)
					montado := b.Montar(contenido).(*fyne.Container)
					montado.Resize(fyne.NewSize(ancho, alto))
					m := montado.Layout.(*montaje).marco
					if a != nil {
						m = test.WidgetRenderer(a).(*armazonRenderer).marco
					}
					for _, sombra := range m.sombra.teselas {
						if sombra.Visible() {
							t.Error("a sangre no añade sombra al pie")
						}
					}
					for _, esc := range []float32{1, 2, 3} {
						img := pintaA(t, esc, ancho, alto, montado)
						izquierda := m.hoja.Position().X
						for _, x := range []float32{izquierda + 1, ancho - 2} {
							if got := px(img, int(x*esc), int((alto-2)*esc)); !cercaDe(got, magenta, 3) {
								t.Errorf("×%g esquina inferior recta x=%g: %v, quiero contenido %v", esc, x, got, magenta)
							}
						}
						// El centro del pie y el lateral inferior también son contenido.
						for _, p := range []fyne.Position{{X: ancho / 2, Y: alto - 2}, {X: izquierda + 16, Y: alto - 2}, {X: izquierda + 1, Y: alto - 17}} {
							if got := px(img, int(p.X*esc), int(p.Y*esc)); !cercaDe(got, magenta, 3) {
								t.Errorf("×%g se perdió contenido en %v: %v", esc, p, got)
							}
						}
						if ancho == 390 && esc == 2 {
							guardar(t, fmt.Sprintf("marco-inferior-%s-%s.png", tipo, variante), img)
						}
					}
				})
			}
		}
	}
}

// TestTodasLasAppsNativasCompartenMargenDeHojaEnMarco asegura que Docus, Calcus, Diapos y
// CertiPDF usan exactamente los mismos márgenes de hoja (`sheet-gap` = 10 en >= 768 y 0 en
// < 768) que el Hub, Mail o Calendar, sin que ningún `cmd/*/main.go` vuelva a pedir sangre.
func TestTodasLasAppsNativasCompartenMargenDeHojaEnMarco(t *testing.T) {
	conPetroleoClaro(t)
	enMarco(t)

	entradas, err := filepath.Glob(filepath.Join("..", "cmd", "*", "main.go"))
	if err != nil || len(entradas) == 0 {
		t.Fatalf("no se encontraron cmd/*/main.go: %v (%d)", err, len(entradas))
	}
	// Y donde ha ido a parar lo de cada `main` que ya es una sección: `secciones/<app>` y
	// el esqueleto común (`apps/fyne/conjunto`).
	for _, patron := range []string{filepath.Join("..", "secciones", "*", "*.go"), filepath.Join("..", "conjunto", "*.go")} {
		mas, err := filepath.Glob(patron)
		if err != nil {
			t.Fatal(err)
		}
		entradas = append(entradas, mas...)
	}
	for _, ruta := range entradas {
		if strings.HasSuffix(ruta, "_test.go") {
			continue
		}
		fuente, err := os.ReadFile(ruta) //nolint:gosec // G304: rutas fijas del propio árbol
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(fuente), "ConHojaASangre") {
			t.Errorf("%s sigue llamando a ConHojaASangre(); toda la suite debe compartir sheet-gap en Marco", ruta)
		}
	}

	separa := tema.Forma("sheet-gap")
	if separa != 10 {
		t.Fatalf("sheet-gap = %v, quiero 10", separa)
	}
	const ancho, alto = 1280, 800
	barra := AltoBarraSuite()

	// Sin menú lateral: Hub, Docus, Calcus, Diapos, CertiPDF, Cast y Photos comparten (10, barra) y (ancho-20, alto-barra-10).
	for _, p := range []iconos.Producto{iconos.One, iconos.Docs, iconos.Sheets, iconos.Slides, iconos.PDF, iconos.Cast, iconos.Photos} {
		contenido := contenidoDePrueba()
		b := NuevaBarraSuite(traductorPrueba(t), nil, p)
		m := b.Montar(contenido)
		m.Resize(fyne.NewSize(ancho, alto))
		if got, quiero := contenido.Position(), fyne.NewPos(separa, barra); got != quiero {
			t.Errorf("%v en escritorio: pos = %v, quiero %v", p, got, quiero)
		}
		if got, quiero := contenido.Size(), fyne.NewSize(ancho-2*separa, alto-barra-separa); got != quiero {
			t.Errorf("%v en escritorio: tam = %v, quiero %v", p, got, quiero)
		}
		m.Resize(fyne.NewSize(390, 844))
		if got, quiero := contenido.Position(), fyne.NewPos(0, AltoBarraMovilCircular); got != quiero {
			t.Errorf("%v en móvil: pos = %v, quiero %v", p, got, quiero)
		}
		if got, quiero := contenido.Size(), fyne.NewSize(390, 844-AltoBarraMovilCircular); got != quiero {
			t.Errorf("%v en móvil: tam = %v, quiero %v", p, got, quiero)
		}
		b.Parar()
	}

	// Con menú lateral (Mail, Calendar): mismo margen derecho e inferior (`sheet-gap` = 10).
	for _, p := range []iconos.Producto{iconos.Mail, iconos.Calendar} {
		hoja := contenidoDePrueba()
		arm := NuevoArmazon(hoja)
		arm.Menu = NuevoLateral("Menú", nil)
		b := NuevaBarraSuite(traductorPrueba(t), nil, p)
		m := b.Montar(arm)
		m.Resize(fyne.NewSize(ancho, alto))
		if got, quiero := hoja.Position().X+hoja.Size().Width, ancho-separa; got != quiero {
			t.Errorf("%v borde derecho de la hoja = %v, quiero %v", p, got, quiero)
		}
		if got, quiero := arm.Position().Y+hoja.Position().Y+hoja.Size().Height, alto-separa; got != quiero {
			t.Errorf("%v borde inferior de la hoja = %v, quiero %v", p, got, quiero)
		}
		b.Parar()
	}
}

// TestElFondoDeLaHojaTieneNombreEnLasDosFormas: FondoHojaEn es el color de FondoHoja con un
// token que también existe en Carril, porque la tira que se funde en él lo busca después de
// cambiar de forma.
//
// EN ROJO, deducido leyendo y sin ejecutar: con `bg` a secas falla el traslúcido con el
// cromo de color, donde la hoja es `surface-raised`; con `sheet-bg`, entra en pánico en Carril.
func TestElFondoDeLaHojaTieneNombreEnLasDosFormas(t *testing.T) {
	t.Cleanup(func() { tema.ElegirCromo(""); tema.FormaDeLosGuardianes() })
	for _, forma := range []string{"marco", tokens.FormaCarril} {
		for _, cromo := range []string{tema.CromoPapel, ""} {
			tema.ElegirForma(forma)
			tema.ElegirCromo(cromo)
			for _, v := range []tema.Variante{tema.Claro, tema.Oscuro, tema.Translucido} {
				nombre := FondoHojaEn(v)
				if got, quiero := tema.Color(nombre, v), tema.Color(FondoHoja(), v); got != quiero {
					t.Errorf("%s/%s/%v: %q es %v y la hoja, %v", forma, cromo, v, nombre, got, quiero)
				}
				tema.ElegirForma(tokens.FormaCarril)
				_ = tema.Color(nombre, v) // el nombre guardado sigue valiendo en la otra forma
				tema.ElegirForma(forma)
			}
		}
	}
}
