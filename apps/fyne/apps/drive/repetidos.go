// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"os"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Subir con un nombre que ya está (`RepetidosDialog.tsx`)
//
// Se pregunta ANTES de subir nada: versión nueva del que está, guardar los dos o no
// subirlo, y con la casilla vale para los que quedan. En las unidades de la nube de Sytue
// Office la pregunta es otra (homonimos.go): allí puede haber varios que se llamen igual.

// destinos son los listados de las carpetas a las que se sube, por su ruta desde la de
// partida. Una que se sube y aún no existe no tiene con qué chocar.
type destinos struct {
	p    *Pantalla
	base string
	hay  map[string][]Elemento
}

func (d *destinos) listar(ctx context.Context, dir string) ([]Elemento, error) {
	if els, ok := d.hay[dir]; ok {
		return els, nil
	}
	id := d.base
	if dir != "" {
		padre, nombre := "", dir
		if i := strings.LastIndexByte(dir, '/'); i >= 0 {
			padre, nombre = dir[:i], dir[i+1:]
		}
		arriba, err := d.listar(ctx, padre)
		if err != nil {
			return nil, err
		}
		id = ""
		for _, el := range arriba {
			if el.Carpeta && el.Nombre == nombre {
				id = el.ID
			}
		}
	}
	d.hay[dir] = nil
	if id == "" {
		return nil, nil
	}
	els, err := d.p.hijosDe(ctx, id)
	if err != nil {
		return nil, err
	}
	d.hay[dir] = els
	return els, nil
}

// choques da, para cada entrada, el fichero de su destino que ya se llama igual (nil, no
// hay), y cuántas chocan.
func (d *destinos) choques(ctx context.Context, entradas []Entrada) (choca []*Elemento, cuantas int, err error) {
	choca = make([]*Elemento, len(entradas))
	for i, e := range entradas {
		if e.SoloCarpeta {
			continue
		}
		els, err := d.listar(ctx, strings.Trim(e.Dir, "/"))
		if err != nil {
			return nil, 0, err
		}
		k := slices.IndexFunc(els, func(el Elemento) bool { return !el.Carpeta && el.Nombre == e.nombre() })
		if k >= 0 {
			choca[i] = &els[k]
			cuantas++
		}
	}
	return choca, cuantas, nil
}

// decidirRepetidos pregunta por cada entrada que choca con un fichero de su carpeta de
// destino. Lo que no se quiere subir sale de la lista. Corre fuera de la interfaz.
func (p *Pantalla) decidirRepetidos(carpeta string, entradas []Entrada) ([]Entrada, error) {
	if p.win == nil || p.svc == nil {
		return entradas, nil
	}
	// Un listado largo no cabe en el plazo de una petición.
	ctx, cancelar := context.WithTimeout(p.vida(), 5*time.Minute)
	defer cancelar()
	d := destinos{p: p, hay: map[string][]Elemento{}}
	var choca []*Elemento
	restantes := 0
	base, err := p.idCarpeta(ctx, carpeta)
	if err == nil {
		d.base = base
		choca, restantes, err = d.choques(ctx, entradas)
	}
	if err != nil {
		cerrar(entradas)
		return nil, err
	}
	out := make([]Entrada, 0, len(entradas))
	var paraTodos *decision
	// Lo que ya va en este lote: dos que en el disco se distinguen y en Drive no (la tilde
	// en una pieza y en dos, una barra invertida) no se pisan.
	puestos := map[string]bool{}
	poner := func(e Entrada) {
		dir := strings.Trim(e.Dir, "/")
		if !e.SoloCarpeta && puestos[dir+"/"+e.nombre()] {
			e.Como = nombreLibre(e.nombre(), nombresDe(d.hay[dir]))
		}
		if !e.SoloCarpeta {
			puestos[dir+"/"+e.nombre()] = true
			d.hay[dir] = append(d.hay[dir], Elemento{Nombre: e.nombre()})
		}
		out = append(out, e)
	}
	for i, e := range entradas {
		if choca[i] == nil {
			poner(e)
			continue
		}
		restantes--
		var elegido decision
		if paraTodos != nil {
			elegido = *paraTodos
		} else if elegido = p.preguntarRepetido(e, *choca[i], restantes); elegido.todos {
			paraTodos = &elegido
		}
		switch elegido.que {
		case noSubirlo:
			cerrar([]Entrada{e})
			continue
		case guardarAmbos:
			e.Como = nombreLibre(e.nombre(), nombresDe(d.hay[strings.Trim(e.Dir, "/")]))
		}
		poner(e)
	}
	return out, nil
}

// preguntarRepetido enseña el diálogo y espera a la respuesta. Corre fuera de la interfaz.
func (p *Pantalla) preguntarRepetido(e Entrada, existente Elemento, restantes int) decision {
	listo := make(chan decision, 1)
	enHilo(func() { p.dialogoRepetido(e, existente, restantes, func(d decision) { listo <- d }) })
	return <-listo
}

// dialogoRepetido es la pregunta. Cerrarla de cualquier otra forma es no subir ese. Se
// llama en la rutina de la interfaz.
func (p *Pantalla) dialogoRepetido(e Entrada, existente Elemento, restantes int, decidir func(decision)) {
	v := p.variante()
	t := func(k string, vars i18n.Vars) string { return p.tr.T(k, vars) }
	ancho := AnchoCuerpoDialogo(ui.DialogoMD, p.explor.Ventana)
	var d *ui.Dialogo
	todos, hecho := false, false
	cerrarCon := func(que int) {
		if hecho {
			return
		}
		hecho = true
		d.Cerrar()
		decidir(decision{que: que, todos: todos})
	}
	filas := []fyne.CanvasObject{
		ui.NuevoParrafo(t("files.repeated.body", nil), tema.TextoBase, ui.Normal, "text-muted", v).A(ancho),
		container.New(ui.Columna{Hueco: tema.Espacio(1)},
			ui.NuevoParrafo(t("files.repeated.existing", i18n.Vars{"info": p.tamanoYFecha(existente.Tamano, existente.Modificado)}),
				tema.TextoSM, ui.Normal, "text", v).A(ancho),
			ui.NuevoParrafo(t("files.repeated.incoming", i18n.Vars{"info": p.infoEntrada(e)}),
				tema.TextoSM, ui.Normal, "text", v).A(ancho)),
	}
	if restantes > 0 {
		c := ui.NuevaCasilla(t("files.repeated.all", i18n.Vars{"count": restantes}), func(si bool) { todos = si })
		c.AnchoEtiqueta = ancho - ui.LadoEleccion - ui.HuecoEleccion
		filas = append(filas, c)
	}
	pie := container.New(ui.Fila{Hueco: ui.HuecoPieDialogo},
		ui.NuevoBoton(t("files.repeated.skip", nil), func() { cerrarCon(noSubirlo) }).Con(ui.Fantasma, ui.TallaMD),
		ui.NuevoBoton(t("files.repeated.both", nil), func() { cerrarCon(guardarAmbos) }).Con(ui.Secundario, ui.TallaMD),
		ui.NuevoBoton(t("files.repeated.version", nil), func() { cerrarCon(sustituirlo) }).Con(ui.Primario, ui.TallaMD))
	d = ui.NuevoDialogo(t("files.repeated.title", i18n.Vars{"name": e.nombre()}),
		container.New(ui.Columna{Hueco: tema.Espacio(3)}, filas...)).Con(ui.DialogoMD, pie)
	d.RotuloCerrar = t("ui.close", nil)
	d.AlCerrar = func() { todos = false; cerrarCon(noSubirlo) }
	d.Mostrar(p.win.Canvas())
}

// tamanoYFecha es «12 KB · 3 oct 2026», con lo que se sepa.
func (p *Pantalla) tamanoYFecha(tamano int64, fecha time.Time) string {
	var partes []string
	if tamano >= 0 {
		partes = append(partes, Tamano(p.tr.Locale(), tamano))
	}
	if !fecha.IsZero() {
		partes = append(partes, Fecha(p.tr.Locale(), fecha))
	}
	if len(partes) == 0 {
		return "—"
	}
	return strings.Join(partes, " · ")
}

// infoEntrada es lo mismo de lo que se va a subir.
func (p *Pantalla) infoEntrada(e Entrada) string {
	if e.Flujo != nil {
		return p.tamanoYFecha(e.Tamano, time.Time{})
	}
	if info, err := os.Stat(e.Ruta); err == nil {
		return p.tamanoYFecha(info.Size(), info.ModTime())
	}
	return "—"
}
