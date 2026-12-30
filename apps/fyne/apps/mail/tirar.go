// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// actualizarAlTirar es el `alRefrescar` de MailApp.tsx: pone al día la lista EN SU SITIO, sin
// esqueleto ni cerrar lo que se lee, y con ella los números del lateral. Con un fallo a la
// vista, el gesto es su «Reintentar».
func (b *Buzon) actualizarAlTirar() {
	if b.P.Menu.EstadoCarpetas == Error || !b.hayLista() {
		b.Reintentar()
		return
	}
	b.cargarEtiquetas()
	b.cargarCuota()
	b.cargarExternas()
	b.refrescarContadores()
	b.recargarEnSitio()
}

// recargarEnSitio vuelve a pedir la primera página de lo que se ve y la funde con lo ya
// bajado (`recargarListaEnSitio`). Un fallo no pinta nada: la lista que hay sigue valiendo.
func (b *Buzon) recargarEnSitio() {
	vista := b.vista
	if q := b.consulta; q != "" {
		if len(b.resultados) > PorPagina {
			return // por posición, sin un borde fiable con el que fundir
		}
		pedir(b, func(ctx context.Context) ([]api.MailMessage, error) {
			return b.S.Search(ctx, q, 0, PorPagina)
		}, func(ms []api.MailMessage, err error) {
			b.mirarRed(err)
			if err == nil && vista == b.vista {
				b.resultados, b.buscaMas = ms, len(ms) == PorPagina
				b.pintarLista()
			}
		})
		return
	}
	if v := b.externa; v != nil {
		if v.Mezclada() && b.masExternos {
			return // un buzón unificado con más páginas mezcladas no tiene cursor que conservar
		}
		x, fuentes, dirs := *v, b.fuentesDe(*v), b.direccionesDeCuentas()
		pedir(b, func(ctx context.Context) (primeraExterna, error) {
			return b.primeraPaginaExterna(ctx, x, fuentes, dirs)
		}, func(p primeraExterna, err error) {
			if err != nil || vista != b.vista || p.entrada != "" {
				return
			}
			if x.Mezclada() {
				b.mensajes, b.mezcla, b.mezclaCaida = p.mensajes, p.mezcla, p.caidas
			} else {
				b.mensajes, b.cursor = fundirPrimeraPagina(b.mensajes, b.cursor, p.mensajes, p.cursor)
			}
			b.ponerAvisoExterno()
			b.pintarLista()
		})
		return
	}
	carpeta, etiqueta, comp, carpetaComp := b.carpetaID, b.etiquetaID, b.compartido, b.carpetaComp
	pedir(b, func(ctx context.Context) (pagina, error) {
		if comp != nil {
			return b.paginaCompartida(ctx, comp.AccountID, carpetaComp, "")
		}
		return b.pagina(ctx, carpeta, etiqueta, "")
	}, func(p pagina, err error) {
		b.mirarRed(err)
		if err == nil && vista == b.vista {
			b.mensajes, b.cursor = fundirPrimeraPagina(b.mensajes, b.cursor, p.mensajes, p.siguiente)
			b.pintarLista()
		}
	})
}

// fundirPrimeraPagina es `fusionarPrimeraPagina` de utils.ts: lo que la página fresca cubre lo
// dice ella, y lo más viejo ya bajado se conserva con su cursor.
func fundirPrimeraPagina(antes []api.MailMessage, cursor string, fresca []api.MailMessage, siguiente string) ([]api.MailMessage, string) {
	if siguiente == "" || len(fresca) == 0 {
		return fresca, siguiente // la carpeta entera, o sin borde que comparar
	}
	ultima := fresca[len(fresca)-1]
	cola := slices.DeleteFunc(slices.Clone(antes), func(m api.MailMessage) bool {
		return porOrdenDeLista(ultima, m) >= 0 ||
			slices.ContainsFunc(fresca, func(f api.MailMessage) bool { return f.ID == m.ID })
	})
	if len(cola) == 0 {
		return fresca, siguiente
	}
	out := append(slices.Clone(fresca), cola...)
	slices.SortFunc(out, porOrdenDeLista)
	return out, cursor
}
