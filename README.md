# HassFleet

Manage all your Home Assistant instances from one screen: which ones are
online, which updates are waiting, open Repairs, health (disk, memory,
devices that do not respond, low batteries), the log and the last backup,
with buttons to update, restart and back up. HassFleet can keep copies of
backups off the instance. The dashboard follows Home Assistant's own look.

Instances connect **out** to HassFleet, so they need no port forwarding. Only
the manager needs one reachable port.

```
 Home Assistant ── HassFleet Connector ──┐
 Home Assistant ── HassFleet Connector ──┼── outbound TLS ──▶ HassFleet manager ◀── you
 Home Assistant ◀── direct (URL+token) ──┘                    (port 7443)        (port 8080)
```

## Install the manager

**Docker Compose**, built from the source. The manager image is not public:
only the connector's is.

```yaml
services:
  hassfleet:
    build:
      context: ./HassFleet   # a clone of this repository
      target: manager
      args:
        VERSION: "0.17.2"
    image: hassfleet:local
    container_name: hassfleet
    restart: unless-stopped
    ports:
      - "8080:8080"   # dashboard (keep on your LAN or behind a reverse proxy)
      - "7443:7443"   # connectors dial in here
    environment:
      - TZ=Europe/Amsterdam   # your time zone, for the days in Trends
      # - HASSFLEET_TRUSTED_PROXIES=192.168.1.5   # your reverse proxy, see below
    volumes:
      - ./hassfleet-data:/data
    # Take away what HassFleet does not need.
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    read_only: true      # it writes to /data only
    mem_limit: 1g
    pids_limit: 200
```

The last five lines limit what the container can do. With `cap_drop`, its root
can no longer pass file permissions, so the data folder must belong to root, as
Docker makes it when it does not exist. When HassFleet says *permission denied*
at start, run `sudo chown -R root:root ./hassfleet-data`.

To update, pull the source and run
`docker compose build --no-cache && docker compose up -d`. Without
`--no-cache`, Docker keeps the system packages of the first build, without the
fixes published since.

Open the dashboard and follow the guided setup: create the admin account, set
up two-factor sign-in, set the address connectors use, and add your first
instance.

Creating the account needs the **setup code** that HassFleet prints in its log
at start (`docker logs hassfleet`), so nobody else on
the network can claim a fresh install first.

### Connectors through your web proxy

Set the connector address (during setup, or under **Settings › Connectors**) to
`https://` and the dashboard's name, such as `https://hassfleet.example.com`.
Connectors then open a WebSocket to the dashboard on port 443, and port 7443
need not be reachable from outside. Inside the WebSocket runs the same TLS as
on port 7443, with the certificate named in the connection key, so the proxy
passes it on but cannot read or change it. The proxy must pass WebSockets,
have a certificate that the connector's machine trusts, and be listed as
trusted (below). Cloudflare's proxy can be used for this too. The dashboard
port takes connectors this way whatever address is set, with the same keys and
limits as port 7443.

### Behind a reverse proxy

Behind a reverse proxy every request comes from the proxy's address, so
everyone shares one sign-in limit (one person's wrong passwords lock the
others out) and the activity log shows the proxy. Tell HassFleet which
addresses are your proxy's with `HASSFLEET_TRUSTED_PROXIES`. It takes IP
addresses and networks, separated by commas, such as
`192.168.1.5, 172.18.0.5`. To find the address, sign in through the proxy and
look at your sign-in in Activity. HassFleet then takes each person's address from
the proxy's `X-Forwarded-For` header. It is empty by default, and the header
is ignored from any other address. List the proxy only, not your whole
network: a listed address can claim to be anyone.

### A TCP proxy in front of port 7443

A proxy that forwards port 7443 as plain TCP (not as a web site) hides the
connectors' addresses, so they share one sign-in limit. If it can send the
PROXY protocol, switch that on there and put its address in
`HASSFLEET_PROXY_PROTOCOL_FROM`. From a listed address HassFleet requires the
header; from any other it never reads it.

## Add an instance

Click **Add instance**. The guide offers three ways:

| Way | For | Needs |
|---|---|---|
| Home Assistant app | Home Assistant OS, Supervised | The **HassFleet Connector** app and the connection key. No token. |
| Docker container | Home Assistant Container | The connector container, the key and a long-lived token |
| Direct connection | Anything HassFleet can reach | The instance URL (local or Nabu Casa) and a long-lived token |

The guide waits and checks every two seconds until the instance is online.

The URL of a direct connection has no `?` or `#` part and no user name, and
HassFleet does not follow redirects, so use the address the browser ends up
on (`https://…` when `http://` sends you there). Only an admin is told why a
connection failed; anyone else who manages a customer sees that it did, and the
HassFleet log says more. What a server answered to a direct connection stays
in that log; the dashboard shows the status code.

To change the address later, such as when an instance moved or starts to
redirect, choose **Address and token** in the instance's ⋮ menu and paste a
token along with it. It takes the rights to add an instance there.

## People and customers

Admins invite people under **Settings › People** with a one-time link (valid
48 hours).
The invited person picks a username and password and sets up two-factor
sign-in. A link works only while the admin who made it is an admin: removing
that admin or taking the role away ends their open links.

Put instances in **customers** (for example *Family* or *Jansen BV*) from the
instance's ⋮ menu, and give each user a level per customer or per instance:

| Level | Can |
|---|---|
| View | See status, updates, repairs and activity |
| Update | Also install updates and check now |
| Manage | Also rename, make connection keys, remove, and add instances to the customer |

Admins can do everything, including users, customers and settings. Users only
see the instances they have a level for. Someone who lost their password or
phone gets a reset link from an admin.

A customer's own people can get a **customer** account: they see only that
customer's instances, can be allowed to install updates, make backups and open
Home Assistant, and are not shown your staff's names or any network address.
See the [admin guide](docs/admin-guide.md#customers).

People can also sign in through Authentik or another OpenID Connect provider,
with its groups deciding who is an admin or a customer's person:
[single sign-on](docs/single-sign-on.md).

## Notifications

Under **Settings › Notifications** an admin chooses what to be told about:
an instance offline for a few minutes, an integration that fails to set up,
updates that finished or did not work, new updates, a backup that is too old
or did not work, a disk that is 90% full or a battery at 20% or lower, and
sign-in problems or account changes. Alerts that follow each other
closely are sent as one message.

A backup counts as not working also when Home Assistant made it by itself. A
backup that is already too old when HassFleet starts is not sent again; the
dashboard and the weekly summary show it.

- **Home Assistant:** through a notify service on one of your instances, for
  example `notify.mobile_app_<phone>` for the Companion app. The connector
  only lists and calls `notify` services; it needs connector 0.5.0 or later.
- **E-mail:** through your own SMTP server, with STARTTLS or TLS. The
  password is stored encrypted, and is asked for again when you change the
  mail server.

The **weekly summary** (off by default) tells you once a week, at the day and
time you choose, what needs you: an instance that is offline, a disk that is
or soon gets full, a backup that is missing or damaged. By e-mail you also get
a table with time online, updates, backup and what is worth knowing for every
instance; through Home Assistant only what needs you. **Send now** shows what
it looks like.

## Your own branding

Admins can give an install their own name, logo, main, header and highlight
colour, words for the sign-in page and support contact under **Settings ›
Branding**. It shows when signing in, in the header and browser tab, in e-mails
and the weekly summary, and in authenticator apps and passkeys set up
afterwards. The connector app in Home Assistant keeps the
name HassFleet. Details are in the
[admin guide](docs/admin-guide.md#branding).

## Trends

Every instance page shows disk use, memory use and time online over 7 days, 30
days or a year, and when a disk that keeps filling up reaches 90%. HassFleet
measures this itself from version 0.11.0 on and keeps it in
`/data/history.json`: per hour for a month, per day for a year.

## What works where

| | HA OS / Supervised | Container | Direct |
|---|---|---|---|
| Status, version, Repairs | yes | yes | yes |
| Core, OS and app updates | yes | Core via new image | as the instance |
| HACS and device firmware updates | yes | yes | yes |
| Backups, Back up now, copies | yes | yes (HA 2025.1+) | yes |
| Disk use | yes | – | – |
| Memory and processor use | connector app | – | – |
| Trends: time online | yes | yes | yes |
| Trends: disk and memory | connector app | – | – |
| Devices not responding, low batteries, log | yes | yes | yes |
| Open Home Assistant through HassFleet | yes | yes | – |

## Updates and restarts

An update counts as done when Home Assistant says the new version is installed
(or the version is skipped). While its update entity is unavailable, for
example because the device reboots, HassFleet keeps waiting, and after 24
minutes says that it heard nothing. This needs a connector as new as the
manager; with an older one a missing entity counts as updated.

While a backup or restore runs, HassFleet does not start an update, restart or
reboot on that instance. That includes the copy made right after **Back up
now…**. When you restart several one after another and it is the turn of a
busy one, HassFleet waits up to 30 minutes for it, then leaves it out and goes
on. A restart does cut off a copy that HassFleet makes of a backup made by
Home Assistant; the dashboard warns, and that copy is tried again 6 hours
later.

## Open Home Assistant through HassFleet

People who may manage an instance can open its Home Assistant from HassFleet,
also when that instance cannot be reached from outside: the pages go over the
connector's connection. They still log in to Home Assistant itself. It works
for instances with a connector (0.12.0 or later) and is off until you do the
first three things below. A customer's own people need the fourth as well.

1. **Give instances a domain.** Use a separate domain, used for nothing
   else, not a name under the dashboard's domain. Every instance gets its own name, such as
   `julian.example-homes.net`. Make a DNS record for `*.example-homes.net` that
   leads to your reverse proxy, and in the proxy a host `*.example-homes.net`
   to HassFleet's dashboard (port 8080), with a wildcard certificate (that
   needs a DNS challenge). The proxy must pass on the host name,
   `X-Forwarded-Proto` and WebSockets; Zoraxy does. It must also let large
   and slow uploads through for `*.example-homes.net`: a backup uploaded in an
   opened Home Assistant is one request as big as the backup, and nginx refuses
   more than 1 MB unless told otherwise (`client_max_body_size 0;`). See the
   [nginx example](docs/admin-guide.md#nginx-example). HassFleet itself needs a
   name on another domain, such as `hassfleet.example.com`. Then fill in
   `example-homes.net` under **Settings › Remote access** and choose **Test**.
2. **Allow it on the instance.** Turn on **Allow opening from HassFleet** in
   the HassFleet Connector app's configuration, or give the Docker connector
   `HASSFLEET_ALLOW_OPENING=true`. HassFleet cannot turn this on itself.
3. **Switch it on** in the card *Open through HassFleet* on the instance's
   page.
4. **For a customer's own people:** on the customer's page, tick **Let their
   people open their homes**, and **Save**. They then open it from **My homes**
   and sign in with their Home Assistant login.

An open instance closes when you log out of HassFleet, when you lose the right
to open it (for a customer's people also when that box is unticked or the
instance moves to another customer), after 30 minutes without use and after 12
hours. When you sign in to HassFleet again in the same browser it stays open,
and logging out still closes it; when someone else signs in there it closes.
The card shows who has it open, and **Close all** disconnects everyone. Someone
counts as having it open, and **Activity** says it was opened, once Home
Assistant gets their first request; not when the connector refuses it.

The name of a removed instance is not used again, because the browser keeps
that Home Assistant's login at its address: add `Julian` anew and it opens at
`julian-2`.

Good to know:

- Home Assistant sees everyone come from the connector's address, so from the
  local network. Users who *can only log in from the local network* can log in
  this way too.
- If Home Assistant lets the connector's address in without a password
  (`trusted_networks`), the connector refuses to open it.
- With `ip_ban_enabled`, too many wrong passwords block the connector's
  address, and so the connector itself. Remove it from `ip_bans.yaml` then.

## Backups

**Back up now…** on an instance (or the backup button at the top of Fleet for
several, one at a time) makes a backup like Home Assistant's automatic ones,
with the same locations and encryption key, or of Home Assistant only. It
needs update rights.

HassFleet can also keep **copies** of backups, so they survive when the
instance's disk does not. Switch on *Copy every new backup to HassFleet* in an
instance's Backups card (manage rights). HassFleet then copies each new
backup and keeps the newest 3 (Settings › Backups). It always keeps the newest
automatic backup too, as a fourth copy when needed, so that manual backups
that hold less (Home Assistant only, or one app before an update) do not push
out the last full one. *Like the automatic backups* counts as automatic.
Copies are stored in `/data/backups` of the manager, so give it room. Only people with manage
rights can download them, after confirming it is them. An encrypted backup
stays encrypted: HassFleet cannot open it, so keep the instance's backup key.
**Settings › Backups** can refuse copies that are not encrypted.

When more copies are there than are kept, one that a newer copy made within 20
hours replaces goes first. Copies of one instance take at most 100 GB, and
those of one customer's instances together 500 GB (both under Settings ›
Backups).

A copy stops when more arrives than the backup's size. HassFleet also leaves
1 GB of its disk free: a copy that would use that is not made, and the
activity log says so.

For instances with a connector, the instance's owner must allow it first:
turn on **Allow backup copies** in the HassFleet Connector app's
configuration, or give the Docker connector `HASSFLEET_BACKUP_COPIES=true`.
HassFleet cannot turn this on itself. Removing an instance deletes its
copies; when it has copies or trends, HassFleet asks you to confirm it is you.

The details of each copy are in a `.json` file next to it. When that file is
lost or cut off, HassFleet makes it anew from the copy at the next start and
says so in Activity.

HassFleet **checks** every copy after it is made and again each week: the file
must be whole and unchanged, and everything the backup lists must be in it. A
damaged copy shows in the Backups card and sends a notification. HassFleet
cannot see inside the encrypted parts, only whether they are there and have
the right length, so trying a restore now and then is still a good idea.

### HassFleet's own backup

**Settings › Backups › HassFleet's own backup** downloads everything a new
HassFleet needs to take over: instances, people, settings, branding, activity,
history and keys.
Backup copies are not included. The file is encrypted with a password you
choose; without that password nobody can open it, you neither. Keep both
somewhere else than on the machine HassFleet runs on.

To restore it, switch the old HassFleet off, start a new one and choose
**Restore a backup** on the first screen. Everyone logs in with the account
they had. Connectors come back by themselves when their address (Settings ›
Connectors) leads to the new machine, so a name such as `hassfleet.example.com`
moves more easily than an IP address.

## Security

- The connector answers only a fixed list of requests: read status, install
  the updates you selected, look for new versions (refresh update entities),
  skip an update's current version, restart Home Assistant (also in safe
  mode) or reboot the machine, make a backup, read the log, and send a
  message with a `notify` service. Sending a backup to HassFleet only works
  when the instance's owner allowed it in the connector's own configuration.
  It cannot control devices, change configuration or call other services,
  so even a compromised manager cannot take over an instance. The owner of a
  home can also switch off restart and reboot, updates, notifications and
  backups in the connector (see the
  [admin guide](docs/admin-guide.md#what-a-homes-owner-can-switch-off)).
- Opening Home Assistant through HassFleet is the exception, and works only
  when the instance's owner allowed it in the connector. The connector never
  adds its own login and passes requests on to its own Home Assistant only.
  What people do there does go through HassFleet, their Home Assistant login
  included, so allow it only for a HassFleet you trust.
- Every instance opens on its own address with its own cookie. It cannot see
  HassFleet's cookies or clear them (`Clear-Site-Data` is removed from its
  answers), and pages of one instance cannot send requests to another. Over
  HTTPS the dashboard accepts only its `__Host-` session cookie, which a page
  on another name cannot set.
- Connectors pin the manager's self-signed certificate (its fingerprint is
  part of the connection key). A connection key works once, only while whoever
  made it may still connect that instance, and expires after
  7 days; the connector then uses its own token, which you can revoke by
  removing the instance.
- Direct-mode tokens are stored encrypted. HassFleet reads at most 32 MB of
  one answer from Home Assistant.
- A connector throws away its token only when HassFleet says it is revoked
  (the instance was removed, or the token no longer matches). On any other
  refusal, and when HassFleet cannot save an enrollment (a full disk), it
  keeps trying.
- On the connector port, what has not signed in yet is limited: 16 KB per
  connection and 32 connections at once per address (for IPv6 per /64). Past
  256 in all, the oldest one of the address with the most is closed to make
  room. Refused
  connectors are listed in Activity once per address per hour (at most 20
  addresses); the HassFleet log has every one.
- A change that cannot be saved is reported as failed and does not take
  effect.
- Passwords, tokens and keys that show up in Home Assistant's errors, logs and
  failure reasons are hidden before they are shown. This goes by the shape of
  the text and cannot find every secret.
- A direct connection cannot be pointed at the HassFleet computer itself or a
  link-local address unless `HASSFLEET_ALLOW_LOCAL_DIRECT=true` is set.
- Put the dashboard behind HTTPS (for example Zoraxy) if you open it from
  outside your home. The dashboard port does not need to be exposed for
  connectors.

Signing in:

- Two-factor sign-in with an authenticator app is required for every account.
  You get 10 single-use recovery codes; keep them in your password manager.
- Passkeys (fingerprint, face, device PIN or a security key) can replace
  password and code. Browsers only allow passkeys over HTTPS, so add them when
  you open HassFleet through its HTTPS address, for example via a reverse proxy.
- Sessions end after 30 minutes without activity and after 12 hours at most.
  In 15 minutes an address gets 10 failed sign-ins, 5 of them for one account.
  After 10 for one account, a new address still gets 3 (100 from all together),
  and an address the account signed in from before is not held back. The code
  step and confirming a sensitive change have their own counts.
- **Require HTTPS** (**Settings › Security**, or `HASSFLEET_REQUIRE_HTTPS`) is
  off by default. `HASSFLEET_SECRET_KEY_FILE` keeps the encryption key outside
  the data folder. See the [admin guide](docs/admin-guide.md#security).
- Changing the password, recovery codes, authenticator or passkeys, and
  downloading HassFleet's own backup, asks for the password and a code again.
- Activity shows who did what, and from which address. Of each signed-in
  person it keeps 2000 routine actions and, apart from those, 2000 security
  matters (6000 of everyone together, each); what is repeated most goes first.
  It keeps 500 other events, shared out by customer and instance, and, apart
  from those, 100
  from people who were not signed in (failed sign-ins, refused connectors), so
  nobody outside can push out the rest. The page shows the newest 200. If
  `events.json` cannot be read at start, it is kept as
  `events.json.damaged-<time>`. Security matters are also appended to
  `security.log` in the data folder, which admins download under **Activity**.

## Releasing

The connector is public, the source is not. Home Assistant installs it from
[hassfleet-addons](https://github.com/TheTractorHacker/hassfleet-addons), which
holds only the app's settings and texts.

1. Set the new version in both `config.yaml` files and add it to `CHANGELOG.md`
   and `internal/manager/web/release.js`.
2. Tag the merged commit and push that one tag, such as
   `git push origin v0.14.0` (never `--tags`). The Release workflow runs the
   tests and builds the images. It publishes nothing when the commit is not on
   `main` or the tag is released already: use a new version then.
3. The first time only: create the empty public repository
   (`gh repo create TheTractorHacker/hassfleet-addons --public`) and open the `hassfleet-connector` package on GitHub,
   **Package settings** › **Change visibility** › **Public**. This cannot be
   undone. Leave the `hassfleet` package private.
4. Run `tools/publish-addons.sh`. It refuses when the image cannot be pulled
   without signing in.

## Development

```sh
go test ./...
HASSFLEET_DATA=./data go run ./cmd/manager
HASSFLEET_DATA=./data/c HASSFLEET_KEY=hfk1_... HA_URL=http://ha:8123 HA_TOKEN=... go run ./cmd/connector
```

The tunnel design (connectors dialling out over TLS, one multiplexed link,
one-time enrollment) follows [Zoraxy-Relay](https://github.com/BlameTheDNS/Zoraxy-Relay).

Not affiliated with Home Assistant or Nabu Casa.

## License

MIT

## AI Usage

AI is used in order to create this project
