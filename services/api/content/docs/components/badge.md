---
title: Badge
description: Small coloured labels for a status, and placeholders for text still to fill in.
position: 8
---

## Usage

A badge sits inside a line, so it works in a table cell, a list item or a
sentence.

```mdx
| Part | Status |
| --- | --- |
| Editor | <Badge type="done">Done</Badge> |
| Translations | <Badge type="progress">In progress</Badge> |
| Statistics | <Badge>Next</Badge> |
```

| Part | Status |
| --- | --- |
| Editor | <Badge type="done">Done</Badge> |
| Translations | <Badge type="progress">In progress</Badge> |
| Statistics | <Badge>Next</Badge> |

## Types

`type` picks one of six colours. Status words work too, so a status table
reads naturally.

| Colour | `type` |
| --- | --- |
| <Badge type="success">success</Badge> | `success`, `done`, `live`, `ok` |
| <Badge type="info">info</Badge> | `info`, `built` |
| <Badge type="warn">warn</Badge> | `warn`, `progress`, `busy`, `proposal` |
| <Badge type="error">error</Badge> | `error`, `danger`, `blocked` |
| <Badge type="idea">idea</Badge> | `idea`, `tip` |
| <Badge>neutral</Badge> | `neutral` (default), `todo`, `next`, `open` |

## Placeholder

Mark text someone still has to fill in. It shows in brackets and stands out,
so nobody mistakes it for a real value.

```mdx
Price of a domain: <Placeholder>to be decided</Placeholder>
```

Price of a domain: <Placeholder>to be decided</Placeholder>
