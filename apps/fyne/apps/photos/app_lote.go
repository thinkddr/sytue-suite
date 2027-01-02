// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"errors"
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
)

// Lo que se hace con las fotos marcadas, en la galería, en un álbum y en un álbum
// cifrado. Todas siguen la misma regla: lo que salió sale de la selección, lo que no se
// queda marcado para repetirlo, y repetirlo no hace dos veces lo mismo.

// avisarDeshacer es un aviso de 10 s con «Deshacer».
func (a *App) avisarDeshacer(titulo string, deshacer func()) {
	a.avisarCon(ui.AvisoExito, titulo, "", "gallery.undo", deshacer)
}

// avisarCon es un aviso con una acción, a la vista lo que dura «Deshacer».
func (a *App) avisarCon(tono ui.TonoAviso, titulo, descripcion, accion string, al func()) {
	av := ui.NuevoAviso(tono, titulo, descripcion)
	av.Duracion = ui.DuracionDeshacer
	av.RotuloAccion = a.v.Traduce(accion)
	av.AlPulsarAccion = al
	a.avisos.Notificar(av)
}

// ---- Favoritas y papelera ----

// favoritasDeLaSeleccion es el corazón de la barra: una escritura por foto que cambia (el
// servicio no tiene lote; la de una cifrada, en su entrada de la bóveda), y la lista
// cambia con las que volvieron bien.
func (a *App) favoritasDeLaSeleccion() {
	sel := a.marcas().seleccion
	if len(sel) == 0 {
		return
	}
	g := a.cif.galeria
	lista := a.fotosALaVista()
	valor, ids := planFavoritas(lista, sel)
	fotos := make([]api.Photo, 0, len(ids))
	for _, id := range ids {
		if !EsCifrada(id) && a.cli == nil {
			continue
		}
		if EsCifrada(id) && g == nil {
			continue
		}
		fotos = append(fotos, api.Photo{ID: id})
	}
	if len(fotos) == 0 {
		return
	}
	cifradas := a.cifradasDe(fotos)
	var cambiadas entradas
	a.enLote("favorita", fotos, ui.EnParalelo, func(c context.Context, f api.Photo) error {
		if !EsCifrada(f.ID) {
			return a.cli.SetFavorite(c, f.ID, valor)
		}
		return cambiarEntrada(c, g, cifradas[f.ID], &cambiadas, func(e *galeriacifrada.Entrada) { e.Favorita = valor })
	}, func(hechas, fallidas []api.Photo, fallo error, misma bool) {
		t := a.nuevaTirada(a.g.fotos, idsDe(hechas), a.gen, a.ruta)
		a.ponerCifradas(g, cambiadas.lista)
		if misma {
			a.ponerFavoritas(idsDe(hechas), valor)
			a.dejarMarcadas(idsDe(fallidas))
		}
		clave := "gallery.unfavorited"
		if valor {
			clave = "gallery.favorited"
		}
		if len(hechas) > 0 {
			a.avisarDeshacer(a.v.T.T(clave, i18n.Vars{"count": len(hechas)}), func() { a.devolverFavoritas(g, hechas, !valor, t) })
		}
		if len(fallidas) > 0 {
			if errors.Is(fallo, api.ErrFusionEnCurso) {
				a.avisarFalloCifrado(fallo)
			} else {
				a.avisar(ui.AvisoPeligro, a.v.T.T("gallery.favoriteFailed", i18n.Vars{"count": len(fallidas)}), "")
			}
		}
	})
}

// devolverFavoritas es el «Deshacer» del corazón de la barra. Solo se escribieron las que
// cambiaban, así que todas tenían el valor contrario. Las que salieron de «Favoritas»
// vuelven a su sitio (`t`).
func (a *App) devolverFavoritas(g *galeriacifrada.Galeria, fotos []api.Photo, valor bool, t tirada) {
	if (a.cli == nil && g == nil) || a.identidad != t.identidad {
		return
	}
	cifradas := a.cifradasDe(fotos)
	var cambiadas entradas
	a.enSesion(func(vida context.Context) {
		hechas, fallidas := ui.EnTandas(fotos, func(f api.Photo) error {
			c, fin := ctx(vida)
			defer fin()
			if !EsCifrada(f.ID) {
				if a.cli == nil {
					return errSinFuente
				}
				return a.cli.SetFavorite(c, f.ID, valor)
			}
			return cambiarEntrada(c, g, cifradas[f.ID], &cambiadas, func(e *galeriacifrada.Entrada) { e.Favorita = valor })
		}, ui.EnParalelo)
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		fyne.Do(func() {
			if a.cerrada || vida.Err() != nil {
				return
			}
			a.ponerCifradas(g, cambiadas.lista)
			ids := idsDe(hechas)
			if valor && a.soloFavoritas() && a.enGaleria(t) {
				vuelven := slices.DeleteFunc(slices.Clone(t.fotos), func(f api.Photo) bool { return !slices.Contains(ids, f.ID) })
				a.g.fotos = reponer(a.g.fotos, vuelven, t.orden)
			}
			a.ponerFavoritas(ids, valor)
			if len(fallidas) > 0 {
				a.avisar(ui.AvisoPeligro, a.v.T.T("gallery.batchFailed", i18n.Vars{"count": len(fallidas)}), "")
			}
			a.pintar()
		})
	})
}

// tirarSeleccion manda lo marcado a la papelera. Las del servidor, SIN preguntar: es
// reversible y lo deshace el aviso (ver deshacer.go). Las cifradas van a la papelera de
// Drive y se preguntan antes; diciendo que no, no se tira ninguna.
func (a *App) tirarSeleccion() {
	marcadas := a.marcadas()
	cifradas, suyas := soloCifradas(marcadas), idsDe(sinCifradas(marcadas))
	if len(cifradas) == 0 {
		a.tirarDelServidor(suyas, nil)
		return
	}
	a.tirarCifradas(cifradas, func(fallidas []string, misma bool) {
		if !misma {
			a.tirarDelServidor(suyas, nil)
			return
		}
		a.dejarMarcadas(append(slices.Clone(suyas), fallidas...))
		a.tirarDelServidor(suyas, fallidas)
	})
}

// tirarDelServidor manda esas fotos a la papelera de Fotos; `quedan` son las que siguen
// marcadas pase lo que pase. Lo que el servicio no acepta se dice y se queda marcado.
func (a *App) tirarDelServidor(ids, quedan []string) {
	lista, gen, ruta := a.g.fotos, a.gen, a.ruta
	if ruta == RutaAlbum {
		lista = a.uno.fotos
	}
	a.tirarSinRepetir(ids, func(nuevas, hechas []string, _ error, misma bool) {
		t := a.nuevaTirada(lista, hechas, gen, ruta)
		// Lo tirado sale de la lista que se vea; la selección y el error son de la
		// galería de cuando se tiró.
		for _, id := range hechas {
			a.g.fotos = quitarFoto(a.g.fotos, id)
			if ruta == RutaAlbum {
				a.uno.fotos = quitarFoto(a.uno.fotos, id)
			}
		}
		if misma {
			no := slices.DeleteFunc(slices.Clone(nuevas), func(id string) bool { return slices.Contains(hechas, id) })
			a.dejarMarcadas(append(no, quedan...))
			if texto := a.v.T.T("gallery.trashFailed", i18n.Vars{"count": len(no)}); len(no) > 0 && ruta == RutaAlbum {
				a.uno.error = texto
			} else if len(no) > 0 {
				a.g.error = texto
			}
		}
		a.avisarTirada(t)
		a.pintar()
	})
}

// ---- Las cifradas (ADR 0086) ----

// cifradasDe son las fotos de la galería cifrada con esos ids de la línea.
func (a *App) cifradasDe(fotos []api.Photo) map[string]galeriacifrada.Foto {
	out := map[string]galeriacifrada.Foto{}
	for _, f := range fotos {
		if c, ok := a.cifradaDeLinea(f.ID); ok {
			out[f.ID] = c
		}
	}
	return out
}

// cambiarEntrada escribe un cambio en la entrada de una foto, releyéndola antes, y la
// apunta en `cambiadas`. Poner un valor dos veces no hace nada, así que se puede repetir.
func cambiarEntrada(c context.Context, g *galeriacifrada.Galeria, f galeriacifrada.Foto, cambiadas *entradas, cambio func(*galeriacifrada.Entrada)) error {
	if g == nil || f.Fichero.ID == "" {
		return galeriacifrada.ErrSinFoto
	}
	e, err := g.Actualizar(c, f.Fichero, cambio)
	if err != nil {
		return err
	}
	f.Entrada, f.ConEntrada = e, true
	cambiadas.poner(f)
	return nil
}

// ponerCifradas deja en el índice leído lo que devolvió un lote, si la galería sigue
// siendo esa.
func (a *App) ponerCifradas(g *galeriacifrada.Galeria, fotos []galeriacifrada.Foto) {
	if g == a.cif.galeria {
		for _, f := range fotos {
			a.cambiarCifrada(f)
		}
	}
}

// tirarCifradas pregunta y manda esas fotos a la papelera de DRIVE, de donde se recuperan.
// Pregunta siempre, aunque además se deshaga: una foto cifrada solo se puede volver a ver
// desde un dispositivo con la bóveda abierta. `listo` corre con las que no salieron.
func (a *App) tirarCifradas(fotos []api.Photo, listo func(fallidas []string, misma bool)) {
	g := a.cif.galeria
	if g == nil || len(fotos) == 0 {
		return
	}
	a.confirmar(a.v.Traduce("viewer.delete"), a.v.T.T("gallery.encrypted.trashConfirm", i18n.Vars{"count": len(fotos)}), a.v.Traduce("viewer.delete"), func() {
		cifradas := a.cifradasDe(fotos)
		a.enLote("tirar", fotos, ui.EnParalelo, func(c context.Context, f api.Photo) error {
			return g.Tirar(c, cifradas[f.ID].Fichero.ID)
		}, func(hechas, fallidas []api.Photo, fallo error, misma bool) {
			if a.cif.galeria == g && len(hechas) > 0 {
				tiradas := make([]galeriacifrada.Foto, len(hechas))
				for i, f := range hechas {
					tiradas[i] = cifradas[f.ID]
				}
				a.cambiarLista(func() { a.quitarCifradas(tiradas) })
				a.avisarDeshacer(a.v.T.T("gallery.encrypted.trashed", i18n.Vars{"count": len(hechas)}), func() { a.devolverCifradas(g, tiradas) })
			}
			if len(fallidas) > 0 {
				if errors.Is(fallo, api.ErrFusionEnCurso) {
					a.avisarFalloCifrado(fallo)
				} else {
					a.avisar(ui.AvisoPeligro, a.v.T.T("gallery.trashFailed", i18n.Vars{"count": len(fallidas)}), "")
				}
			}
			listo(idsDe(fallidas), misma)
		})
	})
}

// quitarCifradas saca del índice leído lo que ya está en la papelera. En la bóveda, su
// entrada y su miniatura se quedan (galeriacifrada/papelera.go): al restaurarla vuelve con
// su fecha, su favorita y sus álbumes.
func (a *App) quitarCifradas(fotos []galeriacifrada.Foto) {
	a.cif.indice.Fotos = slices.DeleteFunc(slices.Clone(a.cif.indice.Fotos), func(f galeriacifrada.Foto) bool {
		return slices.ContainsFunc(fotos, func(x galeriacifrada.Foto) bool { return x.Fichero.ID == f.Fichero.ID })
	})
	a.minisCif.poner(a.cif.galeria, a.cif.indice)
}

// devolverCifradas es el «Deshacer» de [App.tirarCifradas].
func (a *App) devolverCifradas(g *galeriacifrada.Galeria, fotos []galeriacifrada.Foto) {
	a.enSesion(func(vida context.Context) {
		hechas, fallidas := ui.EnTandas(fotos, func(f galeriacifrada.Foto) error {
			c, fin := ctx(vida)
			defer fin()
			return g.Devolver(c, f.Fichero.ID)
		}, ui.EnParalelo)
		fyne.Do(func() {
			if vida.Err() != nil || a.cif.galeria != g {
				return
			}
			a.cambiarLista(func() {
				a.quitarCifradas(hechas) // por si una relectura ya las trajo
				a.cif.indice.Fotos = append(a.cif.indice.Fotos, hechas...)
				slices.SortStableFunc(a.cif.indice.Fotos, func(x, y galeriacifrada.Foto) int {
					return y.Entrada.Tomada.Compare(x.Entrada.Tomada)
				})
			})
			a.minisCif.poner(g, a.cif.indice)
			if len(fallidas) > 0 {
				a.avisar(ui.AvisoPeligro, a.v.T.T("gallery.restoreFailed", i18n.Vars{"count": len(fallidas)}), "")
			} else {
				a.avisar(ui.AvisoExito, a.v.T.T("gallery.restored", i18n.Vars{"count": len(hechas)}), "")
			}
			a.pintar()
		})
	})
}

// cifradasAlAlbum mete en un álbum cifrado las cifradas marcadas.
func (a *App) cifradasAlAlbum(al api.Album) { a.albumDeCifradas(al, true) }

// quitarDelAlbumCifrado saca las marcadas del álbum cifrado abierto. La foto se queda.
func (a *App) quitarDelAlbumCifrado() { a.albumDeCifradas(api.Album{ID: a.cif.album}, false) }

func (a *App) albumDeCifradas(al api.Album, dentro bool) {
	fotos, g := soloCifradas(a.marcadas()), a.cif.galeria
	cifradas, suyas := a.cifradasDe(fotos), idsDe(a.seleccionadas())
	var cambiadas entradas
	a.enLote("album", fotos, ui.EnParalelo, func(c context.Context, f api.Photo) error {
		if g == nil {
			return galeriacifrada.ErrSinFoto
		}
		x := cifradas[f.ID]
		e, err := g.PonerEnAlbum(c, x.Fichero, al.ID, dentro)
		if err == nil {
			x.Entrada, x.ConEntrada = e, true
			cambiadas.poner(x)
		}
		return err
	}, func(hechas, fallidas []api.Photo, motivo error, misma bool) {
		a.ponerCifradas(g, cambiadas.lista)
		if misma {
			a.dejarMarcadas(append(suyas, idsDe(fallidas)...))
		}
		if len(hechas) > 0 {
			texto := a.v.T.T("album.removedCount", i18n.Vars{"count": len(hechas)})
			if dentro {
				texto = a.v.T.T("gallery.addedToAlbum", i18n.Vars{"count": len(hechas), "title": al.Title})
			}
			a.avisar(ui.AvisoExito, texto, "")
		}
		if len(fallidas) > 0 {
			a.avisarFalloCifrado(motivo)
		}
	})
}

// ---- Girar, y copiar y pegar ajustes ----

// cambiarRecetas pone en las listas lo que acaba de cambiar: la huella con la que se piden
// ahora sus variantes y, si giró, sus lados.
func (a *App) cambiarRecetas(cambiadas []recetaCambiada) {
	for _, c := range cambiadas {
		a.huellas.Store(c.id, c.huella)
		for _, t := range []*Fototeca{a.v.Teca, a.v.TecaGrande} {
			if t != nil {
				t.Tirar(c.id)
			}
		}
		if c.giro() {
			a.girarEnListas(c.id)
		}
	}
}

func (a *App) girarEnListas(id string) {
	for _, l := range [][]api.Photo{a.g.fotos, a.uno.fotos, a.enc.fotos, a.vistaSuelta()} {
		if i := posicion(l, id); i >= 0 {
			l[i].Width, l[i].Height = l[i].Height, l[i].Width
		}
	}
}

// recetasDeLaSeleccion cambia la receta de cada foto marcada. Repetirlo sobre las que
// fallaron no lo hace dos veces ([recetasEnLote]). `listo` corre con las que cambiaron y
// cuántas hay ya como se pidió.
func (a *App) recetasDeLaSeleccion(accion string, cambio func(api.Receta) api.Receta, listo func(cambiadas []recetaCambiada, hechas int)) {
	fotos := a.seleccionadas()
	if len(fotos) == 0 || a.cli == nil || a.marcas().enCurso != nil {
		return
	}
	a.avisarCifradasFuera()
	var cambiadas hechasDeReceta
	a.enLote(accion, fotos, ui.EnParalelo, func(c context.Context, f api.Photo) error {
		h, err := a.recetas.una(c, a.cli, accion, f.ID, cambio)
		cambiadas.poner(h)
		return err
	}, func(hechas, fallidas []api.Photo, fallo error, misma bool) {
		a.cambiarRecetas(cambiadas.lista)
		if misma {
			a.dejarMarcadas(idsDe(fallidas))
		}
		listo(cambiadas.lista, len(hechas))
		if len(fallidas) > 0 {
			detalle := a.v.Traduce("gallery.batchRetry")
			if noLaEntiende(fallo) {
				detalle = a.v.Traduce("editor.unsupported")
			}
			a.avisar(ui.AvisoPeligro, a.v.T.T("gallery.batchFailed", i18n.Vars{"count": len(fallidas)}), detalle)
		}
	})
}

// noLaEntiende dice si el servicio ha rechazado la receta: uno sin actualizar contesta 400 a
// un paso que no conoce.
func noLaEntiende(err error) bool {
	var e *api.Error
	return errors.As(err, &e) && e.Status == 400
}

func (a *App) girarSeleccion() {
	a.recetasDeLaSeleccion("girar", girada, func(cambiadas []recetaCambiada, _ int) {
		if len(cambiadas) > 0 {
			a.avisarDeshacer(a.v.T.T("gallery.rotatedCount", i18n.Vars{"count": len(cambiadas)}), func() { a.deshacerRecetasDe(cambiadas) })
		}
	})
}

// copiarAjustes se queda con la receta de la única foto marcada, para pegarla en otras
// mientras la app siga abierta.
func (a *App) copiarAjustes() {
	fotos := a.seleccionadas()
	if len(fotos) != 1 {
		return
	}
	pedir(a, func(c context.Context, cli *api.Photos) (api.Receta, error) { return cli.LeerReceta(c, fotos[0].ID) }, func(r api.Receta, err error) {
		switch {
		case err != nil:
			a.avisar(ui.AvisoPeligro, a.textoDeFallo(err), "")
		case len(r.Pasos) == 0:
			a.avisar(ui.AvisoInfo, a.v.Traduce("gallery.settingsNone"), "")
		default:
			a.ajustes = &r
			a.avisar(ui.AvisoExito, a.v.Traduce("gallery.settingsCopied"), "")
		}
	})
}

// pegarEnSeleccion pega los ajustes copiados en las marcadas. Sin `todo`, ni recorte ni
// giro ([pegarAjustes]). Se deshace desde el aviso.
func (a *App) pegarEnSeleccion(todo bool) {
	if a.ajustes == nil {
		return
	}
	copiada, accion := *a.ajustes, "pegar"
	if todo {
		accion = "pegar-todo"
	}
	a.recetasDeLaSeleccion(accion, func(r api.Receta) api.Receta { return pegarAjustes(r, copiada, todo) }, func(cambiadas []recetaCambiada, hechas int) {
		if hechas == 0 {
			return
		}
		titulo := a.v.T.T("gallery.settingsPasted", i18n.Vars{"count": hechas})
		if len(cambiadas) == 0 {
			a.avisar(ui.AvisoExito, titulo, "") // ya los tenían: no hay qué deshacer
			return
		}
		a.avisarDeshacer(titulo, func() { a.deshacerRecetasDe(cambiadas) })
	})
}

// deshacerRecetasDe es el «Deshacer» de pegar ajustes y de girar varias.
func (a *App) deshacerRecetasDe(cambiadas []recetaCambiada) {
	if a.cli == nil {
		return
	}
	a.enSesion(func(vida context.Context) {
		c, fin := a.ctxAlbum(vida)
		defer fin()
		devueltas, fallidas := deshacerRecetas(c, a.cli, cambiadas)
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		fyne.Do(func() {
			if vida.Err() != nil {
				return
			}
			a.cambiarRecetas(devueltas)
			if fallidas > 0 {
				a.avisar(ui.AvisoPeligro, a.v.T.T("gallery.batchFailed", i18n.Vars{"count": fallidas}), "")
			}
			a.pintar()
		})
	})
}

// ---- Dentro de un álbum ----

// quitarSeleccionDelAlbum saca las marcadas del álbum abierto; siguen en la galería.
// Quitar la que ya no está no hace nada, así que se puede repetir.
func (a *App) quitarSeleccionDelAlbum() {
	id := a.uno.id
	a.quitarMarcadas(func(fuera []string) {
		a.avisarDeshacer(a.v.T.T("album.removedCount", i18n.Vars{"count": len(fuera)}), func() { a.volverAMeter(id, fuera) })
	})
}

func (a *App) quitarMarcadas(listo func(fuera []string)) {
	id := a.uno.id
	a.enLote("quitar", a.marcadas(), ui.EnParalelo, func(c context.Context, f api.Photo) error {
		return a.cli.RemoveFromAlbum(c, id, f.ID)
	}, func(hechas, fallidas []api.Photo, fallo error, misma bool) {
		if misma {
			for _, f := range hechas {
				a.uno.fotos = quitarFoto(a.uno.fotos, f.ID)
			}
			a.dejarMarcadas(idsDe(fallidas))
		}
		if len(hechas) > 0 {
			listo(idsDe(hechas))
		}
		if len(fallidas) > 0 {
			a.avisar(ui.AvisoPeligro, a.v.T.T("gallery.batchFailed", i18n.Vars{"count": len(fallidas)}), a.textoDeFallo(fallo))
		}
	})
}

// volverAMeter deja lo quitado donde estaba: el álbum se vuelve a pedir, que es quien sabe
// el orden.
func (a *App) volverAMeter(album string, ids []string) {
	pedirAlbum(a, func(c context.Context, cli *api.Photos) ([]api.Photo, error) {
		if _, err := cli.AddToAlbum(c, album, ids); err != nil {
			return nil, err
		}
		return cli.AlbumPhotos(c, album)
	}, func(fotos []api.Photo, err error) {
		switch {
		case err != nil:
			a.avisar(ui.AvisoPeligro, a.textoDeFallo(err), "")
		case a.ruta == RutaAlbum && a.uno.id == album:
			a.cambiarLista(func() { a.uno.fotos = fotos })
		}
	})
}

// pasarSeleccionA lleva las marcadas a otro álbum: primero entran en él y después salen de
// este. Si se corta a la mitad están en los dos, nunca en ninguno.
//
// Se deshace desde el aviso, salvo hacia un álbum de otra persona: lo añadido se copió a su
// Drive.
func (a *App) pasarSeleccionA(otro api.Album) {
	aqui, ids := a.uno.id, idsDe(a.marcadas())
	if len(ids) == 0 || a.marcas().enCurso != nil {
		return
	}
	mia := &tanda{accion: "pasar"}
	a.marcas().enCurso = mia
	a.pintar()
	pedirAlbum(a, func(c context.Context, cli *api.Photos) (yaEstaban []string, err error) {
		if otro.CompartidoPor == "" {
			// Las que ya estaban en el otro no las quita el «Deshacer».
			fotos, err := cli.AlbumPhotos(c, otro.ID)
			if err != nil {
				return nil, err
			}
			yaEstaban = idsDe(fotos)
		}
		_, err = cli.AddToAlbum(c, otro.ID, ids)
		return yaEstaban, err
	}, func(yaEstaban []string, err error) {
		if a.marcas().enCurso != mia {
			return
		}
		a.marcas().enCurso = nil
		if err != nil {
			a.avisar(ui.AvisoPeligro, a.textoDeFallo(err), "")
			return
		}
		a.quitarMarcadas(func(fuera []string) {
			titulo := a.v.T.T("album.movedCount", i18n.Vars{"count": len(fuera), "title": otro.Title})
			if otro.CompartidoPor != "" {
				a.avisar(ui.AvisoExito, titulo, "")
				return
			}
			nuevas := slices.DeleteFunc(slices.Clone(fuera), func(id string) bool { return slices.Contains(yaEstaban, id) })
			a.avisarDeshacer(titulo, func() { a.deshacerPase(aqui, otro.ID, fuera, nuevas) })
		})
	})
}

// deshacerPase es el «Deshacer» de pasarSeleccionA: vuelven a este álbum y después salen
// del otro, menos las que ya estaban allí.
func (a *App) deshacerPase(aqui, otro string, ids, nuevas []string) {
	pedirAlbum(a, func(c context.Context, cli *api.Photos) ([]api.Photo, error) {
		if _, err := cli.AddToAlbum(c, aqui, ids); err != nil {
			return nil, err
		}
		for _, id := range nuevas {
			if err := cli.RemoveFromAlbum(c, otro, id); err != nil {
				return nil, err
			}
		}
		return cli.AlbumPhotos(c, aqui)
	}, func(fotos []api.Photo, err error) {
		switch {
		case err != nil:
			a.avisar(ui.AvisoPeligro, a.v.T.T("gallery.batchFailed", i18n.Vars{"count": len(ids)}), a.textoDeFallo(err))
		case a.ruta == RutaAlbum && a.uno.id == aqui:
			a.uno.fotos = fotos
		}
	})
}
