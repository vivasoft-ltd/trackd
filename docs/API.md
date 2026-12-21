# APIs

> **Authentication:** every endpoint needs the `AppKey` header. Only call this API from your own backend: the AppKey gives access to every group, so it must never be sent to phones or browsers. Browsers use a [track token](#get-track-token) for live tracking instead.

> You can test these APIs with the provided [.http](api.http) file in this folder with:
> - [CLI](https://httpyac.github.io/)
> - [NeoVim](https://neovim.getkulala.net/)
> - [VSCode](https://marketplace.visualstudio.com/items?itemName=humao.rest-client)
> - [IntelliJ](https://www.jetbrains.com/pages/intellij-idea-http-client/)


## Register Ping

> Registers a location ping of a member.

Method: **POST**

Endpoint: `/new/ping`

### Headers

```text
Content-Type: application/json
Appkey: {your-app-key}
```

### Body (Required)

```json
{
  "group_id": "{groupID}",
  "member_id": "{memberID}",
  "lat": 55.49,
  "lng": 113.09,
}
```

#### Example Response

```json
{
  "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "received_at": "2025-09-16T19:25:09.59308735+06:00",
  "lat": 55.49,
  "lng": 113.09
}
```

#### When the Server Is Busy

Pings wait in a queue before they are saved to the database. If the queue is full (for example, during a long database outage), the server answers `503 Service Unavailable` with a `Retry-After` header and does not keep the ping. Keep the ping on the device and send it again after that many seconds.

```json
{
  "msg": "service unavailable"
}
```

The queue size is set by `app.ping_queue_limit` in the server config. It defaults to 1,000,000 pings.


## Register Group

> Creates a group/tenant for the members who will send pings.

Method: **POST**

Endpoint: `/new/group`

### Headers

```text
Content Type: application/json
AppKey: {your-app-key}
```

### Body (Optional)

```json
{
  "metadata": {
    "name": "employees"
  }
}
```

#### Example Response

```json
{
  "id": "019952b5-6b68-7574-be13-e804cd87966f",
  "metadata": {
    "name": "employees"
  },
  "created_at": "2025-09-16T19:27:25.288357734+06:00"
}
```

## Register Member

> Adds a member to a group. Every member must belong to a group.

Method: **POST**

Endpoint: `/group/{group-id}/member`

### Headers

```text
Content Type: application/json
AppKey: {your-app-key}
```

### Body (Required)

Required fields:

- group_id: ID of the group

```json
{
  "group_id": "{groupID}",
  "metadata": {
    "name": "Member Name",
    "group": "employees"
  }
}
```

#### Example Response

```json
{
  "id": "019952b6-d7e8-7e3b-b44a-34043bf02a90",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "metadata": {
    "name": "Member Name",
    "group": "employees"
  }
  "created_at": "2025-09-16T19:28:58.600933071+06:00"
}
```


## Get Group Info

> Retrieves group information with its members, one page at a time.

Method: **POST**

Endpoint: `/group/{groupID}`

### Headers

```text
Content-Type: application/json
AppKey: {your-app-key}
```

### Body (Optional)

Optional fields:

- pagination.limit: Members per page, from 1 to 1000. Defaults to 10. Any other value returns `400`.
- pagination.cursor: The `next_cursor` from the previous page. Leave it out for the first page.

```json
{
  "pagination": {
    "limit": 10,
    "cursor": "{next_cursor from the previous page}"
  }
}
```

#### Example Response

```json
{
  "id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "metadata": {
    "name": "employees"
  },
  "pagination": {
    "limit": 10,
    "cursor": "00000000-0000-0000-0000-000000000000",
    "next_cursor": "019952b6-d7e8-7e3b-b44a-34043bf02a90"
  },
  "members": [
    {
      "id": "019952b6-d7e8-7e3b-b44a-34043bf02a90",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "metadata": {
        "name": "Member Name"
      },
      "created_at": "2025-09-16T19:28:58.600933071+06:00"
    }
  ],
  "created_at": "2025-09-16T19:27:25.288357734+06:00"
}
```


## Update Group

> Updates group metadata.

Method: **PATCH**

Endpoint: `/group/{groupID}`

### Headers

```text
Content-Type: application/json
AppKey: {your-app-key}
```

### Body (Required)

```json
{
  "metadata": {
    "name": "updated-employees",
    "department": "engineering"
  }
}
```

#### Example Response

```json
{
  "id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "metadata": {
    "name": "updated-employees",
    "department": "engineering"
  },
  "created_at": "2025-09-16T19:27:25.288357734+06:00"
}
```


## Delete Group

> Deletes a group and all its members (cascade delete).

Method: **DELETE**

Endpoint: `/group/{groupID}`

### Headers

```text
AppKey: {your-app-key}
```

#### Example Response

```json
{
  "msg": "group deleted"
}
```


## Get Member

> Retrieves member information.

Method: **GET**

Endpoint: `/group/{groupID}/member/{memberID}`

### Headers

```text
AppKey: {your-app-key}
```

#### Example Response

```json
{
  "id": "019952b6-d7e8-7e3b-b44a-34043bf02a90",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "metadata": {
    "name": "Member Name"
  },
  "created_at": "2025-09-16T19:28:58.600933071+06:00"
}
```


## Update Member

> Updates member metadata.

Method: **PATCH**

Endpoint: `/group/{groupID}/member/{memberID}`

### Headers

```text
Content-Type: application/json
AppKey: {your-app-key}
```

### Body (Required)

```json
{
  "metadata": {
    "name": "Updated Member Name",
    "role": "driver"
  }
}
```

#### Example Response

```json
{
  "msg": "member updated"
}
```


## Delete Member

> Removes a member from a group.

Method: **DELETE**

Endpoint: `/group/{groupID}/member/{memberID}`

### Headers

```text
AppKey: {your-app-key}
```

#### Example Response

```json
{
  "msg": "member removed"
}
```


## Ping History of Group

> Retrieves the history of all the members in a group within a given time range.

Method: **POST**

Endpoint: `/group/{groupID}/history`

### Headers

```text
Content-Type: application/json
Appkey: {your-app-key}
```

### Body (Required)

Required fields:

- id: ID of the group, same as in the URL
- pagination.start: Start time
- pagination.end: End time

Optional fields:

- pagination.limit: Pings per page, from 1 to 1000. Defaults to 10. Any other value returns `400`.
- pagination.cursor: The `next_cursor` from the previous page.
- pagination.cursor_member_id: The `next_cursor_member_id` from the previous page.

To get the next page, send back both `next_cursor` and `next_cursor_member_id` as `cursor` and `cursor_member_id`. Several members can share the same timestamp, so `cursor` alone can skip pings.

```json
{
  "id": "{groupID}",
  "pagination": {
    "end": "2025-09-17T11:25:00.000000000Z",
    "start": "2025-09-15T10:20:00.000000000Z",
    "limit": 10,
    "cursor": "{next_cursor from the previous page}",
    "cursor_member_id": "{next_cursor_member_id from the previous page}"
  }
}
```

#### Example Response

```json
{
  "id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "pings": [
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-16T17:14:22.209221+06:00",
      "lat": 55.49,
      "lng": 113.09
    },
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-16T19:25:09.593087+06:00",
      "lat": 55.49,
      "lng": 113.09
    },
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-17T13:48:47.428382+06:00",
      "lat": 55.49,
      "lng": 113.09
    },
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-17T14:10:33.539928+06:00",
      "lat": 55.49,
      "lng": 113.09
    }
  ],
  "pagination": {
    "limit": 10,
    "start": "2025-09-15T10:20:00Z",
    "end": "2025-09-17T11:25:00Z",
    "cursor": "0001-01-01T00:00:00Z",
    "next_cursor": "2025-09-17T14:10:33.539928+06:00",
    "next_cursor_member_id": "0199520c-a56f-74a7-a749-69e0a77070dd"
  }
}
```


## Ping History of Member

> Retrieves the history of a member within a given time range.

Method: **POST**

Endpoint: `/group/{groupID}/member/{memberID}/history`

### Headers

```text
Content-Type: application/json
Appkey: {your-app-key}
```

### Body (Required)

Required fields:

- group_id: ID of the group
- id: ID of the member
- pagination.start: Start time
- pagination.end: End time

Optional fields:

- pagination.limit: Pings per page, from 1 to 1000. Defaults to 10. Any other value returns `400`.
- pagination.cursor: The `next_cursor` from the previous page.

```json
{
  "group_id": "{groupID}",
  "id": "{memberID}",
  "pagination": {
    "end": "2025-09-17T11:25:00.000000000Z",
    "start": "2025-09-15T10:20:00.000000000Z"
  }
}
```

#### Example Response

```json
{
  "id": "0199520c-a56f-74a7-a749-69e0a77070dd",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "pings": [
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-16T17:14:22.209221+06:00",
      "lat": 55.49,
      "lng": 113.09
    },
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-16T19:25:09.593087+06:00",
      "lat": 55.49,
      "lng": 113.09
    },
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-17T13:48:47.428382+06:00",
      "lat": 55.49,
      "lng": 113.09
    },
    {
      "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
      "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
      "received_at": "2025-09-17T14:10:33.539928+06:00",
      "lat": 55.49,
      "lng": 113.09
    }
  ],
  "pagination": {
    "limit": 10,
    "start": "2025-09-15T10:20:00Z",
    "end": "2025-09-17T11:25:00Z",
    "cursor": "0001-01-01T00:00:00Z",
    "next_cursor": "2025-09-17T14:10:33.539928+06:00"
  }
}
```


## Get Track Token

> Creates a short-lived token that lets a browser open the Track Member WebSocket without the AppKey.

Call this from your own backend, never from the browser, so the AppKey stays secret. Give the returned token to the browser. The token is a JWT signed with HS256. It works for this one member only and expires after 60 seconds. It is only checked when the socket opens, so an open socket stays open after the token expires.

Method: **POST**

Endpoint: `/group/{groupID}/member/{memberID}/track/token`

### Headers

```text
AppKey: {your-app-key}
```

#### Example Response

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJnaWQiOiIwMTk5NTIwNi1kNTE2LTdhZTctOWM0Ny0xY2RiNzQ4YzAzOTAiLCJzdWIiOi...",
  "expires_at": "2026-12-14T05:34:51Z"
}
```

## Track Member (WebSocket)

> WebSocket connection to receive real-time location updates for a specific member.

Method: **WS** (*GET*)

Endpoint: `/group/{groupID}/member/{memberID}/track`

There are two ways to authenticate:

- **Servers and apps:** send the `AppKey` header.
- **Browsers:** browsers cannot set headers on a WebSocket, so add a token from [Get Track Token](#get-track-token) to the URL instead: `/group/{groupID}/member/{memberID}/track?token={token}`.

Browsers must connect from the same host as the WebSocket URL: the `Origin` header, when present, has to match the request host. Non-browser clients that do not send an `Origin` header are accepted.

### Headers

```text
Upgrade: websocket
Connection: Upgrade
AppKey: {your-app-key}
```

### Browser Example

```js
const { token } = await fetch("/your-backend/track-token?member=" + memberID).then(r => r.json());
const ws = new WebSocket(`wss://{host}/group/${groupID}/member/${memberID}/track?token=${token}`);
ws.onmessage = (e) => console.log(JSON.parse(e.data));
```

### Message Format

Each message received is a JSON ping object:

```json
{
  "member_id": "0199520c-a56f-74a7-a749-69e0a77070dd",
  "group_id": "01995206-d516-7ae7-9c47-1cdb748c0390",
  "received_at": "2025-09-16T19:25:09.59308735+06:00",
  "lat": 55.49,
  "lng": 113.09
}
```

> **Note:** Group-level tracking (`/group/{groupID}/track`) is not yet implemented.
