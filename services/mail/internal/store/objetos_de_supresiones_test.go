// SPDX-License-Identifier: Apache-2.0

package store

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

type almacenAnotado struct{ borradas []string }

func (a *almacenAnotado) Delete(_ context.Context, t tenancy.Tenant, key string) error {
	a.borradas = append(a.borradas, t.Slug+"|"+key)
	return nil
}

// El trabajador de las supresiones solo borra objetos de la entrada privada de
// Mail, dentro del prefijo de su organización. Una fila que nombrara otra cosa
// —un .eml, la entrada de Calendar, una ruta que se sale del prefijo, el espacio
// compartido— no borra nada, aunque el CHECK de la tabla ya lo impida.
//
// VISTO EN ROJO (2026-12-13): sin comprobar la clave ni la organización antes de
// llamar al almacén, se borraban las seis filas inválidas.
func TestElBorradoDeObjetosPrivadosSoloTocaLaEntradaPrivadaDeMail(t *testing.T) {
	ctx := context.Background()
	a := &almacenAnotado{}
	valido := ObjetoPrivadoPorBorrar{Slug: "acme", Clave: "private-ingress/mail/3f1c-ab_9.age"}
	if err := borrarObjetoPrivado(ctx, a, valido); err != nil {
		t.Fatal(err)
	}
	if len(a.borradas) != 1 || a.borradas[0] != "acme|private-ingress/mail/3f1c-ab_9.age" {
		t.Fatalf("borradas %v", a.borradas)
	}
	for _, o := range []ObjetoPrivadoPorBorrar{
		{Slug: "acme", Clave: "messages/9c/1.eml"},
		{Slug: "acme", Clave: "private-ingress/calendar/x.age"},
		{Slug: "acme", Clave: "private-ingress/mail/../../otra/x.age"},
		{Slug: "acme", Clave: "shared/mensajes/acme/x.age"},
		{Slug: "acme", Clave: "private-ingress/mail/x.age/"},
		{Slug: "Acme Corp", Clave: "private-ingress/mail/x.age"},
	} {
		if err := borrarObjetoPrivado(ctx, a, o); !errors.Is(err, ErrObjetoPrivadoInvalido) {
			t.Errorf("%+v: %v", o, err)
		}
	}
	if len(a.borradas) != 1 {
		t.Fatalf("se borró lo que no era de la entrada privada de Mail: %v", a.borradas[1:])
	}
}

// Un .eml compartido de la cola solo se borra con su fila de blob_refs en cero, sin
// ningún mensaje que lo use y sin captura que lo retenga. Sin fila, o con
// referencias, se deja; con mensajes que lo usan y el contador en cero, se corrige
// el contador y no se borra; con la captura de alguien reteniéndolo, se espera.
//
// VISTO EN ROJO (2026-12-14): sin mirar los usos, «en cero con mensajes» salía a
// borrar; y tomando la falta de fila por un cero, «sin fila» también.
// VISTO EN ROJO (2026-12-14): sin mirar la captura, «en cero, sin mensajes y
// retenido» salía a borrar.
func TestElEmlCompartidoSoloSeBorraSinReferenciasNiMensajes(t *testing.T) {
	for _, c := range []struct {
		nombre   string
		existe   bool
		refs     int
		usos     int64
		retenido bool
		quiere   accionMensajeCompartido
	}{
		{"sin fila", false, 0, 0, false, dejarMensaje},
		{"vuelto a usar", true, 1, 1, false, dejarMensaje},
		{"en cero con mensajes", true, 0, 2, false, corregirMensaje},
		{"en cero con mensajes y retenido", true, 0, 2, true, corregirMensaje},
		{"en cero, sin mensajes y retenido", true, 0, 0, true, esperarMensaje},
		{"en cero sin mensajes", true, 0, 0, false, borrarMensaje},
	} {
		if got := decidirMensajeCompartido(c.existe, c.refs, c.usos, c.retenido); got != c.quiere {
			t.Errorf("%s: %d, quiere %d", c.nombre, got, c.quiere)
		}
	}
}

// La cola admite los .eml compartidos con la forma que tienen: el de una
// organización y el de antes, común a todas. Nada más del espacio compartido.
//
// VISTO EN ROJO (2026-12-14): con la expresión aceptando todo `shared/`, pasaban
// las tres claves del espacio compartido que no son un .eml compartido.
func TestLaColaSoloAdmiteEmlsCompartidos(t *testing.T) {
	hash := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	for _, k := range []string{"shared/mensajes/acme/" + hash + ".eml", "shared/mensajes/" + hash + ".eml"} {
		if !claveDeMensajeCompartido.MatchString(k) {
			t.Errorf("%s no se admite", k)
		}
	}
	for _, k := range []string{
		"shared/drive/acme/" + hash,
		"shared/mensajes/acme/../" + hash + ".eml",
		"shared/mensajes/ACME/" + hash + ".eml",
		"private-ingress/mail/x.age",
	} {
		if claveDeMensajeCompartido.MatchString(k) {
			t.Errorf("%s se admite", k)
		}
	}
}

// Una clave propia de la cola (0050) no tiene contador: se deja si algo la usa (un
// mensaje de cualquier organización o un envío de la cola de salida), espera si una
// captura la retiene o una retención legal alcanza a su cuenta, y solo se borra sin
// nada de eso.
//
// VISTO EN ROJO (2026-12-14): sin mirar la retención legal, «sin usos y con una
// retención legal» salía a borrar.
// VISTO EN ROJO (2026-12-14): mirando la captura antes que los usos, «con usos y
// retenida» esperaba en la cola en vez de salir de ella.
func TestLaClavePropiaSoloSeBorraSinUsosNiRetenciones(t *testing.T) {
	for _, c := range []struct {
		nombre    string
		usos      int64
		retenida  bool
		retencion bool
		quiere    accionMensajeCompartido
	}{
		{"con usos", 1, false, false, dejarMensaje},
		{"con usos y retenida", 2, true, true, dejarMensaje},
		{"sin usos y retenida", 0, true, false, esperarMensaje},
		{"sin usos y con una retención legal", 0, false, true, esperarMensaje},
		{"sin nada", 0, false, false, borrarMensaje},
	} {
		if got := decidirClavePropia(c.usos, c.retenida, c.retencion); got != c.quiere {
			t.Errorf("%s: %d, quiere %d", c.nombre, got, c.quiere)
		}
	}
}

// Una retención legal alcanza a la clave propia de una cuenta si es de toda la
// organización o de esa persona. Si la cuenta ya no está, no se sabe de quién era el
// correo y basta cualquiera: en la duda no se borra.
//
// VISTO EN ROJO (2026-12-14): mirando solo al sujeto también sin cuenta, «sin
// cuenta, con la retención de otra persona» no alcanzaba y la clave salía a borrar.
func TestUnaRetencionLegalAlcanzaLaClavePropiaDeSuCuenta(t *testing.T) {
	deBea := pg.LegalHolds{Subjects: map[string]bool{"bea": true}, Activas: 1}
	deTodos := pg.LegalHolds{Tenant: true, Activas: 1}
	for _, c := range []struct {
		nombre   string
		holds    pg.LegalHolds
		sujeto   string
		conocida bool
		quiere   bool
	}{
		{"sin retenciones", pg.LegalHolds{}, "ana", true, false},
		{"la de otra persona", deBea, "ana", true, false},
		{"la suya", deBea, "bea", true, true},
		{"la de toda la organización", deTodos, "ana", true, true},
		{"sin cuenta y sin retenciones", pg.LegalHolds{}, "", false, false},
		{"sin cuenta, con la retención de otra persona", deBea, "", false, true},
	} {
		if got := retencionAlcanzaClavePropia(c.holds, c.sujeto, c.conocida); got != c.quiere {
			t.Errorf("%s: %v, quiere %v", c.nombre, got, c.quiere)
		}
	}
}

// La cola admite las claves propias con la forma que tienen (`messages/<cuenta>/
// <id>.eml`), y la expresión es la misma que el CHECK de la 0050: si una cambia sin
// la otra, o la cola rechaza lo que el trabajador sabe borrar, o el trabajador deja
// en la cola lo que la base admite.
//
// VISTO EN ROJO (2026-12-14): con `[0-9a-zA-Z-]+` en lugar de la forma de un UUID,
// pasaban la cuenta en mayúsculas y la que no es un UUID, y la expresión ya no
// estaba en la migración.
func TestLaColaAdmiteLasClavesPropiasConSuForma(t *testing.T) {
	cuenta := "3f1c2d4e-5a6b-4c7d-8e9f-0a1b2c3d4e5f"
	for _, k := range []string{"messages/" + cuenta + "/a1_b-2.eml"} {
		if !claveDeMensajePropio.MatchString(k) {
			t.Errorf("%s no se admite", k)
		}
	}
	for _, k := range []string{
		"messages/" + cuenta + "/../x.eml",
		"messages/" + cuenta + "/x.age",
		"messages/3F1C2D4E-5A6B-4C7D-8E9F-0A1B2C3D4E5F/x.eml",
		"messages/no-es-una-cuenta/x.eml",
		"tenants/acme/messages/" + cuenta + "/x.eml",
		"shared/mensajes/acme/x.eml",
	} {
		if claveDeMensajePropio.MatchString(k) {
			t.Errorf("%s se admite", k)
		}
	}
	sql, err := os.ReadFile("../../db/migrations/0050_claves_propias_retenidas.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	// Sin el grupo que captura la cuenta, que no cambia lo que se admite.
	expresion := strings.NewReplacer("(", "", ")", "").Replace(claveDeMensajePropio.String())
	if strings.Count(string(sql), "key ~ '"+expresion+"'") != 2 {
		t.Fatal("la expresión de las claves propias no es la de los dos CHECK de la 0050")
	}
}

// Con la cuenta ya borrada, la retención de la clave propia se buscaba solo con el
// slug anotado al purgar el mensaje. Si esa organización se fusionó después en otra,
// sus retenciones se fueron al destino y el trabajador borraba el objeto por encima
// de la retención de la organización de ahora. Se sigue cada nombre a sus sucesores,
// como el barrido de Drive, y con una fusión en curso se espera.
//
// VISTO EN ROJO (2026-12-14): mirando solo el slug anotado, la retención de toda la
// organización «b», en la que se fusionó «a», no frenaba el borrado.
func TestLaRetencionDeUnaClavePropiaSigueALaOrganizacionDeAhora(t *testing.T) {
	retenciones := map[string]pg.LegalHolds{"b": {Tenant: true, Activas: 1}}
	consulta := func(sucesores map[string][]string, enFusion map[string]bool) consultaDeRetencion {
		return consultaDeRetencion{
			sucesores: func(org string) ([]string, bool, error) {
				if s, ok := sucesores[org]; ok {
					return s, enFusion[org], nil
				}
				return []string{org}, enFusion[org], nil
			},
			retenciones: func(org string) (pg.LegalHolds, error) { return retenciones[org], nil },
		}
	}
	casos := []struct {
		nombre    string
		sucesores map[string][]string
		enFusion  map[string]bool
		orgs      []string
		quiere    bool
	}{
		{"a se fusionó en b, que tiene una retención", map[string][]string{"a": {"a", "b"}}, nil, []string{"a"}, true},
		{"a sigue abierta y sin retención", nil, nil, []string{"a"}, false},
		{"a está a mitad de una fusión", nil, map[string]bool{"a": true}, []string{"a"}, true},
		{"la cuenta está ahora en b", nil, nil, []string{"a", "b"}, true},
	}
	for _, c := range casos {
		got, err := consulta(c.sucesores, c.enFusion).retenida(c.orgs, "", false)
		if err != nil || got != c.quiere {
			t.Errorf("%s: retenida = %v, %v; quiero %v", c.nombre, got, err, c.quiere)
		}
	}
}
