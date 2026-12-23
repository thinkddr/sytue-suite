// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"image"
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # Las tarjetas del Hub que son el `Card` de la web (2026-12-13)
//
// Tres piezas del Hub copian un `Card` o van dentro de uno, y las tres pintaban otra cosa:
// las secciones del lanzador llevaban la `shadow-sm` de antes del rework, «Conectar
// almacenamiento externo» era una `ChoiceCard` y no un `Card`, y los enlaces de «Por
// dónde seguir» del alta tenían el gris de la página dentro del panel blanco.
//
// Los valores «Chromium» se midieron el 2026-12-13 con la hoja del portal compilada con
// este árbol (`tailwindcss -i apps/portal/src/styles/global.css`, v4.3.3), Card,
// SectionHeader e Icon reales de `@sytue/ui` y las cadenas de clases de Launcher.tsx y
// Onboarding.tsx, sobre `bg-bg`, en Chromium 158 a deviceScaleFactor 1; el puntero con
// `page.mouse.move` y el foco con Tab (`:focus-visible`). Igual en Carril que en Marco.
//
// Los ESPERADOS son la cuenta a mano desde colors.css: source-over en sRGB, canal a
// canal, redondeando solo al final, x + α·(tinta − x). Chromium guarda el alfa en un
// byte y se queda a uno o dos niveles en algún canal; la tolerancia es 4 en la suma de
// los tres, la de los guardianes del ERP.
//
// Claro: bg #f5f7f8, bg-subtle #eceeef, surface y surface-raised #ffffff, tinta de los
// bordes (15,29,32) a .09 (subtle) y .52 (strong), focus-ring #0f7680, text #0f1d20.
// Oscuro: bg #161b1d, bg-subtle #2a2f31, surface #1d2224, surface-raised #24292b, tinta
// (229,235,236) a .09 y .42, focus-ring #7fd3d8, text #e5ebec.
// Sombra `xs` (theme.css; el oscuro no la redefine): 0 1px 2px rgba(14,26,20,.04). En la
// primera fila bajo la tarjeta, la capa es la tarjeta bajada 1 px y desenfocada con
// σ = 2/2 = 1: el centro de la fila queda 0,5 DENTRO de su canto, con una cobertura
// Φ(0,5) = ,6915, así que el alfa es .04 · ,6915 = ,02766.

// muestra es un punto con el color que pinta la web.
type muestra struct {
	que     string
	x, y    int
	r, g, b uint32
}

// mirar compara cada muestra con la tolerancia de arriba.
func mirar(t *testing.T, caso string, img image.Image, ms ...muestra) {
	t.Helper()
	for _, m := range ms {
		r, g, b, _ := img.At(m.x, m.y).RGBA()
		d := func(a, b uint32) uint32 { return max(a, b) - min(a, b) }
		if d(r>>8, m.r)+d(g>>8, m.g)+d(b>>8, m.b) > 4 {
			t.Errorf("%s: %s en (%d,%d) pinta (%d,%d,%d); la web (%d,%d,%d)", caso, m.que, m.x, m.y, r>>8, g>>8, b>>8, m.r, m.g, m.b)
		}
	}
}

// rgb es un color esperado.
type rgb [3]uint32

func (c rgb) en(que string, x, y int) muestra { return muestra{que, x, y, c[0], c[1], c[2]} }

// margenLienzo es lo que la pieza queda separada del canto de la captura: deja ver la
// sombra, que se sale por debajo, y el aro, que se sale por los lados.
const margenLienzo = 20

// enLienzo pinta los objetos sobre el `bg` de la página en una ventana de `tam` más el
// margen. `colocar` los pone; se llama con la ventana ya abierta.
func enLienzo(t *testing.T, v tema.Variante, tam fyne.Size, colocar func(), objs ...fyne.CanvasObject) (fyne.Window, func() image.Image) {
	t.Helper()
	m := float32(margenLienzo)
	todo := fyne.NewSize(tam.Width+2*m, tam.Height+2*m)
	lienzo := canvas.NewRectangle(tema.Color("bg", v))
	lienzo.Resize(todo)
	w := test.NewWindow(&fyne.Container{Objects: append([]fyne.CanvasObject{lienzo}, objs...)})
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(todo)
	colocar()
	return w, w.Canvas().Capture
}

// TestLasSeccionesDelLanzadorLlevanLaSombraDelCard: «Hoy», «Accesos rápidos» y
// «Reciente» son `<Card class="overflow-hidden">` (Launcher.tsx) y pintan lo de
// `.sytue-card` con la `shadow-[var(--shadow-xs)]` del Card. Puntos, con la tarjeta a
// 394 de ancho y un cuerpo de 100: el relleno a 10 del canto derecho y del de abajo, el
// canto izquierdo a 30 del de abajo y la sombra en la primera fila de debajo, en mitad
// del ancho.
//
//	claro    relleno surface (255,255,255); Chromium (255,255,255)
//	         borde .09 sobre surface: 255 − .09·(240,226,223) = (233,4 234,66 234,93)
//	         → (233,235,235); Chromium (233,235,235)
//	         sombra bg − ,02766·(231,221,228) = (238,61 240,89 241,69) → (239,241,242);
//	         Chromium (238,240,241)
//	oscuro   relleno (29,34,36); Chromium (29,34,36)
//	         borde (29,34,36) + .09·(200,201,200) = (47 52,09 54) → (47,52,54);
//	         Chromium (47,51,53)
//	         sombra bg − ,02766·(8,1,9) = (21,78 26,97 28,75) → (22,27,29); Chromium
//	         (21,26,28): la `xs` en oscuro no se ve, y lo que se mira es que NO sea la
//	         `sm` (negro al 40 y al 30 %).
//
// VISTO EN ROJO (2026-12-13, `go test -overlay` con la `tema.SombraSM` de antes): la
// sombra sale (225,228,229) en claro y (13,16,17) en oscuro.
func TestLasSeccionesDelLanzadorLlevanLaSombraDelCard(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                   string
		relleno, borde, sombra rgb
	}{
		{"claro", rgb{255, 255, 255}, rgb{233, 235, 235}, rgb{239, 241, 242}},
		{"oscuro", rgb{29, 34, 36}, rgb{47, 52, 54}, rgb{22, 27, 29}},
	} {
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		const ancho, interior, m = 394, 100, margenLienzo
		// Un cuerpo transparente: lo que se mira es la tarjeta, no lo que lleva dentro.
		tj := nuevaTarjeta(v, "Today", canvas.NewRectangle(color.Transparent))
		tj.cabecera.Ancho = ancho - 2*tema.Borde
		alto := tj.alto(interior)
		_, captura := enLienzo(t, v, fyne.NewSize(ancho, alto), func() { tj.colocar(m, m, ancho, interior) }, tj.objetos()...)
		img := captura()
		abajo := m + int(math.Ceil(float64(alto)))
		mirar(t, caso.tema, img,
			caso.relleno.en("el relleno", m+ancho-10, abajo-10),
			caso.borde.en("el borde", m, abajo-30),
			caso.sombra.en("la sombra", m+ancho/2, abajo))
	}
}

// TestConectarAlmacenEsUnCardConUnEnlace: en la portada web, «Conectar almacenamiento
// externo» es un `<Card class="mb-4">` con un `<a>` dentro (ver conectar.go), entre
// «Primeros pasos» y las apps, en las dos formas. Medido en Chromium a 560 de ancho: la
// tarjeta mide 74; el icono de 24 en (17, 25), el título en (53, 17), la descripción en
// (53, 39) con 462 de ancho y el chevron de 16 en (527, 29); lo de debajo empieza 16 más
// abajo (`mb-4`). A 1232, la caja del lanzador, los textos caben en una línea y es lo
// mismo con el chevron en 1232 − 33.
//
// VISTO EN ROJO (2026-12-13, cada mutante en una copia con `go test -overlay`): con el
// lanzador.go de antes, la pieza es una `*ui.TarjetaEleccion`. Con su margen de antes
// —8 dentro de la pila y el `mb-8` detrás—, en Carril las apps empiezan en 405,875 y no
// en 381,875. Con la tarjeta encima de «Primeros pasos», como iba en Marco, está en
// y = 144 y los pasos acaban en 349,875. Con el `p-3` de la `ChoiceCard` densa mide 66
// y el icono cae en (13, 21); con su `mt-0.5`, 72 y la descripción en (53, 37). Sin
// contar la tarjeta en `alto` —en Carril o en Marco, cada uno con su cuenta—, todo se
// coloca bien pero la portada declara 90 menos de lo que ocupa.
func TestConectarAlmacenEsUnCardConUnEnlace(t *testing.T) {
	for _, forma := range []string{"carril", "marco"} {
		t.Run(forma, func(t *testing.T) {
			ventana := float32(ventana)
			if forma == "marco" {
				enMarco(t)
				ventana = hojaA(ventana)
			}
			l := lanzadorDePrueba(t)
			l.Pasos = []api.PasoPendiente{{Clave: api.PasoDosPasos, Destino: "cuenta", Ruta: "#seguridad"}}
			l.PuedeConectarAlmacen = true
			abierto := 0
			l.AlConectarAlmacen = func() { abierto++ }
			_, r := pinta(t, l, ventana)
			pila, ok := r.atajosConexiones.(*fyne.Container)
			if !ok || len(pila.Objects) != 1 {
				t.Fatalf("las conexiones son %T", r.atajosConexiones)
			}
			c, ok := pila.Objects[0].(*tarjetaConectar)
			if !ok {
				t.Fatalf("«Conectar almacenamiento externo» es %T y en la web es un Card con un enlace", pila.Objects[0])
			}
			abs := fyne.CurrentApp().Driver().AbsolutePositionForObject
			p, tam := abs(c), c.Size()
			pasos := abs(r.pasos).Y + r.pasos.Size().Height
			if !cerca(p.Y, pasos+16) {
				t.Errorf("la tarjeta está en y = %v y va 16 bajo «Primeros pasos», que acaba en %v", p.Y, pasos)
			}
			ancho := float32(cajaAncho)
			if forma == "marco" {
				ancho = 1212
			}
			if !cerca(p.X, cajaX) || !cerca(tam.Width, ancho) || !cerca(tam.Height, 74) {
				t.Errorf("la tarjeta está en x = %v y mide %v; en la web, en %v, %v × 74", p.X, tam, cajaX, ancho)
			}
			// Las apps: la línea del rótulo «Apps» —que con «Personalizar» al lado mide lo que
			// el enlace— y su `mb-4` tras el `mb-4` del Card.
			if got, quiero := abs(r.teselas[0]).Y, p.Y+74+16+r.altoRotuloApps(ancho)+16; !cerca(got, quiero) {
				t.Errorf("las apps empiezan en y = %v y van en %v: 16 bajo la tarjeta, el rótulo y su `mb-4`", got, quiero)
			}
			// Y la página crece lo mismo que baja lo de debajo: la tarjeta y su `mb-4`. Si
			// `alto` no la cuenta, la portada declara 90 menos y el pie se queda fuera.
			sin := lanzadorDePrueba(t)
			sin.Pasos = l.Pasos
			_, rs := pinta(t, sin, ventana)
			if got := r.alto(ventana) - rs.alto(ventana); !cerca(got, 74+16) {
				t.Errorf("con la tarjeta la portada mide %v más y tiene que medir 74 + 16", got)
			}
			cr := test.WidgetRenderer(c).(*tarjetaConectarRenderer)
			for _, x := range []struct {
				que  string
				o    fyne.CanvasObject
				x, y float32
				w, h float32
			}{
				{"el icono", cr.icono.Objeto(), 17, 25, 24, 24},
				{"el título", cr.titulo, 53, 17, ancho - 98, 18},
				{"la descripción", cr.desc, 53, 39, ancho - 98, 18},
				{"el chevron", cr.chevron.Objeto(), ancho - 33, 29, 16, 16},
			} {
				if q := x.o.Position(); !cerca(q.X, x.x) || !cerca(q.Y, x.y) || !cerca(x.o.Size().Width, x.w) || !cerca(x.o.Size().Height, x.h) {
					t.Errorf("%s está en %v y mide %v; en la web, en (%v, %v) y %v × %v", x.que, q, x.o.Size(), x.x, x.y, x.w, x.h)
				}
			}
			if c.AccessibilityRole() != fyne.AccessibleRoleLink {
				t.Error("es un `<a href>` y se anuncia como otra cosa")
			}
			test.Tap(c)
			if abierto != 1 {
				t.Errorf("pulsarla abre %d veces la conexión", abierto)
			}
		})
	}
}

// TestConectarAlmacenPintaElCardYSuEnlace: la tarjeta es la de la casa y el puntero y el
// foco pintan el ENLACE, que va un píxel adentro (`hover:bg-bg-subtle
// focus-visible:bg-bg-subtle sytue-focus-ring`). Puntos, a 560 de ancho: el relleno en
// (500, 5); el canto izquierdo y el píxel de dentro, a media altura (37); la sombra en la
// primera fila de debajo; con el foco, el aro en los dos píxeles que hay a la izquierda
// del enlace, que son el de fuera y el del borde.
//
//	claro    relleno (255,255,255); Chromium (255,255,255)
//	         borde (233,235,235); Chromium (233,235,235). Al pasar, el MISMO
//	         sombra (239,241,242); Chromium (238,240,241)
//	         encima, el relleno y el píxel de dentro del borde: bg-subtle (236,238,239);
//	         Chromium (236,238,239)
//	         foco, focus-ring (15,118,128) en x − 1 y en x; Chromium (15,118,128) en los
//	         dos, y bg-subtle en x + 1
//	oscuro   relleno (29,34,36); borde (47,52,54), Chromium (47,51,53); sombra
//	         (22,27,29), Chromium (21,26,28); encima (42,47,49), Chromium (42,47,49);
//	         foco (127,211,216), Chromium (127,211,216)
//
// Con el puntero, la esquina de dentro del borde, (1, 1), sigue siendo la PÁGINA: el
// enlace es `rounded-[inherit]` y ahí ya está fuera de su curva. bg #f5f7f8 =
// (245,247,248) y #161b1d = (22,27,29); Chromium (245,247,248) y (22,27,29). Y la
// tinta, del `getComputedStyle` de Chromium: el título `text` 600, #0f1d20 = (15,29,32)
// y #e5ebec = (229,235,236); la frase, el icono y el chevron `text-muted`, #43555a =
// (67,85,90) y #bcc6c8 = (188,198,200). Chromium, los mismos.
//
// VISTO EN ROJO (2026-12-13, cada mutante en una copia de conectar.go con `go test
// -overlay`): pintando el puntero con un `Pintar` de la tarjeta, el borde se compone
// sobre el gris y sale (216,219,220) en claro y (59,64,66) en oscuro. Con los colores de
// la `ui.TarjetaEleccion` de antes, el borde es `border`, (221,223,224) en claro y
// (63,68,70) en oscuro, y el relleno `surface-raised`, (36,41,43). Con el aro alrededor de
// la tarjeta y no del enlace, el píxel del borde se queda en (233,235,235) y (47,52,54).
// Con la sombra `sm`, (225,228,229) y (13,16,17). Sin el fondo con el foco (solo con el
// puntero), dentro del aro queda el `surface`, (255,255,255) y (29,34,36). Con el fondo
// del enlace en esquina viva, la de (1, 1) sale (236,238,239) y (42,47,49), un pico gris
// fuera de la curva de la tarjeta. Con el icono en `text`, la frase en `text` o el
// título en `font-medium`, lo dice la tinta o el peso.
func TestConectarAlmacenPintaElCardYSuEnlace(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                                string
		relleno, borde, sombra, encima, aro rgb
		pagina, texto, tenue                rgb
	}{
		{"claro", rgb{255, 255, 255}, rgb{233, 235, 235}, rgb{239, 241, 242}, rgb{236, 238, 239}, rgb{15, 118, 128}, rgb{245, 247, 248}, rgb{15, 29, 32}, rgb{67, 85, 90}},
		{"oscuro", rgb{29, 34, 36}, rgb{47, 52, 54}, rgb{22, 27, 29}, rgb{42, 47, 49}, rgb{127, 211, 216}, rgb{22, 27, 29}, rgb{229, 235, 236}, rgb{188, 198, 200}},
	} {
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		c := nuevaTarjetaConectar(iconos.Enlace, "Connect external storage", "Google Drive, OneDrive, Dropbox, WebDAV and more.", func() {})
		const ancho, m = 560, margenLienzo
		alto := c.AltoPara(ancho)
		_, captura := enLienzo(t, v, fyne.NewSize(ancho, alto), func() {
			c.Move(fyne.NewPos(m, m))
			c.Resize(fyne.NewSize(ancho, alto))
		}, c)
		medio := m + int(alto)/2
		abajo := m + int(math.Ceil(float64(alto)))
		mirar(t, caso.tema+", en reposo", captura(),
			caso.relleno.en("el relleno", m+500, m+5),
			caso.borde.en("el borde", m, medio),
			caso.relleno.en("dentro del borde", m+1, medio),
			caso.sombra.en("la sombra", m+ancho/2, abajo))
		// La tinta de lo de dentro, que no cambia con el estado: el título `text`
		// semibold, la frase y los dos iconos `text-muted`.
		cr := test.WidgetRenderer(c).(*tarjetaConectarRenderer)
		tinta := func(que string, got color.NRGBA, quiero rgb) {
			d := func(a uint8, b uint32) uint32 { return max(uint32(a), b) - min(uint32(a), b) }
			if d(got.R, quiero[0])+d(got.G, quiero[1])+d(got.B, quiero[2]) > 4 {
				t.Errorf("%s: %s es (%d,%d,%d); la web %v", caso.tema, que, got.R, got.G, got.B, quiero)
			}
		}
		tinta("el título", cr.titulo.Tinta, caso.texto)
		tinta("la descripción", cr.desc.Tinta, caso.tenue)
		tinta("el icono", cr.icono.Tinta(), caso.tenue)
		tinta("el chevron", cr.chevron.Tinta(), caso.tenue)
		if cr.titulo.Peso != ui.SemiNegrita || cr.desc.Peso != ui.Normal {
			t.Errorf("%s: el título pesa %v y la frase %v; la web, 600 y 400", caso.tema, cr.titulo.Peso, cr.desc.Peso)
		}
		c.MouseIn(nil)
		mirar(t, caso.tema+", con el puntero", captura(),
			caso.encima.en("el relleno", m+500, m+5),
			caso.borde.en("el borde", m, medio),
			caso.encima.en("dentro del borde", m+1, medio),
			caso.pagina.en("la esquina, fuera del enlace", m+1, m+1))
		c.MouseOut()
		c.FocusGained()
		mirar(t, caso.tema+", con el foco", captura(),
			caso.aro.en("el aro, fuera", m-1, medio),
			caso.aro.en("el aro, en el borde", m, medio),
			caso.encima.en("dentro del aro", m+1, medio))
		c.FocusLost()
	}
}

// TestLosSiguientesDelAltaVanSobreSuPanel: en el último paso del alta, los `NextLink` de
// «Por dónde seguir» no pintan fondo (Onboarding.tsx) y van dentro del panel
// `bg-surface-raised`, así que se ve el de él, y su borde, `border-subtle` y
// `border-strong` al pasar, se compone sobre él. El foco es `sytue-focus-ring-inset`: un
// pelo de `surface` y 2 px del color del texto. Se mira en el alta de verdad, en el
// primer enlace: el relleno a 10 del canto derecho y 3 del de arriba, el canto izquierdo
// a media altura y, con el foco, los tres píxeles de su izquierda.
//
//	claro    relleno surface-raised (255,255,255); Chromium (255,255,255)
//	         borde (233,235,235); Chromium (233,235,235)
//	         al pasar .52: 255 − .52·(240,226,223) = (130,2 137,48 139,04)
//	         → (130,137,139); Chromium (130,137,139)
//	         foco: text (15,29,32) en x − 3 y x − 2, surface (255,255,255) en x − 1;
//	         Chromium igual
//	oscuro   relleno surface-raised (36,41,43); Chromium (36,41,43)
//	         borde (36,41,43) + .09·(193,194,193) = (53,37 58,46 60,37) → (53,58,60);
//	         Chromium (53,58,60)
//	         al pasar + .42·(193,194,193) = (117,06 122,48 124,06) → (117,122,124);
//	         Chromium (116,122,124)
//	         foco: text (229,235,236) y surface (29,34,36); Chromium igual
//
// VISTO EN ROJO (2026-12-13, `go test -overlay` con el bienvenida_pasos.go de antes,
// relleno `bg` y el aro de 2 px pegados): el relleno sale (245,247,248) en claro y
// (22,27,29) en oscuro, el borde (224,227,229) y (41,46,48), al pasar (125,133,135) y
// (109,114,116), y con el foco el azul de `focus-ring` donde va el pelo de superficie:
// (15,118,128) y (127,211,216). Solo con el aro de antes, lo mismo con el foco.
//
// El borde compuesto sobre `surface` en vez de sobre el panel NO se ve: `ui.Caja`
// reconoce el `border-subtle` aplanado y lo vuelve a componer sobre su propio relleno.
func TestLosSiguientesDelAltaVanSobreSuPanel(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema                                 string
		relleno, borde, encima, texto, hueco rgb
	}{
		{"claro", rgb{255, 255, 255}, rgb{233, 235, 235}, rgb{130, 137, 139}, rgb{15, 29, 32}, rgb{255, 255, 255}},
		{"oscuro", rgb{36, 41, 43}, rgb{53, 58, 60}, rgb{117, 122, 124}, rgb{229, 235, 236}, rgb{29, 34, 36}},
	} {
		tema.Elegir(caso.tema)
		a := &altaDoble{estado: api.AltaEstado{
			Mode: api.AltaOrganizacion, Step: api.AltaPasoListo, SuiteDomain: "sytue.eu",
			Organization: &api.AltaOrg{ID: "o1", Name: "Acme", Slug: "acme", Subdomain: "acme.sytue.eu"},
			Account:      &api.AltaCuenta{Email: "ada@acme.eu", Name: "Ada"},
		}}
		b, r := nuevaBienvenidaDePrueba(t, a)
		b.Cargar(context.Background(), false)
		const ancho = 1280
		ven := test.NewWindow(b)
		ven.SetPadded(false)
		b.Refresh()
		b.Resize(fyne.NewSize(ancho, r.alto(ancho)))
		ven.Resize(fyne.NewSize(ancho, r.alto(ancho)))
		e := r.c.siguientes[0]
		p := fyne.CurrentApp().Driver().AbsolutePositionForObject(e)
		if e.Size().Width == 0 || !e.Visible() {
			ven.Close()
			t.Fatalf("%s: el alta no ha llegado a «Por dónde seguir» (paso %d)", caso.tema, b.paso)
		}
		x, y, medio := int(p.X), int(p.Y), int(p.Y+e.Size().Height/2)
		derecha := int(p.X + e.Size().Width)
		mirar(t, caso.tema+", en reposo", ven.Canvas().Capture(),
			caso.relleno.en("el relleno", derecha-10, y+3),
			caso.borde.en("el borde", x, medio))
		e.MouseIn(nil)
		mirar(t, caso.tema+", con el puntero", ven.Canvas().Capture(),
			caso.relleno.en("el relleno", derecha-10, y+3),
			caso.encima.en("el borde", x, medio))
		e.MouseOut()
		e.FocusGained()
		mirar(t, caso.tema+", con el foco", ven.Canvas().Capture(),
			caso.texto.en("el aro", x-3, medio),
			caso.texto.en("el aro", x-2, medio),
			caso.hueco.en("el hueco", x-1, medio))
		e.FocusLost()
		ven.Close()
	}
}
