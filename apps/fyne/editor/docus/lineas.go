// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Los números de línea de «Disposición» (numeracion.Lineas), en el margen de cada página o, en unas
// columnas, al lado de la suya. Es `canvas/lineas.ts` con `NumerosDeLinea.tsx`: no cuentan ni las tablas, ni
// los cuadros de texto, ni las notas, ni los encabezados y los pies; una figura es un renglón.

// lineaMaq es un renglón que cuenta, en px desde la esquina del texto: dónde acaba su número y su base.
type lineaMaq struct {
	numeracion.SitioDeLinea
	x, base float32
}

// renglonesConNumero son los del texto, por su orden, y lo que dice cada sección.
func (f *Folio) renglonesConNumero() (secciones []numeracion.Lineas, out []lineaMaq) {
	if !f.conHojas() || len(f.hojas) == 0 {
		return nil, nil
	}
	hay := false
	secciones = make([]numeracion.Lineas, len(f.secciones))
	for i := range f.secciones {
		if secciones[i] = f.secciones[i].Pagina.Lineas; i == 0 {
			secciones[i] = f.pagina.Lineas
		}
		hay = hay || secciones[i] != numeracion.Lineas{}
	}
	if !hay {
		return nil, nil
	}
	for i := range f.cajas {
		c := &f.cajas[i]
		s := c.b.Seccion
		if s >= len(secciones) || secciones[s] == (numeracion.Lineas{}) || !c.cuenta() {
			continue
		}
		x := f.papeles[s].dx - numeracion.SeparaLinea
		if c.colDer != 0 && c.colIzq > -1e8 { // desde la segunda columna
			x = c.colIzq + huecoColumnas/2 - numeracion.SeparaLineaEntreColumna
		}
		anadir := func(base float32) {
			out = append(out, lineaMaq{numeracion.SitioDeLinea{Seccion: s, Pagina: f.hojaEn(base)}, x, base})
		}
		if c.b.Tipo == rico.Figura {
			anadir(c.y + c.alto)
			continue
		}
		for k := range c.lineas {
			if l := &c.lineas[k]; l.alto > 0 {
				anadir(c.y + c.arribaTexto + l.y + l.base)
			}
		}
	}
	return secciones, out
}

// cuenta dice si los renglones de la caja llevan número.
func (c *caja) cuenta() bool {
	enCuadro := c.recuadro != nil && c.recuadro.cuadro != nil
	return c.tabla == nil && !c.aparte && !enCuadro && c.b.Region == "" && !c.b.Notas && !c.b.Oculta && !c.b.SinNumeros() &&
		c.b.Tipo != rico.Regla && c.b.Tipo != rico.SaltoPagina
}

func (f *Folio) pintarNumerosDeLinea(objs []fyne.CanvasObject, ox, oy, z, yMin, yMax float32) []fyne.CanvasObject {
	secciones, renglones := f.renglonesConNumero()
	sitios := make([]numeracion.SitioDeLinea, len(renglones))
	for i := range renglones {
		sitios[i] = renglones[i].SitioDeLinea
	}
	est := rico.Estilo{Tamano: numeracion.CuerpoDeLinea, Color: TintaRegla}
	for i, n := range numeracion.NumerarLineas(secciones, sitios) {
		r := &renglones[i]
		if n == 0 || r.base < yMin || r.base-est.Tamano > yMax {
			continue
		}
		t := textoContenido(strconv.Itoa(n), est, z)
		t.Move(fyne.NewPos(ox+r.x*z-t.MinSize().Width, oy+(r.base-ascFuente*est.Tamano)*z))
		objs = append(objs, t)
	}
	return objs
}

// alternarNumeros quita los números de los párrafos de la selección o, si ya no los lleva ninguno, se los
// devuelve.
func (f *Folio) alternarNumeros(a, b punto) {
	valor := ""
	for _, i := range f.indices(f.lugaresSeleccion(a, b)) {
		if !f.bloques[i].SinNumeros() {
			valor = "no"
		}
	}
	f.porBloques(a, b, func(_ rico.Bloque, e *rico.Edicion) bool { return e.PonerBloque(numeracion.PropSinLineas, valor) })
}

func cuerpoLineas(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	ahora := f.Pagina().Lineas
	desde, cada := strconv.Itoa(max(ahora.Desde, 1)), strconv.Itoa(max(ahora.Cada, 1))
	leer := func() (n numeracion.Lineas, vale bool) {
		d, unDesde := enteroDe(desde, 1)
		k, unCada := enteroDe(cada, 1)
		return numeracion.Lineas{Cada: k, Desde: d}, unDesde && unCada && d <= numeracion.DesdeMax && k <= numeracion.CadaMax
	}
	modos := make([]*editor.BotonPequeno, 0, 4)
	campos := make([]*ui.Entrada, 0, 2)
	campo := func(valor *string) *ui.Entrada {
		e := campoCuerpo("", *valor, func(s string) {
			*valor = s
			_, vale := leer()
			for _, e := range campos {
				e.Invalida = !vale
				e.Refresh()
			}
			for _, m := range modos[1:] {
				m.Inerte = !vale
				m.Refresh()
			}
		}, nil)
		campos = append(campos, e)
		return e
	}
	numeros := rejilla(2,
		rotulado(c.Traducir("list.startAt"), campo(&desde)), rotulado(c.Traducir("lineNumbers.every"), campo(&cada)))
	caja := container.New(ui.Columna{Hueco: tema.Espacio(1)})
	for _, m := range [][2]string{
		{"", "lineNumbers.none"},
		{numeracion.LineasSeguidas, "lineNumbers.continuous"},
		{numeracion.LineasPorPagina, "lineNumbers.page"},
		{numeracion.LineasPorSeccion, "lineNumbers.section"},
	} {
		b := fichaElegible(c.Traducir(m[1]), m[0] == ahora.Modo, func() {
			p := f.Pagina()
			p.Lineas = numeracion.Lineas{}
			if m[0] != "" {
				p.Lineas, _ = leer()
				p.Lineas.Modo = m[0]
			}
			cerrar()
			f.GuardarPagina(p)
			if c.Refrescar != nil {
				c.Refrescar()
			}
		})
		modos = append(modos, b)
		caja.Add(b)
	}
	sin := f.conCursor && f.cur.b < len(f.bloques) && f.bloques[f.cur.b].SinNumeros()
	o, _ := formulario(numeros, caja, casillaDe(c.Traducir("lineNumbers.skip"), sin, func(bool) { c.Mandar(editor.SinNumerosDeLinea, "") }))
	return o
}
