// SPDX-License-Identifier: Apache-2.0

package store

import (
	"errors"
	"slices"
	"testing"
)

// Qué hace el barrido con cada candidato. Lo que sigue en uso sale de la cola sin
// borrarse, haya que esperar o no; lo que hay que esperar (una retención, una
// fusión en curso) se aplaza, sea propio o compartido; lo que no se sabe dónde
// está se aparta sin borrarlo; lo demás se borra.
//
// VISTO EN ROJO (2026-12-13): sin el caso de esperar en decidirCandidato, una
// clave retenida salía a borrar.
// VISTO EN ROJO (2026-12-14): sin el caso de sinAlmacen en decidirCandidato, «sin
// almacén» salía a borrar.
func TestElBarridoDecideQueHacerConCadaCandidato(t *testing.T) {
	for _, c := range []struct {
		nombre string
		vista  vistaDeCandidato
		quiere accionCandidato
	}{
		{"libre", vistaDeCandidato{}, borrarCandidato},
		{"en uso", vistaDeCandidato{enUso: true}, soltarCandidato},
		{"retenida", vistaDeCandidato{esperar: true}, aplazarCandidato},
		{"en uso y retenida", vistaDeCandidato{enUso: true, esperar: true}, soltarCandidato},
		{"sin almacén", vistaDeCandidato{sinAlmacen: true}, apartarCandidato},
		{"sin almacén y en uso", vistaDeCandidato{sinAlmacen: true, enUso: true}, soltarCandidato},
		{"sin almacén y retenida", vistaDeCandidato{sinAlmacen: true, esperar: true}, aplazarCandidato},
	} {
		if got := decidirCandidato(c.vista); got != c.quiere {
			t.Errorf("%s: %d, quiere %d", c.nombre, got, c.quiere)
		}
	}
	if !(BlobCandidato{Clave: "files/x", Organizacion: "acme"}).Propia() || (BlobCandidato{Clave: "shared/drive/acme/abc"}).Propia() {
		t.Fatal("Propia no distingue la clave de una organización de la compartida")
	}
}

// baseDeMentira contesta como la base a consultaDeCandidato: qué nombres tiene hoy
// cada organización, qué claves usa cada una y quién está en retención en cada
// nombre ("" es la retención de toda la organización).
type baseDeMentira struct {
	sucesores   map[string][]string
	enFusion    map[string]bool
	usadas      map[string][]string
	retenciones map[string][]string
	// prefijos es blobs_prefijo_real: clave → organización ("" es NULL, no se
	// sabe); una clave que no está no la movió ninguna fusión.
	prefijos  map[string]string
	preguntas []string
}

func (b *baseDeMentira) consulta() consultaDeCandidato {
	return consultaDeCandidato{
		sucesores: func(org string) ([]string, bool, error) {
			b.preguntas = append(b.preguntas, "sucesores "+org)
			if n, ok := b.sucesores[org]; ok {
				return n, b.enFusion[org], nil
			}
			return []string{org}, b.enFusion[org], nil
		},
		enUsoEn: func(orgs []string, clave string) (bool, error) {
			for _, o := range orgs {
				if slices.Contains(b.usadas[o], clave) {
					return true, nil
				}
			}
			return false, nil
		},
		retenidaEn: func(orgs []string, persona string) (bool, error) {
			b.preguntas = append(b.preguntas, "retención "+persona)
			for _, o := range orgs {
				if slices.Contains(b.retenciones[o], "") || (persona != "" && slices.Contains(b.retenciones[o], persona)) {
					return true, nil
				}
			}
			return false, nil
		},
		prefijo: func(clave string) (string, bool, error) {
			org, ok := b.prefijos[clave]
			return org, ok, nil
		},
	}
}

// Lo retenido no se borra aunque la organización haya cambiado de nombre: una
// fusión o un renombrado mueven legal_holds al nombre nuevo y dejan el objeto bajo
// el viejo, así que la retención se busca en todos los nombres. Lo mismo para saber
// si algo de la organización —un cifrado, que también se mueve— usa la clave. Y a
// mitad de una fusión se espera.
//
// VISTO EN ROJO (2026-12-13): con mirar preguntando la retención y el uso solo con
// el nombre guardado en la cola ([]string{org}), «renombrada con retención…» y «en
// uso con el nombre nuevo» salían a borrar.
func TestLoRetenidoNoSeBorraAunqueLaOrganizacionCambieDeNombre(t *testing.T) {
	propia := BlobCandidato{Clave: "files/a/objeto", Organizacion: "acme"}
	ana := []PersonaDeBaja{{Organizacion: "acme", Persona: "ana"}}
	renombrada := map[string][]string{"acme": {"acme", "acme-sl"}}
	for _, c := range []struct {
		nombre         string
		base           baseDeMentira
		enUso, esperar bool
	}{
		{"sin retención", baseDeMentira{sucesores: renombrada}, false, false},
		{"renombrada con retención de la persona", baseDeMentira{
			sucesores: renombrada, retenciones: map[string][]string{"acme-sl": {"ana"}},
		}, false, true},
		{"renombrada con retención de toda la organización", baseDeMentira{
			sucesores: renombrada, retenciones: map[string][]string{"acme-sl": {""}},
		}, false, true},
		{"en uso con el nombre nuevo", baseDeMentira{
			sucesores: renombrada, usadas: map[string][]string{"acme-sl": {"files/a/objeto"}},
		}, true, false},
		{"a mitad de una fusión", baseDeMentira{enFusion: map[string]bool{"acme": true}}, false, true},
		{"retención de otra persona", baseDeMentira{retenciones: map[string][]string{"acme": {"bea"}}}, false, false},
	} {
		v, err := c.base.consulta().mirar(propia, ana)
		if err != nil || v.enUso != c.enUso || v.esperar != c.esperar {
			t.Errorf("%s: en uso=%v esperar=%v (%v); quiere %v %v", c.nombre, v.enUso, v.esperar, err, c.enUso, c.esperar)
		}
	}
}

// La compartida que soltó la baja de una persona espera a su retención como la
// propia: desde el 2026-10-16 es por organización y puede ser solo de quien se fue.
// Y si la soltaron dos personas, espera por cualquiera de las dos. La que suelta la
// papelera (sin personas) no pregunta nada: la retención del fichero ya se miró al
// purgarlo.
//
// VISTO EN ROJO (2026-12-13): con mirar mirando las personas solo para las claves
// propias, la compartida retenida salía a borrar; y con mirar mirando solo la
// primera persona, la retención de bea no frenaba nada.
func TestLaClaveQueSoltoUnaBajaEsperaALaRetencionDeQuienLaSolto(t *testing.T) {
	compartida := BlobCandidato{Clave: "shared/drive/acme/abc"}
	dos := []PersonaDeBaja{{Organizacion: "acme", Persona: "ana"}, {Organizacion: "acme", Persona: "bea"}}
	retenidaBea := baseDeMentira{retenciones: map[string][]string{"acme": {"bea"}}}
	for _, c := range []struct {
		nombre    string
		candidato BlobCandidato
		personas  []PersonaDeBaja
	}{
		{"compartida", compartida, dos[1:]},
		{"compartida de dos", compartida, dos},
		{"propia de dos", BlobCandidato{Clave: "files/a/objeto", Organizacion: "acme"}, dos},
	} {
		if v, err := retenidaBea.consulta().mirar(c.candidato, c.personas); err != nil || !v.esperar {
			t.Errorf("%s: la retención de bea no la frenó (%v)", c.nombre, err)
		}
	}
	papelera := baseDeMentira{retenciones: map[string][]string{"acme": {""}}}
	if v, err := papelera.consulta().mirar(compartida, nil); err != nil || v.enUso || v.esperar || len(papelera.preguntas) != 0 {
		t.Errorf("la compartida de la papelera preguntó %q o no se borra: %+v %v", papelera.preguntas, v, err)
	}
	roto := errors.New("roto")
	q := (&baseDeMentira{}).consulta()
	q.retenidaEn = func([]string, string) (bool, error) { return false, roto }
	if _, err := q.mirar(compartida, dos); !errors.Is(err, roto) {
		t.Errorf("el error de la retención se perdió: %v", err)
	}
}

// El objeto de una clave propia está donde se subió: bajo el nombre de la fila que
// la soltó si ninguna fusión la movió, bajo el del origen si la fila llegó por una
// fusión (lo anotó su gancho en blobs_prefijo_real) y en ningún sitio seguro si la
// fusión la dejó ambigua o es de antes de anotarlo. Entonces no se borra.
//
// VISTO EN ROJO (2026-12-14): con mirar dando siempre la organización de la fila
// como almacén (lo que hacía el barrido de la 0051), «llegó por una fusión» salía
// con acme-sl y «dudosa» salía a borrar en acme-sl.
func TestElObjetoDeUnaClavePropiaSeBorraDondeSeSubio(t *testing.T) {
	ana := []PersonaDeBaja{{Organizacion: "acme-sl", Persona: "ana"}}
	propia := BlobCandidato{Clave: "files/a/objeto", Organizacion: "acme-sl"}
	for _, c := range []struct {
		nombre     string
		prefijos   map[string]string
		almacen    string
		sinAlmacen bool
	}{
		{"sin fusión", nil, "acme-sl", false},
		{"llegó por una fusión", map[string]string{"files/a/objeto": "acme"}, "acme", false},
		{"dudosa", map[string]string{"files/a/objeto": ""}, "", true},
		{"anotada otra clave", map[string]string{"files/b/otro": "acme"}, "acme-sl", false},
	} {
		v, err := (&baseDeMentira{prefijos: c.prefijos}).consulta().mirar(propia, ana)
		if err != nil || v.almacen != c.almacen || v.sinAlmacen != c.sinAlmacen {
			t.Errorf("%s: almacén %q, sin almacén %v (%v); quiere %q %v", c.nombre, v.almacen, v.sinAlmacen, err, c.almacen, c.sinAlmacen)
		}
		if got := decidirCandidato(v); (got == apartarCandidato) != c.sinAlmacen || (got != apartarCandidato && got != borrarCandidato) {
			t.Errorf("%s: decide %d", c.nombre, got)
		}
	}
	// La compartida no pregunta por el prefijo: su clave ya es absoluta.
	b := &baseDeMentira{prefijos: map[string]string{"shared/drive/acme/abc": ""}}
	if v, err := b.consulta().mirar(BlobCandidato{Clave: "shared/drive/acme/abc"}, nil); err != nil || v.sinAlmacen || v.almacen != "" {
		t.Errorf("la compartida se apartó o tomó almacén: %+v %v", v, err)
	}
}

// Si el objeto está bajo el nombre del origen de una fusión, lo que queda de él
// —un cifrado, que la fusión movió a su sucesora— se mira también: en uso, no se
// borra. Y con el origen a mitad de otra fusión, se espera.
//
// VISTO EN ROJO (2026-12-14): con mirar preguntando el uso y la fusión solo con los
// nombres de la organización de la fila, «en uso en el sucesor del origen» y
// «origen en una fusión» salían a borrar.
func TestLaClaveQueLlegoPorUnaFusionMiraElUsoEnElOrigen(t *testing.T) {
	propia := BlobCandidato{Clave: "files/a/objeto", Organizacion: "globex"}
	ana := []PersonaDeBaja{{Organizacion: "globex", Persona: "ana"}}
	llego := map[string]string{"files/a/objeto": "acme"}
	for _, c := range []struct {
		nombre         string
		base           baseDeMentira
		enUso, esperar bool
	}{
		{"libre", baseDeMentira{prefijos: llego}, false, false},
		{"en uso en el sucesor del origen", baseDeMentira{
			prefijos:  llego,
			sucesores: map[string][]string{"acme": {"acme", "acme-sl"}},
			usadas:    map[string][]string{"acme-sl": {"files/a/objeto"}},
		}, true, false},
		{"origen en una fusión", baseDeMentira{prefijos: llego, enFusion: map[string]bool{"acme": true}}, false, true},
	} {
		v, err := c.base.consulta().mirar(propia, ana)
		if err != nil || v.enUso != c.enUso || v.esperar != c.esperar {
			t.Errorf("%s: en uso=%v esperar=%v (%v); quiere %v %v", c.nombre, v.enUso, v.esperar, err, c.enUso, c.esperar)
		}
	}
}

// Dónde está el objeto de una clave dudosa: solo se sabe si está bajo uno solo de
// los nombres posibles (la organización de la fila y los que se fusionaron en
// ella). En ninguno, o en dos —dos objetos con el mismo nombre relativo—, no se
// sabe y no se borra. Un fallo del almacén no se toma por «no está».
//
// VISTO EN ROJO (2026-12-14): con almacenUnico quedándose con el primero donde
// estaba, «en dos» salía resuelta en acme-sl.
func TestElAlmacenDeUnaClaveDudosaEsElUnicoDondeEsta(t *testing.T) {
	posibles := []string{"acme-sl", "acme", "vieja"}
	roto := errors.New("roto")
	for _, c := range []struct {
		nombre  string
		estaEn  map[string]bool
		falla   string
		almacen string
		ok      bool
		err     error
	}{
		{"en la de la fila", map[string]bool{"acme-sl": true}, "", "acme-sl", true, nil},
		{"en un origen", map[string]bool{"acme": true}, "", "acme", true, nil},
		{"en ninguno", nil, "", "", false, nil},
		{"en dos", map[string]bool{"acme-sl": true, "vieja": true}, "", "", false, nil},
		{"el almacén falla", map[string]bool{"acme": true}, "vieja", "", false, roto},
	} {
		almacen, ok, err := almacenUnico(posibles, func(org string) (bool, error) {
			if org == c.falla {
				return false, roto
			}
			return c.estaEn[org], nil
		})
		if almacen != c.almacen || ok != c.ok || !errors.Is(err, c.err) {
			t.Errorf("%s: %q %v %v; quiere %q %v %v", c.nombre, almacen, ok, err, c.almacen, c.ok, c.err)
		}
	}
}

// Una clave propia que soltó la purga de lo muerto de una fusión (migración 0055) entra
// con la organización del origen y su persona: libre se borra bajo el origen, si un
// fichero movido al destino la sigue usando sale de la cola sin borrarse, y si la
// persona tiene retención legal en el destino (movida por la fusión) espera.
func TestLaClavePropiaDeUnaCapturaMuertaEnFusionSeDecideConElDestino(t *testing.T) {
	propia := BlobCandidato{Clave: "files/origen/muerto", Organizacion: "origen"}
	ana := []PersonaDeBaja{{Organizacion: "origen", Persona: "ana"}}
	fusionada := map[string][]string{"origen": {"origen", "destino"}}

	for _, c := range []struct {
		nombre  string
		base    baseDeMentira
		accion  accionCandidato
		almacen string
	}{
		{
			nombre:  "huérfana tras fusión se borra bajo el origen",
			base:    baseDeMentira{sucesores: fusionada},
			accion:  borrarCandidato,
			almacen: "origen",
		},
		{
			nombre:  "en uso por fichero movido al destino no se borra",
			base:    baseDeMentira{sucesores: fusionada, usadas: map[string][]string{"destino": {"files/origen/muerto"}}},
			accion:  soltarCandidato,
			almacen: "",
		},
		{
			nombre:  "retención legal de la persona en el destino aplaza",
			base:    baseDeMentira{sucesores: fusionada, retenciones: map[string][]string{"destino": {"ana"}}},
			accion:  aplazarCandidato,
			almacen: "",
		},
		{
			nombre:  "retención legal de toda la organización destino aplaza",
			base:    baseDeMentira{sucesores: fusionada, retenciones: map[string][]string{"destino": {""}}},
			accion:  aplazarCandidato,
			almacen: "",
		},
		{
			nombre:  "fusión todavía en curso aplaza",
			base:    baseDeMentira{sucesores: fusionada, enFusion: map[string]bool{"origen": true}},
			accion:  aplazarCandidato,
			almacen: "",
		},
	} {
		v, err := c.base.consulta().mirar(propia, ana)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		if got := decidirCandidato(v); got != c.accion || v.almacen != c.almacen {
			t.Errorf("%s: accion=%d almacen=%q; quiere %d %q", c.nombre, got, v.almacen, c.accion, c.almacen)
		}
	}
}
