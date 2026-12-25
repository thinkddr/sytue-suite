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
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	l := &limpieza{b: b, entrada: entrada, quien: quien.Correo}
	l.cuenta = ui.NuevoParrafo(t.T("cleanup.counting", nil), tema.TextoSM, ui.Normal, "text", v).
		A(AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width))
	l.conservar = ui.NuevaCasilla(t.T("cleanup.keepLatest", nil), func(bool) { l.poner() })
	l.conservar.Marcada = true
	pie := container.New(ui.Fila{Hueco: tema.Espacio(2)})
	for _, x := range []struct{ rol, clave string }{{"trash", "action.trash"}, {"archive", "action.archive"}} {
		c, hay := b.carpetaDeRol(x.rol)
		if !hay {
			continue
		}
		var boton *ui.Boton
		boton = ui.NuevoBoton(t.T(x.clave, nil), func() { l.mover(c, boton) }).Con(ui.Secundario, ui.TallaMD)
		boton.Inerte = true
		l.botones = append(l.botones, boton)
		pie.Add(boton)
	}
	l.d = ui.NuevoDialogo(t.T("cleanup.title", i18n.Vars{"sender": quien.Correo}), l.cuerpo(l.cuenta)).Con(ui.DialogoSM, pie)
	l.d.RotuloCerrar = t.T("ui.close", nil)
	l.d.Mostrar(lienzo)
	leerEnCon(b, l.d, "list.errorTitle", func(ctx context.Context) ([]SobreDeRemitente, error) {
		return b.sobresDe(ctx, l.quien)
	}, func(ms []SobreDeRemitente) fyne.CanvasObject {
		l.sobres = ms
		l.poner()
		return l.cuerpo(l.cuenta)
	})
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
	entrada, quien string
	sobres         []SobreDeRemitente
	cuenta         *ui.Parrafo
	conservar      *ui.Eleccion
	botones        []*ui.Boton
}

func (l *limpieza) cuerpo(cuenta fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, cuenta, l.conservar)
}

func (l *limpieza) ids() []string {
	return IDsDelRemitente(l.sobres, l.quien, l.entrada, l.conservar.Marcada)
}

// poner escribe cuántos hay y enciende los botones si queda algo que mover.
func (l *limpieza) poner() {
	t := l.b.P.T
	hay := len(IDsDelRemitente(l.sobres, l.quien, l.entrada, false))
	n := numero(hay)
	if len(l.sobres) >= paginasDeLimpiar*PorPagina {
		n += "+"
	}
	texto := t.T("cleanup.found", i18n.Vars{"count": n})
	if hay == 0 {
		texto = t.T("cleanup.none", nil)
	}
	l.cuenta.Texto = texto
	l.cuenta.Refresh()
	verlo(l.conservar, hay > 0)
	nada := len(l.ids()) == 0
	for _, x := range l.botones {
		x.Inerte = nada
		x.Refresh()
	}
}

func (l *limpieza) mover(dest Carpeta, boton *ui.Boton) {
	b, ids := l.b, l.ids()
	if len(ids) == 0 {
		return
	}
	for _, x := range l.botones {
		x.Inerte, x.Cargando = x != boton, x == boton
		x.Refresh()
	}
	carpeta := RotuloCarpeta(b.P.T, dest.Nombre, dest.Rol)
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, b.S.MoveMany(ctx, ids, dest.ID)
	}, func(_ struct{}, err error) {
		l.d.Cerrar()
		if err != nil {
			b.avisar(ui.AvisoPeligro, "error.move", i18n.Vars{"folder": carpeta})
			b.recargarTrasFallo(len(ids), err)
			return
		}
		b.quitarMensajes(ids)
		b.refrescarContadores()
		b.avisarDeshacer(carpeta, map[string][]string{l.entrada: ids})
	})
}

// quitarMensajes saca de las listas unos mensajes sueltos; el hilo que queda sin ninguno se
// va con ellos.
func (b *Buzon) quitarMensajes(ids []string) {
	fuera := make(map[string]bool, len(ids))
	for _, id := range ids {
		fuera[id] = true
	}
	quitar := func(m api.MailMessage) bool { return fuera[m.ID] }
	b.mensajes = slices.DeleteFunc(slices.Clone(b.mensajes), quitar)
	b.resultados = slices.DeleteFunc(slices.Clone(b.resultados), quitar)
	b.pintarLista()
}
