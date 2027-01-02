# Explain stale views and measure replay costs

## Purpose

A Claude pane can keep an old plan on screen after a failed read. Expired links can be ineligible before their rows disappear. The visible history limit also hides the cost of scanning earlier events.

## ADDED Requirements

### Requirement: FIX-O4-01 Return distinct outcomes for Claude frame reads

Each successful pane status response with recording on SHALL distinguish a fresh frame, a verified unchanged frame and an unavailable frame.

#### Scenario: FIX-O4-01 Matching token

- **WHEN** a successful read resolves to the frame the caller has already seen
- **THEN** the reply marks unchanged, carries no redundant image and identifies the same view

#### Scenario: FIX-O4-01 Read or render failure

- **WHEN** the switch is on but a session cannot be listed, read or rendered
- **THEN** the reply explicitly marks the frame unavailable without returning a success token or the prior plan

#### Scenario: FIX-O4-01 New result

- **WHEN** the active session or its cursor changes and rendering succeeds
- **THEN** a complete new frame and token are returned, including the legitimate empty-office view

### Requirement: FIX-O4-02 Redraw the Claude pane on failure and recovery

The Claude pane SHALL show an unavailable or visibly stale state on frame failure and restore fresh content without reopening the pane.

#### Scenario: FIX-O4-02 Repeated failures

- **WHEN** the pane shows A, receives an unchanged reply, then receives two failed reads while recording remains on
- **THEN** the cache hit preserves A, the first failure removes its live claim, the second stays visibly unavailable and controls remain usable

#### Scenario: FIX-O4-02 Recovery without reopening

- **WHEN** a successful read follows failure with either the same token or a new frame B
- **THEN** the pane restores a verified current display, clears the warning and never labels an unverified cached frame as live

#### Scenario: FIX-O4-02 Deletion while reading

- **WHEN** an old response returns after recording has been turned off
- **THEN** neither the image nor plan steps reappear

### Requirement: FIX-O5-01 State when call links expire and when rows disappear

The policy and office guide SHALL distinguish the five-minute eligibility limit from physical deletion during the next successful maintenance operation.

#### Scenario: FIX-O5-01 Eligibility ends

- **WHEN** five minutes have elapsed since the link was created and only a status inspection follows
- **THEN** the expired link cannot bind a call, inspection does not delete the row and the public wording permits this interval

#### Scenario: FIX-O5-01 Maintenance succeeds

- **WHEN** the next eligible recording operation or hourly cleanup succeeds
- **THEN** the expired row is absent, current links remain and the policy makes no promise of physical removal during failed maintenance

### Requirement: FIX-O6-01 Measure full replay during concurrent recording

The measurement SHALL compare 500, 5,000 and 50,000 synthetic rows under a repeatable concurrent reader and writer workload.

#### Scenario: FIX-O6-01 Scaling series

- **WHEN** each size is replayed with the same reader and writer schedule
- **THEN** the evidence reports median and tail timings including slow or failed operations, writer delay, memory use and event loss for each size

#### Scenario: FIX-O6-01 Bounded response

- **WHEN** a changing live session contains far more than 500 visible rows
- **THEN** the evidence records the number of rows processed separately from the returned suffix and includes the no-reader control

### Requirement: FIX-O6-02 Decide whether replay needs optimization

The replay assessment SHALL preserve a full-history correctness reference and record a measured reason to keep or revisit the current implementation.

#### Scenario: FIX-O6-02 Sampled positions

- **WHEN** the same history is projected at early, boundary, middle and final positions
- **THEN** agent identities and states, order, latest plan, token totals and the visible suffix agree with full replay or an explicit discrepancy blocks equivalence

#### Scenario: FIX-O6-02 Evidence reviewed

- **WHEN** the measurements show a bottleneck, no meaningful bottleneck or insufficient precision
- **THEN** the decision cites the observations and uncertainty without inventing a performance pass threshold or making optimization a prerequisite for the other corrections
