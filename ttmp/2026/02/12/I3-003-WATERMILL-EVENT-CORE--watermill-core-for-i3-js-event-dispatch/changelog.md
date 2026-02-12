# Changelog

## 2026-02-12

- Initial workspace created


## 2026-02-12

Task 1 complete: created ticket-local Go module with EventBus interface and Watermill gochannel adapter plus publish/subscribe tests.

### Related Files

- /home/manuel/code/wesen/2026-02-12--i3-js/ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/watermill_bus.go — Watermill-backed EventBus implementation
- /home/manuel/code/wesen/2026-02-12--i3-js/ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/watermill_bus_test.go — Topic isolation and publish/subscribe tests
- /home/manuel/code/wesen/2026-02-12--i3-js/ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/tasks.md — Marked task 1 complete


## 2026-02-12

Task 2 complete: added callback registry and single-worker serial dispatcher with ordering and non-concurrency tests.

### Related Files

- /home/manuel/code/wesen/2026-02-12--i3-js/ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/dispatch.go — Callback registry and serialized dispatcher implementation
- /home/manuel/code/wesen/2026-02-12--i3-js/ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/dispatch_test.go — Deterministic order and no-concurrency tests
- /home/manuel/code/wesen/2026-02-12--i3-js/ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/tasks.md — Marked task 2 complete


## 2026-02-12

Task 3 complete: added TopicBridge pipeline, runnable demo, module README, and full validation via go test/go run.

### Related Files

- /home/manuel/code/wesen/2026-02-12--i3-js/ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/README.txt — Usage and architecture notes
- /home/manuel/code/wesen/2026-02-12--i3-js/ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/cmd/demo/main.go — Runnable end-to-end demo
- /home/manuel/code/wesen/2026-02-12--i3-js/ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/scripts/watermill_i3_core/eventcore/pipeline.go — Bridge from EventBus topics into serial dispatcher
- /home/manuel/code/wesen/2026-02-12--i3-js/ttmp/2026/02/12/I3-003-WATERMILL-EVENT-CORE--watermill-core-for-i3-js-event-dispatch/tasks.md — Marked task 3 complete
