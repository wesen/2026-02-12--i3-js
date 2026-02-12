// Proposed API example: long-running daemon with reconnect and ticks.
const i3 = require("i3");

const daemon = i3.daemon({
  reconnect: {
    enabled: true,
    initialDelayMs: 250,
    maxDelayMs: 10_000,
    jitterPct: 0.2,
  },
});

daemon.on("connected", (ctx) => {
  console.log("connected to i3 socket", ctx.socketPath);
  ctx.subscribe(["window", "workspace", "tick"]);
});

daemon.on("window", (event, ctx) => {
  if (event.change === "new") {
    // Policy example: move all new floating windows to scratchpad.
    const id = event.container && event.container.id;
    if (id && event.container.floating && event.container.floating !== "user_off") {
      ctx.command(`[con_id=\"${id}\"] move scratchpad`);
    }
  }
});

daemon.on("tick", (_event, ctx) => {
  // Health heartbeat command that can be externally correlated.
  ctx.command('send_tick "js-daemon-heartbeat"');
});

daemon.run();
