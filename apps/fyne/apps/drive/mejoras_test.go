// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"reflect"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ia"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// casosMejoras son los casos comunes con la web (`src/lib/mejoras.test.ts`).
type casosMejoras struct {
	Ajustar []struct {
		De       string `json:"de"`
		Ajustado string `json:"ajustado"`
	} `json:"ajustar"`
	Libres []struct {
		De      string   `json:"de"`
		Cogidos []string `json:"cogidos"`
		Libre   string   `json:"libre"`
	} `json:"libres"`
	Renombrar []struct {
		Nota  string `json:"nota"`
		Regla struct {
			Modo   string `json:"modo"`
			Buscar string `json:"buscar"`
			Por    string `json:"por"`
			Texto  string `json:"texto"`
			Desde  int    `json:"desde"`
		} `json:"regla"`
		Elegidos  []string `json:"elegidos"`
		Ocupados  []string `json:"ocupados"`
		Nuevos    []string `json:"nuevos"`
		Problemas []string `json:"problemas"`
		Orden     []int    `json:"orden"`
	} `json:"renombrar"`
	Busqueda struct {
		Ahora string `json:"ahora"`
		Casos []struct {
			Fecha      string `json:"fecha"`
			Tamano     string `json:"tamano"`
			Aqui       bool   `json:"aqui"`
			En         string `json:"en"`
			Ruta       string `json:"ruta"`
			Modificado string `json:"modificado"`
			Bytes      int64  `json:"bytes"`
			Carpeta    bool   `json:"carpeta"`
			Pasa       bool   `json:"pasa"`
		} `json:"casos"`
	} `json:"busqueda"`
	Espacio struct {
		Ficheros []struct {
			Ruta       string    `json:"ruta"`
			Bytes      int64     `json:"bytes"`
			Suma       string    `json:"suma"`
			Modificado time.Time `json:"modificado"`
		} `json:"ficheros"`
		Total      int64      `json:"total"`
		Mayores    []string   `json:"mayores"`
		Tipos      []string   `json:"tipos"`
		Duplicados [][]string `json:"duplicados"`
	} `json:"espacio"`
	Markdown []struct {
		Texto   string   `json:"texto"`
		Bloques []string `json:"bloques"`
	} `json:"markdown"`
	Tabla []struct {
		Texto string     `json:"texto"`
		Filas [][]string `json:"filas"`
	} `json:"tabla"`
	CSV struct {
		Filas [][]string `json:"filas"`
		Texto string     `json:"texto"`
	} `json:"csv"`
	Comparar []struct {
		Antes   string   `json:"antes"`
		Despues string   `json:"despues"`
		Lineas  []string `json:"lineas"`
	} `json:"comparar"`
	RutasZip map[string]string `json:"rutasZip"` //nolint:tagliatelle // el JSON es el de la web
	RazonZip []struct {
		Comprimido int64 `json:"comprimido"`
		Salida     int64 `json:"salida"`
		Pasa       bool  `json:"pasa"`
	} `json:"razonZip"` //nolint:tagliatelle // el JSON es el de la web
	Forma []struct {
		Fichero string `json:"fichero"`
		Texto   string `json:"texto"`
		BOM     bool   `json:"bom"`
		CRLF    bool   `json:"crlf"`
	} `json:"forma"`
}

func leerMejoras(t *testing.T) casosMejoras {
	t.Helper()
	b, err := os.ReadFile("testdata/mejoras.json")
	if err != nil {
		t.Fatal(err)
	}
	var c casosMejoras
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func deCaso(ss []string, quien string) []Elemento {
	out := make([]Elemento, 0, len(ss))
	for i, s := range ss {
		out = append(out, Elemento{ID: fmt.Sprint(quien, i), Padre: "p", Nombre: s[2:], Carpeta: s[0] == 'd'})
	}
	return out
}

func TestRenombrarVariosComoLaWeb(t *testing.T) {
	for _, c := range leerMejoras(t).Renombrar {
		elegidos := deCaso(c.Elegidos, "e")
		filas := RenombrarVarios(elegidos, deCaso(c.Ocupados, "o"),
			ReglaNombre{Modo: c.Regla.Modo, Buscar: c.Regla.Buscar, Por: c.Regla.Por, Texto: c.Regla.Texto, Desde: c.Regla.Desde})
		orden := []int{}
		for _, f := range OrdenDeCambio(filas) {
			for i, el := range elegidos {
				if el.ID == f.El.ID {
					orden = append(orden, i)
				}
			}
		}
		for i, f := range filas {
			if f.Nuevo != c.Nuevos[i] || f.Problema != c.Problemas[i] {
				t.Errorf("%s: %q -> %q %q, quería %q %q", c.Nota, f.El.Nombre, f.Nuevo, f.Problema, c.Nuevos[i], c.Problemas[i])
			}
		}
		if !reflect.DeepEqual(orden, c.Orden) {
			t.Errorf("%s: orden %v, quería %v", c.Nota, orden, c.Orden)
		}
	}
}

func TestAfinarLaBusquedaComoLaWeb(t *testing.T) {
	c := leerMejoras(t).Busqueda
	const forma = "2006-01-02T15:04:05"
	ahora, err := time.ParseInLocation(forma, c.Ahora, time.Local)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range c.Casos {
		el := Elemento{Ruta: x.Ruta, Tamano: x.Bytes, Carpeta: x.Carpeta}
		if x.Modificado != "" {
			if el.Modificado, err = time.ParseInLocation(forma, x.Modificado, time.Local); err != nil {
				t.Fatal(err)
			}
		}
		if x.En == "" {
			x.En = "/"
		}
		if got := (FiltroBusqueda{Fecha: x.Fecha, Tamano: x.Tamano, Aqui: x.Aqui}).Pasa(el, x.En, ahora); got != x.Pasa {
			t.Errorf("%+v: %v", x, got)
		}
	}
}

func TestQueOcupaYQueSeRepiteComoLaWeb(t *testing.T) {
	c := leerMejoras(t).Espacio
	ficheros := make([]Elemento, 0, len(c.Ficheros))
	for _, f := range c.Ficheros {
		ficheros = append(ficheros, Elemento{ID: f.Ruta, Ruta: f.Ruta, Nombre: path.Base(f.Ruta), Tamano: f.Bytes, Suma: f.Suma, Modificado: f.Modificado})
	}
	rutas := func(els []Elemento) []string {
		out := make([]string, 0, len(els))
		for _, el := range els {
			out = append(out, el.Ruta)
		}
		return out
	}
	total, mayores, tipos := RepartoDe(ficheros)
	resumen := make([]string, 0, len(tipos))
	for _, r := range tipos {
		resumen = append(resumen, fmt.Sprintf("%s:%d:%d", r.Tipo, r.Bytes, r.Cuantos))
	}
	if total != c.Total || !reflect.DeepEqual(rutas(mayores)[:len(c.Mayores)], c.Mayores) || !reflect.DeepEqual(resumen, c.Tipos) {
		t.Errorf("reparto: %d %v %v", total, rutas(mayores), resumen)
	}
	repetidos := DuplicadosDe(ficheros)
	grupos := make([][]string, 0, len(repetidos))
	for _, g := range repetidos {
		grupos = append(grupos, rutas(g))
	}
	if !reflect.DeepEqual(grupos, c.Duplicados) {
		t.Errorf("duplicados: %v", grupos)
	}
}

func trozosPlanos(ts []ia.Trozo) string {
	var b strings.Builder
	for _, x := range ts {
		switch {
		case x.Negrita:
			b.WriteString("[" + x.Texto + "]")
		case x.Cursiva:
			b.WriteString("/" + x.Texto + "/")
		default:
			b.WriteString(x.Texto)
		}
	}
	return b.String()
}

func TestMarkdownTablaYComparacionComoLaWeb(t *testing.T) {
	c := leerMejoras(t)
	for _, x := range c.Markdown {
		got := []string{}
		for _, b := range LeerMarkdown(x.Texto) {
			switch b.Tipo {
			case "raya":
				got = append(got, "raya")
			case "codigo":
				got = append(got, "codigo:"+strings.ReplaceAll(b.Texto, "\n", "|"))
			case "li":
				got = append(got, fmt.Sprintf("li%d%s:%s", b.Nivel, b.Marca, trozosPlanos(b.Trozos)))
			default:
				got = append(got, b.Tipo+":"+trozosPlanos(b.Trozos))
			}
		}
		if !reflect.DeepEqual(got, x.Bloques) {
			t.Errorf("markdown %q:\n%q\nquería\n%q", x.Texto, got, x.Bloques)
		}
	}
	for _, x := range c.Tabla {
		filas, _ := LeerTabla(x.Texto)
		if len(filas)+len(x.Filas) > 0 && !reflect.DeepEqual(filas, x.Filas) {
			t.Errorf("tabla %q: %q", x.Texto, filas)
		}
	}
	if filas, recortada := LeerTabla(strings.Repeat("a\n", topeFilas+5)); len(filas) != topeFilas || !recortada {
		t.Error("una tabla larga no se recorta", len(filas), recortada)
	}
	if got := EscribirTabla(c.CSV.Filas); got != c.CSV.Texto {
		t.Errorf("csv: %q", got)
	}
	marca := map[string]string{"igual": " ", "quitada": "-", "anadida": "+"}
	for _, x := range c.Comparar {
		got := []string{}
		for _, l := range CompararTextos(x.Antes, x.Despues) {
			got = append(got, marca[l.Tipo]+l.Texto)
		}
		if !reflect.DeepEqual(got, x.Lineas) {
			t.Errorf("comparar %q con %q: %q", x.Antes, x.Despues, got)
		}
	}
}

// TestUnTextoVuelveAGuardarseComoEstaba: editar una línea no puede cambiar los saltos de
// las demás ni quitarle su marca, y lo que no es UTF-8 no se abre para guardarlo encima.
func TestUnTextoVuelveAGuardarseComoEstaba(t *testing.T) {
	for _, x := range leerMejoras(t).Forma {
		texto, forma, err := LeerTexto([]byte(x.Fichero))
		if err != nil || texto != x.Texto || forma != (FormaTexto{BOM: x.BOM, CRLF: x.CRLF}) {
			t.Errorf("%q se lee %q %+v (%v)", x.Fichero, texto, forma, err)
		}
		if got := CerrarTexto(texto, forma); got != x.Fichero {
			t.Errorf("%q vuelve a guardarse como %q", x.Fichero, got)
		}
	}
	if _, _, err := LeerTexto([]byte{0x61, 0xe9, 0x62}); err == nil {
		t.Error("un fichero que no es UTF-8 se abre para editar")
	}
}

// zipDe arma un ZIP con esas entradas, comprimidas.
func zipDe(t *testing.T, entradas map[string][]byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for nombre, datos := range entradas {
		f, err := w.Create(nombre)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(datos); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestUnZipPorDentroNoSeSaleNiRevienta(t *testing.T) {
	c := leerMejoras(t)
	for mala, buena := range c.RutasZip {
		if got := RutaSegura(mala); got != buena {
			t.Errorf("RutaSegura(%q) = %q, quería %q", mala, got, buena)
		}
	}
	for _, x := range c.RazonZip {
		if got := PasaDeRazon(x.Comprimido, x.Salida); got != x.Pasa {
			t.Errorf("PasaDeRazon(%d, %d) = %v", x.Comprimido, x.Salida, got)
		}
	}
	datos := []byte(strings.Repeat("ñandú ", 5000))
	es, err := AbrirZip(zipDe(t, map[string][]byte{"../fuera.txt": datos}))
	if err != nil || len(es) != 1 || es[0].Ruta != "fuera.txt" {
		t.Fatal("AbrirZip", es, err)
	}
	if got, err := es[0].Extraer(t.Context(), MaxDescomprimido); err != nil || !bytes.Equal(got, datos) {
		t.Fatal("Extraer", len(got), err)
	}
	if _, err := es[0].Extraer(t.Context(), 10); !errors.Is(err, errZipGrande) {
		t.Error("el tope que queda no se respeta", err)
	}
	bomba, err := AbrirZip(zipDe(t, map[string][]byte{"bomba": make([]byte, 3<<20)}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bomba[0].Extraer(t.Context(), MaxDescomprimido); !errors.Is(err, errZipGrande) {
		t.Error("una bomba se descomprime", err)
	}
	// El índice que miente: declara menos de lo que sale.
	bomba[0].Tamano = 10
	if _, err := bomba[0].Extraer(t.Context(), MaxDescomprimido); !errors.Is(err, errZipIlegible) {
		t.Error("se cree lo que dice el índice", err)
	}
	if _, err := AbrirZip([]byte("no es un zip")); !errors.Is(err, errZipIlegible) {
		t.Error("lo que no es un ZIP se abre", err)
	}
}

func TestAjustarNombresYNombresLibres(t *testing.T) {
	c := leerMejoras(t)
	if len(c.Ajustar) == 0 || len(c.Libres) == 0 {
		t.Fatal("sin casos")
	}
	for _, x := range c.Ajustar {
		if n := storage.FitDriveName(x.De); n != x.Ajustado || !storage.ValidDriveName(n) {
			t.Errorf("%q quedó en %q", x.De, n)
		}
	}
	for _, x := range c.Libres {
		cogidos := map[string]bool{}
		for _, n := range x.Cogidos {
			cogidos[n] = true
		}
		if n := nombreLibre(x.De, cogidos); n != x.Libre || !storage.ValidDriveName(n) {
			t.Errorf("%q libre quedó en %q", x.De, n)
		}
	}
}
