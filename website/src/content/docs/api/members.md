---
title: Members
description: Add, read, update and delete members of a group.
sidebar:
  order: 3
---

A member is one person, vehicle or device. Every member belongs to one group. See [Key ideas](/trackd/start/concepts/#member).

If a member exists but is in a **different** group than the one in the URL, trackd answers `404`, as if it did not exist.

## Add a member

<span class="method post">POST</span> `/group/{groupID}/member`

**Body**

| Field | Type | Notes |
|---|---|---|
| `group_id` | string | **Required.** Must be the same as `{groupID}` in the URL, or you get `403`. |
| `metadata` | object | Optional. Any JSON, like a name or a phone number. |

```sh
curl -X POST http://localhost:8989/group/$GROUP/member \
  -H "AppKey: $KEY" -H 'Content-Type: application/json' \
  -d '{"group_id":"'$GROUP'","metadata":{"name":"Rahim","role":"driver"}}'
```

**Reply** `201 Created`

```json
{
  "id": "019952b6-d7e8-7e3b-b44a-34043bf02a90",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "metadata": { "name": "Rahim", "role": "driver" },
  "created_at": "2025-09-16T19:28:58.600933071+06:00"
}
```

## Get a member

<span class="method get">GET</span> `/group/{groupID}/member/{memberID}`

```sh
curl http://localhost:8989/group/$GROUP/member/$MEMBER -H "AppKey: $KEY"
```

**Reply** `200 OK`

```json
{
  "id": "019952b6-d7e8-7e3b-b44a-34043bf02a90",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "metadata": { "name": "Rahim", "role": "driver" },
  "created_at": "2025-09-16T19:28:58.600933071+06:00"
}
```

## Update a member

<span class="method patch">PATCH</span> `/group/{groupID}/member/{memberID}`

Replaces the member's metadata.

**Body**

| Field | Type | Notes |
|---|---|---|
| `group_id` | string | **Required.** Same as in the URL. |
| `id` | string | **Required.** The member ID, same as in the URL. |
| `metadata` | object | **Required**, not empty. Replaces the old metadata completely. |

```sh
curl -X PATCH http://localhost:8989/group/$GROUP/member/$MEMBER \
  -H "AppKey: $KEY" -H 'Content-Type: application/json' \
  -d '{"group_id":"'$GROUP'","id":"'$MEMBER'","metadata":{"name":"Rahim","role":"supervisor"}}'
```

**Reply** `200 OK`

```json
{ "msg": "member updated" }
```

**Errors:** `403` if an ID does not match the URL. `400` if `metadata` is empty. `404` if the member is not in that group.

## Delete a member

<span class="method delete">DELETE</span> `/group/{groupID}/member/{memberID}`

Deletes the member and **all their pings**.

```sh
curl -X DELETE http://localhost:8989/group/$GROUP/member/$MEMBER -H "AppKey: $KEY"
```

**Reply** `200 OK`

```json
{ "msg": "member removed" }
```
