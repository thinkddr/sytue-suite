// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Lo que Sytue One ofrece en ⌘K: abrir una app, empezar algo nuevo e ir a sus páginas. Es
// `ComandosDelPortal.tsx`.

// capaPortal es la clave de la capa en la paleta de la suite, la de la web.
const capaPortal = "portal"

// altas son las que la suite sabe abrir desde fuera, en el orden de `ALTAS`. Las que
// llevan a una app sin formulario de alta («Nuevo documento») no están.
var altas = []string{"quick.compose", "quick.newEvent", "quick.newContact", "quick.newNote", "quick.newChannel"}

var paginasDePaleta = []struct {
	destino Destino
	clave   string
	icono   iconos.Icono
}{
	{AInicio, "shell.sections.home", iconos.Inicio},
	{AAvisos, "inbox.heading", iconos.Campana},
	{AActividad, "activity.heading", iconos.Reloj},
	{ABuscar, "quick.search", iconos.Buscar},
	{ADescargas, "downloads.title", iconos.Descargar},
	{ADispositivos, "quick.devices", iconos.Dispositivo},
	{ADatos, "quick.data", iconos.BaseDeDatos},
}

// EnPaleta pone las órdenes del Hub en la paleta de la ventana. Se vuelven a calcular
// cada vez que se abre: lo que la organización ofrece y a quién llega puede haber
// cambiado. `ir` lleva a una pantalla del Hub, lo tenga delante la ventana o no.
func (v *Vista) EnPaleta(p *ui.PaletaDeLaSuite, ir func(Destino)) {
	p.PonerCapa(capaPortal, ui.CapaDePaleta{Comandos: v.ordenes(ir)})
	p.Oir(func(abierta bool, consulta string) {
		if abierta && consulta == "" {
			p.PonerCapa(capaPortal, ui.CapaDePaleta{Comandos: v.ordenes(ir)})
		}
	})
}

func (v *Vista) ordenes(ir func(Destino)) []ui.ComandoDePaleta {
	v.mu.Lock()
	defer v.mu.Unlock()
	l, t := v.lanzador, v.t
	var out []ui.ComandoDePaleta
	for _, p := range l.ofrecidas() {
		clave := p.Marca.Clave()
		if l.Apagados[clave] {
			continue
		}
		palabras := t.T(p.ClaveDescripcion(), nil)
		if sub, ok := l.Sustitutos[clave]; ok {
			palabras += " · " + sub.Name
		}
		out = append(out, ui.ComandoDePaleta{
			ID: "app:" + clave, Rotulo: p.Nombre, Grupo: t.T("launcher.apps", nil), Icono: iconos.Rejilla,
			Palabras: palabras, Ejecutar: func() { l.abrirProducto(clave, "") },
		})
	}
	for _, clave := range altas {
		s := saltosAcceso[clave]
		if _, sustituido := l.Sustitutos[s.producto]; sustituido || !l.tiene(s.producto) {
			continue // en la otra aplicación esa alta no existe
		}
		out = append(out, ui.ComandoDePaleta{
			ID: clave, Rotulo: t.T(clave, nil), Grupo: t.T("command.create", nil), Icono: iconos.Mas,
			Ejecutar: func() { l.abrirProducto(s.producto, s.ruta) },
		})
	}
	for _, p := range paginasDePaleta {
		out = append(out, ui.ComandoDePaleta{
			ID: "ir:" + p.destino.Ruta(), Rotulo: t.T(p.clave, nil), Grupo: t.T("command.go", nil), Icono: p.icono,
			Ejecutar: func() { ir(p.destino) },
		})
	}
	return out
}
