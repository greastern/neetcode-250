from . import q, role

role("ios")

# ---------------------------------------------------------------- Swift language
q("IOS-SW-01", "swift", "What's the difference between a struct and a class in Swift? When do you use each?",
  "Value versus reference semantics: the first Swift question in most loops.", "explain",
  "struct: value type, copied on assignment; class: reference type, shared|classes have inheritance, identity (===) and deinit; structs don't|structs are safer for concurrency and default in Swift; use a class for identity or shared mutable state|copy-on-write keeps large value types cheap",
  "says structs are always on the stack", "What's copy-on-write and how would you implement it?", 1)
q("IOS-SW-02", "swift", "Explain optionals, and the ways to unwrap them safely.",
  "Swift fundamentals.", "explain",
  "an optional is an enum: some value or none|if let, guard let, ?? default, optional chaining|force unwrap only when nil is a programmer error|map and flatMap on optionals",
  "force unwraps everywhere", "", 1)
q("IOS-SW-03", "swift", "What is protocol-oriented programming? Give an example.",
  "Swift design style.", "explain",
  "protocols define capabilities; types conform, including structs and enums|protocol extensions give default implementations|composition instead of deep class hierarchies|example: a Cache protocol with an in-memory and a disk implementation, swapped in tests",
  "", "What's the difference between a protocol extension default and a requirement?", 2)
q("IOS-SW-04", "swift", "Explain `some` versus `any` in Swift.",
  "Modern Swift generics.", "explain",
  "some: opaque type; one concrete type chosen by the implementation, known to the compiler|any: existential box; any conforming type at run time, with dynamic dispatch and boxing cost|some View in SwiftUI keeps type information for performance|prefer some or generics; use any for heterogeneous collections",
  "", "", 2)
q("IOS-SW-05", "swift", "How do enums with associated values help you model state?",
  "Modelling skill.", "explain",
  "each case carries its own data (e.g. loading, loaded([Item]), failed(Error))|impossible states can't be represented|switch forces you to handle every case|example from a real screen",
  "", "", 1)
q("IOS-SW-06", "swift", "What are property wrappers and result builders?",
  "Language features behind SwiftUI.", "explain",
  "property wrapper: reusable get/set logic attached to a property (@State, @Published, a custom @Clamped)|projected value with $|result builder: turns a list of statements into one value (ViewBuilder)|example of a custom one",
  "", "", 2)
q("IOS-SW-07", "swift", "How does error handling work in Swift? When would you use Result?",
  "Swift error handling.", "explain",
  "throws, try, do/catch; errors conform to Error|try? and try! and when each is fine|typed throws in Swift 6|Result for storing or passing outcomes, mostly replaced by async throws",
  "", "", 1)

# ---------------------------------------------------------------- memory
q("IOS-MEM-01", "memory", "How does ARC work, and how do retain cycles happen?",
  "Memory management: asked in almost every iOS loop.", "explain",
  "ARC counts strong references and frees an object when the count hits zero|retain cycle: two objects hold each other strongly, so neither is freed|common cases: closures capturing self, delegates, parent and child|fix with weak or unowned",
  "", "How would you find a leak in a real app?", 1)
q("IOS-MEM-02", "memory", "weak versus unowned: what's the difference and when do you use each?",
  "Precision on memory.", "explain",
  "weak: optional, becomes nil when the object is freed|unowned: non-optional, crashes if accessed after free|weak for delegates and most closures|unowned only when the other object definitely outlives the reference",
  "", "", 1)
q("IOS-MEM-03", "memory", "Explain capture lists in closures, with an example of a leak and the fix.",
  "Closures and memory.", "explain",
  "closures capture variables strongly by default|[weak self] breaks a cycle when self owns the closure|guard let self inside|not every closure needs weak self (non-escaping, or self doesn't own it)",
  "puts [weak self] everywhere without reason", "", 2)

# ---------------------------------------------------------------- concurrency
q("IOS-CON-01", "concurrency", "Explain async/await in Swift and how it compares with GCD and completion handlers.",
  "Modern concurrency is baseline in 2026 iOS interviews.", "explain",
  "async functions suspend without blocking a thread; code reads top to bottom|GCD: queues and closures; easy to get callback pyramids, thread explosion and missed completion calls|structured concurrency: child tasks are cancelled and awaited with their parent|bridging old APIs with withCheckedContinuation",
  "", "What happens to the thread while a function is suspended?", 1)
q("IOS-CON-02", "concurrency", "What is an actor, and what problem does it solve?",
  "Data race safety.", "explain",
  "an actor protects its mutable state: one task at a time inside it|calls from outside are async (await)|reentrancy: state can change across an await inside the actor|@MainActor is a global actor for UI work",
  "", "Show me a reentrancy bug.", 2)
q("IOS-CON-03", "concurrency", "What does Swift 6 strict concurrency checking change, and what is Sendable?",
  "Swift 6: no longer optional knowledge.", "explain",
  "the compiler proves there are no data races at compile time|Sendable: a type safe to pass across concurrency domains (value types, actors, immutable or locked classes)|errors when non-Sendable values cross actors|fixes: make types Sendable, isolate to an actor or @MainActor, avoid @unchecked unless justified",
  "silences everything with @unchecked Sendable", "", 2)
q("IOS-CON-04", "concurrency", "How do you run several network requests in parallel and combine the results?",
  "Practical concurrency.", "explain",
  "async let for a fixed number|withThrowingTaskGroup for a dynamic number|errors cancel the remaining children|limit concurrency if needed",
  "", "", 2)
q("IOS-CON-05", "concurrency", "How does task cancellation work in Swift?",
  "Correctness with cancellation.", "explain",
  "cooperative: tasks must check Task.isCancelled or try Task.checkCancellation()|SwiftUI .task cancels when the view disappears|URLSession async calls throw CancellationError|clean up partial work",
  "", "", 2)
q("IOS-CON-06", "concurrency", "How would you handle race conditions when threads share data in an iOS app?",
  "A reported Apple interview question.", "explain",
  "identify shared mutable state|options: actor, serial queue, lock (OSAllocatedUnfairLock), or making data immutable|keep UI updates on the main actor|use Thread Sanitizer to find races",
  "", "", 2)

# ---------------------------------------------------------------- SwiftUI
q("IOS-SUI-01", "swiftui", "Explain @State, @Binding, @Observable, @Environment and when you use each.",
  "SwiftUI state management.", "explain",
  "@State: value owned by this view|@Binding: read-write reference to someone else's state|@Observable class (Observation framework) for shared model objects, held with @State or passed in|@Environment for app-wide values and injected dependencies|one source of truth",
  "", "What's different from ObservableObject and @Published?", 1)
q("IOS-SUI-02", "swiftui", "@Observable versus ObservableObject: what's the difference?",
  "Interviewers treat not knowing this as a red flag in 2026.", "explain",
  "ObservableObject with @Published re-renders views on any published change|@Observable (macro, iOS 17+) tracks which properties each view reads and updates only those|no @StateObject or @ObservedObject needed: use @State, @Bindable and plain properties|better performance and simpler code",
  "", "", 1)
q("IOS-SUI-03", "swiftui", "How does SwiftUI decide when to redraw a view? How is view identity determined?",
  "SwiftUI internals.", "explain",
  "views are values describing UI; body re-runs when its dependencies change|structural identity (position in the view tree) and explicit identity (id, ForEach ids)|changing identity resets state and animations|stable ids in lists",
  "", "Why might a view lose its state unexpectedly?", 2)
q("IOS-SUI-04", "swiftui", "A SwiftUI list is janky when scrolling. How do you fix it?",
  "Performance debugging.", "framework",
  "measure with Instruments (SwiftUI and Time Profiler templates)|use LazyVStack or List, stable identifiers|keep body cheap: no heavy work or formatting in body|move image decoding off the main actor, cache images|reduce unnecessary invalidation with @Observable",
  "guesses without measuring", "", 2)
q("IOS-SUI-05", "swiftui", "How do you handle navigation in SwiftUI?",
  "App structure.", "explain",
  "NavigationStack with a path of values (data-driven)|navigationDestination(for:)|deep links by building the path|sheets and full-screen covers for modal flows",
  "", "", 1)
q("IOS-SUI-06", "swiftui", "How do you handle loading, empty and error states on a screen?",
  "UI correctness.", "framework",
  "model state as an enum (idle, loading, loaded, empty, failed)|each state has a clear view|retry action on error|accessibility labels",
  "", "", 1)

# ---------------------------------------------------------------- UIKit
q("IOS-UIK-01", "uikit", "Walk me through the UIViewController lifecycle.",
  "UIKit is still asked, especially at Apple and older codebases.", "explain",
  "loadView, viewDidLoad (once)|viewWillAppear, viewIsAppearing, viewDidAppear|viewWillDisappear, viewDidDisappear|layout: viewWillLayoutSubviews and viewDidLayoutSubviews|where to do setup, refresh and teardown",
  "", "How does this map to SwiftUI's onAppear and task?", 1)
q("IOS-UIK-02", "uikit", "UIKit versus SwiftUI lifecycles and when you'd still choose UIKit.",
  "Reported as heavily probed at Apple.", "explain",
  "UIKit: imperative, view controllers own views and lifecycle callbacks|SwiftUI: declarative, views are values, state drives rendering|UIKit for complex collection layouts, mature APIs, fine-grained control|bridge with UIViewRepresentable and UIHostingController",
  "", "", 2)
q("IOS-UIK-03", "uikit", "How do you build a performant UICollectionView with diffable data sources?",
  "UIKit lists.", "explain",
  "diffable data source with snapshots keyed by stable identifiers|apply snapshots for animated updates|compositional layout for sections|cell reuse and prefetching",
  "", "", 2)
q("IOS-UIK-04", "uikit", "Explain the delegate pattern and the responder chain.",
  "Core Cocoa patterns.", "explain",
  "delegate: one object acts on behalf of another via a protocol, weak reference|responder chain: events travel from the first responder up through views, controllers and the app|where you see each (UITableViewDelegate, touch handling)",
  "", "", 1)

# ---------------------------------------------------------------- architecture, data, networking
q("IOS-ARC-01", "architecture", "How would you architect a medium-sized iOS app? MVVM, TCA, or something else?",
  "Architecture round in miniature.", "framework",
  "separate UI, state and logic, and data layers|view models or features own state and are testable|dependency injection for services (API, storage)|modules with Swift Package Manager|choose based on team and app size, not fashion",
  "names a pattern without explaining why", "How do you test a view model?", 2)
q("IOS-ARC-02", "architecture", "How do you do dependency injection in Swift?",
  "Testability.", "explain",
  "pass dependencies in through initialisers, typed as protocols|environment values in SwiftUI|a composition root at app start|test doubles in tests",
  "singletons everywhere", "", 1)
q("IOS-DATA-01", "data", "How do you persist data in an iOS app? Compare the options.",
  "Persistence knowledge.", "explain",
  "UserDefaults for small settings only|Keychain for secrets and tokens|files with Codable for simple documents|SwiftData or Core Data for relational and queryable data|SQLite (GRDB) when you need full control",
  "tokens in UserDefaults", "", 1)
q("IOS-DATA-02", "data", "Design the networking layer for an app.",
  "Mobile system design starter.", "framework",
  "an API client built on URLSession with async/await|typed endpoints and Codable models|error mapping, retries with backoff, auth token refresh|caching and offline handling|testable via a protocol and a fake",
  "", "How do you refresh an expired token when five requests fail at once?", 2)
q("IOS-DATA-03", "data", "How would you make an app work offline and sync later?",
  "Offline-first thinking.", "framework",
  "local store as the source of truth for the UI|queue of pending changes with retries|conflict resolution strategy (last write wins, merge, server decides)|sync status shown to the user",
  "", "", 3)

# ---------------------------------------------------------------- testing, performance, platform
q("IOS-TST-01", "testing", "How do you test an iOS app?",
  "Quality discipline.", "framework",
  "unit tests for view models and logic (Swift Testing or XCTest)|fakes for network and storage via protocols|snapshot or UI tests for key flows|test async code with async tests|CI on every pull request",
  "", "", 1)
q("IOS-PERF-01", "performance", "How do you find and fix a memory leak or a main-thread hang?",
  "Instruments skill.", "framework",
  "Memory Graph Debugger and the Leaks instrument for cycles|Time Profiler and the Hangs instrument for main-thread work|move heavy work off the main actor|verify the fix with the same measurement",
  "", "", 2)
q("IOS-PERF-02", "performance", "How would you improve app launch time?",
  "Performance depth.", "framework",
  "measure cold launch with Instruments (App Launch) and MetricKit|defer work not needed for the first frame|reduce dynamic frameworks and static initialisers|lazy load and cache",
  "", "", 3)
q("IOS-PLAT-01", "platform", "Explain the app lifecycle with scenes: foreground, background, suspended.",
  "Platform basics.", "explain",
  "scene phases: active, inactive, background|scenePhase in SwiftUI|limited background time; use BGTaskScheduler for deferred work|save state when moving to background",
  "", "", 1)
q("IOS-PLAT-02", "platform", "How do push notifications work end to end?",
  "Platform plumbing.", "explain",
  "app asks permission and registers; APNs returns a device token|your server sends to APNs with the token (token-based auth with a .p8 key)|APNs delivers; app handles it with UNUserNotificationCenter delegate|silent pushes for background refresh, with limits",
  "", "", 2)
q("IOS-PLAT-03", "platform", "How do you make an app accessible?",
  "Accessibility is expected, not extra.", "framework",
  "VoiceOver labels, hints and traits|Dynamic Type and layouts that grow|sufficient contrast and not relying on colour alone|test with VoiceOver and the Accessibility Inspector",
  "", "", 1)
q("IOS-PLAT-04", "platform", "Walk me through shipping an app update: signing, TestFlight, release.",
  "Release experience.", "framework",
  "certificates, provisioning profiles, automatic signing|archive and upload; TestFlight internal then external testers|App Review and phased release|crash reporting and a rollback plan (feature flags, server-driven switches)",
  "", "", 1)
q("IOS-PLAT-05", "platform", "Tell me about an app you've built or shipped. Walk me through it.",
  "Portfolio deep-dive: the most common iOS opener.", "explain",
  "what it does and who uses it|architecture and state management choices|one hard problem and how you solved it|what you'd improve|link to App Store or TestFlight if possible",
  "can't explain your own code", "", 1)
