// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// libroDeFuera es una hoja como la deja la web: «Tabla1» traída de una API y ordenada,
// «Tabla2» de Sytue Bases, y «Tabla3» hecha a mano.
const libroDeFuera = `{"active":0,"sheets":[{"name":"H","cells":{"B2":"n","C2":"v","B3":"a","C3":"1","B4":"b","C4":"2","E2":"z","E3":"9","H1":"x"},` +
	`"tables":[{"name":"Tabla1","range":"B2:C4","style":"green"},{"name":"Tabla2","range":"E2:E3"},{"name":"Tabla3","range":"H1:H2"}],` +
	`"externalTables":[{"table":"Tabla1","connectionId":"c1","anchor":"B2","spec":{"rest":{"path":"/v","query":{"m":"1"},"root_path":"data"}},` +
	`"transform":[{"kind":"sort","by":[{"column":"v","dir":"desc"}]}],"refreshedAt":"2026-12-01T10:00:00.000Z"},` +
	`{"table":"Tabla2","connectionId":"c2","anchor":"E2","spec":{"bases":{}},"provenance":{"source":"sytue-bases","baseName":"CRM","tableName":"Clientes","grantedAt":"2026-11-01T00:00:00Z","grantedBy":"Ana","version":2}}]}]}`

func abrirDeFuera(t *testing.T) *Lienzo {
	t.Helper()
	c := lienzoDePrueba()
	if !c.Cargar(libroDeFuera) {
		t.Fatal("un libro con datos externos se abre cerrado")
	}
	return c
}

func anclas(h *hojaLibro) string {
	out := make([]string, 0, len(h.externas))
	for _, e := range h.externas {
		out = append(out, e.Tabla+" "+e.Ancla)
	}
	return strings.Join(out, ", ")
}

// Lo primero: lo que la web haya guardado sale igual, también tras cambiar otra celda. Sin la
// consulta, la tabla no se podría volver a traer nunca.
func TestLosDatosExternosSeConservan(t *testing.T) {
	c := abrirDeFuera(t)
	if !igual(t, libroDeFuera, c.Serializar()) {
		t.Errorf("sin tocar nada sale distinto:\n%s", c.Serializar())
	}
	c.Libro.Escribir(9, 9, "nota")
	if !igual(t, strings.Replace(libroDeFuera, `"H1":"x"`, `"H1":"x","J10":"nota"`, 1), c.Serializar()) {
		t.Errorf("al escribir en otra celda cambia algo más:\n%s", c.Serializar())
	}
}

// Una consulta con algo que no se sabría volver a escribir cierra el libro.
func TestUnaConsultaQueNoSeEntiendeEnteraNoSeEdita(t *testing.T) {
	doc := strings.Replace(libroDeFuera, `{"kind":"sort"`, `{"kind":"loQueVenga","n":1},{"kind":"sort"`, 1)
	if c := lienzoDePrueba(); c.Cargar(doc) {
		t.Error("se abre para editar y al guardar perdería un paso")
	}
	if c := lienzoDePrueba(); !c.Cargar(`{"active":0,"sheets":[{"name":"H","cells":{},"externalTables":[]}]}`) {
		t.Error("una lista vacía no pierde nada")
	}
}

func TestLaConsultaSigueASuTabla(t *testing.T) {
	t.Run("al insertar una fila encima", func(t *testing.T) {
		l := abrirDeFuera(t).Libro
		l.Estructura("insrow", "above", 0, 0, 0, 0)
		if got := anclas(l.h()); got != "Tabla1 B3, Tabla2 E3" {
			t.Error(got)
		}
		l.Deshacer()
		if got := anclas(l.h()); got != "Tabla1 B2, Tabla2 E2" {
			t.Error("deshacer deja", got)
		}
	})
	t.Run("al borrar sus columnas se va", func(t *testing.T) {
		l := abrirDeFuera(t).Libro
		l.Estructura("delcol", "", 1, 0, 2, 0)
		if got := anclas(l.h()); got != "Tabla2 C2" {
			t.Error(got)
		}
	})
	t.Run("la que ya no tenía tabla se queda como estaba", func(t *testing.T) {
		c := lienzoDePrueba()
		c.Cargar(strings.Replace(libroDeFuera, `{"name":"Tabla2","range":"E2:E3"},`, "", 1))
		c.Libro.Estructura("insrow", "above", 0, 0, 0, 0)
		if got := anclas(c.Libro.h()); got != "Tabla1 B3, Tabla2 E2" {
			t.Error(got)
		}
	})
	t.Run("al cortar y pegar", func(t *testing.T) {
		l := abrirDeFuera(t).Libro
		if !l.MoverRango(0, formula.Rect{C1: 1, R1: 1, C2: 2, R2: 3}, Celda{C: 10, F: 5}) {
			t.Fatal("no se mueve")
		}
		if got := anclas(l.h()); got != "Tabla1 K6, Tabla2 E2" {
			t.Error(got)
		}
	})
	t.Run("al pegarla en otra hoja", func(t *testing.T) {
		l := abrirDeFuera(t).Libro
		l.Anadir("Otra")
		if !l.MoverRango(0, formula.Rect{C1: 1, R1: 1, C2: 2, R2: 3}, Celda{}) {
			t.Fatal("no se mueve")
		}
		if got := anclas(&l.f.hojas[0]) + " | " + anclas(&l.f.hojas[1]); got != "Tabla2 E2 | Tabla1 A1" {
			t.Error(got)
		}
	})
	t.Run("al quitar la tabla", func(t *testing.T) {
		l := abrirDeFuera(t).Libro
		l.QuitarTabla(0)
		if got := anclas(l.h()); got != "Tabla2 E2" {
			t.Error(got)
		}
	})
	// El servidor rechaza el guardado entero si cambia una consulta de una hoja protegida.
	t.Run("con la hoja protegida no se toca", func(t *testing.T) {
		l := abrirDeFuera(t).Libro
		l.h().proteccion = &Proteccion{}
		l.h().proteccion.InsertRows = true
		l.Estructura("insrow", "above", 0, 0, 0, 0)
		if got := anclas(l.h()); got != "Tabla1 B2, Tabla2 E2" {
			t.Error(got)
		}
	})
}

// contestacion es lo que manda el servicio, tal y como llega.
func contestacion(t *testing.T, crudo string) consulta.Resultado {
	t.Helper()
	r, ok := consulta.LeerResultado([]byte(crudo))
	if !ok {
		t.Fatal("la contestación de la prueba no es una tabla")
	}
	return r
}

func htmlDe(l *Libro, i int, refs ...string) string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		k, _ := celdaDe(r)
		out = append(out, l.f.hojas[i].celdas[k])
	}
	return strings.Join(out, "|")
}

func TestPonerDatosDeFuera(t *testing.T) {
	c := lienzoDePrueba()
	l := c.Libro
	l.Escribir(2, 3, "tapada")
	e, ok := l.PonerExterna(0, DatosDeFuera{
		Ancla: Celda{C: 1, F: 1}, Estilo: "blue", Conexion: "c1", Spec: consulta.Spec{Rest: &consulta.Rest{Ruta: "/v"}},
		Pasos: consulta.SanearPasos([]byte(`[{"kind":"sort","by":[{"column":"v","dir":"desc"}]}]`)),
		Datos: contestacion(t, `{"columns":[{"name":"n","type":"text"},{"name":"v","type":"number"}],"rows":[["<a>",1.5],["=1+1",20],["",null]]}`),
	})
	if !ok || e.Tabla != "Tabla1" || e.Refresco || e.Recortada || textoDeRect(e.Rango) != "B2:C5" {
		t.Fatalf("%+v %v", e, ok)
	}
	// Lo que viene de fuera nunca es una fórmula ni HTML, y una celda sin dato queda vacía.
	if got := htmlDe(l, 0, "B2", "C2", "B3", "C3", "B4", "C4", "B5", "C5"); got != "n|v|||'=1+1|20|&lt;a&gt;|1.5" {
		t.Errorf("celdas %s", got)
	}
	if v := l.Valor(1, 3); v != "=1+1" {
		t.Errorf("el texto del origen vale %v", v)
	}
	h := l.h()
	if len(h.tablas) != 1 || h.tablas[0].Style != "blue" || h.tablas[0].Range != "B2:C5" ||
		h.filtro == nil || h.filtro.Row != 1 || h.filtro.C1 != 1 || h.filtro.C2 != 2 {
		t.Errorf("tabla %+v, filtro %+v", h.tablas, h.filtro)
	}
	var doc struct {
		Sheets []struct {
			ExternalTables []map[string]any `json:"externalTables"` //nolint:tagliatelle // el nombre lo fija la web
		} `json:"sheets"`
	}
	if err := json.Unmarshal([]byte(c.Serializar()), &doc); err != nil {
		t.Fatal(err)
	}
	ficha := doc.Sheets[0].ExternalTables[0]
	if ficha["table"] != "Tabla1" || ficha["connectionId"] != "c1" || ficha["anchor"] != "B2" || len(ficha["transform"].([]any)) != 1 ||
		len(ficha["refreshedAt"].(string)) != len("2026-12-01T10:00:00.000Z") {
		t.Errorf("la consulta se guarda como %v", ficha)
	}
	l.Deshacer()
	if len(l.h().externas)+len(l.h().tablas) != 0 || htmlDe(l, 0, "C4") != "tapada" {
		t.Error("deshacer no lo quita todo de una vez")
	}
	if _, ok := l.PonerExterna(0, DatosDeFuera{Conexion: "c", Datos: consulta.Resultado{}}); ok || l.PuedeDeshacer() && len(l.pasado) != 1 {
		t.Error("una tabla sin columnas se escribe")
	}
}

func TestActualizarDatosDeFuera(t *testing.T) {
	l := abrirDeFuera(t).Libro
	l.AlternarTotales(0) // B2:C5, con la suma en la última columna
	l.Estructura("insrow", "above", 0, 0, 0, 0)
	e := l.Externas()[0]
	out, ok := l.PonerExterna(0, DatosDeFuera{
		Tabla: "Tabla1", Ancla: Celda{C: 1, F: 1}, Conexion: e.Conexion, Spec: e.Spec, Pasos: e.Pasos,
		Datos: contestacion(t, `{"columns":[{"name":"n","type":"text"},{"name":"v","type":"number"}],"rows":[["c",7]]}`),
	})
	if !ok || !out.Refresco || textoDeRect(out.Rango) != "B3:C4" {
		t.Fatalf("no se escribe donde está hoy la tabla: %+v", out)
	}
	if got := htmlDe(l, 0, "B3", "C3", "B4", "C4", "B5", "C5"); got != "n|v|c|7||" {
		t.Errorf("quedan filas de antes: %s", got)
	}
	x := l.Tablas()[0]
	if x.Range != "B3:C5" || !x.TotalsRow || x.Totals["1"] != "sum" || x.Style != "green" || len(l.Tablas()) != 3 {
		t.Errorf("la tabla pierde lo suyo: %+v", x)
	}
	if got := anclas(l.h()); got != "Tabla1 B3, Tabla2 E3" {
		t.Error(got)
	}
}

// Una tabla nueva no se llama como una consulta que se quedó sin tabla: heredaría sus datos.
func TestElNombreDeUnaConsultaHuerfanaNoSeReutiliza(t *testing.T) {
	c := lienzoDePrueba()
	c.Cargar(strings.Replace(libroDeFuera, `{"name":"Tabla2","range":"E2:E3"},`, "", 1))
	if tb, _ := c.Libro.CrearTabla("K1:L3", true, ""); tb.Name != "Tabla4" {
		t.Errorf("se llama %s", tb.Name)
	}
}

// Anexar otra tabla de fuera usa lo que hay hoy en la hoja, y una tabla no se anexa a sí misma.
func TestLosPasosVenLasOtrasTablasDeLaHoja(t *testing.T) {
	l := abrirDeFuera(t).Libro
	otra := l.otraExterna(0, "Tabla1")
	x, ok, err := otra("Tabla2")
	if !ok || err != nil || len(x.Filas) != 1 || x.Columnas[0].Nombre != "z" {
		t.Errorf("Tabla2: %+v %v %v", x, ok, err)
	}
	for _, n := range []string{"Tabla1", "Tabla3", "Nada"} { // ella misma, una que no es de fuera, ninguna
		if _, ok, _ := otra(n); ok {
			t.Errorf("se encuentra %s", n)
		}
	}
}

func TestEscribirLoDeFueraAvisa(t *testing.T) {
	c := abrirDeFuera(t)
	c.T = func(k string, v i18n.Vars) string {
		if v["range"] != nil {
			return k + " " + v["name"].(string) + " " + v["range"].(string)
		}
		return k
	}
	var avisos []string
	c.AlAviso = func(tono ui.TonoAviso, titulo, detalle string) {
		avisos = append(avisos, map[ui.TonoAviso]string{ui.AvisoAdvertencia: "ojo "}[tono]+titulo+": "+detalle)
	}
	datos := contestacion(t, `{"columns":[{"name":"n","type":"text"},{"name":"v","type":"number"}],"rows":[["c",7]]}`)
	if !c.ponerExterna(0, DatosDeFuera{Tabla: "Tabla1", Conexion: "c1", Datos: datos}) {
		t.Fatal("no se escribe")
	}
	if c.Rejilla.sel != (Celda{C: 1, F: 1}) || c.Rejilla.ext == nil || *c.Rejilla.ext != (Celda{C: 2, F: 2}) {
		t.Errorf("queda elegido %v:%v", c.Rejilla.sel, c.Rejilla.ext)
	}
	c.ponerExterna(0, DatosDeFuera{Ancla: Celda{C: MaxColumnas - 1, F: 0}, Conexion: "c1", Datos: datos})
	c.Libro.h().proteccion = &Proteccion{}
	if c.ponerExterna(0, DatosDeFuera{Tabla: "Tabla1", Conexion: "c1", Datos: datos}) {
		t.Error("escribe en una hoja protegida")
	}
	quiero := []string{
		"sheet.msg.extRefreshed: sheet.msg.extDetail Tabla1 B2:C3",
		"ojo sheet.msg.extImported: sheet.msg.extDetail Tabla4 XFD1:XFD2 sheet.msg.extTruncated",
		"sheet.msg.protectedSheet: sheet.msg.protectedCell",
	}
	if strings.Join(avisos, "\n") != strings.Join(quiero, "\n") {
		t.Errorf("avisa\n%s", strings.Join(avisos, "\n"))
	}
	c.SoloLectura(true)
	if c.ponerExterna(0, DatosDeFuera{Tabla: "Tabla1", Conexion: "c1", Datos: datos}) {
		t.Error("escribe en solo lectura")
	}
}
