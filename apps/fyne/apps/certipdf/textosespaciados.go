// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"maps"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

/*
Lo que separa los renglones, los párrafos, las letras y las palabras de un texto, y lo anchas que
van sus letras. En la web es un desplegable que guarda cada casilla; aquí, un cuadro que guarda las
que se cambien de una vez.
*/

// sinComun es lo que tienen varios textos en lo que no van igual.
var sinComun = math.Inf(1)

// casillaDeEspaciado es una, con los límites del motor.
type casillaDeEspaciado struct {
	campo, clave string
	desde, hasta float64
	// deLetras son de las letras, que pueden ser solo una parte; las demás, del texto entero.
	deLetras bool
}

var casillasDeEspaciado = []casillaDeEspaciado{
	{"renglones", "paragraph.lineHeight", 0.5, 10, false},
	{"entre_parrafos", "pdf.block.spacing.paragraphs", 0, 1000, false},
	{"entre_letras", "pdf.block.spacing.letters", -200, 200, true},
	{"entre_palabras", "pdf.block.spacing.words", -200, 200, false},
	{"ancho_letra", "pdf.block.spacing.width", 10, 500, true},
}

// anchura es lo ancha que va, en tanto por ciento.
func (l letra) anchura() float64 {
	if l.AnchoLetra == 0 {
		return 100
	}
	return l.AnchoLetra
}

// espaciadoDe es el de esos textos, con esa letra en común.
func espaciadoDe(suyos []TextoPuesto, l letra) map[string]float64 {
	comun := func(f func(TextoPuesto) float64) float64 {
		v := f(suyos[0])
		for _, t := range suyos[1:] {
			if math.Abs(f(t)-v) > 0.005 {
				return sinComun
			}
		}
		return v
	}
	return map[string]float64{
		"renglones":      comun(func(t TextoPuesto) float64 { return t.Interlineado / max(t.Tamano, 1) }),
		"entre_parrafos": comun(func(t TextoPuesto) float64 { return t.EntreParrafos }),
		"entre_letras":   l.EntreLetras,
		"entre_palabras": comun(func(t TextoPuesto) float64 { return t.EntrePalabras }),
		"ancho_letra":    l.anchura(),
	}
}

// espaciar pone ese cambio en un texto que aún no está en el documento.
func (t *TextoPuesto) espaciar(cambio map[string]any) {
	en := func(campo string, f func(float64)) {
		if v, ok := cambio[campo].(float64); ok {
			f(v)
		}
	}
	en("renglones", func(v float64) { t.Interlineado = v * t.Tamano })
	en("entre_parrafos", func(v float64) { t.EntreParrafos = v })
	en("entre_letras", func(v float64) { t.EntreLetras = v })
	en("entre_palabras", func(v float64) { t.EntrePalabras = v })
	en("ancho_letra", func(v float64) { t.AnchoLetra = v })
}

// espaciado es el de un texto que se añade, para el motor: lo que no es como siempre.
func (t TextoPuesto) espaciado() map[string]any {
	out := map[string]any{}
	if v := t.Interlineado / t.Tamano; math.Abs(v-interlineadoNuevo) > 1e-6 {
		out["renglones"] = v
	}
	for campo, v := range map[string]float64{
		"entre_parrafos": t.EntreParrafos, "entre_letras": t.EntreLetras, "entre_palabras": t.EntrePalabras, "ancho_letra": t.AnchoLetra,
	} {
		if v != 0 {
			out[campo] = v
		}
	}
	return out
}

// porPartes separa lo que cambia del texto entero de lo que cambia de unas letras.
func porPartes(cambio map[string]any) (entero, letras map[string]any) {
	entero, letras = map[string]any{}, maps.Clone(cambio)
	for _, c := range casillasDeEspaciado {
		if v, ok := cambio[c.campo]; ok && !c.deLetras {
			entero[c.campo] = v
			delete(letras, c.campo)
		}
	}
	return entero, letras
}

// botonDeEspaciado abre el cuadro con el espaciado de esos textos.
func (p *Pantalla) botonDeEspaciado(suyos []TextoPuesto, l letra, cambiar func(map[string]any)) fyne.CanvasObject {
	return editor.NuevoBotonCinta(iconos.EdInterlineado, p.t("pdf.block.spacing"), func() {
		p.elegirEspaciado(espaciadoDe(suyos, l), cambiar)
	})
}

// elegirEspaciado enseña el que hay y da lo que se cambie.
func (p *Pantalla) elegirEspaciado(hay map[string]float64, cambiar func(map[string]any)) {
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	if c == nil {
		return
	}
	d := &ui.Dialogo{Talla: ui.DialogoSM}
	ancho := ui.AnchoCuerpoDialogo(d, c.Size())
	filas := make([]fyne.CanvasObject, len(casillasDeEspaciado))
	campos := make([]*ui.Entrada, len(casillasDeEspaciado))
	antes := make([]string, len(casillasDeEspaciado))
	var si *ui.Boton
	// loNuevo es lo que se ha cambiado, y si todo lo escrito vale.
	loNuevo := func() (map[string]any, bool) {
		out := map[string]any{}
		for i, x := range casillasDeEspaciado {
			escrito := campos[i].Texto()
			if escrito == antes[i] {
				continue
			}
			v, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(escrito), ",", ".", 1), 64)
			if err != nil || !(v >= x.desde && v <= x.hasta) { // tampoco NaN
				return nil, false
			}
			out[x.campo] = v
		}
		return out, len(out) > 0
	}
	poner := func() {
		if cambio, bien := loNuevo(); bien {
			d.Cerrar()
			cambiar(cambio)
		}
	}
	for i, x := range casillasDeEspaciado {
		if v := hay[x.campo]; !math.IsInf(v, 0) {
			antes[i] = strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
		}
		campo := entradaDialogo("", tema.Espacio(20))
		campo.Rotulo = p.t(x.clave)
		campo.PonerTexto(antes[i])
		campo.AlCambiar(func(string) { _, bien := loNuevo(); si.Inerte = !bien; si.Refresh() })
		campo.AlTeclear = func(k *fyne.KeyEvent) bool {
			if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
				return false
			}
			poner()
			return true
		}
		campos[i] = campo
		filas[i] = container.New(aLosLados{}, textoDeDialogo(p.t(x.clave), ancho-tema.Espacio(24)), campo)
	}
	si = ui.NuevoBoton(p.t("pdf.apply"), poner).Con(ui.Primario, ui.TallaMD)
	si.Inerte = true
	d = ui.NuevoDialogo(p.t("pdf.block.spacing"), container.New(ui.Columna{Hueco: tema.Espacio(3)}, filas...)).
		Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo},
			ui.NuevoBoton(p.t("pdf.cancel"), func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD), si))
	d.Mostrar(c)
}
