// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// # Crear y editar texto (`TextoDialog.tsx`)
//
// Texto sin formato y Markdown, sin salir de Drive. Guardar es una versión NUEVA de la que
// se abrió: si alguien la cambió mientras tanto se dice y no se pisa, y lo escrito se puede
// guardar como copia. Un fallo deja lo escrito donde está.

// EsEditable dice si un fichero se edita aquí. Un CSV o un JSON se ven, no se editan; y lo
// de una nube no, que allí no se puede saber si lo cambió otro.
func (p *Pantalla) EsEditable(el Elemento) bool {
	switch colaNombre(el.Nombre) {
	case "txt", "md", "markdown":
		return !el.Carpeta && el.ID != "" && !p.esRemoto(el)
	}
	return false
}

// errConflictoTexto: el fichero ya no es el que se abrió.
var errConflictoTexto = errors.New("drive: el fichero cambió mientras se editaba")

// dialogoTexto es el editor abierto.
type dialogoTexto struct {
	p *Pantalla
	d *ui.Dialogo
	// original es el fichero como estaba al abrirlo; sin id, es uno nuevo en `carpeta`.
	original api.File
	carpeta  string
	forma    FormaTexto
	guardado string

	nombre *ui.Entrada
	area   *ui.AreaTexto
	cuerpo *fyne.Container

	// Fases: abriendo, fallo al abrir o, sin ninguna, escribiendo. problema es la clave de
	// lo que hay que corregir en el nombre.
	abriendo, fallo, guardando, conflicto bool
	problema                              string
}

// pedirTexto abre el editor: de un fichero o, con uno sin id, de uno nuevo en la carpeta
// abierta que empieza con `inicial`. Se llama en la rutina de la interfaz.
func (p *Pantalla) pedirTexto(el Elemento, inicial string) *dialogoTexto {
	if p.win == nil || p.svc == nil || p.explor.SinRed() {
		return nil
	}
	dt := &dialogoTexto{p: p, original: api.File{ID: el.ID, Name: el.Nombre}, carpeta: p.carpetaActual(), cuerpo: container.NewStack()}
	dt.nombre = ui.NuevaEntrada("")
	dt.nombre.PonerTexto(p.tr.T("text.defaultName", nil))
	dt.nombre.AlCambiar(func(string) {
		if dt.problema != "" {
			dt.problema = ""
			dt.pintar()
		}
	})
	dt.area = ui.NuevaAreaTexto("")
	dt.area.Rotulo = p.tr.T("text.content", nil)
	// `h-[50dvh]`.
	dt.area.Filas = max(int(p.win.Canvas().Size().Height*0.5/tema.TextoBase.Linea), 6)
	dt.area.PonerTexto(inicial)
	dt.area.AlCambiar(func(string) { dt.pie() })
	guardarConTecla := func(s fyne.Shortcut) bool {
		c, ok := s.(*desktop.CustomShortcut)
		if !ok || c.KeyName != fyne.KeyS || c.Modifier != fyne.KeyModifierShortcutDefault {
			return false
		}
		dt.guardar(false)
		return true
	}
	dt.area.AlAtajo, dt.nombre.AlAtajo = guardarConTecla, guardarConTecla
	titulo := p.tr.T("text.new", nil)
	if el.ID != "" {
		titulo = el.Nombre
	}
	dt.d = ui.NuevoDialogo(titulo, dt.cuerpo).Con(ui.DialogoLG, nil)
	dt.d.RotuloCerrar = p.tr.T("ui.close", nil)
	// El aspa, Escape y un toque fuera preguntan si hay algo sin guardar.
	dt.d.AlCerrar = dt.cerrar
	if el.ID != "" {
		dt.abrir()
	} else {
		dt.pintar()
	}
	if el.ID == "" {
		dt.d.Foco = dt.area
	}
	dt.d.Mostrar(p.win.Canvas())
	return dt
}

func (dt *dialogoTexto) t(k string) string { return dt.p.tr.T(k, nil) }

func (dt *dialogoTexto) sucio() bool {
	return !dt.abriendo && !dt.fallo && dt.area.Texto() != dt.guardado
}

// abrir trae el fichero, y con qué versión se compara al guardar.
func (dt *dialogoTexto) abrir() {
	dt.abriendo, dt.fallo = true, false
	dt.pintar()
	p, id := dt.p, dt.original.ID
	p.enSegundoPlano(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		f, texto, forma, err := p.bajarTexto(ctx, id)
		enHilo(func() {
			dt.abriendo, dt.fallo = false, err != nil
			if err == nil {
				dt.original, dt.forma, dt.guardado = f, forma, texto
				dt.area.PonerTexto(texto)
			}
			dt.pintar()
			if err == nil && dt.d.Abierto() {
				p.win.Canvas().Focus(dt.area)
			}
		})
	})
}

// bajarTexto lee un fichero de texto y dice cuál es: los datos se piden antes y después del
// contenido, que si no uno cambiado justo entonces se guardaría encima del cambio.
func (p *Pantalla) bajarTexto(ctx context.Context, id string) (api.File, string, FormaTexto, error) {
	antes, err := p.svc.File(ctx, id)
	if err != nil {
		return api.File{}, "", FormaTexto{}, err
	}
	r, err := p.svc.Download(ctx, id)
	if err != nil {
		return api.File{}, "", FormaTexto{}, err
	}
	datos, err := io.ReadAll(io.LimitReader(r, TopeVistaTexto+1))
	_ = r.Close()
	if err != nil {
		return api.File{}, "", FormaTexto{}, err
	}
	despues, err := p.svc.File(ctx, id)
	if err != nil {
		return api.File{}, "", FormaTexto{}, err
	}
	if len(datos) > TopeVistaTexto || otroContenido(antes, despues) {
		return api.File{}, "", FormaTexto{}, errConflictoTexto
	}
	texto, forma, err := LeerTexto(datos)
	return despues, texto, forma, err
}

// otroContenido dice si `b` ya no es lo que era `a`. El nombre o la carpeta no cuentan:
// que alguien lo mueva no estorba para guardar.
func otroContenido(a, b api.File) bool {
	return b.DeletedAt != nil || a.Version != b.Version || a.SizeBytes != b.SizeBytes ||
		(a.Checksum != "" && b.Checksum != "" && !strings.EqualFold(a.Checksum, b.Checksum))
}

// guardarTexto lo guarda como versión nueva de `original`, o devuelve errConflictoTexto si
// ya no es ese. Corre fuera de la interfaz.
func (p *Pantalla) guardarTexto(ctx context.Context, original api.File, contenido string) (api.File, error) {
	ahora, err := p.svc.File(ctx, original.ID)
	if err != nil {
		return api.File{}, err
	}
	if otroContenido(original, ahora) {
		return api.File{}, errConflictoTexto
	}
	tipo, tam := ahora.ContentType, int64(len(contenido))
	if tipo == "" {
		tipo = TipoDe(ahora.Name)
	}
	f, err := p.svc.ReplaceFile(ctx, ahora, tipo, strings.NewReader(contenido), tam)
	if err == nil {
		return f, nil
	}
	// Que el diario no lo publique más tarde por su cuenta. Y si llegó a guardarse, lo está.
	limpiar, fin := context.WithTimeout(context.WithoutCancel(ctx), p.Plazo)
	defer fin()
	subida, _ := p.svc.DiscardUpload(limpiar, ahora.FolderID, ahora.Name, tipo, tam, &ahora)
	despues, errFile := p.svc.File(limpiar, original.ID)
	switch {
	case subida && errFile == nil:
		return despues, nil
	case codigo(err) == http.StatusConflict, errFile == nil && otroContenido(ahora, despues):
		return api.File{}, errConflictoTexto
	}
	return api.File{}, err
}

// crearTexto lo guarda como fichero nuevo. Con el nombre cogido da la clave del problema,
// salvo como copia, que se queda con el primero libre. Corre fuera de la interfaz.
func (p *Pantalla) crearTexto(ctx context.Context, carpeta, nombre, contenido string, copia bool) (f api.File, problema string, err error) {
	if carpeta, err = p.idCarpeta(ctx, carpeta); err != nil {
		return f, "", err
	}
	hay, err := p.hijosDe(ctx, carpeta)
	if err != nil {
		return f, "", err
	}
	cogidos := nombresDe(hay)
	if cogidos[nombre] && !copia {
		return f, "files.renameMany.taken", nil
	}
	nombre = nombreLibre(nombre, cogidos)
	tipo, tam := "text/plain", int64(len(contenido))
	if ext := colaNombre(nombre); ext == "md" || ext == "markdown" {
		tipo = "text/markdown"
	}
	f, err = p.svc.Upload(ctx, carpeta, nombre, tipo, strings.NewReader(contenido), tam)
	if err != nil {
		limpiar, fin := context.WithTimeout(context.WithoutCancel(ctx), p.Plazo)
		defer fin()
		_, _ = p.svc.DiscardUpload(limpiar, carpeta, nombre, tipo, tam, nil)
	}
	return f, "", err
}

// destino es cómo se llama y dónde va: lo escrito si es nuevo, con «.txt» si no trae
// extensión. false: ese nombre no vale.
func (dt *dialogoTexto) destino() (nombre, carpeta string, vale bool) {
	if dt.original.ID != "" {
		return dt.original.Name, dt.original.FolderID, true
	}
	nombre = strings.TrimSpace(dt.nombre.Texto())
	if _, ext := partirNombre(nombre, false); nombre != "" && ext == "" {
		nombre += ".txt"
	}
	return nombre, dt.carpeta, nombre != "" && storage.ValidDriveName(nombre)
}

// guardar guarda lo escrito; con `copia`, en un fichero nuevo al lado del que cambió.
func (dt *dialogoTexto) guardar(copia bool) {
	p := dt.p
	nuevo := dt.original.ID == "" || copia
	if dt.abriendo || dt.fallo || dt.guardando || (!nuevo && !dt.sucio()) {
		return
	}
	nombre, carpeta, vale := dt.destino()
	if !vale {
		dt.problema = "files.renameMany.invalid"
		dt.pintar()
		return
	}
	texto, original := dt.area.Texto(), dt.original
	contenido := CerrarTexto(texto, dt.forma)
	if len(contenido) > TopeVistaTexto {
		// Más grande no se podría volver a abrir para editarlo.
		p.avisar(ui.AvisoPeligro, p.tr.T("text.failed", nil), "")
		return
	}
	dt.guardando, dt.problema = true, ""
	dt.area.SoloLectura(true)
	dt.pie()
	p.enSegundoPlano(func() {
		ctx, cancelar := context.WithTimeout(p.vida(), 2*p.Plazo)
		defer cancelar()
		var f api.File
		var problema string
		var err error
		if nuevo {
			f, problema, err = p.crearTexto(ctx, carpeta, nombre, contenido, copia)
		} else {
			f, err = p.guardarTexto(ctx, original, contenido)
		}
		enHilo(func() {
			dt.guardando = false
			dt.area.SoloLectura(false)
			dt.problema, dt.conflicto = problema, errors.Is(err, errConflictoTexto)
			if err == nil && problema == "" {
				if f.Name == "" {
					f.Name = nombre
				}
				dt.original, dt.guardado = f, texto
				dt.d.Titulo = f.Name
			}
			dt.pintar()
		})
		switch {
		case err != nil && !errors.Is(err, errConflictoTexto):
			p.avisar(ui.AvisoPeligro, p.tr.T("text.failed", nil), motivo(err))
		case err == nil && problema == "":
			p.avisar(ui.AvisoExito, p.tr.T("text.saved", i18n.Vars{"name": f.Name}), "")
			p.recargarVista()
		}
	})
}

// cerrar cierra; con algo sin guardar, pregunta antes.
func (dt *dialogoTexto) cerrar() {
	if dt.guardando {
		return
	}
	if !dt.sucio() {
		dt.d.Cerrar()
		return
	}
	p := dt.p
	var d *ui.Dialogo
	d = ui.Confirmacion(dt.t("text.discardTitle"), dt.t("text.keep"), dt.t("text.discard"), true,
		parrafo(p.variante(), dt.t("text.discardBody")),
		func() { d.Cerrar() },
		func() { d.Cerrar(); dt.d.Cerrar() })
	d.RotuloCerrar = dt.t("ui.close")
	d.Mostrar(p.win.Canvas())
}

// pie pone los botones de ahora: «Guardar», o «Guardar como copia» si lo cambió otro.
func (dt *dialogoTexto) pie() {
	if dt.d == nil {
		return
	}
	cerrar := ui.NuevoBoton(dt.t("details.close"), dt.cerrar).Con(ui.Fantasma, ui.TallaMD)
	cerrar.Inerte = dt.guardando
	si := ui.NuevoBoton(dt.t("text.save"), func() { dt.guardar(false) })
	si.Inerte = dt.abriendo || dt.fallo || (dt.original.ID != "" && !dt.sucio())
	if dt.conflicto {
		si = ui.NuevoBoton(dt.t("text.saveCopy"), func() { dt.guardar(true) })
	}
	si = si.Con(ui.Primario, ui.TallaMD)
	si.Cargando = dt.guardando
	dt.d.CambiarPie(container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cerrar, si))
}

func (dt *dialogoTexto) pintar() {
	v := dt.p.variante()
	var dentro fyne.CanvasObject
	switch {
	case dt.abriendo:
		r := ui.NuevaRueda(20, "text", v)
		r.Rotulo = dt.t("preview.loading")
		dentro = container.New(ui.AltoFijo(AltoCargaVersiones), container.NewCenter(r))
	case dt.fallo:
		x := ui.NuevoVacioError(dt.t("text.openFailed"), "")
		x.Accion = ui.NuevoBoton(dt.t("files.retry"), dt.abrir).Con(ui.Secundario, ui.TallaSM)
		dentro = x
	default:
		var filas []fyne.CanvasObject
		if dt.original.ID == "" {
			fallo := ""
			if dt.problema != "" {
				fallo = dt.t(dt.problema)
			}
			filas = append(filas, ui.GrupoCampo(dt.t("text.name"), false, dt.nombre, "", fallo))
		}
		if dt.conflicto {
			filas = append(filas, ui.NuevoParrafo(dt.t("text.conflict"), tema.TextoSM, ui.Normal, "danger-text", v).
				A(AnchoCuerpoDialogo(ui.DialogoLG, dt.p.explor.Ventana)))
		}
		dentro = container.New(ui.Columna{Hueco: tema.Espacio(3)}, append(filas, dt.area)...)
	}
	dt.cuerpo.Objects = []fyne.CanvasObject{dentro}
	dt.cuerpo.Refresh()
	dt.pie()
	if dt.d != nil {
		dt.d.Refresh()
		dt.d.Recolocar()
	}
}

// pegarComoTexto es «Pegar texto como archivo»: abre el editor con lo copiado, sin guardar
// nada todavía. El portapapeles de Fyne solo da texto, así que una captura no se pega aquí.
func (p *Pantalla) pegarComoTexto() {
	texto := fyne.CurrentApp().Clipboard().Content()
	if strings.TrimSpace(texto) == "" {
		p.avisar(ui.AvisoInfo, p.tr.T("files.paste.empty", nil), "")
		return
	}
	p.pedirTexto(Elemento{}, strings.ReplaceAll(texto, "\r\n", "\n"))
}

// elementosTexto son las dos filas de texto del menú de «Nuevo».
func (p *Pantalla) elementosTexto() []fyne.CanvasObject {
	return []fyne.CanvasObject{
		ui.NuevoElementoMenu(p.tr.T("text.new", nil), iconos.DriveFichero, func() { p.pedirTexto(Elemento{}, "") }),
		ui.NuevoElementoMenu(p.tr.T("files.paste.text", nil), iconos.Clip, p.pegarComoTexto),
	}
}
