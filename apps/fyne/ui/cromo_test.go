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
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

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

// contenidoDePrueba es un rectángulo opaco de un color que no es del tema: lo que una
// app pinta de lado a lado, esquinas incluidas.
var magenta = color.NRGBA{R: 255, B: 255, A: 255}

func contenidoDePrueba() *canvas.Rectangle { return canvas.NewRectangle(magenta) }

// mira compara un píxel, en px de CSS, con un color.
func mira(t *testing.T, img image.Image, que string, x, y float32, quiero color.NRGBA) {
	t.Helper()
	r, g, b, a := img.At(int(x*escala), int(y*escala)).RGBA()
	got := color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
	// Con holgura: lo que se distingue aquí —cromo, papel, contenido— está a cientos.
	if !cercaDe(got, quiero, 8) {
		t.Errorf("%s: en (%v, %v) pinta %v y quiero %v", que, x, y, got, quiero)
	}
}

// TestElContenidoVaASangre: el contenido de una app con menú empieza donde acaba el menú
// y llega a los tres bordes de la ventana, esquinas incluidas; en estrecho, ocupa todo lo
// de debajo de la barra móvil. El contenido es un rectángulo que pinta hasta sus esquinas.
func TestElContenidoVaASangre(t *testing.T) {
	conPetroleoClaro(t)
	const ancho, alto = 1000, 600
	a := NuevoArmazon(contenidoDePrueba())
	a.Menu = NuevoLateral("Menú", nil)
	a.Resize(fyne.NewSize(ancho, alto))
	_ = test.WidgetRenderer(a)
	a.Refresh()
	img := pinta(t, ancho, alto, a)
	x0 := tema.AnchoLateral
	mira(t, img, "el menú es del color del carril", 5, 300, tema.Color("sidebar-bg", tema.Claro))
	for que, p := range map[string]fyne.Position{
		"arriba a la izquierda": {X: x0 + 1, Y: 1}, "arriba a la derecha": {X: ancho - 2, Y: 1},
		"abajo a la izquierda": {X: x0 + 1, Y: alto - 2}, "abajo a la derecha": {X: ancho - 2, Y: alto - 2},
	} {
		mira(t, img, "la esquina de "+que+" es contenido", p.X, p.Y, magenta)
	}

	a.Resize(fyne.NewSize(600, alto))
	a.Refresh()
	img = pinta(t, 600, alto, a)
	for _, p := range []fyne.Position{{X: 1, Y: AltoBarraMovil + 1}, {X: 598, Y: AltoBarraMovil + 1}, {X: 1, Y: alto - 2}, {X: 598, Y: alto - 2}} {
		mira(t, img, "en estrecho, bajo la barra móvil", p.X, p.Y, magenta)
	}
}

// El relleno testigo es ajeno al tema: un inset sin pintar no puede confundirse
// con el fondo del canvas. Las referencias son la barra sobre bg y el borde real
// del contenido, no los colores ni los rectángulos de prolongación bajo prueba.
func TestLaBarraSeProlongaSobreElAreaSegura(t *testing.T) {
	if conRaza {
		t.Skip("barrido puro de píxeles sin concurrencia; corre en la pasada sin -race de validar-fyne-ui")
	}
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
							comprobar("borde del contenido", p, px(img, x, y))
						}
						// Quince muestras opt-in: teléfono en dos orientaciones a ×2/×3
						// y escritorio a ×2, en las tres apariencias. Reutilizan el PNG
						// ya medido; el resto de la matriz sigue comprobándose sin exportar.
						if base := os.Getenv("SYTUE_CAPTURA_CROMO"); base != "" && navegacion == "menu" &&
							(area.nombre == "retrato" || area.nombre == "paisaje" || (area.nombre == "escritorio" && esc == 2)) {
							nombre := fmt.Sprintf("%s-segura-%s-%s-x%g.png", filepath.Base(base), variante, area.nombre, esc)
							guardarEn(t, base, nombre, img)
							t.Logf("pintor=software modo=%s ventana=%v segura=%v tactil=%v escala=%g captura=%s",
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
// la izquierda; el contenido empieza donde él acaba y va a sangre como el de todos; el menú no ocupa sitio: sale encima con su velo, sin mover el contenido, y no se cierra
// solo en ancho. Por debajo de 768 el carril no se pinta.
//
// VISTO EN ROJO sin el ramo de `Carril` en Layout: el contenido empieza en 260, a la
// derecha de un menú que no tendría que verse.
func TestElArmazonConCarrilDeIconos(t *testing.T) {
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

	hoja := fyne.NewSize(ancho-anchoCarril, alto)
	if contenido.Position() != fyne.NewPos(anchoCarril, 0) || contenido.Size() != hoja {
		t.Errorf("el contenido está en %v y mide %v; empieza donde acaba el carril, (%v, 0), y mide %v", contenido.Position(), contenido.Size(), anchoCarril, hoja)
	}
	if !carril.Visible() || carril.Size() != fyne.NewSize(anchoCarril, alto) || menu.Visible() {
		t.Errorf("en ancho se ve el carril (%v, %v) y el menú, que es un cajón, no (%v)", carril.Visible(), carril.Size(), menu.Visible())
	}
	img := pinta(t, ancho, alto, a)
	mira(t, img, "la esquina junto al carril es contenido", anchoCarril+1, 1, magenta)
	mira(t, img, "el centro es contenido", 500, 300, magenta)

	a.AbrirCajon()
	if !a.CajonAbierto || !menu.Visible() || menu.Position() != fyne.NewPos(0, 0) || menu.Size() != fyne.NewSize(tema.AnchoLateral, alto) {
		t.Errorf("el cajón abierto está en %v y mide %v (visible %v): sale desde el borde, sobre el carril", menu.Position(), menu.Size(), menu.Visible())
	}
	if contenido.Position() != fyne.NewPos(anchoCarril, 0) || contenido.Size() != hoja {
		t.Errorf("abrir el cajón ha movido el contenido a %v (%v)", contenido.Position(), contenido.Size())
	}
	a.Resize(fyne.NewSize(ancho+100, alto))
	if !a.CajonAbierto {
		t.Error("con carril el cajón no se cierra solo en ancho: es su menú también ahí")
	}
	a.CerrarCajon()

	a.Resize(fyne.NewSize(360, alto))
	a.Refresh()
	if carril.Visible() || contenido.Position() != fyne.NewPos(0, 0) || contenido.Size() != fyne.NewSize(360, alto) {
		t.Errorf("a 360 el carril de escritorio se ve (%v) y el contenido está en %v con %v; con SinBarraMovil ocupa la ventana", carril.Visible(), contenido.Position(), contenido.Size())
	}
}

// TestLosBotonesDeLaBarraLlevanLaEsquinaDeUnControl: son `rounded-control`, 4 px.
func TestLosBotonesDeLaBarraLlevanLaEsquinaDeUnControl(t *testing.T) {
	b := barraPrueba(t)
	if got, quiero := b.avisos.boton.Radio, tema.Forma("radius-control"); got != quiero || quiero != tema.RadioSM {
		t.Errorf("la campana redondea %v y `rounded-control` es %v (4)", got, quiero)
	}
}

// TestLasCabecerasLlevanSusFiletes mide las dos rayas de las cabeceras: el divisor de la
// cuenta y el filete de la barra móvil. Se compara el píxel de la raya con el fondo
// contiguo a varias escalas de dispositivo: si son iguales, la raya ha desaparecido.
func TestLasCabecerasLlevanSusFiletes(t *testing.T) {
	tactilAntes := tactilDePrueba
	t.Cleanup(func() {
		tactilDePrueba = tactilAntes
		tema.Elegir("")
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
			for _, esc := range []float32{1.25, 2, 3} {
				img := pintaA(t, esc, ancho, AltoBarraSuite()+MedidaBarraMovil().Height, b, movil)
				p, tam := r.divisor.Position(), r.divisor.Size()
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
					if cerca(c.pintado, c.fondo) {
						t.Errorf("%s %g a ×%g: %s pinta %v sobre %v; la raya no se ve",
							variante, ancho, esc, c.nombre, c.pintado, c.fondo)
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
	for _, c := range []struct{ color, app string }{{"", ""}, {"cobalto", ""}, {"app", "mail"}, {"app", "drive"}, {"app", "calendar"}} {
		tema.ElegirColor(c.color)
		tema.ElegirApp(c.app)
		for _, variante := range []string{"claro", "oscuro", "traslucido"} {
			tema.Elegir(variante)
			v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
			punto, aro := colorPuntoAviso(v, true)
			barra := tema.Color("sidebar-bg", v)
			if r := contraste(punto, aro); r < 3 {
				t.Errorf("%s %s %s: el punto contrasta %.2f:1 con su aro", c.color, c.app, variante, r)
			}
			if r := contraste(aro, barra); r < 3 {
				t.Errorf("%s %s %s: el aro contrasta %.2f:1 con la barra %v", c.color, c.app, variante, r, barra)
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

// TestElMenuLlevaVeloYBarra: el ítem del menú sigue los tokens de la suite (`rounded-nav`,
// 6; `--sytue-nav-pad`, 10), con el velo del menú, su texto (`--sytue-nav-active-*`) y la
// barra de «estás aquí» de 3 px. El botón usa `rounded-control`, 4.
func TestElMenuLlevaVeloYBarra(t *testing.T) {
	f := NuevaFilaLateral("Recibidos", iconoFalso(), nil)
	f.Activa = true
	m := MedidaFilaLateral(f)
	f.Resize(fyne.NewSize(AnchoUtilMenu, m.Height))
	r := test.WidgetRenderer(f).(*filaRenderer)
	f.Refresh()
	if got := f.radio(); got != tema.RadioMD || r.caja.radio != tema.RadioMD {
		t.Errorf("la fila redondea %v (caja %v) y `rounded-nav` son %v", got, r.caja.radio, tema.RadioMD)
	}
	if RellenoNav() != 10 {
		t.Errorf("el relleno del ítem es %v y `--sytue-nav-pad` son 10", RellenoNav())
	}
	if f.Icono.Position().X != RellenoNav() {
		t.Errorf("el icono empieza en x=%v y quiero el relleno del ítem, %v", f.Icono.Position().X, RellenoNav())
	}
	if r.barra == nil || r.barra.Hidden || r.barra.Size().Width != 3 || AnchoSenal() != 3 {
		t.Error("el ítem activo lleva su barra de «estás aquí» de 3 px")
	}
	fondo, texto := f.colores(tema.Claro)
	if fondo != tema.Color("nav-active-bg", tema.Claro) || texto != tema.Color("nav-active-fg", tema.Claro) {
		t.Errorf("el activo pinta %v con texto %v y son `nav-active-bg` y `nav-active-fg`", fondo, texto)
	}
	if PesoNavActivo() != Medio {
		t.Errorf("el activo pesa %v y `--sytue-nav-active-weight` pide %v", PesoNavActivo(), Medio)
	}
	// Los botones: `rounded-control`.
	b := NuevoBoton("Redactar", nil)
	rb := test.WidgetRenderer(b).(*botonRenderer)
	if radioTalla(b.Talla) != tema.RadioSM || rb.caja.radio != tema.RadioSM {
		t.Errorf("el botón redondea %v y son %v px", rb.caja.radio, tema.RadioSM)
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

// TestLosTitulosVanAlCuerpoDeLaEscala: los títulos pesan lo mismo en toda la suite
// —seminegra, 600— y van al cuerpo de la escala, de `--text-3xl` a `--text-lg`
// (`--sytue-title-scale: 1`). La jerarquía la da el tamaño, no el grosor (ADR 0092).
func TestLosTitulosVanAlCuerpoDeLaEscala(t *testing.T) {
	for i, base := range []tema.Escalon{tema.Texto3XL, tema.Texto2XL, tema.TextoXL, tema.TextoLG} {
		if got := EscalonTitulo(i + 1); got != base {
			t.Errorf("h%d: %v y quiero %v", i+1, got, base)
		}
		if got := PesoTitulo(i + 1); got != SemiNegrita {
			t.Errorf("h%d: pesa %v y los títulos son 600", i+1, got)
		}
	}
	// IBM Plex Sans acaba en 700: quien pida el 800 recibe la negra, no una cara inventada.
	if ExtraNegrita.Cara() != Negrita.Cara() || ExtraNegrita.Cara() != tema.ExtraNegra {
		t.Error("el 800 se pinta con la negra: la familia de la interfaz no tiene ExtraBold")
	}
}

// TestLaFilaDeListaLlevaSuBarra: la fila de `ListItem` lleva a la izquierda una barra de
// 2 y su velo —el de la elegida o el del cursor— va de lado a lado, sin esquinas.
func TestLaFilaDeListaLlevaSuBarra(t *testing.T) {
	velo, barra := canvas.NewRectangle(magenta), canvas.NewRectangle(magenta)
	ColocarVeloFila(velo, barra, 300, 50)
	if BarraFila() != 2 || InicioFila() != 2+MargenFila ||
		velo.Position().X != 0 || velo.Size().Width != 300 || velo.CornerRadius != 0 || barra.Hidden || barra.Size().Width != 2 {
		t.Errorf("barra %v, inicio %v, velo en %v de %v con radio %v",
			BarraFila(), InicioFila(), velo.Position().X, velo.Size().Width, velo.CornerRadius)
	}
}

// TestLaTarjetaDeRecursoEsNeutra: una tarjeta que dice su tono (`Card` con `tone`) es un
// panel como las demás —superficie blanca, tinta del texto y su filete— y su esquina es
// `rounded-card`, 8. El color del recurso va en su icono (`TonoSolido`), no en la tarjeta.
// Solo `Solida` la rellena, y eso lo pide quien la construye.
func TestLaTarjetaDeRecursoEsNeutra(t *testing.T) {
	v := tema.Claro
	panel, recurso := NuevaTarjeta("Resumen", nil), NuevaTarjeta("Resumen", nil)
	recurso.Tono = TarjetaVioleta
	for nombre, x := range map[string]*Tarjeta{"sin tono": panel, "con tono": recurso} {
		if x.rolFondo() != "surface" || x.ColorTexto(v) != tema.Color("text", v) || x.borde(v).A == 0 {
			t.Errorf("%s: pinta `%s`, tinta %v y borde %v; quiero el panel blanco con su filete",
				nombre, x.rolFondo(), x.ColorTexto(v), x.borde(v))
		}
	}
	if radioTarjeta() != tema.RadioLG {
		t.Errorf("`rounded-card` son %v y sale %v", tema.RadioLG, radioTarjeta())
	}
	solida := NuevaTarjeta("Resumen", nil)
	solida.Tono, solida.Solida = TarjetaVioleta, true
	if solida.rolFondo() != "card-solid-violet" || solida.ColorTexto(v) != tema.Color("on-card-solid-violet", v) {
		t.Errorf("la tarjeta sólida pinta `%s`; quiero el relleno de su tono", solida.rolFondo())
	}
}

// TestElContenidoDeTodasLasAppsVaASangreBajoLaBarra: con armazón o sin él, el contenido
// ocupa todo lo de debajo de la barra de la suite, en escritorio y en el teléfono.
func TestElContenidoDeTodasLasAppsVaASangreBajoLaBarra(t *testing.T) {
	conPetroleoClaro(t)
	const ancho, alto = 1280, 800
	barra := AltoBarraSuite()
	for _, p := range []iconos.Producto{iconos.One, iconos.Docs, iconos.Sheets, iconos.Slides, iconos.PDF, iconos.Cast, iconos.Photos} {
		contenido := contenidoDePrueba()
		b := NuevaBarraSuite(traductorPrueba(t), nil, p)
		m := b.Montar(contenido)
		m.Resize(fyne.NewSize(ancho, alto))
		if contenido.Position() != fyne.NewPos(0, barra) || contenido.Size() != fyne.NewSize(ancho, alto-barra) {
			t.Errorf("%v en escritorio: %v de %v; quiero todo lo de debajo de la barra", p, contenido.Position(), contenido.Size())
		}
		m.Resize(fyne.NewSize(390, 844))
		if contenido.Position() != fyne.NewPos(0, AltoBarraMovilCircular) || contenido.Size() != fyne.NewSize(390, 844-AltoBarraMovilCircular) {
			t.Errorf("%v en móvil: %v de %v; quiero todo lo de debajo de la barra", p, contenido.Position(), contenido.Size())
		}
		b.Parar()
	}
	for _, p := range []iconos.Producto{iconos.Mail, iconos.Calendar} {
		contenido := contenidoDePrueba()
		arm := NuevoArmazon(contenido)
		arm.Menu = NuevoLateral("Menú", nil)
		b := NuevaBarraSuite(traductorPrueba(t), nil, p)
		m := b.Montar(arm)
		m.Resize(fyne.NewSize(ancho, alto))
		if x, y := contenido.Position().X+contenido.Size().Width, arm.Position().Y+contenido.Position().Y+contenido.Size().Height; x != ancho || y != alto || contenido.Position().X != tema.AnchoLateral {
			t.Errorf("%v: el contenido va de x=%v a (%v, %v); quiero del menú a los bordes", p, contenido.Position().X, x, y)
		}
		b.Parar()
	}
}
