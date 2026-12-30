import { announce, installAnnouncer } from "@cplieger/ui/announce";
import { toast } from "@cplieger/ui/toast";
import {
  clearLocalScrollback,
  createTerminal,
  localScrollbackStorage,
} from "@cplieger/web-terminal-ui";
import { settingsMenu } from "@cplieger/web-terminal-ui/features/settings-menu";
import { presetTabbed } from "@cplieger/web-terminal-ui/presets";

// static_persist.go stamps this marker from PERSIST_SCROLLBACK at startup.
const persist =
  document.querySelector('meta[name="wt-persist-scrollback"]')?.getAttribute("content") === "on";
// Lines a browser kept while persistence was on must not outlive the switch.
if (!persist) {
  clearLocalScrollback();
}

// No signal: the page's live regions stay for the tab's lifetime.
installAnnouncer();

// The root goes in as a SELECTOR and the preset as an ARROW so both resolve
// inside createTerminal's failure boundary: a missing #terminal or a throwing
// preset renders the library's "Terminal failed to start" panel instead of a
// spinner that never stops.
createTerminal("#terminal", {
  // attentionIcons promises that static/ serves favicon-{input,done,alert} in all
  // three icon formats (main_test.go asserts it against the embedded tree).
  features: () => presetTabbed({ attentionIcons: true, settings: settingsMenu() }),
  split: true,
  loading: document.getElementById("loading"),
  announce,
  // ui's handle.update takes the whole options again, so the base rides along,
  // busy included: a busy update is drawn without being said.
  toast: ({ message, ms, sticky, busy, severity }) => {
    const base = { kind: severity, life: ms, sticky, busy };
    const handle = toast({ ...base, title: message });
    return {
      update: (next) => handle.update({ ...base, title: next }),
      dismiss: () => handle.dismiss(),
    };
  },
  // Omitted rather than passed as undefined when off: the option's presence is
  // what enables the feature.
  ...(persist ? { persistScrollback: localScrollbackStorage() } : {}),
});
