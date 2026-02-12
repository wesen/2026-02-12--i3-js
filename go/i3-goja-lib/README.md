# i3-goja-lib

`i3-goja-lib` is a Go module that exposes an i3 JavaScript API through goja, with a Watermill-backed event core and a poll-based callback model.

## Packages

- `eventcore`: transport abstraction, Watermill bus, serial dispatcher, topic bridge
- `i3client`: real go-i3 connector + fake connector for tests
- `runtime`: service wiring (`connector -> bus -> callback queue`) and event polling
- `gojamodule`: JS bindings (`i3.command`, `i3.getVersion`, `i3.getWorkspaces`, `i3.on`, `i3.poll`, `i3.startEvents`, `i3.stopEvents`)

## JS API

After installation, a global `i3` object is available:

- `i3.command(command: string): object[]`
- `i3.getVersion(): object`
- `i3.getWorkspaces(): object[]`
- `i3.on(topic: string, callback: (event) => void): () => void`
- `i3.poll(max?: number): number`
- `i3.startEvents(topics: string[]): void`
- `i3.stopEvents(): void`

## Runtime Safety

Callbacks are not executed directly from connector/event goroutines.
They are queued and executed only when `i3.poll()` is called, which keeps goja callback execution single-threaded and runtime-safe.

## Quick Example

```go
vm := goja.New()
bus := eventcore.NewGoChannelBus()
connector := i3client.NewGoI3Connector() // requires running i3
svc := runtime.NewService(connector, bus, runtime.Options{QueueSize: 128})

_, err := gojamodule.Install(vm, svc)
if err != nil {
    panic(err)
}

_, err = vm.RunString(`
  i3.on("i3.workspace.focus", (event) => {
    console.log(event.payload.name)
  })
  i3.startEvents(["workspace"])
`)
if err != nil {
    panic(err)
}

_ = vm.RunString(`i3.poll(64)`)
```

## Demo

Run:

```bash
cd go/i3-goja-lib
go run ./cmd/demo
```

The demo uses `i3client.FakeConnector` and prints the captured state.

## Validate

```bash
cd go/i3-goja-lib
go test ./...
go run ./cmd/demo
```
