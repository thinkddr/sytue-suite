// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/apps/hub"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/indice"
)

// La portada del Hub local. No es `hub.Lanzador`: esa portada es la del portal web,
// medida contra él, y la mitad de lo que lleva —«Hoy» con el correo del servidor,
// accesos rápidos a dispositivos, descargas y «Tus datos», el aviso de privacidad de la
// cuenta— no existe sin servicio (HU-08). Lo que SÍ es del Hub conectado se reutiliza
// tal cual: las teselas de producto (`hub.TeselaApp`) y las filas de lo reciente
// (`hub.FilaReciente`).

const (
	// AnchoTesela es el de cada tesela de la rejilla: caben cinco en 1280.
	AnchoTesela float32 = 232
	// MaxRecientes y MaxResultados son las filas de la lista.
	MaxRecientes  = 12
	MaxResultados = 40
)

// Portada es la pantalla del Hub.
type Portada struct {
	T     *i18n.Translator
	Datos string // la carpeta de datos de la edición
	Apps  []Instalada
	// Movil dice que el Hub va en un teléfono sin otras apps dentro del binario.
	Movil bool
	// Lanzar abre una app con un enlace; AbrirSistema abre una app externa por esquema
	// (p. ej. apps sueltas de la suite en el equipo desde un conjunto sin cuenta);
	// Fichero abre un fichero con el visor del sistema; Aviso enseña un mensaje.
	Lanzar       func(Instalada, string) error
	AbrirSistema func(enlace string) error
	Fichero      func(ruta string) error
	Aviso        func(titulo, texto string)
	// Ahora es el reloj de las antigüedades («hace 5 min»).
	Ahora func() time.Time

	// AlCambiarHoy se llama, en el hilo de la interfaz, cada vez que se vuelve a leer lo
	// de hoy: la bandeja lo enseña también.
	AlCambiarHoy func(indice.Hoy)

	mu       sync.Mutex
	snap     indice.Instantanea
	hoy      indice.Hoy
	consulta string

	paneles   *fyne.Container
	rotuloHoy *ui.Parrafo
	cajaHoy   *fyne.Container
	buscador  *ui.Entrada
	rotulo    *ui.Parrafo
	lista     *fyne.Container
	aviso     *ui.Parrafo
	raiz      fyne.CanvasObject
}

// NuevaPortada monta la portada; los datos llegan con Recargar.
func NuevaPortada(t *i18n.Translator, datos string, apps []Instalada) *Portada {
	p := &Portada{
		T: t, Datos: datos, Apps: apps, Ahora: time.Now, Movil: ui.EsTactil() && len(apps) == 0,
		Fichero: ficheros.Abrir, Aviso: func(string, string) {},
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p.buscador = ui.NuevaEntrada(p.tx("buscar"))
	p.buscador.AlCambiar(p.Buscar)
	p.rotulo = ui.NuevoParrafo("", tema.TextoXS, ui.SemiNegrita, "text-muted", v)
	p.aviso = ui.NuevoParrafo("", tema.TextoXS, ui.Normal, "text-muted", v)
	p.lista = container.NewVBox()
	p.rotuloHoy = ui.NuevoParrafo("", tema.TextoXS, ui.SemiNegrita, "text-muted", v)
	p.cajaHoy = container.NewVBox()

	titulo := ui.NuevoParrafo(p.tx("titulo"), tema.Texto2XL, ui.SemiNegrita, "text", v)
	var cuerpo fyne.CanvasObject
	if ui.EsTactil() {
		cuerpo = ui.EnColumna(tema.Espacio(4), titulo, p.rejilla(), p.rotuloHoy, p.cajaHoy, p.rotulo, p.lista, p.aviso)
	} else {
		cuerpo = p.escritorio(titulo)
	}
	margen := ui.MargenXY(tema.Espacio(6), tema.Espacio(6))
	p.raiz = local.DesplazarColumna((&ui.EnCaja{Margen: margen}).Contenedor(cuerpo))
	p.pintar()
	p.pintarHoy()
	return p
}

func vacioPortada(titulo, texto string, glifo iconos.Icono) *ui.Vacio {
	v := ui.NuevoVacio(titulo, texto)
	v.Compacto = true
	if !ui.EsTactil() {
		variante := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		v.Glifo = iconos.Trazo(glifo, ui.LadoGlifoVacioCompacto, "text-subtle", variante)
	}
	return v
}

// Hoy y Reciente comparten la línea en ventanas anchas. El desplazador
// mide las mismas columnas que se dibujan, incluso durante una búsqueda.
func (p *Portada) escritorio(titulo fyne.CanvasObject) fyne.CanvasObject {
	panel := func(rotulo fyne.CanvasObject, filas *fyne.Container) *fyne.Container {
		filas.Layout = ui.Columna{Hueco: tema.Espacio(1)}
		margen := ui.MargenXY(tema.Espacio(5), tema.Espacio(4))
		return ui.PanelPlano(margen, ui.EnColumna(tema.Espacio(3), rotulo, filas))
	}
	p.paneles = container.New(panelesPortada{}, panel(p.rotuloHoy, p.cajaHoy), panel(p.rotulo, p.lista))
	return ui.EnColumna(tema.Espacio(5), titulo, p.rejilla(), p.paneles, p.aviso)
}

type panelesPortada struct{}

func (panelesPortada) repartir(objetos []fyne.CanvasObject, ancho float32) (ui.Rejilla, []fyne.CanvasObject) {
	if !objetos[0].Visible() {
		return ui.Rejilla{Fijas: 1}, objetos[1:]
	}
	return ui.RejillaTarjetas(ancho, tema.Espacio(5), ui.Cortes{1, 0, 0, 2}), objetos
}

func (l panelesPortada) MinSize(objetos []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, l.AltoCon(objetos, 0))
}

func (l panelesPortada) AltoCon(objetos []fyne.CanvasObject, ancho float32) float32 {
	r, visibles := l.repartir(objetos, ancho)
	return r.MinSizeCon(visibles, ancho).Height
}

func (l panelesPortada) Layout(objetos []fyne.CanvasObject, tam fyne.Size) {
	r, visibles := l.repartir(objetos, tam.Width)
	r.Layout(visibles, tam)
}

func (p *Portada) tx(clave string, vars ...string) string { return texto(p.T.Locale(), clave, vars...) }

// Objeto es la portada para poner en la ventana.
func (p *Portada) Objeto() fyne.CanvasObject { return p.raiz }

// Buscador es la caja de búsqueda, para la barra.
func (p *Portada) Buscador() *ui.Entrada { return p.buscador }

// rejilla son las teselas de las apps instaladas o, sin ninguna, el porqué.
func (p *Portada) rejilla() fyne.CanvasObject {
	var teselas []fyne.CanvasObject
	for _, a := range p.Apps {
		teselas = append(teselas, p.tesela(a.App, func() { p.abrirApp(a, "") }))
	}
	// En Android e iOS, One lleva varias secciones propias. El resto
	// (Drive, Calendar, etc.) se abre por su esquema al pulsar la tesela.
	if ui.EsTactil() && espacio.Incrustada() {
		for _, a := range catalogo {
			if _, dentro := p.instalada(a.Producto); dentro {
				continue
			}
			teselas = append(teselas, p.tesela(a, func() {
				p.abrir(indice.Elemento{Producto: a.Producto}, espacio.Esquema(a.Producto)+":/")
			}))
		}
	}
	if len(teselas) == 0 {
		titulo, cuerpo := p.tx("sinApps"), p.tx("sinApps.texto")
		switch {
		case p.Movil:
			cuerpo = p.tx("sinApps.movil")
		case espacio.Incrustada():
			titulo, cuerpo = p.tx("sinApps.suite"), p.tx("sinApps.suite.texto")
		}
		return vacioPortada(titulo, cuerpo, iconos.Rejilla)
	}
	return container.New(ui.Rejilla{Min: AnchoTesela, Hueco: tema.Espacio(3)}, teselas...)
}

func (p *Portada) tesela(a App, abrir func()) *hub.TeselaApp {
	prod := a.Tesela()
	desc := p.T.T(prod.ClaveDescripcion(), nil)
	return hub.NuevaTeselaApp(prod, desc, prod.Nombre+" — "+desc, abrir)
}

// Recargar vuelve a leer los almacenes de todas las apps, fuera del hilo de la interfaz.
func (p *Portada) Recargar() {
	go func() {
		p.cargar()
		fyne.Do(p.repintar)
	}()
}

// repintar pinta lo leído y se lo cuenta a la bandeja.
func (p *Portada) repintar() {
	p.pintar()
	p.pintarHoy()
	if p.AlCambiarHoy != nil {
		p.AlCambiarHoy(p.Hoy())
	}
}

// cargar lee los almacenes; no toca la interfaz.
func (p *Portada) cargar() {
	s := indice.Leer(p.Datos)
	for fuente, err := range s.Fallos {
		slog.Warn("hub: no se ha podido leer una fuente", "fuente", fuente, "error", err)
	}
	h := indice.LeerHoy(p.Datos, p.Ahora())
	for fuente, err := range h.Fallos {
		slog.Warn("hub: no se ha podido leer lo de hoy", "fuente", fuente, "error", err)
	}
	p.mu.Lock()
	p.snap, p.hoy = s, h
	p.mu.Unlock()
}

// Buscar cambia la lista por los resultados de consulta; vacía, vuelve a lo reciente.
func (p *Portada) Buscar(consulta string) {
	p.mu.Lock()
	p.consulta = strings.TrimSpace(consulta)
	p.mu.Unlock()
	p.pintar()
}

// Elementos es lo que la lista enseña ahora, y su rótulo.
func (p *Portada) Elementos() (string, []indice.Elemento) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.consulta != "" {
		return p.tx("resultados"), p.snap.Buscar(p.consulta, MaxResultados)
	}
	return p.tx("recientes"), p.snap.Recientes(MaxRecientes)
}

func (p *Portada) pintar() {
	rotulo, es := p.Elementos()
	p.mu.Lock()
	consulta := p.consulta
	fallos := make([]string, 0, len(p.snap.Fallos))
	for f := range p.snap.Fallos {
		fallos = append(fallos, f)
	}
	p.mu.Unlock()
	// Al buscar se retira la sección completa, incluido el margen del panel.
	hoy := []fyne.CanvasObject{p.rotuloHoy, p.cajaHoy}
	if p.paneles != nil {
		hoy = p.paneles.Objects[:1]
	}
	cambiaPanel := hoy[0].Visible() != (consulta == "")
	for _, o := range hoy {
		if consulta == "" {
			o.Show()
		} else {
			o.Hide()
		}
	}
	p.rotulo.Texto = strings.ToUpper(rotulo)
	p.rotulo.Refresh()
	slices.Sort(fallos)
	p.aviso.Texto = ""
	if len(fallos) > 0 {
		p.aviso.Texto = p.tx("fallos", "fuentes", strings.Join(fallos, ", "))
	}
	p.aviso.Refresh()

	filas := make([]fyne.CanvasObject, 0, len(es))
	for _, e := range es {
		filas = append(filas, p.fila(e))
	}
	if len(filas) == 0 {
		titulo, texto, glifo := p.tx("sinRecientes"), p.tx("sinRecientes.texto"), iconos.Reloj
		if consulta != "" {
			titulo, texto, glifo = p.tx("sinResultados", "q", consulta), p.tx("sinResultados.texto"), iconos.Buscar
		}
		filas = append(filas, vacioPortada(titulo, texto, glifo))
	}
	p.lista.Objects = filas
	p.lista.Refresh()
	if p.paneles != nil && cambiaPanel {
		// El ancho exterior no ha variado, pero sí el reparto interior.
		p.paneles.Refresh()
		p.raiz.Refresh()
	}
}

// fila es una entrada de la lista, con la marca de su app.
func (p *Portada) fila(e indice.Elemento) *hub.FilaReciente {
	resumen := e.Detalle
	f := hub.NuevaFilaReciente(tituloO(e.Titulo), resumen, func() { p.Abrir(e) })
	if m, ok := iconos.ProductoDe(e.Producto); ok {
		f.Marca, f.Origen, f.Conocido = m, m.NombreCorto(), true
	} else {
		f.Origen = e.Producto
	}
	if !e.Fecha.IsZero() {
		if e.Clase == indice.Evento {
			f.Cuando = i18n.FormatWeekdayDayMonth(p.T.Locale(), e.Fecha.Local())
		} else {
			f.Cuando = i18n.FormatTimeAgo(p.T.Locale(), e.Fecha, p.Ahora())
		}
	}
	return f
}

func tituloO(a string) string {
	if strings.TrimSpace(a) == "" {
		return "—"
	}
	return a
}

// instalada es la app instalada que abre ese producto.
func (p *Portada) instalada(producto string) (Instalada, bool) {
	i := slices.IndexFunc(p.Apps, func(a Instalada) bool { return a.Producto == producto })
	if i < 0 {
		return Instalada{}, false
	}
	return p.Apps[i], true
}

// Abrir lleva el elemento a la app que lo abre. Un fichero sin app de la edición que lo
// abra va al visor del sistema; lo demás sin su app instalada lo dice.
func (p *Portada) Abrir(e indice.Elemento) { p.abrir(e, e.Enlace()) }

func (p *Portada) abrir(e indice.Elemento, enlace string) {
	if a, ok := p.instalada(e.Producto); ok {
		p.abrirApp(a, enlace)
		return
	}
	if espacio.Incrustada() && p.AbrirSistema != nil && enlace != "" {
		if err := p.AbrirSistema(enlace); err == nil {
			return
		}
	}
	if e.Ruta != "" && p.Fichero != nil {
		if err := p.Fichero(e.Ruta); err != nil {
			p.Aviso(p.tx("noSeAbre", "app", e.Titulo), err.Error())
		}
		return
	}
	nombre := e.Producto
	if m, ok := iconos.ProductoDe(e.Producto); ok {
		nombre = m.NombreCorto()
	}
	cuerpo := p.tx("noInstalada.texto", "app", nombre)
	if espacio.Incrustada() {
		cuerpo = p.tx("noInstalada.suite")
	}
	p.Aviso(p.tx("noInstalada", "app", nombre), cuerpo)
}

// AbrirDia abre Calendar en un día (AAAA-MM-DD).
func (p *Portada) AbrirDia(dia string) {
	p.abrir(indice.Elemento{Producto: "calendar"}, espacio.Esquema("calendar")+":/?"+url.Values{"date": {dia}}.Encode())
}

func (p *Portada) abrirApp(a Instalada, enlace string) {
	if p.Lanzar == nil {
		return
	}
	if err := p.Lanzar(a, enlace); err != nil {
		slog.Warn("hub: no se ha podido abrir la app", "app", a.Carpeta, "error", err)
		p.Aviso(p.tx("noSeAbre", "app", a.Marca.NombreCorto()), err.Error())
	}
}
