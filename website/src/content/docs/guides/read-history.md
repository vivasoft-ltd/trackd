---
title: Read history
description: Get past pings for one member or a whole group, page by page.
sidebar:
  order: 2
---

History lets you answer "where was this member between 9 AM and 5 PM?". You can ask for **one member** or **every member in a group**.

## One member

```sh
curl -X POST http://localhost:8989/group/$GROUP/member/$MEMBER/history \
  -H "AppKey: $KEY" -H 'Content-Type: application/json' \
  -d '{
    "group_id": "'$GROUP'",
    "id": "'$MEMBER'",
    "pagination": {
      "start": "2025-09-16T09:00:00Z",
      "end":   "2025-09-16T17:00:00Z",
      "limit": 100
    }
  }'
```

- `start` and `end` are required. Use [RFC 3339](https://www.rfc-editor.org/rfc/rfc3339) time, like `2025-09-16T09:00:00Z`.
- `limit` is how many pings per page, from 1 to 1000. The default is 10.
- Pings come back **oldest first**.

## Get every page

The reply has a `next_cursor`. Send it back as `cursor` to get the next page. Stop when a page has fewer pings than your `limit`.

```js
async function memberHistory(groupId, memberId, start, end) {
  const all = [];
  let cursor;
  while (true) {
    const page = await trackd(`/group/${groupId}/member/${memberId}/history`, {
      group_id: groupId,
      id: memberId,
      pagination: { start, end, limit: 1000, cursor },
    });
    all.push(...page.pings);
    if (page.pings.length < 1000) return all;
    cursor = page.pagination.next_cursor;
  }
}

// a small helper used above
async function trackd(path, body) {
  const res = await fetch(TRACKD_URL + path, {
    method: 'POST',
    headers: { AppKey: process.env.TRACKD_APP_KEY, 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  if (!res.ok) throw new Error(`${path}: ${res.status}`);
  return res.json();
}
```

## A whole group

Use `/group/{groupID}/history`. It returns pings from every member, sorted by time.

```sh
curl -X POST http://localhost:8989/group/$GROUP/history \
  -H "AppKey: $KEY" -H 'Content-Type: application/json' \
  -d '{
    "id": "'$GROUP'",
    "pagination": { "start": "2025-09-16T09:00:00Z", "end": "2025-09-16T17:00:00Z", "limit": 500 }
  }'
```

:::caution[Send two cursors for groups]
Two members can send a ping at the same moment. So for group history, send back **both** values from the last page:

- `next_cursor` as `cursor`
- `next_cursor_member_id` as `cursor_member_id`

If you only send `cursor`, you may skip pings.
:::

## Things to know

- **New pings take about a second** to show up in history. Live tracking shows them at once.
- **History is kept for 30 days.** Older pings are deleted automatically. If you need them longer, copy them to your own storage.
- **Wide ranges are fine.** Results are paged, so even a 30-day range returns quickly.
