// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/godbus/dbus/v5"
)

// Los dos escritorios encuentran la app por un fichero que pone el paquete
// (`desktop_integracion` de empaquetar.sh): el `.ini` de `gnome-shell/search-providers` y el
// `.desktop` de `krunner/dbusplugins`. Los dos nombran el bus de la app y rutaDeBusqueda.
const (
	gnomeBusqueda = "org.gnome.Shell.SearchProvider2"
	kdeBusqueda   = "org.kde.krunner1"
)

func rutaDeBusqueda(id string) dbus.ObjectPath { return rutaDeApp(id) + "/busqueda" }

// iconoInstalado es el PNG que `instalar.sh` deja junto al programa: con la app en ~/.local,
// el nombre suelto no lo encuentra ningún tema de iconos.
func iconoInstalado(id string) string {
	if exe, err := os.Executable(); err == nil {
		r := filepath.Join(filepath.Dir(filepath.Dir(exe)), "share", "pixmaps", id+".png")
		if _, err := os.Stat(r); err == nil {
			return r
		}
	}
	return id
}

func servirBusqueda(id string, b *buscador) error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return err
	}
	if err := exportarBusqueda(conn, id, b); err != nil {
		return err
	}
	// Después: quien arranca la app preguntando llama en cuanto el nombre tiene dueño.
	return recibirAvisos(id)
}

// exportarBusqueda pone las dos interfaces con su tabla de métodos, y no con conn.Export, que
// los busca por reflexión: por nombrarlo, el enlazador deja en el binario todos los métodos de
// todos los tipos, y son 10 MB en cada app (TestNadieExportaPorReflexion).
func exportarBusqueda(conn *dbus.Conn, id string, b *buscador) error {
	g, k := buscadorGNOME{b}, buscadorKDE{b, iconoInstalado(id)}
	if err := conn.ExportMethodTable(map[string]any{
		"GetInitialResultSet": g.GetInitialResultSet, "GetSubsearchResultSet": g.GetSubsearchResultSet,
		"GetResultMetas": g.GetResultMetas, "ActivateResult": g.ActivateResult, "LaunchSearch": g.LaunchSearch,
	}, rutaDeBusqueda(id), gnomeBusqueda); err != nil {
		return err
	}
	return conn.ExportMethodTable(map[string]any{
		"Match": k.Match, "Actions": k.Actions, "Run": k.Run, "Teardown": k.Teardown,
	}, rutaDeBusqueda(id), kdeBusqueda)
}

// buscadorGNOME es org.gnome.Shell.SearchProvider2.
type buscadorGNOME struct{ b *buscador }

func (g buscadorGNOME) GetInitialResultSet(terminos []string) ([]string, *dbus.Error) {
	hs := g.b.hallar(strings.Join(terminos, " "))
	ids := make([]string, 0, len(hs))
	for _, h := range hs {
		ids = append(ids, h.URL)
	}
	return ids, nil
}

func (g buscadorGNOME) GetSubsearchResultSet(_, terminos []string) ([]string, *dbus.Error) {
	return g.GetInitialResultSet(terminos)
}

func (g buscadorGNOME) GetResultMetas(ids []string) ([]map[string]dbus.Variant, *dbus.Error) {
	r := make([]map[string]dbus.Variant, 0, len(ids))
	for _, id := range ids {
		if h, ok := g.b.dado(id); ok {
			r = append(r, map[string]dbus.Variant{
				"id": dbus.MakeVariant(id), "name": dbus.MakeVariant(h.Titulo), "description": dbus.MakeVariant(h.Detalle),
			})
		}
	}
	return r, nil
}

func (g buscadorGNOME) ActivateResult(id string, _ []string, _ uint32) *dbus.Error {
	g.b.abrir(id)
	return nil
}

func (g buscadorGNOME) LaunchSearch(terminos []string, _ uint32) *dbus.Error {
	if g.b.Ver != nil {
		g.b.Ver(strings.Join(terminos, " "))
	}
	return nil
}

// buscadorKDE es org.kde.krunner1.
type buscadorKDE struct {
	b     *buscador
	icono string
}

// resultadoKDE es `(sssida{sv})`: identificador, texto, icono, lo que pesa la categoría entre
// las demás (0 a 100; 50 es Moderate), lo que pesa dentro de ella (0 a 1) y lo demás.
type resultadoKDE struct {
	ID, Texto, Icono string
	Categoria        int32
	Relevancia       float64
	Propiedades      map[string]dbus.Variant
}

func (k buscadorKDE) Match(consulta string) ([]resultadoKDE, *dbus.Error) {
	hs := k.b.hallar(consulta)
	r := make([]resultadoKDE, 0, len(hs))
	for i, h := range hs {
		r = append(r, resultadoKDE{
			ID: h.URL, Texto: h.Titulo, Icono: k.icono, Categoria: 50, Relevancia: 1 - float64(i)/(2*maxHallazgos),
			Propiedades: map[string]dbus.Variant{"subtext": dbus.MakeVariant(h.Detalle)},
		})
	}
	return r, nil
}

// accionKDE es `(sss)`: identificador, texto e icono.
type accionKDE struct{ ID, Texto, Icono string }

// Actions son los botones de cada resultado: ninguno, pero KRunner las pide antes de buscar.
func (buscadorKDE) Actions() ([]accionKDE, *dbus.Error) { return nil, nil }

func (k buscadorKDE) Run(id, _ string) *dbus.Error {
	k.b.abrir(id)
	return nil
}

func (buscadorKDE) Teardown() *dbus.Error { return nil }
