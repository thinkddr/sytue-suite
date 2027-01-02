// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

import AppIntents
import Foundation
import SwiftUI
import WidgetKit

struct SytueWidgetConfiguration {
    let bundle: String
    let product: String
    let name: String
    let group: String
    let scheme: String
    let actions: [String: URL]
    // Vacía en el producto principal del binario. En Sytue One (las tiendas de Apple), la
    // clave del producto de una sección que lleva dentro (Docus, Notes…).
    let section: String

    init(bundle source: Bundle = .main) {
        let metadata = source.infoDictionary ?? [:]
        bundle = metadata["SytueWidgetBundle"] as? String ?? ""
        product = metadata["SytueWidgetProduct"] as? String ?? ""
        name = metadata["CFBundleDisplayName"] as? String ?? "Sytue"
        group = metadata["SytueWidgetGroup"] as? String ?? ""
        scheme = metadata["SytueWidgetScheme"] as? String ?? ""
        actions = SytueWidgetActions.routes(product: product, scheme: scheme,
                                          declared: metadata["SytueWidgetActions"] as? [String] ?? [])
        section = ""
    }

    // Una sección del conjunto, de `SytueWidgetSecciones` (tools/generar-xcode): el paquete y el
    // grupo son los del binario; el producto, el esquema, el nombre y las acciones, los de
    // la sección. Una que no esté en el Info.plist firmado no tiene rutas ni datos.
    init(section key: String, bundle source: Bundle = .main) {
        let metadata = source.infoDictionary ?? [:]
        let entries = metadata["SytueWidgetSecciones"] as? [[String: Any]] ?? []
        let entry = entries.first { $0["product"] as? String == key } ?? [:]
        bundle = metadata["SytueWidgetBundle"] as? String ?? ""
        group = metadata["SytueWidgetGroup"] as? String ?? ""
        product = key
        section = key
        name = entry["name"] as? String ?? "Sytue"
        scheme = entry["scheme"] as? String ?? ""
        actions = SytueWidgetActions.routes(product: product, scheme: scheme,
                                          declared: entry["actions"] as? [String] ?? [])
    }

    var isSection: Bool { !section.isEmpty }

    // El `kind` del widget de resumen: el de siempre en el producto principal y, en una
    // sección, con su clave detrás (`eu.sytue.one.widgets.notes`). El de una acción lleva
    // además la acción (`eu.sytue.one.widgets.notes.create`).
    var kind: String { bundle + ".widgets" + (isSection ? "." + section : "") }

    // La acción rápida de la sección (crear, añadir), si declara una: cada producto tiene
    // como mucho una (SytueWidgetActions.allowed).
    var quickAction: String? { SytueWidgetActions.order.first { $0 != "open" && actions[$0] != nil } }

    var descriptionKey: String { "app." + product + ".description" }

    // La app tiene alguna acción rápida (crear, redactar, añadir) además de «Abrir».
    var hasQuickActions: Bool { actions.keys.contains { $0 != "open" } }

    var brandColor: Color { SytueWidgetPalette.brand(for: product) }

    // A dónde lleva una fila: su elemento dentro de esta app (SytueWidgetActions.route).
    func route(for item: SytueWidgetItem) -> URL? {
        SytueWidgetActions.route(of: item, product: product, scheme: scheme)
    }

    // A dónde lleva un día de la rejilla del mes (C6): ese día en Calendar, con la misma
    // ruta que escribe Go para el día de un evento (`/?date=AAAA-MM-DD`, calendario.
    // FechaDelEnlace) y el mismo esquema firmado que las filas.
    func dayRoute(year: Int, month: Int, day: Int) -> URL? {
        let route = String(format: "/?date=%04ld-%02ld-%02ld", year, month, day)
        guard product == "calendar", scheme == "sytue-" + product,
              SytueWidgetSnapshot.isValidRoute(route) else { return nil }
        return URL(string: scheme + ":" + route)
    }

    // Abrir la app desde el fondo del widget: Calendar, en el día de `date`.
    func openRoute(at date: Date) -> URL? {
        guard let open = actions["open"] else { return nil }
        let day = Calendar(identifier: .gregorian).dateComponents([.year, .month, .day], from: date)
        guard let y = day.year, let m = day.month, let d = day.day else { return open }
        return dayRoute(year: y, month: m, day: d) ?? open
    }

    var productSymbol: String { SytueWidgetPalette.symbol(for: product) }

    private var directory: URL? {
        guard !group.isEmpty else { return nil }
        return FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: group)?.appendingPathComponent("sytue")
    }

    func reading(at date: Date) -> SytueWidgetReading {
        guard let directory else { return .hidden }
        return SytueWidgetSnapshots.reading(directory: directory, bundle: bundle,
                                            product: product, section: section, now: Int64(date.timeIntervalSince1970))
    }

    // La casilla pulsada (ADR 0096): se apunta en la cola que toma la app.
    func complete(_ ref: String) {
        guard let directory else { return }
        SytueWidgetQueue.enqueue(directory: directory, bundle: bundle, product: product, section: section,
                                 ref: ref, action: "complete", now: Int64(Date().timeIntervalSince1970))
    }

    // Las tareas ya pedidas, que salen hechas hasta que la app publique.
    func pending(for snapshot: SytueWidgetSnapshot) -> Set<String> {
        guard let directory else { return [] }
        return Set(SytueWidgetQueue.queued(directory: directory, bundle: bundle, section: section,
                                           generation: snapshot.generation).map(\.ref))
    }

    // El lienzo que la app pintó con Fyne para este snapshot y esta familia, si vale; y, de
    // paso, cuánto mide de verdad, para que pinte el siguiente a su tamaño. Solo donde sus
    // zonas se pueden pulsar (SytueCanvasView).
    func canvas(for snapshot: SytueWidgetSnapshot, context: TimelineProviderContext, now: Date) -> SytueWidgetCanvas? {
        guard #available(iOSApplicationExtension 17.0, macOSApplicationExtension 14.0, *), let directory else { return nil }
        let family: String
        switch context.family {
        case .systemSmall: family = "small"
        case .systemMedium: family = "medium"
        case .systemLarge: family = "large"
        case .systemExtraLarge: family = "extraLarge"
        default: return nil // la pantalla de bloqueo, en nativo
        }
        // La extensión no sabe la densidad de la pantalla al pedir la línea de tiempo.
        #if os(iOS)
        let scale = 3.0
        #else
        let scale = 2.0
        #endif
        SytueWidgetCanvases.request(.init(family: family, width: context.displaySize.width.rounded(),
                                          height: context.displaySize.height.rounded(), scale: scale),
                                    directory: directory, bundle: bundle, section: section)
        return SytueWidgetCanvases.load(directory: directory, bundle: bundle, section: section, snapshot: snapshot,
                                        family: family, declared: Set(actions.keys), now: Int64(now.timeIntervalSince1970))
    }
}

// Completar una tarea sin abrir la app (ADR 0096). Corre en la extensión, que no tiene ni
// red ni sesión: APUNTA la petición y WidgetKit vuelve a pedir la línea de tiempo, que
// pinta la tarea hecha. La hace la app la próxima vez que corra.
@available(iOSApplicationExtension 17.0, macOSApplicationExtension 14.0, *)
struct SytueCompleteIntent: AppIntent {
    static let title: LocalizedStringResource = "widgets.complete"
    static let isDiscoverable = false

    @Parameter(title: "widgets.complete") var ref: String
    @Parameter(title: "widgets.complete") var section: String

    init() {}

    init(ref: String, section: String) {
        self.ref = ref
        self.section = section
    }

    func perform() async throws -> some IntentResult {
        // Los parámetros vuelven del sistema: enqueue los comprueba contra el snapshot.
        (section.isEmpty ? SytueWidgetConfiguration() : SytueWidgetConfiguration(section: section)).complete(ref)
        return .result()
    }
}

private enum SytueWidgetPalette {
    static func brand(for product: String) -> Color {
        switch product {
        case "calendar": return Color(red: 0.584, green: 0.231, blue: 0.906) // #953be7
        case "mail":     return Color(red: 0.863, green: 0.204, blue: 0.314) // #dc3450
        case "drive":    return Color(red: 0.086, green: 0.451, blue: 0.302) // #16734d
        case "notes":    return Color(red: 0.710, green: 0.525, blue: 0.059) // #b5860f
        case "rooms":    return Color(red: 0.263, green: 0.220, blue: 0.792) // #4338ca
        case "contacts": return Color(red: 0.055, green: 0.455, blue: 0.565) // #0e7490
        case "docs":     return Color(red: 0.161, green: 0.408, blue: 0.925) // #2968ec
        case "sheets":   return Color(red: 0.302, green: 0.486, blue: 0.059) // #4d7c0f
        case "slides":   return Color(red: 0.690, green: 0.325, blue: 0.129) // #b05321
        case "pdf":      return Color(red: 0.847, green: 0.231, blue: 0.208) // #d83b35
        case "bases":    return Color(red: 0.541, green: 0.294, blue: 0.165) // #8a4b2a
        case "erp":      return Color(red: 0.706, green: 0.325, blue: 0.035) // #b45309
        case "photos":   return Color(red: 0.184, green: 0.541, blue: 0.165) // #2f8a2a
        case "cast":     return Color(red: 0.624, green: 0.071, blue: 0.224) // #9f1239
        default:         return Color(red: 0.761, green: 0.255, blue: 0.047) // #c2410c
        }
    }

    static func symbol(for product: String) -> String {
        switch product {
        case "calendar": return "calendar"
        case "mail":     return "envelope.fill"
        case "drive":    return "externaldrive.fill"
        case "notes":    return "note.text"
        case "rooms":    return "bubble.left.and.bubble.right.fill"
        case "contacts": return "person.crop.circle.fill"
        case "docs":     return "doc.text.fill"
        case "sheets":   return "tablecells.fill"
        case "slides":   return "play.rectangle.fill"
        case "pdf":      return "signature"
        case "bases":    return "tablecells"
        case "erp":      return "briefcase.fill"
        case "photos":   return "photo.on.rectangle.angled"
        case "cast":     return "play.tv.fill"
        default:         return "square.grid.2x2.fill"
        }
    }

    // H2: la app de una fila de actividad de One, por el nombre que manda Go en la insignia
    // («Mail», «Notepads»…), con el mismo símbolo que su propio widget. Otra, la rejilla.
    private static let appProducts: [String: String] = [
        "mail": "mail", "calendar": "calendar", "drive": "drive", "notepads": "notes", "docus": "docs",
        "calcus": "sheets", "diapos": "slides", "certipdf": "pdf", "photos": "photos", "bases": "bases",
        "erp": "erp", "contacts": "contacts", "rooms": "rooms", "cast": "cast",
    ]

    static func symbol(forApp name: String) -> String {
        symbol(for: appProducts[name.lowercased()] ?? "")
    }

    // K1, K2, K7: lo que está en directo (#dc2626).
    static let live = Color(red: 0.863, green: 0.149, blue: 0.149)
    // P3: el corazón de una foto favorita (#e11d48).
    static let favorite = Color(red: 0.882, green: 0.114, blue: 0.282)

    static func color(hex: String, fallback: Color) -> Color {
        guard SytueWidgetSnapshot.isHexColor(hex),
              let rgb = UInt32(hex.dropFirst(), radix: 16) else { return fallback }
        let r = Double((rgb >> 16) & 0xff) / 255.0
        let g = Double((rgb >> 8) & 0xff) / 255.0
        let b = Double(rgb & 0xff) / 255.0
        return Color(red: r, green: g, blue: b)
    }
}

private enum SytueWidgetDates {
    private static func format(_ date: Date, template: String) -> String {
        let formatter = DateFormatter()
        formatter.locale = .autoupdatingCurrent
        formatter.setLocalizedDateFormatFromTemplate(template)
        return formatter.string(from: date)
    }

    // La hora en el formato del teléfono (12 o 24 h).
    static func time(_ date: Date) -> String {
        let formatter = DateFormatter()
        formatter.locale = .autoupdatingCurrent
        formatter.dateStyle = .none
        formatter.timeStyle = .short
        return formatter.string(from: date)
    }

    static func monthTitle(for date: Date) -> String {
        format(date, template: "MMMM").localizedUppercase
    }

    static func weekdayTitle(for date: Date) -> String {
        format(date, template: "EEEE").localizedUppercase
    }

    // El día entero para VoiceOver: «martes, 29 de diciembre».
    static func spokenDay(_ date: Date) -> String {
        format(date, template: "EEEEdMMMM")
    }

    static func spokenDay(year: Int, month: Int, day: Int) -> String {
        Calendar(identifier: .gregorian).date(from: DateComponents(year: year, month: month, day: day)).map(spokenDay) ?? "\(day)"
    }

    static func shortDayHeader(for date: Date) -> String {
        format(date, template: "EEEEdMMM")
    }

    // Cuántos días de calendario van de `reference` a `date`: 0 hoy, 1 mañana, -1 ayer.
    private static func dayOffset(_ date: Date, from reference: Date, calendar: Calendar) -> Int {
        calendar.dateComponents([.day], from: calendar.startOfDay(for: reference),
                                to: calendar.startOfDay(for: date)).day ?? 0
    }

    // El día de un evento de día completo, que es FLOTANTE (medianoche UTC, como lee
    // SytueWidgetTimeline.allDayEnd): ese mismo día, en la zona del teléfono.
    private static func floatingDay(_ epoch: Int64, calendar: Calendar) -> Date {
        let instant = Date(timeIntervalSince1970: TimeInterval(epoch))
        var utc = Calendar(identifier: .gregorian)
        guard let zone = TimeZone(identifier: "UTC") else { return instant }
        utc.timeZone = zone
        let day = utc.dateComponents([.year, .month, .day], from: instant)
        return calendar.date(from: DateComponents(year: day.year, month: day.month, day: day.day)) ?? instant
    }

    // C4: el día relativo de lo que no es hoy: «Mañana», el día de la semana abreviado en
    // los seis siguientes («mié») y, más lejos, la fecha («6 dic»).
    private static func relativeDay(_ date: Date, offset: Int) -> String {
        if offset == 1 { return NSLocalizedString("widgets.tomorrow", comment: "") }
        return format(date, template: offset > 1 && offset <= 6 ? "EEE" : "dMMM")
    }

    // Cuándo es un evento, en el formato del teléfono: hoy, la hora («10:00–11:00»); en los
    // seis días siguientes, el día relativo y la hora («Mañana 10:00», «mié 10:00», C4); más
    // lejos, la fecha y la hora. Uno de día completo dice «Todo el día» si es hoy o ya empezó
    // (C7, H3) y, si no, su día relativo.
    static func itemTime(startAt: Int64, endAt: Int64, isAllDay: Bool, reference: Date) -> String {
        guard startAt > 0 else { return "" }
        let calendar = Calendar.autoupdatingCurrent
        if isAllDay {
            let day = floatingDay(startAt, calendar: calendar)
            let offset = dayOffset(day, from: reference, calendar: calendar)
            return offset <= 0 ? NSLocalizedString("widgets.allDay", comment: "") : relativeDay(day, offset: offset)
        }
        let start = Date(timeIntervalSince1970: TimeInterval(startAt))
        let offset = dayOffset(start, from: reference, calendar: calendar)
        if offset == 0 {
            if endAt > startAt {
                let end = Date(timeIntervalSince1970: TimeInterval(endAt))
                if calendar.isDate(end, inSameDayAs: start) {
                    return time(start) + "–" + time(end)
                }
            }
            return time(start)
        }
        if offset >= 1 && offset <= 6 {
            return relativeDay(start, offset: offset) + " " + time(start)
        }
        return format(start, template: "dMMMjm")
    }

    // La fecha de una fila: la hora si es de hoy y, si no, el día («6 dic»; P2).
    static func compactTimestamp(_ epoch: Int64, reference: Date) -> String {
        guard epoch > 0 else { return "" }
        let date = Date(timeIntervalSince1970: TimeInterval(epoch))
        return Calendar.autoupdatingCurrent.isDate(date, inSameDayAs: reference) ? time(date) : format(date, template: "dMMM")
    }

    // Cuándo es una fila que no es de Calendar: su hora o su fecha y, si solo tiene día (el
    // vencimiento de una tarea de ERP), «Hoy», «Mañana» o el día.
    static func rowTime(_ item: SytueWidgetItem, reference: Date) -> String {
        guard item.isAllDay, item.startAt > 0 else { return compactTimestamp(item.startAt, reference: reference) }
        let calendar = Calendar.autoupdatingCurrent
        let day = floatingDay(item.startAt, calendar: calendar)
        let offset = dayOffset(day, from: reference, calendar: calendar)
        return offset == 0 ? NSLocalizedString("widgets.today", comment: "") : relativeDay(day, offset: offset)
    }

    // «hace 2 h» (K5, H2 y el «Actualizado hace X»). Lo que llega del futuro (un reloj
    // adelantado) es «ahora».
    static func relative(_ date: Date, to reference: Date) -> String {
        let formatter = RelativeDateTimeFormatter()
        formatter.dateTimeStyle = .named
        formatter.unitsStyle = .short
        return formatter.localizedString(for: min(date, reference), relativeTo: reference)
    }

    static func relative(epoch: Int64, to reference: Date) -> String {
        epoch > 0 ? relative(Date(timeIntervalSince1970: TimeInterval(epoch)), to: reference) : ""
    }

    // C3, H5: un evento con hora que ya empezó y aún no ha terminado.
    static func isOngoing(_ item: SytueWidgetItem, at date: Date) -> Bool {
        let now = Int64(date.timeIntervalSince1970)
        return !item.isAllDay && item.startAt > 0 && item.startAt <= now && now < item.endAt
    }

    // Lo transcurrido de un evento en curso, de 0 a 1 (la barrita de C3).
    static func progress(_ item: SytueWidgetItem, at date: Date) -> Double {
        let span = Double(item.endAt - item.startAt)
        guard span > 0 else { return 0 }
        return min(1, max(0, (date.timeIntervalSince1970 - Double(item.startAt)) / span))
    }

    // C5: el inicio de un evento con hora que empieza en menos de una hora (la cuenta atrás
    // viva, que el reloj del sistema actualiza sin entradas nuevas).
    static func soonStart(_ item: SytueWidgetItem, at date: Date) -> Date? {
        guard !item.isAllDay, item.startAt > 0 else { return nil }
        let start = Date(timeIntervalSince1970: TimeInterval(item.startAt))
        let left = start.timeIntervalSince(date)
        return left > 0 && left < 3600 ? start : nil
    }

    // C5: el siguiente evento, el primero con hora que aún no ha empezado.
    static func nextIndex(in items: [SytueWidgetItem], at date: Date) -> Int? {
        let now = Int64(date.timeIntervalSince1970)
        return items.firstIndex { !$0.isAllDay && $0.startAt > now }
    }

    // C8: el siguiente evento si es de hoy (la esfera redonda de la pantalla de bloqueo).
    static func nextToday(in items: [SytueWidgetItem], at date: Date) -> SytueWidgetItem? {
        guard let index = nextIndex(in: items, at: date) else { return nil }
        let start = Date(timeIntervalSince1970: TimeInterval(items[index].startAt))
        return Calendar.autoupdatingCurrent.isDate(start, inSameDayAs: date) ? items[index] : nil
    }

    // C8: el evento que enseña la pantalla de bloqueo: el que está en curso, si no el
    // siguiente y, si no, el primero (uno de día completo).
    static func featured(in items: [SytueWidgetItem], at date: Date) -> SytueWidgetItem? {
        if let ongoing = items.first(where: { isOngoing($0, at: date) }) { return ongoing }
        if let index = nextIndex(in: items, at: date) { return items[index] }
        return items.first
    }

    // H6: el saludo de One según la hora (hub.MomentoDelDia): de 5 a 12, mañana; de 12 a
    // 20, tarde; el resto, noche.
    static func greetingKey(for date: Date) -> String {
        let hour = Calendar.autoupdatingCurrent.component(.hour, from: date)
        if hour >= 5 && hour < 12 { return "widgets.greetingMorning" }
        if hour >= 12 && hour < 20 { return "widgets.greetingAfternoon" }
        return "widgets.greetingEvening"
    }

    struct MonthLayout {
        let year: Int
        let month: Int
        let todayDay: Int
        let weekdayHeaders: [String]
        let weeks: [[Int]]
        // C2: las columnas (0…6) que son sábado o domingo (Calendar.weekday 7 y 1).
        let weekendColumns: Set<Int>
    }

    static func monthLayout(for date: Date) -> MonthLayout {
        // Gregoriano aunque el teléfono use otro calendario, como la rejilla que publica Go.
        var calendar = Calendar(identifier: .gregorian)
        calendar.locale = .autoupdatingCurrent
        calendar.timeZone = .autoupdatingCurrent
        calendar.firstWeekday = Calendar.autoupdatingCurrent.firstWeekday
        let comps = calendar.dateComponents([.year, .month, .day], from: date)
        let year = comps.year ?? 2026
        let month = comps.month ?? 1
        let todayDay = comps.day ?? 1

        let rawSymbols = calendar.veryShortStandaloneWeekdaySymbols
        let firstIdx = max(0, min(rawSymbols.count - 1, calendar.firstWeekday - 1))
        var headers = [String]()
        if rawSymbols.count == 7 {
            for offset in 0..<7 {
                headers.append(rawSymbols[(firstIdx + offset) % 7])
            }
        } else {
            headers = ["M", "T", "W", "T", "F", "S", "S"]
        }
        var weekendColumns = Set<Int>()
        for offset in 0..<7 {
            let weekday = (calendar.firstWeekday - 1 + offset) % 7 + 1
            if weekday == 1 || weekday == 7 { weekendColumns.insert(offset) }
        }

        let firstOfMonth = calendar.date(from: DateComponents(year: year, month: month, day: 1)) ?? date
        let firstWeekday = calendar.component(.weekday, from: firstOfMonth)
        let leadingEmpty = (firstWeekday - calendar.firstWeekday + 7) % 7
        let totalDays = SytueWidgetSnapshot.daysInMonth(year: year, month: month)

        var cells = Array(repeating: 0, count: leadingEmpty)
        if totalDays > 0 {
            for d in 1...totalDays {
                cells.append(d)
            }
        }
        while cells.count % 7 != 0 {
            cells.append(0)
        }
        var weeks = [[Int]]()
        var index = 0
        while index < cells.count {
            weeks.append(Array(cells[index..<min(index + 7, cells.count)]))
            index += 7
        }
        return MonthLayout(year: year, month: month, todayDay: todayDay, weekdayHeaders: headers, weeks: weeks,
                           weekendColumns: weekendColumns)
    }
}

struct SytueWidgetEntry: TimelineEntry {
    let date: Date
    let snapshot: SytueWidgetSnapshot?
    // La lectura falló por la protección de datos: se pinta el marco con el marcador.
    var isProtected = false
    // Lo ya pedido desde el widget (SytueWidgetQueue) y lo que la app pintó con Fyne.
    var pending = Set<String>()
    var canvas: SytueWidgetCanvas?

    // Las filas que siguen valiendo a la fecha de ESTA entrada (widgets.Vigentes).
    var items: [SytueWidgetItem] {
        SytueWidgetTimeline.currentItems(snapshot, at: date, calendar: .autoupdatingCurrent)
            .map { pending.contains($0.refText) ? $0.markedDone() : $0 }
    }

    // Los contadores y la rejilla del mes que valen a la fecha de ESTA entrada.
    var counters: [SytueWidgetCounter] {
        SytueWidgetTimeline.currentCounters(snapshot, at: date, calendar: .autoupdatingCurrent)
    }

    var calendar: SytueWidgetCalendar? {
        SytueWidgetTimeline.grid(snapshot, at: date, calendar: .autoupdatingCurrent)
    }

    var relevance: TimelineEntryRelevance? {
        snapshot.map { TimelineEntryRelevance(score: SytueWidgetTimeline.relevance($0, at: date, calendar: .autoupdatingCurrent)) }
    }

    // «Actualizado hace 20 min», calculado para la fecha de la entrada; nada si el dato es
    // fresco (menos de 15 min).
    var staleLabel: String? {
        guard let snapshot, snapshot.isStale(now: Int64(date.timeIntervalSince1970)) else { return nil }
        return String(format: NSLocalizedString("widgets.updatedAgo", comment: ""),
                      SytueWidgetDates.relative(snapshot.updatedDate, to: date))
    }

    // «Se actualiza con la app abierta», debajo, si el dato rancio salió del repositorio
    // privado (Snapshot.PideAbrir): sin la app no hay clave para releerlo.
    var openHint: String? {
        guard let snapshot, snapshot.asksToOpen(now: Int64(date.timeIntervalSince1970)) else { return nil }
        return NSLocalizedString("widgets.openToUpdate", comment: "")
    }
}

struct SytueWidgetProvider: TimelineProvider {
    var configuration = SytueWidgetConfiguration()

    func placeholder(in context: Context) -> SytueWidgetEntry {
        sample(at: Date())
    }

    // La muestra de la galería y del marcador (que WidgetKit pinta sin textos): inventada.
    private func sample(at date: Date) -> SytueWidgetEntry {
        SytueWidgetEntry(date: date, snapshot: SytueWidgetTimeline.sample(product: configuration.product, now: date,
                                                                          calendar: .autoupdatingCurrent) {
            NSLocalizedString($0, comment: "")
        })
    }

    func getSnapshot(in context: Context, completion: @escaping (SytueWidgetEntry) -> Void) {
        let date = Date()
        guard !context.isPreview else { return completion(sample(at: date)) }
        let reading = configuration.reading(at: date)
        completion(SytueWidgetEntry(date: date, snapshot: reading.snapshot, isProtected: reading.isProtected))
    }

    // Formato 2 (ADR 0078): el snapshot vive hasta 24 h, así que la línea de tiempo se
    // precalcula entera —el «Actualizado hace X», las medianoches, el fin de cada evento y
    // la caducidad sin datos—. Recarga la app (reloadAllTimelines) cuando publica o borra
    // y, además, WidgetKit vuelve a leer el fichero a los 15 min (`reread`): una recarga
    // pedida desde el fondo puede quedarse sin presupuesto, y con `.atEnd` lo publicado
    // por la tarea de refresco no se veía hasta la caducidad.
    func getTimeline(in context: Context, completion: @escaping (Timeline<SytueWidgetEntry>) -> Void) {
        let date = Date()
        let reading = configuration.reading(at: date)
        switch SytueWidgetTimeline.plan(for: reading, now: date, calendar: .autoupdatingCurrent) {
        case .entries(let dates, let expiry):
            let snapshot = reading.snapshot
            let pending = snapshot.map(configuration.pending) ?? []
            let canvas = snapshot.flatMap { configuration.canvas(for: $0, context: context, now: date) }
            // El lienzo deja de valer a los 15 min del dato o a medianoche, que ya son fechas
            // de la línea de tiempo: desde ahí, en nativo.
            let entries = dates.map { entryDate in
                SytueWidgetEntry(date: entryDate, snapshot: snapshot, pending: pending,
                                 canvas: canvas.flatMap { entryDate < $0.validUntil ? $0 : nil })
            } + blank(from: expiry)
            completion(Timeline(entries: entries, policy: .after(SytueWidgetTimeline.rereadDate(now: date, expiry: expiry))))
        case .protected(let retry):
            // No es «no hay datos»: con el teléfono bloqueado el contenedor no se lee. Nada
            // de entrada vacía de 24 h; se vuelve a pedir en 5 min.
            completion(Timeline(entries: blank(from: date, isProtected: true), policy: .after(retry)))
        case .empty:
            completion(Timeline(entries: blank(from: date), policy: .after(SytueWidgetTimeline.rereadDate(now: date))))
        }
    }

    // Sin datos, pero con el día al día (SytueWidgetTimeline.blankDates).
    private func blank(from date: Date, isProtected: Bool = false) -> [SytueWidgetEntry] {
        SytueWidgetTimeline.blankDates(now: date, calendar: .autoupdatingCurrent)
            .map { SytueWidgetEntry(date: $0, snapshot: nil, isProtected: isProtected) }
    }
}

// Action widgets contain no account data. Their static timeline never opens the
// shared container and requires neither background work nor a signed-in account.
struct SytueWidgetActionProvider: TimelineProvider {
    func placeholder(in context: Context) -> SytueWidgetEntry {
        SytueWidgetEntry(date: Date(), snapshot: nil)
    }

    func getSnapshot(in context: Context, completion: @escaping (SytueWidgetEntry) -> Void) {
        completion(placeholder(in: context))
    }

    func getTimeline(in context: Context, completion: @escaping (Timeline<SytueWidgetEntry>) -> Void) {
        completion(Timeline(entries: [placeholder(in: context)], policy: .never))
    }
}

private struct SytueWidgetAccentable: ViewModifier {
    let accented: Bool

    func body(content: Content) -> some View {
        if #available(iOSApplicationExtension 16.0, macOSApplicationExtension 14.0, *) {
            content.widgetAccentable(accented)
        } else {
            content
        }
    }
}

private extension View {
    func sytueAccentable(_ enabled: Bool = true) -> some View {
        modifier(SytueWidgetAccentable(accented: enabled))
    }

    func sytueFont(_ size: CGFloat, _ weight: Font.Weight, digits: Bool = false) -> some View {
        modifier(SytueScaledFont(size: size, weight: weight, digits: digits))
    }
}

// La letra redondeada de horas, pastillas e insignias, más pequeña que cualquier estilo del
// sistema: mide lo mismo que siempre con el texto de serie y crece con el del teléfono. La
// rejilla del mes no la usa: sus celdas tienen el tamaño fijo.
private struct SytueScaledFont: ViewModifier {
    @ScaledMetric private var size: CGFloat
    let weight: Font.Weight
    let digits: Bool

    init(size: CGFloat, weight: Font.Weight, digits: Bool) {
        _size = ScaledMetric(wrappedValue: size, relativeTo: .caption2)
        self.weight = weight
        self.digits = digits
    }

    func body(content: Content) -> some View {
        let font = Font.system(size: size, weight: weight, design: .rounded)
        content.font(digits ? font.monospacedDigit() : font)
    }
}

// Lo que dice VoiceOver de un contador: «3 sin leer», con su plural, o su nombre y su valor.
private extension SytueWidgetCounter {
    var accessibleLabel: Text {
        kind == "unread"
            ? Text(String.localizedStringWithFormat(NSLocalizedString("notifications.unread", comment: ""), value))
            : Text(LocalizedStringKey(localizationKey))
    }

    var accessibleValue: Text {
        if kind == "unread" { return Text("") }
        return kind == "storage_percent"
            ? Text(Double(value) / 100, format: .percent.precision(.fractionLength(0)))
            : Text(value, format: .number)
    }
}

private struct SytueWidgetCounterView: View {
    let counter: SytueWidgetCounter
    let brand: Color
    var compact = false

    var body: some View {
        counterContent
            .lineLimit(2)
            .minimumScaleFactor(0.75)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(counter.accessibleLabel)
            .accessibilityValue(counter.accessibleValue)
            .privacySensitive()
    }

    @ViewBuilder private var counterContent: some View {
        if compact {
            if counter.kind == "unread" {
                Text(String.localizedStringWithFormat(NSLocalizedString("notifications.unread", comment: ""), counter.value))
                    .font(.caption.weight(.semibold))
            } else {
                HStack(alignment: .firstTextBaseline, spacing: 4) {
                    value.font(.subheadline.weight(.bold)).foregroundStyle(brand).sytueAccentable()
                    Text(LocalizedStringKey(counter.localizationKey))
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                }
            }
        } else {
            VStack(alignment: .leading, spacing: 2) {
                if counter.kind == "unread" {
                    Text(counter.value, format: .number.notation(.compactName))
                        .font(.system(.title2, design: .rounded).weight(.bold))
                        .foregroundStyle(brand)
                        .sytueAccentable()
                    Text(String.localizedStringWithFormat(NSLocalizedString("notifications.unread", comment: ""), counter.value))
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                } else {
                    value
                        .font(.system(.title2, design: .rounded).weight(.bold))
                        .foregroundStyle(brand)
                        .sytueAccentable()
                    Text(LocalizedStringKey(counter.localizationKey))
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                }
            }
        }
    }

    private var value: Text {
        counter.kind == "storage_percent"
            ? Text(Double(counter.value) / 100, format: .percent.precision(.fractionLength(0)))
            : Text(counter.value, format: .number.notation(.compactName))
    }
}

// Una barra de progreso: la del almacenamiento y lo transcurrido de un evento en curso (C3).
private struct SytueProgressBar: View {
    let fraction: Double
    let color: Color
    var track = Color.primary.opacity(0.10)
    var height: CGFloat = 5
    var minimumFill: CGFloat = 6

    var body: some View {
        GeometryReader { geo in
            let filled = SytueWidgetLayout.fill(width: geo.size.width, fraction: fraction, minimum: minimumFill)
            ZStack(alignment: .leading) {
                Capsule()
                    .fill(track)
                Capsule()
                    .fill(color)
                    .frame(width: filled)
                    .sytueAccentable()
            }
        }
        .frame(height: height)
    }
}

// H8: un contador de One en la cabecera, con el símbolo de su app: el sobre y los no
// leídos, el calendario y los eventos de hoy.
private struct SytueCounterChip: View {
    let counter: SytueWidgetCounter
    let brand: Color

    var body: some View {
        HStack(spacing: 3) {
            Image(systemName: SytueWidgetPalette.symbol(for: counter.kind == "unread" ? "mail" : "calendar"))
                .font(.system(size: 9, weight: .bold))
            Text(counter.value, format: .number.notation(.compactName))
                .sytueFont(10.5, .bold)
                .lineLimit(1)
        }
        .foregroundStyle(brand)
        .padding(.horizontal, 6)
        .padding(.vertical, 2)
        .background(brand.opacity(0.15))
        .clipShape(Capsule())
        .sytueAccentable()
        .privacySensitive()
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(counter.accessibleLabel)
        .accessibilityValue(counter.accessibleValue)
    }
}

// K7: los directos de Cast en la cabecera, en rojo y con un punto («● 2»).
private struct SytueLiveBadge: View {
    let count: Int

    var body: some View {
        HStack(spacing: 3) {
            Circle()
                .fill(SytueWidgetPalette.live)
                .frame(width: 6, height: 6)
            Text(count, format: .number)
                .sytueFont(10.5, .bold)
                .lineLimit(1)
        }
        .foregroundStyle(SytueWidgetPalette.live)
        .padding(.horizontal, 6)
        .padding(.vertical, 2)
        .background(SytueWidgetPalette.live.opacity(0.15))
        .clipShape(Capsule())
        .sytueAccentable()
        .privacySensitive()
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(Text(LocalizedStringKey("widgets.live")))
        .accessibilityValue(Text(count, format: .number))
    }
}

// Una pastilla de texto: «Ahora» (C3), «En directo» (K1) o la duración de un vídeo (K6).
private struct SytuePill: View {
    let text: Text
    let foreground: Color
    let background: Color
    var monospaced = false

    var body: some View {
        text
            .sytueFont(9.5, monospaced ? .semibold : .bold, digits: monospaced)
            .minimumScaleFactor(0.85)
            .foregroundStyle(foreground)
            .lineLimit(1)
            .padding(.horizontal, 5)
            .padding(.vertical, 1.5)
            .background(background)
            .clipShape(Capsule())
    }
}

// Una fila resaltada con un fondo suave de su color: de día completo (C7) o en directo
// (K2). El fondo sobresale un poco por los lados sin mover la fila.
private struct SytueRowTint: ViewModifier {
    let color: Color?
    var opacity = 0.15

    func body(content: Content) -> some View {
        content.background(
            RoundedRectangle(cornerRadius: 6, style: .continuous)
                .fill(color?.opacity(opacity) ?? Color.clear)
                .padding(.horizontal, -4)
                .padding(.vertical, -2)
        )
    }
}

// Qué es cada fila, por la ruta que le puso Go (widgets.Ruta) o por su marcador.
private enum SytueRowKind {
    static func isAlbum(_ item: SytueWidgetItem) -> Bool { item.routeText.hasPrefix("/album") }
    static func isAgenda(_ item: SytueWidgetItem) -> Bool { item.routeText.hasPrefix("/agenda") }
    static func isActivity(_ item: SytueWidgetItem) -> Bool { item.routeText.hasPrefix("/actividad") }
    // Cast: «LIVE» es un marcador, no un texto que se enseñe (K1).
    static func isLive(_ item: SytueWidgetItem) -> Bool { item.badgeText == "LIVE" }
    // K6: la duración de un vídeo, «m:ss» o «h:mm:ss».
    static func isDuration(_ badge: String) -> Bool {
        badge.range(of: #"^[0-9]+:[0-9]{2}(:[0-9]{2})?$"#, options: .regularExpression) != nil
    }
}

private struct SytueStorageBarView: View {
    @Environment(\.colorScheme) private var scheme
    let percent: Int64
    let brand: Color
    var compact = false

    private var barColor: Color {
        if percent >= 95 {
            return scheme == .dark ? Color(red: 0.99, green: 0.65, blue: 0.65)
                                   : Color(red: 0.73, green: 0.11, blue: 0.11)
        }
        if percent >= 80 {
            return scheme == .dark ? Color(red: 0.99, green: 0.83, blue: 0.30)
                                   : Color(red: 0.57, green: 0.25, blue: 0.06)
        }
        return brand
    }

    var body: some View {
        VStack(alignment: .leading, spacing: compact ? 3 : 5) {
            HStack(spacing: 6) {
                Text(LocalizedStringKey("widgets.storage"))
                    .font(.caption2.weight(.medium))
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                Spacer(minLength: 4)
                Text(Double(percent) / 100.0, format: .percent.precision(.fractionLength(0)))
                    .font(.caption2.weight(.bold))
                    .foregroundStyle(barColor)
                    .monospacedDigit()
                    .lineLimit(1)
                    .layoutPriority(1)
                    .sytueAccentable()
            }
            SytueProgressBar(fraction: Double(min(100, max(0, percent))) / 100.0, color: barColor,
                             height: compact ? 5 : 7)
        }
        .privacySensitive()
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(Text(LocalizedStringKey("widgets.storage")))
        .accessibilityValue(Text(Double(percent) / 100.0, format: .percent.precision(.fractionLength(0))))
    }
}

private struct SytueWidgetActionLabel: View {
    let action: String
    var product = ""

    var body: some View {
        Label(LocalizedStringKey(SytueWidgetActions.label(for: action, product: product)),
              systemImage: SytueWidgetActions.symbol(for: action, product: product))
    }
}

private struct SytueQuickActionsBar: View {
    let configuration: SytueWidgetConfiguration
    var iconOnly = false

    private func icon(_ action: String) -> some View {
        Image(systemName: SytueWidgetActions.symbol(for: action, product: configuration.product))
            .font(.system(size: 11, weight: .semibold))
            .foregroundStyle(configuration.brandColor)
            .frame(width: 26, height: 26)
            .background(configuration.brandColor.opacity(0.14))
            .clipShape(Circle())
            .contentShape(Rectangle())
            .sytueAccentable()
    }

    private func pill(_ action: String) -> some View {
        HStack(spacing: 4) {
            Image(systemName: SytueWidgetActions.symbol(for: action, product: configuration.product))
                .font(.system(size: 10, weight: .semibold))
            Text(LocalizedStringKey(SytueWidgetActions.label(for: action, product: configuration.product)))
                .font(.caption2.weight(.semibold))
                .lineLimit(1)
                .minimumScaleFactor(0.8)
        }
        .foregroundStyle(configuration.brandColor)
        .padding(.horizontal, 8)
        .padding(.vertical, 4)
        .background(configuration.brandColor.opacity(0.13))
        .clipShape(Capsule())
        .sytueAccentable()
    }

    private var secondaryActions: [String] {
        SytueWidgetActions.order.filter { $0 != "open" && configuration.actions[$0] != nil }
    }

    var body: some View {
        HStack(spacing: iconOnly ? 6 : 8) {
            ForEach(secondaryActions, id: \.self) { action in
                if let destination = configuration.actions[action] {
                    Link(destination: destination) {
                        if iconOnly {
                            icon(action)
                        } else if #available(iOSApplicationExtension 16.0, macOSApplicationExtension 13.0, *) {
                            ViewThatFits(in: .horizontal) {
                                pill(action).fixedSize(horizontal: true, vertical: false)
                                icon(action)
                            }
                        } else {
                            pill(action)
                        }
                    }
                    .accessibilityLabel(Text(LocalizedStringKey(SytueWidgetActions.label(for: action, product: configuration.product))))
                }
            }
        }
    }
}

// Sin nada que enseñar (sin sesión, caducado o nada todavía): qué es la app y qué se puede
// hacer, nunca un widget en blanco. La acción rápida de la app (crear, redactar, añadir),
// que es un Link en los tamaños mediano y mayores; sin ella, «Abrir», que es el widgetURL.
private struct SytueEmptyStateView: View {
    let configuration: SytueWidgetConfiguration
    var showsSymbol = true

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if showsSymbol {
                Image(systemName: configuration.productSymbol)
                    .font(.system(size: 24, weight: .semibold))
                    .foregroundStyle(configuration.brandColor)
                    .sytueAccentable()
                    .accessibilityHidden(true)
            }
            Text(LocalizedStringKey(configuration.descriptionKey))
                .font(.subheadline)
                .foregroundStyle(.secondary)
                .lineLimit(3)
            if configuration.hasQuickActions {
                SytueQuickActionsBar(configuration: configuration, iconOnly: false)
            } else {
                SytueWidgetActionLabel(action: "open", product: configuration.product)
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(configuration.brandColor)
                    .sytueAccentable()
            }
        }
    }
}

private struct SytueCalendarMonthGridView: View {
    let date: Date
    let calendarData: SytueWidgetCalendar?
    let brand: Color
    var compact = false
    // C6: a dónde lleva cada día (año, mes, día); solo con Link, del mediano para arriba.
    var dayLink: ((Int, Int, Int) -> URL?)? = nil
    @Environment(\.redactionReasons) private var redaction

    // Lo que dice VoiceOver de un día: su fecha y, si se puede enseñar, que tiene algo.
    private func spoken(_ layout: SytueWidgetDates.MonthLayout, _ day: Int, isBusy: Bool) -> Text {
        let name = Text(verbatim: SytueWidgetDates.spokenDay(year: layout.year, month: layout.month, day: day))
        guard isBusy, !redaction.contains(.privacy) else { return name }
        return name + Text(verbatim: ", ") + Text(LocalizedStringKey("widgets.withEvents"))
    }

    var body: some View {
        if dayLink == nil {
            // En el pequeño los días no se pulsan: un solo elemento con hoy, no 31 números.
            let today = Calendar(identifier: .gregorian).component(.day, from: date)
            grid.accessibilityElement(children: .ignore)
                .accessibilityLabel(spoken(SytueWidgetDates.monthLayout(for: date), today,
                                           isBusy: calendarData?.busyDays.contains(today) == true))
        } else {
            grid
        }
    }

    private var grid: some View {
        // `calendarData` ya es la del mes de `date` (SytueWidgetTimeline.grid).
        let layout = SytueWidgetDates.monthLayout(for: date)
        let busySet = Set(calendarData?.busyDays ?? [])
        let dayColors = calendarData?.dayColors ?? [:]
        let cellSize: CGFloat = compact ? 15 : 18
        // Un mes de seis semanas, algo más junto: en el pequeño y el mediano no cabía.
        let spacing: CGFloat = (compact ? 2 : 3) - (layout.weeks.count > 5 ? 1 : 0)

        return VStack(alignment: .leading, spacing: spacing) {
            HStack(spacing: 0) {
                ForEach(Array(layout.weekdayHeaders.enumerated()), id: \.offset) { column, symbol in
                    Text(symbol)
                        .font(.system(size: compact ? 8.5 : 9.5, weight: .semibold, design: .rounded))
                        .foregroundStyle(.secondary)
                        .opacity(layout.weekendColumns.contains(column) ? 0.6 : 1)
                        .frame(maxWidth: .infinity)
                }
            }
            .accessibilityHidden(true)
            ForEach(Array(layout.weeks.enumerated()), id: \.offset) { _, week in
                HStack(spacing: 0) {
                    ForEach(Array(week.enumerated()), id: \.offset) { column, day in
                        if day == 0 {
                            Color.clear
                                .frame(maxWidth: .infinity, minHeight: cellSize, maxHeight: cellSize)
                        } else {
                            SytueRowLink(destination: dayLink?(layout.year, layout.month, day)) {
                                SytueCalendarDayCell(
                                    day: day,
                                    isToday: day == layout.todayDay,
                                    isPast: day < layout.todayDay,
                                    isWeekend: layout.weekendColumns.contains(column),
                                    isBusy: busySet.contains(day),
                                    dotColor: SytueWidgetPalette.color(hex: dayColors[String(day)] ?? "", fallback: brand),
                                    brand: brand,
                                    compact: compact
                                )
                                .accessibilityElement(children: .ignore)
                                .accessibilityLabel(spoken(layout, day, isBusy: busySet.contains(day)))
                                .accessibilityAddTraits(day == layout.todayDay ? .isSelected : [])
                            }
                            .frame(maxWidth: .infinity)
                        }
                    }
                }
            }
        }
        // C2: el fin de semana, con la columna sobre un fondo muy suave.
        .background(
            HStack(spacing: 0) {
                ForEach(0..<7, id: \.self) { column in
                    RoundedRectangle(cornerRadius: 4, style: .continuous)
                        .fill(Color.primary.opacity(layout.weekendColumns.contains(column) ? 0.05 : 0))
                }
            }
        )
    }
}

// Un día de la rejilla: hoy, en el círculo de la marca; lo ya pasado del mes, apagado (C1);
// el fin de semana, en un tono apagado (C2); y el punto de los días con algo.
private struct SytueCalendarDayCell: View {
    let day: Int
    let isToday: Bool
    let isPast: Bool
    let isWeekend: Bool
    let isBusy: Bool
    let dotColor: Color
    let brand: Color
    let compact: Bool

    private var cellSize: CGFloat { compact ? 15 : 18 }

    private var numberColor: Color {
        if isToday { return .white }
        return isWeekend ? .secondary : .primary
    }

    // El punto va DENTRO de la celda, debajo del número: en una línea aparte, un mes de cinco
    // o seis semanas no cabía en el alto del widget. En el compacto, hoy
    // lleva un anillo exterior para no tapar el número con el punto.
    var body: some View {
        ZStack {
            if isToday {
                Circle()
                    .fill(brand)
                    .frame(width: cellSize, height: cellSize)
                    .sytueAccentable()
            }
            Text(day, format: .number.grouping(.never))
                .monospacedDigit()
                .lineLimit(1)
                .minimumScaleFactor(0.85)
                .font(.system(size: compact ? 9.5 : 10.5, weight: isToday ? .bold : (isBusy ? .semibold : .regular), design: .rounded))
                .foregroundStyle(numberColor)
        }
        .frame(maxWidth: .infinity, minHeight: cellSize, maxHeight: cellSize)
        .overlay(alignment: .bottom) {
            if isBusy && isToday && compact {
                Circle()
                    .strokeBorder(brand, lineWidth: 0.9)
                    .frame(width: cellSize + 3, height: cellSize + 3)
                    .offset(y: 1.5)
                    .privacySensitive()
            } else if isBusy {
                Circle()
                    .fill(isToday ? Color.white : dotColor)
                    .frame(width: compact ? 3 : 3.5, height: compact ? 3 : 3.5)
                    .privacySensitive()
            }
        }
        .contentShape(Rectangle())
        .opacity(isPast ? 0.55 : 1)
    }
}

// Un evento de Calendar o de la agenda de hoy de One. Con `showSubtitle` (grande y XL), el
// lugar debajo del título y la hora a la derecha; sin él, la hora debajo.
private struct SytueCalendarEventRow: View {
    let item: SytueWidgetItem
    let brand: Color
    let referenceDate: Date
    var showSubtitle = false
    // C5: el siguiente evento (el primero que aún no ha empezado), resaltado.
    var isNext = false

    private var accent: Color {
        SytueWidgetPalette.color(hex: item.colorText, fallback: brand)
    }

    // Donde va la hora: en curso, la pastilla «Ahora» en el color del evento (C3, H5); si
    // no, la hora o el día (C4, C7) y, si es el siguiente y empieza en menos de una hora,
    // la cuenta atrás viva al lado (C5).
    @ViewBuilder private func when(_ timeLabel: String, ongoing: Bool) -> some View {
        if ongoing {
            SytuePill(text: Text(LocalizedStringKey("widgets.now")),
                      foreground: SytueWidgetLayout.prefersBlack(on: item.colorText) ? .black : .white,
                      background: accent)
                .sytueAccentable()
        } else if isNext, let start = SytueWidgetDates.soonStart(item, at: referenceDate) {
            Text(timeLabel) + Text(verbatim: " · ") + Text(start, style: .relative)
        } else {
            Text(timeLabel)
        }
    }

    var body: some View {
        let timeLabel = SytueWidgetDates.itemTime(
            startAt: item.startAt,
            endAt: item.endAt,
            isAllDay: item.isAllDay,
            reference: referenceDate
        )
        let ongoing = SytueWidgetDates.isOngoing(item, at: referenceDate)
        // H5: lo que ya terminó (One no lo recorta; Calendar sí, con Vigentes), apagado.
        let ended = !SytueWidgetTimeline.isCurrent(item, now: Int64(referenceDate.timeIntervalSince1970),
                                                   calendar: .autoupdatingCurrent)
        let hasSubtitle = showSubtitle && !item.subtitleText.isEmpty
        VStack(alignment: .leading, spacing: 3) {
            HStack(alignment: .center, spacing: 7) {
                RoundedRectangle(cornerRadius: 2, style: .continuous)
                    .fill(accent)
                    .frame(width: 3.5, height: hasSubtitle ? 28 : 18)
                    .sytueAccentable()
                VStack(alignment: .leading, spacing: 1) {
                    Text(item.title)
                        .font(.caption.weight(isNext ? .bold : .semibold))
                        .lineLimit(1)
                    if hasSubtitle {
                        Text(item.subtitleText)
                            .font(.caption2)
                            .foregroundStyle(.secondary)
                            .lineLimit(1)
                    } else if !showSubtitle && !timeLabel.isEmpty {
                        when(timeLabel, ongoing: ongoing)
                            .font(.caption2)
                            .foregroundStyle(.secondary)
                            .lineLimit(1)
                    }
                }
                Spacer(minLength: 2)
                if showSubtitle && !timeLabel.isEmpty {
                    VStack(alignment: .trailing, spacing: 1) {
                        if isNext {
                            // C5: «Siguiente», donde cabe (grande y XL).
                            Text(LocalizedStringKey("widgets.next"))
                                .sytueFont(8.5, .bold)
                                .textCase(.uppercase)
                                .foregroundStyle(accent)
                                .lineLimit(1)
                                .sytueAccentable()
                        }
                        when(timeLabel, ongoing: ongoing)
                            .sytueFont(10, .medium)
                            .foregroundStyle(.secondary)
                            .lineLimit(1)
                            .multilineTextAlignment(.trailing)
                    }
                } else if !item.badgeText.isEmpty && timeLabel.isEmpty {
                    // La insignia es la hora de inicio: con la línea de la hora debajo, sobra.
                    Text(item.badgeText)
                        .sytueFont(9.5, .semibold)
                        .foregroundStyle(accent)
                        .padding(.horizontal, 5)
                        .padding(.vertical, 2)
                        .background(accent.opacity(0.14))
                        .clipShape(Capsule())
                }
            }
            if ongoing {
                // C3: lo transcurrido, al pie de la fila, alineado con el título.
                SytueProgressBar(fraction: SytueWidgetDates.progress(item, at: referenceDate), color: accent,
                                 track: accent.opacity(0.18), height: 2.5, minimumFill: 2.5)
                    .padding(.leading, 10.5)
            }
        }
        // C7: el de día completo, sobre un fondo tintado de su color.
        .modifier(SytueRowTint(color: item.isAllDay ? accent : nil))
        .opacity(ended ? 0.5 : 1)
        .privacySensitive()
    }
}

// Una fila que lleva a su elemento (el día de un evento, una nota, un documento…) cuando
// lo hay. WidgetKit atiende `Link` en los tamaños mediano y mayores; en el pequeño manda
// el widgetURL del widget.
private struct SytueRowLink<Content: View>: View {
    let destination: URL?
    @ViewBuilder let content: () -> Content

    var body: some View {
        if let destination {
            Link(destination: destination) { content() }
        } else {
            content()
        }
    }
}

// La casilla de una tarea: un botón que la completa (iOS 17, macOS 14) o, antes o si no se
// puede completar, el círculo sin más.
private struct SytueCheckbox: View {
    let item: SytueWidgetItem
    let accent: Color
    let section: String

    // Go marca una nota hecha con «✓»; `done` es lo que se acaba de pedir desde aquí.
    private var isDone: Bool { item.isDone || item.badgeText == "✓" }

    private var symbol: some View {
        Image(systemName: isDone ? "checkmark.circle.fill" : "circle")
            .font(.system(size: 13, weight: .semibold))
            .foregroundStyle(isDone ? Color.secondary : accent)
            .sytueAccentable()
    }

    var body: some View {
        if #available(iOSApplicationExtension 17.0, macOSApplicationExtension 14.0, *), item.isCompletable {
            Button(intent: SytueCompleteIntent(ref: item.refText, section: section)) {
                symbol
                    .padding(6)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .padding(-6)
            .accessibilityLabel(Text(LocalizedStringKey("widgets.complete")) + Text(verbatim: ": " + item.title))
        } else {
            symbol
        }
    }
}

private struct SytueProductItemRow: View {
    let product: String
    let item: SytueWidgetItem
    let brand: Color
    let referenceDate: Date
    var showSubtitle = true
    var section = ""
    // A dónde lleva la fila. La casilla queda FUERA del enlace: pulsarla no abre la app.
    var destination: URL?

    private var accent: Color {
        SytueWidgetPalette.color(hex: item.colorText, fallback: brand)
    }

    // K1, K2: un directo de Cast.
    private var isLive: Bool { product == "cast" && SytueRowKind.isLive(item) }
    // P6: un álbum de Photos, con su número de fotos ya formateado en la insignia.
    private var isAlbum: Bool { product == "photos" && SytueRowKind.isAlbum(item) }
    // H2: la actividad reciente de One, con el nombre de su app en la insignia.
    private var isActivity: Bool { product == "one" && SytueRowKind.isActivity(item) }

    // K5, H2: cuándo, en relativo («hace 2 h»).
    private var relativeTime: String {
        SytueWidgetDates.relative(epoch: item.startAt, to: referenceDate)
    }

    // La línea de debajo. En Cast, «dueño · hace 2 h», o solo «hace 2 h» (K5).
    private var secondLine: String {
        guard product == "cast" else { return item.subtitleText }
        return [item.subtitleText, relativeTime].filter { !$0.isEmpty }.joined(separator: " · ")
    }

    // En Photos, una favorita lleva el corazón, no la negrita de lo no leído (P3).
    private var boldTitle: Bool {
        (item.isUnread && product != "photos") || isLive
    }

    // Los marcadores de Go no se enseñan tal cual: «DIR» (una carpeta de Drive) es su icono y
    // «FIRMAR» (CertiPDF), «Por firmar» en el idioma del teléfono.
    private var toSign: Bool { item.badgeText == "FIRMAR" }
    private var badge: Text? {
        if toSign { return Text(LocalizedStringKey("widgets.toSign")) }
        return item.badgeText.isEmpty || item.badgeText == "DIR" ? nil : Text(item.badgeText)
    }

    private var monogram: String {
        let source = !item.badgeText.isEmpty && product == "contacts" ? item.badgeText : item.title
        return SytueWidgetLayout.monogram(source)
    }

    private var accentBar: some View {
        RoundedRectangle(cornerRadius: 2, style: .continuous)
            .fill(accent)
            .frame(width: 3.5, height: showSubtitle && !item.subtitleText.isEmpty ? 24 : 16)
            .sytueAccentable()
    }

    @ViewBuilder private var leadingIndicator: some View {
        switch product {
        case "notes" where !["○", "✓"].contains(item.badgeText):
            // Una nota que no es una tarea: sin círculo, que parecería una casilla.
            Image(systemName: item.badgeText == "★" ? "pin.fill" : "note.text")
                .font(.system(size: 11, weight: .semibold))
                .foregroundStyle(accent)
                .frame(width: 14)
                .sytueAccentable()
        case "notes", "erp":
            SytueCheckbox(item: item, accent: accent, section: section)
        case "mail", "contacts":
            ZStack(alignment: .topTrailing) {
                Circle()
                    .fill(accent.opacity(0.16))
                    .frame(width: 22, height: 22)
                    .overlay(
                        Text(monogram)
                            .sytueFont(10, .bold)
                            .lineLimit(1)
                            .minimumScaleFactor(0.65)
                            .frame(width: 18, height: 18)
                            .foregroundStyle(accent)
                            .accessibilityHidden(true)
                    )
                if item.isUnread {
                    Circle()
                        .fill(accent)
                        .frame(width: 6.5, height: 6.5)
                        .overlay(Circle().stroke(Color.primary.opacity(0.18), lineWidth: 0.75))
                        .sytueAccentable()
                }
            }
        case "rooms":
            ZStack {
                RoundedRectangle(cornerRadius: 6, style: .continuous)
                    .fill(accent.opacity(0.15))
                    .frame(width: 20, height: 20)
                Image(systemName: "number")
                    .font(.system(size: 9.5, weight: .bold))
                    .foregroundStyle(accent)
            }
        case "drive":
            Image(systemName: item.badgeText == "DIR" ? "folder.fill" : "doc.fill")
                .font(.system(size: 12, weight: .semibold))
                .foregroundStyle(accent)
                .frame(width: 18)
                .sytueAccentable()
        case "cast":
            if isLive {
                // K2: el punto rojo delante del directo.
                Circle()
                    .fill(SytueWidgetPalette.live)
                    .frame(width: 8, height: 8)
                    .frame(width: 18)
                    .sytueAccentable()
            } else {
                Image(systemName: "play.circle.fill")
                    .font(.system(size: 13, weight: .semibold))
                    .foregroundStyle(accent)
                    .frame(width: 18)
                    .sytueAccentable()
            }
        case "pdf":
            Image(systemName: item.badgeText == "FIRMAR" ? "signature" : "doc.richtext")
                .font(.system(size: 12, weight: .semibold))
                .foregroundStyle(accent)
                .frame(width: 18)
                .sytueAccentable()
        case "photos":
            // P6: un álbum (varias fotos apiladas) o una foto.
            Image(systemName: isAlbum ? "rectangle.stack.fill" : "photo.fill")
                .font(.system(size: 12, weight: .semibold))
                .foregroundStyle(accent)
                .frame(width: 18)
                .sytueAccentable()
        case "one":
            if isActivity {
                // H2: el icono de su app, en blanco sobre un cuadradito de su color.
                RoundedRectangle(cornerRadius: 5, style: .continuous)
                    .fill(accent)
                    .frame(width: 20, height: 20)
                    .overlay(
                        Image(systemName: SytueWidgetPalette.symbol(forApp: item.badgeText))
                            .font(.system(size: 10, weight: .semibold))
                            .foregroundStyle(SytueWidgetLayout.prefersBlack(on: item.colorText) ? Color.black : Color.white)
                    )
                    .sytueAccentable()
                    .accessibilityLabel(Text(item.badgeText))
            } else {
                accentBar
            }
        default:
            accentBar
        }
    }

    @ViewBuilder private func trailingTime(_ text: String) -> some View {
        if !text.isEmpty {
            Text(text)
                .sytueFont(10, .medium, digits: true)
                .foregroundStyle(.secondary)
                .lineLimit(1)
        }
    }

    @ViewBuilder private var trailing: some View {
        if isLive {
            // K1: «En directo», en su idioma, en la pastilla roja.
            SytuePill(text: Text(LocalizedStringKey("widgets.live")), foreground: .white, background: SytueWidgetPalette.live)
                .sytueAccentable()
        } else if isActivity {
            // H2: cuándo, en vez de la pastilla con el nombre de la app.
            trailingTime(relativeTime)
        } else if product == "photos" && !isAlbum {
            // P2, P3: la fecha de la foto en el formato del teléfono y el corazón de una
            // favorita. Una insignia de antes («02/01», «★ 02/01») ya no se enseña.
            HStack(spacing: 3) {
                if item.isUnread {
                    Image(systemName: "heart.fill")
                        .font(.system(size: 9, weight: .bold))
                        .foregroundStyle(SytueWidgetPalette.favorite)
                }
                trailingTime(SytueWidgetDates.compactTimestamp(item.startAt, reference: referenceDate))
            }
        } else if product == "cast" && SytueRowKind.isDuration(item.badgeText) {
            // K6: la duración como en un reproductor.
            SytuePill(text: Text(item.badgeText), foreground: .white, background: Color.black.opacity(0.75), monospaced: true)
        } else if let badge, product != "notes" && !(product == "contacts" && item.badgeText.count <= 2) {
            badge
                .sytueFont(9.5, .bold)
                .lineLimit(1)
                .minimumScaleFactor(0.85)
                .truncationMode(.tail)
                .foregroundStyle(toSign ? Color.white : accent)
                .padding(.horizontal, 6)
                .padding(.vertical, 2)
                .background(toSign ? Color(red: 0.86, green: 0.18, blue: 0.22) : accent.opacity(0.14))
                .clipShape(Capsule())
                .sytueAccentable(toSign)
        } else if product == "cast" {
            // K5: sin la línea de debajo, cuándo va a la derecha.
            if !showSubtitle {
                trailingTime(relativeTime)
            }
        } else {
            trailingTime(SytueWidgetDates.rowTime(item, reference: referenceDate))
        }
    }

    private var details: some View {
        HStack(alignment: .center, spacing: 8) {
            VStack(alignment: .leading, spacing: 1) {
                Text(item.title)
                    .font(.caption.weight(boldTitle ? .bold : .semibold))
                    .foregroundStyle(item.isDone ? .secondary : .primary)
                    .lineLimit(1)
                if showSubtitle && !secondLine.isEmpty {
                    Text(secondLine)
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                }
            }
            .layoutPriority(1)
            Spacer(minLength: 2)
            trailing
                .lineLimit(1)
                .minimumScaleFactor(0.8)
        }
        .accessibilityElement(children: .combine)
    }

    @ViewBuilder private var content: some View {
        if item.isCompletable {
            HStack(alignment: .center, spacing: 8) {
                leadingIndicator
                SytueRowLink(destination: destination) { details.contentShape(Rectangle()) }
            }
        } else {
            SytueRowLink(destination: destination) {
                HStack(alignment: .center, spacing: 8) {
                    leadingIndicator
                    details
                }
            }
        }
    }

    var body: some View {
        content
        .padding(.vertical, 2)
        // K2: el directo, sobre un fondo rojo suave.
        .modifier(SytueRowTint(color: isLive ? SytueWidgetPalette.live : nil, opacity: 0.12))
        .privacySensitive()
    }
}

private struct SytueWidgetBackground: ViewModifier {
    @Environment(\.widgetFamily) var family
    let brand: Color

    private var isAccessory: Bool {
        #if os(iOS)
        if #available(iOSApplicationExtension 16.0, *) {
            return [.accessoryCircular, .accessoryRectangular, .accessoryInline].contains(family)
        }
        #endif
        return false
    }

    @ViewBuilder private func legacy(_ content: Content) -> some View {
        if isAccessory {
            content
        } else {
            content
                .padding(14)
                .background(
                    ZStack {
                        Color.secondary.opacity(0.08)
                        LinearGradient(
                            colors: [brand.opacity(0.12), Color.clear],
                            startPoint: .topLeading,
                            endPoint: .bottomTrailing
                        )
                    }
                )
        }
    }

    func body(content: Content) -> some View {
        if #available(iOSApplicationExtension 17.0, macOSApplicationExtension 14.0, *) {
            if isAccessory {
                content.containerBackground(.fill.tertiary, for: .widget)
            } else {
                content.containerBackground(for: .widget) {
                    ZStack {
                        Rectangle().fill(.background)
                        LinearGradient(
                            colors: [brand.opacity(0.13), brand.opacity(0.03), Color.clear],
                            startPoint: .topLeading,
                            endPoint: .bottomTrailing
                        )
                    }
                }
            }
        } else {
            legacy(content)
        }
    }
}

// El icono de la cabecera: el de la app (Icon, la copia de 128 px que tools/generar-xcode deja en
// los recursos de la extensión: el de 1024² dejaba el widget en blanco). Una
// sección de Sytue One no lleva el suyo: su símbolo, en blanco sobre su color.
private struct SytueWidgetIcon: View {
    let configuration: SytueWidgetConfiguration

    var body: some View {
        if configuration.isSection {
            ZStack {
                configuration.brandColor
                Image(systemName: configuration.productSymbol)
                    .resizable()
                    .scaledToFit()
                    .padding(3)
                    .foregroundStyle(Color.white)
            }
        } else if #available(iOSApplicationExtension 18.0, macOSApplicationExtension 15.0, *) {
            // Con la pantalla de inicio tintada, WidgetKit pinta las imágenes como una silueta
            // del color de acento, y el icono es un cuadrado lleno: salía una mancha.
            Image("Icon")
                .resizable()
                .widgetAccentedRenderingMode(.accentedDesaturated)
                .scaledToFit()
        } else {
            Image("Icon")
                .resizable()
                .scaledToFit()
        }
    }
}

// La imagen que pintó la app con Fyne, a sangre (los márgenes los lleva dentro), y encima
// sus zonas. Solo donde se ve como se pintó: a todo color, con el fondo del widget y con el
// texto del tamaño de serie o menor. Con la pantalla tintada, en StandBy, en el escritorio
// atenuado de macOS o con el texto grande, el nativo, que es quien sabe adaptarse.
@available(iOSApplicationExtension 17.0, macOSApplicationExtension 14.0, *)
private struct SytueCanvasView<Native: View>: View {
    @Environment(\.widgetRenderingMode) private var mode
    @Environment(\.showsWidgetContainerBackground) private var showsBackground
    @Environment(\.dynamicTypeSize) private var typeSize
    @Environment(\.colorScheme) private var scheme
    @Environment(\.widgetContentMargins) private var margins
    let canvas: SytueWidgetCanvas
    let items: [SytueWidgetItem]
    let configuration: SytueWidgetConfiguration
    let native: Native

    private var picture: SytueWidgetCanvas.Picture { scheme == .dark ? canvas.dark : canvas.light }

    private func image(_ png: Data) -> Image? {
        #if os(iOS)
        return UIImage(data: png).map { Image(uiImage: $0) }
        #else
        return NSImage(data: png).map { Image(nsImage: $0) }
        #endif
    }

    var body: some View {
        if mode == .fullColor, showsBackground, typeSize <= .large, let image = image(picture.png) {
            GeometryReader { geo in
                let sx = geo.size.width / picture.render.width
                let sy = geo.size.height / picture.render.height
                ZStack(alignment: .topLeading) {
                    image
                        .resizable()
                        .accessibilityHidden(true)
                    ForEach(Array((picture.render.zones ?? []).enumerated()), id: \.offset) { _, zone in
                        area(zone)
                            .frame(width: zone.w * sx, height: zone.h * sy)
                            .offset(x: zone.x * sx, y: zone.y * sy)
                    }
                }
            }
            .privacySensitive()
            .padding(EdgeInsets(top: -margins.top, leading: -margins.leading, bottom: -margins.bottom, trailing: -margins.trailing))
        } else {
            native
        }
    }

    // Las rutas salen del snapshot y del Info.plist firmado, nunca del manifiesto.
    @ViewBuilder private func area(_ zone: SytueWidgetCanvasZone) -> some View {
        switch zone.kind {
        case "action":
            let ref = zone.ref ?? ""
            if items.contains(where: { $0.refText == ref && $0.isDone }) {
                // Ya pedida: marcada hasta que la app publique.
                Image(systemName: "checkmark.circle.fill")
                    .font(.system(size: 18, weight: .semibold))
                    .foregroundStyle(configuration.brandColor)
                    .accessibilityLabel(Text(zone.labelText))
            } else {
                Button(intent: SytueCompleteIntent(ref: ref, section: configuration.section)) { hitArea }
                    .buttonStyle(.plain)
                    .accessibilityLabel(Text(zone.labelText))
            }
        case "item":
            link(items.first { $0.routeText == zone.route }.flatMap(configuration.route), zone)
        case "route":
            link(zone.route.flatMap { configuration.actions[$0] }, zone)
        default:
            link(configuration.openRoute(at: Date()), zone)
        }
    }

    @ViewBuilder private func link(_ destination: URL?, _ zone: SytueWidgetCanvasZone) -> some View {
        if let destination {
            Link(destination: destination) { hitArea }
                .accessibilityLabel(Text(zone.labelText))
        }
    }

    private var hitArea: some View { Color.clear.contentShape(Rectangle()) }
}

// Las filas que caben, de `most` a una: el alto cambia con el teléfono, con el tamaño del
// texto y con la línea de «Actualizado hace X», y las que sobraban empujaban el resto fuera
// del widget. `content` recibe cuántas enseñar.
private struct SytueFittingRows<Content: View>: View {
    let most: Int
    @ViewBuilder let content: (Int) -> Content

    var body: some View {
        if #available(iOSApplicationExtension 16.0, macOSApplicationExtension 13.0, *) {
            ViewThatFits(in: .vertical) {
                ForEach(Array((1...max(1, most)).reversed()), id: \.self) { content($0) }
            }
        } else {
            content(most)
        }
    }
}

struct SytueWidgetView: View {
    @Environment(\.widgetFamily) var family
    let entry: SytueWidgetEntry
    var configuration = SytueWidgetConfiguration()

    private var isExtraLarge: Bool {
        #if os(iOS)
        return family == .systemExtraLarge
        #else
        if #available(macOSApplicationExtension 14.0, *) {
            return family == .systemExtraLarge
        }
        return false
        #endif
    }

    private var storagePercent: Int64? {
        entry.counters.first(where: { $0.kind == "storage_percent" })?.value
    }

    private var nonStorageCounters: [SytueWidgetCounter] {
        entry.counters.filter { $0.kind != "storage_percent" }
    }

    // K7: cuántos directos enseña Cast.
    private var liveCount: Int {
        guard configuration.product == "cast" else { return 0 }
        return entry.items.filter { SytueRowKind.isLive($0) }.count
    }

    // H8: los contadores de One que van de chip en la cabecera: el correo sin leer y los
    // eventos de hoy.
    private var hubChips: [SytueWidgetCounter] {
        ["unread", "events"].compactMap { kind in
            entry.counters.first(where: { $0.kind == kind })
        }
    }

    // Los eventos de hoy de One; sin el contador (Calendar no contestó), no se sabe.
    private var eventsToday: Int64? {
        entry.counters.first(where: { $0.kind == "events" })?.value
    }

    // H6: en One, del mediano para arriba, el saludo en vez del nombre de la app.
    private func headerTitle(compact: Bool) -> Text {
        if configuration.product == "one" && !compact {
            return Text(LocalizedStringKey(SytueWidgetDates.greetingKey(for: entry.date)))
        }
        return Text(configuration.name)
    }

    private func headerBar(compact: Bool = false, showActions: Bool = false, chips: Bool = false) -> some View {
        HStack(spacing: 7) {
            SytueWidgetIcon(configuration: configuration)
                .frame(width: compact ? 20 : 22, height: compact ? 20 : 22)
                .clipShape(RoundedRectangle(cornerRadius: 5, style: .continuous))
                .accessibilityHidden(true)
            headerTitle(compact: compact)
                .font(compact ? .subheadline.weight(.semibold) : .headline)
                .lineLimit(1)
                .minimumScaleFactor(0.75)
            Spacer(minLength: 4)
            if chips {
                ForEach(hubChips, id: \.kind) { counter in
                    SytueCounterChip(counter: counter, brand: configuration.brandColor)
                }
            } else if liveCount > 0 {
                SytueLiveBadge(count: liveCount)
            } else if let badgeCounter = entry.counters.first(where: { ["unread", "pending"].contains($0.kind) }) {
                // Solo lo que pide atención: un número sin rótulo no dice si son archivos,
                // notas o canales, y parecía un aviso.
                Text(badgeCounter.value, format: .number.notation(.compactName))
                    .sytueFont(10.5, .bold)
                    .foregroundStyle(configuration.brandColor)
                    .padding(.horizontal, 6)
                    .padding(.vertical, 2)
                    .background(configuration.brandColor.opacity(0.15))
                    .clipShape(Capsule())
                    .sytueAccentable()
                    .privacySensitive()
                    .accessibilityLabel(badgeCounter.accessibleLabel)
                    .accessibilityValue(badgeCounter.accessibleValue)
            }
            if showActions {
                SytueQuickActionsBar(configuration: configuration, iconOnly: true)
            }
        }
    }

    // MARK: - Graphical Calendar Views

    // C6: cada día de la rejilla abre ese día en Calendar. Solo se pasa del mediano para
    // arriba, que es donde WidgetKit atiende Link; en el pequeño manda el widgetURL.
    private var dayLink: (Int, Int, Int) -> URL? {
        let configuration = self.configuration
        return { year, month, day in configuration.dayRoute(year: year, month: month, day: day) }
    }

    // Pequeño (2026-11-24): lo próximo, con título y hora. Antes era la rejilla del mes con
    // el siguiente evento debajo, y la rejilla de seis semanas se comía el alto: solo se
    // veían los puntos de los días ocupados. Sin nada próximo, la rejilla.
    @ViewBuilder private var calendarSmall: some View {
        if entry.items.isEmpty {
            calendarSmallGrid
        } else {
            calendarSmallAgenda
        }
    }

    private var calendarSmallAgenda: some View {
        let items = entry.items
        let next = SytueWidgetDates.nextIndex(in: items, at: entry.date)
        let day = Calendar.autoupdatingCurrent.component(.day, from: entry.date)
        return VStack(alignment: .leading, spacing: 5) {
            HStack(alignment: .top, spacing: 4) {
                VStack(alignment: .leading, spacing: -2) {
                    Text(SytueWidgetDates.weekdayTitle(for: entry.date))
                        .sytueFont(10.5, .bold)
                        .foregroundStyle(configuration.brandColor)
                        .lineLimit(1)
                        .minimumScaleFactor(0.7)
                        .sytueAccentable()
                    Text("\(day)")
                        .font(.system(size: 28, weight: .semibold, design: .rounded))
                        .lineLimit(1)
                }
                Spacer(minLength: 2)
                SytueWidgetIcon(configuration: configuration)
                    .frame(width: 15, height: 15)
                    .clipShape(RoundedRectangle(cornerRadius: 3.5, style: .continuous))
                    .accessibilityHidden(true)
            }
            SytueFittingRows(most: min(2, items.count)) { limit in
                VStack(alignment: .leading, spacing: 4) {
                    ForEach(Array(items.prefix(limit).enumerated()), id: \.offset) { index, item in
                        SytueCalendarEventRow(
                            item: item,
                            brand: configuration.brandColor,
                            referenceDate: entry.date,
                            showSubtitle: false,
                            isNext: index == next
                        )
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private var calendarSmallGrid: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(spacing: 4) {
                Text(SytueWidgetDates.monthTitle(for: entry.date))
                    .font(.system(size: 11, weight: .bold, design: .rounded))
                    .foregroundStyle(configuration.brandColor)
                    .lineLimit(1)
                    .minimumScaleFactor(0.75)
                    .sytueAccentable()
                Spacer(minLength: 2)
                SytueWidgetIcon(configuration: configuration)
                    .frame(width: 15, height: 15)
                    .clipShape(RoundedRectangle(cornerRadius: 3.5, style: .continuous))
                    .accessibilityHidden(true)
            }
            SytueCalendarMonthGridView(
                date: entry.date,
                calendarData: entry.calendar,
                brand: configuration.brandColor,
                compact: true
            )
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    // Con datos y sin eventos lo dice; sin datos (sin sesión, caducado, bloqueado), qué es la
    // app, igual en los tres casos (ADR 0078).
    private var calendarEmpty: some View {
        Text(LocalizedStringKey(entry.snapshot == nil ? configuration.descriptionKey : "widgets.noUpcoming"))
            .font(.caption)
            .foregroundStyle(.secondary)
            .lineLimit(3)
            .privacySensitive(entry.snapshot != nil)
    }

    // Los eventos, cada uno con su Link (del mediano para arriba).
    private func calendarRows(_ items: [SytueWidgetItem], most: Int, spacing: CGFloat, showSubtitle: Bool) -> some View {
        let next = SytueWidgetDates.nextIndex(in: items, at: entry.date)
        return SytueFittingRows(most: min(most, items.count)) { limit in
            VStack(alignment: .leading, spacing: spacing) {
                ForEach(Array(items.prefix(limit).enumerated()), id: \.offset) { index, item in
                    SytueRowLink(destination: configuration.route(for: item)) {
                        SytueCalendarEventRow(
                            item: item,
                            brand: configuration.brandColor,
                            referenceDate: entry.date,
                            showSubtitle: showSubtitle,
                            isNext: index == next
                        )
                    }
                }
            }
        }
    }

    private var calendarMedium: some View {
        let items = entry.items
        return HStack(alignment: .top, spacing: 12) {
            VStack(alignment: .leading, spacing: 4) {
                Text(SytueWidgetDates.monthTitle(for: entry.date))
                    .font(.system(size: 11, weight: .bold, design: .rounded))
                    .foregroundStyle(configuration.brandColor)
                    .lineLimit(1)
                    .sytueAccentable()
                SytueCalendarMonthGridView(
                    date: entry.date,
                    calendarData: entry.calendar,
                    brand: configuration.brandColor,
                    compact: true,
                    dayLink: dayLink
                )
            }
            .frame(maxWidth: .infinity, alignment: .topLeading)

            VStack(alignment: .leading, spacing: 6) {
                HStack(spacing: 6) {
                    SytueWidgetIcon(configuration: configuration)
                        .frame(width: 18, height: 18)
                        .clipShape(RoundedRectangle(cornerRadius: 4, style: .continuous))
                        .accessibilityHidden(true)
                    Text(SytueWidgetDates.shortDayHeader(for: entry.date))
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                        .minimumScaleFactor(0.75)
                    Spacer(minLength: 2)
                    SytueQuickActionsBar(configuration: configuration, iconOnly: true)
                }

                if !items.isEmpty {
                    calendarRows(items, most: 3, spacing: 5, showSubtitle: false)
                } else {
                    Spacer(minLength: 0)
                    calendarEmpty
                    Spacer(minLength: 0)
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private var calendarLarge: some View {
        let items = entry.items
        return VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 8) {
                SytueWidgetIcon(configuration: configuration)
                    .frame(width: 22, height: 22)
                    .clipShape(RoundedRectangle(cornerRadius: 5, style: .continuous))
                    .accessibilityHidden(true)
                Text(SytueWidgetDates.monthTitle(for: entry.date))
                    .font(.subheadline.weight(.bold))
                    .foregroundStyle(configuration.brandColor)
                    .lineLimit(1)
                    .sytueAccentable()
                Spacer(minLength: 4)
                SytueQuickActionsBar(configuration: configuration, iconOnly: false)
            }
            SytueCalendarMonthGridView(
                date: entry.date,
                calendarData: entry.calendar,
                brand: configuration.brandColor,
                compact: false,
                dayLink: dayLink
            )
            Divider()
            if !items.isEmpty {
                calendarRows(items, most: 5, spacing: 6, showSubtitle: true)
            } else {
                calendarEmpty
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private var calendarExtraLarge: some View {
        let items = entry.items
        return HStack(alignment: .top, spacing: 18) {
            VStack(alignment: .leading, spacing: 10) {
                HStack(spacing: 8) {
                    SytueWidgetIcon(configuration: configuration)
                        .frame(width: 24, height: 24)
                        .clipShape(RoundedRectangle(cornerRadius: 6, style: .continuous))
                        .accessibilityHidden(true)
                    Text(SytueWidgetDates.monthTitle(for: entry.date))
                        .font(.headline.weight(.bold))
                        .foregroundStyle(configuration.brandColor)
                        .sytueAccentable()
                }
                SytueCalendarMonthGridView(
                    date: entry.date,
                    calendarData: entry.calendar,
                    brand: configuration.brandColor,
                    compact: false,
                    dayLink: dayLink
                )
                Spacer(minLength: 0)
                SytueQuickActionsBar(configuration: configuration, iconOnly: false)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)

            VStack(alignment: .leading, spacing: 7) {
                Text(SytueWidgetDates.shortDayHeader(for: entry.date))
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.secondary)
                if !items.isEmpty {
                    calendarRows(items, most: 8, spacing: 7, showSubtitle: true)
                } else {
                    calendarEmpty
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    @ViewBuilder private var calendarContent: some View {
        if isExtraLarge {
            calendarExtraLarge
        } else if family == .systemLarge {
            calendarLarge
        } else if family == .systemMedium {
            calendarMedium
        } else {
            calendarSmall
        }
    }

    // MARK: - General Visual Product Views (Mail, Drive, Notes, Rooms, Contacts, Docs, Sheets, Slides, PDF, Bases, ERP, Photos, Cast, Hub)

    // Un grupo de filas, con su encabezado (P7, H8) y, en lugar de filas, una línea apagada (H7).
    private struct RowGroup {
        var title: String? = nil
        let items: [SytueWidgetItem]
        var note: String? = nil
    }

    // Las filas que caben, por grupos. En One, la agenda de hoy y después la actividad, con
    // «Nada en la agenda para hoy.» si no hay agenda (H7; sin el contador de eventos no se
    // sabe, y no se dice); en Photos, con encabezados, los álbumes y después las fotos (P7).
    // El resto, un solo grupo con las primeras `limit`, como siempre.
    private func rowGroups(_ items: [SytueWidgetItem], limit: Int, headers: Bool, notes: Bool = true) -> [RowGroup] {
        if configuration.product == "one" {
            let agenda = items.filter { SytueRowKind.isAgenda($0) }
            let activity = items.filter { !SytueRowKind.isAgenda($0) }
            let note: String? = notes && agenda.isEmpty && eventsToday != nil ? "widgets.noEventsToday" : nil
            let shownAgenda = Array(agenda.prefix(activity.isEmpty ? limit : (limit + 1) / 2))
            let used = note == nil ? shownAgenda.count : 1
            let shownActivity = Array(activity.prefix(max(0, limit - used)))
            var groups = [RowGroup]()
            if !shownAgenda.isEmpty || note != nil {
                groups.append(RowGroup(title: headers ? "widgets.today" : nil, items: shownAgenda, note: note))
            }
            if !shownActivity.isEmpty {
                groups.append(RowGroup(title: headers ? "widgets.recent" : nil, items: shownActivity))
            }
            return groups
        }
        if configuration.product == "photos" && headers {
            let albums = items.filter { SytueRowKind.isAlbum($0) }
            let photos = items.filter { !SytueRowKind.isAlbum($0) }
            if !albums.isEmpty && !photos.isEmpty {
                // Los dos encabezados ocupan lo que una fila.
                let shownAlbums = Array(albums.prefix(max(1, min(3, limit - 2))))
                let shownPhotos = Array(photos.prefix(max(1, limit - 1 - shownAlbums.count)))
                return [RowGroup(title: "widgets.albums", items: shownAlbums),
                        RowGroup(title: "widgets.recent", items: shownPhotos)]
            }
        }
        return [RowGroup(items: Array(items.prefix(limit)))]
    }

    // Las filas, cada una con su Link (del mediano para arriba), y los encabezados y la
    // línea apagada de sus grupos, si los hay.
    private func rowList(_ groups: [RowGroup], spacing: CGFloat, showSubtitle: Bool, links: Bool) -> some View {
        VStack(alignment: .leading, spacing: spacing) {
            ForEach(Array(groups.enumerated()), id: \.offset) { index, group in
                if let title = group.title {
                    Text(LocalizedStringKey(title))
                        .sytueFont(10, .bold)
                        .textCase(.uppercase)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                        .padding(.top, index > 0 ? 3 : 0)
                }
                if let note = group.note {
                    Text(LocalizedStringKey(note))
                        .font(.caption)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                        .minimumScaleFactor(0.8)
                        .privacySensitive()
                }
                ForEach(Array(group.items.enumerated()), id: \.offset) { _, item in
                    productRow(item, showSubtitle: showSubtitle, destination: links ? configuration.route(for: item) : nil)
                }
            }
        }
    }

    // El dibujo de cada fila: la agenda de One, como un evento de Calendar (la hora del
    // teléfono, «Todo el día», «Ahora» y lo ya terminado apagado: H3, H5); el resto, el de
    // su producto.
    @ViewBuilder private func productRow(_ item: SytueWidgetItem, showSubtitle: Bool, destination: URL?) -> some View {
        if configuration.product == "one" && SytueRowKind.isAgenda(item) {
            SytueRowLink(destination: destination) {
                SytueCalendarEventRow(item: item, brand: configuration.brandColor, referenceDate: entry.date,
                                      showSubtitle: showSubtitle)
            }
        } else {
            SytueProductItemRow(product: configuration.product, item: item, brand: configuration.brandColor,
                                referenceDate: entry.date, showSubtitle: showSubtitle,
                                section: configuration.section, destination: destination)
        }
    }

    private var productSmall: some View {
        let items = entry.items
        return VStack(alignment: .leading, spacing: 6) {
            headerBar(compact: true, showActions: false)
            if let pct = storagePercent {
                SytueStorageBarView(percent: pct, brand: configuration.brandColor, compact: true)
            }
            if !items.isEmpty {
                SytueFittingRows(most: storagePercent != nil ? 1 : 2) { limit in
                    rowList(rowGroups(items, limit: limit, headers: false, notes: false), spacing: 4, showSubtitle: false, links: false)
                }
            } else if let counter = nonStorageCounters.first {
                Spacer(minLength: 0)
                SytueWidgetCounterView(counter: counter, brand: configuration.brandColor)
                Spacer(minLength: 0)
            } else if storagePercent == nil {
                // Missing, locked, expired and signed-out states share one neutral
                // presentation. It never invents zero counts or an account state.
                Spacer(minLength: 0)
                Text(LocalizedStringKey(configuration.descriptionKey))
                    .font(.caption)
                    .foregroundStyle(.secondary)
                    .lineLimit(3)
                Spacer(minLength: 0)
                SytueWidgetActionLabel(action: "open")
                    .font(.caption2.weight(.semibold))
                    .foregroundStyle(configuration.brandColor)
                    .sytueAccentable()
            } else {
                Spacer(minLength: 0)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private var productMedium: some View {
        let items = entry.items
        return VStack(alignment: .leading, spacing: 6) {
            headerBar(compact: false, showActions: true)
            if let pct = storagePercent {
                SytueStorageBarView(percent: pct, brand: configuration.brandColor, compact: true)
            }
            if !items.isEmpty {
                SytueFittingRows(most: storagePercent != nil ? 2 : 3) { limit in
                    rowList(rowGroups(items, limit: limit, headers: false), spacing: 4, showSubtitle: items.count <= 2, links: true)
                }
            } else if !nonStorageCounters.isEmpty {
                Spacer(minLength: 0)
                HStack(alignment: .top, spacing: 14) {
                    ForEach(Array(nonStorageCounters.prefix(3)), id: \.kind) { counter in
                        SytueWidgetCounterView(counter: counter, brand: configuration.brandColor)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                }
                Spacer(minLength: 0)
            } else if storagePercent == nil {
                Spacer(minLength: 0)
                SytueEmptyStateView(configuration: configuration, showsSymbol: false)
                Spacer(minLength: 0)
            } else {
                Spacer(minLength: 0)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private var productLarge: some View {
        let items = entry.items
        // H8: en One, con filas, los contadores van de chip en la cabecera.
        let chips = configuration.product == "one" && !items.isEmpty
        return VStack(alignment: .leading, spacing: 8) {
            headerBar(compact: false, showActions: true, chips: chips)
            if !nonStorageCounters.isEmpty && !chips {
                HStack(alignment: .top, spacing: 14) {
                    ForEach(Array(nonStorageCounters.prefix(3)), id: \.kind) { counter in
                        SytueWidgetCounterView(counter: counter, brand: configuration.brandColor, compact: !items.isEmpty)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                }
            }
            if let pct = storagePercent {
                SytueStorageBarView(percent: pct, brand: configuration.brandColor, compact: false)
            }
            if !items.isEmpty {
                Divider()
                SytueFittingRows(most: 6) { limit in
                    rowList(rowGroups(items, limit: limit, headers: true), spacing: 6, showSubtitle: true, links: true)
                }
            } else if entry.snapshot == nil || (nonStorageCounters.isEmpty && storagePercent == nil) {
                Spacer(minLength: 0)
                SytueEmptyStateView(configuration: configuration)
                Spacer(minLength: 0)
            } else {
                Spacer(minLength: 0)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private var productExtraLarge: some View {
        let items = entry.items
        return HStack(alignment: .top, spacing: 18) {
            VStack(alignment: .leading, spacing: 10) {
                headerBar(compact: false, showActions: false)
                if !nonStorageCounters.isEmpty {
                    VStack(alignment: .leading, spacing: 8) {
                        ForEach(Array(nonStorageCounters.prefix(3)), id: \.kind) { counter in
                            SytueWidgetCounterView(counter: counter, brand: configuration.brandColor)
                        }
                    }
                }
                if let pct = storagePercent {
                    SytueStorageBarView(percent: pct, brand: configuration.brandColor, compact: false)
                }
                Spacer(minLength: 0)
                // Sin filas, la acción va con el estado vacío de la derecha.
                if !items.isEmpty {
                    SytueQuickActionsBar(configuration: configuration, iconOnly: false)
                }
            }
            .frame(maxWidth: 200, maxHeight: .infinity, alignment: .topLeading)

            VStack(alignment: .leading, spacing: 6) {
                if !items.isEmpty {
                    SytueFittingRows(most: 6) { limit in
                        rowList(rowGroups(items, limit: limit, headers: true), spacing: 6, showSubtitle: true, links: true)
                    }
                } else {
                    Spacer(minLength: 0)
                    SytueEmptyStateView(configuration: configuration)
                    Spacer(minLength: 0)
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    // H8: One en XL, con el saludo y los dos chips arriba y, debajo, «Hoy» y «Recientes»
    // en dos columnas.
    private var oneExtraLarge: some View {
        let groups = rowGroups(entry.items, limit: 12, headers: true).map { group in
            RowGroup(title: group.title, items: Array(group.items.prefix(6)), note: group.note)
        }
        return VStack(alignment: .leading, spacing: 10) {
            headerBar(compact: false, showActions: false, chips: true)
            HStack(alignment: .top, spacing: 18) {
                ForEach(Array(groups.enumerated()), id: \.offset) { _, group in
                    rowList([group], spacing: 6, showSubtitle: true, links: true)
                        .frame(maxWidth: .infinity, alignment: .topLeading)
                }
            }
            Spacer(minLength: 0)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    @ViewBuilder private var regularContent: some View {
        if configuration.product == "calendar" {
            calendarContent
        } else if isExtraLarge {
            if configuration.product == "one" && !entry.items.isEmpty {
                oneExtraLarge
            } else {
                productExtraLarge
            }
        } else if family == .systemLarge {
            productLarge
        } else if family == .systemMedium {
            productMedium
        } else {
            productSmall
        }
    }

    // MARK: - iOS Lock Screen Accessory Views

    #if os(iOS)
    // C8: cuándo, en la pantalla de bloqueo: «Ahora» si está en curso; si empieza en menos
    // de una hora, la hora y la cuenta atrás viva; si no, la hora (o el día, C4).
    @ViewBuilder private func accessoryWhen(_ item: SytueWidgetItem) -> some View {
        let time = SytueWidgetDates.itemTime(startAt: item.startAt, endAt: item.endAt,
                                             isAllDay: item.isAllDay, reference: entry.date)
        if SytueWidgetDates.isOngoing(item, at: entry.date) {
            Text(LocalizedStringKey("widgets.now")).bold()
        } else if let start = SytueWidgetDates.soonStart(item, at: entry.date) {
            Text(time) + Text(verbatim: " · ") + Text(start, style: .relative)
        } else {
            Text(time)
        }
    }

    // C8: la rectangular de Calendar, con la barra del color del evento que enseña (el que
    // está en curso, el siguiente o, si no, el primero), su título y cuándo.
    private func calendarRectangular(_ item: SytueWidgetItem) -> some View {
        HStack(alignment: .center, spacing: 6) {
            RoundedRectangle(cornerRadius: 2, style: .continuous)
                .fill(SytueWidgetPalette.color(hex: item.colorText, fallback: configuration.brandColor))
                .frame(width: 4)
                .padding(.vertical, 2)
                .sytueAccentable()
                .privacySensitive()
            VStack(alignment: .leading, spacing: 1) {
                HStack(spacing: 4) {
                    Image(systemName: configuration.productSymbol)
                        .font(.caption.weight(.semibold))
                    Text(SytueWidgetDates.shortDayHeader(for: entry.date))
                        .font(.headline)
                        .lineLimit(1)
                }
                Text(item.title)
                    .font(.caption.weight(.semibold))
                    .lineLimit(1)
                    .privacySensitive()
                accessoryWhen(item)
                    .font(.caption)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .privacySensitive()
            }
            Spacer(minLength: 0)
        }
    }

    @available(iOSApplicationExtension 16.0, *)
    @ViewBuilder private var accessoryContent: some View {
        switch family {
        case .accessoryInline:
            if configuration.product == "calendar" {
                if let item = SytueWidgetDates.featured(in: entry.items, at: entry.date) {
                    // C8: lo que está en curso, «Ahora · título»; si no, la hora del siguiente.
                    let time = SytueWidgetDates.isOngoing(item, at: entry.date)
                        ? NSLocalizedString("widgets.now", comment: "")
                        : SytueWidgetDates.itemTime(startAt: item.startAt, endAt: 0, isAllDay: item.isAllDay, reference: entry.date)
                    Label(time.isEmpty ? item.title : time + " · " + item.title, systemImage: configuration.productSymbol)
                        .privacySensitive()
                } else {
                    Label(entry.snapshot == nil ? configuration.name : NSLocalizedString("widgets.noUpcoming", comment: ""),
                          systemImage: configuration.productSymbol)
                }
            } else if let firstItem = entry.items.first {
                Label(firstItem.title, systemImage: configuration.productSymbol)
                    .privacySensitive()
            } else if let counter = entry.counters.first {
                Label {
                    if counter.kind == "storage_percent" {
                        Text(Double(counter.value) / 100, format: .percent.precision(.fractionLength(0)))
                    } else {
                        Text(counter.value, format: .number.notation(.compactName))
                    }
                } icon: {
                    Image(systemName: configuration.productSymbol)
                }
                .privacySensitive()
            } else {
                Label(configuration.name, systemImage: configuration.productSymbol)
            }
        case .accessoryCircular:
            ZStack {
                AccessoryWidgetBackground()
                if configuration.product == "calendar" {
                    if let next = SytueWidgetDates.nextToday(in: entry.items, at: entry.date) {
                        // C8: la hora del siguiente evento de hoy.
                        VStack(spacing: 0) {
                            Image(systemName: "calendar")
                                .font(.system(size: 10, weight: .semibold))
                            Text(SytueWidgetDates.time(Date(timeIntervalSince1970: TimeInterval(next.startAt))))
                                .font(.system(size: 13, weight: .bold, design: .rounded))
                                .lineLimit(1)
                                .minimumScaleFactor(0.6)
                                .privacySensitive()
                        }
                        .padding(.horizontal, 4)
                    } else {
                        // Sin nada más hoy, el día del mes.
                        let day = Calendar.autoupdatingCurrent.component(.day, from: entry.date)
                        VStack(spacing: 0) {
                            Image(systemName: "calendar")
                                .font(.system(size: 10, weight: .semibold))
                            Text("\(day)")
                                .font(.system(size: 18, weight: .bold, design: .rounded))
                        }
                    }
                } else if let counter = entry.counters.first, counter.kind == "storage_percent" {
                    // La cuota es una proporción: un anillo, no un «87» suelto.
                    Gauge(value: Double(counter.value), in: 0...100) {
                        Image(systemName: configuration.productSymbol)
                    } currentValueLabel: {
                        Text(Double(counter.value) / 100, format: .percent.precision(.fractionLength(0)))
                    }
                    .gaugeStyle(.accessoryCircularCapacity)
                    .privacySensitive()
                } else if let counter = entry.counters.first {
                    VStack(spacing: 1) {
                        Image(systemName: configuration.productSymbol)
                            .font(.system(size: 11, weight: .semibold))
                        Text(counter.value, format: .number.notation(.compactName))
                            .font(.system(size: 14, weight: .bold, design: .rounded))
                            .privacySensitive()
                    }
                } else {
                    Image(systemName: configuration.productSymbol)
                        .font(.title3)
                }
            }
        default:
            if configuration.product == "calendar",
               let featured = SytueWidgetDates.featured(in: entry.items, at: entry.date) {
                calendarRectangular(featured)
                    .frame(maxWidth: .infinity, alignment: .leading)
            } else {
                genericRectangular
            }
        }
    }

    // La rectangular del resto (y de Calendar sin nada que enseñar): el nombre y las dos
    // primeras filas, o el contador.
    private var genericRectangular: some View {
        VStack(alignment: .leading, spacing: 2) {
            HStack(spacing: 4) {
                Image(systemName: configuration.productSymbol)
                    .font(.caption.weight(.semibold))
                Text(configuration.product == "calendar"
                     ? SytueWidgetDates.shortDayHeader(for: entry.date)
                     : configuration.name)
                    .font(.headline)
                    .lineLimit(1)
            }
            if !entry.items.isEmpty {
                ForEach(Array(entry.items.prefix(2).enumerated()), id: \.offset) { _, item in
                    Text(item.title)
                        .font(.caption)
                        .lineLimit(1)
                        .privacySensitive()
                }
            } else if configuration.product == "calendar" && entry.snapshot != nil {
                Text(LocalizedStringKey("widgets.noUpcoming")).font(.caption).lineLimit(2)
            } else if let counter = entry.counters.first {
                SytueWidgetCounterView(counter: counter, brand: configuration.brandColor, compact: true)
            } else {
                SytueWidgetActionLabel(action: "open").font(.caption)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
    #endif

    // El contenido con, debajo, de cuándo es el dato si ya no es fresco. Con la lectura
    // protegida, el marco con el marcador: no se sabe qué hay, no «no hay nada».
    @ViewBuilder private var framedContent: some View {
        VStack(alignment: .leading, spacing: 2) {
            regularContent
            if let stale = entry.staleLabel {
                Text(stale)
                    .font(.caption2)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .minimumScaleFactor(0.8)
            }
            if let hint = entry.openHint {
                Text(hint)
                    .font(.caption2)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .minimumScaleFactor(0.8)
            }
        }
        .redacted(reason: entry.isProtected ? .placeholder : [])
    }

    @ViewBuilder private var homeContent: some View {
        if #available(iOSApplicationExtension 17.0, macOSApplicationExtension 14.0, *), let canvas = entry.canvas {
            SytueCanvasView(canvas: canvas, items: entry.items, configuration: configuration, native: framedContent)
        } else {
            framedContent
        }
    }

    // La fila que manda en el toque donde no hay Link por fila (el pequeño y la pantalla de
    // bloqueo): en Calendar, el evento que se enseña; en el resto, su única fila, si solo hay
    // una.
    private var tapItem: SytueWidgetItem? {
        guard configuration.product == "calendar" else { return entry.items.count == 1 ? entry.items.first : nil }
        #if os(iOS)
        if #available(iOSApplicationExtension 16.0, *) {
            if family == .accessoryCircular { return SytueWidgetDates.nextToday(in: entry.items, at: entry.date) }
            if [.accessoryRectangular, .accessoryInline].contains(family) {
                return SytueWidgetDates.featured(in: entry.items, at: entry.date)
            }
        }
        #endif
        return entry.items.first
    }

    // A dónde lleva tocar el widget entero: a `tapItem` o, si no hay, a la app; Calendar, a
    // hoy, que es lo que enseña (la app se quedaba en el día que tuviera abierto).
    private var tapRoute: URL? {
        let conLinks = [.systemMedium, .systemLarge].contains(family) || isExtraLarge
        if !conLinks, let item = tapItem, let route = configuration.route(for: item) { return route }
        return configuration.openRoute(at: entry.date)
    }

    @ViewBuilder var body: some View {
        #if os(iOS)
        if #available(iOSApplicationExtension 16.0, *),
           [.accessoryRectangular, .accessoryCircular, .accessoryInline].contains(family) {
            accessoryContent
                .redacted(reason: entry.isProtected ? .placeholder : [])
                .modifier(SytueWidgetBackground(brand: configuration.brandColor))
                .widgetURL(tapRoute)
        } else {
            homeContent
                .modifier(SytueWidgetBackground(brand: configuration.brandColor))
                .widgetURL(tapRoute)
        }
        #else
        homeContent
            .modifier(SytueWidgetBackground(brand: configuration.brandColor))
            .widgetURL(tapRoute)
        #endif
    }
}

struct SytueActionWidgetView: View {
    @Environment(\.widgetFamily) var family
    let action: String
    var configuration = SytueWidgetConfiguration()

    private var title: some View {
        SytueWidgetActionLabel(action: action, product: configuration.product).lineLimit(2).minimumScaleFactor(0.8)
    }

    @ViewBuilder private var content: some View {
        #if os(iOS)
        if #available(iOSApplicationExtension 16.0, *), family == .accessoryInline {
            SytueWidgetActionLabel(action: action, product: configuration.product)
        } else if #available(iOSApplicationExtension 16.0, *), family == .accessoryCircular {
            ZStack {
                AccessoryWidgetBackground()
                Image(systemName: SytueWidgetActions.symbol(for: action, product: configuration.product)).font(.title2)
            }
            .accessibilityLabel(Text(LocalizedStringKey(SytueWidgetActions.label(for: action, product: configuration.product))))
        } else if #available(iOSApplicationExtension 16.0, *), family == .accessoryRectangular {
            VStack(alignment: .leading, spacing: 2) {
                Text(configuration.name).font(.headline).lineLimit(1)
                title.font(.caption)
            }
        } else {
            regular
        }
        #else
        regular
        #endif
    }

    private var regular: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                SytueWidgetIcon(configuration: configuration)
                    .frame(width: 24, height: 24)
                    .clipShape(RoundedRectangle(cornerRadius: 6, style: .continuous))
                    .accessibilityHidden(true)
                Text(configuration.name)
                    .font(.headline)
                    .lineLimit(1)
                    .minimumScaleFactor(0.8)
            }
            Spacer(minLength: 0)
            HStack(spacing: 8) {
                ZStack {
                    Circle()
                        .fill(configuration.brandColor.opacity(0.16))
                        .frame(width: 32, height: 32)
                    Image(systemName: SytueWidgetActions.symbol(for: action, product: configuration.product))
                        .font(.system(size: 14, weight: .bold))
                        .foregroundStyle(configuration.brandColor)
                        .sytueAccentable()
                }
                Text(LocalizedStringKey(SytueWidgetActions.label(for: action, product: configuration.product)))
                    .font(.subheadline.weight(.semibold))
                    .lineLimit(2)
                    .minimumScaleFactor(0.8)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .leading)
    }

    var body: some View {
        content
            .modifier(SytueWidgetBackground(brand: configuration.brandColor))
            .widgetURL(configuration.actions[action])
    }
}

private func summaryFamilies() -> [WidgetFamily] {
    #if os(iOS)
    if #available(iOSApplicationExtension 16.0, *) {
        return [
            .systemSmall, .systemMedium, .systemLarge, .systemExtraLarge,
            .accessoryRectangular, .accessoryCircular, .accessoryInline,
        ]
    }
    return [.systemSmall, .systemMedium, .systemLarge, .systemExtraLarge]
    #else
    if #available(macOSApplicationExtension 14.0, *) {
        return [.systemSmall, .systemMedium, .systemLarge, .systemExtraLarge]
    }
    return [.systemSmall, .systemMedium, .systemLarge]
    #endif
}

private func actionFamilies() -> [WidgetFamily] {
    #if os(iOS)
    if #available(iOSApplicationExtension 16.0, *) {
        return [.systemSmall, .systemMedium, .accessoryCircular, .accessoryRectangular, .accessoryInline]
    }
    #endif
    return [.systemSmall, .systemMedium]
}

// El widget de resumen de un producto: el del binario o el de una sección de Sytue One.
private func summaryConfiguration(_ configuration: SytueWidgetConfiguration) -> some WidgetConfiguration {
    // Keep the installed kind stable when adding action widgets to the bundle.
    StaticConfiguration(kind: configuration.kind, provider: SytueWidgetProvider(configuration: configuration)) { entry in
        SytueWidgetView(entry: entry, configuration: configuration)
    }
    .configurationDisplayName(Text(configuration.name))
    .description(Text(LocalizedStringKey(configuration.descriptionKey)))
    .supportedFamilies(summaryFamilies())
}

struct SytueSummaryWidget: Widget {
    init() {}

    var body: some WidgetConfiguration {
        summaryConfiguration(SytueWidgetConfiguration())
    }
}

private func actionConfiguration(_ action: String,
                                 _ configuration: SytueWidgetConfiguration = SytueWidgetConfiguration()) -> some WidgetConfiguration {
    StaticConfiguration(kind: configuration.kind + "." + action, provider: SytueWidgetActionProvider()) { _ in
        SytueActionWidgetView(action: action, configuration: configuration)
    }
    .configurationDisplayName(Text(LocalizedStringKey(SytueWidgetActions.label(for: action, product: configuration.product))))
    .description(Text(configuration.name))
    .supportedFamilies(actionFamilies())
}

// WidgetKit requires a parameterless init for each widget type. Keep distinct
// types for the actions while sharing their provider, view and configuration.
// The «search» widget was removed on 2026-11-24 (ADR 0078): it added nothing.
struct SytueComposeWidget: Widget {
    var body: some WidgetConfiguration {
        actionConfiguration("compose")
    }
}

struct SytueCreateWidget: Widget {
    var body: some WidgetConfiguration {
        actionConfiguration("create")
    }
}

// «Añadir fotos» de Photos: abre el selector del sistema; lo elegido se sube al confirmarlo.
struct SytueUploadWidget: Widget {
    var body: some WidgetConfiguration {
        actionConfiguration("upload")
    }
}

// LOS WIDGETS DE LAS SECCIONES DE SYTUE ONE (solo en las tiendas de Apple). Un binario,
// una extensión: la de Sytue One lleva los widgets del Hub y los de cada sección
// (Docus, Notes, Drive…), cada uno con su `kind` (`eu.sytue.one.widgets.<producto>`), su
// nombre, sus acciones y su snapshot (`eu.sytue.one.<producto>.json`). Qué secciones y
// qué acciones lo dicen los indicadores que pone tools/generar-xcode en el target
// `<app>-widgets-conjunto` (SYTUE_WIDGET_SECCION_<PRODUCTO> y …_ACCION); los datos, el
// `SytueWidgetSecciones` de su Info.plist. Un tipo por sección porque WidgetKit crea cada
// widget con `init()`.
protocol SytueWidgetSection {
    static var product: String { get }
}

enum SytueSectionDocs: SytueWidgetSection { static let product = "docs" }
enum SytueSectionSheets: SytueWidgetSection { static let product = "sheets" }
enum SytueSectionSlides: SytueWidgetSection { static let product = "slides" }
enum SytueSectionPDF: SytueWidgetSection { static let product = "pdf" }
enum SytueSectionDrive: SytueWidgetSection { static let product = "drive" }
enum SytueSectionPhotos: SytueWidgetSection { static let product = "photos" }
enum SytueSectionCast: SytueWidgetSection { static let product = "cast" }
enum SytueSectionBases: SytueWidgetSection { static let product = "bases" }
enum SytueSectionERP: SytueWidgetSection { static let product = "erp" }
enum SytueSectionContacts: SytueWidgetSection { static let product = "contacts" }

struct SytueSectionSummaryWidget<S: SytueWidgetSection>: Widget {
    init() {}

    var body: some WidgetConfiguration {
        summaryConfiguration(SytueWidgetConfiguration(section: S.product))
    }
}

// La acción rápida de la sección (Nuevo documento, Nueva nota, Añadir fotos…).
struct SytueSectionActionWidget<S: SytueWidgetSection>: Widget {
    init() {}

    var body: some WidgetConfiguration {
        let configuration = SytueWidgetConfiguration(section: S.product)
        return actionConfiguration(configuration.quickAction ?? "open", configuration)
    }
}

// Una sección con acción: su resumen y su acción, juntos para que el bloque de las
// secciones no pase de diez.
struct SytueSectionWithActionWidgets<S: SytueWidgetSection>: WidgetBundle {
    var body: some Widget {
        SytueSectionSummaryWidget<S>()
        SytueSectionActionWidget<S>()
    }
}

// WidgetBundleBuilder admite diez por bloque: una por sección, con su acción dentro. Una
// sección más pide otro bloque. Solo en la extensión de un conjunto, que siempre tiene
// alguna sección: un bloque vacío no compila.
#if SYTUE_WIDGET_CONJUNTO
struct SytueSectionWidgets: WidgetBundle {
    var body: some Widget {
        #if SYTUE_WIDGET_SECCION_DOCS_ACCION
        SytueSectionWithActionWidgets<SytueSectionDocs>().body
        #elseif SYTUE_WIDGET_SECCION_DOCS
        SytueSectionSummaryWidget<SytueSectionDocs>()
        #endif
        #if SYTUE_WIDGET_SECCION_SHEETS_ACCION
        SytueSectionWithActionWidgets<SytueSectionSheets>().body
        #elseif SYTUE_WIDGET_SECCION_SHEETS
        SytueSectionSummaryWidget<SytueSectionSheets>()
        #endif
        #if SYTUE_WIDGET_SECCION_SLIDES_ACCION
        SytueSectionWithActionWidgets<SytueSectionSlides>().body
        #elseif SYTUE_WIDGET_SECCION_SLIDES
        SytueSectionSummaryWidget<SytueSectionSlides>()
        #endif
        #if SYTUE_WIDGET_SECCION_PDF
        SytueSectionSummaryWidget<SytueSectionPDF>()
        #endif
        #if SYTUE_WIDGET_SECCION_DRIVE
        SytueSectionSummaryWidget<SytueSectionDrive>()
        #endif
        #if SYTUE_WIDGET_SECCION_PHOTOS_ACCION
        SytueSectionWithActionWidgets<SytueSectionPhotos>().body
        #elseif SYTUE_WIDGET_SECCION_PHOTOS
        SytueSectionSummaryWidget<SytueSectionPhotos>()
        #endif
        #if SYTUE_WIDGET_SECCION_CAST
        SytueSectionSummaryWidget<SytueSectionCast>()
        #endif
        #if SYTUE_WIDGET_SECCION_BASES
        SytueSectionSummaryWidget<SytueSectionBases>()
        #endif
        #if SYTUE_WIDGET_SECCION_ERP
        SytueSectionSummaryWidget<SytueSectionERP>()
        #endif
        #if SYTUE_WIDGET_SECCION_CONTACTS_ACCION
        SytueSectionWithActionWidgets<SytueSectionContacts>().body
        #elseif SYTUE_WIDGET_SECCION_CONTACTS
        SytueSectionSummaryWidget<SytueSectionContacts>()
        #endif
    }
}
#endif

@main
struct SytueWidgets: WidgetBundle {
    var body: some Widget {
        SytueSummaryWidget()
        // The signed target gets these flags from its FyneApp.toml. WidgetBundle
        // only permits availability conditions, not runtime metadata conditions.
        #if SYTUE_WIDGET_ACTION_COMPOSE
        SytueComposeWidget()
        #endif
        #if SYTUE_WIDGET_ACTION_CREATE
        SytueCreateWidget()
        #endif
        #if SYTUE_WIDGET_ACTION_UPLOAD
        SytueUploadWidget()
        #endif
        #if SYTUE_WIDGET_CONJUNTO
        SytueSectionWidgets().body
        #endif
    }
}
