# Homelab fork

Experimental only. On 2026-12-16 Brent authorized testing his real Proton
account with **all-calendar reads allowed**, including background pollers and
decrypted caches inside the private test config directory on his Mac. Writes
are restricted to the unique calendar named **`protoxide test`**. Other
calendars' event contents must never be printed or logged. No invitations,
email, IMAP, SMTP, CardDAV or Mail probes are authorized.

**Authenticated CalDAV CRUD, basic recurrence and all-day tests passed.**
Cold-cache reads confirmed the writes and deletions against Proton, not just
the submitted local cache. Time-zone interpretation still needs Brent's UI
spot-check. The latest results below supersede the earlier isolation blocker
for this explicitly approved test, not for one-calendar-only deployments.
[homelab-iac #436](https://github.com/brentlopez/homelab-iac/issues/436) remains open.

## Image and upstream sync

`homelab` starts at upstream `main`, commit
`f332c8bf873d2cfa4314d4f155d1acc2b3af0e42`. The fork's default branch is
`homelab`, like `brentlopez/gamarr`, because GitHub schedules workflows only on
the default branch. The fork's `main` and the upstream repository are untouched.

[Homelab image](.github/workflows/homelab-image.yml) runs daily at 11:43 UTC,
on pushes to `homelab`, and by manual dispatch. It merges upstream `main` into
`homelab`, never force-pushes, then checks out the resulting exact commit for
build, vet, and tests. Conflicts, concurrent pushes, test failures, and token
restrictions fail the run rather than publish an unmerged image. Upstream
workflow-file changes can require a maintainer merge if GitHub rejects the
bot's write. Configure GitHub Actions failure notifications for this fork.

The image is `ghcr.io/brentlopez/protoxide:homelab`, also tagged with the full
40-character **built commit SHA**, not the pre-merge trigger SHA. Both
linux/amd64 and linux/arm64 are built. Actions use commit pins; both container
bases use registry digest pins. Update those pins deliberately for security
fixes. The sync job alone has contents write; the build job has contents read
and packages write. No Proton secrets belong in GitHub Actions.

The only application-code change is a named-field header literal in
`exports/messages.go:30`, required for `go vet ./...` to pass. It preserves
the existing field values. No authentication or calendar behavior is patched.

## Calendar-only operation

Use `protoxide caldav`, not `serve`. Only the CalDAV listener starts
([main.go:695-705](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/main.go#L695-L705)).
The equivalent all-server command is
`protoxide -disable-imap -disable-smtp -disable-carddav serve`.
Flags precede the subcommand; `-caldav-host` defaults to `127.0.0.1` and
`-caldav-port` to `8081`
([main.go:317-357](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/main.go#L317-L357),
[721-740](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/main.go#L721-L740)).

After separately onboarding an account and accepting all-calendar background
reads, or implementing isolation for a narrower scope, a container can use:

```sh
docker run --rm --name protoxide-test --read-only --cap-drop=ALL \
  --security-opt=no-new-privileges \
  -p 127.0.0.1:8081:8081 \
  --mount type=bind,src=/absolute/test-config-home,dst=/data \
  ghcr.io/brentlopez/protoxide:homelab
```

The config directory must already exist and be writable by UID/GID 65532.
Populate `/data/protoxide/auth.json` through the separate login procedure,
not an image layer. The image defaults to `-config-home /data -caldav-host
0.0.0.0 -caldav-port 8081 caldav`. The wildcard bind is **inside the container**;
keep the host publication loopback-only, and do not attach untrusted peers to
its Docker network. No production service is deployed by this workflow.

CalDAV uses HTTP Basic auth: the authenticated Proton username and the generated
**bridge password**, not the Proton password. Use
`http://127.0.0.1:8081/caldav/calendars/<calendar-id>` in the client. The daemon
gets the bridge password from each request, not `HYDROXIDE_BRIDGE_PASS`.
**CalDAV is plaintext HTTP even with `-tls-cert` configured**: its server calls
`ListenAndServe`, not `ListenAndServeTLS`
([main.go:124-130](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/main.go#L124-L130),
[193-235](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/main.go#L193-L235)).

Calendar-only listeners do not mean Calendar-only credentials. Authentication
does not request a narrowed scope and unlocks the user/address keys
([protonmail/auth.go:112-150](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/protonmail/auth.go#L112-L150),
[331-368](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/protonmail/auth.go#L331-L368)).
CalDAV also starts a shared core-event receiver on first authenticated use,
including message/contact event counts, in addition to its calendar poller
([main.go:221-224](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/main.go#L221-L224),
[caldav.go:42-55](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/caldav/caldav.go#L42-L55)).
Actual Mail authorization remains untested. Do not call this a scoped token.

Calendar discovery is not passive in this version. Even a Depth-1 PROPFIND
requesting only display names reaches `ListCalendars`, which computes a CTag
for every calendar. `cacheCTag` calls `cacheFor`, which restores any existing
decrypted cache and starts a calendar poller. There is no calendar allowlist.
Do not authenticate this binary against a real account under a one-calendar
restriction until discovery is side-effect-free and background access is scoped.

## Session, CAPTCHA, and TOTP

`-config-home /data` stores state under `/data/protoxide/`; otherwise the base
comes from `os.UserConfigDir`, including `~/Library/Application Support` on macOS
([config.go:10-38](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/config/config.go#L10-L38)).
`auth.json`, mode 0600, maps usernames to base64-encoded nonce/ciphertext blobs.
NaCl secretbox uses a random 32-byte key, presented as the bridge password.
The encrypted payload contains tokens **and Proton login/mailbox passwords**;
the bridge password must be stored separately in Proton Pass and the CalDAV
client, never in the image or logs
([auth.go:24-123](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/auth/auth.go#L24-L123),
[174-194](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/auth/auth.go#L174-L194),
[main.go:478-488](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/main.go#L478-L488)).
The `calcache-*.json` files contain **decrypted calendar data**, mode 0600, not
secretbox ciphertext
([cache.go:174-229](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/caldav/cache.go#L174-L229)).

Interactive `protoxide auth <test-address>` handles Proton error 9001 by opening
a browser on a temporary `127.0.0.1` port. The page embeds Proton's CAPTCHA,
captures its verification token, and retries login. It times out after five
minutes and rejects challenges without the CAPTCHA method
([humanverify.go:18-90](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/humanverify.go#L18-L90),
[114-121](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/humanverify.go#L114-L121),
[main.go:416-444](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/main.go#L416-L444)).
Use a local native binary and browser for onboarding; the distroless image has
neither a browser nor a browser launcher. On macOS, use a dedicated
`-config-home` for the authorized test session and securely transfer only that
state to the runtime volume. For this test Brent had already used
`import-session` with a browser session, without a refresh token. Native
password login, CAPTCHA and TOTP were not exercised in this test session.

TOTP login prompts for a current code, posts it to `/auth/2fa`, and does not
generate codes from a seed. Other second-factor modes are unsupported. The
TOTP secret stays in Proton Pass; never pass it as the prompted code
([main.go:429-444](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/main.go#L429-L444),
[protonmail/auth.go:152-173](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/protonmail/auth.go#L152-L173)).

Refresh logic exists: a 401 triggers reauthentication and token persistence.
An expired refresh token can fall back to password login, but that path refuses
2FA and does not handle CAPTCHA. Unattended lifetime is therefore unproven,
not an assurance of permanent access
([protonmail.go:178-196](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/protonmail/protonmail.go#L178-L196),
[auth.go:125-159](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/auth/auth.go#L125-L159),
[232-237](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/auth/auth.go#L232-L237)).
There is a `DELETE /auth` library method, but no CLI logout command. Deleting
`auth.json` alone does not revoke a remote session or clear in-memory access
([protonmail/auth.go:370-384](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/protonmail/auth.go#L370-L384),
[main.go:296-314](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/cmd/protoxide/main.go#L296-L314)).

## Authenticated test results, 2026-12-16

### Authorization and method

Brent explicitly allowed all-calendar reads after the earlier blocked attempt.
The same native darwin/arm64 binary at
`1f1201a605119743bfc92d4d047036ab1a1499b1` was used without application patches.
It ran only `caldav`, bound to `127.0.0.1:8081`, with the existing imported
session and no refresh token. The username and bridge password reached the
probe through `tools/pass.sh run` references to `Homelab/homelab-iac protoxide`.
No login password or TOTP was requested. The homelab-iac checkout was not changed.

PROPFIND selected exactly one calendar by display name, `protoxide test`.
There were 15 other calendars; their names, IDs and event contents are not
included in the results. Only the selected collection received explicit
event requests. The binary could read other calendars through its pollers,
as approved. Raw server stdout/stderr was consumed in memory and discarded,
never printed or saved. The child environment excluded Apprise configuration
and the probe credentials. No invitations, email or Mail/Contacts probes ran.

The probe generated three unique UIDs and allowed PUT/DELETE only at those
exact paths under the selected calendar. Payloads had no attendees, organizer,
METHOD or alarms. Each successful PUT was followed by an immediate GET and
field comparison. Each DELETE was followed by a collection REPORT.

For upstream confirmation after every mutation, the probe stopped and reaped
the bridge, moved only the selected calendar's cache to a backup name within
the same private config directory, restarted, and read the collection again.
This removed both the in-memory recent-write overlay and the active target
disk cache. It did not delete or inspect other calendars' caches. Seven such
backups remain inside the config directory pending cleanup.

### Results and timings

Times are client wall-clock seconds, including response-body reads. Cold
REPORT timings include authentication and loading, but exclude process restart.

| Operation | Mutation or initial read | Immediate readback | Cold REPORT |
| --- | --- | --- | --- |
| PROPFIND discovery | 207, 7.142 s | Unique target; 15 others | Not applicable |
| Seeded event REPORT | 207, 1.573 s | 2 resources; 1 RRULE; 2 TZIDs | Seeds compared again at end |
| Single event create | 201, 2.395 s | GET 200, 0.067 s | 207, 7.144 s; fields matched |
| Single event update | 201, 1.888 s | GET 200, 0.072 s | 207, 7.419 s; changed fields matched |
| Single event delete | 204, 0.561 s | REPORT 207, 0.074 s | 207, 3.929 s; absent |
| Recurring event create | 201, 2.509 s | GET 200, 0.070 s | 207, 7.261 s; RRULE matched |
| Recurring event delete | 204, 0.518 s | REPORT 207, 0.062 s | 207, 3.844 s; absent |
| All-day event create | 201, 2.101 s | GET 200, 0.067 s | 207, 3.975 s; DATE fields matched |
| All-day event delete | 204, 0.747 s | REPORT 207, 0.068 s | 207, 2.505 s; absent |
| Final seed comparison | REPORT 207, 0.052 s | Original two resources unchanged | After final cold load |

The single event update changed title, description, start and end. Its initial
time was 2026-12-20 18:00–18:30 UTC; the update was 20:00–20:45 UTC. Cold reads
preserved the supplied UID and all changed fields. The recurring event retained
`RRULE:FREQ=DAILY;COUNT=3`. The all-day event retained
`DTSTART;VALUE=DATE:20261220` and exclusive `DTEND;VALUE=DATE:20261221`.
All three generated events were deleted, with absence confirmed by cold reads.
The final collection exactly matched the original two href/ICS resources after
newline normalization. No seeded event was written.

The seeded recurring event exposed `RRULE:FREQ=DAILY`, with start/end on
2027-01-13 at 06:00/06:30 and `TZID=America/Los_Angeles`. The other seed exposed
2027-01-14 at 07:00/07:30, also with `TZID=America/Los_Angeles`. These fields
were readable and unchanged at the end. Both returned the same TZID, so this
does **not** establish preservation of the intended other-time-zone input.
Brent must compare the original intended zone and wall times in Proton.
No DST transition, recurrence exception or expanded occurrence test was run.

No request failed and no authentication failure was detected during the run.
One protocol discrepancy remains: updating an existing resource returned
`201 Created`, not `204 No Content`. The bundled WebDAV server unconditionally
returns 201 in its PUT handler. Data updated in place without a duplicate.
The delete implementation also does not inspect per-entry sync results;
this run's cold absence checks establish deletion for these three events,
not correctness of every possible delete-error path.

### Remaining proof and cleanup

Mail reach and unattended session lifetime remain **untested**. Successful
requests and restarts during this short run do not prove token refresh or
long-term access. Native password login, CAPTCHA, TOTP and remote revocation
remain untested. No Proton web UI was operated by the agent.

1. In Proton, spot-check that `protoxide test` still contains the original
   recurring and time-zone events, with their intended wall times and zone.
   No event titled `protoxide test probe` or `protoxide test probe updated`
   should remain, including the three-day series and all-day test on Dec 20.
2. The bridge is stopped and reaped; `lsof` found no listener on port 8081.
   Zero disposable resources remain. The config was deliberately retained
   because Brent explicitly requested it. Treat the entire directory,
   including the seven target-cache backups, as private decrypted data.
3. After the spot-check, delete the whole config directory shown below and
   revoke the imported session in Proton Settings > Security > Sessions,
   or sign out its originating private browser session. Closing the window
   alone is not sign-out. Local deletion does not revoke remote access.

```text
/var/folders/nj/x2dsb_yx3d78kdy306yw5tsh0000gn/T/opencode/protoxide-test/config
```

The local executable probe and sanitized timing ledger are `probe.py` and
`probe-results.txt` beside that directory. They contain no credentials;
the ledger contains only the selected test calendar's temporal fields and
operation results. Account responses were not saved outside the config.
Issue #436 remains open for the UI spot-check and the explicitly untested areas.

## Earlier blocked test, 2026-12-16

This historical attempt used the narrower one-calendar-read authorization.
Its blocker was superseded for the live test above by Brent's all-calendar-read
decision. The underlying discovery behavior has not been patched.

### Supplied setup and scope

Native darwin/arm64 binary built with Go 1.27.4 at
`1f1201a605119743bfc92d4d047036ab1a1499b1`, verified with `go version -m`.
Build metadata reports `vcs.modified=false`. This was not a container test.
Brent supplied an imported session and seeded `protoxide test` with events,
including recurrence and another time zone. Credentials were available through
`tools/pass.sh`, vault `Homelab`, item `homelab-iac protoxide`, fields `username`
and `bridge_password`. Neither field was retrieved because preflight found the
scope blocker before authentication. No real login password or TOTP was requested.

### Blocker reproduced offline

The call chain at the tested commit is:

```text
Depth-1 PROPFIND /caldav/calendars/ requesting displayname
  third_party/go-webdav/caldav/server.go:408-425,587-607
  -> caldav/caldav.go:316-342 ListCalendars
  -> caldav/cache.go:287-303 cacheCTag for EVERY calendar
  -> caldav/cache.go:98-120 cacheFor
     -> loadCacheFromDisk for that calendar
     -> go pollCalendar for that calendar
  -> caldav/poller.go:22-62
     -> GET /calendar/v1/{id}/modelevents/latest immediately
     -> poll model events every 30 seconds
     -> applyModelEvents can fetch/decrypt changed events or reload the calendar
```

Filtering discovered URLs in the client cannot prevent these background reads.
Not asking for `getctag` does not help: the backend computes it before the
WebDAV layer selects response properties. Finishing before the 30-second poll
would depend on a timing race, not enforce the restriction.

The characterization test [caldav/discovery_scope_test.go](caldav/discovery_scope_test.go)
invokes the same CTag helper for two synthetic calendars, with a temporary
empty config home and a local fake API. It observes an immediate model-event
request for both the selected and unrelated calendar. The fake API refuses
cursor seeding so no recurring poller remains. It never uses the imported
session or contacts Proton.

```sh
go test -race -count=1 -run '^TestDiscoveryCTagStartsPoller$' -v ./caldav
```

Result: PASS, test body reported 0.00 seconds, package 1.452 seconds with the
race detector. A pass **confirms the unsafe behavior**, not safe isolation.
When isolation is implemented, replace this characterization with assertions
that discovery causes no event/cache access and only the explicitly selected
calendar can start polling. No application behavior was patched for this run.

### Listener result and unrun cases

The supplied binary ran briefly as a background child with these explicit flags:

```sh
protoxide -config-home "$TEST_CONFIG_HOME" \
  -caldav-host 127.0.0.1 -caldav-port 8081 caldav
```

Apprise notification variables were unset. `lsof` confirmed its only TCP
listener was `127.0.0.1:8081`. An unauthenticated Depth-0 PROPFIND to `/caldav/`
returned **HTTP 401 in 0.000383 seconds**. The process was stopped with SIGTERM
and reaped; port 8081 had no remaining listener. The 401 path returns before
authentication or event-receiver registration, so this check made no account
API requests. No credentials were printed or logged.

| Check | Result |
| --- | --- |
| Loopback-only startup and missing-credential rejection | Passed; HTTP 401, 0.383 ms |
| Authenticated discovery and other-calendar count | Not attempted; unsafe side effects |
| Seeded event list/read, RRULE, TZID and times | Not tested |
| Create, update time/title/description, delete and reread | Not tested |
| Recurring event and all-day event create/delete | Not tested |
| Proton web-app visibility | Not checked; no test mutations occurred |
| Session lifetime and refresh | Untested; imported session has no refresh token |
| Remote revocation | Untested; session deliberately retained for Brent |

No test events were created, so none needed deletion. Seeded events were not
read or modified. No other calendar's events were read, written or logged.

### Mail and contact exposure

No Mail or Contacts probes were made, and no IMAP/SMTP/CardDAV listener ran.
The brief unauthenticated run logged only listener startup and missing
credentials; it logged no core message/contact event activity. That absence
does not prove an authenticated session lacks Mail access.

As described above, the authentication code uses the account session and
unlocks user/address keys without narrowing scope. On first authenticated
CalDAV use, `cmd/protoxide/main.go:221-225` registers the shared core receiver.
`events/events.go:22-54` polls core events every 30 seconds, and
`caldav/caldav.go:42-55` logs message/contact counts. Actual Mail authorization
remains untested and must not be inferred from disabled listeners.

### Earlier proposed resume and cleanup

1. Approve an isolation patch and rebuild before authenticated testing. Make
   discovery free of cache/poller side effects and enforce the chosen calendar
   for reads, writes and background activity. A client-only URL filter is not
   sufficient.
2. Discover metadata, require exactly one display-name match for `protoxide test`,
   and report other calendars only by count. Read seeded events without changing
   them; compare recurrence/time-zone fields across CalDAV reads.
3. Create an invitation-free disposable event, update time/title/description,
   delete it, and reread after each change. Also create/read/delete recurring
   and all-day events. Compare fields, not just HTTP success. Immediate GETs
   after PUT can reflect the submitted cache, so distinguish cached readback
   from upstream round-trip and Proton UI confirmation.
4. Ask Brent to spot-check the seeded recurring/time-zone events and absence
   of disposable events in Proton. For this blocked run, only unchanged seed
   state and absence of new events can be checked; CRUD was not exercised.
5. After the spot-check, delete the retained local config directory and sign
   out the imported session in **Proton Settings > Security > Sessions**, or
   sign out the private window that supplied it. Do not merely close the window.
   Remote revocation is separate from local deletion; its effectiveness has
   not been tested here.

The retained config home on this Mac is
`/var/folders/nj/x2dsb_yx3d78kdy306yw5tsh0000gn/T/opencode/protoxide-test/config`.
Its contents were not inspected or deleted. Keep it private; `auth.json` is
encrypted session state, and any calendar cache files contain plaintext events.
Renewing an expired session requires Brent; this run makes no lifetime claim.
