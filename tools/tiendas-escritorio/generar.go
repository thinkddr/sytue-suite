// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var localesWinGetExtra = []string{"es-ES", "de-DE", "fr-FR", "it-IT", "nl-NL", "pl-PL", "pt-PT"}

func (p *programa) generarWinGet(o opcionesGenerar, sumas map[string]string) error {
	apps, err := p.appsTienda()
	if err != nil {
		return err
	}
	ficha, _, err := p.leerFichaWindows()
	if err != nil {
		return err
	}
	for _, app := range apps {
		cfg, ok := ficha.Apps[app.clave]
		if !ok {
			return fmt.Errorf("windows/ficha.json: falta %s", app.clave)
		}
		instalador := fmt.Sprintf("sytue-%s-windows-tienda-amd64-installer.exe", app.clave)
		sha, ok := sumas[instalador]
		if !ok {
			return fmt.Errorf("falta %s en %s", instalador, o.sumas)
		}
		partes := strings.SplitN(cfg.WinGetID, ".", 2)
		dir := filepath.Join(o.salida, "manifests", strings.ToLower(partes[0][:1]), partes[0], partes[1], o.version)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
		versionYAML := fmt.Sprintf(
			"# yaml-language-server: $schema=https://aka.ms/winget-manifest.version.1.9.0.schema.json\n"+
				"PackageIdentifier: %s\n"+
				"PackageVersion: %s\n"+
				"DefaultLocale: en-US\n"+
				"ManifestType: version\n"+
				"ManifestVersion: 1.9.0\n",
			cfg.WinGetID, o.version,
		)
		if err := escribirArchivo(filepath.Join(dir, cfg.WinGetID+".yaml"), versionYAML); err != nil {
			return err
		}
		installerYAML := fmt.Sprintf(
			"# yaml-language-server: $schema=https://aka.ms/winget-manifest.installer.1.9.0.schema.json\n"+
				"PackageIdentifier: %s\n"+
				"PackageVersion: %s\n"+
				"InstallerType: nullsoft\n"+
				"Scope: user\n"+
				"InstallModes:\n"+
				"  - silent\n"+
				"  - silentWithProgress\n"+
				"InstallerSwitches:\n"+
				"  Silent: /S\n"+
				"  SilentWithProgress: /S\n"+
				"UpgradeBehavior: install\n"+
				"Installers:\n"+
				"  - Architecture: x64\n"+
				"    InstallerUrl: %s/%s\n"+
				"    InstallerSha256: %s\n"+
				"    AppsAndFeaturesEntries:\n"+
				"      - DisplayName: %s\n"+
				"        DisplayVersion: %s\n"+
				"        Publisher: %s\n"+
				"        ProductCode: %s\n"+
				"ManifestType: installer\n"+
				"ManifestVersion: 1.9.0\n",
			cfg.WinGetID, o.version, o.baseURL, instalador, strings.ToUpper(sha),
			yamlEsc(app.nombre), o.version, yamlEsc(ficha.Editor), cfg.AppID,
		)
		if err := escribirArchivo(filepath.Join(dir, cfg.WinGetID+".installer.yaml"), installerYAML); err != nil {
			return err
		}
		if err := p.escribirWinGetLocale(dir, app, cfg, ficha, o.version, "en-US", true); err != nil {
			return err
		}
		for _, loc := range localesWinGetExtra {
			if err := p.escribirWinGetLocale(dir, app, cfg, ficha, o.version, loc, false); err != nil {
				return err
			}
		}
		fmt.Fprintf(p.salida, "✓ winget %s %s (%s)\n", cfg.WinGetID, o.version, dir)
	}
	return nil
}

func (p *programa) escribirWinGetLocale(dir string, app metaApp, cfg appWindowsConfig, ficha fichaWindows, version, loc string, principal bool) error {
	base := filepath.Join(p.raiz, "apps", "fyne", "windows", app.clave, loc)
	titulo, err := leerTextoTrim(filepath.Join(base, "title.txt"))
	if err != nil {
		return err
	}
	corta, err := leerTextoTrim(filepath.Join(base, "short_description.txt"))
	if err != nil {
		return err
	}
	larga, err := leerTextoTrim(filepath.Join(base, "description.txt"))
	if err != nil {
		return err
	}
	var b strings.Builder
	if principal {
		b.WriteString("# yaml-language-server: $schema=https://aka.ms/winget-manifest.defaultLocale.1.9.0.schema.json\n")
	} else {
		b.WriteString("# yaml-language-server: $schema=https://aka.ms/winget-manifest.locale.1.9.0.schema.json\n")
	}
	fmt.Fprintf(&b, "PackageIdentifier: %s\nPackageVersion: %s\nPackageLocale: %s\n", cfg.WinGetID, version, loc)
	fmt.Fprintf(&b, "Publisher: %s\nPublisherUrl: %s\nPublisherSupportUrl: %s\nPrivacyUrl: %s\n",
		yamlEsc(ficha.Editor), ficha.EditorURL, ficha.Soporte, ficha.Privacidad)
	fmt.Fprintf(&b, "PackageName: %s\nPackageUrl: %s\nLicense: %s\nLicenseUrl: %s\nCopyright: %s\n",
		yamlEsc(titulo), ficha.EditorURL, ficha.Licencia, ficha.LicenciaURL, yamlEsc(ficha.Copyright))
	fmt.Fprintf(&b, "ShortDescription: %s\nDescription: |-\n", yamlEsc(corta))
	for linea := range strings.SplitSeq(larga, "\n") {
		if linea == "" {
			b.WriteString("\n")
		} else {
			b.WriteString("  " + linea + "\n")
		}
	}
	if principal {
		fmt.Fprintf(&b, "Moniker: %s\nTags:\n", cfg.Moniker)
		for _, tag := range cfg.Tags {
			fmt.Fprintf(&b, "  - %s\n", tag)
		}
		fmt.Fprintf(&b, "ReleaseNotesUrl: https://github.com/thinkddr/sytue-suite/releases/tag/v%s\n", version)
		b.WriteString("ManifestType: defaultLocale\nManifestVersion: 1.9.0\n")
	} else {
		b.WriteString("ManifestType: locale\nManifestVersion: 1.9.0\n")
	}
	return escribirArchivo(filepath.Join(dir, fmt.Sprintf("%s.locale.%s.yaml", cfg.WinGetID, loc)), b.String())
}

func (p *programa) generarMSStore(o opcionesGenerar, sumas map[string]string) error {
	apps, err := p.appsTienda()
	if err != nil {
		return err
	}
	ficha, _, err := p.leerFichaWindows()
	if err != nil {
		return err
	}
	paisesRaw, err := os.ReadFile(filepath.Join(p.raiz, "apps", "fyne", "windows", ficha.PoliticaPaises)) //nolint:gosec // G304: ruta validada en ficha.json.
	if err != nil {
		return err
	}
	var paises map[string]any
	if err := json.Unmarshal(paisesRaw, &paises); err != nil {
		return err
	}
	for _, app := range apps {
		cfg, ok := ficha.Apps[app.clave]
		if !ok {
			return fmt.Errorf("windows/ficha.json: falta %s", app.clave)
		}
		instalador := fmt.Sprintf("sytue-%s-windows-tienda-amd64-installer.exe", app.clave)
		sha, ok := sumas[instalador]
		if !ok {
			return fmt.Errorf("falta %s en %s", instalador, o.sumas)
		}
		fichasLoc := map[string]map[string]any{}
		for _, loc := range localesWindows {
			base := filepath.Join(p.raiz, "apps", "fyne", "windows", app.clave, loc)
			titulo, err := leerTextoTrim(filepath.Join(base, "title.txt"))
			if err != nil {
				return err
			}
			corta, err := leerTextoTrim(filepath.Join(base, "short_description.txt"))
			if err != nil {
				return err
			}
			larga, err := leerTextoTrim(filepath.Join(base, "description.txt"))
			if err != nil {
				return err
			}
			kw, err := leerTextoTrim(filepath.Join(base, "keywords.txt"))
			if err != nil {
				return err
			}
			fichasLoc[loc] = map[string]any{
				"title":                     titulo,
				"shortDescription":          corta,
				"description":               larga,
				"searchTerms":               strings.Split(kw, "\n"),
				"privacyPolicyUrl":          ficha.Privacidad,
				"supportUrl":                ficha.Soporte,
				"copyrightAndTrademarkInfo": ficha.Copyright,
			}
		}
		payload := map[string]any{
			"app":               app.clave,
			"appId":             cfg.AppID,
			"productId":         cfg.MSStoreProductID,
			"version":           o.version,
			"publisher":         ficha.Editor,
			"category":          cfg.CategoriaStore,
			"subcategory":       cfg.SubcategoriaStore,
			"iarcAgeRating":     cfg.EdadIARC,
			"pricing":           "Free",
			"excludedCountries": paises["excluidos"],
			"package": map[string]any{
				"packageType":    "exe",
				"installerType":  ficha.Instalador.Tipo,
				"architecture":   ficha.Instalador.Arquitectura,
				"scope":          ficha.Instalador.Alcance,
				"silentSwitch":   ficha.Instalador.Silencioso,
				"packageUrl":     o.baseURL + "/" + instalador,
				"sha256":         sha,
				"signerSubject":  ficha.Instalador.Firmante,
				"arpDisplayName": app.nombre,
				"arpPublisher":   ficha.Editor,
				"arpProductCode": cfg.AppID,
			},
			"listings": fichasLoc,
		}
		dir := filepath.Join(o.salida, app.clave)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
		b, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return err
		}
		if err := escribirArchivo(filepath.Join(dir, "submission.json"), string(b)+"\n"); err != nil {
			return err
		}
		fmt.Fprintf(p.salida, "✓ msstore %s (%s) %s\n", app.clave, cfg.AppID, o.version)
	}
	return nil
}

func (p *programa) generarFlathub(o opcionesGenerar, sumas map[string]string) error {
	apps, err := p.appsTienda()
	if err != nil {
		return err
	}
	for _, app := range apps {
		amd64 := fmt.Sprintf("sytue-%s-linux-tienda-amd64.tar.xz", app.clave)
		arm64 := fmt.Sprintf("sytue-%s-linux-tienda-arm64.tar.xz", app.clave)
		shaAmd, ok1 := sumas[amd64]
		shaArm, ok2 := sumas[arm64]
		if !ok1 || !ok2 {
			return fmt.Errorf("flathub/%s: faltan %s y/o %s en %s", app.clave, amd64, arm64, o.sumas)
		}
		plantilla, err := os.ReadFile(filepath.Join(p.raiz, "apps", "fyne", "linux", "flathub", app.id+".yml")) //nolint:gosec // G304: ruta fija.
		if err != nil {
			return err
		}
		out := strings.ReplaceAll(string(plantilla), "https://github.com/thinkddr/sytue-suite/releases/download/v__SYTUE_VERSION__", o.baseURL)
		out = strings.ReplaceAll(out, "__SYTUE_VERSION__", o.version)
		out = strings.ReplaceAll(out, "__SYTUE_SHA256_AMD64__", shaAmd)
		out = strings.ReplaceAll(out, "__SYTUE_SHA256_ARM64__", shaArm)
		dir := filepath.Join(o.salida, app.id)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
		if err := escribirArchivo(filepath.Join(dir, app.id+".yml"), out); err != nil {
			return err
		}
		metaRaw, err := os.ReadFile(filepath.Join(p.raiz, "apps", "fyne", "linux", "metainfo", app.id+".metainfo.xml")) //nolint:gosec // G304: ruta fija.
		if err != nil {
			return err
		}
		metaOut := estamparReleaseAppStream(string(metaRaw), o.version, o.fecha)
		if err := escribirArchivo(filepath.Join(dir, app.id+".metainfo.xml"), metaOut); err != nil {
			return err
		}
		fmt.Fprintf(p.salida, "✓ flathub %s %s (%s)\n", app.id, o.version, dir)
	}
	return nil
}

func estamparReleaseAppStream(xmlTexto, version, fecha string) string {
	nueva := fmt.Sprintf("    <release version=%q date=%q />", version, fecha)
	if strings.Contains(xmlTexto, fmt.Sprintf("version=%q", version)) {
		return xmlTexto
	}
	return strings.Replace(xmlTexto, "  <releases>\n", "  <releases>\n"+nueva+"\n", 1)
}

func (p *programa) generarSnap(o opcionesGenerar, sumas map[string]string) error {
	apps, err := p.appsTienda()
	if err != nil {
		return err
	}
	for _, app := range apps {
		amd64 := fmt.Sprintf("sytue-%s-linux-tienda-amd64.tar.xz", app.clave)
		arm64 := fmt.Sprintf("sytue-%s-linux-tienda-arm64.tar.xz", app.clave)
		shaAmd, ok1 := sumas[amd64]
		shaArm, ok2 := sumas[arm64]
		if !ok1 || !ok2 {
			return fmt.Errorf("snap/%s: faltan %s y/o %s en %s", app.clave, amd64, arm64, o.sumas)
		}
		plantilla, err := os.ReadFile(filepath.Join(p.raiz, "apps", "fyne", "linux", "snap", app.clave, "snapcraft.yaml")) //nolint:gosec // G304: ruta fija.
		if err != nil {
			return err
		}
		out := strings.ReplaceAll(string(plantilla), "https://github.com/thinkddr/sytue-suite/releases/download/v__SYTUE_VERSION__", o.baseURL)
		out = strings.ReplaceAll(out, "__SYTUE_VERSION__", o.version)
		out = strings.ReplaceAll(out, "__SYTUE_SHA256_AMD64__", shaAmd)
		out = strings.ReplaceAll(out, "__SYTUE_SHA256_ARM64__", shaArm)
		dir := filepath.Join(o.salida, app.clave)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
		if err := escribirArchivo(filepath.Join(dir, "snapcraft.yaml"), out); err != nil {
			return err
		}
		fmt.Fprintf(p.salida, "✓ snap %s %s (%s)\n", app.clave, o.version, dir)
	}
	return nil
}

func yamlEsc(s string) string {
	if strings.ContainsAny(s, ":#{}[]&*!|>'\"%@`") {
		return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
	}
	return s
}

func escribirArchivo(ruta, contenido string) error {
	return os.WriteFile(ruta, []byte(contenido), 0o600) //nolint:gosec // G703: manifiesto generado bajo --salida por el operador o el CI.
}
