import { useLayoutEffect, useRef, type FocusEvent, type MouseEvent, type PointerEvent } from "react";

/**
 * A name field that opens holding a value Leafen suggested — a friendly name,
 * the device's user name, the name an inviter wrote — keeps that value chosen
 * while it has focus, so typing replaces it and Enter keeps it, as a rename
 * field opens with the name chosen. Once the person types, the field is theirs.
 *
 * A press is how most people start typing there (on a phone always: the field
 * waits for a tap to raise the keyboard), and the browser's own press puts a
 * caret where it lands — at the suggestion's end, so the name typed next was
 * added to it. So the first press into the field while the whole suggestion
 * is chosen, or the press that brings the focus, keeps it chosen; the press
 * after that puts the caret as usual, as an address bar's second press does,
 * and a press that drags out part of the name keeps that part. A key typed
 * before the frame after the press — a quick hand, a busy device — finds it
 * chosen too: the key chooses it again first.
 */
export function useChosenSuggestion(value: string) {
  const ref = useRef<HTMLInputElement>(null);
  const typed = useRef(false);
  // Whether the field has had its press since it took the focus, and whether
  // the whole suggestion was chosen when the current press went down.
  const pressed = useRef(false);
  const wholeAtPress = useRef(false);
  // The press's choosing again, until its frame or the next key does it.
  const again = useRef<(() => void) | null>(null);
  // A suggestion that arrives after the field took focus (an invitation's
  // name) is chosen too.
  useLayoutEffect(() => {
    const field = ref.current;
    if (field && !typed.current && document.activeElement === field) field.setSelectionRange(0, field.value.length);
  }, [value]);
  // The field's own props, spread on the input.
  const field = {
    ref,
    onFocus: (event: FocusEvent<HTMLInputElement>) => {
      pressed.current = false;
      if (!typed.current) event.currentTarget.setSelectionRange(0, event.currentTarget.value.length);
    },
    onPointerDown: (event: PointerEvent<HTMLInputElement>) => {
      const field = event.currentTarget;
      wholeAtPress.current = document.activeElement !== field
        || (field.selectionStart === 0 && field.selectionEnd === field.value.length);
    },
    onClick: (event: MouseEvent<HTMLInputElement>) => {
      const field = event.currentTarget, keep = !typed.current && !pressed.current && wholeAtPress.current;
      pressed.current = true;
      // A label's press reaches the field as a click with no press of its own.
      wholeAtPress.current = false;
      if (!keep) return;
      // The browser puts the press's caret after the click (a press inside a
      // chosen text waits for the release, in case it drags the text): choose
      // the suggestion again before the next frame is drawn, or before a key
      // typed sooner takes its place, unless the press dragged out a part of it.
      const value = field.value;
      const choose = () => {
        if (again.current !== choose) return;
        again.current = null;
        if (document.activeElement === field && !typed.current && field.value === value
          && field.selectionStart === field.selectionEnd) field.setSelectionRange(0, value.length);
      };
      again.current = choose;
      requestAnimationFrame(choose);
    },
    onKeyDown: () => again.current?.(),
  };
  return { field, typed: () => { typed.current = true; } };
}
