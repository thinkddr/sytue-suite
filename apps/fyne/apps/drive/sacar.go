// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"io"
	"os"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Arrastrar FUERA de la app: coger un fichero y soltarlo en el escritorio o en otro
// programa. Dentro de la ventana el arrastre es de Fyne y mueve de carpeta; al salir el
// puntero, sigue el del sistema.

// Las puertas al sistema, para que una prueba las sustituya.
var (
	puedeArrastrarFuera = escritorio.PuedeArrastrarFuera
	arrastrarFuera      = ventana.ArrastrarFuera
)

// salioDelLienzo dice si el puntero de un arrastre ya está fuera de la ventana.
func salioDelLienzo(abs fyne.Position, lienzo fyne.Size) bool {
	return abs.X < 0 || abs.Y < 0 || abs.X > lienzo.Width || abs.Y > lienzo.Height
}

// sacar entrega al sistema lo que se arrastra si el puntero ha salido de la ventana, y
// dice si lo ha hecho. El arrastre puede seguir cuando esto vuelve (macOS): hasta que se
// suelte es del sistema.
func (p *Pantalla) sacar(els []Elemento, abs fyne.Position) bool {
	if len(els) == 0 || p.win == nil || !salioDelLienzo(abs, p.win.Canvas().Size()) || !puedeArrastrarFuera(false) {
		return false
	}
	fuera := p.ficherosFuera(els)
	if len(fuera) == 0 {
		return false
	}
	arrastrarFuera(p.win, fuera)
	return true // también si el sistema ha dicho que no: insistir en cada movimiento no lo arregla
}

// ficherosFuera son los elementos como los pide el sistema: por su ruta los que ya están en
// el disco y, los demás, descargándolos al soltar. Nada si alguno no puede salir —una
// carpeta que no está en el disco, un sistema que no sabe esperar a la descarga—: soltar
// ocho de diez sin decirlo es perder dos.
func (p *Pantalla) ficherosFuera(els []Elemento) []escritorio.FicheroFuera {
	out := make([]escritorio.FicheroFuera, 0, len(els))
	for _, el := range els {
		f := escritorio.FicheroFuera{Nombre: el.Nombre, Ruta: p.rutaEnDisco(el)}
		if f.Ruta == "" {
			if el.Carpeta || !puedeArrastrarFuera(true) {
				return nil
			}
			f.Escribir = descargarEn(p.svc, el.ID)
		}
		out = append(out, f)
	}
	return out
}

// descargarEn baja un fichero de Drive a la ruta que diga el sistema.
func descargarEn(svc *api.Drive, id string) func(destino string) error {
	return func(destino string) (err error) {
		ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancelar()
		cuerpo, err := svc.Download(ctx, id)
		if err != nil {
			return err
		}
		defer func() { _ = cuerpo.Close() }()
		f, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // la ruta la da el sistema: donde la persona ha soltado
		if err != nil {
			return err
		}
		defer func() {
			if e := f.Close(); err == nil {
				err = e
			}
		}()
		_, err = io.Copy(f, cuerpo)
		return err
	}
}
