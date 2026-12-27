// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Buscar en varios PDF a la vez, el `BuscarEnVarios.tsx` de la web. A cada documento se le
// pide lo mismo que pide el buscador en el abierto, o se consulta el índice invertido de texto
// completo (`motor.IndiceDeTexto`) que se mantiene al día de forma incremental.

// buscadosALaVez son los documentos que hay en memoria a un tiempo.
const buscadosALaVez = 2

const (
	claveIndiceTexto = "pdfIndiceTexto"
	// topeIndiceTexto acota el tamaño serializado del índice en preferencias de la persona.
	topeIndiceTexto = 8 << 20
)

// docBuscado es lo encontrado en uno.
type docBuscado struct {
	nombre string
	// ruta es la suya en Drive. Uno del equipo no la tiene hasta que se abre, que es dejando
	// allí una copia.
	ruta, local string
	// hallazgos son los primeros; total los cuenta todos.
	hallazgos []ZonaEncontrada
	// offsets guarda el índice de coincidencia acumulado de cada entrada de hallazgos cuando
	// proviene del índice por página (donde una página puede agrupar varias apariciones).
	offsets []int
	total   int
	hayMas  bool
	// sinTexto son las páginas que se ven y no se pueden leer, y mal, por qué no se ha podido
	// leer nada.
	sinTexto int
	mal      string
}

func (x *docBuscado) incompleto() bool { return x.mal != "" || x.sinTexto > 0 }

func (x *docBuscado) offsetDe(cual int) int {
	if cual >= 0 && cual < len(x.offsets) {
		return x.offsets[cual]
	}
	return cual
}

// filaBuscada es un hallazgo o, con cual -1, el documento que encabeza los suyos.
type filaBuscada struct {
	doc  *docBuscado
	cual int
}

// tandaBuscada es una búsqueda por muchos documentos. Abrir un hallazgo cierra el diálogo y
// no la para: al volver a él está lo que haya.
type tandaBuscada struct {
	busqueda
	escritas string
	equipo   []string
	// docs van en su orden, nil el que no ha acabado; al final, los que no estaban.
	docs []*docBuscado
	// total son los documentos por los que se pasa; cero mientras se buscan.
	total, van int
	acabada    bool
	// desdeCache es verdadero cuando todos los documentos se resolvieron sin descargar ninguno.
	desdeCache bool
	parar      atomic.Bool
	// ultima es la que se abrió la última vez.
	ultima    filaBuscada
	alCambiar func()
}

// porBuscar es un hallazgo de otro documento, mientras ese se abre.
type porBuscar struct {
	busqueda
	ruta   string
	cual   int
	pagina int // 1-based; 0 si no fuerza página previa
}

type buscarEnVarios struct {
	dialogoDePaginas
	porDonde
	busqueda
	campo *ui.Entrada
	tanda *tandaBuscada
	// subiendo: se está dejando en Drive uno del equipo, para abrirlo.
	subiendo bool

	// reconstruyendo indica una actualización manual del índice en curso.
	reconstruyendo      bool
	indHechos, indTotal int
	pararIndice         atomic.Bool

	lista   *widget.List
	enCaja  fyne.CanvasObject
	ancho   float32
	filas   []filaBuscada
	pintada map[filaBuscada]fyne.CanvasObject
}

// indiceDeTexto carga (si hace falta) el índice invertido persistido de la pantalla.
func (p *Pantalla) indiceDeTexto() *motor.IndiceDeTexto {
	if p.indiceTexto != nil {
		return p.indiceTexto
	}
	if crudo := p.leerGuardado(claveIndiceTexto); crudo != "" {
		if idx, err := motor.CargarIndiceDeTexto([]byte(crudo)); err == nil {
			p.indiceTexto = idx
			return idx
		}
	}
	p.indiceTexto = motor.NuevoIndiceDeTexto()
	return p.indiceTexto
}

// guardarIndiceTexto guarda el índice invertido en memoria y en el almacén de la pantalla.
func (p *Pantalla) guardarIndiceTexto(idx *motor.IndiceDeTexto) {
	if idx == nil {
		idx = motor.NuevoIndiceDeTexto()
	}
	p.indiceTexto = idx
	if len(idx.Documentos) == 0 {
		p.guardar(claveIndiceTexto, "")
		return
	}
	if datos, err := idx.Guardar(); err == nil && len(datos) <= topeIndiceTexto {
		p.guardar(claveIndiceTexto, string(datos))
	}
}

// vaciarIndiceTexto borra el índice de texto completo en memoria y persistido.
func (p *Pantalla) vaciarIndiceTexto() {
	p.indiceTexto = motor.NuevoIndiceDeTexto()
	p.guardar(claveIndiceTexto, "")
}

func (p *Pantalla) usaIndiceTexto() bool {
	if p.usarIndice == nil {
		return true
	}
	return *p.usarIndice
}

func (p *Pantalla) ponerUsarIndiceTexto(si bool) {
	v := si
	p.usarIndice = &v
}

func clonarIndiceDeTexto(idx *motor.IndiceDeTexto) *motor.IndiceDeTexto {
	if idx == nil || len(idx.Documentos) == 0 {
		return motor.NuevoIndiceDeTexto()
	}
	datos, err := idx.Guardar()
	if err != nil {
		return motor.NuevoIndiceDeTexto()
	}
	copia, err := motor.CargarIndiceDeTexto(datos)
	if err != nil {
		return motor.NuevoIndiceDeTexto()
	}
	return copia
}

// buscarEnVarios abre el diálogo. Con el buscador vacío o con lo mismo escrito, enseña lo de
// la última vez.
func (p *Pantalla) buscarEnVarios() {
	if p.Contenido == nil || p.doc == nil || p.dialogo != nil || (p.hayAlgoDelante() && !p.enCajon()) {
		return
	}
	d := &buscarEnVarios{busqueda: p.halla.busqueda}
	escrito, _ := path.Split(p.doc.Ruta())
	var equipo []string
	if t := p.enVarios; t != nil && (!d.seBusca() || d.busqueda == t.busqueda) {
		d.tanda, d.busqueda, escrito, equipo = t, t.busqueda, t.escritas, t.equipo
	}
	p.montarDialogo(p.t("pdf.many.title"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo {
		d.a = a
		alEscribir := func() { a.apagar(d.nada()) }
		d.porDonde = nuevoPorDonde(a, escrito, 3, alEscribir)
		d.equipo = equipo
		d.campo = entradaDialogo("", 0)
		d.campo.Rotulo, d.campo.Busqueda = a.t("pdf.redactSearch.find"), true
		d.campo.PonerTexto(d.consulta)
		d.campo.AlTeclear = func(k *fyne.KeyEvent) bool {
			if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
				return false
			}
			a.enviar()
			return true
		}
		d.campo.AlCambiar(func(q string) { d.consulta = strings.TrimSpace(q); alEscribir() })
		if d.tanda != nil {
			d.tanda.alCambiar = d.alDia
		}
		return d.vista
	})
	if d.tanda != nil && d.lista != nil {
		if i := slices.Index(d.filas, d.tanda.ultima); i >= 0 {
			d.lista.ScrollTo(i)
		}
	}
}

func (d *buscarEnVarios) nada() bool { return !d.seBusca() || d.ninguno() || d.reconstruyendo }

func (d *buscarEnVarios) alDia() {
	if d.a.abierto() {
		d.a.rehacer()
	}
}

func (d *buscarEnVarios) titular(titulo string, talla ui.TallaDialogo, alCerrar func()) {
	d.a.talla = talla
	if dlg := d.a.dlg; dlg != nil {
		dlg.Titulo, dlg.Talla, dlg.AlCerrar = titulo, talla, alCerrar
	}
}

func (d *buscarEnVarios) vista(float32) fyne.CanvasObject {
	a := d.a
	if d.tanda != nil {
		d.titular(a.t("pdf.many.title")+": «"+d.tanda.consulta+"»", ui.DialogoLG, d.cerrar)
		return d.encontrado(a.ancho())
	}
	d.titular(a.t("pdf.many.title"), ui.DialogoMD, func() {
		d.pararIndice.Store(true)
		a.cerrar()
	})
	ancho := a.ancho()
	d.campo.Ancho = ancho
	partes := []fyne.CanvasObject{etiquetado(d.campo.Rotulo, ancho, d.campo)}
	partes = append(partes, d.opciones(func(clave string, marcada bool, f func(bool)) fyne.CanvasObject {
		return casillaDeDialogo(a.t(clave), marcada, ancho, f)
	})...)
	partes = append(partes, d.campos(ancho)...)
	partes = append(partes, d.cajaIndice(ancho))
	d.pie(a.t("pdf.redactSearch.find"), d.nada(), d.buscar)
	return d.montar(partes...)
}

// cajaIndice es el bloque del índice de texto completo: activarlo, su estado y los mandos
// para actualizarlo o vaciarlo.
func (d *buscarEnVarios) cajaIndice(ancho float32) fyne.CanvasObject {
	a, p := d.a, d.a.p
	idx := p.indiceDeTexto()
	n := len(idx.Documentos)
	dentro := ancho - 2*(tema.Espacio(2)+tema.Borde)
	usar := casillaDeDialogo(a.t("pdf.index.use"), p.usaIndiceTexto(), dentro, func(si bool) {
		p.ponerUsarIndiceTexto(si)
		a.rehacer()
	})
	var estado string
	switch {
	case d.reconstruyendo:
		estado = p.tv("pdf.index.building", i18n.Vars{"done": d.indHechos, "total": d.indTotal})
	case n > 0:
		estado = p.tv("pdf.index.status", i18n.Vars{"n": n})
	default:
		estado = a.t("pdf.index.empty")
	}
	actualizar := botonPanel(a.t("pdf.index.rebuild"), tema.TextoXS, tema.Espacio(1.5), d.reconstruirIndice)
	actualizar.PX = tema.Espacio(3)
	actualizar.Inerte = d.reconstruyendo || d.ninguno()
	vaciar := botonPanel(a.t("pdf.index.clear"), tema.TextoXS, tema.Espacio(1.5), func() {
		if !d.reconstruyendo {
			p.vaciarIndiceTexto()
			a.rehacer()
		}
	})
	vaciar.PX = tema.Espacio(3)
	vaciar.Inerte = d.reconstruyendo || n == 0
	return nuevoRecuadroDe(container.New(ui.Columna{Hueco: tema.Espacio(1.5)},
		usar,
		textoDeDialogo(estado, dentro),
		container.New(&filaQueEnvuelve{hueco: tema.Espacio(2), ancho: dentro}, actualizar, vaciar),
	), ancho)
}

// reconstruirIndice vuelve a indexar todos los PDF del alcance actual y purga los ausentes.
func (d *buscarEnVarios) reconstruirIndice() {
	if d.reconstruyendo || d.ninguno() {
		return
	}
	a, p := d.a, d.a.p
	abierto, ctx, rutas, equipo := p.doc, p.ctx, d.escritas(), slices.Clone(d.equipo)
	idx := clonarIndiceDeTexto(p.indiceDeTexto())
	d.reconstruyendo, d.indHechos, d.indTotal, a.fallo = true, 0, 0, ""
	d.pararIndice.Store(false)
	a.rehacer()
	go func() {
		turnos, faltan := turnosDe(ctx, abierto.pdf, rutas, equipo, "")
		var fallo string
		fyne.DoAndWait(func() {
			fallo = p.porQueNoSeEmpieza(len(turnos), len(faltan))
			if fallo != "" {
				d.reconstruyendo, a.fallo = false, fallo
				d.alDia()
				return
			}
			d.indTotal = len(turnos)
			d.alDia()
		})
		if fallo != "" {
			fyne.Do(p.avisarRed)
			return
		}
		var mu sync.Mutex
		var sig atomic.Int64
		var g sync.WaitGroup
		for range buscadosALaVez {
			g.Go(func() {
				for !d.pararIndice.Load() && ctx.Err() == nil {
					i := int(sig.Add(1)) - 1
					if i >= len(turnos) {
						return
					}
					t := turnos[i]
					clave := claveIndiceDeTurno(t)
					huella := huellaDeTurno(t, abierto)
					paginas, err := t.textoPorPagina(ctx, abierto)
					if err == nil {
						mu.Lock()
						// Forzar la reindexación eliminando la versión previa si existía.
						idx.Quitar(clave)
						idx.IndexarPaginas(clave, t.nombre(), huella, paginas)
						mu.Unlock()
					}
					fyne.Do(func() {
						d.indHechos++
						d.alDia()
					})
				}
			})
		}
		g.Wait()
		if !d.pararIndice.Load() {
			purgarAusentesEnAlcance(idx, rutas, turnos, faltan)
		}
		fyne.Do(func() {
			p.guardarIndiceTexto(idx)
			d.reconstruyendo = false
			d.alDia()
			p.avisarRed()
		})
	}()
}

// ---- Buscar ----

func (d *buscarEnVarios) buscar() {
	p := d.a.p
	t := &tandaBuscada{busqueda: d.busqueda, escritas: d.rutas.Texto(), equipo: slices.Clone(d.equipo), alCambiar: d.alDia}
	d.tanda, d.lista, d.a.fallo = t, nil, ""
	d.a.rehacer()
	abierto, ctx, rutas := p.doc, p.ctx, d.escritas()
	conIndice := p.usaIndiceTexto() && !t.comentarios && !t.marcadores
	var idx *motor.IndiceDeTexto
	if conIndice {
		idx = clonarIndiceDeTexto(p.indiceDeTexto())
	}
	go func() {
		turnos, faltan := turnosDe(ctx, abierto.pdf, rutas, t.equipo, "")
		sigue := true
		fyne.DoAndWait(func() { sigue = d.empezar(turnos, faltan) })
		if !sigue {
			return
		}
		if conIndice {
			d.buscarConIndice(ctx, p, abierto, t, idx, rutas, turnos, faltan)
			return
		}
		d.buscarDirecto(ctx, p, abierto, t, turnos)
	}()
}

func (d *buscarEnVarios) buscarDirecto(ctx context.Context, p *Pantalla, abierto *Documento, t *tandaBuscada, turnos []turno) {
	var sig atomic.Int64
	var g sync.WaitGroup
	for range buscadosALaVez {
		g.Go(func() {
			for !t.parar.Load() && ctx.Err() == nil {
				i := int(sig.Add(1)) - 1
				if i >= len(turnos) {
					return
				}
				r, err := turnos[i].buscar(ctx, abierto, t.busqueda)
				fyne.DoAndWait(func() { t.poner(p, i, r, nil, err) })
			}
		})
	}
	g.Wait()
	fyne.Do(func() {
		t.acabada = true
		t.alCambiar()
		p.avisarRed()
	})
}

func (d *buscarEnVarios) buscarConIndice(ctx context.Context, p *Pantalla, abierto *Documento, t *tandaBuscada, idx *motor.IndiceDeTexto, rutas []string, turnos []turno, faltan []string) {
	op := motor.OpcionesBusquedaIndice{
		DistinguirMayusculas: t.exacta,
		PalabraCompleta:      t.entera,
	}
	claves, huellas, enCache, todoEnCache := comprobarCacheDeTurnos(idx, abierto, turnos)
	if todoEnCache {
		d.resolverDesdeCache(p, t, idx, rutas, turnos, faltan, claves, enCache, op)
		return
	}
	var mu sync.Mutex
	var cambiado atomic.Bool
	var sig atomic.Int64
	var g sync.WaitGroup
	for range buscadosALaVez {
		g.Go(func() {
			for !t.parar.Load() && ctx.Err() == nil {
				i := int(sig.Add(1)) - 1
				if i >= len(turnos) {
					return
				}
				z, offsets, err := buscarTurnoEnIndice(ctx, abierto, turnos[i], claves[i], huellas[i], enCache[i], idx, &mu, &cambiado, t.consulta, op)
				fyne.DoAndWait(func() { t.poner(p, i, z, offsets, err) })
			}
		})
	}
	g.Wait()
	if !t.parar.Load() && purgarAusentesEnAlcance(idx, rutas, turnos, faltan) > 0 {
		cambiado.Store(true)
	}
	fyne.Do(func() {
		if cambiado.Load() {
			p.guardarIndiceTexto(idx)
		}
		t.acabada = true
		t.alCambiar()
		p.avisarRed()
	})
}

func comprobarCacheDeTurnos(idx *motor.IndiceDeTexto, abierto *Documento, turnos []turno) (claves, huellas []string, enCache []*motor.DocIndexado, todoEnCache bool) {
	claves = make([]string, len(turnos))
	huellas = make([]string, len(turnos))
	enCache = make([]*motor.DocIndexado, len(turnos))
	todoEnCache = len(turnos) > 0
	for i, x := range turnos {
		claves[i] = claveIndiceDeTurno(x)
		huellas[i] = huellaDeTurno(x, abierto)
		if doc, ok := docEnIndice(idx, claves[i], huellas[i]); ok {
			enCache[i] = &doc
		} else {
			todoEnCache = false
		}
	}
	return claves, huellas, enCache, todoEnCache
}

func (d *buscarEnVarios) resolverDesdeCache(p *Pantalla, t *tandaBuscada, idx *motor.IndiceDeTexto, rutas []string, turnos []turno, faltan, claves []string, enCache []*motor.DocIndexado, op motor.OpcionesBusquedaIndice) {
	purgado := purgarAusentesEnAlcance(idx, rutas, turnos, faltan)
	resultados := idx.Buscar(t.consulta, op)
	porRuta := make(map[string]motor.ResultadoIndice, len(resultados))
	for _, r := range resultados {
		porRuta[r.Ruta] = r
	}
	fyne.Do(func() {
		if purgado > 0 {
			p.guardarIndiceTexto(idx)
		}
		for i := range turnos {
			res, hay := porRuta[claves[i]]
			z, offsets := resultadoDeIndice(res, hay, enCache[i].Textos)
			t.poner(p, i, z, offsets, nil)
		}
		t.desdeCache = true
		t.acabada = true
		t.alCambiar()
		p.avisarRed()
	})
}

func buscarTurnoEnIndice(ctx context.Context, abierto *Documento, x turno, clave, huella string, cacheado *motor.DocIndexado, idx *motor.IndiceDeTexto, mu *sync.Mutex, cambiado *atomic.Bool, consulta string, op motor.OpcionesBusquedaIndice) (zonasEncontradas, []int, error) {
	var paginas []string
	if cacheado != nil {
		paginas = cacheado.Textos
	} else {
		var err error
		paginas, err = x.textoPorPagina(ctx, abierto)
		if err != nil {
			return zonasEncontradas{}, nil, err
		}
		mu.Lock()
		if idx.IndexarPaginas(clave, x.nombre(), huella, paginas) {
			cambiado.Store(true)
		}
		mu.Unlock()
	}
	uno := motor.NuevoIndiceDeTexto()
	uno.IndexarPaginas(clave, x.nombre(), huella, paginas)
	resLista := uno.Buscar(consulta, op)
	var res motor.ResultadoIndice
	hay := len(resLista) > 0
	if hay {
		res = resLista[0]
	}
	z, offsets := resultadoDeIndice(res, hay, paginas)
	return z, offsets, nil
}

func claveIndiceDeTurno(t turno) string {
	if t.local != "" {
		return "local:" + filepath.Clean(t.local)
	}
	return t.ruta
}

func huellaDeTurno(t turno, abierto *Documento) string {
	if t.local != "" {
		info, err := os.Stat(t.local)
		if err != nil {
			return ""
		}
		return fmt.Sprintf("local:%d:%d", info.Size(), info.ModTime().UnixNano())
	}
	if abierto != nil && t.ID != "" && t.ID == abierto.ID() {
		f, _ := abierto.paraElMotor()
		sum := sha256.Sum256(f.Datos)
		return fmt.Sprintf("open:%s:%d:%x", t.ID, len(f.Datos), sum[:8])
	}
	return fmt.Sprintf("drive:%s:%d:%d:%d:%s", t.ID, t.Version, t.SizeBytes, t.UpdatedAt.UnixNano(), t.Checksum)
}

func docEnIndice(idx *motor.IndiceDeTexto, clave, huella string) (motor.DocIndexado, bool) {
	if idx == nil || huella == "" {
		return motor.DocIndexado{}, false
	}
	for _, doc := range idx.Documentos {
		if doc.Ruta == clave && doc.Huella == huella {
			return doc, true
		}
	}
	return motor.DocIndexado{}, false
}

func purgarAusentesEnAlcance(idx *motor.IndiceDeTexto, rutasEscritas []string, turnos []turno, faltan []string) int {
	if idx == nil || len(idx.Documentos) == 0 {
		return 0
	}
	carpetas := map[string]bool{}
	for _, r := range rutasEscritas {
		if strings.HasSuffix(r, "/") {
			carpetas[path.Clean(r)] = true
		}
	}
	ausentes := map[string]bool{}
	for _, r := range faltan {
		ausentes[path.Clean(r)] = true
	}
	presentes := map[string]bool{}
	for _, t := range turnos {
		presentes[claveIndiceDeTurno(t)] = true
	}
	conservar := make(map[string]bool, len(idx.Documentos))
	for _, doc := range idx.Documentos {
		if presentes[doc.Ruta] {
			conservar[doc.Ruta] = true
			continue
		}
		if ausentes[doc.Ruta] {
			continue
		}
		if local, esLocal := strings.CutPrefix(doc.Ruta, "local:"); esLocal {
			if _, err := os.Stat(local); err == nil {
				conservar[doc.Ruta] = true
			}
			continue
		}
		if !carpetas[path.Dir(doc.Ruta)] {
			conservar[doc.Ruta] = true
		}
	}
	return idx.PurgarAusentes(conservar)
}

func resultadoDeIndice(res motor.ResultadoIndice, hay bool, textos []string) (zonasEncontradas, []int) {
	var z zonasEncontradas
	for i, txt := range textos {
		if strings.TrimSpace(txt) == "" {
			z.SinTexto = append(z.SinTexto, i)
		}
	}
	if !hay {
		return z, nil
	}
	z.Coincidencias = make([]ZonaEncontrada, len(res.Coincidencias))
	offsets := make([]int, len(res.Coincidencias))
	acum := 0
	for i, c := range res.Coincidencias {
		z.Coincidencias[i] = ZonaEncontrada{Pagina: c.Pagina, Texto: c.Extracto}
		offsets[i] = acum
		acum += max(1, c.Ocurrencias)
	}
	return z, offsets
}

// empezar dice si se sigue, y para la búsqueda de antes.
func (d *buscarEnVarios) empezar(turnos []turno, faltan []string) bool {
	a, t := d.a, d.tanda
	if a.fallo = a.p.porQueNoSeEmpieza(len(turnos), len(faltan)); a.fallo != "" {
		d.tanda = nil
		d.alDia()
		return false
	}
	if antes := a.p.enVarios; antes != nil {
		antes.parar.Store(true)
	}
	a.p.enVarios = t
	t.total, t.docs = len(turnos), make([]*docBuscado, len(turnos), len(turnos)+len(faltan))
	for _, r := range faltan {
		t.docs = append(t.docs, &docBuscado{nombre: r, mal: a.t("pdf.error.download")})
	}
	// Dos «acta.pdf» de dos carpetas se distinguen por su ruta.
	carpetas := map[string]bool{}
	for _, x := range turnos {
		if x.local == "" {
			carpetas[path.Dir(x.ruta)] = true
		}
	}
	for i, x := range turnos {
		t.docs[i] = &docBuscado{nombre: x.nombre(), ruta: x.ruta, local: x.local}
		if len(carpetas) > 1 && x.local == "" {
			t.docs[i].nombre = x.ruta
		}
	}
	t.alCambiar()
	return true
}

// buscar es la petición del buscador sobre uno. El abierto se lee con su contraseña; los
// demás, sin ninguna: el que la pide se dice.
func (t turno) buscar(ctx context.Context, abierto *Documento, b busqueda) (r zonasEncontradas, err error) {
	ctx, parar := context.WithTimeout(ctx, plazo)
	defer parar()
	if t.local == "" && t.ID == abierto.ID() {
		err = abierto.Leer(ctx, "/pdf/edit", b.peticion(), &r)
		return r, err
	}
	doc, err := t.traer(ctx, abierto.pdf)
	if err != nil {
		return r, err
	}
	dicho, err := abierto.pdf.Motor(ctx, "/pdf/edit", b.peticion(), nil, doc)
	if err == nil {
		err = json.Unmarshal(dicho.Datos, &r)
	}
	return r, err
}

// textoPorPagina extrae el texto limpio por página para el índice de texto completo.
func (t turno) textoPorPagina(ctx context.Context, abierto *Documento) ([]string, error) {
	ctx, parar := context.WithTimeout(ctx, plazo)
	defer parar()
	if t.local == "" && t.ID == abierto.ID() {
		doc, clave := abierto.paraElMotor()
		return abierto.pdf.TextoPorPagina(ctx, doc, clave)
	}
	doc, err := t.traer(ctx, abierto.pdf)
	if err != nil {
		return nil, err
	}
	return abierto.pdf.TextoPorPagina(ctx, doc, "")
}

func (t *tandaBuscada) poner(p *Pantalla, i int, r zonasEncontradas, offsets []int, err error) {
	x := t.docs[i]
	x.total, x.hayMas, x.sinTexto = len(r.Coincidencias), r.HayMas, len(r.SinTexto)
	n := min(x.total, maxResultados)
	x.hallazgos = slices.Clone(r.Coincidencias[:n])
	if len(offsets) >= n {
		x.offsets = slices.Clone(offsets[:n])
	} else {
		x.offsets = nil
	}
	for j := range x.hallazgos {
		x.hallazgos[j].Zonas = nil // aquí no se enseñan, y son lo que más ocupa
	}
	if err != nil {
		x.mal = p.mensajeDeError(err, "pdf.search.failed")
	}
	t.van++
	t.alCambiar()
}

// cerrar a medias es parar: lo encontrado no se pierde.
func (d *buscarEnVarios) cerrar() {
	if d.tanda.acabada {
		d.a.cerrar()
		return
	}
	d.tanda.parar.Store(true)
	d.a.rehacer()
}

// ---- Lo encontrado ----

func (d *buscarEnVarios) encontrado(ancho float32) fyne.CanvasObject {
	a, t := d.a, d.tanda
	parrafo := func(texto string, peso ui.Peso) fyne.CanvasObject {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		return ui.NuevoParrafo(texto, tema.TextoSM, peso, "text", v).A(ancho)
	}
	d.pieDeTanda(t.acabada, t.parar.Load(), d.cerrar, func() {
		d.tanda, d.lista, a.fallo = nil, nil, ""
		a.rehacer()
	})
	var partes []fyne.CanvasObject
	con, sin, hallados := t.repartidos()
	switch {
	case d.subiendo:
		partes = append(partes, parrafo(a.t("pdf.working"), ui.Normal))
	case t.acabada:
		partes = append(partes, parrafo(a.p.tv("pdf.many.done", i18n.Vars{"n": hallados, "docs": len(con), "total": t.van}), ui.Medio))
		if n := len(slices.DeleteFunc(slices.Concat(con, sin), func(x *docBuscado) bool { return !x.incompleto() })); n > 0 {
			partes = append(partes, parrafo(a.p.tv("pdf.many.unread", i18n.Vars{"n": n}), ui.Normal))
		}
		if quedan := t.total - t.van; quedan > 0 {
			partes = append(partes, parrafo(a.p.tv("pdf.actions.stopped", i18n.Vars{"n": quedan}), ui.Normal))
		}
		if t.desdeCache {
			partes = append(partes, textoDeDialogo(a.t("pdf.index.fromCache"), ancho))
		}
	default:
		texto, hecho := a.t("pdf.working"), -1.0
		if t.total > 0 {
			texto, hecho = a.p.tv("find.position", i18n.Vars{"index": t.van, "total": t.total}), float64(t.van)/float64(t.total)
		}
		partes = append(partes, parrafo(texto, ui.Normal),
			container.New(anchoFijo{ancho: ancho}, ui.NuevaBarraProgreso(a.t("pdf.many.title"), hecho)))
	}
	if len(con)+len(sin) > 0 {
		partes = append(partes, d.listaVista(slices.Concat(con, sin), ancho))
	}
	return d.montar(partes...)
}

// repartidos son los documentos con algo, los que no se han podido leer —enteros— y cuántos
// hallazgos hay. El que se ha leído y no tiene nada no sale.
func (t *tandaBuscada) repartidos() (con, sin []*docBuscado, hallados int) {
	for _, x := range t.docs {
		switch {
		case x.total > 0:
			con, hallados = append(con, x), hallados+x.total
		case x.incompleto():
			sin = append(sin, x)
		}
	}
	return con, sin, hallados
}

// listaVista solo tiene pintadas las filas que se ven: puede haber miles.
func (d *buscarEnVarios) listaVista(docs []*docBuscado, ancho float32) fyne.CanvasObject {
	dentro := ancho - 2*(tema.Borde+tema.Espacio(2))
	alto := tema.Texto2XS.Linea + float32(renglonesPorHallazgo(dentro))*tema.TextoXS.Linea + 2*tema.Espacio(1.5)
	if d.lista == nil || d.ancho != ancho {
		d.ancho, d.filas, d.pintada = ancho, nil, map[filaBuscada]fyne.CanvasObject{}
		d.lista = widget.NewList(func() int { return len(d.filas) },
			func() fyne.CanvasObject { return container.New(ui.AltoFijo(alto)) },
			func(i widget.ListItemID, o fyne.CanvasObject) {
				if c, ok := o.(*fyne.Container); ok && i < len(d.filas) {
					c.Objects = []fyne.CanvasObject{d.fila(d.filas[i])}
					c.Refresh()
				}
			})
		// Con el foco en la lista, Espacio es pulsar la fila señalada.
		d.lista.OnSelected = func(i widget.ListItemID) {
			d.lista.UnselectAll()
			if f, ok := d.fila(d.filas[i]).(*filaResultado); ok && f.AlPulsar != nil {
				f.AlPulsar()
			}
		}
		d.enCaja = ui.EnvolverLista(d.lista)
	}
	for i, f := range d.filas {
		if f.cual < 0 {
			d.lista.SetItemHeight(i, alto) // la que ahora ocupe ese sitio puede no ser un documento
		}
	}
	d.filas = d.filas[:0]
	var todo float32
	for _, x := range docs {
		cabeza := filaBuscada{x, -1}
		suyo := d.fila(cabeza).MinSize().Height
		d.lista.SetItemHeight(len(d.filas), suyo)
		d.filas = append(d.filas, cabeza)
		for i := range x.hallazgos {
			d.filas = append(d.filas, filaBuscada{x, i})
		}
		todo += suyo + float32(len(x.hallazgos))*alto
	}
	d.lista.Refresh()
	if c := d.lienzo(); c != nil {
		todo = min(todo, c.Size().Height/2)
	}
	return container.New(anchoFijo{ancho: ancho}, nuevoRecuadroSobre("surface-raised", container.New(ui.AltoFijo(todo), d.enCaja)))
}

// renglonesPorHallazgo: a lo ancho, lo que rodea a un hallazgo cabe en uno.
func renglonesPorHallazgo(ancho float32) int {
	if ancho < 30*tema.Rem {
		return 2
	}
	return 1
}

// fila es la de ese sitio, siempre la misma: rehecha perdería el foco.
func (d *buscarEnVarios) fila(x filaBuscada) fyne.CanvasObject {
	if o := d.pintada[x]; o != nil {
		return o
	}
	ancho := d.ancho - 2*(tema.Borde+tema.Espacio(2))
	if x.cual < 0 {
		d.pintada[x] = d.cabecera(x.doc, ancho)
		return d.pintada[x]
	}
	a, z := d.a, x.doc.hallazgos[x.cual]
	var donde []string
	if z.Pagina >= 0 {
		donde = append(donde, a.p.tv("pdf.page.n", i18n.Vars{"n": z.Pagina + 1}))
	}
	if z.Marcador != nil {
		donde = append(donde, a.t("pdf.panel.outline"))
	}
	if z.Comentario != nil {
		donde = append(donde, a.t("pdf.panel.comments"))
	}
	var abrir func()
	if a.p.AlAbrirRuta != nil {
		abrir = func() { d.abrir(x) }
	}
	f := nuevaFilaResultado(strings.Join(donde, " · "), z, ancho, abrir)
	f.parr.Recortado(renglonesPorHallazgo(ancho))
	f.actual, f.alMover = x == d.tanda.ultima, func(paso int) { d.moverse(x, paso) }
	d.pintada[x] = f
	return f
}

// moverse lleva el foco al hallazgo siguiente o al anterior.
func (d *buscarEnVarios) moverse(x filaBuscada, paso int) {
	for i := slices.Index(d.filas, x) + paso; i >= 0 && i < len(d.filas); i += paso {
		if f, ok := d.fila(d.filas[i]).(*filaResultado); ok {
			d.lista.ScrollTo(i)
			if c := d.lienzo(); c != nil {
				c.Focus(f)
			}
			return
		}
	}
}

func (d *buscarEnVarios) lienzo() fyne.Canvas {
	return fyne.CurrentApp().Driver().CanvasForObject(d.a.p.raiz)
}

// cabecera es el nombre de un documento, cuántos hay en él y lo que haya que decir.
func (d *buscarEnVarios) cabecera(x *docBuscado, ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	hueco := tema.Espacio(2)
	var fila []fyne.CanvasObject
	if x.incompleto() {
		fila = append(fila, container.NewGridWrap(fyne.NewSquareSize(iconos.TallaSM), iconos.Trazo(iconos.Aviso, iconos.TallaSM, "warning-text", v).Objeto()))
		ancho -= iconos.TallaSM + hueco
	}
	nombre := x.nombre
	if x.total > 0 {
		nombre += " · " + strconv.Itoa(x.total)
	}
	notas := d.notas(x)
	texto := make([]fyne.CanvasObject, 0, 1+len(notas))
	texto = append(texto, ui.NuevoParrafo(nombre, tema.TextoSM, ui.Medio, "text", v).A(ancho))
	for _, nota := range notas {
		texto = append(texto, textoDeDialogo(nota, ancho))
	}
	fila = append(fila, container.New(ui.Columna{}, texto...))
	c := &cabeceraBuscada{dentro: container.New(ui.Margen{Arr: tema.Espacio(3), Abj: tema.Espacio(1)}, container.New(ui.Fila{Hueco: hueco}, fila...))}
	c.ExtendBaseWidget(c)
	return c
}

func (d *buscarEnVarios) notas(x *docBuscado) (out []string) {
	p := d.a.p
	if x.mal != "" {
		out = append(out, x.mal)
	}
	if x.sinTexto > 0 {
		out = append(out, p.tv("pdf.redactSearch.scanned", i18n.Vars{"n": x.sinTexto}))
	}
	if x.hayMas {
		out = append(out, p.t("pdf.search.more"))
	}
	if len(x.hallazgos) < x.total {
		out = append(out, p.tv("pdf.comments.showing", i18n.Vars{"n": len(x.hallazgos), "total": x.total}))
	}
	if x.total > 0 && x.local != "" {
		out = append(out, p.t("pdf.attachments.openHint"))
	}
	return out
}

// abrir enseña ese hallazgo en su documento, preguntando antes si hay algo sin guardar en el
// que se ve.
func (d *buscarEnVarios) abrir(x filaBuscada) {
	p := d.a.p
	if d.subiendo || p.doc == nil {
		return
	}
	if x.doc.ruta == p.doc.Ruta() {
		d.tanda.ultima = x
		d.a.cerrar()
		if x.cual >= 0 && x.cual < len(x.doc.hallazgos) && x.doc.hallazgos[x.cual].Pagina >= 0 {
			p.IrA(x.doc.hallazgos[x.cual].Pagina + 1)
		}
		p.buscarEsto(d.tanda.busqueda, x.doc.offsetDe(x.cual))
		return
	}
	if !p.PreguntarSiHayRespuestas(func() { d.abrirOtro(x) }) {
		d.abrirOtro(x)
	}
}

func (d *buscarEnVarios) abrirOtro(x filaBuscada) {
	p, doc := d.a.p, x.doc
	if doc.ruta != "" {
		d.tanda.ultima = x
		d.a.cerrar()
		pag := 0
		if x.cual >= 0 && x.cual < len(doc.hallazgos) && doc.hallazgos[x.cual].Pagina >= 0 {
			pag = doc.hallazgos[x.cual].Pagina + 1
		}
		p.buscarEn = &porBuscar{busqueda: d.tanda.busqueda, ruta: doc.ruta, cual: doc.offsetDe(x.cual), pagina: pag}
		p.AlAbrirRuta(doc.ruta)
		return
	}
	d.subiendo, d.a.fallo = true, ""
	d.a.rehacer()
	pdf, ctx := p.doc.pdf, p.ctx
	go func() {
		ctx, parar := context.WithTimeout(ctx, plazo)
		defer parar()
		var copia *Documento
		f, err := turno{local: doc.local}.traer(ctx, pdf)
		if err == nil {
			copia, err = SubirYAbrir(ctx, pdf, filepath.Base(doc.local), f.Datos)
		}
		//nolint:contextcheck // el que se abre vive lo que la ventana, no lo que esta subida.
		fyne.Do(func() {
			defer p.avisarRed()
			d.subiendo = false
			if err != nil {
				d.a.fallo = p.t("pdf.open.failed")
			} else {
				doc.ruta = copia.Ruta()
			}
			d.alDia()
			if err == nil && d.a.abierto() {
				d.abrirOtro(x)
			}
		})
	}()
}

// cabeceraBuscada es la fila de un documento. El puntero no la señala: no se pulsa.
type cabeceraBuscada struct {
	widget.BaseWidget
	dentro fyne.CanvasObject
}

func (c *cabeceraBuscada) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(c.dentro)
}

func (c *cabeceraBuscada) Tapped(*fyne.PointEvent)        {}
func (c *cabeceraBuscada) MouseIn(*desktop.MouseEvent)    {}
func (c *cabeceraBuscada) MouseMoved(*desktop.MouseEvent) {}
func (c *cabeceraBuscada) MouseOut()                      {}

var (
	_ desktop.Hoverable = (*cabeceraBuscada)(nil)
	_ fyne.Tappable     = (*cabeceraBuscada)(nil)
)
