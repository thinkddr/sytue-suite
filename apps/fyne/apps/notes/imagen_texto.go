// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// UNA IMAGEN DEL TEXTO MIENTRAS SE ESCRIBE: pulsarla ofrece su tamaño, su pie y quitarla (la
// barra de bloque de una imagen, BarraDeBloque.tsx). El tamaño es su `width` —el alto lo pone la
// proporción, y en una pantalla estrecha encoge— y el pie es su `alt`: lo que lee quien no la
// ve, y lo que se lee debajo.

// tamanosDeImagen son TAMANOS_DE_IMAGEN de la web: la clave y el ancho en píxeles; cero, el suyo.
var tamanosDeImagen = []struct {
	clave string
	ancho int
}{{"editor.imageSmall", 240}, {"editor.imageMedium", 480}, {"editor.imageLarge", 720}, {"editor.imageOriginal", 0}}

// maxAltImagen es hasta dónde admite el saneador el `alt` (`MaxAltImagen` en html.go).
const maxAltImagen = 300

// imagenEn es la imagen que está bajo ese punto de la zona: dónde empieza en el texto.
func (z *zonaEdicion) imagenEn(p fyne.Position) (Pos, bool) {
	x, y := p.X-z.pxIzq(), p.Y-PYZonaEd
	for _, l := range z.maquetado().Lineas {
		for _, t := range l.Trozos {
			if t.img != nil && x >= t.X && x <= t.X+t.Ancho && y >= l.Base-t.img.al && y <= l.Base {
				return Pos{l.Bloque, t.Desde}, true
			}
		}
	}
	return Pos{}, false
}

// imagenElegida es la imagen, si es lo único seleccionado: Mayús+flecha la elige y luego Intro
// abre sus opciones, que es llegar a ellas sin ratón.
func (e *EditorNota) imagenElegida() (Pos, bool) {
	a, b := e.seleccion()
	if e.NombreDeImagen == nil || a.B != b.B || b.O != a.O+1 {
		return Pos{}, false
	}
	_, ok := e.doc.tramoDeImagen(a)
	return a, ok
}

// atributosDeImagen son los de la imagen que empieza en `p`.
func (d *Documento) atributosDeImagen(p Pos) ([]html.Attribute, bool) {
	if i, ok := d.tramoDeImagen(p); ok {
		return d.Bloques[p.B].Tramos[i].Imagen, true
	}
	return nil, false
}

func (d *Documento) tramoDeImagen(p Pos) (int, bool) {
	if p.B < 0 || p.B >= len(d.Bloques) {
		return 0, false
	}
	pos := 0
	for i, t := range d.Bloques[p.B].Tramos {
		if pos == p.O && t.Imagen != nil {
			return i, true
		}
		pos += largoTramo(t)
	}
	return 0, false
}

// cambiarImagen le cambia un atributo a la imagen que empieza en `p`; vacío, se lo quita. Al
// cambiar el ancho se va el alto, que si no la deformaría.
func (d *Documento) cambiarImagen(p Pos, clave, valor string) {
	i, ok := d.tramoDeImagen(p)
	if !ok {
		return
	}
	b := &d.Bloques[p.B]
	b.Tramos = slices.Clone(b.Tramos) // las fotos de deshacer comparten los de antes
	as := conAtributo(b.Tramos[i].Imagen, clave, valor)
	if clave == "width" {
		as = conAtributo(as, "height", "")
	}
	b.Tramos[i].Imagen = as
}

// menuImagen abre las opciones de la imagen que empieza en `p`. El cursor se queda detrás: con
// ella seleccionada saldría la barra flotante de las letras, que con una imagen no hace nada.
func (e *EditorNota) menuImagen(p Pos, disparador fyne.CanvasObject) {
	as, ok := e.doc.atributosDeImagen(p)
	if !ok {
		return
	}
	e.cur = Pos{p.B, p.O + 1}
	e.ancla = e.cur
	e.repintar()
	t := func(k string) string { return e.tr.T(k, nil) }
	var opciones []*opcionMenu
	if src := attr(as, "src"); e.EsDibujo != nil && e.EsDibujo(src) {
		opciones = append(opciones, &opcionMenu{
			icono: iconos.Lapiz, rotulo: textosDibujo.En(e.tr.Locale(), textoEditar) + "…",
			hacer: func() { e.AlEditarDibujo(src) },
		}, nil)
	}
	for _, x := range tamanosDeImagen {
		ancho := ""
		if x.ancho > 0 {
			ancho = strconv.Itoa(x.ancho)
		}
		opciones = append(opciones, &opcionMenu{
			icono: iconos.Imagen, rotulo: t(x.clave), marcada: attr(as, "width") == ancho,
			hacer: func() { e.hacer(func() { e.doc.cambiarImagen(p, "width", ancho) }) },
		})
	}
	opciones = append(opciones, nil,
		&opcionMenu{icono: iconos.Lapiz, rotulo: t("editor.imageCaption") + "…", hacer: func() { e.abrirPieImagen(p, disparador) }},
		&opcionMenu{icono: iconos.Papelera, rotulo: t("editor.delete"), hacer: func() {
			e.hacer(func() { e.cur = e.doc.Borrar(p, Pos{p.B, p.O + 1}); e.ancla = e.cur })
		}})
	e.mostrarMenu(disparador, t("editor.imageSize"), opciones)
}

// abrirPieImagen pide el pie de la imagen. Sin él vuelve a llevar el nombre de su fichero, que
// es lo que lee quien no la ve.
func (e *EditorNota) abrirPieImagen(p Pos, disparador fyne.CanvasObject) {
	as, ok := e.doc.atributosDeImagen(p)
	if !ok {
		return
	}
	nombre := e.NombreDeImagen(attr(as, "src"))
	actual := attr(as, "alt")
	if actual == nombre {
		actual = ""
	}
	rotulo := e.tr.T("editor.imageCaption", nil)
	var em *ui.Emergente
	campo := ui.NuevaEntrada(rotulo).Con(ui.CampoSM)
	campo.Rotulo, campo.Ancho = rotulo, tema.Espacio(64)
	campo.PonerTexto(actual)
	aplicar := func() {
		pie := strings.TrimSpace(campo.Texto())
		if r := []rune(pie); len(r) > maxAltImagen {
			pie = string(r[:maxAltImagen])
		}
		em.Cerrar()
		e.reenfocar()
		e.hacer(func() { e.doc.cambiarImagen(p, "alt", cmp.Or(pie, nombre)) })
	}
	campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		switch k.Name {
		case fyne.KeyReturn, fyne.KeyEnter:
			aplicar()
			return true
		case fyne.KeyEscape:
			em.Cerrar()
			e.reenfocar()
			return true
		default:
		}
		return false
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	listo := ui.NuevoBoton(e.tr.T("common.done", nil), aplicar)
	listo.Talla = ui.TallaSM
	em = ui.MostrarPopover(disparador, container.New(ui.Columna{Hueco: tema.Espacio(2)}, campo,
		lineaTok(e.tr.T("editor.imageCaptionHint", nil), tema.TextoXS, ui.Normal, "text-muted", v), listo))
	em.Rotulo = rotulo
}
