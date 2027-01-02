// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package bases es Sytue Dashboards de Sytue Office: las mismas tablas relacionales de la
// suite, para una persona, con sus datos en este equipo y en claro, sin cuenta y sin
// servidor (apps/fyne/PLAN-EDICION-LOCAL.md §6.12).
//
// Comparado con `cmd/bases`: no hay `sesion.Abrir` (ni OIDC ni llavero de sesión), ni
// `cifrado.NewPrivateApplication` (ni Matrix ni dispositivo verificado). El repositorio
// de dominio es el mismo (`apps/nucleo/bases`), sobre la base SQLite en claro de
// `local/tablas` (§5.6, plan B; antes, el almacén de `local/almacen`, que se pasa a ella
// la primera vez), y la fachada `api.Bases` va enchufada a él con `WithPrivateData`: lo
// que no tiene camino local (compartir, formularios públicos, tiempo real) no se ofrece
// y, si se llamara, falla cerrado sin abrir ni una conexión (R-RED). La actividad de
// cada base la anota el propio repositorio en `Datos/bases/actividad.jsonl` (B-06).
package bases

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/apps/bases"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateBases "git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/exportar"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// sinRed es la raíz que se le da a la fachada: nunca se llama, porque `WithPrivateData`
// cambia el transporte por uno que falla cerrado sin salir del proceso.
const sinRed = "https://sin-red.invalid"

func Ejecutar(a fyne.App) error {
	l, err := local.Abrir(a, "bases")
	if err != nil {
		return err
	}
	tema.ElegirCromo(tema.CromoPapel)
	t, err := bases.Traductor(l.Idioma())
	if err != nil {
		return fmt.Errorf("no se pudo cargar el catálogo de idiomas: %w", err)
	}

	nombre := "Sytue Dashboards Office"
	if m := a.Metadata(); m.Name != "" {
		nombre = m.Name
	}
	w := a.NewWindow(nombre)
	w.SetPadded(false)
	ventana.Recordar(w, ventana.Principal, fyne.NewSize(1280, 800))
	ventana.Teclas(w)

	// La primera vez con las bases del almacén de antes, se pasan a la base SQLite (§5.6,
	// plan B) enseñando cómo va, como Calendar: con 20.000 registros son unos segundos
	// (nucleo/local/tablas/migrar.go).
	if tablas.HayQueMigrar(l.Espacio.Rutas.Producto("bases")) {
		avance := l.PantallaDeMigrar(w, iconos.Bases, texto(l, "migrar"), texto(l, "migrar.texto"), nil)
		go func() {
			fachada, err := abrirBases(context.Background(), l, avance)
			fyne.Do(func() {
				if err != nil {
					slog.Error("bases: no se pudieron pasar las bases a la base SQLite", "error", err)
					// Siguen en el almacén de antes y se vuelve a intentar al abrir.
					w.SetContent(l.Montar(w, iconos.Bases, ui.NuevoVacio(texto(l, "migrar.fallo"), err.Error())))
					return
				}
				montar(l, w, t, fachada)
			})
		}()
		w.ShowAndRun()
		return nil
	}
	fachada, err := abrirBases(context.Background(), l, nil)
	if err != nil {
		slog.Error("bases: no se pudo abrir la base", "error", err)
		w.SetContent(l.Montar(w, iconos.Bases, ui.NuevoVacioError(t.T("matrix.failed", nil), err.Error())))
		w.ShowAndRun()
		return nil
	}
	montar(l, w, t, fachada)
	w.ShowAndRun()
	return nil
}

// montar pone las bases abiertas en la ventana: la pantalla compartida de Bases, sin lo
// que necesita el servicio.
func montar(l *local.App, w fyne.Window, t *i18n.Translator, fachada *api.Bases) {
	// «Exportar en formatos abiertos»: cada tabla en CSV, en la carpeta de su base.
	l.AlExportarTodo(func(ctx context.Context, carpeta string) error { return exportar.Bases(ctx, fachada, carpeta) })
	p := bases.NuevaPantalla(t, fachada, w)
	// Sin servicio: ni compartir, ni tiempo real, ni formularios públicos (B-05). La
	// actividad sí: la que anota el propio repositorio (B-06).
	p.SinServidor, p.SinFormularios, p.ActividadLocal = true, true, true
	// Una sola persona: no hay organización a la que compartir, y quien mira es siempre
	// la de esta instalación.
	p.Org = func() string { return "" }
	p.Yo = func() string { return l.Espacio.ID }
	p.Guardar = func(nombre string, r io.Reader) (string, error) {
		carpeta, err := ficheros.Carpeta()
		if err != nil {
			return "", err
		}
		return ficheros.Guardar(carpeta, nombre, r)
	}
	p.Elegir = editor.ElegirDelSistema
	p.Almacen = l.Personal() // favoritas, orden, última tabla y vista, anchos…

	// Adjuntos e importar un CSV: soltar los ficheros sobre la ventana, como en la
	// conectada. El texto soltado se pega en la celda sobre la que cae.
	w.SetOnDropped(p.Soltado)
	soltar.AlArrastrar(w, p.Arrastrando)
	soltar.AlSoltar(w, func(x soltar.Soltado) { p.SoltarTexto(x.Texto, x.Posicion) })

	w.SetContent(l.Montar(w, iconos.Bases, p.Objeto()))
	p.Arrancar()
	l.Widget(t, fachada)
	// Una base (`?clase=base&id=<base>`) o un registro (`?clase=registro&id=<base>/<tabla>/<registro>`).
	l.AlAbrirElemento(func(clase, id string) {
		switch clase {
		case "base":
			p.Abrir(id)
		case "tabla": // `<base>/<tabla>` (el Hub)
			if b, tabla, ok := strings.Cut(id, "/"); ok {
				p.AbrirTabla(b, tabla)
			}
		case "registro": // `<base>/<tabla>/<registro>`
			if b, resto, ok := strings.Cut(id, "/"); ok {
				tabla, registro, _ := strings.Cut(resto, "/")
				p.AbrirEnlace(b, tabla, registro)
			}
		}
	})
}

// abrirBases monta el repositorio de Bases sobre la base SQLite de este equipo
// (nucleo/local/tablas) y le pone delante la fachada que usan las pantallas. La primera
// vez pasa a ella lo del almacén de antes, contándolo en avance. El repositorio, que
// cierra la base, se cierra con la app.
func abrirBases(ctx context.Context, l *local.App, avance func(almacen.Avance)) (*api.Bases, error) {
	x, err := tablas.AbrirCon(ctx, l.Espacio.Rutas.Producto("bases"), l.Espacio.ID, tablas.Opciones{Avance: avance})
	if err != nil {
		return nil, err
	}
	repo, err := x.Repositorio()
	if err != nil {
		x.Close()
		return nil, err
	}
	l.AlCerrar(repo.Close)
	// La copia de seguridad la copia abierta, sin cerrarla (copia.BaseAbierta).
	l.AlCerrar(l.Copia.BaseAbierta(x.Ruta(), x.CopiarEnCaliente))
	// La actividad de cada base, en claro junto a la base (B-06).
	repo.Actividad = privateBases.NuevaActividad(filepath.Join(l.Espacio.Rutas.Producto("bases"), privateBases.FicheroActividad))
	// Un adjunto borrado no se recupera aquí: su fichero se suelta y la base lo quita del
	// disco en el acto.
	repo.SoltarAdjuntos = true
	return api.NewBases(sinRed, nil, nil).WithPrivateData(repo)
}
