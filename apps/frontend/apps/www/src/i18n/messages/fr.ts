/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Catálogo FRANCÉS del sitio público. Traducción del inglés (`en.ts`), que es la
 * fuente de verdad: el tipo se deriva de él y una clave de más o de menos rompe
 * la compilación (docs/CONVENTIONS.md §13.1).
 *
 * Tipografía francesa: espacio antes de « : » y « ; », guillemets « » y espacio
 * antes del signo de porcentaje. Términos RGPD según el vocabulario oficial del
 * Reglamento en francés (responsable du traitement, sous-traitant, etc.).
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const fr: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Aller au contenu',
  'nav.office': 'Bureautique',
  'nav.breadcrumb': 'Fil d’Ariane',
  'nav.products': 'Produits',
  'nav.sovereignty': 'Souveraineté',
  'nav.standards': 'Standards ouverts',
  'nav.pricing': 'Tarifs',
  'footer.office': 'Suite bureautique européenne',
  'footer.pricing': 'Tarifs',
  'home.pricing.title': 'Trois forfaits, toute la suite',
  'home.pricing.body':
    'Les mêmes produits dans les trois : ce qui change, c’est l’espace par utilisateur. Pas d’édition au rabais.',
  'home.pricing.tax': 'hors TVA',
  'home.pricing.per': '/Utilisateur/Mois',
  'home.pricing.cta': 'Parler aux ventes',
  'home.pricing.commitment.title': 'Un engagement à vie',
  'home.pricing.commitment.body':
    'Le prix par utilisateur augmente de 0,50 € tous les quatre ans, et rien d’autre : à vie. Vous le savez le jour où vous arrivez et cela ne change pas.',
  'home.pricing.included.title': 'Une seule édition',
  'home.pricing.included.body':
    'Pas de forfaits par fonctionnalité, pas de paliers, pas d’éditions allégées : la suite complète est comprise dans le prix par utilisateur, avec les mêmes fonctions pour tout le monde.',
  'home.pricing.metered.title': 'Ce qui est facturé à part',
  'home.pricing.metered.body': 'Le stockage supplémentaire : à l’usage ou par blocs.',
  'home.pricing.storage.title': 'Le stockage est partagé',
  'home.pricing.storage.body':
    'Le quota de chaque personne s’ajoute à celui de l’organisation : ce que l’une n’utilise pas, les autres en profitent. Et le quota par utilisateur se règle depuis l’organisation.',
  'home.pricing.more': 'Les tarifs en détail, avec un simulateur',
  'meta.pricing.title': 'Tarifs — Sytue One',
  'meta.pricing.description':
    'Trois formules avec toute la suite, au prix par utilisateur et par mois. Calculez ce que Sytue One coûte à votre organisation.',
  'pricing.calc.title': 'Combien cela coûterait-il ?',
  'pricing.calc.body': 'Choisissez une formule et le nombre de personnes qui l’utiliseront.',
  'pricing.calc.plan': 'Formule',
  'pricing.calc.seats': 'Nombre d’utilisateurs',
  'pricing.calc.seatsHelp': 'Un utilisateur par personne disposant de son propre compte.',
  'pricing.calc.education': 'Établissement d’enseignement',
  'pricing.calc.perUser': 'Par utilisateur et par mois',
  'pricing.calc.total': 'Total par mois',
  'nav.downloads': 'Téléchargements',
  'nav.aria': 'Navigation du site',
  'nav.ariaMobile': 'Navigation mobile',
  'nav.home': 'Sytue One — Accueil',
  'nav.openMenu': 'Ouvrir le menu',
  'nav.closeMenu': 'Fermer le menu',
  'theme.toLight': 'Passer en mode clair',
  'theme.toDark': 'Passer en mode sombre',
  'lang.label': 'Langue',
  'cta.start': 'Commencer gratuitement',
  'cta.signIn': 'Se connecter',
  'cta.seeSuite': 'Voir la suite',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Suite bureautique européenne souveraine',
  'meta.home.description':
    'Sytue One : la suite bureautique européenne 100 % dans l’UE. Documents, tableur, présentations, PDF, messagerie, fichiers, agenda et visioconférence.',
  'home.hero.lead': 'Votre productivité,',
  'home.hero.accent': 'souveraine et européenne',
  'home.hero.subtitle':
    'Messagerie, fichiers, documents, agenda, discussions et visioconférence, intégrés comme une seule application et hébergés intégralement dans l’UE.',
  'home.hero.note': 'Sans carte bancaire. Données chez Scaleway (UE). Migration accompagnée.',
  'home.privacy.title': 'Votre travail vous appartient. Votre vie privée aussi.',
  'home.privacy.body':
    'Nous ne vendons pas vos données et ne les utilisons pas pour créer des profils publicitaires.',
  'home.privacy.anonymity':
    'Sytue Analytics protège votre vie privée avec des statistiques agrégées, sans cookies de suivi et avec des identifiants de visiteurs pseudonymes qui changent chaque jour et sont distincts pour chaque site.',
  'home.privacy.account':
    'L’utilisation de la suite nécessite des données de compte et des journaux d’accès afin que nous puissions fournir le service et assurer sa sécurité.',
  'home.privacy.link': 'Comment nous protégeons votre vie privée',
  'home.stats.aria': 'Empreinte européenne',
  'home.stats.regions': 'Régions UE (fr-par · nl-ams · on-premise Madrid)',
  'home.stats.apps': 'Applications avec une seule identité',
  'home.stats.standards': 'Standards ouverts : OIDC, JMAP, CalDAV, CardDAV et WebDAV',
  'home.products.title': 'Une suite, une expérience',
  'home.products.subtitle':
    'Chaque produit partage le même design, la même identité et la même interface. Ils s’utilisent comme une seule application.',
  'home.integration.title': 'L’intégration qu’on attend d’une vraie suite',
  'home.integration.subtitle':
    'Une seule inscription ouvre tout. Provisionnement automatique (SCIM) depuis Sytue ID.',
  'home.integration.sso.title': 'Authentification unique',
  'home.integration.sso.body': 'Une identité (Sytue ID) pour toute la suite. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Interface commune',
  'home.integration.shell.body':
    'Barre supérieure, sélecteur d’applications, recherche et notifications globales dans chaque produit.',
  'home.integration.cross.title': 'Actions transversales',
  'home.integration.cross.body':
    'Joignez un fichier Drive depuis Mail, transformez un e-mail en évènement Calendar et partagez-le dans Rooms sans quitter votre flux.',
  'home.sovereignty.title': 'La souveraineté, vraiment',
  'home.sovereignty.body':
    'Ce n’est pas une promesse marketing : c’est l’architecture. L’infrastructure ne vit que dans des régions européennes et tout repose sur des protocoles ouverts et auditables, sans porte dérobée.',
  'home.sovereignty.link': 'Pourquoi des standards ouverts',
  'home.sovereignty.eu.title': '100 % dans l’UE',
  'home.sovereignty.eu.body':
    'Toute l’infrastructure dans l’UE : Scaleway (fr-par / nl-ams) et une zone on-premise à Madrid. Aucun fournisseur américain pour les données personnelles.',
  'home.sovereignty.gdpr.title': 'Conformité RGPD',
  'home.sovereignty.gdpr.body':
    'DPA, registre des traitements, procédure de réponse aux demandes d’exercice des droits et durées de conservation. Chiffrement en transit (TLS 1.3), au repos et coffre post-quantique de bout en bout en option.',
  'home.sovereignty.lockin.title': 'Aucune dépendance',
  'home.sovereignty.lockin.body':
    'Construite sur des standards ouverts : OIDC, JMAP, CalDAV, CardDAV et WebDAV. Vos données restent portables.',
  'home.standards.overline': 'Œuvre originale de Sytue',
  'home.standards.title': 'Bâtie sur des standards ouverts',
  'home.standards.body':
    'Chaque produit Sytue est une œuvre originale, écrite en Go et en Astro + Preact sur des protocoles ouverts (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Aucun moteur tiers : vos données sont portables et votre suite, souveraine.',
  'home.cta.title': 'Reprenez la main sur votre travail',
  'home.cta.body':
    'Lancez votre organisation dès aujourd’hui. Migration accompagnée depuis Google Workspace ou Microsoft 365.',
  'home.cta.primary': 'Créer mon organisation',
  'home.cta.secondary': 'Parler à un commercial',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Découvrir',
  'product.mail.blurb': 'Messagerie privée et européenne en JMAP, sans traqueurs ni publicité.',
  'product.drive.blurb': 'Fichiers et collaboration, aux couleurs de votre organisation.',
  'product.docs.blurb': 'Documents collaboratifs avec styles, dessins, références et export PDF.',
  'product.calendar.blurb': 'Un agenda CalDAV relié au reste de la suite.',
  'product.contacts.blurb': 'Contacts CardDAV, partagés dans votre organisation.',
  'product.notes.blurb':
    'Carnets, journal, tâches et dessin au stylet — chiffrés et prêts hors ligne.',
  'product.photos.blurb':
    'Galerie photo et éditeur d’images non destructif avec calques et vecteurs.',
  'product.rooms.blurb': 'Canaux chiffrés, messages et visioconférences d’équipe au même endroit.',
  'product.cast.blurb':
    'Vidéo à la demande et direct : téléverser, diffuser et partager, dans l’UE.',
  'product.pages.blurb':
    'Sites web et boutiques en ligne pour votre entreprise, conçus à votre mesure et publiés dans l’UE.',
  'product.bases.blurb':
    'Rapports interactifs, données externes et tables collaboratives, dans l’UE.',
  'product.cloud.blurb': 'Plateforme de déploiement et de données gérées, dans l’UE.',
  'product.id.blurb': 'Une identité unique (SSO + MFA) avec Sytue ID.',
  'product.one.blurb':
    'Votre page d’accueil de la suite : applications, accès rapides, activité récente et avis.',
  'product.sheets.blurb':
    'Des feuilles de calcul avec formules, données externes et graphiques, éditées à plusieurs mains.',
  'product.slides.blurb': 'Des présentations à votre marque, avec thèmes et vue du présentateur.',
  'product.pdf.blurb': 'Lisez, annotez, signez et ordonnez vos PDF sans qu’ils quittent l’Europe.',
  'product.console.blurb':
    'Administration de l’organisation : personnes, accès, conformité et audit.',
  'product.erp.blurb':
    'Vingt-quatre modules et un livre en partie double que la base de données refuse de déséquilibrer.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Toute la suite',
  'productPage.features': 'Tout ce que fait {name}',
  'productPage.featuresPlanned': 'Ce que fera {name}',
  'productPage.builtOn': 'Bâti sur {standard}',
  'productPage.fromScratch':
    "L'éditeur de Docus, Calcus, Diapos et CertiPDF est écrit depuis zéro : un moteur propre à Sytue, pas une intégration tierce.",
  'productPage.shot': 'L’écran principal de {name}, tel qu’il apparaît à la connexion.',
  'productPage.shotFeatures': '{name} en action, ses fonctions à l’écran.',
  'productPage.open': 'Ouvrir {name}',
  'productPage.enDesarrollo': 'Ce produit est en développement : il n’est pas encore disponible.',
  'productPage.included':
    'Inclus dans Sytue One : une seule identité (Sytue ID) et une seule inscription donnent accès à tous les produits. Données 100 % dans l’UE (Scaleway) et portables grâce aux standards ouverts.',
  'product.mail.tagline': 'Une messagerie privée et européenne, sans traqueurs ni publicité.',
  'product.mail.standard': 'JMAP (standard ouvert)',
  'product.mail.p1':
    'Boîte de réception rapide avec fils, libellés, filtres, report et recherches enregistrées.',
  'product.mail.p2':
    'Connectez vos comptes externes (Gmail, Outlook, Yahoo, iCloud, IMAP et POP3).',
  'product.mail.p3':
    'Coffre post-quantique en option, pièces jointes depuis Drive et lien avec Calendar.',
  'product.mail.p4':
    'Chiffrement en transit (TLS 1.3). L’infrastructure de Sytue se trouve dans l’UE. La localisation des services externes dépend de leur fournisseur.',
  'product.drive.tagline':
    'Vos fichiers et votre collaboration, aux couleurs de votre organisation.',
  'product.drive.standard': 'WebDAV (standard ouvert)',
  'product.drive.p1': 'Déposez, organisez et partagez par liens maîtrisés (droits et expiration).',
  'product.drive.p2':
    'Coffre chiffré post-quantique côté client, déverrouillé avec votre Sytue ID.',
  'product.drive.p3':
    'Connectez un stockage externe : Google Drive, OneDrive, S3, WebDAV ou votre NAS.',
  'product.drive.p4':
    'Stockage adossé à S3 en régions européennes, avec visionneuses intégrées et outils PDF.',
  'product.docs.tagline':
    'Documents en coédition temps réel, mise en page complète et formats ouverts.',
  'product.docs.standard': 'Formats ODF/OOXML et édition collaborative en temps réel',
  'product.docs.p1':
    'Écrivez à plusieurs, avec présence en direct, commentaires en fil et suivi des modifications.',
  'product.docs.p2': 'Styles personnalisés, sections de page, équations, dessins et références.',
  'product.docs.p3': 'Modèles d’organisation, thèmes de marque et export accessible PDF/UA-1.',
  'product.docs.p4':
    'Ouvrez vos fichiers Word et OpenDocument ; tout est enregistré dans votre Drive européen.',
  'product.calendar.tagline': 'Votre agenda, relié au reste de la suite.',
  'product.calendar.standard': 'CalDAV (standard ouvert)',
  'product.calendar.p1':
    'Vues jour, plusieurs jours, semaine, mois et agenda avec un second fuseau horaire.',
  'product.calendar.p2':
    'Événements récurrents, alertes de conflit, disponibilité partagée et rappels natifs.',
  'product.calendar.p3':
    'Créez des événements directement depuis un e-mail dans Mail ou depuis une note.',
  'product.calendar.p4': 'Compatible avec n’importe quel client CalDAV.',
  'product.contacts.tagline': 'Les contacts de votre organisation, partagés et portables.',
  'product.contacts.standard': 'CardDAV (standard ouvert)',
  'product.contacts.p1':
    'Carnet d’adresses partagé dans votre organisation, avec interactions récentes.',
  'product.contacts.p2': 'Import et export en vCard et CSV.',
  'product.contacts.p3':
    'Fusionnez les doublons sans perdre de données et repérez les fiches incomplètes.',
  'product.contacts.p4': 'Compatible avec n’importe quel client CardDAV.',
  'product.notes.tagline': 'Tout ce que vous voulez garder, au même endroit et entre vos mains.',
  'product.notes.standard': 'Modèle propre sur des standards ouverts (API REST propre)',
  'product.notes.p1':
    'Carnets imbriqués, journal quotidien, tâches unifiées et vues libre, en colonnes ou en liste.',
  'product.notes.p2':
    'Éditeur par blocs, dessin au stylet et liens vers Drive, Docus, Calendar, Rooms et d’autres notes.',
  'product.notes.p3': 'Chiffrement de bout en bout : votre clé ne quitte jamais votre appareil.',
  'product.notes.p4':
    'Capture hors ligne et contrôle total sur ce qui entre dans la recherche de la suite.',
  'product.rooms.tagline': 'Canaux, messages et visioconférences d’équipe, réunis.',
  'product.rooms.standard':
    'Messagerie chiffrée de bout en bout (Matrix) et appels WebRTC (LiveKit)',
  'product.rooms.p1':
    'Canaux chiffrés de bout en bout, messages directs et discussions inter-organisations.',
  'product.rooms.p2': 'Visioconférences et messages vocaux intégrés dans chaque canal.',
  'product.rooms.p3':
    'Mentions, rappels, réponses enregistrées et notifications unifiées de la suite.',
  'product.rooms.p4':
    'Historique consultable, lecture hors ligne et intégration avec Drive dans tout Sytue One.',
  'product.cloud.p4': 'Domaines personnalisés avec TLS automatique.',
  'product.cloud.p3': 'Stockage S3 et fonctions gérées.',
  'product.cloud.p2': 'Base Postgres avec API REST automatique.',
  'product.cloud.p1': 'Une préversion à chaque PR et un retour arrière instantané.',
  'product.cloud.standard': 'PaaS native Kubernetes',
  'product.cloud.tagline': 'Votre code déployé et vos données gérées, dans l’Union européenne.',
  'product.id.tagline': 'Une identité pour toute la suite. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (standard ouvert)',
  'product.id.p1':
    'Authentification unique sur tous les produits — déverrouille aussi le coffre chiffré.',
  'product.id.p2': 'Clés d’accès (WebAuthn), MFA par TOTP et connexion par mobile vérifié.',
  'product.id.p3': 'Provisionnement automatique (SCIM) et fédération SAML depuis votre annuaire.',
  'product.id.p4':
    'Profil, sessions, export autonome de vos données et contrôle du compte au même endroit.',
  'product.one.tagline': 'Tout Sytue One en un clic, par la même porte.',
  'product.one.standard': 'Une seule connexion (Sytue ID) pour toute la suite',
  'product.one.p1':
    'Lanceur personnalisable avec vos applications, compteurs de non-lus et outils connectés.',
  'product.one.p2':
    'Recherche sur toute la suite et palette de commandes (⌘K) avec filtres et calculatrice.',
  'product.one.p3':
    'Réunions du jour avec liens d’accès, courrier non lu, horloges mondiales, quota et travaux récents.',
  'product.one.p4':
    'Applications natives de bureau et mobiles, utilisables aussi hors ligne sans compte.',
  'product.sheets.tagline':
    'Des chiffres qui se comprennent, dans une feuille qui travaille avec vous.',
  'product.sheets.standard': 'Formats ODF/OOXML et édition collaborative en temps réel',
  'product.sheets.p1':
    'Plus de 850 formules, gestionnaire de noms, analyse rapide et audit des formules.',
  'product.sheets.p2':
    'Importez et transformez des données externes depuis des bases SQL, des API et Sytue Dashboards.',
  'product.sheets.p3':
    'Tableaux croisés dynamiques avancés, chronologies, segments et plus de 15 types de graphiques.',
  'product.sheets.p4': 'Export en ODS, XLSX et PDF ; ouverture des fichiers Excel.',
  'product.slides.tagline': 'Racontez l’histoire ; la diapositive suit.',
  'product.slides.standard': 'Formats ODF/OOXML et édition collaborative en temps réel',
  'product.slides.p1':
    'Thèmes, dispositions et masques personnalisés aux couleurs de votre organisation.',
  'product.slides.p2':
    'Vue du présentateur avec notes, pointeur laser, stylo en direct et diffusion via Cast.',
  'product.slides.p3': '62 formes, fusion vectorielle, effets, graphiques, SmartArt et équations.',
  'product.slides.p4': 'Export en ODP, PPTX et PDF ; ouverture des fichiers PowerPoint.',
  'product.pdf.tagline':
    'Le PDF, de bout en bout, dans votre navigateur et vos applications natives.',
  'product.pdf.standard':
    'PDF (ISO 32000) avec annotations, formulaires standard et signatures eIDAS',
  'product.pdf.p1': 'Lisez confortablement, surlignez, commentez, dessinez, mesurez et comparez.',
  'product.pdf.p2':
    'Signez avec votre certificat, demandez des signatures externes et vérifiez la révocation.',
  'product.pdf.p3':
    'Organisateur visuel de pages : fusionner, diviser, intercaler, livret, recadrer et filigraner.',
  'product.pdf.p4':
    'Formulaires, caviardage définitif, OCR, mots de passe et prise en charge complète du coffre sur l’appareil.',
  'product.console.tagline': 'Gouvernez la suite sans quitter un écran.',
  'product.console.standard': 'SCIM, SAML et OpenID Connect (standards ouverts)',
  'product.console.p1':
    'Personnes, groupes statiques et dynamiques, rôles et droits par module de l’ERP.',
  'product.console.p2':
    'SSO avec votre fournisseur, provisionnement SCIM et politiques d’accès externe.',
  'product.console.p3':
    'Règles d’accès conditionnel, appareils de confiance et accès privilégié avec approbation.',
  'product.console.p4':
    'Registres RGPD, conservations légales et journal d’audit exportable vers votre SIEM.',
  'product.erp.tagline': 'Tout l’ERP, et le catalogue de modèles tient dans un fichier de données.',
  'product.erp.standard':
    'Comptabilité en partie double, catalogue de modèles en JSON et une seule API REST',
  'product.erp.p1':
    'Vingt-quatre modules et trente-six modèles : contacts, ventes, achats, stocks, production, facturation, comptabilité, projets et RH.',
  'product.erp.p2':
    'Chaînage VERI*FACTU, factures électroniques Facturae et UBL, banque Norma 43 et point de vente intégré.',
  'product.erp.p3':
    'Les montants sont en centimes entiers, jamais en virgule flottante, et l’équilibre est imposé par la base.',
  'product.erp.p4':
    'Ce qui est comptabilisé ne se retouche pas : on corrige par une autre écriture, ce qui distingue un livre d’un tableur.',
  'product.one.f1':
    'Lanceur personnalisable avec toutes les apps de la suite (réordonner, masquer, pastilles de non-lus) et les outils tiers connectés par votre organisation.',
  'product.one.f2':
    'Actions rapides : écrire un e-mail, nouveau document, envoyer vers Drive, créer un événement, un contact, une note ou un canal.',
  'product.one.f3':
    'Page d’accueil avec réunions à rejoindre, compte à rebours, demain et cette semaine, courrier non lu, horloges mondiales et espace utilisé.',
  'product.one.f4':
    'Recherche globale et palette de commandes (⌘K / Ctrl+K) avec filtres par app et par date, recherches récentes, commandes du portail et calculatrice intégrée.',
  'product.one.f5':
    'Activité récente sur toute la suite avec épinglage et retrait, plus recherche et filtres dans Activité.',
  'product.one.f6':
    'Centre de notifications partagé entre toutes vos organisations, avec recherche, regroupement des doublons, lecture par lot et statut personnalisé avec expiration.',
  'product.one.f7':
    'Assistant autonome « Importer vos données » pour rapatrier e-mails, fichiers, agenda et contacts depuis Google Workspace ou Microsoft 365.',
  'product.one.f8':
    'Une seule connexion déverrouille le coffre post-quantique chiffré dans Drive, Mail, Photos, Notepads et Rooms.',
  'product.one.f9':
    'Connectez vos appareils : profil pour iPhone et Mac, Android et ordinateur, en deux étapes.',
  'product.one.f10':
    'Applications natives de bureau et mobiles avec widgets système interactifs, mises à jour automatiques et utilisation complète hors ligne sans compte.',
  'product.one.f11': 'Assistant de bienvenue qui prépare l’organisation sans manuel.',
  'product.mail.f1':
    'Fils de conversation avec lecture, réponse, transfert en pièce jointe, recherche dans le fil et impression complète.',
  'product.mail.f2':
    'Dossiers, libellés colorés, expéditeurs importants, recherches récentes et enregistrées, et opérateurs (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Règles automatiques à l’arrivée ou sur les messages existants, report, mise en sourdine, épinglage et rappels de suivi.',
  'product.mail.f4':
    'Envoi programmé (avec envoi immédiat), « Annuler l’envoi », envoyer et archiver, et file d’attente de rédaction hors ligne.',
  'product.mail.f5':
    'Signatures multiples, modèles de réponse enregistrés, alias d’expéditeur et réponse automatique d’absence.',
  'product.mail.f6': 'Boîtes partagées et déléguées avec droits de lecture et d’envoi.',
  'product.mail.f7':
    'Rédacteur enrichi avec pièces jointes depuis Drive sans dupliquer les fichiers, réduction des photos, glisser-déposer et avertissement d’adresses externes.',
  'product.mail.f8':
    'Contenu distant bloqué par défaut, compteur de traqueurs, alertes de liens trompeurs et désabonnement en un clic.',
  'product.mail.f9':
    'Authentification de l’expéditeur (SPF, DKIM, DMARC) et courrier signé (PGP et S/MIME) vérifiés et signalés ; en-têtes bruts et vue originale (.eml).',
  'product.mail.f10':
    'Boîte de réception en option dans le coffre post-quantique chiffré, avec opérateurs de recherche, règles et intégration Drive.',
  'product.mail.f11':
    'Comptes externes dans Mail : connectez Gmail, Outlook, Yahoo, iCloud, IMAP et POP3 à côté de votre boîte Sytue.',
  'product.mail.f12':
    'Accès aussi depuis Thunderbird, Outlook, Apple Mail ou votre téléphone, avec des mots de passe d’application.',
  'product.mail.f13':
    'Aperçu intégré des pièces jointes, téléchargement de toutes les pièces jointes en ZIP et copie en un clic des codes de vérification.',
  'product.mail.f14':
    'Adresses en pastilles avec Contacts à un clic, passage automatique en CCI avec beaucoup de personnes et avertissement si vous écrivez « ci-joint » sans rien joindre.',
  'product.mail.f15':
    'Hygiène de boîte : nettoyez tous les messages d’un expéditeur, voyez ce qui occupe le plus d’espace et déplacez ou téléchargez par lot.',
  'product.mail.f16':
    'Règles directement depuis un e-mail ouvert, vider la corbeille en une fois, vue liste compacte et raccourcis clavier avec « ? ».',
  'product.drive.f1':
    'Mon espace, espaces d’équipe, partagés avec moi, dossiers épinglés, récents, favoris et corbeille interrogeable avec restauration par lot.',
  'product.drive.f2':
    'Glissez ou collez pour téléverser, gestion des conflits, annulation d’envoi, annulation de déplacement/renommage et actions par lot.',
  'product.drive.f3':
    'Liens de partage à deux niveaux (lecture ou modification), mot de passe et expiration, plus étiquettes de confidentialité qui bloquent les liens publics.',
  'product.drive.f4': 'Historique des versions avec restauration et comparaison côte à côte.',
  'product.drive.f5':
    'Visionneuses intégrées sans téléchargement : images avec zoom, rotation et diaporama, Markdown mis en forme, tableaux CSV, PDF et aperçu/extraction ZIP.',
  'product.drive.f6':
    'Créez et modifiez des fichiers texte sur place, ou ouvrez des documents bureautiques dans Docus, Calcus, Diapos et CertiPDF.',
  'product.drive.f7':
    'Organisez les pages d’un PDF directement depuis Drive : sélectionner, réordonner, supprimer, pivoter, numéroter, filigraner, en-têtes et pieds de page.',
  'product.drive.f8':
    'Coffre chiffré post-quantique côté client (age-MLKEM768-X25519), déverrouillé une fois avec Sytue ID et partagé dans toute la suite.',
  'product.drive.f9':
    'Connectez votre propre stockage : Google Drive, Microsoft OneDrive, buckets S3, WebDAV ou un NAS sur site via un tunnel Sytue.',
  'product.drive.f10':
    'Outils de stockage : filtre par type de fichier, taille des dossiers, détecteur de doublons, éléments les plus volumineux et export CSV du contenu d’un dossier.',
  'product.drive.f11':
    'Partagez dans un canal Rooms, joignez à Mail sans dupliquer le fichier ou copiez une vidéo directement vers Sytue Cast.',
  'product.drive.f12':
    'Accès WebDAV et client de bureau natif intégré au gestionnaire de fichiers de votre système.',
  'product.drive.f13': 'Stockage S3 en régions européennes, avec votre quota toujours visible.',
  'product.drive.f14': 'File hors ligne dans l’application native et recherche sur toute la suite.',
  'product.docs.f1':
    'Édition collaborative en temps réel avec présence en direct, panneau Activité et appels vocaux ou vidéo directs depuis le document.',
  'product.docs.f2':
    'Ruban à onglets : Accueil, Insertion, Mise en page, Références, Publipostage et Révision.',
  'product.docs.f3':
    'Styles de paragraphe et de caractère personnalisés, petites capitales, espacement des lettres, bordures et trames, styles de soulignement, double barré et effets de texte.',
  'product.docs.f4':
    'Mise en page complète : sections avec formats et marges propres, en-têtes et pieds de page première/paires, pages de garde, lettrines, numéros de ligne, césure automatique et marques invisibles (¶).',
  'product.docs.f5':
    'Éditeur de dessin vectoriel, 62 formes Office (28 avec poignées jaunes et dégradés), SmartArt, graphiques, zones de texte avec habillage et réglages luminosité/contraste/recoloration.',
  'product.docs.f6':
    'Tableaux avec galerie de 24 styles, tri, conversion texte-tableau et tableau-texte, plus rapports Power BI intégrés.',
  'product.docs.f7':
    'Éditeur d’équations, signets, liens internes, plan pliable, tables des matières, des illustrations et des tableaux, notes de bas de page et citations MLA, Chicago, ISO 690 et IEEE.',
  'product.docs.f8': 'Publipostage : fusion de données pour lettres, enveloppes et étiquettes.',
  'product.docs.f9':
    'Commentaires en fil, suivi des modifications, comparaison côte à côte de versions et sections protégées par personne.',
  'product.docs.f10':
    'Outils de rédaction et d’accessibilité : recherche/remplacement regex, correction automatique, objectif de mots, lisibilité, mode concentration, lecture à voix haute et vérificateur d’accessibilité.',
  'product.docs.f11':
    'Modèles d’organisation versionnés, blocs réutilisables, thèmes de marque actualisables en un clic et liens publics avec mot de passe et expiration.',
  'product.docs.f12':
    'Assistant IA optionnel pour réécrire, traduire ou résumer, uniquement si votre organisation l’active.',
  'product.docs.f13':
    'Export en ODT, DOCX, PDF/UA-1 accessible, HTML et Markdown ; ouverture des fichiers Word et OpenDocument depuis Drive.',
  'product.docs.f14':
    'En-têtes, pieds de page, numérotation personnalisée, symboles et filigranes.',
  'product.docs.f15':
    'Enregistrement automatique dans votre Drive européen, avec historique complet des versions.',
  'product.sheets.f1':
    'Plus de 850 formules avec aide contextuelle, recalcul instantané et gestionnaire de noms (classeur ou feuille).',
  'product.sheets.f2':
    'Audit des formules : afficher les formules, repérer les antécédents et dépendants, évaluation pas à pas, fenêtre Espion, volets fractionnés et Atteindre cellules.',
  'product.sheets.f3':
    'Mise en forme : styles de cellules, mise en forme conditionnelle (moyennes, dates, icônes, barres), soulignement double et comptable, rotation du texte, ajustement et formats numériques régionaux.',
  'product.sheets.f4':
    'Outils de données : Analyse rapide (Ctrl+Q), remplissage instantané par l’exemple, séries, feuille de prévision, consolider, statistiques de colonne, cases à cocher et validation.',
  'product.sheets.f5':
    'Vues filtrées personnelles nommées, filtre avancé par critères, tri multicritère et tri ou filtre par couleur ou icône.',
  'product.sheets.f6':
    'Graphiques et visuels : cascade, histogramme, Pareto, entonnoir, boîte à moustaches, treemap, rayons de soleil, bulles, boursier, graphique croisé dynamique, sparklines, courbes de tendance, barres d’erreur et axes secondaires.',
  'product.sheets.f7':
    'Tableaux croisés dynamiques avec champs et éléments calculés, regroupements, écarts, classements, chronologies, segments et exploration détaillée.',
  'product.sheets.f8':
    'Données externes : importez, transformez étape par étape et actualisez des données depuis PostgreSQL, MySQL, MariaDB, SQL Server, des API REST et Sytue Dashboards.',
  'product.sheets.f9':
    'Solveur pour trouver la valeur qui atteint un objectif, plus scripts utilisateur et macros.',
  'product.sheets.f10':
    'Formes et images sur la feuille : 62 formes Office avec poignées jaunes, dégradés, réflexion, lueur, biseau et retouches d’image.',
  'product.sheets.f11':
    'Feuilles protégées avec plages modifiables par personne, commentaires ancrés aux cellules et collaboration en temps réel avec présence.',
  'product.sheets.f12':
    'Mise en page d’impression : zone d’impression, lignes ou colonnes de titre répétées, marges, format de papier et ajustement aux pages.',
  'product.sheets.f13':
    'Recherche dans tout le classeur, surbrillance de la ligne et colonne actives et masquage/affichage des feuilles.',
  'product.sheets.f14':
    'Export en ODS, XLSX et PDF ; ouverture des fichiers Excel et Calc depuis Drive.',
  'product.slides.f1':
    'Thèmes et palettes personnalisés à l’image de votre organisation, dispositions sur mesure, édition du masque et alertes de contraste.',
  'product.slides.f2':
    '62 formes Office avec poignées jaunes, fusion de formes et dessin à main levée, dégradés, SmartArt, graphiques, connecteurs et équations.',
  'product.slides.f3':
    'Effets visuels sur formes, images et texte : ombres externes et internes, lueur, bords adoucis, réflexion, biseau, effets de texte, recadrage/remplacement d’image et luminosité/contraste/recoloration.',
  'product.slides.f4':
    'Galerie de 24 styles de tableau, sections nommées dans le bandeau, mode plan et réutilisation de diapositives d’autres présentations avec sections et commentaires.',
  'product.slides.f5':
    'Vidéo et audio intégrés avec découpe dans l’app, sous-titres WebVTT multilingues et narration vocale par diapositive.',
  'product.slides.f6':
    'Présentation plein écran avec vue du présentateur, pause du minuteur, pointeur laser (L), stylo et gomme en direct (D/E) et grille de diapositives (G).',
  'product.slides.f7':
    'Diaporamas personnalisés, vérification du minutage, animations et transitions (balayer, recouvrir, découvrir, fractionner, cadre) avec durée et délai.',
  'product.slides.f8':
    'Présentez en direct via Sytue Cast, en programmant la diffusion et en synchronisant la diapositive active.',
  'product.slides.f9':
    'Collaboration en temps réel avec présence, commentaires ancrés à la diapositive, annuler/rétablir global et appels directement depuis la présentation.',
  'product.slides.f10':
    'Protégez des diapositives, des objets ou le masque contre les modifications, avec ou sans mot de passe.',
  'product.slides.f11':
    'Vérificateur d’accessibilité incluant le masque, recherche/remplacement dans les notes et impression de documents ou de pages de notes.',
  'product.slides.f12':
    'Export en ODP, PPTX et PDF ; ouverture des fichiers PowerPoint et Impress depuis Drive.',
  'product.slides.f13': 'Enregistrement automatique avec historique complet des versions.',
  'product.pdf.f1':
    'Visionneuse rapide avec plan, vignettes, recherche surlignée, retour au passage précédent, reprise au point de lecture, papier sombre et sépia, défilement automatique et mode présentation.',
  'product.pdf.f2':
    'Annotations : surligner, souligner, barrer, commentaires en fil, dessin à main levée, formes, flèches, tampons personnalisés et réglages trait/remplissage/opacité.',
  'product.pdf.f3':
    'Zones de texte, mesures de distance et de surface, captures de zone et extraction d’images.',
  'product.pdf.f4':
    'Formulaires : remplissez les champs existants ou créez et modifiez les vôtres.',
  'product.pdf.f5':
    'Signatures numériques : signez avec le certificat de votre système (y compris cachets qualifiés) et demandez des signatures internes ou externes.',
  'product.pdf.f6':
    'Panneau de vérification des signatures avec contrôle optionnel de révocation OCSP/CRL et prise en charge de la liste de confiance de l’UE.',
  'product.pdf.f7':
    'Caviardage définitif : ce que vous masquez disparaît du fichier lui-même, pas seulement de l’affichage.',
  'product.pdf.f8':
    'Organisateur visuel de pages : fusionner, diviser en fichiers, extraire, supprimer, réordonner, pivoter, intercaler, séparer les doubles pages, multipages et mise en livret.',
  'product.pdf.f9':
    'Recadrage visuel ou suppression automatique des marges blanches, numérotation (y compris Bates), en-têtes, pieds de page, filigranes, arrière-plans et métadonnées modifiables.',
  'product.pdf.f10':
    'Comparaison côte à côte de deux PDF et impression sélective des pages choisies.',
  'product.pdf.f11':
    'Couche texte OCR pour rendre interrogeables les PDF numérisés (si Sytue AI est activé par votre organisation).',
  'product.pdf.f12': 'Documents protégés par mot de passe et autorisations granulaires.',
  'product.pdf.f13':
    'Lecture à voix haute avec commandes vocales et annulation des dernières modifications.',
  'product.pdf.f14':
    'Prise en charge complète sur l’appareil pour les PDF stockés dans votre coffre Drive chiffré : protéger, caviarder, signer, comparer et certifier sans quitter votre appareil.',
  'product.calendar.f1':
    'Vues mois, semaine, 2 à 6 jours, jour et agenda, avec points d’événement sur le mini-mois, « Aujourd’hui », format 12/24 h, premier jour personnalisable et actualisation automatique.',
  'product.calendar.f2': 'Second fuseau horaire affiché à côté de votre planning principal.',
  'product.calendar.f3':
    'Récurrence souple (quotidienne, hebdomadaire, mensuelle tous les N ou par position dans le mois) ; modifiez cet événement, celui-ci et les suivants, ou tous.',
  'product.calendar.f4':
    'Rappels par événement avec report, bouton direct « Rejoindre la réunion » et alertes système natives même app fermée (y compris pour les agendas partagés).',
  'product.calendar.f5':
    'Invitations avec réponses (oui, peut-être, non), coller plusieurs adresses avec saisie semi-automatique depuis Contacts et masquer les événements refusés.',
  'product.calendar.f6':
    '« Trouver un créneau » libre entre les personnes invitées, état libre/occupé, alertes de conflit et disponibilité partageable.',
  'product.calendar.f7': 'Salles et ressources réservables avec disponibilité en temps réel.',
  'product.calendar.f8':
    'Agendas partagés avec droits, ensembles d’agendas, agenda par défaut et agendas partagés avec vous.',
  'product.calendar.f9':
    'Abonnement à des agendas externes (ICS), import de fichiers .ics, plusieurs agendas colorés et couleur par événement.',
  'product.calendar.f10':
    'Modèles d’événement, création rapide, durées prédéfinies, liens cliquables et création directe depuis Mail ou Notepads.',
  'product.calendar.f11':
    'Dupliquez un événement ou copiez-le vers un autre jour ou agenda, et exportez-le en .ics ou vers l’agenda de votre système.',
  'product.calendar.f12': 'Imprimez votre planning ou enregistrez-le en PDF.',
  'product.calendar.f13':
    'Fonctionne avec n’importe quel client CalDAV : Apple Calendrier, Thunderbird et plus.',
  'product.calendar.f14': 'File hors ligne et widgets d’agenda système sur ordinateur et mobile.',
  'product.contacts.f1':
    'Carnets d’adresses, y compris l’annuaire partagé de votre organisation et le regroupement par organisation.',
  'product.contacts.f2':
    'Fiche complète : téléphones, e-mails, adresses, organisation, anniversaire, dates clés, notes rapides datées, relations et photo.',
  'product.contacts.f3':
    'Panneau d’interactions récentes affichant vos derniers e-mails et événements Calendar avec cette personne, ainsi que ses collègues de la même organisation.',
  'product.contacts.f4': 'Libellés (créés à la volée), favoris et contacts consultés récemment.',
  'product.contacts.f5':
    'Détection et fusion de doublons sans perte de données, alerte à la création si la personne existe déjà et filtre des fiches incomplètes.',
  'product.contacts.f6':
    'Import et export vCard et CSV ; dupliquez, copiez la fiche ou son lien, partagez par e-mail ou exportez un contact seul.',
  'product.contacts.f7':
    'Actions par lot : copier les e-mails, afficher les téléphones ou planifier une réunion pour une sélection, plus corbeille avec récupération complète.',
  'product.contacts.f8':
    'Recherche instantanée avec opérateurs, tri par nom et saisie semi-automatique dans Mail et Calendar.',
  'product.contacts.f9': 'Fonctionne avec n’importe quel client CardDAV.',
  'product.contacts.f10':
    'Prochains anniversaires et dates clés de votre carnet, avec ajout en un clic dans Calendar.',
  'product.contacts.f11':
    'Lancez une réunion, envoyez un SMS ou copiez une adresse e-mail sans quitter la fiche.',
  'product.contacts.f12': 'Relations cliquables qui ouvrent directement le contact lié.',
  'product.contacts.f13':
    'Disponible hors ligne sur ordinateur et mobile, avec synchronisation optionnelle vers Sytue.',
  'product.notes.f1':
    'Carnets imbriqués avec icône, couleur, favoris et archive ; quatre vues : toile libre, colonnes, liste et tableau par libellé.',
  'product.notes.f2':
    'Journal quotidien en vues jour, semaine et mois, « Ce jour-là » des années précédentes, agenda Calendar intégré et syntaxe de capture rapide.',
  'product.notes.f3':
    'Vue Tâches unifiée de tous les carnets (en cours, terminées, annulées, report, reconduction avec sous-tâches) et rappels récurrents actifs même app fermée.',
  'product.notes.f4':
    'Éditeur par blocs avec menus « / » et « + » : encadrés, sections pliables, pastilles de statut, décisions, dates, colonnes, code coloré, images et fichiers.',
  'product.notes.f5':
    'Dessin à main levée dans toute note avec Apple Pencil, S Pen et autres stylets (pression, gomme, double tap), enregistré en PNG avec traits modifiables.',
  'product.notes.f6':
    'Douze types de notes : texte, tâches, liens, couleur, image et références dynamiques vers Drive, Docus, Calendar, Rooms et d’autres notes.',
  'product.notes.f7':
    'Liens wiki « [[ », mentions « @ », rétroliens, Markdown en ligne, calcul rapide « = », sélecteur d’emojis (« : ») et poignées pour réordonner ou convertir les blocs.',
  'product.notes.f8':
    'Tableaux triables avec en-têtes, totaux, fusion de cellules et copier/coller CSV, plus cases à cocher modifiables sans ouvrir l’éditeur.',
  'product.notes.f9':
    'Rédaction concentrée : largeur de lecture, mode concentration, objectif de mots, table des matières, temps de lecture, rechercher/remplacer dans une note ou un carnet et modèles personnalisés.',
  'product.notes.f10':
    'Outils de note : fusionner des notes, scinder par titres, convertir des cases en tâches, comparer des versions, protéger des notes et copier en Markdown.',
  'product.notes.f11': 'Visibilité par carnet : privé, personnel, organisation ou lien public.',
  'product.notes.f12':
    'Chiffrement de bout en bout pour les carnets sensibles, déverrouillé sans friction avec Sytue ID, plus verrouillage par inactivité : Sytue ne peut pas les lire.',
  'product.notes.f13':
    'Vous choisissez quels carnets entrent dans la recherche de la suite, avec filtres et recherches récentes.',
  'product.notes.f14':
    'Exportez un carnet entier ou une note seule en HTML, PDF, Markdown et plus ; importez des sauvegardes.',
  'product.notes.f15':
    'Partagez une note dans un canal Rooms, déposez ou collez pour créer des notes et déplacez ou dupliquez des carnets.',
  'product.notes.f16': 'File de capture hors ligne complète et lecture des carnets ouverts.',
  'product.photos.tagline':
    'Vos photos et un éditeur d’images non destructif complet, sans quitter l’Europe.',
  'product.photos.standard':
    'Originaux dans Sytue Drive ; moteur d’édition unifié dans le navigateur et les apps natives',
  'product.photos.p1':
    'Chronologie par jour, mois ou année, albums, comparaison côte à côte et galerie chiffrée de bout en bout.',
  'product.photos.p2':
    'Calques non destructifs, groupes, masques, modes de fusion, effets de calque, réglages et filtres dynamiques.',
  'product.photos.p3':
    'Retouche complète, Fluidité, peinture avec pinceaux personnalisés et ABR, maillage, projection 360° et plume vectorielle.',
  'product.photos.p4':
    'Chaque réglage est une recette : l’original dans Drive n’est jamais altéré, avec historique ramifié et instantanés.',
  'product.photos.f1':
    'Chronologie par jour, mois ou année avec saut de date, grille justifiée, sélection multiple, souvenirs, détecteur de doublons et comparaison côte à côte de 2 à 10 photos.',
  'product.photos.f2':
    'Albums (créer, renommer, épingler, chercher, trier, couverture), visionneuse plein écran avec diaporama réglable, texte alternatif et suggestions d’albums par IA optionnelle, et corbeille avec restauration.',
  'product.photos.f3':
    'Les originaux restent dans votre Sytue Drive, les données EXIF sont lues en local, les photos et albums chiffrés de bout en bout fonctionnent sans friction et l’export sort en pleine résolution.',
  'product.photos.f4':
    'Moteur de recettes non destructif compilé une seule fois en Go pour des pixels identiques dans le navigateur, les apps natives et l’export serveur en pleine résolution.',
  'product.photos.f5':
    'Pile complète de calques : groupes imbriqués, masques d’écrêtage, opacité, tous les modes de fusion, plages de fusion tonale, verrouillage, liaison, étiquettes couleur, recherche, isolation, états et 10 effets de calque.',
  'product.photos.f6':
    'Placez une autre photo de la galerie comme calque avec sa propre édition : déplacer, redimensionner, incliner, pivoter, retourner, répéter en motif, utiliser en remplissage ou en carte de déplacement.',
  'product.photos.f7':
    'Sélections complètes : cadres, lassos libre/polygonal/magnétique, baguette magique, pinceau de sélection, sélection sujet et objet sur l’appareil, par couleur, lumière, canal ou calque, pinceau d’affinage, sauvegarde et export.',
  'product.photos.f8':
    'Masques non destructifs : pinceau, dégradés multi-étapes, luminosité, couleur, canal, bande de fréquences, forme de calque et masques composites — déplaçables, orientables et affinables.',
  'product.photos.f9':
    'Réglages de lumière et couleur : exposition, niveaux, courbes, TSL par couleur, recoloration, mélangeur de couches, couleur sélective, courbe de transfert, virage partiel, point gris, correction d’objectif, carte de normales, préréglages et LUT 3D (import/export .cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Filtres dynamiques : flous gaussien, médian, bilatéral, ponctuel et profondeur de champ, netteté, détail et bruit, poussière et rayures, suppression spectrale de trames, éclairage, relief, demi-teinte, distorsion, Voronoï, déplacement et équations personnalisées.',
  'product.photos.f11':
    'Retouche complète : remplissage adapté au contenu sur l’appareil, suppression d’imperfections, pièce, clonage et correcteur (avec échelle, rotation, retournement ou source d’une autre photo), doigt, densité tonale +/-, yeux rouges, calques de retouche et séparation de fréquences.',
  'product.photos.f12':
    'Fluidité sur maillage : pousser, dilater, contracter, tourbillon, turbulence, cloner, reconstruire et figer des zones avec intensité et profil de pinceau réglables.',
  'product.photos.f13':
    'Calques de peinture avec 32 pinceaux intégrés, pinceau pixel, pinceau mélangeur lumière ou pigments, remplacement de couleur, pot de peinture, gommes de fond et de couleur, pinceau historique, symétrie, stabilisateur et double couleur.',
  'product.photos.f14':
    'Éditeur et catégories de pinceaux personnalisés : créez des pinceaux de zéro, d’une image ou d’une sélection, importez/exportez des packs .abr et dessinez avec pression, gomme et double tap sur Apple Pencil, S Pen et stylets.',
  'product.photos.f15':
    'Redimensionnement d’image (7 algorithmes dont xBR et EPX pixel art, avec PPP) et de zone de travail ; recadrage par taille, ratio, sélection ou hors cadre avec repères, affichage des zones rognées et redressement par ligne.',
  'product.photos.f16':
    'Calques de géométrie non destructifs : déformation par maillage Bézier, perspective à un ou deux plans, points d’ancrage et projection dynamique pour retoucher de face des surfaces inclinées ou des photos 360°.',
  'product.photos.f17':
    '25 formes vectorielles paramétriques à dimensions éditables, codes QR dynamiques, remplissages et contours unis ou dégradés, pointillés, embouts, pointes de flèche, profils de pression et blocs de texte.',
  'product.photos.f18':
    'Outil Plume et édition de nœuds Bézier (anguleux, lisses, automatiques), plus formes composées non destructives et opérations booléennes (additionner, soustraire, intersecter, exclure, diviser et fusionner).',
  'product.photos.f19':
    'Règles (à échelle réelle), repères, colonnes, marges, grilles classiques et isométriques, magnétisme universel, mesure de distance/angle/surface, infos pointeur, pipettes et scopes en direct (histogramme, forme d’onde, parade, vecteurscope, densité spectrale).',
  'product.photos.f20':
    'Zoom, déplacement et rotation fluides avec loupe, navigateur, vues enregistrées, seconde vue, grille de pixels et rideau avant/après, plus arbre d’historique ramifié (enregistrable avec la photo) et instantanés.',
  'product.rooms.f1':
    'Canaux publics et privés classés par catégories, messages directs, groupes et conversations inter-organisations par @identifiant global.',
  'product.rooms.f2':
    'Messagerie chiffrée de bout en bout sur vos appareils via Matrix, déverrouillée automatiquement avec Sytue ID, avec récupération automatique des clés et lecture hors ligne pendant la reconnexion.',
  'product.rooms.f3':
    'Fils, réactions, citations, mentions, messages épinglés et enregistrés, réponses enregistrées, brouillons, rappels, sélection multiple et annulation de suppression.',
  'product.rooms.f4':
    'Mise en forme avec barre « Aa » et raccourcis : gras, italique, code, citations, listes, liens vers #canaux et URL.',
  'product.rooms.f5':
    'Pièces jointes, images avec visionneuse zoom, GIF et emojis personnalisés ; partagez des fichiers depuis Drive ou enregistrez des pièces jointes chiffrées directement dans Drive.',
  'product.rooms.f6':
    'Messages vocaux, envoi programmé, priorité, accusé de lecture, « vu par » et messages longs pliables.',
  'product.rooms.f7': 'Commandes slash et cartes : sondages et tâches attribuables.',
  'product.rooms.f8':
    'Visioconférences dans le canal : caméra, écran, main levée, chat, enregistrement, appuyer pour parler, alerte micro coupé, raccourcis et durée d’appel.',
  'product.rooms.f9':
    'Réunions programmées, liens d’invitation et connexions externes (y compris liens Google Meet).',
  'product.rooms.f10': 'Bots, webhooks et intégrations avec d’autres outils.',
  'product.rooms.f11':
    'Fiches personne (statut, e-mail, heure locale, message, appel), présence, statut personnalisé, notifications par canal, aperçus masqués et réglages audio par appareil.',
  'product.rooms.f12': 'Filtre des canaux non lus, vue Mentions dédiée et navigation par date.',
  'product.rooms.f13': 'Recherche dans l’historique et depuis toute la suite.',
  'product.rooms.f14': 'Temps réel sur WebSocket, avec reconnexion rapide sans perte de messages.',
  'product.rooms.f15':
    'Sélecteur rapide de canaux avec Ctrl+G, tout marquer comme lu et raccourcis clavier avec « ? ».',
  'product.rooms.f16':
    'Applications natives complètes de bureau et mobiles avec notifications système.',
  'product.cast.tagline':
    'Vos vidéos et vos directs, à la demande et en temps réel, sans quitter l’Europe.',
  'product.cast.standard':
    'Lecture HLS dans le navigateur ; ingestion RTMP depuis tout logiciel de diffusion',
  'product.cast.p1': 'Téléversez une vidéo, choisissez les qualités et convertissez en 8 formats.',
  'product.cast.p2':
    'Passez en direct depuis un logiciel de diffusion, le navigateur ou l’app — ou enregistrez et coupez hors ligne.',
  'product.cast.p3':
    'Quatre niveaux de visibilité : public, non répertorié, organisation ou personnes précises.',
  'product.cast.p4':
    'Chapitres, sous-titres, notes horodatées, chat en direct et commentaires modérés.',
  'product.cast.f1':
    'Téléversez des vidéos jusqu’à 8 Gio avec file et progression, choisissez les qualités de transcodage et l’espace estimé tout en conservant l’original.',
  'product.cast.f2':
    'Téléchargez l’original ou convertissez vos vidéos en MP4, WebM, MOV, MKV, GIF, MP3, M4A ou Opus.',
  'product.cast.f3':
    'Lecture adaptative mémorisant qualité, volume et vitesse (0,5× à 2×), image dans l’image, mode cinéma, minuterie de veille et sous-titres personnalisés.',
  'product.cast.f4':
    'Chapitres sur la barre, repères cliquables, avance image par image, boucle sur un passage, enregistrer ou copier une image et partager à partir d’un instant.',
  'product.cast.f5':
    'Diffusion en direct depuis un logiciel de streaming en RTMP, avec clé de flux personnelle renouvelable à tout moment.',
  'product.cast.f6':
    'Diffusez en direct depuis le navigateur ou l’app avec sélecteur caméra/micro et vumètre, ou enregistrez hors direct et coupez avant publication.',
  'product.cast.f7':
    'Partage d’écran sur les navigateurs, ordinateurs et appareils Android pris en charge ; les enregistrements des directs deviennent automatiquement des vidéos à la demande.',
  'product.cast.f8': 'Page d’accueil publique et chaîne indexable par organisation.',
  'product.cast.f9':
    'Liens non répertoriés, vidéos réservées à l’organisation ou accès pour des personnes précises via @identifiant.',
  'product.cast.f10':
    'Chat en direct et commentaires en fil horodatés (recherchables et triables), modérés par la personne qui publie et l’administration de l’organisation.',
  'product.cast.f11':
    'Bibliothèque personnelle : reprendre la lecture, liste « À regarder plus tard », notes privées horodatées, éditeur de chapitres et gestion par lot.',
  'product.cast.f12':
    'Lecteur intégrable personnalisable et oEmbed pour les vidéos publiques et non répertoriées.',
  'product.cast.f13':
    'Stockage décompté de votre quota Sytue Drive ; tout reste dans l’Union européenne.',
  'product.cast.f14':
    '« Envoyer vers Cast » depuis Sytue Drive : une copie de la vidéo rejoint Cast et le fichier reste dans Drive.',
  'product.pages.tagline':
    'Le site web de votre entreprise et sa boutique, conçus dans un éditeur visuel et publiés sans quitter l’Europe.',
  'product.pages.standard':
    'HTML et CSS statiques et accessibles, sans cookies tiers ; export vers Astro',
  'product.pages.p1':
    'Un éditeur visuel avec des cadres qui s’adaptent seuls à l’ordinateur, à la tablette et au mobile.',
  'product.pages.p2':
    'Plus de 140 modèles par secteur, avec de vrais textes et des photos du domaine public.',
  'product.pages.p3':
    'Une boutique avec catalogue, panier et encaissement sur le compte de votre entreprise.',
  'product.pages.p4':
    'Votre propre domaine avec certificat automatique, ou une adresse sur sites.sytue.eu.',
  'product.pages.f1':
    'Éditeur visuel par cadres avec mise en page automatique, composants réutilisables et sections prêtes à l’emploi.',
  'product.pages.f2':
    'Trois points de rupture (ordinateur, tablette et mobile), chacun avec ses propres réglages.',
  'product.pages.f3': 'Analyse des visites sans cookies, dans le tableau de bord du site.',
  'product.pages.f4':
    'Sites multilingues avec des adresses par langue, hreflang et traduction assistée par Sytue AI.',
  'product.pages.f5':
    'Images depuis votre ordinateur, Sytue Drive ou Sytue Photos, avec un texte alternatif demandé à l’insertion.',
  'product.pages.f6':
    'Boutique avec variantes, stock, TVA par produit et paiement via Mollie, Adyen, Redsys ou Stripe.',
  'product.pages.f7':
    'Commandes avec une facture simplifiée émise par Sytue ERP, et rétractation depuis le site lui-même.',
  'product.pages.f8':
    'Formulaires avec consentement, boîte de réception des messages et notifications aux personnes de votre organisation.',
  'product.pages.f9':
    'Versions nommées, aperçu derrière un lien secret et retour à n’importe quelle publication antérieure.',
  'product.pages.f10':
    'Export du code vers Astro, React, Next.js et des applications natives, et du catalogue vers Shopify, WooCommerce et d’autres plateformes.',
  'product.pages.f11':
    'Intégrez des tableaux dynamiques en lecture seule depuis Sytue Dashboards avec des jetons de connexion révocables.',
  'product.bases.tagline':
    'Données externes, tables liées et rapports interactifs, avec droits d’accès et historique complet.',
  'product.bases.standard':
    'Connecteurs SQL, CSV et JSON ouverts ; schéma et relations garantis par la base de données elle-même',
  'product.bases.p1':
    'Rapports interactifs sur toile 16:9 : graphiques, cartes, tables, matrices, segments et filtrage croisé.',
  'product.bases.p2':
    'Alimentez des tables depuis PostgreSQL, MySQL, MariaDB, SQL Server ou des API REST, avec actualisation manuelle ou planifiée.',
  'product.bases.p3':
    'Clients, commandes ou stocks dans des tables liées avec champs calculés, vues, formulaires et scripts utilisateur.',
  'product.bases.p4':
    'Droits par rôle, historique complet des modifications et export ouvert — vos données restent dans l’UE.',
  'product.bases.f1':
    'Tables avec champs typés (texte, nombre, date, case à cocher, choix unique/multiple, pièce jointe, note) et champs calculés par formule.',
  'product.bases.f2':
    'Relations entre tables : liez une commande à son client et la base de données refuse de rompre le lien.',
  'product.bases.f3':
    'Rapports interactifs multipages sur toile 16:9 en glisser-déposer : histogrammes, barres, courbes, aires, secteurs, anneaux, nuages de points, cartes KPI, tables, matrices, segments et texte.',
  'product.bases.f4':
    'Agrégations côté serveur sur toute la table avec filtrage croisé : cliquez sur une barre ou un secteur pour filtrer tout le rapport.',
  'product.bases.f5':
    'Sources de données externes : alimentez des tables en lecture seule depuis PostgreSQL, MySQL, MariaDB, SQL Server ou des API REST, avec aperçu et actualisation manuelle ou planifiée.',
  'product.bases.f6':
    'Vues enregistrées en grille, tableau, galerie et graphique, avec tri multicolonne, filtres de date relatifs, groupes pliables, couleurs de ligne et totaux par colonne.',
  'product.bases.f7':
    'Formulaires publics avec champs obligatoires pour collecter des enregistrements et scripts utilisateur isolés pour automatiser vos tables.',
  'product.bases.f8':
    'Grille modifiable au clavier avec actions par lot sur plusieurs lignes, copier/recopier des plages, annuler/rétablir et commentaires par enregistrement avec réponses.',
  'product.bases.f9':
    'Connexions en lecture seule à jetons révocables pour interroger tables et vues directement depuis Sytue Calcus et Sytue Webs.',
  'product.bases.f10':
    'Droits par base et par table : propriétaire, éditeur, commentateur et lecteur.',
  'product.bases.f11':
    'Modèles de base, duplication de tables, import ou ajout CSV avec correspondance des colonnes et export CSV ou JSON.',
  'product.bases.f12':
    'Journal d’audit de chaque modification : qui, quel enregistrement et quel champ, avant et après.',
  'product.cloud.f12': 'Usage, coûts et facturation européenne dans la même console.',
  'product.cloud.f11': 'Personnes, jetons d’API et audit exportable.',
  'product.cloud.f10': 'Analyse web respectueuse de la vie privée, sans cookies.',
  'product.cloud.f9': 'Tâches planifiées et modèles de projet.',
  'product.cloud.f8': 'Terminal dans le conteneur ; redémarrez ou mettez le service en pause.',
  'product.cloud.f7': 'Journaux en direct, métriques et supervision avec alertes.',
  'product.cloud.f6': 'Variables d’environnement et secrets par environnement.',
  'product.cloud.f5': 'Domaines personnalisés avec TLS automatique ; redirections et en-têtes.',
  'product.cloud.f4': 'Stockage S3 et fonctions gérées.',
  'product.cloud.f3': 'Bases Postgres avec API REST automatique et éditeur SQL.',
  'product.cloud.f2': 'Un aperçu par PR et retour à n’importe quel déploiement en un clic.',
  'product.cloud.f1':
    'Projets depuis votre dépôt (GitHub, GitLab ou votre Git) avec un déploiement à chaque push.',
  'product.console.f1':
    'Un tableau de bord avec l’état de l’organisation et ce qui mérite un coup d’œil aujourd’hui.',
  'product.console.f2':
    'Comptes : création, suspension, réinitialisation du mot de passe et de la MFA, sessions, alias et boîte.',
  'product.console.f3': 'Groupes statiques et dynamiques par règles ; rôles avec permissions.',
  'product.console.f4': 'Accès privilégié (PIM) : activation temporaire avec approbation.',
  'product.console.f5':
    'SSO avec des fournisseurs SAML ou OIDC, avec test de connexion ; provisionnement SCIM.',
  'product.console.f6': 'Règles d’accès conditionnel et inventaire des appareils de confiance.',
  'product.console.f7':
    'Intégrations : clients OIDC, SAML et connexions tierces ; substitution de produits.',
  'product.console.f8': 'Importer du contenu : migration depuis d’autres fournisseurs.',
  'product.console.f9':
    'Éditeur de documents, canaux Rooms, règles Rooms inter-organisations et politiques de demandes de signature externes.',
  'product.console.f10':
    'Gouvernance : conservations légales, étiquettes de confidentialité, registres RGPD et DSR, modération de contenu et politique de mots de passe.',
  'product.console.f11': 'Gestion des accès par module de Sytue ERP dans toute votre organisation.',
  'product.console.f12':
    'Journal d’audit avec export CSV et transfert vers votre SIEM ; journaux de service.',
  'product.console.f13':
    'Votre domaine et votre marque : logo de l’organisation, couleur d’accent et domaine de messagerie.',
  'product.console.f14':
    'Revue d’accès effectif, processus de départ et outils de gestion de comptes par lot.',
  'product.id.f1':
    'Authentification unique (OpenID Connect et OAuth 2.0 avec PKCE) pour la suite et vos applications.',
  'product.id.f2':
    'La connexion déverrouille le coffre post-quantique chiffré dans Drive, Mail, Photos, Notepads et Rooms — votre clé ne quitte jamais votre appareil en clair.',
  'product.id.f3': 'Clés d’accès (WebAuthn) et MFA par TOTP avec codes de récupération.',
  'product.id.f4':
    'Connexion par e-mail, @identifiant global ou mobile vérifié, et changement d’adresse personnelle en conservant l’ancienne réservée comme alias.',
  'product.id.f5': 'Mots de passe d’application pour IMAP et les clients qui ne parlent pas OIDC.',
  'product.id.f6': 'Sessions et appareils : révoquez-en une ou toutes les autres.',
  'product.id.f7':
    'Fédération SAML avec votre IdP, et Sytue comme IdP SAML pour d’autres applications.',
  'product.id.f8': 'Provisionnement SCIM depuis votre annuaire.',
  'product.id.f9': 'Invitations, vérification par e-mail et SMS, et récupération de mot de passe.',
  'product.id.f10': 'Profil pour iPhone et Mac (.mobileconfig) en un geste.',
  'product.id.f11': 'Politiques de mot de passe et règles d’accès définies par l’organisation.',
  'product.id.f12':
    'Export autonome de données RGPD, suppression de compte avec 30 jours pour annuler, enregistrement dynamique de clients (DCR) et découverte standard.',
  'product.erp.f1':
    'Vingt-quatre modules et trente-six modèles dans un seul service et une seule base de données.',
  'product.erp.f2':
    'Le catalogue de modèles est une donnée : chaque module déclare ses champs, ses états et ses colonnes.',
  'product.erp.f3':
    'Un nouveau module tient dans un fichier JSON — sans DDL, sans migration et sans verrou de table.',
  'product.erp.f4':
    'Une seule API pour les trente-six modèles et une interface unique avec vues enregistrées, tableaux Kanban, vue calendrier et colonnes personnalisées.',
  'product.erp.f5':
    'Comptabilité en partie double avec des montants en centimes entiers ; pas un seul flottant.',
  'product.erp.f6':
    'L’équilibre est vérifié par la base au moment de valider la transaction, pas par le code applicatif.',
  'product.erp.f7':
    'Les écritures clôturées sont immuables : impossibles à modifier, supprimer ou compléter, avec clôture de période comptable.',
  'product.erp.f8':
    'Un document, une écriture : une nouvelle tentative ou deux onglets ne peuvent pas dupliquer un produit.',
  'product.erp.f9':
    'Facturation espagnole et européenne : chaînage infalsifiable VERI*FACTU, factures électroniques Facturae et UBL, avoirs, génération PDF et envoi par e-mail.',
  'product.erp.f10':
    'Créances, dettes et états : balance âgée, relances groupées, prévision de trésorerie, import bancaire Norma 43, grand livre, balance générale, compte de résultat et bilan.',
  'product.erp.f11':
    'Point de vente intégré (PDV) : catalogue, panier, lecteur de codes-barres, encaissement espèces et carte, ventes en attente et clôture de caisse avec comptage.',
  'product.erp.f12':
    'Droits par module et par action, circuits d’approbation, connecteurs externes (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards et Sytue AI en option avec confirmation.',
  'product.erp.f13':
    'Les libellés partagés sont livrés dans les 26 langues, et un champ non traduit empêche le service de démarrer.',
  'product.erp.f14':
    'Listes indexées : la première page de vingt mille lignes est servie en moins d’une milliseconde.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Téléchargements — Sytue One pour ordinateur et mobile',
  'meta.downloads.description':
    'Applications natives Sytue One pour macOS, Windows, Linux, iOS et Android. Toute la suite sur votre machine, avec les intégrations propres à chaque système.',
  'downloads.overline': 'Applications',
  'downloads.h1': 'Sytue One sur votre machine',
  'downloads.intro':
    'De vraies applications de bureau et mobiles : elles s’installent, fonctionnent à 100 % hors ligne sans compte (la connexion à Sytue est optionnelle, avec envoi guidé des données locales), notifient via votre système et ouvrent les fichiers directement depuis votre appareil.',
  'downloads.desktop.title': 'Ordinateur',
  'downloads.desktop.body':
    'Applications natives dessinées directement par votre carte graphique — sans navigateur intégré, démarrage rapide, mises à jour automatiques signées, widgets système interactifs et usage complet hors ligne.',
  'downloads.apps.title': "Seulement ce qu'il vous faut",
  'downloads.apps.body':
    'Sytue One apporte toute la journée de travail. Si vous ne voulez que le disque, Sytue Drive s’installe séparément.',
  'downloads.includes': 'Comprend :',
  'downloads.mobile.title': 'Mobile',
  'downloads.mobile.body':
    'Applications natives iOS et Android avec mode hors ligne, widgets interactifs d’écran d’accueil, notifications système, prise en charge d’Apple Pencil et S Pen et mises en page adaptatives pour tablettes et pliables.',
  'downloads.selfhost.title': 'Votre organisation est sur son propre domaine ?',
  'downloads.selfhost.body':
    'Les applications natives se connectent à sytue.eu. Si votre organisation a sa propre installation, connectez-vous avec le navigateur sur son domaine : la suite fonctionne de la même façon sur le web.',
  'downloads.yourSystem': 'Votre système',
  'downloads.signInToGet': 'Connectez-vous pour télécharger',
  'downloads.direct': 'Télécharger {format}',
  'downloads.checksums': 'Vérifier les sommes SHA-256',
  'downloads.store': 'Voir sur {format}',
  'downloads.soon': 'Bientôt sur {format}',
  'downloads.browser.text':
    'Vous préférez le navigateur ? Toute la suite fonctionne à l’identique sur le web, sans rien installer :',
  'downloads.browser.link': 'ouvrir Sytue One',
  'platform.macos.req': 'macOS 11 ou ultérieur · Apple Silicon et Intel',
  'platform.windows.req': 'Windows 10 ou ultérieur · 64 bits',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 bits (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 bits',
  'platform.ios.req': 'iOS 14 ou ultérieur',
  'platform.android.req': 'Android 6.0 ou ultérieur',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Chaque application de la suite est notre propre service, bâti sur des protocoles ouverts et publiés.',
  'footer.products': 'Produits',
  'footer.resources': 'Ressources',
  'footer.legal': 'Mentions légales',
  'footer.suite': 'La suite',
  'footer.downloads': 'Télécharger les applications',
  'footer.sales': 'Parler à un commercial',
  'footer.privacy': 'Confidentialité et RGPD',
  'footer.accessibility': 'Accessibilité',
  'footer.openSource': 'Open source',
  'footer.legalNotice': 'Mentions légales',
  'footer.terms': 'Conditions',
  'footer.copyright':
    '© {year} Sytue · Données hébergées dans l’UE (Scaleway fr-par / nl-ams · on-premise Madrid).',
  'footer.privacyNotice':
    'Nous ne vendons pas vos données et ne les cédons pas à des tiers. Nous ne les utilisons ni pour vous profiler, ni pour la publicité, ni pour entraîner ou améliorer nos services ou ceux d’autrui. Elles sont chiffrées en transit et au repos, et ne quittent notre infrastructure européenne que pour le strict nécessaire de la facturation, pour vous notifier lorsque l’application est fermée (le service de push ne voit que votre appareil et l’heure, jamais le contenu) et dans les intégrations que vous activez, où le tiers vous demandera votre accord sur les données utilisées.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Page introuvable — Sytue One',
  'notFound.overline': 'Erreur 404',
  'notFound.title': 'Nous n’avons pas trouvé cette page',
  'notFound.body': 'Le lien a peut-être changé. Revenez à l’accueil ou explorez la suite.',
  'notFound.home': 'Revenir à l’accueil',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Mentions légales — Sytue One',
  'meta.legal.description':
    'Coordonnées de l’éditeur de www.sytue.eu et du service Sytue One : Sytue Projects, S.L.',
  'aviso.title': 'Mentions légales',
  'aviso.intro':
    'Conformément à l’article 10 de la loi espagnole 34/2002 du 11 juillet sur les services de la société de l’information et le commerce électronique (LSSI), voici les coordonnées de l’éditeur de ce site et du service Sytue One.',
  'aviso.review.body':
    'Les données d’immatriculation de cet avis ont été vérifiées au registre du commerce. Le reste du texte est en cours de relecture juridique ; sa rédaction peut changer sans que change ce qu’il décrit.',
  'aviso.owner.title': 'Éditeur',
  'aviso.owner.name': 'Dénomination sociale',
  'aviso.owner.form': 'Forme juridique',
  'aviso.owner.formValue': 'Société à responsabilité limitée unipersonnelle de droit espagnol',
  'aviso.owner.nif': 'Numéro fiscal (NIF)',
  'aviso.owner.address': 'Siège social',
  'aviso.owner.registry': 'Immatriculation',
  'aviso.owner.registryValue':
    'Registre du commerce de Madrid (Registro Mercantil de Madrid), section 8, feuillet M-887153, inscription 1',
  'aviso.owner.email': 'Courriel',
  'aviso.owner.web': 'Site web',
  'aviso.scope.title': 'Objet',
  'aviso.scope.body':
    'Ce site présente la suite Sytue One et donne accès à ses applications. L’usage du service est régi par les Conditions d’utilisation, et le traitement des données personnelles par la Politique de confidentialité, toutes deux accessibles en pied de page.',
  'aviso.ip.title': 'Propriété intellectuelle et industrielle',
  'aviso.ip.body':
    'Les contenus de ce site (textes, design, code, marques et logos Sytue et Sytue One) appartiennent à Sytue Projects, S.L. ou sont utilisés sous licence. Les noms de produits tiers cités comme références de compatibilité sont des marques de leurs titulaires.',
  'aviso.liability.title': 'Responsabilité',
  'aviso.liability.body':
    'Sytue Projects, S.L. s’efforce de maintenir ce site disponible et à jour, sans garantir l’absence d’interruptions ou d’erreurs. Elle ne répond pas du contenu des sites tiers vers lesquels elle renvoie.',
  'aviso.law.title': 'Droit applicable',
  'aviso.law.body':
    'Cet avis est régi par le droit espagnol. Si vous êtes consommateur, vous conservez les droits et la juridiction que vous reconnaît la législation de votre pays de résidence dans l’Union européenne.',
  'aviso.updated': 'Dernière mise à jour : septembre 2026.',
  'meta.accessibility.title': 'Déclaration d’accessibilité — Sytue One',
  'meta.accessibility.description':
    'Le niveau d’accessibilité de la suite Sytue One et de ce site, ce que nous mesurons, ce qui manque encore et comment nous le signaler.',
  'a11y.title': 'Déclaration d’accessibilité',
  'a11y.intro':
    'Sytue veut que toute personne puisse utiliser Sytue One et ce site, quelle que soit la technologie d’assistance dont elle a besoin. Cette déclaration couvre www.sytue.eu et les applications web de la suite.',
  'a11y.standard.title': 'Norme de référence',
  'a11y.standard.body':
    'Nous concevons et développons selon les WCAG 2.1 niveau AA, le niveau visé par la norme européenne EN 301 549 et par l’Acte législatif européen sur l’accessibilité (directive (UE) 2019/882).',
  'a11y.status.title': 'État de conformité',
  'a11y.status.body':
    'Partiellement conforme : l’essentiel de la suite respecte la norme, et les parties listées plus bas ne la respectent pas encore entièrement. Aucun audit indépendant n’a encore été commandé.',
  'a11y.measures.title': 'Ce que nous faisons pour y arriver',
  'a11y.measures.design':
    'Un seul système de design pour toute la suite : couleurs de texte au contraste vérifié, anneau de focus visible sur chaque contrôle et utilisation au clavier des menus, dialogues et listes.',
  'a11y.measures.ci':
    'Des audits d’accessibilité automatisés (Lighthouse) dans la chaîne d’intégration à chaque modification du site public.',
  'a11y.measures.system':
    'L’interface suit les réglages de votre système : thème sombre ou clair, réduction des animations et taille du texte, sans taille fixe en pixels sur les champs de formulaire.',
  'a11y.measures.text':
    'Chaque image, icône et état vide a une alternative textuelle, et chaque page déclare sa langue pour que les lecteurs d’écran la prononcent correctement.',
  'a11y.limits.title': 'Limites connues',
  'a11y.limits.body':
    'La grille du tableur, le canevas des présentations et l’annotation de PDF sont des éditeurs complexes qui demandent encore du travail pour être pleinement utilisables au clavier et au lecteur d’écran. Les documents et fichiers déposés par les personnes sont affichés tels quels, sans correction de notre part.',
  'a11y.feedback.title': 'Dites-nous ce qui ne fonctionne pas',
  'a11y.feedback.body':
    'Si quelque chose dans la suite ou sur ce site vous est difficile ou impossible à utiliser, écrivez-nous : nous l’examinons et nous vous répondons.',
  'a11y.enforcement.title': 'Si la réponse ne vous satisfait pas',
  'a11y.enforcement.body':
    'Si vous avez signalé un obstacle et que notre réponse ne vous satisfait pas, vous pouvez saisir l’autorité chargée de l’accessibilité dans votre pays au titre de l’Acte législatif européen sur l’accessibilité.',
  'a11y.updated':
    'Cette déclaration a été rédigée en septembre 2026 et est revue lorsque la suite change de manière substantielle.',
  'meta.openSource.title': 'Open source — Sytue One',
  'meta.openSource.description':
    "Sytue construit presque tout depuis zéro, mais ne réinvente pas ce qui fonctionne déjà bien. Les projets open source sur lesquels s'appuie la suite.",
  'oss.title': 'Open source',
  'oss.intro':
    "Sytue construit presque tout depuis zéro : la messagerie, les éditeurs, le calendrier. Mais elle ne réinvente pas ce qui fonctionne déjà bien. Voici les projets open source sur lesquels s'appuient certaines pièces de la suite.",
  'oss.livekit.body':
    "L'audio et la vidéo en temps réel des appels de Sytue Rooms reposent sur LiveKit.",
  'oss.postgres.body':
    'Chaque service de la suite stocke ses données dans PostgreSQL, une base par organisation.',
  'meta.privacy.title': 'Confidentialité et RGPD — Sytue One',
  'meta.privacy.description':
    'Comment Sytue One traite les données personnelles : responsable du traitement, données, bases légales, conservation, sous-traitants, sécurité, transferts internationaux et vos droits RGPD.',
  'legal.overline': 'Mentions légales',
  'legal.updated': 'Dernière mise à jour : juillet 2026.',
  'legal.review.title': 'En cours de revue juridique.',
  'privacy.title': 'Confidentialité et RGPD',
  'privacy.review.body':
    'Cette politique décrit avec exactitude la manière dont nous traitons les données aujourd’hui. Les durées de conservation précises seront complétées dans la version finale, revue par notre équipe juridique.',
  'privacy.controller.title': 'Responsable du traitement',
  'privacy.controller.body':
    'Sytue Projects, S.L. (numéro fiscal espagnol B88729900 ; Calle Atenas, 10, 28822 Coslada, Madrid, Espagne ; immatriculée au registre du commerce de Madrid, section 8, feuillet M-887153), en tant que fournisseur de la suite Sytue One, est le responsable du traitement des données des comptes et des organisations du service. Contact en matière de protection des données :',
  'privacy.data.title': 'Quelles données nous traitons',
  'privacy.data.account.label': 'Données de compte :',
  'privacy.data.account.body':
    'nom, adresse e-mail et organisation, gérés par Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Contenu de votre organisation :',
  'privacy.data.content.body':
    'messages, fichiers, documents, agenda et discussions que votre organisation héberge dans la suite. Ce contenu appartient à votre organisation.',
  'privacy.data.technical.label': 'Données techniques d’exploitation :',
  'privacy.data.technical.body':
    'journaux d’accès et données de connexion nécessaires à la sécurité, à la prévention des abus et au fonctionnement du service.',
  'privacy.data.note':
    'Nous ne vendons pas les données et ne les utilisons pas à des fins publicitaires. L’infrastructure et le stockage gérés par Sytue se trouvent dans l’Union européenne (Scaleway, régions fr-par et nl-ams, et une zone sur site à Madrid), avec chiffrement en transit (TLS 1.3) et au repos. Les connexions aux services externes transmettent les données que vous autorisez à leur fournisseur, selon sa localisation et ses conditions.',
  'privacy.basis.title': 'Base légale',
  'privacy.basis.body':
    'Les traitements reposent sur les bases de l’article 6 du RGPD : l’exécution du contrat de service conclu avec votre organisation, l’intérêt légitime à la sécurité et à la prévention des abus, le respect d’obligations légales et, lorsqu’il est expressément recueilli, votre consentement. Le détail base par base, traitement par traitement, fera partie du texte définitif.',
  'privacy.retention.title': 'Conservation',
  'privacy.retention.body':
    'Nous conservons les données de compte et le contenu tant que votre organisation maintient le service actif. À la clôture d’un compte ou d’une organisation, les données sont supprimées ou anonymisées dans un délai raisonnable, sauf ce que nous devons conserver en vertu d’une obligation légale (la facturation, par exemple). Les journaux techniques d’exploitation sont purgés périodiquement. Les durées précises par catégorie figureront dans la version finale. Les signalements de contenu sont conservés tant qu’ils sont ouverts et supprimés douze mois après leur traitement.',
  'privacy.processors.title': 'Sous-traitants et sous-traitants ultérieurs',
  'privacy.processors.body':
    'Notre fournisseur d’infrastructure est Scaleway (régions fr-par et nl-ams), qui agit en qualité de sous-traitant et opère exclusivement dans l’Union européenne ; nous exploitons en outre une zone on-premise à Madrid (Espagne), dans nos propres locaux. Pour l’encaissement des abonnements, nous recourons à Mollie B.V. (Pays-Bas), qui ne traite que les données nécessaires au paiement. Pour envoyer le SMS contenant le code qui vérifie le numéro de mobile lors de la création d’un compte, nous recourons à Sweego (Mindbaz SAS, France), qui ne reçoit que ce numéro et le code. Nous ne recourons à aucun sous-traitant ultérieur hors de l’EEE. La liste des sous-traitants sera publiée et tenue à jour, avec information préalable de tout ajout.',
  'privacy.security.title': 'Sécurité',
  'privacy.security.body':
    'Nous appliquons des mesures techniques et organisationnelles conformes au RGPD : chiffrement en transit (TLS 1.3) et au repos, isolation entre organisations (multi-tenant avec sécurité au niveau des lignes), authentification renforcée (MFA/WebAuthn), journalisation des accès et principe du moindre privilège. Aucun système n’est infaillible : en cas de violation vous concernant, nous vous en informerons dans les délais fixés par le Règlement.',
  'privacy.cookies.title': 'Cookies',
  'privacy.cookies.body':
    'Nous n’utilisons que des cookies techniques nécessaires à l’authentification unique et à la sécurité de la session. Aucun cookie publicitaire ni de suivi tiers : il n’y a donc pas de bandeau de consentement au traçage.',
  'privacy.transfers.title': 'Transferts internationaux',
  'privacy.transfers.body':
    'Le traitement et l’hébergement gérés par Sytue ont lieu dans des régions de l’Union européenne. Les connexions externes activées par l’utilisateur transmettent les données autorisées à leur fournisseur ; leur localisation dépend de ce fournisseur et de sa configuration. Les notifications envoyées lorsque l’application ou le navigateur sont fermés peuvent aussi utiliser des services externes. Le service de push de votre appareil (Google, Mozilla ou Apple, selon votre navigateur ou votre téléphone) voit un identifiant anonyme de l’appareil et l’heure de chaque notification — jamais le contenu, qui circule chiffré de bout en bout et qui, sur iOS, part carrément vide. Vous pouvez désactiver les notifications : alors même cela ne sort plus.',
  'privacy.rights.title': 'Vos droits',
  'privacy.rights.body1':
    'Le RGPD vous reconnaît des droits d’accès, de rectification, d’effacement, d’opposition, de limitation du traitement et à la portabilité. Vous pouvez les exercer en écrivant à',
  'privacy.rights.body2':
    ' ; nous répondons dans les délais fixés par le Règlement. Vous avez également le droit d’introduire une réclamation auprès de',
  'privacy.rights.authority': 'votre autorité de contrôle',
  'privacy.dpo.title': 'Délégué à la protection des données (DPO)',
  'privacy.dpo.body':
    'Pour toute question relative à la protection des données ou pour contacter notre délégué à la protection des données :',
  'privacy.minors.title': 'Mineurs',
  'privacy.minors.body':
    'Sytue One est un service destiné aux organisations et aux personnes qui y travaillent ; il ne s’adresse pas aux mineurs et nous ne collectons pas sciemment de données les concernant.',
  'privacy.changes.title': 'Modifications de cette politique',
  'privacy.changes.body':
    'Si nous mettons à jour cette politique, nous modifierons la date de « dernière mise à jour » et, lorsque les changements sont importants, nous vous en informerons par les canaux du service avant leur entrée en vigueur.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Conditions de service — Sytue One',
  'meta.terms.description':
    'Conditions de service de Sytue One : prestataire, objet, comptes et organisations, usage acceptable, disponibilité, vos données, propriété intellectuelle et droit applicable.',
  'terms.title': 'Conditions de service',
  'terms.review.body':
    'Ces conditions décrivent avec exactitude le service et son usage. Les clauses contractuelles précises (niveau de service, responsabilité et juridiction) seront complétées dans la version finale, revue par notre équipe juridique.',
  'terms.provider.title': 'Qui fournit le service',
  'terms.provider.body':
    'Sytue One est fourni par Sytue Projects, S.L. (numéro fiscal espagnol B88729900 ; Calle Atenas, 10, 28822 Coslada, Madrid, Espagne ; immatriculée au registre du commerce de Madrid, section 8, feuillet M-887153) depuis une infrastructure située exclusivement dans l’Union européenne (Scaleway, régions fr-par et nl-ams, et une zone on-premise à Madrid), et relève du droit de l’UE.',
  'terms.scope.title': 'Objet du service',
  'terms.scope.body':
    'Sytue One est une suite bureautique pour les organisations : identité (Sytue ID), messagerie, fichiers, documents, agenda, contacts et messagerie instantanée avec visioconférence. Le service se souscrit par organisation.',
  'terms.accounts.title': 'Comptes et organisations',
  'terms.accounts.body':
    'Chaque organisation administre ses comptes, ses groupes et ses droits via Sytue ID (SSO + MFA). L’administration de l’organisation est responsable des créations et suppressions de comptes ainsi que de l’usage qui est fait du service avec ces comptes.',
  'terms.use.title': 'Usage acceptable',
  'terms.use.body':
    'Vous vous engagez à utiliser le service conformément à la loi et à ne pas l’employer à des fins illicites, pour l’envoi de spam, la diffusion de logiciels malveillants, l’atteinte aux droits de tiers ou tout usage compromettant la sécurité ou la disponibilité du service pour d’autres organisations.',
  'terms.availability.title': 'Disponibilité et assistance',
  'terms.availability.body1':
    'Nous travaillons à offrir une haute disponibilité et réalisons maintenances et améliorations en continu. Les engagements de niveau de service (SLA), lorsqu’ils s’appliquent à votre offre, sont fixés dans le contrat de service. L’assistance est assurée via',
  'terms.data.title': 'Vos données',
  'terms.data.body1':
    'Le contenu que votre organisation héberge dans la suite lui appartient. Il repose sur des standards ouverts (OIDC, JMAP, CalDAV, CardDAV, WebDAV), de sorte que vos données restent toujours portables et que vous pouvez les emporter. Le traitement des données personnelles est décrit sur la page',
  'terms.ip.title': 'Propriété intellectuelle',
  'terms.ip.body':
    'Le logiciel Sytue One est une œuvre originale de Sytue, protégée par les droits de propriété intellectuelle correspondants. Vous conservez la titularité du contenu que votre organisation héberge dans la suite ; nous ne le traitons que pour vous fournir le service.',
  'terms.liability.title': 'Responsabilité',
  'terms.liability.body':
    'Nous mettons tout en œuvre pour un service fiable et sûr. Les garanties et limitations de responsabilité applicables sont fixées dans le contrat de service ; rien dans ces conditions n’exclut les responsabilités que la loi ne permet pas d’exclure.',
  'terms.contact.title': 'Souscription et contact',
  'terms.contact.body1':
    'Pour les conditions de souscription, les tarifs par organisation ou toute question sur le service, écrivez-nous à',
  'terms.changes.title': 'Modifications',
  'terms.changes.body':
    'Nous pouvons mettre à jour ces conditions pour refléter des évolutions du service ou de la réglementation. Lorsque les changements sont importants, nous vous en informerons par les canaux du service avant leur entrée en vigueur, en actualisant la date de « dernière mise à jour ».',
  'terms.law.title': 'Droit applicable',
  'terms.law.body':
    'Le service est régi par le droit de l’Union européenne et par la réglementation du pays du prestataire. La juridiction compétente pour le règlement des litiges sera précisée dans le texte définitif. Indépendamment de cela, vous conservez votre droit d’introduire une réclamation auprès de votre autorité de contrôle en matière de protection des données.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One : la suite bureautique souveraine européenne. Identité, messagerie, fichiers, documents, agenda, discussions, visioconférence et une PaaS, 100 % dans l’UE.',
  'seo.org.slogan': 'Votre productivité, souveraine et européenne.',
  'seo.website.alternateName': 'Sytue One — Suite bureautique européenne',
  'seo.office.appName': 'Sytue One — Suite bureautique européenne',
  'seo.software.description':
    'Suite bureautique souveraine européenne : messagerie (JMAP), fichiers (WebDAV), documents collaboratifs, agenda (CalDAV), contacts (CardDAV), discussions, visioconférence et PaaS. SSO avec Sytue ID.',
  'seo.software.keywords':
    'suite bureautique européenne, office européen, bureautique souveraine UE, traitement de texte, tableur, présentations, éditeur PDF, RGPD, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Authentification unique (SSO) + MFA/WebAuthn',
  'seo.software.f2':
    'Messagerie, fichiers, documents, agenda, contacts, discussions et visioconférence',
  'seo.software.f3': 'Plateforme de déploiement et de données gérées',
  'seo.software.f4': 'Données 100 % dans l’UE (Scaleway)',
  'seo.offer.description': 'Essai gratuit, sans carte bancaire.',
  'seo.downloads.description':
    'Applications natives de la suite Sytue One pour ordinateur (macOS, Windows, Linux) et mobile (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Gratuit',
  'home.pricing.personal.freeStorage': '5 Go, pour une personne',
  'home.pricing.personal.freeBody':
    'Courrier, fichiers, photos, documents, agenda, contacts, notes et salles. Sans carte et sans limite de temps.',
  'home.pricing.personal.note':
    'Votre organisation, c’est votre e-mail : pas d’administration d’organisation, d’ERP ni de Dashboards, mais tout le reste, y compris Sytue Admin pour vos intégrations et migrations.',
  'home.pricing.personal.cta': 'Créer un compte gratuit',
  'grid.orgOnly': 'Réservé aux organisations',
  'grid.enDesarrollo': 'En développement',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 Go par utilisateur',
  'home.pricing.paidBody':
    'Pour les organisations, et aussi pour une personne seule. Toute la suite, avec Sytue ERP, Sytue Dashboards et Sytue Admin pour gérer votre organisation.',
  'home.pricing.thirdParty':
    'Tous les forfaits permettent de connecter votre propre stockage : Google Drive, Microsoft OneDrive, un bucket S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), un serveur WebDAV comme Nextcloud ou Internxt, ou votre NAS dans vos locaux —sans ouvrir de ports, via un tunnel Sytue—. Les sauvegardes et la récupération des données stockées dans un stockage connecté relèvent de la responsabilité du client (vous), et Sytue® est dégagée de toute responsabilité en cas de perte de données dans les stockages connectés à Sytue®.',
  'home.pricing.soon': 'Bientôt',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 To par utilisateur',
  'home.pricing.enterprise.support': 'Avec Support Premium.',
  'home.pricing.education': 'Établissements d’enseignement : 50 % de réduction sur Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Bureautique européenne',
  'home.office.title': 'La suite bureautique européenne, écrite de zéro',
  'home.office.body':
    'Docus, Calcus, Diapos et CertiPDF reposent sur le moteur bureautique propre à Sytue — sans moteur tiers — avec prise en charge native de DOCX, XLSX, PPTX, ODF et PDF, dans le navigateur et en applications natives de bureau.',
  'home.office.cta': 'Découvrir la suite bureautique européenne de Sytue',
  'productPage.officeSuite.title': 'Fait partie de la suite bureautique européenne de Sytue',
  'productPage.officeSuite.body':
    'Documents, feuilles de calcul, présentations et PDF partagent le même moteur bureautique européen, le stockage Drive et l’édition conjointe en temps réel.',
  'productPage.officeSuite.link': 'Voir toute la suite bureautique européenne',
  'meta.office.title': 'Suite bureautique européenne — Sytue One (100 % UE)',
  'meta.office.description':
    'Sytue One est la suite bureautique européenne souveraine : documents, tableur, présentations, PDF, messagerie et Drive 100 % en UE. Compatible Word, Excel, PowerPoint et ODF.',
  'office.overline': 'Bureautique européenne',
  'office.h1': 'La suite bureautique européenne conçue de zéro dans l’UE',
  'office.intro':
    'Documents, feuilles de calcul, présentations et PDF dans une seule suite bureautique européenne souveraine, intégrée à la messagerie, au cloud, à l’agenda et à la visioconférence. Ouvrez et enregistrez vos fichiers Word, Excel, PowerPoint et OpenDocument dans le navigateur ou avec les applications natives de bureau et mobile.',
  'office.note':
    'Offre personnelle gratuite (5 Go, sans carte). Moteur propre. Infrastructure 100 % UE.',
  'office.apps.title': 'Quatre éditeurs bureautiques et toute la suite réunie',
  'office.apps.subtitle':
    'Chaque éditeur est écrit de zéro par Sytue et enregistre automatiquement dans votre Drive européen, avec historique des versions et édition en temps réel.',
  'office.apps.docs.summary':
    'Traitement de texte avec styles, tableaux, références, publipostage, suivi des modifications et export DOCX, ODT et PDF.',
  'office.apps.sheets.summary':
    'Tableur avec formules, tableaux croisés dynamiques, graphiques, Solveur, macros et compatibilité XLSX, ODS et PDF.',
  'office.apps.slides.summary':
    'Présentations avec thèmes d’organisation, SmartArt, vue présentateur et export PPTX, ODP et PDF.',
  'office.apps.pdf.summary':
    'Lecteur et éditeur PDF natif : annotations, formulaires, signatures, biffure définitive et gestion des pages.',
  'office.connected.title': 'Le reste du bureau, intégré d’origine',
  'office.compat.title': 'Formats ouverts et compatibilité bureautique réelle',
  'office.compat.subtitle':
    'Travaillez sereinement avec les formats Microsoft Office et OpenDocument sans renoncer à la souveraineté européenne ni aux standards ouverts.',
  'office.compat.colApp': 'Application',
  'office.compat.colRole': 'Fonction bureautique',
  'office.compat.colFormats': 'Formats et standards compatibles',
  'office.compat.docsRole': 'Documents texte',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Feuilles de calcul',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Présentations',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'Documents PDF',
  'office.compat.pdfFormats': 'PDF (ISO 32000), formulaires, annotations, signatures, biffure',
  'office.compat.suiteRole': 'Messagerie, fichiers, agenda et contacts',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migration depuis Microsoft 365 et Google Workspace',
  'office.pillars.title': 'Pourquoi choisir Sytue comme suite bureautique européenne',
  'office.pillars.engine.title': 'Moteur bureautique européen propre',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos et CertiPDF sont des logiciels originaux écrits de zéro dans l’UE par Sytue Projects, S.L., jamais un habillage ni un fork d’un moteur tiers.',
  'office.pillars.eu.title': 'Hébergé à 100 % dans l’Union européenne',
  'office.pillars.eu.body':
    'Toutes les données restent dans les régions européennes de Scaleway (Paris et Amsterdam) et notre zone sur site à Madrid, en conformité avec le RGPD, sans sous-traitant hors EEE ni profilage publicitaire.',
  'office.pillars.native.title': 'Web et véritables applications natives',
  'office.pillars.native.body':
    'Travaillez depuis n’importe quel navigateur ou installez les applications natives de bureau pour Windows, macOS, Ubuntu et Linux et mobiles pour iOS et Android : démarrage rapide sans navigateur embarqué.',
  'office.pillars.migration.title': 'Migration assistée et stockage au choix',
  'office.pillars.migration.body':
    'Importez vos e-mails, fichiers, agendas et contacts depuis Microsoft 365 ou Google Workspace, ou connectez Google Drive, Microsoft OneDrive, Nextcloud, un compartiment S3 ou un NAS local.',
  'office.faq.title': 'Questions fréquentes sur la suite bureautique européenne Sytue',
  'office.faq.q1': 'Que comprend la suite bureautique européenne Sytue One ?',
  'office.faq.a1':
    'Sytue One réunit quatre éditeurs bureautiques écrits de zéro — Sytue Docus (documents), Sytue Calcus (tableur), Sytue Diapos (présentations) et Sytue CertiPDF (PDF) — ainsi que Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms (messagerie et visioconférence) et Sytue ID avec une seule connexion.',
  'office.faq.q2':
    'Est-elle compatible avec Microsoft Office (Word, Excel, PowerPoint) et OpenDocument ?',
  'office.faq.a2':
    'Oui. Docus, Calcus et Diapos ouvrent, modifient et exportent aussi bien les formats Microsoft Office (DOCX, XLSX, PPTX) que les formats OpenDocument (ODT, ODS, ODP) et PDF. CertiPDF traite nativement la norme PDF ISO 32000.',
  'office.faq.q3': 'Cette suite bureautique européenne est-elle gratuite ou quel est son tarif ?',
  'office.faq.a3':
    'Une offre gratuite permanente est disponible pour une personne avec 5 Go de stockage, sans carte bancaire et sans limite de durée. Pour les organisations, Pro coûte 5 € par compte et par mois (200 Go, -50 % pour l’enseignement) et Enterprise 25 € par compte et par mois (1 To), hors TVA.',
  'office.faq.q4':
    'En quoi le moteur bureautique de Sytue diffère-t-il des autres suites européennes ?',
  'office.faq.a4':
    'Sytue ne réempaquette ni ne bifurque aucun moteur bureautique tiers. Chaque éditeur — Docus, Calcus, Diapos et CertiPDF — et chaque service de la suite est une œuvre européenne originale fondée sur des protocoles et formats ouverts.',
  'office.faq.q5': 'Où les documents sont-ils stockés et comment le RGPD est-il respecté ?',
  'office.faq.a5':
    'Toute l’infrastructure et le stockage gérés résident exclusivement dans l’Union européenne : régions Scaleway à Paris (fr-par) et Amsterdam (nl-ams), plus une zone sur site à Madrid (Espagne). Les données sont chiffrées en transit (TLS 1.3) et au repos, jamais vendues, jamais utilisées pour la publicité ni pour entraîner des modèles d’IA.',
  'office.faq.q6':
    'Fonctionne-t-elle dans le navigateur et en application de bureau sur Windows, macOS et Linux ?',
  'office.faq.a6':
    'Oui. Toute la suite bureautique fonctionne dans tout navigateur moderne avec édition simultanée en temps réel, et propose des installateurs natifs pour Windows, macOS, Ubuntu/Debian et Linux, ainsi que des applications iOS et Android.',
  'office.faq.q7': 'Comment migrer une organisation depuis Microsoft 365 ou Google Workspace ?',
  'office.faq.a7':
    'Sytue Admin intègre des outils de migration pour transférer messagerie, fichiers, agendas et contacts depuis Microsoft 365 ou Google Workspace, et chaque offre permet aussi de connecter Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 ou un NAS local.',
};
