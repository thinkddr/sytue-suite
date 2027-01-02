// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// # Lo que ya se subió
//
// Una línea por cosa subida, en un fichero por cuenta y app que solo crece: se escribe según
// llega cada una, así que cortar a medias no pierde nada de lo hecho. Guarda identificadores
// y huellas; ningún nombre ni ningún contenido.
//
// Si el fichero falta o no se lee se empieza de nuevo. Lo peor es volver a ofrecer lo que ya
// está arriba, y cada lote reconoce casi todo sin él.

// Apunte es lo que se recuerda de una cosa subida.
type Apunte struct {
	Clave   string `json:"c"`
	Huella  string `json:"h,omitempty"`
	Destino string `json:"d,omitempty"`
	Suma    string `json:"s,omitempty"`
}

// medias acaba la clave con que se apunta, mientras se copia, lo que se crea en varias veces:
// si la app se cierra antes de acabar, la próxima vez se sabe qué quedó a medias.
const medias = "/medias"

// Memoria es lo que ya se subió de una app a una cuenta.
type Memoria struct {
	ruta     string
	aplazada string

	mu      sync.Mutex
	apuntes map[string]Apunte
}

// AbrirMemoria lee lo que se subió de producto a la cuenta de alcance, en la carpeta dir (la
// de ajustes de la app conectada). No crea nada hasta que hay algo que apuntar.
func AbrirMemoria(dir string, alcance storage.Scope, producto string) (*Memoria, error) {
	base := filepath.Join(dir, Huella(alcance.Tenant, alcance.Subject)+"-"+producto)
	m := &Memoria{ruta: base + ".jsonl", aplazada: base + ".despues", apuntes: map[string]Apunte{}}
	f, err := os.Open(m.ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	lineas := bufio.NewScanner(f)
	lineas.Buffer(nil, 1<<20)
	for lineas.Scan() {
		var a Apunte
		// Una línea a medias (un corte de luz) se salta: las demás valen.
		if json.Unmarshal(lineas.Bytes(), &a) == nil && a.Clave != "" {
			m.apuntes[a.Clave] = a
		}
	}
	return m, lineas.Err()
}

// Apunte es lo que se recuerda de clave.
func (m *Memoria) Apunte(clave string) (Apunte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.apuntes[clave]
	return a, ok
}

// preparar comprueba que se puede escribir.
func (m *Memoria) preparar() error { return m.escribir(nil) }

func (m *Memoria) apuntar(as ...Apunte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var lineas []byte
	for _, a := range as {
		raw, err := json.Marshal(a)
		if err != nil {
			return err
		}
		lineas = append(append(lineas, raw...), '\n')
	}
	// Una línea a medias de antes no se come la primera de estas.
	if err := m.escribir(append([]byte{'\n'}, lineas...)); err != nil {
		return err
	}
	for _, a := range as {
		m.apuntes[a.Clave] = a
	}
	return nil
}

func (m *Memoria) escribir(datos []byte) error {
	if err := os.MkdirAll(filepath.Dir(m.ruta), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(m.ruta, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(datos)
	return errors.Join(err, f.Close())
}

func (m *Memoria) aplazado() string {
	raw, err := os.ReadFile(m.aplazada)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func (m *Memoria) aplazar(huella string) error {
	if err := os.MkdirAll(filepath.Dir(m.aplazada), 0o700); err != nil {
		return err
	}
	return os.WriteFile(m.aplazada, []byte(huella+"\n"), 0o600)
}
