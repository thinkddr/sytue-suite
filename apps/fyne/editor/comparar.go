// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Comparador es lo que «Comparar documentos» necesita del producto. El documento abierto se compara
// con una versión suya, con otro documento o con un fichero, y lo que sale es él mismo con las
// diferencias como cambios pendientes: se aceptan o se rechazan en el panel «Revisión». Su gemelo
// es `CompararDialog.tsx`.
type Comparador struct {
	Servicio
	ID string
	// Importar convierte un fichero sin crear un documento (`sesion.Suite.Importar`); nil, no se
	// ofrece comparar con uno. Elegir es el selector del sistema; nil, [ElegirDelSistema].
	Importar func(ctx context.Context, ap api.Apertura) (api.Importado, error)
	Elegir   func(listo func(rutas []string))
	// Ahora es el documento como está en pantalla y quién compara; se pide en el hilo de la interfaz.
	Ahora func() (html, autor string)
	// Poner deja el documento comparado en pantalla, en un paso de deshacer; false si no se puede.
	Poner func(html string) bool
}

// Con qué se compara, en el orden del segmentado.
const (
	conVersion = iota
	conDocumento
	conFichero
)

// PausaBuscarDocumento es la espera de la búsqueda de documentos tras la última tecla.
const PausaBuscarDocumento = 200 * time.Millisecond

// dialogoComparar es el cuadro abierto.
type dialogoComparar struct {
	c *Contexto
	p *Comparador

	d                *ui.Dialogo
	columna          *fyne.Container
	comparar         *ui.Boton
	con              *ui.Segmentado
	version, otro    *ui.Selector
	busca            *ui.Entrada
	elegir           *ui.Boton
	es               *ui.Selector
	formato          *ui.Conmutador
	versiones        []api.DocVersion
	documentos       []api.Document
	ruta             string // el fichero elegido
	tanda            int
	tocadoEs, tocado bool // si se han cambiado a mano, el valor por defecto de cada caso no los pisa
}

// AbrirComparar abre el cuadro colgado de la ventana de `desde`.
func (c *Contexto) AbrirComparar(desde fyne.CanvasObject) {
	if lienzo := fyne.CurrentApp().Driver().CanvasForObject(desde); lienzo != nil && c.Comparar != nil {
		c.abrirComparar(lienzo)
	}
}

func (c *Contexto) abrirComparar(lienzo fyne.Canvas) *dialogoComparar {
	x := &dialogoComparar{c: c, p: c.Comparar}
	x.montar()
	cancelar := ui.NuevoBoton(c.Traducir("action.cancel"), func() { x.d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	x.comparar = ui.NuevoBoton(c.Traducir("compare.run"), x.hacer)
	x.d = ui.NuevoDialogo(c.Traducir("compare.title"), x.columna).
		Con(ui.DialogoMD, container.New(ui.PieAcciones{Hueco: tema.Espacio(2)}, cancelar, x.comparar))
	x.d.RotuloCerrar = c.Traducir("ui.close")
	x.pintar()
	x.d.Mostrar(lienzo)
	if c.Versiones != nil {
		c.Versiones(func(vs []api.DocVersion) { x.versiones = vs; x.pintar() })
	}
	return x
}

func (x *dialogoComparar) montar() {
	tr := func(k string) string { return x.c.Traducir(k) }
	opciones := []string{tr("compare.version"), tr("compare.document")}
	if x.p.Importar != nil {
		opciones = append(opciones, tr("compare.file"))
	}
	x.con = ui.NuevoSegmentado(tr("compare.with"), opciones, func(i int) {
		x.con.Elegida = i
		x.porDefecto()
		x.pintar()
		if i == conDocumento && x.documentos == nil {
			x.pedirDocumentos()
		}
	})
	x.con.Rejilla = len(opciones) // a partes iguales: en un idioma largo cada una trunca la suya
	x.version = ui.NuevoSelector(nil, func(int) {})
	x.version.Rotulo = tr("compare.version")
	x.otro = ui.NuevoSelector(nil, func(int) {})
	x.otro.Rotulo = tr("compare.document")
	x.busca = ui.NuevaEntrada(tr("compare.search"))
	x.busca.Rotulo = tr("compare.search")
	x.busca.AlCambiar(func(string) { x.programarBusca() })
	x.elegir = ui.NuevoBoton(tr("compare.file")+"…", x.elegirFichero).Con(ui.Secundario, ui.TallaMD)
	x.es = ui.NuevoSelector([]string{tr("compare.revised"), tr("compare.original")}, func(int) { x.tocadoEs = true })
	x.es.Rotulo = tr("compare.thisIs")
	x.formato = ui.NuevoConmutador(tr("compare.formatting"), func(bool) { x.tocado = true })
	x.columna = container.New(ui.Columna{Hueco: tema.Espacio(4)})
	x.porDefecto()
}

// porDefecto pone lo que suele querer decir cada caso si no se ha tocado: una versión es de antes y
// otro documento trae los cambios; de un fichero no se mira el formato, que al ir y volver siempre
// cambia algo.
func (x *dialogoComparar) porDefecto() {
	if !x.tocadoEs {
		x.es.Elegida = map[bool]int{true: 0, false: 1}[x.con.Elegida == conVersion]
		x.es.Refresh()
	}
	if !x.tocado {
		x.formato.Encendido = x.con.Elegida != conFichero
		x.formato.Refresh()
	}
}

// pintar rehace el cuadro con lo que haya elegido.
func (x *dialogoComparar) pintar() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	filas := []fyne.CanvasObject{
		ui.NuevoParrafo(x.c.Traducir("compare.hint"), tema.TextoSM, ui.Normal, "text-muted", v),
		ui.GrupoCampo(x.c.Traducir("compare.with"), false, x.con, "", ""),
	}
	listo := false
	switch x.con.Elegida {
	case conVersion:
		if listo = len(x.versiones) > 0; !listo {
			filas = append(filas, ui.NuevoParrafo(x.c.Traducir("versions.empty"), tema.TextoSM, ui.Normal, "text-muted", v))
			break
		}
		x.version.Opciones = x.nombresDeVersiones()
		filas = append(filas, x.version)
	case conDocumento:
		x.otro.Opciones = nil
		for _, d := range x.documentos {
			x.otro.Opciones = append(x.otro.Opciones, d.Title)
		}
		listo = len(x.documentos) > 0
		x.otro.Inerte(!listo)
		filas = append(filas, container.New(ui.Columna{Hueco: tema.Espacio(2)}, x.busca, x.otro))
	case conFichero:
		listo = x.ruta != ""
		fila := container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, container.New(ui.Fila{}, x.elegir))
		if listo {
			fila.Add(ui.NuevoParrafo(filepath.Base(x.ruta), tema.TextoSM, ui.Normal, "text", v))
		}
		filas = append(filas, fila)
	}
	filas = append(filas, ui.GrupoCampo(x.c.Traducir("compare.thisIs"), false, x.es, "", ""), x.formato)
	x.columna.Objects = filas
	x.columna.Refresh()
	x.comparar.Inerte = !listo || x.c.SinRed
	x.comparar.Refresh()
	x.d.Recolocar()
}

func (x *dialogoComparar) nombresDeVersiones() []string {
	out := make([]string, len(x.versiones))
	for i, v := range x.versiones {
		nombre := v.Label
		if nombre == "" {
			nombre = x.c.Traducir("versions.untitled")
		}
		out[i] = nombre + " — " + i18n.FormatDateTime(x.c.Loc, v.CreatedAt.Local())
	}
	return out
}

func (x *dialogoComparar) programarBusca() {
	x.tanda++
	tanda := x.tanda
	time.AfterFunc(PausaBuscarDocumento, func() {
		fyne.Do(func() {
			if tanda == x.tanda && x.d.Abierto() {
				x.pedirDocumentos()
			}
		})
	})
}

// pedirDocumentos trae los de texto que casan con lo buscado, sin el abierto. Un fallo deja la
// lista que hubiera.
func (x *dialogoComparar) pedirDocumentos() {
	q := strings.TrimSpace(x.busca.Texto())
	x.p.lanzar(func() {
		ctx, parar := x.p.ctx()
		defer parar()
		ds, _, err := x.p.Svc.List(ctx, api.DocsFilter{Kind: Documento.Kind(), Query: q})
		if err != nil {
			return
		}
		fyne.Do(func() {
			if q != strings.TrimSpace(x.busca.Texto()) {
				return // ya se ha escrito otra cosa
			}
			x.documentos = []api.Document{}
			for _, d := range ds {
				if d.ID != x.p.ID {
					x.documentos = append(x.documentos, d)
				}
			}
			x.otro.Elegida = 0
			x.pintar()
		})
	})
}

func (x *dialogoComparar) elegirFichero() {
	elegir := x.p.Elegir
	if elegir == nil {
		elegir = ElegirDelSistema
	}
	elegir(func(rutas []string) {
		if len(rutas) > 0 {
			x.ruta = rutas[0]
			x.pintar()
		}
	})
}

// otroContenido trae con qué comparar. Corre fuera del hilo de la interfaz.
func (x *dialogoComparar) otroContenido(ctx context.Context, con int, version, documento, ruta string) (p model.PeticionComparar, err error) {
	switch con {
	case conVersion:
		p.VersionID = version
	case conDocumento:
		var cont api.DocContent
		cont, err = x.p.Svc.Content(ctx, documento, Documento.ClaveContenido())
		p.Otro = cont.Value
	default:
		var imp api.Importado
		if imp, err = x.p.Importar(ctx, api.Apertura{Local: storage.NewFileURI(ruta).String()}); err == nil && imp.Kind != Documento.Kind() {
			err = fmt.Errorf("editor: %s no se compara con un documento de texto", imp.Kind)
		}
		p.Otro = imp.Content
	}
	return p, err
}

// hacer compara y deja el resultado en el documento. El cuadro sigue abierto mientras tanto, y se
// queda si falla.
func (x *dialogoComparar) hacer() {
	if x.comparar.Inerte || x.comparar.Cargando {
		return
	}
	var version, documento string
	if i := x.version.Elegida; x.con.Elegida == conVersion {
		version = x.versiones[i].ID
	}
	if i := x.otro.Elegida; x.con.Elegida == conDocumento {
		documento = x.documentos[i].ID
	}
	con, ruta := x.con.Elegida, x.ruta
	html, autor := x.p.Ahora()
	original, formato := x.es.Elegida == 1, x.formato.Encendido
	x.ocupado(true)
	x.p.lanzar(func() {
		ctx, parar := context.WithTimeout(context.Background(), PlazoAbrir) // convertir un fichero tarda
		defer parar()
		p, err := x.otroContenido(ctx, con, version, documento, ruta)
		var sale model.Comparacion
		if err == nil {
			p.HTML, p.Autor, p.AbiertoEsOriginal, p.Formato = html, autor, original, formato
			sale, err = x.p.Svc.Comparar(ctx, x.p.ID, p)
		}
		fyne.Do(func() { x.acabar(html, sale, err) })
	})
}

func (x *dialogoComparar) ocupado(si bool) {
	x.comparar.Cargando = si
	x.comparar.Refresh()
}

func (x *dialogoComparar) acabar(antes string, sale model.Comparacion, err error) {
	x.ocupado(false)
	// Si el documento ha cambiado mientras tanto —otra persona ha escrito—, ponerlo lo pisaría.
	if ahora, _ := x.p.Ahora(); err != nil || ahora != antes {
		x.p.avisar(ui.AvisoPeligro, "compare.error")
		return
	}
	x.d.Cerrar()
	if sale.Cambios == 0 {
		x.p.avisar(ui.AvisoInfo, "compare.none")
		return
	}
	if !x.p.Poner(sale.HTML) {
		x.p.avisar(ui.AvisoPeligro, "compare.error")
		return
	}
	if x.c.Panel != PanelRevision {
		x.c.AbrirPanel(PanelRevision)
	}
	if x.p.Avisar != nil {
		x.p.Avisar(ui.AvisoExito, x.c.Traducir("compare.done", i18n.Vars{"count": sale.Cambios}))
	}
}
