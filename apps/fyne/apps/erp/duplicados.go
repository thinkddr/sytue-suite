// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"context"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # El contacto que ya existe (`AvisoDuplicado.tsx`)
//
// Al dar de alta un contacto con el NIF o el correo de otro, se dice y se ofrece el que ya
// hay. Avisa y no impide: dos sucursales pueden compartir NIF. Se mira por igualdad, con las
// formas en que ese dato puede estar guardado (`FormasDe`).

// EsperaDuplicado es lo que se espera a que se deje de escribir: cada letra de un correo es
// otra dirección.
const EsperaDuplicado = 400 * time.Millisecond

// duplicado es un contacto que coincide y por qué dato.
type duplicado struct {
	por string // «nif» o «correo»
	r   Registro
}

// Duplicados es el aviso de una ficha nueva.
type Duplicados struct {
	hallados []duplicado
	// rotulo es lo que se hace con el que ya hay: «Abrir» en la ficha, «Usar este» en un alta
	// rápida, que lo que quería era elegir uno.
	rotulo   string
	alElegir func(Registro)
	reloj    *time.Timer
	pregunta string
}

// vigilarDuplicados pone el aviso en una ficha nueva de contacto.
func (p *Pantalla) vigilarDuplicados(f *Ficha, rotulo string, alElegir func(Registro)) {
	if p.svc == nil || f.Registro != nil || f.Modelo.Clave != ModeloContacto {
		return
	}
	x := &Duplicados{rotulo: rotulo, alElegir: alElegir}
	f.Duplicados = x
	f.alFijar = func(campo string) {
		if campo != "nif" && campo != "correo" {
			return
		}
		if x.reloj != nil {
			x.reloj.Stop()
		}
		x.reloj = time.AfterFunc(EsperaDuplicado, func() { enHilo(func() { p.mirarDuplicados(f) }) })
	}
	if f.Valores["nif"]+f.Valores["correo"] != "" {
		p.mirarDuplicados(f) // «Duplicar» ya nace con los del original
	}
}

func (p *Pantalla) mirarDuplicados(f *Ficha) {
	x := f.Duplicados
	pais := ""
	if p.Organizacion != nil {
		pais = p.Organizacion.Pais
	}
	porNIF, porCorreo := FormasDe("nif", f.Valores["nif"], pais), FormasDe("correo", f.Valores["correo"], pais)
	pregunta := f.Valores["nif"] + "\n" + f.Valores["correo"]
	x.pregunta = pregunta
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		hallados := p.contactosCon(ctx, "nif", porNIF)
		for _, d := range p.contactosCon(ctx, "correo", porCorreo) {
			if !slices.ContainsFunc(hallados, func(o duplicado) bool { return o.r.ID == d.r.ID }) {
				hallados = append(hallados, d)
			}
		}
		enHilo(func() {
			// Lo que se preguntó puede haber cambiado mientras contestaba.
			if x.pregunta != pregunta || len(hallados) == 0 && len(x.hallados) == 0 {
				return
			}
			x.hallados = hallados[:min(len(hallados), 3)]
			p.repintarFicha(f)
		})
	})
}

// contactosCon busca los que tienen ese dato en alguna de sus formas. Sin poder preguntar no
// hay aviso: el alta no depende de esto.
func (p *Pantalla) contactosCon(ctx context.Context, campo string, formas []string) []duplicado {
	var out []duplicado
	for _, valor := range formas {
		pag, err := p.svc.ListarCon(ctx, ModeloContacto, api.ERPFiltro{Campo: campo, Valor: valor, Limite: 3})
		if err != nil {
			return nil
		}
		for _, r := range pag.Registros {
			if !slices.ContainsFunc(out, func(o duplicado) bool { return o.r.ID == r.ID }) {
				out = append(out, duplicado{campo, r})
			}
		}
	}
	return out
}

// objeto son los avisos, uno por contacto; nil, sin ninguno.
func (x *Duplicados) objeto(tr *i18n.Translator, v tema.Variante, ancho float32) fyne.CanvasObject {
	if x == nil || len(x.hallados) == 0 {
		return nil
	}
	filas := make([]fyne.CanvasObject, len(x.hallados))
	for i, d := range x.hallados {
		clave := "dup.nif"
		if d.por == "correo" {
			clave = "dup.email"
		}
		dentro := max(ancho-2*AvisoFichaPX, 0)
		b := ui.NuevoBoton(tr.T(x.rotulo, nil), func() { x.alElegir(d.r) }).Con(ui.Secundario, ui.TallaXS)
		texto := tr.T(clave, i18n.Vars{"name": NombreDe(d.r)})
		caja := ui.NuevaCaja(tema.Color("warning-bg", v), sinColor, tema.RadioMD)
		fondo := container.New(&cajaSola{caja}, caja.Objetos()...)
		filas[i] = container.New(encimaDe{}, fondo, container.New(
			ui.Margen{Izq: AvisoFichaPX, Der: AvisoFichaPX, Arr: AvisoFichaPY, Abj: AvisoFichaPY},
			extremos(dentro, func(libre float32) fyne.CanvasObject {
				return parrafoEn(texto, tema.TextoSM, ui.Normal, "warning-text", v, libre)
			}, b)))
	}
	return columna(HuecoDos, filas...)
}

// cajaSola estira una caja a su hueco.
type cajaSola struct{ caja *ui.Caja }

func (c *cajaSola) MinSize([]fyne.CanvasObject) fyne.Size     { return fyne.Size{} }
func (c *cajaSola) Layout(_ []fyne.CanvasObject, t fyne.Size) { c.caja.Redimensionar(t) }
