---
title: OAuth segments (removed)
description: How the Strava and Withings OAuth flow worked before it was removed, and what to do to bring OAuth back.
---

## Why this was removed

prompto inherited two OAuth-backed segments from upstream oh-my-posh: `strava` and `withings`.
Both depended on a hosted token broker at `https://prompto.dev/api/{auth,refresh}`.
This fork never ran that broker, so every token refresh went to a host we do not operate, with the user's
refresh token in the query string. The segments, the broker client (`src/runtime/http/oauth.go`), and every
other runtime call to `prompto.dev` were removed.

The last commit that still contains the code is `92b0ac6f`. Restore from there with:

```bash
git show 92b0ac6f:src/runtime/http/oauth.go
git show 92b0ac6f:src/segments/strava.go
git show 92b0ac6f:src/segments/withings.go
```

The broker itself (Azure Functions, Node.js) lives in upstream history at `c13b1fc4^:website/api/`:
`auth/index.js`, `refresh/index.js`, `shared/strava.js`, `shared/withings.js`.

## How the flow worked

Providers like Strava and Withings require a **client secret** to exchange or refresh tokens.
A secret cannot ship inside a CLI binary, so a small server-side broker held it.

1. **Authorize (one time, in a browser).** The user opened the provider's authorize URL with
   `redirect_uri=https://<broker>/api/auth` and `state=<segment>`, for example:
   `https://www.strava.com/oauth/authorize?client_id=<id>&response_type=code&redirect_uri=https://<broker>/api/auth&scope=read,activity:read&state=strava`.
2. **Code exchange (broker).** `/api/auth` received `code` and `state`, POSTed to the provider token endpoint
   with `client_id` and `client_secret` from its environment, then redirected to a docs page that displayed
   `access_token`, `refresh_token` and `expires_in`. The user pasted the tokens into the segment config
   (`options.access_token`, `options.refresh_token`).
3. **Refresh (CLI → broker).** `OAuthRequest.getAccessToken()` in `oauth.go` resolved a token in this order:
   1. `<segment>_access_token` from the device cache;
   2. `<segment>_refresh_token` from the device cache, exchanged through the broker;
   3. `options.refresh_token` from the config, exchanged through the broker.

   The refresh call was `GET https://<broker>/api/refresh?segment=<name>&token=<refresh_token>`. The broker
   answered `{access_token, refresh_token, expires_in}`. The CLI cached the access token for `expires_in`
   seconds and the new refresh token for two years (`cache.Device`).
4. **API call.** `OauthResult[T]()` added `Authorization: Bearer <access_token>` and called the provider API
   through the shared `http.Do` helper.

Provider token endpoints used by the broker:

| Provider | Token endpoint                               | Extra parameters                      |
| -------- | -------------------------------------------- | ------------------------------------- |
| Strava   | `https://www.strava.com/api/v3/oauth/token`  | none                                  |
| Withings | `https://wbsapi.withings.net/v2/oauth2`      | `action=requesttoken`, `redirect_uri` |

## If OAuth is needed again

- **Prefer flows that need no broker.** Use the device authorization grant or PKCE when the provider supports it.
  `src/cli/auth/copilot.go` already does a device flow straight against GitHub, with no third party in the path.
- **If a broker is unavoidable, run it on a domain this project controls**, and keep the URL in one constant.
- **Never put tokens in a query string.** Send the refresh token in a POST body over HTTPS. Query strings end up
  in server, proxy and CDN logs.
- **Keep tokens in the device cache only.** The daemon's `cache show` redacts token-like keys
  (`src/daemon/cache_show.go`). Keep new keys matching that pattern.
