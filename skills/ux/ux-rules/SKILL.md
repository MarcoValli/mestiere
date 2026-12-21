---
name: ux-rules
description: General UX rules for digital interfaces - usability heuristics, layout and hierarchy, cognitive load, input and targets, feedback and response times, component states, errors, forms, navigation, copy, accessibility (WCAG 2.2 AA), control and undo, dark patterns - with a review procedure and severity scale. Use when designing a new screen, flow or component, or when asked to review, validate, audit or critique a screen, mock or flow for usability.
---
# UX rules

A checklist for two jobs: **designing** a screen (start from the rules, then
draw) and **reviewing** one (walk the task, then sweep the rules). Every rule has
an id so a finding can cite it. AI features add the `ux-ai-patterns` skill.

The project's own design documents (design system, tokens, product brief, copy
guide) win where they are more specific than these rules.

## Review procedure

1. Name the user, their goal and the task the screen serves. No task, no review.
2. Walk the task step by step (cognitive walkthrough). At each step ask: will the
   user try to do the right thing; will they notice the control for it; will they
   connect the control with the effect; will they see that it worked?
3. Sweep the sections below, states included (S1), on every screen of the flow.
4. Report each finding as: where, rule id, severity, problem, fix. Add what works,
   briefly, and what a static screen cannot show (timing, motion, screen reader
   output, real data). Accessibility needs manual testing with assistive
   technology to be validated, never only a visual check.

Severity (Nielsen): **0** not a problem, **1** cosmetic, **2** minor (slows or
annoys), **3** major (users fail or err often; fix before release), **4**
catastrophe (data loss, blocked task, security or legal exposure). Rate by
frequency, impact and persistence together.

## H. Heuristics (Nielsen, Shneiderman)

- **H1 Status visible.** The system always says what is happening, within a
  reasonable time: selection, saving, syncing, who else is here, what mode is on.
- **H2 Real-world language.** The user's words and concepts, not internal ones
  (no ids, table names, error codes in the UI); natural order of information.
- **H3 Control and freedom.** Every step has a clearly marked exit; undo and redo
  for every change of user content; cancel for long operations.
- **H4 Consistency.** One word, one icon, one place per concept across the product;
  platform conventions (Jakob's law: users spend most time in other products).
- **H5 Error prevention.** Constraints, good defaults and confirmation of intent
  before the error exists; better than the best error message.
- **H6 Recognition over recall.** Options, recent items and context visible; the
  user never carries information from one screen to another in their head.
- **H7 Flexibility.** Accelerators for experts (shortcuts, multi-select, bulk
  actions) that novices never need to see.
- **H8 Minimalist.** Every element competes with the others: remove what does not
  serve the task on this screen. Aesthetic is not decoration.
- **H9 Recover from errors.** Plain language, the exact problem, a constructive way
  out (E2).
- **H10 Help in context.** Help where the question arises, focused on the task,
  with concrete steps; the product works without reading docs.
- **H11 Closure.** Sequences have a beginning, middle and end, and the end is
  acknowledged.
- **H12 Internal locus of control.** The user initiates; the interface never
  surprises with changes the user did not ask for (no layout jumps, no auto-moves).
- **H13 Universal usability.** Design for novices and experts, every input device,
  ages, abilities, languages and network conditions.

## L. Layout and hierarchy

- **L1** One primary action per view, visibly the strongest; secondary actions
  quieter; destructive actions apart and never the default.
- **L2** Hierarchy by size, weight, contrast and space, not by colour alone; a
  squint test shows the order in which things should be read.
- **L3** Gestalt: related items close together (proximity) or in one region
  (common region); things that behave alike look alike (similarity).
- **L4** Align to one grid and spacing scale; equal gaps mean equal relations.
- **L5** Most important content first: people scan the top and the left edge.
- **L6** Progressive disclosure: the common path visible, rare options one step
  away, with the way to them obvious.
- **L7** Emphasis is scarce (Von Restorff): if everything stands out, nothing does.
- **L8** The layout holds with real data: long names, 0, 1 and 10,000 items,
  translations up to +35% longer, narrow and wide viewports.

## C. Cognitive load

- **C1** Fewer, grouped choices decide faster (Hick); offer a sensible default.
- **C2** Working memory holds about four chunks: chunk numbers and steps, never ask
  to remember a code or a value from another screen.
- **C3** Complexity has to live somewhere (Tesler): the system absorbs it (infers,
  pre-fills, remembers) instead of passing it to the user.
- **C4** Familiar patterns beat novel ones; a new pattern must earn its learning cost.
- **C5** Names of things are stable: renaming a concept across screens reads as two
  different things.

## I. Input and targets

- **I1** Time to hit a target grows with distance and shrinks with size (Fitts):
  frequent actions big and near the point of attention; edges and corners are cheap.
- **I2** Targets at least 24×24 CSS px or spaced to that (WCAG 2.5.8 AA); for touch
  aim for 44 pt (Apple) or 48 dp (Material).
- **I3** Everything works with the keyboard, in a logical order, with no trap
  (2.1.1, 2.1.2); shortcuts are discoverable (tooltips, menus).
- **I4** Every drag has a single-pointer alternative (2.5.7); no path-based or
  multi-finger gesture without one (2.5.1).
- **I5** Hover only enhances: anything reachable by hover is reachable by click,
  focus and touch.
- **I6** The action fires on release, and moving away before release cancels (2.5.2).

## F. Feedback and time

- **F1** Under 0.1 s feels instant: direct manipulation, toggles, hover, selection.
- **F2** Under 1 s keeps the flow: no indicator needed, but no frozen UI either.
- **F3** Over 1 s shows progress; over 10 s shows a determinate indicator with an
  estimate and lets the user do something else. Unknown length: steps done and
  elapsed time, never a fake percentage.
- **F4** Do not flash a loader for fast operations: show it after a short delay
  (around 150 ms) and keep it long enough to read.
- **F5** Optimistic updates for likely successes, with a visible, non-destructive
  rollback when they fail.
- **F6** Every user action gets an acknowledgement at the place of the action, not
  only in a distant toast.
- **F7** No content shift: reserve the space of what will load.

## S. States

- **S1** Design every component in every state: empty (first use and "no
  results", each with a next step), loading, partial, ideal, error, offline,
  no permission, read-only, too much (overflow, truncation with full text on
  demand), disabled (with the reason available).
- **S2** Hover, focus, active, selected and disabled are distinct, and focus is
  never removed without a visible replacement (2.4.7).
- **S3** Read-only and permission states say why and, when possible, how to get
  access, instead of silently hiding the controls.

## E. Errors

- **E1** Prevent first (H5): constrain inputs, disable impossible actions with a
  reason, show consequences before committing.
- **E2** A message says what happened, why if it helps, and how to fix it, in plain
  words, without blame or humour; next to its cause; with redundant indicators
  (text and icon, not colour alone).
- **E3** Keep the user's input after an error; never clear a form or a draft.
- **E4** Validate a field after the user leaves it, not on the first keystroke;
  re-validate live once it was wrong.
- **E5** Prefer undo to confirmation; confirm only the irreversible, naming the
  object and the consequence ("Delete the board Onboarding?", button "Delete",
  not "OK").

## FM. Forms

- **FM1** Visible labels above or beside fields; placeholders are examples, never
  labels.
- **FM2** One column, in a logical order, grouped; ask only what is needed now.
- **FM3** Mark optional (or required) consistently; explain format before input.
- **FM4** Right input types and `autocomplete`; accept flexible formats (spaces in
  numbers, pasted values) and normalise them.
- **FM5** Never ask again for what the user already entered in the same process
  (3.3.7); logins need no memory or puzzle test, allow paste and password managers
  (3.3.8).
- **FM6** The submit button names the result ("Create project"), stays enabled and
  explains what is missing on press, or explains why it is disabled.

## N. Navigation and wayfinding

- **N1** Every screen answers: where am I, what can I do here, where can I go, how
  do I go back.
- **N2** Navigation and help sit in the same place on every screen (3.2.3, 3.2.6).
- **N3** URLs address real places; back and reload restore the state the user saw
  (scroll, selection, filters).
- **N4** Links and buttons say where they lead or what they do; no "click here".

## W. Content and copy

- **W1** Front-load the meaning: the first two words carry the message.
- **W2** Buttons are verbs with an object; titles are nouns the user would use.
- **W3** One term per concept everywhere (keep it in the project's glossary);
  sentence case.
- **W4** Numbers, dates, times, plurals and currencies in the user's locale.
- **W5** Empty and error states are written, not left as "No data".

## A. Accessibility (WCAG 2.2 AA baseline)

- **A1** Text contrast 4.5:1, large text 3:1; UI components, focus rings and
  meaningful graphics 3:1 against neighbours (1.4.3, 1.4.11).
- **A2** Colour is never the only carrier of meaning (1.4.1).
- **A3** Focus visible and not hidden by sticky bars, panels or popovers (2.4.7,
  2.4.11).
- **A4** Every control has an accessible name, role and state (4.1.2); visible
  label text is part of the name (2.5.3).
- **A5** Status messages (saved, errors, results count) are announced without
  moving focus (4.1.3); dialogs move focus in and return it on close.
- **A6** Content reflows at 320 CSS px and survives 200% text and custom text
  spacing (1.4.10, 1.4.4, 1.4.12).
- **A7** Motion respects `prefers-reduced-motion`; nothing flashes more than three
  times a second (2.3.1); moving content can be paused (2.2.2).
- **A8** Headings and landmarks describe the structure; images have text
  alternatives or are marked decorative (1.1.1, 1.3.1).
- **A9** No time limits on reading or acting, or they can be extended (2.2.1);
  toasts never carry the only copy of an action or of an error.

## M. Interruptions, modals, notifications

- **M1** A modal only when the task needs full focus or a decision blocks
  progress; otherwise a page, a panel or inline editing.
- **M2** Never stack modals; Esc and a visible close always work; unsaved changes
  ask before closing.
- **M3** Notifications are timely, relevant and grouped; the user controls them.
  Do not interrupt for what can wait.

## T. Trust and ethics

- **T1** No deceptive patterns: confirmshaming, pre-checked consents, hidden costs,
  forced continuity, hard-to-cancel flows, disguised ads, false urgency. In the EU
  they are banned on online platforms (DSA art. 25) and void consent (GDPR).
- **T2** Leaving is as easy as joining: cancel, delete account, unsubscribe and
  revoke sharing in as many steps as their opposite.
- **T3** Say what is shared with whom before it is shared (links, permissions,
  visibility), and show it afterwards.
- **T4** Destructive and costly actions show their scope and price before they run.

## Sources

- Nielsen, 10 usability heuristics: https://www.nngroup.com/articles/ten-usability-heuristics/
- Severity ratings: https://www.nngroup.com/articles/how-to-rate-the-severity-of-usability-problems/
- Shneiderman, eight golden rules: https://www.cs.umd.edu/~ben/goldenrules.html
- Response time limits: https://www.nngroup.com/articles/response-times-3-important-limits/
  and https://www.nngroup.com/articles/progress-indicators/
- Error messages and forms: https://www.nngroup.com/articles/error-message-guidelines/
  and https://www.nngroup.com/articles/errors-forms-design-guidelines/
- WCAG 2.2 (new criteria: https://www.w3.org/WAI/standards-guidelines/wcag/new-in-22/),
  checklist: https://webaim.org/standards/wcag/wcag22
- Laws of UX (Fitts, Hick, Jakob, Tesler, Von Restorff, Gestalt): https://lawsofux.com/
- Cognitive walkthrough (Wharton et al., 1994): https://www.nngroup.com/articles/cognitive-walkthroughs/
- Modal or page: https://www.smashingmagazine.com/2026/03/modal-separate-page-ux-decision-tree/
- Deceptive patterns: https://www.deceptive.design/types
