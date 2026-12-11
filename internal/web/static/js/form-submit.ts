/**
 * Registers the form's submit handler and only then enables the form.
 *
 * The templates render the submit button disabled, so the browser's native
 * submit (a GET to the current URL with every field in the query string) cannot
 * run before this handler exists. The inputs are enabled too: a submit in flight
 * disables them, and Firefox restores that state when the page is reloaded.
 */
export const bindSubmit = (
  form: HTMLFormElement,
  submitButton: HTMLButtonElement,
  handleSubmit: (e: SubmitEvent) => Promise<void>
): void => {
  form.addEventListener("submit", (e) => {
    void handleSubmit(e);
  });
  for (const input of form.querySelectorAll<HTMLInputElement>("input")) {
    input.disabled = false;
  }
  submitButton.disabled = false;
};

const FALLBACK_MS = 500;

/**
 * Switches a page to its success state: the form and every element marked
 * `data-hide-on-success` (subtitles, navigation that no longer applies) are
 * hidden, and the success message is shown and focused. Without the focus
 * call, hiding the form would drop focus to <body> together with the submit
 * button that held it (WCAG 2.4.3).
 */
export const showSuccess = (form: HTMLFormElement, successContainer: HTMLElement): void => {
  form.classList.add("hidden");
  for (const el of document.querySelectorAll<HTMLElement>("[data-hide-on-success]")) {
    el.classList.add("hidden");
  }
  successContainer.classList.remove("hidden");
  successContainer.focus();
};

/**
 * Returns a runner for a field's blur work. A blur that a pointer press inside
 * the page card causes waits for that press to end: an inline error painted on
 * blur pushes everything below it down, and the release (and so the click)
 * would land beside the pressed control (Submit, the secondary link, the next
 * field's reveal button). The work runs after the click, or once the press is
 * cancelled or the pointer released elsewhere, and at the latest on a key press
 * or input. A new press before that (after a right-click whose context menu
 * kept the release) takes over: the work waits for its release instead. A
 * touch or pen release without a click (a tap on text) ends the press after
 * FALLBACK_MS. A blur that moves the focus into an iframe (the Turnstile
 * widget) waits FALLBACK_MS, since the page sees no press or release there;
 * a key press or input runs it earlier, and a press on the page takes it over
 * as above. A blur from the keyboard runs at once, except Tab into the
 * Turnstile iframe: the focus lands in no element of this page, so it waits
 * FALLBACK_MS like the iframe case above.
 */
export const createBlurRunner = (
  form: HTMLFormElement
): ((work: () => void, relatedTarget: EventTarget | null) => void) => {
  const area = form.closest<HTMLElement>(".page-card") ?? form;
  let pressed = false;
  let pending: (() => void)[] = [];
  const flush = () => {
    pressed = false;
    const run = pending;
    pending = [];
    for (const work of run) work();
  };
  const flushAfterClick = () => {
    if (pressed || pending.length > 0) setTimeout(flush, 0);
  };
  let fallback = 0;
  const flushLater = () => {
    clearTimeout(fallback);
    fallback = window.setTimeout(flush, FALLBACK_MS);
  };

  document.addEventListener(
    "pointerdown",
    () => {
      clearTimeout(fallback);
    },
    true
  );
  area.addEventListener(
    "pointerdown",
    () => {
      pressed = true;
    },
    true
  );
  // A touch release comes before the compatibility mousedown that moves the
  // focus, so a touch press ends with its click instead. A pen is treated
  // like touch: browsers differ in where its release falls.
  document.addEventListener(
    "pointerup",
    (e) => {
      if (e.pointerType !== "mouse") flushLater();
      else flushAfterClick();
    },
    true
  );
  document.addEventListener("click", flushAfterClick, true);
  for (const type of ["pointercancel", "keydown", "input"]) document.addEventListener(type, flush, true);

  return (work, relatedTarget) => {
    if (pressed) {
      pending.push(work);
      return;
    }
    flush();
    if (relatedTarget) {
      work();
      return;
    }
    // The focus left for no element of this page: check where it went.
    setTimeout(() => {
      if (document.activeElement?.tagName !== "IFRAME") {
        work();
        return;
      }
      pending.push(work);
      flushLater();
    }, 0);
  };
};

/**
 * Runs a page's init function and, if it throws, tells the user in the form's
 * submit error area. The submit button stays disabled in that case, and
 * without a message the form would just look broken.
 */
export const runInit = (start: () => void): void => {
  try {
    start();
  } catch (err) {
    const errors = document.querySelector<HTMLElement>("#form div[data-purpose='submit'] > div[data-purpose='errors']");
    if (errors) {
      errors.textContent =
        "This form could not start. Reload the page; if that does not help, contact your administrator.";
    }
    throw err;
  }
};
