// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"errors"
	"mime"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/carrete"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que la galería hace además de enseñar fotos: la selección múltiple y sus acciones
// en lote, la subida, los recuerdos y los atajos a «parecidas».

// ---- Lo que se hace con la selección (ver seleccion.go y app_lote.go) ----

// albumDeLaSeleccion crea un álbum con lo marcado.
func (a *App) albumDeLaSeleccion() {
	fotos := a.seleccionadas()
	if len(fotos) == 0 {
		return
	}
	// Una foto cifrada no cabe en un álbum del servidor: se queda marcada, para llevarla
	// a uno cifrado.
	cifradas := idsDe(soloCifradas(a.marcadas()))
	a.preguntar(a.v.Traduce("gallery.newAlbumTitle"), a.v.T.T("gallery.newAlbumPrompt", i18n.Vars{"count": len(fotos)}),
		a.v.Traduce("gallery.newAlbumCreate"), TituloSugerido(fotos), func(titulo string) {
			a.crearCon(titulo, idsDe(fotos), func(al api.Album, err error) {
				if err != nil {
					a.g.error = a.textoDeFallo(err)
					return
				}
				a.avisarAnyadidas(len(fotos), al)
				a.dejarMarcadas(cifradas)
			})
		})
}

// anyadirSeleccionA mete lo marcado en un álbum que ya existe.
func (a *App) anyadirSeleccionA(al api.Album) {
	ids, cifradas := idsDe(a.seleccionadas()), idsDe(soloCifradas(a.marcadas()))
	if len(ids) == 0 {
		return
	}
	pedirAlbum(a, func(x context.Context, c *api.Photos) (int, error) { return c.AddToAlbum(x, al.ID, ids) }, func(_ int, err error) {
		if err != nil {
			a.g.error = a.textoDeFallo(err)
			return
		}
		a.avisarAnyadidas(len(ids), al)
		a.dejarMarcadas(cifradas)
	})
}

// parecidasALaSeleccion es «Más como estas».
func (a *App) parecidasALaSeleccion() {
	a.avisarCifradasFuera()
	a.AbrirParecidas(idsDe(a.seleccionadas()))
}

// parecidasALosResultados es «Y las que se parecen»: los aciertos de una búsqueda como
// punto de partida para llegar a las que nadie describió.
func (a *App) parecidasALosResultados() { a.AbrirParecidas(idsDe(a.g.fotos)) }

// guardarSeleccionEnSistema deja lo marcado en la galería del sistema (guardarEnSistema).
func (a *App) guardarSeleccionEnSistema() {
	a.avisarCifradasFuera()
	a.guardarEnSistema(a.seleccionadas())
}

// descargarSeleccion exporta en JPEG lo marcado, una a una: las cifradas se descifran
// enteras en memoria. Las que no salen se quedan marcadas, para repetirlo.
func (a *App) descargarSeleccion() { a.descargarFotos(a.marcadas(), true) }

// descargarAlbum baja el álbum abierto entero, como «Descargar el álbum» de la web: ahí
// va en un ZIP; aquí cada foto a la carpeta de descargas, como la selección.
func (a *App) descargarAlbum() { a.descargarFotos(a.uno.fotos, false) }

// descargarFotos exporta en JPEG esas fotos, una a una, a la carpeta de descargas.
func (a *App) descargarFotos(fotos []api.Photo, deLaSeleccion bool) {
	if len(fotos) == 0 || (a.cli == nil && a.cif.galeria == nil) || a.Guardar == nil {
		return
	}
	aviso := &a.g.aviso
	if a.ruta == RutaAlbum {
		aviso = &a.uno.aviso
	}
	bajando := a.v.T.T("gallery.downloadingNative", i18n.Vars{"count": len(fotos)})
	*aviso = bajando
	fuentes := make(map[string]fuenteVisor, len(fotos))
	for _, f := range fotos {
		fuentes[f.ID] = a.fuenteDe(f)
	}
	var ultima atomic.Value // la ruta de la última: todas van a la misma carpeta
	// De una en una: cada original entra entero en memoria.
	a.enLote("descargar", fotos, 1, func(c context.Context, f api.Photo) error {
		ruta, err := a.bajarDe(c, fuentes[f.ID], f, "jpeg")
		if err == nil {
			ultima.Store(ruta)
		}
		return err
	}, func(hechas, fallidas []api.Photo, fallo error, misma bool) {
		if *aviso == bajando {
			*aviso = "" // ya no: lo dice el aviso, con la carpeta
		}
		if ruta, ok := ultima.Load().(string); ok {
			a.avisar(ui.AvisoExito, a.textoGuardadas(len(hechas), ruta), "")
		}
		if deLaSeleccion && misma {
			a.dejarMarcadas(idsDe(fallidas))
		}
		if len(fallidas) == 0 {
			return
		}
		detalle := ""
		if deLaSeleccion && misma {
			detalle = a.v.Traduce("gallery.batchRetry")
		}
		titulo := a.textoDeFallo(fallo)
		if n := len(soloCifradas(fallidas)); n > 0 {
			titulo = a.v.T.T("gallery.encrypted.downloadFailed", i18n.Vars{"count": n})
		}
		a.avisar(ui.AvisoPeligro, titulo, detalle)
	})
}

// planFavoritas es qué hace el corazón de la barra con lo marcado (`planFavoritas` en
// favoritasEnLote.ts): si TODAS son ya favoritas, las quita; si falta alguna, las marca.
// Solo se piden las que cambian.
//
// Una marcada que no está en `fotos` tiene un corazón que no se conoce: entonces no se
// puede decir que TODAS lo sean, y se marca (no cambia nada si ya lo era). Aquí `buscar`
// vacía la selección y no llega a pasar; la regla es la de la web, donde sí.
func planFavoritas(fotos []api.Photo, sel map[string]bool) (valor bool, ids []string) {
	todas, alguna := true, false
	cargada := make(map[string]bool, len(sel))
	for _, f := range fotos {
		if sel[f.ID] {
			alguna = true
			todas = todas && f.Favorite
			cargada[f.ID] = true
		}
	}
	var fuera []string
	for id, si := range sel {
		if si && !cargada[id] {
			fuera = append(fuera, id)
		}
	}
	sort.Strings(fuera)
	valor = len(fuera) > 0 || !alguna || !todas
	for _, f := range fotos {
		if sel[f.ID] && f.Favorite != valor {
			ids = append(ids, f.ID)
		}
	}
	if valor {
		ids = append(ids, fuera...)
	}
	return valor, ids
}

// conFavoritas es la lista tras el lote con SOLO las que el servicio aceptó: en
// «Favoritas», desmarcar las saca; en las demás, cambia su corazón.
func conFavoritas(fotos []api.Photo, hechas []string, valor, soloFavoritas bool) []api.Photo {
	hecha := make(map[string]bool, len(hechas))
	for _, id := range hechas {
		hecha[id] = true
	}
	out := make([]api.Photo, 0, len(fotos))
	for _, f := range fotos {
		if hecha[f.ID] {
			if soloFavoritas && !valor {
				continue
			}
			f.Favorite = valor
		}
		out = append(out, f)
	}
	return out
}

// ---- La subida ----

// CarpetaFotos es `CARPETA_FOTOS`: los originales van a «/Fotos» del Drive de la
// persona, que es donde viven (decisión de almacén de Sytue Fotos).
const CarpetaFotos = "Fotos"

// AnyadirFotos es la acción «Añadir fotos» del widget nativo (`?action=upload`): el
// mismo selector del sistema que el botón de la galería, en «Fotos». Lo elegido se sube
// al confirmar el selector; el enlace solo lo abre. Con el editor abierto no hace nada:
// no se cierra a medias lo que se está editando. En el hilo de la interfaz.
func (a *App) AnyadirFotos() {
	if a.ed != nil {
		return
	}
	if !a.enLineaDeTiempo() {
		a.Ir(RutaFotos)
	}
	a.elegirFicheros()
}

// elegirFicheros es «Añadir fotos»: el selector de ficheros DEL SISTEMA, con varios a
// la vez, como el `<input type="file" multiple accept="image/*">` de la web.
//
// En un álbum abierto es «Subir a este álbum»: lo elegido entra en él.
func (a *App) elegirFicheros() {
	if a.Elegir == nil || a.sub != nil {
		return
	}
	gen, album := a.gen, a.albumDeSubida()
	go func() {
		rutas, err := a.Elegir()
		if err == nil && len(rutas) > 0 {
			a.hilo(gen, func() { a.subirA(encargoSubida{rutas: rutas, album: album}) })
		}
	}()
}

// albumDeSubida es el álbum abierto, a donde va lo que se sube, se suelta o se pega en su
// página; en las demás, ninguno.
func (a *App) albumDeSubida() api.Album {
	if a.ruta != RutaAlbum {
		return api.Album{}
	}
	return a.albumAbierto()
}

// admiteSubir dice si la pantalla abierta recibe ficheros: la galería, y un álbum propio en
// cuanto se han leído sus fotos.
func (a *App) admiteSubir() bool {
	return a.enLineaDeTiempo() || a.ruta == RutaAlbum && a.uno.fotos != nil
}

// Arrastrando es el `dragover`/`dragleave` de la zona de soltar de la web: con ficheros
// arrastrándose por encima de la ventana (true) la galería dice «Suelta para añadir», y
// deja de decirlo al salir, al cancelar o al soltar. Lo conecta el `main` con
// `soltar.AlArrastrar`. Solo se ve donde se puede soltar: la galería y un álbum.
func (a *App) Arrastrando(encima bool) {
	if a.arrastrando == encima {
		return
	}
	a.arrastrando = encima
	if a.admiteSubir() {
		a.pintar()
	}
}

// soltado recibe los ficheros soltados sobre la ventana: la zona de soltar de la web.
func (a *App) soltado(_ fyne.Position, uris []fyne.URI) {
	if a.ed == nil && !a.admiteSubir() {
		return
	}
	rutas := make([]string, 0, len(uris))
	for _, u := range uris {
		if u.Scheme() == "file" {
			rutas = append(rutas, u.Path())
		}
	}
	if a.ed != nil { // en el editor se ponen encima de la foto
		a.ponerFicheros(rutas)
		return
	}
	a.subirA(encargoSubida{rutas: rutas, album: a.albumDeSubida()})
}

// esImagen es `f.type.startsWith('image/')`, con el tipo sacado de la extensión.
func esImagen(ruta string) bool { return strings.HasPrefix(tipoDe(ruta), "image/") }

// admiteVideo dice si ruta es un vídeo que «Añadir fotos» y soltar meten en la fototeca:
// solo con ImportarVideo (Sytue Office, FO-09), y los de `carrete.TipoDe`.
func (a *App) admiteVideo(ruta string) bool {
	return a.ImportarVideo != nil && carrete.EsVideo(carrete.TipoDe(ruta))
}

// tipoDe es el tipo de una foto por su extensión. `mime` no sabe de HEIC ni de HEIF
// donde el sistema no trae su tabla —Android e iOS, que es justo de donde salen, y la
// copia que deja el selector del teléfono conserva el nombre—, y el navegador sí.
func tipoDe(ruta string) string {
	switch ext := strings.ToLower(filepath.Ext(ruta)); ext {
	case ".heic", ".heif", ".avif":
		return "image/" + ext[1:]
	default:
		return mime.TypeByExtension(ext)
	}
}

// subidaEnCurso es lo que se está subiendo. Vive FUERA de la galería: buscar, saltar de
// año o cambiar de sección no puede llevarse ni su progreso ni cómo acaba.
type subidaEnCurso struct {
	hechas, total int
	// parar deja acabar la foto en curso y no empieza otra. Lo lee quien sube.
	parar atomic.Bool
	// sinEmpezar son las fotos de las tandas que esperaban al parar: tampoco suben, y se
	// cuentan con las que faltan.
	sinEmpezar int
}

// encargoSubida es lo que se pide subir.
type encargoSubida struct {
	rutas []string
	// album es en cuál entra lo subido; sin id, se queda en la galería.
	album api.Album
	// alAcabar corre al terminar, salga como salga: borra el temporal de lo pegado.
	alAcabar func()
	// deNuevo es lo que hace «Reintentar»; nil, subir otra vez las que fallaron.
	deNuevo func()
}

// subir sube esas rutas a la galería.
func (a *App) subir(rutas []string) { a.subirA(encargoSubida{rutas: rutas}) }

// subirA deja cada foto en «/Fotos» de Drive y la indexa, DE UNA EN UNA: así el progreso
// es de verdad y una que falla no se lleva a las demás.
func (a *App) subirA(e encargoSubida) {
	empieza := false
	defer func() {
		if !empieza && e.alAcabar != nil {
			e.alAcabar()
		}
	}()
	fotos := a.fotosDeSubida(e.rutas)
	if len(fotos) == 0 {
		return
	}
	if a.cli == nil || (!a.cli.CanImportPrivatePhotos() && a.Drive == nil) || a.vida.Err() != nil {
		return
	}
	if fuera := len(e.rutas) - len(fotos); fuera > 0 {
		a.avisar(ui.AvisoInfo, a.v.T.T("gallery.skippedFiles", i18n.Vars{"count": fuera}), "")
	}
	if a.sub != nil || a.reanudandoImportaciones {
		// Detrás de la de ahora, como en la web: soltar o pegar más no pierde nada.
		e.rutas = fotos
		a.enCola, empieza = append(a.enCola, e), true
		return
	}
	s := &subidaEnCurso{total: len(fotos)}
	a.g.aviso, a.sub = "", s
	a.pintar()
	empieza = true
	a.enSesion(func(vida context.Context) {
		defer ventana.Progreso("photos-subida", -1)
		var res resultadoSubida
		var ids []string
		if e.album.ID != "" && a.driveEnBoveda(vida) {
			res.motivo = ErrDriveCifradoCerrado // un álbum del servidor no admite cifradas
		} else {
			ids = a.subirCadaUna(vida, s, fotos, &res)
		}
		if e.alAcabar != nil {
			e.alAcabar()
		}
		// No va por la generación de la pantalla: cómo acabó se dice estés donde estés.
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		fyne.Do(func() {
			if a.cerrada || vida.Err() != nil || a.sub != s {
				return
			}
			a.sub = nil
			a.subidaAcabada(e, s, res, ids)
			a.siguienteTanda()
			a.pintar()
		})
	})
}

// siguienteTanda empieza la primera de las que esperan, si nada la para.
func (a *App) siguienteTanda() {
	for len(a.enCola) > 0 && a.sub == nil && !a.reanudandoImportaciones {
		e := a.enCola[0]
		a.enCola = a.enCola[1:]
		a.subirA(e)
	}
}

// vaciarCola tira las tandas que esperan y dice cuántas fotos llevaban.
func (a *App) vaciarCola() (fotos int) {
	for _, e := range a.enCola {
		fotos += len(e.rutas)
		if e.alAcabar != nil {
			e.alAcabar()
		}
	}
	a.enCola = nil
	return fotos
}

// fotosDeSubida son las rutas que la galería admite; si no hay ninguna, lo dice.
func (a *App) fotosDeSubida(rutas []string) []string {
	var fotos []string
	for _, r := range rutas {
		if esImagen(r) || a.admiteVideo(r) {
			fotos = append(fotos, r)
		}
	}
	if len(fotos) > 0 {
		return fotos
	}
	if a.ruta == RutaAlbum {
		a.avisar(ui.AvisoInfo, a.v.Traduce("gallery.onlyImages"), "")
	} else {
		a.g.aviso = a.v.Traduce("gallery.onlyImages")
	}
	a.pintar()
	return nil
}

// subirCadaUna sube esas fotos y devuelve los ids de las que han entrado en la galería.
// Corre fuera del hilo de la interfaz.
func (a *App) subirCadaUna(vida context.Context, s *subidaEnCurso, fotos []string, res *resultadoSubida) []string {
	d, err := a.destinoSubida(vida)
	if err == nil {
		_, err = d.carpetaFotos(vida)
	}
	var ids []string
	for i, r := range fotos {
		if vida.Err() != nil || s.parar.Load() {
			break
		}
		id, e := "", err
		ventana.Progreso("photos-subida", float64(i)/float64(len(fotos)))
		switch {
		case e != nil:
		case a.admiteVideo(r):
			id, e = a.ImportarVideo(vida, r)
		default:
			id, e = a.subirUna(vida, d, r)
		}
		res.anotar(r, e)
		if e == nil && id != "" {
			ids = append(ids, id)
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		fyne.Do(func() {
			if a.cerrada || a.sub != s {
				return
			}
			s.hechas = i + 1
			if a.admiteSubir() { // donde se ve el progreso
				a.pintar()
			}
		})
	}
	return ids
}

// driveEnBoveda dice si lo que se suba ahora iría cifrado: la galería del servidor no lo
// puede indexar, así que tampoco cabe en uno de sus álbumes.
func (a *App) driveEnBoveda(vida context.Context) bool {
	if a.DriveDeSubida == nil || a.cli.CanImportPrivatePhotos() {
		return false
	}
	drive, err := a.DriveDeSubida(vida)
	return motivoSubida(err) != "" || err == nil && nuevoDestinoDrive(drive, a.cli).privado()
}

// pararSubida es «Parar»: acaba la foto en curso y no empieza otra, tampoco de las tandas
// que esperan. Lo subido se queda.
func (a *App) pararSubida() {
	if a.sub != nil {
		a.sub.parar.Store(true)
		a.sub.sinEmpezar += a.vaciarCola()
		a.pintar()
	}
}

// progresoSubida es lo que se pinta de la subida en marcha; nil, no hay.
func (a *App) progresoSubida() *ProgresoSubida {
	if a.sub == nil {
		return nil
	}
	p := &ProgresoSubida{
		Texto:    a.v.T.T("gallery.uploading", i18n.Vars{"done": a.sub.hechas, "total": a.sub.total}),
		Fraccion: float64(a.sub.hechas) / float64(a.sub.total),
	}
	if !a.sub.parar.Load() {
		p.AlParar = a.pararSubida
	}
	return p
}

// subidaAcabada dice cómo fue, mete en el álbum lo que iba a uno y vuelve a pedir la línea
// si es lo que se está mirando.
func (a *App) subidaAcabada(e encargoSubida, s *subidaEnCurso, res resultadoSubida, ids []string) {
	if len(res.fallos) > 0 && res.motivo == nil {
		res.deNuevo = e.deNuevo
		if res.deNuevo == nil {
			res.deNuevo = func() { a.subirA(encargoSubida{rutas: res.fallos, album: e.album}) }
		}
	}
	res.album = e.album.ID != ""
	if total := s.total + s.sinEmpezar; s.parar.Load() && s.hechas < total {
		a.avisar(ui.AvisoInfo, a.v.T.T("gallery.uploadStopped", i18n.Vars{"done": s.hechas, "total": total}), "")
		if len(res.fallos)+len(res.sinGaleria)+len(res.cifradas) > 0 {
			a.avisarSubida(s.hechas, res)
		}
	} else {
		a.avisarSubida(s.total, res)
	}
	if len(res.cifradas) > 0 {
		// Ya están en el índice cifrado: la sección las vuelve a leer.
		a.cargarCifradas(false)
	}
	if e.album.ID != "" && len(ids) > 0 {
		a.meterSubidas(e.album, ids)
	}
	hechas := s.hechas - len(res.fallos) - len(res.sinGaleria) - len(res.cifradas)
	if hechas <= 0 || !a.enLineaDeTiempo() || a.g.texto != "" {
		return // al volver a la galería, o al borrar la búsqueda, se pide entera
	}
	// La línea de tiempo se vuelve a pedir desde el principio: las nuevas caen donde les
	// toque por fecha, no arriba por haber llegado las últimas. En la fecha a la que se
	// había saltado y con lo marcado marcado: subir no tiene por qué mover la vista. Y la
	// barra se vuelve a pedir, que las subidas pueden ser de un año que aún no tenía (como
	// la web).
	a.gen++
	a.g = estadoGaleria{desde: a.g.desde, marcas: a.g.marcas}
	a.cerrarVisor()
	a.cargarMas()
	a.pedirAnyos()
}

// meterSubidas añade al álbum lo que se acaba de subir. Si no entra, las fotos ya están en
// la galería: «Reintentar» repite solo el añadir.
func (a *App) meterSubidas(album api.Album, ids []string) {
	a.enSesion(func(vida context.Context) {
		c, fin := a.ctxAlbum(vida)
		defer fin()
		quedan, err := meterDeCienEnCien(c, a.cli, album.ID, ids)
		var fotos []api.Photo
		if len(quedan) < len(ids) {
			fotos, _ = a.cli.AlbumPhotos(c, album.ID) // el álbum sabe el orden; sin él, sale al volver a entrar
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		fyne.Do(func() {
			if a.cerrada || vida.Err() != nil {
				return
			}
			if fotos != nil && a.ruta == RutaAlbum && a.uno.id == album.ID {
				a.uno.fotos = fotos
			}
			if n := len(ids) - len(quedan); n > 0 {
				a.avisarAnyadidas(n, album)
			}
			if err != nil {
				a.avisarCon(ui.AvisoPeligro, a.v.Traduce("album.uploadedNotAdded"), "", "action.retry",
					func() { a.meterSubidas(album, quedan) })
			}
			a.pintar()
		})
	})
}

// meterDeCienEnCien añade esas fotos al álbum y devuelve las que no han entrado.
func meterDeCienEnCien(c context.Context, cli *api.Photos, album string, ids []string) (quedan []string, err error) {
	for len(ids) > 0 {
		n := min(porLlamada, len(ids))
		if _, err := cli.AddToAlbum(c, album, ids[:n]); err != nil {
			return ids, err
		}
		ids = ids[n:]
	}
	return nil, nil
}

// avisarAnyadidas dice cuántas han entrado en un álbum y lleva a él, si no se está ya ahí.
func (a *App) avisarAnyadidas(n int, album api.Album) {
	titulo := a.v.T.T("gallery.addedToAlbum", i18n.Vars{"count": n, "title": album.Title})
	if a.ruta == RutaAlbum && a.uno.id == album.ID || album.CompartidoPor != "" {
		a.avisar(ui.AvisoExito, titulo, "")
		return
	}
	a.avisarCon(ui.AvisoExito, titulo, "", "gallery.viewAlbum", func() { a.AbrirAlbum(album.ID) })
}

// resultadoSubida es cómo acabó cada foto de una subida.
type resultadoSubida struct {
	// Las rutas de las que no entraron.
	fallos, sinGaleria, cifradas []string
	// deNuevo es «Reintentar» con los fallos; album, que iban a uno (y entonces cuántas
	// han entrado lo dice el álbum).
	deNuevo func()
	album   bool
	// motivo es un fallo con su propio mensaje ([motivoSubida]): qué hacer, no un
	// «no se pudo» a secas.
	motivo error
}

func (r *resultadoSubida) anotar(ruta string, err error) {
	switch {
	case err == nil:
	case errors.Is(err, ErrEnBoveda):
		r.cifradas = append(r.cifradas, ruta)
	case errors.Is(err, ErrNoIndexable):
		r.sinGaleria = append(r.sinGaleria, ruta)
	default:
		if motivoSubida(err) != "" {
			r.motivo = err
		}
		r.fallos = append(r.fallos, ruta)
	}
}

// nombresDeRutas son los tres primeros, y «…» si hay más.
func nombresDeRutas(rutas []string) string {
	nombres := make([]string, 0, 3)
	for _, r := range rutas[:min(len(rutas), 3)] {
		nombres = append(nombres, filepath.Base(r))
	}
	texto := strings.Join(nombres, ", ")
	if len(rutas) > len(nombres) {
		texto += "…"
	}
	return texto
}

// avisarSubida dice cómo acabó una subida de `total` fotos. El progreso va en línea; cómo acabó, en el aviso. Lo que está en
// Drive pero la galería no sabe enseñar NO es un fallo: volver a subirlo no lo
// arreglaría; y lo que quedó cifrado en el Drive privado tampoco.
func (a *App) avisarSubida(total int, r resultadoSubida) {
	switch {
	case errors.Is(r.motivo, api.ErrFusionEnCurso):
		// Con los nombres de las que esperan: sin ellos no se sabe cuáles faltan, y volver a
		// subirlas todas las duplica.
		a.avisar(ui.AvisoInfo, a.v.Traduce(claveFusion), a.v.T.T("gallery.uploadFailed", i18n.Vars{"name": nombresDeRutas(r.fallos)}))
	case r.motivo != nil && r.album:
		a.avisar(ui.AvisoPeligro, a.v.Traduce("album.uploadEncrypted"), "")
	case r.motivo != nil:
		a.avisar(ui.AvisoPeligro, a.v.Traduce(motivoSubida(r.motivo)), "")
	case len(r.cifradas) > 0 && len(r.fallos) == 0:
		a.avisar(ui.AvisoExito, a.v.T.T("gallery.uploadedEncrypted", i18n.Vars{"count": len(r.cifradas)}), "")
	case len(r.fallos) > 0:
		titulo, nombres := a.v.T.T("gallery.uploadFailedCount", i18n.Vars{"count": len(r.fallos)}), nombresDeRutas(r.fallos)
		if r.deNuevo == nil {
			a.avisar(ui.AvisoPeligro, titulo, nombres)
		} else {
			a.avisarCon(ui.AvisoPeligro, titulo, nombres, "action.retry", r.deNuevo)
		}
	case len(r.sinGaleria) > 0:
		a.avisar(ui.AvisoAdvertencia, a.v.T.T("gallery.uploadedNotShown", i18n.Vars{"name": nombresDeRutas(r.sinGaleria)}), "")
	case r.album: // lo dice el álbum en cuanto entran
	default: // sin fallos, sin apartadas y sin cifradas: entraron todas
		a.avisar(ui.AvisoExito, a.v.T.T("gallery.uploaded", i18n.Vars{"count": total}), "")
	}
}

// motivoSubida es la clave del mensaje propio de un fallo de subida con el Drive en
// almacenamiento privado, o "" si es un fallo cualquiera:
//
//   - este dispositivo no puede abrir el Drive privado (que se suba desde la web);
//   - el Drive privado no se abrió en lo que se espera a que abra (hay que
//     desbloquearlo arriba: la puerta de la bóveda dice qué le falta);
//   - el del servidor contestó que ya no admite escrituras (pasó a la bóveda con la
//     galería abierta, o no se pudo saber antes): al volver a añadirlas irán cifradas;
//   - la organización se está fusionando: hay que esperar, no es un fallo de las fotos.
func motivoSubida(err error) string {
	switch {
	case errors.Is(err, api.ErrFusionEnCurso):
		return claveFusion
	case errors.Is(err, ErrDriveCifradoNoDisponible):
		return "gallery.uploadVaultUnavailable"
	case errors.Is(err, ErrDriveCifradoCerrado), api.EsUnidadCifrada(err):
		return "gallery.uploadVaultLocked"
	default:
		return ""
	}
}

// ErrDriveCifradoCerrado: el Drive de la persona está en almacenamiento privado y
// este dispositivo aún no lo ha abierto (falta desbloquearlo). Lo devuelven
// [App.DriveDeSubida] y [App.GaleriaCifrada] al pedirlo, mientras se abre; la galería
// espera a que abra ([App.abrirDriveCifrado]) y solo si no abre a tiempo lo cuenta con
// su propio mensaje.
var ErrDriveCifradoCerrado = errors.New("photos: el Drive privado no está abierto")

// ErrDriveCifradoNoDisponible: el Drive de la persona está en almacenamiento privado
// y este dispositivo no puede abrirlo (no tiene Drive privado). Se dice que se suba
// desde la web, no un «no se pudo» a secas.
var ErrDriveCifradoNoDisponible = errors.New("photos: este dispositivo no puede abrir el Drive privado")

// carpetaFotosEn es el id de «/Fotos» en la raíz del Drive, creándola si no está. Con un
// cliente de Drive cualquiera: también el de la copia con la app cerrada, sin App.
func carpetaFotosEn(vida context.Context, drive *api.Drive) (string, error) {
	c, fin := ctx(vida)
	defer fin()
	raiz, err := drive.Root(c)
	if err != nil {
		return "", err
	}
	for cursor := ""; ; {
		hijos, err := drive.Children(c, raiz.ID, cursor)
		if err != nil {
			return "", err
		}
		for _, f := range hijos.Folders {
			if f.Name == CarpetaFotos {
				return f.ID, nil
			}
		}
		if cursor = hijos.NextCursor; cursor == "" {
			break
		}
	}
	f, err := drive.CreateFolder(c, raiz.ID, CarpetaFotos)
	return f.ID, err
}

// subirUna sube una foto elegida o soltada sin sustituir ninguna de «/Fotos» y la
// indexa. Lo que la galería no sabe enseñar (HEIC, WebP, AVIF) se pasa antes a JPEG con
// sus metadatos donde el sistema sabe hacerlo, como en la copia de seguridad; si no, sube
// tal cual y queda en Drive ([ErrNoIndexable]).
func (a *App) subirUna(vida context.Context, d *destinoDrive, ruta string) (id string, err error) {
	s, d, err := a.subirFichero(vida, d, ruta)
	if err != nil {
		return "", err
	}
	return d.apuntar(vida, s.ID)
}

// subirFichero es subirUna sin indexarla: qué ha quedado en Drive y en cuál.
func (a *App) subirFichero(vida context.Context, d *destinoDrive, ruta string) (s Subido, _ *destinoDrive, err error) {
	if d == nil {
		if d, err = a.destinoSubida(vida); err != nil {
			return s, nil, err
		}
	}
	nombre, tipo := filepath.Base(ruta), tipoDe(ruta)
	if !SyphotosMide(tipo) && a.Galeria != nil && a.Galeria.Disponible() {
		jpeg, limpiar, err := a.Galeria.Convertir(vida, ruta)
		defer limpiar()
		if err == nil {
			ruta, tipo = jpeg, "image/jpeg"
			nombre = strings.TrimSuffix(nombre, filepath.Ext(nombre)) + ".jpg"
		}
	}
	s, err = d.Subir(vida, ruta, nombre, tipo)
	return s, d, err
}

// ---- Los recuerdos ----

// prefRecuerdosOcultos es `claveDeHoy()`: ocultarlos vale para HOY, y mañana hay otros.
func prefRecuerdosOcultos(hoy time.Time) string {
	return "sytue-fotos-recuerdos-ocultos:" + hoy.UTC().Format("2006-01-02")
}

// pedirRecuerdos los pide una vez por sesión, salvo que hoy estén ocultos.
func (a *App) pedirRecuerdos() {
	if a.rec.pedidos || a.cli == nil {
		return
	}
	if p := a.prefs(); p != nil && p.Bool(prefRecuerdosOcultos(time.Now())) {
		return
	}
	a.rec.pedidos = true
	gen := a.gen
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		lista, err := a.cli.Memories(c)
		fyne.Do(func() {
			if err != nil || vida.Err() != nil {
				return
			}
			a.rec.lista = lista
			if gen == a.gen {
				//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
				a.pintar()
			}
		})
	})
}

func (a *App) ocultarRecuerdos() {
	if p := a.prefs(); p != nil {
		p.SetBool(prefRecuerdosOcultos(time.Now()), true)
	}
	a.rec.lista = nil
	a.pintar()
}

// fotosDelRecuerdo son las de ese año; ponerRecuerdo las cambia.
func (a *App) fotosDelRecuerdo(anyo int) []api.Photo {
	for _, r := range a.rec.lista {
		if r.Year == anyo {
			return r.Items
		}
	}
	return nil
}

func (a *App) ponerRecuerdo(anyo int, fotos []api.Photo) {
	for i := range a.rec.lista {
		if a.rec.lista[i].Year == anyo {
			a.rec.lista[i].Items = fotos
		}
	}
}

// listasDeRecuerdos son las listas de todos los años, para tenerlas al día.
func (a *App) listasDeRecuerdos() [][]api.Photo {
	out := make([][]api.Photo, 0, len(a.rec.lista)+4)
	for _, r := range a.rec.lista {
		out = append(out, r.Items)
	}
	return out
}

// abrirRecuerdo abre la foto en el visor, que pasa por las de ese año: un recuerdo de 2019
// puede estar tres mil filas más abajo en la línea de tiempo.
func (a *App) abrirRecuerdo(anyo int, id string) {
	if i := posicion(a.fotosDelRecuerdo(anyo), id); i >= 0 {
		a.rec.abierto = anyo
		a.abrirVisor(desdeRecuerdo, i)
	}
}

// pasarRecuerdo es «Ver como presentación»: las de ese año, pasando desde la primera.
func (a *App) pasarRecuerdo(anyo int) {
	if fotos := a.fotosDelRecuerdo(anyo); len(fotos) > 1 {
		a.abrirRecuerdo(anyo, fotos[0].ID)
		a.alternarPase()
	}
}

// guardarRecuerdo es «Guardar como álbum», con la fecha de la primera de nombre propuesto.
func (a *App) guardarRecuerdo(anyo int) {
	fotos := a.fotosDelRecuerdo(anyo)
	if len(fotos) == 0 {
		return
	}
	a.preguntar(a.v.Traduce("similar.saveAlbum"), a.v.T.T("gallery.newAlbumPrompt", i18n.Vars{"count": len(fotos)}),
		a.v.Traduce("gallery.newAlbumCreate"), i18n.FormatDateLong(a.v.T.Locale(), fotos[0].TakenAt.Local()), func(titulo string) {
			a.crearCon(titulo, idsDe(fotos), func(al api.Album, err error) {
				if err != nil {
					a.g.error = a.textoDeFallo(err)
					return
				}
				a.avisarAnyadidas(len(fotos), al)
			})
		})
}
