/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Catálogo del sitio público en INGLÉS: la fuente de verdad (docs/CONVENTIONS.md
 * §13.1). Los otros cuatro idiomas derivan su TIPO de este objeto, así que una
 * clave nueva aquí rompe la compilación de es/fr/de/it en vez de aparecer sin
 * traducir en producción.
 *
 * Reglas del escaparate:
 *   - Los NOMBRES de producto (Sytue, One, Mail, Drive, Docs, Calendar, Contacts,
 *     Rooms, Cloud, ID) son marca: NO se traducen en ningún idioma.
 *   - Los reclamos sí: se adaptan, no se calcan. Un titular que en alemán no cabe
 *     no es una traducción válida.
 *   - Ortografía en-GB (somos una suite europea): «organisation», no «organization».
 */

export const en = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Skip to content',
  'nav.office': 'Office',
  'nav.breadcrumb': 'Breadcrumb',
  'nav.products': 'Products',
  'nav.sovereignty': 'Sovereignty',
  'nav.standards': 'Open standards',
  'nav.pricing': 'Pricing',
  'footer.office': 'European office suite',
  'footer.pricing': 'Pricing',
  'home.pricing.title': 'Three plans, the whole suite',
  'home.pricing.body':
    'The same products on all three: what changes is the storage per user. No cut-down editions.',
  'home.pricing.tax': 'excluding VAT',
  'home.pricing.per': '/User/Month',
  'home.pricing.cta': 'Talk to sales',
  'home.pricing.commitment.title': 'A commitment for life',
  'home.pricing.commitment.body':
    'The price per user goes up by €0.50 every four years, and nothing else: for life. You know it the day you join and it does not change.',
  'home.pricing.included.title': 'A single edition',
  'home.pricing.included.body':
    'No per-feature plans, no tiers, no cut-down editions: the whole suite is in the per-user price, with the same features for everyone.',
  'home.pricing.metered.title': 'What is billed separately',
  'home.pricing.metered.body': 'Extra storage: by usage or in blocks.',
  'home.pricing.storage.title': 'Storage is shared',
  'home.pricing.storage.body':
    'Each person’s quota adds to the organisation’s: what one does not use, the others enjoy. And the per-user quota can be adjusted from the organisation.',
  'home.pricing.more': 'Pricing in detail, with a calculator',
  'meta.pricing.title': 'Pricing — Sytue One European Office Suite',
  'meta.pricing.description':
    'Free personal plan and three transparent tiers with the full European office suite. Calculate what Sytue One costs your organisation.',
  'pricing.calc.title': 'How much would it cost?',
  'pricing.calc.body': 'Choose a plan and how many people will use it.',
  'pricing.calc.plan': 'Plan',
  'pricing.calc.seats': 'Number of users',
  'pricing.calc.seatsHelp': 'One user for each person with their own account.',
  'pricing.calc.education': 'Educational institution',
  'pricing.calc.perUser': 'Per user per month',
  'pricing.calc.total': 'Total per month',
  'nav.downloads': 'Downloads',
  'nav.aria': 'Site navigation',
  'nav.ariaMobile': 'Mobile navigation',
  'nav.home': 'Sytue One — Home',
  'nav.openMenu': 'Open the menu',
  'nav.closeMenu': 'Close the menu',
  'theme.toLight': 'Switch to light mode',
  'theme.toDark': 'Switch to dark mode',
  'lang.label': 'Language',
  'cta.start': 'Start free',
  'cta.signIn': 'Sign in',
  'cta.seeSuite': 'See the suite',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — The sovereign European office & productivity suite',
  'meta.home.description':
    'Sytue One: the sovereign European office suite. Documents, spreadsheets, slides, PDF, mail, files, calendar and video calls, 100% in the EU.',
  'home.hero.lead': 'Your European office,',
  'home.hero.accent': 'sovereign and complete',
  'home.hero.subtitle':
    'Documents, spreadsheets, slides, PDF, mail, files, calendar and video calls — a complete European office suite in one application, hosted 100% in the EU.',
  'home.hero.note': 'No card required. Data in Scaleway (EU). Assisted migration.',
  'home.privacy.title': 'Your work is yours. So is your privacy.',
  'home.privacy.body': 'We do not sell your data or use it to build advertising profiles.',
  'home.privacy.anonymity':
    'Sytue Analytics protects your privacy with aggregate statistics, no tracking cookies and pseudonymous visitor identifiers that change daily and stay separate for each site.',
  'home.privacy.account':
    'Using the suite requires account details and access logs so we can provide the service and keep it secure.',
  'home.privacy.link': 'How we protect your privacy',
  'home.stats.aria': 'European footprint',
  'home.stats.regions': 'EU regions (fr-par · nl-ams · on-premise Madrid)',
  'home.stats.apps': 'Apps behind a single identity',
  'home.stats.standards': 'Open standards: OIDC, JMAP, CalDAV, CardDAV and WebDAV',
  'home.products.title': 'One suite, one experience',
  'home.products.subtitle':
    'Every product shares the same design, identity and shell. They look and behave as a single application.',
  'home.integration.title': 'Integration the way a suite should work',
  'home.integration.subtitle':
    'One sign-up opens everything. Automatic provisioning (SCIM) from Sytue ID.',
  'home.integration.sso.title': 'Single sign-on',
  'home.integration.sso.body': 'One identity (Sytue ID) for the whole suite. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Shared shell',
  'home.integration.shell.body':
    'Topbar, app switcher, search and global notifications in every product.',
  'home.integration.cross.title': 'Cross-app actions',
  'home.integration.cross.body':
    'Attach from Drive inside Mail, turn an email into a Calendar event and share it in Rooms without leaving the flow.',
  'home.sovereignty.title': 'Sovereignty, for real',
  'home.sovereignty.body':
    'This is not a marketing promise: it is the architecture. The infrastructure runs in European regions only, and everything is built on open, auditable protocols with no back doors.',
  'home.sovereignty.link': 'Why open standards',
  'home.sovereignty.eu.title': '100% in the EU',
  'home.sovereignty.eu.body':
    'All infrastructure in the EU: Scaleway (fr-par / nl-ams) plus an on-premise zone in Madrid. No US providers for personal data.',
  'home.sovereignty.gdpr.title': 'GDPR compliance',
  'home.sovereignty.gdpr.body':
    'DPA, records of processing, data subject request runbook and retention. Encrypted in transit (TLS 1.3), at rest and with an optional post-quantum end-to-end vault.',
  'home.sovereignty.lockin.title': 'No lock-in',
  'home.sovereignty.lockin.body':
    'Built on open standards: OIDC, JMAP, CalDAV, CardDAV and WebDAV. Your data stays portable.',
  'home.standards.overline': 'Original work by Sytue',
  'home.standards.title': 'Built on open standards',
  'home.standards.body':
    'Every Sytue product is original work, written in Go and Astro + Preact on open protocols (OIDC, JMAP, CalDAV, CardDAV, WebDAV). No third-party engines: your data is portable and your suite is sovereign.',
  'home.cta.title': 'Take back control of your work',
  'home.cta.body':
    'Start with your organisation today. Assisted migration from Google Workspace or Microsoft 365.',
  'home.cta.primary': 'Create my organisation',
  'home.cta.secondary': 'Talk to sales',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Discover',
  'product.mail.blurb': 'Private, European mail over JMAP — no trackers, no ads.',
  'product.drive.blurb': 'Files and collaboration, under your own brand.',
  'product.docs.blurb': 'Collaborative documents with styles, drawings, references and PDF export.',
  'product.calendar.blurb': 'A CalDAV calendar wired into the rest of the suite.',
  'product.contacts.blurb': 'CardDAV contacts, shared across your organisation.',
  'product.notes.blurb':
    'Notebooks, daily journal, tasks and stylus drawing — encrypted and offline-ready.',
  'product.photos.blurb': 'Photo gallery and non-destructive image editor with layers and vectors.',
  'product.rooms.blurb': 'Encrypted channels, messages and team video calls in one place.',
  'product.cast.blurb':
    'Video on demand and live streaming: upload, broadcast and share, in the EU.',
  'product.pages.blurb':
    'Websites and online shops for your business, designed your way and published in the EU.',
  'product.bases.blurb': 'Interactive reports, external data and collaborative tables, in the EU.',
  'product.cloud.blurb': 'A deployment and managed-data platform, in the EU.',
  'product.id.blurb': 'A single identity (SSO + MFA) with Sytue ID.',
  'product.one.blurb':
    'Your front page of the suite: apps, quick actions, recent activity and notices.',
  'product.sheets.blurb':
    'Spreadsheets with formulas, external data and charts, edited by many hands.',
  'product.slides.blurb': 'Presentations with your brand, themes and a presenter view.',
  'product.pdf.blurb': 'Read, annotate, sign and arrange your PDFs without them leaving Europe.',
  'product.console.blurb': 'Organisation administration: people, access, compliance and audit.',
  'product.erp.blurb':
    'Twenty-four modules and a double-entry ledger the database will not let you unbalance.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'The whole suite',
  'productPage.features': 'Everything {name} does',
  'productPage.featuresPlanned': 'What {name} will do',
  'productPage.builtOn': 'Built on {standard}',
  'productPage.fromScratch':
    "The Docus, Calcus, Diapos and CertiPDF editor is written from scratch: Sytue's own engine, not a third-party integration.",
  'productPage.shot': 'The main screen of {name}, exactly as it looks when you sign in.',
  'productPage.shotFeatures': '{name} at work, with its features on screen.',
  'productPage.open': 'Open {name}',
  'productPage.enDesarrollo': 'This product is in development: it is not available yet.',
  'productPage.included':
    'Included in Sytue One: one identity (Sytue ID) and a single sign-up give access to every product. Data 100% in the EU (Scaleway) and portable over open standards.',
  'product.mail.tagline': 'Private, European mail with no trackers and no ads.',
  'product.mail.standard': 'JMAP (open standard)',
  'product.mail.p1': 'A fast inbox with threads, labels, filters, snooze and saved searches.',
  'product.mail.p2': 'Connect external accounts (Gmail, Outlook, Yahoo, iCloud, IMAP and POP3).',
  'product.mail.p3': 'Optional post-quantum encrypted vault, Drive attachments and Calendar links.',
  'product.mail.p4':
    'Encrypted in transit (TLS 1.3). Sytue’s infrastructure is in the EU. The location of external services depends on their provider.',
  'product.drive.tagline': 'Your files and your collaboration, under your organisation’s brand.',
  'product.drive.standard': 'WebDAV (open standard)',
  'product.drive.p1': 'Upload, organise and share with controlled links (permission and expiry).',
  'product.drive.p2': 'Client-side post-quantum encrypted vault, unlocked with Sytue ID.',
  'product.drive.p3': 'Connect external storage: Google Drive, OneDrive, S3, WebDAV or your NAS.',
  'product.drive.p4':
    'Storage backed by S3 in European regions, with built-in viewers and PDF tools.',
  'product.docs.tagline':
    'Documents with real-time co-editing, full layout tools and open formats.',
  'product.docs.standard': 'ODF/OOXML formats and real-time collaborative editing',
  'product.docs.p1': 'Write together, with live presence, threaded comments and tracked changes.',
  'product.docs.p2': 'Custom styles, multi-section pages, equations, drawings and references.',
  'product.docs.p3': 'Organisation templates, brand themes and accessible PDF/UA-1 export.',
  'product.docs.p4': 'Open Word and OpenDocument files; everything saved in your European Drive.',
  'product.calendar.tagline': 'Your calendar, wired into the rest of the suite.',
  'product.calendar.standard': 'CalDAV (open standard)',
  'product.calendar.p1':
    'Day, custom multi-day, week, month and agenda views with a second time zone.',
  'product.calendar.p2':
    'Recurring events, conflict warnings, shared availability and native reminders.',
  'product.calendar.p3': 'Create events straight from an email in Mail or from a note.',
  'product.calendar.p4': 'Works with any CalDAV client.',
  'product.contacts.tagline': 'Your organisation’s contacts, shared and portable.',
  'product.contacts.standard': 'CardDAV (open standard)',
  'product.contacts.p1':
    'A shared address book across your organisation, with recent interactions.',
  'product.contacts.p2': 'Import and export in vCard and CSV.',
  'product.contacts.p3': 'Merge duplicates without losing data and spot incomplete cards.',
  'product.contacts.p4': 'Works with any CardDAV client.',
  'product.notes.tagline': 'Everything you want to keep, in one place and in your hands.',
  'product.notes.standard': 'Own model on open standards (own REST API)',
  'product.notes.p1':
    'Nested notebooks, daily journal, unified tasks and free, column or list views.',
  'product.notes.p2':
    'Rich block editor, stylus drawing, and links to Drive, Docus, Calendar, Rooms and other notes.',
  'product.notes.p3': 'End-to-end encryption: your key never leaves your device.',
  'product.notes.p4': 'Offline capture and full control over what enters suite search.',
  'product.rooms.tagline': 'Channels, messages and team video calls, unified.',
  'product.rooms.standard': 'End-to-end encrypted messaging (Matrix) and WebRTC calls (LiveKit)',
  'product.rooms.p1':
    'End-to-end encrypted channels, direct messages and cross-organisation chats.',
  'product.rooms.p2': 'Video calls and voice messages embedded in every channel.',
  'product.rooms.p3': 'Mentions, reminders, saved replies and unified suite notifications.',
  'product.rooms.p4': 'Searchable history, offline reading and Drive integration across Sytue One.',
  'product.cloud.p4': 'Custom domains with automatic TLS.',
  'product.cloud.p3': 'Managed S3 storage and functions.',
  'product.cloud.p2': 'Postgres database with an automatic REST API.',
  'product.cloud.p1': 'A preview for every PR and instant rollback.',
  'product.cloud.standard': 'Kubernetes-native PaaS',
  'product.cloud.tagline': 'Your code deployed and your data managed, in the European Union.',
  'product.id.tagline': 'One identity for the whole suite. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (open standard)',
  'product.id.p1': 'Single sign-on across every product — unlocks the encrypted vault too.',
  'product.id.p2': 'Passkeys (WebAuthn), TOTP MFA and verified mobile sign-in.',
  'product.id.p3': 'Automatic provisioning (SCIM) and SAML federation from your directory.',
  'product.id.p4': 'Profile, sessions, self-service data export and account control in one place.',
  'product.one.tagline': 'All of Sytue One one click away, through the same door.',
  'product.one.standard': 'A single sign-in (Sytue ID) for the whole suite',
  'product.one.p1': 'Customisable launcher with your apps, unread counts and connected tools.',
  'product.one.p2': 'Suite-wide search and command palette (⌘K) with filters and calculator.',
  'product.one.p3':
    'Today’s meetings with join links, unread mail, world clocks, storage meter and recent work.',
  'product.one.p4': 'Native desktop and mobile apps that also work offline without an account.',
  'product.sheets.tagline': 'Numbers that make sense, in a sheet that works with you.',
  'product.sheets.standard': 'ODF/OOXML formats and real-time collaborative editing',
  'product.sheets.p1': 'Over 850 formulas, Name Manager, Quick Analysis and formula auditing.',
  'product.sheets.p2':
    'Bring in and transform external data from SQL databases, APIs and Dashboards.',
  'product.sheets.p3': 'Advanced pivot tables, timelines, slicers and 15+ chart types.',
  'product.sheets.p4': 'Export to ODS, XLSX and PDF; open Excel files.',
  'product.slides.tagline': 'Tell the story; the slide keeps up.',
  'product.slides.standard': 'ODF/OOXML formats and real-time collaborative editing',
  'product.slides.p1': 'Custom themes, layouts and slide masters with your organisation’s brand.',
  'product.slides.p2': 'Presenter view with notes, laser pointer, live pen and Cast streaming.',
  'product.slides.p3': '62 shapes, custom vector merging, effects, charts, SmartArt and equations.',
  'product.slides.p4': 'Export to ODP, PPTX and PDF; open PowerPoint files.',
  'product.pdf.tagline': 'PDF, start to finish, in your browser and native apps.',
  'product.pdf.standard': 'PDF (ISO 32000) with standard annotations, forms and eIDAS signatures',
  'product.pdf.p1': 'Read comfortably, highlight, comment, draw, measure and compare documents.',
  'product.pdf.p2':
    'Sign with your certificate, request external signatures and verify revocation.',
  'product.pdf.p3': 'Visual page organiser: merge, split, interleave, booklet, crop and watermark.',
  'product.pdf.p4': 'Forms, permanent redaction, OCR, passwords and full on-device vault support.',
  'product.console.tagline': 'Govern the suite without leaving one screen.',
  'product.console.standard': 'SCIM, SAML and OpenID Connect (open standards)',
  'product.console.p1': 'Users, static and dynamic groups, roles and per-module ERP permissions.',
  'product.console.p2': 'SSO with your provider, SCIM provisioning and external-access policies.',
  'product.console.p3':
    'Conditional access rules, trusted devices and privileged access with approval.',
  'product.console.p4': 'GDPR privacy records, legal holds and audit log exportable to your SIEM.',
  'product.erp.tagline': 'The whole ERP, with the model catalogue as a data file.',
  'product.erp.standard': 'Double-entry bookkeeping, a JSON model catalogue and a single REST API',
  'product.erp.p1':
    'Twenty-four modules and thirty-six models: contacts, sales, purchasing, inventory, manufacturing, invoicing, accounting, projects and HR.',
  'product.erp.p2':
    'VERI*FACTU chaining, Facturae and UBL e-invoices, Norma 43 banking and built-in POS.',
  'product.erp.p3':
    'Money is stored in whole cents, never in floating point, and the database enforces the balance.',
  'product.erp.p4':
    'Posted entries are untouchable: you correct them with another entry, which is what separates a ledger from a spreadsheet.',
  'product.one.f1':
    'A customisable launcher with all suite apps (reorder, hide, unread badges) and third-party tools your organisation connects.',
  'product.one.f2':
    'Quick actions: write an email, new document, upload to Drive, create an event, contact, note or channel.',
  'product.one.f3':
    'Front page with meetings to join, countdown, tomorrow and this week, unread mail, world clocks and storage usage.',
  'product.one.f4':
    'Global search and command palette (⌘K / Ctrl+K) with app and date filters, recent searches, portal commands and a built-in calculator.',
  'product.one.f5':
    'Recent activity across the suite with pin and remove, plus Activity search and filtering.',
  'product.one.f6':
    'Notification centre shared across all your organisations, with search, duplicate grouping, batch read and custom status with expiry.',
  'product.one.f7':
    '“Bring your data” self-service wizard to import mail, files, calendar and contacts from Google Workspace or Microsoft 365.',
  'product.one.f8':
    'One sign-in unlocks the post-quantum encrypted vault across Drive, Mail, Photos, Notepads and Rooms.',
  'product.one.f9':
    'Connect your devices: a profile for iPhone and Mac, Android and desktop, in two steps.',
  'product.one.f10':
    'Native desktop and mobile apps with interactive system widgets, auto-updates and full offline use without an account.',
  'product.one.f11': 'A welcome assistant that gets the organisation ready without manuals.',
  'product.mail.f1':
    'Conversation threads with reading, reply, forward as attachment, search inside the thread and full-thread printing.',
  'product.mail.f2':
    'Folders, colour labels, VIP senders, saved and recent searches, and operators (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Automatic rules on arrival or over existing mail, snooze, mute threads, pin conversations and follow-up reminders.',
  'product.mail.f4':
    'Scheduled send (including send now), “Undo send”, send-and-archive and offline compose queue.',
  'product.mail.f5':
    'Multiple signatures, saved response templates, sender aliases and an automatic vacation reply.',
  'product.mail.f6': 'Shared and delegated mailboxes with read and send permissions.',
  'product.mail.f7':
    'Rich-text composer with Drive attachments without duplicating files, photo downsizing, drag-and-drop and external-recipient warnings.',
  'product.mail.f8':
    'Remote content blocked by default, tracker counter, deceptive-link warnings and one-click list unsubscribe.',
  'product.mail.f9':
    'Sender authentication (SPF, DKIM, DMARC) and signed mail (PGP and S/MIME) verified and flagged; raw headers and original .eml view.',
  'product.mail.f10':
    'Optional post-quantum encrypted vault mailbox with full search operators, rules and Drive integration.',
  'product.mail.f11':
    'External accounts inside Mail: connect Gmail, Outlook, Yahoo, iCloud, IMAP and POP3 alongside your Sytue mailbox.',
  'product.mail.f12':
    'Access from Thunderbird, Outlook, Apple Mail or your phone too, with app passwords.',
  'product.mail.f13':
    'Inline attachment preview, download all attachments as a ZIP, and one-click copy for verification codes.',
  'product.mail.f14':
    'Recipient chips with Contacts one click away, auto-BCC for many recipients, and a warning if you say “attached” without attaching.',
  'product.mail.f15':
    'Inbox hygiene: clean up all mail from a sender, see what uses the most space, and batch move or download.',
  'product.mail.f16':
    'Rules straight from an open email, empty the trash in one go, compact list view and keyboard shortcuts with “?”.',
  'product.drive.f1':
    'My drive, team drives, shared with me, pinned folders, recent, favourites and searchable trash with batch restore.',
  'product.drive.f2':
    'Drag or paste to upload, conflict prompts, cancel uploads, undo move/rename, and batch rename, star or folder creation.',
  'product.drive.f3':
    'Sharing links with two levels (view or edit), password and expiry, plus sensitivity labels that block public links where they do not belong.',
  'product.drive.f4': 'Version history with restore and side-by-side version comparison.',
  'product.drive.f5':
    'Built-in viewers without downloading: images with zoom, rotate and slideshow, formatted Markdown, CSV tables, PDFs and ZIP preview/extract.',
  'product.drive.f6':
    'Create and edit plain-text files in place, or open office documents in Docus, Calcus, Diapos and CertiPDF.',
  'product.drive.f7':
    'Organise PDF pages straight from Drive: select, reorder, delete, rotate, number, watermark, headers and footers.',
  'product.drive.f8':
    'Client-side post-quantum encrypted vault (age-MLKEM768-X25519), unlocked once with Sytue ID and shared across the suite.',
  'product.drive.f9':
    'Connect your own storage: Google Drive, Microsoft OneDrive, S3 buckets, WebDAV or an on-premise NAS over a Sytue tunnel.',
  'product.drive.f10':
    'Storage tools: filter by file type, folder sizes, duplicate finder, what uses the most space, and CSV folder listing export.',
  'product.drive.f11':
    'Share to a Rooms channel, attach to Mail without duplicating the file, or copy a video straight to Sytue Cast.',
  'product.drive.f12':
    'WebDAV access and a native desktop client integrated with your OS file manager.',
  'product.drive.f13': 'S3 storage in European regions, with your quota always visible.',
  'product.drive.f14': 'Offline queue in the native app and full-suite search.',
  'product.docs.f1':
    'Real-time collaborative editing with live presence, Activity panel and direct voice/video calls from the document.',
  'product.docs.f2': 'A tabbed ribbon: Home, Insert, Layout, References, Mailings and Review.',
  'product.docs.f3':
    'Custom paragraph and character styles, small caps, letter spacing, borders and shading, underline styles, double strikethrough and text effects.',
  'product.docs.f4':
    'Full page layout: multi-section pages with custom sizes and margins, first/even headers and footers, cover pages, drop caps, line numbers, automatic hyphenation and invisible marks (¶).',
  'product.docs.f5':
    'Vector drawing editor, 62 Office shapes (28 with yellow adjustment handles and gradient fills), SmartArt, charts, text boxes with text wrap and image brightness/contrast/recolour.',
  'product.docs.f6':
    'Tables with a 24-style gallery, sorting, text-to-table and table-to-text conversion, plus embedded Power BI reports.',
  'product.docs.f7':
    'Equation editor, bookmarks, internal links, collapsible outline view, tables of contents, figures and tables, footnotes, and citations in MLA, Chicago, ISO 690 and IEEE.',
  'product.docs.f8': 'Mailings: data merge for letters, envelopes and labels.',
  'product.docs.f9':
    'Threaded comments, tracked changes, side-by-side version comparison and sections protected per person.',
  'product.docs.f10':
    'Writing and accessibility tools: regex find and replace, autocorrect, word-count goal, readability score, focus mode, read aloud and accessibility checker.',
  'product.docs.f11':
    'Organisation templates with versioning, reusable blocks, brand themes with one-click refresh and public links with password and expiry.',
  'product.docs.f12':
    'Optional AI assistant to rewrite, translate or summarise, only if your organisation enables it.',
  'product.docs.f13':
    'Export to ODT, DOCX, accessible PDF/UA-1, HTML and Markdown; open Word and OpenDocument files from Drive.',
  'product.docs.f14': 'Headers, footers, custom page numbering, symbols and watermarks.',
  'product.docs.f15': 'Automatic saving to your European Drive, with full version history.',
  'product.sheets.f1':
    'Over 850 formulas with contextual help, instant recalculation and Name Manager (workbook or sheet scope).',
  'product.sheets.f2':
    'Formula auditing: show formulas, trace precedents and dependents, step-by-step evaluation, Watch Window, split panes and Go To Special.',
  'product.sheets.f3':
    'Formatting: cell styles, conditional formatting (averages, dates, icons, bars), double and accounting underline, text rotation, shrink-to-fit and locale-aware number formats.',
  'product.sheets.f4':
    'Data tools: Quick Analysis (Ctrl+Q), Flash Fill by example, series fill, Forecast Sheet, Consolidate, column statistics, checkboxes and data validation.',
  'product.sheets.f5':
    'Personal named Filter Views, advanced criteria filter, multi-column sorting and sort/filter by colour or icon.',
  'product.sheets.f6':
    'Charts and visuals: waterfall, histogram, Pareto, funnel, box & whisker, treemap, sunburst, bubble, stock, pivot charts, sparklines, trendlines, error bars and secondary axes.',
  'product.sheets.f7':
    'Pivot tables with calculated fields and items, grouping, differences, rankings, timelines, slicers and drill-down.',
  'product.sheets.f8':
    'External data: pull, transform step-by-step and refresh data from PostgreSQL, MySQL, MariaDB, SQL Server, REST APIs and Sytue Dashboards.',
  'product.sheets.f9':
    'Solver to find the value that meets a target, plus user scripts and macros.',
  'product.sheets.f10':
    'Shapes and images on the sheet: 62 Office shapes with yellow handles, gradients, reflection, glow, bevel and image adjustments.',
  'product.sheets.f11':
    'Protected sheets with per-user editable ranges, cell-anchored comments and real-time collaboration with presence.',
  'product.sheets.f12':
    'Print setup: print area, repeating title rows/columns, margins, paper size and fit-to-pages scaling.',
  'product.sheets.f13':
    'Search across the entire workbook, active row/column highlight and hide/unhide sheets.',
  'product.sheets.f14': 'Export to ODS, XLSX and PDF; open Excel and Calc files from Drive.',
  'product.slides.f1':
    'Custom themes and palettes with your organisation’s brand, custom slide layouts, slide master editing and contrast warnings.',
  'product.slides.f2':
    '62 Office shapes with yellow handles, custom shape merging and freehand drawing, gradients, SmartArt, charts, connectors and equations.',
  'product.slides.f3':
    'Visual effects on shapes, images and text: outer and inner shadows, glow, soft edges, reflection, bevel, text effects, image crop/replace and brightness/contrast/recolour.',
  'product.slides.f4':
    '24-style table gallery, named sections in the filmstrip, outline view and reusing slides from other presentations with sections and comments.',
  'product.slides.f5':
    'Embedded video and audio with in-app trimming, multi-language WebVTT subtitles and per-slide voice narration.',
  'product.slides.f6':
    'Present full screen with presenter view, timer pause, laser pointer (L), live pen and eraser (D/E) and slide grid (G).',
  'product.slides.f7':
    'Custom slide shows, rehearse timings, animations and transitions (wipe, cover, uncover, split, box) with duration and delay.',
  'product.slides.f8':
    'Present live over Sytue Cast, scheduling the stream and synchronising the active slide.',
  'product.slides.f9':
    'Real-time collaboration with presence, slide-anchored comments, full-presentation undo/redo and calls straight from the presentation.',
  'product.slides.f10':
    'Protect slides, objects or the slide master against edits, with or without a password.',
  'product.slides.f11':
    'Accessibility checker covering slides and master, find and replace across speaker notes, and print handouts or notes pages.',
  'product.slides.f12':
    'Export to ODP, PPTX and PDF; open PowerPoint and Impress files from Drive.',
  'product.slides.f13': 'Automatic saving with full version history.',
  'product.pdf.f1':
    'Fast viewer with outline, thumbnails, highlighted search, back-to-spot, resume where you left off, dark and sepia paper modes, auto-scroll and presentation mode.',
  'product.pdf.f2':
    'Annotations: highlight, underline, strike through, threaded comments, freehand draw, shapes, arrows, custom stamps, and stroke/fill/opacity controls.',
  'product.pdf.f3': 'Text boxes, distance/area measurements, area snapshots and image extraction.',
  'product.pdf.f4': 'Forms: fill in existing fields or create and edit your own.',
  'product.pdf.f5':
    'Digital signatures: sign with your system certificate (including qualified seals) and request signatures from people inside or outside your organisation.',
  'product.pdf.f6':
    'Signature verification panel with optional OCSP/CRL revocation checks and EU Trusted List support.',
  'product.pdf.f7':
    'Permanent redaction: what you mark disappears from the file itself, not just from view.',
  'product.pdf.f8':
    'Visual page organiser: merge, split into files, extract, delete, reorder, rotate, interleave, split double pages, multi-up and booklet layout.',
  'product.pdf.f9':
    'Visual cropping or automatic white-margin trim, page numbering (including Bates), headers, footers, watermarks, backgrounds and editable metadata.',
  'product.pdf.f10': 'Side-by-side comparison of two PDFs and selective printing of chosen pages.',
  'product.pdf.f11':
    'OCR text layer to make scanned PDFs searchable (when Sytue AI is enabled by your organisation).',
  'product.pdf.f12': 'Password-protected documents and granular permissions.',
  'product.pdf.f13': 'Read aloud with voice controls and undo for recent edits.',
  'product.pdf.f14':
    'Full on-device support for PDFs stored in your encrypted Drive vault: protect, redact, sign, compare and certify without leaving your device.',
  'product.calendar.f1':
    'Month, week, custom 2-to-6-day, day and agenda views, with mini-month event dots, “Today”, 12/24 h format, custom first day of week and live automatic refresh.',
  'product.calendar.f2': 'Secondary time zone displayed alongside your primary schedule.',
  'product.calendar.f3':
    'Flexible recurrence (daily, weekly, monthly every N or by position in the month); edit just this one, this and following, or all.',
  'product.calendar.f4':
    'Reminders per event with snooze, direct “Join meeting” button, and native system alerts that fire even with the app closed (including shared calendars).',
  'product.calendar.f5':
    'Invitations with replies (going, maybe, no), paste multiple attendees with Contacts autocomplete, and hide declined events.',
  'product.calendar.f6':
    '“Find a slot” free among attendees, free/busy status, conflict warnings and shareable availability.',
  'product.calendar.f7': 'Bookable rooms and resources with real-time availability.',
  'product.calendar.f8':
    'Shared calendars with permissions, calendar sets, default calendar and calendars shared with you.',
  'product.calendar.f9':
    'Subscribe to external calendars (ICS), import .ics files, keep multiple colour-coded calendars and colour individual events.',
  'product.calendar.f10':
    'Event templates, quick-create, quick duration presets, clickable links and creating events straight from Mail or Notepads.',
  'product.calendar.f11':
    'Duplicate an event or copy it to another day or calendar, and export it as .ics or to your OS calendar.',
  'product.calendar.f12': 'Print your schedule or save it as PDF.',
  'product.calendar.f13': 'Works with any CalDAV client: Apple Calendar, Thunderbird and more.',
  'product.calendar.f14': 'Offline queue and OS calendar widgets on desktop and mobile.',
  'product.contacts.f1':
    'Address books, including your organisation’s shared directory and grouping by organisation.',
  'product.contacts.f2':
    'A full card: phones, emails, addresses, organisation, birthday, anniversaries, dated quick notes, relationships and photo.',
  'product.contacts.f3':
    'Recent interactions panel showing your latest emails and Calendar events with that person, plus colleagues from the same organisation.',
  'product.contacts.f4':
    'Labels (created inline as you tag), favourites and recently viewed contacts.',
  'product.contacts.f5':
    'Duplicate detection and merging without losing data, warning on creation if someone already exists, and an incomplete-cards filter.',
  'product.contacts.f6':
    'Import and export vCard and CSV; duplicate, copy card or link, share by email or export a single contact.',
  'product.contacts.f7':
    'Batch actions: copy emails, view phones or schedule a meeting for a selection, plus a trash with full recovery.',
  'product.contacts.f8':
    'Instant search with operators, sort by surname and autocomplete as you type in Mail and Calendar.',
  'product.contacts.f9': 'Works with any CardDAV client.',
  'product.contacts.f10':
    'Upcoming birthdays and anniversaries from your address book, with one-click addition to Calendar.',
  'product.contacts.f11':
    'Start a meeting, send an SMS or copy an email address without leaving the card.',
  'product.contacts.f12': 'Clickable relationships that open the linked contact directly.',
  'product.contacts.f13': 'Available offline on desktop and mobile, with optional sync to Sytue.',
  'product.notes.f1':
    'Nested notebooks with icon, colour, favourites and archive; four views: free canvas, columns, list and label board.',
  'product.notes.f2':
    'Daily journal with day, week and month views, “On this day” from previous years, embedded Calendar agenda and rapid capture syntax.',
  'product.notes.f3':
    'Unified Tasks view across all notebooks (pending, completed, cancelled, snooze, carry over with subtasks) and repeating reminders that fire even with the app closed.',
  'product.notes.f4':
    'Rich block editor with “/” and “+” menus: callouts, collapsible sections, status badges, decisions, dates, columns, syntax-highlighted code, images and files.',
  'product.notes.f5':
    'Freehand drawing inside any note with Apple Pencil, S Pen and other styluses (pressure, eraser and double-tap), stored cleanly as PNG with editable strokes.',
  'product.notes.f6':
    'Twelve note types: text, tasks, links, colour, image and live references to Drive, Docus, Calendar, Rooms and other notes.',
  'product.notes.f7':
    'Wiki-style “[[” note links, “@” mentions, backlinks, inline Markdown, “=” quick calculation, emoji picker (“:”) and drag handles to reorder or convert blocks.',
  'product.notes.f8':
    'Sortable tables with header rows, totals, merged cells and CSV copy/paste, plus checkboxes toggleable without opening the editor.',
  'product.notes.f9':
    'Writing focus: reading-width toggle, focus mode, word-count goal, table of contents, reading time, find and replace across a note or notebook, and custom templates.',
  'product.notes.f10':
    'Note tools: merge notes, split by headings, convert checkboxes to tasks, compare versions, protect notes and copy as Markdown.',
  'product.notes.f11': 'Visibility per notebook: private, personal, organisation or public link.',
  'product.notes.f12':
    'End-to-end encryption for sensitive notebooks unlocked seamlessly with Sytue ID, plus inactivity lock: Sytue cannot read them.',
  'product.notes.f13':
    'You decide which notebooks enter the suite search, with filters and recent searches.',
  'product.notes.f14':
    'Export a whole notebook or a single note to HTML, PDF, Markdown and more; import backups.',
  'product.notes.f15':
    'Share a note to a Rooms channel, drop or paste to create notes, and move or duplicate notebooks.',
  'product.notes.f16': 'Full offline capture queue and reading of opened notebooks.',
  'product.photos.tagline':
    'Your photos and a complete non-destructive image editor, without leaving Europe.',
  'product.photos.standard':
    'Originals in Sytue Drive; unified editing engine in browser and native apps',
  'product.photos.p1':
    'Timeline by day, month or year, albums, side-by-side comparison and end-to-end encrypted gallery.',
  'product.photos.p2':
    'Non-destructive layers, groups, masks, blend modes, layer effects, adjustments and live filters.',
  'product.photos.p3':
    'Full retouching, Liquify, painting with custom and ABR brushes, mesh warp, 360° projection and vector pen.',
  'product.photos.p4':
    'Every edit is a recipe: the original in Drive is never touched, with branching history and snapshots.',
  'product.photos.f1':
    'Timeline grouped by day, month or year with jump-to-date, justified layout, multi-selection, memories, duplicate finder and side-by-side comparison of 2 to 10 photos.',
  'product.photos.f2':
    'Albums (create, rename, pin, search, sort, cover), full-screen viewer with configurable slideshow, optional AI alt-text and album suggestions, and trash with restore.',
  'product.photos.f3':
    'Originals live in your Sytue Drive, EXIF data is read locally, end-to-end encrypted photos and albums work seamlessly, and export runs at full resolution.',
  'product.photos.f4':
    'Non-destructive recipe engine compiled once in Go for identical pixels in the browser, native desktop/mobile apps and full-resolution server export.',
  'product.photos.f5':
    'Full layer stack: nested groups, clipping masks, opacity, all blend modes, tonal blend ranges, lock, link, colour tags, search, isolate, layer states and 10 layer effects.',
  'product.photos.f6':
    'Place another gallery photo as a layer with its own edit: move, scale, skew, rotate, flip, tile as a pattern, clip as a fill or use as a displacement map.',
  'product.photos.f7':
    'Complete selections: marquee, freehand/polygonal/magnetic lasso, magic wand, selection brush, on-device subject and object selection, by colour, light, channel or layer, refine brush, save and export.',
  'product.photos.f8':
    'Non-destructive masks: brush, multi-stop gradients, luminosity, colour, channel, frequency band, layer shape and composite masks — movable, rotatable and refinable.',
  'product.photos.f9':
    'Light and colour adjustments: exposure, levels, curves, HSL per colour, recolour, channel mixer, selective colour, gradient map, split toning, grey point, lens correction, normal map, presets and 3D LUTs (.cube, .3dl, .csp, .look import and export).',
  'product.photos.f10':
    'Live filters: Gaussian, median, bilateral, point and depth-of-field blurs, sharpen, detail and noise, dust and scratches, spectral pattern removal, lighting, emboss, halftone, distort, Voronoi, displace and custom equations.',
  'product.photos.f11':
    'Complete retouching: on-device content-aware fill, blemish removal, patch, clone and heal (with scale, rotation, flip or source from another photo), smudge, tonal dodge/burn, red-eye, dedicated retouch layers and frequency separation.',
  'product.photos.f12':
    'Mesh-based Liquify: push, bloat, pinch, twirl, turbulence, clone, reconstruct and freeze areas with custom strength and brush profile.',
  'product.photos.f13':
    'Painting layers with 32 built-in brushes, pixel brush, light or pigment colour-mixing brush, colour replacement, flood fill, background and colour erasers, undo brush, symmetry, stabiliser and dual colours.',
  'product.photos.f14':
    'Custom brush editor and categories: build brushes from scratch, an image or a selection, import/export .abr brush packs, and draw with pressure, eraser and double-tap on Apple Pencil, S Pen and styluses.',
  'product.photos.f15':
    'Image resize (7 resampling algorithms, including pixel-art xBR and EPX, with DPI) and canvas resize; crop to exact size, ratio, selection or outside the frame with guides, reveal-cropped and straighten by line.',
  'product.photos.f16':
    'Non-destructive geometry layers: Bézier mesh warp, single- and dual-plane perspective, anchor pins, and live projection to edit angled surfaces or 360° photos head-on.',
  'product.photos.f17':
    '25 parametric vector shapes with editable dimensions, live QR codes, solid and gradient fills and strokes, dashed lines, caps, arrowheads, pressure profiles and text blocks.',
  'product.photos.f18':
    'Pen tool and Bézier node editing (sharp, smooth and automatic nodes), plus non-destructive compound shapes and boolean operations (add, subtract, intersect, exclude, divide and merge).',
  'product.photos.f19':
    'Rulers (with real-world scale), guides, columns, margins, standard and isometric grids, universal snapping, distance/angle/area measurement, pointer info, colour samplers and live scopes (histogram, waveform, parade, vectorscope, spectral density).',
  'product.photos.f20':
    'Smooth zoom, pan and canvas rotation with loupe, navigator, saved views, second view, pixel grid and split before/after curtain, plus a branching history tree (optionally saved with the photo) and snapshots.',
  'product.rooms.f1':
    'Public and private channels in categories, direct messages, groups and cross-organisation conversations via global @username.',
  'product.rooms.f2':
    'End-to-end encrypted messaging on devices via Matrix, unlocked automatically with Sytue ID, with automatic key recovery and offline reading while reconnecting.',
  'product.rooms.f3':
    'Threads, reactions, quotes, mentions, pins, saved messages, saved replies, drafts, reminders, multi-select and undo delete.',
  'product.rooms.f4':
    'Formatting with an “Aa” bar and shortcuts: bold, italic, code, quotes, lists, #channel links and URLs.',
  'product.rooms.f5':
    'Attachments, images with zoom viewer, GIFs and custom emoji; share files from Drive or save encrypted attachments straight to Drive.',
  'product.rooms.f6':
    'Voice messages, scheduled send, priority, read acknowledgement, “seen by” and collapsible long messages.',
  'product.rooms.f7': 'Slash commands and cards: polls and assignable tasks.',
  'product.rooms.f8':
    'Video calls inside the channel: camera, screen, raised hand, chat, recording, push-to-talk, muted-mic warning, shortcuts and call duration.',
  'product.rooms.f9':
    'Scheduled meetings, invite links and external connections (including Google Meet links).',
  'product.rooms.f10': 'Bots, webhooks and integrations with other tools.',
  'product.rooms.f11':
    'People cards (status, email, local time, message, call), presence, custom status, per-channel notifications, hidden previews and per-device sound settings.',
  'product.rooms.f12':
    'Unread-only channel filter, dedicated Mentions view and jump-to-date navigation.',
  'product.rooms.f13': 'Search the history, and from across the suite.',
  'product.rooms.f14': 'Real time over WebSocket, with fast reconnection and no lost messages.',
  'product.rooms.f15':
    'Quick channel switcher with Ctrl+G, mark everything as read, and keyboard shortcuts with “?”.',
  'product.rooms.f16': 'Full desktop and mobile native apps with system notifications.',
  'product.cast.tagline':
    'Your videos and your live streams, on demand and in real time, without leaving Europe.',
  'product.cast.standard':
    'HLS playback in the browser; RTMP ingest from any broadcasting software',
  'product.cast.p1': 'Upload a video, pick transcoding qualities and convert to 8 formats.',
  'product.cast.p2':
    'Go live from broadcasting software, browser or app — or record and trim offline.',
  'product.cast.p3':
    'Four levels of visibility: public, unlisted, organisation or specific people.',
  'product.cast.p4': 'Chapters, subtitles, timestamped notes, live chat and moderated comments.',
  'product.cast.f1':
    'Upload videos of up to 8 GiB with queue and progress, choosing transcoding qualities and storage estimate while keeping the original.',
  'product.cast.f2':
    'Download the original or convert videos to MP4, WebM, MOV, MKV, GIF, MP3, M4A or Opus.',
  'product.cast.f3':
    'Adaptive playback with remembered quality, volume and speed (0.5× to 2×), picture-in-picture, cinema mode, sleep timer and custom subtitles.',
  'product.cast.f4':
    'Chapters on the scrub bar, clickable timestamps, frame-by-frame stepping, segment loop, save or copy a frame, and share from a timestamp.',
  'product.cast.f5':
    'Live streaming from broadcasting software over RTMP, with a personal stream key that can be rotated anytime.',
  'product.cast.f6':
    'Go live from the browser or app with camera/mic selector and level meter, or record without going live and trim before publishing.',
  'product.cast.f7':
    'Screen sharing in supported browsers, desktop systems and Android; live recordings become videos on demand automatically.',
  'product.cast.f8': 'A public front page and an indexable channel per organisation.',
  'product.cast.f9':
    'Unlisted links, organisation-only videos, or access for specific people by @username.',
  'product.cast.f10':
    'Live chat and threaded timestamped comments (searchable and sortable), moderated by the owner and organisation admins.',
  'product.cast.f11':
    'Personal library tools: continue watching, Watch Later queue, private timestamped notes, chapter editor and batch video management.',
  'product.cast.f12': 'Customisable embeddable player and oEmbed for public and unlisted videos.',
  'product.cast.f13':
    'Storage counted against your Sytue Drive quota; everything in the European Union.',
  'product.cast.f14':
    '“Upload to Cast” from Sytue Drive: a copy of the video goes to Cast and the file stays in Drive.',
  'product.pages.tagline':
    'Your company website and its shop, designed in a visual editor and published without leaving Europe.',
  'product.pages.standard':
    'Static, accessible HTML and CSS with no third-party cookies; export to Astro',
  'product.pages.p1':
    'A visual editor with frames that adapt to desktop, tablet and mobile on their own.',
  'product.pages.p2': 'Over 140 templates by sector, with real copy and public-domain photos.',
  'product.pages.p3': 'A shop with catalogue, cart and payments into your company account.',
  'product.pages.p4':
    'Your own domain with an automatic certificate, or an address on sites.sytue.eu.',
  'product.pages.f1':
    'A frame-based visual editor with auto layout, reusable components and ready-made sections.',
  'product.pages.f2':
    'Three breakpoints (desktop, tablet and mobile), each with its own adjustments.',
  'product.pages.f3': 'Visitor analytics without cookies, inside the site dashboard.',
  'product.pages.f4':
    'Multilingual websites with per-language addresses, hreflang and translation assisted by Sytue AI.',
  'product.pages.f5':
    'Images from your computer, Sytue Drive or Sytue Photos, with alt text asked for as you insert them.',
  'product.pages.f6':
    'A shop with variants, stock, VAT per product and payment through Mollie, Adyen, Redsys or Stripe.',
  'product.pages.f7':
    'Orders with a simplified invoice issued by Sytue ERP, and withdrawal from the website itself.',
  'product.pages.f8':
    'Forms with consent, a message inbox and notices to people in your organisation.',
  'product.pages.f9':
    'Named versions, a preview behind a secret link and rollback to any earlier publication.',
  'product.pages.f10':
    'Code export to Astro, React, Next.js and native apps, and catalogue export to Shopify, WooCommerce and other platforms.',
  'product.pages.f11':
    'Embed live read-only tables straight from Sytue Dashboards using revocable connection tokens.',
  'product.bases.tagline':
    'External data, linked tables and interactive reports, with permissions and a full change log.',
  'product.bases.standard':
    'Open SQL, CSV and JSON connectors; schema and relations enforced by the database itself',
  'product.bases.p1':
    'Interactive reports on a 16:9 canvas: charts, cards, tables, matrices, slicers and cross-filtering.',
  'product.bases.p2':
    'Feed tables from PostgreSQL, MySQL, MariaDB, SQL Server or REST APIs, with manual or scheduled refresh.',
  'product.bases.p3':
    'Customers, orders or stock in linked tables with calculated fields, views, forms and user scripts.',
  'product.bases.p4':
    'Role-based permissions, a full change trail and open export — your data stays in the EU.',
  'product.bases.f1':
    'Tables with typed fields (text, number, date, checkbox, single/multiple choice, attachment, rating) and calculated formula fields.',
  'product.bases.f2':
    'Relations between tables: link an order to its customer, and the database refuses to break the link.',
  'product.bases.f3':
    'Multi-page interactive reports with a drag-and-drop 16:9 canvas: column, bar, line, area, pie, donut and scatter charts, KPI cards, tables, matrices, slicers and text.',
  'product.bases.f4':
    'Server-side aggregations over the full table with cross-filtering: click any bar or slice to filter the rest of the report.',
  'product.bases.f5':
    'External data sources: feed read-only tables from PostgreSQL, MySQL, MariaDB, SQL Server or REST APIs, with preview and manual or scheduled refresh.',
  'product.bases.f6':
    'Saved views in grid, board, gallery and chart layouts, with multi-column sorting, relative date filters, collapsible groups, row colours and column summaries.',
  'product.bases.f7':
    'Public forms with required fields to collect records, and sandboxed user scripts to automate work on your tables.',
  'product.bases.f8':
    'Keyboard-driven editable grid with multi-row batch actions, copy/fill cell ranges, undo and redo, and per-record comments with replies.',
  'product.bases.f9':
    'Read-only connections with revocable tokens to query tables and views directly from Sytue Calcus and Sytue Webs.',
  'product.bases.f10': 'Permissions per base and per table: owner, editor, commenter and reader.',
  'product.bases.f11':
    'Base templates, table duplication, CSV import or append with column matching, and export to CSV or JSON.',
  'product.bases.f12':
    'An audit trail of every change: who, which record and field, before and after.',
  'product.cloud.f12': 'Usage, costs and European billing in the same console.',
  'product.cloud.f11': 'Members, API tokens and an exportable audit log.',
  'product.cloud.f10': 'Privacy-friendly web analytics, without cookies.',
  'product.cloud.f9': 'Scheduled tasks and project templates.',
  'product.cloud.f8': 'A terminal into the container; restart or pause the service.',
  'product.cloud.f7': 'Live logs, metrics and monitoring with alerts.',
  'product.cloud.f6': 'Environment variables and secrets per environment.',
  'product.cloud.f5': 'Custom domains with automatic TLS; redirects and headers.',
  'product.cloud.f4': 'S3 storage and managed functions.',
  'product.cloud.f3': 'Postgres databases with an automatic REST API and a SQL editor.',
  'product.cloud.f2': 'A preview for every PR and rollback to any deployment in one click.',
  'product.cloud.f1':
    'Projects from your repository (GitHub, GitLab or your own Git) with a deployment on every push.',
  'product.console.f1':
    'A dashboard with the state of the organisation and what deserves a look today.',
  'product.console.f2':
    'Users: onboarding, suspension, password and MFA reset, sessions, aliases and mailbox.',
  'product.console.f3': 'Static groups and rule-based dynamic groups; roles with permissions.',
  'product.console.f4': 'Privileged access (PIM): time-boxed activation with approval.',
  'product.console.f5':
    'SSO with SAML or OIDC providers, with a connection test; SCIM provisioning.',
  'product.console.f6': 'Conditional access rules and an inventory of trusted devices.',
  'product.console.f7':
    'Integrations: OIDC clients, SAML and third-party connections; product substitution.',
  'product.console.f8': 'Bring content: migration from other providers.',
  'product.console.f9':
    'Document editor, Rooms channels, cross-organisation Rooms rules and external signature-request policies.',
  'product.console.f10':
    'Governance: legal holds, sensitivity labels, GDPR privacy and DSR records, content moderation and password policy.',
  'product.console.f11': 'Per-module Sytue ERP access management across your organisation.',
  'product.console.f12': 'Audit log with CSV export and forwarding to your SIEM; service logs.',
  'product.console.f13':
    'Your own domain and brand: organisation logo, accent colour and mail domain.',
  'product.console.f14': 'Effective-access review, offboarding workflows and batch account tools.',
  'product.id.f1':
    'Single sign-on (OpenID Connect and OAuth 2.0 with PKCE) for the suite and your apps.',
  'product.id.f2':
    'Signing in unlocks the post-quantum encrypted vault across Drive, Mail, Photos, Notepads and Rooms — your key never leaves your device in plaintext.',
  'product.id.f3': 'Passkeys (WebAuthn) and TOTP MFA with recovery codes.',
  'product.id.f4':
    'Sign in with email, global @username or verified mobile number, and change your personal address while keeping the old one reserved as an alias.',
  'product.id.f5': 'App passwords for IMAP and clients that do not speak OIDC.',
  'product.id.f6': 'Sessions and devices: revoke one or all the others.',
  'product.id.f7': 'SAML federation with your IdP, and Sytue as a SAML IdP for other apps.',
  'product.id.f8': 'SCIM provisioning from your directory.',
  'product.id.f9': 'Invitations, email and SMS verification, and password recovery.',
  'product.id.f10': 'A profile for iPhone and Mac (.mobileconfig) in one tap.',
  'product.id.f11': 'Password policies and access rules set by the organisation.',
  'product.id.f12':
    'Self-service GDPR data export, self-service account deletion with a 30-day undo window, dynamic client registration (DCR) and standard discovery.',
  'product.erp.f1':
    'Twenty-four modules and thirty-six models in a single service and a single database.',
  'product.erp.f2':
    'The model catalogue is data: each module declares its fields, its states and its list columns.',
  'product.erp.f3': 'A new module is one JSON file — no DDL, no migration and no table lock.',
  'product.erp.f4':
    'One API for all thirty-six models, and one interface with saved views, Kanban boards, calendar view and custom columns.',
  'product.erp.f5':
    'Double-entry accounting with amounts in whole cents; not a single floating-point figure.',
  'product.erp.f6':
    'The database checks the balance when the transaction commits, not the application code.',
  'product.erp.f7':
    'Closed entries are immutable: they cannot be edited, deleted or given new lines, with accounting period close.',
  'product.erp.f8': 'One document, one entry: a retry or two open tabs cannot duplicate revenue.',
  'product.erp.f9':
    'Spanish and European invoicing: VERI*FACTU tamper-evident chaining, Facturae and UBL e-invoices, credit notes, PDF generation and email delivery.',
  'product.erp.f10':
    'Receivables, payables and reports: aging buckets, batch payment reminders, cashflow forecast, Norma 43 bank import, general ledger, trial balance, P&L and balance sheet.',
  'product.erp.f11':
    'Built-in Point of Sale (POS): catalogue, basket, barcode scanning, cash and card checkout, parked sales and cash-drawer closing count.',
  'product.erp.f12':
    'Per-module and per-action permissions, approval workflows, external connectors (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards and optional Sytue AI with confirmation.',
  'product.erp.f13':
    'Shared labels ship in all 26 languages, and an untranslated field stops the service from starting.',
  'product.erp.f14':
    'Index-backed listings: the first page of twenty thousand rows is served in under a millisecond.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Downloads — Sytue One European Office for desktop and mobile',
  'meta.downloads.description':
    'Download native Sytue One European office apps for macOS, Windows, Ubuntu, Linux, iOS and Android. The whole suite on your machine.',
  'downloads.overline': 'Apps',
  'downloads.h1': 'Sytue One on your machine',
  'downloads.intro':
    'Real desktop and mobile applications: they install, work 100% offline with no account required (connecting to Sytue is optional, with guided upload of local data), notify through your OS and open files straight from your machine.',
  'downloads.desktop.title': 'Desktop',
  'downloads.desktop.body':
    'Native applications drawn directly on your graphics card — no embedded browser, fast startup, signed automatic updates, interactive system widgets and full offline use.',
  'downloads.apps.title': 'Just what you need',
  'downloads.apps.body':
    'Sytue One brings the whole working day. If you only want the drive, Sytue Drive installs on its own.',
  'downloads.includes': 'Includes:',
  'downloads.mobile.title': 'Mobile',
  'downloads.mobile.body':
    'Native iOS and Android apps with offline mode, interactive home-screen widgets, system notifications, Apple Pencil and S Pen support, and adaptive layouts for tablets and foldables.',
  'downloads.selfhost.title': 'Is your organisation on its own domain?',
  'downloads.selfhost.body':
    'The native applications connect to sytue.eu. If your organisation runs its own installation, sign in with the browser on its domain: the suite works the same on the web.',
  'downloads.yourSystem': 'Your system',
  'downloads.signInToGet': 'Sign in to download',
  'downloads.direct': 'Download {format}',
  'downloads.checksums': 'Verify SHA-256 checksums',
  'downloads.store': 'View on {format}',
  'downloads.soon': 'Coming soon on {format}',
  'downloads.browser.text':
    'Prefer the browser? The whole suite works the same on the web, with nothing to install:',
  'downloads.browser.link': 'open Sytue One',
  'platform.macos.req': 'macOS 11 or later · Apple Silicon and Intel',
  'platform.windows.req': 'Windows 10 or later · 64-bit',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64-bit (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64-bit',
  'platform.ios.req': 'iOS 14 or later',
  'platform.android.req': 'Android 6.0 or later',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Every app in the suite is our own service, built on open, published protocols.',
  'footer.products': 'Products',
  'footer.resources': 'Resources',
  'footer.legal': 'Legal',
  'footer.suite': 'The suite',
  'footer.downloads': 'Download the apps',
  'footer.sales': 'Talk to sales',
  'footer.privacy': 'Privacy & GDPR',
  'footer.accessibility': 'Accessibility',
  'footer.openSource': 'Open source',
  'footer.legalNotice': 'Legal notice',
  'footer.terms': 'Terms',
  'footer.copyright':
    '© {year} Sytue · Data hosted in the EU (Scaleway fr-par / nl-ams · on-premise Madrid).',
  'footer.privacyNotice':
    'We do not sell your data or share it with third parties. We do not use it to profile you, for advertising, or to train or improve our services or anyone else’s. It is encrypted in transit and at rest, and only leaves our European infrastructure where strictly needed to bill you, to notify you while the app is closed (the push service sees only your device and the time, never the content) and in the integrations you enable, where the third party will ask your approval for the data it will use.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Page not found — Sytue One',
  'notFound.overline': 'Error 404',
  'notFound.title': 'We could not find this page',
  'notFound.body': 'The link may have changed. Head back home or explore the suite.',
  'notFound.home': 'Back to home',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Legal notice — Sytue One',
  'meta.legal.description':
    'Identification details of the owner of www.sytue.eu and of the Sytue One service: Sytue Projects, S.L.',
  'aviso.title': 'Legal notice',
  'aviso.intro':
    'In compliance with Article 10 of Spanish Law 34/2002 of 11 July on information society services and electronic commerce (LSSI), these are the identification details of the owner of this website and of the Sytue One service.',
  'aviso.review.body':
    'The registry details in this notice have been verified against the Companies Register. The rest of the text is under legal review and its wording may change without changing what it describes.',
  'aviso.owner.title': 'Owner',
  'aviso.owner.name': 'Company name',
  'aviso.owner.form': 'Legal form',
  'aviso.owner.formValue':
    'Single-member private limited company (sociedad limitada unipersonal) under Spanish law',
  'aviso.owner.nif': 'Tax ID (NIF)',
  'aviso.owner.address': 'Registered office',
  'aviso.owner.registry': 'Registry entry',
  'aviso.owner.registryValue':
    'Madrid Companies Register (Registro Mercantil de Madrid), section 8, sheet M-887153, entry 1',
  'aviso.owner.email': 'Email',
  'aviso.owner.web': 'Website',
  'aviso.scope.title': 'Purpose',
  'aviso.scope.body':
    'This website presents the Sytue One suite and gives access to its applications. Use of the service is governed by the Terms of Service, and the processing of personal data by the Privacy Policy, both linked in the footer of every page.',
  'aviso.ip.title': 'Intellectual and industrial property',
  'aviso.ip.body':
    'The contents of this site (texts, design, code, and the Sytue and Sytue One marks and logos) belong to Sytue Projects, S.L. or are used under licence. Third-party product names shown as compatibility references are trademarks of their owners.',
  'aviso.liability.title': 'Liability',
  'aviso.liability.body':
    'Sytue Projects, S.L. strives to keep this site available and up to date, without guaranteeing the absence of interruptions or errors. It is not responsible for the content of third-party sites it links to.',
  'aviso.law.title': 'Applicable law',
  'aviso.law.body':
    'This notice is governed by Spanish law. If you are a consumer, you keep the rights and jurisdiction granted to you by the law of your country of residence in the European Union.',
  'aviso.updated': 'Last updated: September 2026.',
  'meta.accessibility.title': 'Accessibility statement — Sytue One',
  'meta.accessibility.description':
    'How accessible the Sytue One suite and this website are, what we measure, what still falls short and how to tell us.',
  'a11y.title': 'Accessibility statement',
  'a11y.intro':
    'Sytue wants every person to be able to use Sytue One and this website, whatever assistive technology they rely on. This statement covers www.sytue.eu and the web applications of the suite.',
  'a11y.standard.title': 'Standard we work to',
  'a11y.standard.body':
    'We design and build against WCAG 2.1 level AA, the level referenced by the European standard EN 301 549 and by the European Accessibility Act (Directive (EU) 2019/882).',
  'a11y.status.title': 'Conformance status',
  'a11y.status.body':
    'Partially conformant: most of the suite meets the standard, and the parts listed below do not yet fully meet it. We have not commissioned an independent audit yet.',
  'a11y.measures.title': 'What we do to get there',
  'a11y.measures.design':
    'One design system for the whole suite: text colours checked for contrast, a visible focus ring on every control and keyboard operation of menus, dialogs and lists.',
  'a11y.measures.ci':
    'Automated accessibility audits (Lighthouse) run in the integration pipeline on every change to the public website.',
  'a11y.measures.system':
    'The interface follows your system settings: dark or light theme, reduced motion and text size, without any fixed pixel sizes on form fields.',
  'a11y.measures.text':
    'Every image, icon and empty state carries a text alternative, and every page declares its language so screen readers pronounce it correctly.',
  'a11y.limits.title': 'Known limitations',
  'a11y.limits.body':
    'The spreadsheet grid, the slide canvas and PDF annotation are complex editors that still need work to be fully operable with a keyboard and a screen reader. Documents and files uploaded by users are shown as they are and are not remediated by us.',
  'a11y.feedback.title': 'Tell us what is not working',
  'a11y.feedback.body':
    'If something in the suite or on this website is hard or impossible for you to use, write to us and we will look into it and get back to you:',
  'a11y.enforcement.title': 'If you are not satisfied',
  'a11y.enforcement.body':
    'If you have reported a barrier and are not satisfied with our answer, you can contact the authority responsible for accessibility in your country under the European Accessibility Act.',
  'a11y.updated':
    'This statement was written in September 2026 and is reviewed when the suite changes materially.',
  'meta.openSource.title': 'Open source — Sytue One',
  'meta.openSource.description':
    "Sytue builds almost everything from scratch, but doesn't reinvent what already works well. The open-source projects the suite relies on.",
  'oss.title': 'Open source',
  'oss.intro':
    "Sytue builds almost everything from scratch: mail, the editors, the calendar. But it doesn't reinvent what already works well. These are the open-source projects some pieces of the suite rely on.",
  'oss.livekit.body': 'Real-time audio and video for Sytue Rooms calls runs on LiveKit.',
  'oss.postgres.body':
    'Every service in the suite stores its data in PostgreSQL, one database per organisation.',
  'meta.privacy.title': 'Privacy & GDPR — Sytue One',
  'meta.privacy.description':
    'How Sytue One processes personal data: controller, data, legal bases, retention, processors, security, international transfers and your GDPR rights.',
  'legal.overline': 'Legal',
  'legal.updated': 'Last updated: July 2026.',
  'legal.review.title': 'Under legal review.',
  'privacy.title': 'Privacy & GDPR',
  'privacy.review.body':
    'This policy describes exactly how we process data today. The specific retention periods will be completed in the final version, reviewed by our legal team.',
  'privacy.controller.title': 'Data controller',
  'privacy.controller.body':
    'Sytue Projects, S.L. (Spanish tax ID B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spain; registered with the Madrid Companies Register, section 8, sheet M-887153), as the provider of the Sytue One suite, is the controller for the data of the service’s accounts and organisations. Data protection contact:',
  'privacy.data.title': 'What data we process',
  'privacy.data.account.label': 'Account data:',
  'privacy.data.account.body':
    'name, email address and organisation, managed by Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Your organisation’s content:',
  'privacy.data.content.body':
    'mail, files, documents, calendar and messages that your organisation hosts in the suite. That content belongs to your organisation.',
  'privacy.data.technical.label': 'Technical operating data:',
  'privacy.data.technical.body':
    'access logs and connection data needed for security, abuse prevention and running the service.',
  'privacy.data.note':
    'We do not sell data or use it for advertising. Sytue’s managed infrastructure and storage are in the European Union (Scaleway, fr-par and nl-ams regions, and an on-premise zone in Madrid), with encryption in transit (TLS 1.3) and at rest. Connections to external services send the data you authorize to their provider, subject to that provider’s location and terms.',
  'privacy.basis.title': 'Legal basis',
  'privacy.basis.body':
    'Processing relies on the legal bases in Article 6 GDPR: performance of the service contract with your organisation, our legitimate interest in security and abuse prevention, compliance with legal obligations and, where expressly requested, your consent. The detail basis by basis, processing by processing, will be part of the final text.',
  'privacy.retention.title': 'Retention',
  'privacy.retention.body':
    'We keep account data and content for as long as your organisation keeps the service active. When an account or organisation is closed, the data is deleted or anonymised within a reasonable period, except for what we must keep by law (invoicing, for example). Technical operating logs are purged periodically. The specific periods per category are set out in the final version. Content reports are kept while they are open and deleted twelve months after they are resolved.',
  'privacy.processors.title': 'Processors and sub-processors',
  'privacy.processors.body':
    'Our infrastructure provider is Scaleway (fr-par and nl-ams regions), acting as a processor and operating exclusively within the European Union; we also operate an on-premise zone in Madrid (Spain) on our own premises. For subscription payments we rely on Mollie B.V. (Netherlands), which processes only the data needed for the payment. To send the text message with the code that verifies the mobile number when an account is created, we rely on Sweego (Mindbaz SAS, France), which receives only that number and the code. We use no sub-processors outside the EEA. The list of sub-processors will be published and kept up to date, with advance notice of any addition.',
  'privacy.security.title': 'Security',
  'privacy.security.body':
    'We apply technical and organisational measures in line with the GDPR: encryption in transit (TLS 1.3) and at rest, isolation between organisations (multi-tenant with row-level security), strong authentication (MFA/WebAuthn), access logging and least privilege. No system is infallible: should a breach affect you, we will notify you within the periods set by the Regulation.',
  'privacy.cookies.title': 'Cookies',
  'privacy.cookies.body':
    'We use only technical cookies required for single sign-on and session security. We use no advertising or third-party tracking cookies, so there is no consent wall for tracking.',
  'privacy.transfers.title': 'International transfers',
  'privacy.transfers.body':
    'Processing and hosting managed by Sytue take place in European Union regions. External connections enabled by the user send authorized data to their provider; its location depends on that provider and its configuration. Notifications sent while the app or browser is closed may also use external services. The device’s push service (Google, Mozilla or Apple, depending on your browser or phone) sees an anonymous identifier for your device and the time of each notification — never the content, which travels encrypted end to end, and on iOS is sent empty. You can turn notifications off, and then not even that leaves.',
  'privacy.rights.title': 'Your rights',
  'privacy.rights.body1':
    'The GDPR grants you the rights of access, rectification, erasure, objection, restriction of processing and portability. You can exercise them by writing to',
  'privacy.rights.body2':
    '; we reply within the periods set by the Regulation. You also have the right to lodge a complaint with',
  'privacy.rights.authority': 'your supervisory authority',
  'privacy.dpo.title': 'Data protection officer (DPO)',
  'privacy.dpo.body': 'For any data protection query, or to reach our data protection officer:',
  'privacy.minors.title': 'Minors',
  'privacy.minors.body':
    'Sytue One is a service for organisations and their professional users; it is not aimed at minors and we do not knowingly collect data from minors.',
  'privacy.changes.title': 'Changes to this policy',
  'privacy.changes.body':
    'If we update this policy we will change the “last updated” date and, where the changes are material, we will tell you through the service channels before they take effect.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Terms of service — Sytue One',
  'meta.terms.description':
    'Terms of service for Sytue One: provider, scope, accounts and organisations, acceptable use, availability, your data, intellectual property and applicable law.',
  'terms.title': 'Terms of service',
  'terms.review.body':
    'These terms describe the service and its use exactly as it works today. The specific contractual clauses (service level, liability and jurisdiction) will be completed in the final version, reviewed by our legal team.',
  'terms.provider.title': 'Who provides the service',
  'terms.provider.body':
    'Sytue One is provided by Sytue Projects, S.L. (Spanish tax ID B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Spain; registered with the Madrid Companies Register, section 8, sheet M-887153) from infrastructure located exclusively in the European Union (Scaleway, fr-par and nl-ams regions, and an on-premise zone in Madrid), and is governed by EU law.',
  'terms.scope.title': 'Scope of the service',
  'terms.scope.body':
    'Sytue One is a productivity suite for organisations: identity (Sytue ID), mail, files, documents, calendar, contacts and messaging with video calls. The service is contracted per organisation.',
  'terms.accounts.title': 'Accounts and organisations',
  'terms.accounts.body':
    'Each organisation manages its users, groups and permissions through Sytue ID (SSO + MFA). The organisation’s administrators are responsible for adding and removing users and for the use their users make of the service.',
  'terms.use.title': 'Acceptable use',
  'terms.use.body':
    'You agree to use the service lawfully and not to use it for unlawful activity, spam, malware distribution, infringement of third-party rights or any use that compromises the security or availability of the service for other organisations.',
  'terms.availability.title': 'Availability and support',
  'terms.availability.body1':
    'We work to offer high availability and carry out maintenance and improvements continuously. Specific service level commitments (SLA), where they apply to your plan, are set out in the service agreement. Support is handled through',
  'terms.data.title': 'Your data',
  'terms.data.body1':
    'The content your organisation hosts in the suite belongs to your organisation. It is built on open standards (OIDC, JMAP, CalDAV, CardDAV, WebDAV), so your data stays portable and you can take it with you. The processing of personal data is described on the page',
  'terms.ip.title': 'Intellectual property',
  'terms.ip.body':
    'The Sytue One software is original work by Sytue and is protected by the corresponding intellectual property rights. You keep ownership of the content your organisation hosts in the suite; we only process it in order to provide the service.',
  'terms.liability.title': 'Liability',
  'terms.liability.body':
    'We put every effort into a reliable and secure service. The applicable warranties and limitations of liability are set out in the service agreement; nothing in these terms excludes liabilities that the law does not allow to be excluded.',
  'terms.contact.title': 'Contracting and contact',
  'terms.contact.body1':
    'For contracting terms, pricing per organisation or any question about the service, write to',
  'terms.changes.title': 'Changes',
  'terms.changes.body':
    'We may update these terms to reflect changes in the service or in the law. Where the changes are material, we will tell you through the service channels before they take effect, updating the “last updated” date.',
  'terms.law.title': 'Applicable law',
  'terms.law.body':
    'The service is governed by European Union law and by the law of the provider’s country. The specific jurisdiction for dispute resolution is set in the final text. Regardless of that, you keep your right to lodge a complaint with your data protection supervisory authority.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: the sovereign European office and productivity suite. Documents, spreadsheets, slides, PDF, mail, files, calendar and video calls, 100% in the EU.',
  'seo.org.slogan': 'Your European office, sovereign and complete.',
  'seo.website.alternateName': 'Sytue One — European Office Suite',
  'seo.office.appName': 'Sytue One — European Office',
  'seo.software.description':
    'Sovereign European office and productivity suite: documents (Docus), spreadsheets (Calcus), slides (Diapos), PDF (CertiPDF), mail (JMAP), files (WebDAV), calendar (CalDAV) and video calls, 100% in the EU.',
  'seo.software.keywords':
    'European office suite, sovereign office, EU office software, word processor, spreadsheets, presentations, PDF editor, GDPR, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Single sign-on (SSO) + MFA/WebAuthn',
  'seo.software.f2':
    'Documents, spreadsheets, slides, PDF, mail, files, calendar, contacts and video calls',
  'seo.software.f3': 'Native office engine with ODF, OOXML (DOCX, XLSX, PPTX) and PDF support',
  'seo.software.f4': 'Data 100% in the EU (Scaleway fr-par, nl-ams and Madrid on-premise)',
  'seo.offer.description': 'Full suite per user and month, with shared storage.',
  'seo.downloads.description':
    'Native Sytue One European office suite apps for desktop (macOS, Windows, Ubuntu, Linux) and mobile (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Free',
  'home.pricing.personal.freeStorage': '5 GB, for one person',
  'home.pricing.personal.freeBody':
    'Mail, files, photos, documents, calendar, contacts, notes and rooms. No card and no time limit.',
  'home.pricing.personal.note':
    'Your organisation is your email: no organisation administration, ERP or Dashboards, and everything else, including Sytue Admin for your integrations and migrations.',
  'home.pricing.personal.cta': 'Create a free account',
  'grid.orgOnly': 'Organisations only',
  'grid.enDesarrollo': 'In development',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB per user',
  'home.pricing.paidBody':
    'For organisations, and also for a single person. The whole suite, with Sytue ERP, Sytue Dashboards and Sytue Admin to run your organisation.',
  'home.pricing.thirdParty':
    'Every plan lets you connect your own storage: Google Drive, Microsoft OneDrive, an S3 bucket (Scaleway, OVH, Hetzner, Wasabi, MinIO), a WebDAV server such as Nextcloud or Internxt, or your NAS on your own premises —no open ports, through a Sytue tunnel—. Backups and recovery of the data stored in connected storage are the responsibility of the customer (you), and Sytue® is released from any liability for data loss in storage connected to Sytue®.',
  'home.pricing.soon': 'Coming soon',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB per user',
  'home.pricing.enterprise.support': 'With Premium Support.',
  'home.pricing.education': 'Educational institutions: 50% off Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'European office',
  'home.office.title': 'The European office suite, built from scratch',
  'home.office.body':
    'Docus, Calcus, Diapos and CertiPDF run on Sytue’s own office engine — not a third-party wrapper — with native support for DOCX, XLSX, PPTX, ODF and PDF, in the browser and in native desktop apps.',
  'home.office.cta': 'Explore Sytue’s European office suite',
  'productPage.officeSuite.title': 'Part of Sytue’s European office suite',
  'productPage.officeSuite.body':
    'Documents, spreadsheets, presentations and PDFs share the same European office engine, Drive storage and real-time collaboration.',
  'productPage.officeSuite.link': 'See the full European office suite',
  'meta.office.title': 'European Office Suite — Sytue One (100% EU Office)',
  'meta.office.description':
    'European office suite built from scratch in the EU: Docus, Calcus, Diapos and CertiPDF for Word, Excel, PowerPoint, ODF and PDF. Free plan & native apps.',
  'office.overline': 'European office',
  'office.h1': 'The European office suite built from scratch in the EU',
  'office.intro':
    'Documents, spreadsheets, presentations and PDFs in one sovereign European office suite, integrated with mail, cloud files, calendar and video calls. Open and save Word, Excel, PowerPoint and OpenDocument files from the browser or native desktop and mobile apps.',
  'office.note': 'Free personal plan (5 GB, no card). Own office engine. 100% EU infrastructure.',
  'office.apps.title': 'Four office editors and a complete workplace',
  'office.apps.subtitle':
    'Every editor is written from scratch by Sytue and saves automatically to your European Drive, with version history and real-time co-editing.',
  'office.apps.docs.summary':
    'Word processor with styles, tables, references, mail merge, track changes and export to DOCX, ODT and PDF.',
  'office.apps.sheets.summary':
    'Spreadsheets with formulas, pivot tables, charts, Solver, macros and full compatibility with XLSX, ODS and PDF.',
  'office.apps.slides.summary':
    'Presentations with organisation themes, SmartArt, presenter view and export to PPTX, ODP and PDF.',
  'office.apps.pdf.summary':
    'Native PDF viewer and editor: annotations, forms, digital signatures, permanent redaction and page management.',
  'office.connected.title': 'The rest of the office, integrated out of the box',
  'office.compat.title': 'Open formats and real office compatibility',
  'office.compat.subtitle':
    'Work smoothly with Microsoft Office and OpenDocument files without giving up European data sovereignty or open standards.',
  'office.compat.colApp': 'Application',
  'office.compat.colRole': 'Office function',
  'office.compat.colFormats': 'Compatible formats and standards',
  'office.compat.docsRole': 'Text documents',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Spreadsheets',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Presentations',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'PDF documents',
  'office.compat.pdfFormats': 'PDF (ISO 32000), forms, annotations, signatures, redaction',
  'office.compat.suiteRole': 'Mail, files, calendar and contacts',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migration from Microsoft 365 and Google Workspace',
  'office.pillars.title': 'Why choose Sytue as your European office',
  'office.pillars.engine.title': 'Own European office engine',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos and CertiPDF are original software written from scratch in the EU by Sytue Projects, S.L. — not a rebranded wrapper or fork of third-party engines.',
  'office.pillars.eu.title': '100% hosted in the European Union',
  'office.pillars.eu.body':
    'All data stays in Scaleway European regions (Paris and Amsterdam) and our on-premise zone in Madrid, under GDPR, with no sub-processors outside the EEA and no advertising profiles.',
  'office.pillars.native.title': 'Web and real native apps',
  'office.pillars.native.body':
    'Work from any browser or install the native desktop apps for Windows, macOS, Ubuntu and Linux and mobile apps for iOS and Android — fast startup with no embedded browser.',
  'office.pillars.migration.title': 'Assisted migration and own storage',
  'office.pillars.migration.body':
    'Bring mail, files, calendars and contacts from Microsoft 365 or Google Workspace, or connect Google Drive, OneDrive, Nextcloud, an S3 bucket or a local NAS.',
  'office.faq.title': 'Frequently asked questions about Sytue’s European office',
  'office.faq.q1': 'What does Sytue One’s European office suite include?',
  'office.faq.a1':
    'Sytue One combines four office editors written from scratch — Sytue Docus (documents), Sytue Calcus (spreadsheets), Sytue Diapos (presentations) and Sytue CertiPDF (PDF) — together with Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms (chat and video calls) and Sytue ID under a single sign-in.',
  'office.faq.q2':
    'Is it compatible with Microsoft Office (Word, Excel, PowerPoint) and OpenDocument?',
  'office.faq.a2':
    'Yes. Docus, Calcus and Diapos open, edit and export both Microsoft Office formats (DOCX, XLSX, PPTX) and OpenDocument formats (ODT, ODS, ODP), as well as PDF. CertiPDF handles standard ISO 32000 PDF documents natively.',
  'office.faq.q3': 'Is this European office free or how much does it cost?',
  'office.faq.a3':
    'There is a permanent free plan for one person with 5 GB of storage, no credit card and no time limit. For organisations and larger storage pools, Pro is €5 per user per month (200 GB per user, 50% off for educational institutions) and Enterprise is €25 per user per month (1 TB per user), excluding VAT.',
  'office.faq.q4': 'How is Sytue’s office engine different from other European suites?',
  'office.faq.a4':
    'Sytue does not rebrand or fork third-party office engines. Every editor — Docus, Calcus, Diapos and CertiPDF — and every service in the suite is original European software built on open protocols and open file formats.',
  'office.faq.q5': 'Where are documents stored and how does Sytue comply with GDPR?',
  'office.faq.a5':
    'All managed infrastructure and storage run exclusively in the European Union: Scaleway regions in Paris (fr-par) and Amsterdam (nl-ams) plus an on-premise zone in Madrid (Spain). Data is encrypted in transit (TLS 1.3) and at rest, never sold, never used for advertising and never used to train AI models.',
  'office.faq.q6': 'Does it work in the browser and as desktop apps on Windows, macOS and Linux?',
  'office.faq.a6':
    'Yes. The full office suite works in any modern browser with real-time collaboration, and also offers native desktop installers for Windows, macOS, Ubuntu/Debian and Linux plus mobile apps for iOS and Android.',
  'office.faq.q7': 'How can an organisation migrate from Microsoft 365 or Google Workspace?',
  'office.faq.a7':
    'Sytue Admin includes migration tools to bring mail, files, calendars and contacts from Microsoft 365 or Google Workspace, and every plan also allows connecting existing Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 or local NAS storage.',
};
