// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"cmp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// # Las figuras de una hoja: imágenes, formas y cuadros de texto
//
// Es `sheets/figuras.ts`: `SheetData.figures`, del fondo al frente. El aspecto es el de una caja
// de Diapos y se pinta con sus mismas piezas (`editor/dibujo`); lo propio de la hoja es que mide
// en px y que su texto es llano. La tarjeta que la enseña está en `figuras_tarjeta.go`.

// Figura es `SheetFigure`. Se compara con `==`: la tarjeta solo se repinta si cambia.
type Figura struct {
	ID          string          `json:"id"`
	Kind        string          `json:"kind"` // image, shape
	X           float64         `json:"x"`
	Y           float64         `json:"y"`
	W           float64         `json:"w"`
	H           float64         `json:"h"`
	Alt         string          `json:"alt,omitempty"`
	Rot         float64         `json:"rot,omitempty"`
	FlipH       bool            `json:"flipH,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	FlipV       bool            `json:"flipV,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Opacity     *float64        `json:"opacity,omitempty"`
	Shadow      bool            `json:"shadow,omitempty"`
	Glow        string          `json:"glow,omitempty"`    // escena.Resplandor
	Soft        float64         `json:"soft,omitempty"`    // los bordes suaves, en px
	Reflect     string          `json:"reflect,omitempty"` // escena.Reflejo
	Inner       string          `json:"inner,omitempty"`   // escena.Interior
	Bevel       string          `json:"bevel,omitempty"`   // escena.Bisel
	Src         string          `json:"src,omitempty"`
	Crop        *dibujo.Recorte `json:"crop,omitempty"`
	Tone        string          `json:"tone,omitempty"` // escena.Correccion
	Shape       string          `json:"shape,omitempty"`
	Fill        string          `json:"fill,omitempty"`
	Stroke      string          `json:"stroke,omitempty"`
	StrokeWidth *float64        `json:"strokeWidth,omitempty"` //nolint:tagliatelle // el nombre lo fija la web
	Dash        string          `json:"dash,omitempty"`
	Text        string          `json:"text,omitempty"`
	Size        float64         `json:"size,omitempty"` // de la letra, en px; 0, LetraFigura
	Bold        bool            `json:"bold,omitempty"`
	Color       string          `json:"color,omitempty"`
	Align       string          `json:"align,omitempty"`  // left, right; vacío, centrado
	VAlign      string          `json:"valign,omitempty"` // top, bottom; vacío, centrado
	Link        string          `json:"link,omitempty"`   // solo http, https y mailto
}

// Las medidas de `figuras.ts`, en px de la hoja.
const (
	FiguraMin      = 8
	FiguraMax      = 4000
	MaxTextoFigura = 4000
	LetraFigura    = 14
	AireFigura     = 6  // entre el borde de la forma y su texto
	PasoFigura     = 10 // lo que se mueve o crece con cada flecha

	letraFiguraMin, letraFiguraMax = 6, 96
	tintaFigura                    = "#0A0A0A"
	transparente                   = "transparent"
)

// LetrasFigura son las que ofrece el panel.
var LetrasFigura = []float64{10, 12, 14, 16, 18, 20, 24, 28, 36, 48, 72}

// imagenPropia es IMAGEN_PROPIA: solo imágenes metidas en el libro; una dirección avisaría a su
// servidor de quién la abre.
var imagenPropia = expresion.Perezosa(`(?i)^data:image/(?:png|jpe?g|gif|webp|svg\+xml|bmp)[;,]`)

// figuraCruda es una figura tal y como llega.
type figuraCruda struct {
	ID, Kind, X, Y, W, H, Alt, Rot  any
	FlipH                           any `json:"flipH"` //nolint:tagliatelle // el nombre lo fija la web
	FlipV                           any `json:"flipV"` //nolint:tagliatelle // el nombre lo fija la web
	Opacity, Shadow, Src            any
	Crop, Tone, Glow, Soft, Reflect any
	Shape, Fill, Stroke             any
	StrokeWidth                     any `json:"strokeWidth"` //nolint:tagliatelle // el nombre lo fija la web
	Dash, Text, Size, Bold, Color   any
	Align, VAlign, Link             any
}

// sanear lee la figura cruda: lo que no es del tipo que toca se queda en su valor de serie, y el
// resto lo mira saneada. Es la mitad de `sanitizeFigure` que Go no puede saltarse.
func (f figuraCruda) sanear() (Figura, bool) {
	texto := func(v any) string { s, _ := v.(string); return s }
	num := func(v any) float64 {
		if n, ok := v.(float64); ok && finito(n) {
			return n
		}
		return 0
	}
	propio := func(v any) *float64 {
		if n, ok := v.(float64); ok && finito(n) {
			return &n
		}
		return nil
	}
	if propio(f.W) == nil || propio(f.H) == nil {
		return Figura{}, false
	}
	out := Figura{
		ID: texto(f.ID), Kind: texto(f.Kind), X: num(f.X), Y: num(f.Y), W: num(f.W), H: num(f.H),
		Alt: texto(f.Alt), Rot: num(f.Rot), FlipH: f.FlipH == true, FlipV: f.FlipV == true,
		Opacity: propio(f.Opacity), Shadow: f.Shadow == true, Src: texto(f.Src), Tone: texto(f.Tone), Glow: texto(f.Glow), Soft: num(f.Soft), Reflect: texto(f.Reflect),
		Shape: texto(f.Shape), Fill: texto(f.Fill), Stroke: texto(f.Stroke), StrokeWidth: propio(f.StrokeWidth), Dash: texto(f.Dash),
		Text: texto(f.Text), Bold: f.Bold == true, Color: texto(f.Color), Align: texto(f.Align), VAlign: texto(f.VAlign), Link: texto(f.Link),
	}
	if n := propio(f.Size); n != nil {
		out.Size = max(redondearJS(*n), 1) // 0 es «sin decir»; por debajo del mínimo, el mínimo
	}
	if c, ok := f.Crop.(map[string]any); ok {
		lado := func(k string) float64 { return aspecto.NumeroJS(c[k]) } // lo que no es un número lo quita SanearRecorte
		out.Crop = &dibujo.Recorte{T: lado("t"), R: lado("r"), B: lado("b"), L: lado("l")}
	}
	return out.saneada()
}

// saneada es la figura con cada campo dentro de lo que se sabe pintar y sin decir lo que es de
// serie; falso si no es una figura de las de la hoja (`sanitizeFigure`).
func (f Figura) saneada() (Figura, bool) {
	imagen := f.Kind == "image"
	if imagen && !imagenPropia.MatchString(f.Src) || !imagen && (f.Kind != "shape" || !formaConocidaDeFigura(f.Shape)) {
		return Figura{}, false
	}
	out := Figura{
		ID: cmp.Or(f.ID, nuevoID()), Kind: f.Kind, X: posicionFigura(f.X), Y: posicionFigura(f.Y), W: ladoFigura(f.W), H: ladoFigura(f.H),
		Alt: dibujo.LimpiarAlt(f.Alt), Rot: dibujo.Giro(f.Rot), FlipH: f.FlipH, FlipV: f.FlipV, Shadow: f.Shadow,
		Link: htmltext.EnlaceWeb(f.Link), Glow: escena.SanearResplandor(f.Glow), Soft: escena.BordesSuaves(f.Soft), Reflect: escena.SanearReflejo(f.Reflect),
		Inner: escena.SanearInterior(f.Inner), Bevel: escena.SanearBisel(f.Bevel),
	}
	if o, ok := dibujo.Finito(f.Opacity); ok && o < 1 {
		out.Opacity = elMismo(f.Opacity, max(0, o))
	}
	if imagen {
		out.Src, out.Crop, out.Tone = f.Src, f.Crop.Limpio(), escena.SanearCorreccion(f.Tone)
		if out.Crop != nil && *out.Crop == *f.Crop {
			out.Crop = f.Crop
		}
		return out, true
	}
	f.formaEn(&out)
	return out, true
}

// formaEn sanea en `out` lo propio de una forma: colores, trazo y texto.
func (f Figura) formaEn(out *Figura) {
	out.Shape, out.Fill, out.Stroke = f.Shape, cmp.Or(escena.SanearDegradado(f.Fill), colorDeFigura(f.Fill)), colorDeFigura(f.Stroke)
	serie := dibujo.GrosorDeSerie(f.Shape)
	if g := dibujo.GrosorDe(f.StrokeWidth, serie); g != serie {
		out.StrokeWidth = elMismo(f.StrokeWidth, g)
	}
	if slices.Contains(editor.Trazos, f.Dash) {
		out.Dash = f.Dash
	}
	if out.esLinea() { // una línea no lleva texto
		return
	}
	texto := []rune(strings.ReplaceAll(strings.ReplaceAll(f.Text, "\r\n", "\n"), "\r", "\n"))
	if s := string(texto[:min(len(texto), MaxTextoFigura)]); jsTrimCalc(s) != "" {
		out.Text = s
	}
	if n := redondearJS(f.Size); f.Size > 0 && n != LetraFigura {
		out.Size = min(letraFiguraMax, max(letraFiguraMin, n))
	}
	out.Bold = f.Bold
	if reHex.MatchString(f.Color) {
		out.Color = f.Color
	}
	if f.Align == "left" || f.Align == "right" {
		out.Align = f.Align
	}
	if f.VAlign == "top" || f.VAlign == "bottom" {
		out.VAlign = f.VAlign
	}
}

// elMismo es `v` en el puntero que ya lo tiene, si lo tiene: una figura sin cambios es la misma.
func elMismo(p *float64, v float64) *float64 {
	if p != nil && *p == v {
		return p
	}
	return &v
}

func formaConocidaDeFigura(forma string) bool {
	_, ok := editor.FormaDe(forma)
	return ok
}

func colorDeFigura(c string) string {
	if c == transparente || reHex.MatchString(c) {
		return c
	}
	return ""
}

func posicionFigura(n float64) float64 { return min(TopePosicion, max(0, redondearJS(n))) }
func ladoFigura(n float64) float64     { return min(FiguraMax, max(FiguraMin, redondearJS(n))) }

func (f Figura) esLinea() bool { return f.Shape == "line" || f.Shape == "arrow" }

// conTexto dice si se puede escribir en ella.
func (f Figura) conTexto() bool { return f.Kind == "shape" && !f.esLinea() }

func (f Figura) letra() float64 { return cmp.Or(f.Size, LetraFigura) }

func (f Figura) rect() dibujo.Rect { return dibujo.Rect{X: f.X, Y: f.Y, W: f.W, H: f.H} }

// en es la figura en ese sitio y con ese tamaño, dentro de los topes.
func (f Figura) en(r dibujo.Rect) Figura {
	f.X, f.Y, f.W, f.H = posicionFigura(r.X), posicionFigura(r.Y), ladoFigura(r.W), ladoFigura(r.H)
	return f
}

// Tinta es la del texto (`tintaDe`): la suya o, de blanco y negro, la que más se lee.
func (f Figura) Tinta() string {
	if f.Color != "" {
		return f.Color
	}
	fondo := escena.ColorMedio(cmp.Or(f.Fill, dibujo.RellenoForma))
	if fondo == transparente {
		return tintaFigura
	}
	blanco, _ := model.Contraste("#FFFFFF", fondo)
	negro, _ := model.Contraste(tintaFigura, fondo)
	if blanco >= negro {
		return "#FFFFFF"
	}
	return tintaFigura
}

// medidasImagen es lo que mide una imagen al insertarla: su tamaño, reducida si no cabe en
// 480 × 360.
func medidasImagen(nw, nh float64) (w, h float64) {
	k := min(1, 480/max(1, nw), 360/max(1, nh))
	return ladoFigura(nw * k), ladoFigura(nh * k)
}

// FormaTexto es la «forma» del cuadro de texto en la orden de insertar.
const FormaTexto = "text"

// nuevaForma es una forma recién puesta en (x, y); FormaTexto, un cuadro de texto: blanco y con
// borde fino.
func nuevaForma(que string, x, y float64) Figura {
	f := Figura{Kind: "shape", Shape: que, X: x, Y: y, W: 160, H: 96}
	if que == FormaTexto {
		fino := 1.0
		f.Shape, f.W, f.H = "rect", 200, 80
		f.Fill, f.Stroke, f.StrokeWidth, f.Align, f.VAlign = "#FFFFFF", "#94A3B8", &fino, "left", "top"
	}
	if f.esLinea() {
		f.H = 24
	}
	if escena.DeCatalogo(que) {
		w, h := escena.CajaDeForma(que, f.W, f.H)
		f.W, f.H = ladoFigura(w), ladoFigura(h)
	}
	if escena.SoloLineas(que) {
		f.Fill = transparente
	}
	return f
}

// ---- en el libro ----

// Figuras son las de la hoja activa, del fondo al frente.
func (l *Libro) Figuras() []Figura { return l.h().figuras }

// Figura es la de ese id en la hoja activa.
func (l *Libro) Figura(id string) (Figura, bool) {
	i := slices.IndexFunc(l.h().figuras, func(f Figura) bool { return f.ID == id })
	if i < 0 {
		return Figura{}, false
	}
	return l.h().figuras[i], true
}

// cambiarFiguras pone la lista que devuelva `f`, que recibe una copia; false si queda igual.
func (l *Libro) cambiarFiguras(f func([]Figura) []Figura) bool {
	antes := l.h().figuras
	nuevas := f(slices0(antes))
	if slices.Equal(antes, nuevas) {
		return false
	}
	if len(nuevas) == 0 {
		nuevas = nil
	}
	l.anotar()
	l.h().figuras = nuevas
	l.version++
	return true
}

// AnadirFigura pone una figura nueva encima de todas y dice su id; "" si no vale.
func (l *Libro) AnadirFigura(f Figura) string {
	f.ID = ""
	f, ok := f.saneada()
	if !ok || !l.cambiarFiguras(func(fs []Figura) []Figura { return append(fs, f) }) {
		return ""
	}
	return f.ID
}

// CambiarFigura es `conFigura`: la de ese id, con el cambio y saneada; si no vale, como estaba.
func (l *Libro) CambiarFigura(id string, cambio func(*Figura)) bool {
	return l.cambiarFiguras(func(fs []Figura) []Figura {
		for i, f := range fs {
			if f.ID != id {
				continue
			}
			cambio(&f)
			if f, ok := f.saneada(); ok {
				fs[i] = f
			}
		}
		return fs
	})
}

// QuitarFigura la quita de la hoja.
func (l *Libro) QuitarFigura(id string) bool {
	return l.cambiarFiguras(func(fs []Figura) []Figura {
		return slices.DeleteFunc(fs, func(f Figura) bool { return f.ID == id })
	})
}

// OrdenarFigura la trae al frente o la lleva al fondo (`reorderZ`).
func (l *Libro) OrdenarFigura(id string, alFrente bool) bool {
	return l.cambiarFiguras(func(fs []Figura) []Figura {
		i := slices.IndexFunc(fs, func(f Figura) bool { return f.ID == id })
		if i < 0 {
			return fs
		}
		f := fs[i]
		fs = slices.Delete(fs, i, i+1)
		if alFrente {
			return append(fs, f)
		}
		return slices.Insert(fs, 0, f)
	})
}
