---
title: Progress
description: A bar toward a target, with the count, the percentage and optional tick marks.
position: 9
---

## Usage

```mdx
<Progress value="120" max="500" label="Clubs live" unit="clubs" ticks="5" />
```

<Progress value="120" max="500" label="Clubs live" unit="clubs" ticks="5" />

## Not counted yet

Leave `value` empty when there is no number yet. The bar stays empty and the
count shows a dash, so an unknown value never reads as zero.

```mdx
<Progress max="500" label="With their own domain" />
```

<Progress max="500" label="With their own domain" />

## With a caption

Text between the tags appears under the bar.

```mdx
<Progress value="38" max="50" label="Pages translated" type="success">
Counted from the site's own translation progress.
</Progress>
```

<Progress value="38" max="50" label="Pages translated" type="success">
Counted from the site's own translation progress.
</Progress>

## Attributes

| Attribute | Values | Default |
| --- | --- | --- |
| `value` | a number, or empty for "not counted yet" | empty |
| `max` | a number above 0 | `100` |
| `label` | text above the bar | none |
| `unit` | text after the numbers, such as `clubs` | none |
| `ticks` | how many steps to mark under the bar, 1 to 20 | none |
| `type` | `success`, `info`, `warn`, `error`, `idea` (as for a [Badge](/docs/components/badge)) | the project's accent |
