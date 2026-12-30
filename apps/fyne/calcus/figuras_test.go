// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// puntoRojo es un PNG de 2 × 1 px.
const puntoRojo = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAIAAAABCAIAAAB7QOjdAAAADUlEQVR42mP4z8AARAAI/gH/GcBr5wAAAABJRU5ErkJggg=="

// TestLasFigurasDeUnaHoja: los casos comunes con la web (`figuras` de `calcus-funciones.json`).
func TestLasFigurasDeUnaHoja(t *testing.T) {
	crudo, err := os.ReadFile(vectoresFuncionesWeb)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Figuras struct {
			Casos []struct {
				Nota  string      `json:"nota"`
				Entra figuraCruda `json:"entra"`
				Sale  any         `json:"sale"`
			} `json:"casos"`
			Tintas []struct {
				Nota  string `json:"nota"`
				Fill  string `json:"fill"`
				Color string `json:"color"`
				Sale  string `json:"sale"`
			} `json:"tintas"`
			Imagenes [][4]float64 `json:"imagenes"`
			Nuevas   []struct {
				Que  string `json:"que"`
				Sale any    `json:"sale"`
			} `json:"nuevas"`
			Tamanos []struct {
				Nota       string     `json:"nota"`
				Giro       float64    `json:"giro"`
				Mueve      [2]float64 `json:"mueve"`
				Proporcion float64    `json:"proporcion"`
				Sale       [4]float64 `json:"sale"`
			} `json:"tamanos"`
		} `json:"figuras"`
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Figuras.Casos) < 15 {
		t.Fatalf("%d casos: %v", len(v.Figuras.Casos), err)
	}
	como := func(f Figura) (out any) {
		b, _ := json.Marshal(f)
		_ = json.Unmarshal(b, &out)
		return out
	}
	for _, x := range v.Figuras.Casos {
		var sale any
		if f, ok := x.Entra.sanear(); ok {
			sale = como(f)
			if otra, _ := f.saneada(); otra != f {
				t.Errorf("%s: sanear dos veces no da lo mismo", x.Nota)
			}
		}
		if !reflect.DeepEqual(sale, x.Sale) {
			t.Errorf("%s:\n sale   %v\n quiere %v", x.Nota, sale, x.Sale)
		}
	}
	for _, x := range v.Figuras.Tintas {
		if g := (Figura{Fill: x.Fill, Color: x.Color}).Tinta(); g != x.Sale {
			t.Errorf("tinta %s: %s, quiere %s", x.Nota, g, x.Sale)
		}
	}
	for _, x := range v.Figuras.Imagenes {
		if w, h := medidasImagen(x[0], x[1]); w != x[2] || h != x[3] {
			t.Errorf("una imagen de %v × %v mide %v × %v", x[0], x[1], w, h)
		}
	}
	for _, x := range v.Figuras.Nuevas {
		sale := como(nuevaForma(x.Que, 40, 24))
		delete(sale.(map[string]any), "id")
		if !reflect.DeepEqual(sale, x.Sale) {
			t.Errorf("%s nueva: %v, quiere %v", x.Que, sale, x.Sale)
		}
	}
	for _, x := range v.Figuras.Tamanos {
		r := dibujo.RedimensionarGirada(dibujo.Rect{X: 10, Y: 20, W: 100, H: 50}, x.Giro, x.Mueve[0], x.Mueve[1], FiguraMin, FiguraMin, x.Proporcion)
		if g := [4]float64{r.X, r.Y, r.W, r.H}; g != x.Sale {
			t.Errorf("tamaño %s: %v, quiere %v", x.Nota, g, x.Sale)
		}
	}
}

// lienzoConVentana es un lienzo en una ventana: el foco solo existe ahí.
func lienzoConVentana(t *testing.T) (*Lienzo, fyne.Window) {
	t.Helper()
	c := NuevoLienzo(NuevoLibro())
	w := test.NewWindow(c)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(900, 600))
	return c, w
}

func unica(t *testing.T, c *Lienzo) Figura {
	t.Helper()
	if n := len(c.Libro.Figuras()); n != 1 {
		t.Fatalf("hay %d figuras y tenía que haber una", n)
	}
	return c.Libro.Figuras()[0]
}

func TestUnaFormaSeMueveConElTecladoYSeQuita(t *testing.T) {
	c, w := lienzoConVentana(t)
	c.Rejilla.Seleccionar(1, 2, false)
	c.Mandar(CmdForma, "ellipse")
	f := unica(t, c)
	if x, y := c.esquinaActiva(); f.X != x || f.Y != y || f.W != 160 || f.H != 96 {
		t.Fatalf("nace en %v,%v de %v × %v y la celda está en %v,%v", f.X, f.Y, f.W, f.H, x, y)
	}
	tj := c.figuras[f.ID]
	if w.Canvas().Focused() != tj || c.panel.objeto == nil || len(c.pieEspecial.Objects) != 1 {
		t.Fatal("tenía que quedar elegida, con el foco y con su panel")
	}
	tecla := func(k fyne.KeyName) { tj.TypedKey(&fyne.KeyEvent{Name: k}) }
	tecla(fyne.KeyRight)
	tecla(fyne.KeyDown)
	if g := unica(t, c); g.X != f.X+10 || g.Y != f.Y+10 {
		t.Errorf("las flechas la dejan en %v,%v", g.X, g.Y)
	}
	c.Rejilla.mays = true
	tecla(fyne.KeyRight)
	c.Rejilla.mays = false
	if g := unica(t, c); g.W != 170 || g.H != 96 {
		t.Errorf("Mayús+flecha la deja de %v × %v", g.W, g.H)
	}
	tj.TypedShortcut(&fyne.ShortcutUndo{})
	if g := unica(t, c); g.W != 160 {
		t.Errorf("deshacer la deja de %v", g.W)
	}
	tj.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyD, Modifier: fyne.KeyModifierShortcutDefault})
	if fs := c.Libro.Figuras(); len(fs) != 2 || fs[1].X != fs[0].X+20 || fs[1].ID == fs[0].ID || c.figuraElegida != fs[1].ID {
		t.Fatalf("la copia tenía que ir encima, más abajo y elegida: %+v", fs)
	}
	c.figuras[c.figuraElegida].TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if len(c.Libro.Figuras()) != 1 || w.Canvas().Focused() != c.Rejilla || c.panel.objeto != nil {
		t.Error("Supr la quita y el foco vuelve a la hoja")
	}
}

func TestUnaFormaSeArrastraSeGiraYCambiaDeTamano(t *testing.T) {
	c, _ := lienzoConVentana(t)
	c.Mandar(CmdForma, "rect")
	f := unica(t, c)
	tj := c.figuras[f.ID]
	mueve := func(o fyne.Draggable, desde fyne.Position, dx, dy float32) {
		o.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: desde.AddXY(dx, dy)}, Dragged: fyne.NewDelta(dx, dy)})
		o.DragEnd()
	}
	centro := fyne.NewPos(80, 48)
	mueve(tj, centro, 30, 12)
	if g := unica(t, c); g.X != f.X+30 || g.Y != f.Y+12 {
		t.Errorf("arrastrada queda en %v,%v", g.X, g.Y)
	}
	mueve(tj.tamano, fyne.Position{}, 40, -20)
	if g := unica(t, c); g.W != 200 || g.H != 76 {
		t.Errorf("del asa queda de %v × %v", g.W, g.H)
	}
	// Del asa de giro, arriba, hasta la derecha del centro: un cuarto de vuelta.
	r := float32(unica(t, c).H/2) + separacionAsaGiro
	mueve(tj.giro, fyne.Position{}, r, r)
	if g := unica(t, c); g.Rot != 90 {
		t.Errorf("queda girada %v°", g.Rot)
	}
	// Girada ocupa su envolvente; lo que cae fuera de la caja es de las celdas.
	if s := tj.Size(); s != fyne.NewSize(76, 200) {
		t.Errorf("la tarjeta girada mide %v", s)
	}
	tj.arrastrar(gestoMover, fyne.NewDelta(50, 0))
	tj.CancelarArrastre()
	tj.DragEnd()
	if g := unica(t, c); g.X != f.X+30 {
		t.Errorf("un arrastre cancelado la mueve a %v", g.X)
	}
	c.Rejilla.mays = true
	mueve(tj.tamano, fyne.Position{}, 0, 100) // girada: hacia abajo es a lo ancho
	c.Rejilla.mays = false
	if g := unica(t, c); g.W != 300 || g.H != 114 {
		t.Errorf("con Mayús una forma guarda su proporción: %v × %v", g.W, g.H)
	}
}

// Los tiradores amarillos retocan la forma sin moverla, y se deshace de una vez.
func TestLosTiradoresAmarillosRetocanLaFigura(t *testing.T) {
	c, _ := lienzoConVentana(t)
	c.Mandar(CmdForma, "rightArrow")
	f := unica(t, c)
	tj := c.figuras[f.ID]
	if len(tj.amarillos) != 2 {
		t.Fatalf("tiene %d tiradores", len(tj.amarillos))
	}
	punta := tj.amarillos[1]
	// La flecha mide 160 × 80: su lado menor, sin el aire, 76.
	for range 2 {
		punta.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-7.6, 20)})
	}
	if s := tj.figura().Shape; s != "rightArrow:50000,70000" {
		t.Errorf("mientras se arrastra es %q", s)
	}
	punta.DragEnd()
	if g := unica(t, c); g.Shape != "rightArrow:50000,70000" || g.X != f.X || g.W != f.W {
		t.Errorf("queda %q en %v, de %v", g.Shape, g.X, g.W)
	}
	c.Deshacer(false)
	if g := unica(t, c); g.Shape != "rightArrow" {
		t.Errorf("deshecho es %q", g.Shape)
	}
}

// Con el teclado: cada flecha lo mueve por su eje, hacia donde se ve aunque la figura esté del revés, y lo
// demás sigue siendo de la figura.
func TestLosTiradoresAmarillosSeMuevenConLasFlechas(t *testing.T) {
	c, w := lienzoConVentana(t)
	c.Mandar(CmdForma, "roundRect")
	f := unica(t, c)
	a := c.figuras[f.ID].amarillos[0]
	w.Canvas().Focus(a)
	if !a.enfocada || c.figuraElegida != f.ID {
		t.Fatal("no coge el foco, o suelta la figura")
	}
	ajuste := func() int {
		if v := escena.AjustesDe(unica(t, c).Shape); len(v) == 1 {
			return v[0]
		}
		return 16667
	}
	a.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	uno := ajuste()
	if uno <= 16667 || unica(t, c).X != f.X {
		t.Errorf("la flecha deja el ajuste en %d y la figura en %v", uno, unica(t, c).X)
	}
	c.cambiarFigura(f.ID, func(f *Figura) { f.FlipH = true })
	a.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if ajuste() >= uno {
		t.Errorf("del revés, a la derecha es hacia fuera: %d y %d", ajuste(), uno)
	}
	a.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if w.Canvas().Focused() != c.figuras[f.ID] {
		t.Error("Escape tenía que volver a la figura")
	}
	a.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if len(c.Libro.Figuras()) != 0 {
		t.Error("Supr borra la figura")
	}
}

func TestLoQueCaeFueraDeUnaFiguraGiradaEsDeLasCeldas(t *testing.T) {
	c, w := lienzoConVentana(t)
	x, y := c.esquinaActiva()
	f := nuevaForma("line", x+200, y+100)
	f.Rot = 45
	c.ponerFigura(f)
	tj := c.figuras[unica(t, c).ID]
	c.Rejilla.recuperarFoco()
	if c.figuraElegida != "" {
		t.Fatal("al volver a las celdas no hay figura elegida")
	}
	esquina := fyne.NewPos(tj.Size().Width-4, 4)
	tj.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: esquina}, Button: desktop.MouseButtonPrimary})
	tj.Tapped(&fyne.PointEvent{Position: esquina})
	quiere, _ := c.Rejilla.celdaEn(tj.Position().Add(esquina))
	if c.figuraElegida != "" || c.Rejilla.sel != quiere || quiere == (Celda{}) {
		t.Errorf("el hueco de la envolvente elige %v y tenía que ser %v", c.Rejilla.sel, quiere)
	}
	medio := fyne.NewPos(tj.Size().Width/2, tj.Size().Height/2)
	tj.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: medio}, Button: desktop.MouseButtonPrimary})
	if c.figuraElegida != tj.id || w.Canvas().Focused() != tj {
		t.Error("sobre la línea, la elegida es ella")
	}
}

func TestSeEscribeEnUnaForma(t *testing.T) {
	c, w := lienzoConVentana(t)
	c.Mandar(CmdForma, FormaTexto)
	tj := c.figuras[unica(t, c).ID]
	tj.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if tj.escribe == nil || w.Canvas().Focused() == tj {
		t.Fatal("Intro tenía que abrir su texto")
	}
	tj.escribe.PonerTexto("Ventas\nde junio")
	tj.escribe.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if g := unica(t, c); g.Text != "Ventas\nde junio" || tj.escribe != nil || w.Canvas().Focused() != tj {
		t.Errorf("queda %q; escribiendo: %v", g.Text, tj.escribe != nil)
	}
	if r := tj.AccessibilityLabel(); !strings.HasSuffix(r, ": Ventas de junio") {
		t.Errorf("se llama %q", r)
	}
	// Salir a las celdas también lo guarda.
	tj.escribir()
	tj.escribe.PonerTexto("Otro")
	c.Rejilla.recuperarFoco()
	if g := unica(t, c); g.Text != "Otro" {
		t.Errorf("al salir queda %q", g.Text)
	}
	// Una línea no lleva texto.
	c.Mandar(CmdForma, "line")
	linea := c.figuras[c.figuraElegida]
	linea.escribir()
	if linea.escribe != nil {
		t.Error("en una línea no se escribe")
	}
}

func TestLasFigurasVanYVuelvenYSeOrdenan(t *testing.T) {
	c, _ := lienzoConVentana(t)
	c.Mandar(CmdImagen, puntoRojo)
	f := unica(t, c)
	if f.Kind != "image" || f.W != FiguraMin || f.H != FiguraMin {
		t.Fatalf("la imagen queda %+v", f)
	}
	c.Mandar(CmdForma, "star")
	c.Libro.OrdenarFigura(f.ID, true)
	c.Libro.CambiarFigura(f.ID, func(f *Figura) { f.Alt, f.Rot = "Un punto", 30 })
	crudo := c.Serializar()
	d := NuevoLienzo(NuevoLibro())
	if !d.Cargar(crudo) {
		t.Fatalf("no se entiende lo que se ha escrito: %s", crudo)
	}
	quiero, hay := c.Libro.Figuras(), d.Libro.Figuras()
	if len(hay) != 2 || hay[1].ID != f.ID || hay[1].Alt != "Un punto" || !reflect.DeepEqual(hay, quiero) {
		t.Errorf("vuelven %+v\nquiere %+v", hay, quiero)
	}
	if n := d.Libro.tamaño(); n < len(puntoRojo) {
		t.Errorf("el libro dice ocupar %d, menos que su imagen", n)
	}
}

func TestLaOpacidadSeDeshaceDeUnaVez(t *testing.T) {
	c, _ := lienzoConVentana(t)
	c.Mandar(CmdForma, "rect")
	panel, pasos := c.panel.objeto, len(c.Libro.pasado)
	id := unica(t, c).ID
	for _, v := range []float64{0.8, 0.6, 0.4} {
		c.opacarFigura(id, &v)
	}
	if c.panel.objeto != panel {
		t.Error("mover el deslizador no puede cambiar de panel")
	}
	if n := len(c.Libro.pasado); n != pasos+1 {
		t.Errorf("tres pasos del deslizador son %d al deshacer", n-pasos)
	}
	c.Deshacer(false)
	if f := unica(t, c); f.Opacity != nil || c.panel.objeto == panel {
		t.Errorf("deshecho queda %v y el panel tenía que rehacerse", f.Opacity)
	}
}

func TestUnaHojaProtegidaNoDejaTocarLasFiguras(t *testing.T) {
	c, _ := lienzoConVentana(t)
	c.Mandar(CmdForma, "rect")
	f := unica(t, c)
	c.Mandar(CmdProteger, `{}`)
	tj := c.figuras[f.ID]
	tj.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	tj.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	tj.escribir()
	c.Mandar(CmdForma, "rect")
	if g := unica(t, c); g != f || tj.escribe != nil || c.panel.objeto != nil {
		t.Errorf("con la hoja protegida queda %+v", g)
	}
	if objs := c.Rejilla.Flotantes(c.Rejilla.vista()); slices.Contains(objs, fyne.CanvasObject(tj.tamano)) {
		t.Error("y no enseña las asas")
	}
}

func TestElEnlaceDeUnaFiguraSeAbre(t *testing.T) {
	c, _ := lienzoConVentana(t)
	var abiertos []string
	c.Rejilla.AlAbrirEnlace = func(href string) { abiertos = append(abiertos, href) }
	c.Mandar(CmdForma, "rect")
	id := unica(t, c).ID
	if c.chipEnlace(c.Rejilla.vista()) != nil {
		t.Error("sin enlace no hay chip")
	}
	c.cambiarFigura(id, func(f *Figura) { f.Link = "javascript:alert(1)" })
	if l := unica(t, c).Link; l != "" {
		t.Errorf("se ha guardado %q", l)
	}
	c.cambiarFigura(id, func(f *Figura) { f.Link = "https://ejemplo.org/precios" })
	chip, f := c.chipEnlace(c.Rejilla.vista()), unica(t, c)
	if chip == nil || chip.Texto != "ejemplo.org" || chip.Position() != fyne.NewPos(float32(f.X), float32(f.Y+f.H)+SeparacionChipEnlace) {
		t.Fatalf("el chip va debajo de la figura y es %+v", chip)
	}
	chip.AlPulsar()
	tj := c.figuras[id]
	tj.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierAlt})
	centro := fyne.NewPos(tj.Size().Width/2, tj.Size().Height/2)
	tj.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: centro}, Button: desktop.MouseButtonPrimary})
	tj.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: centro}, Button: desktop.MouseButtonPrimary, Modifier: fyne.KeyModifierControl})
	if len(abiertos) != 3 {
		t.Errorf("lo abren el chip, Alt+Intro y Ctrl+clic, y el clic solo no: %v", abiertos)
	}
}
