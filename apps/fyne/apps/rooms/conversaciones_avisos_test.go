// SPDX-License-Identifier: Apache-2.0
package rooms

import (
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

func TestAvisoExternoNoRepiteHistorial(t *testing.T) {
	var e estadoActividad
	for _, c := range []struct {
		at   int64
		n    int
		want bool
	}{{1, 6, false}, {2, 6, false}, {3, 7, true}, {4, 0, false}, {400000, 10, false}} {
		if got := e.cambio(api.ExternalChatActivity{At: c.at, Unread: map[string]int{"D123": c.n}}); got != c.want {
			t.Fatalf("at %d: %v", c.at, got)
		}
	}
}

func TestAvisosConElSelectorAbiertoRespetanElSilencioYLaSesion(t *testing.T) {
	anterior := noMolestar
	noMolestar = func() bool { return false }
	t.Cleanup(func() { noMolestar = anterior })
	sa, _ := salaDePrueba(t, servicioConDos())
	sa.cerrarConexionApps = func() { t.Error("el aviso no debe cerrar el asistente") }
	var avisos []string
	sa.AvisarSistema = func(nombre, cuerpo string) {
		if cuerpo != sa.P.T.T("notify.newMessage", nil) {
			t.Error("el aviso debe ser genérico")
		}
		avisos = append(avisos, nombre)
	}
	sa.enFondo = true
	sa.notificarDirectosExternos([]avisoDirectoExterno{{"slack", 1}, {"slack", 1}, {"zoom", 1}, {"google-chat", 1}, {"microsoft-teams", 1}})
	if len(avisos) != 4 || avisos[0] != "Slack" || avisos[1] != "Zoom" {
		t.Fatalf("avisos %v", avisos)
	}
	sa.directosCallados = true
	sa.notificarDirectosExternos([]avisoDirectoExterno{{"slack", 1}})
	sa.directosCallados = false
	sa.enFondo = false
	sa.notificarDirectosExternos([]avisoDirectoExterno{{"zoom", 1}})
	if len(avisos) != 4 {
		t.Fatalf("se avisó con el silencio o la app en primer plano: %v", avisos)
	}
	sa.cerrarConexionApps = nil
}

func TestPulsarAvisoExternoConBorradorMantieneElDialogo(t *testing.T) {
	sa, _ := salaDePrueba(t, servicioConDos())
	sa.ctx, sa.arrancada = t.Context(), true
	sa.CuentasApps = api.NewIntegraciones("https://example.invalid", nil, nil)
	cerrado := false
	sa.cerrarConexionApps = func() { cerrado = true }
	for _, proveedor := range proveedoresConversaciones {
		sa.AbrirServicioPorEnlace(api.DestinoServicioRooms{Servicio: proveedor.id})
		if cerrado {
			t.Fatal("el aviso cerró el borrador")
		}
		aviso := ultimoAviso(sa)
		if aviso == nil || aviso.Titulo != proveedor.nombre+" · "+sa.P.T.T("notify.newMessage", nil) {
			t.Fatalf("falta la indicación del proveedor %s", proveedor.id)
		}
	}
	sa.cerrarConexionApps = nil
}

func TestElRespaldoAbreElServicioSoloEnSuSesion(t *testing.T) {
	anterior := noMolestar
	noMolestar = func() bool { return false }
	t.Cleanup(func() { noMolestar = anterior })
	sa, _ := salaDePrueba(t, servicioConDos())
	sa.enFondo, sa.arrancada, sa.ctx = true, true, t.Context()
	sesion, org := "uno", "acme"
	sa.GeneracionSesion = func() string { return sesion }
	sa.Org = func() string { return org }
	sa.cerrarConexionApps = func() { t.Fatal("no debe cerrar el borrador") }
	var pulsar func()
	sa.AvisarExterno = func(servicio, titulo, cuerpo string, desde time.Time, abrir func()) {
		if servicio != "microsoft-teams" || titulo != "Microsoft Teams" || desde.UnixMilli() != 42 || cuerpo != sa.P.T.T("notify.newMessage", nil) {
			t.Error("el aviso no es genérico o no coincide con el servicio")
		}
		pulsar = abrir
	}
	sa.notificarDirectosExternos([]avisoDirectoExterno{{"microsoft-teams", 42}})
	if pulsar == nil {
		t.Fatal("no se ofreció abrir el aviso")
	}
	antes := ultimoAviso(sa)
	sesion = "dos"
	pulsar()
	sesion, org = "uno", "otra"
	pulsar()
	if antes != ultimoAviso(sa) {
		t.Fatal("un aviso de otra sesión interrumpió esta cuenta")
	}
	org = "acme"
	pulsar()
	if aviso := ultimoAviso(sa); aviso == nil || aviso.Titulo != "Microsoft Teams · "+sa.P.T.T("notify.newMessage", nil) {
		t.Fatal("no se abrió el servicio indicado")
	}
	sa.cerrarConexionApps = nil
}

func TestAvisoDeOtraOrganizacionAlArrancar(t *testing.T) {
	sa, _ := salaDePrueba(t, servicioConDos())
	sa.arrancada = false
	destino := api.DestinoServicioRooms{Servicio: "slack", Organizacion: "acme"}
	sa.AbrirServicioPorEnlace(destino)
	if sa.servicioPorEnlace != destino {
		t.Fatal("el arranque perdió la organización del aviso")
	}
	sa.arrancada, sa.ctx = true, t.Context()
	sa.Org = func() string { return "otra" }
	sa.cerrarConexionApps = func() { t.Fatal("se interrumpió el borrador") }
	antes := ultimoAviso(sa)
	sa.AbrirServicioPorEnlace(sa.servicioPorEnlace)
	if antes != ultimoAviso(sa) {
		t.Fatal("se abrió un aviso que pertenece a otra organización")
	}
	sa.Org = func() string { return "acme" }
	sa.AbrirServicioPorEnlace(sa.servicioPorEnlace)
	if antes == ultimoAviso(sa) {
		t.Fatal("se perdió el aviso de la organización actual")
	}
	sa.cerrarConexionApps = nil
}
