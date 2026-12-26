// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Copiar y pegar ficheros con el Finder, el Explorador o Archivos
//
// Pegar es como soltarlos en la ventana: suben a la carpeta abierta, y una carpeta, entera.
// Copiar es solo de lo que ya está en este disco (Sytue Office): lo de la nube habría que
// bajarlo antes, y para eso está «Copiar a…».

// ficherosCopiados y ponerFicheros son las puertas al portapapeles, para las pruebas.
var (
	ficherosCopiados = portapapeles.Ficheros
	ponerFicheros    = portapapeles.PonerFicheros
)

// PegarFicheros es ⌘/Ctrl+V fuera de un campo.
func (p *Pantalla) PegarFicheros() {
	if p.seccion != MiUnidad || p.explor.SinRed() {
		return
	}
	carpeta := p.carpetaActual()
	p.enSegundoPlano(func() {
		rutas := ficherosCopiados(p.vida())
		enHilo(func() {
			// Si mientras tanto se ha ido a otra carpeta, ya no es ahí donde se pegó.
			if p.carpetaActual() == carpeta {
				p.Subir(rutas)
			}
		})
	})
}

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
