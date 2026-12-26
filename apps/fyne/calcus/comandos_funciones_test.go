// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
)

// Las herramientas de la hoja tal como llegan de la cinta: los mismos casos que
// `calcus-funciones-lienzo.test.tsx` de la web. Lo que calcula cada una lo comprueban los
// vectores compartidos (`funciones_test.go`).

// conHoja abre un libro con una hoja: el JSON de sus claves, sin las llaves.
func conHoja(t *testing.T, claves string) *Lienzo {
	t.Helper()
	return conLibro(t, `{"active":0,"sheets":[{"name":"Hoja1",`+claves+`}]}`)
}

func conLibro(t *testing.T, doc string) *Lienzo {
	t.Helper()
	personal := editor.Personal
	editor.Personal = almacenDePrueba{}
	t.Cleanup(func() { editor.Personal = personal })
	lz := lienzoTraducido(t)
	if !lz.Cargar(doc) {
		t.Fatalf("el libro se abre en solo lectura: %s", doc)
	}
	return lz
}

// marcar elige un rango.
func marcar(t *testing.T, lz *Lienzo, ref string) {
	t.Helper()
	rc := rangoDe(t, ref)
	lz.Rejilla.Seleccionar(rc.C1, rc.R1, false)
	if rc.C1 != rc.C2 || rc.R1 != rc.R2 {
		lz.Rejilla.Seleccionar(rc.C2, rc.R2, true)
	}
}

// escritas son las celdas con algo de la hoja activa, por referencia.
func escritas(l *Libro) map[string]string {
	out := map[string]string{}
	for k, html := range l.h().celdas {
		out[Ref(k.C, k.F)] = html
	}
	return out
}

const letrasYNumeros = `"cells":{"A1":"1","B1":"x","A2":"5","B2":"y","A3":"3"}`

// TestCadaHerramientaEsUnPasoDeDeshacer: por mucho que toque, se deshace de una vez, y lo que
// queda es lo de antes.
func TestCadaHerramientaEsUnPasoDeDeshacer(t *testing.T) {
	for _, x := range []struct {
		nombre string
		cmd    editor.Comando
		valor  string
		rango  string
	}{
		{"serie", CmdSerie, `{"type":"linear","step":1}`, "A1:A6"},
		{"orden", CmdOrdenVarias, `{"keys":[{"col":0,"desc":true},{"col":1}]}`, "A1:B3"},
		{"estilo", CmdEstiloCelda, "good", "A1:B3"},
		{"bordes", CmdBordes, `{"side":"outer","stroke":"double"}`, "A1:B3"},
		{"giro", CmdEstilo, `{"rot":90}`, "A1:B3"},
		{"casillas", CmdCasilla, "", "A1:A3"},
		{"pegado", CmdPegadoEspecial, `{"what":"values","op":"add","transpose":true}`, "A1"},
		{"cuadrícula", CmdCuadricula, "", "A1"},
		{"encabezados", CmdEncabezadosDeVer, "", "A1"},
	} {
		lz := conHoja(t, letrasYNumeros)
		fyne.CurrentApp().Clipboard().SetContent("1\t2\n3\t4")
		antes := lz.Serializar()
		marcar(t, lz, x.rango)
		lz.Mandar(x.cmd, x.valor)
		if lz.Serializar() == antes {
			t.Errorf("%s: no cambia nada", x.nombre)
			continue
		}
		lz.Deshacer(false)
		if g := lz.Serializar(); g != antes {
			t.Errorf("%s: al deshacer una vez queda\n %s\ny era\n %s", x.nombre, g, antes)
		}
		if lz.Libro.PuedeDeshacer() {
			t.Errorf("%s: ha dejado más de un paso", x.nombre)
		}
	}
}

// TestOrdenarDejaACadaFilaConSusCuentas: ordenar, por donde sea, y quitar duplicados mueven
// las fórmulas con su fila. No basta el texto: lo que da cada una es lo que daba.
func TestOrdenarDejaACadaFilaConSusCuentas(t *testing.T) {
	for _, x := range leerFunciones(t).Ordenadas {
		hojas, err := json.Marshal(x.Hojas)
		if err != nil {
			t.Fatal(err)
		}
		lz := conLibro(t, `{"active":0,"sheets":`+string(hojas)+`}`)
		antes, desde, hasta := lz.Serializar(), una(t, x.Desde), una(t, x.Hasta)
		lz.Rejilla.Seleccionar(desde.C, desde.F, false)
		lz.Rejilla.Seleccionar(hasta.C, hasta.F, true)
		lz.Mandar(editor.Comando(x.Cmd), x.Valor)
		if g := escritas(lz.Libro); !reflect.DeepEqual(g, x.Sale) {
			t.Errorf("%s: queda\n %v\ny quiere\n %v", x.Nota, g, x.Sale)
		}
		for ref, n := range x.Valores {
			if k := una(t, ref); lz.Libro.Valor(k.C, k.F) != n {
				t.Errorf("%s: %s da %v, quiere %v", x.Nota, ref, lz.Libro.Valor(k.C, k.F), n)
			}
		}
		lz.Deshacer(false)
		if lz.Serializar() != antes || lz.Libro.PuedeDeshacer() {
			t.Errorf("%s: no se deshace de una vez", x.Nota)
		}
	}
}

// TestLaBrochaSePintaUnaVezYSeSuelta: cargarla no cambia el documento, pinta en lo siguiente
// que se pulse y se apaga sola; Esc la suelta sin pintar.
func TestLaBrochaSePintaUnaVezYSeSuelta(t *testing.T) {
	lz := conHoja(t, `"cells":{"A1":"<b>1</b>","C2":"hola"},"styles":{"A1":{"fill":"#FEF08A"}}`)
	r := lz.Rejilla
	antes := lz.Serializar()
	marcar(t, lz, "A1")
	lz.Mandar(editor.CopiarFormato, "")
	if r.brocha == nil || lz.Serializar() != antes {
		t.Fatal("cargar la brocha no la carga, o cambia el documento")
	}
	r.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if r.brocha != nil {
		t.Fatal("Esc no suelta la brocha")
	}
	lz.Mandar(editor.CopiarFormato, "")
	pulsarCelda(r, 2, 1, 0)
	if g := lz.Libro.HTML(2, 1); g != "<b>hola</b>" || lz.Libro.Estilo(2, 1).Relleno != "#FEF08A" {
		t.Errorf("la brocha deja %q con %+v", g, lz.Libro.Estilo(2, 1))
	}
	if r.brocha != nil {
		t.Error("la brocha sigue cargada después de pintar")
	}
	lz.Deshacer(false)
	if lz.Serializar() != antes {
		t.Error("pintar con la brocha no es un solo paso")
	}
}

// TestLaHojaProtegidaParaLasHerramientas: ninguna escribe en lo bloqueado, y la casilla de
// una celda desbloqueada sí se marca.
func TestLaHojaProtegidaParaLasHerramientas(t *testing.T) {
	lz := conHoja(t, `"cells":{"A1":"1","B1":"FALSE","B2":"FALSE"},"protect":{},"styles":{"B1":{"locked":false}},`+
		`"validations":[{"range":"B1:B2","type":"checkbox","strict":true}]`)
	antes := lz.Serializar()
	fyne.CurrentApp().Clipboard().SetContent("7")
	marcar(t, lz, "A1:A4")
	for _, x := range [][2]string{
		{string(CmdSerie), `{"type":"linear","step":1}`},
		{string(CmdEstiloCelda), "good"},
		{string(CmdCasilla), ""},
		{string(CmdBordes), `{"side":"all"}`},
		{string(CmdPegadoEspecial), `{"what":"all"}`},
		{string(CmdOrdenVarias), `{"keys":[{"col":0,"desc":true}]}`},
	} {
		lz.Mandar(editor.Comando(x[0]), x[1])
	}
	if g := lz.Serializar(); g != antes {
		t.Fatalf("algo escribe en una hoja protegida:\n %s\n %s", antes, g)
	}
	r := lz.Rejilla
	r.Seleccionar(1, 0, false)
	r.TypedRune(' ')
	r.Seleccionar(1, 1, false)
	r.TypedRune(' ')
	if a, b := lz.Libro.Crudo(1, 0), lz.Libro.Crudo(1, 1); a != "TRUE" || b != "FALSE" {
		t.Errorf("con Espacio, la desbloqueada queda %q y la bloqueada %q", a, b)
	}
}

// TestLaCasillaSeMarcaConElClicEnSuDibujo, y no al pulsar en otro punto de la celda.
func TestLaCasillaSeMarcaConElClicEnSuDibujo(t *testing.T) {
	lz := conHoja(t, `"cells":{},"validations":[{"range":"B2:B4","type":"checkbox","strict":true}]`)
	w := test.NewTempWindow(t, lz)
	w.Resize(fyne.NewSize(700, 400))
	r := lz.Rejilla
	pulsarCelda(r, 1, 1, 0) // junto a la esquina de la celda
	if g := lz.Libro.Crudo(1, 1); g != "" {
		t.Fatalf("pulsar fuera del dibujo deja %q", g)
	}
	vw := r.vista()
	ancho, alto, _ := vw.caja(1, 1)
	centro := fyne.NewPos(vw.x(1)+ancho/2, vw.y(1)+alto/2)
	for _, quiere := range []string{"TRUE", "FALSE"} {
		r.Tapped(&fyne.PointEvent{Position: centro})
		if g := lz.Libro.Crudo(1, 1); g != quiere {
			t.Fatalf("el clic en la casilla deja %q, quiere %q", g, quiere)
		}
	}
	// Varias a la vez, en un paso, y si alguna está sin marcar se marcan todas.
	lz.Libro.Escribir(1, 2, "TRUE")
	marcar(t, lz, "B2:B4")
	r.TypedRune(' ')
	if g := escritas(lz.Libro); !reflect.DeepEqual(g, map[string]string{"B2": "TRUE", "B3": "TRUE", "B4": "TRUE"}) {
		t.Errorf("Espacio con las tres elegidas deja %v", g)
	}
	lz.Deshacer(false)
	if g := escritas(lz.Libro); !reflect.DeepEqual(g, map[string]string{"B2": "FALSE", "B3": "TRUE"}) {
		t.Errorf("al deshacer queda %v", g)
	}
	lz.Rejilla.SoloLectura = true
	r.Tapped(&fyne.PointEvent{Position: centro})
	r.TypedRune(' ')
	if g := lz.Libro.Crudo(1, 1); g != "FALSE" {
		t.Error("en solo lectura la casilla se marca")
	}
}

// TestLasFormulasOcultasSiguenOcultas: ni «Mostrar fórmulas», ni «Ir a especial», ni el
// rastreo, ni buscar en todo el libro dicen nada de ellas.
func TestLasFormulasOcultasSiguenOcultas(t *testing.T) {
	lz := conLibro(t, `{"active":0,"sheets":[`+
		`{"name":"Uno","cells":{"A1":"1","B1":"=A1+1","B2":"=A1*2"},"protect":{},"styles":{"B1":{"hidden":true}}},`+
		`{"name":"Dos","cells":{"A1":"=Uno!A1+40","A2":"=Uno!A1+41"},"protect":{},"styles":{"A1":{"hidden":true}}}]}`)
	r, avisos := lz.Rejilla, avisosDe(lz)
	antes := lz.Serializar()
	lz.Mandar(CmdMostrarFormulas, "")
	if a, si := r.formulaALaVista(1, 0, ""); si {
		t.Errorf("«Mostrar fórmulas» enseña la oculta: %q", a)
	}
	if a, si := r.formulaALaVista(1, 1, ""); !si || a != "=A1*2" {
		t.Errorf("«Mostrar fórmulas» no enseña la que se ve: %q", a)
	}
	marcar(t, lz, "A1")
	lz.Mandar(CmdIrAEspecial, "formula")
	if x := lz.especial; x == nil || x.n != 1 || r.Seleccion() != (Celda{C: 1, F: 1}) {
		t.Errorf("«Ir a especial» encuentra %+v en %v", x, r.Seleccion())
	}
	marcar(t, lz, "B1")
	*avisos = nil
	lz.Mandar(CmdPrecedentes, "")
	if r.Rastreo() != nil || !slices.Equal(*avisos, []string{"warning:" + lz.t("sheet.trace.noPrecedents", nil)}) {
		t.Errorf("rastrear la oculta dice %v", *avisos)
	}
	marcar(t, lz, "A1")
	lz.Mandar(CmdDependientes, "")
	if x := r.Rastreo(); x == nil || len(x.aqui) != 1 || x.fuera != 1 {
		t.Errorf("los dependientes de A1 son %+v, y a la vista hay uno aquí y otro fuera", x)
	}
	b := &busqueda{lz: lz}
	b.PonerLibro(true)
	if n := b.Buscar("Uno!", false, false); n != 1 || b.Donde() != "Dos" {
		t.Errorf("buscar en el libro encuentra %d en %q", n, b.Donde())
	}
	lz.Libro.Activar(0)
	if lz.Serializar() != antes {
		t.Error("mirar ha cambiado el documento")
	}
}

// TestVerFormulasYLaCruzSonDeCadaPersona: quedan en su dispositivo y no en el documento; la
// cuadrícula y los encabezados, al revés.
func TestVerFormulasYLaCruzSonDeCadaPersona(t *testing.T) {
	lz := conHoja(t, `"cells":{"A1":"1"}`)
	antes := lz.Serializar()
	lz.Mandar(CmdMostrarFormulas, "")
	lz.Mandar(CmdCruz, "")
	if lz.Serializar() != antes || lz.Libro.PuedeDeshacer() {
		t.Error("lo que mira cada cual se ha guardado en el documento")
	}
	if v := leerVistaPersonal(); !v.Formulas || !v.Cruz {
		t.Errorf("su vista no se recuerda: %+v", v)
	}
	x := lz.Rejilla.vista().x(0)
	lz.Mandar(CmdCuadricula, "")
	lz.Mandar(CmdEncabezadosDeVer, "")
	if g := lz.Serializar(); !strings.Contains(g, `"hideGrid":true`) || !strings.Contains(g, `"hideHeadings":true`) {
		t.Errorf("la cuadrícula y los encabezados no se guardan: %s", g)
	}
	// Sin encabezados, la primera celda está pegada a la esquina y se pulsa ahí.
	r := lz.Rejilla
	if ahora := r.vista().x(0); ahora >= x {
		t.Errorf("sin encabezados la columna A empieza en %v, y antes en %v", ahora, x)
	}
	if zona, c := r.zonaEn(fyne.NewPos(r.vista().x(1)+3, r.vista().y(1)+3)); zona != zonaCelda || c != (Celda{C: 1, F: 1}) {
		t.Errorf("sin encabezados, pulsar B2 da %v %v", zona, c)
	}
	lz.Mandar(CmdCuadricula, "")
	if strings.Contains(lz.Serializar(), "hideGrid") {
		t.Error("volver a enseñar la cuadrícula deja la clave")
	}
}

const tresHojas = `{"active":0,"sheets":[{"name":"Uno","cells":{"A1":"enero","B2":"Enero 2"}},` +
	`{"name":"Escondida","cells":{"A1":"enero"},"hidden":true},` +
	`{"name":"Tres","cells":{"C3":"enero","A1":"=\"enero\"","A2":"=\"enero\""},"protect":{},` +
	`"styles":{"A1":{"hidden":true},"C3":{"locked":false}}}]}`

// TestOcultarHojas: la última a la vista no se oculta, moverse pasa de largo por las
// ocultas, y no se llega a ellas con «Ir a».
func TestOcultarHojas(t *testing.T) {
	lz := conLibro(t, tresHojas)
	l, avisos := lz.Libro, avisosDe(lz)
	if !slices.Equal(l.HojasVisibles(), []int{0, 2}) || l.VecinaVisible(0, 1) != 2 {
		t.Fatalf("a la vista están %v", l.HojasVisibles())
	}
	*avisos = nil
	lz.IrA("Escondida!A1")
	if l.Activa() != 0 || len(*avisos) != 1 {
		t.Errorf("«Ir a» una oculta deja la hoja %d con los avisos %v", l.Activa(), *avisos)
	}
	lz.Mandar(CmdOcultarHoja, "")
	if l.Activa() != 2 || !l.Oculta(0) {
		t.Fatalf("al ocultar la activa queda delante la %d", l.Activa())
	}
	antes := lz.Serializar()
	lz.Mandar(CmdOcultarHoja, "")
	if lz.Serializar() != antes {
		t.Error("se ha ocultado la última a la vista")
	}
	lz.Mandar(CmdMostrarHoja, "1")
	if l.Oculta(1) || l.Activa() != 1 {
		t.Errorf("mostrar la hoja no la enseña y la pone delante: activa %d", l.Activa())
	}
	lz.Deshacer(false)
	if !l.Oculta(1) || l.Oculta(l.Activa()) {
		t.Error("al deshacer queda delante una hoja oculta")
	}
	// Con el libro protegido no se toca su estructura.
	lz = conLibro(t, `{"active":0,"protect":{},"sheets":[{"name":"A","cells":{}},{"name":"B","cells":{}}]}`)
	lz.Mandar(CmdOcultarHoja, "")
	if lz.Libro.Oculta(0) {
		t.Error("el libro protegido deja ocultar una hoja")
	}
}

// TestBuscarYReemplazarEnTodoElLibro: en un paso, sin las hojas ocultas ni lo bloqueado.
func TestBuscarYReemplazarEnTodoElLibro(t *testing.T) {
	lz := conLibro(t, tresHojas)
	b := &busqueda{lz: lz}
	if n := b.Buscar("enero", false, false); n != 2 {
		t.Errorf("en la hoja hay %d, quiere 2", n)
	}
	b.PonerLibro(true)
	if n := b.Buscar("enero", false, false); n != 4 {
		t.Errorf("en el libro hay %d, quiere 4", n)
	}
	b.IrACoincidencia(3)
	if lz.Libro.Activa() != 2 || lz.Rejilla.Seleccion() != (Celda{C: 2, F: 2}) {
		t.Errorf("la cuarta lleva a la hoja %d, %v", lz.Libro.Activa(), lz.Rejilla.Seleccion())
	}
	antes := lz.Serializar()
	b.ReemplazarTodo("mayo", "enero", false, false)
	var doc struct {
		Sheets []struct {
			Cells map[string]string `json:"cells"`
		} `json:"sheets"`
	}
	if err := json.Unmarshal([]byte(lz.Serializar()), &doc); err != nil {
		t.Fatal(err)
	}
	for i, quiere := range []map[string]string{
		{"A1": "mayo", "B2": "mayo 2"}, {"A1": "enero"}, {"C3": "mayo", "A1": `="enero"`, "A2": `="enero"`},
	} {
		if !reflect.DeepEqual(doc.Sheets[i].Cells, quiere) {
			t.Errorf("la hoja %d queda %v, quiere %v", i, doc.Sheets[i].Cells, quiere)
		}
	}
	lz.Deshacer(false)
	if g := lz.Serializar(); g != antes {
		t.Errorf("reemplazar en varias hojas no es un paso:\n %s\n %s", antes, g)
	}
}

// TestElFiltroYLasCombinadas: lo que no se ve no se escribe, y sobre una combinada ni se
// pega, ni se ordena, ni se rellena: se avisa.
func TestElFiltroYLasCombinadas(t *testing.T) {
	lz := conHoja(t, `"cells":{"A1":"1","B1":"a","B2":"b","B3":"c"},"hiddenRows":[{"start":1,"end":1}]`)
	marcar(t, lz, "A1:A4")
	lz.Mandar(CmdSerie, `{"type":"linear","step":1}`)
	lz.Mandar(CmdEstiloCelda, "good")
	if g := escritas(lz.Libro); !reflect.DeepEqual(g, map[string]string{"A1": "1", "A3": "2", "A4": "3", "B1": "a", "B2": "b", "B3": "c"}) {
		t.Errorf("la serie con la fila 2 oculta deja %v", g)
	}
	if lz.Libro.Estilo(0, 1).Relleno != "" || lz.Libro.Estilo(0, 2).Relleno == "" {
		t.Error("el estilo se aplica a la fila que no se ve, o no a las que sí")
	}
	fyne.CurrentApp().Clipboard().SetContent("7\n8\n9")
	marcar(t, lz, "C1")
	avisos := avisosDe(lz)
	lz.Mandar(CmdPegadoEspecial, `{"what":"all"}`)
	if lz.Libro.Crudo(2, 0) != "7" || lz.Libro.Crudo(2, 1) != "" || lz.Libro.Crudo(2, 2) != "9" || len(*avisos) != 1 {
		t.Errorf("pegar con una fila oculta deja %v y avisa %v", escritas(lz.Libro), *avisos)
	}

	lz = conHoja(t, `"cells":{"A1":"1","A2":"3","A3":"2"},"merges":["A2:B2"]`)
	antes := lz.Serializar()
	avisos = avisosDe(lz)
	marcar(t, lz, "A1:A3")
	lz.Mandar(CmdSerie, `{"type":"linear","step":1}`)
	lz.Mandar(CmdOrdenVarias, `{"keys":[{"col":0,"desc":true}]}`)
	marcar(t, lz, "A1")
	lz.Mandar(CmdPegadoEspecial, `{"what":"all"}`)
	if lz.Serializar() != antes || len(*avisos) != 3 {
		t.Errorf("sobre una combinada: avisa %v y queda %s", *avisos, lz.Serializar())
	}
}

// TestEnSoloLecturaSeMira: los comandos que no cambian nada siguen vivos, y los demás no.
func TestEnSoloLecturaSeMira(t *testing.T) {
	lz := conHoja(t, `"cells":{"A1":"1","B1":"=A1"}`)
	antes := lz.Serializar()
	lz.Rejilla.SoloLectura = true
	lz.Mandar(CmdCruz, "")
	lz.Mandar(CmdDependientes, "")
	if !lz.Rejilla.personal.Cruz || lz.Rejilla.Rastreo() == nil {
		t.Error("en solo lectura no se puede mirar")
	}
	lz.Mandar(CmdIrAEspecial, "formula")
	if lz.Rejilla.Seleccion() != (Celda{C: 1, F: 0}) {
		t.Error("en solo lectura no se va a las fórmulas")
	}
	for _, cmd := range []editor.Comando{CmdCuadricula, CmdEncabezadosDeVer, CmdCasilla, editor.CopiarFormato} {
		lz.Mandar(cmd, "")
	}
	lz.Mandar(CmdEstiloCelda, "bad")
	if lz.Serializar() != antes || lz.Rejilla.brocha != nil {
		t.Error("en solo lectura algo cambia el documento")
	}
	// El rastreo se va en cuanto la hoja cambia: las flechas ya no dirían la verdad.
	lz.Rejilla.SoloLectura = false
	marcar(t, lz, "A1")
	lz.Mandar(CmdDependientes, "")
	lz.Libro.Escribir(1, 0, "2")
	if lz.Rejilla.Rastreo() != nil {
		t.Error("el rastreo sigue pintado después de cambiar la hoja")
	}
}

// TestLaListaDeUnRangoSigueASusFilas: al insertar o quitar filas donde están los valores,
// también en otra hoja, la validación apunta a donde han ido.
func TestLaListaDeUnRangoSigueASusFilas(t *testing.T) {
	lz := conLibro(t, `{"active":1,"sheets":[{"name":"H","cells":{},`+
		`"validations":[{"range":"A1:A9","values":["x","y"],"formula":"=Listas!$A$2:$A$3","strict":true}]},`+
		`{"name":"Listas","cells":{"A2":"x","A3":"y"}}]}`)
	marcar(t, lz, "A1")
	lz.Mandar(CmdInsFila, "above")
	lz.Libro.Activar(0)
	v := lz.Libro.Validaciones()[0]
	if v.Formula != "=Listas!$A$3:$A$4" {
		t.Errorf("tras insertar una fila en la otra hoja la lista sale de %q", v.Formula)
	}
	if g := lz.Libro.validacionEn(0, 0).Valores; !slices.Equal(g, []string{"x", "y"}) {
		t.Errorf("y ofrece %v", g)
	}
	// Los valores se leen del rango en cada momento, no de la copia guardada.
	lz.Libro.Activar(1)
	lz.Libro.Escribir(0, 2, "z")
	lz.Libro.Activar(0)
	if g := lz.Libro.validacionEn(0, 0).Valores; !slices.Equal(g, []string{"z", "y"}) {
		t.Errorf("al cambiar un valor del rango la lista ofrece %v", g)
	}
	_, x := lz.Libro.rechaza(0, 0, "x")
	if _, z := lz.Libro.rechaza(0, 0, "z"); !x || z {
		t.Error("lo que vale no sale del rango")
	}
}

// TestUnaColumnaEnteraNoRecorreUnMillon: elegida con «Ir a» llega a la última fila de la
// hoja, y ninguna herramienta puede escribir ni mirar todas.
func TestUnaColumnaEnteraNoRecorreUnMillon(t *testing.T) {
	lz := conHoja(t, `"cells":{"A1":"1","B1":"2"},"validations":[{"range":"C1:C1048576","type":"checkbox","strict":true}]`)
	ini := time.Now()
	for _, x := range [][2]string{
		{"B:B", string(CmdEstiloCelda) + "|good"},
		{"B:B", string(CmdBordes) + `|{"side":"all"}`},
		{"1:1", string(CmdEstiloCelda) + "|bad"},
		{"A:A", string(CmdSerie) + `|{"type":"linear","step":1}`},
		{"A:A", string(CmdIrAEspecial) + "|blank"},
		{"A:A", string(editor.CopiarFormato) + "|"},
	} {
		lz.IrA(x[0])
		cmd, valor, _ := strings.Cut(x[1], "|")
		lz.Mandar(editor.Comando(cmd), valor)
	}
	lz.IrA("C:C")
	lz.Rejilla.TypedRune(' ')
	if h := lz.Libro.h(); len(h.celdas)+len(h.estilos) > 2000 {
		t.Errorf("quedan %d celdas y %d estilos", len(h.celdas), len(h.estilos))
	}
	// Holgado: recorriendo el millón, cada una de estas tarda más que todas juntas.
	if d := time.Since(ini); d > 3*time.Second {
		t.Errorf("ha tardado %v", d)
	}
}

// TestLasEstadisticasCuentanLoQueDerrama: los valores de una fórmula de matriz son de la
// columna, aunque solo la primera celda tenga algo escrito.
func TestLasEstadisticasCuentanLoQueDerrama(t *testing.T) {
	lz := conHoja(t, `"cells":{"A1":"=SEQUENCE(5)"}`)
	w := test.NewTempWindow(t, lz)
	w.Resize(fyne.NewSize(900, 700))
	marcar(t, lz, "A1")
	lz.Mandar(CmdEstadisticas, "")
	var textos []string
	for _, o := range w.Canvas().Overlays().List() {
		for _, x := range todos(o) {
			if l, ok := x.(interface{ AccessibilityLabel() string }); ok {
				textos = append(textos, l.AccessibilityLabel())
			}
		}
	}
	if cuadro := strings.Join(textos, " "); !strings.Contains(cuadro, " Celdas 5 ") || !strings.Contains(cuadro, " Suma 15 ") {
		t.Errorf("las cinco de SEQUENCE no se cuentan: %s", cuadro)
	}
}

// TestElFormularioDeLaListaDeUnRango: un origen que no lleva a ningún rango no se aplica; el
// bueno se guarda en absoluto, con su hoja y con lo que hay ahora en él.
func TestElFormularioDeLaListaDeUnRango(t *testing.T) {
	lz := conLibro(t, `{"active":0,"sheets":[{"name":"H","cells":{}},{"name":"Mis listas","cells":{"A1":"x","A2":"y","A4":"x"}}]}`)
	f := &formValidacion{tipo: "list", origen: "Nada!A1:A3", estricta: true, titulo: " Estado ", aviso: "Elige uno"}
	if _, ok := lz.cargaValidacion(f, "B1:B4"); ok {
		t.Error("se deja aplicar un origen que no existe")
	}
	f.origen = "'Mis listas'!a1:a9"
	carga, ok := lz.cargaValidacion(f, "B1:B4")
	if !ok {
		t.Fatal("no se deja aplicar un origen que vale")
	}
	b, err := json.Marshal(carga)
	if err != nil {
		t.Fatal(err)
	}
	lz.Mandar(CmdValAnadir, string(b))
	quiere := Validacion{Rango: "B1:B4", Valores: []string{"x", "y"}, Formula: "='Mis listas'!$A$1:$A$9", Estrict: true, TituloAviso: "Estado", Aviso: "Elige uno"}
	if v := lz.Libro.Validaciones(); len(v) != 1 || !reflect.DeepEqual(v[0], quiere) {
		t.Errorf("se guarda %+v, quiere %+v", v, quiere)
	}
}

// TestLaListaQueDependeDeOtra: `=INDIRECTO($A1)` da a cada celda la suya, y se guarda como la
// entiende todo el mundo.
func TestLaListaQueDependeDeOtra(t *testing.T) {
	lz := conLibro(t, `{"active":0,"names":[{"name":"Fruta","ref":"=H!$D$1:$D$2"},{"name":"Verdura","ref":"=H!$E$1:$E$3"}],"sheets":[{"name":"H",`+
		`"cells":{"A1":"Fruta","A2":"Verdura","A3":"Nada","D1":"pera","D2":"uva","E1":"col","E3":"col"}}]}`)
	f := &formValidacion{tipo: "list", origen: "=INDIRECTO($A1)", estricta: true}
	carga, ok := lz.cargaValidacion(f, "B1:B3")
	if !ok || carga["formula"] != "=INDIRECT($A1)" || lz.origenMal("=INDIRECTO($A1)") {
		t.Fatalf("%v %v", carga, ok)
	}
	b, _ := json.Marshal(carga)
	lz.Mandar(CmdValAnadir, string(b))
	for i, quiere := range [][]string{{"pera", "uva"}, {"col"}, nil} {
		if v := lz.Libro.validacionEn(1, i); v == nil || !slices.Equal(v.Valores, quiere) {
			t.Errorf("B%d: %+v, quiere %q", i+1, v, quiere)
		}
	}
	for _, x := range []struct {
		f     int
		texto string
		no    bool
	}{{0, "uva", false}, {0, "col", true}, {1, "col", false}, {2, "lo que sea", false}} {
		if _, no := lz.Libro.rechaza(1, x.f, x.texto); no != x.no {
			t.Errorf("B%d «%s»: %v", x.f+1, x.texto, no)
		}
	}
	if s := etiquetaValidacion(&editor.Contexto{}, lz.Libro.Validaciones()[0]); s != "INDIRECTO($A1)" {
		t.Error(s)
	}
}
