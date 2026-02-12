// Proposed API example: imperative command/query flow.
const i3 = require("i3");

const session = i3.connect({
  socketPath: process.env.I3SOCK,
  timeoutMs: 2000,
});

const version = session.getVersion();
console.log("i3 version:", version.humanReadable);

const workspaces = session.getWorkspaces();
const current = workspaces.find((ws) => ws.focused);
console.log("current workspace:", current && current.name);

session.command("workspace 2");
session.command("exec --no-startup-id alacritty");

const tree = session.getTree();
const focusedNode = i3.tree.findFocused(tree);
console.log("focused node id:", focusedNode && focusedNode.id);

session.close();
