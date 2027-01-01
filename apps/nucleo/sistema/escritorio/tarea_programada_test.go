// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

// TestFormatosTareaProgramada comprueba las tres plantillas nativas (LaunchAgent de macOS,
// unidad y temporizador de systemd en Linux, y XML UTF-16LE de Windows) con rutas con
// espacios, comillas, dólares, porcentajes y ampersands.
func TestFormatosTareaProgramada(t *testing.T) {
	const exe = `/opt/Sytue One/%HOME/$USER/"photos"&bin`

	// 1. macOS LaunchAgent
	plist := agenteTareaLaunchd("eu.sytue.photos", exe, 900)
	var args []string
	dec := xml.NewDecoder(strings.NewReader(plist))
	dec.Strict, dec.Entity = false, xml.HTMLEntity
	enArray := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("el plist de tarea no es XML válido: %v", err)
		}
		switch x := tok.(type) {
		case xml.StartElement:
			enArray = enArray || x.Name.Local == "array"
		case xml.EndElement:
			enArray = enArray && x.Name.Local != "array"
		case xml.CharData:
			if s := strings.TrimSpace(string(x)); enArray && s != "" {
				args = append(args, s)
			}
		}
	}
	if len(args) != 2 || args[0] != exe || args[1] != ArgTareaEnFondo {
		t.Fatalf("ProgramArguments = %q", args)
	}
	for _, clave := range []string{"<string>eu.sytue.photos.copia</string>", "<integer>900</integer>", "<string>Background</string>", "<key>LowPriorityBackgroundIO</key>", "<string>Aqua</string>"} {
		if !strings.Contains(plist, clave) {
			t.Errorf("falta %q en el plist:\n%s", clave, plist)
		}
	}

	// 2. Linux systemd user service + timer
	svc, tmr := unidadSystemdTarea("Sytue Photos", exe, 15*time.Minute)
	wantExec := `ExecStart="/opt/Sytue One/%%HOME/$$USER/\"photos\"&bin" --tarea-en-fondo`
	if !strings.Contains(svc, wantExec) || !strings.Contains(svc, "Type=oneshot") || !strings.Contains(svc, "IOSchedulingClass=idle") {
		t.Fatalf("unidad .service incorrecta:\n%s", svc)
	}
	if !strings.Contains(tmr, "OnUnitActiveSec=15min") || !strings.Contains(tmr, "Persistent=true") || !strings.Contains(tmr, "WantedBy=timers.target") {
		t.Fatalf("unidad .timer incorrecta:\n%s", tmr)
	}

	// 3. Windows Task Scheduler XML + UTF-16LE BOM
	const exeWin = `C:\Users\José\AppData\Local\Sytue One\sytue-photos & sync.exe`
	winXML := xmlTareaWindows("Sytue Photos", exeWin, 15*time.Minute)
	// Validar XML bien formado sustituyendo la declaración UTF-16 por UTF-8 para xml.Decoder.
	var doc struct {
		Actions struct {
			Exec struct {
				Command   string `xml:"Command"`
				Arguments string `xml:"Arguments"`
			} `xml:"Exec"`
		} `xml:"Actions"`
	}
	if err := xml.Unmarshal([]byte(strings.Replace(winXML, `encoding="UTF-16"`, `encoding="UTF-8"`, 1)), &doc); err != nil {
		t.Fatalf("el XML de Windows no es válido: %v\n%s", err, winXML)
	}
	if doc.Actions.Exec.Command != exeWin || doc.Actions.Exec.Arguments != ArgTareaEnFondo {
		t.Fatalf("Exec Windows = %+v", doc.Actions.Exec)
	}
	if !strings.Contains(winXML, "<Interval>PT15M</Interval>") || !strings.Contains(winXML, "<MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>") || !strings.Contains(winXML, "<Hidden>true</Hidden>") {
		t.Fatalf("faltan ajustes de tarea en XML de Windows:\n%s", winXML)
	}
	utf16Bytes := codificarUTF16LE(winXML)
	if !bytes.HasPrefix(utf16Bytes, []byte{0xFF, 0xFE}) {
		t.Fatal("codificarUTF16LE no lleva BOM UTF-16LE")
	}
	u16 := make([]uint16, (len(utf16Bytes)-2)/2)
	for i := range u16 {
		u16[i] = binary.LittleEndian.Uint16(utf16Bytes[2+2*i:])
	}
	if decodificado := string(utf16.Decode(u16)); decodificado != winXML {
		t.Fatal("codificarUTF16LE no decodifica igual al texto original")
	}
}

func TestProgramarTareaEnFondoRechazaDatosInvalidos(t *testing.T) {
	for _, id := range []string{"", "../malo", "a/b", `a\b`} {
		if err := ProgramarTareaEnFondo(id, "Sytue Photos", "/bin/photos", true); !errors.Is(err, ErrNoDisponible) {
			t.Errorf("id=%q: esperaba ErrNoDisponible, llegó %v", id, err)
		}
	}
	if err := ProgramarTareaEnFondo("eu.sytue.photos", "Sytue Photos", "", true); !errors.Is(err, ErrNoDisponible) {
		t.Errorf("sin exe con activa=true: %v", err)
	}
}
