// What a press on the strip's bar does to the window (tab_strip.js), as
// Notion 7.44.1's tab bar in its Windows app at 100% (measured by the
// system's hit test, the pointer's shape and 30px drags, two runs):
// - While the window is neither maximized nor full screen, the system's
//   resizing edge (state.edge, the frame's resizing border in the strip's
//   CSS pixels: 8 at every scale) runs along the bar's top. There, a tab, a
//   button or a group's part takes no press at all — the window neither
//   moves nor sizes, the tab is not shown (Notion's tab's top two rows under
//   the edge, its "+"'s top three); anywhere else, the room over a tab
//   included, the press sizes the window by its top, and by its top left
//   corner within 12px of the window's left (CORNER).
//   A tab or a button half a pixel down the bar (Notion's tabs, back and
//   forward at 5.5) is under the pointer from its first whole row, the one
//   over it sizing the window, though the web view's own hit test gives it
//   that row: Notion's tab, back and forward size the window by row 5 and
//   take nothing from row 6, its "+" alone nothing from row 5, the row its
//   box starts in (30px drags: the tab and "+" twice, back and forward once).
// - Below the edge an empty place moves the window and the rest are pressed
//   as they are; maximized, a tab's very top row shows it.
// On a Mac, whose window sizes by its own edges, a tab's top 2px move the
// window as the empty places do (Notion's Mac app not measured).
(function () {
  "use strict";
  const MAC_TAB_TOP = 2;
  const CORNER = 12;

  // strip: state() and dragged() (a tab or a group on its way).
  window.leafenStripEdge = function (strip) {
    function empty(target) {
      return !(target instanceof Element) || !target.closest(".button, .slot, .gtitle, .chevron, .smenu");
    }
    // How far down the bar's top the window's resizing edge reaches.
    function band() {
      const state = strip.state();
      if (!state || state.platform !== "windows" || state.maximized || state.fullscreen) return 0;
      return Number(state.edge) || 0;
    }
    function macTabTop(event) {
      const state = strip.state();
      const face = event.target instanceof Element ? event.target.closest(".tab") : null;
      return Boolean(face && state && state.platform !== "windows") && event.clientY < face.getBoundingClientRect().top + MAC_TAB_TOP;
    }
    // Whether the pointer is over a tab or a button (not "+") the web view
    // gives it on, above its box.
    function over(part, event) {
      return part.matches(".tab, .button") && !part.closest("#add") && event.clientY < part.getBoundingClientRect().top;
    }
    // "size", "corner" (the top left one), "move", "dead" (a press that does
    // nothing at all) or "" (pressed as the part under it).
    function place(event) {
      if (strip.dragged()) return "";
      if (event.clientY < band()) {
        const part = event.target instanceof Element && event.target.closest(".tab, .button, .gtitle, .chevron, .smenu");
        if (part && !over(part, event)) return "dead";
        return event.clientX < CORNER ? "corner" : "size";
      }
      if (empty(event.target)) return "move";
      return macTabTop(event) ? "move" : "";
    }
    return { place };
  };
})();
