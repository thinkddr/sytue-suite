// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # Lo que pasa al abrir una conversación
//
// Cuándo se marca como leída, qué mensajes se leen de golpe, si el hilo no ha venido entero y
// si quien escribe no había escrito nunca.

// esperaLeido es el plazo de «Tras 3 segundos».
const esperaLeido = 3 * time.Second

// leerAlAbrir marca como leído lo que estaba sin leer, cuando diga Ajustes.
func (b *Buzon) leerAlAbrir(sinLeer []string) {
	b.anularLeido()
	if len(sinLeer) == 0 || b.P.Lector.SoloLectura {
		return
	}
	switch b.marcarLeido() {
	case LeidoAMano:
	case LeidoEspera:
		hilo := b.hiloID
		b.pararLeido = b.Esperar(esperaLeido, func() {
			b.pararLeido = nil
			if hilo == b.hiloID && !b.segundoPlano {
				b.marcarAbiertos(sinLeer)
			}
		})
	default:
		b.marcarAbiertos(sinLeer)
	}
}

// anularLeido para el reloj: la conversación se ha cerrado, se ha cambiado por otra o la app
// ha dejado de verse.
func (b *Buzon) anularLeido() {
	if b.pararLeido != nil {
		b.pararLeido()
		b.pararLeido = nil
	}
}

func (b *Buzon) marcarAbiertos(ids []string) {
	b.marcar(ids, api.MailFlagSeen, true)
	dirs := b.direccionesDeCuentas()
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, b.marcarEnServidor(ctx, ids, api.MailFlagSeen, true, dirs)
	}, func(_ struct{}, err error) {
		if err != nil {
			b.marcar(ids, api.MailFlagSeen, false)
			b.pintarLista()
			return
		}
		// Y SE REFRESCAN LOS CONTADORES: el parche es optimista y el número del
		// lateral sale de las carpetas (o del resumen, si es de una cuenta externa).
		// La web los pedía al mover y no al leer.
		b.refrescarContadoresDe(ids)
	})
}

// apuntarSinLeer guarda lo que estaba sin leer al abrir, antes de marcarlo: el hilo se abre
// por ahí también cuando un momento después llega entero.
func (b *Buzon) apuntarSinLeer(ms []Mensaje) (ids []string) {
	b.P.Lector.SinLeerAlAbrir = map[string]bool{}
	for _, m := range ms {
		if !m.Leido {
			ids = append(ids, m.ID)
			b.P.Lector.SinLeerAlAbrir[m.ID] = true
		}
	}
	return ids
}

// pedirDesplegados lee los mensajes que el lector enseña desplegados: el último y los que
// estaban sin leer.
func (b *Buzon) pedirDesplegados() {
	l := b.P.Lector
	for i, m := range l.Conversacion.Mensajes {
		if i == 0 || !m.Leido || l.SinLeerAlAbrir[m.ID] {
			b.pedirCuerpo(m.ID)
		}
	}
}

// pedirHilo lee la conversación entera. Si no se puede quedan los mensajes de la carpeta y
// una franja que lo dice; sin ninguno que enseñar, el error ocupa el lector.
func (b *Buzon) pedirHilo(hilo string) {
	b.P.Lector.FalloHilo = false
	pedir(b, func(ctx context.Context) ([]api.MailMessage, error) {
		return b.S.Thread(ctx, hilo)
	}, func(ms []api.MailMessage, err error) {
		if hilo != b.hiloID || b.ctx.Err() != nil {
			return
		}
		l := b.P.Lector
		if err != nil {
			l.FalloHilo = true
			if len(l.Conversacion.Mensajes) == 0 {
				l.Estado = estadoDe(err)
			}
			l.Refresh()
			return
		}
		if len(ms) == 0 {
			return
		}
		antes := ultimoDe(l.Conversacion)
		b.hilo = ms
		l.Estado = Listo
		b.pintarHilo()
		b.mirarPrimeraVez()
		l.Refresh()
		b.pedirDesplegados()
		// El último del hilo ENTERO puede no estar en la carpeta: tu respuesta desde
		// Enviados. Y la baja se pregunta por ESE.
		if u := ultimoDe(l.Conversacion); u != antes {
			b.consultarBaja(u)
		}
	})
}

func ultimoDe(c Conversacion) string {
	if len(c.Mensajes) == 0 {
		return ""
	}
	return c.Mensajes[0].ID
}

// reintentarHilo es el «Reintentar» de la franja y del vacío del lector.
func (b *Buzon) reintentarHilo() {
	if b.hiloID == "" {
		return
	}
	l := b.P.Lector
	if len(l.Conversacion.Mensajes) == 0 {
		l.Estado = Cargando
	}
	b.pedirHilo(b.hiloID)
	l.Refresh()
}

// ---- «Es la primera vez que te escribe» ----

// mirarPrimeraVez busca si con quien manda el último mensaje se había hablado antes. Son dos
// búsquedas en el buzón que se mira —con la bóveda, aquí mismo—, sin esperarlas para leer, y
// una vez por dirección mientras dure la sesión.
func (b *Buzon) mirarPrimeraVez() {
	c := b.P.Lector.Conversacion
	if len(c.Mensajes) == 0 || b.P.Lector.SoloLectura || b.compartido != nil || b.externa != nil ||
		strings.HasPrefix(c.HiloID, "msg:") || esExterno(c.Mensajes[0].ID) || b.enSpam() ||
		slices.Contains([]string{"sent", "drafts"}, b.rolVista()) || len(c.Mensajes[0].De) == 0 {
		return
	}
	quien := mismaDireccion(c.Mensajes[0].De[0].Correo)
	if quien == "" || slices.ContainsFunc(b.direccionesPropias(), func(p string) bool { return mismaDireccion(p) == quien }) {
		return
	}
	if b.conocidos == nil {
		b.conocidos = map[string][][]Encontrado{}
	}
	if _, ya := b.conocidos[quien]; ya {
		return
	}
	b.conocidos[quien] = nil // en camino
	pedir(b, func(ctx context.Context) ([][]Encontrado, error) {
		var out [][]Encontrado
		for _, op := range []string{"from:", "to:"} {
			ms, err := b.S.Search(ctx, op+quien, 0, limitePrimeraVez)
			if err != nil {
				return nil, err
			}
			out = append(out, encontradosDe(ms))
		}
		return out, nil
	}, func(xs [][]Encontrado, err error) {
		if err != nil {
			delete(b.conocidos, quien) // no se sabe: no se dice
			return
		}
		b.conocidos[quien] = xs
		b.P.Lector.Refresh()
	})
}

func encontradosDe(ms []api.MailMessage) []Encontrado {
	out := make([]Encontrado, 0, len(ms))
	for _, x := range ms {
		m := MensajeDe(x)
		e := Encontrado{Hilo: m.HiloID}
		if len(m.De) > 0 {
			e.De = m.De[0].Correo
		}
		for _, d := range append(slices.Clone(m.Para), m.CC...) {
			e.Para = append(e.Para, d.Correo)
		}
		out = append(out, e)
	}
	return out
}

// esPrimeraVez es lo que el lector pregunta del último mensaje.
func (b *Buzon) esPrimeraVez(m Mensaje) bool {
	if len(m.De) == 0 || b.enSpam() || esExterno(m.ID) {
		return false
	}
	quien := mismaDireccion(m.De[0].Correo)
	xs := b.conocidos[quien]
	return len(xs) > 0 && !slices.ContainsFunc(xs, func(e []Encontrado) bool {
		return !EsPrimeraVez(e, b.hiloID, quien)
	})
}

// ---- Lo que Ajustes cambia del lector ----

// ponerRespuestaPorDefecto lleva al lector a quién contesta el botón principal.
func (b *Buzon) ponerRespuestaPorDefecto() {
	l := b.P.Lector
	l.ATodos = normalizarRespuesta(b.guardado(ClaveRespuesta)) == RespondeATodo
	l.Refresh()
}

// ponerTamanoTexto guarda el tamaño del cuerpo de los mensajes y lo aplica a lo que se lee.
func (b *Buzon) ponerTamanoTexto(n int) {
	b.guardarAqui(ClaveTamanoTexto, n)
	b.P.Lector.ponerTamano(b.tamanoTexto())
}

// ---- Remitentes importantes ----

func (b *Buzon) esImportante(direccion string) bool {
	quien := mismaDireccion(direccion)
	return quien != "" && slices.Contains(b.importantes(), quien)
}

// marcarImportante pone o quita a alguien de los importantes de este dispositivo.
func (b *Buzon) marcarImportante(direccion string, si bool) {
	quien := mismaDireccion(direccion)
	lista := slices.DeleteFunc(b.importantes(), func(d string) bool { return d == quien })
	if si {
		if len(lista) >= TopeImportantes {
			b.avisar(ui.AvisoInfo, "vip.limit", map[string]any{"count": TopeImportantes})
			return
		}
		lista = append([]string{quien}, lista...)
	}
	b.guardarAqui(ClaveImportantes, lista)
	if len(lista) == 0 && b.P.Bandeja.Filtro == FiltroImportantes {
		b.ElegirFiltro(FiltroTodas) // su botón ya no está para quitarlo
		return
	}
	b.pintarLista()
}
