// Leafen's dialogs for rhwp-studio's alert, confirm and prompt, which
// build-rhwp.mjs puts in the studio's source as src/ui/leafen-dialogs.ts.
//
// In a frame with no origin — where the page's bridge offers
// window.leafenHost (leafen-bridge.js) — the browser shows no window.alert,
// confirm or prompt: the frame's sandbox has no allow-modals, so an alert
// says nothing, confirm answers "cancel" and prompt nothing. There the
// studio asks in a dialog of its own instead, drawn as its other dialogs
// are: an alert at once, what called it going on as it would after the
// browser's; confirm and prompt by the answer given, where the studio waits
// for it (build-rhwp.mjs has those places call ask() and askText()).
// Elsewhere the browser's own are used, as before.
import { ModalDialog } from './dialog';

const inLeafen = () => Boolean((globalThis as { leafenHost?: unknown }).leafenHost);

// A desktop editor's message boxes go under its own name.
const TITLE = '한글 문서';

// The dialogs open now, the last on top. The top one takes every key
// before anything else in the studio does — the editor, or a dialog of the
// studio's own it opened over, whose keys would act on that one too.
const shown: Question[] = [];
function keys(event: KeyboardEvent): void {
  const top = shown[shown.length - 1];
  if (!top) return;
  event.stopImmediatePropagation();
  top.key(event);
}

class Question extends ModalDialog {
  private field: HTMLInputElement | null = null;
  private answer: string | null = null;
  private answered: ((answer: string | null) => void) | null = null;
  private before: Element | null = null;

  constructor(
    private readonly message: string,
    private readonly kind: 'alert' | 'confirm' | 'prompt',
    private readonly value = '',
  ) {
    super(TITLE, 360);
  }

  protected createBody(): HTMLElement {
    const body = document.createElement('div');
    body.style.padding = '16px 20px';
    body.style.lineHeight = '1.6';
    const text = document.createElement('div');
    text.style.whiteSpace = 'pre-line';
    text.style.overflowWrap = 'anywhere';
    text.textContent = this.message;
    body.append(text);
    if (this.kind === 'prompt') {
      this.field = document.createElement('input');
      this.field.type = 'text';
      // The studio's field look, as wide as the dialog and read from the start
      // (its own fields hold numbers, at the end).
      this.field.className = 'dialog-input';
      this.field.style.width = '100%';
      this.field.style.height = '26px';
      this.field.style.textAlign = 'start';
      this.field.style.marginBlockStart = '8px';
      this.field.value = this.value;
      this.field.setAttribute('aria-label', this.message);
      body.append(this.field);
    }
    return body;
  }

  protected onConfirm(): void {
    this.answer = this.field ? this.field.value : '';
  }

  ask(): Promise<string | null> {
    return new Promise((resolve) => {
      this.answered = resolve;
      this.before = document.activeElement;
      this.show();
      // An alert only tells: its one button is the confirming one.
      if (this.kind === 'alert') this.dialog.querySelector('.dialog-footer .dialog-btn:not(.dialog-btn-primary)')?.remove();
      this.dialog.setAttribute('role', this.kind === 'alert' ? 'alertdialog' : 'dialog');
      if (this.field) {
        this.field.focus();
        this.field.select();
      }
      if (shown.length === 0) window.addEventListener('keydown', keys, true);
      shown.push(this);
    });
  }

  key(event: KeyboardEvent): void {
    // A word being put together in the field goes on as typed.
    if (event.isComposing || event.key === 'Process') return;
    if (event.key === 'Escape') {
      event.preventDefault();
      this.hide();
    } else if (event.key === 'Enter') {
      event.preventDefault();
      this.dialog.querySelector<HTMLButtonElement>('.dialog-btn-primary')?.click();
    } else if (event.target !== this.field) {
      event.preventDefault();
    }
  }

  override hide(): void {
    const answered = this.answered;
    if (!answered) return;
    this.answered = null;
    shown.splice(shown.indexOf(this), 1);
    if (shown.length === 0) window.removeEventListener('keydown', keys, true);
    super.hide();
    // Over another dialog, what had the focus there has it again; with none
    // left, the studio gives the editor its caret back (MODAL_DIALOG_CLOSED_EVENT).
    if (document.querySelector('.modal-overlay') && this.before instanceof HTMLElement && this.before.isConnected) {
      this.before.focus();
    }
    answered(this.answer);
  }
}

/** The studio's yes-or-no question: true when the person confirmed. */
export function ask(message: string): Promise<boolean> {
  if (!inLeafen()) return Promise.resolve(window.confirm(message));
  return new Question(String(message), 'confirm').ask().then((answer) => answer !== null);
}

/** The studio's question for a word: what the person gave, or null. */
export function askText(message: string, value = ''): Promise<string | null> {
  if (!inLeafen()) return Promise.resolve(window.prompt(message, value));
  return new Question(String(message), 'prompt', String(value ?? '')).ask();
}

if (inLeafen()) {
  window.alert = (message?: unknown) => {
    void new Question(String(message ?? ''), 'alert').ask();
  };
}
