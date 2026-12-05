# Dispatch app: ticket board (SwiftUI front end)

Dispatch is the iOS app dispatchers use to see and move shipments. It talks to the Go service in `company/shipments` through `HTTPShipmentsAPI`. All logic lives in `ShipmentListModel` (DispatchCore), so most tickets are tested without any UI. The SwiftUI views in DispatchUI are for previews and for running the app.

**Run it for real:** start the Go API (`go run ./company/shipments/cmd/shipmentsd`), create an iOS App project in Xcode, add this folder as a local package, and set the root view to `ShipmentListView(model: .live())`. (Allow `http://localhost` in Info.plist's App Transport Security settings for the simulator.)

**Workflow:** branch, delete the `.disabled(...)` trait in the ticket's test, watch it fail (`swift test`), fix, run everything, commit, PR, then `go run ./coach log FE-101 done`.

## L1: bugs

**FE-101 · Bug · loading page 2 duplicates shipments.** Dispatchers scroll to the bottom and see the first page again. Test: `FE1Tests.swift`.

**FE-102 · Bug · error banner never clears after a successful retry.** Test: `FE1Tests.swift`.

**FE-103 · Bug · weights show as "1200.0 kg".** Product wants "1,200 kg" and "12.5 kg" in US English, and other locales formatted for them. Use `FormatStyle` (`.number.locale(...)`) or `NumberFormatter`. Test: `FE1Tests.swift`.

## L2: features

**FE-201 · Pull to refresh resets paging.** `refresh()` currently loads the *next* page. Test: `FE2Tests.swift`.

**FE-202 · Search with 300 ms debounce and stale-result protection.** Use the injected `sleep`, and make sure a slow older search can't overwrite a newer one (a token or task-cancellation approach). An empty query restores the list. In the PR: why does `.task(id: query)` in the view already cancel the previous task, and why do you still need protection in the model? Test: `FE2Tests.swift`.

## L3

**FE-203 · Optimistic status update with rollback.** Update the row immediately, call the API, and on failure restore the old status and show a message. In the PR: what happens if two updates to the same shipment overlap? Test: `FE2Tests.swift`.

## Spec tickets (L3+): you write the tests

Senior engineers write their own tests. Each spec lists acceptance criteria; turn every bullet into a test first.

**FE-301 · Offline cache with a stale banner.** Persist the last loaded list (Codable to the caches directory). When loading fails, show cached data with "Last updated 2 h ago". Don't block the main actor on disk IO.

**FE-302 · Accessibility pass.** VoiceOver reads each row as "NWK to CHI, 1,200 kilograms, In transit". Works at the largest Dynamic Type size without truncating the status. The status badge doesn't rely on colour alone.

**FE-303 · Shipment detail with status timeline.** A detail screen with the route and a vertical timeline of statuses; advancing status asks for confirmation (`confirmationDialog`) and uses FE-203's optimistic update.

**FE-304 · Settings screen.** Base URL and page size stored with `@AppStorage`; changing the base URL recreates the API client.

**FE-305 · Push notification deep link.** A (simulated) notification payload with a shipment ID opens that shipment's detail, even from a cold start. Model navigation as state (`NavigationPath`).

**FE-306 · Home screen widget.** WidgetKit widget showing counts per status; shares data through an App Group.

**FE-307 · Snapshot or UI tests.** UI test that launches with a fake API (launch argument) and checks the empty, error and loaded states.

**FE-308 · Localization.** String catalog; Spanish translation; numbers and weights formatted per locale; pluralised "%d shipments".

**FE-309 · Design tokens and dark mode.** Colours, spacing and type in one place; every screen correct in dark mode and with Increase Contrast.

**FE-310 · Networking layer with token refresh.** Add bearer-token auth; when a request gets 401, refresh the token once (concurrent requests must share one refresh — use an actor) and retry.

**FE-311 · 10,000 rows without jank.** Seed 10k shipments; profile scrolling with Instruments; fix what you find (identity, heavy work in `body`, formatter allocation). Record before and after numbers in the PR.

**FE-312 · New shipment form.** Origin, destination, weight; validation as pure tested functions; submit disabled until valid; server errors shown inline; no double submit.

**FE-313 · Route map.** MapKit view of origin and destination hubs (a hard-coded hub coordinate table is fine).

**FE-314 · Image attachments.** Attach photos of a damaged pallet with PhotosPicker; downsample before upload; show progress.

**FE-315 · Modularise.** Split into feature packages (List, Detail, Settings) with a shared Core; no feature imports another feature.
