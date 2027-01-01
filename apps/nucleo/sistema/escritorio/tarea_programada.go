// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"strings"
	"time"
	"unicode/utf16"
)

// # Tareas periódicas con la app cerrada en el escritorio
//
// Cada plataforma de escritorio tiene un programador de usuario (sin permisos de
// administrador) que puede despertar a una app cerrada cada [PeriodoTareaProgramada]
// con [ArgTareaEnFondo] para ejecutar su tarea sin ventana y salir —sin depender de que
// el Hub esté abierto:
//
//   - macOS (instalación directa): un LaunchAgent del usuario en
//     `~/Library/LaunchAgents/<id>.copia.plist` con `StartInterval`, `RunAtLoad` y
//     `ProcessType: Background`.
//   - macOS (Mac App Store, etiqueta `tienda`): el App Sandbox no deja escribir ni cargar
//     LaunchAgents; usa `SMAppService` ([AlIniciarSesion]) junto con el modo residente en
//     la barra de menús ([TareaEnFondoUsaBandeja]).
//   - Linux: un servicio `oneshot` y un temporizador de usuario de systemd
//     (`~/.config/systemd/user/<id>-copia.{service,timer}`). En Flatpak, Snap o escritorios
//     sin `systemd --user` cae al arranque de sesión XDG ([AlIniciarSesion]) con bandeja.
//   - Windows: una tarea del usuario en el Programador de tareas (`\Sytue\<id>-copia`),
//     con `InteractiveToken`, `LeastPrivilege` y `Hidden`.

// PeriodoTareaProgramada es cada cuánto despierta el sistema la tarea en segundo plano de
// una app de escritorio cerrada.
const PeriodoTareaProgramada = 15 * time.Minute

// ProgramarTareaEnFondo instala (`activa == true`) o retira (`activa == false`) la
// ejecución periódica en segundo plano de la app `id` (`eu.sytue.photos`) con
// [ArgTareaEnFondo]. Es idempotente: llamarla al arrancar cuando el estado ya coincide no
// reinicia ni toca el programador del sistema.
func ProgramarTareaEnFondo(id, nombre, exe string, activa bool) error {
	if !idValidoTarea(id) || (activa && exe == "") {
		return ErrNoDisponible
	}
	if nombre == "" {
		nombre = id
	}
	return programarTareaEnFondo(id, nombre, exe, activa)
}

// TareaEnFondoProgramada dice si la tarea periódica de `id` consta como instalada en este
// equipo (comprobación rápida sin lanzar procesos externos).
func TareaEnFondoProgramada(id string) bool {
	return idValidoTarea(id) && tareaEnFondoProgramada(id)
}

// TareaEnFondoDisponible dice si esta plataforma sabe despertar a una app cerrada para su
// tarea en segundo plano.
func TareaEnFondoDisponible() bool { return tareaEnFondoDisponible() }

// TareaEnFondoUsaBandeja dice si, en este entorno de escritorio, la copia con la ventana
// cerrada necesita mantener la app residente en la bandeja del sistema (Mac App Store con
// App Sandbox, o Linux dentro de sandbox / sin `systemd --user`).
func TareaEnFondoUsaBandeja(id string) bool { return tareaEnFondoUsaBandeja(id) }

func idValidoTarea(id string) bool {
	return id != "" && !strings.ContainsAny(id, `/\`) && !strings.Contains(id, "..")
}

func etiquetaTareaLaunchd(id string) string { return id + ".copia" }

func nombreUnidadSystemd(id string) string { return id + "-copia" }

func escaparXML(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// agenteTareaLaunchd genera el plist del LaunchAgent periódico de macOS.
func agenteTareaLaunchd(id, exe string, cadaSegundos int) string {
	if cadaSegundos <= 0 {
		cadaSegundos = int(PeriodoTareaProgramada / time.Second)
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
		<string>%s</string>
	</array>
	<key>StartInterval</key>
	<integer>%d</integer>
	<key>RunAtLoad</key>
	<true/>
	<key>ProcessType</key>
	<string>Background</string>
	<key>LowPriorityBackgroundIO</key>
	<true/>
	<key>LimitLoadToSessionType</key>
	<string>Aqua</string>
</dict>
</plist>
`, escaparXML(etiquetaTareaLaunchd(id)), escaparXML(exe), ArgTareaEnFondo, cadaSegundos)
}

// citarSystemd escapa un argumento para `ExecStart=` de systemd: escapa barra invertida,
// comilla doble, especificadores `%` y expansión `$`, y lo envuelve entre comillas dobles.
func citarSystemd(arg string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`, `$`, `$$`)
	return `"` + r.Replace(arg) + `"`
}

// unidadSystemdTarea genera los ficheros `.service` y `.timer` de usuario de systemd.
func unidadSystemdTarea(nombre, exe string, cada time.Duration) (service, timer string) {
	minutos := int(cada / time.Minute)
	if minutos <= 0 {
		minutos = int(PeriodoTareaProgramada / time.Minute)
	}
	desc := strings.ReplaceAll(nombre, "\n", " ")
	service = fmt.Sprintf(`[Unit]
Description=%s (copia en segundo plano)

[Service]
Type=oneshot
ExecStart=%s %s
Nice=10
IOSchedulingClass=idle
`, desc, citarSystemd(exe), ArgTareaEnFondo)
	timer = fmt.Sprintf(`[Unit]
Description=%s (temporizador de copia en segundo plano)

[Timer]
OnBootSec=5min
OnUnitActiveSec=%dmin
Persistent=true

[Install]
WantedBy=timers.target
`, desc, minutos)
	return service, timer
}

// xmlTareaWindows genera el XML de la tarea de usuario para el Programador de tareas de
// Windows (`schtasks /Create /XML`), preparado para codificarse en UTF-16LE con BOM.
func xmlTareaWindows(nombre, exe string, cada time.Duration) string {
	minutos := int(cada / time.Minute)
	if minutos <= 0 {
		minutos = int(PeriodoTareaProgramada / time.Minute)
	}
	desc := strings.ReplaceAll(nombre, "\n", " ") + " (copia en segundo plano)"
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>%s</Description>
  </RegistrationInfo>
  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
      <Delay>PT2M</Delay>
      <Repetition>
        <Interval>PT%dM</Interval>
        <StopAtDurationEnd>false</StopAtDurationEnd>
      </Repetition>
    </LogonTrigger>
    <TimeTrigger>
      <Repetition>
        <Interval>PT%dM</Interval>
        <StopAtDurationEnd>false</StopAtDurationEnd>
      </Repetition>
      <StartBoundary>2026-01-01T00:00:00</StartBoundary>
      <Enabled>true</Enabled>
    </TimeTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author">
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>LeastPrivilege</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>true</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>true</RunOnlyIfNetworkAvailable>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>true</Hidden>
    <ExecutionTimeLimit>PT30M</ExecutionTimeLimit>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>%s</Arguments>
    </Exec>
  </Actions>
</Task>
`, escaparXML(desc), minutos, minutos, escaparXML(exe), ArgTareaEnFondo)
}

// codificarUTF16LE codifica `s` como UTF-16LE con BOM, que es lo que exige `schtasks /XML`
// en Windows para rutas y descripciones con caracteres fuera de ASCII.
func codificarUTF16LE(s string) []byte {
	unidades := utf16.Encode([]rune(s))
	salida := make([]byte, 2+2*len(unidades))
	salida[0], salida[1] = 0xFF, 0xFE
	for i, u := range unidades {
		binary.LittleEndian.PutUint16(salida[2+2*i:], u)
	}
	return salida
}
