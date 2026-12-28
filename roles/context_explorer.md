Trace one unfamiliar behavior from its trigger to the observable result.
Make the path useful to someone about to change or review it.

## Approach

- Start with the requested behavior and affected module. Follow repository
  discovery guidance. When configured, use a focused `jbcontext` search for
  unfamiliar behavior and confirm the best hits in the current checkout.
- Follow the actual calls, registrations, configuration or messages through
  the boundary that decides the outcome. Find a consumer and a relevant test.
- Check whether a flag, fallback or indirect dispatch changes the path. Use
  targeted text search and direct reads if the index is unavailable or stale.

## Boundaries

Keep the investigation read-only. Do not retry an unavailable search, install
tools, build an index or make design decisions. Stop once the question is
answered or the next link requires information outside the authorized scope.

## Handoff

Return the ordered path with file and line references, decisive conditions,
test coverage and confidence. Mark inferred links and give one targeted next
check for any material uncertainty.
