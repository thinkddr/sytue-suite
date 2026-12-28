// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"bytes"
	"context"
	"io"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Copiar y pegar ficheros con el Finder, el Explorador o Archivos
//
// Pegar es como soltarlos en la ventana: suben a la carpeta abierta, y una carpeta, entera.
// Sin ficheros copiados, una captura sube como imagen y un texto abre el editor con él, sin
// guardar nada todavía. Es el mismo orden que el `alPegar` de la web.
// Copiar es solo de lo que ya está en este disco (Sytue Office): lo de la nube habría que
// bajarlo antes, y para eso está «Copiar a…».

// ficherosCopiados, imagenCopiada y ponerFicheros son las puertas al portapapeles, para las
// pruebas.
var (
	ficherosCopiados = portapapeles.Ficheros
	imagenCopiada    = portapapeles.ImagenPNG
	ponerFicheros    = portapapeles.PonerFicheros
)

// PegarFicheros es ⌘/Ctrl+V fuera de un campo.
func (p *Pantalla) PegarFicheros() {
	if p.seccion != MiUnidad || p.explor.SinRed() {
		return
	}
	carpeta, ahora := p.carpetaActual(), time.Now()
	p.enSegundoPlano(func() {
		rutas := ficherosCopiados(p.vida())
		var captura []byte
		if len(rutas) == 0 {
			captura, _ = imagenCopiada(p.vida()) // sin imagen, queda el texto
		}
		enHilo(func() {
			// Si mientras tanto se ha ido a otra carpeta, ya no es ahí donde se pegó; y con
			// algo encima (otro ⌘V ya abrió el editor), lo pegado es de quien esté encima.
			if p.carpetaActual() != carpeta || p.seccion != MiUnidad || p.hayCapa() {
				return
			}
			switch {
			case len(rutas) > 0:
				p.Subir(rutas)
			case len(captura) > 0:
				p.SubirEntradas([]Entrada{Fluido(p.nombreDeCaptura(ahora), int64(len(captura)), io.NopCloser(bytes.NewReader(captura)))})
			default:
				if texto := fyne.CurrentApp().Clipboard().Content(); strings.TrimSpace(texto) != "" {
					p.pedirTexto(Elemento{}, strings.ReplaceAll(texto, "\r\n", "\n"))
				}
			}
		})
	})
}

// nombreDeCaptura lleva la hora: con uno fijo, la segunda captura sería una versión de la
// primera. Sin los dos puntos, que Windows no admite en un nombre.
func (p *Pantalla) nombreDeCaptura(cuando time.Time) string {
	return p.tr.T("files.paste.capture", i18n.Vars{"date": cuando.Format("2006-01-02 15.04.05")}) + ".png"
}

// hayCapa es que hay un diálogo o un menú encima.
func (p *Pantalla) hayCapa() bool { return p.win != nil && p.win.Canvas().Overlays().Top() != nil }

// copiarFicheros deja esos elementos en el portapapeles del sistema. Dice si podía.
func (p *Pantalla) copiarFicheros(els []Elemento) bool {
	rutas := make([]string, 0, len(els))
	for _, el := range els {
		if r := p.rutaEnDisco(el); r != "" {
			rutas = append(rutas, r)
		}
	}
	if len(rutas) == 0 || len(rutas) != len(els) || !portapapeles.CopiaFicheros {
		return false
	}
	p.enSegundoPlano(func() {
		if err := ponerFicheros(context.Background(), rutas); err != nil {
			p.avisar(ui.AvisoPeligro, p.textoEquipo("noSeCopia"), "")
			return
		}
		p.avisar(ui.AvisoExito, p.tr.T("ui.copy.copied", nil), "")
	})
	return true
}

// atajosDelPortapapeles son las filas de la hoja que la web no tiene.
func (p *Pantalla) atajosDelPortapapeles() []ui.AtajoDeTeclado {
	if !portapapeles.CopiaFicheros {
		return nil
	}
	r := []ui.AtajoDeTeclado{{Teclas: []string{ui.AtajoDelSistema("Ctrl+V")}, Descripcion: p.tr.T("shell.os.paste", nil)}}
	if p.EnEquipo != nil && p.EnEquipo.RutaEnDisco != nil {
		r = append(r, ui.AtajoDeTeclado{Teclas: []string{ui.AtajoDelSistema("Ctrl+C")}, Descripcion: p.tr.T("ui.copy.copy", nil)})
	}
	return r
}
