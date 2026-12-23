/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las teclas de la página de un vídeo, para la hoja de «?». Las atiende `Player.tsx`
 * (`alPulsar`); en la app nativa, `apps/fyne/apps/cast/atajos.go`, con las mismas filas.
 */
import { atajoDelSistema, type GrupoDeAtajos } from '@sytue/ui';
import type { T } from '../i18n/index.js';

export function gruposDeAtajos(t: T): GrupoDeAtajos[] {
  return [
    {
      titulo: t('player.region'),
      atajos: [
        { teclas: ['K'], descripcion: t('shortcuts.playPause') },
        { teclas: ['←', '→'], descripcion: t('shortcuts.seek', { count: 5 }) },
        { teclas: ['J', 'L'], descripcion: t('shortcuts.seek', { count: 10 }) },
        { teclas: ['0', '9'], descripcion: t('shortcuts.percent') },
        { teclas: [',', '.'], descripcion: t('shortcuts.frame') },
        { teclas: ['<', '>'], descripcion: t('shortcuts.speed') },
        { teclas: ['M'], descripcion: t('player.mute') },
        { teclas: ['F'], descripcion: t('player.fullscreen') },
        { teclas: ['P'], descripcion: t('player.pip') },
        { teclas: ['T'], descripcion: t('player.cinema') },
      ],
    },
    {
      titulo: t('comments.title'),
      atajos: [{ teclas: [atajoDelSistema('Ctrl+↵')], descripcion: t('comments.send') }],
    },
  ];
}
