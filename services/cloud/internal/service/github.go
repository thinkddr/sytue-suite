// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/github"
)

// ponytail: DEFERIDO — GitLab (mismo patrón). Un project/group access token de
// GitLab clona por HTTPS (oauth2:<token>) y comenta la MR vía
// POST /projects/:id/merge_requests/:iid/notes; se conecta por (host, token) en
// vez de (app_id, installation). Al añadirlo: un cliente análogo en internal/
// gitlab + una rama por GitProvider aquí y en commentPreview. Sin repos GitLab
// privados conectados todavía, YAGNI hasta que haya demanda real.

// ConnectGitHubApp valida lo barato y SIEMPRE se niega: un installation_id es un entero
// enumerable y no secreto, y ligar uno que manda el cliente dejaría a una organización
// clonar el código privado de otra bajo la identidad de la App. Ni el rol ni RLS lo
// evitan, porque el proyecto es del atacante. Lo que liga de verdad es la vuelta de
// GitHub (FinishGitHubInstall), que averigua la instalación por su cuenta.
func (s *Service) ConnectGitHubApp(ctx context.Context, projectID uuid.UUID, installationID int64) error {
	if installationID <= 0 {
		return fmt.Errorf("%w: installation_id debe ser > 0", domain.ErrInvalidInput)
	}
	if _, _, err := s.proyectoDeGitHub(ctx, projectID); err != nil {
		return err
	}
	return fmt.Errorf("%w: una instalación de la GitHub App solo se conecta volviendo de GitHub con quien la pide", domain.ErrPermission)
}

// proyectoDeGitHub lee el proyecto y exige que su repositorio sea de github.com.
func (s *Service) proyectoDeGitHub(ctx context.Context, projectID uuid.UUID) (domain.Project, repoDeGitHub, error) {
	proj, err := s.store.GetProject(ctx, projectID)
	if err != nil {
		return domain.Project{}, repoDeGitHub{}, err
	}
	owner, repo, ok := github.ParseRepo(proj.RepoURL)
	if !ok {
		return domain.Project{}, repoDeGitHub{}, fmt.Errorf("%w: el repositorio del proyecto no es de GitHub (github.com)", domain.ErrInvalidInput)
	}
	return proj, repoDeGitHub{owner, repo}, nil
}

type repoDeGitHub struct{ owner, repo string }

// GitHubEnabled dice si esta instalación puede conectar repositorios de GitHub: hace falta
// la App y, para saber quién pide qué, sus credenciales de OAuth.
func (s *Service) GitHubEnabled() bool {
	return s.gh != nil && s.cfg.GitHubAppClientID != "" && s.cfg.GitHubAppClientSecret != "" && s.cache.Enabled()
}

// DisconnectGitHubApp desconecta la GitHub App del proyecto (vuelve al clone por
// deploy-key SSH o público). Idempotente.
func (s *Service) DisconnectGitHubApp(ctx context.Context, projectID uuid.UUID) error {
	if err := s.store.SetProjectInstallation(ctx, projectID, 0, ""); err != nil {
		return err
	}
	s.audit(ctx, "github.disconnect", projectID.String(), nil)
	return nil
}

// githubInstallTTL: lo que vale el `state` de una ida a GitHub.
const githubInstallTTL = 10 * time.Minute

type githubInstallIntent struct {
	Tenant    string    `json:"tenant"`
	ActorSub  string    `json:"actor_sub"`
	ProjectID uuid.UUID `json:"project_id"`
	// Instalando: ya se la mandó a instalar la App. Si al volver sigue sin llegar al
	// repositorio, se dice; volver a mandarla sería un bucle.
	Instalando bool `json:"instalando,omitempty"`
}

func githubInstallKey(state string) string { return "cloud:ghinstall:" + state }

// StartGitHubInstall empieza a conectar el repositorio del proyecto y devuelve a dónde
// mandar a la persona: a decirle a GitHub quién es.
//
// El `state` es aleatorio, de un solo uso y atado a quien lo pidió, como en el alta por
// la forja (scaffold.go). Fue el id del proyecto, y un enlace con el de la víctima ligaba
// a ese proyecto lo que quisiera el atacante (CLOUD-18).
func (s *Service) StartGitHubInstall(ctx context.Context, projectID uuid.UUID, actorSub string) (string, error) {
	if !s.GitHubEnabled() {
		return "", fmt.Errorf("%w: conectar GitHub no está disponible ahora", domain.ErrInvalidState)
	}
	if _, _, err := s.proyectoDeGitHub(ctx, projectID); err != nil {
		return "", err
	}
	state, err := s.emitirEstadoDeGitHub(ctx, githubInstallIntent{ActorSub: actorSub, ProjectID: projectID})
	if err != nil {
		return "", err
	}
	return s.gh.AuthorizeURL(s.cfg.GitHubAppClientID, s.cfg.PanelURL()+"/api/github/callback", state), nil
}

func (s *Service) emitirEstadoDeGitHub(ctx context.Context, in githubInstallIntent) (string, error) {
	in.Tenant = tenancy.MustFrom(ctx).Slug
	raw, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	state, err := randomState()
	if err != nil {
		return "", err
	}
	if err := s.cache.SetTTL(ctx, githubInstallKey(state), string(raw), githubInstallTTL); err != nil {
		return "", fmt.Errorf("guardar el estado de la instalación: %w", err)
	}
	return state, nil
}

// consumirEstadoDeGitHub canjea un `state` por lo que se pidió con él. Se consume aunque
// no valga.
func (s *Service) consumirEstadoDeGitHub(ctx context.Context, state, actorSub string) (githubInstallIntent, error) {
	if state == "" || !s.cache.Enabled() {
		return githubInstallIntent{}, fmt.Errorf("%w: estado de instalación inválido", domain.ErrInvalidInput)
	}
	raw, found, err := s.cache.Get(ctx, githubInstallKey(state))
	if err != nil {
		return githubInstallIntent{}, err
	}
	if !found {
		return githubInstallIntent{}, fmt.Errorf("%w: la autorización caducó o ya se usó", domain.ErrInvalidInput)
	}
	_ = s.cache.Del(ctx, githubInstallKey(state))
	var in githubInstallIntent
	if err := json.Unmarshal([]byte(raw), &in); err != nil {
		return githubInstallIntent{}, err
	}
	if in.ActorSub != actorSub || in.Tenant != tenancy.MustFrom(ctx).Slug {
		return githubInstallIntent{}, fmt.Errorf("%w: esta autorización la empezó otra persona", domain.ErrPermission)
	}
	return in, nil
}

// GitHubStatus es cómo acaba una vuelta de GitHub.
type GitHubStatus string

const (
	// GitHubConnected: el repositorio queda conectado.
	GitHubConnected GitHubStatus = "connected"
	// GitHubInstall: falta instalar la App en ese repositorio; InstallURL dice dónde.
	GitHubInstall GitHubStatus = "install"
	// GitHubPending: la persona no manda en esa organización de GitHub y se ha avisado a
	// quien sí.
	GitHubPending GitHubStatus = "pending"
	// GitHubDenied: ha dicho que no en la pantalla de GitHub.
	GitHubDenied GitHubStatus = "denied"
	// GitHubUnreachable: ella o la App no llegan a ese repositorio.
	GitHubUnreachable GitHubStatus = "unreachable"
	// GitHubFailed: GitHub no ha contestado lo que hacía falta. No se conecta nada.
	GitHubFailed GitHubStatus = "failed"
)

// GitHubConnection es el resultado de una vuelta de GitHub, con el proyecto al que volver.
type GitHubConnection struct {
	Status      GitHubStatus
	ProjectSlug string
	InstallURL  string
}

// GitHubReturn es lo que trae el navegador al volver de GitHub.
type GitHubReturn struct {
	State string
	// Code vacío = ha dicho que no.
	Code string
	// Requested: GitHub ha pasado la petición a quien administra la organización.
	Requested bool
}

// FinishGitHubInstall termina de conectar el repositorio con lo que trae el navegador.
//
// La instalación NO se toma de la dirección de vuelta: la escribe el navegador, y es un
// entero enumerable. Se busca entre las que ve la persona que ha vuelto —su `code` se
// canjea por un token suyo—, se comprueba que ELLA lee ese repositorio, y solo entonces
// se pregunta como App cuál es la instalación que llega a él. Ese orden importa: la App
// ve las de todo el mundo, y preguntarle antes diría si el repositorio de otro la tiene.
//
// Solo un `state` que no vale es un error: a partir de ahí ya se sabe a qué proyecto
// volver, y lo que pase se cuenta allí.
func (s *Service) FinishGitHubInstall(ctx context.Context, in GitHubReturn, actorSub string) (GitHubConnection, error) {
	if !s.GitHubEnabled() {
		return GitHubConnection{}, fmt.Errorf("%w: conectar GitHub no está disponible ahora", domain.ErrInvalidState)
	}
	intent, err := s.consumirEstadoDeGitHub(ctx, in.State, actorSub)
	if err != nil {
		return GitHubConnection{}, err
	}
	proj, repo, err := s.proyectoDeGitHub(ctx, intent.ProjectID)
	if err != nil {
		return GitHubConnection{}, err
	}
	out := GitHubConnection{ProjectSlug: proj.Slug}
	switch {
	case in.Requested:
		out.Status = GitHubPending
		return out, nil
	case in.Code == "":
		out.Status = GitHubDenied
		return out, nil
	}

	installationID, err := s.instalacionDe(ctx, in.Code, repo)
	switch {
	case err != nil:
		// El detalle va al registro; los errores de `github` no llevan ni el code ni el token.
		log.From(ctx).Warn("la vuelta de GitHub no se pudo comprobar", "project_id", intent.ProjectID, "error", err)
		out.Status = GitHubFailed
		return out, nil
	case installationID == 0 && intent.Instalando:
		out.Status = GitHubUnreachable
		return out, nil
	case installationID == 0:
		return s.mandarAInstalar(ctx, out, intent)
	}

	// Para el repositorio que se ha comprobado: si lo han cambiado entretanto, no se liga.
	if err := s.store.SetProjectInstallation(ctx, intent.ProjectID, installationID, proj.RepoURL); err != nil {
		return GitHubConnection{}, err
	}
	s.audit(ctx, "github.connect", intent.ProjectID.String(), map[string]any{"installation_id": installationID})
	out.Status = GitHubConnected
	return out, nil
}

// instalacionDe devuelve la instalación por la que la persona dueña del `code` llega al
// repositorio, o 0 si ella o la App no llegan.
func (s *Service) instalacionDe(ctx context.Context, code string, repo repoDeGitHub) (int64, error) {
	userToken, err := s.gh.ExchangeUserCode(ctx, s.cfg.GitHubAppClientID, s.cfg.GitHubAppClientSecret, code)
	if err != nil {
		return 0, err
	}
	suyas, err := s.gh.UserInstallations(ctx, userToken)
	if err != nil {
		return 0, err
	}
	i := slices.IndexFunc(suyas, func(in github.Installation) bool { return strings.EqualFold(in.Account, repo.owner) })
	if i < 0 {
		return 0, nil
	}
	// La instalación lee todos los repositorios de su organización: sin esto, quien ve uno
	// se llevaría el código de los demás.
	if err := s.gh.UserCanReadRepo(ctx, userToken, repo.owner, repo.repo); err != nil {
		if github.NoAlcanza(err) {
			return 0, nil
		}
		return 0, err
	}
	// Y la App llega a ESE repositorio: puede estar instalada solo para otros de la cuenta.
	id, err := s.gh.RepoInstallation(ctx, repo.owner, repo.repo)
	if err != nil {
		if github.NoAlcanza(err) {
			return 0, nil
		}
		return 0, err
	}
	if id != suyas[i].ID {
		return 0, nil
	}
	return id, nil
}

// mandarAInstalar emite otro `state` y dice a qué página de GitHub ir a instalar la App.
func (s *Service) mandarAInstalar(ctx context.Context, out GitHubConnection, intent githubInstallIntent) (GitHubConnection, error) {
	intent.Instalando = true
	state, err := s.emitirEstadoDeGitHub(ctx, intent)
	if err != nil {
		return GitHubConnection{}, err
	}
	donde, err := s.gh.InstallURL(ctx, state)
	if err != nil {
		log.From(ctx).Warn("no se sabe dónde se instala la GitHub App", "error", err)
		out.Status = GitHubFailed
		return out, nil
	}
	out.Status, out.InstallURL = GitHubInstall, donde
	return out, nil
}
