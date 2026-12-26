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

export const fr: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Ce qu’elle peut faire, et pourquoi',
  'gestion.acceso.ver': 'Afficher',
  'gestion.acceso.error': 'Impossible de charger l’accès effectif.',
  'gestion.acceso.ayuda':
    'Calculé par Sytue ID avec la même règle que celle appliquée pour autoriser. Chaque permission indique sa source ; si vous retirez cette source, vérifiez les autres listées ici.',
  'gestion.acceso.sinPermisos': 'Aucune permission d’administration.',
  'gestion.acceso.fuente.integrado': 'Rôle intégré : {role}',
  'gestion.acceso.fuente.rol': 'Rôle : {name}',
  'gestion.acceso.fuente.elevacion': 'Élevé à {name} jusqu’au {when}',
  'gestion.acceso.pendientes': 'Élévations en attente d’approbation',
  'gestion.acceso.pendiente': '{role}, demandée le {when}',
  'gestion.acceso.grupos': 'Groupes',
  'gestion.acceso.sinGrupos': 'N’appartient à aucun groupe.',
  'gestion.acceso.calculado': 'Calculé le {when}',
  'gestion.sesiones.titulo': 'Sessions ouvertes',
  'gestion.sesiones.ver': 'Afficher',
  'gestion.sesiones.error': 'Impossible de charger les sessions.',
  'gestion.sesiones.vacia': 'Aucune session ouverte.',
  'gestion.sesiones.inicio': 'connexion le {when}',
  'gestion.sesiones.caduca': 'expire le {when}',
  'gestion.sesiones.mfa': 'Second facteur',
  'gestion.sesiones.sinMfa': 'Mot de passe seul',
  'gestion.sesiones.total': 'Sessions ouvertes : {count}',
  'gestion.bajas.titulo': 'Comptes fermés que vous pouvez restaurer',
  'gestion.bajas.ayuda':
    'Un compte fermé conserve ses données {days} jours. La restauration le rend suspendu : réactivez-le dans l’annuaire pour lui rendre l’accès.',
  'gestion.bajas.cerrada': 'fermé le {when}',
  'gestion.bajas.motivo': 'motif : {reason}',
  'gestion.bajas.quedan': 'Jours restants : {count}',
  'gestion.bajas.restaurar': 'Restaurer',
  'gestion.bajas.confirmarTitulo': 'Restaurer {name} ?',
  'gestion.bajas.confirmar':
    'Le compte revient suspendu, avec ses données. Personne ne peut s’y connecter tant que vous ne le réactivez pas.',
  'gestion.bajas.restaurada': '{name} restauré',
  'gestion.bajas.reactivar':
    'Il est suspendu : réactivez-le dans l’annuaire pour lui rendre l’accès.',
  'gestion.bajas.fallo': 'Impossible de restaurer le compte',
  'gestion.retenidas.titulo': 'Applications retenues des personnes parties',
  'gestion.retenidas.ayuda':
    'Quand quelqu’un a déplacé une application vers son coffre privé, la copie de ses données sur le serveur a été figée. Si cette personne n’est plus là pour la libérer, vous pouvez la ramener aux données du serveur. Mail n’est jamais libéré depuis ici.',
  'gestion.retenidas.personales':
    '{drive} et {hub} appartiennent à la personne : ils ne peuvent être libérés ici que lorsque le compte ne peut plus revenir.',
  'gestion.retenidas.situacion.former_member': 'N’est plus membre',
  'gestion.retenidas.situacion.deleted': 'Compte supprimé',
  'gestion.retenidas.situacion.erasing': 'Compte en cours de suppression',
  'gestion.retenidas.situacion.closed': 'Compte fermé',
  'gestion.retenidas.situacion.restorable': 'Fermé, encore restaurable',
  'gestion.retenidas.situacion.unknown': 'Compte inconnu',
  'gestion.retenidas.desde': 'figée depuis {when}',
  'gestion.retenidas.noSoltable': 'ne peut pas être libérée depuis ici',
  'gestion.retenidas.salio': 'A quitté l’organisation {when}.',
  'gestion.retenidas.salioAntes': 'A quitté l’organisation avant le {date}.',
  'gestion.retenidas.gracia':
    'Si cette personne revient avant le {date}, elle retrouve ses applications telles qu’elle les a laissées. Les libérer maintenant n’attend pas ce jour et ne peut pas être annulé.',
  'gestion.retenidas.soltar': 'Libérer',
  'gestion.retenidas.confirmarTitulo':
    'Ramener les applications de {name} aux données du serveur ?',
  'gestion.retenidas.confirmar':
    'Elles reviennent aux données du serveur telles qu’elles étaient au moment du gel : {products}. La personne est avertie si son compte est toujours ouvert et qu’elle appartient à une autre organisation.',
  'gestion.retenidas.entiendo':
    'Je comprends que ce qui a été écrit uniquement dans le coffre après le gel est perdu',
  'gestion.retenidas.resultado.released': 'De retour aux données du serveur : {products}',
  'gestion.retenidas.resultado.stale':
    'Modifié depuis le chargement de la liste ; rien n’a été fait : {products}',
  'gestion.retenidas.resultado.not_releasable': 'Impossible de libérer pour ce compte : {products}',
  'gestion.retenidas.resultado.merging':
    'L’organisation est en cours de fusion ; rien n’a été libéré. Réessayez une fois la fusion terminée : {products}',
  'gestion.retenidas.resultado.error': 'Impossible de libérer ; réessayez : {products}',
  'gestion.retenidas.nada': 'Cette personne n’a plus rien de retenu ici',
  'gestion.retenidas.esMiembro':
    'Cette personne est de nouveau membre : elle seule peut libérer ses applications',
  'gestion.retenidas.fallo':
    'La libération ne s’est pas terminée : consultez la liste pour voir ce qui reste retenu.',
  'gestion.directorio.exportar': 'Exporter en CSV',
  'gestion.dispositivos.buscar': 'Rechercher une personne, un appareil ou une IP',
  'gestion.dispositivos.confianza': 'Filtrer par confiance',
  'gestion.dispositivos.todos': 'Tous les appareils',
  'gestion.dispositivos.recuento': '{count} sur {total} affichés',
  'gestion.dispositivos.sinResultados': 'Aucun appareil ne correspond.',
  'gestion.auditoria.rango': 'Période rapide',
  'gestion.auditoria.hoy': 'Aujourd’hui',
  'gestion.auditoria.7d': '7 jours',
  'gestion.auditoria.30d': '30 jours',
  'gestion.roles.duplicar': 'Dupliquer',
  'gestion.roles.copia': '{name} (copie)',
  'gestion.lotes.titulo': 'Actions groupées récentes',
  'gestion.lotes.ayuda':
    'Ce qui a été appliqué à plusieurs personnes à la fois, et à qui cela n’a pas pu l’être.',
  'gestion.lotes.ver': 'Afficher',
  'gestion.lotes.error': 'Impossible de charger les actions groupées.',
  'gestion.lotes.vacio': 'Aucune action groupée pour l’instant.',
  'gestion.lotes.progreso': '{done} sur {total}',
  'gestion.lotes.accion.setRole': 'Changer de rôle',
  'gestion.lotes.estado.ejecutando': 'En cours',
  'gestion.lotes.estado.terminado': 'Terminé',
  'gestion.lotes.estado.cancelado': 'Annulé',
  'gestion.lotes.estado.interrumpido': 'Interrompu',
  'gestion.lotes.detalle': 'Détails',
  'gestion.lotes.todosBien': 'Appliqué à tout le monde.',
  'gestion.lote.fallos': 'Non appliqué à',
  'gestion.lote.cerrar': 'Fermer',
  'gestion.lote.codigo.not_found': 'n’est pas dans cette organisation',
  'gestion.lote.codigo.self': 'c’est vous',
  'gestion.lote.codigo.forbidden':
    'modifier un compte propriétaire demande des droits de propriété',
  'gestion.lote.codigo.deleted': 'le compte est fermé',
  'gestion.lote.codigo.last_owner': 'dernier propriétaire de l’organisation',
  'gestion.lote.codigo.last_admin': 'dernier administrateur de l’organisation',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms ne l’a pas confirmé ; rien n’a changé, réessayez quand Rooms sera revenu',
  'gestion.lote.codigo.platform_blocked': 'Sytue a bloqué ce compte ; seul Sytue peut le débloquer',
  'gestion.lote.codigo.error': 'erreur inattendue ; réessayez',
  'gestion.lote.seleccionarVisibles': 'Tout sélectionner à l’écran ({count})',
  'gestion.lote.recortado':
    'Une action groupée porte sur {max} personnes au maximum : les {max} premières visibles sont sélectionnées.',
};
