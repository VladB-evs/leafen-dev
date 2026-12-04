// The tips of the strip's buttons — the sidebar's, the inbox, "신규", back,
// forward and "+" — which the shown page draws under them in its own dark
// tip (window_tabs_page.go tipStrip, web DesktopStripTip.tsx), as Notion
// 7.44.1's tab bar shows them in a small window of their own over its page
// (its Windows app, measured by pictures beside Leafen's and by UI
// Automation's place of that window): rgb(44, 44, 43), the name in the tip's light
// words and the keys on a line of their own in its gray, "신규"'s on its
// line; centred under the button, 6px under it — on the strip's foot. The
// pointer resting on a button 150 ms brings its tip, as the page's own tips
// wait (web lib/tipTiming.ts); leaving it, a press anywhere, a menu of the
// strip opening or a drag takes it at once, and a pressed button's comes back
// only as the pointer comes on it again. So does the tip of a button the
// pointer comes on while the strip is away for writing in the page
// (tab_strip_typing.js), the strip coming back: Notion's "+" showed none,
// 1.5s on and after a move on it, till the pointer left it and came back,
// while a tab came on so showed its card (its Windows app, measured by
// pictures 2026-12-04 at two times, the pointer coming from the page and
// from the strip's empty place). What else the strip names — a
// pinned tab's name, a group's — keeps the system's light tooltip (title), as
// Notion's.
(function () {
  "use strict";
  const WAIT = 150;

  // strip: send, the strip's bar, whether a menu of it is open and whether a tab is dragged.
  window.leafenStripTips = function (strip) {
    let shown = false;
    let timer = 0;
    // The button the pointer is on (its words and place, which stay as the
    // strip is drawn again under a resting pointer), and one pressed there.
    let on = "";
    let pressed = "";

    const named = (target) => (target instanceof Element ? target.closest(".button[data-tip]") : null);
    function identity(node) {
      if (!node) return "";
      const box = node.getBoundingClientRect();
      return `${node.dataset.tip}|${node.dataset.tipKeys || ""}|${Math.round(box.left)}|${Math.round(box.top)}`;
    }
    function off() {
      window.clearTimeout(timer);
      timer = 0;
      if (!shown) return;
      shown = false;
      strip.send({ do: "untip" });
    }
    function show(node, at) {
      if (!node.isConnected || identity(node) !== at || strip.menuOpen() || strip.dragged()) return;
      const box = node.getBoundingClientRect();
      // The page starts at the strip's foot.
      const foot = strip.bar.offsetHeight;
      shown = true;
      strip.send({ do: "tip", tip: { name: node.dataset.tip, keys: node.dataset.tipKeys || "", line: node.dataset.tipLine === "true" },
        x: Math.round(box.left), right: Math.round(box.right), y: Math.round(box.top - foot), bottom: Math.round(box.bottom - foot) });
    }
    // The pointer moved over the strip: onto a button, off one, or on the same.
    function moved(event) {
      const node = named(event.target);
      const at = identity(node);
      if (at === on) return;
      on = at;
      if (at !== pressed) pressed = node && document.documentElement.classList.contains("typing") ? at : "";
      off();
      if (node && !pressed) timer = window.setTimeout(() => show(node, at), WAIT);
    }

    document.addEventListener("mousemove", moved);
    document.addEventListener("mousedown", () => { pressed = on; off(); }, true);
    document.documentElement.addEventListener("mouseleave", () => { on = ""; pressed = ""; off(); });

    return { off };
  };
})();
