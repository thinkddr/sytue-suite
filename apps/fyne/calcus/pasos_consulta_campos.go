// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// Lo que se escribe de cada clase de paso.

var (
	rotuloDePaso = map[string]string{
		consulta.PasoFiltrar: "query.step.filter", consulta.PasoElegir: "query.step.selectCols", consulta.PasoQuitar: "query.step.removeCols",
		consulta.PasoRenombrar: "query.step.rename", consulta.PasoReordenar: "query.step.reorder", consulta.PasoTipo: "query.step.changeType",
		consulta.PasoOrdenar: "query.step.sort", consulta.PasoAgrupar: "common.groupBy", consulta.PasoAnadir: "query.step.addCol",
		consulta.PasoReemplazar: "query.step.replace", consulta.PasoDuplicados: "data.removeDuplicates", consulta.PasoMantener: "query.step.keepRows",
		consulta.PasoQuitarFilas: "query.step.dropRows", consulta.PasoDespivotar: "query.step.unpivot", consulta.PasoPivotar: "query.step.pivot",
		consulta.PasoAnexar: "query.step.append", consulta.PasoCombinar: "query.step.merge",
	}
	rotuloDeOperador = map[string]string{
		"eq": "query.op.eq", "neq": "query.op.ne", "contains": "query.op.contains", "gt": "query.op.gt", "lt": "query.op.lt",
		"between": "query.op.between", "empty": "query.op.empty", "nonempty": "query.op.notEmpty",
	}
	rotuloDeTipo    = map[string]string{"text": "query.type.text", "number": "query.type.number", "date": "query.type.date", "boolean": "query.type.boolean"}
	rotuloDeFuncion = map[string]string{
		"sum": "query.agg.sum", "count": "query.agg.count", "avg": "query.agg.avg", "min": "query.agg.min", "max": "query.agg.max", "first": "query.agg.first",
	}
	rotuloDeUnion = map[string]string{
		"inner": "query.join.inner", "left": "query.join.left", "right": "query.join.right", "full": "query.join.full", "antiLeft": "query.join.antiLeft",
	}
	rotuloDeSentido = map[string]string{"asc": "query.sort.asc", "desc": "query.sort.desc"}
	rotuloDeExtremo = map[string]string{"first": "query.rows.first", "last": "query.rows.last"}
)

func pideValor(op string) bool { return op != "empty" && op != "nonempty" }

// pasoNuevo es el paso con el que se empieza al elegir su clase (`defaultStep`): la primera
// columna y, para anexar o combinar, la primera de las otras tablas. Los nombres de columna
// que propone son los de la web, que los tiene en español.
func pasoNuevo(clase string, cols, otras []string) consulta.Paso {
	en := func(l []string, i int) string {
		if i < len(l) {
			return l[i]
		}
		return ""
	}
	p, primera := consulta.Paso{Clase: clase}, en(cols, 0)
	switch clase {
	case consulta.PasoFiltrar:
		p.Columna, p.Op, p.Valor = primera, "eq", new(string)
	case consulta.PasoReordenar:
		p.Columnas = slices.Clone(cols)
	case consulta.PasoRenombrar:
		p.Columna, p.Nombre = primera, primera
	case consulta.PasoTipo:
		p.Columna, p.Tipo = primera, "text"
	case consulta.PasoOrdenar:
		p.Por = []consulta.Orden{{Columna: primera, Dir: "asc"}}
	case consulta.PasoAgrupar:
		if primera != "" {
			p.Columnas = []string{primera}
		}
		p.Agregados = []consulta.Agregado{{Funcion: "count", Como: "recuento"}}
	case consulta.PasoAnadir:
		p.Nombre = "personalizada"
	case consulta.PasoReemplazar:
		p.Columna = primera
	case consulta.PasoMantener:
		p.Extremo, p.Cuenta = "first", 10
	case consulta.PasoQuitarFilas:
		p.Extremo, p.Cuenta = "first", 1
	case consulta.PasoDespivotar:
		p.Atributo, p.Valores = "Atributo", "Valor"
	case consulta.PasoPivotar:
		p.Clave, p.Valores, p.Funcion = primera, primera, "sum"
		if len(cols) > 1 {
			p.Valores = cols[1]
		}
	case consulta.PasoAnexar:
		p.De = en(otras, 0)
	case consulta.PasoCombinar:
		p.De, p.Union, p.Pares = en(otras, 0), "left", []consulta.Par{{Izquierda: primera}}
	}
	return p
}

// copiarPaso es una copia que se puede escribir sin tocar el original.
func copiarPaso(p consulta.Paso) consulta.Paso {
	p.Columnas, p.Por, p.Agregados = slices.Clone(p.Columnas), slices.Clone(p.Por), slices.Clone(p.Agregados)
	p.Pares, p.Traer = slices.Clone(p.Pares), slices.Clone(p.Traer)
	for _, v := range []**string{&p.Valor, &p.Valor2} {
		if *v != nil {
			s := **v
			*v = &s
		}
	}
	return p
}

// pasoListo dice si se puede guardar (`draftValid`). Paso.Vale descarta al leer las
// agregaciones y los pares a medias; aquí se piden enteros, o desaparecerían sin decirlo.
func pasoListo(p consulta.Paso) bool {
	return p.Vale() && (p.Clase != consulta.PasoPivotar || p.Clave != p.Valores) &&
		!slices.ContainsFunc(p.Agregados, func(a consulta.Agregado) bool { return strings.TrimSpace(a.Como) == "" }) &&
		!slices.ContainsFunc(p.Pares, func(a consulta.Par) bool { return a.Izquierda == "" || a.Derecha == "" })
}

// ---- los campos ----

// con pone el rótulo encima; sin clave, el control va solo.
func (x *pasosConsulta) con(clave string, o fyne.CanvasObject) fyne.CanvasObject {
	if clave == "" {
		return o
	}
	return columnaDe(tema.Espacio(0.5), ui.NuevoRotulo(x.t(clave), tema.Texto2XS, ui.Normal, "text-muted"), o)
}

func (x *pasosConsulta) escribe(id, rotulo, marca string, valor func() *string) *ui.Entrada {
	return x.campo("en curso "+id, rotulo, marca, valor, x.pintar)
}

// texto es un campo con su rótulo encima.
func (x *pasosConsulta) texto(clave string, valor *string) fyne.CanvasObject {
	return x.con(clave, x.escribe(clave, x.t(clave), "", func() *string { return valor }))
}

// una elige entre esos valores; `ver` es lo que se lee de cada uno (nil, el valor).
func (x *pasosConsulta) una(id, rotulo string, valores []string, ver map[string]string, valor *string) *ui.Selector {
	opciones := valores
	if ver != nil {
		opciones = make([]string, len(valores))
		for i, v := range valores {
			opciones[i] = x.t(ver[v])
		}
	}
	s := x.selector("en curso "+id, rotulo, opciones, slices.Index(valores, *valor), func(i int) { *valor = valores[i]; x.pintar() })
	s.Inerte(len(valores) == 0)
	return s
}

func (x *pasosConsulta) elige(clave string, valores []string, ver map[string]string, valor *string) fyne.CanvasObject {
	return x.con(clave, x.una(clave, x.t(clave), valores, ver, valor))
}

// marca es la lista de columnas con casillas (`ColumnPicker`). El orden es el de marcado, que
// cuenta al elegir, reordenar y agrupar; el número lo enseña.
func (x *pasosConsulta) marca(clave, vacia string, cols []string, valor *[]string) fyne.CanvasObject {
	var filas []fyne.CanvasObject
	if vacia != "" && len(*valor) == 0 {
		filas = append(filas, x.meta(x.t(vacia)))
	}
	for i, c := range cols {
		casilla := piezaDe(&x.controlesDatos, "en curso "+clave+" "+strconv.Itoa(i), func() *ui.Eleccion { return ui.NuevaCasilla("", nil) })
		orden := slices.Index(*valor, c)
		casilla.Etiqueta, casilla.Marcada, casilla.Escalon, casilla.Sobre = c, orden >= 0, tema.TextoXS, "bg-subtle"
		casilla.AlCambiar = func(bool) {
			if i := slices.Index(*valor, c); i >= 0 {
				*valor = slices.Delete(*valor, i, i+1)
			} else {
				*valor = append(*valor, c)
			}
			x.pintar()
		}
		casilla.Refresh()
		n := ""
		if orden >= 0 {
			n = strconv.Itoa(orden + 1)
		}
		filas = append(filas, container.New(&filaDeCampos{anchos: []float32{0, tema.Espacio(6)}, juntos: true, centro: true}, casilla,
			ui.NuevoRotulo(n, tema.Texto2XS, ui.Normal, "text-subtle")))
	}
	v, m := varianteActual(), tema.Espacio(1.5)
	lista := columnaDe(tema.Espacio(1), filas...)
	alto := min(lista.MinSize().Height, tema.Espacio(36))
	// La lista se conserva: marcar una de abajo no la devuelve arriba.
	rueda := piezaDe(&x.controlesDatos, "en curso "+clave+" lista", func() *container.Scroll { return container.NewVScroll(lista) })
	rueda.Content = lista
	rueda.Refresh()
	return x.con(clave, ui.DentroDeCaja(ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioSM), ui.MargenXY(m, m),
		container.New(ui.AltoFijo(alto), rueda)))
}

func (x *pasosConsulta) quitarFila(id, clave string, hacer func()) *ui.Boton {
	b := x.boton("en curso quitar "+id, x.t(clave), ui.Fantasma, ui.TallaMD, func() { hacer(); x.pintar() }).ConIcono(iconos.Cerrar, 16)
	b.SoloIcono = true
	return b
}

func (x *pasosConsulta) otroNivel(clave string, inerte bool, hacer func()) fyne.CanvasObject {
	b := x.boton("en curso "+clave, x.t(clave), ui.Fantasma, ui.TallaSM, func() { hacer(); x.pintar() }).ConIcono(iconos.Mas, 16)
	b.Inerte = inerte
	return container.New(ui.Fila{}, b)
}

// renglon son varios controles seguidos en una línea; ancho 0 es el que estira.
func renglon(anchos []float32, objs ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&filaDeCampos{anchos: anchos, hueco: tema.Espacio(1.5), juntos: true, centro: true}, objs...)
}

// campos son los de esa clase de paso (`StepFields`). `cols` son las columnas que le llegan.
func (x *pasosConsulta) campos(p *consulta.Paso, cols []string) []fyne.CanvasObject {
	const columna = "common.column"
	switch p.Clase {
	case consulta.PasoFiltrar:
		return x.camposDeFiltro(p, cols)
	case consulta.PasoElegir, consulta.PasoQuitar, consulta.PasoReordenar:
		return []fyne.CanvasObject{x.marca("", "", cols, &p.Columnas)}
	case consulta.PasoDuplicados:
		return []fyne.CanvasObject{x.marca("", "query.dedupe.allNote", cols, &p.Columnas)}
	case consulta.PasoRenombrar:
		return []fyne.CanvasObject{x.elige(columna, cols, nil, &p.Columna), x.texto("common.newName", &p.Nombre)}
	case consulta.PasoTipo:
		return []fyne.CanvasObject{x.elige(columna, cols, nil, &p.Columna), x.elige("chart.field.type", consulta.Tipos, rotuloDeTipo, &p.Tipo)}
	case consulta.PasoOrdenar:
		return x.camposDeOrden(p, cols)
	case consulta.PasoAgrupar:
		return x.camposDeGrupo(p, cols)
	case consulta.PasoAnadir:
		// El ejemplo es con una columna de verdad: la web lo da con una inventada.
		ejemplo := ""
		if len(cols) > 0 {
			ejemplo = "{" + cols[0] + "} * 2"
		}
		const expresion = "common.expression"
		return []fyne.CanvasObject{
			x.texto("extdata.field.name", &p.Nombre),
			x.con(expresion, x.escribe(expresion, x.t(expresion), ejemplo, func() *string { return &p.Expresion })),
		}
	case consulta.PasoReemplazar:
		buscar, poner := x.t("query.find"), x.t("query.replaceWith")
		return []fyne.CanvasObject{x.elige(columna, cols, nil, &p.Columna), renglon([]float32{0, 0},
			x.escribe("buscar", buscar, buscar, func() *string { return &p.Buscar }),
			x.escribe("poner", poner, poner, func() *string { return &p.Reemplazo }))}
	case consulta.PasoMantener, consulta.PasoQuitarFilas:
		return []fyne.CanvasObject{x.camposDeFilas(p)}
	case consulta.PasoDespivotar:
		return []fyne.CanvasObject{
			x.marca("query.unpivot.columns", "", cols, &p.Columnas),
			x.texto("query.attrColumn", &p.Atributo), x.texto("query.valueColumn", &p.Valores),
		}
	case consulta.PasoPivotar:
		return []fyne.CanvasObject{
			x.elige("query.keyColumn", cols, nil, &p.Clave), x.elige("query.valuesColumn", cols, nil, &p.Valores),
			x.elige("query.aggregation", consulta.Funciones, rotuloDeFuncion, &p.Funcion),
		}
	case consulta.PasoAnexar:
		otras := x.otras()
		if len(otras) == 0 {
			return []fyne.CanvasObject{x.meta(x.t("query.noOtherTable.append"))}
		}
		return []fyne.CanvasObject{x.elige("query.appendFrom", otras, nil, &p.De)}
	case consulta.PasoCombinar:
		return x.camposDeCombinar(p, cols)
	}
	return nil
}

func (x *pasosConsulta) camposDeFiltro(p *consulta.Paso, cols []string) []fyne.CanvasObject {
	out := []fyne.CanvasObject{x.elige("common.column", cols, nil, &p.Columna), x.elige("common.condition", consulta.Operadores, rotuloDeOperador, &p.Op)}
	if !pideValor(p.Op) {
		return out
	}
	valor := func(id string, v **string) fyne.CanvasObject {
		if *v == nil {
			*v = new(string)
		}
		marca := x.t("extdata.param.value.placeholder")
		return x.escribe(id, marca, marca, func() *string { return *v })
	}
	if p.Op != "between" {
		return append(out, valor("valor", &p.Valor))
	}
	return append(out, renglon([]float32{0, 0}, valor("valor", &p.Valor), valor("valor 2", &p.Valor2)))
}

func (x *pasosConsulta) camposDeOrden(p *consulta.Paso, cols []string) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	for i := range p.Por {
		n := " " + strconv.Itoa(i)
		quitar := x.quitarFila("nivel"+n, "smartart.levelRemove", func() { p.Por = slices.Delete(p.Por, i, i+1) })
		out = append(out, renglon([]float32{0, tema.Espacio(32), quitar.MinSize().Width},
			x.una("nivel"+n, x.t("common.column"), cols, nil, &p.Por[i].Columna),
			x.una("sentido"+n, x.t("query.step.sort"), []string{"asc", "desc"}, rotuloDeSentido, &p.Por[i].Dir), quitar))
	}
	return append(out, x.otroNivel("query.addLevel", len(cols) == 0, func() { p.Por = append(p.Por, consulta.Orden{Columna: cols[0], Dir: "asc"}) }))
}

func (x *pasosConsulta) camposDeGrupo(p *consulta.Paso, cols []string) []fyne.CanvasObject {
	out := []fyne.CanvasObject{x.marca("query.groupBy", "", cols, &p.Columnas), ui.NuevoRotulo(x.t("query.aggregations"), tema.Texto2XS, ui.Normal, "text-muted")}
	for i := range p.Agregados {
		a, n := &p.Agregados[i], " "+strconv.Itoa(i)
		// «Contar» sirve también para las filas, sin columna; las demás la necesitan.
		valores, ver := cols, cols
		if a.Funcion == "count" {
			valores, ver = append([]string{""}, cols...), append([]string{"(" + x.t("query.rowsUnit") + ")"}, cols...)
		} else if a.Columna == "" && len(cols) > 0 {
			a.Columna = cols[0]
		}
		de := x.una("agregado"+n, x.t("common.column"), valores, nil, &a.Columna)
		de.Opciones = ver
		nombre := x.t("extdata.param.name.placeholder")
		quitar := x.quitarFila("agregado"+n, "query.aggregation.remove", func() { p.Agregados = slices.Delete(p.Agregados, i, i+1) })
		out = append(out, renglon([]float32{tema.Espacio(24), 0, tema.Espacio(24), quitar.MinSize().Width},
			x.una("funcion"+n, x.t("query.aggregations"), consulta.Funciones, rotuloDeFuncion, &a.Funcion), de,
			x.escribe("como"+n, nombre, nombre, func() *string { return &p.Agregados[i].Como }), quitar))
	}
	return append(out, x.otroNivel("query.addAgg", false, func() { p.Agregados = append(p.Agregados, consulta.Agregado{Funcion: "count"}) }))
}

// camposDeFilas son «Primeras 10 filas».
func (x *pasosConsulta) camposDeFilas(p *consulta.Paso) fyne.CanvasObject {
	cuantas := piezaDe(&x.controlesDatos, "en curso cuantas", func() *ui.Entrada { return ui.NuevaEntrada("") })
	cuantas.Rotulo = x.t("query.rowsCountAria")
	leida := func(s string) int { n, _ := strconv.Atoi(strings.TrimSpace(s)); return max(n, 0) }
	cuantas.AlCambiar(func(s string) {
		if n := leida(s); n != p.Cuenta {
			p.Cuenta = n
			x.pintar()
		}
	})
	if leida(cuantas.Texto()) != p.Cuenta || cuantas.Texto() == "" && p.Cuenta != 0 {
		cuantas.PonerTexto(strconv.Itoa(p.Cuenta))
	}
	return container.New(ui.Fila{Hueco: tema.Espacio(1.5)},
		ui.AlAncho(tema.Espacio(32), x.una("extremo", x.t("query.rowsUnit"), []string{"first", "last"}, rotuloDeExtremo, &p.Extremo)),
		ui.AlAncho(tema.Espacio(20), cuantas), ui.NuevoRotulo(x.t("query.rowsUnit"), tema.TextoXS, ui.Normal, "text-muted"))
}

func (x *pasosConsulta) camposDeCombinar(p *consulta.Paso, cols []string) []fyne.CanvasObject {
	otras := x.otras()
	if len(otras) == 0 {
		return []fyne.CanvasObject{x.meta(x.t("query.noOtherTable.merge"))}
	}
	var suyas []string
	if t, ok, _ := x.motor().Otra(p.De); ok {
		suyas = nombresDe(t)
	}
	out := []fyne.CanvasObject{
		x.elige("query.mergeWith", otras, nil, &p.De), x.elige("query.mergeType", consulta.Combinaciones, rotuloDeUnion, &p.Union),
		ui.NuevoRotulo(x.t("query.keyColumns"), tema.Texto2XS, ui.Normal, "text-muted"),
	}
	for i := range p.Pares {
		n := " " + strconv.Itoa(i)
		quitar := x.quitarFila("par"+n, "query.keyPair.remove", func() { p.Pares = slices.Delete(p.Pares, i, i+1) })
		out = append(out, renglon([]float32{0, tema.Espacio(3), 0, quitar.MinSize().Width},
			x.una("izquierda"+n, x.t("query.keyColumns"), cols, nil, &p.Pares[i].Izquierda),
			ui.NuevoRotulo("=", tema.TextoXS, ui.Normal, "text-muted"),
			x.una("derecha"+n, p.De, suyas, nil, &p.Pares[i].Derecha), quitar))
	}
	out = append(out, x.otroNivel("query.addKeyPair", len(cols) == 0, func() { p.Pares = append(p.Pares, consulta.Par{Izquierda: cols[0]}) }))
	if p.Union == "antiLeft" {
		return append(out, x.meta(x.t("query.merge.antiNote")))
	}
	return append(out, x.marca("query.merge.bring", "", suyas, &p.Traer), x.texto("query.collisionPrefix", &p.Prefijo))
}
