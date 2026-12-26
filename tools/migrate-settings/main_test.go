// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// apiFalsa contesta como GitHub (rutas sin prefijo) y como Sytue Git (bajo
// /forja/api/v1) desde una tabla «MÉTODO ruta» → código y cuerpo, y apunta
// cada petición con su autorización y su cuerpo.
type apiFalsa struct {
	mu       sync.Mutex
	rutas    map[string]respuesta
	pedido   []string // «MÉTODO ruta?consulta autorización»
	cuerpos  map[string]string
	imprevis []string
}

type respuesta struct {
	codigo int
	cuerpo string
}

func (a *apiFalsa) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	clave := r.Method + " " + r.URL.RequestURI()
	a.pedido = append(a.pedido, clave+" "+r.Header.Get("Authorization"))
	if b, _ := io.ReadAll(r.Body); len(b) > 0 {
		a.cuerpos[clave] = string(b)
		if r.Header.Get("Content-Type") != "application/json" {
			a.imprevis = append(a.imprevis, clave+" sin Content-Type JSON")
		}
	}
	resp, ok := a.rutas[clave]
	if !ok {
		a.imprevis = append(a.imprevis, clave)
		resp = respuesta{http.StatusNotFound, `{"message":"Not Found"}`}
	}
	w.WriteHeader(resp.codigo)
	io.WriteString(w, resp.cuerpo)
}

// githubConDatos es un repositorio de GitHub con una rama protegida, un
// entorno, un webhook, dos secretos y un equipo.
func githubConDatos() map[string]respuesta {
	return map[string]respuesta{
		"GET /repos/sytue-com/unplan-es/branches?protected=true": {200, `[{"name":"main"}]`},
		"GET /repos/sytue-com/unplan-es/branches/main/protection": {200, `{
			"required_pull_request_reviews": {"required_approving_review_count": 2, "dismiss_stale_reviews": true},
			"required_status_checks": {"contexts": ["ci"]},
			"allow_force_pushes": {"enabled": false}, "allow_deletions": {"enabled": false},
			"required_signatures": {"enabled": true}}`},
		"GET /repos/sytue-com/unplan-es/environments":    {200, `{"environments":[{"name":"production"}]}`},
		"GET /repos/sytue-com/unplan-es/hooks":           {200, `[{"config":{"url":"https://h.example/x","content_type":"form","secret":"********"},"events":["push"],"active":true}]`},
		"GET /repos/sytue-com/unplan-es/actions/secrets": {200, `{"total_count":2,"secrets":[{"name":"A"},{"name":"B"}]}`},
		"GET /orgs/sytue-com/teams":                      {200, `[{"name":"Equipo","slug":"equipo","permission":"push"}]`},
	}
}

func lanzar(t *testing.T, rutas map[string]respuesta, args ...string) (*apiFalsa, int, string, string) {
	t.Helper()
	a := &apiFalsa{rutas: rutas, cuerpos: map[string]string{}}
	srv := httptest.NewServer(a)
	t.Cleanup(srv.Close)
	antes := apiGitHub
	apiGitHub = srv.URL
	t.Cleanup(func() { apiGitHub = antes })
	t.Setenv("SYTUE_GIT_URL", srv.URL+"/forja")
	t.Setenv("GH_TOKEN", "gh-falso")
	t.Setenv("SYTUEGIT_TOKEN", "sg-falso")
	var salida, errores bytes.Buffer
	codigo := ejecutar(args, &salida, &errores)
	return a, codigo, salida.String(), errores.String()
}

func TestSimulacionDeGitHubASytueGitNoEscribeNada(t *testing.T) {
	a, codigo, salida, errores := lanzar(t, githubConDatos(), "--repo", "unplan-es", "--direction", "gh2sg")
	if codigo != 0 || errores != "" {
		t.Fatalf("salió %d: %s", codigo, errores)
	}
	quiero := "GitHub → Sytue Git   unplan-es → unplan-es   (simulación)\n\n" +
		"  protección de ramas  1\n  entornos             1\n  webhooks             1\n" +
		"  equipos              1\n  secretos             2  (solo nombres; los valores no son legibles)\n" +
		"    · rama main: 2 revisiones, estados=True\n    · entorno production\n" +
		"    · secreto A — reponer a mano\n    · secreto B — reponer a mano\n" +
		"\n  simulación: no se ha cambiado nada. Añade --apply.\n"
	if salida != quiero {
		t.Errorf("salida:\n%s\nquiero:\n%s", salida, quiero)
	}
	for _, p := range a.pedido {
		if !strings.HasPrefix(p, "GET ") || !strings.HasSuffix(p, " Bearer gh-falso") {
			t.Errorf("la simulación pidió %s", p)
		}
	}
	if len(a.imprevis) > 0 {
		t.Errorf("peticiones no previstas: %v", a.imprevis)
	}
}

func TestAplicarEnSytueGitActualizaLaProteccionQueYaExiste(t *testing.T) {
	rutas := githubConDatos()
	rutas["POST /forja/api/v1/repos/sytue/one/branch_protections"] = respuesta{409, `{"message":"exists"}`}
	rutas["PATCH /forja/api/v1/repos/sytue/one/branch_protections/main"] = respuesta{200, `{}`}
	rutas["POST /forja/api/v1/repos/sytue/one/actions/variables/ENTORNO_PRODUCTION"] = respuesta{201, ``}
	rutas["POST /forja/api/v1/repos/sytue/one/hooks"] = respuesta{201, `{"id":1}`}
	a, codigo, salida, errores := lanzar(t, rutas, "--repo", "unplan-es", "--dest-repo", "one", "--direction", "gh2sg", "--apply")
	if codigo != 0 || errores != "" {
		t.Fatalf("salió %d: %s\n%s", codigo, errores, salida)
	}
	if !strings.HasSuffix(salida, "  secretos             2  (solo nombres; los valores no son legibles)\n"+
		"  ✓ protección main (200)\n  ✓ entorno production (201)\n  ✓ webhook https://h.example/x (201)\n"+
		"\n  Secretos a reponer a mano en el destino (sus valores no son\n"+
		"  legibles en el origen, ni por esta herramienta ni por ninguna):\n    A\n    B\n") {
		t.Errorf("salida:\n%s", salida)
	}
	if !strings.HasPrefix(salida, "GitHub → Sytue Git   unplan-es → one\n\n") {
		t.Errorf("cabecera: %q", strings.SplitN(salida, "\n", 2)[0])
	}
	quiero := map[string]string{
		"POST /forja/api/v1/repos/sytue/one/branch_protections": `{"branch_name":"main","enable_push":false,"required_approvals":2,` +
			`"dismiss_stale_approvals":true,"enable_status_check":true,"status_check_contexts":["ci"],` +
			`"require_signed_commits":true,"block_on_rejected_reviews":true}`,
		"POST /forja/api/v1/repos/sytue/one/actions/variables/ENTORNO_PRODUCTION": `{"value":"production"}`,
		"POST /forja/api/v1/repos/sytue/one/hooks": `{"type":"gitea","active":true,"events":["push"],` +
			`"config":{"url":"https://h.example/x","content_type":"form"}}`,
	}
	for clave, cuerpo := range quiero {
		if !jsonIgual(t, a.cuerpos[clave], cuerpo) {
			t.Errorf("%s:\n got %s\nquiero %s", clave, a.cuerpos[clave], cuerpo)
		}
	}
	if !jsonIgual(t, a.cuerpos["PATCH /forja/api/v1/repos/sytue/one/branch_protections/main"], quiero["POST /forja/api/v1/repos/sytue/one/branch_protections"]) {
		t.Error("el PATCH tras el 409 no lleva el mismo cuerpo que el POST")
	}
	for _, p := range a.pedido {
		if strings.Contains(p, "/forja/") != strings.HasSuffix(p, " token sg-falso") {
			t.Errorf("autorización cruzada: %s", p)
		}
	}
	if len(a.imprevis) > 0 {
		t.Errorf("peticiones no previstas: %v", a.imprevis)
	}
}

func TestAplicarEnGitHubCuentaLosFallos(t *testing.T) {
	rutas := map[string]respuesta{
		"GET /forja/api/v1/repos/sytue/one/branch_protections":   {200, `[{"rule_name":"main","required_approvals":0,"can_push":false,"enable_status_check":false}]`},
		"GET /forja/api/v1/repos/sytue/one/hooks":                {200, `[]`},
		"GET /forja/api/v1/repos/sytue/one/actions/secrets":      {200, `[{"name":"S"}]`},
		"GET /forja/api/v1/orgs/sytue/teams":                     {200, `[{"name":"Owners"}]`},
		"PUT /repos/sytue-com/sytueOne/branches/main/protection": {403, strings.Repeat("x", 500)},
	}
	a, codigo, salida, _ := lanzar(t, rutas, "--repo=one", "--dest-repo=sytueOne", "--direction=sg2gh", "--apply")
	if codigo != 1 {
		t.Fatalf("un fallo al aplicar tiene que salir 1, salió %d\n%s", codigo, salida)
	}
	if !strings.Contains(salida, "  ✗ protección main (403)\n") || !strings.HasSuffix(salida, "    S\n") {
		t.Errorf("salida:\n%s", salida)
	}
	quiero := `{"required_status_checks":null,"enforce_admins":true,"required_pull_request_reviews":null,` +
		`"restrictions":null,"allow_force_pushes":false,"allow_deletions":false}`
	if got := a.cuerpos["PUT /repos/sytue-com/sytueOne/branches/main/protection"]; !jsonIgual(t, got, quiero) {
		t.Errorf("cuerpo de la protección en GitHub:\n got %s\nquiero %s", got, quiero)
	}
}

func TestArgumentosYTokens(t *testing.T) {
	if _, codigo, _, errores := lanzar(t, nil, "--repo", "x"); codigo != 2 || !strings.Contains(errores, "--direction") {
		t.Errorf("sin --direction: %d %q", codigo, errores)
	}
	if _, codigo, _, _ := lanzar(t, nil, "--repo", "x", "--direction", "gh2gh"); codigo != 2 {
		t.Errorf("dirección inválida: %d", codigo)
	}
	t.Setenv("GITHUB_TOKEN", "")
	a := &apiFalsa{cuerpos: map[string]string{}}
	srv := httptest.NewServer(a)
	defer srv.Close()
	t.Setenv("GH_TOKEN", "")
	t.Setenv("SYTUEGIT_TOKEN", "sg")
	var salida, errores bytes.Buffer
	if codigo := ejecutar([]string{"--repo", "x", "--direction", "gh2sg"}, &salida, &errores); codigo != 1 ||
		errores.String() != "faltan GH_TOKEN y SYTUEGIT_TOKEN en el entorno\n" {
		t.Errorf("sin token: %d %q", codigo, errores.String())
	}
}

func jsonIgual(t *testing.T, a, b string) bool {
	t.Helper()
	var x, y any
	if json.Unmarshal([]byte(a), &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		return false
	}
	xa, _ := json.Marshal(x)
	ya, _ := json.Marshal(y)
	return bytes.Equal(xa, ya)
}
