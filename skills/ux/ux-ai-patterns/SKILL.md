---
name: ux-ai-patterns
description: UX patterns and rules for AI interactions - human-AI guidelines (Microsoft HAX, Google PAIR), patterns for entry, context, tuning, plans and autonomy, approvals, progress, results, citations, undo, errors, disclosure, trust, memory, feedback and cost, with anti-patterns and a review procedure. Use when designing or reviewing an AI feature, an AI assistant or chat, agent steps, generated content or any AI-facing copy, or when asked to validate an AI interaction.
---
# UX patterns for AI interactions

Rules and patterns to **design** an AI interaction and to **review** one. They
add to the `ux-rules` skill (general UX, severity scale), which applies in full.
The project's own design documents win where they are more specific.

## Review procedure

1. Name the task the AI serves and the cost of a wrong output: who notices, how
   late, how hard to reverse. That cost sets the autonomy (P1) and the friction.
2. Walk the lifecycle: first contact, a normal turn, a wrong turn, a long or
   background run, coming back later. Each phase has rules below.
3. Check every AI state: idle, thinking, streaming, tool running, waiting for the
   user, done, partial, refused, failed, switched off, out of credits, offline.
4. Report findings as in `ux-rules` (where, rule id, severity, problem, fix).
   Trust failures (T rules, hidden actions, false claims) start at severity 3.

## G. Guidelines (Microsoft HAX, CHI 2019)

Initially: **G1** make clear what the system can do; **G2** make clear how well
it does it (it makes mistakes). During interaction: **G3** time services on
context; **G4** show contextually relevant information; **G5** match social
norms; **G6** mitigate social biases. When wrong: **G7** efficient invocation;
**G8** efficient dismissal; **G9** efficient correction; **G10** scope services
when in doubt (ask, or do less); **G11** make clear why it did what it did. Over
time: **G12** remember recent interactions; **G13** learn from behaviour;
**G14** update and adapt cautiously; **G15** encourage granular feedback;
**G16** convey the consequences of user actions; **G17** provide global
controls; **G18** notify users about changes to the AI.

## E. Entry and wayfinding

- **E1** Open input is the fallback, not the only door: the AI lives where the
  work is (inline actions on a selection, a menu item, a button with a verb) and
  the chat is one surface among them (NN/g: chat is not always the answer).
- **E2** First contact says what it can do *here*, in 1-2 lines, plus 3-5
  suggestions as buttons tied to the current context (open document, selection).
  Never "ask me anything".
- **E3** Suggestions after an answer move the task forward, stay relevant and do
  not repeat what the user declined.
- **E4** Show the context the AI sees (open document, selected elements, attached
  files) as visible, removable chips; say it when the AI cannot see something.
- **E5** Templates, examples and sample responses lower the articulation barrier;
  a pre-filled prompt is editable before sending.
- **E6** CTA copy keeps the user as the actor: "Summarize with the assistant", not
  "The assistant summarizes" (Microsoft).

## U. Tuning and iteration

- **U1** Refine without restarting: edit the prompt, regenerate, "shorter",
  "more formal" as controls, not only as new prompts (NN/g prompt controls).
- **U2** Edit the output directly; follow-up prompts on a part of the output
  apply to that part (inline action), not to everything.
- **U3** Variations side by side when the space of good answers is wide (images,
  layouts, copy); branches when exploring, with a clear way back to the original.
- **U4** Long answers start with the answer; detail collapses (progressive
  disclosure). Users ask for less chat, more answer.

## P. Plans, autonomy and approvals

- **P1** Pick the autonomy from two axes, reversibility and cost of error:
  reversible + cheap: act, show what changed, undo; reversible + costly: plan
  first, gates on writes; irreversible + cheap: preview and confirm; irreversible
  + costly: editable plan, dry run, confirm every time, interrupt, audit trail.
- **P2** Ambiguous goal: ask at most 1-3 scoping questions, each with a default,
  one click to accept all (G10). A single contained edit needs none.
- **P3** For long or costly work, an action plan before it runs: steps the user
  can edit, reorder or drop; the approved plan becomes the progress list.
- **P4** Tier permissions: reads run freely; writes are allowed once per scope;
  destructive or irreversible actions ask every time, with their own layout,
  naming object and consequence, and no "always allow".
- **P5** Batch same-tier approvals into one list with per-item consequences;
  never 40 dialogs (approval fatigue trains blind "Allow").
- **P6** Show cost before it is spent when it varies a lot (credits, time), as a
  range; a cap the user sets ("stop above 50 credits") beats a guess.
- **P7** The AI never gets more permissions than the user who asked; what it can
  and cannot touch is visible (scope chips, including "can't: …").

## X. Execution and progress

- **X1** What the AI is doing now is always visible: a live list of
  steps with pending, running, done, failed; never one spinner for minutes.
- **X2** Each tool call or action is a row with a plain name, its targets
  (clickable, revealing the object) and its duration; failed steps stay visible.
- **X3** Reasoning, if shown, is collapsed, summarised in one line and never
  holds a decision the user must act on. Do not present it as a faithful
  explanation: generated reasoning is often a rationalisation (NN/g).
- **X4** Streaming text does not pull the scroll to the bottom while the user
  reads; keep the start of the new answer in view and offer "jump to the end".
- **X5** Stop is always one click away and keeps completed work; say whether it
  stops now or after the current step. Pause and redirect beats stop and restart.
- **X6** Long runs survive tab switches and closing the panel; a persistent
  indicator separates "working" from "waiting for you".
- **X7** No fake percentages: unknown length shows steps done and elapsed time.

## R. Results

- **R1** Lead with the footprint: what changed (items created, edited, deleted,
  files written), sorted by risk (deletions first), then prose.
- **R2** State what was verified, what was assumed and what could not be done;
  never "done" for work that was not checked.
- **R3** Citations next to the claim they support, with meaningful labels
  (title, site), linking to the relevant part; style them apart from the text.
  Users rarely click them, so citations do not replace caveats.
- **R4** Distinguish AI output from user content where it lands (label, badge,
  history entry), so later readers know its origin.
- **R5** Generated content stays editable and owned by the user; the AI's change
  is an ordinary change in the product's history.

## C. Correction and recovery

- **C1** Undo the AI's work as a unit (a turn, a step) and per action when
  possible; redo until something else changes. Say when an action cannot be undone,
  before it runs.
- **C2** When the AI fails, refuses or has low confidence, explain in plain words
  and give a path forward that does not need the AI (do it by hand, retry, change
  scope). Never a dead end.
- **C3** Errors name the cause the user can act on (no permission, switched off,
  out of credits, too large, offline) and keep the prompt and partial output.
- **C4** Easy dismissal (G8): ignoring a suggestion costs nothing and does not
  bring it back.
- **C5** Take over: the user can continue manually from where the AI stopped,
  with the plan and done steps intact.

## T. Trust, identity and tone

- **T1** Always clear when the user is talking to an AI and which content an AI
  produced. In the EU this is a legal duty since 2 August 2026 (AI Act art. 50:
  disclose AI interaction unless obvious; mark generated content); check the
  Commission's guidelines for what applies.
- **T2** One recognisable AI identity (name, icon, colour) used consistently;
  the sparkle icon means AI, not "new" or "magic" in general.
- **T3** Calibrate trust, do not maximise it: set expectations at first contact,
  show uncertainty where it matters, pair disclaimers with an action ("check it
  before you use it"), placed near the input or the output, not in a footer.
- **T4** No anthropomorphism that inflates trust: neutral, task-focused wording;
  avoid "I think", "I understand", "I feel" in system copy; no fake typing delays.
- **T5** Against sycophancy: the AI can disagree, flag a bad instruction and say
  "I don't know"; agreement is never the default answer to pushback.
- **T6** Bias and others: outputs may reach people other than the requester
  (shared documents); name who will see a generated result.

## M. Memory, data and settings

- **M1** Say what is remembered (conversation history, preferences) and for how
  long; let the user see, edit and delete it.
- **M2** Say before sending what leaves the product (web search, third-party
  models) and whether inputs are used for training.
- **M3** Global controls (G17): turn the AI or proactive suggestions off, without
  losing the user's own content.
- **M4** Tell users when the AI changed (model, capabilities, limits) (G18).

## F. Feedback and cost

- **F1** Feedback is cheap and granular (on an answer, a step), optional and
  never blocking; say what happens with it.
- **F2** Show spending in the unit the user pays (credits), per turn and per
  period, before the limit is hit; running out explains what still works.

## Anti-patterns (severity ≥ 3 when found)

- The infinite spinner: minutes behind "working on it" with no steps.
- Hidden autonomy: an action that changed something but appears nowhere.
- The confident wrong result: success stated without verification (R2).
- Approval fatigue: a dialog for every write (P4, P5).
- Chat log as the only record: finding what changed means scrolling prose (R1).
- AI as the only path: a task that can no longer be done by hand (C2).
- Autoscroll while reading (X4); fake progress bars (X7).
- Vague first message that overpromises (E2); disclaimers in fine print (T3).

## Sources

- Amershi et al., Guidelines for Human-AI Interaction, CHI 2019:
  https://dl.acm.org/doi/10.1145/3290605.3300233 and
  https://www.microsoft.com/en-us/haxtoolkit/ai-guidelines/
- Google PAIR, People + AI Guidebook patterns: https://pair.withgoogle.com/guidebook-v2/patterns
- Microsoft, UX design for agents: https://microsoft.design/articles/ux-design-for-agents/
  and https://learn.microsoft.com/en-us/agents/design-guidelines/human-centered-design
- Shape of AI pattern library: https://www.shapeof.ai/ (action plan, suggestions,
  citations, variations, branches, controls, stream of thought, memory,
  disclosure, inline action, verification, cost estimates, caveat)
- GitLab Pajamas, AI-human interaction: https://design.gitlab.com/usability/ai-human-interaction
- IBM Carbon for AI, AI label: https://www.carbondesignsystem.com/building-blocks/core/components/ai-label/guidelines
- NN/g: https://www.nngroup.com/articles/ai-chatbots-design-guidelines/,
  https://www.nngroup.com/articles/explainable-ai/,
  https://www.nngroup.com/articles/prompt-controls-genai/,
  https://www.nngroup.com/articles/less-chat-more-answer/,
  https://www.nngroup.com/articles/ai-chat-not-the-answer/,
  https://www.nngroup.com/articles/ai-hallucinations/,
  https://www.nngroup.com/articles/sycophancy-generative-ai-chatbots/,
  https://www.nngroup.com/articles/anthropomorphism/
- Agent UI patterns (plans, approvals, undo): https://www.setproduct.com/blog/ai-agent-ui-design-patterns
- Anthropic, Building effective agents: https://www.anthropic.com/engineering/building-effective-agents
- Human-in-the-loop with agentic AI (coordination zones): https://arxiv.org/abs/2606.09848
- Vasconcelos et al., explanations and overreliance (CSCW 2023):
  https://cicl.stanford.edu/papers/vasconcelos2023explanations.pdf
- EU AI Act art. 50 and guidelines: https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-50
  and https://digital-strategy.ec.europa.eu/en/policies/guidelines-ai-transparency-obligations
