// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// conHerramientaDeCampos abre el formulario de prueba, con el motor de verdad, y coge la
// herramienta de campos.
func conHerramientaDeCampos(t *testing.T) (*Pantalla, fyne.Window, *cajaDeFormulario, chan struct{}) {
	t.Helper()
	p, w, caja, listo := abrirElFormulario(t)
	elegir(p, CampoNuevo)
	return p, w, caja, listo
}

func campoLeido(t *testing.T, p *Pantalla, nombre string) Campo {
	t.Helper()
	i := slices.IndexFunc(p.Contenido.Campos, func(x Campo) bool { return x.Nombre == nombre })
	if i < 0 {
		t.Fatalf("no está %q", nombre)
	}
	return p.Contenido.Campos[i]
}

// centroDe es el centro de un sitio en el SVG de su hoja.
func centroDe(h *Hoja, s SitioDeCampo) [2]float64 {
	c := RectEnSVG(h.pagina, s.Rect)
	return [2]float64{c.X + c.Ancho/2, c.Y + c.Alto/2}
}

func alLado(q [2]float64, dx, dy float64) [2]float64 { return [2]float64{q[0] + dx, q[1] + dy} }

// Se ven todos; el ratón los coge a la primera y los mueve, y fuera de ellos dibuja otro.
func TestCogerUnCampoYMoverlo(t *testing.T) {
	p, w, caja, listo := conHerramientaDeCampos(t)
	sitios, puestos := 0, 0
	for _, x := range p.Contenido.Campos {
		sitios += len(x.Sitios)
	}
	for _, h := range p.hojas {
		puestos += len(h.puestos)
	}
	if puestos == 0 || puestos != sitios {
		t.Fatalf("se ven %d de %d", puestos, sitios)
	}
	x := p.Contenido.Campos[0]
	s := x.Sitios[0]
	h := p.hojas[s.Pagina]
	desde := centroDe(h, s)
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 12, 7)}, false)
	if !slices.Equal(p.campos, []campoElegido{{x.Nombre, 0}}) || h.marco == nil {
		t.Fatalf("no se coge: %+v", p.campos)
	}
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 12, 7)}, true)
	esperarRed(t, listo)
	esperarRed(t, listo)
	if caja.guardados.Load() != 1 {
		t.Fatalf("se guarda %d veces: %s", caja.guardados.Load(), p.Error)
	}
	q := campoLeido(t, p, x.Nombre).Sitios[0].Rect
	if !casiIgual(q[0], s.Rect[0]+12) || !casiIgual(q[1], s.Rect[1]-7) || !casiIgual(q[2], s.Rect[2]+12) || !casiIgual(q[3], s.Rect[3]-7) {
		t.Errorf("queda en %v desde %v", q, s.Rect)
	}
	// Sigue elegido, y con el teclado.
	esperarQue(t, listo, "tener el teclado tras guardar", func() bool {
		h = p.hojas[s.Pagina]
		return h.marco != nil && w.Canvas().Focused() == fyne.Focusable(h.marco)
	})
	// Un clic que tiembla un punto no lo mueve, y si no se guarda vuelve a su sitio.
	desde = centroDe(h, campoLeido(t, p, x.Nombre).Sitios[0])
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 1, 1)}, true)
	if p.Trabajando || h.marco.cogido {
		t.Error("un clic lo mueve")
	}
	caja.falla = errors.New("sin sitio")
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 30, 30)}, true)
	// Se espera al fallo, no a un aviso: con la máquina cargada llega antes uno rezagado.
	esperarQue(t, listo, "fallar al guardar", func() bool { return p.Error != "" })
	if h = p.hojas[s.Pagina]; p.Error == "" || h.marco == nil || h.marco.cogido {
		t.Errorf("sin guardarse se queda donde se soltó (%q)", p.Error)
	}
	// Con otra herramienta el gesto dibuja: no coge el campo de debajo.
	elegir(p, Rectangulo)
	h = p.hojas[s.Pagina]
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 30, 30)}, false)
	if len(p.campos) != 0 {
		t.Error("el rectángulo coge un campo")
	}
	elegir(p, CampoNuevo)
	h = p.hojas[s.Pagina]
	p.elegirCampos([]campoElegido{{x.Nombre, 0}})
	// Un clic fuera lo suelta sin guardar nada.
	nada := [2]float64{2, 2}
	h.AlGesto(h, Gesto{Desde: nada, Hasta: nada}, true)
	if h.marco != nil || len(p.campos) != 0 || len(p.camposNuevos) != 0 {
		t.Error("un clic fuera no lo suelta")
	}
	// Con la mano no queda ni el marco ni el elegido.
	p.elegirCampos([]campoElegido{{x.Nombre, 0}})
	elegir(p, Mano)
	if len(p.campos) != 0 || p.hojas[s.Pagina].marco != nil {
		t.Error("con la mano sigue elegido")
	}
}

// Supr quita ese sitio, Escape suelta el campo antes que la herramienta, e Intro abre sus
// propiedades.
func TestElCampoElegidoConElTeclado(t *testing.T) {
	p, w, _, listo := conHerramientaDeCampos(t)
	x := p.Contenido.Campos[0]
	pagina := x.Sitios[0].Pagina
	z := p.hojas[pagina].puestos[0].(*campoPuesto)
	z.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !slices.Equal(p.campos, []campoElegido{z.cual}) || w.Canvas().Focused() != fyne.Focusable(p.hojas[pagina].marco) {
		t.Fatalf("Intro elige %+v, y el teclado queda en %T", p.campos, w.Canvas().Focused())
	}
	p.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if len(p.campos) != 0 || p.barra.Herramienta != CampoNuevo {
		t.Error("Escape suelta la herramienta antes que el campo")
	}
	p.elegirCampos([]campoElegido{{x.Nombre, 0}})
	if !p.atras() || len(p.campos) != 0 || p.barra.Herramienta != CampoNuevo {
		t.Error("el atrás del sistema suelta la herramienta antes que el campo")
	}
	p.elegirCampos([]campoElegido{{x.Nombre, 0}})
	m := p.hojas[pagina].marco
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if p.dialogo == nil {
		t.Fatal("Intro no abre sus propiedades")
	}
	p.dialogo.cerrar()
	// Mientras se guarda otra cosa, sus opciones no hacen nada.
	p.Trabajando = true
	accionDe(t, m.opciones, "Propiedades").AlPulsar()
	if p.dialogo != nil && p.dialogo.abierto() {
		t.Error("abre las propiedades mientras se guarda")
	}
	p.Trabajando = false
	accionDe(t, m.opciones, "Propiedades").AlPulsar()
	if p.dialogo == nil || !p.dialogo.abierto() {
		t.Fatal("«Propiedades» no las abre")
	}
	p.dialogo.cerrar()
	antes := len(x.Sitios)
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	esperarRed(t, listo)
	esperarRed(t, listo)
	if len(p.campos) != 0 {
		t.Error("lo quitado sigue elegido")
	}
	quedan := 0
	for _, y := range p.Contenido.Campos {
		if y.Nombre == x.Nombre {
			quedan = len(y.Sitios)
		}
	}
	if quedan != antes-1 {
		t.Errorf("quedan %d de %d sitios", quedan, antes)
	}
}

func accionDe(t *testing.T, o fyne.CanvasObject, texto string) (a *Accion) {
	t.Helper()
	todos(o, func(o fyne.CanvasObject) {
		if x, ok := o.(*Accion); ok && x.Texto == texto {
			a = x
		}
	})
	if a == nil {
		t.Fatalf("no hay botón %q", texto)
	}
	return a
}

func casillaDe(d *dialogoCampo, rotulo string) (c *casillaNativa) {
	todos(d.a.cuerpo, func(o fyne.CanvasObject) {
		if x, ok := o.(*casillaNativa); ok && c == nil && x.rotulo == rotulo {
			c = x
		}
	})
	return c
}

func tieneCampo(d *dialogoCampo, rotulo string) (hay bool) {
	todos(d.a.cuerpo, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Entrada:
			hay = hay || x.Rotulo == rotulo
		case *ui.AreaTexto:
			hay = hay || x.Rotulo == rotulo
		}
	})
	return hay
}

func tieneArea(d *dialogoCampo, rotulo string) (hay bool) {
	todos(d.a.cuerpo, func(o fyne.CanvasObject) {
		x, ok := o.(*ui.AreaTexto)
		hay = hay || ok && x.Rotulo == rotulo
	})
	return hay
}

// Se cogen los que tienen nombre, en su hoja; de dos encimados, el que se ve.
func TestQueCampoHayAhi(t *testing.T) {
	p, _, _, _ := conHerramientaDeCampos(t)
	sitio := func(pagina, orden int, r Rect) SitioDeCampo {
		return SitioDeCampo{Pagina: pagina, Orden: orden, Rect: r}
	}
	p.Contenido.Campos = []Campo{
		{Nombre: "b", Tipo: "texto", Sitios: []SitioDeCampo{sitio(1, 5, Rect{10, 10, 60, 30}), sitio(0, 3, Rect{100, 100, 200, 120})}},
		{Tipo: "texto", Sitios: []SitioDeCampo{sitio(0, 2, Rect{300, 100, 350, 120})}},
		{Nombre: "a", Tipo: "texto", Sitios: []SitioDeCampo{sitio(0, 1, Rect{150, 100, 250, 140})}},
	}
	h := p.hojas[0]
	h.puestos = p.camposPuestos(h)
	nombres := make([]string, 0, len(h.puestos))
	for _, o := range h.puestos {
		nombres = append(nombres, o.(*campoPuesto).cual.nombre)
	}
	if !slices.Equal(nombres, []string{"a", "b"}) {
		t.Errorf("se ven %q", nombres)
	}
	for _, x := range []struct {
		x, y   float64
		quiero campoElegido
	}{
		{120, 110, campoElegido{"b", 1}},
		{180, 110, campoElegido{"b", 1}},
		{240, 110, campoElegido{"a", 0}},
		{180, 130, campoElegido{"a", 0}},
		{120, 130, campoElegido{}},
		{120, 95, campoElegido{}},
		{95, 110, campoElegido{}},
		{255, 110, campoElegido{}},
		{320, 110, campoElegido{}},
	} {
		if got := p.campoEn(h, enHoja(p, x.x, x.y)); got != x.quiero {
			t.Errorf("en %v,%v está %+v, quiero %+v", x.x, x.y, got, x.quiero)
		}
	}
	p.campos = []campoElegido{{"b", 0}}
	if p.marcoDeCampos(h) != nil || p.marcoDeCampos(p.hojas[1]) == nil {
		t.Error("el marco no va en la hoja del sitio elegido")
	}
	p.Contenido.XFA = "dinamico"
	if len(p.camposPuestos(h)) != 0 {
		t.Error("los de un XFA dinámico salen de su plantilla")
	}
	p.Contenido.XFA, p.barra.PuedeAnotar = "", false
	if len(p.camposPuestos(h)) != 0 {
		t.Error("el documento no se deja cambiar")
	}
}

// Con la herramienta de campos cada uno se pinta en su sitio, y el elegido con su marco.
func TestLosCamposSePintanEnSuSitio(t *testing.T) {
	p, _, _, _ := conHerramientaDeCampos(t)
	h := p.hojas[0]
	p.elegirCampos([]campoElegido{h.puestos[0].(*campoPuesto).cual})
	vistos, marcos := 0, 0
	todos(h, func(o fyne.CanvasObject) {
		switch z := o.(type) {
		case *campoPuesto:
			vistos++
			c := RectEnSVG(h.pagina, z.s.Rect)
			if !cerca32(z.Position().X, float32(c.X*h.zoom)) || !cerca32(z.Position().Y, float32(c.Y*h.zoom)) ||
				!cerca32(z.Size().Width, float32(c.Ancho*h.zoom)) || !cerca32(z.Size().Height, float32(c.Alto*h.zoom)) {
				t.Errorf("%s se pinta en %v %v", z.cual.nombre, z.Position(), z.Size())
			}
		case *marcoMovil:
			marcos++
		}
	})
	if vistos != len(h.puestos) || marcos != 1 {
		t.Errorf("se pintan %d de %d, con %d marcos", vistos, len(h.puestos), marcos)
	}
	// Otro documento no hereda lo elegido.
	p.Abrir(p.doc)
	if len(p.campos) != 0 {
		t.Error("sigue elegido el campo de otro documento")
	}
}

func dialogoDe(t *testing.T, p *Pantalla, nombre string) *dialogoCampo {
	t.Helper()
	a := &dialogoAbierto{p: p, talla: ui.DialogoSM, cuerpo: container.New(ui.Columna{})}
	d := nuevoDialogoCampo(a, campoElegido{nombre, 0})
	a.pintar = d.vista
	a.rehacer()
	return d
}

// De las propiedades se manda solo lo que se toca.
func TestLasPropiedadesDeUnCampo(t *testing.T) {
	p, _, _, listo := conHerramientaDeCampos(t)
	porTipo := map[string]string{}
	for _, x := range p.Contenido.Campos {
		if _, ya := porTipo[x.Tipo]; !ya && len(x.Sitios) > 0 {
			porTipo[x.Tipo] = x.Nombre
		}
	}
	for tipo, nombre := range porTipo {
		d := dialogoDe(t, p, nombre)
		if !d.leer() {
			t.Errorf("%s: lo leído no vale", tipo)
		}
		if c := d.antes.loCambiado(d.ahora); len(c) != 0 {
			t.Errorf("%s: sin tocar nada se manda %v", tipo, c)
		}
	}
	d := dialogoDe(t, p, porTipo["desplegable"])
	d.opciones.PonerTexto("Uno\n\n  Dos \n")
	d.tamano.PonerTexto("9,5")
	d.ahora["obligatorio"] = !d.antes.si("obligatorio")
	if !d.leer() {
		t.Fatal("no vale")
	}
	quiero := map[string]any{"opciones": []string{"Uno", "Dos"}, "tamano": 9.5, "obligatorio": d.ahora["obligatorio"]}
	if c := d.antes.loCambiado(d.ahora); !reflect.DeepEqual(c, quiero) {
		t.Errorf("se manda %v", c)
	}
	for _, malo := range []func(d *dialogoCampo){
		func(d *dialogoCampo) { d.nombre.PonerTexto(" ") },
		func(d *dialogoCampo) { d.maximo.PonerTexto("2,5") },
		func(d *dialogoCampo) { d.maximo.PonerTexto("muchas") },
		func(d *dialogoCampo) { d.tamano.PonerTexto("999") },
	} {
		d := dialogoDe(t, p, porTipo["texto"])
		malo(d)
		if d.leer() {
			t.Errorf("vale: %+v", d.ahora)
		}
	}

	// En el documento, y el campo sigue elegido con su nombre nuevo.
	nombre := porTipo["texto"]
	p.elegirCampos([]campoElegido{{nombre, 0}})
	p.abrirPropiedadesDeCampos(p.campos...)
	if p.dialogo == nil {
		t.Fatal("no se abre")
	}
	p.dialogo.cerrar()
	p.cambiarCampos(p.campos, map[string]any{"nuevo_nombre": " Otro nombre ", "obligatorio": true}, nil)
	esperarRed(t, listo)
	esperarRed(t, listo)
	if d = dialogoDe(t, p, "firma"); strings.Contains(textoDe(d.a.cuerpo), "por defecto") || tieneCampo(d, "Valor por defecto") {
		t.Error("una firma no tiene valor por defecto")
	}
	if d = dialogoDe(t, p, "notas"); !tieneArea(d, "Valor por defecto") {
		t.Error("el valor por defecto de varias líneas va en una")
	}
	if x := campoLeido(t, p, "Otro nombre"); !x.Obligatorio || p.campos[0].nombre != "Otro nombre" {
		t.Errorf("queda %+v, elegido %+v", x, p.campos)
	}
}

// Cada clase de campo enseña lo suyo, y lo que no va junto se quita solo.
func TestElDialogoDeUnCampo(t *testing.T) {
	p, _, caja, listo := conHerramientaDeCampos(t)
	porTipo := map[string]string{}
	for _, x := range p.Contenido.Campos {
		if len(x.Sitios) > 0 {
			porTipo[x.Tipo] = x.Nombre
		}
	}
	const valor, opciones, tamano, fondo = "Valor de esta opción", "Opciones, una por línea", "Tamaño de fuente", "Ninguno"
	for tipo, quiero := range map[string][4]bool{
		"texto": {false, false, true, true}, "desplegable": {false, true, true, true}, "lista": {false, true, true, true},
		"casilla": {true, false, false, true}, "opcion": {true, false, false, true}, "boton": {false, false, true, true},
		"firma": {},
	} {
		d := dialogoDe(t, p, porTipo[tipo])
		if got := [4]bool{tieneCampo(d, valor), tieneCampo(d, opciones), tieneCampo(d, tamano), casillaDe(d, fondo) != nil}; got != quiero {
			t.Errorf("%s enseña %v, quiero %v", tipo, got, quiero)
		}
	}

	d := dialogoDe(t, p, porTipo["texto"])
	const peine, varias = "Una casilla por letra", "Varias líneas"
	d.maximo.PonerTexto("")
	if casillaDe(d, peine) != nil {
		t.Error("sin máximo no hay casillas que contar")
	}
	d.maximo.PonerTexto("8")
	casillaDe(d, varias).AlCambiar(true)
	casillaDe(d, peine).AlCambiar(true)
	if !d.ahora.si("peine") || d.ahora.si("varias_lineas") || casillaDe(d, varias).marcada {
		t.Errorf("un peine de varias líneas: %+v", d.ahora)
	}
	d.maximo.PonerTexto("")
	if d.ahora.si("peine") {
		t.Error("sin máximo sigue siendo un peine")
	}
	d.antes["fondo"], d.ahora["fondo"] = "#ffff00", "#ffff00"
	d.a.rehacer()
	casillaDe(d, fondo).AlCambiar(true)
	if d.ahora["fondo"] != "" || !casillaDe(d, fondo).marcada {
		t.Errorf("sin fondo queda %q", d.ahora["fondo"])
	}
	casillaDe(d, fondo).AlCambiar(false)
	if d.ahora["fondo"] != "#ffff00" {
		t.Errorf("volver a ponerlo da %q", d.ahora["fondo"])
	}
	d.maximo.PonerTexto("40000")
	if d.leer() {
		t.Error("vale un máximo de 40000 letras")
	}
	d = dialogoDe(t, p, porTipo["opcion"])
	d.opcion.PonerTexto(" ")
	if d.leer() {
		t.Error("una opción que no vale nada")
	}

	if x := propiedadesDe(Campo{}, SitioDeCampo{Valor: "0", Opcion: "Tarjeta"}); x["opcion"] != "Tarjeta" || x["color"] != "#000000" {
		t.Errorf("se lee %+v", x)
	}

	// Sin tocar nada, «Aplicar» cierra; con algo, lo guarda y cierra.
	p.abrirPropiedadesDeCampos(campoElegido{porTipo["texto"], 0})
	a := p.dialogo
	a.enviar()
	if a.abierto() || p.Trabajando {
		t.Error("aplicar sin cambios no lo cierra, o guarda algo")
	}
	p.abrirPropiedadesDeCampos(campoElegido{porTipo["texto"], 0})
	a = p.dialogo
	todos(a.cuerpo, func(o fyne.CanvasObject) {
		if x, ok := o.(*casillaNativa); ok && x.rotulo == "Obligatorio" {
			x.AlCambiar(!x.marcada)
		}
	})
	a.enviar()
	esperarQue(t, listo, "guardarse", func() bool { return caja.guardados.Load() == 1 && !p.Trabajando })
	if a.abierto() {
		t.Error("guardado, sigue abierto")
	}
}

// Un nombre que ya está no se guarda, y el diálogo sigue abierto con el motivo.
func TestUnNombreDeCampoRepetido(t *testing.T) {
	p, _, caja, listo := conHerramientaDeCampos(t)
	var textos []string
	for _, x := range p.Contenido.Campos {
		if x.Tipo == "texto" {
			textos = append(textos, x.Nombre)
		}
	}
	p.abrirPropiedadesDeCampos(campoElegido{textos[0], 0})
	a := p.dialogo
	var nombre *ui.Entrada
	todos(a.cuerpo, func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok && e.Rotulo == "Nombre" {
			nombre = e
		}
	})
	if nombre == nil {
		t.Fatal("no se puede cambiar el nombre")
	}
	nombre.PonerTexto(textos[1])
	a.enviar()
	esperarRed(t, listo)
	if caja.guardados.Load() != 0 || !a.abierto() {
		t.Fatalf("se guarda %d veces, abierto %v", caja.guardados.Load(), a.abierto())
	}
	if !strings.Contains(textoDe(a.dlg.Pie), p.t("pdf.error.fieldNameTaken")) {
		t.Errorf("no dice por qué: %q", p.Error)
	}
}

// Los botones de opción sin nombre son de la misma pregunta; lo demás se numera.
func TestCrearOpcionesYListas(t *testing.T) {
	p, _, caja, listo := conHerramientaDeCampos(t)
	r := func(y float64) Rect { return Rect{400, y, 420, y + 12} }
	p.camposNuevos = []CampoMarcado{
		{Pagina: 0, Rect: r(20), Tipo: "opcion", Opcion: "Sí"},
		{Pagina: 0, Rect: r(40), Tipo: "opcion"},
		{Pagina: 0, Rect: r(60), Tipo: "lista", Opciones: []string{"a", "b"}},
		{Pagina: 0, Rect: r(80), Tipo: "fecha", Nombre: "alta"},
		{Pagina: 0, Rect: r(100), Tipo: "boton", Valor: "Vale"},
	}
	p.crearCampos()
	esperarRed(t, listo)
	if p.Error != "" || len(p.camposNuevos) != 0 {
		t.Fatalf("sin crear: %s", p.Error)
	}
	doc, err := motor.LeerPDF(caja.copia)
	if err != nil {
		t.Fatal(err)
	}
	campos, vistos := doc.CamposDelFormulario(), 0
	for _, x := range campos {
		switch x.Nombre {
		case "opcion":
			vistos++
			if len(x.Sitios) != 2 || x.Sitios[0].Valor != "Sí" || x.Sitios[1].Valor == "" {
				t.Errorf("las opciones quedan %+v", x.Sitios)
			}
		case "alta":
			vistos++
			if x.FormatoPuesto == nil || x.FormatoPuesto.Patron != "dd/mm/yyyy" {
				t.Errorf("la fecha queda con %+v", x.FormatoPuesto)
			}
		case "boton5":
			vistos++
			if x.Sitios[0].Rotulo == nil || *x.Sitios[0].Rotulo != "Vale" {
				t.Errorf("el botón queda %+v", x.Sitios[0])
			}
		case "lista3":
			vistos++
			if !slices.Equal(x.Opciones, []string{"a", "b"}) {
				t.Errorf("la lista ofrece %q", x.Opciones)
			}
		}
	}
	if vistos != 4 {
		t.Errorf("quedan %+v", campos)
	}
	if got := opcionesEscritas(" a ; ;b;", ";"); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("se leen %q", got)
	}
	tipos := map[string]bool{}
	for _, x := range tiposCampo {
		tipos[x.valor] = p.t(x.clave) != x.clave
	}
	if want := []string{"boton", "casilla", "codigo", "desplegable", "fecha", "firma", "imagen", "lista", "numero", "opcion", "texto"}; !slices.Equal(slices.Sorted(maps.Keys(tipos)), want) {
		t.Errorf("tipos: %v", tipos)
	}
}

// Antes de marcar el primero ya se elige de qué clase es. De una opción se pregunta lo que
// vale y se propone la pregunta de la anterior; de una lista, sus opciones.
func TestMarcarCamposConLoSuyo(t *testing.T) {
	p, w, _, _ := conHerramientaDeCampos(t)
	f := p.franjaCampos()
	if f == nil {
		t.Fatal("sin marcas no se elige de qué clase es")
	}
	quitar, crear := accionDe(t, f, "Quitar las marcas"), accionDe(t, f, "Crear los campos")
	if !quitar.Inerte || !crear.Inerte {
		t.Error("sin marcas no hay nada que quitar ni que crear")
	}
	propuesto := func() string {
		var e *ui.Entrada
		todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
			if x, ok := o.(*ui.Entrada); ok {
				e = x
			}
		})
		return e.Texto()
	}
	p.tipoCampo = "opcion"
	p.marcarCampo(0, Rect{10, 10, 20, 20})
	contestar(t, p, "talla")
	contestar(t, p, " S ")
	p.marcarCampo(0, Rect{30, 10, 40, 20})
	if v := propuesto(); v != "talla" {
		t.Errorf("para la segunda opción se propone %q", v)
	}
	contestar(t, p, "talla")
	contestar(t, p, "M")
	p.tipoCampo = "lista"
	p.marcarCampo(0, Rect{50, 10, 90, 40})
	if v := propuesto(); v != "" {
		t.Errorf("para una lista se propone %q", v)
	}
	contestar(t, p, "país")
	contestar(t, p, "España; Francia;")
	p.tipoCampo = "boton"
	p.marcarCampo(0, Rect{100, 10, 190, 40})
	contestar(t, p, "ir")
	contestar(t, p, " Al final ")
	quiero := []CampoMarcado{
		{Pagina: 0, Rect: Rect{10, 10, 20, 20}, Tipo: "opcion", Nombre: "talla", Opcion: "S"},
		{Pagina: 0, Rect: Rect{30, 10, 40, 20}, Tipo: "opcion", Nombre: "talla", Opcion: "M"},
		{Pagina: 0, Rect: Rect{50, 10, 90, 40}, Tipo: "lista", Nombre: "país", Opciones: []string{"España", "Francia"}},
		{Pagina: 0, Rect: Rect{100, 10, 190, 40}, Tipo: "boton", Nombre: "ir", Valor: "Al final"},
	}
	if !reflect.DeepEqual(p.camposNuevos, quiero) {
		t.Errorf("se marca %+v", p.camposNuevos)
	}
	f = p.franjaCampos()
	if accionDe(t, f, "Quitar las marcas").Inerte || accionDe(t, f, "Crear los campos").Inerte {
		t.Error("con marcas no se pueden crear ni quitar")
	}
}

func selectorDe(t *testing.T, a *dialogoAbierto, rotulo string) (s *ui.Selector) {
	t.Helper()
	todos(a.cuerpo, func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Selector); ok && x.Rotulo == rotulo {
			s = x
		}
	})
	if s == nil {
		t.Fatalf("no hay desplegable %q", rotulo)
	}
	return s
}

func elegirEn(t *testing.T, d *dialogoCampo, rotulo, opcion string) {
	t.Helper()
	s := selectorDe(t, d.a, rotulo)
	i := slices.Index(s.Opciones, opcion)
	if i < 0 {
		t.Fatalf("%q no ofrece %q: %q", rotulo, opcion, s.Opciones)
	}
	s.AlElegir(i)
}

// El formato y el cálculo se eligen por partes, y se leen del documento como se pusieron.
func TestElFormatoYElCalculoDeUnCampo(t *testing.T) {
	p, _, _, listo := conHerramientaDeCampos(t)
	var textos []string
	for _, x := range p.Contenido.Campos {
		if x.Tipo == "texto" {
			textos = append(textos, x.Nombre)
		}
	}
	p.Idioma = "es"
	d := dialogoDe(t, p, textos[0])
	if s := selectorDe(t, d.a, "Formato"); slices.Contains(s.Opciones, "Un guion del documento") {
		t.Error("se ofrece escribir un guion propio")
	}
	elegirEn(t, d, "Formato", "Número")
	if f := d.formato(); f.Separadores != 2 {
		t.Errorf("en español los separadores son %d", f.Separadores)
	}
	elegirEn(t, d, "Decimales", "3")
	elegirEn(t, d, "Separadores", "1234.56")
	d.moneda.PonerTexto(" €")
	casillaDe(d, "Negativos entre paréntesis").AlCambiar(true)
	elegirEn(t, d, "Cálculo", "Suma")
	if !d.a.botonAplicar.Inerte {
		t.Error("deja guardar una suma de nada")
	}
	if casillaDe(d, textos[0]) != nil {
		t.Error("se ofrece sumarse a sí mismo")
	}
	if casillaDe(d, "borrar") != nil || casillaDe(d, "firma") != nil {
		t.Error("se ofrece sumar un botón o una firma")
	}
	casillaDe(d, textos[1]).AlCambiar(true)
	if !d.leer() || d.a.botonAplicar.Inerte {
		t.Fatal("no vale")
	}
	formato := motor.FormatoPuesto{Clase: "numero", Decimales: 3, Separadores: 1, Moneda: " €", Negativos: 2}
	cuenta := motor.CuentaDeCampo{Operacion: "suma", Campos: []string{textos[1]}}
	cambio := d.antes.loCambiado(d.ahora)
	if want := map[string]any{"formato": formato, "cuenta": cuenta}; !reflect.DeepEqual(cambio, want) {
		t.Fatalf("se manda %+v", cambio)
	}
	p.cambiarCampos(d.cuales, cambio, nil)
	esperarRed(t, listo)
	esperarRed(t, listo)
	x := campoLeido(t, p, textos[0])
	if x.FormatoPuesto == nil || *x.FormatoPuesto != formato || x.Cuenta == nil || !reflect.DeepEqual(*x.Cuenta, cuenta) {
		t.Errorf("queda %+v, %+v: %s", x.FormatoPuesto, x.Cuenta, p.Error)
	}
	d = dialogoDe(t, p, textos[0])
	if !d.leer() || len(d.antes.loCambiado(d.ahora)) != 0 {
		t.Errorf("al volver a abrirlo se manda %+v", d.antes.loCambiado(d.ahora))
	}
	casillaDe(d, textos[1]).AlCambiar(false)
	elegirEn(t, d, "Cálculo", "Ninguno")
	elegirEn(t, d, "Formato", "Fecha")
	if d.patron.Texto() != "dd/mm/yyyy" {
		t.Errorf("la fecha es %q", d.patron.Texto())
	}
	d.patron.PonerTexto(" ")
	if d.leer() {
		t.Error("vale una fecha sin patrón")
	}
	elegirEn(t, d, "Formato", "Número") // vuelve el que tenía
	if !d.leer() || !reflect.DeepEqual(d.antes.loCambiado(d.ahora), map[string]any{"cuenta": motor.CuentaDeCampo{}}) {
		t.Errorf("se manda %+v", d.antes.loCambiado(d.ahora))
	}
	// El de otro programa se dice, y sin tocarlo no se manda.
	i := slices.IndexFunc(p.Contenido.Campos, func(x Campo) bool { return x.Nombre == textos[0] })
	p.Contenido.Campos[i].FormatoPuesto, p.Contenido.Campos[i].Cuenta = &motor.FormatoPuesto{Clase: "propio"}, &motor.CuentaDeCampo{Operacion: "propio"}
	d = dialogoDe(t, p, textos[0])
	elegirEn(t, d, "Cálculo", "Suma")
	casillaDe(d, textos[1]).AlCambiar(true)
	elegirEn(t, d, "Cálculo", "Un guion del documento")
	if s := selectorDe(t, d.a, "Formato"); s.Opciones[s.Elegida] != "Un guion del documento" || !strings.Contains(textoDe(d.a.cuerpo), "se pierde") {
		t.Error("no se dice que lo hace un guion")
	}
	if !d.leer() || len(d.antes.loCambiado(d.ahora)) != 0 {
		t.Error("se pisa sin tocarlo")
	}
}

func TestFormatosALaManeraDelIdioma(t *testing.T) {
	for l, quiero := range map[i18n.Locale]string{
		"es": "2 dd/mm/yyyy", "en": "0 mm/dd/yyyy", "fr": "3 dd/mm/yyyy", "sv": "3 yyyy-mm-dd", "cs": "3 dd. mm. yyyy", "hu": "3 yyyy. mm. dd",
	} {
		if got := fmt.Sprintf("%d %s", formatoNuevo("numero", l).Separadores, formatoNuevo("fecha", l).Patron); got != quiero {
			t.Errorf("%s: %s, quiero %s", l, got, quiero)
		}
	}
}

// loQueSeManda es lo que se guardaría de un diálogo, que tiene que valer.
func loQueSeManda(t *testing.T, d *dialogoCampo) map[string]any {
	t.Helper()
	if !d.leer() {
		t.Fatalf("no vale: %+v", d.ahora)
	}
	return d.antes.loCambiado(d.ahora)
}

// Con qué vuelve a quedar cada clase de campo al restablecer.
func TestElValorPorDefectoDeUnCampo(t *testing.T) {
	p, _, _, _ := conHerramientaDeCampos(t)
	r := "Valor por defecto"
	sitio := []SitioDeCampo{{Rect: Rect{0, 0, 9, 9}, Valor: "0", Opcion: "M"}}
	abrir := func(x Campo) *dialogoCampo {
		x.Nombre, x.Sitios = "este", sitio
		p.Contenido.Campos = []Campo{x}
		return dialogoDe(t, p, "este")
	}
	espera := func(d *dialogoCampo, quiero any) {
		t.Helper()
		if hay := loQueSeManda(t, d); quiero == nil && len(hay) != 0 || quiero != nil && !reflect.DeepEqual(hay, map[string]any{"por_defecto": quiero}) {
			t.Errorf("se manda %+v, quiero %v", hay, quiero)
		}
	}
	d := abrir(Campo{Tipo: "texto", PorDefecto: "Ana"})
	espera(d, nil)
	d.defecto.PonerTexto("Eva")
	espera(d, "Eva")
	d = abrir(Campo{Tipo: "texto", VariasLineas: true, PorDefecto: "a\nb"})
	espera(d, nil)
	if !tieneCampo(d, r) || d.defectoLargo.Texto() != "a\nb" {
		t.Errorf("en varias líneas se lee %q", d.defectoLargo.Texto())
	}
	d.defectoLargo.PonerTexto("c\nd")
	espera(d, "c\nd")

	d = abrir(Campo{Tipo: "desplegable", Opciones: []string{"a", "b"}, PorDefecto: "b"})
	if s := selectorDe(t, d.a, r); s.Elegida != 2 || !slices.Equal(s.Opciones, []string{"—", "a", "b"}) {
		t.Errorf("se ofrece %q", s.Opciones)
	}
	elegirEn(t, d, r, "—")
	espera(d, "")
	d.opciones.PonerTexto("a\nc")
	elegirEn(t, d, r, "c")
	if hay := loQueSeManda(t, d); hay["por_defecto"] != "c" || !reflect.DeepEqual(hay["opciones"], []string{"a", "c"}) {
		t.Errorf("se manda %+v", hay)
	}
	if d = abrir(Campo{Tipo: "desplegable", Editable: true}); !tieneCampo(d, r) {
		t.Error("en uno en el que se escribe no se puede escribir otra cosa")
	}
	d = abrir(Campo{Tipo: "lista", Multiple: true, Opciones: []string{"a", "b", "c"}, PorDefecto: "c"})
	casillaDe(d, "a").AlCambiar(true)
	espera(d, "a\nc")
	casillaDe(d, "c").AlCambiar(false)
	espera(d, "a")

	const marcada = "Marcada por defecto"
	d = abrir(Campo{Tipo: "opcion"})
	casillaDe(d, marcada).AlCambiar(true)
	espera(d, "0")
	d = abrir(Campo{Tipo: "opcion", PorDefecto: "M"})
	if !casillaDe(d, marcada).marcada {
		t.Error("no se ve que es la de entrada")
	}
	casillaDe(d, marcada).AlCambiar(false)
	espera(d, "")
	for _, tipo := range []string{"boton", "firma"} {
		if d = abrir(Campo{Tipo: tipo}); tieneCampo(d, r) {
			t.Errorf("%s tiene valor por defecto", tipo)
		}
	}
}

// appQueAbre apunta lo que se abriría fuera.
type appQueAbre struct {
	fyne.App
	abiertas []string
}

func (a *appQueAbre) OpenURL(u *url.URL) error {
	a.abiertas = append(a.abiertas, u.String())
	return nil
}

// Un botón dice lo que hace, se le cambia, y con la mano lo hace.
func TestLoQueHaceUnBoton(t *testing.T) {
	p, _, _, listo := conHerramientaDeCampos(t)
	i := slices.IndexFunc(p.Contenido.Campos, func(x Campo) bool { return x.Tipo == "boton" })
	x := p.Contenido.Campos[i]
	poner := func(hace string, y func(*dialogoCampo)) *campoHoja {
		t.Helper()
		elegir(p, CampoNuevo)
		d := dialogoDe(t, p, x.Nombre)
		elegirEn(t, d, "Al pulsarlo", hace)
		y(d)
		antes := p.Contenido
		p.cambiarCampos(d.cuales, loQueSeManda(t, d), nil)
		esperarQue(t, listo, "volver a leerlo", func() bool { return p.Contenido != antes || p.Error != "" })
		if p.Error != "" {
			t.Fatal(p.Error)
		}
		elegir(p, Mano)
		esperarQue(t, listo, "verse sus campos", func() bool { return len(p.hojas[x.Pagina].campos) > 0 })
		return zona(t, p, x.Nombre, 0)
	}
	z := poner("Ir a una página", func(d *dialogoCampo) {
		d.rotulo.PonerTexto("Al final")
		for _, mala := range []string{"", "0", "99", "x"} {
			d.pagina.PonerTexto(mala)
			if d.leer() {
				t.Errorf("vale la página %q", mala)
			}
		}
		d.pagina.PonerTexto("2")
	})
	if z.Nombre != "Al final" && x.Etiqueta == "" {
		t.Errorf("se llama %q", z.Nombre)
	}
	z.pulsar()
	if p.PaginaActual != 2 {
		t.Errorf("va a la página %d", p.PaginaActual)
	}
	d := dialogoDe(t, p, x.Nombre)
	if s := selectorDe(t, d.a, "Al pulsarlo"); d.pagina.Texto() != "2" || d.rotulo.Texto() != "Al final" || slices.Contains(s.Opciones, "Otra cosa") {
		t.Errorf("se lee la página %q", d.pagina.Texto())
	}
	if hay := loQueSeManda(t, d); len(hay) != 0 {
		t.Errorf("sin tocarlo se manda %+v", hay)
	}
	// Lo de cada acción es suyo, y al volver a la de antes vuelve adonde iba.
	d.pagina.PonerTexto("1")
	elegirEn(t, d, "Al pulsarlo", "Abrir una web o un correo")
	elegirEn(t, d, "Al pulsarlo", "Ir a una página")
	if hay := loQueSeManda(t, d); d.pagina.Texto() != "2" || len(hay) != 0 {
		t.Errorf("al volver va a la %q y se manda %+v", d.pagina.Texto(), hay)
	}

	app := &appQueAbre{App: fyne.CurrentApp()}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(app.App)
	z = poner("Abrir una web o un correo", func(d *dialogoCampo) {
		if d.leer() {
			t.Error("vale una dirección en blanco")
		}
		d.web.PonerTexto("www.example.org")
	})
	if !strings.Contains(z.AccessibilityLabel(), "https://www.example.org") {
		t.Errorf("no se dice adónde va: %q", z.AccessibilityLabel())
	}
	z.pulsar()
	if !slices.Equal(app.abiertas, []string{"https://www.example.org"}) {
		t.Errorf("se abre %q", app.abiertas)
	}
	z = poner("Restablecer", func(*dialogoCampo) {})
	texto := p.Contenido.Campos[slices.IndexFunc(p.Contenido.Campos, func(x Campo) bool { return x.Tipo == "texto" && !x.SoloLectura && !x.Calculado })]
	z.r.poner(texto, "algo")
	z.pulsar()
	if v := z.r.valor(texto); v != texto.PorDefecto {
		t.Errorf("al restablecer queda %q", v)
	}

	otra := &motor.AccionDeBoton{Hace: "otra"}
	if seOfrece(Campo{Tipo: "boton", SoloLectura: true}, SitioDeCampo{Accion: &motor.AccionDeBoton{Hace: "restablecer"}}) {
		t.Error("se ofrece uno de solo lectura")
	}
	if seOfrece(Campo{Tipo: "boton"}, SitioDeCampo{Accion: otra}) || !seOfrece(Campo{Tipo: "boton", Restablece: &Restablecimiento{}}, SitioDeCampo{Accion: otra}) {
		t.Error("se ofrece un botón que aquí no hace nada, o no uno que además restablece")
	}
	i = slices.IndexFunc(p.Contenido.Campos, func(q Campo) bool { return q.Nombre == x.Nombre })
	p.Contenido.Campos[i].Sitios[0].Accion, p.Contenido.Campos[i].Sitios[0].Rotulo = otra, nil
	d = dialogoDe(t, p, x.Nombre)
	if s := selectorDe(t, d.a, "Al pulsarlo"); s.Opciones[s.Elegida] != "Otra cosa" || !strings.Contains(textoDe(d.a.cuerpo), "se pierde") || tieneCampo(d, "Texto del botón") {
		t.Error("no se dice que hace otra cosa, o se ofrece el texto de uno con imagen")
	}
}
