---
title: Security
description: How to keep your trackd server and your users' location data safe.
sidebar:
  order: 5
---

Location data is personal data. Please read this page before you go live.

## The main rule

**Only your backend talks to trackd.** Phones, devices and browsers talk to your backend.

```text
 phone / browser ──▶ your backend ──AppKey──▶ trackd
```

Why: there is **one AppKey for the whole server**, and it can read and change **every group**. If it leaks, all data is exposed.

## Do

- Create the key with `openssl rand -hex 32` and keep it in a secret manager.
- Decide in **your backend** which user may see which group. Groups keep data apart, but trackd does not know your users.
- Use [track tokens](/trackd/guides/live-tracking/) for live maps in the browser.
- Put HTTPS in front of trackd.
- Keep TimescaleDB and KeyDB on a private network. Do not publish their ports.
- Change the AppKey from time to time, and when someone who knew it leaves.

## Don't

- Put the AppKey in a mobile app, a web page, or a git repo.
- Use the development database password (`trackd_dev`) outside your laptop.
- Expose the database or KeyDB to the internet.

## Known limits

| Area | Limit today | What to do |
|---|---|---|
| Database | Connects without TLS | Keep it on a private network. |
| KeyDB | No password or TLS | Keep it on a private network. |
| HTTPS | Not built in | Use a load balancer or reverse proxy. |
| Rate limit | Per IP, per server copy | Add a limit at your gateway if you run many copies. |
| Data retention | Fixed at 30 days | Make sure this fits your privacy rules. |

## Report a problem

Please **do not** open a public issue for security problems. Use [GitHub private vulnerability reporting](https://github.com/vivasoft-ltd/trackd/security/advisories/new), or email contact@vivasoftltd.com with `[trackd security]` in the subject.
