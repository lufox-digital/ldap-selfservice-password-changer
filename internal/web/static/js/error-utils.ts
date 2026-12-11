/**
 * Shared error handling utilities for form validation
 * WCAG 2.2 AAA compliance helpers
 */

/** Whether the page renders the Lufox preset, whose icons are Material Symbols. */
export const isLufoxPreset = (): boolean => document.documentElement.dataset["brand"] === "lufox";

// SVG error icon for inline use (WCAG 1.4.1 - not relying on color alone)
// SECURITY: This is a hardcoded constant, never contains user input
const HEROICON_ERROR_ICON_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="inline-block h-3.5 w-3.5 shrink-0 mr-1" aria-hidden="true"><path fill-rule="evenodd" d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495zM10 5a.75.75 0 01.75.75v3.5a.75.75 0 01-1.5 0v-3.5A.75.75 0 0110 5zm0 9a1 1 0 100-2 1 1 0 000 2z" clip-rule="evenodd" /></svg>`;

// Material Symbols Rounded "warning" (FILL 1, weight 400) for the Lufox preset,
// which marks the page with data-brand="lufox" in the server-rendered HTML, so
// the choice can be made once when the module loads. Same classes as above.
// SECURITY: hardcoded constant, never contains user input
const LUFOX_ERROR_ICON_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 -960 960 960" fill="currentColor" class="inline-block h-3.5 w-3.5 shrink-0 mr-1" aria-hidden="true"><path d="M92-120q-9 0-15.5-4T66-135q-4-7-4.5-14.5T66-165l388-670q5-8 11.5-11.5T480-850q8 0 14.5 3.5T506-835l388 670q5 8 4.5 15.5T894-135q-4 7-10.5 11t-15.5 4H92Zm413.5-125.5Q514-254 514-267t-8.5-21.5Q497-297 484-297t-21.5 8.5Q454-280 454-267t8.5 21.5Q471-237 484-237t21.5-8.5Zm0-111Q514-365 514-378v-164q0-13-8.5-21.5T484-572q-13 0-21.5 8.5T454-542v164q0 13 8.5 21.5T484-348q13 0 21.5-8.5Z" /></svg>`;

export const ERROR_ICON_SVG = isLufoxPreset() ? LUFOX_ERROR_ICON_SVG : HEROICON_ERROR_ICON_SVG;

/**
 * Creates an error message element with icon
 * Uses safe DOM manipulation (no user data in innerHTML)
 */
export function createErrorElement(errorMessage: string): HTMLParagraphElement {
  const el = document.createElement("p");
  el.className = "flex items-start gap-1";

  // Create error icon using template element for safe SVG parsing
  // SECURITY: ERROR_ICON_SVG is a hardcoded constant defined above, not user input
  const template = document.createElement("template");
  template.innerHTML = ERROR_ICON_SVG;
  const icon = template.content.firstChild;
  if (icon) el.appendChild(icon);

  // Create text span with textContent which safely escapes all HTML
  const textSpan = document.createElement("span");
  textSpan.textContent = errorMessage;
  el.appendChild(textSpan);

  return el;
}

/** One entry in the error summary — a field and its first error message. */
export interface FieldError {
  fieldId: string; // id of the <input>, used as the anchor target
  label: string;
  error: string;
}

/**
 * The text of a summary entry. Most messages already start with the field
 * name ("Username must not be empty"); prefixing the label again would read
 * "Username: Username …". The label must be a whole word, so "Email" does not
 * swallow "Emailed …".
 */
const summaryEntryText = (fe: FieldError): string =>
  fe.error.startsWith(`${fe.label} `) ? fe.error : `${fe.label}: ${fe.error}`;

/**
 * Updates error summary visibility, content and focus (WCAG 3.3.6).
 * When errors exist, renders a linked list (<ol> of anchor links) so users
 * can jump directly to the broken field.
 */
export function updateErrorSummary(
  errorSummary: HTMLElement,
  errorSummaryText: HTMLElement,
  fieldErrors: FieldError[],
  focusOnErrors: boolean
): void {
  const errorCount = fieldErrors.length;

  if (errorCount === 0) {
    errorSummary.classList.add("hidden");
    return;
  }

  const fieldWord = errorCount === 1 ? "field" : "fields";
  const summaryText = `Please correct ${errorCount.toString()} ${fieldWord} below`;
  let list = errorSummary.querySelector<HTMLOListElement>("ol[data-purpose='errorList']");

  // The summary is an assertive live region: rebuilding it with the same
  // entries would announce it again on every keystroke. A submit rebuilds it
  // anyway, so a repeated failed submit is announced again.
  const entry = (href: string, text: string) => `${href} ${text}`;
  const wanted = fieldErrors.map((fe) => entry(`#${fe.fieldId}`, summaryEntryText(fe)));
  const shown = Array.from(list?.querySelectorAll("a") ?? [], (a) =>
    entry(a.getAttribute("href") ?? "", a.textContent)
  );
  if (
    !focusOnErrors &&
    !errorSummary.classList.contains("hidden") &&
    errorSummaryText.textContent === summaryText &&
    shown.length === wanted.length &&
    shown.every((s, i) => s === wanted[i])
  ) {
    return;
  }

  errorSummaryText.textContent = summaryText;
  if (!list) {
    list = document.createElement("ol");
    list.dataset["purpose"] = "errorList";
    list.className = "mt-2 ml-5 list-decimal space-y-1 text-sm text-error-dark dark:text-error-light";
    errorSummary.appendChild(list);
  }
  list.replaceChildren();

  for (const fe of fieldErrors) {
    const li = document.createElement("li");
    const a = document.createElement("a");
    a.href = `#${fe.fieldId}`;
    a.className = "underline hover:no-underline focus:ring-2 focus:ring-error-dark dark:focus:ring-error-light rounded";
    a.textContent = summaryEntryText(fe);
    a.addEventListener("click", (e) => {
      e.preventDefault();
      const target = document.getElementById(fe.fieldId);
      if (target) {
        target.focus();
        // Respect prefers-reduced-motion (WCAG 2.3.3).
        const prefersReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
        target.scrollIntoView({ block: "center", behavior: prefersReducedMotion ? "auto" : "smooth" });
      }
    });
    li.appendChild(a);
    list.appendChild(li);
  }

  errorSummary.classList.remove("hidden");
  if (focusOnErrors) errorSummary.focus();
}

/**
 * Render a server/submit error using the shared error element, so the visual
 * matches the inline field errors (icon + text).
 */
export function setSubmitError(container: HTMLElement, message: string): void {
  container.replaceChildren();
  if (message) container.appendChild(createErrorElement(message));
}

/** Toggle the red border and aria-invalid of a field (used by setFieldErrors). */
function setFieldInvalidStyle(inputContainer: HTMLElement, input: HTMLInputElement, invalid: boolean): void {
  if (invalid) {
    inputContainer.classList.add("!border-error-dark", "dark:!border-error-light");
    input.setAttribute("aria-invalid", "true");
  } else {
    inputContainer.classList.remove("!border-error-dark", "dark:!border-error-light");
    input.setAttribute("aria-invalid", "false");
  }
}

/**
 * Sets a field's error state. Only the first failing rule is shown: an empty
 * email field would otherwise read "must not be empty" and "must be a valid
 * email address" at once, and the second message adds nothing until the
 * first is fixed.
 */
export function setFieldErrors(
  errorContainer: HTMLElement,
  inputContainer: HTMLElement,
  input: HTMLInputElement,
  errors: string[],
  invalid = errors.length > 0
): void {
  setFieldInvalidStyle(inputContainer, input, invalid);

  // Only the first failing rule is shown. The container is a live region:
  // rebuilding it with the same message would announce it again on every
  // keystroke.
  const wanted = errors.slice(0, 1);
  const shown = Array.from(errorContainer.children, (el) => el.textContent);
  if (shown.length === wanted.length && shown.every((text, i) => text === wanted[i])) return;

  // Clear existing errors using safe DOM method
  errorContainer.replaceChildren();
  for (const error of wanted) {
    errorContainer.appendChild(createErrorElement(error));
  }
}
