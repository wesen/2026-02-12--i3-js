# Changelog

## 2026-02-12

- Initial workspace created


## 2026-02-12

Task 1 complete: created go/i3-goja-lib eventcore foundation (Watermill bus, registry, serial dispatcher, bridge) with tests. Validation: cd go/i3-goja-lib && go test ./eventcore/... (commit c769caf).

### Related Files

- /home/manuel/code/wesen/2026-02-12--i3-js/go/i3-goja-lib/eventcore/dispatcher.go — Serial dispatcher safety boundary
- /home/manuel/code/wesen/2026-02-12--i3-js/go/i3-goja-lib/eventcore/watermill_bus.go — In-memory Watermill bus implementation


## 2026-02-12

Task 2 complete: implemented i3 connector layer (real + fake) and runtime service pipeline (connector -> bus -> callback queue) with unit tests. Included fix for topic-mismatch race by routing through internal bus topic metadata. Validation: cd go/i3-goja-lib && go test ./i3client/... ./runtime/... (commit cc5c4c6).

### Related Files

- /home/manuel/code/wesen/2026-02-12--i3-js/go/i3-goja-lib/i3client/goi3_connector.go — Real connector backed by go.i3wm.org/i3/v4
- /home/manuel/code/wesen/2026-02-12--i3-js/go/i3-goja-lib/runtime/service.go — Event pipeline and callback queue service

