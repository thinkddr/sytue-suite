// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package lienzo

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// disenos son los productos cuyo widget se diseña con Fyne. El resto pinta en nativo
// (Widgets.swift, Widgets.java): una imagen pierde Dynamic Type y el tintado del sistema,
// así que se añade app a app.
var disenos = map[string]Diseno{
	"notes": func(d Datos) fyne.CanvasObject { return lista(d, "create", "widgets.newNote") },
	"erp":   func(d Datos) fyne.CanvasObject { return lista(d, "", "") },
}

// paleta son los colores de la suite en el tema de la imagen, pedidos con la variante
// explícita: la imagen no sigue al tema de la app.
type paleta struct {
	fondo, texto, apagado, marca, peligro color.NRGBA
}

func paletaDe(producto string, oscuro bool) paleta {
	v := tema.Claro
	if oscuro {
		v = tema.Oscuro
	}
	return paleta{
		fondo: tema.Color("surface", v), texto: tema.Color("text", v), apagado: tema.Color("text-muted", v),
		marca: tema.Color("product-"+producto, v), peligro: tema.Color("danger-text", v),
	}
}

func conAlfa(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

// lista es el diseño de un widget de tareas: la cabecera con el nombre de la app y lo
// pendiente, una fila por elemento —con su casilla si se puede completar— y, si cabe, la
// acción rápida abajo. Pulsar la fila abre el elemento; la casilla lo completa sin abrir la
// app.
func lista(d Datos, ruta, rotuloRuta string) fyne.CanvasObject {
	pal := paletaDe(d.Product, d.Oscuro)
	ancho, alto := d.Superficie.Ancho, d.Superficie.Alto
	const margen, cabecera, hueco float32 = 14, 22, 4
	filaAlto, pie := float32(32), float32(0)
	if alto >= 300 && ruta != "" {
		pie = 30
	}

	fondo := canvas.NewRectangle(pal.fondo)
	fondo.Resize(fyne.NewSize(ancho, alto))
	brillo := canvas.NewLinearGradient(conAlfa(pal.marca, 0x20), conAlfa(pal.marca, 0), 135)
	brillo.Resize(fyne.NewSize(ancho, alto))
	objs := []fyne.CanvasObject{fondo, brillo}

	derecha := ancho - margen
	if n := pendientes(d.Snapshot); n > 0 {
		p := pastilla(strconv.FormatInt(n, 10), pal.texto, conAlfa(pal.marca, 0x2a), 11)
		p.Move(fyne.NewPos(derecha-p.Size().Width, margen))
		objs = append(objs, p)
		derecha -= p.Size().Width + 6
	}
	nombre := texto(d.Nombre, pal.texto, 13, true, derecha-margen)
	objs = append(objs, Abrir(en(margen, margen, ancho-2*margen, cabecera, nombre), d.Nombre))

	y := margen + cabecera + 4
	for _, it := range d.Items {
		if y+filaAlto > alto-margen-pie+hueco {
			break
		}
		objs = append(objs, fila(d, it, pal, margen, y, ancho-2*margen, filaAlto)...)
		y += filaAlto + hueco
	}
	if len(d.Items) == 0 {
		lado := min(alto-2*margen-cabecera-pie, 44)
		c := circuloHecho(lado, pal.marca)
		c.Move(fyne.NewPos((ancho-lado)/2, margen+cabecera+(alto-2*margen-cabecera-pie-lado)/2))
		objs = append(objs, c)
	}
	if pie > 0 {
		rotulo := d.t(rotuloRuta)
		p := pastilla(cortar(rotulo, 11, true, ancho-2*margen-14), pal.texto, conAlfa(pal.marca, 0x24), 11)
		p.Move(fyne.NewPos(margen, alto-margen-p.Size().Height))
		objs = append(objs, Ruta(p, ruta, rotulo))
	}
	return container.NewWithoutLayout(objs...)
}

// fila es un elemento: la casilla (zona de acción) y el resto (zona de su ruta).
func fila(d Datos, it widgets.Item, pal paleta, x, y, ancho, alto float32) []fyne.CanvasObject {
	const lado, columna float32 = 18, 28
	acento := pal.marca
	if c, ok := hex(it.Color); ok {
		acento = c
	}
	var out []fyne.CanvasObject
	switch {
	case it.Action == widgets.AccionCompletar:
		caja := canvas.NewCircle(color.Transparent)
		caja.StrokeColor, caja.StrokeWidth = acento, 1.8
		caja.Resize(fyne.NewSquareSize(lado))
		// Lo pulsable es más que la casilla: la fila entera de alto y el margen a cada lado, que
		// la deja en el centro de su zona, donde el lector pinta la marca al pulsarla. Lo poco
		// que pisa del título es de la fila, que va encima.
		caja.Move(fyne.NewPos(x, (alto-lado)/2))
		out = append(out, Accion(en(0, y, lado+2*x, alto, caja), it, d.t("widgets.complete")+": "+it.Title))
	case it.Badge == "✓" || it.Done:
		c := circuloHecho(lado, pal.apagado)
		c.Move(fyne.NewPos(x, y+(alto-lado)/2))
		out = append(out, c)
	case it.Badge != "":
		t := texto(it.Badge, acento, 13, true, columna)
		t.Move(fyne.NewPos(x+(lado-t.Size().Width)/2, y+(alto-t.Size().Height)/2))
		out = append(out, t)
	}
	x, ancho = x+columna, ancho-columna

	var cuerpo []fyne.CanvasObject
	libre := ancho
	// La insignia de una nota es su estado, que ya dice la casilla; la de una tarea del ERP
	// es cuándo vence, en rojo si ya pasó (el color del elemento).
	if d.Product == "erp" && it.Badge != "" {
		tinta := pal.apagado
		if it.Color != "" {
			tinta = pal.peligro
		}
		t := texto(it.Badge, tinta, 10, true, ancho/2)
		t.Move(fyne.NewPos(ancho-t.Size().Width, (alto-t.Size().Height)/2))
		cuerpo = append(cuerpo, t)
		libre -= t.Size().Width + 6
	}
	titulo := texto(it.Title, pal.texto, 12, it.Unread, libre)
	titulo.Move(fyne.NewPos(0, (alto-titulo.Size().Height)/2))
	cuerpo = append(cuerpo, titulo)
	if it.Subtitle != "" {
		sub := texto(it.Subtitle, pal.apagado, 10, false, libre)
		titulo.Move(fyne.NewPos(0, (alto-titulo.Size().Height-sub.Size().Height)/2))
		sub.Move(fyne.NewPos(0, titulo.Position().Y+titulo.Size().Height))
		cuerpo = append(cuerpo, sub)
	}
	return append(out, Fila(en(x, y, ancho, alto, cuerpo...), it))
}

// pendientes es lo que va en la cabecera.
func pendientes(s widgets.Snapshot) int64 {
	for _, c := range s.Counters {
		if c.Kind == "pending" {
			return c.Value
		}
	}
	return 0
}

// en coloca los objetos, relativos entre sí, en un contenedor con su sitio.
func en(x, y, ancho, alto float32, objs ...fyne.CanvasObject) fyne.CanvasObject {
	c := container.NewWithoutLayout(objs...)
	c.Move(fyne.NewPos(x, y))
	c.Resize(fyne.NewSize(ancho, alto))
	return c
}

// circuloHecho es un círculo lleno con su marca, dibujada con líneas: «✓» no está en todas
// las fuentes de texto.
func circuloHecho(lado float32, c color.NRGBA) fyne.CanvasObject {
	circulo := canvas.NewCircle(c)
	circulo.Resize(fyne.NewSquareSize(lado))
	trazos := [][4]float32{{0.28, 0.52, 0.44, 0.67}, {0.44, 0.67, 0.73, 0.35}}
	objs := make([]fyne.CanvasObject, 0, 1+len(trazos))
	objs = append(objs, circulo)
	for _, l := range trazos {
		trazo := canvas.NewLine(color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
		trazo.StrokeWidth = lado / 10
		trazo.Position1, trazo.Position2 = fyne.NewPos(l[0]*lado, l[1]*lado), fyne.NewPos(l[2]*lado, l[3]*lado)
		objs = append(objs, trazo)
	}
	return en(0, 0, lado, lado, objs...)
}

// pastilla es un rótulo corto sobre una cápsula.
func pastilla(s string, tinta, fondo color.NRGBA, tam float32) fyne.CanvasObject {
	t := texto(s, tinta, tam, true, maxAncho)
	t.Move(fyne.NewPos(7, 2))
	caja := canvas.NewRectangle(fondo)
	caja.Resize(t.Size().AddWidthHeight(14, 4))
	caja.CornerRadius = caja.Size().Height / 2
	return en(0, 0, caja.Size().Width, caja.Size().Height, caja, t)
}

const maxAncho float32 = 10_000

// texto es un canvas.Text cortado con «…» para que quepa en `ancho`.
func texto(s string, c color.NRGBA, tam float32, negrita bool, ancho float32) *canvas.Text {
	t := canvas.NewText(cortar(s, tam, negrita, ancho), c)
	t.TextSize, t.TextStyle.Bold = tam, negrita
	t.Resize(t.MinSize())
	return t
}

func cortar(s string, tam float32, negrita bool, ancho float32) string {
	cabe := func(s string) bool {
		return fyne.MeasureText(s, tam, fyne.TextStyle{Bold: negrita}).Width <= ancho
	}
	if cabe(s) {
		return s
	}
	runas := []rune(s)
	for len(runas) > 0 {
		runas = runas[:len(runas)-1]
		if corto := string(runas) + "…"; cabe(corto) {
			return corto
		}
	}
	return ""
}

// hex lee el color de un elemento, que ya viene saneado como #rrggbb.
func hex(s string) (color.NRGBA, bool) {
	if len(s) != 7 || s[0] != '#' {
		return color.NRGBA{}, false
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}, err == nil //nolint:gosec // G115: un byte de cada seis cifras
}
