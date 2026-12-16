# Homelab fork

Experimental only. No Proton account has been tested for this fork.
[homelab-iac #436](https://github.com/brentlopez/homelab-iac/issues/436) stays
open until the throwaway-account tests below have results. Never use Brent's
real account for this experiment.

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

After the separate throwaway-account login step, a container can use:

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
`-config-home` for the test account and securely transfer only that test state
to the runtime volume. No account onboarding is part of this setup.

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

## Throwaway-account test plan, blocked on Brent

No live results yet. Record dates, image SHA/digest, client versions, sanitized
status codes and observed failures in #436. Never record passwords, tokens,
TOTP seeds/codes, bridge passwords, or raw calendar payloads. Upstream already
warns about recurrence exceptions, attendee round-tripping, and disabled crypto
checks ([README.md:96-109](https://github.com/mathewcsims/protoxide/blob/f332c8bf873d2cfa4314d4f155d1acc2b3af0e42/README.md#L96-L109)).

1. **Login:** use only the isolated free account and a fresh config home.
   Complete CAPTCHA and TOTP interactively with masked secret handling; save
   the generated bridge password separately. Record whether each challenge
   occurred, and test an invalid TOTP code without recording its value.
2. **Read and write:** discover calendars with PROPFIND, list/read the seeded
   events, then create/update/delete disposable events via CalDAV. Verify each
   change in Proton's web UI and reverse-direction sync back to the client.
   Check wrong bridge credentials return 401.
3. **Calendar semantics:** check recurring series and one-occurrence edits,
   exceptions/deletions, all-day events, and events spanning daylight-saving
   changes in two named time zones. Compare times/recurrences in both clients;
   record failures rather than accepting a successful HTTP response as proof.
4. **Unattended session:** keep the daemon running for at least seven days and
   across an observed access-token refresh; if expiry is not reached, report
   the measured lower bound only. Exercise restart and a temporary network
   outage, then confirm persisted tokens still work without login. Check
   whether the stored session permits read-only Mail/Contacts access using only
   synthetic test-account data. Disabled listeners are not proof of denial.
5. **Revocation:** identify and revoke the test bridge session in Proton's
   account settings. Verify fresh upstream requests, refresh attempts, and a
   restarted bridge fail. Distinguish stale cached reads from live access.
   Stop the bridge and remove its test session/cache and client bridge password;
   document what failed and any patch required before considering a real account.

### Brent's prerequisite checklist

1. Create a free Proton account for testing, not linked to the real account.
2. Enable TOTP 2FA on it.
3. Create one calendar with a few events, including one recurring event and one
   in another time zone.
4. Store username/password/TOTP secret in Proton Pass vault `Homelab`, item
   `homelab-iac protoxide-test`, fields `username`, `password`, `totp`.
5. Reply **"test account ready"** on #436. Do not paste credentials there.
