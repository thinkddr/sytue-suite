// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfiles

import (
	"path/filepath"
	"regexp"

	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/plist"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Requisito es lo que el perfil de un App ID debe autorizar: los derechos con
// los que se va a firmar y, de ellos, lo que comprueba el validador de perfiles
// (el App Group, la protección de datos y el grupo de llavero).
type Requisito struct {
	app        string
	id         string
	widget     bool
	grupo      any
	llavero    any
	derechos   map[string]any
	proteccion any
}

// Plan es el requisito como lo muestra --seco (sin los derechos).
func (r Requisito) Plan(plataforma string) pyjson.Objeto {
	return pyjson.O("platform", plataforma, "profile_type", tipos[plataforma], "app", r.app, "id", r.id,
		"widget", r.widget, "group", r.grupo, "keychain", r.llavero, "protection", r.proteccion)
}

var appIDSuite = regexp.MustCompile(`^eu\.sytue\.[a-z]+(?:\.(?:widgets|archivos))?$`)

// Destino es un App ID de una app: el host o una de sus extensiones nativas.
type Destino struct {
	sufijo   string
	widget   bool
	archivos bool
}

// destinos son los App IDs que declara el catálogo para app, sin presumir
// extensiones que no tiene.
func Destinos(app *catalogo.App) []Destino {
	d := []Destino{{"", false, false}}
	if app.ConWidget() {
		d = append(d, Destino{".widgets", true, false})
	}
	if app.Archivos {
		d = append(d, Destino{".archivos", false, true})
	}
	return d
}

// Elegido dice si el destino entra en --destinos.
func (d Destino) Elegido(destinos string) bool {
	switch destinos {
	case "todos":
		return true
	case "nativos":
		return !d.widget
	case "widgets":
		return d.widget
	case "archivos":
		return d.archivos
	}
	return !d.widget && !d.archivos // hosts
}

// requisitos son los derechos del empaquetador y del generador, que son también
// los del perfil.
func (p *Programa) requisitos(app *catalogo.App, plataforma string, widget, archivos bool) Requisito {
	firma := filepath.Join(catalogo.Guiones(p.Raiz), "empaquetar.sh")
	host := filepath.Join(catalogo.Fyne(p.Raiz), "cmd", app.Clave)
	comunes := leerPlist(capacidades.Debe(p.capturar([]string{"bash", firma, "derechos-sesion", host, catalogo.Equipo, "ios"})))
	r := Requisito{
		app: app.Clave, widget: widget, grupo: elemento(comunes, "com.apple.security.application-groups", 0),
		llavero: elemento(comunes, "keychain-access-groups", 1),
	}
	plataformaXcode := "macos"
	if plataforma == "ios" {
		plataformaXcode = "ios"
	}
	switch {
	case archivos:
		if !app.Archivos {
			capacidades.Lanzar(capacidades.ErrValor, "%s: el catálogo no declara File Provider", app.Clave)
		}
		// generar.py derechos_archivos: empaquetar.sh sin tocar SYTUE_WIDGETS_APPLE.
		r.derechos = leerPlist(capacidades.Debe(p.Ejecutar([]string{"bash", firma, "derechos-archivos", host, catalogo.Equipo, plataformaXcode}, nil)))
		r.id = app.ID + ".archivos"
		r.grupo = "group." + app.ID
		r.llavero = catalogo.Equipo + "." + app.ID + ".shared"
	case widget:
		if !app.ConWidget() {
			capacidades.Lanzar(capacidades.ErrValor, "%s: el catálogo no declara un target WidgetKit", app.Clave)
		}
		grupo, err := catalogo.GrupoWidgets(p.Raiz)
		if err != nil && !esErrorSistema(err) {
			err = &SalirCon{err.Error()} // generar.py salía con sys.exit
		}
		r.derechos = leerPlist(catalogo.DerechosWidgets(app, plataformaXcode, capacidades.Debe(grupo, err)))
		r.id = app.ID + ".widgets"
		r.llavero = ""
	default:
		argv := []string{"bash", firma, "derechos-sesion", host, catalogo.Equipo, plataforma}
		if plataforma == "macappstore" {
			argv = []string{"bash", firma, "derechos-tienda", host, catalogo.Equipo}
		}
		r.derechos = leerPlist(capacidades.Debe(p.capturar(argv)))
		r.id = app.ID
	}
	if !appIDSuite.MatchString(r.id) {
		capacidades.Lanzar(capacidades.ErrValor, "el catálogo no declara un App ID de la suite")
	}
	r.proteccion = ""
	if v, hay := r.derechos["com.apple.developer.default-data-protection"]; hay {
		r.proteccion = v
	}
	return r
}

// leerPlist es plistlib.loads de unos derechos: una plist que no se lee es el
// InvalidFileException (un ValueError) de Python.
func leerPlist(texto string) map[string]any {
	d, err := plist.Dict([]byte(texto))
	if err != nil {
		capacidades.Lanzar(capacidades.ErrValor, "Invalid file")
	}
	return d
}

// elemento es d[clave][i], con el KeyError, TypeError o IndexError de Python.
func elemento(d map[string]any, clave string, i int) any {
	v, hay := d[clave]
	if !hay {
		capacidades.Lanzar(capacidades.ErrClave, "'%s'", clave)
	}
	lista, ok := v.([]any)
	if !ok {
		capacidades.Lanzar(capacidades.ErrTipo, "'%s' object is not subscriptable", capacidades.NombreTipo(v))
	}
	if i >= len(lista) {
		capacidades.Lanzar(errIndice, "list index out of range")
	}
	return lista[i]
}

const errIndice = "IndexError"
