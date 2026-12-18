// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package buildcache acuña, por tenant, la credencial del Container Registry ACOTADA a la
// imagen de caché de sus builds.
//
// La caché de capas de una build tiene que vivir en un registry y la escribe el contenedor
// que ejecuta el código del tenant (el RUN de su Dockerfile): ahí no puede ir la
// credencial de push de la plataforma (registry-cred), que alcanza los repositorios de
// TODOS los tenants. Hasta ahora la caché iba en línea dentro de la propia imagen
// (`--export-cache=type=inline`) y nada se reutilizaba de una build a otra sin pedir la
// imagen anterior con la credencial de plataforma.
//
// El alcance en Scaleway: los permission sets de IAM se acotan a un PROYECTO, nunca a un
// espacio de nombres del registry ni a una imagen. Así que cada tenant tiene su proyecto
// de caché (`sytue-cloud-cache-<tenant>`) con un único espacio de nombres privado
// (`sytue-cache-<tenant>`), y una application IAM con una política de
// `ContainerRegistryFullAccess` SOLO sobre ese proyecto: su API key empuja y lee la caché
// del tenant y nada más. Se guarda como Secret `kubernetes.io/dockerconfigjson` en el
// namespace de builds y se monta en el contenedor de build de ese tenant.
//
// Idempotente: proyecto, espacio de nombres, application y política se buscan antes de
// crearse, y la API key solo se acuña (rotando la anterior) si el Secret no existe. Sin
// IAM configurado no hay caché por registry (fail-closed): la build sigue con la caché en
// línea de siempre, nunca con una credencial más ancha.
package buildcache

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// PermisoRegistry es el permission set de Scaleway IAM que lleva la política: lectura y
// escritura del registry, acotada por la regla al proyecto de caché del tenant.
const PermisoRegistry = "ContainerRegistryFullAccess"

// usuarioRegistry es el usuario del registry de Scaleway con una API key: la contraseña es
// su secret key.
const usuarioRegistry = "nologin"

// API es lo que la caché necesita de Scaleway: proyectos (Account), espacios de nombres
// del registry (Registry) y applications, políticas y API keys (IAM). Un fake la
// implementa en tests: no hace falta un Scaleway vivo.
type API interface {
	// EnsureProject busca o crea el proyecto llamado name y devuelve su id.
	EnsureProject(ctx context.Context, name string) (projectID string, err error)
	// EnsureRegistryNamespace busca o crea, PRIVADO, el espacio de nombres name del
	// proyecto y devuelve su endpoint (`rg.<región>.scw.cloud/<name>`).
	EnsureRegistryNamespace(ctx context.Context, projectID, name string) (endpoint string, err error)
	// EnsureApplication busca o crea la application IAM llamada name.
	EnsureApplication(ctx context.Context, name string) (appID string, err error)
	// EnsureProjectPolicy busca o crea la política name de la application con UNA regla:
	// el permission set dado, solo sobre el proyecto. Nunca de organización.
	EnsureProjectPolicy(ctx context.Context, name, appID, projectID, permissionSet string) error
	// RotateAPIKey borra las API keys de la application y acuña una nueva.
	RotateAPIKey(ctx context.Context, appID string) (accessKey, secretKey string, err error)

	// Lo que usa Retirar. Ninguno falla por lo que ya no existe.

	// BuscarProyecto dice si existe el proyecto llamado name, sin crearlo.
	BuscarProyecto(ctx context.Context, name string) (projectID string, ok bool, err error)
	// BorrarApplication borra la application IAM llamada name con sus keys y sus políticas.
	BorrarApplication(ctx context.Context, name string) error
	// BorrarEspacioDeNombres borra el espacio de nombres name del proyecto y, con él,
	// sus imágenes. Scaleway lo hace en segundo plano.
	BorrarEspacioDeNombres(ctx context.Context, projectID, name string) error
	// BorrarProyecto borra el proyecto; Scaleway lo rechaza mientras le quede algo.
	BorrarProyecto(ctx context.Context, projectID string) error

	// BorrarEtiqueta borra la etiqueta `etiqueta` de la imagen `imagen` del espacio de
	// nombres `espacio` del proyecto. Lo usa BorrarIntermedia; no falla por lo que ya no
	// existe.
	BorrarEtiqueta(ctx context.Context, projectID, espacio, imagen, etiqueta string) error
}

// Secretos es dónde se guarda la credencial: el Secret del namespace de builds.
type Secretos interface {
	Existe(ctx context.Context, name string) (bool, error)
	Guardar(ctx context.Context, name, tenant string, dockerConfigJSON []byte) error
	// Borrar quita el Secret; uno que no existe no es un error.
	Borrar(ctx context.Context, name string) error
}

// Destino es la caché de un tenant: el Secret con su credencial y el repositorio
// (`rg.fr-par.scw.cloud/sytue-cache-acme`) donde van sus imágenes de caché.
type Destino struct {
	Secret      string
	Repositorio string
}

// Imagen es la referencia de la imagen de caché de la app `imagen` (el nombre del
// repositorio de la app, sin registry ni tag) para el motor `tag` (`buildkit`).
func (d Destino) Imagen(imagen, tag string) string {
	return d.Repositorio + "/" + imagen + ":" + tag
}

// Provisioner acuña y guarda las credenciales de caché.
type Provisioner struct {
	api API
	sec Secretos
	// registry es el host del registry (`rg.fr-par.scw.cloud`): la clave del config.json.
	registry string

	mu        sync.Mutex
	porTenant map[string]*sync.Mutex
}

// NewProvisioner construye el provisioner. registryHost es el host del Container Registry.
func NewProvisioner(api API, sec Secretos, registryHost string) *Provisioner {
	return &Provisioner{api: api, sec: sec, registry: registryHost, porTenant: map[string]*sync.Mutex{}}
}

// reTenant es un slug de tenant que vale en los nombres de Scaleway y de Kubernetes.
var reTenant = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,38}[a-z0-9])?$`)

// ErrTenant es un tenant que no vale como nombre de proyecto, de espacio de nombres o de
// Secret: no se acuña nada con él.
var ErrTenant = errors.New("buildcache: tenant no válido")

// Nombres son los nombres de las piezas de la caché de un tenant.
func Nombres(tenant string) (proyecto, espacio, secret string) {
	return "sytue-cloud-cache-" + tenant, "sytue-cache-" + tenant, "build-cache-" + tenant
}

// Asegurar deja lista la caché del tenant y dice dónde está. Con el Secret ya guardado
// no acuña ninguna key nueva: rotarla en cada build invalidaría la de una build en curso.
func (p *Provisioner) Asegurar(ctx context.Context, tenant string) (Destino, error) {
	if !reTenant.MatchString(tenant) {
		return Destino{}, ErrTenant
	}
	// Dos builds del mismo tenant a la vez no acuñan dos keys (la segunda borraría la de
	// la primera). Entre réplicas del builder el hueco queda en la primera build de cada
	// tenant: después el Secret ya existe y nadie rota.
	cerrojo := p.cerrojo(tenant)
	cerrojo.Lock()
	defer cerrojo.Unlock()

	proyecto, espacio, secret := Nombres(tenant)
	projectID, err := p.api.EnsureProject(ctx, proyecto)
	if err != nil {
		return Destino{}, fmt.Errorf("buildcache: proyecto de caché: %w", err)
	}
	endpoint, err := p.api.EnsureRegistryNamespace(ctx, projectID, espacio)
	if err != nil {
		return Destino{}, fmt.Errorf("buildcache: espacio de nombres de caché: %w", err)
	}
	destino := Destino{Secret: secret, Repositorio: strings.TrimRight(endpoint, "/")}
	if ok, err := p.sec.Existe(ctx, secret); err != nil {
		return Destino{}, fmt.Errorf("buildcache: leer el Secret: %w", err)
	} else if ok {
		return destino, nil
	}
	appID, err := p.api.EnsureApplication(ctx, proyecto)
	if err != nil {
		return Destino{}, fmt.Errorf("buildcache: application: %w", err)
	}
	if err := p.api.EnsureProjectPolicy(ctx, proyecto, appID, projectID, PermisoRegistry); err != nil {
		return Destino{}, fmt.Errorf("buildcache: política: %w", err)
	}
	_, clave, err := p.api.RotateAPIKey(ctx, appID)
	if err != nil {
		return Destino{}, fmt.Errorf("buildcache: API key: %w", err)
	}
	cfg, err := DockerConfig(p.registry, usuarioRegistry, clave)
	if err != nil {
		return Destino{}, err
	}
	if err := p.sec.Guardar(ctx, secret, tenant, cfg); err != nil {
		return Destino{}, fmt.Errorf("buildcache: guardar el Secret: %w", err)
	}
	return destino, nil
}

// Retirar deshace Asegurar al purgar el tenant (ADR 0054): el Secret, la application
// con sus keys y su política, el espacio de nombres con las imágenes de caché —las
// capas de SUS builds, es decir, su código— y el proyecto. Idempotente: lo que ya no
// existe no es un error, y se puede repetir paso a paso.
//
// El Secret va primero aunque la key ya fuera a morir con la application: si no, quien
// registre mañana el mismo slug encontraría el Secret y Asegurar no le acuñaría una
// key (le daría la muerta). Scaleway borra el espacio de nombres en segundo plano y no
// deja borrar el proyecto hasta que acaba: ese error vuelve, y la purga lo reintenta.
//
// Un slug que no vale como nombre de caché nunca tuvo caché: no hay nada que borrar.
func (p *Provisioner) Retirar(ctx context.Context, tenant string) error {
	if !reTenant.MatchString(tenant) {
		return nil
	}
	cerrojo := p.cerrojo(tenant)
	cerrojo.Lock()
	defer cerrojo.Unlock()

	proyecto, espacio, secret := Nombres(tenant)
	if err := p.sec.Borrar(ctx, secret); err != nil {
		return fmt.Errorf("buildcache: borrar el Secret: %w", err)
	}
	if err := p.api.BorrarApplication(ctx, proyecto); err != nil {
		return fmt.Errorf("buildcache: borrar la application: %w", err)
	}
	projectID, ok, err := p.api.BuscarProyecto(ctx, proyecto)
	if err != nil {
		return fmt.Errorf("buildcache: buscar el proyecto de caché: %w", err)
	}
	if !ok {
		return nil
	}
	if err := p.api.BorrarEspacioDeNombres(ctx, projectID, espacio); err != nil {
		return fmt.Errorf("buildcache: borrar el espacio de nombres de caché: %w", err)
	}
	if err := p.api.BorrarProyecto(ctx, projectID); err != nil {
		return fmt.Errorf("buildcache: borrar el proyecto de caché (si aún se borra su espacio de nombres, se reintenta): %w", err)
	}
	return nil
}

// BorrarIntermedia borra la imagen intermedia de una build de buildpacks
// (`<imagen>:<etiqueta>` en la caché del tenant) cuando el Job ya terminó.
//
// El lifecycle de CNB exporta la imagen de la app y su caché con la credencial del
// tenant, a su proyecto de caché, y desde ahí crane la copia al destino con la de
// plataforma: un config.json no admite dos credenciales para el mismo host del registry.
// Esa copia intermedia lleva una etiqueta por build (el nombre del Job) para que dos
// builds de la misma app a la vez no se pisen, así que hay que borrarla al acabar o se
// quedaría una por build. Lo que ya no existe no es un error.
func (p *Provisioner) BorrarIntermedia(ctx context.Context, tenant, imagen, etiqueta string) error {
	if !reTenant.MatchString(tenant) {
		return ErrTenant
	}
	proyecto, espacio, _ := Nombres(tenant)
	projectID, ok, err := p.api.BuscarProyecto(ctx, proyecto)
	if err != nil {
		return fmt.Errorf("buildcache: buscar el proyecto de caché: %w", err)
	}
	if !ok {
		return nil
	}
	if err := p.api.BorrarEtiqueta(ctx, projectID, espacio, imagen, etiqueta); err != nil {
		return fmt.Errorf("buildcache: borrar la imagen intermedia %s:%s: %w", imagen, etiqueta, err)
	}
	return nil
}

func (p *Provisioner) cerrojo(tenant string) *sync.Mutex {
	p.mu.Lock()
	defer p.mu.Unlock()
	m := p.porTenant[tenant]
	if m == nil {
		m = &sync.Mutex{}
		p.porTenant[tenant] = m
	}
	return m
}

// DockerConfig es el `.dockerconfigjson` con la credencial de UN registry.
func DockerConfig(registry, usuario, clave string) ([]byte, error) {
	type auth struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Auth     string `json:"auth"`
	}
	b, err := json.Marshal(struct {
		Auths map[string]auth `json:"auths"`
	}{Auths: map[string]auth{registry: {
		Username: usuario, Password: clave,
		Auth: base64.StdEncoding.EncodeToString([]byte(usuario + ":" + clave)),
	}}})
	if err != nil {
		return nil, fmt.Errorf("buildcache: config.json: %w", err)
	}
	return b, nil
}

// HostDeRegistry es el host de una URL de registry (`rg.fr-par.scw.cloud/sytue` da
// `rg.fr-par.scw.cloud`) y RegionDeRegistry su región de Scaleway (`fr-par`), o "".
func HostDeRegistry(registryURL string) string {
	h, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(registryURL, "https://"), "http://"), "/")
	return h
}

// RegionDeRegistry es la región de Scaleway de un host `rg.<región>.scw.cloud`, o "".
func RegionDeRegistry(registryURL string) string {
	h := HostDeRegistry(registryURL)
	if !strings.HasPrefix(h, "rg.") || !strings.HasSuffix(h, ".scw.cloud") {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(h, "rg."), ".scw.cloud")
}
