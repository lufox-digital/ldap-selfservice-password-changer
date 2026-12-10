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
 * Runs a field's blur work, unless the blur comes from a press on the submit
 * button: an inline error painted then pushes the button down under the
 * pointer, and the click lands beside it. The work then runs once after the
 * mouse is released, when the click (and the submit, which paints every
 * field) has happened. Tabbing onto the button is not a press.
 */
export const runUnlessSubmitPressed = (submitButton: HTMLButtonElement, work: () => void): void => {
  if (!submitButton.matches(":active")) {
    work();
    return;
  }
  document.addEventListener(
    "mouseup",
    () => {
      setTimeout(work, 0);
    },
    { capture: true, once: true }
  );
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
