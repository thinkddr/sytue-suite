// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// almacenDePega es el almacén por persona, en memoria.
type almacenDePega map[string]string

func (a almacenDePega) Leer(k string) string { return a[k] }
func (a almacenDePega) Poner(k, v string)    { a[k] = v }

// abrirCon es abrir con ese almacén puesto antes, como lo monta la sección.
func abrirCon(t *testing.T, f *falso, a Almacen) (*Pantalla, fyne.Window) {
	t.Helper()
	p, w := abrir(t, f)
	p.Almacen, p.esperaFreno, p.general = a, time.Millisecond, nil
	p.Abrir("b1")
	return p, w
}

// recuentoDeLote es lo que dice la barra de las filas marcadas, o "" sin barra.
func recuentoDeLote(w fyne.Window) string {
	dice := ""
	recorrer(w.Canvas().Content(), func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.BarraDeLote); ok {
			dice = x.Recuento
		}
	})
	return dice
}

func idsDeFilas(p *Pantalla) []string {
	out := make([]string, 0, len(p.abierta.rejilla.Registros))
	for _, r := range p.abierta.rejilla.Registros {
		out = append(out, r.ID)
	}
	return out
}

// marcar marca esas filas como quien pulsa sus casillas.
func marcar(p *Pantalla, filas ...int) {
	for _, i := range filas {
		p.abierta.rejilla.AlMarcar(i, false)
	}
}

// Lo que se recuerda: la última tabla con su vista, y un enlace a otra tabla, que manda.
func TestLaBaseSeAbreDondeSeDejo(t *testing.T) {
	f := nuevoFalso(2)
	f.vistas["t2"] = []m{{"id": "v9", "table_id": "t2", "name": "Todas", "kind": "grid", "config": m{}}}
	a := almacenDePega{}
	p, w := abrirCon(t, f, a)
	p.elegirTabla("t2")
	p.recordarSitio()
	elegir(t, w, "Vistas", "Todas · Rejilla")

	otra, _ := abrirCon(t, f, a)
	if b := otra.abierta; b.Activa != "t2" || b.VistaID != "v9" {
		t.Fatalf("se abre en %q con la vista %q", b.Activa, b.VistaID)
	}
	// La vista se ha borrado mientras tanto: todos los registros, sin quedarse en blanco.
	f.vistas["t2"] = nil
	otra.Abrir("b1")
	if b := otra.abierta; b.Activa != "t2" || b.VistaID != "" || len(b.rejilla.Registros) != 2 {
		t.Errorf("con la vista recordada ya borrada queda %q y %d registros", b.VistaID, len(b.rejilla.Registros))
	}
	otra.AbrirFicha("b1", "t1", "r001")
	if b := otra.abierta; b.Activa != "t1" || otra.ficha == nil || otra.ficha.r.ID != "r001" {
		t.Errorf("un enlace a otra tabla abre %q", b.Activa)
	}
	// Otra persona en el mismo equipo no hereda el sitio de esta.
	nueva, _ := abrirCon(t, f, almacenDePega{})
	if nueva.abierta.Activa != "t1" {
		t.Errorf("sin nada guardado se abre en %q", nueva.abierta.Activa)
	}
}

// La vista elige sus columnas y su orden, y la agrupación parte las filas en grupos que se
// pliegan sin perder a qué registro corresponde cada fila.
func TestColumnasYGruposDeUnaVista(t *testing.T) {
	f := nuevoFalso(4)
	for i, n := range []string{"Oro", "Plata", "Oro"} {
		f.registros["t1"][i]["data"].(m)["niv"] = n
	}
	f.vistas["t1"] = []m{{"id": "vg", "table_id": "t1", "name": "Por nivel", "kind": "grid", "config": m{"fields": []string{"eda", "nom"}, "group_by": "niv"}}}
	a := almacenDePega{}
	p, w := abrirCon(t, f, a)
	elegir(t, w, "Vistas", "Por nivel · Rejilla")
	g := p.abierta.rejilla
	if got := idsDe(g.Campos); !slices.Equal(got, []string{"eda", "nom"}) {
		t.Fatalf("columnas %v", got)
	}
	if got := idsDeFilas(p); !slices.Equal(got, []string{"r001", "r003", "r002", "r004"}) {
		t.Fatalf("filas agrupadas %v", got)
	}
	if len(g.Grupos) != 3 || g.Grupos[0].n != 2 || g.Grupos[2].rotulo != "Sin valor" {
		t.Fatalf("grupos %+v", g.Grupos)
	}
	// Plegar «Oro» tocando su cabecera: sus filas se van y las demás siguen siendo las suyas.
	g.Tapped(&fyne.PointEvent{Position: fyne.NewPos(30, g.yDeGrupo(0)+altoGrupo()/2)})
	if got := idsDeFilas(p); !slices.Equal(got, []string{"r002", "r004"}) {
		t.Fatalf("con «Oro» plegado quedan %v", got)
	}
	g.foco = celda{0, 0}
	escribir(t, g, "77")
	if !f.vio(`PUT /records/r002/cells/eda?on_conflict=reject&v=1 {"expected":22,"value":77}`) {
		t.Errorf("escribir en la primera fila va a %v", f.peticiones("PUT"))
	}

	// Guardar la vista sin tocar nada no puede llevarse sus columnas ni su agrupación.
	pulsarEnMenu(t, w, "Personas", "Editar vista")
	campoDeDialogo(t, w, "Nombre de la vista").PonerTexto("Por nivel 2")
	pulsar(t, w, "Guardar cambios")
	if !f.vio(`PATCH /views/vg {"config":{"group_by":"niv","fields":["eda","nom"]},"name":"Por nivel 2"}`) {
		t.Errorf("la vista se guarda como %v", f.peticiones("PATCH /views"))
	}
	otra, _ := abrirCon(t, f, a)
	if got := idsDeFilas(otra); !slices.Equal(got, []string{"r002", "r004"}) {
		t.Errorf("el grupo plegado no se recuerda: %v", got)
	}
}

// Deshacer y rehacer: con su valor de antes y solo si la celda sigue como se dejó.
func TestDeshacerYRehacer(t *testing.T) {
	f := nuevoFalso(3)
	p, w := abrir(t, f)
	g := p.abierta.rejilla
	w.Canvas().Focus(g)
	if x := botonIcono(w, "Deshacer"); x == nil || !x.Inerte {
		t.Fatal("sin cambios, «Deshacer» tiene que estar y estar apagado")
	}
	escribir(t, g, "Ana")
	test.Tap(botonIcono(w, "Deshacer"))
	if !f.vio(`PUT /records/r001/cells/nom?on_conflict=reject&v=1 {"expected":"Ana","value":"Persona 1"}`) || g.Registros[0].Data["nom"] != "Persona 1" {
		t.Fatalf("no se deshace: %v", f.peticiones("PUT"))
	}
	g.TypedShortcut(&fyne.ShortcutRedo{})
	if g.Registros[0].Data["nom"] != "Ana" {
		t.Fatalf("no se rehace: %v", g.Registros[0].Data["nom"])
	}

	// Otra persona escribe encima, y la pantalla aún no se ha enterado: deshacer lo mío no
	// se lleva lo suyo, se dice, y se ve lo que hay.
	antes := len(f.peticiones("PUT"))
	r1, _ := f.registro("r001")
	r1["data"] = m{"nom": "De otra"}
	p.moverHistoria(false)
	if got := g.Registros[0].Data["nom"]; got != "De otra" {
		t.Errorf("la celda sigue enseñando %v", got)
	}
	if len(f.peticiones("PUT")) != antes || !strings.Contains(textos(w), "Celdas que han cambiado después y se quedan como están: 1.") {
		t.Errorf("se ha escrito encima de otra persona o no se dice:\n%s", textos(w))
	}

	// Un pegado de dos filas es UN paso.
	g.foco = celda{1, 0}
	p.pegar(g.foco, "Bea\t30\nCarla\t40")
	p.moverHistoria(false)
	if g.Registros[1].Data["nom"] != "Persona 2" || g.Registros[2].Data["nom"] != "Persona 3" || g.Registros[2].Data["eda"] != 23.0 {
		t.Errorf("deshacer un pegado deja %v y %v", g.Registros[1].Data, g.Registros[2].Data)
	}
	// Cambiar de tabla olvida la historia: sus registros ya no están delante.
	p.elegirTabla("t2")
	if x := botonIcono(w, "Rehacer"); !x.Inerte {
		t.Error("en otra tabla se puede rehacer lo de la anterior")
	}
}

// Los lotes: pregunta antes de borrar, una fila que falla no para las demás, se dice cuántas
// no salieron y las que quedan siguen marcadas.
func TestBorrarEnLote(t *testing.T) {
	f := nuevoFalso(5)
	f.fallan = map[string][]int{"DELETE /records/r002": {409}, "DELETE /records/r003": {429, 429}}
	p, w := abrirCon(t, f, nil)
	marcar(p, 0, 1, 2)
	if recuentoDeLote(w) != "Registros marcados: 3" {
		t.Fatalf("no sale la barra del lote:\n%s", textos(w))
	}
	capturar(t, w, "lote-marcadas")
	pulsar(t, w, "Borrar")
	if len(f.peticiones("DELETE")) != 0 || !strings.Contains(textos(w), "¿Borrar los registros marcados? Son 3.") {
		t.Fatal("se borra sin preguntar")
	}
	enCapas(w, func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Boton); ok && x.Texto == "Borrar" {
			test.Tap(x)
		}
	})
	if got := idsDeFilas(p); !slices.Equal(got, []string{"r002", "r004", "r005"}) {
		t.Fatalf("quedan %v", got)
	}
	if n := len(f.peticiones("DELETE /records/r003")); n != 3 {
		t.Errorf("con el freno puesto se pide %d veces", n)
	}
	if got := textos(w); !strings.Contains(got, "Hechos: 2. Con error: 1. Sin hacer: 0.") || recuentoDeLote(w) != "Registros marcados: 1" {
		t.Errorf("no se dice cuántas no han salido o no siguen marcadas:\n%s", got)
	}
}

// Sin permiso o sin sesión fallaría todo igual: se para en la primera y se cuenta lo demás.
func TestUnLoteSeParaSiNoTieneSentidoSeguir(t *testing.T) {
	f := nuevoFalso(4)
	f.fallan = map[string][]int{"PUT /records/r002/cells/niv": {403}}
	p, w := abrirCon(t, f, nil)
	p.abierta.rejilla.AlMarcarTodas(true)
	pulsar(t, w, "Poner un valor")
	elegir(t, w, "Nombre del campo", "Nivel")
	elegir(t, w, "Valor", "Oro")
	capturar(t, w, "lote-valor")
	pulsar(t, w, "Guardar")
	if n := len(f.peticiones("PUT")); n != 2 {
		t.Errorf("tras un 403 se sigue escribiendo: %d", n)
	}
	if !strings.Contains(textos(w), "Hechos: 1. Con error: 1. Sin hacer: 2.") {
		t.Errorf("no se dice lo que falta:\n%s", textos(w))
	}
	if len(p.abierta.elegidas()) != 4 {
		t.Error("las filas ya no están marcadas para volver a intentarlo")
	}
	// Es un solo paso: deshacerlo devuelve la que sí cambió.
	p.moverHistoria(false)
	if v := p.abierta.rejilla.Registros[0].Data["niv"]; v != nil {
		t.Errorf("deshacer deja %v", v)
	}
}

// Parar a mitad: no se piden las que faltan y la pantalla se queda entera.
func TestPararUnLote(t *testing.T) {
	f := nuevoFalso(4)
	p, w := abrirCon(t, f, nil)
	var pendiente func()
	p.fondo = func(g func()) { pendiente = g }
	p.abierta.rejilla.AlMarcarTodas(true)
	pulsar(t, w, "Duplicar registro")
	got := textos(w)
	if !strings.Contains(got, "Copiando registros") || !strings.Contains(got, "0 de 4") || !boton(w, "Poner un valor").Inerte {
		t.Fatalf("no se ve el trabajo en marcha:\n%s", got)
	}
	capturar(t, w, "lote-en-marcha")
	pulsar(t, w, "Parar")
	p.fondo = func(g func()) { g() }
	pendiente()
	if n := len(f.peticiones("POST")); n != 0 {
		t.Errorf("parado, se han pedido %d", n)
	}
	if got := textos(w); strings.Contains(got, "Copiando registros") || !strings.Contains(got, "Hechos: 0. Con error: 0. Sin hacer: 4.") {
		t.Errorf("tras parar queda:\n%s", got)
	}
	// Salir de la base para el lote: sin nadie delante no se sigue escribiendo.
	p.fondo = func(g func()) { pendiente = g }
	pulsar(t, w, "Duplicar registro")
	p.Abrir("b1")
	p.fondo = func(g func()) { g() }
	l := len(f.peticiones("POST"))
	pendiente()
	if len(f.peticiones("POST")) != l {
		t.Error("al salir de la base el lote sigue")
	}
}

// Rango de celdas: Mayús+flechas lo marca, se copia entero y se rellena hacia abajo.
func TestRangoDeCeldas(t *testing.T) {
	f := nuevoFalso(3)
	p, w := abrir(t, f)
	g := p.abierta.rejilla
	w.Canvas().Focus(g)
	g.mayus = func() bool { return true }
	tecla(g, fyne.KeyDown)
	tecla(g, fyne.KeyDown)
	tecla(g, fyne.KeyRight)
	g.mayus = func() bool { return false }
	if !strings.Contains(textos(w), "Celdas: 6") {
		t.Fatalf("no se dice cuántas celdas hay:\n%s", textos(w))
	}
	capturar(t, w, "rango")
	clip := &portapapeles{}
	g.TypedShortcut(&fyne.ShortcutCopy{Clipboard: clip})
	if clip.texto != "Persona 1\t21\nPersona 2\t22\nPersona 3\t23" {
		t.Errorf("se copia %q", clip.texto)
	}
	pulsar(t, w, "Rellenar hacia abajo")
	for _, r := range g.Registros[1:] {
		if r.Data["nom"] != "Persona 1" || r.Data["eda"] != 21.0 {
			t.Errorf("rellenar deja %v", r.Data)
		}
	}
	p.moverHistoria(false)
	if g.Registros[2].Data["nom"] != "Persona 3" {
		t.Error("rellenar no se deshace de una vez")
	}
	tecla(g, fyne.KeyEscape)
	if strings.Contains(textos(w), "Celdas:") {
		t.Error("Escape no quita el rango")
	}
	// Un lector copia, pero ni rellena ni vacía.
	f.rol = "viewer"
	p.Abrir("b1")
	g = p.abierta.rejilla
	g.mayus = func() bool { return true }
	tecla(g, fyne.KeyDown)
	antes := len(f.peticiones("PUT"))
	tecla(g, fyne.KeyDelete)
	if boton(w, "Rellenar hacia abajo") != nil || len(f.peticiones("PUT")) != antes {
		t.Error("un lector puede escribir un rango")
	}
}

// El ancho, el color y el cálculo del pie se eligen en el ▾ de la columna, y se recuerdan.
func TestAjustesDeColumna(t *testing.T) {
	f := nuevoFalso(2)
	f.registros["t1"][0]["data"].(m)["niv"] = "Oro"
	a := almacenDePega{}
	p, w := abrirCon(t, f, a)
	antes := p.abierta.rejilla.r.anchos[0]
	elegirDelCampo(t, w, "Nombre", "Más ancha")
	cerrarMenus(w) // se queda abierto, para pulsarlo varias veces seguidas
	if got := p.abierta.rejilla.r.anchos[0]; got <= antes {
		t.Errorf("la columna pasa de %v a %v", antes, got)
	}
	elegirDelCampo(t, w, "Nivel", "Colorear las filas por este campo")
	pulsarEnMenu(t, w, "Personas", "Ver totales")
	elegirDelCampo(t, w, "Edad", "Cálculo de Edad")
	opciones, menu := opcionesAbiertas(w)
	if !slices.Equal(opciones, []string{"Suma", "Media", "Mínimo", "Máximo", "Con valor", "Nada"}) {
		t.Fatalf("los cálculos de un número son %v", opciones)
	}
	capturar(t, w, "calculo-de-columna")
	menu.Cerrar()
	elegirDelCampo(t, w, "Edad", "Cálculo de Edad")
	enCapas(w, func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.ElementoMenu); ok && e.Texto == "Máximo" {
			test.Tap(e)
		}
	})
	if got := textos(w); !strings.Contains(got, "Máx.: 59") || strings.Contains(got, "Suma: ") {
		t.Errorf("el pie no enseña el máximo:\n%s", got)
	}
	capturar(t, w, "rejilla-ajustada")

	otra, w2 := abrirCon(t, f, a)
	g := otra.abierta.rejilla
	if g.Color == nil || g.Color.ID != "niv" || g.Anchos["nom"] == 0 || !strings.Contains(textos(w2), "Máx.: 59") {
		t.Errorf("no se recuerda: color %v, anchos %v", g.Color, g.Anchos)
	}
	elegirDelCampo(t, w2, "Nombre", "Ancho automático")
	if otra.abierta.rejilla.Anchos["nom"] != 0 {
		t.Error("«Ancho automático» no quita el ancho")
	}
}

// Abrir el registro enlazado desde la ficha, guardando antes lo cambiado, y volver.
func TestAbrirUnRegistroEnlazado(t *testing.T) {
	f := nuevoFalso(2)
	f.registros["t1"][0]["links"] = m{"emp": []string{"e1"}}
	p, w := abrirCon(t, f, nil)
	pulsar(t, w, "Abrir la fila 1")
	campoDeDialogo(t, w, "Nombre").PonerTexto("Ana")
	capturar(t, w, "ficha-con-enlace")
	pulsar(t, w, "Acme")
	if !f.vio(`PUT /records/r001/cells/nom?on_conflict=reject&v=1 {"expected":"Persona 1","value":"Ana"}`) {
		t.Fatal("lo cambiado en la ficha se pierde al abrir el enlazado")
	}
	if p.ficha == nil || p.ficha.r.ID != "e1" || !strings.Contains(textos(w), "Empresas · Acme") {
		t.Fatalf("no se abre la ficha de Acme:\n%s", textos(w))
	}
	capturar(t, w, "ficha-enlazada")
	campoDeDialogo(t, w, "Razón social").PonerTexto("Acme SL")
	// Si no se puede guardar, se dice en su ficha y lo escrito sigue ahí.
	f.fallan = map[string][]int{"PUT /records/e1/cells/raz": {422}}
	pulsar(t, w, "Guardar")
	if p.ficha.r.ID != "e1" || p.ficha.fallo == "" || campoDeDialogo(t, w, "Razón social").Texto() != "Acme SL" {
		t.Fatal("un fallo al guardar cierra la ficha enlazada o pierde lo escrito")
	}
	pulsar(t, w, "Guardar")
	if f.registros["t2"][0]["data"].(m)["raz"] != "Acme SL" {
		t.Error("no se guarda en la otra tabla")
	}
	if p.ficha == nil || p.ficha.r.ID != "r001" || campoDeDialogo(t, w, "Nombre").Texto() != "Ana" {
		t.Fatal("al guardar no se vuelve a la ficha de antes")
	}
	if boton(w, "Acme SL") == nil {
		t.Errorf("la ficha de antes no enseña el nombre nuevo:\n%s", textos(w))
	}
	// Uno que ya no existe: se dice, sin cerrar la ficha.
	f.registros["t2"] = f.registros["t2"][1:]
	pulsar(t, w, "Acme SL")
	if p.ficha == nil || p.ficha.r.ID != "r001" || !strings.Contains(textos(w), "El registro del enlace ya no existe") {
		t.Errorf("un enlace roto no se explica:\n%s", textos(w))
	}
}

// Crear el registro que se quiere enlazar sin salir del selector, y buscar en él.
func TestCrearElEnlazadoDesdeElSelector(t *testing.T) {
	f := nuevoFalso(1)
	p, w := abrirCon(t, f, nil)
	campo := p.abierta.Campos[indiceDe(p.abierta.Campos, "emp")]
	// Un enlace que no está entre los cargados no se pierde al guardar.
	r := p.abierta.rejilla.Registros[0]
	r.Links = map[string][]string{"emp": {"lejos-de-aqui"}}
	p.dialogoVarios(r, campo)
	campoDeDialogo(t, w, "Buscar en Empresa").PonerTexto("Initech")
	capturar(t, w, "crear-enlazado")
	pulsar(t, w, "Crear «Initech»")
	pulsar(t, w, "Guardar")
	if !f.vio(`POST /tables/t2/records {"data":{"raz":"Initech"}}`) {
		t.Fatalf("no se crea: %v", f.peticiones("POST"))
	}
	nuevo := f.registros["t2"][2]["id"].(string)
	if got := f.peticiones("PUT"); len(got) != 1 || !strings.Contains(got[0], `"links":["`+nuevo+`","lejos-de-aqui"]`) {
		t.Errorf("los enlaces que se guardan son %v", got)
	}
	// Con uno que se llama igual no se ofrece crear otro.
	p.dialogoVarios(r, campo)
	campoDeDialogo(t, w, "Buscar en Empresa").PonerTexto("acme")
	if boton(w, "Crear «acme»") != nil {
		t.Error("se ofrece crear uno que ya existe")
	}
}

// Copiar el enlace de una ficha y abrirlo: la ficha, y no sus comentarios.
func TestElEnlaceDeUnaFicha(t *testing.T) {
	const base, tabla, reg = "0b0e1f70-0000-4000-8000-000000000001", "0b0e1f70-0000-4000-8000-000000000002", "0b0e1f70-0000-4000-8000-000000000003"
	p, w := abrirCon(t, nuevoFalso(1), nil)
	p.URLPublica = func(ruta string) string { return "https://bases.sytue.test" + ruta }
	enlace := p.enlaceDeFicha(base, api.BasesRecord{ID: reg, TableID: tabla})
	u, err := url.Parse(enlace)
	if err != nil {
		t.Fatal(err)
	}
	if b, ok := DestinoDeEnlace(u); !ok || b != base {
		t.Errorf("%s abre la base %q", enlace, b)
	}
	if ta, re, ficha := RegistroDeEnlace(u); ta != tabla || re != reg || !ficha {
		t.Errorf("%s abre %q, %q, ficha %v", enlace, ta, re, ficha)
	}
	pulsar(t, w, "Abrir la fila 1")
	pulsar(t, w, "Copiar enlace")
	if got := fyne.CurrentApp().Clipboard().Content(); got != "https://bases.sytue.test/base/b1?table=t1&record=r001&open=record" || boton(w, "Copiado") == nil {
		t.Errorf("se copia %q:\n%s", got, textos(w))
	}
	// La edición local no tiene quien sirva ese enlace: no se ofrece.
	p.SinServidor = true
	p.ficha.cerrar()
	pulsar(t, w, "Abrir la fila 1")
	if boton(w, "Copiar enlace") != nil {
		t.Error("sin servidor se ofrece copiar un enlace que no abre nada")
	}
}

// El tablero suma cada columna y las pliega; la suma dice si es de una parte.
func TestElTableroSumaYPliega(t *testing.T) {
	f := nuevoFalso(120)
	for i, r := range f.registros["t1"] {
		if i < 3 {
			r["data"].(m)["niv"] = "Oro"
		}
	}
	f.vistas["t1"] = []m{{"id": "vk", "table_id": "t1", "name": "Por nivel", "kind": "kanban", "config": m{"group_by": "niv", "fields": []string{"eda", "eti"}}}}
	f.registros["t1"][0]["data"].(m)["eti"] = []string{"vip", "nuevo"}
	a := almacenDePega{}
	p, w := abrirCon(t, f, a)
	elegir(t, w, "Vistas", "Por nivel · Tablero")
	if got := textos(w); !strings.Contains(got, "Edad: 21") || !strings.Contains(got, "Etiquetas: vip, nuevo") {
		t.Errorf("la tarjeta no enseña los campos elegidos:\n%s", got)
	}
	elegir(t, w, "Suma de cada columna", "Suma de Edad")
	got := textos(w)
	if !strings.Contains(got, "Suma: 66") || !strings.Contains(got, "Se cuentan solo los registros cargados; hay más.") {
		t.Errorf("la suma de «Oro» (21+22+23) no sale o no dice que es parcial")
	}
	capturar(t, w, "tablero-suma")
	test.Tap(botonIcono(w, "Plegar Oro"))
	if got := textos(w); strings.Contains(got, "Persona 1\n") || strings.Contains(got, "Suma: 66") {
		t.Error("plegada, «Oro» sigue enseñando sus tarjetas")
	}
	capturar(t, w, "tablero-plegado")
	otra, w2 := abrirCon(t, f, a)
	if otra.abierta.VistaID != "vk" || botonIcono(w2, "Desplegar Oro") == nil || selectorDe(w2, "Suma de cada columna").Valor() != "Suma de Edad" {
		t.Error("no se recuerda la suma o la columna plegada")
	}
	_ = p
}

// Añadir un CSV a la tabla abierta: se emparejan las columnas, se cuenta y se crean.
func TestAnadirUnCsvALaTabla(t *testing.T) {
	f := nuevoFalso(1)
	p, w := abrirCon(t, f, nil)
	ruta := filepath.Join(t.TempDir(), "altas.csv")
	if err := os.WriteFile(ruta, []byte("Edad;nombre;Mote\n30;Ana;A\nmucha;Bea;B\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p.Elegir = func(fn func([]string)) { fn([]string{ruta}) }
	pulsarEnMenu(t, w, "Personas", "Añadir desde un CSV")
	got := textos(w)
	if !strings.Contains(got, "Se añadirán registros: 2.") || !strings.Contains(got, "quedarán vacíos: 1.") {
		t.Fatalf("no se dice lo que va a pasar:\n%s", got)
	}
	capturar(t, w, "anadir-csv")
	elegir(t, w, "Nombre", "Mote")
	pulsar(t, w, "Añadir desde un CSV")
	for _, quiero := range []string{`POST /tables/t1/records {"data":{"eda":30,"nom":"A"}}`, `POST /tables/t1/records {"data":{"nom":"B"}}`} {
		if !f.vio(quiero) {
			t.Errorf("falta %s en %v", quiero, f.peticiones("POST"))
		}
	}
	if len(p.abierta.rejilla.Registros) != 3 || !strings.Contains(textos(w), "Registros añadidos: 2") {
		t.Errorf("tras añadir:\n%s", textos(w))
	}

	if err := os.WriteFile(ruta, []byte("solo cabecera\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pulsarEnMenu(t, w, "Personas", "Añadir desde un CSV")
	if !strings.Contains(textos(w), "hace falta un CSV") || !boton(w, "Añadir desde un CSV").Inerte {
		t.Errorf("un fichero que no vale no se explica:\n%s", textos(w))
	}
}

// Duplicar una tabla: los campos con sus ids nuevos en la fórmula y en la vista, los
// registros y, al final, los enlaces entre ellos.
func TestDuplicarUnaTabla(t *testing.T) {
	f := nuevoFalso(2)
	campos := f.tablas[0]["fields"].([]m)
	f.tablas[0]["fields"] = append(campos, campoDe("jef", "t1", "Jefe", "link", m{"link_table_id": "t1"}))
	f.registros["t1"][0]["links"] = m{"jef": []string{"r002"}, "emp": []string{"e1"}}
	f.registros["t1"][1]["data"].(m)["niv"] = "Bronce" // una opción que se retiró
	f.vistas["t1"] = []m{{"id": "v1", "table_id": "t1", "name": "Mayores", "kind": "grid", "config": m{"fields": []string{"eda"}}}}
	p, w := abrirCon(t, f, nil)
	pulsarEnMenu(t, w, "Personas", "Duplicar tabla")
	if got := campoDeDialogo(t, w, "Nombre de la tabla").Texto(); got != "Personas (copia)" {
		t.Errorf("se propone %q", got)
	}
	capturar(t, w, "duplicar-tabla")
	pulsar(t, w, "Duplicar tabla")

	copia := f.tablas[2]
	id := copia["id"].(string)
	de := map[string]string{}
	var formula string
	for _, c := range copia["fields"].([]m) {
		de[c["name"].(string)] = c["id"].(string)
		if x, hay := c["formula"].(string); hay && x != "" {
			formula = x
		}
	}
	if len(de) != 9 || formula != "{"+de["Edad"]+"} * 2" {
		t.Fatalf("los campos son %v y la fórmula %q", de, formula)
	}
	if cfg := f.vistas[id][0]["config"].(map[string]any); cfg["fields"].([]any)[0] != de["Edad"] {
		t.Errorf("la vista cita %v", cfg)
	}
	regs := f.registros[id]
	if len(regs) != 2 || regs[0]["data"].(map[string]any)[de["Nombre"]] != "Persona 1" {
		t.Fatalf("los registros son %v", regs)
	}
	enlaces := regs[0]["links"].(map[string]any)
	if got := enlaces[de["Jefe"]].([]any); len(got) != 1 || got[0] != regs[1]["id"] {
		t.Errorf("el enlace a la propia tabla apunta a %v y no a la copia", got)
	}
	if got := enlaces[de["Empresa"]].([]any); got[0] != "e1" {
		t.Errorf("el enlace a otra tabla apunta a %v", got)
	}
	if p.abierta.Activa != id || !strings.Contains(textos(w), "Opciones retiradas que no se han copiado: 1.") {
		t.Errorf("no se abre la copia o no se dice lo que falta:\n%s", textos(w))
	}
}

// Si falla a medias, se dice y se abre lo que haya quedado; si no se ha creado nada, el
// diálogo sigue con lo escrito.
func TestDuplicarUnaTablaAMedias(t *testing.T) {
	f := nuevoFalso(1)
	f.fallan = map[string][]int{"POST /bases/b1/tables": {422, 0}}
	p, w := abrirCon(t, f, nil)
	pulsarEnMenu(t, w, "Personas", "Duplicar tabla")
	campoDeDialogo(t, w, "Nombre de la tabla").PonerTexto("Otra")
	pulsar(t, w, "Duplicar tabla")
	if len(f.tablas) != 2 || campoDeDialogo(t, w, "Nombre de la tabla").Texto() != "Otra" {
		t.Fatal("sin nada creado, el diálogo tiene que seguir con lo escrito")
	}
	// La tabla que toca se llama t<n>: se deja fallar su segundo campo.
	f.trasTabla = func(id string) { f.fallan["POST /tables/"+id+"/fields"] = []int{0, 500} }
	pulsar(t, w, "Duplicar tabla")
	if len(f.tablas) != 3 || p.abierta.Activa != f.tablas[2]["id"] {
		t.Fatalf("no se abre lo que ha quedado: %q", p.abierta.Activa)
	}
	if got := textos(w); !strings.Contains(got, "La copia «Otra» está incompleta.") {
		t.Errorf("no se dice que está a medias:\n%s", got)
	}
}

// El gráfico pagina toda la vista, y cuenta o suma por opción.
func TestElGraficoDeLaTabla(t *testing.T) {
	f := nuevoFalso(620)
	for i, r := range f.registros["t1"] {
		r["data"].(m)["niv"] = []string{"Oro", "Plata"}[i%2]
	}
	p, w := abrirCon(t, f, nil)
	pulsarEnMenu(t, w, "Personas", "Gráfico")
	got := textos(w)
	if !strings.Contains(got, "Registros: 620") || !strings.Contains(got, "310") {
		t.Errorf("no cuenta la tabla entera (620, en dos páginas):\n%s", got)
	}
	capturar(t, w, "grafico")
	elegir(t, w, "Qué se mide", "Suma de Edad")
	elegir(t, w, "Agrupar por", "Etiquetas")
	if got := textos(w); !strings.Contains(got, "Un registro con varias opciones cuenta en cada una.") {
		t.Errorf("no se avisa de que las etiquetas cuentan dos veces:\n%s", got)
	}
	_ = p
}

// «Mis bases»: las favoritas delante, el orden elegido, y una base con su plantilla.
func TestFavoritasYPlantillas(t *testing.T) {
	a := almacenDePega{}
	p, _, w := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "," + basePedidos + "]"})
	p.Almacen = a
	test.Tap(botonIcono(w, "Marcar Clientes como favorita"))
	if g := generalesDe(a[claveGeneral]); !slices.Equal(g.Favoritas, []string{"b1"}) {
		t.Errorf("la favorita no se guarda: %v", a)
	}
	if got := textos(w); strings.Index(got, "Clientes") > strings.Index(got, "Pedidos") {
		t.Errorf("la favorita no va delante:\n%s", got)
	}
	if x := botonIcono(w, "Marcar Clientes como favorita"); !x.Pulsado {
		t.Error("el corazón no dice que está marcada")
	}
	capturar(t, w, "bases-favoritas")

	f := nuevoFalso(0)
	f.tablas = nil
	q, w2 := abrirCon(t, f, nil)
	q.volverALista()
	elegir(t, w2, "Plantilla", "Clientes y pedidos")
	var nombre *ui.Entrada
	recorrer(w2.Canvas().Content(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok && e.Rotulo == "Nombre de la nueva base" {
			nombre = e
		}
	})
	nombre.PonerTexto("Ventas")
	pulsar(t, w2, "Crear base")
	if len(f.tablas) != 2 || f.tablas[1]["name"] != "Pedidos" {
		t.Fatalf("las tablas de la plantilla son %v", f.tablas)
	}
	cliente := f.tablas[1]["fields"].([]m)[1]
	if cliente["link_table_id"] != f.tablas[0]["id"] {
		t.Errorf("«Cliente» enlaza con %v y no con la tabla recién creada", cliente["link_table_id"])
	}
	if v := f.vistas[f.tablas[1]["id"].(string)]; len(v) != 1 || v[0]["kind"] != "kanban" {
		t.Errorf("la plantilla no trae su tablero: %v", v)
	}
}
