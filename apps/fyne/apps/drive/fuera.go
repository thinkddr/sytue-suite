// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"io"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// # Compartir y Vista rápida
//
// Dos cosas que hace el sistema con un fichero, y para las que tiene que estar en el disco.
// Lo de Drive baja a una carpeta temporal —nadie ha pedido descargarlo—, que se borra al
// cerrar la vista o, a más tardar, con la sesión.

// Las puertas al sistema, para que una prueba las sustituya.
var (
	puedeCompartir = ui.PuedeCompartir
	compartirCon   = ui.Compartir
	hayVistaRapida = escritorio.HayVistaRapida
	vistaRapida    = escritorio.VistaRapida
)

// topeRapida es hasta dónde baja un fichero para la Vista rápida sin preguntar. Lo que pasa
// enseña su ficha, y desde ella la pide la persona.
const topeRapida int64 = 32 << 20

// rutaEnDisco es dónde está el elemento si ya está en este disco, o "".
func (p *Pantalla) rutaEnDisco(el Elemento) string {
	if p.EnEquipo == nil || p.EnEquipo.RutaEnDisco == nil {
		return ""
	}
	return p.EnEquipo.RutaEnDisco(el)
}

// paraElSistema da un fichero del disco con el contenido de `el`: el suyo si lo tiene, o una
// copia temporal leída con `abrir`, que quita `borrar`. No en el hilo de la interfaz.
func (p *Pantalla) paraElSistema(el Elemento, abrir func(context.Context) (io.ReadCloser, error)) (ruta string, borrar func(), err error) {
	if r := p.rutaEnDisco(el); r != "" {
		return r, func() {}, nil
	}
	prog := NuevoProgreso(1)
	prog.Bajada = true
	prog.Empezar(0, el.Nombre)
	defer p.conFranja(prog)()
	ctx, cancelar := context.WithTimeout(p.vida(), 30*time.Minute)
	defer cancelar()
	cuerpo, err := abrir(ctx)
	if err != nil {
		return "", nil, err
	}
	defer func() { _ = cuerpo.Close() }()
	var r io.Reader = cuerpo
	if el.Tamano > 0 {
		r = ficheros.ConProgreso(cuerpo, el.Tamano, avanzar(prog))
	}
	if ruta, borrar, err = ficheros.Temporal(el.Nombre, r); err != nil {
		return "", nil, err
	}
	context.AfterFunc(p.vida(), borrar)
	return ruta, borrar, nil
}

// conCompartir añade «Compartir…» al «⋯» de un fichero, detrás de lo primero (descargar o
// copiar), donde el sistema tiene ese menú. No está en AccionesDe porque la web no lo tiene.
func (p *Pantalla) conCompartir(acciones []accionMenu, el Elemento, de fyne.CanvasObject) []accionMenu {
	enDisco := p.rutaEnDisco(el) != ""
	if el.Carpeta || len(acciones) == 0 || !puedeCompartir() || (!enDisco && (el.ID == "" || p.explor.SinRed())) {
		return acciones
	}
	return slices.Insert(acciones, 1, accionMenu{texto: p.tr.T("shell.os.share", nil), icono: iconos.Subir, hacer: func() {
		p.enSegundoPlano(func() {
			ruta, _, err := p.paraElSistema(el, p.leerPropio(el))
			if err != nil {
				p.avisar(ui.AvisoPeligro, p.tr.T("files.error.network", nil), motivo(err))
				return
			}
			enHilo(func() { _ = compartirCon(p.win, de, []string{ruta}, "") }) // AirDrop sigue leyéndolo: se borra con la sesión
		})
	}})
}

// directaAlSistema dice si pedir la vista previa de lo que Drive no sabe enseñar abre ya la
// Vista rápida: si está en el disco, o si baja en un momento.
func (vp *vistaPrevia) directaAlSistema() bool {
	el := vp.actual()
	if vp.tipo(el) != "" || !hayVistaRapida() {
		return false
	}
	return vp.p.rutaEnDisco(el) != "" || (el.Tamano > 0 && el.Tamano <= topeRapida)
}

// enElSistema enseña el fichero con la Vista rápida. Con los que están en el disco, las
// flechas pasan por los de al lado.
func (vp *vistaPrevia) enElSistema() {
	p, el := vp.p, vp.actual()
	if p.rutaEnDisco(el) != "" {
		var rutas []string
		cual := 0
		for i, x := range vp.lista {
			if r := p.rutaEnDisco(x); r != "" {
				if i == vp.i {
					cual = len(rutas)
				}
				rutas = append(rutas, r)
			}
		}
		_ = vistaRapida(rutas, cual, nil)
		return
	}
	abrir := vp.abrir(el)
	p.enSegundoPlano(func() {
		ruta, borrar, err := p.paraElSistema(el, abrir)
		if err != nil {
			p.avisar(ui.AvisoPeligro, p.tr.T("files.error.network", nil), motivo(err))
			return
		}
		if vistaRapida([]string{ruta}, 0, borrar) != nil {
			borrar()
		}
	})
}
