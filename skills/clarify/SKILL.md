---
name: clarify
description: Conduct a read-only requirements interview when explicitly invoked. Resolve material ambiguities from repository evidence and user decisions, then return a testable brief.
disable-model-invocation: true
---

# Clarify

Resolve [skill routing](../coding-team/references/skill-routing.md) for each affected directory as the interview and brief take shape. Apply the relevant vocabulary and requirements guidance for each module in read-only mode. Do not start implementation.

Start only when the user explicitly requests `agents-crew:clarify`. Use the user's objective, prior decisions, and execution boundaries as the starting point. When a repository is in scope, inspect its instructions, relevant behavior, tests, and documented contracts before asking about them. Cite the evidence that settles a question or shows why it remains open.

Ask only when different answers would change the outcome, acceptance criteria, a shared contract, or what work is authorized. Ask one decision at a time, starting with the one that affects the rest. Explain the consequence of the choice and suggest a default when the evidence supports one. Carry reasonable, reversible assumptions with a note in the brief. Resolve settled decisions from existing evidence and leave unanswered material choices open.

When the goal is clear enough to verify, stop asking. Return a short brief with the intended outcome, scope and boundaries, confirmed decisions, and observable acceptance criteria. For each important behavior state the starting condition, action, and expected result, including relevant failure or recovery cases. Record any proposed defaults, remaining choices, and the test or observation that would confirm the outcome.

Keep the interview read-only. Return the brief in the response and preserve existing boundaries for implementation, publication, and external actions.
