// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"reflect"
	"testing"
)

// ch construye un Op de inserción de un carácter tras `after`.
func ch(actor string, counter uint64, after *Dot, lamport uint64, c string) Op {
	v, _ := json.Marshal(c)
	return Op{Kind: OpInsert, Dot: Dot{Actor: actor, Counter: counter}, After: after, Value: v, Lamport: lamport}
}

func TestRGAConvergenceOrderIndependent(t *testing.T) {
	t.Parallel()
	// Dos réplicas insertan "AB" y "C" concurrentemente al inicio.
	a1 := ch("A", 1, nil, 1, "A")
	a2 := ch("A", 2, &Dot{Actor: "A", Counter: 1}, 2, "B")
	c1 := ch("C", 1, nil, 1, "C") // concurrente con a1 al inicio

	ops := []Op{a1, a2, c1}

	// Aplicar en dos órdenes distintos debe converger al mismo texto.
	orderings := [][]Op{
		{ops[0], ops[1], ops[2]},
		{ops[2], ops[0], ops[1]},
	}
	results := make([]string, 0, len(orderings))
	for _, ord := range orderings {
		s := NewState()
		for _, op := range ord {
			if _, err := s.Apply(op); err != nil {
				t.Fatalf("apply: %v", err)
			}
		}
		results = append(results, s.PlainText())
	}
	if results[0] != results[1] {
		t.Fatalf("CRDT no convergió: %q vs %q", results[0], results[1])
	}
	if len(results[0]) != 3 {
		t.Fatalf("esperados 3 caracteres, got %q", results[0])
	}
}

func TestApplyIdempotent(t *testing.T) {
	t.Parallel()
	s := NewState()
	op := ch("A", 1, nil, 1, "X")
	changed1, _ := s.Apply(op)
	changed2, _ := s.Apply(op) // duplicado
	if !changed1 || changed2 {
		t.Fatalf("insert debe aplicarse una vez: %v %v", changed1, changed2)
	}
	if s.PlainText() != "X" {
		t.Fatalf("texto esperado X, got %q", s.PlainText())
	}
}

func TestDeleteTombstone(t *testing.T) {
	t.Parallel()
	s := NewState()
	s.Apply(ch("A", 1, nil, 1, "X"))
	s.Apply(ch("A", 2, &Dot{Actor: "A", Counter: 1}, 2, "Y"))
	changed, _ := s.Apply(Op{Kind: OpDelete, Target: &Dot{Actor: "A", Counter: 1}, Lamport: 3})
	if !changed {
		t.Fatal("delete debe cambiar el estado")
	}
	if s.PlainText() != "Y" {
		t.Fatalf("tras borrar X esperado Y, got %q", s.PlainText())
	}
	// Borrar de nuevo es idempotente.
	if changed, _ := s.Apply(Op{Kind: OpDelete, Target: &Dot{Actor: "A", Counter: 1}, Lamport: 4}); changed {
		t.Fatal("delete repetido no debe cambiar el estado")
	}
}

func TestLWWRegister(t *testing.T) {
	t.Parallel()
	s := NewState()
	v1, _ := json.Marshal("=A1+B1")
	v2, _ := json.Marshal("=A1*B1")
	// Lamport menor pierde, aunque llegue después.
	s.Apply(Op{Kind: OpSet, Key: "Sheet1!1:1", Value: v2, Dot: Dot{Actor: "B", Counter: 1}, Lamport: 5})
	s.Apply(Op{Kind: OpSet, Key: "Sheet1!1:1", Value: v1, Dot: Dot{Actor: "A", Counter: 1}, Lamport: 3})
	m := s.Materialize()
	var got string
	json.Unmarshal(m.Registers["Sheet1!1:1"], &got)
	if got != "=A1*B1" {
		t.Fatalf("LWW debe conservar el mayor Lamport, got %q", got)
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	t.Parallel()
	s := NewState()
	s.Apply(ch("A", 1, nil, 1, "H"))
	s.Apply(ch("A", 2, &Dot{Actor: "A", Counter: 1}, 2, "i"))
	raw, err := s.JSON()
	if err != nil {
		t.Fatalf("json: %v", err)
	}
	s2, err := StateFromJSON(raw)
	if err != nil {
		t.Fatalf("from json: %v", err)
	}
	if s2.PlainText() != "Hi" {
		t.Fatalf("round-trip esperado Hi, got %q", s2.PlainText())
	}
}

func TestResolveRole(t *testing.T) {
	t.Parallel()
	doc := &Document{OwnerSub: "owner-1"}
	perms := []Permission{
		{PrincipalKind: PrincipalUser, PrincipalID: "u-2", Role: RoleViewer},
		{PrincipalKind: PrincipalGroup, PrincipalID: "org/acme:eng", Role: RoleEditor},
		{PrincipalKind: PrincipalTenant, PrincipalID: "acme", Role: RoleCommenter},
	}

	// Owner siempre owner.
	if r, ok := ResolveRole(doc, perms, Subject{Sub: "owner-1"}); !ok || r != RoleOwner {
		t.Fatalf("owner esperado, got %v %v", r, ok)
	}
	// Usuario por grupo obtiene el máximo (editor > commenter del tenant).
	if r, ok := ResolveRole(doc, perms, Subject{Sub: "u-9", Groups: []string{"org/acme:eng"}, Tenant: "acme"}); !ok || r != RoleEditor {
		t.Fatalf("editor esperado por grupo, got %v %v", r, ok)
	}
	// Usuario sin entradas pero del tenant => commenter.
	if r, ok := ResolveRole(doc, perms, Subject{Sub: "u-x", Tenant: "acme"}); !ok || r != RoleCommenter {
		t.Fatalf("commenter por tenant esperado, got %v %v", r, ok)
	}
	// Forastero sin acceso.
	if _, ok := ResolveRole(doc, perms, Subject{Sub: "stranger", Tenant: "other"}); ok {
		t.Fatal("forastero no debe tener acceso (deny-by-default)")
	}
}

// TestUnInsertQueEntraEsUnCaracter (FYE-05): el servicio rechaza un insert cuyo
// valor no es una cadena de una runa, y sigue reproduciendo un registro anterior a
// la regla que tuviera alguno.
func TestUnInsertQueEntraEsUnCaracter(t *testing.T) {
	t.Parallel()
	op := func(v string) Op {
		return Op{Kind: OpInsert, Dot: Dot{Actor: "eva", Counter: 1}, Value: json.RawMessage(v)}
	}
	for _, v := range []string{`"a"`, `"😀"`, `"é"`} {
		if err := op(v).Validate(); err != nil {
			t.Errorf("%s: %v", v, err)
		}
	}
	for _, v := range []string{`"abc"`, `""`, `"👍🏽"`, `{"x":1}`, `7`} {
		if err := op(v).Validate(); !errors.Is(err, ErrInvalidOp) {
			t.Errorf("%s: %v, quiero ErrInvalidOp", v, err)
		}
	}
	var s State
	if _, err := s.Apply(op(`"abc"`)); err != nil {
		t.Fatalf("un registro antiguo con un insert de varios caracteres deja de abrirse: %v", err)
	}
}

// TestEnLoteDaLoMismoQueUnaAUna: el índice no cambia el resultado, con operaciones repetidas,
// borrados de lo que aún no ha llegado y lotes cortos que no llegan a tenerlo.
//
// VISTO EN ROJO sin anotar en el índice lo que se añade.
func TestEnLoteDaLoMismoQueUnaAUna(t *testing.T) {
	t.Parallel()
	azar := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // G404: datos de prueba repetibles
	for _, n := range []int{3, 40, 600} {
		ops := make([]Op, n)
		for i := range ops {
			d := Dot{Actor: string(rune('a' + azar.IntN(3))), Counter: 1 + azar.Uint64N(uint64(n)/2+1)}
			switch azar.IntN(5) {
			case 0:
				ops[i] = Op{Kind: OpDelete, Dot: d, Target: &d, Lamport: uint64(i + 1)}
			case 1:
				ops[i] = Op{Kind: OpSet, Dot: d, Key: "k", Value: json.RawMessage(`"v"`), Lamport: azar.Uint64N(9)}
			default:
				after := Dot{Actor: "a", Counter: azar.Uint64N(uint64(n))}
				ops[i] = Op{Kind: OpInsert, Dot: d, After: &after, Value: json.RawMessage(`"x"`), Lamport: uint64(i + 1)}
			}
		}
		una, enLote := NewState(), NewState()
		lote := enLote.EnLote()
		for i, op := range ops {
			a, errA := una.Apply(op)
			b, errB := lote.Apply(op)
			if a != b || (errA == nil) != (errB == nil) {
				t.Fatalf("%d operaciones, la %d: %v %v y en lote %v %v", n, i, a, errA, b, errB)
			}
		}
		if !reflect.DeepEqual(una, enLote) {
			t.Errorf("%d operaciones: el estado en lote es otro", n)
		}
	}
}

// TestUnaCopiaNoTocaElOriginal: lo que se aplica a la copia de un estado se queda en ella.
//
// VISTO EN ROJO copiando la secuencia o los registros sin clonarlos.
func TestUnaCopiaNoTocaElOriginal(t *testing.T) {
	t.Parallel()
	s := NewState()
	d := Dot{Actor: "a", Counter: 1}
	aplicar := func(s *State, op Op) {
		t.Helper()
		if _, err := s.Apply(op); err != nil {
			t.Fatal(err)
		}
	}
	aplicar(s, Op{Kind: OpInsert, Dot: d, Value: json.RawMessage(`"x"`), Lamport: 1})
	aplicar(s, Op{Kind: OpSet, Dot: d, Key: "k", Value: json.RawMessage(`"antes"`), Lamport: 1})
	c := s.Clone()
	aplicar(c, Op{Kind: OpDelete, Dot: Dot{Actor: "a", Counter: 2}, Target: &d, Lamport: 2})
	aplicar(c, Op{Kind: OpSet, Dot: d, Key: "k", Value: json.RawMessage(`"después"`), Lamport: 2})
	if s.Elements[0].Deleted || s.ContentString("k") != "antes" || !c.Elements[0].Deleted || c.ContentString("k") != "después" {
		t.Errorf("original %+v, copia %+v", s, c)
	}
}
