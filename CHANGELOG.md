# Changelog

## [1.4.0] - 2026-12-08

- Add `devices history`, which reads stored temperature and humidity samples
  through the app API and puts the newest one next to the cached
  `lastDeviceData` entry for the same device. The official API returns sensor
  readings with no timestamp and has no history route, so `skew_seconds` —
  newest sample time minus `lastTime` — is the only way to tell whether Govee
  stores a reading under its own sample stamp or the time it arrived.
  `POST /th/rest/devices/v1/data/load` passes live; a device with no stored
  history answers an empty list, not an error.

## [1.3.0] - 2026-11-30

- Send one consistent client identity. App calls reported `clientType: 0` and
  `sysVersion: 31` while login reported iOS values and the User-Agent claimed
  iOS. All three now report the iOS app values verified in Govee Home 7.7.20.
- Drop the `timestamp` header. It was captured once when the client was built
  and never updated, and the iOS app does not send it.
- Send `Accept-Language` with a short language code (`en`), matching the app,
  and drop the duplicate `language` header.
- Report the host time zone instead of a hardcoded `UTC`.
- Name the likely cause when a refresh fails with Govee's generic 500
  "service is busy". Govee rotates refresh tokens on every use and answers a
  consumed one with that text, which read as a server fault and sent users to
  retry instead of re-login. A 500 with any other message keeps its own meaning,
  because the same generic text also appears on real server faults.
- Reject a refresh response that carries no replacement refresh token.
- Update `github.com/gorilla/websocket` to the release containing the fix for
  GO-2026-6278 (weak PRNG for the WebSocket mask key), and update
  `github.com/eclipse/paho.mqtt.golang` to v1.5.2. The MQTT dependency still
  requires websocket v1.5.3, so the websocket bump is pinned directly.

## [1.2.3] - 2026-11-17

- Report the Govee Home authentication error code when the app service rejects a session.

## [1.2.2] - 2026-10-10

- Use real device reads for end-to-end checks and retain static CI.
- Remove synthetic test suites and use Go 1.27.2.

## 1.2.1

- Return JSON `null` for successful raw requests with no response body.

- Scope credentials and custom headers to the configured origin and guard redirects.
- Redact credential diagnostics and bound HTTP responses.
- Publish private config and session replacements without destination symlink traversal.
- Preserve exact raw JSON and correct config receipts, paths, and usage exit codes.
- Propagate provider timeouts and traces, and honor MQTT and LAN cancellation.
- Preserve official read POSTs, login verification, and dry-run mutation guards.
- Resolve module and VCS versions without config access.
- Update the MQTT dependency to fix reachable MQTT and proxy vulnerabilities.
- Use Go 1.27.1 and gate releases on native tests, race checks, and security scans.

## 1.2.0

- Add password login and email verification through the account REST API.
- Add hidden terminal prompts, stdin input, and script environment variables.
- Verify a new app session before saving it; preserve the existing session on failure.
- Add `auth status` and report authenticated access in human-readable doctor output.
- Reject empty refreshed tokens and keep credentials out of auth output.
- Restore mode 0600 before updating an existing configuration file.
- Document re-login as the verified renewal path and the remaining refresh rejection.

## 1.1.1

- Omit null object fields from automation writes to match the app's Gson serializer.
- Normalize nullable read metadata during saved-state verification.
- Fix warm-white automation saves that previously fail with Govee status 500.
- Verify a live H706C saved-setting update at 60% and 2700 K.

## 1.1.0

- Add Govee Home automation lists and saved device-setting views without private messaging or location data.
- Add experimental automation light-setting edits and device removal with saved-state verification.
- Preserve automation list order, other device actions, and trigger settings during edits.
- Add `raw --backend app` with app identity headers and response-status checks.
- Return errors for Govee failures inside HTTP 200 responses.
- Extend dry-run protection to automation edits and raw app requests.
- Document the live status-500 limit for automation writes.

## 1.0.1

- Block cloud, app, MQTT, LAN, session, and config mutations during dry-run.
- Replace the incorrect LAN cipher and ports with the live plaintext protocol.
- Add LAN status and direct-address discovery.
- Correct the app host, app version header, and same-mode group membership.
- Correct MQTT device topics, message envelopes, TLS endpoints, and asynchronous errors.
- Add dynamic and DIY scene lists with the correct response envelope.
- Replace unsupported password login with explicit session-import guidance.
- Correct setup examples and document live verification limits.

## 1.0.0

- Release the initial CLI with live official API device lists, state, and brightness control.
