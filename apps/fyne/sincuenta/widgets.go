// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sincuenta

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/indice"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets/fuentes"
)

// # El widget nativo sin cuenta
//
// Cada app publica en su widget lo que hay en este equipo, con la época de este equipo
// (widgets.AbrirEquipo): el mismo Publicador y las mismas Fuentes que con cuenta, sobre el
// almacén local y sin ningún cliente de Sytue. Con la app cerrada no hay quien lo relea, y el
// widget lo dice; al conectarse, la sesión lo borra (widgets.CerrarEquipo).

// Los almacenes de aquí no avisan de cada escritura, así que se releen: son lecturas del
// disco. One recorre los de todas las apps, y Rooms pregunta a las cuentas de mensajería que
// haya puesto la persona: esos dos van con el latido de siempre.
const latidoDeEquipo = time.Minute

// recientesDeOne son las filas de lo último tocado que lee el widget de One, como las que pide
// al Hub con cuenta.
const recientesDeOne = 8

// principal es el producto del binario: su widget va en el fichero del binario y el de las
// demás apps que lleve dentro, en el de su sección. Vacío, la única que hay.
var principal string

func publicarWidget(l *local.App, t *i18n.Translator, datos any) {
	bundle := l.A.Metadata().ID
	if bundle == "" || !widgets.Disponible() {
		return
	}
	fuente := fuenteDe(l, t, datos)
	if fuente == nil {
		slog.Error("sincuenta: una app sin widget", "app", l.Producto)
		return
	}
	var alcance atomic.Pointer[widgets.Scope]
	o := widgets.OpcionesPublicador{
		Fuente:   fuente,
		Ejecutor: fuentes.EjecutorDeEquipo(l.Producto, datos),
		Vista: func() widgets.View {
			a := alcance.Load()
			switch {
			case a == nil:
				return widgets.View{}
			case principal != "" && principal != l.Producto:
				return widgets.NewViewSeccion(bundle, l.Producto, *a)
			}
			return widgets.NewView(bundle, l.Producto, *a)
		},
	}
	if l.Producto != "one" && l.Producto != "rooms" {
		o.Latido = latidoDeEquipo
	}
	pub := widgets.NuevoPublicador(o)
	vida, parar := context.WithCancel(context.Background())
	l.AlCerrar(func() {
		parar()
		pub.Pausar()
	})
	// Al salir a la pantalla de inicio es cuando se mira el widget, y el teléfono suspende la
	// app segundos después.
	l.AlFondo(func() {
		go func() {
			ctx, basta := context.WithTimeout(vida, widgets.PlazoAlFondo)
			defer basta()
			_ = pub.RefrescarYa(ctx)
		}()
	})
	go func() {
		a, err := widgets.AbrirEquipo(vida)
		if err != nil {
			slog.Warn("sincuenta: el widget se queda sin datos", "app", l.Producto, "error", err)
			return
		}
		alcance.Store(&a)
		if vida.Err() == nil {
			pub.Reanudar()
		}
	}()
}

func fuenteDe(l *local.App, t *i18n.Translator, datos any) widgets.Fuente {
	c := fuentes.Comunes{Zona: func() *time.Location { return time.Local }, Ahora: time.Now, Idioma: l.Idioma}
	if t != nil {
		c.T = func(clave string) string { return t.T(clave, nil) }
	}
	if l.Producto == "one" {
		return fuentes.HoyDeEquipo(c, func(ahora time.Time) (fuentes.Hoy, error) {
			return hoyDe(l.Espacio.Rutas.Datos, ahora), nil
		})
	}
	f, _ := fuentes.DeEquipo(l.Producto, c, datos, l.Espacio.Perfil.Correo)
	return f
}

// hoyDe es lo que la portada de One enseña de los almacenes de las apps, para su widget.
func hoyDe(datos string, ahora time.Time) fuentes.Hoy {
	var h fuentes.Hoy
	hoy := indice.LeerHoy(datos, ahora)
	if hoy.ConCorreo {
		n := int64(hoy.SinLeer)
		h.SinLeer = &n
	}
	for _, e := range hoy.Eventos {
		h.Eventos = append(h.Eventos, api.EventoDeHoy{
			ID: e.ID, Resumen: e.Titulo, Inicio: e.Fecha, Fin: e.Fin, TodoElDia: e.TodoElDia, Lugar: e.Detalle,
		})
	}
	for _, e := range indice.Leer(datos).Recientes(recientesDeOne) {
		h.Recientes = append(h.Recientes, api.HubHit{Source: e.Producto, Kind: e.Clase, ID: e.ID, Title: e.Titulo, Snippet: e.Detalle, Timestamp: &e.Fecha})
	}
	return h
}
