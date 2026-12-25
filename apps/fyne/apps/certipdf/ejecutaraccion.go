// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"errors"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"golang.org/x/text/unicode/norm"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Pasar una acción por muchos documentos, de uno en uno: el que falla no para a los demás. Es
// `EjecutarAccion` e `InformeDeAccion` de `Acciones.tsx`.

// porDonde son los documentos: los de Drive, escritos, y los de este equipo.
type porDonde struct {
	de    *dialogoAbierto
	rutas *ui.AreaTexto
	// equipo son los PDF que no están en Drive, por su ruta en este equipo.
	equipo []string
}

// nuevoPorDonde; alCambiar es cuando se escribe en ellos.
func nuevoPorDonde(a *dialogoAbierto, escrito string, filas int, alCambiar func()) porDonde {
	x := porDonde{de: a, rutas: ui.NuevaAreaTexto("")}
	x.rutas.Filas = filas
	x.rutas.ConPropia(campoDialogo())
	x.rutas.Radio, x.rutas.Rotulo = tema.RadioMD, a.t("pdf.data.gather.paths")
	x.rutas.PonerTexto(escrito)
	x.rutas.AlCambiar(func(string) { alCambiar() })
	return x
}

func (x *porDonde) escritas() []string { return opcionesEscritas(x.rutas.Texto(), "\n") }

func (x *porDonde) ninguno() bool { return len(x.escritas())+len(x.equipo) == 0 }

// campos son el de las rutas y el de elegir los del equipo.
func (x *porDonde) campos(ancho float32) []fyne.CanvasObject {
	x.rutas.Ancho = ancho
	nombres := make([]string, len(x.equipo))
	for i, r := range x.equipo {
		nombres[i] = filepath.Base(r)
	}
	zona, _ := zonaDeElegir(x.de.t("pdf.data.gather.device"), strings.Join(nombres, ", "), "border", ancho, x.elegir)
	return []fyne.CanvasObject{etiquetado(x.rutas.Rotulo, ancho, x.rutas, notaDialogo(x.de.t("pdf.data.gather.folder"), ancho)), zona}
}

// elegirVariosPDF los pide con el selector del sistema; las pruebas lo cambian.
var elegirVariosPDF = func(titulo string) ([]string, error) { return ficheros.ElegirConTipos(titulo, "pdf") }

func (x *porDonde) elegir() {
	titulo, pedir := x.de.t("pdf.data.gather.device"), elegirVariosPDF
	go func() {
		rutas, err := pedir(titulo)
		if err != nil || len(rutas) == 0 {
			return
		}
		fyne.Do(func() {
			x.equipo = rutas
			if x.de.abierto() {
				x.de.rehacer()
			}
		})
	}()
}

func (d *dialogoAcciones) sinNada() bool {
	return d.elegida() == nil || d.ninguno()
}

func (d *dialogoAcciones) ejecutarVista(ancho float32) fyne.CanvasObject {
	a := d.a
	d.titular(a.t("pdf.menu.actions"), a.cerrar)
	d.clave.Ancho = ancho
	partes := []fyne.CanvasObject{textoDeDialogo(a.t("pdf.actions.help"), ancho), d.cualVista(ancho)}
	if x := d.elegida(); x != nil {
		partes = append(partes, d.pasosVista(x.Pasos, ancho))
	}
	partes = append(partes, d.campos(ancho)...)
	partes = append(partes,
		etiquetado(d.clave.Rotulo, ancho, d.clave),
		casillaDeDialogo(a.t("pdf.actions.signed"), d.firmados, ancho, func(si bool) { d.firmados = si }),
		notaDialogo(a.t("pdf.actions.copies.device"), ancho))
	d.pie(a.t("scripts.run"), d.sinNada(), d.ejecutar)
	return d.montar(partes...)
}

func (d *dialogoAcciones) ejecutar() {
	if !d.sinNada() {
		d.a.fallo = ""
		d.preguntar(d.elegida().Pasos, nil)
	}
}

// preguntar abre, uno tras otro, los diálogos de los pasos que se preguntan; cancelar uno es
// no ejecutar nada.
func (d *dialogoAcciones) preguntar(faltan, listos []pasoDeAccion) {
	for i, x := range faltan {
		if x.sePregunta() {
			d.a.p.elegirPaso(x, false, func(y *pasoDeAccion) {
				if y != nil {
					d.preguntar(faltan[i+1:], append(listos, *y))
				}
			})
			return
		}
		listos = append(listos, x)
	}
	d.empezar(listos)
}

// turno es un documento por el que pasa la acción: uno de Drive o, con local, uno del equipo.
type turno struct {
	pdfEnDrive
	local string
}

func (t turno) nombre() string {
	if t.local != "" {
		return filepath.Base(t.local)
	}
	return t.Name
}

// salida es lo que ha pasado con uno; con ruta vacía y copia, la copia está en descargas.
type salida struct {
	copia, ruta string
	hecho       api.PDFEncadenado
	err         error
}

// marchaDeAccion es una acción pasando por sus documentos, y luego su informe.
type marchaDeAccion struct {
	nombre string
	pasos  []pasoDeAccion
	// total son los documentos, y van, los que llevan; -1 mientras se buscan. faltaban, los
	// que no estaban donde se dijo.
	total, van, faltaban int
	ahora                string
	filas                []func(ancho float32) fyne.CanvasObject
	// bien, igual y mal cuentan cómo han salido.
	bien, igual, mal int
	acabada          bool
	parar            atomic.Bool
	numeros          map[int]string
}

func (d *dialogoAcciones) empezar(pasos []pasoDeAccion) {
	a := d.a
	m := &marchaDeAccion{nombre: d.elegida().Nombre, pasos: pasos, van: -1}
	e := api.PDFEncargo{Clave: d.clave.Texto(), Firmados: d.firmados}
	for _, x := range pasos {
		e.Pasos = append(e.Pasos, x.cambio())
	}
	d.marcha = m
	a.rehacer()
	pdf, ctx, rutas, equipo := a.p.doc.pdf, a.p.ctx, d.escritas(), slices.Clone(d.equipo)
	go func() {
		turnos, faltan := turnosDe(ctx, pdf, rutas, equipo, m.nombre)
		sigue := true
		fyne.DoAndWait(func() { sigue = d.alBuscar(len(turnos), faltan) })
		if !sigue {
			return
		}
		for i, t := range turnos {
			if m.parar.Load() || ctx.Err() != nil {
				break
			}
			fyne.Do(func() { d.vaPor(i, t.nombre()) })
			s := t.pasar(ctx, pdf, e, sufijoDe(m.nombre))
			if s.err == nil {
				e.Numeros = s.hecho.Numeros
			}
			fyne.DoAndWait(func() { d.contar(t, s) })
		}
		fyne.Do(func() {
			m.acabada, m.numeros = true, e.Numeros
			d.pintarMarcha()
			a.p.avisarRed()
		})
	}()
}

// turnosDe son los documentos, en su orden: los escritos y luego los del equipo. De una
// carpeta no se cogen las copias que ya dejó la acción, si es para una.
func turnosDe(ctx context.Context, pdf *api.PDF, rutas, equipo []string, accion string) (out []turno, faltan []string) {
	hay, faltan := buscarEnDrive(ctx, pdf, rutas)
	for _, f := range hay {
		if !f.deCarpeta || accion == "" || !esDeLaAccion(f.Name, accion) {
			out = append(out, turno{pdfEnDrive: f})
		}
	}
	for _, r := range equipo {
		out = append(out, turno{local: r})
	}
	return out, faltan
}

// porQueNoSeEmpieza: ni sin documentos ni con demasiados.
func (p *Pantalla) porQueNoSeEmpieza(cuantos, faltan int) string {
	switch {
	case cuantos > motor.MaxFormulariosReunidos:
		return p.tv("pdf.actions.limit", i18n.Vars{"max": motor.MaxFormulariosReunidos})
	case cuantos+faltan == 0:
		return p.t("pdf.actions.none")
	}
	return ""
}

// alBuscar dice si se sigue.
func (d *dialogoAcciones) alBuscar(cuantos int, faltan []string) bool {
	a, m := d.a, d.marcha
	if a.fallo = a.p.porQueNoSeEmpieza(cuantos, len(faltan)); a.fallo == "" {
		m.total, m.faltaban, m.mal = cuantos, len(faltan), len(faltan)
		for _, r := range faltan {
			m.fila(iconos.Aviso, r, "", nil, a.t("pdf.error.download"))
		}
		return true
	}
	d.marcha = nil
	a.rehacer()
	return false
}

func (t turno) traer(ctx context.Context, pdf *api.PDF) (api.PDFFichero, error) {
	leer, falla := func() ([]byte, error) { return pdf.Descargar(ctx, t.ID) }, "download_failed"
	if t.local != "" {
		leer, falla = func() ([]byte, error) { return ficheros.LeerLocalSeguroHasta(t.local, api.PDFMaxBytes) }, "pdf_unreadable"
	}
	datos, err := leer()
	if err != nil {
		return api.PDFFichero{}, &api.Error{Body: `{"error":{"code":"` + falla + `"}}`}
	}
	return api.PDFFichero{Nombre: t.nombre(), Datos: datos}, nil
}

// pasar le da los pasos y deja la copia: junto al original, o en descargas si es del equipo.
func (t turno) pasar(ctx context.Context, pdf *api.PDF, e api.PDFEncargo, sufijo string) (s salida) {
	ctx, parar := context.WithTimeout(ctx, plazoDeUnTurno)
	defer parar()
	doc, err := t.traer(ctx, pdf)
	if err != nil {
		s.err = err
		return s
	}
	if s.hecho, s.err = pdf.Encadenar(ctx, doc, e); s.err != nil || s.hecho.Hechos == 0 {
		return s
	}
	extension := s.hecho.Extension
	if t.local != "" {
		nadie := func(string) bool { return false }
		ruta, err := guardarEnDescargas(api.NombreLibre(t.nombre(), sufijo, extension, nadie, time.Now()), s.hecho.Datos)
		s.copia = filepath.Base(ruta)
		s.err = err
	} else {
		f, err := pdf.GuardarCopiaComo(ctx, t.File, sufijo, extension, s.hecho.Datos)
		s.copia, s.ruta, s.err = f.Name, path.Join(path.Dir(t.ruta), f.Name), err
	}
	if s.err != nil {
		s.err = &api.Error{Body: `{"error":{"code":"upload_failed"}}`}
	}
	s.hecho.Datos = nil
	return s
}

// plazoDeUnTurno es lo más que se espera por un documento: reconocer uno largo lleva minutos.
const plazoDeUnTurno = 30 * time.Minute

func (d *dialogoAcciones) vaPor(i int, nombre string) {
	d.marcha.van, d.marcha.ahora = i, nombre
	d.pintarMarcha()
}

func (d *dialogoAcciones) pintarMarcha() {
	if d.a.abierto() {
		d.a.rehacer()
	}
}

// contar añade al informe lo que ha pasado con uno.
func (d *dialogoAcciones) contar(t turno, s salida) {
	a, m := d.a, d.marcha
	dice := a.p.avisosDelCambio(s.hecho.Cabecera)
	switch {
	case s.err != nil:
		m.mal++
		porque := a.p.mensajeDeError(s.err, "pdf.error.apply")
		var paso *api.PDFPasoError
		if errors.As(s.err, &paso) {
			cual := m.pasos[paso.Paso]
			if cual.Exportar != nil {
				porque = a.p.falloAlExportar(*cual.Exportar, s.err)
			}
			porque = cual.nombre(a.t) + ": " + porque
		}
		m.fila(iconos.Aviso, t.nombre(), "", nil, porque)
	case s.copia == "":
		m.igual++
		m.fila(iconos.Tic, t.nombre(), "", nil, append([]string{a.t("pdf.actions.nothing")}, dice...)...)
	default:
		m.bien++
		var abrir func()
		if s.ruta != "" && s.hecho.Extension == "pdf" && a.p.AlAbrirRuta != nil {
			abrir = func() { a.cerrar(); a.p.AlAbrirRuta(s.ruta) }
		}
		m.fila(iconos.Tic, t.nombre(), s.copia, abrir, dice...)
	}
}

// fila es un documento del informe: su nombre, su copia y lo que hay que decir.
func (m *marchaDeAccion) fila(icono iconos.Icono, nombre, copia string, abrir func(), dice ...string) {
	tinta := "success-text"
	if icono == iconos.Aviso {
		tinta = "warning-text"
	}
	var hecha fyne.CanvasObject
	var de float32
	m.filas = append(m.filas, func(ancho float32) fyne.CanvasObject {
		if hecha != nil && de == ancho {
			return hecha
		}
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		hueco := tema.Espacio(2)
		cabe := ancho - iconos.TallaXS - hueco
		texto := []fyne.CanvasObject{ui.NuevoParrafo(nombre, tema.TextoXS, ui.Medio, "text", v).A(cabe)}
		switch {
		case abrir != nil:
			x := ui.NuevoEnlace(copia, tema.TextoXS, ui.Normal, "text", abrir)
			x.Subrayado = true
			x.Sangria = max(0, (ui.SueloTactil(tema.TextoXS.Linea)-tema.TextoXS.Linea)/2)
			texto = append(texto, container.New(anchoFijo{ancho: cabe}, x))
		case copia != "":
			texto = append(texto, ui.NuevoParrafo(copia, tema.TextoXS, ui.Normal, "text", v).A(cabe))
		}
		for _, x := range dice {
			texto = append(texto, textoDeDialogo(x, cabe))
		}
		hecha, de = container.New(ui.Fila{Hueco: hueco},
			container.NewGridWrap(fyne.NewSquareSize(iconos.TallaXS), iconos.Trazo(icono, iconos.TallaXS, tinta, v).Objeto()),
			container.New(ui.Columna{}, texto...)), ancho
		return hecha
	})
}

func (d *dialogoAcciones) marchaVista(ancho float32) fyne.CanvasObject {
	a, m := d.a, d.marcha
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	parrafo := func(texto string, peso ui.Peso) fyne.CanvasObject {
		return ui.NuevoParrafo(texto, tema.TextoSM, peso, "text", v).A(ancho)
	}
	var partes []fyne.CanvasObject
	if m.acabada {
		partes = d.resumen(parrafo)
		d.titular(m.nombre, a.cerrar)
	} else {
		texto, hecho := a.t("pdf.working"), -1.0
		if m.van >= 0 {
			texto = a.p.tv("pdf.actions.progress", i18n.Vars{"n": m.van + 1, "total": m.total, "name": m.ahora})
			hecho = float64(m.van) / float64(m.total)
		}
		partes = []fyne.CanvasObject{parrafo(texto, ui.Normal), container.New(anchoFijo{ancho: ancho}, ui.NuevaBarraProgreso(m.nombre, hecho))}
		// Cerrar a medias es parar: el informe de lo que ya está hecho no se pierde.
		d.titular(m.nombre, d.pararMarcha)
	}
	d.pieDeTanda(m.acabada, m.parar.Load(), a.dlg.AlCerrar, func() { d.marcha = nil; a.rehacer() })
	filas := make([]fyne.CanvasObject, len(m.filas))
	for i, f := range m.filas {
		filas[i] = f(ancho)
	}
	return d.montar(append(partes, container.New(ui.Columna{Hueco: tema.Espacio(2)}, filas...))...)
}

func (d *dialogoAcciones) pararMarcha() {
	d.marcha.parar.Store(true)
	d.pintarMarcha()
}

// resumen cuenta cómo han salido y, si se paró, los que no han llegado a empezar.
func (d *dialogoAcciones) resumen(parrafo func(string, ui.Peso) fyne.CanvasObject) []fyne.CanvasObject {
	p, m := d.a.p, d.marcha
	partes := []fyne.CanvasObject{parrafo(p.tv("pdf.actions.done", i18n.Vars{"ok": m.bien, "same": m.igual, "failed": m.mal}), ui.Medio)}
	if quedan := m.total + m.faltaban - len(m.filas); quedan > 0 {
		partes = append(partes, parrafo(p.tv("pdf.actions.stopped", i18n.Vars{"n": quedan}), ui.Normal))
	}
	for i := len(m.pasos) - 1; i >= 0; i-- {
		if n := m.numeros[i]; n != "" {
			partes = append(partes, parrafo(p.tv("pdf.actions.batesNext", i18n.Vars{"n": n}), ui.Normal))
			break
		}
	}
	return partes
}

// sufijoDe es lo que dice el nombre de la copia, como `limpiarSufijo` de la web.
func sufijoDe(accion string) string {
	letras := []rune(strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == ' ' || r == '-' {
			return r
		}
		return -1
	}, norm.NFC.String(accion))), " "))
	if s := strings.TrimSpace(string(letras[:min(len(letras), 24)])); s != "" {
		return s
	}
	return "copia"
}

// esDeLaAccion dice si es una copia de las que ya dejó: no pasa por ella otra vez.
func esDeLaAccion(nombre, accion string) bool {
	i := strings.LastIndex(nombre, " (")
	if i < 0 {
		return false
	}
	dentro, es := strings.CutPrefix(nombre[i+2:], sufijoDe(accion))
	return es && (strings.HasPrefix(dentro, ")") || strings.HasPrefix(dentro, " "))
}
