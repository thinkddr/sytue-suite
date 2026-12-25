// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// dialogoEspacio es «Qué ocupa más» y «Buscar duplicados» (`EspacioDialog.tsx`), con las
// cuentas de espacio.go. Nunca borra solo: lo marcado va a la papelera, y tras preguntar.
type dialogoEspacio struct {
	p          *Pantalla
	d          *ui.Dialogo
	duplicados bool

	ficheros []Elemento
	cargando bool
	fallo    bool
	grupos   [][]Elemento
	marcados map[string]bool
	casillas map[string]*ui.Eleccion

	cuerpo *fyne.Container
	sobra  *ui.Parrafo
	enviar *ui.Boton
	ancho  float32
}

// gruposQueSeVen es cuántos grupos de duplicados se pintan, los que más ocupan; solo se
// marca lo que se ve.
const gruposQueSeVen = 100

// pedirEspacio abre el diálogo y recorre el árbol. Se llama en la rutina de la interfaz y
// lo devuelve (para el guardián).
func (p *Pantalla) pedirEspacio(duplicados bool) *dialogoEspacio {
	if p.win == nil || p.svc == nil {
		return nil
	}
	t := func(k string) string { return p.tr.T(k, nil) }
	de := &dialogoEspacio{p: p, duplicados: duplicados, cuerpo: container.NewStack(), ancho: AnchoCuerpoDialogo(ui.DialogoLG, p.explor.Ventana)}
	de.sobra = ui.NuevoParrafo("", tema.TextoBase, ui.SemiNegrita, "text", p.variante())
	de.enviar = ui.NuevoBoton("", de.aLaPapelera).Con(ui.Peligro, ui.TallaMD)
	var contenido fyne.CanvasObject = de.cuerpo
	if !p.enEquipo() {
		vistas := ui.NuevoSegmentado(t("files.menu.space"), []string{t("files.menu.space"), t("files.menu.duplicates")}, func(i int) {
			de.duplicados = i == 1
			de.pintar()
		})
		if duplicados {
			vistas.Elegida = 1
		}
		contenido = container.New(ui.Columna{Hueco: tema.Espacio(4)}, vistas, de.cuerpo)
	}
	de.d = ui.NuevoDialogo(t("files.menu.space"), contenido).Con(ui.DialogoLG, nil)
	de.d.RotuloCerrar = t("ui.close")
	de.cargar()
	de.d.Mostrar(p.win.Canvas())
	return de
}

func (de *dialogoEspacio) cargar() {
	p := de.p
	de.cargando, de.fallo = true, false
	de.pintar()
	p.enSegundoPlano(func() {
		ctx, cancelar := context.WithTimeout(p.vida(), 5*time.Minute)
		defer cancelar()
		raiz, err := p.idCarpeta(ctx, "")
		var todo []Elemento
		if err == nil {
			todo, err = p.recorrerArbol(ctx, raiz, "")
		}
		todo = slices.DeleteFunc(todo, func(el Elemento) bool { return el.Carpeta })
		enHilo(func() {
			de.cargando, de.fallo, de.ficheros = false, err != nil, todo
			de.grupos = DuplicadosDe(todo)
			de.marcados = map[string]bool{}
			for _, g := range de.grupos[:min(len(de.grupos), gruposQueSeVen)] {
				for _, el := range g[1:] {
					de.marcados[el.ID] = true
				}
			}
			de.pintar()
		})
	})
}

func (de *dialogoEspacio) t(k string, vars i18n.Vars) string { return de.p.tr.T(k, vars) }

func (de *dialogoEspacio) pintar() {
	v := de.p.variante()
	conEnviar := false
	var dentro fyne.CanvasObject
	switch {
	case de.cargando:
		r := ui.NuevaRueda(18, "text", v)
		dentro = container.New(ui.Margen{Arr: tema.Espacio(6), Abj: tema.Espacio(6)}, container.New(ui.Fila{Hueco: tema.Espacio(2)}, r,
			lineaTexto(ui.Texto(de.t("files.space.loading", nil), tema.TextoBase, ui.Normal, tema.Color("text-muted", v)), tema.TextoBase)))
	case de.fallo:
		x := ui.NuevoVacioError(de.t("files.space.failed", nil), "")
		x.Accion = ui.NuevoBoton(de.t("files.retry", nil), de.cargar).Con(ui.Secundario, ui.TallaSM)
		dentro = x
	case len(de.ficheros) == 0:
		x := ui.NuevoVacio(de.t("files.space.empty", nil), "")
		x.Ilustracion = ilustracion(iconos.VacioDrive, v)
		dentro = x
	case !de.duplicados:
		dentro = de.reparto(v)
	case len(de.grupos) == 0:
		x := ui.NuevoVacio(de.t("files.duplicates.empty", nil), "")
		x.Ilustracion = ilustracion(iconos.VacioBusqueda, v)
		dentro = x
	default:
		dentro, conEnviar = de.repetidos(v), true
	}
	de.cuerpo.Objects = []fyne.CanvasObject{dentro}
	de.cuerpo.Refresh()
	pie := []fyne.CanvasObject{ui.NuevoBoton(de.t("details.close", nil), func() { de.d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)}
	if conEnviar {
		pie = append(pie, de.enviar)
	}
	de.d.Titulo = de.t("files.menu.space", nil)
	if de.duplicados {
		de.d.Titulo = de.t("files.menu.duplicates", nil)
	}
	de.d.CambiarPie(container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, pie...))
	de.d.Refresh()
	de.d.Recolocar()
}

func (de *dialogoEspacio) apartado(k string, vars i18n.Vars, v tema.Variante) fyne.CanvasObject {
	return lineaTexto(ui.Texto(de.t(k, vars), tema.TextoSM, ui.SemiNegrita, tema.Color("text-muted", v)), tema.TextoSM)
}

// reparto es el total, cuánto lleva cada tipo y los ficheros más grandes.
func (de *dialogoEspacio) reparto(v tema.Variante) fyne.CanvasObject {
	loc := de.p.tr.Locale()
	total, mayores, tipos := RepartoDe(de.ficheros)
	bloques := []fyne.CanvasObject{
		ui.NuevoParrafo(de.t("files.space.total", i18n.Vars{"size": Tamano(loc, total)}), tema.TextoLG, ui.SemiNegrita, "text", v).A(de.ancho),
		de.apartado("files.space.byType", nil, v),
	}
	for _, r := range tipos {
		rotulo := de.t("files.type.other", nil)
		if k, ok := rotuloTipo[r.Tipo]; ok {
			rotulo = de.t(k, nil)
		}
		fraccion := 0.0
		if total > 0 {
			fraccion = float64(r.Bytes) / float64(total)
		}
		bloques = append(bloques, container.New(ui.Columna{Hueco: tema.Espacio(1)},
			container.New(&entreLados{}, ui.Texto(rotulo+" · "+de.t("details.files", i18n.Vars{"count": r.Cuantos}), tema.TextoSM, ui.Normal, tema.Color("text", v)),
				ui.Texto(Tamano(loc, r.Bytes), tema.TextoSM, ui.Normal, tema.Color("text-muted", v))),
			ui.NuevaBarraProgreso(rotulo, fraccion)))
	}
	if len(mayores) > 0 {
		filas := make([]fyne.CanvasObject, 0, len(mayores))
		for i, el := range mayores {
			filas = append(filas, de.fila(el, nil, i > 0, v))
		}
		bloques = append(bloques, de.apartado("files.space.largest", nil, v), listaDialogo(filas, 0, v))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, bloques...)
}

// repetidos son los grupos de ficheros con el mismo contenido, con su casilla cada uno.
func (de *dialogoEspacio) repetidos(v tema.Variante) fyne.CanvasObject {
	bloques := []fyne.CanvasObject{
		ui.NuevoParrafo(de.t("files.duplicates.body", nil), tema.TextoBase, ui.Normal, "text-muted", v).A(de.ancho), de.sobra,
	}
	de.casillas = map[string]*ui.Eleccion{}
	for i, g := range de.grupos {
		if i == gruposQueSeVen {
			bloques = append(bloques, parrafoEn(v, "… +"+strconv.Itoa(len(de.grupos)-gruposQueSeVen), de.ancho))
			break
		}
		filas := make([]fyne.CanvasObject, 0, len(g))
		for j, el := range g {
			c := ui.NuevaCasilla(de.t("files.select", i18n.Vars{"name": el.Ruta}), func(si bool) {
				de.marcados[el.ID] = si
				de.contar()
			})
			c.SinEtiqueta, c.Marcada, c.LadoDedo = true, de.marcados[el.ID], ui.LadoEleccionDedo
			de.casillas[el.ID] = c
			filas = append(filas, de.fila(el, c, j > 0, v))
		}
		bloques = append(bloques, container.New(ui.Columna{Hueco: tema.Espacio(2)},
			de.apartado("files.duplicates.group", i18n.Vars{"count": len(g), "size": Tamano(de.p.tr.Locale(), g[0].Tamano)}, v),
			listaDialogo(filas, 0, v)))
	}
	de.contar()
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, bloques...)
}

// contar pone lo que se ahorraría y apaga la casilla del último de cada grupo: siempre se
// conserva uno.
func (de *dialogoEspacio) contar() {
	var bytes int64
	n := 0
	for _, g := range de.grupos {
		libres := 0
		for _, el := range g {
			if de.marcados[el.ID] {
				bytes += el.Tamano
				n++
			} else {
				libres++
			}
		}
		for _, el := range g {
			c := de.casillas[el.ID]
			if c == nil {
				continue
			}
			if libres == 1 && !de.marcados[el.ID] {
				c.Disable()
			} else {
				c.Enable()
			}
		}
	}
	de.sobra.Texto = de.t("files.duplicates.savings", i18n.Vars{"size": Tamano(de.p.tr.Locale(), bytes)})
	de.sobra.Refresh()
	de.enviar.Texto = de.t("files.duplicates.trash", i18n.Vars{"count": n})
	de.enviar.Inerte = n == 0 || de.p.explor.SinRed()
	de.enviar.Refresh()
}

// fila es un fichero con su sitio, su fecha y lo que ocupa; el botón lo enseña en su
// carpeta.
func (de *dialogoEspacio) fila(el Elemento, casilla *ui.Eleccion, filete bool, v tema.Variante) fyne.CanvasObject {
	loc := de.p.tr.Locale()
	meta := UbicacionDe(de.p.tr, el.Ruta)
	if !el.Modificado.IsZero() {
		meta += " · " + Fecha(loc, el.Modificado)
	}
	ir := ui.NuevoBotonIcono(iconos.DriveCarpeta, de.t("action.showInFolder", nil)+": "+el.Nombre, func() {
		de.d.Cerrar()
		de.p.mostrarEnSuCarpeta(el)
	})
	ir.Lado = ui.SueloTactil(ir.Lado)
	f := &filaDialogo{
		casilla: casilla, tesela: ui.NuevaTeselaTipo(Extension(el.Nombre), false, ladoTeselaDialogo),
		lineas: []lineaFila{
			nuevaLinea(el.Nombre, tema.TextoBase, ui.Medio, "text", v),
			nuevaLinea(meta, tema.TextoSM, ui.Normal, "text-subtle", v),
		},
		derecha: ui.Texto(Tamano(loc, el.Tamano), tema.TextoSM, ui.Normal, tema.Color("text-muted", v)),
		boton:   ir,
	}
	return f.objeto(filete, v)
}

// aLaPapelera pregunta y manda lo marcado a la papelera, con su «Deshacer».
func (de *dialogoEspacio) aLaPapelera() {
	p := de.p
	var sel []Elemento
	for _, g := range de.grupos {
		for _, el := range g {
			if de.marcados[el.ID] {
				sel = append(sel, el)
			}
		}
	}
	if len(sel) == 0 {
		return
	}
	var d *ui.Dialogo
	d = ui.Confirmacion(de.t("files.batch.trashTitle", nil), de.t("ui.cancel", nil), de.t("files.batch.trashCta", nil), true,
		parrafo(p.variante(), de.t("files.batch.trashBody", i18n.Vars{"count": len(sel)})),
		func() { d.Cerrar() },
		func() {
			d.Cerrar()
			de.d.Cerrar()
			p.enSegundoPlano(func() { p.mandarAPapelera(sel) })
		})
	d.RotuloCerrar = de.t("ui.close", nil)
	d.Mostrar(p.win.Canvas())
}

// entreLados pone el primero a la izquierda, recortado si hace falta, y el segundo a la
// derecha: `flex justify-between gap-3` con dos textos de `text-sm`.
type entreLados struct{ completo string }

var _ fyne.Layout = (*entreLados)(nil)

func (e *entreLados) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, tema.TextoSM.Linea)
}

func (e *entreLados) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	uno, _ := objs[0].(*canvas.Text)
	dos, _ := objs[1].(*canvas.Text)
	if uno == nil || dos == nil {
		return
	}
	if e.completo == "" {
		e.completo = uno.Text
	}
	w := ui.Medir(dos.Text, tema.TextoSM, ui.Normal).Width
	ui.Truncar(uno, e.completo, tema.TextoSM, ui.Normal, max(t.Width-w-tema.Espacio(3), 0))
	ui.ColocarTexto(uno, tema.TextoSM, 0, 0)
	ui.ColocarTexto(dos, tema.TextoSM, t.Width-w, 0)
}

// ---- El listado en CSV ----

// exportarCSV deja en Descargas lo que hay en la carpeta abierta —entera, no solo la
// página cargada— o lo que se ve de una búsqueda. Se llama en la rutina de la interfaz.
func (p *Pantalla) exportarCSV() {
	if p.svc == nil {
		return
	}
	e := p.explor
	id, ruta, tipo, orden, visibles := p.carpetaActual(), p.rutaAqui(), e.Tipo, e.Orden, slices.Clone(e.Visibles())
	busqueda := e.EnBusqueda
	nombre := p.tr.T("nav.myDrive", nil)
	if n := len(e.Ruta); n > 0 {
		nombre = e.Ruta[n-1].Nombre
	}
	p.enSegundoPlano(func() {
		ctx, cancelar := context.WithTimeout(p.vida(), 5*time.Minute)
		defer cancelar()
		lista := visibles
		var donde string
		err := error(nil)
		if !busqueda {
			if id, err = p.idCarpeta(ctx, id); err == nil {
				lista, err = p.hijosDe(ctx, id)
			}
			lista = FiltrarPorTipo(lista, tipo)
			Ordenar(lista, orden, p.tr.Locale())
			for i := range lista {
				lista[i].Ruta = strings.TrimSuffix(ruta, "/") + "/" + lista[i].Nombre
			}
		}
		if err == nil {
			var carpeta string
			if carpeta, err = ficheros.Carpeta(); err == nil {
				donde, err = ficheros.Guardar(carpeta, nombre+".csv", strings.NewReader(EscribirTabla(p.tablaDe(lista))))
			}
		}
		if err != nil {
			p.avisar(ui.AvisoPeligro, p.tr.T("files.exportCsv.failed", nil), motivo(err))
			return
		}
		p.avisar(ui.AvisoExito, nombre+".csv", donde)
	})
}

// tablaDe son las filas del listado, con su cabecera: las mismas columnas que en la web.
func (p *Pantalla) tablaDe(lista []Elemento) [][]string {
	t := func(k string) string { return p.tr.T(k, nil) }
	filas := append(make([][]string, 0, len(lista)+1),
		[]string{t("files.col.name"), t("details.type"), t("files.col.size"), t("files.col.modified"), t("files.breadcrumb")})
	for _, el := range lista {
		tipo, tam, fecha := el.Tipo, "", ""
		if el.Carpeta {
			tipo = t("files.folder")
		} else if el.Tamano >= 0 {
			tam = strconv.FormatInt(el.Tamano, 10)
		}
		if !el.Modificado.IsZero() {
			fecha = el.Modificado.UTC().Format(time.RFC3339)
		}
		filas = append(filas, []string{el.Nombre, tipo, tam, fecha, el.Ruta})
	}
	return filas
}
