// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package provider

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// core plays Terraform's part for ONE resource: it proposes, plans, applies and refreshes
// against the real provider server, and checks what Terraform checks —that the applied
// state is what the plan promised—. It needs no terraform binary and no network.
type core struct {
	t        *testing.T
	srv      tfprotov6.ProviderServer
	name     string
	typ      tftypes.Object
	computed map[string]bool
	state    tftypes.Value
}

func newCore(t *testing.T, name string, api http.Handler) *core {
	t.Helper()
	web := httptest.NewServer(api)
	t.Cleanup(web.Close)
	srv, err := providerserver.NewProtocol6WithError(New("test")())()
	if err != nil {
		t.Fatal(err)
	}
	schemas, err := srv.GetProviderSchema(t.Context(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	c := &core{t: t, srv: srv, name: name, computed: map[string]bool{}}
	pt := schemas.Provider.ValueType()
	conf, err := srv.ConfigureProvider(t.Context(), &tfprotov6.ConfigureProviderRequest{Config: c.wire(pt, tftypes.NewValue(pt, map[string]tftypes.Value{
		"endpoint": tftypes.NewValue(tftypes.String, web.URL), "token": tftypes.NewValue(tftypes.String, "scl_test"),
	}))})
	c.ok(err, conf.Diagnostics)
	block := schemas.ResourceSchemas[name].Block
	c.typ = block.ValueType().(tftypes.Object)
	for _, a := range block.Attributes {
		c.computed[a.Name] = a.Computed
	}
	c.state = tftypes.NewValue(c.typ, nil)
	return c
}

func (c *core) wire(typ tftypes.Type, v tftypes.Value) *tfprotov6.DynamicValue {
	c.t.Helper()
	d, err := tfprotov6.NewDynamicValue(typ, v)
	if err != nil {
		c.t.Fatal(err)
	}
	return &d
}

func (c *core) ok(err error, diags []*tfprotov6.Diagnostic) {
	c.t.Helper()
	if err != nil {
		c.t.Fatal(err)
	}
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			c.t.Fatalf("%s: %s", d.Summary, d.Detail)
		}
	}
}

func (c *core) attrs(v tftypes.Value) map[string]tftypes.Value {
	c.t.Helper()
	out := map[string]tftypes.Value{}
	if v.IsNull() {
		return out
	}
	if err := v.As(&out); err != nil {
		c.t.Fatal(err)
	}
	return out
}

func (c *core) value(typ tftypes.Type, v any) tftypes.Value {
	if m, ok := v.(map[string]string); ok {
		mv := map[string]tftypes.Value{}
		for k, s := range m {
			mv[k] = tftypes.NewValue(tftypes.String, s)
		}
		return tftypes.NewValue(typ, mv)
	}
	return tftypes.NewValue(typ, v)
}

// plan returns the planned state and the attributes that force a replacement.
func (c *core) plan(conf map[string]any) (tftypes.Value, *tfprotov6.PlanResourceChangeResponse, map[string]tftypes.Value) {
	c.t.Helper()
	cfg, proposed, prior := map[string]tftypes.Value{}, map[string]tftypes.Value{}, c.attrs(c.state)
	for n, typ := range c.typ.AttributeTypes {
		cfg[n] = c.value(typ, conf[n])
		proposed[n] = cfg[n]
		if old, ok := prior[n]; ok && cfg[n].IsNull() && c.computed[n] {
			proposed[n] = old
		}
	}
	config := tftypes.NewValue(c.typ, cfg)
	resp, err := c.srv.PlanResourceChange(c.t.Context(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: c.name, PriorState: c.wire(c.typ, c.state), Config: c.wire(c.typ, config),
		ProposedNewState: c.wire(c.typ, tftypes.NewValue(c.typ, proposed)),
	})
	c.ok(err, resp.Diagnostics)
	planned, err := resp.PlannedState.Unmarshal(c.typ)
	if err != nil {
		c.t.Fatal(err)
	}
	return planned, resp, cfg
}

// replaces says which attributes make this configuration destroy what there is.
func (c *core) replaces(conf map[string]any) []string {
	c.t.Helper()
	_, resp, _ := c.plan(conf)
	var out []string
	for _, p := range resp.RequiresReplace {
		out = append(out, p.String())
	}
	return out
}

// noChanges fails unless planning conf again finds nothing to do.
func (c *core) noChanges(conf map[string]any) {
	c.t.Helper()
	planned, _, _ := c.plan(conf)
	if !planned.Equal(c.state) {
		diff, _ := c.state.Diff(planned)
		c.t.Errorf("a second plan wants to change %v", diff)
	}
}

func (c *core) apply(conf map[string]any) {
	c.t.Helper()
	planned, resp, cfg := c.plan(conf)
	out, err := c.srv.ApplyResourceChange(c.t.Context(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: c.name, PriorState: c.wire(c.typ, c.state), PlannedState: resp.PlannedState,
		Config: c.wire(c.typ, tftypes.NewValue(c.typ, cfg)), PlannedPrivate: resp.PlannedPrivate,
	})
	c.ok(err, out.Diagnostics)
	c.state, err = out.NewState.Unmarshal(c.typ)
	if err != nil {
		c.t.Fatal(err)
	}
	got := c.attrs(c.state)
	for n, v := range c.attrs(planned) {
		if v.IsFullyKnown() && !v.Equal(got[n]) {
			c.t.Errorf("inconsistent result after apply: %s was planned as %s and is %s", n, v, got[n])
		}
	}
}

func (c *core) refresh() {
	c.t.Helper()
	out, err := c.srv.ReadResource(c.t.Context(), &tfprotov6.ReadResourceRequest{TypeName: c.name, CurrentState: c.wire(c.typ, c.state)})
	c.ok(err, out.Diagnostics)
	if c.state, err = out.NewState.Unmarshal(c.typ); err != nil {
		c.t.Fatal(err)
	}
}

func (c *core) destroy() {
	c.t.Helper()
	null := tftypes.NewValue(c.typ, nil)
	out, err := c.srv.ApplyResourceChange(c.t.Context(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: c.name, PriorState: c.wire(c.typ, c.state), PlannedState: c.wire(c.typ, null), Config: c.wire(c.typ, null),
	})
	c.ok(err, out.Diagnostics)
	c.state = null
}

func (c *core) str(attr string) string {
	c.t.Helper()
	var s string
	if err := c.attrs(c.state)[attr].As(&s); err != nil {
		c.t.Fatal(err)
	}
	return s
}

func body(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	m := map[string]any{}
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		t.Error(err)
	}
	return m
}

func send(w http.ResponseWriter, v any) { _ = json.NewEncoder(w).Encode(v) }

// Creating a database, waiting until it is ready and planning again leaves it alone, and
// changing its settings updates it in place. It used to destroy it: the config comes back
// with what provisioning wrote, and that looked like a change.
func TestADatabaseIsNotDestroyedByTheNextPlan(t *testing.T) {
	svc := map[string]any{}
	conf := map[string]string{}
	var patched map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/projects/p1/services", func(w http.ResponseWriter, r *http.Request) {
		in := body(t, r)
		for k, v := range in["config"].(map[string]any) {
			conf[k] = v.(string)
		}
		svc = map[string]any{"id": "s1", "project_id": "p1", "kind": in["kind"], "name": "postgres", "status": "provisioning", "config": conf}
		send(w, svc)
	})
	mux.HandleFunc("GET /api/v1/services/s1", func(w http.ResponseWriter, _ *http.Request) { send(w, svc) })
	mux.HandleFunc("PATCH /api/v1/services/s1", func(w http.ResponseWriter, r *http.Request) {
		patched = body(t, r)
		for k, v := range patched["config"].(map[string]any) {
			conf[k] = v.(string)
		}
		svc["name"] = patched["name"]
		send(w, svc)
	})
	c := newCore(t, "sytuecloud_managed_service", mux)
	db := map[string]any{"project_id": "p1", "kind": "postgres", "config": map[string]string{"backup_schedule": "30 3 * * *", "public_rest": "true"}}
	c.apply(db)
	conf["host"], conf["rest_url"], svc["status"] = "db.tenant-acme.svc", "https://rest.ejemplo.eu", "ready"
	c.refresh()
	if r := c.replaces(db); len(r) > 0 {
		t.Fatalf("the next plan destroys the database: %v", r)
	}
	if got := c.str("status"); got != "ready" {
		t.Errorf("status = %q", got)
	}

	db["name"], db["config"] = "principal", map[string]string{"backup_schedule": "0 4 * * *"}
	if r := c.replaces(db); len(r) > 0 {
		t.Fatalf("a new name or schedule destroys the database: %v", r)
	}
	c.apply(db)
	want := map[string]any{"backup_schedule": "0 4 * * *", "public_rest": ""}
	if got := patched["config"].(map[string]any); !maps.Equal(got, want) || patched["name"] != "principal" {
		t.Errorf("PATCH = %v", patched)
	}
	c.refresh()
	c.noChanges(db)
	db["kind"] = "storage"
	if r := c.replaces(db); len(r) != 1 {
		t.Errorf("another kind is another service: %v", r)
	}
}

// Renaming a project renames it. Without a git_provider in the configuration, any change
// planned destroying the project, with its databases and its domains.
func TestAProjectIsNotDestroyedByARename(t *testing.T) {
	proj := map[string]string{}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/projects", func(w http.ResponseWriter, r *http.Request) {
		proj = map[string]string{"id": "p1", "git_provider": "git", "production_ref": "main", "framework": "auto"}
		for k, v := range body(t, r) {
			proj[k] = v.(string)
		}
		send(w, proj)
	})
	mux.HandleFunc("GET /api/v1/projects/p1", func(w http.ResponseWriter, _ *http.Request) { send(w, proj) })
	mux.HandleFunc("PATCH /api/v1/projects/p1", func(w http.ResponseWriter, r *http.Request) {
		for k, v := range body(t, r) {
			proj[k] = v.(string)
		}
		send(w, proj)
	})
	c := newCore(t, "sytuecloud_project", mux)
	conf := map[string]any{"slug": "blog", "name": "Blog", "build_command": "npm run build"}
	c.apply(conf)
	c.refresh()
	c.noChanges(conf)
	conf["name"], conf["build_command"] = "El blog", ""
	if r := c.replaces(conf); len(r) > 0 {
		t.Fatalf("a new name destroys the project: %v", r)
	}
	c.apply(conf)
	if proj["name"] != "El blog" || proj["build_command"] != "" || proj["production_ref"] != "main" {
		t.Errorf("after the update: %v", proj)
	}
}

// The same key with a value per scope is two variables: each resource reads and deletes its own.
func TestAVariablePerScopeIsItsOwn(t *testing.T) {
	type env struct {
		ID       string `json:"id"`
		Key      string `json:"key"`
		Value    string `json:"value"`
		IsSecret bool   `json:"is_secret"`
		Scope    string `json:"scope"`
	}
	list := []env{{ID: "e-all", Key: "API_URL", Value: "https://api.ejemplo.eu", Scope: "all"}}
	var deleted []string
	gone := false
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v1/projects/p1/env", func(w http.ResponseWriter, r *http.Request) {
		var in env
		_ = json.NewDecoder(r.Body).Decode(&in)
		in.ID = "e-" + in.Scope
		list = append(slices.DeleteFunc(list, func(e env) bool { return e.ID == in.ID }), in)
		send(w, in)
	})
	mux.HandleFunc("GET /api/v1/projects/p1/env", func(w http.ResponseWriter, _ *http.Request) {
		if gone {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		send(w, map[string]any{"env": list})
	})
	mux.HandleFunc("DELETE /api/v1/env/{id}", func(w http.ResponseWriter, r *http.Request) {
		deleted = append(deleted, r.PathValue("id"))
		w.WriteHeader(http.StatusNoContent)
	})
	c := newCore(t, "sytuecloud_env_var", mux)
	conf := map[string]any{"project_id": "p1", "key": "API_URL", "value": "https://pruebas.ejemplo.eu", "scope": "preview"}
	c.apply(conf)
	c.refresh()
	c.noChanges(conf)
	if c.str("id") != "e-preview" || !strings.Contains(c.str("value"), "pruebas") {
		t.Errorf("after a refresh: %s = %s", c.str("id"), c.str("value"))
	}
	conf["scope"] = "production"
	if r := c.replaces(conf); len(r) != 1 {
		t.Errorf("another scope is another variable: %v", r)
	}
	c.destroy()
	if !slices.Equal(deleted, []string{"e-preview"}) {
		t.Errorf("deleted %v", deleted)
	}

	c.apply(map[string]any{"project_id": "p1", "key": "API_URL", "value": "x"})
	if got := c.str("scope"); got != "all" {
		t.Errorf("scope = %q", got)
	}
	gone = true // someone deleted the project from the dashboard
	c.refresh()
	if !c.state.IsNull() {
		t.Error("the variable of a project that no longer exists is still in the state")
	}
}
