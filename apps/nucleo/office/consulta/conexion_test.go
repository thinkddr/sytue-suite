// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package consulta

import (
	"encoding/json"
	"slices"
	"testing"
)

// Los secretos de estas pruebas son inventados: solo se mira a dónde va cada campo.

func TestCuerpoDeConexion(t *testing.T) {
	casos := []struct {
		nombre string
		f      FormConexion
		quiero string
	}{
		{
			"clave de API",
			FormConexion{Clase: "rest", Nombre: " Ventas ", URL: "https://api.test ", Auth: "api_key", ClaveEn: "query", ClaveNombre: "k", Secreto: "inventado"},
			`{"name":"Ventas","kind":"rest","config":{"base_url":"https://api.test","auth":{"type":"api_key","in":"query","name":"k"}},"credentials":{"secret":"inventado"}}`,
		},
		{
			"sin acreditarse no se manda el secreto tecleado",
			FormConexion{Clase: "rest", Nombre: "A", URL: "https://a.test", Auth: "none", Secreto: "inventado"},
			`{"name":"A","kind":"rest","config":{"base_url":"https://a.test","auth":{"type":"none"}}}`,
		},
		{
			"usuario y contraseña",
			FormConexion{Clase: "rest", Nombre: "A", URL: "https://a.test", Auth: "basic", Usuario: "ana", Secreto: "inventado"},
			`{"name":"A","kind":"rest","config":{"base_url":"https://a.test","auth":{"type":"basic","username":"ana"}},"credentials":{"secret":"inventado"}}`,
		},
		{
			"OAuth2",
			FormConexion{Clase: "rest", Nombre: "A", URL: "https://a.test", Auth: "oauth2_client_credentials", TokenURL: "https://a.test/t", ClienteID: "id", Permisos: "read", Secreto: "inventado"},
			`{"name":"A","kind":"rest","config":{"base_url":"https://a.test","auth":{"type":"oauth2_client_credentials","token_url":"https://a.test/t","client_id":"id","scope":"read"}},"credentials":{"secret":"inventado"}}`,
		},
		{
			"PostgreSQL",
			FormConexion{Clase: "postgres", Nombre: "BD", Servidor: "db.test", Base: "v", Usuario: "u", Puerto: "5433", Cifrado: "require", Secreto: "inventado"},
			`{"name":"BD","kind":"postgres","config":{"host":"db.test","database":"v","user":"u","port":5433,"sslmode":"require"},"credentials":{"secret":"inventado"}}`,
		},
		{
			"PostgreSQL con el puerto mal",
			FormConexion{Clase: "postgres", Nombre: "BD", Servidor: "db.test", Base: "v", Usuario: "u", Puerto: "x"},
			`{"name":"BD","kind":"postgres","config":{"host":"db.test","database":"v","user":"u"}}`,
		},
		{
			"Sytue Dashboards",
			FormConexion{Clase: "bases", Nombre: "CRM", Secreto: " sbc_inventado "},
			`{"name":"CRM","kind":"bases","config":{},"credentials":{"secret":"sbc_inventado"}}`,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) { mismoJSON(t, c.f.Cuerpo(), c.quiero) })
	}
}

func TestFormularioCompleto(t *testing.T) {
	api := FormConexion{Clase: "rest", Nombre: "A", URL: "https://a.test", Auth: "none"}
	con := func(f FormConexion, fn func(*FormConexion)) FormConexion { fn(&f); return f }
	casos := []struct {
		nombre string
		f      FormConexion
		quiero bool
	}{
		{"API abierta", api, true},
		{"sin nombre", con(api, func(f *FormConexion) { f.Nombre = " " }), false},
		{"sin dirección", con(api, func(f *FormConexion) { f.URL = "" }), false},
		{"token sin token", con(api, func(f *FormConexion) { f.Auth = "bearer" }), false},
		{"token", con(api, func(f *FormConexion) { f.Auth, f.Secreto = "bearer", "x" }), true},
		{"clave sin el nombre de la cabecera", con(api, func(f *FormConexion) { f.Auth, f.Secreto = "api_key", "x" }), false},
		{"OAuth2 sin la dirección del token", con(api, func(f *FormConexion) { f.Auth, f.Secreto, f.ClienteID = "oauth2_client_credentials", "x", "id" }), false},
		{"PostgreSQL sin contraseña", FormConexion{Clase: "postgres", Nombre: "B", Servidor: "h", Base: "b", Usuario: "u"}, true},
		{"PostgreSQL sin base", FormConexion{Clase: "postgres", Nombre: "B", Servidor: "h", Usuario: "u"}, false},
		{"Bases con otra cosa que un token suyo", FormConexion{Clase: "bases", Nombre: "B", Secreto: "x"}, false},
		{"Bases", FormConexion{Clase: "bases", Nombre: "B", Secreto: "sbc_x"}, true},
	}
	for _, c := range casos {
		if got := c.f.Completo(); got != c.quiero {
			t.Errorf("%s: %v", c.nombre, got)
		}
	}
}

func TestSpecDelFormulario(t *testing.T) {
	casos := []struct {
		f      FormConsulta
		quiero string // "" si aún no dice qué traer
	}{
		{FormConsulta{Clase: "rest", Metodo: "POST", Ruta: " /v1/x ", Raiz: "data", Parametros: []Parametro{{"a", "1"}, {" ", "z"}, {"b", ""}}}, `{"rest":{"method":"POST","path":"/v1/x","query":{"a":"1","b":""},"root_path":"data"}}`},
		{FormConsulta{Clase: "rest", Metodo: "GET"}, `{"rest":{}}`},
		{FormConsulta{Clase: "postgres", SQL: " SELECT 1 "}, `{"postgres":{"sql":"SELECT 1"}}`},
		{FormConsulta{Clase: "postgres", SQL: " "}, ""},
		{FormConsulta{Clase: "mysql", SQL: "SELECT 1"}, `{"mysql":{"sql":"SELECT 1"}}`},
		{FormConsulta{Clase: "sqlserver", SQL: "SELECT 1"}, `{"sqlserver":{"sql":"SELECT 1"}}`},
		{FormConsulta{Clase: "bases"}, `{"bases":{}}`},
		{FormConsulta{Clase: "gateway", Conjunto: "users"}, `{"gateway":{"spec":{"dataset":"users"}}}`},
		{FormConsulta{Clase: "gateway"}, ""},
	}
	for _, c := range casos {
		s, ok := c.f.Spec()
		if ok != (c.quiero != "") {
			t.Errorf("%+v: %v", c.f, ok)
			continue
		}
		if !ok {
			continue
		}
		mismoJSON(t, s, c.quiero)
		// La consulta guardada vuelve al formulario y sale igual.
		vuelta, _ := FormularioDe(s, c.f.Clase).Spec()
		mismoJSON(t, vuelta, c.quiero)
	}
	if f := FormularioDe(Spec{Rest: &Rest{Ruta: "/x"}}, "postgres"); f.SQL != "" || f.Ruta != "" {
		t.Errorf("una consulta de otro origen rellena el formulario: %+v", f)
	}
}

func TestConexionDeLaLista(t *testing.T) {
	var cs []Conexion
	if err := json.Unmarshal([]byte(`[{"id":"1","name":"A","kind":"rest","config":{"base_url":"https://a.test"},"has_credentials":true},
		{"id":"2","name":"B","kind":"postgres","config":{"host":"h","user":"u","database":"d"},"can_edit":false},
		{"id":"3","name":"C","kind":"otra"},{"id":"","name":"D","kind":"bases"}]`), &cs); err != nil {
		t.Fatal(err)
	}
	vale, edita := make([]bool, 0, len(cs)), make([]bool, 0, len(cs))
	for _, c := range cs {
		vale, edita = append(vale, c.Valida()), append(edita, c.Editable())
	}
	if !slices.Equal(vale, []bool{true, true, false, false}) || !slices.Equal(edita, []bool{true, false, true, true}) {
		t.Errorf("valen %v y se editan %v", vale, edita)
	}
	if cs[0].Direccion() != "https://a.test" || cs[1].Direccion() != "u@h/d" || !cs[0].ConCredencial {
		t.Errorf("%q %q", cs[0].Direccion(), cs[1].Direccion())
	}
}

// El fallo se cuenta como algo que se puede hacer, y eso depende del origen: en una
// aplicación conectada nadie ha puesto aquí ninguna credencial que revisar.
func TestConsejos(t *testing.T) {
	casos := []struct {
		codigo  string
		estado  int
		clase   string
		titulo  string
		arreglo Arreglo
	}{
		{"", 401, "rest", "extdata.adv.session.title", ArregloSesion},
		{"unauthenticated", 401, "gateway", "extdata.adv.session.title", ArregloSesion},
		{"too_many_requests", 429, "rest", "extdata.adv.rate.title", ArregloReintentar},
		{"timeout", 504, "rest", "extdata.msg.timeout", ArregloConsulta},
		{"timeout", 504, "gateway", "extdata.adv.timeout.title", ArregloConsulta},
		{"upstream_error", 502, "rest", "extdata.adv.apiError.title", ArregloCredencial},
		{"upstream_error", 502, "postgres", "extdata.adv.dbError.title", ArregloCredencial},
		{"upstream_error", 502, "gateway", "extdata.adv.appError.title", ArregloAdmin},
		{"not_found", 404, "rest", "extdata.adv.sourceGone.title", ArregloConexion},
		{"not_found", 404, "gateway", "extdata.adv.gone.title", ArregloConexion},
		{"encryption_unavailable", 400, "rest", "extdata.adv.noVault.title", ArregloAdmin},
		{"bad_request", 400, "bases", "extdata.bases.revoked.title", ArregloCredencial},
		{"bad_request", 400, "rest", "extdata.msg.badRequest", ArregloConsulta},
		{"connection_not_allowed", 403, "rest", "extdata.msg.notAllowed", ArregloAdmin},
		{"", 500, "postgres", "extdata.msg.generic", ArregloCredencial},
	}
	for _, c := range casos {
		if got := ConsejoDe(c.codigo, "", c.estado, c.clase); got.Titulo != c.titulo || got.Arreglo != c.arreglo {
			t.Errorf("%s %d en %s: %+v", c.codigo, c.estado, c.clase, got)
		}
	}
	if got := ConsejoDe("bad_request", " Falta la tabla. ", 400, "rest"); got.Dicho != "Falta la tabla." {
		t.Errorf("lo que dice el servidor se pierde: %+v", got)
	}
	for codigo, quiero := range map[string]string{"connection_owner_only": "extdata.msg.ownerOnly", "": "extdata.msg.notFound"} {
		if got := MensajeDe(codigo, 404); got != quiero {
			t.Errorf("%q dice %s", codigo, got)
		}
	}
}
