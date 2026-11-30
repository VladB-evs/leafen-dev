import { layersOpened, onLayersChanged, topLayerZIndex } from "@/lib/overlayLayer";

// How long a view opened from a block has to come up before its let-go stops waiting for it.
const COMES_WITHIN_MS = 2000;

/**
 * Opens a block's full-screen view — its menu's "전체 화면", Space on the
 * chosen block, or its own tool — and lets the block go as that view closes,
 * as Notion's: the block stays chosen under the view and is let go by the
 * press or the Escape that closes it (seen 2026-11-29 in Chrome 1440, two
 * tabs: an embed's, a picture's and a PDF's view opened from the menu, an
 * embed's by Space; closed by its shade and by Escape, the next letter going
 * nowhere). A window the menu opens otherwise, a picture's crop, leaves it
 * chosen, as Notion's. The view is the first window to open after `open`; it
 * is gone once no window as high as it is open.
 */
export function openViewLettingGo(open: () => void, letGo: (() => void) | undefined) {
  if (!letGo) { open(); return; }
  const before = layersOpened();
  let viewAt: number | undefined, done = false;
  const stop = () => {
    if (done) return;
    done = true;
    unlisten();
    window.clearTimeout(timer);
  };
  const unlisten = onLayersChanged(() => {
    if (viewAt === undefined) {
      if (layersOpened() === before) return;
      viewAt = topLayerZIndex();
      if (viewAt === undefined) stop();
      return;
    }
    const top = topLayerZIndex();
    if (top !== undefined && top >= viewAt) return;
    stop();
    letGo();
  });
  const timer = window.setTimeout(() => { if (viewAt === undefined) stop(); }, COMES_WITHIN_MS);
  open();
}

/**
 * A block menu's media rows with the block let go as Notion's: "바꾸기" as its
 * window opens (seen 2026-11-06 on a Miro board: no blue behind the window),
 * "전체 화면" as its view closes (openViewLettingGo).
 */
export function menuLettingGo<T extends { onReplace(): void; onFullScreen?: () => void }>(
  menu: T | null | undefined, letGo: (() => void) | undefined,
): T | undefined {
  if (!menu) return undefined;
  const fullScreen = menu.onFullScreen;
  return {
    ...menu,
    onReplace: () => { letGo?.(); menu.onReplace(); },
    ...(fullScreen ? { onFullScreen: () => openViewLettingGo(fullScreen, letGo) } : {}),
  };
}
