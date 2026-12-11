# Accessibility Guide

## Overview

This application targets **WCAG 2.2 Level AAA compliance** with adaptive features that respond to user preferences and device capabilities. When the optional Cloudflare Turnstile integration is enabled, its third-party challenge iframe is provided by Cloudflare and is outside the application's direct accessibility control; the AAA claim therefore applies to the application's own frontend rather than third-party Turnstile content. Turnstile-protected password operations require JavaScript to obtain the client-side verification token. This guide explains the accessibility features, compliance details, and testing procedures.

## WCAG 2.2 Compliance Summary

### Level AAA Criteria Targeted

| Criterion | Level | Description                 | Implementation                                                                |
| --------- | ----- | --------------------------- | ----------------------------------------------------------------------------- |
| **1.4.6** | AAA   | Contrast (Enhanced)         | 7:1 for form text and button labels, except the light-mode footer (see below) |
| **1.4.8** | AAA   | Visual Presentation         | Enhanced text spacing, generous padding                                       |
| **2.3.3** | AAA   | Animation from Interactions | Respects `prefers-reduced-motion`                                             |
| **2.5.5** | AAA   | Target Size (Enhanced)      | 44×44px buttons and 44px-tall inputs (comfortable mode)                       |

Exception to 1.4.6: the footer attribution in light mode meets 1.4.3 (4.5:1) only: `text-gray-500` is about 4.8:1 and the `text-blue-600` link about 5.3:1 on white. In dark mode both reach 7:1. In compact mode the subtitle, the footer and links use `compact:text-xs` (12px). Labels, hints, error text, the password checklist and the button text in compact mode are 14px; text typed into an input is 16px in both modes.

### Level AA Criteria Met

| Criterion  | Level | Description           | Implementation                                   |
| ---------- | ----- | --------------------- | ------------------------------------------------ |
| **1.4.3**  | AA    | Contrast (Minimum)    | Met everywhere; 7:1 except the light-mode footer |
| **1.4.10** | AA    | Reflow                | Responsive design, no horizontal scroll          |
| **1.4.11** | AA    | Non-text Contrast     | 3:1 for UI components                            |
| **1.4.12** | AA    | Text Spacing          | User-adjustable spacing supported                |
| **2.4.7**  | AA    | Focus Visible         | Enhanced focus indicators on all elements        |
| **2.5.8**  | AA    | Target Size (Minimum) | 36×36px buttons (compact mode)                   |
| **4.1.2**  | AA    | Name, Role, Value     | Comprehensive ARIA attributes                    |
| **4.1.3**  | AA    | Status Messages       | ARIA live regions for validation                 |

## Accessibility Features

### 1. Adaptive Dark Mode

Three-state theme system that adapts to user preferences:

- **Auto Mode**: Automatically follows system `prefers-color-scheme`
- **Light Mode**: High-contrast light theme (7:1 ratio; the footer attribution 4.5:1)
- **Dark Mode**: High-contrast dark theme (7:1 ratio)

**Reactive Monitoring**: Changes automatically when system preference changes without page reload.

**Color System**:

```css
/* Light mode */
--color-gray-900: oklch(15% 0.034 264.665); /* Text */
--color-gray-100: oklch(99.5% 0.003 264.542); /* Background */
/* Contrast ratio: 7:1 (AAA) */

/* Dark mode: inverted with same 7:1 ratio */
```

**Adaptive Contrast**:

- **High Contrast Mode** (`prefers-contrast: more`): Increases to `oklch(10% 0.04 264.665)` with thicker borders
- **Low Contrast Mode** (`prefers-contrast: less`): Reduces to `oklch(25% 0.02 264.665)` for light sensitivity

### 2. Adaptive Density System

Three-state density system that adapts to device capabilities:

- **Auto Mode**: Automatically detects touch devices and high contrast preferences
- **Comfortable Mode**: Spacious layout with 44×44px buttons and 48px input boxes (44px-tall inputs)
- **Compact Mode**: Condensed layout with 36×36px buttons and 36px input boxes on devices without a touch screen; with a touch screen buttons stay 44px and input boxes 48px

#### Comfortable Mode

- ✅ 44×44px minimum touch targets for buttons and 44px-tall text inputs (2.5.5 AAA; see below)
- ✅ Enhanced spacing and padding

**Automatic Activation**:

- Touch devices (`pointer: coarse`)
- High contrast preference (`prefers-contrast: more`)

#### Compact Mode

- ✅ 36×36px minimum button targets with a fine pointer (2.5.8 AA; 2.5.5 AAA is met for buttons in comfortable mode)
- ✅ On a device with a touch screen (`any-pointer: coarse`, which also matches a touchscreen laptop whose primary pointer is a trackpad) the toolbar toggles, reveal buttons and form buttons keep 44px (`compact:any-pointer-coarse:h-11`) and input boxes 48px (`compact:any-pointer-coarse:h-12`), so a user who picks compact mode there keeps 2.5.5
- ✅ Optimized spacing for mouse/trackpad users

The sizes above are the bordered boxes. For a text field the focusable `<input>` sits inside its box, inside a 2px border and 12px side padding, so the box is taller than the target: 48px in comfortable mode and in compact mode on a touch screen (`h-12`), which leaves the input 44px tall and 28px narrower than the box. With `prefers-contrast: more` the border grows to 3px and the box to 50px (`contrast-more:…:h-[50px]`), so the input stays 44px. In compact mode with a mouse the box is 36px and the input 32px; with `prefers-contrast: more` it is 30px, but automatic density never picks compact mode then, so only a compact mode chosen by hand gives 30px. Clicking the box's border or padding does not focus the input; clicking the field's label does.

Both modes show the same content: every field label is visible above its input at 14px, and error text and the password checklist are 14px. Only the subtitle, the footer and links shrink to 12px in compact mode (`compact:text-xs`).

**Automatic Activation**:

- Mouse/trackpad devices (`pointer: fine`)
- Normal contrast preference

### 3. Keyboard Navigation

Full keyboard accessibility:

- **Tab**: Navigate forward through interactive elements
- **Shift+Tab**: Navigate backward
- **Enter/Space**: Activate buttons and toggles
- **Arrow Keys**: Navigate within groups (future enhancement)

All interactive elements have visible focus indicators that exceed WCAG 2.2 requirements.

### 4. Screen Reader Support

Comprehensive ARIA implementation:

- **Landmark Regions**: `<header>`, `<main>`, `<form>` with proper roles
- **Dynamic States**: Real-time updates via ARIA live regions
- **Descriptive Labels**: All form fields have accessible labels
- **Error Messaging**: Field-specific validation with `aria-describedby`
- **Button States**: Theme and density toggles with descriptive `aria-label`

**Example ARIA Labels**:

```html
<!-- Density toggle (toolbar) -->
<button
  type="button"
  id="densityToggle"
  aria-label="Density: automatic (follows your device). Click to switch to comfortable"
></button>

<!-- New password: the input and its reveal button are siblings -->
<input
  id="input-new_password"
  type="password"
  aria-invalid="false"
  aria-describedby="errors-new_password password-policy-length password-policy-numbers"
/>
<button type="button" data-purpose="reveal" aria-label="Show password" aria-pressed="false"></button>
<div id="errors-new_password" role="alert" aria-live="polite"></div>
```

### 5. Motion & Animation

Respects user motion preferences (WCAG 2.3.3 AAA):

```css
@media (prefers-reduced-motion: reduce) {
  * {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
  }
}
```

All animations disabled instantly for users with motion sensitivity.

### 6. Field Hints

A field that needs a hint shows it permanently below its label, for example the username format:

- **Always visible**: no toggle button, so the hint costs no click and no extra tab stop
- **Screen Reader Friendly**: the input's `aria-describedby` points to the hint
- **Password rules**: the live requirements checklist below the new-password field takes the place of a hint; the new-password input's `aria-describedby` points to each of its rules, so the description reads every rule with its met/unmet state. A reason the checklist has no row for (the field is empty, the password contains the username, or it matches the current password) appears as inline error text. While the username or current password is being typed, such an error is only removed once it no longer applies; one that newly applies appears when that field loses focus, so the alert does not flash on and off per keystroke. The description reads that error container first, then one item per rule; which rules exist depends on the configured minimums, so the ids in the example above vary

### 7. Password Manager Support

Optimized for credential managers:

```html
<input type="text" name="username" autocomplete="username" />

<input type="password" name="current" autocomplete="current-password" />

<input type="password" name="new" autocomplete="new-password" />
```

## Testing Procedures

### Automated Testing

#### Contrast Ratio Verification

**Tools**:

- [WebAIM Contrast Checker](https://webaim.org/resources/contrastchecker/)
- Browser DevTools Accessibility Inspector

**Expected Results**:

- All text: ≥7:1 (AAA), except the light-mode footer attribution: ≥4.5:1 (AA)
- UI components: ≥3:1 (AA)
- Focus indicators: ≥3:1 (AA)

#### Keyboard Navigation

**Test**:

1. Disconnect mouse
2. Use Tab to navigate through all elements
3. Verify all interactive elements reachable
4. Verify visible focus indicators on all elements

**Expected Results**:

- All buttons, inputs, and links focusable
- Focus indicators visible with 2px outline
- Logical tab order (top to bottom, left to right)

### Screen Reader Testing

**Recommended Tools**:

- **NVDA** (Windows, free)
- **JAWS** (Windows, commercial)
- **VoiceOver** (macOS, built-in)
- **TalkBack** (Android, built-in)

#### Test Checklist

1. **Page Structure**
   - [ ] Proper headings hierarchy (H1 → H2)
   - [ ] Landmark regions announced correctly
   - [ ] Form label associations working

2. **Interactive Elements**
   - [ ] Theme toggle state announced ("Dark mode activated")
   - [ ] Density toggle state announced with detailed description
   - [ ] Password reveal button state changes ("Show password" / "Hide password")
   - [ ] Form validation errors announced in context

3. **Dynamic Content**
   - [ ] Validation errors announced when they appear
   - [ ] Focusing the new-password field announces each password rule with its met/unmet state as its description
   - [ ] Loading states announced ("Form is busy")

### System Preference Testing

#### Dark Mode

**Test**:

1. Set density toggle to "Auto"
2. Change system dark mode preference
3. Verify application adapts without reload

**Operating Systems**:

- **Windows**: Settings → Personalization → Colors → Choose your color
- **macOS**: System Preferences → Appearance → Light/Dark
- **Linux**: Varies by desktop environment

#### High Contrast

**Test**:

1. Enable high contrast mode
2. Verify application adapts to enhanced contrast
3. Check borders become thicker

**Operating Systems**:

- **Windows**: Settings → Accessibility → Contrast themes
- **macOS**: System Preferences → Accessibility → Display → Increase contrast

#### Reduced Motion

**Test**:

1. Enable reduced motion preference
2. Interact with toggles and form elements
3. Verify no visual motion/animations

**Operating Systems**:

- **Windows**: Settings → Accessibility → Visual effects → Animation effects (OFF)
- **macOS**: System Preferences → Accessibility → Display → Reduce motion
- **Linux**: Varies by desktop environment

### Touch Device Testing

#### Comfortable Mode Auto-Activation

**Test**:

1. Set density to "Auto"
2. Open DevTools Device Toolbar (Ctrl+Shift+M)
3. Select mobile device (iPhone, Android)
4. Verify density switches to "Comfortable"

**Expected Results**:

- Density automatically switches to Comfortable mode
- All labels visible
- Button touch targets ≥44×44px; text inputs ≥44px tall

#### Compact Mode Auto-Activation

**Test**:

1. Set density to "Auto"
2. Use desktop browser with mouse
3. Verify density switches to "Compact"

**Expected Results**:

- Density automatically switches to Compact mode
- Labels stay visible
- Button targets ≥36×36px; text inputs ≥32px tall (automatic density never picks compact mode under `prefers-contrast: more`)

### Manual Accessibility Audit

Use browser DevTools Accessibility Inspector:

**Chrome**:

1. Open DevTools (F12)
2. Go to "Lighthouse" tab
3. Check "Accessibility"
4. Generate report

**Firefox**:

1. Open DevTools (F12)
2. Go to "Accessibility" tab
3. Enable accessibility features
4. Inspect element tree

**Expected Results**:

- 100% accessibility score (or close to it)
- No contrast errors
- No missing ARIA attributes
- Proper semantic HTML structure

## Common Accessibility Patterns

### Focus Management

All interactive elements receive visible focus:

```css
button:focus {
  outline: 2px solid var(--color-gray-900);
  outline-offset: 2px;
}
```

### Error Handling

Field-specific error messages with ARIA:

```html
<input aria-invalid="true" aria-describedby="errors-username" />
<div id="errors-username" role="alert">Username must not be empty</div>
```

### Live Regions

Dynamic content changes announced:

```html
<div role="region" aria-live="polite">Password requirements appear here</div>
```

## Accessibility Resources

### WCAG 2.2 Quick Reference

- [Official WCAG 2.2 Guidelines](https://www.w3.org/WAI/WCAG22/quickref/)
- [Level AAA Filter](https://www.w3.org/WAI/WCAG22/quickref/?currentsidebar=%23col_customize&levels=aaa)

### Testing Tools

- [axe DevTools](https://www.deque.com/axe/devtools/) - Browser extension
- [WAVE](https://wave.webaim.org/) - Web accessibility evaluation tool
- [Lighthouse](https://developers.google.com/web/tools/lighthouse) - Built into Chrome DevTools

### Screen Readers

- [NVDA](https://www.nvaccess.org/) - Free, Windows
- [VoiceOver](https://www.apple.com/accessibility/voiceover/) - Free, macOS/iOS
- [TalkBack](https://support.google.com/accessibility/android/answer/6283677) - Free, Android

### Color Contrast

- [WebAIM Contrast Checker](https://webaim.org/resources/contrastchecker/)
- [Contrast Ratio Calculator](https://contrast-ratio.com/)

## Support & Feedback

If you encounter accessibility issues:

1. Check this documentation for expected behavior
2. Test with latest browser version
3. Report issues on GitHub with:
   - Browser and version
   - Operating system
   - Assistive technology used (if applicable)
   - Steps to reproduce
   - Expected vs actual behavior

## Future Enhancements

Potential accessibility improvements:

- **Skip Links**: Add "Skip to main content" link
- **Focus Trap**: Modal dialogs with focus management
- **Keyboard Shortcuts**: Customizable shortcuts for power users
- **Language Support**: Multi-language support with proper `lang` attributes
- **Font Size**: User-controlled font size adjustment
