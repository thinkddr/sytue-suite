// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/color"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// filasDePasos son las que enseña la vista previa de un paso.
const filasDePasos = 60

// pasosConsulta es «Pasos aplicados» (`QueryStepsModal.tsx`): lo que se hace con los datos
// de una tabla externa antes de ponerlos en la hoja, viendo cómo quedan tras cada paso. Lo
// que se escribe de cada paso, en pasos_consulta_campos.go.
type pasosConsulta struct {
	controlesDatos
	d       *ui.Dialogo
	cuerpo  *fyne.Container
	hoja    string
	cerrado bool

	externas []consulta.TablaExterna
	tabla    int
	cargando bool
	fallo    string
	// crudo es lo que ha contestado el origen, antes de ningún paso; vez cambia al pedir
	// otra tabla, para no hacer caso a la respuesta de la anterior.
	crudo *consulta.Resultado
	vez   int

	pasos []consulta.Paso
	// elegido es el paso cuyo resultado se ve; -1, los datos de origen.
	elegido int
	// salidas es la tabla tras cada paso, con la de origen en la 0: hasta el que falla.
	salidas []consulta.Tabla
	roto    *consulta.Fallo
	enCurso *pasoEnCurso
}

// pasoEnCurso es el que se está escribiendo; indice -1, uno nuevo.
type pasoEnCurso struct {
	indice int
	paso   consulta.Paso
}

// botonTransformar es «Transformar datos». Sin tablas de fuera, o sin a quién pedirlas, no
// puede hacer nada.
func (lz *Lienzo) botonTransformar(c *editor.Contexto) *editor.BotonCinta {
	b := editor.NuevoBotonCinta(iconos.EdFiltro, c.Traducir("data.transform"), func() { lz.abrirPasos() })
	b.Inerte = c.SoloLectura || len(lz.externasQueSePueden()) == 0
	return b
}

// abrirPasos abre los pasos de la tabla del cursor, o de la primera de la hoja.
func (lz *Lienzo) abrirPasos() *pasosConsulta {
	cv, lista := fyne.CurrentApp().Driver().CanvasForObject(lz), lz.externasQueSePueden()
	if cv == nil || len(lista) == 0 || lz.Rejilla.SoloLectura {
		return nil
	}
	if lz.Libro.vetado(CmdDatosExternos) {
		lz.avisarProtegida(lz.Rejilla.sel)
		return nil
	}
	x := &pasosConsulta{
		controlesDatos: controlesDatos{lz: lz, piezas: map[string]fyne.CanvasObject{}},
		hoja:           lz.Libro.Hoja(), externas: lista, cuerpo: container.New(ui.Columna{Hueco: tema.Espacio(3)}),
	}
	x.d = ui.NuevoDialogo(lz.t("query.steps", nil), x.cuerpo).Con(ui.DialogoLG, nil)
	x.d.RotuloCerrar = lz.t("ui.close", nil)
	x.d.AlCerrar = x.cerrar
	x.armar(cv.Size())
	x.d.Mostrar(cv)
	cual := 0
	if e, ok := lz.Libro.ExternaEn(lz.Rejilla.sel.C, lz.Rejilla.sel.F); ok {
		cual = slices.IndexFunc(lista, func(o consulta.TablaExterna) bool { return o.Tabla == e.Tabla })
	}
	x.cargar(max(cual, 0))
	return x
}

func (x *pasosConsulta) cerrar() {
	x.cerrado = true
	x.d.Cerrar()
}

func (x *pasosConsulta) pintar() {
	if cv := fyne.CurrentApp().Driver().CanvasForObject(x.lz); cv != nil && !x.cerrado {
		x.armar(cv.Size())
		x.cuerpo.Refresh()
		x.d.Recolocar()
	}
}

// cargar pide los datos de esa tabla: los pasos se ven sobre los de ahora y no sobre los de
// la hoja, que ya los lleva puestos.
func (x *pasosConsulta) cargar(i int) {
	x.vez++
	x.tabla, x.cargando, x.fallo, x.crudo, x.enCurso = i, true, "", nil, nil
	x.pintar()
	e, vez, svc := x.externas[i], x.vez, x.lz.Externos
	x.lz.lanzar(func() {
		datos, err := traer(svc, e.Conexion, e.Spec)
		fyne.Do(func() {
			if x.cerrado || vez != x.vez {
				return
			}
			if x.cargando = false; err != nil {
				x.fallo = x.lz.falloExterno(err, e.Spec.Clase())
			} else {
				x.crudo = &datos
				x.cambiar(slices.Clone(e.Pasos), len(e.Pasos)-1)
			}
			x.pintar()
		})
	})
}

func (x *pasosConsulta) motor() consulta.Motor {
	i := slices.IndexFunc(x.lz.Libro.f.hojas, func(h hojaLibro) bool { return h.nombre == x.hoja })
	if i < 0 {
		return consulta.Motor{Region: region}
	}
	return consulta.Motor{Region: region, Otra: x.lz.Libro.otraExterna(i, x.externas[x.tabla].Tabla)}
}

// cambiar pone esos pasos y vuelve a calcular lo que sale de cada uno.
func (x *pasosConsulta) cambiar(pasos []consulta.Paso, elegido int) {
	m, t := x.motor(), x.crudo.Tabla
	x.pasos, x.elegido, x.salidas, x.roto = pasos, elegido, []consulta.Tabla{t}, nil
	for i, p := range pasos {
		n, err := m.Aplicar(t, p)
		if err != nil {
			x.roto = &consulta.Fallo{Paso: i, Err: err}
			return
		}
		t = n
		x.salidas = append(x.salidas, t)
	}
}

// tras es la tabla después de `n` pasos, o la de antes del que falla.
func (x *pasosConsulta) tras(n int) consulta.Tabla { return x.salidas[min(n, len(x.salidas)-1)] }

func (x *pasosConsulta) mover(i, a int) {
	if a < 0 || a >= len(x.pasos) {
		return
	}
	pasos := slices.Clone(x.pasos)
	pasos[i], pasos[a] = pasos[a], pasos[i]
	x.enCurso = nil // el que se escribía era el de otro sitio
	x.cambiar(pasos, a)
	x.pintar()
}

func (x *pasosConsulta) quitar(i int) {
	elegido := x.elegido
	if elegido >= i {
		elegido--
	}
	x.enCurso = nil
	x.cambiar(slices.Delete(slices.Clone(x.pasos), i, i+1), elegido)
	x.pintar()
}

// otras son las demás tablas de fuera de la hoja que se pueden anexar o combinar.
func (x *pasosConsulta) otras() (nombres []string) {
	m := x.motor()
	for _, e := range x.externas {
		if m.Otra != nil && e.Tabla != x.externas[x.tabla].Tabla {
			if _, ok, _ := m.Otra(e.Tabla); ok {
				nombres = append(nombres, e.Tabla)
			}
		}
	}
	return nombres
}

// anadir empieza un paso nuevo, al final.
func (x *pasosConsulta) anadir(clase string) {
	x.enCurso = &pasoEnCurso{indice: -1, paso: pasoNuevo(clase, nombresDe(x.tras(len(x.pasos))), x.otras())}
	x.pintar()
}

func (x *pasosConsulta) editar(i int) {
	x.enCurso = &pasoEnCurso{indice: i, paso: copiarPaso(x.pasos[i])}
	x.pintar()
}

// guardarPaso deja el que se está escribiendo entre los de la consulta.
func (x *pasosConsulta) guardarPaso() {
	if x.enCurso == nil || !pasoListo(x.enCurso.paso) {
		return
	}
	pasos, i := slices.Clone(x.pasos), x.enCurso.indice
	if i < 0 {
		i = len(pasos)
		pasos = append(pasos, x.enCurso.paso)
	} else {
		pasos[i] = x.enCurso.paso
	}
	x.enCurso = nil
	x.cambiar(pasos, i)
	x.pintar()
}

// aplicar escribe la tabla con sus pasos. Con uno roto no se puede: a la hoja irían los
// datos de origen, sin ninguno.
func (x *pasosConsulta) aplicar() {
	if x.crudo == nil || x.roto != nil {
		return
	}
	x.cerrar()
	x.lz.escribirExterna(x.hoja, x.externas[x.tabla].Tabla, *x.crudo, &x.pasos)
}

func nombresDe(t consulta.Tabla) []string {
	out := make([]string, len(t.Columnas))
	for i, c := range t.Columnas {
		out[i] = c.Nombre
	}
	return out
}

// ---- lo que se pinta ----

func (x *pasosConsulta) armar(ventana fyne.Size) {
	x.ancho = ui.AnchoCuerpoTalla(ui.DialogoLG, ventana)
	nombres := make([]string, len(x.externas))
	for i, e := range x.externas {
		nombres[i] = e.Tabla
	}
	hueco := tema.Espacio(2)
	tabla := x.selector("tabla", x.t("query.table"), nombres, x.tabla, x.cargar)
	tabla.Inerte(x.cargando)
	aplicar := x.boton("aplicar", x.t("query.applyToSheet"), ui.Primario, ui.TallaMD, x.aplicar).ConIcono(iconos.Tic, 16)
	aplicar.Inerte = x.crudo == nil || x.roto != nil
	filas := []fyne.CanvasObject{ui.GrupoCampo(tabla.Rotulo, false,
		container.New(ui.FilaAuto{Hueco: hueco, SaltoFila: hueco, Partir: true, Elastico: 1, Derecha: 2}, tabla, aplicar), "", "")}
	switch {
	case x.cargando:
		filas = append(filas, container.New(ui.Fila{Hueco: hueco}, ui.NuevaRueda(16, "text-muted", varianteActual()),
			ui.NuevoRotulo(x.t("query.loading"), tema.TextoSM, ui.Normal, "text-muted")))
	case x.crudo == nil:
		filas = append(filas, x.ayuda(ui.AyudaPeligro, x.t("query.error.load"), x.fallo),
			container.New(ui.Fila{}, x.boton("reintentar", x.t("editor.error.retry"), ui.Secundario, ui.TallaSM, func() { x.cargar(x.tabla) })))
	default:
		izquierda, separacion := tema.Espacio(56), tema.Espacio(3)
		util := x.ancho - izquierda - separacion
		if util < minimoDeCampo {
			util = x.ancho
		}
		filas = append(filas, container.New(&filaDeCampos{anchos: []float32{izquierda, 0}, hueco: separacion},
			x.lista(), columnaDe(separacion, x.detalle(util)...)))
	}
	x.cuerpo.Objects = filas
}

// lista son los pasos, con el origen delante, y «Añadir paso» debajo.
func (x *pasosConsulta) lista() fyne.CanvasObject {
	filas := []fyne.CanvasObject{x.filaDePaso(-1, x.t("query.source"))}
	for i, p := range x.pasos {
		filas = append(filas, x.filaDePaso(i, strconv.Itoa(i+1)+". "+x.describir(p)))
	}
	if len(x.pasos) == 0 {
		filas = append(filas, ui.DentroDeCaja(ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, 0), ui.MargenXY(tema.Espacio(2), tema.Espacio(2)), x.meta(x.t("query.noSteps"))))
	}
	var menu *ui.Menu
	elementos := make([]fyne.CanvasObject, len(consulta.Clases))
	for i, clase := range consulta.Clases {
		e := ui.NuevoElementoMenu(x.t(rotuloDePaso[clase]), iconos.Ninguno, func() { menu.Cerrar(); x.anadir(clase) })
		e.Denso = true
		elementos[i] = e
	}
	menu = ui.NuevoMenu(elementos...)
	menu.AlInicio, menu.Rotulo = true, x.t("query.addStep")
	var anadir *ui.Boton
	anadir = x.boton("anadir", menu.Rotulo, ui.Secundario, ui.TallaSM, func() { menu.Mostrar(anadir) }).ConIcono(iconos.Mas, 16)
	v := varianteActual()
	return columnaDe(tema.Espacio(2),
		ui.DentroDeCaja(ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioMD), ui.MargenXY(tema.Borde, tema.Borde), columnaDe(0, filas...)),
		container.New(ui.Fila{}, anadir))
}

// filaDePaso es un renglón de la lista: pulsarlo enseña cómo quedan los datos tras él.
func (x *pasosConsulta) filaDePaso(i int, texto string) fyne.CanvasObject {
	id := "paso " + strconv.Itoa(i)
	rotulo := piezaDe(&x.controlesDatos, id+" rotulo", func() *ui.Rotulo { return ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "") })
	rotulo.Texto, rotulo.Truncar, rotulo.Token, rotulo.Peso = texto, true, "text-muted", ui.Normal
	if i == x.elegido {
		rotulo.Token = "text"
	}
	if x.roto != nil && x.roto.Paso == i {
		rotulo.Token = "danger-text"
	}
	if x.enCurso != nil && x.enCurso.indice == i && i >= 0 {
		rotulo.Peso = ui.Medio
	}
	fila := piezaDe(&x.controlesDatos, id, func() *ui.FilaPulsable { return ui.NuevaFilaPulsable("", rotulo, nil) })
	fila.Nombre, fila.AltoMinimo, fila.AlPulsar = texto, tema.Espacio(7), func() { x.elegido = i; x.pintar() }
	fondo := ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, 0)
	if i == x.elegido {
		fondo = ui.NuevaCaja(tema.Color("selected", varianteActual()), color.NRGBA{}, 0)
	}
	objs, anchos := []fyne.CanvasObject{fila}, []float32{0}
	if i >= 0 {
		for _, b := range []struct {
			clave  string
			icono  iconos.Icono
			hacer  func()
			inerte bool
		}{
			{"common.moveUp", iconos.ChevronArriba, func() { x.mover(i, i-1) }, i == 0},
			{"common.moveDown", iconos.ChevronAbajo, func() { x.mover(i, i+1) }, i == len(x.pasos)-1},
			{"action.edit", iconos.Lapiz, func() { x.editar(i) }, false},
			{"action.removeItem", iconos.Papelera, func() { x.quitar(i) }, false},
		} {
			m := x.boton(id+" "+b.clave, x.t(b.clave), ui.Fantasma, ui.TallaXS, b.hacer).ConIcono(b.icono, 14)
			m.SoloIcono, m.Atenuado, m.Inerte = true, true, b.inerte
			objs, anchos = append(objs, m), append(anchos, m.MinSize().Width)
		}
	}
	return ui.DentroDeCaja(fondo, ui.MargenXY(0, 0), container.New(&filaDeCampos{anchos: anchos, juntos: true, centro: true}, objs...))
}

// detalle es el paso que se escribe, si lo hay, el que falla y la vista previa del elegido.
func (x *pasosConsulta) detalle(ancho float32) []fyne.CanvasObject {
	var filas []fyne.CanvasObject
	if x.enCurso != nil {
		filas = append(filas, x.editor())
	}
	if x.roto != nil {
		filas = append(filas, ayudaDe(ui.AyudaPeligro, "", x.t("query.step.error", i18n.Vars{"n": x.roto.Paso + 1, "message": x.roto.Err.Error()}), ancho))
	}
	t := x.tras(x.elegido + 1)
	cuenta := x.t("query.preview.rows", i18n.Vars{"count": len(t.Filas)}) + " · " + x.t("query.preview.cols", i18n.Vars{"count": len(t.Columnas)})
	if len(t.Filas) > filasDePasos {
		cuenta += " · " + x.t("query.preview.firstN", i18n.Vars{"n": filasDePasos})
	}
	return append(filas, columnaDe(tema.Espacio(1.5), tablaDeMuestra(t, filasDePasos, ancho), x.meta(cuenta)))
}

// editor es la caja del paso que se está escribiendo.
func (x *pasosConsulta) editor() fyne.CanvasObject {
	v, p := varianteActual(), &x.enCurso.paso
	titulo, guardar, desde := "query.stepEdit", "action.save", x.enCurso.indice
	if desde < 0 {
		titulo, guardar, desde = "query.stepNew", "query.step.add", len(x.pasos)
	}
	hecho := x.boton("guardar paso", x.t(guardar), ui.Primario, ui.TallaSM, x.guardarPaso)
	hecho.Inerte = !pasoListo(*p)
	// Las columnas son las que llegan a este paso, no las que salen del último.
	campos := x.campos(p, nombresDe(x.tras(desde)))
	filas := append(make([]fyne.CanvasObject, 0, 2+len(campos)),
		ui.NuevoRotulo(x.t(titulo)+": "+x.t(rotuloDePaso[p.Clase]), tema.TextoXS, ui.SemiNegrita, "text"))
	filas = append(filas, campos...)
	filas = append(filas, container.New(ui.PieAcciones{Hueco: tema.Espacio(2)},
		x.boton("dejar paso", x.t("action.cancel"), ui.Fantasma, ui.TallaSM, func() { x.enCurso = nil; x.pintar() }), hecho))
	m := tema.Espacio(2.5)
	return ui.DentroDeCaja(ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioMD), ui.MargenXY(m, m), columnaDe(tema.Espacio(2), filas...))
}

// describir es el paso en una línea, con sus rótulos del catálogo. La web tiene las suyas
// escritas en español dentro del motor (`describeStep`).
func (x *pasosConsulta) describir(p consulta.Paso) string {
	lista := func(l []string) string { return strings.Join(l, ", ") }
	flecha := func(a, b string) string { return a + " → " + b }
	var d string
	switch p.Clase {
	case consulta.PasoFiltrar:
		d = p.Columna + " " + x.t(rotuloDeOperador[p.Op])
		if pideValor(p.Op) {
			d += " " + loEscrito(p.Valor)
		}
		if p.Op == "between" {
			d += " – " + loEscrito(p.Valor2)
		}
	case consulta.PasoElegir, consulta.PasoQuitar, consulta.PasoReordenar, consulta.PasoDuplicados:
		d = lista(p.Columnas)
	case consulta.PasoRenombrar:
		d = flecha(p.Columna, p.Nombre)
	case consulta.PasoTipo:
		d = flecha(p.Columna, x.t(rotuloDeTipo[p.Tipo]))
	case consulta.PasoOrdenar:
		niveles := make([]string, 0, len(p.Por))
		for _, o := range p.Por {
			sentido := "↑"
			if o.Dir == "desc" {
				sentido = "↓"
			}
			niveles = append(niveles, o.Columna+" "+sentido)
		}
		d = lista(niveles)
	case consulta.PasoAgrupar:
		cuentas := make([]string, 0, len(p.Agregados))
		for _, a := range p.Agregados {
			cuentas = append(cuentas, flecha(x.t(rotuloDeFuncion[a.Funcion]), a.Como))
		}
		d = lista(p.Columnas) + " (" + lista(cuentas) + ")"
	case consulta.PasoAnadir:
		d = p.Nombre + " = " + p.Expresion
	case consulta.PasoReemplazar:
		d = p.Columna + ": " + flecha("«"+p.Buscar+"»", "«"+p.Reemplazo+"»")
	case consulta.PasoMantener, consulta.PasoQuitarFilas:
		d = x.t(rotuloDeExtremo[p.Extremo]) + " " + strconv.Itoa(p.Cuenta)
	case consulta.PasoDespivotar:
		d = flecha(lista(p.Columnas), p.Atributo+" / "+p.Valores)
	case consulta.PasoPivotar:
		d = p.Clave + " (" + x.t(rotuloDeFuncion[p.Funcion]) + ": " + p.Valores + ")"
	case consulta.PasoAnexar, consulta.PasoCombinar:
		d = p.De
	}
	if d == "" {
		return x.t(rotuloDePaso[p.Clase])
	}
	return x.t(rotuloDePaso[p.Clase]) + ": " + d
}

func loEscrito(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
