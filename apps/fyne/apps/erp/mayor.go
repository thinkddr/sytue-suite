// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"cmp"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # El libro mayor de una cuenta (`MayorCuenta` de Libro.tsx)
//
// El sumas y saldos dice cuánto hay en la 430; el mayor dice de dónde sale. Se abre desde la
// cuenta en su fila, con el mismo período: el saldo con el que entra, cada apunte con el que
// deja y el saldo con el que sale.

// Medidas de su tabla: el `px-2` de las celdas, el `py-1.5` de cada fila y lo menos que se
// queda el concepto antes de que la tabla se desplace de lado.
const (
	celdaMayorPX   float32 = 2 * 0.25 * tema.Rem
	celdaMayorPY   float32 = 1.5 * 0.25 * tema.Rem
	conceptoMayorM float32 = 9 * tema.Rem
)

// verMayor abre el mayor de una cuenta en un diálogo, con el período del sumas y saldos.
func (p *Pantalla) verMayor(cuenta string) {
	if p.svc == nil || p.lienzo == nil || cuenta == "" {
		return
	}
	corte := p.libro.corte()
	desde, hasta := RangoDeCorte(corte, ahora())
	d := p.nuevoDialogoVivo(p.t("ledger.accountTitle", i18n.Vars{"account": cuenta}), ui.DialogoLG)
	var datos *api.ERPMayor
	fallo := ""
	d.Cuerpo = func(v tema.Variante, ancho float32) fyne.CanvasObject {
		switch {
		case fallo != "":
			return avisoEn(fallo, ui.AyudaPeligro, ancho)
		case datos == nil:
			return centrado(ui.NuevaRueda(22, "text-muted", v), AltoCargandoLibro)
		}
		return p.libro.cuerpoMayor(v, *datos, ancho)
	}
	d.Pie = func() []fyne.CanvasObject {
		exportar := ui.NuevoBoton(p.t("list.exportCsv"), func() {
			p.bajarCSV("mayor-"+cuenta, corte, CSVDelMayor([]string{
				p.t("ledger.date"), p.t("ledger.reference"), p.t("ledger.concept"),
				p.t("ledger.debit"), p.t("ledger.credit"), p.t("balance.balance"),
			}, *datos))
		}).Con(ui.Secundario, ui.TallaMD).ConIcono(iconos.Descargar, 14)
		// Recortado no es el mayor de la cuenta: se acorta el período y sale entero.
		exportar.Inerte = datos == nil || datos.Recortado || len(datos.Apuntes) == 0
		return []fyne.CanvasObject{exportar, ui.NuevoBoton(p.t("action.close"), func() { d.Cerrar() })}
	}
	d.abrir()
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		m, err := p.svc.Mayor(ctx, cuenta, desde, hasta)
		enHilo(func() {
			if err != nil {
				fallo = MensajeDeError(err, p.tr)
			} else {
				datos = &m
			}
			d.pintar()
		})
	})
}

// cuerpoMayor es el saldo de entrada, la tabla de apuntes y el saldo de salida.
func (b *Libro) cuerpoMayor(v tema.Variante, m api.ERPMayor, ancho float32) fyne.CanvasObject {
	saldo := func(clave string, c int64, peso ui.Peso, tinta string) fyne.CanvasObject {
		return parrafoEn(b.tr.T(clave, i18n.Vars{"amount": i18n.FormatCurrency(b.loc, c)}), tema.TextoSM, peso, tinta, v, ancho)
	}
	hijos := []fyne.CanvasObject{saldo("ledger.openingBalance", m.SaldoInicial, ui.Normal, "text-muted")}
	if len(m.Apuntes) == 0 {
		x := ui.NuevoVacio(b.tr.T(b.claveVacio(), nil), "")
		x.Compacto = true
		hijos = append(hijos, x)
	} else {
		hijos = append(hijos, b.tablaMayor(v, m.Apuntes, ancho))
	}
	hijos = append(hijos, saldo("ledger.closingBalance", m.SaldoFinal, ui.Medio, "text"))
	if m.Recortado {
		hijos = append(hijos, avisoEn(b.tr.T("ledger.exportShorter", nil), ui.AyudaAviso, ancho))
	}
	return columna(tema.Espacio(3), hijos...)
}

// tablaMayor es una fila por apunte: el concepto con su día y su referencia debajo, y el
// debe, el haber y el saldo en columna a la derecha. Si no cabe, se desplaza de lado.
func (b *Libro) tablaMayor(v tema.Variante, apuntes []api.ERPApunteMayor, ancho float32) fyne.CanvasObject {
	cab := [4]string{b.tr.T("ledger.concept", nil), b.tr.T("ledger.debit", nil), b.tr.T("ledger.credit", nil), b.tr.T("balance.balance", nil)}
	cifras := func(a api.ERPApunteMayor) [3]string {
		return [3]string{importeAsiento(a.Debe, b.loc), importeAsiento(a.Haber, b.loc), i18n.FormatCurrency(b.loc, a.Saldo)}
	}
	pesos := [3]ui.Peso{ui.Normal, ui.Normal, ui.Medio}
	var anchos [3]float32
	for i := range anchos {
		anchos[i] = ui.MedirVersal(cab[i+1], tema.TextoXS, ui.Negrita) + 2*celdaMayorPX
		for _, a := range apuntes {
			anchos[i] = max(anchos[i], ui.Medir(cifras(a)[i], tema.TextoSM, pesos[i]).Width+2*celdaMayorPX)
		}
	}
	total := max(ancho, conceptoMayorM+anchos[0]+anchos[1]+anchos[2])
	concepto := total - anchos[0] - anchos[1] - anchos[2]
	// derecha es el borde derecho del texto de cada columna de cifras.
	derecha := func(i int) float32 {
		x := concepto
		for _, w := range anchos[:i+1] {
			x += w
		}
		return x - celdaMayorPX
	}
	l := &lienzo{}
	filete := func(y float32) {
		l.poner(canvas.NewRectangle(tema.Color("border", v)), 0, y, total, tema.Borde)
	}
	for i, s := range cab {
		x, w := celdaMayorPX, ui.MedirVersal(s, tema.TextoXS, ui.Negrita)
		if i > 0 {
			x = derecha(i-1) - w
		}
		l.poner(ui.NuevoVersal(s, tema.TextoXS, ui.Negrita, tema.Color("text-muted", v)).Objeto(), x, HuecoDos, w, tema.TextoXS.Linea)
	}
	y := tema.TextoXS.Linea + 2*HuecoDos
	filete(y)
	y += tema.Borde
	dentro := concepto - 2*celdaMayorPX
	for _, a := range apuntes {
		y += celdaMayorPY
		for i, s := range cifras(a) {
			l.texto(ui.Texto(s, tema.TextoSM, pesos[i], tema.Color("text", v)), derecha(i)-ui.Medir(s, tema.TextoSM, pesos[i]).Width, y)
		}
		for _, par := range []*ui.Parrafo{
			ui.NuevoParrafo(cmp.Or(a.Concepto, a.Ref), tema.TextoSM, ui.Normal, "text", v),
			ui.NuevoParrafo(diaLegible(b.loc, diaDelLibro(a.Fecha))+" · "+a.Ref, tema.TextoXS, ui.Mono, "text-subtle", v),
		} {
			h := ui.AltoParrafo(par, dentro)
			l.poner(par, celdaMayorPX, y, dentro, h)
			y += h
		}
		y += celdaMayorPY
		filete(y)
		y += tema.Borde
	}
	o, _ := l.objeto(y)
	if total > ancho {
		return nuevoDesplazaLado(o, total, nil)
	}
	return o
}
