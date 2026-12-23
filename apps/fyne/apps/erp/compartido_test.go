// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los casos de aquí son los de `lib/compartido.test.ts`: los mismos ficheros de `testdata/`.
func casosDe(t *testing.T, nombre string, v any) {
	t.Helper()
	crudo, err := os.ReadFile("testdata/" + nombre + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, v); err != nil {
		t.Fatal(err)
	}
}

func TestRecuerdosSonLosDeLaWeb(t *testing.T) {
	var c struct {
		Modelo struct {
			Clave   string
			Campos  []api.ERPCampo
			Lista   []string
			Estados []string
		}
		Vistas []struct {
			Nombre, Crudo string
			Vistas        []VistaGuardada
		}
		Aplicables []struct {
			Nombre       string
			Vista, Queda VistaGuardada
		}
		Columnas []struct {
			Nombre, Crudo string
			Visibles      []string
		}
	}
	casosDe(t, "recuerdos", &c)
	m := Modelo{Clave: c.Modelo.Clave, Campos: c.Modelo.Campos, Lista: c.Modelo.Lista}
	for _, e := range c.Modelo.Estados {
		m.Estados = append(m.Estados, api.ERPOpcion{Valor: e})
	}
	if len(c.Vistas) == 0 || len(c.Aplicables) == 0 || len(c.Columnas) == 0 {
		t.Fatal("faltan casos")
	}
	for _, v := range c.Vistas {
		if out := VistasDe(v.Crudo); !slices.Equal(out, v.Vistas) {
			t.Errorf("%s: %+v", v.Nombre, out)
		}
	}
	for _, a := range c.Aplicables {
		if out := VistaAplicable(a.Vista, m); out != a.Queda {
			t.Errorf("%s: %+v", a.Nombre, out)
		}
	}
	for _, k := range c.Columnas {
		if out := ColumnasVisibles(m, ColumnasGuardadas(k.Crudo)); !slices.Equal(out, k.Visibles) {
			t.Errorf("%s: %v", k.Nombre, out)
		}
	}
	vs := ConVista(ConVista(ConVista(nil, VistaGuardada{Nombre: "a"}), VistaGuardada{Nombre: "b"}), VistaGuardada{Nombre: "a", Q: "x"})
	if len(vs) != 2 || vs[0].Q != "x" {
		t.Errorf("guardar con un nombre que ya está no la sustituye en su sitio: %+v", vs)
	}
}

func TestCalendarioEsElDeLaWeb(t *testing.T) {
	var c struct {
		Zona  string
		Dias  []struct{ Valor, Dia string }
		Meses []struct {
			Mes, Es string
			Suma    int
		}
		Rejillas []struct {
			Mes, Primero, Ultimo string
			Dias                 int
		}
		Reparto struct {
			Mes       string
			Registros []struct {
				ID     string
				Inicio string `json:"fecha_inicio"`
				Fin    string `json:"fecha_fin"`
			}
			PorDia   map[string][]string `json:"por_dia"`
			SinFecha int                 `json:"sin_fecha"`
		}
	}
	casosDe(t, "calendario", &c)
	zona, err := time.LoadLocation(c.Zona)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range c.Dias {
		if out := diaDe(d.Valor, zona); out != d.Dia {
			t.Errorf("diaDe(%q) = %q, quería %q", d.Valor, out, d.Dia)
		}
	}
	for _, m := range c.Meses {
		if out := SumarMeses(m.Mes, m.Suma); out != m.Es {
			t.Errorf("SumarMeses(%s, %d) = %s", m.Mes, m.Suma, out)
		}
	}
	for _, r := range c.Rejillas {
		if d := DiasDelMes(r.Mes); len(d) != r.Dias || d[0] != r.Primero || d[len(d)-1] != r.Ultimo {
			t.Errorf("DiasDelMes(%s) = %v", r.Mes, d)
		}
	}
	regs := make([]Registro, 0, len(c.Reparto.Registros))
	for _, r := range c.Reparto.Registros {
		regs = append(regs, Registro{ID: r.ID, Data: map[string]any{"fecha_inicio": r.Inicio, "fecha_fin": r.Fin}})
	}
	porDia, sin := RepartirEnDias(regs, DiasDelMes(c.Reparto.Mes), zona)
	ids := map[string][]string{}
	for d, rs := range porDia {
		for _, r := range rs {
			ids[d] = append(ids[d], r.ID)
		}
	}
	if !reflect.DeepEqual(ids, c.Reparto.PorDia) || sin != c.Reparto.SinFecha {
		t.Errorf("reparto = %v, %d sin fecha", ids, sin)
	}
}

func TestAparcadasSonLasDeLaWeb(t *testing.T) {
	var c struct {
		Cantidades []struct {
			Suma []string
			Es   string
		}
		Revisiones []struct {
			Nombre    string
			Lineas    []LineaAparcada
			Productos []struct {
				ID, Etiqueta, Estado string
				Precio               float64 `json:"precio_con_iva"`
				Tipo                 string  `json:"tipo_iva"`
			}
			Existencias map[string]string
			Quedan      []struct {
				Producto string
				Cantidad int64
			}
			Avisos []AvisoAparcada
		}
	}
	casosDe(t, "aparcadas", &c)
	for _, s := range c.Cantidades {
		if out := SumarCantidades(s.Suma); out != s.Es {
			t.Errorf("SumarCantidades(%v) = %s", s.Suma, out)
		}
	}
	for _, r := range c.Revisiones {
		productos := map[string]Registro{}
		for _, p := range r.Productos {
			productos[p.ID] = Registro{
				ID: p.ID, Etiqueta: p.Etiqueta, Estado: p.Estado,
				Data: map[string]any{"precio_con_iva": p.Precio, "tipo_iva": p.Tipo},
			}
		}
		lineas, avisos := RevisarAparcada(VentaAparcada{Lineas: r.Lineas}, productos, r.Existencias)
		if len(lineas) != len(r.Quedan) {
			t.Fatalf("%s: quedan %d líneas", r.Nombre, len(lineas))
		}
		for i, q := range r.Quedan {
			if lineas[i].Producto.ID != q.Producto || lineas[i].Cantidad != q.Cantidad {
				t.Errorf("%s: línea %d = %+v", r.Nombre, i, lineas[i])
			}
		}
		if !slices.Equal(avisos, r.Avisos) {
			t.Errorf("%s: avisos %+v", r.Nombre, avisos)
		}
	}
}

func TestCSVDelLibroEsElDeLaWeb(t *testing.T) {
	var c struct {
		Diario struct {
			Cabecera []string
			Asientos []api.ERPAsiento
			CSV      string
		}
		Balance struct {
			Cabecera []string
			Cuentas  []api.ERPSaldoCuenta
			CSV      string
		}
		Mayor struct {
			Cabecera []string
			Apuntes  []api.ERPApunteMayor
			CSV      string
		}
	}
	casosDe(t, "libro_csv", &c)
	for nombre, par := range map[string][2]string{
		"diario":  {string(CSVDelDiario(c.Diario.Cabecera, c.Diario.Asientos)), c.Diario.CSV},
		"balance": {string(CSVDelBalance(c.Balance.Cabecera, api.ERPBalance{Cuentas: c.Balance.Cuentas})), c.Balance.CSV},
		"mayor":   {string(CSVDelMayor(c.Mayor.Cabecera, api.ERPMayor{Apuntes: c.Mayor.Apuntes})), c.Mayor.CSV},
	} {
		if par[0] != par[1] || par[1] == "" {
			t.Errorf("%s:\n%s\nquería\n%s", nombre, par[0], par[1])
		}
	}
}
