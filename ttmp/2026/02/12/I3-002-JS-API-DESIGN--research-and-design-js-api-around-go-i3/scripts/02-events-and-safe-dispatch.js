// Proposed API example: event subscriptions with explicit unsubscribe.
const i3 = require("i3");

const session = i3.connect();

const unsubscribeWindow = session.subscribe("window", (event) => {
  if (event.change === "focus") {
    console.log("window focus changed:", event.container && event.container.name);
  }
});

const unsubscribeWorkspace = session.subscribe("workspace", (event) => {
  if (event.change === "focus") {
    console.log("workspace focus:", event.current && event.current.name);
  }
});

// Keep runtime alive while events stream.
session.loop();

// Later (for shutdown hooks):
unsubscribeWindow();
unsubscribeWorkspace();
session.close();
