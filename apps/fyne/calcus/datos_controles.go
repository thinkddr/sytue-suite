// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// Lo que comparten los dos diálogos de datos externos: «Traer datos de fuera» y los pasos
// de una consulta.

// controlesDatos son los de un diálogo que se vuelve a armar entero con cada cambio.
type controlesDatos struct {
	lz *Lienzo
	// piezas son los controles ya hechos, por su nombre: duran lo que el diálogo para no
	// perder el foco ni el cursor al repintar.
	piezas map[string]fyne.CanvasObject
	ancho  float32 // el del cuerpo del diálogo
}

func (x *controlesDatos) t(clave string, vars ...i18n.Vars) string {
	if len(vars) > 0 {
		return x.lz.t(clave, vars[0])
	}
	return x.lz.t(clave, nil)
}

func piezaDe[T fyne.CanvasObject](x *controlesDatos, id string, nueva func() T) T {
	if p, ok := x.piezas[id].(T); ok {
		return p
	}
	p := nueva()
	x.piezas[id] = p
	return p
}

// atar une un campo con el valor que edita. El valor se pide cada vez: los parámetros de una
// API cambian de sitio al quitar uno.
func atar(e *ui.Entrada, valor func() *string, alCambiar func()) {
	e.AlCambiar(func(s string) {
		if p := valor(); *p != s {
			*p = s
			alCambiar()
		}
	})
	if p := valor(); e.Texto() != *p {
		e.PonerTexto(*p)
	}
}

func (x *controlesDatos) campo(id, rotulo, marca string, valor func() *string, alCambiar func()) *ui.Entrada {
	e := piezaDe(x, id, func() *ui.Entrada { return ui.NuevaEntrada("") })
	e.Rotulo = rotulo
	e.PonerMarcaDeAgua(marca)
	atar(e, valor, alCambiar)
	return e
}

func (x *controlesDatos) boton(id, rotulo string, v ui.Variante, talla ui.Talla, al func()) *ui.Boton {
	b := piezaDe(x, id, func() *ui.Boton { return ui.NuevoBoton("", nil) }).Con(v, talla)
	b.Texto, b.AlPulsar, b.Inerte, b.Cargando = rotulo, al, false, false
	return b
}

func (x *controlesDatos) selector(id, rotulo string, opciones []string, elegida int, al func(int)) *ui.Selector {
	s := piezaDe(x, id, func() *ui.Selector { return ui.NuevoSelector(nil, nil) })
	s.Rotulo, s.Opciones, s.Elegida, s.AlElegir = rotulo, opciones, elegida, al
	return s
}

// grupoDe es ui.GrupoCampo con el error partido a ese ancho: el suyo es de una línea y en un
// teléfono se salía del diálogo.
func grupoDe(rotulo string, obligatorio bool, o fyne.CanvasObject, ayuda, err string, ancho float32) fyne.CanvasObject {
	if err == "" {
		return ui.GrupoCampo(rotulo, obligatorio, o, ayuda, "")
	}
	return columnaDe(ui.HuecoGrupoCampo, ui.GrupoCampo(rotulo, obligatorio, o, "", ""), ui.LineaErrorA(err, ancho))
}

func (x *controlesDatos) meta(texto string) fyne.CanvasObject {
	return ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, "text-subtle", varianteActual())
}

func (x *controlesDatos) pista(tono ui.TonoAyuda, texto string) fyne.CanvasObject {
	p := ui.NuevaPistaCampo(texto).ConTono(tono)
	p.Ancho = x.ancho
	return p
}

func (x *controlesDatos) ayuda(tono ui.TonoAyuda, titulo, cuerpo string) fyne.CanvasObject {
	return ayudaDe(tono, titulo, cuerpo, x.ancho)
}

// ayudaDe es un bloque de ayuda ya con su ancho, que es de donde sale su alto mínimo.
func ayudaDe(tono ui.TonoAyuda, titulo, cuerpo string, ancho float32) fyne.CanvasObject {
	a := ui.NuevaAyudaEnLinea(cuerpo).ConTitulo(titulo).ConTono(tono)
	a.Resize(ui.MedidaAyudaEnLinea(a, ancho))
	return a
}

func varianteActual() tema.Variante {
	return tema.De(fyne.CurrentApp().Settings().ThemeVariant())
}

func columnaDe(hueco float32, filas ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Columna{Hueco: hueco}, filas...)
}

const (
	// altoDeVista es el `max-h-64` de la vista previa, y anchoColumnaVista el `max-w-52` de
	// una columna.
	altoDeVista       float32 = 64 * 0.25 * tema.Rem
	anchoColumnaVista float32 = 52 * 0.25 * tema.Rem
)

// tablaDeMuestra pinta las primeras filas de una tabla en una caja que se desplaza.
func tablaDeMuestra(t consulta.Tabla, tope int, ancho float32) fyne.CanvasObject {
	t.Filas = t.Filas[:min(len(t.Filas), tope)]
	g := t.Rejilla()
	cols := make([]ui.ColumnaTabla, len(g[0]))
	var total float32
	for c := range cols {
		w := ui.Medir(strings.ToUpper(g[0][c]), tema.TextoXS, ui.SemiNegrita).Width * 1.15 // la cabecera va en versalitas
		for _, f := range g[1:] {
			w = max(w, ui.Medir(f[c], tema.TextoBase, ui.Normal).Width)
		}
		cols[c] = ui.ColumnaTabla{Rotulo: g[0][c], Ancho: min(w+2*ui.MargenCelda+1, anchoColumnaVista)}
		total += cols[c].Ancho
	}
	if util := ancho - 2*tema.Borde; total < util && len(cols) > 0 {
		cols[len(cols)-1].Ancho += util - total
		total = util
	}
	tabla := ui.NuevaTabla(cols, func() int { return len(g) - 1 }, func(f, c int) string { return strings.Join(strings.Fields(g[f+1][c]), " ") })
	tabla.Vacia = ""
	alto := min(ui.AltoCabeceraTabla+float32(max(len(g)-1, 1))*ui.AltoFilaTabla(), altoDeVista)
	v := varianteActual()
	return ui.DentroDeCaja(ui.NuevaCaja(color.NRGBA{}, tema.Color("border", v), tema.RadioMD).ConTrazo(), ui.MargenXY(tema.Borde, tema.Borde),
		container.New(ui.AltoFijo(alto), container.NewHScroll(ui.AlAncho(total, tabla))))
}

// ---- campos lado a lado ----

// filaDeCampos es `flex flex-wrap`: los de ancho fijo con el suyo y los de 0, `flex-1`, a
// partes iguales, todos por arriba. Si a los elásticos les quedan menos de minimoDeCampo, uno
// por fila, salvo que vayan `juntos`.
//
// No vale ui.FilaAuto: centra en vertical, y un campo con ayuda y otro sin ella salían a dos
// alturas.
type filaDeCampos struct {
	anchos []float32
	hueco  float32
	juntos bool
	centro bool    // `items-center`: los más bajos que la fila, a media altura
	ancho  float32 // el del último reparto, para MinSize
}

const minimoDeCampo float32 = 52 * 0.25 * tema.Rem // `min-w-52`

func enFila(anchos []float32, campos ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&filaDeCampos{anchos: anchos, hueco: tema.Espacio(3)}, campos...)
}

// reparto da a cada campo su ancho; nil si van uno por fila.
func (f *filaDeCampos) reparto(ancho float32) []float32 {
	libre, elasticos := ancho-f.hueco*float32(len(f.anchos)-1), 0
	for _, w := range f.anchos {
		libre -= w
		if w == 0 {
			elasticos++
		}
	}
	cada := libre / float32(max(elasticos, 1))
	if !f.juntos && (libre < 0 || elasticos > 0 && cada < minimoDeCampo) {
		return nil
	}
	out := make([]float32, len(f.anchos))
	for i, w := range f.anchos {
		if out[i] = w; w == 0 {
			out[i] = max(cada, 0)
		}
	}
	return out
}

func (f *filaDeCampos) recorrer(objs []fyne.CanvasObject, ancho float32, poner func(o fyne.CanvasObject, x, y, w, h float32)) (alto float32) {
	anchos := f.reparto(ancho)
	var x, y float32
	for i, o := range objs {
		w := ancho
		if anchos != nil {
			w = anchos[i]
		}
		h := ui.AltoA(o, w)
		poner(o, x, y, w, h)
		alto = max(alto, y+h)
		if anchos != nil {
			x += w + f.hueco
		} else {
			y += h + f.hueco
		}
	}
	return alto
}

// AltoCon es lo que ocupa a ese ancho (ui.AltoA).
func (f *filaDeCampos) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return f.recorrer(objs, ancho, func(fyne.CanvasObject, float32, float32, float32, float32) {})
}

func (f *filaDeCampos) MinSize(objs []fyne.CanvasObject) fyne.Size {
	ancho := f.ancho
	if ancho <= 0 {
		ancho = 1 << 12 // sin colocar aún: lado a lado
	}
	return fyne.NewSize(0, f.AltoCon(objs, ancho))
}

func (f *filaDeCampos) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	f.ancho = t.Width
	alto := f.AltoCon(objs, t.Width)
	f.recorrer(objs, t.Width, func(o fyne.CanvasObject, x, y, w, h float32) {
		if f.centro {
			y += (alto - h) / 2
		}
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(w, h))
	})
}
