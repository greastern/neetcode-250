from . import q, role

role("frontend")

# ---------------------------------------------------------------- JavaScript
q("FE-JS-01", "javascript", "Explain the JavaScript event loop, including microtasks and macrotasks.",
  "The most-asked JavaScript fundamental.", "explain",
  "single-threaded call stack runs synchronous code to completion|async work (timers, network) is handled by the browser or Node and queued|microtasks (promise callbacks, queueMicrotask) run before the next macrotask (setTimeout, events)|rendering happens between tasks, so long tasks block the UI|predicts the order of a small example correctly",
  "", "What prints first: setTimeout(0) or Promise.resolve().then?", 1)
q("FE-JS-02", "javascript", "What is a closure? Give a practical use and a bug it can cause.",
  "Core JavaScript.", "explain",
  "a function keeps access to variables from the scope where it was created|uses: private state, factories, debounce, memoisation|classic bug: var in a loop with callbacks; fixed with let|can keep large objects alive (memory)",
  "", "", 1)
q("FE-JS-03", "javascript", "How does `this` work in JavaScript?",
  "Language precision.", "explain",
  "decided by how a function is called: method call, plain call, new, call/apply/bind|arrow functions take this from the surrounding scope|plain calls give undefined in strict mode|common bug: passing a method as a callback loses this",
  "", "", 1)
q("FE-JS-04", "javascript", "Explain promises and async/await. How do you run requests in parallel and handle errors?",
  "Async JavaScript.", "explain",
  "a promise represents a future value: pending, fulfilled, rejected|async/await is syntax over promises; use try/catch|Promise.all for parallel and fail-fast; allSettled for every result; race and any|avoid awaiting in a loop when calls are independent",
  "", "Implement Promise.all.", 1)
q("FE-JS-05", "javascript", "Explain prototypal inheritance and how classes relate to it.",
  "Language internals.", "explain",
  "objects link to a prototype; property lookups walk the chain|class syntax sets up prototypes for you|Object.create and __proto__ versus prototype|methods live on the prototype, shared by instances",
  "", "", 2)
q("FE-JS-06", "javascript", "var, let, const and hoisting: what's the difference?",
  "Basics.", "explain",
  "var is function-scoped and hoisted as undefined|let and const are block-scoped with a temporal dead zone|const prevents reassignment, not mutation|function declarations are hoisted fully",
  "", "", 1)
q("FE-JS-07", "javascript", "Explain event bubbling, capturing and event delegation.",
  "DOM events.", "explain",
  "events capture down from the window, then bubble up from the target|stopPropagation and preventDefault are different|delegation: one listener on a parent handles events for many children using event.target|better for dynamic lists and memory",
  "", "", 1)
q("FE-JS-08", "javascript", "== versus ===, and how type coercion causes bugs.",
  "Basics.", "explain",
  "=== compares without conversion; == converts types first|examples: 0 == '' is true, null == undefined is true|use === except for deliberate null checks|NaN is not equal to itself; use Number.isNaN",
  "", "", 1)

# ---------------------------------------------------------------- TypeScript
q("FE-TS-01", "typescript", "Type versus interface in TypeScript, and when to use each.",
  "TypeScript basics.", "explain",
  "both describe object shapes|interfaces can merge and extend; types handle unions, intersections and mapped types|team convention matters more|example of a union that needs type",
  "", "", 1)
q("FE-TS-02", "typescript", "Explain generics, union types and narrowing with an example.",
  "Typing skill.", "explain",
  "generics: functions and types parameterised by type (function first<T>(xs: T[]): T)|union: one of several types|narrowing with typeof, in, instanceof and discriminated unions|exhaustive checks with never",
  "", "", 2)
q("FE-TS-03", "typescript", "any versus unknown: what's the difference?",
  "Type safety habits.", "explain",
  "any turns off checking|unknown forces you to narrow before use|use unknown for external data, then validate (zod or similar)",
  "", "", 1)

# ---------------------------------------------------------------- HTML, accessibility
q("FE-A11Y-01", "html-a11y", "How do you make a web component accessible?",
  "Accessibility is assessed in most UI rounds.", "framework",
  "semantic HTML first (button, nav, label) before ARIA|keyboard support: focus order, Enter/Space, Escape, visible focus|labels and roles where semantics don't exist|test with a screen reader and automated tools (axe)",
  "div with onClick as a button", "How would you make a custom dropdown accessible?", 1)
q("FE-A11Y-02", "html-a11y", "How do you build a modal dialog properly?",
  "A common UI-round task.", "framework",
  "use the native dialog element or role=dialog with aria-modal and a label|move focus in on open and trap it; Escape closes|return focus to the trigger on close|block background scroll and interaction",
  "", "", 2)
q("FE-A11Y-03", "html-a11y", "Why does semantic HTML matter?",
  "Fundamentals.", "explain",
  "screen readers and keyboard users get meaning and behaviour for free|SEO|less JavaScript and ARIA to maintain|examples: button versus div, label for inputs, headings in order",
  "", "", 1)

# ---------------------------------------------------------------- CSS
q("FE-CSS-01", "css", "Explain the box model and box-sizing.",
  "CSS basics.", "explain",
  "content, padding, border, margin|content-box: width excludes padding and border; border-box includes them|why most resets use border-box|margin collapsing between blocks",
  "", "", 1)
q("FE-CSS-02", "css", "Flexbox versus grid: when do you use each?",
  "Layout judgment.", "explain",
  "flexbox: one dimension, content-driven (toolbars, rows of items)|grid: two dimensions, layout-driven (pages, cards)|they combine well|an example of each",
  "", "Centre a div both ways, in two different ways.", 1)
q("FE-CSS-03", "css", "How does CSS specificity work, and how do you avoid specificity wars?",
  "CSS architecture.", "explain",
  "order: inline, IDs, classes and attributes, elements|later rules win at equal specificity; !important overrides|keep specificity low and flat (one class)|scoping with CSS Modules, utility classes or cascade layers",
  "", "", 1)
q("FE-CSS-04", "css", "What creates a stacking context, and why does z-index sometimes not work?",
  "A classic CSS gotcha.", "explain",
  "z-index only applies within the same stacking context|position with z-index, opacity below 1, transform and others create a new context|a child can't escape its parent's context|fix by restructuring or a portal",
  "", "", 2)
q("FE-CSS-05", "css", "How do you build a responsive layout?",
  "Responsive design.", "framework",
  "mobile-first with media queries or container queries|fluid units (%, rem, clamp, fr)|responsive images (srcset, sizes)|test real devices and zoom",
  "", "", 1)

# ---------------------------------------------------------------- browser
q("FE-BR-01", "browser", "What happens between typing a URL and seeing the page? Focus on the browser side.",
  "Critical rendering path.", "explain",
  "network: DNS, TCP, TLS, HTTP|parse HTML into the DOM, CSS into the CSSOM|render tree, layout, paint, composite|render-blocking CSS and scripts; defer and async|why the first paint can be slow",
  "", "", 1)
q("FE-BR-02", "browser", "What causes reflow and repaint, and how do you avoid layout thrashing?",
  "Rendering performance.", "explain",
  "reflow recalculates layout when geometry changes; repaint redraws pixels|reading layout (offsetHeight) after writes forces sync layout|batch reads then writes; requestAnimationFrame|animate transform and opacity (compositor only)",
  "", "", 2)
q("FE-BR-03", "browser", "Cookies, localStorage, sessionStorage and IndexedDB: when do you use each?",
  "Browser storage.", "explain",
  "cookies: sent with requests; use HttpOnly, Secure, SameSite for sessions|localStorage: persistent, synchronous, small, readable by any script|sessionStorage: per tab|IndexedDB: large, async, structured|never store tokens where XSS can read them if avoidable",
  "", "", 1)
q("FE-BR-04", "browser", "Explain CORS.",
  "A constant source of confusion.", "explain",
  "browsers block cross-origin responses unless the server allows them|server sends Access-Control-Allow-Origin and related headers|preflight OPTIONS for non-simple requests|credentials need explicit allowance; it protects users, not servers",
  "thinks CORS is a server-side security control", "", 1)
q("FE-BR-05", "browser", "How do you prevent XSS and CSRF?",
  "Web security.", "explain",
  "XSS: never insert untrusted HTML; frameworks escape by default; sanitise when you must; Content Security Policy|CSRF: SameSite cookies, CSRF tokens, checking origin|HttpOnly cookies limit token theft",
  "dangerouslySetInnerHTML with user data", "", 2)

# ---------------------------------------------------------------- React
q("FE-RE-01", "react", "How does React decide what to re-render? What role do keys play?",
  "React fundamentals.", "explain",
  "state or prop changes re-run the component; children re-render by default|reconciliation diffs the new element tree against the old one|keys give list items stable identity; index keys break state when the list reorders|memo, useMemo and useCallback skip work when inputs are equal",
  "", "", 1)
q("FE-RE-02", "react", "Explain useEffect: when it runs, cleanup, and common mistakes.",
  "Hooks discipline.", "explain",
  "runs after render when dependencies change; cleanup runs before the next effect and on unmount|missing dependencies cause stale values; extra ones cause loops|don't use effects for derived state or event handling|fetching in effects needs cancellation (AbortController) or a data library",
  "", "Why does it run twice in development?", 1)
q("FE-RE-03", "react", "When do you use useMemo, useCallback and React.memo, and when are they a waste?",
  "Performance judgment.", "explain",
  "memo skips re-rendering a child when props are equal|useCallback and useMemo keep references stable or skip expensive work|they cost memory and comparison; measure first with the Profiler|the React Compiler can do this automatically",
  "wraps everything in useMemo", "", 2)
q("FE-RE-04", "react", "How do you manage state in a React app? Local, context, a store, or server state?",
  "Architecture.", "framework",
  "local state by default; lift up when shared|context for low-frequency global values (theme, user)|server state in a fetching library (TanStack Query) with caching|a store (Zustand, Redux) for complex client state|URL as state for filters and pages",
  "everything in global state", "", 2)
q("FE-RE-05", "react", "Explain CSR, SSR, SSG and React Server Components, with trade-offs.",
  "Rendering strategies: heavily asked in 2026.", "explain",
  "CSR: browser renders everything; slower first paint, simple hosting|SSR: server renders HTML per request; fast first paint and SEO; hydration cost|SSG: HTML built ahead of time; fastest but static|Server Components: run on the server, send no JavaScript for those parts; mix with client components",
  "", "", 2)
q("FE-RE-06", "react", "Controlled versus uncontrolled inputs: what's the difference?",
  "Forms.", "explain",
  "controlled: React state is the source of truth; value plus onChange|uncontrolled: DOM keeps the value; read with a ref or form data|trade-offs for validation and performance",
  "", "", 1)

# ---------------------------------------------------------------- performance and tooling
q("FE-PERF-01", "performance", "A page is slow. How do you find out why and fix it?",
  "Performance method.", "framework",
  "measure: Lighthouse, Web Vitals (LCP, INP, CLS) from real users, DevTools Performance panel|network: bundle size, code splitting, compression, caching, image sizes|main thread: long tasks, heavy renders|fix the biggest measured problem and re-measure",
  "guesses without measuring", "What's INP?", 2)
q("FE-PERF-02", "performance", "Explain Core Web Vitals and how to improve each.",
  "Performance vocabulary.", "explain",
  "LCP: largest content paint; improve with fast server, preloaded hero image, less render-blocking|INP: responsiveness; break up long tasks, less JavaScript|CLS: layout shift; reserve space for images and ads",
  "", "", 2)
q("FE-TOOL-01", "tooling", "How do you test a frontend app?",
  "Quality.", "framework",
  "unit tests for logic|component tests with Testing Library, testing behaviour not implementation|end-to-end tests for key flows (Playwright)|visual or accessibility checks|mock the network at the boundary (MSW)",
  "", "", 1)
q("FE-TOOL-02", "tooling", "What does a bundler do, and what are tree shaking and code splitting?",
  "Build tooling.", "explain",
  "bundles modules and dependencies into files the browser loads|tree shaking removes unused exports (needs ES modules)|code splitting loads chunks on demand (dynamic import, route-based)|Vite, webpack, esbuild",
  "", "", 1)

# ---------------------------------------------------------------- UI coding prompts (talk-through in the Lab, build in a mock)
q("FE-UI-01", "ui-coding", "Implement debounce(fn, wait).",
  "The single most common frontend coding question.", "code",
  "returns a function that resets a timer on each call|calls fn with the latest arguments and correct this after wait ms of quiet|clears the previous timer|mentions leading or trailing options and a cancel method",
  "", "Now implement throttle.", 1)
q("FE-UI-02", "ui-coding", "Implement Promise.all.",
  "Async fundamentals in code.", "code",
  "returns a new promise|resolves with results in input order, not completion order|rejects on the first rejection|handles an empty array and non-promise values (Promise.resolve)",
  "", "", 2)
q("FE-UI-03", "ui-coding", "Build an autocomplete (typeahead) component.",
  "The classic UI round.", "code",
  "debounced input and request|cancels or ignores stale responses (race conditions)|loading, empty and error states|keyboard navigation and ARIA (combobox, listbox, aria-activedescendant)|caching results",
  "", "How would you scale this to millions of terms?", 2)
q("FE-UI-04", "ui-coding", "Build a tabs component.",
  "Component API and accessibility.", "code",
  "clear props API (controlled and uncontrolled)|ARIA roles tablist, tab, tabpanel and aria-selected|arrow-key navigation|only the active panel shown",
  "", "", 1)
q("FE-UI-05", "ui-coding", "Build a sortable, paginated data table.",
  "State handling in UI.", "code",
  "sort by column with direction toggling|pagination state and page boundaries|derived data computed, not stored twice|accessible table markup with sort state announced",
  "", "What changes if the data is server-side?", 2)
q("FE-UI-06", "ui-coding", "Implement an EventEmitter with on, off, emit and once.",
  "Classic JavaScript utility.", "code",
  "map of event name to listeners|off removes the right listener|once removes itself after the first call|emit copies the listener list before calling",
  "", "", 1)
q("FE-UI-07", "ui-coding", "Build an infinite-scrolling feed.",
  "Performance-aware UI.", "code",
  "IntersectionObserver on a sentinel instead of scroll events|cursor-based fetching, no duplicate requests in flight|loading and end-of-list states|virtualise long lists",
  "", "", 2)
