// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"maps"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

/*
Cambiar los campos que ya están en el formulario (`CamposAEditar.tsx` de la web). Con la
herramienta de campos se ven todos, con su nombre: se cogen, se estiran, se duplican, se
quitan y se cambian sus propiedades. Arrastrando fuera de ellos se pone otro. Con Mayúsculas
se eligen varios.
*/

// campoElegido es uno de los que se están cambiando: su nombre y cuál de sus sitios. Sin
// nombre, ninguno.
type campoElegido struct {
	nombre string
	sitio  int
}

// campoPuesto es un campo en uno de sus sitios, tal como se ve al cambiarlos. El ratón lo
// coge la tapa, que está encima; con el tabulador se llega a él y con Intro se elige.
type campoPuesto struct {
	ui.Pulsable
	cual campoElegido
	// turno es el suyo en la página, con el tabulador.
	turno int
	x     Campo
	s     SitioDeCampo
}

// camposPuestos son los de esa hoja, en el orden del tabulador.
func (p *Pantalla) camposPuestos(h *Hoja) []fyne.CanvasObject {
	// Los de un XFA dinámico salen de su plantilla: no están en el PDF.
	if p.Contenido.XFA == "dinamico" || !p.barra.PuedeAnotar {
		return nil
	}
	var out []fyne.CanvasObject
	for i, c := range p.Contenido.camposPorPagina()[h.pagina.Numero-1] {
		if c.x.Nombre == "" {
			continue // sin nombre no hay cómo pedirle nada
		}
		z := &campoPuesto{cual: campoElegido{c.x.Nombre, c.i}, turno: i + 1, x: c.x, s: c.s}
		z.Nombre = nombreDeCampo(c.x, c.s)
		z.AlPulsar = func() { p.pulsarCampo(h, z.cual, p.sumando()) }
		z.ExtendBaseWidget(z)
		out = append(out, z)
	}
	return out
}

func (z *campoPuesto) CreateRenderer() fyne.WidgetRenderer {
	r := &campoPuestoRenderer{z: z, fondo: canvas.NewRectangle(color.Transparent), nombre: canvas.NewText("", color.Black)}
	r.Refresh()
	return r
}

type campoPuestoRenderer struct {
	z      *campoPuesto
	fondo  *canvas.Rectangle
	nombre *canvas.Text
}

func (r *campoPuestoRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *campoPuestoRenderer) Destroy()           {}
func (r *campoPuestoRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.fondo, r.nombre}
}

func (r *campoPuestoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	a := tema.Color("accent", v)
	r.fondo.StrokeColor, r.fondo.StrokeWidth = a, tema.Borde
	r.fondo.FillColor = color.NRGBA{R: a.R, G: a.G, B: a.B, A: 31}
	if r.z.Enfocado() {
		r.fondo.StrokeWidth, r.fondo.FillColor = 2*tema.Borde, color.NRGBA{R: a.R, G: a.G, B: a.B, A: 60}
	}
	// El papel es blanco en cualquier tema: la tinta también es la del claro.
	r.nombre.Color = tema.Color("accent-text", tema.Claro)
	r.Layout(r.z.Size())
	canvas.Refresh(r.z)
}

// Layout pone dentro su turno y su nombre; lo que no cabe se corta.
func (r *campoPuestoRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	margen := tema.Espacio(0.5)
	r.nombre.Text = ""
	if e := tema.Texto2XS; t.Height >= e.Tam && t.Width > 2*margen {
		turno := strconv.Itoa(r.z.turno) + "."
		ui.Truncar(r.nombre, turno+" "+r.z.x.Nombre, e, ui.Normal, t.Width-2*margen)
		if !strings.HasPrefix(r.nombre.Text, turno) {
			r.nombre.Text = turno // «1…» podría ser el 1 o el 12
		}
		ui.ColocarTexto(r.nombre, e, margen, min((t.Height-e.Linea)/2, 0))
	}
}

// campoEn es el campo que hay en ese punto del SVG de la hoja, el de encima si hay varios.
func (p *Pantalla) campoEn(h *Hoja, q [2]float64) campoElegido {
	for _, o := range slices.Backward(h.puestos) {
		z, ok := o.(*campoPuesto)
		if !ok {
			continue
		}
		c := RectEnSVG(h.pagina, z.s.Rect)
		if q[0] >= c.X && q[0] <= c.X+c.Ancho && q[1] >= c.Y && q[1] <= c.Y+c.Alto {
			return z.cual
		}
	}
	return campoElegido{}
}

// elegirCampos los elige, todos de una página; sin ninguno suelta los que hubiera.
func (p *Pantalla) elegirCampos(cuales []campoElegido) {
	if !slices.Equal(p.campos, cuales) {
		p.campos = cuales
		p.ponerMarcos()
	}
}

// pulsarCampo lo elige; con `sumar`, junto a los que hubiera en su página, o lo quita de
// ellos.
func (p *Pantalla) pulsarCampo(h *Hoja, cual campoElegido, sumar bool) {
	cuales := []campoElegido{cual}
	if sumar {
		cuales = nil
		for _, c := range p.camposElegidos() {
			if c.s.Pagina == h.pagina.Numero-1 {
				cuales = append(cuales, c.cual())
			}
		}
		if i := slices.Index(cuales, cual); i >= 0 {
			cuales = slices.Delete(cuales, i, i+1)
		} else {
			cuales = append(cuales, cual)
		}
	}
	p.elegirCampos(cuales)
	if h.marco != nil {
		h.marco.tomarFoco()
	}
}

// campoPuestoDe es ese campo y su sitio, si siguen en el documento.
func (p *Pantalla) campoPuestoDe(c campoElegido) (campoEnSitio, bool) {
	if p.Contenido == nil || c.nombre == "" {
		return campoEnSitio{}, false
	}
	i := slices.IndexFunc(p.Contenido.Campos, func(x Campo) bool { return x.Nombre == c.nombre && c.sitio < len(x.Sitios) })
	if i < 0 {
		return campoEnSitio{}, false
	}
	x := p.Contenido.Campos[i]
	return campoEnSitio{x: x, s: x.Sitios[c.sitio], i: c.sitio}, true
}

// camposElegidos son los elegidos que siguen en el documento, en el orden en que se eligieron.
func (p *Pantalla) camposElegidos() []campoEnSitio {
	var out []campoEnSitio
	for _, c := range p.campos {
		if x, ok := p.campoPuestoDe(c); ok {
			out = append(out, x)
		}
	}
	return out
}

// marcoDeCampos es el marco de los elegidos si son de esa hoja; nil si no.
func (p *Pantalla) marcoDeCampos(h *Hoja) *marcoMovil {
	suyos := p.camposElegidos()
	if len(suyos) == 0 || suyos[0].s.Pagina != h.pagina.Numero-1 {
		return nil
	}
	cuales := make([]campoElegido, len(suyos))
	rects := make([]Rect, len(suyos))
	for i, x := range suyos {
		cuales[i], rects[i] = x.cual(), x.s.Rect
	}
	c := cogible{
		rect: suyos[0].s.Rect, asas: porEsquinas,
		nombre: nombreDeCampo(suyos[0].x, suyos[0].s), teclas: p.t("pdf.field.keys"),
		borrar: func() { p.cambiarCampos(cuales, map[string]any{"borrar": true}, nil) },
		abrir:  func() { p.abrirPropiedadesDeCampos(cuales...) },
		soltar: func() { p.elegirCampos(nil) },
		// El marco de varios tapa lo que hay entre ellos.
		pulsar: func(g Gesto) {
			if otro := p.campoEn(h, g.Desde); otro.nombre != "" {
				p.pulsarCampo(h, otro, p.sumando())
			}
		},
	}
	if len(suyos) > 1 {
		c.abarcar(h.pagina, rects)
		for _, x := range suyos[1:] {
			c.nombre += ", " + nombreDeCampo(x.x, x.s)
		}
	}
	c.cambiar = func(cambio map[string]any, hecho func(bool)) {
		rect, _ := cambio["rect"].(Rect)
		quedan := []Rect{rect}
		if len(suyos) > 1 {
			quedan = c.llevados(rects, rect)
		}
		p.colocarCampos(cuales, quedan, hecho)
	}
	return p.nuevoMarco(h, c, p.opcionesDeCampos(suyos, cuales, c, func(como string) {
		p.colocarCampos(cuales, acomodarRects(h.pagina, rects, como), nil)
	}))
}

// opcionesDeCampos es lo que se les puede hacer, junto a ellos.
func (p *Pantalla) opcionesDeCampos(suyos []campoEnSitio, cuales []campoElegido, c cogible, colocar func(como string)) fyne.CanvasObject {
	accion := func(clave, tinta string, f func()) *Accion {
		return altoTactil(enlaceBoton(p.t(clave), tinta, func() {
			if !p.Trabajando {
				f()
			}
		}))
	}
	fila := []fyne.CanvasObject{
		accion("drawing.properties", "primary-text", c.abrir),
		altoTactil(p.menuDeAcomodo(acomodos, len(suyos), colocar)),
		accion("slides.layout.duplicate", "primary-text", func() { p.duplicarCampos(cuales) }),
	}
	// Una firma es de un solo sitio.
	if p.Contenido.Total > 1 && !slices.ContainsFunc(suyos, func(x campoEnSitio) bool { return x.x.Tipo == "firma" }) {
		fila = append(fila, accion("pdf.field.repeat", "primary-text", func() { p.abrirRepetirCampos(cuales) }))
	}
	fila = append(p.conElegirVarios(fila), accion("pdf.comments.delete", "danger-text", c.borrar))
	return enCajaDeOpciones(p.enFlujo(tema.Espacio(1), fila))
}

// gestoSobreCampo coge el campo que hay donde empieza el gesto. Dice si se encargó: si no,
// el gesto dibuja otro.
func (p *Pantalla) gestoSobreCampo(h *Hoja, g Gesto, fin, sumar bool) bool {
	c := p.campoEn(h, g.Desde)
	switch {
	case c.nombre == "":
		p.elegirCampos(nil)
		return false
	case sumar:
		if fin {
			p.pulsarCampo(h, c, true)
		}
		return true
	case !slices.Contains(p.campos, c):
		p.elegirCampos([]campoElegido{c})
	}
	h.marco.seguir(g, fin)
	return true
}

// cambiarCampos cambia lo mismo en esos sitios, y los deja elegidos como queden.
func (p *Pantalla) cambiarCampos(cuales []campoElegido, cambio map[string]any, hecho func(bool)) {
	datos := make([]map[string]any, len(cuales))
	for i := range cuales {
		datos[i] = maps.Clone(cambio)
	}
	p.aplicarACampos(cuales, datos, func(bien bool) {
		if bien {
			if n, ok := cambio["nuevo_nombre"].(string); ok {
				p.campos = []campoElegido{{strings.TrimSpace(n), cuales[0].sitio}}
			}
			if cambio["borrar"] == true {
				p.elegirCampos(nil)
			}
		}
		if hecho != nil {
			hecho(bien)
		}
	})
}

// colocarCampos lleva cada uno a su rectángulo.
func (p *Pantalla) colocarCampos(cuales []campoElegido, rects []Rect, hecho func(bool)) {
	datos := make([]map[string]any, len(cuales))
	for i, r := range rects {
		datos[i] = map[string]any{"rect": r}
	}
	p.aplicarACampos(cuales, datos, hecho)
}

func (p *Pantalla) aplicarACampos(cuales []campoElegido, datos []map[string]any, hecho func(bool)) {
	for i, c := range cuales {
		datos[i]["nombre"], datos[i]["sitio"] = c.nombre, c.sitio
	}
	// De atrás adelante: al quitar uno, los sitios que le siguen en su campo cambian de número.
	slices.SortStableFunc(datos, func(a, b map[string]any) int {
		x, _ := a["sitio"].(int)
		y, _ := b["sitio"].(int)
		return y - x
	})
	p.Aplicar(api.PDFCambio{Op: "cambiar-campos", Datos: datos}, p.t("pdf.saved.fieldsChanged"), func(bien bool) {
		if hecho != nil {
			hecho(bien)
		}
		p.marcoEnfocado = bien && len(p.campos) > 0 // también si se pidió desde un menú
	})
}
