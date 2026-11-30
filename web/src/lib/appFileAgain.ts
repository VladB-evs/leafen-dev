import { reloadKeepingPlace } from "./reloadKeepingPlace";
import { serverAnswersNow } from "./serverAnswers";

// A file of the app's that failed to load in a page is fetched again only by
// a new load of the page: a browser keeps a module it couldn't fetch as
// failed for as long as the page stays — Chrome fails every later import of
// it at once, asking the server nothing. A page link's first load in an
// app's own browser, which turns the offline worker down and can drop a
// request as the page loads, met it twice (2026-11-29): the screen's code
// asked for again by "다시 시도" failed again, the press seeming to do
// nothing while a reload opened the page; and the first screen's language
// that didn't come drew every word as its key, with no way on.

// How long a press of "다시 시도" shows it is trying, at least.
const PRESS_SHOWN_MS = 600;

/**
 * "다시 시도" on a screen whose code didn't come does what a reload does:
 * it loads the page again, keeping what is open over it, once the server
 * answers — code still on its way is asked for anew the same way. While the
 * server doesn't answer the page stays, resolving false once the press has
 * shown it tried, and the screen's boundary goes on waiting for the server.
 */
export async function loadScreenCodeAgain(): Promise<boolean> {
  const pressedAt = performance.now();
  if (await serverAnswersNow()) {
    reloadKeepingPlace();
    return true;
  }
  const shown = performance.now() - pressedAt;
  if (shown < PRESS_SHOWN_MS) await new Promise((done) => { setTimeout(done, PRESS_SHOWN_MS - shown); });
  return false;
}

// Shared with the page's own loading screen, which loads the page once more
// for a file of the app's that failed as an element's (public/theme-init.js).
const RELOAD_KEY = "leafen:older-build-reload";
const RELOAD_ONCE_MS = 30_000;

function appDrawn() {
  const boot = document.getElementById("boot-screen");
  return Boolean(document.getElementById("root")?.hasChildNodes() || boot?.hidden);
}

/**
 * A file the app needs before it first draws failed: the page loads once
 * more, as its loading screen does for the files it names, while nothing is
 * drawn yet and the server answers — resolving true as it goes. Once the app
 * has drawn, the server doesn't answer, or the page loaded again for this a
 * moment ago, it stays (false).
 */
export async function loadPageAgainBeforeDrawn(): Promise<boolean> {
  if (typeof window === "undefined" || appDrawn()) return false;
  if (!(await serverAnswersNow()) || appDrawn()) return false;
  try {
    if (Date.now() - Number(window.sessionStorage.getItem(RELOAD_KEY) || 0) < RELOAD_ONCE_MS) return false;
    window.sessionStorage.setItem(RELOAD_KEY, String(Date.now()));
  } catch {
    return false;
  }
  window.location.reload();
  return true;
}
