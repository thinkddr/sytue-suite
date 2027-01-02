// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/copiatabla"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Las cuentas del gráfico de una tabla (`lib/grafico.ts`)
//
// Cuántos registros hay de cada opción de un campo de selección, o cuánto suma en ellos un
// campo numérico. El servicio resume columnas enteras, no por opción, así que se cuenta
// aquí: por eso hay que traer TODA la vista (todosLosRegistros), y si pasa del tope se dice
// que la cuenta es parcial.

const (
	// paginaEntera es el tamaño de página más grande que admite el servicio (`domain.MaxPagina`).
	paginaEntera = 500
	// topeGrafico es hasta cuántos registros se traen para un gráfico.
	topeGrafico = 10_000
)

// barra es la de una opción; valor "" es «sin valor».
type barra struct {
	valor string
	n     float64
}

// camposSumables son los que se pueden sumar: números, importes y fórmulas que dan un número.
func camposSumables(campos []api.BasesField) []api.BasesField {
	return slices.DeleteFunc(slices.Clone(campos), func(c api.BasesField) bool {
		return c.Kind == api.BasesKindRating || efectivo(c).Kind != api.BasesKindNumber
	})
}

// camposRepartibles son los campos por los que se reparte: elección única y múltiple.
func camposRepartibles(campos []api.BasesField) []api.BasesField {
	return slices.DeleteFunc(slices.Clone(campos), func(c api.BasesField) bool {
		return c.Kind != api.BasesKindSelect && c.Kind != api.BasesKindMultiselect
	})
}

// sumaDe es la suma de un campo en unos registros, sin los decimales de más del coma flotante.
func sumaDe(campo string, registros []api.BasesRecord) float64 {
	var n float64
	for _, r := range registros {
		v, _ := r.Data[campo].(float64)
		n += v
	}
	return math.Round(n*100) / 100
}

// barrasDe es una barra por opción, en el orden del campo; detrás, las opciones retiradas
// que aún lleva algún registro y, si hay, los que no tienen valor. En una elección múltiple
// un registro cuenta en cada una de las suyas. `suma` vacío cuenta registros.
func barrasDe(reparto api.BasesField, suma string, registros []api.BasesRecord) []barra {
	orden := slices.Clone(reparto.Choices)
	grupos := map[string][]api.BasesRecord{}
	for _, r := range registros {
		suyos := copiatabla.Cadenas(r.Data[reparto.ID])
		if s, _ := r.Data[reparto.ID].(string); s != "" {
			suyos = []string{s}
		}
		if len(suyos) == 0 {
			suyos = []string{""}
		}
		vistos := map[string]bool{}
		for _, o := range suyos {
			if vistos[o] {
				continue
			}
			vistos[o] = true
			if o != "" && !slices.Contains(orden, o) {
				orden = append(orden, o)
			}
			grupos[o] = append(grupos[o], r)
		}
	}
	if len(grupos[""]) > 0 {
		orden = append(orden, "")
	}
	out := make([]barra, len(orden))
	for i, o := range orden {
		out[i] = barra{o, float64(len(grupos[o]))}
		if suma != "" {
			out[i].n = sumaDe(suma, grupos[o])
		}
	}
	return out
}

// todosLosRegistros son los de una lectura, página a página, hasta `tope` (0, sin tope);
// `parcial` si quedaban más. Habla con la red: va dentro de `fondo`.
func (p *Pantalla) todosLosRegistros(tabla, vista string, l api.BasesLectura, tope int, parado func() bool) (registros []api.BasesRecord, parcial bool, err error) {
	vistos := map[string]bool{}
	for cursor := ""; ; {
		if vistos[cursor] {
			return nil, false, errors.New("repeated record cursor")
		}
		vistos[cursor] = true
		if parado() {
			return registros, true, nil
		}
		var pag api.BasesRecordPage
		if err := p.pedir(func(ctx context.Context) (err error) {
			pag, err = p.svc.ListRecordsCon(ctx, tabla, vista, cursor, paginaEntera, l)
			return err
		}); err != nil {
			return nil, false, err
		}
		if tope > 0 && len(registros)+len(pag.Records) > tope {
			return append(registros, pag.Records[:tope-len(registros)]...), true, nil
		}
		registros, cursor = append(registros, pag.Records...), pag.NextCursor
		if cursor == "" || (tope > 0 && len(registros) >= tope) {
			return registros, cursor != "", nil
		}
	}
}

// formGrafico es el diálogo del gráfico (DialogoGrafico.tsx).
type formGrafico struct {
	analisis            *panelAnalisis
	parado              atomic.Bool
	cargar              func()
	p                   *Pantalla
	d                   *ui.Dialogo
	repartos, sumables  []api.BasesField
	selReparto, selSuma *ui.Selector
	registros           []api.BasesRecord
	cargado, parcial    bool
	fallo               string
}

// dialogoGrafico cuenta (o suma) los registros de lo que se mira, por opción.
func (p *Pantalla) dialogoGrafico() { p.abrirGrafico(false) }

func (p *Pantalla) abrirGrafico(analizar bool) {
	b := p.abierta
	f := &formGrafico{p: p, repartos: camposRepartibles(b.Campos), sumables: camposSumables(b.Campos)}
	if len(b.Campos) == 0 || !analizar && len(f.repartos) == 0 {
		return
	}
	f.selReparto = ui.NuevoSelector(nombresDe(f.repartos), func(int) { f.rehacer() })
	f.selReparto.Rotulo = p.t("view.groupBy")
	if v := b.vista(); v != nil {
		f.selReparto.Elegida = max(indiceDe(f.repartos, v.Config.GroupBy), 0)
	}
	medidas := []string{p.t("chart.count")}
	for _, c := range f.sumables {
		medidas = append(medidas, p.t("chart.sumOf", i18n.Vars{"name": c.Name}))
	}
	f.selSuma = ui.NuevoSelector(medidas, func(int) { f.rehacer() })
	f.selSuma.Rotulo = p.t("chart.measure")
	titulo := p.t("chart.title")
	if analizar {
		titulo = p.t("chart.analysis")
		f.analisis = &panelAnalisis{f: f, campos: slices.Clone(b.Campos)}
		f.analisis.iniciar()
	}
	f.d = ui.NuevoDialogo(titulo, container.New(ui.Columna{})).Con(ui.DialogoLG, nil)
	f.d.RotuloCerrar = p.t("ui.close")
	f.d.AlCerrar = func() { f.parado.Store(true); f.d.Cerrar() }
	if !analizar {
		f.d.Foco = f.selReparto
	}
	tabla, vista, l := b.Activa, b.VistaID, b.lectura.api()
	f.cargar = func() {
		f.fallo, f.cargado = "", false
		f.rehacer()
		p.fondo(func() {
			registros, parcial, err := p.todosLosRegistros(tabla, vista, l, topeGrafico, f.parado.Load)
			enHilo(func() {
				if f.parado.Load() {
					return
				}
				f.registros, f.parcial, f.cargado = registros, parcial, true
				if err != nil {
					f.fallo = p.mensajeDeError(err)
				}
				if f.analisis != nil {
					f.analisis.grupos = nil
					f.analisis.inicio = 0
					f.analisis.mensaje = ""
				}
				f.rehacer()
			})
		})
	}
	f.cargar()
	f.d.Mostrar(p.ventana.Canvas())
}

func (f *formGrafico) rehacer() {
	p := f.p
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	estrecho := p.tam.Width > 0 && p.tam.Width < ui.CorteSM
	columnas := 2
	if estrecho {
		columnas = 1
	}
	hijos := []fyne.CanvasObject{container.New(ui.Rejilla{Fijas: columnas, Hueco: tema.Espacio(3)},
		ui.GrupoCampo(p.t("view.groupBy"), false, f.selReparto, "", ""),
		ui.GrupoCampo(p.t("chart.measure"), false, f.selSuma, "", ""))}
	if f.analisis != nil {
		hijos = nil
	}
	if f.cargado {
		label := p.t("data.refresh")
		if f.fallo != "" {
			label = p.t("report.retry")
		} else {
			hijos = append(hijos, f.pie(v))
		}
		hijos = append(hijos, botonSM(label, ui.Fantasma, f.cargar))
	}
	switch {
	case f.fallo != "":
		hijos = append(hijos, alerta(f.fallo, v))
	case !f.cargado:
		hijos = append(hijos, ui.NuevoEsqueleto(0, 10*tema.Rem))
	case len(f.registros) == 0:
		hijos = append(hijos, ui.NuevoRotulo(p.t("grid.empty"), tema.TextoSM, ui.Normal, "text-muted"))
	case f.analisis != nil:
		hijos = append(hijos, f.analisis.controles(estrecho))
	default:
		hijos = append(hijos, f.barras(estrecho))
	}
	f.d.CambiarCuerpo(container.New(ui.Columna{Hueco: tema.Espacio(4)}, hijos...))
}

// barras es una fila por opción: su nombre, la barra y la cifra. Un solo tono, que las
// opciones ya van nombradas, y sin ejes: la cifra está escrita.
func (f *formGrafico) barras(estrecho bool) fyne.CanvasObject {
	p := f.p
	reparto := f.repartos[f.selReparto.Elegida]
	suma := ""
	escribir := func(n float64) string { return strconv.Itoa(int(n)) }
	if i := f.selSuma.Elegida; i > 0 {
		c := f.sumables[i-1]
		suma, escribir = c.ID, func(n float64) string { return cifra(c, n, p.tr.Locale()) }
	}
	cuentas := barrasDe(reparto, suma, f.registros)
	var mayor float64 // con sumas negativas la barra mide su tamaño y la cifra lleva el signo
	l := filaDeBarra{Nombre: 9 * tema.Rem}
	if estrecho {
		l.Nombre = 6 * tema.Rem
	}
	for _, x := range cuentas {
		mayor = max(mayor, math.Abs(x.n))
		l.Cifra = max(l.Cifra, ui.Medir(escribir(x.n), tema.TextoSM, ui.Normal).Width)
	}
	filas := make([]fyne.CanvasObject, len(cuentas))
	for i, x := range cuentas {
		nombre := x.valor
		if nombre == "" {
			nombre = p.t("board.noValue")
		}
		rotulo := ui.NuevoRotulo(nombre, tema.TextoSM, ui.Normal, "text")
		rotulo.Truncar = true
		r := canvas.NewRectangle(tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
		r.TopRightCornerRadius, r.BottomRightCornerRadius = tema.RadioSM, tema.RadioSM
		fila := l
		if mayor > 0 {
			fila.Parte = float32(math.Abs(x.n) / mayor)
		}
		filas[i] = container.New(fila, rotulo, r, ui.NuevoRotulo(escribir(x.n), tema.TextoSM, ui.Normal, "text"))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, filas...)
}

// pie dice de cuántos registros sale la cuenta y, si no son todos, que es parcial.
func (f *formGrafico) pie(v tema.Variante) fyne.CanvasObject {
	clave, multi := "summary.count", ""
	if f.parcial {
		clave = "chart.partial"
	}
	if f.analisis == nil && f.repartos[f.selReparto.Elegida].Kind == api.BasesKindMultiselect {
		multi = f.p.t("chart.multi")
	}
	texto := juntar(f.p.t(clave, i18n.Vars{"n": len(f.registros)}), multi)
	return ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, "text-muted", v).A(ui.AnchoCuerpoTalla(ui.DialogoLG, f.p.tam))
}

// filaDeBarra coloca el nombre a su ancho, la cifra al final y, entre los dos, la barra con
// la parte que le toca.
type filaDeBarra struct{ Nombre, Cifra, Parte float32 }

func (filaDeBarra) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, tema.TextoSM.Linea) }

func (f filaDeBarra) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	hueco, alto := tema.Espacio(3), tema.Espacio(3)
	poner := func(o fyne.CanvasObject, x, ancho, alto float32) {
		o.Move(fyne.NewPos(x, (t.Height-alto)/2))
		o.Resize(fyne.NewSize(ancho, alto))
	}
	poner(objs[0], 0, f.Nombre, objs[0].MinSize().Height)
	poner(objs[1], f.Nombre+hueco, max(t.Width-f.Nombre-f.Cifra-2*hueco, 0)*f.Parte, alto)
	suya := objs[2].MinSize()
	poner(objs[2], t.Width-suya.Width, suya.Width, suya.Height)
}
