import { Extension } from "@tiptap/core";
import { Plugin } from "@tiptap/pm/state";
import type { EditorView } from "@tiptap/pm/view";
import { takeDomSelection } from "@/lib/tiptapDomSelection";

type Ends = { anchorNode: Node | null; anchorOffset: number; focusNode: Node | null; focusOffset: number };

function browserEnds(view: EditorView): Ends {
  const root = view.root as Partial<Pick<Document, "getSelection">>;
  const selection = typeof root.getSelection === "function" ? root.getSelection() : view.dom.ownerDocument.getSelection();
  return { anchorNode: selection?.anchorNode ?? null, anchorOffset: selection?.anchorOffset ?? 0,
    focusNode: selection?.focusNode ?? null, focusOffset: selection?.focusOffset ?? 0 };
}

const sameEnds = (one: Ends, other: Ends) => one.anchorNode === other.anchorNode && one.anchorOffset === other.anchorOffset
  && one.focusNode === other.focusNode && one.focusOffset === other.focusOffset;

/** Whether a point stands in the editor's own words, not in a block's own field such as a database's cell. */
function inOwnText(view: EditorView, node: Node | null, offset: number) {
  if (!node || !view.dom.contains(node)) return false;
  try {
    return view.state.doc.resolve(view.posAtDOM(node, offset)).parent.inlineContent;
  } catch {
    return false;
  }
}

/**
 * A press that gives a field the focus puts its caret where it was pressed,
 * in every browser. Firefox places the press's caret before the focus event,
 * and the editor's focus change (Tiptap's, a change of its own) wrote the
 * caret the editor last had back over it: the first press on a page opened
 * in Firefox put the caret at the page's first letter and scrolled there,
 * and what was typed next went into the first line; a press back into the
 * page from its title went to where the caret had been (2026-12-02, 3 of 3
 * in Firefox). So the browser's caret is read before that change — only when
 * the browser has moved it since the press began, into the editor's own
 * words. Chrome and Safari place it after the focus: at the focus the
 * browser's caret is still where it was before the press, and read then a
 * caret left in an inline database's cell became the database chosen whole,
 * which the press then did not move, and the next letter took the database
 * away (2026-12-03). A press its own handler stops — a code block's colored
 * copy, which puts the caret itself — is left alone.
 */
export const NativeTiptapPressFocus = Extension.create({
  name: "nativePressFocus",
  // Ahead of the editor's focus change, which every extension of the usual rank follows.
  priority: 10_000,
  addProseMirrorPlugins: () => {
    let press: { event: MouseEvent; found: Ends } | null = null;
    return [new Plugin({ props: { handleDOMEvents: {
      mousedown: (view, event) => {
        const pressed = event.button === 0 ? { event, found: browserEnds(view) } : null;
        press = pressed;
        // The focus a press gives comes within it: a later one is not the press's.
        if (pressed) window.setTimeout(() => { if (press === pressed) press = null; });
        return false;
      },
      focus: (view) => {
        const pressed = press;
        press = null;
        if (!pressed || pressed.event.defaultPrevented) return false;
        const now = browserEnds(view);
        if (!sameEnds(now, pressed.found) && inOwnText(view, now.anchorNode, now.anchorOffset)
          && inOwnText(view, now.focusNode, now.focusOffset)) takeDomSelection(view);
        return false;
      },
    } } })];
  },
});
