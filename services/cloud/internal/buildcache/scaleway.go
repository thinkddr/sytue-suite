// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package buildcache

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Scaleway es la API REST de Scaleway que usa la caché (Account v3, Registry v1 e IAM
// v1alpha1), escrita a mano con net/http como el cliente IAM del controller: la auth es la
// cabecera X-Auth-Token con la secret key de plataforma, que tiene derecho IAM.
type Scaleway struct {
	base   string // https://api.scaleway.com
	region string // fr-par
	token  string
	orgID  string
	hc     *http.Client
}

// NewScaleway construye el cliente. base es la raíz de la API (`https://api.scaleway.com`).
func NewScaleway(base, region, token, orgID string) *Scaleway {
	return &Scaleway{
		base: strings.TrimRight(base, "/"), region: region, token: token, orgID: orgID,
		hc: &http.Client{Timeout: 15 * time.Second},
	}
}

var _ API = (*Scaleway)(nil)

// do ejecuta una petición JSON. body/out nil se omiten.
func (c *Scaleway) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("buildcache: marshal: %w", err)
		}
		rdr = bytes.NewReader(b)
	}
	u := c.base + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return fmt.Errorf("buildcache: petición: %w", err)
	}
	req.Header.Set("X-Auth-Token", c.token) // nunca en logs
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("buildcache: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("buildcache: %s %s: status %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("buildcache: decode: %w", err)
		}
	}
	return nil
}

type conNombre struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Endpoint string `json:"endpoint,omitempty"`
	// Status es el de un espacio de nombres del registry (`deleting` mientras Scaleway
	// lo borra en segundo plano).
	Status string `json:"status,omitempty"`
}

// porNombre es el de nombre EXACTO de una lista (los filtros `name` de Scaleway son de
// coincidencia parcial).
func porNombre(l []conNombre, name string) (conNombre, bool) {
	for _, x := range l {
		if x.Name == name {
			return x, true
		}
	}
	return conNombre{}, false
}

// BuscarProyecto implementa API.
func (c *Scaleway) BuscarProyecto(ctx context.Context, name string) (string, bool, error) {
	var list struct {
		Projects []conNombre `json:"projects"`
	}
	q := url.Values{"organization_id": {c.orgID}, "name": {name}, "page_size": {"100"}}
	if err := c.do(ctx, http.MethodGet, "/account/v3/projects", q, nil, &list); err != nil {
		return "", false, err
	}
	p, ok := porNombre(list.Projects, name)
	return p.ID, ok, nil
}

// EnsureProject implementa API.
func (c *Scaleway) EnsureProject(ctx context.Context, name string) (string, error) {
	if id, ok, err := c.BuscarProyecto(ctx, name); err != nil || ok {
		return id, err
	}
	var p conNombre
	body := map[string]string{"name": name, "organization_id": c.orgID, "description": "Sytue Cloud: caché de builds de un tenant"}
	if err := c.do(ctx, http.MethodPost, "/account/v3/projects", nil, body, &p); err != nil {
		return "", err
	}
	if p.ID == "" {
		return "", fmt.Errorf("buildcache: proyecto creado sin id")
	}
	return p.ID, nil
}

func (c *Scaleway) rutaEspacios() string {
	return "/registry/v1/regions/" + url.PathEscape(c.region) + "/namespaces"
}

// buscarEspacio es el espacio de nombres name del proyecto, si existe.
func (c *Scaleway) buscarEspacio(ctx context.Context, projectID, name string) (conNombre, bool, error) {
	var list struct {
		Namespaces []conNombre `json:"namespaces"`
	}
	q := url.Values{"project_id": {projectID}, "name": {name}, "page_size": {"100"}}
	if err := c.do(ctx, http.MethodGet, c.rutaEspacios(), q, nil, &list); err != nil {
		return conNombre{}, false, err
	}
	ns, ok := porNombre(list.Namespaces, name)
	return ns, ok, nil
}

// EnsureRegistryNamespace implementa API. El espacio de nombres es PRIVADO.
func (c *Scaleway) EnsureRegistryNamespace(ctx context.Context, projectID, name string) (string, error) {
	ruta := c.rutaEspacios()
	if ns, ok, err := c.buscarEspacio(ctx, projectID, name); err != nil || ok {
		return ns.Endpoint, err
	}
	var ns conNombre
	body := map[string]any{"name": name, "project_id": projectID, "is_public": false, "description": "Sytue Cloud: caché de builds"}
	if err := c.do(ctx, http.MethodPost, ruta, nil, body, &ns); err != nil {
		return "", err
	}
	if ns.Endpoint == "" {
		return "", fmt.Errorf("buildcache: espacio de nombres creado sin endpoint")
	}
	return ns.Endpoint, nil
}

// buscarApplication es el id de la application IAM llamada name, si existe.
func (c *Scaleway) buscarApplication(ctx context.Context, name string) (string, bool, error) {
	var list struct {
		Applications []conNombre `json:"applications"`
	}
	q := url.Values{"organization_id": {c.orgID}, "name": {name}, "page_size": {"100"}}
	if err := c.do(ctx, http.MethodGet, "/iam/v1alpha1/applications", q, nil, &list); err != nil {
		return "", false, err
	}
	a, ok := porNombre(list.Applications, name)
	return a.ID, ok, nil
}

// EnsureApplication implementa API.
func (c *Scaleway) EnsureApplication(ctx context.Context, name string) (string, error) {
	if id, ok, err := c.buscarApplication(ctx, name); err != nil || ok {
		return id, err
	}
	var a conNombre
	body := map[string]string{"name": name, "organization_id": c.orgID, "description": "Sytue Cloud: credencial de la caché de builds de un tenant"}
	if err := c.do(ctx, http.MethodPost, "/iam/v1alpha1/applications", nil, body, &a); err != nil {
		return "", err
	}
	if a.ID == "" {
		return "", fmt.Errorf("buildcache: application creada sin id")
	}
	return a.ID, nil
}

// EnsureProjectPolicy implementa API: una sola regla, con `project_ids` y nunca con
// `organization_id`, que es lo que acota la key al proyecto de caché.
func (c *Scaleway) EnsureProjectPolicy(ctx context.Context, name, appID, projectID, permissionSet string) error {
	var list struct {
		Policies []conNombre `json:"policies"`
	}
	q := url.Values{"organization_id": {c.orgID}, "application_ids": {appID}, "page_size": {"100"}}
	if err := c.do(ctx, http.MethodGet, "/iam/v1alpha1/policies", q, nil, &list); err != nil {
		return err
	}
	if _, ok := porNombre(list.Policies, name); ok {
		return nil
	}
	body := map[string]any{
		"name": name, "organization_id": c.orgID, "application_id": appID,
		"description": "Sytue Cloud: solo el registry del proyecto de caché del tenant",
		"rules":       []map[string]any{{"permission_set_names": []string{permissionSet}, "project_ids": []string{projectID}}},
	}
	return c.do(ctx, http.MethodPost, "/iam/v1alpha1/policies", nil, body, nil)
}

// borrarKeys borra las API keys de la application.
func (c *Scaleway) borrarKeys(ctx context.Context, appID string) error {
	var list struct {
		APIKeys []struct {
			AccessKey string `json:"access_key"`
		} `json:"api_keys"`
	}
	if err := c.do(ctx, http.MethodGet, "/iam/v1alpha1/api-keys", url.Values{"application_id": {appID}, "page_size": {"100"}}, nil, &list); err != nil {
		return err
	}
	for _, k := range list.APIKeys {
		if k.AccessKey == "" {
			continue
		}
		if err := c.do(ctx, http.MethodDelete, "/iam/v1alpha1/api-keys/"+url.PathEscape(k.AccessKey), nil, nil, nil); err != nil {
			return err
		}
	}
	return nil
}

// RotateAPIKey implementa API: borra las keys de la application y acuña una.
func (c *Scaleway) RotateAPIKey(ctx context.Context, appID string) (string, string, error) {
	if err := c.borrarKeys(ctx, appID); err != nil {
		return "", "", err
	}
	var key struct {
		AccessKey string `json:"access_key"`
		SecretKey string `json:"secret_key"`
	}
	body := map[string]string{"application_id": appID, "description": "Sytue Cloud: caché de builds"}
	if err := c.do(ctx, http.MethodPost, "/iam/v1alpha1/api-keys", nil, body, &key); err != nil {
		return "", "", err
	}
	if key.AccessKey == "" || key.SecretKey == "" {
		return "", "", fmt.Errorf("buildcache: api-key sin access/secret")
	}
	return key.AccessKey, key.SecretKey, nil
}

// BorrarApplication implementa API: las keys y las políticas ANTES que la
// application, sin fiarse de un borrado en cascada (como scwIAMClient con las de los
// buckets): una key que sobreviviera seguiría abriendo la caché.
func (c *Scaleway) BorrarApplication(ctx context.Context, name string) error {
	appID, ok, err := c.buscarApplication(ctx, name)
	if err != nil || !ok {
		return err
	}
	if err := c.borrarKeys(ctx, appID); err != nil {
		return err
	}
	var list struct {
		Policies []conNombre `json:"policies"`
	}
	q := url.Values{"organization_id": {c.orgID}, "application_ids": {appID}, "page_size": {"100"}}
	if err := c.do(ctx, http.MethodGet, "/iam/v1alpha1/policies", q, nil, &list); err != nil {
		return err
	}
	for _, pol := range list.Policies {
		if pol.ID == "" {
			continue
		}
		if err := c.do(ctx, http.MethodDelete, "/iam/v1alpha1/policies/"+url.PathEscape(pol.ID), nil, nil, nil); err != nil {
			return err
		}
	}
	return c.do(ctx, http.MethodDelete, "/iam/v1alpha1/applications/"+url.PathEscape(appID), nil, nil, nil)
}

// BorrarEspacioDeNombres implementa API. Uno que Scaleway ya está borrando no se pide
// otra vez: su DELETE fallaría mientras tanto.
func (c *Scaleway) BorrarEspacioDeNombres(ctx context.Context, projectID, name string) error {
	ns, ok, err := c.buscarEspacio(ctx, projectID, name)
	if err != nil || !ok || ns.Status == "deleting" {
		return err
	}
	return c.do(ctx, http.MethodDelete, c.rutaEspacios()+"/"+url.PathEscape(ns.ID), nil, nil, nil)
}

// BorrarEtiqueta implementa API: busca el espacio de nombres, la imagen y la etiqueta por
// su nombre EXACTO y borra la etiqueta. Sin `force`: si otra etiqueta comparte su digest,
// Scaleway la rechaza y no se lleva por delante la otra.
func (c *Scaleway) BorrarEtiqueta(ctx context.Context, projectID, espacio, imagen, etiqueta string) error {
	ns, ok, err := c.buscarEspacio(ctx, projectID, espacio)
	if err != nil || !ok {
		return err
	}
	region := "/registry/v1/regions/" + url.PathEscape(c.region)
	var imagenes struct {
		Images []conNombre `json:"images"`
	}
	q := url.Values{"namespace_id": {ns.ID}, "name": {imagen}, "page_size": {"100"}}
	if err := c.do(ctx, http.MethodGet, region+"/images", q, nil, &imagenes); err != nil {
		return err
	}
	img, ok := porNombre(imagenes.Images, imagen)
	if !ok {
		return nil
	}
	var etiquetas struct {
		Tags []conNombre `json:"tags"`
	}
	q = url.Values{"name": {etiqueta}, "page_size": {"100"}}
	if err := c.do(ctx, http.MethodGet, region+"/images/"+url.PathEscape(img.ID)+"/tags", q, nil, &etiquetas); err != nil {
		return err
	}
	tag, ok := porNombre(etiquetas.Tags, etiqueta)
	if !ok {
		return nil
	}
	return c.do(ctx, http.MethodDelete, region+"/tags/"+url.PathEscape(tag.ID), nil, nil, nil)
}

// BorrarProyecto implementa API.
func (c *Scaleway) BorrarProyecto(ctx context.Context, projectID string) error {
	return c.do(ctx, http.MethodDelete, "/account/v3/projects/"+url.PathEscape(projectID), nil, nil, nil)
}
