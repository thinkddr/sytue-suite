// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// enlaceEnfocado es lo que dice el enlace del correo que tiene el foco, o "" si no lo tiene
// ninguno («Original (.eml)» también es un enlace, pero del lector).
func enlaceEnfocado(c fyne.Canvas) string {
	if _, es := c.Focused().(*enlaceSuave); es {
		return ""
	}
	if a, es := c.Focused().(fyne.Accessible); es && a.AccessibilityRole() == fyne.AccessibleRoleLink {
		return a.AccessibilityLabel()
	}
	return ""
}

// TestLosEnlacesDelCuerpoVanEnElTabulador: con Tab se pasa por los enlaces del correo en el
// orden en que se leen, Intro abre el enfocado, abajo se ve a dónde va y Tab sale por el otro
// lado; las letras y el espacio son de la app, como con un `<a>`.
//
// VISTO EN ROJO: Tab saltaba de la cabecera al pie, y sin ratón no se abría ninguno.
func TestLosEnlacesDelCuerpoVanEnElTabulador(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	for _, caso := range []struct {
		nombre string
		cuerpo Cuerpo
		dicen  []string
		van    []string
	}{
		{
			"texto",
			Cuerpo{Texto: "Mira https://a.example/uno y www.b.example,\no escribe a ana@c.example."},
			[]string{"https://a.example/uno", "www.b.example", "ana@c.example"},
			[]string{"https://a.example/uno", "https://www.b.example", "mailto:ana@c.example"},
		},
		{
			"formato",
			Cuerpo{Texto: "x", ConFormato: true, HTML: SanearHTML(`<p>Mira <a href="https://a.example/uno">el plan</a>` +
				` y <a href="https://b.example/">lo otro</a></p><p><a href="mailto:ana@c.example">Escribe</a></p>`)},
			[]string{"el plan", "lo otro", "Escribe"},
			[]string{"https://a.example/uno", "https://b.example/", "mailto:ana@c.example"},
		},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			l := NuevoLector(traductor(t), "es")
			l.Imagen = func(Mensaje, string, bool) image.Image { return nil }
			var van []string
			l.AlAbrirEnlace = func(d string) { van = append(van, d) }
			_, c := tarjetaEnVentana(t, l, caso.cuerpo)
			var letras []rune
			c.SetOnTypedRune(func(r rune) { letras = append(letras, r) })
			var dicen []string
			salio := false
			for range 30 {
				c.FocusNext()
				e := enlaceEnfocado(c)
				if e == "" {
					if salio = len(dicen) > 0; salio {
						break
					}
					continue
				}
				dicen = append(dicen, e)
				c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
				if n := len(van); n != len(dicen) || l.destinoVisto != van[n-1] {
					t.Fatalf("en %q se abre %q y abajo dice %q", e, van, l.destinoVisto)
				}
				c.Focused().TypedRune('j')
				c.Focused().TypedRune(' ')
			}
			if !slices.Equal(dicen, caso.dicen) || !slices.Equal(van, caso.van) {
				t.Fatalf("se pasa por %q y se abre %q", dicen, van)
			}
			if string(letras) != strings.Repeat("j ", len(dicen)) {
				t.Errorf("a la app le llega %q", string(letras))
			}
			if !salio || l.destinoVisto != "" {
				t.Errorf("Tab sale: %v; abajo dice %q", salio, l.destinoVisto)
			}
			c.FocusPrevious()
			if e := enlaceEnfocado(c); e != dicen[len(dicen)-1] {
				t.Errorf("con Mayús+Tab se vuelve a %q", e)
			}
		})
	}
}

// anillosDe son los que pinta una capa de enlaces: cada uno, cuatro franjas.
func anillosDe(e *ui.EnlacesDeTexto) int {
	n := 0
	for _, o := range test.WidgetRenderer(e).Objects() {
		if r, es := o.(*canvas.Raster); es && r.Visible() {
			n++
		}
	}
	return n / 4
}

// TestUnEnlacePartidoEsUnaParada: una dirección que no cabe en la línea es un solo enlace, con
// un anillo en cada línea; dos iguales seguidas son dos.
//
// VISTO EN ROJO: sin juntar las dianas salían tres paradas, una por línea.
func TestUnEnlacePartidoEsUnaParada(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	larga := "https://a.example/" + strings.Repeat("camino/", 20) + "fin"
	x, c := tarjetaEnVentana(t, NuevoLector(traductor(t), "es"), Cuerpo{Texto: larga + "\nhttps://b.example https://b.example"})
	r := test.WidgetRenderer(x).(*tarjetaRenderer)
	es := enlacesDeZonas(x.zonas)
	dicen := make([]string, 0, len(es))
	for _, e := range es {
		dicen = append(dicen, e.Texto)
	}
	if !slices.Equal(dicen, []string{larga, "https://b.example", "https://b.example"}) {
		t.Fatalf("los enlaces son %q", dicen)
	}
	for range 10 {
		c.FocusNext()
		if enlaceEnfocado(c) != "" {
			break
		}
	}
	if n, lineas := anillosDe(r.enlaces), len(es[0].Cajas); lineas < 2 || n != lineas {
		t.Fatalf("%d anillos para %d líneas", n, lineas)
	}
	c.Unfocus()
	if n := anillosDe(r.enlaces); n != 0 {
		t.Errorf("sin el foco quedan %d anillos", n)
	}
}

// TestElEnlaceEnfocadoSeVe: al llegar con el tabulador a uno que está más abajo, el hilo se
// desplaza hasta él, y al volver a los de arriba también.
//
// VISTO EN ROJO: el foco se iba a un enlace fuera de lo que se ve.
func TestElEnlaceEnfocadoSeVe(t *testing.T) {
	for _, tam := range []fyne.Size{fyne.NewSize(1280, 700), fyne.NewSize(390, 700)} {
		for _, formato := range []bool{false, true} {
			var texto, html strings.Builder
			for i := range 12 {
				fmt.Fprintf(&texto, "https://a.example/%d%s\n", i, strings.Repeat("\nlínea", 12))
				fmt.Fprintf(&html, `<p><a href="https://a.example/%d">Enlace %d</a></p>%s`, i, i, strings.Repeat("<p>línea</p>", 8))
			}
			cuerpo := Cuerpo{Texto: texto.String()}
			if formato {
				cuerpo.HTML, cuerpo.ConFormato = SanearHTML(html.String()), true
			}
			b, w, _ := buzonConVentana(t, servicioConTodas(), tam)
			b.ConFormato()
			b.cuerpos["m2"] = cuerpo
			b.Abrir(b.P.Bandeja.Conversaciones[1])
			c, r, vistos := w.Canvas(), b.P.Lector.r, 0
			d := fyne.CurrentApp().Driver()
			comprobar := func() {
				// La parada no mide nada, pero está donde su enlace.
				y := d.AbsolutePositionForObject(c.Focused().(fyne.CanvasObject)).Y
				y0 := d.AbsolutePositionForObject(r.desplaza).Y
				if y < y0 || y+12 > y0+r.desplaza.Size().Height {
					t.Errorf("a %v, con formato %v: %q queda en %v, y se ve de %v a %v", tam.Width, formato, enlaceEnfocado(c), y, y0, y0+r.desplaza.Size().Height)
				}
			}
			for range 200 {
				c.FocusNext()
				if enlaceEnfocado(c) == "" {
					if vistos > 0 {
						break
					}
					continue
				}
				vistos++
				comprobar()
			}
			if vistos != 12 || r.desplaza.Offset.Y == 0 {
				t.Fatalf("a %v, con formato %v: %d enlaces, desplazado %v", tam.Width, formato, vistos, r.desplaza.Offset.Y)
			}
			for range 12 {
				c.FocusPrevious()
				comprobar()
			}
		}
	}
}

// TestElEnlaceQueSeVaSueltaElFoco: al plegar el mensaje, o al abrir otro, el enlace enfocado
// desaparece: abajo deja de verse a dónde iba y las letras siguen llegando a la app.
//
// VISTO EN ROJO: el destino se quedaba escrito abajo.
func TestElEnlaceQueSeVaSueltaElFoco(t *testing.T) {
	for _, abre := range []bool{false, true} {
		b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
		b.cuerpos["m2"] = Cuerpo{Texto: "Mira https://a.example/uno"}
		b.Abrir(b.P.Bandeja.Conversaciones[1])
		c := w.Canvas()
		for range 60 {
			c.FocusNext()
			if enlaceEnfocado(c) != "" {
				break
			}
		}
		if b.P.Lector.destinoVisto == "" {
			t.Fatal("no se llega al enlace")
		}
		if abre {
			b.Abrir(b.P.Bandeja.Conversaciones[0])
		} else {
			b.P.Lector.r.todas[0].Tapped(nil)
		}
		if d := b.P.Lector.destinoVisto; d != "" {
			t.Errorf("abre otro %v: abajo sigue %q", abre, d)
		}
		var letra rune
		c.SetOnTypedRune(func(r rune) { letra = r })
		if f := c.Focused(); f != nil {
			f.TypedRune('j')
			if letra != 'j' {
				t.Errorf("abre otro %v: %T se queda la letra", abre, f)
			}
		}
	}
}

// rotulosDelMenu son los elementos del menú abierto y sus nombres.
func rotulosDelMenu(t *testing.T, c fyne.Canvas) (els []*ui.ElementoMenu, dicen []string) {
	t.Helper()
	if c.Overlays().Top() == nil {
		return nil, nil
	}
	for _, o := range test.LaidOutObjects(c.Overlays().Top()) {
		if e, es := o.(*ui.ElementoMenu); es {
			els, dicen = append(els, e), append(dicen, e.AccessibilityLabel())
		}
	}
	return els, dicen
}

// TestCopiarElEnlaceDeUnCorreo: el menú contextual de un enlace copia su dirección, y la de
// correo sin el `mailto:`; con el ratón, con la tecla de menú y con el dedo, que sobre un
// enlace no elige el párrafo.
//
// VISTO EN ROJO: el menú solo sabía copiar el texto, que casi nunca es la dirección.
func TestCopiarElEnlaceDeUnCorreo(t *testing.T) {
	tr := traductor(t)
	for _, tactil := range []bool{false, true} {
		func() {
			a := test.NewApp()
			defer a.Quit()
			defer ui.TactilDePrueba(tactil)()
			l := NuevoLector(tr, "es")
			l.Imagen = func(Mensaje, string, bool) image.Image { return nil }
			copiado := ""
			l.AlCopiarEnlace = func(s string) { copiado = "enlace " + s }
			l.AlCopiarDireccion = func(s string) { copiado = "dirección " + s }
			x, c := tarjetaEnVentana(t, l, Cuerpo{Texto: "x", ConFormato: true, HTML: SanearHTML(
				`<p>Antes <a href="https://www.a.example/uno?x=1">el plan</a></p><p>Y <a href="mailto:ana@c.example?subject=Hola">Ana</a></p>`)})
			p := x.fmtc.prosa
			for _, caso := range []struct {
				destino, rotulo, copia string
			}{
				{"https://www.a.example/uno?x=1", "Copiar el enlace a a.example", "enlace https://www.a.example/uno?x=1"},
				{"mailto:ana@c.example?subject=Hola", tr.T("reader.copyAddress", nil), "dirección ana@c.example"},
			} {
				en := sitioDelEnlace(t, x, caso.destino)
				x.elegible().TappedSecondary(&fyne.PointEvent{Position: en, AbsolutePosition: fyne.CurrentApp().Driver().AbsolutePositionForObject(p).Add(en)})
				els, dicen := rotulosDelMenu(t, c)
				if len(els) == 0 || dicen[0] != caso.rotulo {
					t.Fatalf("táctil %v: el menú de %q dice %q", tactil, caso.destino, dicen)
				}
				if x.elegible().Hay() {
					t.Errorf("táctil %v: se elige el párrafo", tactil)
				}
				els[0].Tapped(nil)
				if copiado != caso.copia {
					t.Errorf("copia %q", copiado)
				}
			}
			// Fuera de un enlace, el menú de siempre.
			x.elegible().TappedSecondary(&fyne.PointEvent{Position: fyne.NewPos(3, 3)})
			if _, dicen := rotulosDelMenu(t, c); len(dicen) == 0 || strings.Contains(dicen[0], "example") {
				t.Errorf("fuera del enlace dice %q", dicen)
			}
			c.Overlays().Remove(c.Overlays().Top())
			for range 10 {
				c.FocusNext()
				if enlaceEnfocado(c) != "" {
					break
				}
			}
			copiado = ""
			c.Focused().TypedKey(&fyne.KeyEvent{Name: desktop.KeyMenu})
			els, dicen := rotulosDelMenu(t, c)
			if len(dicen) != 1 {
				t.Fatalf("con la tecla de menú sale %q", dicen)
			}
			els[0].Tapped(nil)
			if copiado != "enlace https://www.a.example/uno?x=1" {
				t.Errorf("con la tecla de menú copia %q", copiado)
			}
		}()
	}
}

// sitioDelEnlace busca con el puntero, en la prosa, el enlace que lleva a ese destino.
func sitioDelEnlace(t *testing.T, x *TarjetaMensaje, destino string) fyne.Position {
	t.Helper()
	tam := x.fmtc.prosa.Size()
	for y := float32(2); y < tam.Height; y += 4 {
		for px := float32(2); px < tam.Width; px += 4 {
			p := fyne.NewPos(px, y)
			x.elegible().MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: p}})
			if x.L.destinoVisto == destino {
				return p
			}
		}
	}
	t.Fatalf("no se pinta el de %q", destino)
	return fyne.Position{}
}

// TestElNombreLargoNoEnsanchaElMenu: el de una máquina muy larga pierde el principio, que lo que
// dice de quién es va al final, y entero lo dice el nombre accesible.
func TestElNombreLargoNoEnsanchaElMenu(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	l := NuevoLector(traductor(t), "es")
	l.AlCopiarEnlace = func(string) {}
	x := nuevaTarjetaMensaje(l, Mensaje{}, true)
	maquina := strings.Repeat("banco-es-", 12) + ".malo.example"
	e := x.menuDeEnlace("https://" + maquina + "/entrar")[0].(*ui.ElementoMenu)
	if !strings.HasSuffix(e.Texto, "malo.example") || !strings.Contains(e.Texto, "…") || e.MinSize().Width > 304 {
		t.Errorf("dice %q y mide %v", e.Texto, e.MinSize().Width)
	}
	if !strings.HasSuffix(e.AccessibilityLabel(), " "+maquina) {
		t.Errorf("se llama %q", e.AccessibilityLabel())
	}
}

// TestElAnilloDeUnEnlaceSuaveNoLoTapa: «Verificado» y «Original (.eml)» no llevan caja, y su
// anillo tiene que dejar ver lo que hay dentro.
//
// VISTO EN ROJO en una ventana: con el foco, «Verificado» era un rectángulo de color sin letras.
func TestElAnilloDeUnEnlaceSuaveNoLoTapa(t *testing.T) {
	test.NewTempApp(t)
	e := nuevoEnlaceOriginal("Original (.eml)", "", func() {})
	w := test.NewTempWindow(t, e)
	for _, foco := range []bool{false, true} {
		if foco {
			w.Canvas().Focus(e)
		}
		for _, o := range test.WidgetRenderer(e).Objects() {
			if r, es := o.(*canvas.Rectangle); es && r.Visible() && r.FillColor == tema.Color("focus-ring", tema.De(fyne.CurrentApp().Settings().ThemeVariant())) {
				t.Errorf("con el foco %v lo tapa un rectángulo de %v", foco, r.Size())
			}
		}
	}
}
