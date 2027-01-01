// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los comandos de `canvas/ordenes.ts` en el folio. El HTML es de `rico`; aquí se elige sobre
// qué bloques van y se deja UN paso de deshacer por orden, por el mismo camino que lo tecleado:
// es lo que las hace llegar a quien edita a la vez.

// ordenDeDocumento ejecuta una de estas órdenes. Devuelve false si no es una.
//
//nolint:gocyclo // una rama por orden
func (f *Folio) ordenDeDocumento(c editor.Comando, valor string) bool {
	a, b := f.orden()
	switch c {
	case editor.Versalitas, editor.TodoMayusculas, editor.TachadoDoble:
		marca := map[editor.Comando]rico.Marca{
			editor.Versalitas: rico.Versalitas, editor.TodoMayusculas: rico.TodoMayusculas, editor.TachadoDoble: rico.TachadoDoble,
		}[c]
		f.enPalabra(func() { f.marcar(marca) })
	case editor.EspaciadoLetras:
		px, err := strconv.ParseFloat(valor, 64)
		if err != nil || px < -2 || px > 10 {
			return true
		}
		f.enPalabra(func() { f.porTramos(func(e *rico.Edicion, d, h int) { e.Espaciar(d, h, px) }) })
	case editor.EfectoTexto:
		f.ponerEfecto(valor)
	case editor.EstiloSubrayado:
		f.rayar(valor)
	case editor.EstiloParrafo:
		f.ponerEstilo(valor)
	case editor.BordeParrafo:
		f.probar(func() bool { return f.alternarBorde(a.b, b.b, valor) })
	case editor.SombreadoParrafo:
		f.porBloques(a, b, func(_ rico.Bloque, e *rico.Edicion) bool { return e.Sombrear(colorCSS(valor)) })
	case editor.EstiloLista:
		f.probar(func() bool { return f.doc.EstiloDeLista(f.doc.Bloques(), a.b, b.b, valor) })
	case editor.ComienzoLista:
		n, err := strconv.Atoi(valor)
		if valor != "continue" && (err != nil || n < 1 || n > 9999) {
			return true
		}
		f.probar(func() bool { return f.doc.ComenzarLista(f.doc.Bloques()[a.b], n) })
	case editor.MoverSeccion:
		puesto, sentido, _ := strings.Cut(valor, ":")
		if n, err := strconv.Atoi(puesto); err == nil && (sentido == "up" || sentido == "down") {
			f.hacerReferencia(func() (rico.Lugar, bool) { return f.doc.MoverSeccion(n, sentido == "up") }, false)
		}
	case editor.TablaOrdenar, editor.TablaCabecera, editor.TablaATexto, editor.TextoATabla:
		f.ordenDeTabla(c, valor, a, b)
	case editor.TablaEstilo:
		if celda := f.bloques[f.cur.b].Celda; celda != nil {
			f.probar(func() bool { return celda.Tabla.PonerEstilo(valor) })
		}
	case editor.EditarEnlace:
		href := editor.NormalizarEnlace(valor)
		e := f.edicion(f.cur.b)
		if desde, hasta, _, hay := e.Enlace(a.p); hay && href != "" {
			f.probar(func() bool { return f.edicion(f.cur.b).EditarEnlace(desde, hasta, href) > 0 })
		}
	case editor.QuitarEnlace:
		f.quitarEnlace()
	case editor.PonerMarcador:
		if nombre, vale := rico.NombreDeMarcador(valor); vale {
			f.probar(func() bool { return f.doc.PonerMarcador(f.doc.Bloques()[f.cur.b], nombre) })
		}
	case editor.QuitarMarcador:
		f.probar(func() bool { return f.doc.QuitarMarcador(valor) })
	case editor.IndiceDeLeyendas:
		f.ponerIndice(f.indiceDe(valor))
	case editor.FormatoNumeroPagina:
		f.probar(func() bool { return f.doc.Numerar(f.seccionDelCursor(), valor) })
	case editor.SinNumerosDeLinea:
		f.alternarNumeros(a, b)
	case editor.PonerPortada:
		f.ponerPortada(valor)
	case editor.LetraCapital:
		f.ponerCapital(valor)
	case editor.InsertarCuadroTexto:
		f.insertarCuadro(a, b)
	case editor.LadoDeCuadro, editor.AnchoDeCuadro, editor.FondoDeCuadro, editor.BordeDeCuadro:
		f.probar(func() bool { return cambiarCuadro(f.doc.Bloques()[f.cur.b].Marco, c, valor) })
	case editor.MoverCuadroTexto:
		f.probar(func() bool { return f.doc.MoverCuadro(f.doc.Bloques()[f.cur.b].Marco, valor) })
	case editor.QuitarCuadroTexto:
		f.quitarCuadro()
	case editor.EstiloCita:
		if slices.Contains(rico.EstilosCita, valor) {
			f.cambiarEstiloCita(valor)
		}
	default:
		return false
	}
	return true
}

// alternarBorde pone o quita un borde en los párrafos de `desde` a `hasta`.
func (f *Folio) alternarBorde(desde, hasta int, valor string) bool {
	var es []*rico.Edicion
	for i := desde; i <= hasta; i++ {
		if f.deTexto(i) {
			es = append(es, f.bloques[i].Editar())
		}
	}
	marcar := f.vigilarFormato()
	if !rico.AlternarBorde(es, valor) {
		return false
	}
	marcar()
	return true
}

// probar corre un cambio que puede no hacer nada: en ese caso no deja paso que deshacer. El
// cursor sigue en su bloque aunque el cambio mueva los demás.
func (f *Folio) probar(hacer func() bool) {
	a, b := f.orden()
	lugares := f.lugaresSeleccion(a, b)
	f.antesDeCambiar(false)
	if !hacer() {
		f.hist.atras = f.hist.atras[:len(f.hist.atras)-1]
		return
	}
	f.volverA(lugares, a, b)
}

func esDePalabra(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }

// enPalabra corre `hacer` con algo elegido: la selección o, sin ella, la palabra del cursor,
// que se queda elegida como en la web. Sin palabra, nada.
func (f *Folio) enPalabra(hacer func()) {
	if !f.haySeleccion() {
		runas := []rune(f.bloques[f.cur.b].Texto())
		d := min(f.cur.p, len(runas))
		h := d
		for d > 0 && esDePalabra(runas[d-1]) {
			d--
		}
		for h < len(runas) && esDePalabra(runas[h]) {
			h++
		}
		if d == h {
			return
		}
		f.anc, f.cur = punto{f.cur.b, d}, punto{f.cur.b, h}
	}
	hacer()
}

// ordenDeTabla son ordenar, poner cabecera y convertir entre texto y tabla.
func (f *Folio) ordenDeTabla(c editor.Comando, valor string, a, b punto) {
	celda := f.bloques[f.cur.b].Celda
	f.hacerReferencia(func() (rico.Lugar, bool) {
		switch c {
		case editor.TablaOrdenar:
			partes := strings.Split(valor, ":")
			tipo, vale := map[string]rico.TipoDeOrden{
				"auto": rico.OrdenAuto, "texto": rico.OrdenTexto, "numero": rico.OrdenNumero, "fecha": rico.OrdenFecha,
			}[partes[min(1, len(partes)-1)]]
			if len(partes) != 3 || !vale {
				return rico.Lugar{}, false
			}
			return f.doc.OrdenarTabla(celda, partes[0] == "desc", tipo, partes[2] == "1", f.idiomaDeOrden().Tag())
		case editor.TablaCabecera:
			return f.doc.CabeceraDeTabla(celda)
		case editor.TablaATexto:
			return f.doc.TablaATexto(celda, valor)
		default:
			sep := valor
			if sep == "auto" {
				sep = ""
			}
			return f.doc.TextoATabla(f.doc.Bloques(), a.b, b.b, sep)
		}
	}, false)
}

// quitarEnlace desenlaza lo elegido o, sin selección, el enlace del cursor. El texto se queda.
func (f *Folio) quitarEnlace() {
	if !f.haySeleccion() {
		desde, hasta, _, hay := f.edicion(f.cur.b).Enlace(f.cur.p)
		if hay {
			f.probar(func() bool { return f.edicion(f.cur.b).QuitarEnlaces(desde, hasta) })
		}
		return
	}
	f.probar(func() bool {
		cambio := false
		f.tramos(func(i, d, h int) {
			if f.edicion(i).QuitarEnlaces(d, h) {
				cambio = true
			}
		})
		return cambio
	})
}

// indiceDe es el índice de un tipo («», «figura» o «tabla») con sus textos en el idioma de
// quien lo pone, que es como lo escribe la web.
func (f *Folio) indiceDe(tipo string) rico.TablaIndice {
	clave := map[string]string{"figura": "ref.figureIndex", "tabla": "ref.tableIndex"}[tipo]
	if clave == "" {
		return rico.TablaIndice{Titulo: f.traducir("ref.toc")}
	}
	return rico.TablaIndice{Tipo: tipo, Titulo: f.traducir(clave), Vacio: f.traducir(clave + ".empty")}
}

func (f *Folio) ponerIndice(ix rico.TablaIndice) {
	f.hacerReferencia(func() (rico.Lugar, bool) {
		f.borrarSeleccion()
		return f.doc.InsertarIndice(f.doc.Bloques(), f.cur.b, f.cur.p, ix)
	}, false)
}

// cambiarEstiloCita guarda el estilo y reescribe con él las citas y la bibliografía que haya.
func (f *Folio) cambiarEstiloCita(estilo string) {
	fuentes, antes := f.doc.Bibliografia()
	if estilo == antes {
		return
	}
	f.probar(func() bool {
		f.doc.PonerBibliografia(fuentes, estilo)
		f.doc.RefrescarCitas()
		if f.doc.HayBibliografia() {
			f.doc.GenerarBibliografia(f.traducir("bib.heading"), f.traducir("bib.empty"))
		}
		return true
	})
}

// abrirDestino abre el destino de un enlace: un ancla del documento, dentro del folio; lo
// demás, en el navegador o en el correo por la puerta de `api`, que vuelve a mirar el esquema.
func (f *Folio) abrirDestino(href string) {
	href = strings.TrimSpace(href)
	if id, dentro := strings.CutPrefix(href, "#"); dentro {
		if suelto, err := url.PathUnescape(id); err == nil {
			id = suelto
		}
		if id == "" {
			return
		}
		if l, p, ok := f.doc.PosicionDe(id); ok {
			f.saltarA(l, p)
		}
		return
	}
	if f.AbrirEnlace != nil {
		_ = api.AbrirEnlace(abridorFuncion(func(u *url.URL) error { f.AbrirEnlace(u.String()); return nil }), href)
		return
	}
	if a := fyne.CurrentApp(); a != nil {
		_ = api.AbrirEnlace(a, href)
	}
}

type abridorFuncion func(*url.URL) error

func (fn abridorFuncion) OpenURL(u *url.URL) error { return fn(u) }

// enlaceEn es el href del enlace bajo pos (px de página), o "" si no cae sobre ninguno.
// Comprueba la caja real de cada pieza (no la runa más cercana), de modo que pulsar el
// blanco a la derecha de una línea nunca dispara un enlace.
func (f *Folio) enlaceEn(pos fyne.Position) string {
	if f.caja != nil || len(f.cajas) == 0 {
		return ""
	}
	z := f.escala()
	if z <= 0 {
		return ""
	}
	ox, oy := f.pag.origen()
	mx, my := (pos.X-ox)/z, (pos.Y-oy)/z
	if cuadro := f.cuadroEn(mx, my); cuadro != nil {
		for _, c := range f.cajas {
			if c.recuadro == cuadro {
				if href := enlaceEnCaja(c, mx, my); href != "" {
					return href
				}
			}
		}
		return ""
	}
	if len(f.hojas) > 0 {
		pag := f.hojaEn(my)
		for clase := range clasesDeRegion {
			for _, c := range f.copiaDeBanda(pag, clase) {
				if href := enlaceEnCaja(c, mx, my); href != "" {
					return href
				}
			}
		}
	}
	for _, c := range f.cajas {
		if c.recuadro.flota() {
			continue
		}
		if href := enlaceEnCaja(c, mx, my); href != "" {
			return href
		}
	}
	return ""
}

func enlaceEnCaja(c caja, mx, my float32) string {
	if c.b.Oculta || len(c.lineas) == 0 {
		return ""
	}
	for _, l := range c.lineas {
		top := c.y + c.arribaTexto + l.y
		lx := mx - c.izq - l.x0
		for _, pz := range l.piezas {
			if pz.est.Enlace == "" || lx < pz.x || lx >= pz.x+pz.ancho {
				continue
			}
			var arriba, abajo float32
			if pz.img != nil {
				arriba = top + pz.arriba
				abajo = arriba + pz.alto
			} else {
				base := top + l.base + desplazamientoVertical(pz.est)
				alto := cuerpoDe(pz.est)
				arriba = min(top, base-ascFuente*alto)
				abajo = max(top+l.alto, base+(cajaFuente-ascFuente)*alto)
			}
			if my >= arriba && my < abajo {
				return pz.est.Enlace
			}
		}
	}
	return ""
}

// saltarA lleva la vista y el cursor a un lugar del documento.
func (f *Folio) saltarA(l rico.Lugar, p int) {
	i := rico.Indice(f.bloques, l)
	if i < 0 {
		return
	}
	q := f.acotar(punto{i, p})
	f.conCursor = true
	f.mover(q, false)
	f.llevarAVista(q)
	f.enfocar()
}

// ---- el autoformato y la autocorrección al escribir ----

// teclear es una tecla: si cierra una marca de Markdown, [Folio.autoformatear] se la queda; si
// no, escribe el carácter y, si toca, lo que la autocorrección pone en su
// lugar. Van en DOS pasos de deshacer: el primer Ctrl+Z devuelve lo tecleado. El texto de un
// enlace es literal, y lo pegado no pasa por aquí. Las cajas de Diapos no corrigen.
func (f *Folio) teclear(r rune) {
	pref, q := PreferenciaAutocorreccion(), f.cur
	if f.anc.antes(q) {
		q = f.anc
	}
	corrige := f.ctx != nil && f.ctx.Tipo == editor.Documento && f.editable() && !f.rastreando()
	if corrige && f.autoformatear(r) {
		return
	}
	if corrige = corrige && pref.Activa; corrige {
		_, _, _, enEnlace := f.edicion(q.b).Enlace(q.p)
		corrige = !enEnlace
	}
	if !corrige {
		f.escribir(string(r))
		return
	}
	antes := []rune(f.bloques[q.b].Texto())
	c, hay := corregir(string(antes[:min(q.p, len(antes))]), r, string(f.idiomaDeOrden()), pref)
	f.escribir(string(r))
	if !hay || f.cur.p <= c.Quitar {
		return
	}
	por := c.Poner
	if !c.Tecla {
		por += string(r)
	}
	f.antesDeCambiar(false)
	f.edicion(f.cur.b).Sustituir(f.cur.p-c.Quitar-1, f.cur.p, por)
	f.cur.p += len([]rune(por)) - c.Quitar - 1
	f.anc = f.cur
	f.cambiado()
}

// ---- el modo concentración ----

// AlternarConcentracion lo enciende o lo apaga: es de la vista, no del documento.
func (f *Folio) AlternarConcentracion() {
	f.ctx.Concentracion = !f.ctx.Concentracion
	f.asegurarVisible()
	f.pag.Refresh()
	if f.ctx.Refrescar != nil {
		f.ctx.Refrescar()
	}
}

// AlternarMarcas enseña o esconde las marcas de lo que no se ve (marcas.go).
func (f *Folio) AlternarMarcas() {
	f.ctx.Marcas = !f.ctx.Marcas
	f.pag.Refresh()
	if f.ctx.Refrescar != nil {
		f.ctx.Refrescar()
	}
}

func (f *Folio) concentrado() bool {
	return f.ctx != nil && f.ctx.Concentracion && f.caja == nil && f.conCursor && f.cur.b < len(f.cajas)
}

// bandaDelCursor es lo que sigue nítido en el modo concentración: el bloque del cursor y los
// que se ven como una pieza con él, su tabla o su índice.
func (f *Folio) bandaDelCursor() (arriba, abajo float32) {
	c := f.cajas[f.cur.b]
	if c.tabla != nil {
		return c.tabla.y, c.tabla.y + c.tabla.alto
	}
	if c.recuadro != nil {
		return c.recuadro.y, c.recuadro.y + c.recuadro.alto
	}
	return c.y, c.y + c.alto
}

// atenuar apaga lo demás con un velo del color del papel, que es el `opacity: .35` de la web.
func (f *Folio) atenuar(objs []fyne.CanvasObject, ox, oy, z, yMin, yMax float32) []fyne.CanvasObject {
	if !f.concentrado() {
		return objs
	}
	velo := PapelBlanco
	if c := f.pagina.Papel; c.A > 0 {
		velo = c
	}
	velo.A = 166 // .65
	arriba, abajo := f.bandaDelCursor()
	tapar := func(x, ancho, desde, hasta float32) {
		if desde = max(desde, yMin); min(hasta, yMax) <= desde {
			return
		}
		r := canvas.NewRectangle(velo)
		r.Move(fyne.NewPos(ox+x*z, oy+desde*z))
		r.Resize(fyne.NewSize(ancho*z, (min(hasta, yMax)-desde)*z))
		objs = append(objs, r)
	}
	if len(f.hojas) > 0 {
		m0 := f.papeles[0].m[0]
		desde, hasta := f.visibles(yMin+m0, yMax+m0)
		for i := desde; i < hasta; i++ {
			h := &f.hojas[i]
			p := &f.papeles[h.Hoja]
			y := float32(h.Y) - m0
			fin := y + float32(h.Alto)
			tapar(p.dx-p.m[3], p.ancho, y, min(arriba, fin))
			tapar(p.dx-p.m[3], p.ancho, max(abajo, y), fin)
		}
		return objs
	}
	// Los rótulos de las listas cuelgan a la izquierda del texto: el velo llega al borde.
	margen := f.pagina.margenes()
	izq, ancho := margen[3], f.anchoTexto()+margen[3]+margen[1]
	if f.enReflujo() {
		izq, ancho = MargenReflujo, f.anchoReflujo
	}
	tapar(-izq, ancho, -izq, arriba)
	tapar(-izq, ancho, abajo, f.alto)
	return objs
}

// CuerpoDeTexto es el texto entero y su idioma, para el índice de legibilidad.
func (f *Folio) CuerpoDeTexto() (string, i18n.Locale) { return f.TextoPlano(), f.idiomaDeOrden() }
