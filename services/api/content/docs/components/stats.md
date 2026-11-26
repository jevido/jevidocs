---
title: Stats
description: Key numbers side by side, including a live countdown to a date.
position: 10
---

## Usage

```mdx
<Stats>
<Stat label="Goal" value="500 clubs" />
<Stat label="Due" value="1 January 2027" />
<Stat label="Left" countdown="2027-01-01" unit="both" />
</Stats>
```

<Stats>
<Stat label="Goal" value="500 clubs" />
<Stat label="Due" value="1 January 2027" />
<Stat label="Left" countdown="2027-01-01" unit="both" />
</Stats>

## As one banner

Give `Stats` a `type` to draw the numbers in one coloured box instead of
separate tiles.

```mdx
<Stats type="idea">
<Stat label="Goal" value="500 clubs live" />
<Stat label="Left" countdown="2027-01-01" />
</Stats>
```

<Stats type="idea">
<Stat label="Goal" value="500 clubs live" />
<Stat label="Left" countdown="2027-01-01" />
</Stats>

## Markdown in a value

Put the value between the tags to use Markdown or other inline components.

```mdx
<Stats>
<Stat label="Now">
<Placeholder>count</Placeholder> / 500
</Stat>
</Stats>
```

## Countdown

`<Countdown to="YYYY-MM-DD" />` shows the time left until a date anywhere in
a line: we go live in <Countdown to="2027-01-01" />. The server writes the
date itself; the docs site replaces it with the time left in the page's
language when the page opens, and "today" or "3 days ago" once the date has
come. `unit` is `days` (default), `weeks` or `both`.

## Attributes

| Component | Attribute | Values |
| --- | --- | --- |
| `Stats` | `type` | `success`, `info`, `warn`, `error`, `idea`; empty for separate tiles |
| `Stat` | `label` | small text above the value |
| `Stat` | `value` | the value, plain text |
| `Stat` | `countdown`, `unit` | a date as `YYYY-MM-DD`, and the unit as for `Countdown` |
| `Countdown` | `to`, `unit` | a date as `YYYY-MM-DD`; `days`, `weeks` or `both` |
