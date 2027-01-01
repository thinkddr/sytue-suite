// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package formula

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestLosNombresDeFuncionDeUnFichero(t *testing.T) {
	t.Parallel()
	casos := []struct{ editor, excel, odf string }{
		{`SUM(A1:A3)`, `SUM(A1:A3)`, `SUM(A1:A3)`},
		{
			`IFS(A1>1,"IFS(",TRUE,xlookup(1,B:B,C:C))`, `_xlfn.IFS(A1>1,"IFS(",TRUE,_xlfn.XLOOKUP(1,B:B,C:C))`,
			`COM.MICROSOFT.IFS(A1>1,"IFS(",TRUE,COM.MICROSOFT.XLOOKUP(1,B:B,C:C))`,
		},
		{
			`SORT(FILTER(A1:A9,B1:B9>0))`, `_xlfn._xlws.SORT(_xlfn._xlws.FILTER(A1:A9,B1:B9>0))`,
			`COM.MICROSOFT.SORT(COM.MICROSOFT.FILTER(A1:A9,B1:B9>0))`,
		},
		{`F.DIST(1,2,3,TRUE)+FDIST(1,2,3)`, `_xlfn.F.DIST(1,2,3,TRUE)+FDIST(1,2,3)`, `FDIST(1,2,3,TRUE)+LEGACY.FDIST(1,2,3)`},
		{
			`LET(año,A1,año*2)+MAP(A1:A3,LAMBDA(x,x+'x y'!x1))`, `_xlfn.LET(_xlpm.año,A1,_xlpm.año*2)+_xlfn.MAP(A1:A3,_xlfn.LAMBDA(_xlpm.x,_xlpm.x+'x y'!x1))`,
			`COM.MICROSOFT.LET(año,A1,año*2)+COM.MICROSOFT.MAP(A1:A3,COM.MICROSOFT.LAMBDA(x,x+'x y'!x1))`,
		},
		{`SUM(A1#)+SUM('Mi hoja'!B2#)*#N/A`, `SUM(_xlfn.ANCHORARRAY(A1))+SUM(_xlfn.ANCHORARRAY('Mi hoja'!B2))*#N/A`, `SUM(A1#)+SUM('Mi hoja'!B2#)*#N/A`},
		{`@A1:A10*2+@INDEX(A1:A9,1)`, `_xlfn.SINGLE(A1:A10)*2+_xlfn.SINGLE(INDEX(A1:A9,1))`, `@A1:A10*2+@INDEX(A1:A9,1)`},
		{`1E5+SHEET+Ventas[IFS(]`, `1E5+SHEET+Ventas[IFS(]`, `1E5+SHEET+Ventas[IFS(]`},
		{`MAP(A1:A3,LAMBDA(x,[y],x+y))`, `_xlfn.MAP(A1:A3,_xlfn.LAMBDA(_xlpm.x,_xlop.y,_xlpm.x+_xlpm.y))`, `COM.MICROSOFT.MAP(A1:A3,COM.MICROSOFT.LAMBDA(x,[y],x+y))`},
		{`LAMBDA(x,x*2)(5)`, `_xlfn.LAMBDA(_xlpm.x,_xlpm.x*2)(5)`, `COM.MICROSOFT.LAMBDA(x,x*2)(5)`},
		{`LAMBDA(x,LAMBDA(y,x+y))(2)(3)`, `_xlfn.LAMBDA(_xlpm.x,_xlfn.LAMBDA(_xlpm.y,_xlpm.x+_xlpm.y))(2)(3)`, `COM.MICROSOFT.LAMBDA(x,COM.MICROSOFT.LAMBDA(y,x+y))(2)(3)`},
		{`LAMBDA(a,[b],IF(ISOMITTED(b),a,a+b))(4)`, `_xlfn.LAMBDA(_xlpm.a,_xlop.b,IF(_xlfn.ISOMITTED(_xlpm.b),_xlpm.a,_xlpm.a+_xlpm.b))(4)`, `COM.MICROSOFT.LAMBDA(a,[b],IF(ISOMITTED(b),a,a+b))(4)`},
	}
	for _, c := range casos {
		if s := ParaExcel(c.editor, "Ventas"); s != c.excel {
			t.Errorf("a Excel: %s\n da     %s\n quiero %s", c.editor, s, c.excel)
		}
		if s := ParaODF(c.editor); s != c.odf {
			t.Errorf("a ODF: %s\n da     %s\n quiero %s", c.editor, s, c.odf)
		}
		if s := DeExcel(c.excel); !strings.EqualFold(s, c.editor) {
			t.Errorf("de Excel: %s\n da     %s\n quiero %s", c.excel, s, c.editor)
		}
		if s := DeODF(c.odf); !strings.EqualFold(s, c.editor) {
			t.Errorf("de ODF: %s\n da     %s\n quiero %s", c.odf, s, c.editor)
		}
	}
	for _, a := range []string{"_xlfn.SINGLE(", "@", "#", "_xlfn.", "'", "[", "\"", "@'", "1E", ""} {
		_, _, _, _ = ParaExcel(a, ""), DeExcel(a), ParaODF(a), DeODF(a) // a medias: sin caer
	}
}

// En un .xlsx la tabla va siempre con su nombre, las áreas en inglés y la fila sin «@».
func TestLasTablasDeUnaParaExcel(t *testing.T) {
	t.Parallel()
	for editor, excel := range map[string]string{
		`[@Coste]*2`:                   `Ventas[[#This Row],[Coste]]*2`,
		`Pagos[@Coste]`:                `Pagos[[#This Row],[Coste]]`,
		`SUM(Pagos[[#Todo],[Mi col]])`: `SUM(Pagos[[#All],[Mi col]])`,
		`SUM(Pagos[[#Datos],[#Totales],[Ene]:[Mar]])`: `SUM(Pagos[[#Data],[#Totals],[Ene]:[Mar]])`,
		`SUM(Pagos[@[Ene]:[Mar]])`:                    `SUM(Pagos[[#This Row],[Ene]:[Mar]])`,
		`Pagos[#Encabezados]`:                         `Pagos[#Headers]`,
		`SUM(Pagos['#n])+SUM(Pagos[[Ene]:[Mar]])`:     `SUM(Pagos['#n])+SUM(Pagos[[Ene]:[Mar]])`,
		`[Libro.xlsx]Hoja1!A1+'[Libro.xlsx]H 1'!A1`:   `[Libro.xlsx]Hoja1!A1+'[Libro.xlsx]H 1'!A1`,
		`Pagos[]`: `Pagos[]`,
	} {
		if s := ParaExcel(editor, "Ventas"); s != excel {
			t.Errorf("%s\n da     %s\n quiero %s", editor, s, excel)
		}
	}
}

func TestLasHojasConNombreDeCeldaVanEntreComillas(t *testing.T) {
	t.Parallel()
	for editor, excel := range map[string]string{
		`T1!B2+Ene!B2`: `'T1'!B2+Ene!B2`, `SUM(T1:T4!B2:B3)`: `SUM('T1:T4'!B2:B3)`, `'T1'!B2`: `'T1'!B2`, `RC!A1&"T1!A1"`: `'RC'!A1&"T1!A1"`,
	} {
		if s := ParaExcel(editor, ""); s != excel {
			t.Errorf("%s da %s, quiero %s", editor, s, excel)
		}
	}
}

// Una celda que no es de matriz lee el valor de su fila donde solo cabe uno: el editor lo dice
// con «@», y el fichero no lo escribe.
func TestLaInterseccionQueUnFicheroNoEscribe(t *testing.T) {
	t.Parallel()
	e := New(Options{})
	for a1, raw := range map[string]string{"A1": "1", "A2": "2", "A3": "3", "B1": "10", "B2": "20", "B3": "30"} {
		_ = e.SetCell("Hoja1", a1, raw)
	}
	for fichero, editor := range map[string]string{
		"=A1:A3*2": "=@A1:A3*2",
		// Una columna entera ya la lee así el editor.
		"=A:A*B:B":                      "=A:A*B:B",
		"=SUM(A1:A3)*B:B":               "=SUM(A1:A3)*B:B",
		"=VLOOKUP(A1:A9,A1:B3,2,FALSE)": "=VLOOKUP(@A1:A9,A1:B3,2,FALSE)",
		"=SUM(A1:A3)":                   "=SUM(A1:A3)",
		"=SUM(A1:A3*B1:B3)":             "=SUM(@A1:A3*@B1:B3)",
		"=SUMPRODUCT(A1:A3*B1:B3)":      "=SUMPRODUCT(A1:A3*B1:B3)",
		"=INDEX(A1:B3,2,2)":             "=INDEX(A1:B3,2,2)",
		`=IF(A1:A3>1,"T1:T3",Hoja1!A1)`: `=IF(@A1:A3>1,"T1:T3",Hoja1!A1)`,
		"=UNIQUE(A1:A3)":                "=@UNIQUE(A1:A3)",
	} {
		s := e.SinMatriz("Hoja1", 3, 1, fichero)
		if s != editor {
			t.Errorf("%s se lee %s, quiero %s", fichero, s, editor)
		}
		if s := e.SinArrobas("Hoja1", 3, 1, s); s != fichero {
			t.Errorf("%s se escribe %s, quiero %s", editor, s, fichero)
		}
	}
	if s := e.SinArrobas("Hoja1", 3, 1, "=SUM(@A1:A3)"); s != "=SUM(@A1:A3)" {
		t.Errorf("sin el «@» sumaría otra cosa: %s", s)
	}
	if PideMatriz("SUM(A1:A3)+A1") || !PideMatriz("SUM(A1:A3*2)") || !PideMatriz("A1:A3") {
		t.Error("PideMatriz")
	}
}

// Las tablas solo nombran funciones que existen.
func TestLasTablasDeNombresSonDelMotor(t *testing.T) {
	t.Parallel()
	for _, tabla := range []map[string]bool{posterioresExcel, deMicrosoftODF} {
		for _, n := range slices.Sorted(maps.Keys(tabla)) {
			if !esFuncion(n) {
				t.Errorf("%s no es una función del motor", n)
			}
		}
	}
}

func TestExtensionDeUnaFormula(t *testing.T) {
	t.Parallel()
	e := New(Options{})
	for a1, raw := range map[string]string{
		"A1": "1", "A2": "2", "A3": "3", "C1": "=A1:A3*2", "D1": "=SUM(A1:A3)", "E1": "=SUM(A1:A3*A1:A3)", "F1": "=SUMPRODUCT(A1:A3*A1:A3)",
		"G1": "=SUM(LEN(A1:A3))", "H1": "=TRANSPOSE(A1:A3)", "D2": "=E1+1", "D3": "=VLOOKUP(2,A1:B3,1,FALSE)",
	} {
		if err := e.SetCell("Hoja1", a1, raw); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		col, fila, cols, filas int
		matriz                 bool
	}{{2, 0, 1, 3, true}, {3, 0, 1, 1, false}, {4, 0, 1, 1, true}, {5, 0, 1, 1, false}, {6, 0, 1, 1, true}, {7, 0, 3, 1, true}, {3, 1, 1, 1, false}, {3, 2, 1, 1, false}, {0, 0, 1, 1, false}} {
		cols, filas, m := e.Extension("Hoja1", c.col, c.fila)
		if cols != c.cols || filas != c.filas || m != c.matriz {
			t.Errorf("%c%d: %d×%d %v", 'A'+rune(c.col), c.fila+1, cols, filas, m)
		}
	}
}
