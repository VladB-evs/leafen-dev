import { useEffect, useRef, useState, type RefObject } from "react";
import { DRAG_START } from "@/lib/dragReorderPointer";

/** A dependency handle on a bar (TimelineBar): "from" at its end starts a link, "to" at another's start takes it. */
const DEPENDENCY_HANDLE = "data-timeline-dependency-handle";

const onHandle = (target: EventTarget | null, side?: "from" | "to") =>
  target instanceof Element && Boolean(target.closest(side ? `[${DEPENDENCY_HANDLE}="${side}"]` : `[${DEPENDENCY_HANDLE}]`));

/**
 * The bar a new dependency link is being drawn from, while its successor is
 * chosen (the other bars show the handles that take it), and the one rule
 * that ends the choosing.
 *
 * Notion's (read 2026-12-03 in Chrome at 1440, two tabs at different times):
 * a press on a bar's end handle draws a line after the pointer, and its
 * release ends it — on another bar it makes the link, anywhere else (an
 * empty lane, the handle itself) nothing is left chosen. Here a drag from
 * the handle ends the same way. A press released where it began leaves the
 * successor to be chosen by a second press on another bar's start handle,
 * as the keyboard chooses it (Enter on the end handle, then on the other's):
 * that second way stays as it was, and is ended by a press anywhere but a
 * dependency handle, by Esc, or by pressing the same end handle again. The
 * press that ends it inside this timeline does only that — the lane under it
 * neither makes a row nor opens or moves a bar.
 */
export function useTimelineSuccessorChoice(canvasRef: RefObject<HTMLElement | null>, link: (successorId: string, predecessorId: string) => void) {
  const [from, setFrom] = useState<string | null>(null);
  const chosen = useRef<string | null>(null);
  // Where the end handle was pressed, while held, and whether its bar was being drawn from already.
  const held = useRef<{ x: number; y: number; again: boolean } | null>(null);
  const swallowClick = useRef(false);
  const choose = (rowId: string | null) => { chosen.current = rowId; setFrom(rowId); };
  const latestLink = useRef(link); latestLink.current = link;
  useEffect(() => {
    const end = () => { held.current = null; if (chosen.current !== null) { chosen.current = null; setFrom(null); } };
    const down = (event: PointerEvent) => {
      swallowClick.current = false;
      if (chosen.current === null || onHandle(event.target)) return;
      end();
      if (event.target instanceof Node && canvasRef.current?.contains(event.target)) {
        event.stopPropagation();
        event.preventDefault();
        swallowClick.current = true;
      }
    };
    const up = (event: PointerEvent) => {
      const press = held.current;
      if (!press || onHandle(event.target, "to")) return;
      held.current = null;
      if (press.again || Math.hypot(event.clientX - press.x, event.clientY - press.y) >= DRAG_START) end();
    };
    const click = (event: MouseEvent) => {
      if (!swallowClick.current) return;
      swallowClick.current = false;
      event.stopPropagation();
      event.preventDefault();
    };
    const key = (event: KeyboardEvent) => {
      if (event.key !== "Escape" || chosen.current === null) return;
      event.stopPropagation();
      event.preventDefault();
      end();
    };
    document.addEventListener("pointerdown", down, true);
    document.addEventListener("pointerup", up, true);
    document.addEventListener("pointercancel", end, true);
    document.addEventListener("click", click, true);
    document.addEventListener("keydown", key, true);
    return () => {
      document.removeEventListener("pointerdown", down, true);
      document.removeEventListener("pointerup", up, true);
      document.removeEventListener("pointercancel", end, true);
      document.removeEventListener("click", click, true);
      document.removeEventListener("keydown", key, true);
    };
  }, [canvasRef]);
  return {
    from,
    /** The end handle pressed by a pointer at `at`. */
    start(rowId: string, at: { clientX: number; clientY: number }) {
      held.current = { x: at.clientX, y: at.clientY, again: chosen.current === rowId };
      choose(rowId);
    },
    /** The end handle pressed by the keyboard: drawn from, or no longer. */
    toggle(rowId: string) { choose(chosen.current === rowId ? null : rowId); },
    /** Another bar's start handle taking the link, by a release on it or the keyboard. */
    take(rowId: string) {
      const predecessorId = chosen.current;
      held.current = null;
      choose(null);
      if (predecessorId && predecessorId !== rowId) latestLink.current(rowId, predecessorId);
    },
  };
}
