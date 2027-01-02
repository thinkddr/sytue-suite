// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

const (
	tresVentas = `{"columns":[{"name":"zona","type":"text"},{"name":"total","type":"number"}],"rows":[["Sur",5],["Norte",20],["Sur",30]]}`
	dosZonas   = `{"columns":[{"name":"zona","type":"text"},{"name":"jefe","type":"text"}],"rows":[["Sur","Eva"],["Norte","Luis"]]}`
)

// panelDePasos abre «Pasos aplicados» sobre un libro con dos tablas de fuera: «Tabla1», en A1
// y con los pasos dados, y «Tabla2», en F1.
func panelDePasos(t *testing.T, s *conectores, pasos ...consulta.Paso) (*Lienzo, *pasosConsulta) {
	t.Helper()
	if s.respuestas == nil {
		s.respuestas = map[string]string{"POST /execute": tresVentas}
	}
	c := lienzoTraducido(t)
	c.Externos = s.docs(t)
	c.lanzar = func(f func()) { f() }
	w := test.NewTempWindow(t, c)
	w.Resize(fyne.NewSize(1000, 800))
	for _, p := range []struct {
		ancla, conexion, datos string
		pasos                  []consulta.Paso
	}{{"A1", "c1", tresVentas, pasos}, {"F1", "c2", dosZonas, nil}} {
		datos, _ := consulta.LeerResultado([]byte(p.datos))
		ancla, _ := celdaDe(p.ancla)
		if !c.ponerExterna(0, DatosDeFuera{Ancla: ancla, Conexion: p.conexion, Spec: consulta.Spec{Rest: &consulta.Rest{Ruta: "/" + p.conexion}}, Pasos: p.pasos, Datos: datos}) {
			t.Fatal("no se escribe la tabla de partida")
		}
	}
	c.Rejilla.Seleccionar(0, 0, false)
	x := c.abrirPasos()
	if x == nil {
		t.Fatal("el panel no se abre")
	}
	return c, x
}

// pieza es un control del panel por su nombre.
func pieza[T fyne.CanvasObject](t *testing.T, x *pasosConsulta, id string) T {
	t.Helper()
	p, ok := x.piezas[id].(T)
	if !ok {
		t.Fatalf("no hay %q", id)
	}
	return p
}

// tocar pulsa un botón del panel si se puede.
func tocar(t *testing.T, x *pasosConsulta, id string) {
	t.Helper()
	b := pieza[*ui.Boton](t, x, id)
	if b.Inerte {
		t.Fatalf("%q no se puede pulsar", b.Texto)
	}
	b.Tapped(nil)
}

func pasosEnTexto(x *pasosConsulta) string {
	out := make([]string, 0, len(x.pasos))
	for i, p := range x.pasos {
		out = append(out, x.describir(p))
		if x.elegido == i {
			out[i] = "*" + out[i]
		}
	}
	return strings.Join(out, " | ")
}

func TestLosPasosSeEscribenYSeAplican(t *testing.T) {
	s := &conectores{}
	c, x := panelDePasos(t, s)
	if got := s.ultimo("POST /execute"); got != `POST /execute {"connection_id":"c1","query":{"rest":{"path":"/c1"}}}` {
		t.Errorf("pide %s", got)
	}
	if txt := textoDeLaVentana(x.cuerpo); !strings.Contains(txt, "Sin pasos") || !strings.Contains(txt, "3 filas · 2 columnas") {
		t.Errorf("de entrada dice %s", txt)
	}

	x.anadir(consulta.PasoFiltrar)
	pieza[*ui.Selector](t, x, "en curso common.column").AlElegir(1)
	pieza[*ui.Selector](t, x, "en curso common.condition").AlElegir(3)
	pieza[*ui.Entrada](t, x, "en curso valor").PonerTexto("10")
	tocar(t, x, "guardar paso")
	if len(x.tras(1).Filas) != 2 || x.elegido != 0 || !strings.Contains(textoDeLaVentana(x.cuerpo), "2 filas · 2 columnas") {
		t.Errorf("tras filtrar quedan %v", x.tras(1).Filas)
	}

	x.anadir(consulta.PasoOrdenar)
	pieza[*ui.Selector](t, x, "en curso nivel 0").AlElegir(1)
	pieza[*ui.Selector](t, x, "en curso sentido 0").AlElegir(1)
	tocar(t, x, "guardar paso")
	x.anadir(consulta.PasoMantener)
	pieza[*ui.Entrada](t, x, "en curso cuantas").PonerTexto("1")
	tocar(t, x, "guardar paso")
	if got := pasosEnTexto(x); got != "Filtrar filas: total mayor que 10 | Ordenar: total ↓ | *Mantener filas: Primeras 1" {
		t.Errorf("la lista dice %s", got)
	}

	// Subir, editar, dejar a medias y quitar.
	tocar(t, x, "paso 2 common.moveUp")
	if got := pasosEnTexto(x); got != "Filtrar filas: total mayor que 10 | *Mantener filas: Primeras 1 | Ordenar: total ↓" {
		t.Errorf("tras subirlo: %s", got)
	}
	if !pieza[*ui.Boton](t, x, "paso 0 common.moveUp").Inerte || !pieza[*ui.Boton](t, x, "paso 2 common.moveDown").Inerte {
		t.Error("el primero se puede subir, o el último bajar")
	}
	tocar(t, x, "paso 1 common.moveDown")
	tocar(t, x, "paso 0 action.edit")
	pieza[*ui.Entrada](t, x, "en curso valor").PonerTexto("99")
	tocar(t, x, "dejar paso")
	if x.pasos[0].Valor == nil || *x.pasos[0].Valor != "10" {
		t.Error("cancelar cambia el paso")
	}
	tocar(t, x, "paso 2 action.removeItem")
	if got := pasosEnTexto(x); got != "Filtrar filas: total mayor que 10 | *Ordenar: total ↓" {
		t.Errorf("tras quitarlo: %s", got)
	}
	// Pulsar uno enseña cómo quedaba tras él, y el origen, los datos sin tocar.
	pieza[*ui.FilaPulsable](t, x, "paso -1").AlPulsar()
	if !strings.Contains(textoDeLaVentana(x.cuerpo), "3 filas") {
		t.Error("el origen no enseña los datos sin tocar")
	}

	tocar(t, x, "aplicar")
	if x.d.Abierto() {
		t.Error("aplicar no cierra")
	}
	if got := htmlDe(c.Libro, 0, "A1", "A2", "B2", "A3", "B3", "A4"); got != "zona|Sur|30|Norte|20|" {
		t.Errorf("la hoja tiene %s", got)
	}
	e, _ := c.Libro.externaDe("Tabla1")
	if b, _ := json.Marshal(e.Pasos); string(b) != `[{"column":"total","kind":"filter","op":"gt","value":"10"},{"by":[{"column":"total","dir":"desc"}],"kind":"sort"}]` {
		t.Errorf("la web leerá %s", b)
	}
	if len(c.Libro.Externas()) != 2 || e.Conexion != "c1" {
		t.Errorf("queda %+v", c.Libro.Externas())
	}
}

func TestUnPasoRotoNoSeAplica(t *testing.T) {
	s := &conectores{}
	valor := "10"
	c, x := panelDePasos(t, s,
		consulta.Paso{Clase: consulta.PasoFiltrar, Columna: "total", Op: "gt", Valor: &valor},
		consulta.Paso{Clase: consulta.PasoQuitar, Columnas: []string{"no está"}},
		consulta.Paso{Clase: consulta.PasoMantener, Extremo: "first", Cuenta: 1})
	if x.roto == nil || x.roto.Paso != 1 || !strings.Contains(textoDeLaVentana(x.cuerpo), "Error en el paso 2:") {
		t.Fatalf("no dice que está roto: %+v", x.roto)
	}
	if pieza[*ui.Rotulo](t, x, "paso 1 rotulo").Token != "danger-text" || pieza[*ui.Rotulo](t, x, "paso 0 rotulo").Token == "danger-text" {
		t.Error("no señala cuál es")
	}
	// Se ve lo que hay hasta el que falla.
	if len(x.tras(x.elegido+1).Filas) != 2 {
		t.Errorf("enseña %v", x.tras(x.elegido+1).Filas)
	}
	if !pieza[*ui.Boton](t, x, "aplicar").Inerte {
		t.Error("se puede aplicar")
	}
	antes := c.Serializar()
	x.aplicar()
	if !x.d.Abierto() || c.Serializar() != antes {
		t.Error("aplicar con un paso roto escribe en la hoja")
	}
	tocar(t, x, "paso 1 action.removeItem")
	if x.roto != nil || pieza[*ui.Boton](t, x, "aplicar").Inerte {
		t.Error("al quitarlo no se arregla")
	}
}

// Cada clase del menú se puede empezar, dejar lista y guardar, y lo guardado da una tabla.
func TestTodasLasClasesDePasoSeEscriben(t *testing.T) {
	marcar := func(id string, cuales ...string) func(*testing.T, *pasosConsulta) {
		return func(t *testing.T, x *pasosConsulta) {
			for _, i := range cuales {
				pieza[*ui.Eleccion](t, x, "en curso "+id+" "+i).AlCambiar(true)
			}
		}
	}
	for clase, d := range map[string]struct {
		hacer func(*testing.T, *pasosConsulta)
		queda string // la primera fila de lo que sale, con su cabecera
		dice  string
	}{
		consulta.PasoFiltrar: {func(t *testing.T, x *pasosConsulta) {
			pieza[*ui.Selector](t, x, "en curso common.column").AlElegir(1)
			pieza[*ui.Selector](t, x, "en curso common.condition").AlElegir(5)
			pieza[*ui.Entrada](t, x, "en curso valor").PonerTexto("6")
			pieza[*ui.Entrada](t, x, "en curso valor 2").PonerTexto("25")
		}, "zona,total/Norte,20", "Filtrar filas: total entre 6 – 25"},
		consulta.PasoElegir:    {marcar("", "1", "0"), "total,zona/5,Sur", "Elegir columnas: total, zona"},
		consulta.PasoQuitar:    {marcar("", "0"), "total/5", "Quitar columnas: zona"},
		consulta.PasoReordenar: {marcar("", "0", "0"), "total,zona/5,Sur", "Reordenar columnas: total, zona"},
		consulta.PasoRenombrar: {func(t *testing.T, x *pasosConsulta) {
			pieza[*ui.Entrada](t, x, "en curso common.newName").PonerTexto("área")
		}, "área,total/Sur,5", "Renombrar columna: zona → área"},
		consulta.PasoTipo: {func(t *testing.T, x *pasosConsulta) {
			pieza[*ui.Selector](t, x, "en curso chart.field.type").AlElegir(1)
		}, "zona,total/,5", "Cambiar tipo: zona → Número"},
		consulta.PasoOrdenar: {func(t *testing.T, x *pasosConsulta) {
			tocar(t, x, "en curso query.addLevel")
			tocar(t, x, "en curso quitar nivel 1")
		}, "zona,total/Norte,20", "Ordenar: zona ↑"},
		consulta.PasoAgrupar: {func(t *testing.T, x *pasosConsulta) {
			tocar(t, x, "en curso query.addAgg")
			pieza[*ui.Selector](t, x, "en curso funcion 1").AlElegir(0)
			pieza[*ui.Selector](t, x, "en curso agregado 1").AlElegir(1)
			pieza[*ui.Entrada](t, x, "en curso como 1").PonerTexto("suma")
		}, "zona,recuento,suma/Sur,2,35", "Agrupar por: zona (Contar → recuento, Suma → suma)"},
		consulta.PasoAnadir: {func(t *testing.T, x *pasosConsulta) {
			pieza[*ui.Entrada](t, x, "en curso common.expression").PonerTexto("{total} * 2")
		}, "zona,total,personalizada/Sur,5,10", "Añadir columna: personalizada = {total} * 2"},
		consulta.PasoReemplazar: {func(t *testing.T, x *pasosConsulta) {
			pieza[*ui.Entrada](t, x, "en curso buscar").PonerTexto("Sur")
			pieza[*ui.Entrada](t, x, "en curso poner").PonerTexto("S")
		}, "zona,total/S,5", "Reemplazar valores: zona: «Sur» → «S»"},
		consulta.PasoDuplicados: {marcar("", "0"), "zona,total/Sur,5", "Quitar duplicados: zona"},
		consulta.PasoMantener: {func(t *testing.T, x *pasosConsulta) {
			pieza[*ui.Selector](t, x, "en curso extremo").AlElegir(1)
			pieza[*ui.Entrada](t, x, "en curso cuantas").PonerTexto("1")
		}, "zona,total/Sur,30", "Mantener filas: Últimas 1"},
		consulta.PasoQuitarFilas: {nil, "zona,total/Norte,20", "Quitar filas: Primeras 1"},
		consulta.PasoDespivotar: {
			marcar("query.unpivot.columns", "1"), "zona,Atributo,Valor/Sur,total,5",
			"Despivotar columnas: total → Atributo / Valor",
		},
		consulta.PasoPivotar: {nil, "Sur,Norte/35,20", "Pivotar (columnas por valores): zona (Suma: total)"},
		consulta.PasoAnexar:  {nil, "zona,total,jefe/Sur,5,", "Anexar otra consulta: Tabla2"},
		consulta.PasoCombinar: {func(t *testing.T, x *pasosConsulta) {
			if !pieza[*ui.Boton](t, x, "guardar paso").Inerte {
				t.Error("se puede guardar sin la columna de la otra")
			}
			pieza[*ui.Selector](t, x, "en curso derecha 0").AlElegir(0)
		}, "zona,total,jefe/Sur,5,Eva", "Combinar (merge/join): Tabla2"},
	} {
		t.Run(clase, func(t *testing.T) {
			_, x := panelDePasos(t, &conectores{})
			x.anadir(clase)
			if d.hacer != nil {
				d.hacer(t, x)
			}
			tocar(t, x, "guardar paso")
			if x.roto != nil {
				t.Fatalf("no se puede aplicar: %v", x.roto.Err)
			}
			g := x.tras(1).Rejilla()
			if got := strings.Join(g[0], ",") + "/" + strings.Join(g[1], ","); got != d.queda {
				t.Errorf("sale %s; tenía que salir %s", got, d.queda)
			}
			if got := x.describir(x.pasos[0]); got != d.dice {
				t.Errorf("se lee %q; tenía que leerse %q", got, d.dice)
			}
		})
	}
	if len(consulta.Clases) != 17 {
		t.Errorf("hay %d clases de paso y aquí se prueban 17", len(consulta.Clases))
	}
}

func TestElPanelDePasosPideLosDatos(t *testing.T) {
	s := &conectores{respuestas: map[string]string{"POST /execute": `502{"code":"upstream_error"}`}}
	c, x := panelDePasos(t, s)
	if x.crudo != nil || !strings.Contains(textoDeLaVentana(x.cuerpo), "La API ha respondido con un error.") || !pieza[*ui.Boton](t, x, "aplicar").Inerte {
		t.Error("el fallo no se cuenta")
	}
	s.respuestas["POST /execute"] = tresVentas
	tocar(t, x, "reintentar")
	if x.crudo == nil || x.fallo != "" {
		t.Error("reintentar no vuelve a pedirlos")
	}
	// La otra tabla, con los suyos; y la respuesta de la primera, si llega tarde, no cuenta.
	pieza[*ui.Selector](t, x, "tabla").AlElegir(1)
	if got := s.ultimo("POST /execute"); !strings.Contains(got, `"c2"`) || x.tabla != 1 {
		t.Errorf("al cambiar de tabla pide %s", got)
	}
	var camino []func()
	c.lanzar = func(f func()) { camino = append(camino, f) }
	x.cargar(1)
	x.cargar(0)
	s.respuestas["POST /execute"] = dosZonas
	camino[1]()
	s.respuestas["POST /execute"] = tresVentas
	camino[0]()
	if x.tabla != 0 || x.crudo.Columnas[1].Nombre != "jefe" {
		t.Errorf("la respuesta vieja pisa a la nueva: tabla %d, %v", x.tabla, x.crudo.Columnas)
	}
}

func TestTransformarSoloDondeSePuede(t *testing.T) {
	s := &conectores{}
	c, x := panelDePasos(t, s)
	x.cerrar()
	ctx := &editor.Contexto{Tipo: editor.Hoja, Lienzo: c, Zoom: 100, T: c.T}
	boton := func() *editor.BotonCinta {
		return botonDeCinta(c.cuerpoDatos(ctx), "Transformar datos (pasos aplicados)")
	}
	if boton().Inerte {
		t.Error("con tablas de fuera no se ofrece")
	}
	// Se abre sobre la tabla del cursor.
	c.Rejilla.Seleccionar(5, 1, false)
	if x := c.abrirPasos(); x == nil || x.tabla != 1 {
		t.Error("no se abre sobre la tabla del cursor")
	} else {
		x.cerrar()
	}
	n, avisos := len(s.visto), 0
	c.AlAviso = func(ui.TonoAviso, string, string) { avisos++ }
	c.Libro.h().proteccion = &Proteccion{}
	if c.abrirPasos() != nil || avisos != 1 || len(s.visto) != n {
		t.Error("con la hoja protegida se abre")
	}
	c.Libro.h().proteccion = nil
	if ctx.SoloLectura = true; !boton().Inerte {
		t.Error("en solo lectura se ofrece")
	}
	ctx.SoloLectura = false
	if c.Libro.h().externas = nil; !boton().Inerte {
		t.Error("sin tablas de fuera se ofrece")
	}
}

// La procedencia de una tabla de Sytue Bases sigue ahí tras cambiarle los pasos: la web la
// pierde.
func TestAplicarPasosConservaLaProcedencia(t *testing.T) {
	s := &conectores{respuestas: map[string]string{"POST /execute": deLaBase}}
	c, x := panelDePasos(t, s)
	x.anadir(consulta.PasoMantener)
	tocar(t, x, "guardar paso")
	tocar(t, x, "aplicar")
	if e, _ := c.Libro.externaDe("Tabla1"); e.Procedencia == nil || e.Procedencia.Base != "CRM" || len(e.Pasos) != 1 {
		t.Errorf("queda %+v", e)
	}
}

func TestUnPasoAMediasNoSeGuarda(t *testing.T) {
	_, x := panelDePasos(t, &conectores{})
	listo := func() bool { return !pieza[*ui.Boton](t, x, "guardar paso").Inerte }
	x.anadir(consulta.PasoPivotar)
	pieza[*ui.Selector](t, x, "en curso query.valuesColumn").AlElegir(0)
	if listo() {
		t.Error("se puede pivotar una columna por sí misma")
	}
	x.anadir(consulta.PasoAgrupar)
	tocar(t, x, "en curso query.addAgg")
	if listo() {
		t.Error("vale una agregación sin nombre, que al volver a abrir no estaría")
	}
	pieza[*ui.Entrada](t, x, "en curso como 1").PonerTexto("otra")
	if !listo() {
		t.Error("con su nombre no se puede guardar")
	}
	// Una suma necesita columna; contar, no.
	pieza[*ui.Selector](t, x, "en curso funcion 1").AlElegir(0)
	if x.enCurso.paso.Agregados[1].Columna != "zona" {
		t.Errorf("suma %q", x.enCurso.paso.Agregados[1].Columna)
	}
	x.anadir(consulta.PasoCombinar)
	pieza[*ui.Selector](t, x, "en curso derecha 0").AlElegir(0)
	tocar(t, x, "en curso query.addKeyPair")
	if listo() {
		t.Error("vale un par de claves a medias")
	}
	x.guardarPaso()
	if len(x.pasos) != 0 {
		t.Error("se guarda un paso a medias")
	}
	// Las columnas que se ofrecen son las que llegan a ese paso.
	x.anadir(consulta.PasoRenombrar)
	pieza[*ui.Entrada](t, x, "en curso common.newName").PonerTexto("área")
	tocar(t, x, "guardar paso")
	ofrece := func() string { return pieza[*ui.Selector](t, x, "en curso common.column").Opciones[0] }
	x.anadir(consulta.PasoFiltrar)
	if ofrece() != "área" {
		t.Errorf("tras renombrar ofrece %q", ofrece())
	}
	x.editar(0)
	if ofrece() != "zona" {
		t.Errorf("al editar el primero ofrece %q", ofrece())
	}
}
