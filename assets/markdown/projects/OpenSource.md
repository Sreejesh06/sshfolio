# Open Source Contributions

A collection of major open-source engineering contributions across Cloud Native and Web3 ecosystems.

### Node Readiness Controller (Kubernetes)
A custom Kubernetes controller written in **Go**.
* Watches node conditions and manages taints via a reconciliation loop.
* Built with `controller-runtime` and custom CRDs.
* Includes a **Headlamp** TypeScript/React plugin for UI.

### Headlamp (Kubernetes UI)
* Contributed a fix for a listener leak in `setupBackstageMessageReceiver`.
* Implemented proper `useEffect` teardown for clean memory management.

### Hypernate (LF Decentralized Trust)
* Developed a typed Predicate AST query builder that compiles into CouchDB selectors (`richQuery()`, `rangeQuery()`).
* Fixed a locale-dependent entity key generation bug where `toUpperCase()` behaved differently across JVM locales, breaking deterministic keys in distributed peers.
* **Stack**: Java 17, JUnit 5, Mockito, Gradle

### OsdagBridge (IIT Bombay / FOSSEE)
A Python/PyQt5 engineering application for steel bridge analysis.
* Worked on Plate Girder and Rolled Section modules.
* Refactored PyQt5 signal/slot architecture and CAD dialog rendering.
* Automated report generation and live previews.
