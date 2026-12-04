// The pointer moving on the strip's tabs and buttons, which the app tells
// the shown page as a move of its own pointer (window_tabs_page.go
// pointStrip), with where it is in the page's own places (above its top):
// the strip, if away while one wrote (tab_strip_typing.js), comes back at
// once, and what the page put away — its top bar, a block's handles (web
// lib/typingFade.ts) — only if the pointer is somewhere else than where the
// page or the strip saw it last. Notion 7.44.1's tab bar comes back as the
// pointer moves on its tabs and buttons, and stays away while it moves on
// the bar's empty places, which move the window; its page's top bar comes
// back with it, but not when the pointer comes back from an empty place to
// the very place it last moved on, where only the tab bar comes back, the
// top bar following at the next move, a key meanwhile putting nothing away
// again (its Windows app, measured by pictures 2026-12-04: the tab bar
// alone four times; both from the page, to the place left for it too, or to
// another place six times). A redraw under a resting pointer, which the web
// view takes for a move, is none, but the pointer coming back from the page
// to where it left the strip moved; while the pointer moves on, the app
// hears it at most every 100 ms, the last move too.
(function () {
  "use strict";
  const EVERY = 100;

  // strip: send, bar (the strip's bar, whose foot is the page's top), and place(event): a place of the window there,
  // or "" for a part pressed as itself (tab_strip_edge.js).
  window.leafenStripPointer = function (strip) {
    // Where the strip saw the pointer last, and its last move on a tab or a button.
    let last = null;
    let at = null;
    let told = -Infinity;
    let timer = 0;
    function tell() {
      timer = 0;
      told = performance.now();
      strip.send({ do: "pointed", x: Math.round(at.x), y: Math.round(at.y - strip.bar.offsetHeight) });
    }
    document.addEventListener("mousemove", (event) => {
      if (last && last.x === event.clientX && last.y === event.clientY) return;
      last = { x: event.clientX, y: event.clientY };
      if (strip.place(event)) return;
      at = last;
      if (timer) return;
      const wait = told + EVERY - performance.now();
      if (wait <= 0) tell();
      else timer = window.setTimeout(tell, wait);
    });
    document.documentElement.addEventListener("mouseleave", () => { last = null; });
  };
})();
