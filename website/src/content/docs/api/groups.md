---
title: Groups
description: Create, read, update and delete groups.
sidebar:
  order: 2
---

A group holds members. Use one per customer, fleet or team. See [Key ideas](/trackd/start/concepts/#group).

## Create a group

<span class="method post">POST</span> `/new/group`

**Body** (optional)

| Field | Type | Notes |
|---|---|---|
| `metadata` | object | Any JSON you want to keep with the group. |

```sh
curl -X POST http://localhost:8989/new/group \
  -H "AppKey: $KEY" -H 'Content-Type: application/json' \
  -d '{"metadata":{"name":"employees"}}'
```

**Reply** `201 Created`

```json
{
  "id": "019952b5-6b68-7574-be13-e804cd87966f",
  "metadata": { "name": "employees" },
  "created_at": "2025-09-16T19:27:25.288357734+06:00"
}
```

Save the `id`. You need it for every other call.

## Get a group and its members

<span class="method post">POST</span> `/group/{groupID}`

Returns the group and one page of its members, sorted by member ID (oldest first).

**Body** (optional)

| Field | Type | Notes |
|---|---|---|
| `pagination.limit` | number | Members per page, 1 to 1000. Default 10. |
| `pagination.cursor` | string | `next_cursor` from the last page. Leave it out for the first page. |

```sh
curl -X POST http://localhost:8989/group/$GROUP \
  -H "AppKey: $KEY" -H 'Content-Type: application/json' \
  -d '{"pagination":{"limit":10}}'
```

**Reply** `200 OK`

```json
{
  "id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "metadata": { "name": "employees" },
  "created_at": "2025-09-16T19:27:25.288357734+06:00",
  "members": [
    {
      "id": "019952b6-d7e8-7e3b-b44a-34043bf02a90",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "metadata": { "name": "Member Name" },
      "created_at": "2025-09-16T19:28:58.600933071+06:00"
    }
  ],
  "pagination": {
    "limit": 10,
    "cursor": "00000000-0000-0000-0000-000000000000",
    "next_cursor": "019952b6-d7e8-7e3b-b44a-34043bf02a90"
  }
}
```

**Next page:** send `next_cursor` back as `cursor`. When a page has fewer members than `limit`, you have them all.

**Errors:** `404` if the group does not exist. `400` if `limit` is out of range.

## Update a group

<span class="method patch">PATCH</span> `/group/{groupID}`

Replaces the group's metadata.

**Body**

| Field | Type | Notes |
|---|---|---|
| `metadata` | object | **Required**, not empty. Replaces the old metadata completely. |

```sh
curl -X PATCH http://localhost:8989/group/$GROUP \
  -H "AppKey: $KEY" -H 'Content-Type: application/json' \
  -d '{"metadata":{"name":"updated-employees","department":"engineering"}}'
```

**Reply** `200 OK`

```json
{
  "id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "metadata": { "name": "updated-employees", "department": "engineering" }
}
```

**Errors:** `400` if `metadata` is missing or empty. `404` if the group does not exist.

## Delete a group

<span class="method delete">DELETE</span> `/group/{groupID}`

Deletes the group, **all its members, and all their pings**. This cannot be undone.

```sh
curl -X DELETE http://localhost:8989/group/$GROUP -H "AppKey: $KEY"
```

**Reply** `200 OK`

```json
{ "msg": "group deleted" }
```

**Errors:** `404` if the group does not exist.
