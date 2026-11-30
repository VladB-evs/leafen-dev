/** A one-line field's editor as its element carries it (tiptap puts it on its view's element). */
type FieldEditor = {
  view: {
    state: { doc: { firstChild: { content: { size: number } } | null }; tr: { insertText(text: string, from: number, to: number): unknown } };
    dispatch(transaction: unknown): void;
  };
};

/**
 * Writes `text` in place of what a table cell's title or text field holds, as
 * its editor's own change, which it saves as it saves typing. For text typed
 * where the browser's editing commands are not there: outside a key (after a
 * press, Chrome refused insertText), or into a field without the focus.
 * False when `field` is no such editor.
 */
export function writeFieldWords(field: Element | null, text: string): boolean {
  const view = (field as (Element & { editor?: FieldEditor }) | null)?.editor?.view;
  const words = view?.state.doc.firstChild;
  if (!view || !words) return false;
  view.dispatch(view.state.tr.insertText(text, 1, 1 + words.content.size));
  return true;
}
