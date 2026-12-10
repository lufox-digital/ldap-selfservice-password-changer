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
 * hidden, every element marked `data-show-on-success` (the next step) is
 * shown unless revealNextStep is false, and the success message is shown and
 * focused. An outcome with no next step on this site (a reset that left the
 * account locked) passes false. Without the focus
 * call, hiding the form would drop focus to <body> together with the submit
 * button that held it (WCAG 2.4.3).
 */
export const showSuccess = (form: HTMLFormElement, successContainer: HTMLElement, revealNextStep = true): void => {
  form.classList.add("hidden");
  for (const el of document.querySelectorAll<HTMLElement>("[data-hide-on-success]")) {
    el.classList.add("hidden");
  }
  if (revealNextStep) {
    for (const el of document.querySelectorAll<HTMLElement>("[data-show-on-success]")) {
      el.classList.remove("hidden");
    }
  }
  successContainer.classList.remove("hidden");
  successContainer.focus();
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
