// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package consulta

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Los casos son los de `test/querytransform.test.ts` de la web, en su orden: si uno cambia
// allí, tiene que cambiar aquí, o las dos apps darían valores distintos del mismo libro.

// tabla monta una con «nombre:tipo» por columna.
func tabla(cols string, filas ...[]any) Tabla {
	t := Tabla{Filas: filas}
	for _, c := range strings.Fields(cols) {
		n, tipo, _ := strings.Cut(c, ":")
		t.Columnas = append(t.Columnas, Columna{Nombre: n, Tipo: tipo})
	}
	for _, f := range filas {
		for i, v := range f {
			if n, ok := v.(int); ok {
				f[i] = float64(n)
			}
		}
	}
	return t
}

func f(v ...any) []any { return v }

func base() Tabla {
	return tabla("id:number nombre:text precio:number ciudad:text",
		f(1, "Ada", 100, "Madrid"), f(2, "Bob", 200, "Madrid"), f(3, "Cid", 150, "Sevilla"), f(4, "Dan", 200, "Sevilla"))
}

func ancha() Tabla {
	return tabla("region:text ene:number feb:number mar:number", f("Norte", 1, 2, 3), f("Sur", 4, 5, 6))
}

func larga() Tabla {
	return tabla("producto:text mes:text ventas:number", f("A", "ene", 10), f("A", "feb", 20), f("B", "ene", 5), f("A", "ene", 3))
}

func izquierda() Tabla {
	return tabla("id:number nombre:text", f(1, "Ada"), f(2, "Bob"), f(3, "Cid"))
}

func derecha() Tabla {
	return tabla("uid:number ciudad:text", f(1, "Madrid"), f(2, "Sevilla"), f(2, "Bilbao"), f(4, "Vigo"))
}

// paso lee un paso escrito como lo guarda la web, que tiene que pasar el saneado.
func paso(t *testing.T, crudo string) Paso {
	t.Helper()
	p := SanearPasos(json.RawMessage("[" + crudo + "]"))
	if len(p) != 1 {
		t.Fatalf("paso no válido: %s", crudo)
	}
	return p[0]
}

// ver es la tabla en una línea: las columnas con su tipo y las filas, con los textos entre
// comillas para no confundir «5» con 5.
func ver(t Tabla) string {
	var b strings.Builder
	for i, c := range t.Columnas {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(c.Nombre + ":" + c.Tipo)
	}
	for _, f := range t.Filas {
		b.WriteString(" |")
		for _, v := range f {
			if s, ok := v.(string); ok {
				fmt.Fprintf(&b, " %q", s)
			} else {
				fmt.Fprintf(&b, " %v", v)
			}
		}
	}
	return b.String()
}

func TestPasosUnoAUno(t *testing.T) {
	conOtra := func(o Tabla) Motor {
		return Motor{Otra: func(n string) (Tabla, bool, error) { return o, n == "otra", nil }}
	}
	unir := func(clase, extra string) string {
		return `{"kind":"merge","from":"otra","join":"` + clase + `","on":[{"left":"id","right":"uid"}],` + extra + `}`
	}
	fechas := tabla("f:text", f("2024-01-10"), f("2024-01-09"), f("2024-03-02"))
	fechada := Motor{}.Transformar(fechas, []Paso{paso(t, `{"kind":"changeType","column":"f","type":"date"}`)})
	repetidas := tabla("a:text b:number", f("x", 1), f("x", 1), f("x", 2), f("y", 2))
	casos := []struct {
		nombre string
		m      Motor
		t      Tabla
		paso   string
		quiero string
	}{
		{"igual a un texto", Motor{}, base(), `{"kind":"filter","column":"ciudad","op":"eq","value":"Madrid"}`, `id:number nombre:text precio:number ciudad:text | 1 "Ada" 100 "Madrid" | 2 "Bob" 200 "Madrid"`},
		{"distinto de un texto", Motor{}, base(), `{"kind":"filter","column":"ciudad","op":"neq","value":"Madrid"}`, `id:number nombre:text precio:number ciudad:text | 3 "Cid" 150 "Sevilla" | 4 "Dan" 200 "Sevilla"`},
		{"«200» escrito es 200", Motor{}, base(), `{"kind":"filter","column":"precio","op":"eq","value":"200"}`, `id:number nombre:text precio:number ciudad:text | 2 "Bob" 200 "Madrid" | 4 "Dan" 200 "Sevilla"`},
		{"contiene sin mirar mayúsculas", Motor{}, base(), `{"kind":"filter","column":"ciudad","op":"contains","value":"MAD"}`, `id:number nombre:text precio:number ciudad:text | 1 "Ada" 100 "Madrid" | 2 "Bob" 200 "Madrid"`},
		{"mayor", Motor{}, base(), `{"kind":"filter","column":"precio","op":"gt","value":"150"}`, `id:number nombre:text precio:number ciudad:text | 2 "Bob" 200 "Madrid" | 4 "Dan" 200 "Sevilla"`},
		{"menor", Motor{}, base(), `{"kind":"filter","column":"precio","op":"lt","value":"150"}`, `id:number nombre:text precio:number ciudad:text | 1 "Ada" 100 "Madrid"`},
		{"entre", Motor{}, base(), `{"kind":"filter","column":"precio","op":"between","value":"100","value2":"150"}`, `id:number nombre:text precio:number ciudad:text | 1 "Ada" 100 "Madrid" | 3 "Cid" 150 "Sevilla"`},
		{"vacío", Motor{}, tabla("x:text", f("a"), f(""), f(nil), f("b")), `{"kind":"filter","column":"x","op":"empty"}`, `x:text | "" | <nil>`},
		{"no vacío", Motor{}, tabla("x:text", f("a"), f(""), f(nil), f("b")), `{"kind":"filter","column":"x","op":"nonempty"}`, `x:text | "a" | "b"`},
		{"elegir, en el orden dado", Motor{}, base(), `{"kind":"select","columns":["precio","nombre"]}`, `precio:number nombre:text | 100 "Ada" | 200 "Bob" | 150 "Cid" | 200 "Dan"`},
		{"quitar columnas", Motor{}, base(), `{"kind":"removeColumns","columns":["id","ciudad"]}`, `nombre:text precio:number | "Ada" 100 | "Bob" 200 | "Cid" 150 | "Dan" 200`},
		{"renombrar", Motor{}, izquierda(), `{"kind":"rename","column":"id","to":"ID"}`, `ID:number nombre:text | 1 "Ada" | 2 "Bob" | 3 "Cid"`},
		{"reordenar deja el resto detrás", Motor{}, izquierda(), `{"kind":"reorder","columns":["nombre"]}`, `nombre:text id:number | "Ada" 1 | "Bob" 2 | "Cid" 3`},
		{"a número, con coma y punto", Motor{}, tabla("x:text", f("1.234,5"), f("abc"), f(10)), `{"kind":"changeType","column":"x","type":"number"}`, `x:number | 1234.5 | <nil> | 10`},
		{"a sí o no", Motor{}, tabla("x:text", f("sí"), f("No"), f("1"), f("quizá")), `{"kind":"changeType","column":"x","type":"boolean"}`, `x:boolean | true | false | true | <nil>`},
		{"a fecha", Motor{}, tabla("f:text", f("2024-01-15"), f("no-fecha")), `{"kind":"changeType","column":"f","type":"date"}`, `f:date | "15/1/2024" | <nil>`},
		{"a texto", Motor{}, tabla("x:number", f(100), f(true)), `{"kind":"changeType","column":"x","type":"text"}`, `x:text | "100" | "VERDADERO"`},
		{"las fechas se ordenan por el calendario", Motor{}, fechada, `{"kind":"sort","by":[{"column":"f","dir":"asc"}]}`, `f:date | "9/1/2024" | "10/1/2024" | "2/3/2024"`},
		{"y se filtran por él", Motor{}, fechada, `{"kind":"filter","column":"f","op":"between","value":"1/1/2024","value2":"20/1/2024"}`, `f:date | "10/1/2024" | "9/1/2024"`},
		{"ordenar es estable", Motor{}, base(), `{"kind":"sort","by":[{"column":"precio","dir":"desc"}]}`, `id:number nombre:text precio:number ciudad:text | 2 "Bob" 200 "Madrid" | 4 "Dan" 200 "Sevilla" | 3 "Cid" 150 "Sevilla" | 1 "Ada" 100 "Madrid"`},
		{"ordenar por dos niveles", Motor{}, base(), `{"kind":"sort","by":[{"column":"ciudad","dir":"asc"},{"column":"precio","dir":"desc"}]}`, `id:number nombre:text precio:number ciudad:text | 2 "Bob" 200 "Madrid" | 1 "Ada" 100 "Madrid" | 4 "Dan" 200 "Sevilla" | 3 "Cid" 150 "Sevilla"`},
		{"los números van antes que el texto", Motor{}, tabla("x:text", f("b"), f("10"), f("á"), f("9"), f("Z")), `{"kind":"sort","by":[{"column":"x","dir":"asc"}]}`, `x:text | "9" | "10" | "á" | "b" | "Z"`},
		{
			"agrupar con todas las cuentas",
			Motor{},
			base(), `{"kind":"groupBy","columns":["ciudad"],"aggs":[{"column":"precio","fn":"sum","as":"total"},{"column":"precio","fn":"count","as":"n"},{"column":"precio","fn":"avg","as":"media"},{"column":"precio","fn":"min","as":"mín"},{"column":"precio","fn":"max","as":"máx"}]}`,
			`ciudad:text total:number n:number media:number mín:number máx:number | "Madrid" 300 2 150 100 200 | "Sevilla" 350 2 175 150 200`,
		},
		{"contar filas sin decir columna", Motor{}, base(), `{"kind":"groupBy","columns":["ciudad"],"aggs":[{"column":"","fn":"count","as":"n"}]}`, `ciudad:text n:number | "Madrid" 2 | "Sevilla" 2`},
		{"el primero de cada grupo", Motor{}, base(), `{"kind":"groupBy","columns":["ciudad"],"aggs":[{"column":"nombre","fn":"first","as":"primero"}]}`, `ciudad:text primero:text | "Madrid" "Ada" | "Sevilla" "Cid"`},
		{"las claves con espacios no se confunden", Motor{}, tabla("a:text b:text v:number", f("x", "y z", 1), f("x y", "z", 10), f("x", "y z", 100)), `{"kind":"groupBy","columns":["a","b"],"aggs":[{"column":"v","fn":"sum","as":"s"}]}`, `a:text b:text s:number | "x" "y z" 101 | "x y" "z" 10`},
		{"columna constante", Motor{}, izquierda(), `{"kind":"addColumn","name":"k","expr":"42"}`, `id:number nombre:text k:number | 1 "Ada" 42 | 2 "Bob" 42 | 3 "Cid" 42`},
		{"columna de texto fijo", Motor{}, izquierda(), `{"kind":"addColumn","name":"k","expr":"activo"}`, `id:number nombre:text k:text | 1 "Ada" "activo" | 2 "Bob" "activo" | 3 "Cid" "activo"`},
		{"columna con otras dentro", Motor{}, izquierda(), `{"kind":"addColumn","name":"k","expr":"{nombre} n.º {id}"}`, `id:number nombre:text k:text | 1 "Ada" "Ada n.º 1" | 2 "Bob" "Bob n.º 2" | 3 "Cid" "Cid n.º 3"`},
		{"cuenta con la coma decimal", Motor{}, tabla("precio:number", f(100), f(200), f(150)), `{"kind":"addColumn","name":"iva","expr":"{precio} * 1,21"}`, `precio:number iva:number | 100 121 | 200 242 | 150 181.5`},
		{"cuenta con paréntesis", Motor{}, tabla("precio:number", f(100), f(200), f(150)), `{"kind":"addColumn","name":"y","expr":"({precio} + 100) / 2"}`, `precio:number y:number | 100 100 | 200 150 | 150 125`},
		{"cuenta que empieza en negativo", Motor{}, tabla("id:number precio:number", f(1, 100), f(2, 200)), `{"kind":"addColumn","name":"y","expr":"-{precio} + {id}"}`, `id:number precio:number y:number | 1 100 -99 | 2 200 -198`},
		{"lo que no es un número deja la celda vacía", Motor{}, tabla("x:text", f("5"), f("ab")), `{"kind":"addColumn","name":"y","expr":"{x} * 2"}`, `x:text y:number | "5" 10 | "ab" <nil>`},
		{"dividir entre cero también", Motor{}, tabla("x:number", f(0), f(2)), `{"kind":"addColumn","name":"y","expr":"10 / {x}"}`, `x:number y:number | 0 <nil> | 2 5`},
		{"reemplazar", Motor{}, derecha(), `{"kind":"replace","column":"ciudad","find":"l","replace":"L"}`, `uid:number ciudad:text | 1 "Madrid" | 2 "SeviLLa" | 2 "BiLbao" | 4 "Vigo"`},
		{"reemplazar nada no cambia ni el tipo", Motor{}, derecha(), `{"kind":"replace","column":"uid","find":"","replace":"L"}`, `uid:number ciudad:text | 1 "Madrid" | 2 "Sevilla" | 2 "Bilbao" | 4 "Vigo"`},
		{"filas repetidas enteras", Motor{}, repetidas, `{"kind":"dedupe"}`, `a:text b:number | "x" 1 | "x" 2 | "y" 2`},
		{"repetidas por una columna", Motor{}, repetidas, `{"kind":"dedupe","columns":["a"]}`, `a:text b:number | "x" 1 | "y" 2`},
		{"repetidas con espacios no se confunden", Motor{}, tabla("a:text b:text", f("x", "y z"), f("x y", "z")), `{"kind":"dedupe"}`, `a:text b:text | "x" "y z" | "x y" "z"`},
		{"las primeras", Motor{}, izquierda(), `{"kind":"keepRows","end":"first","count":2}`, `id:number nombre:text | 1 "Ada" | 2 "Bob"`},
		{"las últimas", Motor{}, izquierda(), `{"kind":"keepRows","end":"last","count":2}`, `id:number nombre:text | 2 "Bob" | 3 "Cid"`},
		{"quitar las primeras", Motor{}, izquierda(), `{"kind":"removeRows","end":"first","count":1}`, `id:number nombre:text | 2 "Bob" | 3 "Cid"`},
		{"quitar las últimas", Motor{}, izquierda(), `{"kind":"removeRows","end":"last","count":1}`, `id:number nombre:text | 1 "Ada" | 2 "Bob"`},
		{"más de las que hay", Motor{}, izquierda(), `{"kind":"keepRows","end":"first","count":99}`, `id:number nombre:text | 1 "Ada" | 2 "Bob" | 3 "Cid"`},
		{"quitar más de las que hay", Motor{}, izquierda(), `{"kind":"removeRows","end":"first","count":99}`, `id:number nombre:text`},
		{"despivotar", Motor{}, ancha(), `{"kind":"unpivot","columns":["ene","feb","mar"],"attribute":"mes","value":"ventas"}`, `region:text mes:text ventas:number | "Norte" "ene" 1 | "Norte" "feb" 2 | "Norte" "mar" 3 | "Sur" "ene" 4 | "Sur" "feb" 5 | "Sur" "mar" 6`},
		{"despivotar tipos distintos", Motor{}, tabla("k:text n:number t:text", f("r", 5, "hola")), `{"kind":"unpivot","columns":["n","t"],"attribute":"attr","value":"val"}`, `k:text attr:text val:text | "r" "n" 5 | "r" "t" "hola"`},
		{"pivotar sumando", Motor{}, larga(), `{"kind":"pivot","key":"mes","value":"ventas","fn":"sum"}`, `producto:text ene:number feb:number | "A" 13 20 | "B" 5 <nil>`},
		{"pivotar con el primero", Motor{}, larga(), `{"kind":"pivot","key":"mes","value":"ventas","fn":"first"}`, `producto:text ene:number feb:number | "A" 10 20 | "B" 5 <nil>`},
		{"pivotar contando", Motor{}, larga(), `{"kind":"pivot","key":"mes","value":"ventas","fn":"count"}`, `producto:text ene:number feb:number | "A" 2 1 | "B" 1 <nil>`},
		{"anexar por el nombre", conOtra(tabla("b:text c:number", f("y", 9))), tabla("a:number b:text", f(1, "x")), `{"kind":"append","from":"otra"}`, `a:number b:text c:number | 1 "x" <nil> | <nil> "y" 9`},
		{"combinar solo coincidencias", conOtra(derecha()), izquierda(), unir("inner", `"bring":["ciudad"]`), `id:number nombre:text ciudad:text | 1 "Ada" "Madrid" | 2 "Bob" "Sevilla" | 2 "Bob" "Bilbao"`},
		{"combinar por la izquierda", conOtra(derecha()), izquierda(), unir("left", `"bring":["ciudad"]`), `id:number nombre:text ciudad:text | 1 "Ada" "Madrid" | 2 "Bob" "Sevilla" | 2 "Bob" "Bilbao" | 3 "Cid" <nil>`},
		{"combinar por la derecha", conOtra(derecha()), izquierda(), unir("right", `"bring":["ciudad"]`), `id:number nombre:text ciudad:text | 1 "Ada" "Madrid" | 2 "Bob" "Sevilla" | 2 "Bob" "Bilbao" | <nil> <nil> "Vigo"`},
		{"combinar todo", conOtra(derecha()), izquierda(), unir("full", `"bring":["ciudad"]`), `id:number nombre:text ciudad:text | 1 "Ada" "Madrid" | 2 "Bob" "Sevilla" | 2 "Bob" "Bilbao" | 3 "Cid" <nil> | <nil> <nil> "Vigo"`},
		{"las que no tienen pareja", conOtra(derecha()), izquierda(), unir("antiLeft", `"bring":["ciudad"]`), `id:number nombre:text | 3 "Cid"`},
		{"sin decir qué traer, todo menos la clave", conOtra(derecha()), izquierda(), unir("inner", `"bring":[]`), `id:number nombre:text ciudad:text | 1 "Ada" "Madrid" | 2 "Bob" "Sevilla" | 2 "Bob" "Bilbao"`},
		{"el nombre que choca, con prefijo", conOtra(tabla("uid:number nombre:text", f(1, "Madrid"))), izquierda(), unir("inner", `"bring":["nombre"],"prefix":"der."`), `id:number nombre:text der.nombre:text | 1 "Ada" "Madrid"`},
		{"y sin él, numerado", conOtra(tabla("uid:number nombre:text", f(1, "Madrid"))), izquierda(), unir("inner", `"bring":["nombre"]`), `id:number nombre:text nombre (2):text | 1 "Ada" "Madrid"`},
		{"la clave casa un número con su texto", conOtra(tabla("uid:text ciudad:text", f("2", "Sevilla"))), izquierda(), unir("inner", `"bring":["ciudad"]`), `id:number nombre:text ciudad:text | 2 "Bob" "Sevilla"`},
	}
	for _, c := range casos {
		antes := ver(c.t)
		got, err := c.m.Aplicar(c.t, paso(t, c.paso))
		if err != nil {
			t.Errorf("%s: %v", c.nombre, err)
			continue
		}
		if s := ver(got); s != c.quiero {
			t.Errorf("%s:\n sale   %s\n quiero %s", c.nombre, s, c.quiero)
		}
		if ver(c.t) != antes {
			t.Errorf("%s: ha cambiado la tabla de entrada", c.nombre)
		}
	}
}

func TestErroresDePaso(t *testing.T) {
	conDerecha := Motor{Otra: func(n string) (Tabla, bool, error) { return derecha(), n == "otra", nil }}
	malos := []struct {
		m      Motor
		t      Tabla
		p      Paso
		quiero string
	}{
		{Motor{}, base(), Paso{Clase: PasoFiltrar, Columna: "zzz", Op: "eq"}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoElegir, Columnas: []string{"zzz"}}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoQuitar, Columnas: []string{"zzz"}}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoRenombrar, Columna: "zzz", Nombre: "q"}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoReordenar, Columnas: []string{"zzz"}}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoTipo, Columna: "zzz", Tipo: "number"}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoOrdenar, Por: []Orden{{Columna: "zzz", Dir: "asc"}}}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoAgrupar, Columnas: []string{"zzz"}}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoReemplazar, Columna: "zzz", Buscar: "a"}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoDuplicados, Columnas: []string{"zzz"}}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoRenombrar, Columna: "id", Nombre: "  "}, "El nuevo nombre de columna está vacío."},
		{Motor{}, base(), Paso{Clase: PasoAnadir, Expresion: "1"}, "El nombre de la columna nueva está vacío."},
		{Motor{}, base(), Paso{Clase: PasoAnadir, Nombre: "k", Expresion: "{zzz} + 1"}, "La columna «zzz» no existe."},
		{Motor{}, base(), Paso{Clase: PasoAnadir, Nombre: "k", Expresion: "{precio} +"}, "La expresión está incompleta."},
		{Motor{}, base(), Paso{Clase: PasoAnadir, Nombre: "k", Expresion: "({precio} + 1"}, "Falta un «)» en la expresión."},
		{Motor{}, base(), Paso{Clase: PasoAnadir, Nombre: "k", Expresion: "1 + 2 3"}, "La expresión tiene tokens sobrantes."},
		{Motor{}, base(), Paso{Clase: PasoAnadir, Nombre: "k", Expresion: "2 * )"}, "La expresión no es válida."},
		{Motor{}, base(), Paso{Clase: PasoAnadir, Nombre: "k", Expresion: "1 + ,"}, "La expresión tiene un número no válido."},
		{Motor{}, ancha(), Paso{Clase: PasoDespivotar, Atributo: "a", Valores: "b"}, "Elige al menos una columna para despivotar."},
		{Motor{}, ancha(), Paso{Clase: PasoDespivotar, Columnas: []string{"ene"}, Atributo: "  ", Valores: "b"}, "Los nombres de las columnas atributo y valor no pueden estar vacíos."},
		{Motor{}, larga(), Paso{Clase: PasoPivotar, Clave: "mes", Valores: "mes", Funcion: "sum"}, "La columna clave y la de valor deben ser distintas."},
		{conDerecha, izquierda(), Paso{Clase: PasoCombinar, De: "otra", Union: "inner", Pares: []Par{{Izquierda: "id", Derecha: "zzz"}}}, "La columna «zzz» no existe en la otra tabla."},
		{conDerecha, izquierda(), Paso{Clase: PasoCombinar, De: "otra", Union: "inner"}, "La combinación necesita al menos un par de columnas clave."},
		{conDerecha, izquierda(), Paso{Clase: PasoAnexar, De: "zzz"}, "La tabla «zzz» no existe o no está materializada."},
		{Motor{}, izquierda(), Paso{Clase: PasoAnexar, De: "otra"}, "No se puede resolver la tabla «otra» (falta el resolutor)."},
		{Motor{}, izquierda(), Paso{Clase: PasoAnexar, De: " "}, "No se ha indicado la otra tabla."},
	}
	for _, c := range malos {
		if _, err := c.m.Aplicar(c.t, c.p); err == nil || err.Error() != c.quiero {
			t.Errorf("%+v: %v; quiero %q", c.p, err, c.quiero)
		}
	}
}

// Los pasos van en orden, se paran en el que falla diciendo cuál es, y con uno roto la
// tabla entra en la hoja como la mandó el origen.
func TestCorrerYTransformar(t *testing.T) {
	got, fallo := Motor{}.Correr(base(), SanearPasos(json.RawMessage(`[
		{"kind":"filter","column":"ciudad","op":"eq","value":"Madrid"},
		{"kind":"groupBy","columns":["ciudad"],"aggs":[{"column":"precio","fn":"sum","as":"total"}]}]`)))
	if s := ver(got); fallo != nil || s != `ciudad:text total:number | "Madrid" 300` {
		t.Errorf("en orden: %s, %v", s, fallo)
	}
	rotos := SanearPasos(json.RawMessage(`[{"kind":"keepRows","end":"first","count":2},
		{"kind":"filter","column":"zzz","op":"eq","value":"x"},{"kind":"removeColumns","columns":["id"]}]`))
	got, fallo = Motor{}.Correr(base(), rotos)
	if fallo == nil || fallo.Paso != 1 || !strings.Contains(fallo.Err.Error(), "zzz") || len(got.Filas) != 2 || len(got.Columnas) != 4 {
		t.Errorf("con el paso 2 roto: %s, %+v", ver(got), fallo)
	}
	if s := ver(Motor{}.Transformar(base(), rotos)); s != ver(base()) {
		t.Errorf("con un paso roto entra la tabla cruda, y sale %s", s)
	}
	if s := ver(Motor{}.Transformar(base(), nil)); s != ver(base()) {
		t.Errorf("sin pasos: %s", s)
	}
}

func TestDespivotarYPivotarVuelve(t *testing.T) {
	got := Motor{}.Transformar(ancha(), SanearPasos(json.RawMessage(`[
		{"kind":"unpivot","columns":["ene","feb","mar"],"attribute":"mes","value":"ventas"},
		{"kind":"pivot","key":"mes","value":"ventas","fn":"first"}]`)))
	if ver(got) != ver(ancha()) {
		t.Errorf("no vuelve: %s", ver(got))
	}
}

// Un resolutor que vuelve a correr los pasos de la otra tabla y detecta la vuelta: su error
// es el del paso, y termina.
func TestResolutorConCiclo(t *testing.T) {
	pasos := map[string][]Paso{"A": {{Clase: PasoAnexar, De: "B"}}, "B": {{Clase: PasoAnexar, De: "A"}}}
	visitando := map[string]bool{}
	var m Motor
	m.Otra = func(n string) (Tabla, bool, error) {
		if visitando[n] {
			return Tabla{}, false, errorPaso("Ciclo de tablas detectado en «%s».", n)
		}
		visitando[n] = true
		defer delete(visitando, n)
		out, fallo := m.Correr(tabla("v:number", f(1)), pasos[n])
		if fallo != nil {
			return Tabla{}, false, fallo.Err
		}
		return out, true, nil
	}
	if _, fallo := m.Correr(tabla("v:number", f(1)), pasos["A"]); fallo == nil || !strings.Contains(fallo.Err.Error(), "Ciclo") {
		t.Errorf("sin error de ciclo: %+v", fallo)
	}
}

func TestLaFechaVaEnLaRegionDeQuienMira(t *testing.T) {
	p := Paso{Clase: PasoTipo, Columna: "f", Tipo: "date"}
	got, err := Motor{Region: formula.RegionDe("de")}.Aplicar(tabla("f:text", f("2024-01-15")), p)
	if err != nil || got.Filas[0][0] == "15/1/2024" {
		t.Errorf("en alemán sale %v (%v)", got.Filas, err)
	}
}

// ---- el saneado de los pasos ----

func clases(ps []Paso) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Clase)
	}
	return out
}

func TestSanearPasos(t *testing.T) {
	ps := SanearPasos(json.RawMessage(`[{"kind":"filter","column":"a","op":"eq","value":"x"},
		{"kind":"filter","column":"a","op":"noexiste"},{"kind":"select","columns":[]},
		{"kind":"select","columns":["a","b",3]},{"kind":"desconocido"},{"kind":"keepRows","end":"last","count":5},
		{"kind":"keepRows","end":"first","count":"x"},"no-objeto"]`))
	if got := clases(ps); !slices.Equal(got, []string{"filter", "select", "keepRows"}) {
		t.Errorf("se quedan %v", got)
	}
	if !slices.Equal(ps[1].Columnas, []string{"a", "b"}) {
		t.Errorf("de las columnas se quedan %v", ps[1].Columnas)
	}
	ps = SanearPasos(json.RawMessage(`[{"kind":"unpivot","columns":["a","b"],"attribute":"k","value":"v"},
		{"kind":"unpivot","columns":[],"attribute":"k","value":"v"},{"kind":"pivot","key":"m","value":"x","fn":"sum"},
		{"kind":"pivot","key":"m","value":"x","fn":"zzz"},{"kind":"append","from":"Otra"},{"kind":"append","from":""},
		{"kind":"merge","from":"Otra","join":"left","on":[{"left":"a","right":"b"}],"bring":["c"]},
		{"kind":"merge","from":"Otra","join":"zzz","on":[{"left":"a","right":"b"}],"bring":[]},
		{"kind":"merge","from":"Otra","join":"left","on":[],"bring":[]}]`))
	if got := clases(ps); !slices.Equal(got, []string{"unpivot", "pivot", "append", "merge"}) {
		t.Errorf("de los de combinar se quedan %v", got)
	}
	for _, no := range []string{`null`, `{"kind":"filter"}`, ``} {
		if got := SanearPasos(json.RawMessage(no)); got != nil {
			t.Errorf("%q: %v", no, got)
		}
	}
}

// todosLosPasos es uno de cada clase, como los escribe la web.
const todosLosPasos = `[
	{"kind":"filter","column":"a","op":"between","value":"","value2":"9"},
	{"kind":"filter","column":"a","op":"empty"},
	{"kind":"select","columns":["a","b"]},
	{"kind":"removeColumns","columns":["c"]},
	{"kind":"rename","column":"a","to":"A <&> b"},
	{"kind":"reorder","columns":["b"]},
	{"kind":"changeType","column":"a","type":"date"},
	{"kind":"sort","by":[{"column":"a","dir":"desc"},{"column":"b","dir":"asc"}]},
	{"kind":"groupBy","columns":["a"],"aggs":[{"column":"","fn":"count","as":"n"},{"column":"b","fn":"avg","as":"m"}]},
	{"kind":"addColumn","name":"x","expr":""},
	{"kind":"replace","column":"a","find":"","replace":""},
	{"kind":"dedupe"},
	{"kind":"dedupe","columns":["a"]},
	{"kind":"keepRows","end":"first","count":0},
	{"kind":"removeRows","end":"last","count":3},
	{"kind":"unpivot","columns":["a"],"attribute":"k","value":"v"},
	{"kind":"pivot","key":"a","value":"b","fn":"first"},
	{"kind":"append","from":"Tabla2"},
	{"kind":"merge","from":"Tabla2","join":"antiLeft","on":[{"left":"a","right":"b"}],"bring":[]},
	{"kind":"merge","from":"Tabla2","join":"full","on":[{"left":"a","right":"b"}],"bring":["c"],"prefix":"p."}
]`

func TestLosPasosVuelvenComoEntraron(t *testing.T) {
	ps := SanearPasos(json.RawMessage(todosLosPasos))
	mismoJSON(t, ps, todosLosPasos)
	vistas := map[string]bool{}
	for _, p := range ps {
		vistas[p.Clase] = true
		if !p.Vale() {
			t.Errorf("%s no vale, y se acaba de leer", p.Clase)
		}
	}
	for _, c := range Clases {
		if !vistas[c] {
			t.Errorf("falta un paso %s en la prueba", c)
		}
	}
	if (Paso{Clase: PasoRenombrar, Columna: "a", Nombre: " "}).Vale() {
		t.Error("renombrar a nada vale")
	}
}

// mismoJSON compara lo que se escribe con el JSON que se espera, sin mirar el orden de las
// claves ni los espacios.
func mismoJSON(t *testing.T, v any, quiero string) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var a, c any
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(quiero), &c); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, c) {
		t.Errorf("sale   %s\nquiero %s", b, quiero)
	}
}
