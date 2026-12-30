// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"golang.org/x/text/unicode/norm"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// Paridad web: escribir una nota —el `editando` de NoteCard.tsx— y la herramienta de
// enlaces (LinkTool.tsx).
//
// Editar es pulsar la nota, como una ficha de papel: no hay «modo edición» ni lápiz. Se
// guarda SOLO (400 ms después de la última tecla y como mucho cada 2 s) y AL SALIR, se
// salga como se salga: Escape, Ctrl+Intro o llevando el foco a otra nota. Los guardados
// de una sesión son un solo paso de deshacer del cuaderno.

// sesionEdicion es la nota abierta en el editor.
type sesionEdicion struct {
	nota   string
	editor *EditorNota
	// fusion agrupa los guardados de esta sesión en un paso del historial.
	fusion string
	// html es lo último escrito y guardado lo último mandado.
	html, guardado string
	sucioDesde     time.Time
	reloj          *time.Timer
	// compartida es una nota que me han compartido con edición: se guarda con
	// `guardarCompartida` y vive en el lienzo de «Compartido conmigo» (compartidas.go).
	compartida      bool
	borradorID      string
	borrador        *borradorEdicion
	errorBorrador   error
	bloqueoBorrador bool
	durable         *notas.DraftReceipt
	esperaDurable   bool
	// sobre es la versión de la que salió un borrador recuperado, si no es la que se ve: se
	// guarda contra ella, para que el servicio diga que choca (guardado.go).
	sobre time.Time
	// enCurso son los guardados de esta sesión que todavía no han vuelto (trasGuardar).
	enCurso sync.WaitGroup
	// fallido es que el último guardado no ha llegado.
	fallido atomic.Bool
}

// agendaMenciones es la gente a la que se menciona con «@»: se pide UNA vez por sesión, a
// la primera arroba (`genteDeLaOrganizacion` de la web, que la pide una vez por página).
func (p *Pantalla) agendaMenciones() *ui.AgendaMenciones {
	if p.agenda == nil {
		p.agenda = &ui.AgendaMenciones{}
	}
	return p.agenda
}

// abrirEditor abre una nota para escribir, cerrando (y guardando) la que hubiera.
//
//nolint:gocyclo // Enchufa el editor de una vez: cada pieza depende de si el cuaderno es cifrado y de lo que haya montado.
func (p *Pantalla) abrirEditor(n Nota) {
	if !p.vigente() {
		return
	}
	if s := p.edicion; s != nil && s.nota == n.ID {
		p.enfocar(s.editor.Zona())
		return
	}
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	if !n.Editable(!p.hayRed(), p.bloqueado) {
		return
	}
	// Unsafe encrypted edits need a durable encrypted destination even when
	// their original contents cannot yet be re-encrypted safely.
	if p.activo.Cifrado && (p.Almacen == nil || (p.vida().work == nil && !p.Almacen.Encrypted())) {
		p.fallo("note.saveFailed", offline.ErrEncryptedStore)
		return
	}
	id, borrador, receipt, recuperado, err := p.recuperarEdicion(n)
	if err != nil {
		p.fallo("note.saveFailed", err)
	}
	doc := n.Doc
	if recuperado {
		doc = LeerNota(borrador.EditorHTML())
	}
	ed := NuevoEditorNota(p.tr, doc, p.tr.T("note.placeholder", nil))
	ed.AutoformatoEnLinea = true
	ed.conPie()
	s := &sesionEdicion{
		nota: n.ID, editor: ed, fusion: n.ID + ":" + strconv.FormatInt(time.Now().UnixNano(), 36),
	}
	s.html = ed.HTML()
	s.guardado = n.Doc.ParaGuardar()
	if recuperado {
		s.borradorID = id
		s.borrador = &borrador
		s.bloqueoBorrador = borrador.Blocked
		s.durable = receipt
		if v := borrador.ExpectedUpdatedAt; !v.IsZero() && !v.Equal(n.Crudo.UpdatedAt) && !p.versiones.conocida(n.ID, v) {
			s.sobre = v
		}
	}
	delete(p.aplazados, n.ID)
	ed.AlCambiar = func(html string) { p.alEscribir(s, html) }
	ed.AlTerminar = p.cerrarEditor
	ed.conservaEdicion = p.barra.conservaEdicion
	ed.AlEnlazar = func(d fyne.CanvasObject) { p.herramientaEnlace(ed, d) }
	// Imágenes y ficheros dentro del texto (adjuntos_cuerpo.go): se guardan como adjuntos
	// de la nota y se pintan con los que tenga AHORA.
	ed.AlAdjuntar = func(imagen bool) { p.adjuntarEnCuerpo(n.ID, ed, imagen) }
	ed.AlDibujar = func() { p.dibujarEnCuerpo(n.ID, ed) }
	ed.EsDibujo = func(src string) bool { _, _, ok := p.dibujoDe(src); return ok }
	ed.AlEditarDibujo = func(src string) { p.editarDibujo(n.ID, ed, src) }
	ed.AlPegarImagen = func() { p.pegarImagenEnCuerpo(n.ID, ed) }
	ed.Imagenes = imagenesDeAdjuntos(func() []Adjunto {
		actual, _ := p.nota(n.ID)
		return actual.Adjuntos
	})
	ed.NombreDeImagen = func(src string) string {
		a, _ := p.adjuntoDeEnlace(src)
		return a.Name
	}
	// «[[» busca como la herramienta, sin Drive; «@», la gente de la organización, salvo
	// en un cuaderno cifrado: el servicio no lee su texto y la mención no avisaría a nadie.
	ed.enlaces = p.nuevaBusquedaEnlaces(false)
	ed.enlaces.alLlegar = ed.refrescarMenu
	if !p.activo.Cifrado && p.Directorio != nil {
		ed.gente = func(listo func()) []api.Miembro { return p.agendaMenciones().Gente(p.Directorio, nil, listo) }
	}
	ed.hashtags = p.hashtagsDelEditor()
	if !p.activo.Cifrado && p.AppURL != nil {
		cuaderno := p.activo.ID
		ed.URLPropia = func(slug string) string { return p.urlDeNota(cuaderno, n.ID, slug) }
		ed.AlCopiarTitulo = func(slug string) {
			p.guardarEdicion(s) // el enlace lleva al título que está guardado
			p.copiarNota(ed.URLPropia(slug), "note.linkCopied")
		}
	}
	ed.EsPlantilla = func() bool {
		actual, _ := p.nota(n.ID)
		return marcada(actual.Datos, clavePlantilla)
	}
	ed.AlAvisar = p.avisoSuelto
	ed.ponerTamano(factorTexto(p.recuerdos.texto))
	ed.ponerObjetivo(objetivoPalabras(n.Datos))
	ed.AlObjetivo = func() { p.dialogoObjetivo(n.ID, ed) }
	ed.AlCrecer = p.recolocarLienzo
	ed.AlIrA, ed.AlConcentrarse = p.abrirIrA, p.alternarConcentracion
	ed.AlCopiar = p.copiarNota
	if p.AppURL != nil {
		ed.AlNotaNueva = func(html string, listo func(url, rotulo string)) { p.llevarANotaNueva(n.ID, html, listo) }
	}
	// En la hoja del árbol, «Ancho completo» en las herramientas: lo mismo que el «…»
	// (ancho_lectura.go), encendido mientras la hoja va a todo el panel.
	if p.lienzo.Llenar {
		ed.AnchoCompleto = func() bool {
			actual, _ := p.nota(n.ID)
			return !anchoLectura(actual.Datos)
		}
		ed.AlAncho = func() {
			p.lanzar(func() error {
				err := p.alternarAnchoLectura(n.ID)
				p.enHilo(ed.refrescarBarra)
				return err
			})
		}
	}
	ed.portal = p.portal
	if p.vida().work == nil && p.Asistir != nil {
		ed.ConAsistente(p.Asistir, string(p.loc))
	}
	ed.ponerCursorEn(p.lienzo.pulsado)
	p.edicion = s
	if receipt != nil {
		ctx, _ := p.contextoTrabajo()
		p.observarEdicionDurable(ctx, s, receipt)
	}
	p.lienzo.Seleccionada, p.lienzo.Editando, p.lienzo.Editor = n.ID, n.ID, ed
	p.Repintar()
	p.enfocar(ed.Zona())
}

// alEscribir programa el guardado: la pausa, o lo que quede del techo de 2 s contando
// desde el primer cambio sin guardar.
func (p *Pantalla) alEscribir(s *sesionEdicion, html string) {
	if !p.vigente() || p.edicion != s {
		s.editor.rechazarCambio(s.html)
		return
	}
	_, done, err := p.admitir()
	if err != nil {
		s.editor.rechazarCambio(s.html)
		return
	}
	defer done()
	previousID, previousDraft, previousError, previousReceipt, previousBlocked := s.borradorID, s.borrador, s.errorBorrador, s.durable, s.bloqueoBorrador
	if err := p.conservarEdicion(s, html); err != nil {
		if (errors.Is(err, notas.ErrLocalAdmission) || errors.Is(err, api.ErrDatosCifradosNotas)) && !s.bloqueoBorrador {
			s.borradorID, s.borrador, s.errorBorrador, s.durable = previousID, previousDraft, previousError, previousReceipt
			s.bloqueoBorrador = previousBlocked
			s.editor.rechazarCambio(s.html)
			p.fallo("note.saveFailed", err)
			return
		}
		p.fallo("note.saveFailed", err)
	}
	s.html = html
	p.apuntes++
	if s.reloj != nil {
		s.reloj.Stop()
	}
	if html == s.guardado {
		s.sucioDesde = time.Time{}
		return
	}
	ahora := time.Now()
	if s.sucioDesde.IsZero() {
		s.sucioDesde = ahora
	}
	var reloj *time.Timer
	reloj = time.AfterFunc(EsperaDeAutoguardado(s.sucioDesde, ahora), func() {
		p.enHilo(func() {
			if s.reloj == reloj { // si no, ya se ha mandado mientras llegaba aquí
				p.guardarEdicion(s)
			}
		})
	})
	s.reloj = reloj
}

// mandado apunta que `html` ya ha salido, y con él lo que iba a guardar el autoguardado: si se
// quedaba armado, lo mandaba otra vez cuando el primero fallaba, a mitad de cerrar la ventana.
func (s *sesionEdicion) mandado(html string) {
	s.guardado, s.sucioDesde = html, time.Time{}
	if s.reloj != nil {
		s.reloj.Stop()
		s.reloj = nil
	}
}

// guardarEdicion manda lo escrito si ha cambiado desde lo último que se mandó, con los
// enlaces a otras notas que haya en el texto.
func (p *Pantalla) guardarEdicion(s *sesionEdicion) {
	if work := p.vida().work; work != nil && work.EditorPending(s.borradorID) {
		s.esperaDurable = true
		return
	}
	if s.durable != nil {
		durable, err := s.durable.Status()
		s.errorBorrador = err
		if !durable {
			s.esperaDurable = true
			return
		}
	}
	s.esperaDurable = false
	if s.errorBorrador != nil || s.bloqueoBorrador {
		return
	}
	if s.html == s.guardado {
		return
	}
	html, antes := s.html, s.guardado
	pa := Parche{Contenido: &html}
	if s.compartida {
		if n, ok := p.compartida(s.nota); ok {
			pa.Enlaces = enlacesSincronizados(n.Note, s.editor.Documento(), p.AppURL)
		}
		s.mandado(html)
		p.guardarEnCurso(s, antes, p.prepararCompartida(s.nota, pa))
		return
	}
	if n, ok := p.nota(s.nota); ok && !p.activo.Cifrado {
		pa.Enlaces = enlacesSincronizados(n.Crudo, s.editor.Documento(), p.AppURL)
	}
	var d *borradorEdicion
	id, fusion := "", s.fusion
	if p.Almacen != nil && s.borradorID != "" {
		id, d = s.borradorID, s.borrador
	}
	// Se pinta YA, en este mismo gesto: si lo siguiente es cambiar de cuaderno o borrar la
	// nota, después ya no estaría aquí para pintarla y lo escrito se perdía sin decirlo.
	g, err := p.pintarCambio(s.nota, pa, d)
	if err != nil && (id == "" || !errors.Is(err, errNotaFuera)) {
		s.fallido.Store(true)
		if !p.migrando {
			p.decirPorQueNo(err)
		}
		if errors.Is(err, errNotaFuera) {
			p.fallo("note.saveFailed", err)
		}
		return // sigue sin guardar: lo reintentan la tecla siguiente y el cierre del editor
	}
	s.mandado(html)
	if id == "" {
		p.guardarEnCurso(s, antes, func() error {
			ctx, cancelar := p.ctx()
			defer cancelar()
			_, err := p.mandarPintado(ctx, g, true, fusion)
			return err
		})
		return
	}
	p.anunciarEnvio(id, g)
	p.guardarEnCurso(s, antes, func() error {
		ctx, cancelar := p.ctx()
		defer cancelar()
		return p.mandarBorrador(ctx, id, g, true, fusion)
	})
}

// guardarEnCurso lanza un guardado de la sesión, contado mientras no vuelve. Si falla, lo
// guardado vuelve a ser lo de `antes`: así lo reintentan la tecla siguiente y el cierre del
// editor, que si no lo darían por mandado.
func (p *Pantalla) guardarEnCurso(s *sesionEdicion, antes string, f func() error) {
	mandado := s.guardado
	s.enCurso.Add(1)
	if !p.iniciar(func() {
		defer s.enCurso.Done()
		err := f()
		if errors.Is(err, errDescartado) {
			err = nil
		}
		s.fallido.Store(err != nil)
		if err != nil && !errors.Is(err, errEnConflicto) {
			p.enHilo(func() {
				if s.guardado == mandado && p.conflicto == nil {
					s.guardado = antes
				}
			})
		}
	}) {
		s.enCurso.Done()
	}
}

// trasGuardar cierra el editor y hace `f`, fuera del hilo, cuando lo que se estaba escribiendo ya
// está guardado: lo que parte del texto de una nota no puede partir de uno viejo, ni dejar que un
// guardado de camino le pase por encima. Si no se ha podido guardar, no lo hace: ya se ha dicho.
func (p *Pantalla) trasGuardar(f func() error) {
	s := p.edicion
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	p.lanzar(func() error {
		if s == nil {
			return f()
		}
		if !p.esperarGuardado(s) {
			return errSinConfirmar
		}
		return f()
	})
}

// esperarGuardado espera a que lo mandado de una sesión vuelva, y dice si lo escrito ya está
// guardado. Fuera del hilo.
func (p *Pantalla) esperarGuardado(s *sesionEdicion) bool {
	if s.durable != nil {
		ctx, cancelar := p.ctx()
		defer cancelar()
		select {
		case <-s.durable.Done():
		case <-ctx.Done():
		}
		p.enHiloEsperar(func() { p.guardarEdicion(s) })
	}
	s.enCurso.Wait()
	guardada := false
	p.enHiloEsperar(func() { guardada = s.html == s.guardado && !s.fallido.Load() && p.conflicto == nil })
	return guardada
}

// cerrarEditor guarda lo pendiente y vuelve a la lectura.
func (p *Pantalla) cerrarEditor() {
	s := p.edicion
	if s == nil {
		return
	}
	if s.bloqueoBorrador {
		if s.errorBorrador != nil {
			// Retry while this presenter still owns the original session. A
			// failed admission has never granted permission to write elsewhere.
			_ = p.conservarEdicion(s, s.html)
			if s.errorBorrador != nil {
				p.fallo("note.saveFailed", s.errorBorrador)
				return
			}
		}
		if s.borrador == nil || s.borradorID == "" {
			p.fallo("note.saveFailed", offline.ErrEncryptedStore)
			return
		}
		if s.durable != nil {
			durable, err := s.durable.Status()
			if !durable || err != nil || s.durable.Revision != s.borrador.Revision {
				p.fallo("note.saveFailed", api.ErrDatosCifradosNotas)
				return
			}
		}
	}
	p.portal.poner(s.editor) // el menú y la burbuja se van con el editor
	if s.editor != nil && s.editor.zona != nil {
		s.editor.zona.pararSalidaMovil()
		s.editor.zona.dejarTeclado()
		s.editor.zona.pararParpadeo()
		if p.win != nil && p.win.Canvas().Focused() == s.editor.Zona() {
			ui.Enfocar(p.win.Canvas(), nil)
		}
	}
	if s.reloj != nil {
		s.reloj.Stop()
	}
	if b := s.editor.enlaces; b != nil {
		b.parar() // lo que busque el `[[` ya no tiene dónde pintarse
	}
	p.edicion = nil
	p.lienzo.Editando, p.lienzo.Editor, p.lienzo.Ancha = "", nil, false
	if l := p.comp.lienzo; l != nil {
		l.Editando, l.Editor, l.Ancha = "", nil, false
	}
	p.guardarEdicion(s)
	p.Repintar()
}

// PrepararRetirada keeps an unpreserved encrypted edit in the editor and retries
// its original-scope journal before the host closes the window or presenter.
// It must be called on the UI thread before invalidating the presenter session.
func (p *Pantalla) PrepararRetirada() bool {
	if p.edicion == nil || !p.edicion.bloqueoBorrador {
		return true
	}
	p.cerrarEditor()
	return p.edicion == nil
}

// recolocarLienzo vuelve a colocar el lienzo cuando la nota que se escribe o un
// desplegable cambia de alto: sin esto la tarjeta crece por encima de la siguiente.
// Cuando el alto total sigue por debajo de la ventana, `scroller.Refresh()` no cambia
// el tamaño del contenido y Fyne se salta `Layout`, así que también se fuerzan las
// columnas virtuales, el lienzo libre y la caja de contenido del desplazador.
func (p *Pantalla) recolocarLienzo() {
	if p.lienzo != nil {
		for _, cv := range p.lienzo.virtuales {
			if cv != nil && cv.c != nil {
				cv.c.Refresh()
			}
		}
		if p.lienzo.libre != nil {
			p.lienzo.libre.Refresh()
		}
	}
	if p.desplazador != nil && p.desplazador.Content != nil {
		if c, ok := p.desplazador.Content.(*fyne.Container); ok && c.Layout != nil {
			c.Layout.Layout(c.Objects, c.Size())
		}
		p.desplazador.Content.Refresh()
		p.desplazador.Refresh()
	}
}

// enlacesSincronizados son los `links[]` de la nota tras escribirla: los que apuntan a
// otras cosas de la suite se quedan, y los de nota salen del TEXTO —un enlace borrado del
// texto desaparece también del retroenlace—. Es `sincronizarEnlaces` de la web.
func enlacesSincronizados(n api.Note, d *Documento, appURL func(string) string) []api.NoteLink {
	out := []api.NoteLink{}
	for _, l := range n.Links {
		if l.TargetKind != "note" {
			out = append(out, l)
		}
	}
	vistos := map[string]bool{}
	for _, b := range d.leidos() {
		var href, rotulo string
		cerrar := func() {
			// Un índice de la propia nota no es algo que la apunte.
			if _, nota, _, ok := destinoInterno(href, appURL); ok && nota != n.ID && !vistos[nota] {
				vistos[nota] = true
				l := api.NoteLink{TargetKind: "note", TargetID: nota, Label: strings.TrimSpace(rotulo)}
				if esWeb(href) {
					l.URL = href // la de la edición local no es una web, y no se admite
				}
				out = append(out, l)
			}
			href, rotulo = "", ""
		}
		for _, t := range b.Tramos {
			if t.Enlace != href {
				cerrar()
				href = t.Enlace
			}
			rotulo += t.Texto
		}
		cerrar()
	}
	return out
}

// urlDeNota es el enlace a una nota, y a un título de dentro con `slug` (`urlDeNota` de la
// web). Los parámetros van en el orden de la web y no en el alfabético de `url.Values`:
// el enlace se GUARDA en el contenido, y dos clientes no deben escribirlo distinto.
func (p *Pantalla) urlDeNota(cuaderno, nota, slug string) string {
	if p.AppURL == nil {
		return ""
	}
	u := strings.TrimSuffix(p.AppURL("/"), "/") + "/?notebook=" + url.QueryEscape(cuaderno) + "&note=" + url.QueryEscape(nota)
	if slug != "" {
		u += "&h=" + url.QueryEscape(slug)
	}
	return u
}

// Medidas de la herramienta de enlaces (LinkTool.tsx).
const (
	AnchoHerramientaEnlace = 26 * tema.Rem // `w-[min(92vw,26rem)]`
	PXOpcionEnlace         = 2 * 0.25 * tema.Rem
	PYOpcionEnlace         = 1.5 * 0.25 * tema.Rem
)

// opcionEnlace es una de las que ofrece la herramienta (`Opcion` de LinkTool.tsx): lo que
// se enlaza, el nombre que se inserta si no había selección, la nota y el título que se
// leen, el cuaderno si es de otro, y de qué grupo es.
type opcionEnlace struct {
	url, rotulo  string
	nota, titulo string
	cuaderno     string
	tipo         tipoEnlace
}

type tipoEnlace int

const (
	enlaceURL tipoEnlace = iota
	enlaceLocal
	enlaceRemoto
	enlaceDrive
)

// Lo que LinkTool.tsx pide y enseña.
const (
	maxOpcionesEnlace = 8
	// esperaEnlace es el retardo de la búsqueda en otros cuadernos: escribir «informe»
	// son siete pulsaciones y siete viajes para resultados que nadie llegó a leer.
	esperaEnlace      = 250 * time.Millisecond
	minimoBusquedaEnl = 2
	limiteBusquedaEnl = 20
)

// titulo es un `<hN>` de un contenido: su texto y su slug único (`titulosDe`).
type titulo struct {
	nivel       int
	texto, slug string
}

var (
	// RE2 no tiene retrorreferencias: se casa cualquier cierre y se comprueba que sea
	// el del mismo nivel.
	reTitulo    = expresion.Perezosa(`(?is)<h([1-6])(?:\s[^>]*)?>(.*?)</h([1-6])>`)
	reEtiqueta  = expresion.Perezosa(`<[^>]*>`)
	reNoSlug    = expresion.Perezosa(`[^a-z0-9]+`)
	entidadesTx = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'", "&nbsp;", " ")
)

// titulosDe son los títulos de un HTML saneado, en orden y con slug único.
func titulosDe(html string) []titulo {
	var out []titulo
	vistos := map[string]int{}
	for _, m := range reTitulo.FindAllStringSubmatch(html, -1) {
		if m[1] != m[3] {
			continue
		}
		texto := strings.TrimSpace(entidadesTx.Replace(reEtiqueta.ReplaceAllString(m[2], "")))
		if texto == "" {
			continue
		}
		base := cmp.Or(slugDe(texto), "titulo")
		n := vistos[base]
		vistos[base] = n + 1
		slug := base
		if n > 0 {
			slug = base + "-" + strconv.Itoa(n+1)
		}
		out = append(out, titulo{nivel: int(m[1][0] - '0'), texto: texto, slug: slug})
	}
	return out
}

// slugDe es `slugDe` de la web, letra a letra: NFD, fuera las marcas del bloque
// U+0300–U+036F, minúsculas y guiones, hasta 80. No es un buscador: es el ancla `h=` de
// un título y tiene que salir IGUAL que en la web o los enlaces no llevan a su sitio.
func slugDe(texto string) string {
	s := strings.Map(func(r rune) rune {
		if r >= 0x300 && r <= 0x36f {
			return -1
		}
		return r
	}, norm.NFD.String(texto))
	s = strings.Trim(reNoSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
	return s[:min(len(s), 80)]
}

// opcionesEnlace son las de la herramienta para lo escrito, al instante y sin red: la URL
// si lo es y, si no, lo de este cuaderno (opcionesLocales).
func (p *Pantalla) opcionesEnlace(q string) []opcionEnlace {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	if esDireccion(q) {
		return []opcionEnlace{{url: q, rotulo: q, nota: q, tipo: enlaceURL}}
	}
	return p.opcionesLocales(q)
}

// esDireccion es lo que la herramienta enlaza tal cual: una URL web o un `mailto:`.
func esDireccion(q string) bool { return esWeb(q) || strings.HasPrefix(q, "mailto:") }

// opcionesLocales son las notas de este cuaderno y los títulos de dentro que contienen lo
// escrito, hasta ocho (`opcionesLocales` de LinkTool.tsx). Sin consulta —el `[[` recién
// escrito—, sus notas por su nombre, sin sus títulos.
func (p *Pantalla) opcionesLocales(q string) []opcionEnlace {
	nq := buscar.Plegar(strings.TrimSpace(q))
	var out []opcionEnlace
	for _, n := range p.notas {
		t := strings.TrimSpace(n.Titulo)
		nombre := cmp.Or(t, "…")
		if t != "" && buscar.Contiene(t, nq) {
			out = append(out, opcionEnlace{url: p.urlDeNota(p.activo.ID, n.ID, ""), rotulo: t, nota: nombre, tipo: enlaceLocal})
		}
		for _, h := range titulosDe(n.Contenido) {
			if nq != "" && buscar.Contiene(h.texto, nq) {
				out = append(out, opcionEnlace{
					url: p.urlDeNota(p.activo.ID, n.ID, h.slug), rotulo: h.texto,
					nota: nombre, titulo: h.texto, tipo: enlaceLocal,
				})
			}
		}
		if len(out) >= maxOpcionesEnlace {
			break
		}
	}
	return out[:min(len(out), maxOpcionesEnlace)]
}

// busquedaEnlaces es LA búsqueda de enlaces (`useOpcionesDeEnlace` de LinkTool.tsx): lo de
// este cuaderno al instante y, desde dos letras, lo de los demás —y, con `drive`, los
// ficheros de Sytue Drive— tras su retardo. La usan la herramienta de enlaces y el `[[`
// del editor: dos búsquedas de lo mismo acabarían encontrando cosas distintas. Solo se
// toca desde el hilo de la interfaz.
type busquedaEnlaces struct {
	p     *Pantalla
	drive bool
	// alLlegar avisa, en el hilo de la interfaz, de que ha llegado lo de fuera.
	alLlegar func()
	// q es la consulta y hay, si se está buscando (el `null` de la web es no).
	q                 string
	hay               bool
	remotas, archivos []opcionEnlace
	buscando          bool
	reloj             *time.Timer
	// vuelta descarta lo que vuelva de una consulta que ya no es la de ahora.
	vuelta int
}

func (p *Pantalla) nuevaBusquedaEnlaces(drive bool) *busquedaEnlaces {
	return &busquedaEnlaces{p: p, drive: drive}
}

// buscar pone la consulta; `hay` false deja de buscar y para lo que hubiera en vuelo. La
// misma consulta otra vez no vuelve a buscar.
func (b *busquedaEnlaces) buscar(q string, hay bool) {
	q = strings.TrimSpace(q)
	if hay == b.hay && q == b.q {
		return
	}
	b.q, b.hay = q, hay
	b.remotas, b.archivos, b.buscando = nil, nil, false
	if b.reloj != nil {
		b.reloj.Stop()
	}
	b.vuelta++
	p := b.p
	if !hay || len([]rune(q)) < minimoBusquedaEnl || !p.hayRed() || p.svc == nil && (!b.drive || p.Suite == nil) {
		return
	}
	b.buscando = true
	mia, drive := b.vuelta, b.drive
	b.reloj = time.AfterFunc(esperaEnlace, func() {
		r, d := p.buscarFuera(q, drive)
		p.enHilo(func() {
			if mia != b.vuelta {
				return
			}
			b.buscando, b.remotas, b.archivos = false, r, d
			llamar0(b.alLlegar)
		})
	})
}

// parar deja de buscar.
func (b *busquedaEnlaces) parar() { b.buscar("", false) }

// opciones son las de ahora: lo de este cuaderno, que se lee cada vez porque las notas
// cambian, y lo que haya llegado de fuera.
func (b *busquedaEnlaces) opciones() []opcionEnlace {
	if !b.hay {
		return nil
	}
	return slices.Concat(b.p.opcionesLocales(b.q), b.remotas, b.archivos)
}

// opcionesRemotas son las de los demás cuadernos, de la búsqueda del servicio: la nota y
// sus títulos que casen.
func (p *Pantalla) opcionesRemotas(q string, hits []api.NoteHit) []opcionEnlace {
	nq := buscar.Plegar(q)
	var out []opcionEnlace
	for _, h := range hits {
		if h.NotebookID == p.activo.ID {
			continue // lo local ya está arriba
		}
		nombre := cmp.Or(h.Title, h.Notebook)
		out = append(out, opcionEnlace{
			url: p.urlDeNota(h.NotebookID, h.ID, ""), rotulo: nombre, nota: nombre, cuaderno: h.Notebook, tipo: enlaceRemoto,
		})
		for _, t := range h.Headings {
			if buscar.Contiene(t, nq) {
				out = append(out, opcionEnlace{
					url: p.urlDeNota(h.NotebookID, h.ID, slugDe(t)), rotulo: t,
					nota: nombre, titulo: t, cuaderno: h.Notebook, tipo: enlaceRemoto,
				})
			}
		}
		if len(out) >= maxOpcionesEnlace {
			break
		}
	}
	return out[:min(len(out), maxOpcionesEnlace)]
}

// filasEnlace pinta la lista: cada grupo rotulado por su primer elemento (`sytue-meta px-2
// pt-1`), cada opción `rounded-md px-2 py-1.5 text-base` con su glifo de 14, la activa en
// `bg-primary/10`; «ninguna coincide» si no hay nada, y «buscando…» mientras la red.
func (p *Pantalla) filasEnlace(opciones []opcionEnlace, activa int, buscando bool, elegir func(opcionEnlace), v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	filas := make([]fyne.CanvasObject, 0, len(opciones)+3)
	meta := func(s string) fyne.CanvasObject {
		return container.New(ui.Margen{Izq: PXOpcionEnlace, Der: PXOpcionEnlace, Arr: 1 * 0.25 * tema.Rem},
			lineaTok(s, tema.TextoXS, ui.Normal, "text-subtle", v))
	}
	// Cada grupo se rotula por su primer elemento: cuando el tipo cambia respecto al de
	// la fila anterior. -1 es «ninguna todavía».
	previo := tipoEnlace(-1)
	for i, o := range opciones {
		if i == 0 && o.tipo == enlaceLocal {
			filas = append(filas, meta(t("editor.linkThisNotebook", nil)))
		}
		if o.tipo == enlaceRemoto && previo != enlaceRemoto {
			filas = append(filas, meta(t("editor.linkOtherNotebooks", nil)))
		}
		if o.tipo == enlaceDrive && previo != enlaceDrive {
			filas = append(filas, meta(MarcaDrive))
		}
		previo = o.tipo
		glifo := NotaD
		if o.tipo == enlaceDrive {
			glifo = FicheroD
		}
		var texto fyne.CanvasObject
		switch {
		case o.tipo == enlaceURL:
			glifo = EnlaceD
			texto = lineaTok(t("editor.linkToUrl", i18n.Vars{"url": o.url}), tema.TextoBase, ui.Normal, "text", v)
		case o.titulo != "":
			glifo = TituloD
			d := &dosTonos{
				a: o.nota, b: " › " + o.titulo,
				ta: ui.Texto(o.nota, tema.TextoBase, ui.Normal, tema.Color("text", v)),
				tb: ui.Texto(" › "+o.titulo, tema.TextoBase, ui.Normal, tema.Color("text-muted", v)),
			}
			texto = container.New(d, d.ta, d.tb)
		default:
			texto = lineaTok(o.nota, tema.TextoBase, ui.Normal, "text", v)
		}
		piezas := []fyne.CanvasObject{Glifo(glifo, GlifoLista, "text-subtle", v), texto}
		if o.cuaderno != "" {
			piezas = append(piezas, lineaTok(o.cuaderno, tema.TextoXS, ui.Normal, "text-subtle", v))
		}
		op := NuevaOpcion(cmp.Or(o.titulo, o.nota), container.New(&filaElastica{hueco: HuecoFilaDialogo, elastico: 1}, piezas...),
			func() { elegir(o) })
		op.PX, op.PY, op.Superficie = PXOpcionEnlace, PYOpcionEnlace, "surface-raised"
		if i == activa {
			op.Activa, op.FondoActivo = true, velo(tema.Color("primary", v), 0.1)
		}
		filas = append(filas, op)
	}
	fila := func(o ...fyne.CanvasObject) fyne.CanvasObject {
		return container.New(ui.Margen{Izq: PXOpcionEnlace, Der: PXOpcionEnlace, Arr: 2 * 0.25 * tema.Rem, Abj: 2 * 0.25 * tema.Rem},
			container.New(ui.Fila{Hueco: HuecoFilaDialogo}, o...))
	}
	if len(opciones) == 0 && !buscando {
		filas = append(filas, fila(lineaTok(t("editor.linkNoResults", nil), tema.TextoBase, ui.Normal, "text-muted", v)))
	}
	if buscando {
		filas = append(filas, fila(ui.NuevaRueda(GlifoAccion, "text-subtle", v),
			lineaTok(t("editor.linkSearching", nil), tema.TextoXS, ui.Normal, "text-subtle", v)))
	}
	return container.New(ui.Columna{}, filas...)
}

// dosTonos es `<span class="truncate">nota<span class="text-text-muted"> › título</span>`:
// dos textos seguidos recortados juntos, con la elipsis al final del conjunto.
type dosTonos struct {
	a, b   string
	ta, tb *canvas.Text
}

func (d *dosTonos) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(ui.Medir(d.a+d.b, tema.TextoBase, ui.Normal).Width, tema.TextoBase.Linea)
}

func (d *dosTonos) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	a, b := d.ta, d.tb
	y := (t.Height - tema.TextoBase.Linea) / 2
	wa := ui.Truncar(a, d.a, tema.TextoBase, ui.Normal, t.Width)
	ui.ColocarTexto(a, tema.TextoBase, 0, y)
	ui.Truncar(b, d.b, tema.TextoBase, ui.Normal, t.Width-wa)
	if a.Text != d.a {
		b.Text = "" // la nota ya no cabe entera: el título no se ve
	}
	ui.ColocarTexto(b, tema.TextoBase, wa, y)
}

// recolocarEmergente vuelve a medir el panel cuando su lista cambia de alto: la capa lo
// mide al abrirse, y sin esto las opciones que llegan al escribir quedaban cortadas.
func recolocarEmergente(em *ui.Emergente) {
	if em != nil {
		em.Recolocar()
	}
}

// herramientaEnlace es LinkTool.tsx: UNA caja para todo. Se pega una URL y se enlaza; se
// escribe el nombre de una nota —o de un título de dentro— y salen primero las de este
// cuaderno, al instante, después las de los demás, de la búsqueda, y al final los
// ficheros de Sytue Drive que casen (suite.go). Flechas para elegir e Intro para enlazar.
func (p *Pantalla) herramientaEnlace(ed *EditorNota, disparador fyne.CanvasObject) {
	v := p.variante()
	var em *ui.Emergente
	campo := ui.NuevaEntrada(p.tr.T("editor.linkPlaceholder", nil))
	campo.Ancho = min(AnchoHerramientaEnlace, p.anchoVentana()*0.92) - 2*PXOpcionEnlace
	lista := container.NewStack()
	cuerpo := container.New(ui.Columna{Hueco: 2 * 0.25 * tema.Rem}, campo, lista)
	busqueda := p.nuevaBusquedaEnlaces(true)
	var (
		q      string
		activa int
	)
	// Una URL es UNA opción, la de enlazarla; si no, lo que encuentre la búsqueda.
	opciones := func() []opcionEnlace {
		if esDireccion(strings.TrimSpace(q)) {
			return p.opcionesEnlace(q)
		}
		return busqueda.opciones()
	}
	cerrar := func() {
		busqueda.parar() // lo que esté en vuelo ya no se pinta
		if em != nil {
			em.Cerrar()
		}
		ed.reenfocar()
	}
	elegir := func(o opcionEnlace) {
		cerrar()
		ed.aplicarEnlace(o.url, o.rotulo)
	}
	pintar := func() {
		lista.Objects = nil
		if strings.TrimSpace(q) != "" {
			lista.Objects = []fyne.CanvasObject{p.filasEnlace(opciones(), activa, busqueda.buscando, elegir, v)}
		}
		lista.Refresh()
		recolocarEmergente(em)
	}
	busqueda.alLlegar = pintar
	campo.AlCambiar(func(s string) {
		q, activa = s, 0
		consulta := strings.TrimSpace(s)
		busqueda.buscar(consulta, consulta != "" && !esDireccion(consulta))
		pintar()
	})
	campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		switch k.Name {
		case fyne.KeyDown:
			activa = max(min(activa+1, len(opciones())-1), 0)
			pintar()
			return true
		case fyne.KeyUp:
			activa = max(activa-1, 0)
			pintar()
			return true
		case fyne.KeyReturn, fyne.KeyEnter:
			if o := opciones(); activa < len(o) {
				elegir(o[activa])
			}
			return true
		case fyne.KeyEscape:
			cerrar()
			return true
		default:
		}
		return false
	}
	pintar()
	// El `<Popover>` de RichText.tsx con el LinkTool dentro: `p-4` del panel y el `p-2` de
	// su `grid`.
	p2 := tema.Espacio(2)
	em = ui.MostrarPopover(disparador, container.New(ui.Margen{Izq: p2, Arr: p2, Der: p2, Abj: p2}, cuerpo))
	if c := fyne.CurrentApp().Driver().CanvasForObject(disparador); c != nil {
		c.Focus(campo)
	}
}
