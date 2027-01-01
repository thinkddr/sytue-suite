// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

var localesWindows = strings.Fields("bg cs-CZ da-DK de-DE el-GR en-US es-ES et fi-FI fr-FR hr hu-HU is-IS it-IT lt lv nl-NL no-NO pl-PL pt-PT ro sk sl sv-SE")

type fichaWindows struct {
	Editor          string                      `json:"editor"`
	EditorURL       string                      `json:"editor_url"`
	Soporte         string                      `json:"soporte"`
	Privacidad      string                      `json:"privacidad"`
	Licencia        string                      `json:"licencia"`
	LicenciaURL     string                      `json:"licencia_url"`
	Copyright       string                      `json:"copyright"`
	IdiomaPrincipal string                      `json:"idioma_principal"`
	PoliticaPaises  string                      `json:"politica_paises"`
	Instalador      instaladorWindows           `json:"instalador"`
	Apps            map[string]appWindowsConfig `json:"apps"`
}

type instaladorWindows struct {
	Tipo          string   `json:"tipo"`
	Alcance       string   `json:"alcance"`
	Arquitectura  string   `json:"arquitectura"`
	Modos         []string `json:"modos"`
	Actualizacion string   `json:"actualizacion"`
	Silencioso    string   `json:"silencioso"`
	Firmante      string   `json:"firmante"`
}

type appWindowsConfig struct {
	AppID             string   `json:"appid"`
	WinGetID          string   `json:"winget_id"`
	MSStoreProductID  string   `json:"msstore_product_id"`
	CategoriaStore    string   `json:"categoria_store"`
	SubcategoriaStore string   `json:"subcategoria_store"`
	EdadIARC          string   `json:"edad_iarc"`
	Moniker           string   `json:"moniker"`
	Tags              []string `json:"tags"`
}

type componenteAppStream struct {
	XMLName         xml.Name `xml:"component"`
	Type            string   `xml:"type,attr"`
	ID              string   `xml:"id"`
	MetadataLicense string   `xml:"metadata_license"`
	ProjectLicense  string   `xml:"project_license"`
	Developer       struct {
		ID   string `xml:"id,attr"`
		Name string `xml:"name"`
	} `xml:"developer"`
	Name      string `xml:"name"`
	Summaries []struct {
		Lang string `xml:"lang,attr"`
		Text string `xml:",chardata"`
	} `xml:"summary"`
	Launchable struct {
		Type string `xml:"type,attr"`
		Text string `xml:",chardata"`
	} `xml:"launchable"`
	ContentRating struct {
		Type string `xml:"type,attr"`
	} `xml:"content_rating"`
	Screenshots struct {
		Items []struct {
			Image string `xml:"image"`
		} `xml:"screenshot"`
	} `xml:"screenshots"`
}

type flatpakManifest struct {
	AppID          string   `yaml:"app-id"`          //nolint:tagliatelle // Esquema oficial de Flatpak (kebab-case).
	Runtime        string   `yaml:"runtime"`         //nolint:tagliatelle // Esquema oficial de Flatpak.
	RuntimeVersion string   `yaml:"runtime-version"` //nolint:tagliatelle // Esquema oficial de Flatpak (kebab-case).
	SDK            string   `yaml:"sdk"`             //nolint:tagliatelle // Esquema oficial de Flatpak.
	Command        string   `yaml:"command"`         //nolint:tagliatelle // Esquema oficial de Flatpak.
	FinishArgs     []string `yaml:"finish-args"`     //nolint:tagliatelle // Esquema oficial de Flatpak (kebab-case).
}

type snapManifest struct {
	Name        string `yaml:"name"`
	Base        string `yaml:"base"`
	AdoptInfo   string `yaml:"adopt-info"` //nolint:tagliatelle // Esquema oficial de Snapcraft (kebab-case).
	Grade       string `yaml:"grade"`
	Confinement string `yaml:"confinement"`
	Apps        map[string]struct {
		Command string   `yaml:"command"`
		Desktop string   `yaml:"desktop"`
		Plugs   []string `yaml:"plugs"`
	} `yaml:"apps"`
}

var (
	reWinGetID   = regexp.MustCompile(`^Sytue\.Sytue[A-Za-z]+$`)
	reCredencial = regexp.MustCompile(`(?i)password\s*[:=]|contraseña\s*[:=]`)
)

func (p *programa) leerFichaWindows() (fichaWindows, []byte, error) {
	ruta := filepath.Join(p.raiz, "apps", "fyne", "windows", "ficha.json")
	raw, err := os.ReadFile(ruta) //nolint:gosec // G304: ruta fija del repositorio.
	if err != nil {
		return fichaWindows{}, nil, err
	}
	var f fichaWindows
	if err := json.Unmarshal(raw, &f); err != nil {
		return fichaWindows{}, nil, fmt.Errorf("windows/ficha.json: %w", err)
	}
	return f, raw, nil
}

func (p *programa) validarTodo() error {
	apps, err := p.appsTienda()
	if err != nil {
		return err
	}
	if len(apps) != 7 {
		return fmt.Errorf("esperaba 7 apps de tienda de escritorio y hay %d", len(apps))
	}
	fallos := p.validarWindows(apps)
	fallos = append(fallos, p.validarLinux(apps)...)
	if len(fallos) > 0 {
		for _, f := range fallos {
			fmt.Fprintf(p.errores, "::error::%s\n", f)
		}
		return fmt.Errorf("%d error(es) de validación en tiendas de escritorio", len(fallos))
	}
	claves := make([]string, 0, len(apps))
	for _, a := range apps {
		claves = append(claves, a.clave)
	}
	fmt.Fprintf(p.salida, "✓ %d apps válidas para Windows (Microsoft Store + WinGet) y Linux (Flathub + Snap): %s\n",
		len(apps), strings.Join(claves, " "))
	return nil
}

func (p *programa) validarWindows(apps []metaApp) []string {
	var fallos []string
	f, raw, err := p.leerFichaWindows()
	if err != nil {
		return []string{err.Error()}
	}
	if reCredencial.Match(raw) {
		fallos = append(fallos, "windows/ficha.json: contiene texto con apariencia de credencial")
	}
	for nombre, u := range map[string]string{
		"editor_url": f.EditorURL, "soporte": f.Soporte, "privacidad": f.Privacidad, "licencia_url": f.LicenciaURL,
	} {
		if !strings.HasPrefix(u, "https://") {
			fallos = append(fallos, fmt.Sprintf("windows/ficha.json: %s debe ser https", nombre))
		}
	}
	if f.Instalador.Tipo != "nsis" || f.Instalador.Alcance != "user" || f.Instalador.Silencioso != "/S" {
		fallos = append(fallos, "windows/ficha.json: instalador debe ser nsis, alcance user y silencioso /S")
	}
	rutaPaises := filepath.Join(p.raiz, "apps", "fyne", "windows", f.PoliticaPaises)
	if _, err := os.Stat(rutaPaises); err != nil {
		fallos = append(fallos, fmt.Sprintf("windows/ficha.json: no existe politica_paises %q", f.PoliticaPaises))
	}
	wingetVistos := map[string]bool{}
	for _, app := range apps {
		cfg, ok := f.Apps[app.clave]
		if !ok {
			fallos = append(fallos, fmt.Sprintf("windows/ficha.json: falta la app %q", app.clave))
			continue
		}
		if cfg.AppID != app.id {
			fallos = append(fallos, fmt.Sprintf("windows/%s: appid %q != %q", app.clave, cfg.AppID, app.id))
		}
		if !reWinGetID.MatchString(cfg.WinGetID) {
			fallos = append(fallos, fmt.Sprintf("windows/%s: winget_id inválido %q", app.clave, cfg.WinGetID))
		}
		if wingetVistos[cfg.WinGetID] {
			fallos = append(fallos, fmt.Sprintf("windows/%s: winget_id duplicado %q", app.clave, cfg.WinGetID))
		}
		wingetVistos[cfg.WinGetID] = true
		if len(cfg.Tags) == 0 || len(cfg.Tags) > 7 {
			fallos = append(fallos, fmt.Sprintf("windows/%s: tags debe tener entre 1 y 7 entradas", app.clave))
		}
		fallos = append(fallos, p.validarTextosWindows(app.clave)...)
	}
	return fallos
}

func (p *programa) validarTextosWindows(app string) []string {
	var fallos []string
	base := filepath.Join(p.raiz, "apps", "fyne", "windows", app)
	for _, loc := range localesWindows {
		dir := filepath.Join(base, loc)
		for _, r := range []struct {
			fichero string
			max     int
		}{{"title.txt", 200}, {"short_description.txt", 200}, {"description.txt", 10000}} {
			txt, err := leerTextoTrim(filepath.Join(dir, r.fichero))
			if err != nil {
				fallos = append(fallos, fmt.Sprintf("windows/%s/%s: falta %s", app, loc, r.fichero))
				continue
			}
			if n := utf8.RuneCountInString(txt); n == 0 || n > r.max {
				fallos = append(fallos, fmt.Sprintf("windows/%s/%s/%s: %d caracteres (máximo %d)", app, loc, r.fichero, n, r.max))
			}
		}
		kw, err := leerTextoTrim(filepath.Join(dir, "keywords.txt"))
		if err != nil {
			fallos = append(fallos, fmt.Sprintf("windows/%s/%s: falta keywords.txt", app, loc))
			continue
		}
		lineas := strings.Split(kw, "\n")
		if len(lineas) == 0 || len(lineas) > 7 {
			fallos = append(fallos, fmt.Sprintf("windows/%s/%s/keywords.txt: %d términos (1..7)", app, loc, len(lineas)))
		}
		for _, l := range lineas {
			if utf8.RuneCountInString(l) > 40 {
				fallos = append(fallos, fmt.Sprintf("windows/%s/%s/keywords.txt: término %q pasa de 40 caracteres", app, loc, l))
			}
		}
	}
	return fallos
}

func (p *programa) validarLinux(apps []metaApp) []string {
	var fallos []string
	verif := filepath.Join(p.raiz, "apps", "frontend", "apps", "www", "public", ".well-known", "org.flathub.VerifiedApps.txt")
	if _, err := os.Stat(verif); err != nil {
		fallos = append(fallos, "falta .well-known/org.flathub.VerifiedApps.txt en apps/frontend/apps/www/public")
	}
	for _, app := range apps {
		fallos = append(fallos, p.validarMetaInfo(app)...)
		fallos = append(fallos, p.validarFlatpak(app)...)
		fallos = append(fallos, p.validarSnap(app)...)
	}
	return fallos
}

func (p *programa) validarMetaInfo(app metaApp) []string {
	var fallos []string
	ruta := filepath.Join(p.raiz, "apps", "fyne", "linux", "metainfo", app.id+".metainfo.xml")
	raw, err := os.ReadFile(ruta) //nolint:gosec // G304: ruta controlada del repositorio.
	if err != nil {
		return []string{fmt.Sprintf("linux/metainfo: falta %s.metainfo.xml", app.id)}
	}
	var c componenteAppStream
	if err := xml.Unmarshal(raw, &c); err != nil {
		return []string{fmt.Sprintf("linux/metainfo/%s.metainfo.xml: XML inválido: %v", app.id, err)}
	}
	if c.Type != "desktop-application" || c.ID != app.id {
		fallos = append(fallos, fmt.Sprintf("metainfo/%s: type=%q id=%q inválidos", app.id, c.Type, c.ID))
	}
	if c.MetadataLicense != "CC0-1.0" || c.ProjectLicense != "Apache-2.0" {
		fallos = append(fallos, fmt.Sprintf("metainfo/%s: licencias inesperadas (%s / %s)", app.id, c.MetadataLicense, c.ProjectLicense))
	}
	if c.Developer.ID != "eu.sytue" || c.Developer.Name == "" {
		fallos = append(fallos, fmt.Sprintf("metainfo/%s: developer debe ser id=eu.sytue", app.id))
	}
	if c.Launchable.Type != "desktop-id" || c.Launchable.Text != app.id+".desktop" {
		fallos = append(fallos, fmt.Sprintf("metainfo/%s: launchable debe ser %s.desktop", app.id, app.id))
	}
	if c.ContentRating.Type != "oars-1.1" {
		fallos = append(fallos, fmt.Sprintf("metainfo/%s: falta content_rating oars-1.1", app.id))
	}
	if len(c.Screenshots.Items) == 0 {
		fallos = append(fallos, fmt.Sprintf("metainfo/%s: sin capturas", app.id))
	}
	if len(c.Summaries) < 20 {
		fallos = append(fallos, fmt.Sprintf("metainfo/%s: solo %d resúmenes localizados", app.id, len(c.Summaries)))
	}
	for _, s := range c.Summaries {
		if strings.HasSuffix(strings.TrimSpace(s.Text), ".") {
			fallos = append(fallos, fmt.Sprintf("metainfo/%s: summary(%s) termina en punto (Flathub lo rechaza)", app.id, s.Lang))
		}
	}
	return fallos
}

func (p *programa) validarFlatpak(app metaApp) []string {
	var fallos []string
	ruta := filepath.Join(p.raiz, "apps", "fyne", "linux", "flathub", app.id+".yml")
	raw, err := os.ReadFile(ruta) //nolint:gosec // G304: ruta controlada del repositorio.
	if err != nil {
		return []string{fmt.Sprintf("linux/flathub: falta %s.yml", app.id)}
	}
	var m flatpakManifest
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return []string{fmt.Sprintf("linux/flathub/%s.yml: YAML inválido: %v", app.id, err)}
	}
	if m.AppID != app.id || m.Runtime != "org.freedesktop.Platform" || m.SDK != "org.freedesktop.Sdk" {
		fallos = append(fallos, fmt.Sprintf("flathub/%s: app-id/runtime/sdk inválidos", app.id))
	}
	if m.Command != "sytue-"+app.clave {
		fallos = append(fallos, fmt.Sprintf("flathub/%s: command %q != sytue-%s", app.id, m.Command, app.clave))
	}
	conLlamadas := app.clave == "hub" || app.clave == "rooms"
	for _, arg := range m.FinishArgs {
		if strings.HasPrefix(arg, "--filesystem=host") || strings.HasPrefix(arg, "--filesystem=home") {
			fallos = append(fallos, fmt.Sprintf("flathub/%s: permiso excesivo %q (usar portales XDG)", app.id, arg))
		}
		if !conLlamadas && (arg == "--device=all" || arg == "--socket=pulseaudio") {
			fallos = append(fallos, fmt.Sprintf("flathub/%s: %q solo corresponde a hub y rooms", app.id, arg))
		}
	}
	if conLlamadas && (!slices.Contains(m.FinishArgs, "--device=all") || !slices.Contains(m.FinishArgs, "--socket=pulseaudio")) {
		fallos = append(fallos, fmt.Sprintf("flathub/%s: faltan permisos de audio/cámara para WebRTC", app.id))
	}
	return fallos
}

func (p *programa) validarSnap(app metaApp) []string {
	var fallos []string
	ruta := filepath.Join(p.raiz, "apps", "fyne", "linux", "snap", app.clave, "snapcraft.yaml")
	raw, err := os.ReadFile(ruta) //nolint:gosec // G304: ruta controlada del repositorio.
	if err != nil {
		return []string{fmt.Sprintf("linux/snap: falta %s/snapcraft.yaml", app.clave)}
	}
	var s snapManifest
	if err := yaml.Unmarshal(raw, &s); err != nil {
		return []string{fmt.Sprintf("linux/snap/%s/snapcraft.yaml: YAML inválido: %v", app.clave, err)}
	}
	if s.Base != "core24" || s.Confinement != "strict" || s.Grade != "stable" {
		fallos = append(fallos, fmt.Sprintf("snap/%s: debe usar base=core24, confinement=strict, grade=stable", app.clave))
	}
	if s.AdoptInfo == "" || len(s.Apps) != 1 {
		fallos = append(fallos, fmt.Sprintf("snap/%s: debe declarar adopt-info y una única app", app.clave))
	}
	conLlamadas := app.clave == "hub" || app.clave == "rooms"
	for _, def := range s.Apps {
		if def.Desktop != "usr/share/applications/"+app.id+".desktop" {
			fallos = append(fallos, fmt.Sprintf("snap/%s: desktop %q no coincide con %s.desktop", app.clave, def.Desktop, app.id))
		}
		// Todas las apps necesitan `network-bind` para el bucle local de vuelta OIDC (`127.0.0.1:8921`).
		if !slices.Contains(def.Plugs, "network-bind") {
			fallos = append(fallos, fmt.Sprintf("snap/%s: falta plug %q para la vuelta OIDC en loopback", app.clave, "network-bind"))
		}
		for _, plug := range def.Plugs {
			if !conLlamadas && (plug == "camera" || plug == "audio-record" || plug == "audio-playback") {
				fallos = append(fallos, fmt.Sprintf("snap/%s: plug %q solo corresponde a hub y rooms", app.clave, plug))
			}
		}
		if conLlamadas {
			for _, req := range []string{"camera", "audio-record", "audio-playback"} {
				if !slices.Contains(def.Plugs, req) {
					fallos = append(fallos, fmt.Sprintf("snap/%s: falta plug %q para WebRTC", app.clave, req))
				}
			}
		}
	}
	return fallos
}

func leerTextoTrim(ruta string) (string, error) {
	b, err := os.ReadFile(ruta) //nolint:gosec // G304: rutas controladas dentro del árbol del repositorio.
	if err != nil {
		return "", err
	}
	if !utf8.Valid(b) {
		return "", errors.New("no es UTF-8")
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}
