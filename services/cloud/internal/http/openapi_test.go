// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cloudhttp

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"go.yaml.in/yaml/v3"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	cloud "git.sytue.eu/sytue/one/services/cloud"
	"git.sytue.eu/sytue/one/services/cloud/internal/config"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/service"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// TestOpenAPISpecEmbebida comprueba que el contrato viaja DENTRO del binario y no
// es un fichero que se pueda quedar fuera de la imagen: si el embed fallara, la
// spec quedaría vacía y el endpoint serviría un documento inútil sin avisar.
func TestOpenAPISpecEmbebida(t *testing.T) {
	if len(cloud.OpenAPISpec) == 0 {
		t.Fatal("la spec embebida está vacía")
	}
	head := string(cloud.OpenAPISpec[:min(200, len(cloud.OpenAPISpec))])
	if !strings.Contains(head, "openapi:") {
		t.Errorf("no parece un documento OpenAPI; empieza por: %q", head)
	}
	// El contrato tiene que describir rutas: una spec sin `paths` no genera SDK.
	if !strings.Contains(string(cloud.OpenAPISpec), "paths:") {
		t.Error("la spec no declara `paths`")
	}

	// Y tiene que PARSEAR. Buscar «paths:» dentro del texto no comprueba nada de
	// la estructura: el contrato estuvo publicado semanas siendo YAML inválido
	// —la definición de un campo pegada dentro de un bloque `example:`— y este
	// test seguía en verde, porque las dos cadenas de arriba estaban donde debían.
	// Quien lo carga (Swagger UI, redocly, un generador de SDK) no busca cadenas:
	// lo parsea, y se encontraba un error de sintaxis.
	var doc struct {
		Paths map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(cloud.OpenAPISpec, &doc); err != nil {
		t.Fatalf("la spec embebida no es YAML válido: %v", err)
	}
	if len(doc.Paths) == 0 {
		t.Error("la spec parsea pero no declara ni una ruta")
	}
}

func TestServeOpenAPI(t *testing.T) {
	h := &Handlers{}
	rec := httptest.NewRecorder()
	h.ServeOpenAPI(rec, httptest.NewRequest(http.MethodGet, "/openapi.yaml", http.NoBody))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quiero 200", rec.Code)
	}
	if ct := rec.Header().Get("content-type"); !strings.HasPrefix(ct, "application/yaml") {
		t.Errorf("content-type = %q, quiero application/yaml", ct)
	}
	// Cacheable y PÚBLICO: lo consumen generadores de SDK sin credenciales.
	if cc := rec.Header().Get("cache-control"); !strings.Contains(cc, "public") {
		t.Errorf("cache-control = %q, quiero que sea público", cc)
	}
	if rec.Body.Len() != len(cloud.OpenAPISpec) {
		t.Errorf("se sirvieron %d bytes de %d", rec.Body.Len(), len(cloud.OpenAPISpec))
	}
}

// TestElContratoYElRouterDicenLoMismo recorre las dos listas de rutas y las compara en los
// dos sentidos. Con una sola no basta: había rutas que el contrato no contaba y quien
// programa contra la API no podía saber que existen, y al revés promete lo que da 404.
func TestElContratoYElRouterDicenLoMismo(t *testing.T) {
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(cloud.OpenAPISpec, &doc); err != nil {
		t.Fatal(err)
	}
	spec := map[string]bool{}
	for path, item := range doc.Paths {
		// Lo que vive fuera de /api/v1 lo dice con su propio `servers`.
		full := "/api/v1" + path
		if item["servers"] != nil {
			full = path
		}
		for _, m := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			if item[strings.ToLower(m)] != nil {
				spec[m+" "+full] = true
			}
		}
	}

	svc := service.New(config.Config{}, store.New(nil), nil, nil, nil)
	routes, ok := NewRouter(Deps{Service: svc, Verifier: &authn.Verifier{}}).(chi.Routes)
	if !ok {
		t.Fatal("el router ya no se puede recorrer")
	}
	router := map[string]bool{}
	err := chi.Walk(routes, func(m, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		// Las sondas de salud y las métricas son de la plataforma, no de esta API.
		if !strings.HasPrefix(route, "/health") && route != "/ready" && route != "/readyz" && route != "/livez" && route != "/metrics" && route != "/version" {
			router[m+" "+route] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for r := range router {
		if !spec[r] {
			t.Errorf("%s existe y openapi.yaml no la cuenta", r)
		}
	}
	for r := range spec {
		if !router[r] {
			t.Errorf("openapi.yaml promete %s y el router no la tiene", r)
		}
	}
}

// TestElContratoDescribeLosCamposQueSeMandan compara, tipo a tipo, los campos JSON que
// serializa el código con los que declara el contrato.
func TestElContratoDescribeLosCamposQueSeMandan(t *testing.T) {
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]any `yaml:"properties"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(cloud.OpenAPISpec, &doc); err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]any{
		"Organization": domain.Organization{}, "Project": projectWithSecret{}, "HTTPRules": domain.HTTPRules{},
		"Build": domain.Build{}, "Deployment": domain.Deployment{},
		"Domain": domain.Domain{}, "DomainCheck": domain.DomainCheck{}, "UptimeCheck": domain.UptimeCheck{},
		"AlertPolicy": domain.AlertPolicy{}, "EnvVar": domain.EnvVar{}, "ManagedService": domain.ManagedService{},
		"UsageRecord": domain.UsageRecord{}, "APIToken": domain.APIToken{}, "Membership": domain.Membership{},
		"MemberInvitation": domain.MemberInvitation{}, "Invoice": domain.Invoice{}, "InvoiceLine": domain.InvoiceLine{},
		"BillingAccount": domain.BillingAccount{}, "SizingAdvice": domain.SizingAdvice{}, "CohortStat": domain.CohortStat{},
		"InstanceSize": domain.InstanceSize{}, "LogLine": domain.LogLine{}, "ProjectMetrics": service.ProjectMetrics{},
		"HealthProbeReport": service.HealthProbeReport{}, "StorageObject": service.StorageObject{}, "StorageInfo": service.StorageInfo{},
		"DbColumn": service.DbColumn{}, "DbTable": service.DbTable{}, "DbRows": service.DbRows{},
		"DbApiInfo": service.DbAPIInfo{}, "SqlResult": service.SQLResult{}, "Backup": service.Backup{},
	} {
		schema, ok := doc.Components.Schemas[name]
		if !ok {
			t.Errorf("falta el esquema %s", name)
			continue
		}
		sent := map[string]bool{}
		for _, f := range reflect.VisibleFields(reflect.TypeOf(v)) {
			if tag, _, _ := strings.Cut(f.Tag.Get("json"), ","); tag != "-" && tag != "" {
				sent[tag] = true
				if schema.Properties[tag] == nil {
					t.Errorf("%s manda %q y el contrato no lo dice", name, tag)
				}
			}
		}
		for p := range schema.Properties {
			if !sent[p] {
				t.Errorf("%s: el contrato promete %q y no se manda", name, p)
			}
		}
	}
}
