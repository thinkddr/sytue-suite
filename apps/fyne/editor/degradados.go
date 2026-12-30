// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// El relleno degradado, debajo de la paleta de una forma (`Degradados.tsx`): hacia dónde va y, si ya
// lo lleva, sus dos colores y su ángulo. Uno con más paradas —de Office o de LibreOffice— las
// conserva. Elegir un color de la paleta lo quita.

var haciaDegradado = []struct {
	clave  string
	radial bool
	giro   int
}{
	{"gradient.right", false, 0},
	{"gradient.down", false, 90},
	{"gradient.downRight", false, 45},
	{"gradient.downLeft", false, 135},
	{"gradient.center", true, 0},
}

// seccionDegradados son sus controles; `elegir` recibe el relleno y cierra la paleta.
func (m *MuestraCinta) seccionDegradados(elegir func(string)) []fyne.CanvasObject {
	suyo := m.Color
	if s := escena.SanearDegradado(suyo); s != "" {
		suyo = s
	}
	rotulo := func(clave string) fyne.CanvasObject {
		return ui.NuevoRotulo(m.ctx.Traducir(clave), tema.Texto2XS, ui.Normal, "text-muted")
	}
	celdas := make([]fyne.CanvasObject, len(haciaDegradado))
	for i, h := range haciaDegradado {
		v := escena.OrientarDegradado(suyo, h.radial, h.giro)
		celdas[i] = nuevaCeldaPaleta(v, m.ctx.Traducir(h.clave), v == suyo, func() { elegir(v) })
	}
	m.degradados = &rejillaPaleta{celdas: celdas}
	objs := []fyne.CanvasObject{rotulo("gradient.label"), m.degradados}
	d, ok := escena.LeerDegradado(suyo)
	m.extremos = nil
	if !ok {
		return objs
	}
	campo := func(clave, valor string, poner func(string) bool) {
		e := campoDePaleta(m.ctx.Traducir(clave), valor, poner)
		e.Ancho = MedidaPaleta(ColumnasPaleta).Width
		m.extremos = append(m.extremos, e)
		objs = append(objs, container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, rotulo(clave), e))
	}
	for i, clave := range []string{"gradient.from", "gradient.to"} {
		p := d.Paradas[i*(len(d.Paradas)-1)]
		campo(clave, p.Color, func(s string) bool {
			hex, ok := NormalizarHex(s)
			if ok {
				elegir(escena.ConExtremo(suyo, i == 1, hex))
			}
			return ok
		})
	}
	if !d.Radial {
		campo("gradient.angle", strconv.Itoa(d.Giro), func(s string) bool {
			g, err := strconv.Atoi(s)
			if err == nil {
				elegir(escena.OrientarDegradado(suyo, false, g))
			}
			return err == nil
		})
	}
	return objs
}

// campoDePaleta es uno que se pone con Intro; si `poner` dice que no vale, se marca.
func campoDePaleta(rotulo, valor string, poner func(string) bool) *ui.Entrada {
	e := ui.NuevaEntrada("").Con(ui.CampoSM)
	e.Rotulo = rotulo
	e.PonerTexto(valor)
	marcar := func(mal bool) {
		if e.Invalida != mal {
			e.Invalida = mal
			e.Refresh()
		}
	}
	e.AlCambiar(func(string) { marcar(false) })
	e.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		if !poner(e.Texto()) {
			marcar(true)
		}
		return true
	}
	return e
}

// dibujoDegradado es la muestra de uno, sin borde; nil si el relleno no lo es.
func dibujoDegradado(relleno string, lado float32) *iconos.Dibujo {
	defs := escena.DefsDegradado(relleno)
	if defs == "" {
		return nil
	}
	return iconos.DeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24">`+defs+
		`<rect x="0" y="0" width="24" height="24" rx="2" fill="`+escena.PinturaDe(relleno)+`"/></svg>`), fyne.NewSquareSize(lado))
}
