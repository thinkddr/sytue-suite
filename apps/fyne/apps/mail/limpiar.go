// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// SobreDeRemitente es lo que hace falta de un mensaje para saber si es de alguien y dónde está.
type SobreDeRemitente struct {
	ID, De, Buzon string
	Fecha         time.Time
}

// IDsDelRemitente son los mensajes de esa dirección que están en Recibidos (`entrada`), del
// más reciente al más antiguo. Con `conservar` se deja fuera el más reciente. La búsqueda
// `from:` casa por trozos («ana@» encuentra a «susana@»): aquí la dirección es la misma o no.
//
// Casos con la web en testdata/limpiar-remitente.json.
func IDsDelRemitente(mensajes []SobreDeRemitente, direccion, entrada string, conservar bool) []string {
	quien := mismaDireccion(direccion)
	suyos := slices.DeleteFunc(slices.Clone(mensajes), func(m SobreDeRemitente) bool {
		return quien == "" || mismaDireccion(m.De) != quien || m.Buzon != entrada
	})
	slices.SortStableFunc(suyos, func(a, b SobreDeRemitente) int { return b.Fecha.Compare(a.Fecha) })
	if conservar && len(suyos) > 0 {
		suyos = suyos[1:]
	}
	ids := make([]string, 0, len(suyos))
	for _, m := range suyos {
		ids = append(ids, m.ID)
	}
	return ids
}

// paginasDeLimpiar son las páginas de resultados que se miran: mil mensajes. Con más, el
// número sale con un «+» y se limpia por tandas.
const paginasDeLimpiar = 20

// limpiarRemitente es «Limpiar lo de este remitente…»: archiva o tira sus mensajes de
// Recibidos. Los de otras personas en los mismos hilos se quedan, y nada se borra del todo.
func (b *Buzon) limpiarRemitente(quien Direccion) {
	entrada := b.entradaID()
	lienzo := b.P.Lienzo()
	if entrada == "" || lienzo == nil {
		return
	}
	t := b.P.T
	l := &limpieza{
		b: b, entrada: entrada, quien: quien.Correo,
		ancho: AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width),
		caja:  container.New(ui.Columna{Hueco: tema.Espacio(4)}),
	}
	l.ctx, l.parar = context.WithCancel(b.ctx)
	l.conservar = ui.NuevaCasilla(t.T("cleanup.keepLatest", nil), func(bool) { l.pintar() })
	l.conservar.Marcada = true
	pie := container.New(ui.Fila{Hueco: tema.Espacio(2)})
	for _, x := range []struct {
		rol, clave string
		variante   ui.Variante
	}{{"trash", "action.trash", ui.Secundario}, {"archive", "action.archive", ui.Primario}} {
		c, hay := b.carpetaDeRol(x.rol)
		if !hay {
			continue
		}
		boton := ui.NuevoBoton(t.T(x.clave, nil), func() { l.mover(c) }).Con(x.variante, ui.TallaMD)
		l.botones = append(l.botones, boton)
		pie.Add(boton)
	}
	l.d = ui.NuevoDialogo(t.T("cleanup.title", i18n.Vars{"sender": quien.Correo}), l.caja).Con(ui.DialogoSM, pie)
	l.d.RotuloCerrar = t.T("ui.close", nil)
	l.d.AlCerrar = func() {
		l.parar()
		l.d.Cerrar()
	}
	l.d.Mostrar(lienzo)
	l.contar()
}

// sobresDe busca los mensajes de una dirección, en el servicio o en la bóveda.
func (b *Buzon) sobresDe(ctx context.Context, direccion string) ([]SobreDeRemitente, error) {
	var out []SobreDeRemitente
	for range paginasDeLimpiar {
		ms, err := b.S.Search(ctx, "from:"+mismaDireccion(direccion), len(out), PorPagina)
		if err != nil {
			return nil, err
		}
		for _, x := range ms {
			m := MensajeDe(x)
			s := SobreDeRemitente{ID: m.ID, Buzon: m.CarpetaID, Fecha: m.Recibido}
			if len(m.De) > 0 {
				s.De = m.De[0].Correo
			}
			out = append(out, s)
		}
		if len(ms) < PorPagina {
			break
		}
	}
	return out, nil
}

// limpieza es el diálogo mientras está abierto.
type limpieza struct {
	b              *Buzon
	d              *ui.Dialogo
	caja           *fyne.Container
	ancho          float32
	entrada, quien string
	sobres         []SobreDeRemitente
	contado, fallo bool
	conservar      *ui.Eleccion
	botones        []*ui.Boton
	ctx            context.Context
	parar          context.CancelFunc
}

// contar busca sus mensajes. Cerrar el diálogo lo para.
func (l *limpieza) contar() {
	l.sobres, l.contado, l.fallo = nil, false, false
	l.pintar()
	pedir(l.b, func(context.Context) ([]SobreDeRemitente, error) {
		//nolint:contextcheck // l.ctx cuelga de b.ctx y además se corta al cerrar el diálogo.
		return l.b.sobresDe(l.ctx, l.quien)
	}, func(ms []SobreDeRemitente, err error) {
		if l.ctx.Err() != nil {
			return
		}
		l.sobres, l.contado, l.fallo = ms, err == nil, err != nil
		l.pintar()
	})
}

func (l *limpieza) ids(conservar bool) []string {
	return IDsDelRemitente(l.sobres, l.quien, l.entrada, conservar)
}

// pintar escribe cuántos hay y enciende lo que se puede usar.
func (l *limpieza) pintar() {
	t := l.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	hay := len(l.ids(false))
	var estado fyne.CanvasObject
	switch {
	case l.fallo:
		estado = l.b.franjaReintentar("list.errorTitle", l.contar)
	case !l.contado:
		rueda := ui.NuevaRueda(16, "text", v)
		rueda.Rotulo = t.T("common.loading", nil)
		estado = container.New(ui.Fila{Hueco: tema.Espacio(2)}, rueda,
			ui.NuevoRotulo(t.T("cleanup.counting", nil), tema.TextoSM, ui.Normal, "text"))
	default:
		texto := t.T("cleanup.none", nil)
		if hay > 0 {
			n := numero(hay)
			if len(l.sobres) >= paginasDeLimpiar*PorPagina {
				n += "+"
			}
			texto = t.T("cleanup.found", i18n.Vars{"count": n})
		}
		estado = ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", v).A(l.ancho)
	}
	if hay > 0 {
		l.conservar.Enable()
	} else {
		l.conservar.Disable()
	}
	nada := len(l.ids(l.conservar.Marcada)) == 0
	for _, x := range l.botones {
		x.Inerte = nada
		x.Refresh()
	}
	rehacer(l.caja, estado, l.conservar)
	l.d.Recolocar()
}

func (l *limpieza) mover(dest Carpeta) {
	ids := l.ids(l.conservar.Marcada)
	l.d.AlCerrar()
	l.b.moverSueltos(ids, dest, map[string][]string{l.entrada: ids}, nil)
}

// moverSueltos es `moverIds` de la web: mueve mensajes, estén o no en la lista, y ofrece
// «Deshacer». Si la conversación abierta se queda sin ninguno, se abre la que toque.
// `volver` se llama si vuelven a su sitio, porque falló o porque se deshizo.
func (b *Buzon) moverSueltos(ids []string, dest Carpeta, origenes map[string][]string, volver func()) {
	if len(ids) == 0 {
		return
	}
	fuera := make(map[string]bool, len(ids))
	for _, id := range ids {
		fuera[id] = true
	}
	quitar := func(m api.MailMessage) bool { return fuera[m.ID] }
	enteras := slices.DeleteFunc(slices.Clone(b.P.Bandeja.Conversaciones), func(c Conversacion) bool {
		return slices.ContainsFunc(c.Mensajes, func(m Mensaje) bool { return !fuera[m.ID] })
	})
	vista, antes, antesR := b.vista, b.mensajes, b.resultados
	b.mensajes = slices.DeleteFunc(slices.Clone(antes), quitar)
	b.resultados = slices.DeleteFunc(slices.Clone(antesR), quitar)
	b.quitarYAvanzar(enteras)
	b.pintarLista()
	vars := i18n.Vars{"folder": RotuloCarpeta(b.P.T, dest.Nombre, dest.Rol)}
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, b.S.MoveMany(ctx, ids, dest.ID)
	}, func(_ struct{}, err error) {
		if err != nil {
			b.devolverALaVista(vista, antes, antesR, ids)
			if volver != nil {
				volver()
			}
			b.avisarFallo(err, "error.move", vars)
			b.recargarTrasFallo(len(ids), err)
			return
		}
		b.refrescarContadores()
		u := &triajeDeshacible{origenes}
		b.ultimoTriaje = u
		b.avisarConAccion(ui.AvisoExito, b.P.T.T("triage.moved", vars), "", "compose.undo", func() {
			b.deshacerTriaje(u)
			if volver != nil {
				volver()
			}
		})
	})
}
