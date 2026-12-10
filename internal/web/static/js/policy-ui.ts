/**
 * Live password-policy checklist.
 *
 * Renders a <li> per rule inside the provided <ul>, then returns an
 * `update(value)` function the caller invokes on every keystroke. On each
 * call, the list items flip between "unmet" (neutral dot) and "met" (green
 * check). Screen readers pick up the change via `aria-live="polite"` on the
 * <ul>; each item carries its met/unmet state as visually hidden text.
 *
 * SECURITY: SVG nodes are built via createElementNS — no innerHTML, no
 * string concatenation. Rule labels reach the DOM via textContent.
 */

import { buildChecklistValidators, buildPolicyRules, type PolicyOpts, type PolicyRule } from "./validators.js";
import { isLufoxPreset, setFieldErrors, setFieldInvalidStyle } from "./error-utils.js";

const SVG_NS = "http://www.w3.org/2000/svg";

// Material Symbols Rounded (FILL 1, weight 400) for the Lufox preset: an
// empty ring for an unmet rule and a filled check circle for a met one.
const LUFOX_UNMET_PATH =
  "M480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Z";
const LUFOX_MET_PATH =
  "m421-389-98-98q-9-9-22-9t-23 10q-9 9-9 22t9 22l122 123q9 9 21 9t21-9l239-239q10-10 10-23t-10-23q-10-9-23.5-8.5T635-603L421-389Zm59 309q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z";

function makeSymbolIcon(d: string): SVGSVGElement {
  const svg = document.createElementNS(SVG_NS, "svg");
  svg.setAttribute("viewBox", "0 -960 960 960");
  svg.setAttribute("fill", "currentColor");
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("class", "inline-block h-4 w-4 shrink-0");
  const path = document.createElementNS(SVG_NS, "path");
  path.setAttribute("d", d);
  svg.appendChild(path);
  return svg;
}

function makeDotIcon(): SVGSVGElement {
  if (isLufoxPreset()) return makeSymbolIcon(LUFOX_UNMET_PATH);
  const svg = document.createElementNS(SVG_NS, "svg");
  svg.setAttribute("viewBox", "0 0 20 20");
  svg.setAttribute("fill", "currentColor");
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("class", "inline-block h-4 w-4 shrink-0");
  const circle = document.createElementNS(SVG_NS, "circle");
  circle.setAttribute("cx", "10");
  circle.setAttribute("cy", "10");
  circle.setAttribute("r", "3");
  svg.appendChild(circle);
  return svg;
}

function makeCheckIcon(): SVGSVGElement {
  if (isLufoxPreset()) return makeSymbolIcon(LUFOX_MET_PATH);
  const svg = document.createElementNS(SVG_NS, "svg");
  svg.setAttribute("viewBox", "0 0 20 20");
  svg.setAttribute("fill", "currentColor");
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("class", "inline-block h-4 w-4 shrink-0");
  const path = document.createElementNS(SVG_NS, "path");
  path.setAttribute("fill-rule", "evenodd");
  path.setAttribute("clip-rule", "evenodd");
  path.setAttribute(
    "d",
    "M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
  );
  svg.appendChild(path);
  return svg;
}

/**
 * Render the policy list once. Returns an updater that toggles met/unmet
 * state on each <li> based on the current input value.
 */
export function renderPolicyList(list: HTMLElement, rules: PolicyRule[]): (value: string) => void {
  list.replaceChildren();

  const items = rules.map((rule) => {
    const li = document.createElement("li");
    li.className = "flex items-center gap-2 transition-colors";
    // A stable id lets the password input reference each rule in its
    // aria-describedby, so the description carries the rules themselves.
    li.id = `${list.id}-${rule.id}`;
    li.dataset["rule"] = rule.id;
    li.dataset["met"] = "false";
    // The list is a live region: atomic items present a flip as the whole
    // rule ("At least 12 characters — met"), not the bare state.
    li.setAttribute("aria-atomic", "true");

    const iconWrap = document.createElement("span");
    iconWrap.dataset["purpose"] = "icon";
    iconWrap.className = "inline-flex text-gray-500 dark:text-gray-400";
    iconWrap.appendChild(makeDotIcon());
    li.appendChild(iconWrap);

    const text = document.createElement("span");
    text.textContent = rule.label;
    li.appendChild(text);

    // The state is text content, not an aria-label, so every browser and
    // screen reader reads it with the rule.
    const status = document.createElement("span");
    status.className = "sr-only";
    status.dataset["purpose"] = "status";
    status.textContent = " — unmet";
    li.appendChild(status);

    list.appendChild(li);
    return { li, iconWrap, status, rule };
  });

  return (value: string) => {
    for (const { li, iconWrap, status, rule } of items) {
      const met = rule.check(value);
      const prevMet = li.dataset["met"] === "true";
      if (met === prevMet) continue;

      li.dataset["met"] = met.toString();
      status.textContent = ` — ${met ? "met" : "unmet"}`;

      // Color: green-800 on light / green-300 on dark meets WCAG AAA 7:1.
      // Neutral gray for unmet (never red — unmet is not an error yet).
      li.classList.toggle("text-green-800", met);
      li.classList.toggle("dark:text-green-300", met);
      iconWrap.classList.toggle("text-green-800", met);
      iconWrap.classList.toggle("dark:text-green-300", met);
      iconWrap.classList.toggle("text-gray-500", !met);
      iconWrap.classList.toggle("dark:text-gray-400", !met);

      iconWrap.replaceChildren();
      iconWrap.appendChild(met ? makeCheckIcon() : makeDotIcon());
    }
  };
}

/**
 * Make the checklist part of the input's description, after whatever the
 * input already references (its error container, so a blocking reason is
 * read before the rules). The rule items are referenced one by one because
 * the list's own aria-label would otherwise replace their text.
 */
function describeInputByPolicyList(input: HTMLInputElement, list: HTMLElement): void {
  const ruleIds = Array.from(list.querySelectorAll("li"), (li) => li.id).filter((id) => id.length > 0);
  const describedBy = input.getAttribute("aria-describedby") ?? "";
  input.setAttribute("aria-describedby", [describedBy, ...ruleIds].join(" ").trim());
}

export interface ChecklistField {
  label: string;
  input: HTMLInputElement;
  getValue: () => string;
  paint: (errors: string[]) => void;
}

/**
 * Attach the live checklist to a password field: render the rules, make them
 * part of the field's description, and replace the field's paint() so that
 * its inline text shows only the errors no checklist row covers (e.g. the
 * password contains the username). Border and aria-invalid still follow
 * every error. Returns the updater to call on every keystroke.
 */
export function bindPolicyChecklist(
  list: HTMLElement,
  field: ChecklistField,
  opts: PolicyOpts
): (value: string) => void {
  const update = renderPolicyList(list, buildPolicyRules(opts));
  const checklistValidators = buildChecklistValidators(opts, field.label);
  update(field.getValue());
  describeInputByPolicyList(field.input, list);

  const inputContainer = field.input.closest<HTMLElement>('[data-purpose="inputContainer"]');
  const errorContainer = document.getElementById(`errors-${field.input.name}`);
  if (!inputContainer || !errorContainer) throw new Error(`Containers for "${field.input.name}" do not exist`);

  field.paint = (errors) => {
    const value = field.getValue();
    const covered = new Set(checklistValidators.map((v) => v(value)));
    setFieldErrors(
      errorContainer,
      inputContainer,
      field.input,
      errors.filter((e) => !covered.has(e))
    );
    setFieldInvalidStyle(inputContainer, field.input, errors.length > 0);
  };

  return update;
}
