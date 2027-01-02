// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// «Ir a» (Ctrl/⌘+P o +O), el AbrirRapido.tsx de la web: escribir el nombre de un cuaderno
// o de una nota, flechas e Intro, sin tocar el ratón. Los cuadernos y las notas del
// cuaderno abierto salen al instante; las de los demás, de la búsqueda del servicio (solo
// las indexables, las mismas que encuentra el buscador).

// OpcionIrA es una fila de «Ir a».
type OpcionIrA struct {
	Cuaderno bool
	ID       string
	// EnCuaderno es el cuaderno de una nota (el propio, en un cuaderno).
	EnCuaderno string
	Titulo     string
	Detalle    string
	// Reciente: sale por ser de lo último abierto, no por el nombre.
	Reciente bool
	// Crear es la última fila: una nota nueva con lo escrito por título (`Titulo`), que caerá
	// en `Detalle`.
	Crear bool
}

// opcionesRecientes es lo último abierto, que es lo que «Ir a» ofrece antes de escribir nada.
// Con el nombre de AHORA si se conoce, y sin lo que ya no está en el árbol ni el sitio en el
// que se está (`aqui`).
func opcionesRecientes(recientes []Reciente, cuadernos []Cuaderno, notas []Nota, sinTitulo string, aqui lugar) []OpcionIrA {
	var out []OpcionIrA
	for _, r := range recientes {
		i := slices.IndexFunc(cuadernos, func(c Cuaderno) bool { return c.ID == r.Cuaderno })
		if i < 0 || len(out) == recientesEnIrA || (lugar{r.Cuaderno, r.Nota}) == aqui {
			continue
		}
		if r.Nota == "" {
			out = append(out, OpcionIrA{Cuaderno: true, ID: r.Cuaderno, EnCuaderno: r.Cuaderno, Titulo: cuadernos[i].Titulo, Reciente: true})
			continue
		}
		titulo := r.Titulo
		if k := slices.IndexFunc(notas, func(n Nota) bool { return n.ID == r.Nota }); k >= 0 && notas[k].Titulo != "" {
			titulo = notas[k].Titulo
		}
		out = append(out, OpcionIrA{ID: r.Nota, EnCuaderno: r.Cuaderno, Titulo: cmp.Or(titulo, sinTitulo), Detalle: cuadernos[i].Titulo, Reciente: true})
	}
	return out
}

// Los topes de AbrirRapido.tsx.
const (
	maxIrA          = 8
	minimoRemotoIrA = 2
	esperaIrA       = 200 * time.Millisecond
)

// opcionesIrA son las filas para una consulta: los cuadernos, luego las notas del
// cuaderno abierto y al final las que trae la búsqueda, sin repetir.
func opcionesIrA(q string, cuadernos []Cuaderno, notas []Nota, remotas []api.NoteHit, sinTitulo string) []OpcionIrA {
	nombre := map[string]string{}
	var out []OpcionIrA
	for _, c := range cuadernos {
		nombre[c.ID] = c.Titulo
	}
	for _, c := range cuadernos {
		if len(out) < maxIrA && buscar.Contiene(c.Titulo, q) {
			out = append(out, OpcionIrA{Cuaderno: true, ID: c.ID, EnCuaderno: c.ID, Titulo: c.Titulo})
		}
	}
	vistas := map[string]bool{}
	locales := 0
	for _, n := range notas {
		titulo := cmp.Or(n.Titulo, principioDoc(n.Doc, 60), sinTitulo)
		if locales == maxIrA || (n.Cifrada && n.Contenido == "") || !buscar.Contiene(titulo, q) {
			continue
		}
		vistas[n.ID] = true
		locales++
		out = append(out, OpcionIrA{ID: n.ID, EnCuaderno: n.Cuaderno, Titulo: titulo, Detalle: nombre[n.Cuaderno]})
	}
	remotos := 0
	for _, h := range remotas {
		if remotos == maxIrA || vistas[h.ID] {
			continue
		}
		remotos++
		out = append(out, OpcionIrA{ID: h.ID, EnCuaderno: h.NotebookID, Titulo: cmp.Or(h.Title, sinTitulo), Detalle: h.Notebook})
	}
	return out
}

// opcionesDeIrA es lo que ofrece ahora: con algo escrito, lo que se llama así; sin nada, lo
// último abierto delante de lo demás.
func (p *Pantalla) opcionesDeIrA(q string, remotas []api.NoteHit) []OpcionIrA {
	sinTitulo := p.tr.T("note.new", nil)
	todas := opcionesIrA(q, p.cuadernos, p.notas, remotas, sinTitulo)
	if q != "" {
		return todas
	}
	// Dónde se está, que no se ofrece: fuera del árbol, elegir una nota no es estar en ella.
	aqui := lugar{}
	if p.vista == VistaCuaderno {
		aqui.cuaderno = p.activo.ID
		if p.activo.Vista == VistaArbol {
			aqui.nota = p.lienzo.Seleccionada
		}
	}
	ultimas := opcionesRecientes(p.recuerdos.recientes, p.cuadernos, p.notas, sinTitulo, aqui)
	return append(ultimas, slices.DeleteFunc(todas, func(o OpcionIrA) bool {
		return slices.ContainsFunc(ultimas, func(u OpcionIrA) bool { return u.ID == o.ID })
	})...)
}

// creaEnElAbierto dice si la nota que se crea desde «Ir a» cae en el cuaderno abierto. Si no se
// puede escribir en él, o está cerrado con su clave, va al día de hoy.
func (p *Pantalla) creaEnElAbierto() bool {
	return p.puedeEscribir() && !p.bloqueado && !esProvisional(p.activo.ID)
}

// crearDesdeIrA crea la nota con ese título y la abre lista para escribir. `cerrar` se llama
// solo si ha salido: con un fallo, el diálogo se queda con lo escrito.
func (p *Pantalla) crearDesdeIrA(titulo string, cerrar func()) {
	if p.creando {
		return // el segundo Intro sobre la misma fila
	}
	in := api.NoteInput{Kind: "text", Title: titulo}
	if p.creaEnElAbierto() {
		cuaderno := p.activo.ID
		p.lanzar(func() error {
			return p.crearNota(in, cuaderno, "", nil, func(n Nota) {
				cerrar()
				p.sinFiltros() // recién creada, un filtro puesto la escondería
				p.vista, p.lote, p.fueraDelTablero = VistaCuaderno, nil, true
				p.llegarA(n.ID)
				p.abrirNota(n.ID)
				p.abrirEditor(n)
			})
		})
		return
	}
	hoy := time.Now()
	p.creando = true
	p.iniciar(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		var n api.Note
		nb, err := p.svc.DailyNotebook(ctx, hoy.Format(time.DateOnly), i18n.FormatDateLong(p.loc, hoy), true)
		if err == nil {
			n, err = p.svc.CreateNote(ctx, nb.ID, baseNueva(in, 0).ConClientID(nuevoClientID()))
		}
		p.enHilo(func() {
			p.creando = false
			if err != nil {
				p.fallo("note.saveFailed", err)
				return
			}
			cerrar()
			p.sinFiltros()
			p.abrirCuaderno(DeCuaderno(nb))
			p.lienzo.Seleccionada, p.fueraDelTablero, p.escribirAlLlegar = n.ID, true, n.ID
			p.llegarA(n.ID)
			p.iniciar(p.cargarCuadernos)
		})
	})
}

// conCrear son las opciones y, al final, crear la nota que se llame así. Sin nombre o sin red no
// se ofrece.
func (p *Pantalla) conCrear(nombre string, remotas []api.NoteHit) []OpcionIrA {
	ops := p.opcionesDeIrA(nombre, remotas)
	if nombre == "" || p.svc == nil || !p.hayRed() {
		return ops
	}
	donde := p.tr.T("daily.today", nil)
	if p.creaEnElAbierto() {
		donde = cmp.Or(p.activo.Titulo, p.tr.T("notebook.untitled", nil))
	}
	return append(ops, OpcionIrA{Crear: true, Titulo: nombre, Detalle: donde})
}

// abrirIrA abre el diálogo.
//
//nolint:gocognit,gocyclo // el campo, las filas, la activa y lo que llega del servidor son un único diálogo.
func (p *Pantalla) abrirIrA() {
	if p.win == nil {
		return
	}
	v, t := p.variante(), p.tr.T
	campo := ui.NuevaEntrada(t("quickOpen.placeholder", nil))
	campo.Rotulo = t("quickOpen.placeholder", nil)
	lista := container.NewStack()
	var (
		d       *ui.Dialogo
		q       string
		idx     int
		remotas []api.NoteHit
		vuelta  int
		reloj   *time.Timer
		// estado es lo que dice la línea de debajo: que se está buscando, que ha fallado o nada.
		estado string
	)
	filas := func() []OpcionIrA { return p.conCrear(strings.TrimSpace(q), remotas) }
	elegir := func(o OpcionIrA) {
		if o.Crear {
			p.crearDesdeIrA(o.Titulo, func() { d.Cerrar() })
			return
		}
		if reloj != nil {
			reloj.Stop()
		}
		vuelta++
		d.Cerrar()
		if i := slices.IndexFunc(p.cuadernos, func(c Cuaderno) bool { return o.Cuaderno && c.ID == o.ID }); i >= 0 {
			p.vista = VistaCuaderno
			p.abrirCuaderno(p.cuadernos[i])
		} else if !o.Cuaderno {
			p.abrirResultado(api.NoteHit{ID: o.ID, NotebookID: o.EnCuaderno})
		}
	}
	var pintar func()
	pintar = func() {
		ops := filas()
		idx = max(min(idx, len(ops)-1), 0)
		var cuerpo []fyne.CanvasObject
		if len(ops) > 0 || estado == "" {
			cuerpo = append(cuerpo, p.filasIrA(ops, idx, q, elegir, func(i int) { idx = i; pintar() }, v))
		}
		switch estado {
		case "search.searching":
			cuerpo = append(cuerpo, container.New(ui.Fila{Hueco: tema.Espacio(2)}, ui.NuevaRueda(GlifoAccion, "text-muted", v),
				lineaTok(t(estado, nil), tema.TextoSM, ui.Normal, "text-muted", v)))
		case "search.failed":
			cuerpo = append(cuerpo, ui.NuevoParrafo(t(estado, nil), tema.TextoSM, ui.Normal, "danger-text", v))
		}
		lista.Objects = []fyne.CanvasObject{container.New(ui.Columna{Hueco: tema.Espacio(2)}, cuerpo...)}
		lista.Refresh()
		if d != nil {
			d.Recolocar()
		}
	}
	campo.AlCambiar(func(s string) {
		q, idx = s, 0
		if reloj != nil {
			reloj.Stop()
		}
		vuelta++
		remotas, estado = nil, ""
		consulta := strings.TrimSpace(s)
		if len([]rune(consulta)) >= minimoRemotoIrA && p.svc != nil && p.hayRed() {
			mia := vuelta
			estado = "search.searching"
			reloj = time.AfterFunc(esperaIrA, func() {
				ctx, cancelar := p.ctx()
				defer cancelar()
				r, err := p.svc.Search(ctx, consulta, maxIrA, false)
				p.enHilo(func() {
					if mia != vuelta {
						return
					}
					remotas, estado = r, ""
					if err != nil {
						estado = "search.failed"
					}
					pintar()
				})
			})
		}
		pintar()
	})
	campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		switch k.Name {
		case fyne.KeyDown:
			idx = min(idx+1, len(filas())-1)
		case fyne.KeyUp:
			idx = max(idx-1, 0)
		case fyne.KeyReturn, fyne.KeyEnter:
			if ops := filas(); idx < len(ops) {
				elegir(ops[idx])
			}
			return true
		default:
			return false
		}
		pintar()
		return true
	}
	pintar()
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(2)}, campo, lista,
		lineaTok(t("quickOpen.hint", nil), tema.TextoXS, ui.Normal, "text-subtle", v))
	d = ui.NuevoDialogo(t("quickOpen.title", nil), cuerpo).Con(ui.DialogoSM, nil)
	p.mostrar(d)
	p.win.Canvas().Focus(campo)
}

// filasIrA son las filas, con el rótulo de su grupo al cambiar de tipo: `rounded-md border
// p-1`, filas `px-2 py-1.5 text-sm gap-2.5`, la activa en `bg-selected`.
func (p *Pantalla) filasIrA(ops []OpcionIrA, activa int, q string, elegir func(OpcionIrA), encima func(int), v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	if len(ops) == 0 {
		return lineaTok(t("quickOpen.empty", nil), tema.TextoSM, ui.Normal, "text-muted", v)
	}
	var filas []fyne.CanvasObject
	for i, o := range ops {
		if o.Crear {
			nombre := t("quickOpen.create", i18n.Vars{"name": o.Titulo})
			filas = append(filas, filaIrA(nombre, Icono(iconos.Mas, GlifoLista, "text-muted", v), ui.NuevoParrafo(nombre, tema.TextoSM, ui.Normal, "text", v).Recortado(1),
				o, i == activa, elegir, func() { encima(i) }, v))
			continue
		}
		if i == 0 || ops[i-1].Reciente != o.Reciente || !o.Reciente && ops[i-1].Cuaderno != o.Cuaderno {
			clave := "quickOpen.notes"
			switch {
			case o.Reciente:
				clave = "quickOpen.recent"
			case o.Cuaderno:
				clave = "quickOpen.notebooks"
			}
			filas = append(filas, container.New(ui.Margen{Izq: tema.Espacio(2), Arr: tema.Espacio(1.5), Abj: tema.Espacio(0.5)},
				lineaTok(t(clave, nil), tema.TextoXS, ui.Normal, "text-subtle", v)))
		}
		glifo := NotaD
		if o.Cuaderno {
			glifo = CuadernoD
		}
		filas = append(filas, filaIrA(o.Titulo, Glifo(glifo, GlifoLista, "text-muted", v),
			ui.NuevoParrafo(o.Titulo, tema.TextoSM, ui.Normal, "text", v).Recortado(1).Resaltando(q, colorResalte(v)),
			o, i == activa, elegir, func() { encima(i) }, v))
	}
	marco := canvas.NewRectangle(tema.Color("surface-raised", v))
	marco.StrokeColor, marco.StrokeWidth, marco.CornerRadius = tema.Color("border", v), tema.Borde, tema.RadioMD
	return container.NewStack(marco,
		container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1), Arr: tema.Espacio(1), Abj: tema.Espacio(1)},
			container.New(ui.Columna{}, filas...)))
}

// filaIrA es una fila: el glifo, el texto y a la derecha, en gris, dónde está.
func filaIrA(rotulo string, glifo, texto fyne.CanvasObject, o OpcionIrA, activa bool, elegir func(OpcionIrA), encima func(), v tema.Variante) fyne.CanvasObject {
	piezas := []fyne.CanvasObject{glifo, texto}
	if o.Detalle != "" {
		piezas = append(piezas, lineaTok(o.Detalle, tema.TextoXS, ui.Normal, "text-subtle", v))
	}
	op := NuevaOpcion(rotulo, container.New(&filaElastica{hueco: tema.Espacio(2.5), elastico: 1}, piezas...), func() { elegir(o) })
	op.PX, op.PY, op.Radio, op.Fila = tema.Espacio(2), tema.Espacio(1.5), tema.Forma("radius-control"), true
	if activa {
		op.Activa, op.FondoActivo = true, tema.Color("selected", v)
	}
	op.AlCambiarEstado(func() {
		if op.Encima() && !activa {
			encima()
		}
	})
	return op
}
