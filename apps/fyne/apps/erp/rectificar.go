// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"cmp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # La rectificativa de una factura emitida
//
// El servicio deja un BORRADOR con las cifras en negativo y se enseña para revisarlo: ni se
// confirma, ni se asienta, ni se registra en VERI*FACTU, ni se envía. Si la factura ya tiene
// otra, se dice antes de crear una más.

// rectificable dice si desde esta ficha se ofrece «Crear rectificativa»: una factura de
// cliente ya emitida, para quien puede crearlas.
func (f *Ficha) rectificable() bool {
	return f.Registro != nil && f.Modelo.Clave == api.ERPFacturaVenta && !f.SoloLectura && !f.EnPapelera &&
		f.PuedeCrear != nil && f.PuedeCrear(api.ERPFacturaVenta) && slices.Contains([]string{"confirmado", "pagado"}, f.EstadoActual)
}

// botonRectificar es ese botón, o nil si no toca.
func (f *Ficha) botonRectificar() *ui.Boton {
	if f.AlRectificar == nil || !f.rectificable() {
		return nil
	}
	b := ui.NuevoBoton(f.t("rectify.action"), f.AlRectificar).Con(ui.Secundario, ui.TallaSM)
	b.Inerte = f.Guardando
	return b
}

// ocupar deja la ficha esperando a que `hacer` conteste, y pinta su fallo en la banda roja.
func (p *Pantalla) ocupar(f *Ficha, hacer func() error, bien func()) {
	f.Guardando, f.Fallo = true, ""
	p.Repintar()
	p.fondo(func() {
		err := hacer()
		enHilo(func() {
			f.Guardando = false
			if err != nil {
				f.Fallo = MensajeDeError(err, p.tr)
				p.Repintar()
				return
			}
			bien()
		})
	})
}

// rectificar pregunta —con las rectificativas que ya tenga— y crea el borrador.
func (p *Pantalla) rectificar(f *Ficha) {
	if p.svc == nil || f.Registro == nil || f.Guardando || p.lienzo == nil {
		return
	}
	id, ref := f.Registro.ID, cmp.Or(f.Registro.Ref, NombreDe(*f.Registro))
	var ya Pagina
	p.ocupar(f, func() (err error) {
		ctx, cancelar := p.ctx()
		defer cancelar()
		ya, err = p.svc.ListarCon(ctx, api.ERPFacturaVenta, api.ERPFiltro{Campo: "rectifica", Valor: id, Limite: 5})
		return err
	}, func() {
		p.Repintar()
		if !p.esta(f) {
			return
		}
		texto := p.t("rectify.confirm", i18n.Vars{"ref": ref})
		if len(ya.Registros) > 0 {
			refs := make([]string, len(ya.Registros))
			for i, r := range ya.Registros {
				refs[i] = cmp.Or(r.Ref, NombreDe(r))
			}
			texto = p.t("rectify.already", i18n.Vars{"list": strings.Join(refs, ", ")}) + " " + texto
		}
		p.confirmar(p.t("rectify.action"), texto, p.t("rectify.create"), len(ya.Registros) > 0, func() { p.crearRectificativa(f, id) })
	})
}

func (p *Pantalla) crearRectificativa(f *Ficha, id string) {
	if f.Guardando {
		return
	}
	hoy := HoyISO(ahora())
	var nuevo Registro
	p.ocupar(f, func() (err error) {
		ctx, cancelar := p.ctx()
		defer cancelar()
		nuevo, err = p.svc.Rectificar(ctx, id, hoy)
		return err
	}, func() {
		p.avisar(ui.AvisoExito, p.t("rectify.created"))
		p.revision++
		p.olvidar(api.ERPFacturaVenta)
		if !p.esta(f) {
			p.Repintar()
			return
		}
		p.abrirRegistro(api.ERPFacturaVenta, nuevo.ID)
	})
}

// confirmar es la pregunta de siempre, con su texto y su botón.
func (p *Pantalla) confirmar(titulo, texto, si string, peligro bool, hacer func()) {
	v := varianteActual()
	var d *ui.Dialogo
	d = ui.Confirmacion(titulo, p.tr.T("ui.cancel", nil), si, peligro,
		ui.NuevoParrafo(texto, tema.TextoBase, ui.Normal, "text-muted", v),
		func() { d.Cerrar() },
		func() { d.Cerrar(); hacer() })
	d.RotuloCerrar = p.tr.T("ui.close", nil)
	d.Mostrar(p.lienzo)
}
