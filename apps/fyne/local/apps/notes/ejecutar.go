// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package notes es Sytue Notepads de Sytue Office: los mismos cuadernos y el mismo
// editor de la suite, con las notas en este equipo y en claro, sin cuenta y sin servidor
// (apps/fyne/PLAN-EDICION-LOCAL.md §6.5).
//
// Comparado con `cmd/notes`: no hay `sesion.Abrir` (ni OIDC ni llavero de sesión), ni
// `cifrado.NewPrivateApplication` (ni Matrix ni dispositivo verificado). El repositorio
// de dominio es el MISMO (`apps/nucleo/notes`), abierto sobre los cuadernos en claro de
// `local/cuadernos` (SQLite; antes, el almacén de `local/almacen`, que se pasa a ellos
// la primera vez), y la pantalla es `notes.NuevaPantalla` con la fachada privada: sin
// `LocalWork` del cifrado, así que el asistente de IA sí se ofrece (N-01, N-09).
//
// No se montan: cuadernos cifrados (D-12), compartir, enlace público, «Compartido
// conmigo», menciones, Rooms, servicios vinculados ni la vista previa de Docs. Sus
// piezas quedan a nil o la pantalla las oculta (`SinCompartir`). El diario, las tareas,
// las etiquetas con estados, los recordatorios, mover, archivar y purgar tienen camino
// local en `notes.Repository` (N-03); los avisos del sistema a su hora son §5.12.
//
// Importar: un `.onex`, Markdown (`.md`, `.zip`) o Evernote (`.enex`) entra como
// cuaderno nuevo por `notes.Repository.ImportNotebook`, en el equipo y sin HTTP, tanto
// por el menú «Importar notas…» de la pantalla como por «Abrir con», los argumentos o
// soltándolo en la ventana.
//
// Ficheros del equipo (N-06, N-07): «Añadir una imagen del equipo…» o soltar una imagen
// sobre el cuaderno crea una nota de imagen con la imagen DENTRO (se ve sin red); soltar
// otro fichero sobre una nota le añade su enlace `file://`, y sobre el cuaderno crea una
// nota con él. El repositorio tiene las reglas de `notes.NewLocal`, que guarda las dos
// cosas. Las
// notas de imagen leen lo mismo que Photos (`local/imagenes`): además de PNG, JPEG, GIF y
// WebP, AVIF, TIFF y BMP (este, guardado en PNG), y HEIC convertida a JPEG con el sistema.
//
// La nota de imagen por URL (imagen_url.go): su imagen se baja solo cuando la persona lo
// pide («Cargar la imagen», o al crearla con la dirección que acaba de escribir), por el
// permiso puntual del portero, y queda dentro de la nota; «Volver a cargar la imagen», en
// el «…» de la nota, la baja otra vez por si ha cambiado en su sitio.
//
// Lo «borrado del todo» se va del disco en el acto, sin compactar nada: la base borra
// sobrescribiendo (`secure_delete`) y vacía su diario WAL poco después de cada escritura
// (`almacen.Vaciado`).
package notes

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/local"

	// AVIF, TIFF y BMP registrados, y HEIC con el sistema: lo que lee Photos.
	"git.sytue.eu/sytue/one/apps/fyne/local/imagenes"
	"git.sytue.eu/sytue/one/apps/fyne/soltar"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/exportar"
	"git.sytue.eu/sytue/one/apps/nucleo/local/indice"
	privateNotes "git.sytue.eu/sytue/one/apps/nucleo/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// Las mismas medidas que la edición conectada.
const (
	anchoInicial = 1280
	altoInicial  = 800
)

func Ejecutar(a fyne.App) error {
	l, err := local.Abrir(a, "notes")
	if err != nil {
		return err
	}
	tema.ElegirCromo(tema.CromoPapel)
	tr, err := l.Traductor(catalogos.Notes())
	if err != nil {
		return fmt.Errorf("no se pudo cargar el catálogo de idiomas: %w", err)
	}

	w := a.NewWindow(a.Metadata().Name)
	if a.Metadata().Name == "" {
		w.SetTitle("Sytue Notepads")
	}
	w.SetPadded(false)
	ventana.Recordar(w, ventana.Principal, fyne.NewSize(anchoInicial, altoInicial))
	ventana.Teclas(w)

	// La primera vez con las notas en el almacén de antes, se pasan a los cuadernos
	// (§5.6, plan B) enseñando cómo va, como Calendar: con 5.000 notas es medio segundo, y
	// más con imágenes dentro (nucleo/local/cuadernos/migrar.go). La vida de los cuadernos
	// es la de la app: se cierran con la ventana (l.AlCerrar).
	if cuadernos.HayQueMigrar(l.Espacio.Rutas.Producto("notes")) {
		avance := l.PantallaDeMigrar(w, iconos.Notes, texto(l, "migrar"), texto(l, "migrar.texto"), nil)
		go func() {
			repo, diario, err := abrirRepositorio(context.Background(), l, avance)
			fyne.Do(func() {
				if err != nil {
					fallanLosCuadernos(l, w, err)
					return
				}
				if err := montar(l, w, tr, repo, diario); err != nil {
					fallanLosCuadernos(l, w, err)
				}
			})
		}()
		w.ShowAndRun()
		return nil
	}
	repo, diario, err := abrirRepositorio(context.Background(), l, nil)
	if err != nil {
		return fmt.Errorf("no se pudieron abrir los cuadernos: %w", err)
	}
	if err := montar(l, w, tr, repo, diario); err != nil {
		return err
	}
	w.ShowAndRun()
	return nil
}

// fallanLosCuadernos dice en la ventana que las notas no se pudieron pasar a los
// cuadernos, y por qué: siguen en el almacén de antes y se vuelve a intentar al abrir.
func fallanLosCuadernos(l *local.App, w fyne.Window, err error) {
	slog.Error("notes: no se pudieron abrir los cuadernos", "error", err)
	w.SetContent(l.Montar(w, iconos.Notes, ui.NuevoVacio(texto(l, "migrar.fallo"), err.Error())))
}

// montar pone las notas abiertas en la ventana: la pantalla compartida de Notepads con
// lo que esta edición le añade. diario es el sellado de los borradores (abrirCuadernos).
func montar(l *local.App, w fyne.Window, tr *i18n.Translator, repo *privateNotes.Repository, diario *offline.Store) error {
	ctx, cancelar := context.WithCancel(context.Background())
	svc, err := api.NewNotes("", nil, nil).WithPrivateData(repo)
	if err != nil {
		cancelar()
		return err
	}

	// Sin monitor de red: no hay servicio al que no llegar, y `hayRed` es siempre cierto.
	p := notes.NuevaPantalla(tr, l.Idioma(), svc, nil, w)
	// El diario sellado local (D-08) guarda la cola de capturas y los borradores del
	// editor, como hacía la edición conectada antes del cifrado de extremo a extremo:
	// un cierre a mitad de escribir no pierde lo escrito.
	alcance := cuadernos.Alcance(l.Espacio.ID)
	p.Almacen = diario
	p.Yo = func() string { return alcance.Subject }
	p.Org = func() string { return alcance.Tenant }
	p.Asistir = l.Asistir()
	l.AlCambiarIA(func() { p.Asistir = l.Asistir() })
	// Sin cuenta no hay «Compartido conmigo» ni cuadernos cifrados (N-05); la copia de
	// uno cifrado se rechaza diciendo por qué.
	p.SinCompartir = true
	p.VolcadoCifrado = texto(l, "volcado.cifrado")
	// Un enlace de una nota a otra, y el que se copia, van con el esquema de la app: aquí no hay
	// web a la que apunten.
	p.AppURL = enlaceDeNotepads
	// Un enlace a un fichero de este equipo (`file://…`) se abre con su app de Sytue
	// Office, o con la del sistema (N-07).
	p.AbrirLocal = func(ruta string) {
		producto, _ := indice.ProductoDeFichero(filepath.Base(ruta))
		if err := l.AbrirEn(producto, ruta); err != nil {
			l.Fallo(w, err)
		}
	}
	// La nota de imagen con la imagen dentro y el enlace al soltar un fichero (N-06, N-07);
	// la de una dirección, a petición y por el portero (imagen_url.go).
	p.FicherosLocales = &notes.FicherosLocales{
		Elegir:      func() ([]string, error) { return ficheros.ElegirImagenes(texto(l, "imagen.elegir")) },
		Rotulo:      texto(l, "imagen.anadir"),
		NoEsImagen:  texto(l, "imagen.noLeible"),
		HEIC:        imagenes.AJPEG,
		BajarImagen: bajarImagen(l.Red),
	}
	// «Añadir al calendario» abre Calendar de este equipo con el formulario relleno (N-08).
	p.CrearEventoFuera = func(titulo, descripcion string) {
		q := url.Values{"action": {"create"}, "title": {titulo}}
		if descripcion != "" && descripcion != titulo {
			q.Set("description", descripcion)
		}
		if err := l.AbrirEnlace(espacio.Esquema("calendar") + ":/events/new?" + q.Encode()); err != nil {
			local.Info(w, titulo, texto(l, "sin.calendar"))
		}
	}

	// «Exportar en formatos abiertos»: cada cuaderno en Markdown (los cifrados no hay).
	l.AlExportarTodo(func(ctx context.Context, carpeta string) error { return exportar.Cuadernos(ctx, repo, carpeta) })
	// Ficheros que llegan: un volcado de cuaderno se importa como cuaderno nuevo.
	l.AlAbrirFichero(func(ctx context.Context, ap api.Apertura) error {
		return importar(ctx, repo, p, w, tr, ap)
	}, func(err error) {
		mensaje := tr.T("import.failed", nil)
		if errors.Is(err, model.ErrEncryptedMigrationRequired) {
			mensaje = texto(l, "volcado.cifrado")
		}
		local.Info(w, tr.T("import.action", nil), mensaje)
	})
	w.SetOnDropped(alSoltarFicheros(l, p))
	// Soltar texto o un enlace sobre el cuaderno crea la nota, como en la edición
	// conectada; los ficheros soltados van por SetOnDropped.
	soltar.AlSoltar(w, func(x soltar.Soltado) { p.Soltar(x.Texto, x.URLs, x.Posicion) })

	// ⌘K lleva a la captura del día: aquí no hay barra de la suite que lo ceda.
	w.Canvas().AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyK, Modifier: fyne.KeyModifierShortcutDefault},
		func(fyne.Shortcut) { p.EnfocarCaptura() })
	w.SetContent(l.Montar(w, iconos.Notes, p.Objeto()))
	// Lo que falte se guarda antes de cerrar, y después se suelta el almacén.
	local.GuardarAlCerrar(w, func(seguir func()) bool {
		if !p.AntesDeCerrar(seguir) {
			return false
		}
		p.Cerrar()
		return true
	})
	l.AlCerrar(cancelar)
	// Recordatorios en el sistema (§5.12).
	despertar := recordar(ctx, l, repo)
	l.AlFondo(func() { p.GuardarYa(); despertar() })
	l.AlVolver(despertar)
	p.Arrancar()
	l.Widget(tr, svc)
	// La nota de un aviso pulsado o del Hub (`?clase=nota&id=…`), en su cuaderno; y los
	// enlaces de la suite a Notepads (`?notebook=…&note=…`, `?link=…`).
	l.AlAbrirElemento(func(clase, id string) {
		switch {
		case clase == "nota":
			go abrirNota(ctx, repo, p, id)
		case clase == local.ClaseAccion && id == local.AccionCrear:
			p.PedirNueva() //nolint:contextcheck // la nota nueva es de la pantalla, no de los recordatorios
		}
	})
	l.AlAbrirEnlace(func(u *url.URL) { p.AtenderEnlace(u) })
	return nil
}

// enlaceDeNotepads compone un enlace a esta app (`sytueoffice-notes:/?notebook=…&note=…`
// en Sytue Office, o `sytue-notes:/…` incrustada en Sytue One).
func enlaceDeNotepads(ruta string) string { return espacio.Esquema("notes") + ":" + ruta }

// alSoltarFicheros atiende los ficheros soltados en la ventana: un volcado de cuaderno se
// importa, como al abrirlo; los demás, sobre una nota o el cuaderno, son su enlace o su
// nota (N-06, N-07). Lo que la pantalla no toma (fuera del cuaderno) va por donde iba:
// importarlo, que dice qué ficheros se importan.
func alSoltarFicheros(l *local.App, p *notes.Pantalla) func(fyne.Position, []fyne.URI) {
	return func(pos fyne.Position, uris []fyne.URI) {
		var otros []string
		for _, u := range uris {
			if u == nil || u.Scheme() != "file" {
				continue
			}
			if esVolcado(u.Path()) {
				l.AbrirLocal(u.Path())
			} else {
				otros = append(otros, u.Path())
			}
		}
		if len(otros) > 0 && !p.SoltarFicheros(otros, pos) {
			for _, r := range otros {
				l.AbrirLocal(r)
			}
		}
	}
}

// abrirRepositorio abre las notas de este equipo (abrirCuadernos) diciendo a avance, si
// no es nil, cómo va la migración, y apunta cerrarlas con la ventana.
func abrirRepositorio(ctx context.Context, l *local.App, avance func(almacen.Avance)) (*privateNotes.Repository, *offline.Store, error) {
	repo, x, diario, err := abrirCuadernos(ctx, l.Espacio.Rutas.Producto("notes"), l.Espacio.ID, avance)
	if err != nil {
		return nil, nil, err
	}
	l.AlCerrar(repo.Close)
	// La copia de seguridad la copia abierta, sin cerrarla (copia.BaseAbierta); deja de
	// hacerlo ANTES de que se cierre: AlCerrar va del último al primero.
	l.AlCerrar(l.Copia.BaseAbierta(x.Ruta(), x.CopiarEnCaliente))
	return repo, diario, nil
}

// abrirCuadernos abre la base de Notepads de la carpeta dir (`local/cuadernos`, SQLite;
// la primera vez pasa a ella lo del almacén de antes), el repositorio de la edición
// conectada sobre ella —con las reglas de `notes.NewLocal`: la nota de imagen con la
// imagen dentro y los enlaces a ficheros del equipo (N-06, N-07)— y el diario sellado de
// los borradores, que sigue en la carpeta. El diario se abre DESPUÉS de la base: migrar
// abre el almacén de antes, que usa ese mismo diario, y lo suelta al acabar.
func abrirCuadernos(ctx context.Context, dir, sujeto string, avance func(almacen.Avance)) (*privateNotes.Repository, *cuadernos.Cuadernos, *offline.Store, error) {
	x, err := cuadernos.AbrirCon(ctx, dir, sujeto, cuadernos.Opciones{Avance: avance})
	if err != nil {
		return nil, nil, nil, err
	}
	repo, err := x.Repositorio()
	if err != nil {
		return nil, nil, nil, err
	}
	diario, err := almacen.AbrirDiario(ctx, dir)
	if err != nil {
		repo.Close() //nolint:contextcheck // cerrar no se cancela
		return nil, nil, nil, err
	}
	return repo, x, diario, nil
}

// abrirNota busca el cuaderno de la nota id y la abre en él, como el enlace de la suite
// `/notebooks/<cuaderno>?note=<nota>`. Una nota que ya no está no abre nada.
func abrirNota(ctx context.Context, repo *privateNotes.Repository, p *notes.Pantalla, id string) {
	libros, err := repo.ListNotebooks(ctx)
	if err != nil {
		return
	}
	for _, c := range libros {
		notas, err := repo.ListNotes(ctx, c.ID)
		if err != nil {
			continue
		}
		for _, n := range notas {
			if n.ID == id {
				u := &url.URL{Path: "/notebooks/" + c.ID, RawQuery: url.Values{"note": {id}}.Encode()}
				fyne.Do(func() { p.AtenderEnlace(u) }) //nolint:contextcheck // la nota abierta vive lo que la pantalla, no la búsqueda que la encontró
				return
			}
		}
	}
}

// extensionesVolcado son las que entiende `model.LeerImportable`.
var extensionesVolcado = []string{".onex", ".md", ".markdown", ".zip", ".enex"}

// importar lee el fichero del equipo y lo da de alta como cuaderno nuevo.
func importar(ctx context.Context, repo *privateNotes.Repository, p *notes.Pantalla, w fyne.Window, tr *i18n.Translator, ap api.Apertura) error {
	nombre, datos, err := local.LeerLocal(ap.Local)
	if err != nil {
		return err
	}
	if !esVolcado(nombre) {
		return errNoEsVolcado
	}
	r, err := repo.ImportNotebook(ctx, datos, nombre)
	if err != nil {
		return err
	}
	//nolint:contextcheck // volver a pedir los cuadernos es de la pantalla, no de la importación
	fyne.Do(func() {
		texto := tr.T("import.done", i18n.Vars{"count": r.Importadas})
		if r.Descartadas > 0 {
			texto = tr.T("import.someSkipped", i18n.Vars{"count": r.Importadas, "skipped": r.Descartadas})
		}
		// Se vuelven a pedir los cuadernos: el nuevo aparece en el árbol.
		p.Arrancar()
		local.Info(w, r.Notebook.Title, texto)
	})
	return nil
}

var errNoEsVolcado = errors.New("notes: el fichero no es un volcado de cuaderno")

func esVolcado(nombre string) bool {
	ext := strings.ToLower(path.Ext(strings.ReplaceAll(nombre, `\`, "/")))
	return slices.Contains(extensionesVolcado, ext)
}

// Textos propios de esta edición (§5.14): español e inglés aquí; los otros veinticuatro
// idiomas, en textos_idiomas.go.
var textos = map[string][2]string{
	"imagen.anadir":   {"Añadir una imagen de este equipo…", "Add an image from this device…"},
	"imagen.elegir":   {"Elige una imagen para la nota", "Choose an image for the note"},
	"imagen.noLeible": {"No se puede leer como imagen o es demasiado grande para una nota. Usa PNG, JPEG, GIF, WebP, AVIF, TIFF o HEIC.", "It can't be read as an image, or it's too big for a note. Use PNG, JPEG, GIF, WebP, AVIF, TIFF or HEIC."},
	"migrar":          {"Poniendo al día tus notas", "Updating your notes"},
	"migrar.texto":    {"Sytue Notepads está pasando tus notas a su almacenamiento nuevo, más rápido. Solo se hace una vez, y el de antes se guarda.", "Sytue Notepads is moving your notes to its new, faster storage. This happens only once, and the old one is kept."},
	"migrar.fallo":    {"No se han podido pasar tus notas al almacenamiento nuevo. Siguen como estaban; se volverá a intentar al abrir Sytue Notepads.", "Your notes could not be moved to the new storage. They are as they were; it will be tried again when you open Sytue Notepads."},
	"sin.calendar":    {"Sytue Calendar de Sytue Office no está instalada en este equipo.", "Sytue Calendar from Sytue Office is not installed on this device."},
	"volcado.cifrado": {"Esta copia es de un cuaderno cifrado y Sytue Office no abre cuadernos cifrados. Descífralo en la app donde lo creaste y vuelve a exportarlo.", "This backup is from an encrypted notebook, and Sytue Office does not open encrypted notebooks. Decrypt it in the app where you created it and export it again."},
}

var tabla = local.Propios{Base: textos, Traducciones: traducciones}

func texto(l *local.App, clave string) string { return tabla.En(l.Idioma(), clave) }
