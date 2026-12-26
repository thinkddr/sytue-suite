// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package lienzo deja diseñar el widget nativo de una app CON FYNE (ADR 0096).
//
// El widget lo enseña el sistema en otro proceso, que no puede correr Fyne (la extensión de
// WidgetKit, el lanzador de Android). Lo que sí enseña es una imagen con zonas pulsables
// encima. Así que una app escribe un Diseno —una función que, con el snapshot ya publicado,
// la superficie y el tema, devuelve objetos de Fyne—, marca con Abrir, Fila, Ruta y Accion
// lo que se puede pulsar, y este paquete lo pinta fuera de ventana
// (software.RenderOffscreen, del fork) para cada superficie que pidió el lector y para claro
// y oscuro. El Publicador deja las imágenes y el manifiesto (widgets/lienzo.go); el lector
// pone encima las zonas y, si algo no cuadra, pinta en nativo.
//
// Lo que se pinta sale del snapshot, nunca de otra lectura: el lienzo no puede enseñar nada
// que el widget nativo no enseñaría.
package lienzo

import (
	"bytes"
	"context"
	"errors"
	"image/png"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// Contexto es lo que la app sabe de su widget y no está en el snapshot.
type Contexto struct {
	// Nombre es el de la app («Notepads»).
	Nombre string
	// T traduce con el catálogo de la app.
	T func(clave string) string
}

// Datos es lo que recibe un Diseno para UNA imagen.
type Datos struct {
	Contexto
	widgets.Snapshot
	Superficie widgets.Superficie
	Oscuro     bool
}

func (d Datos) t(clave string) string {
	if d.T == nil {
		return clave
	}
	return d.T(clave)
}

// Diseno construye el widget con objetos de Fyne. Se llama en el hilo de Fyne, una vez por
// superficie y tema; lo que devuelve no se enseña en ninguna ventana.
type Diseno func(d Datos) fyne.CanvasObject

// zona es un objeto marcado como pulsable.
type zona struct {
	widget.BaseWidget
	contenido fyne.CanvasObject
	z         widgets.Zona
}

func (z *zona) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(z.contenido) }

// marcar envuelve obj en su sitio: la zona toma la posición y el tamaño de obj.
func marcar(obj fyne.CanvasObject, z widgets.Zona) fyne.CanvasObject {
	out := &zona{contenido: obj, z: z}
	out.ExtendBaseWidget(out)
	out.Move(obj.Position())
	out.Resize(obj.Size())
	obj.Move(fyne.NewPos(0, 0))
	return out
}

// Abrir marca obj: pulsarlo abre la app.
func Abrir(obj fyne.CanvasObject, etiqueta string) fyne.CanvasObject {
	return marcar(obj, widgets.Zona{Tipo: widgets.ZonaAbrir, Etiqueta: etiqueta})
}

// Fila marca obj: pulsarlo abre el elemento en la app, o la app si no tiene ruta propia.
func Fila(obj fyne.CanvasObject, it widgets.Item) fyne.CanvasObject {
	if it.Route == "" {
		return Abrir(obj, it.Title)
	}
	return marcar(obj, widgets.Zona{Tipo: widgets.ZonaFila, Ruta: it.Route, Etiqueta: it.Title})
}

// Ruta marca obj: pulsarlo abre una acción rápida del widget (widgets.Rutas).
func Ruta(obj fyne.CanvasObject, ruta, etiqueta string) fyne.CanvasObject {
	return marcar(obj, widgets.Zona{Tipo: widgets.ZonaRuta, Ruta: ruta, Etiqueta: etiqueta})
}

// Accion marca obj: pulsarlo pide la acción que el elemento ofrece (completar una tarea) sin
// abrir la app. Un elemento sin acción no marca nada.
func Accion(obj fyne.CanvasObject, it widgets.Item, etiqueta string) fyne.CanvasObject {
	if it.Action == "" {
		return obj
	}
	return marcar(obj, widgets.Zona{
		Tipo: widgets.ZonaAccion, Ref: it.Ref, Accion: it.Action,
		Etiqueta: widgets.SanitizeText(etiqueta, widgets.MaxTitleBytes),
	})
}

// errSinFyne: no hay app de Fyne en este proceso (el refresco sin ventana de Android): sin
// ella no se miden textos, y el lector pinta en nativo.
var errSinFyne = errors.New("lienzo: no Fyne application")

// Encendido usa los diseños de la app en sus widgets. Apagado (2026-12-22) hasta verlos en un
// iPhone, un Mac y un Android (docs/roadmap.md): los lectores pintan en nativo, y las casillas
// no dependen de esto. Lo encienden las pruebas.
var Encendido = false

// PintorDe es el widgets.Pintor de `producto`, o nil si su widget se pinta en nativo.
func PintorDe(producto string, c Contexto) widgets.Pintor {
	d, ok := disenos[producto]
	if !ok || !Encendido {
		return nil
	}
	return pintorDe(d, c)
}

func pintorDe(d Diseno, c Contexto) widgets.Pintor {
	return func(ctx context.Context, s widgets.Snapshot, superficies []widgets.Superficie) ([]widgets.Pintura, error) {
		if fyne.CurrentApp() == nil {
			return nil, errSinFyne
		}
		var out []widgets.Pintura
		for _, sup := range superficies {
			for _, oscuro := range []bool{false, true} {
				p, err := pintar(ctx, d, Datos{Contexto: c, Snapshot: s, Superficie: sup, Oscuro: oscuro})
				if err != nil {
					return nil, err
				}
				out = append(out, p)
			}
		}
		return out, nil
	}
}

// pintar dibuja una imagen en el hilo de Fyne y espera como mucho al plazo de ctx: lanzada
// por iOS sin escena, el hilo puede no correr todavía.
func pintar(ctx context.Context, d Diseno, datos Datos) (widgets.Pintura, error) {
	listo := make(chan software.Offscreen, 1)
	sup := datos.Superficie
	fyne.Do(func() {
		if ctx.Err() != nil {
			return // nadie espera ya esta imagen
		}
		listo <- software.RenderOffscreen(d(datos), fyne.NewSize(sup.Ancho, sup.Alto), sup.Escala, func(o fyne.CanvasObject) bool {
			_, es := o.(*zona)
			return es
		})
	})
	var hecho software.Offscreen
	select {
	case hecho = <-listo:
	case <-ctx.Done():
		return widgets.Pintura{}, ctx.Err()
	}
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, hecho.Image); err != nil {
		return widgets.Pintura{}, err
	}
	p := widgets.Pintura{Superficie: sup, Oscuro: datos.Oscuro, PNG: buf.Bytes()}
	for _, r := range hecho.Regions {
		marca, ok := r.Object.(*zona)
		if !ok {
			continue
		}
		z := marca.z
		// Lo que se sale de la superficie se recorta; lo que queda fuera entero, no va.
		z.X, z.Y = max(r.Position.X, 0), max(r.Position.Y, 0)
		z.Ancho = min(r.Position.X+r.Size.Width, sup.Ancho) - z.X
		z.Alto = min(r.Position.Y+r.Size.Height, sup.Alto) - z.Y
		if z.Ancho >= 1 && z.Alto >= 1 && len(p.Zonas) < widgets.MaxZonas {
			p.Zonas = append(p.Zonas, z)
		}
	}
	return p, nil
}
