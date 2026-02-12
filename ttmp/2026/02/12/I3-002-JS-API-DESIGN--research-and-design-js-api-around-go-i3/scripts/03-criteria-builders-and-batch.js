// Proposed API example: safer command construction and batched execution.
const i3 = require("i3");

const session = i3.connect();

const firefoxCriteria = i3.criteria()
  .class("Firefox")
  .instance("Navigator");

const batch = i3.batch()
  .command(firefoxCriteria, "move container to workspace 3")
  .command(firefoxCriteria, "focus")
  .raw("workspace 3");

const result = session.runBatch(batch, { failFast: false });
for (const item of result.items) {
  if (!item.success) {
    console.error("command failed:", item.command, item.error);
  }
}

session.close();
