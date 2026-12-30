// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"fmt"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/office/folio"
)

// El ENCABEZADO y el PIE en el folio: se pintan en el margen, con su raya, y se escriben
// como cualquier línea. El HTML es de `rico` (regiones.go y hojas.go). Cada página enseña el suyo,
// pero en el documento está una vez: el de verdad está en la página en la que se escribe, y en las
// demás hay una copia (hojas.go). De corrido hay UN encabezado, arriba, y UN pie, abajo.

// pistasDeRegion es lo que se lee en una vacía, según de qué páginas sea.
var pistasDeRegion = map[string]string{
	rico.Encabezado: "insert.header", rico.Pie: "insert.footer",
	"first": "insert.region.first", "even": "insert.region.even",
}

// pintarRegion pinta la raya de la región —debajo del encabezado, encima del pie— y, vacía,
// su nombre a media tinta (`:empty::before { content: …; opacity: .4 }`).
func (f *Folio) pintarRegion(objs []fyne.CanvasObject, c caja, ox, oy, z float32) []fyne.CanvasObject {
	y := c.y
	if c.b.Region == rico.Encabezado {
		y = c.y + c.alto - 1
	}
	if c.raya {
		raya := canvas.NewRectangle(rico.TintaLinea)
		raya.Move(fyne.NewPos(ox+c.x*z, oy+y*z))
		raya.Resize(fyne.NewSize(c.ancho*z, max(z, 1)))
		objs = append(objs, raya)
	}
	if !c.b.Vacio() || f.ctx == nil || len(c.lineas) == 0 {
		return objs
	}
	clave := pistasDeRegion[c.b.Region]
	if v, ok := pistasDeRegion[c.b.DeRegion.Cual()]; ok {
		clave = v
	}
	e := c.b.Base
	e.Color.A = uint8(float32(e.Color.A)*0.4 + 0.5)
	t := textoContenido(f.ctx.Traducir(clave), e, z)
	base := c.y + c.arribaTexto + c.lineas[0].base
	t.Move(fyne.NewPos(ox+c.izq*z, oy+(base-ascFuente*e.Tamano)*z))
	return append(objs, t)
}

// enRegion dice si el cursor está en el encabezado o en el pie.
func (f *Folio) enRegion() bool {
	return f.cur.b >= 0 && f.cur.b < len(f.bloques) && f.bloques[f.cur.b].Region != ""
}

// regionEn es la región visible que cubre la altura my (px de maqueta), o -1.
func (f *Folio) regionEn(my float32) int {
	for i, c := range f.cajas {
		if c.b.Region != "" && !c.b.Oculta && my >= c.y && my < c.y+c.alto {
			return i
		}
	}
	return -1
}

// paginaDelCursor es la suya.
func (f *Folio) paginaDelCursor() int {
	_, y, alto, ok := f.caretEnMaqueta(f.cur)
	if !ok {
		return 0
	}
	return f.hojaEn(y + alto/2)
}

// region es «Encabezado» o «Pie de página» (`regionDelCursor`): lleva al de la página del cursor, o lo
// crea si no hay, y deja el cursor al final de lo que tenga.
func (f *Folio) region(clase string) {
	foto := paso{f.doc.HTML(), f.cur, f.anc}
	antes := len(f.doc.Bloques())
	pagina := f.paginaDelCursor()
	l, ok := f.doc.Region(clase, f.seccionDelCursor())
	if !ok {
		return
	}
	creada := len(f.doc.Bloques()) != antes
	f.bloques = f.doc.Bloques()
	i := rico.Indice(f.bloques, l)
	if i < 0 {
		return
	}
	if creada {
		f.apuntar(foto, false)
		f.reestructurado()
	}
	if len(f.hojas) > 0 {
		r := f.regionDePagina(min(pagina, len(f.hojas)-1), slices.Index(clasesDeRegion[:], clase))
		if r == nil { // una en blanco, o la primera sin el suyo: el corriente, donde salga
			if r = f.regionMaquetada(f.bloques[i].DeRegion); r == nil || len(r.paginas) == 0 {
				return
			}
			pagina = r.paginas[0]
		}
		f.llevarRegion(r, pagina)
		i = r.hasta - 1
	}
	f.mover(punto{i, f.largo(i)}, false)
}

// conRegiones cambia qué encabezados y qué pies hay. El cursor no se queda en uno que ya no se ve.
func (f *Folio) conRegiones(hacer func() bool) {
	foto, seccion, pagina := paso{f.doc.HTML(), f.cur, f.anc}, f.seccionDelCursor(), f.paginaDelCursor()
	clase, l := f.bloques[f.cur.b].Region, f.bloques[f.cur.b].Lugar
	if !hacer() {
		return
	}
	f.apuntar(foto, false)
	f.ed, f.bloques = nil, f.doc.Bloques()
	i := rico.Indice(f.bloques, l)
	f.cur.b = max(i, 0)
	f.anc = f.cur
	f.cambiado()
	if clase == "" || i >= 0 && f.deTexto(i) {
		return
	}
	// En su sitio hay ahora otro, o ninguno.
	if pagina < len(f.hojas) {
		if r := f.regionDePagina(pagina, slices.Index(clasesDeRegion[:], clase)); r != nil {
			f.llevarRegion(r, pagina)
			f.mover(punto{r.desde, 0}, false)
			return
		}
	}
	for k := range f.bloques {
		if b := &f.bloques[k]; b.Region == "" && b.Seccion == seccion && f.deTexto(k) {
			f.mover(punto{k, 0}, false)
			return
		}
	}
}

// estadoDeSeccion es cómo está la del cursor, para la cinta (`estadoDeSeccion`).
type estadoDeSeccion struct {
	i                         int
	primera, pares, vinculada bool
}

func (f *Folio) estadoDeSeccion() estadoDeSeccion {
	i := f.seccionDelCursor()
	if i >= len(f.secciones) {
		return estadoDeSeccion{}
	}
	s := &f.secciones[i]
	return estadoDeSeccion{i, s.Distinta(), s.Pares(), s.Vinculada()}
}

// huellaDeSeccion es todo lo suyo en una cadena, "" si no hay nada que contar.
func (f *Folio) huellaDeSeccion() string {
	e := f.estadoDeSeccion()
	if e == (estadoDeSeccion{}) {
		return ""
	}
	return fmt.Sprint(e, paginaDe(&f.secciones[e.i].Pagina, f.pagina))
}

// saltoDeSeccion es «Salto de sección»: lo que sigue al cursor empieza una, en página nueva o en la
// siguiente impar o par.
func (f *Folio) saltoDeSeccion(salto string) {
	f.antesDeCambiar(false)
	f.borrarSeleccion()
	f.bloques = f.doc.Bloques()
	l, ok := f.doc.PartirSeccion(f.bloques, f.cur.b, f.cur.p, folio.Salto(salto))
	if ok {
		f.irA(l, 0)
	}
	f.reestructurado()
}

// campoPagina es «Número de página» (`insertPageField`), en el cursor y con el formato de los
// que ya haya: el documento numera sus páginas de una sola manera.
func (f *Folio) campoPagina(texto string) {
	f.antesDeCambiar(false)
	f.borrarSeleccion()
	e := f.edicion(f.cur.b)
	formato, _ := f.doc.FormatoDePagina()
	e.InsertarCampoPagina(f.cur.p, texto, formato)
	f.irA(e.Lugar, f.cur.p+1)
	f.reestructurado()
}

// ordenDeRegion ejecuta las órdenes de las secciones y de «Encabezado y pie». Devuelve false si no es una.
func (f *Folio) ordenDeRegion(c editor.Comando, valor string) bool {
	switch c {
	case editor.InsertarEncabezado:
		f.region(rico.Encabezado)
	case editor.InsertarPie:
		f.region(rico.Pie)
	case editor.InsertarNumeroPagina:
		f.campoPagina(valor)
	case editor.PrimeraPaginaDistinta:
		f.conRegiones(func() bool { return f.doc.AlternarPrimeraDistinta(f.seccionDelCursor()) })
	case editor.PaginasParesDistintas:
		f.conRegiones(func() bool { f.doc.AlternarPares(); return true })
	case editor.VincularAlAnterior:
		f.conRegiones(func() bool { return f.doc.AlternarVinculo(f.seccionDelCursor()) })
	case editor.SaltoDeSeccion:
		f.saltoDeSeccion(valor)
	default:
		return false
	}
	return true
}

// soloEnLinea son las órdenes que caben en una región: lo que va dentro de su línea. Las
// demás meten bloques, y en una región partirían su `div`.
var soloEnLinea = map[editor.Comando]bool{
	editor.InsertarTexto: true, editor.InsertarImagen: true, editor.InsertarEnlace: true,
	editor.InsertarNumeroPagina: true, editor.InsertarEncabezado: true, editor.InsertarPie: true,
	editor.PrimeraPaginaDistinta: true, editor.FormatoNumeroPagina: true,
	editor.PaginasParesDistintas: true, editor.VincularAlAnterior: true, editor.SaltoDeSeccion: true,
	editor.Versalitas: true, editor.TodoMayusculas: true, editor.EspaciadoLetras: true, editor.EfectoTexto: true,
	editor.EstiloSubrayado: true, editor.TachadoDoble: true,
	editor.EditarEnlace: true, editor.QuitarEnlace: true, editor.QuitarMarcador: true,
	editor.EstiloCita: true, editor.MoverSeccion: true,
	// Las de la imagen seleccionada: no meten nada nuevo.
	cmdAjusteImagen: true, cmdAlinearImagen: true, cmdAltImagen: true, cmdSinRecorte: true, cmdEliminarImagen: true,
	// Una cita va en la línea; las fuentes son datos del folio.
	cmdCitar: true, cmdFuentes: true,
	// La decoración es de la página, no de la región.
	cmdMarcaAgua: true, cmdBorde: true,
}
