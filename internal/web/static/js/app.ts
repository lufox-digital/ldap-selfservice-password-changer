import {
  buildChecklistValidators,
  mustMatchNewPassword,
  mustNotBeEmpty,
  mustNotIncludeUsername,
  mustNotMatchCurrentPassword,
  toggleValidator
} from "./validators.js";
import { initThemeToggle, initDensityToggle } from "./toggles.js";
import { bindSubmit, createBlurRunner, showSuccess } from "./form-submit.js";
import { type FieldError, setFieldErrors, setSubmitError, updateErrorSummary } from "./error-utils.js";
import { bindPolicyChecklist } from "./policy-ui.js";
import {
  ensureTurnstileWidget,
  getTurnstileToken,
  isTurnstileTokenMissing,
  resetTurnstile,
  turnstileRequestFields
} from "./turnstile.js";

interface Opts {
  minLength: number;
  minNumbers: number;
  minSymbols: number;
  minUppercase: number;
  minLowercase: number;
  passwordCanIncludeUsername: boolean;
}

export const init = (opts: Opts) => {
  initThemeToggle();
  initDensityToggle();

  const successContainer = document.querySelector<HTMLElement>("section[data-purpose='successContainer']");
  if (!successContainer) throw new Error("Could not find success container element");

  const form = document.querySelector<HTMLFormElement>("#form");
  if (!form) throw new Error("Could not find form element");

  const errorSummary = form.querySelector<HTMLDivElement>("#error-summary");
  if (!errorSummary) throw new Error("Could not find error summary element");

  const errorSummaryText = errorSummary.querySelector<HTMLSpanElement>("span[data-purpose='summaryText']");
  if (!errorSummaryText) throw new Error("Could not find error summary text element");

  const submitButton = form.querySelector<HTMLButtonElement>(
    ":scope > div[data-purpose='submit'] > button[type='submit']"
  );
  if (!submitButton) throw new Error("Could not find submit button element");

  const submitErrorContainer = form.querySelector<HTMLDivElement>(
    ":scope > div[data-purpose='submit'] > div[data-purpose='errors']"
  );
  if (!submitErrorContainer) throw new Error("Could not find submit error container element");

  type Field = [string, string, ((v: string) => string)[]];

  // New Password checks that compare with other fields.
  const newPasswordCrossChecks = [
    mustNotMatchCurrentPassword("New Password"),
    toggleValidator(mustNotIncludeUsername("New Password"), !opts.passwordCanIncludeUsername)
  ];

  const fieldsWithValidators = [
    ["username", "Username", [mustNotBeEmpty("Username")]],
    ["current_password", "Current Password", [mustNotBeEmpty("Current Password")]],
    [
      "new_password",
      "New Password",
      [mustNotBeEmpty("New Password"), ...newPasswordCrossChecks, ...buildChecklistValidators(opts, "New Password")]
    ],
    [
      "confirm_password",
      "Confirm New Password",
      [mustNotBeEmpty("Confirm New Password"), mustMatchNewPassword("Confirm New Password")]
    ]
  ] satisfies Field[];

  const fields = fieldsWithValidators.map(([name, label, validators]) => {
    const f = form.querySelector<HTMLDivElement>(`#${name}`);
    if (!f) throw new Error(`Field "${name}" does not exist`);
    const inputContainer = f.querySelector<HTMLDivElement>('div[data-purpose="inputContainer"]');
    if (!inputContainer) throw new Error(`Input container for "${name}" does not exist`);
    const input = inputContainer.querySelector<HTMLInputElement>("input");
    if (!input) throw new Error(`Input for "${name}" does not exist`);
    const revealButton = f.querySelector<HTMLButtonElement>('button[data-purpose="reveal"]');
    if (!revealButton && input.type === "password") throw new Error(`Reveal button for "${name}" does not exist`);
    const errorContainer = f.querySelector<HTMLDivElement>('div[data-purpose="errors"]');
    if (!errorContainer) throw new Error(`Error for "${name}" does not exist`);

    const getValue = () => input.value;
    const getErrors = (): string[] => validators.map((v) => v(getValue())).filter((msg) => msg.length > 0);
    const paint = (errors: string[]) => {
      setFieldErrors(errorContainer, inputContainer, input, errors);
    };

    if (revealButton) {
      revealButton.addEventListener("click", (e) => {
        e.preventDefault();
        const newType = input.type === "password" ? "text" : "password";
        const revealed = newType === "text";
        input.type = newType;
        f.dataset["revealed"] = revealed.toString();
        revealButton.setAttribute("aria-label", revealed ? "Hide password" : "Show password");
        revealButton.setAttribute("aria-pressed", revealed.toString());
      });
    }

    return { name, label, input, getValue, getErrors, paint };
  });

  const policyList = document.querySelector<HTMLUListElement>("#password-policy");
  const newPasswordField = fields.find((f) => f.name === "new_password");
  const policyUpdater = policyList && newPasswordField ? bindPolicyChecklist(policyList, newPasswordField, opts) : null;

  const touched = new Set<string>();
  const newPasswordErrors = document.getElementById("errors-new_password");
  const dependsOnOtherFields = (name: string) => name === "username" || name === "current_password";
  // True while the username or current password is being typed: New Password
  // then holds back cross-field errors it does not show yet until that blur.
  let crossChecksDeferred = false;

  // The errors the summary reports for a field, and New Password's inline
  // repaint while the username or current password is typed. While that
  // typing defers cross-field errors, it drops the ones not shown inline yet,
  // so the summary does not announce them early. It is not the inline list:
  // New Password shows only the errors no checklist row covers, while the
  // summary names its first error, checklist rules included; blur and submit
  // paint from getErrors().
  const visibleErrors = (f: (typeof fields)[number]): string[] => {
    const errors = f.getErrors();
    if (f !== newPasswordField || !crossChecksDeferred) return errors;
    const value = f.getValue();
    const crossErrors = new Set(newPasswordCrossChecks.map((v) => v(value)));
    const shown = new Set(Array.from(newPasswordErrors?.children ?? [], (el) => el.textContent));
    return errors.filter((err) => !crossErrors.has(err) || shown.has(err));
  };

  const buildSummary = (): FieldError[] => {
    const out: FieldError[] = [];
    for (const f of fields) {
      const first = visibleErrors(f)[0];
      if (first) out.push({ fieldId: f.input.id, label: f.label, error: first });
    }
    return out;
  };

  const toggleFields = (enabled: boolean) => {
    [submitButton, ...fields.map(({ input }) => input)].forEach((el) => {
      el.disabled = !enabled;
    });
    submitButton.dataset["loading"] = (!enabled).toString();
    submitButton.setAttribute("aria-busy", (!enabled).toString());
  };

  const runBlurWork = createBlurRunner(form);
  // On blur: mark the field touched and paint its inline errors.
  form.addEventListener(
    "blur",
    (e) => {
      const target = e.target as HTMLElement;
      const f = fields.find((x) => x.input === target);
      if (!f) return;
      runBlurWork(() => {
        touched.add(f.name);
        if (dependsOnOtherFields(f.name)) crossChecksDeferred = false;
        f.paint(f.getErrors());
        // Leaving the username or current password settles New Password's
        // cross-field errors, including ones that newly apply.
        if (dependsOnOtherFields(f.name) && newPasswordField && touched.has("new_password")) {
          newPasswordField.paint(newPasswordField.getErrors());
        }
        if (!errorSummary.classList.contains("hidden")) {
          updateErrorSummary(errorSummary, errorSummaryText, buildSummary(), false);
        }
      }, e.relatedTarget);
    },
    true // capture: blur doesn't bubble
  );

  // On every keystroke: update the policy checklist; re-paint the field
  // being typed into if it has been touched; keep the dependent
  // `confirm_password` in sync when the user edits `new_password`.
  form.addEventListener("input", (e) => {
    if (policyUpdater && newPasswordField) policyUpdater(newPasswordField.getValue());

    const target = e.target as HTMLElement;
    const f = fields.find((x) => x.input === target);
    // Only the user typing defers: a password manager filling the field
    // without focus gets no blur that would add the errors later.
    if (f) crossChecksDeferred = dependsOnOtherFields(f.name) && target === document.activeElement;
    if (f && touched.has(f.name)) f.paint(f.getErrors());

    if (f?.name === "new_password") {
      const confirm = fields.find((x) => x.name === "confirm_password");
      if (confirm && touched.has("confirm_password")) confirm.paint(confirm.getErrors());
    }

    // While the username or current password is being typed, only remove
    // New Password errors that no longer apply: adding them per keystroke
    // would flash the alert in and out ("j" matches, "jo" does not).
    // Blur adds the ones that newly apply. A fill without focus shows them
    // at once.
    if (f && dependsOnOtherFields(f.name) && newPasswordField && touched.has("new_password")) {
      newPasswordField.paint(visibleErrors(newPasswordField));
    }

    if (!errorSummary.classList.contains("hidden")) {
      updateErrorSummary(errorSummary, errorSummaryText, buildSummary(), false);
    }
  });

  const handleSubmit = async (e: SubmitEvent): Promise<void> => {
    e.preventDefault();
    crossChecksDeferred = false;

    // Paint every field red; the user is trying to submit, so they should
    // see all the work that's left.
    for (const f of fields) {
      touched.add(f.name);
      f.paint(f.getErrors());
    }

    const summary = buildSummary();
    updateErrorSummary(errorSummary, errorSummaryText, summary, true);
    if (summary.length > 0) return;

    setSubmitError(submitErrorContainer, "");
    toggleFields(false);

    const [username, oldPassword, newPassword] = fields.map((f) => f.getValue());

    try {
      const turnstileToken = getTurnstileToken(form);
      if (isTurnstileTokenMissing(form, turnstileToken)) {
        ensureTurnstileWidget();
        setSubmitError(submitErrorContainer, "Please complete the verification challenge.");
        toggleFields(true);
        return;
      }

      form.dispatchEvent(new Event("password-change-start"));
      const res = await fetch("/api/rpc", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          method: "change-password",
          params: [username, oldPassword, newPassword],
          ...turnstileRequestFields(turnstileToken)
        })
      });

      const body = await res.text();
      if (!res.ok) {
        let err = body;
        try {
          const parsed = JSON.parse(body) as { data?: string[] };
          err = parsed.data?.[0] ?? body;
        } catch (_e) {
          // use raw body
        }
        throw new Error(err);
      }

      showSuccess(form, successContainer);
    } catch (err) {
      setSubmitError(submitErrorContainer, (err as Error).message);
      resetTurnstile();
      toggleFields(true);
    }
  };

  bindSubmit(form, submitButton, handleSubmit);
};
