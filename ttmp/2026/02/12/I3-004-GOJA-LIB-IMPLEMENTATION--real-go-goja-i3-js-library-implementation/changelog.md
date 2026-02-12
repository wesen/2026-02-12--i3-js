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


## 2026-02-12

Task 3 complete: implemented goja JS API bindings (command/getVersion/getWorkspaces/on/poll/startEvents/stopEvents) with integration tests using fake connector runtime. Fixed async poll race in integration test by polling with deadline loop. Validation: cd go/i3-goja-lib && go test ./gojamodule/... (commit 4eb791c).

### Related Files

- /home/manuel/code/wesen/2026-02-12--i3-js/go/i3-goja-lib/gojamodule/module.go — JS object installation and API wiring
- /home/manuel/code/wesen/2026-02-12--i3-js/go/i3-goja-lib/gojamodule/module_test.go — Runtime integration test coverage


## 2026-02-12

Task 4 complete: added runnable demo (cmd/demo) and module README, then ran full validation gates successfully. Validation: cd go/i3-goja-lib && go test ./... && go run ./cmd/demo (commit 5078ccb).

### Related Files

- /home/manuel/code/wesen/2026-02-12--i3-js/go/i3-goja-lib/README.md — Usage and API documentation
- /home/manuel/code/wesen/2026-02-12--i3-js/go/i3-goja-lib/cmd/demo/main.go — End-to-end fake-connector demo

