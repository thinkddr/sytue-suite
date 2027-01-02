<!--
SPDX-License-Identifier: Apache-2.0
Copyright (c) 2026 Daniel Delgado Ramos
-->

# Linux: Flathub (Flatpak + AppStream) y Snap Store (Snapcraft)

Publicación en producción en las dos tiendas principales de escritorio Linux con la misma
agrupación de **siete aplicaciones** que Apple y Windows:

| App            | AppStream / Flatpak ID | Snap name        | Paquete `linux-tienda` (`amd64` y `arm64`)  |
| -------------- | ---------------------- | ---------------- | ------------------------------------------- |
| Sytue One      | `eu.sytue.one`         | `sytue-one`      | `sytue-hub-linux-tienda-<arch>.tar.xz`      |
| Sytue Mail     | `eu.sytue.mail`        | `sytue-mail`     | `sytue-mail-linux-tienda-<arch>.tar.xz`     |
| Sytue Calendar | `eu.sytue.calendar`    | `sytue-calendar` | `sytue-calendar-linux-tienda-<arch>.tar.xz` |
| Sytue Notepads | `eu.sytue.notes`       | `sytue-notepads` | `sytue-notes-linux-tienda-<arch>.tar.xz`    |
| Sytue Drive    | `eu.sytue.drive`       | `sytue-drive`    | `sytue-drive-linux-tienda-<arch>.tar.xz`    |
| Sytue Photos   | `eu.sytue.photos`      | `sytue-photos`   | `sytue-photos-linux-tienda-<arch>.tar.xz`   |
| Sytue Rooms    | `eu.sytue.rooms`       | `sytue-rooms`    | `sytue-rooms-linux-tienda-<arch>.tar.xz`    |

## Estructura

- `apps/fyne/linux/metainfo/<appid>.metainfo.xml`: manifiestos **AppStream 1.0** generados en
  24 idiomas por `bun apps/fyne/play/generar.ts`, con `<developer id="eu.sytue">`, licencias
  (`CC0-1.0` / `Apache-2.0`), colores de marca, categorías freedesktop, OARS 1.1 y capturas.
- `apps/fyne/linux/flathub/<appid>.yml`: manifiestos **Flatpak** (`org.freedesktop.Platform` 24.08)
  con permisos mínimos de sandbox (`wayland`, `fallback-x11`, `dri`, `network`,
  `org.freedesktop.secrets`, `org.freedesktop.Notifications`; cámara/audio solo en `eu.sytue.one`
  y `eu.sytue.rooms`; selector de ficheros por portal XDG sin acceso amplio al disco).
- `apps/fyne/linux/snap/<app>/snapcraft.yaml`: recetas **Snapcraft** (`base: core24`,
  `confinement: strict`, `grade: stable`, `adopt-info` desde el AppStream MetaInfo) para `amd64`
  y `arm64`, con plugs mínimos (`network-bind` en las 7 para la vuelta OIDC en loopback;
  `camera`, `audio-record` y `audio-playback` solo en `sytue-one` y `sytue-rooms`).

## Alta inicial y verificación (una sola vez, dueño)

### Flathub

> **Política de IA generativa de Flathub.** Flathub prohíbe expresamente utilizar herramientas de IA
> para generar/editar manifiestos o abrir/gestionar PRs en `flathub/flathub`
> (<https://docs.flathub.org/docs/for-app-authors/requirements#generative-ai-policy>). Todos los pasos
> siguientes debe realizarlos manualmente el titular.

1. Iniciar sesión en [flathub.org](https://flathub.org/my-flathub) con la cuenta de GitHub de
   **Sytue Projects, S.L.**.
2. Comprobar que `tiendas-escritorio-publicar.yml` (`modo=todo`) haya reflejado los 14 tarballs
   `linux-tienda` (`amd64` y `arm64`) y `SHA256SUMS-tiendas` en la release pública `vX.Y.Z` de
   `thinkddr/sytue-suite`.
3. Redactar/actualizar manualmente las 7 ramas y abrir las PRs contra `flathub/flathub` (rama `new-pr`
   en el alta inicial, usando el runtime freedesktop vigente, p. ej. `org.freedesktop.Platform` `26.08`).
4. Verificar el dominio `eu.sytue` en el Portal de Desarrolladores de Flathub: pegar los 7 tokens
   en [`apps/frontend/apps/www/public/.well-known/org.flathub.VerifiedApps.txt`](../../frontend/apps/www/public/.well-known/org.flathub.VerifiedApps.txt)
   y desplegar `www` (queda servido en `https://sytue.eu/.well-known/org.flathub.VerifiedApps.txt`).

### Snap Store (Ubuntu App Center)

1. Registrar los 7 nombres en [dashboard.snapcraft.io](https://dashboard.snapcraft.io/) bajo la
   cuenta de editor **Sytue Projects, S.L.**: `sytue-one`, `sytue-mail`, `sytue-calendar`,
   `sytue-notepads`, `sytue-drive`, `sytue-photos` y `sytue-rooms`.
2. Exportar credenciales acotadas con `snapcraft export-login --snaps=sytue-one,sytue-mail,sytue-calendar,sytue-notepads,sytue-drive,sytue-photos,sytue-rooms --acls=package_upload,package_release,package_manage -`
   y guardarlas en GitHub Actions Secrets como `SNAPCRAFT_STORE_CREDENTIALS`.
3. Publicar desde `tiendas-escritorio-publicar.yml` (`modo=publicar-snap`,
   `confirmacion=PUBLICAR_7_SNAPS`).
