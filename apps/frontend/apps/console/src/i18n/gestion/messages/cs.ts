/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de gestión de personas de Sytue Admin (acceso efectivo,
 * sesiones, bajas recuperables, lotes, export del directorio, dispositivos,
 * auditoría y roles): traducción del inglés (`en.ts`), que es la fuente de verdad.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const cs: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Co smí dělat a proč',
  'gestion.acceso.ver': 'Zobrazit',
  'gestion.acceso.error': 'Efektivní přístup se nepodařilo načíst.',
  'gestion.acceso.ayuda':
    'Počítá ho Sytue ID stejným pravidlem, jakým autorizuje. U každého oprávnění je uvedeno, odkud pochází; když tento zdroj odeberete, zkontrolujte ostatní uvedené zde.',
  'gestion.acceso.sinPermisos': 'Žádná správcovská oprávnění.',
  'gestion.acceso.fuente.integrado': 'Vestavěná role: {role}',
  'gestion.acceso.fuente.rol': 'Role: {name}',
  'gestion.acceso.fuente.elevacion': 'Povýšeno na {name} do {when}',
  'gestion.acceso.pendientes': 'Povýšení čekající na schválení',
  'gestion.acceso.pendiente': '{role}, vyžádáno {when}',
  'gestion.acceso.grupos': 'Skupiny',
  'gestion.acceso.sinGrupos': 'Není v žádné skupině.',
  'gestion.acceso.calculado': 'Vypočteno {when}',
  'gestion.sesiones.titulo': 'Otevřené relace',
  'gestion.sesiones.ver': 'Zobrazit',
  'gestion.sesiones.error': 'Relace se nepodařilo načíst.',
  'gestion.sesiones.vacia': 'Žádné otevřené relace.',
  'gestion.sesiones.inicio': 'přihlášení {when}',
  'gestion.sesiones.caduca': 'vyprší {when}',
  'gestion.sesiones.mfa': 'Druhý faktor',
  'gestion.sesiones.sinMfa': 'Jen heslo',
  'gestion.sesiones.total': 'Otevřené relace: {count}',
  'gestion.bajas.titulo': 'Uzavřené účty, které lze obnovit',
  'gestion.bajas.ayuda':
    'Uzavřený účet si data uchová {days} dní. Obnovením se vrátí pozastavený: přístup vrátíte jeho opětovnou aktivací v adresáři.',
  'gestion.bajas.cerrada': 'uzavřen {when}',
  'gestion.bajas.motivo': 'důvod: {reason}',
  'gestion.bajas.quedan': 'Zbývá dní: {count}',
  'gestion.bajas.restaurar': 'Obnovit',
  'gestion.bajas.confirmarTitulo': 'Obnovit účet {name}?',
  'gestion.bajas.confirmar':
    'Účet se vrátí pozastavený i s daty. Dokud ho znovu neaktivujete, nikdo se k němu nepřihlásí.',
  'gestion.bajas.restaurada': 'Účet {name} obnoven',
  'gestion.bajas.reactivar': 'Je pozastavený: přístup vrátíte jeho aktivací v adresáři.',
  'gestion.bajas.fallo': 'Účet se nepodařilo obnovit',
  'gestion.retenidas.titulo': 'Zadržené aplikace lidí, kteří odešli',
  'gestion.retenidas.ayuda':
    'Když někdo přesunul aplikaci do svého soukromého trezoru, serverová kopie jeho dat v ní se zmrazila. Pokud tu už není, aby ji uvolnil, můžete ji vrátit k datům na serveru. Mail se odsud nikdy neuvolňuje.',
  'gestion.retenidas.personales':
    '{drive} a {hub} patří dané osobě: uvolnit je tady lze až tehdy, když se účet už nemůže vrátit.',
  'gestion.retenidas.situacion.former_member': 'Už není členem',
  'gestion.retenidas.situacion.deleted': 'Účet smazán',
  'gestion.retenidas.situacion.erasing': 'Účet se maže',
  'gestion.retenidas.situacion.closed': 'Účet uzavřen',
  'gestion.retenidas.situacion.restorable': 'Uzavřen, ještě lze obnovit',
  'gestion.retenidas.situacion.unknown': 'Neznámý účet',
  'gestion.retenidas.desde': 'zmrazeno od {when}',
  'gestion.retenidas.noSoltable': 'odsud nelze uvolnit',
  'gestion.retenidas.salio': 'Odchod z organizace: {when}.',
  'gestion.retenidas.salioAntes': 'Odchod z organizace: před {date}.',
  'gestion.retenidas.gracia':
    'Pokud se tato osoba vrátí před {date}, najde své aplikace beze změny. Uvolnění teď na ten den nečeká a nedá se vrátit zpět.',
  'gestion.retenidas.soltar': 'Uvolnit',
  'gestion.retenidas.confirmarTitulo': 'Vrátit aplikace uživatele {name} k datům na serveru?',
  'gestion.retenidas.confirmar':
    'Vrátí se k datům na serveru ve stavu z doby zmrazení: {products}. Osoba dostane upozornění, pokud je její účet stále otevřený a patří do jiné organizace.',
  'gestion.retenidas.entiendo':
    'Rozumím, že se ztratí to, co se po zmrazení zapsalo jen do trezoru',
  'gestion.retenidas.resultado.released': 'Zpět u dat na serveru: {products}',
  'gestion.retenidas.resultado.stale':
    'Od načtení seznamu se to změnilo; nic se neudělalo: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Pro tento účet nelze uvolnit: {products}',
  'gestion.retenidas.resultado.merging':
    'Organizace se slučuje; nic se neuvolnilo. Zkuste to znovu, až sloučení skončí: {products}',
  'gestion.retenidas.resultado.error': 'Nepodařilo se uvolnit; zkuste to znovu: {products}',
  'gestion.retenidas.nada': 'Tato osoba tu už nemá nic zadrženého',
  'gestion.retenidas.esMiembro': 'Je znovu členem: své aplikace může uvolnit jen tato osoba',
  'gestion.retenidas.fallo':
    'Uvolnění se nedokončilo: v seznamu zkontrolujte, co je stále zadrženo.',
  'gestion.directorio.exportar': 'Exportovat CSV',
  'gestion.dispositivos.buscar': 'Hledat osobu, zařízení nebo IP',
  'gestion.dispositivos.confianza': 'Filtrovat podle důvěry',
  'gestion.dispositivos.todos': 'Všechna zařízení',
  'gestion.dispositivos.recuento': 'Zobrazeno {count} z {total}',
  'gestion.dispositivos.sinResultados': 'Žádné zařízení neodpovídá.',
  'gestion.auditoria.rango': 'Rychlé období',
  'gestion.auditoria.hoy': 'Dnes',
  'gestion.auditoria.7d': '7 dní',
  'gestion.auditoria.30d': '30 dní',
  'gestion.roles.duplicar': 'Duplikovat',
  'gestion.roles.copia': '{name} (kopie)',
  'gestion.lotes.titulo': 'Nedávné hromadné akce',
  'gestion.lotes.ayuda': 'Co se použilo na více osob najednou a u koho to nešlo.',
  'gestion.lotes.ver': 'Zobrazit',
  'gestion.lotes.error': 'Hromadné akce se nepodařilo načíst.',
  'gestion.lotes.vacio': 'Zatím žádné hromadné akce.',
  'gestion.lotes.progreso': '{done} z {total}',
  'gestion.lotes.accion.setRole': 'Změnit roli',
  'gestion.lotes.estado.ejecutando': 'Probíhá',
  'gestion.lotes.estado.terminado': 'Dokončeno',
  'gestion.lotes.estado.cancelado': 'Zrušeno',
  'gestion.lotes.estado.interrumpido': 'Přerušeno',
  'gestion.lotes.detalle': 'Podrobnosti',
  'gestion.lotes.todosBien': 'Použito na všechny.',
  'gestion.lote.fallos': 'Nepoužito u',
  'gestion.lote.cerrar': 'Zavřít',
  'gestion.lote.codigo.not_found': 'není v této organizaci',
  'gestion.lote.codigo.self': 'jste to vy',
  'gestion.lote.codigo.forbidden': 'vlastnický účet lze měnit jen s vlastnickými právy',
  'gestion.lote.codigo.deleted': 'účet je uzavřený',
  'gestion.lote.codigo.last_owner': 'je posledním vlastníkem organizace',
  'gestion.lote.codigo.last_admin': 'je posledním správcem organizace',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms to nepotvrdil; nic se nezměnilo, zkuste to znovu, až bude Rooms zpět',
  'gestion.lote.codigo.platform_blocked':
    'Účet je zablokovaný ze strany Sytue; odblokovat ho může jen Sytue',
  'gestion.lote.codigo.error': 'neočekávaná chyba; zkuste to znovu',
  'gestion.lote.seleccionarVisibles': 'Vybrat všechny viditelné ({count})',
  'gestion.lote.recortado':
    'Hromadná akce zahrnuje nejvýše {max} osob: vybráno je prvních {max} viditelných.',
};
