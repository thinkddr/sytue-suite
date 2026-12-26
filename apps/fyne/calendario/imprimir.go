// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Imprimir el periodo que se mira. La web abre el diálogo del navegador; aquí se compone un
// PDF y se le pasa al sistema (`ficheros.ImprimirDatos`): su diálogo de imprimir o su visor,
// desde donde también se guarda. La hoja es la misma (`lib/listaImpresa.ts` y
// `ListaImpresa.tsx`): por días y en una lista, no la rejilla, que es una ventana que
// desplaza y recorta los títulos.

// diaImpreso es un día con algo, y sus eventos en el orden de la agenda.
type diaImpreso struct {
	Dia   time.Time
	Filas []FilaDia
}

// diasDelPeriodo son los días de la vista: en el mes, los del mes y no los 42 de la
// rejilla; en la semana sin fines de semana, los que se ven.
func (p *Pantalla) diasDelPeriodo() []time.Time {
	loc := p.zona()
	desde, hasta := Rango(p.Vista, p.Cursor, loc)
	if p.Vista == VistaMes {
		c := p.Cursor.In(loc)
		desde = time.Date(c.Year(), c.Month(), 1, 0, 0, 0, 0, loc)
		hasta = desde.AddDate(0, 1, 0)
	}
	var out []time.Time
	for d := desde; d.Before(hasta); d = d.AddDate(0, 0, 1) {
		if p.Vista == VistaSemana && !p.ajustes().FinesDeSemana && !p.compacta() && esFinDeSemana(d) {
			continue
		}
		out = append(out, d)
	}
	return out
}

// listaImpresa son los días que tienen algo.
func (p *Pantalla) listaImpresa() []diaImpreso {
	dias := p.diasDelPeriodo()
	var out []diaImpreso
	for i, filas := range porDia(dias, p.zona(), p.Eventos) {
		if len(filas) > 0 {
			out = append(out, diaImpreso{dias[i], filas})
		}
	}
	return out
}

// horaImpresa es la primera columna: el tramo, «Todo el día» o, si cruza la medianoche,
// las dos fechas.
func (p *Pantalla) horaImpresa(f FilaDia) string {
	if f.TodoElDia {
		return p.t("event.allDay", nil)
	}
	if f.Fin.After(f.Inicio) && !mismoDia(f.Inicio, f.Fin.Add(-time.Millisecond)) {
		return p.Cuando(f.Inicio, f.Fin, false)
	}
	l := p.locale()
	if !f.Fin.After(f.Inicio) {
		return textoHora(l, f.Inicio)
	}
	return textoHora(l, f.Inicio) + " – " + textoHora(l, f.Fin)
}

// tituloImpreso es el de la vista; en la agenda, que en pantalla solo dice el primer día,
// el periodo entero.
func (p *Pantalla) tituloImpreso() string {
	if p.Vista != VistaAgenda {
		return p.Titulo()
	}
	desde, hasta := p.rango()
	return capitalizar(i18n.FormatDateRange(p.locale(), desde, hasta.AddDate(0, 0, -1)))
}

// PDFDelPeriodo es la hoja del periodo que se mira.
func (p *Pantalla) PDFDelPeriodo() ([]byte, error) {
	l := p.locale()
	titulo := p.tituloImpreso()
	d := pdfdoc.Nuevo(pdfdoc.Opciones{Titulo: titulo, Idioma: string(l), Productor: "Sytue Calendar", Fecha: p.ahora()})
	parrafo := func(rol string, tam, despues float64, fr ...pdfdoc.Fragmento) *pdfdoc.Parrafo {
		return &pdfdoc.Parrafo{Rol: rol, Tam: tam, Despues: despues, Fragmentos: fr}
	}
	d.Parrafo(*parrafo("H1", 16, 12, pdfdoc.Fragmento{Texto: titulo, Negrita: true}))
	dias := p.listaImpresa()
	if len(dias) == 0 {
		d.Parrafo(*parrafo("", 0, 0, pdfdoc.Fragmento{Texto: p.t("print.empty", nil)}))
	}
	for _, dia := range dias {
		d.Parrafo(*parrafo("H2", 12, 4, pdfdoc.Fragmento{Texto: capitalizar(i18n.FormatFullDate(l, dia.Dia)), Negrita: true}))
		for _, f := range dia.Filas {
			o := f.O
			fr := []pdfdoc.Fragmento{
				{Texto: p.horaImpresa(f) + "   "},
				{Texto: resumenDe(*o, p.t("event.untitled", nil)), Negrita: !o.Rechazada, Tachado: o.Rechazada},
			}
			if o.Event.Location != "" {
				fr = append(fr, pdfdoc.Fragmento{Texto: " · " + o.Event.Location})
			}
			d.Parrafo(*parrafo("", 10, 3, fr...))
		}
		d.Hueco(8)
	}
	return d.Bytes()
}

// imprimirDatos es `ficheros.ImprimirDatos`; las pruebas lo cambian para no abrir nada.
var imprimirDatos = ficheros.ImprimirDatos

// imprimir compone el PDF y se lo pasa al sistema.
func (a *App) imprimir() {
	p := a.P
	p.cajonAbierto = false
	a.pintar()
	datos, err := p.PDFDelPeriodo()
	if err != nil {
		a.avisar(ui.AvisoPeligro, "print.failed")
		return
	}
	nombre := p.tituloImpreso() + ".pdf"
	a.lanzar(func(context.Context) {
		// Bloquea mientras el diálogo de imprimir está abierto (Linux).
		if err := imprimirDatos(nombre, datos); err != nil {
			a.enUI(func() { a.avisar(ui.AvisoPeligro, "print.failed") })
		}
	})
}
