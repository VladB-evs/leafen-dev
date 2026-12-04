// The strip's tab bar away while one writes in the shown page, as the
// page's top bar (window_tabs_typing.go): Notion 7.44.1's tab bar fades its
// back and forward, its tabs, "+" and the line under it out with the page's
// top bar at a key, and back with it as the pointer moves — the sidebar's
// head over an open sidebar, the Windows app menu's mark and the window's
// own buttons staying (its Windows app, measured by pictures 2026-12-04 with
// its sidebar open and folded, the folded sidebar's buttons going too). The
// parts fade as the page's bar, 0.7s either way (tab_strip.html), and still
// answer the pointer meanwhile: its moves on them bring them back
// (tab_strip_pointer.js), and a button it comes on there keeps its tip
// till it comes on it again (tab_strip_tips.js); a tab still shows its card.
(function () {
  "use strict";
  const FADE = 700;
  let settled = 0;

  window.leafenStripTyping = function (typing) {
    const root = document.documentElement;
    if (root.classList.contains("typing") === Boolean(typing)) return;
    // The fade runs only as the bar goes or comes, not as its colors or its
    // sidebar's head change.
    window.clearTimeout(settled);
    root.classList.add("fading");
    root.classList.toggle("typing", Boolean(typing));
    settled = window.setTimeout(() => root.classList.remove("fading"), FADE);
  };
})();
