# Connect your Home Assistant to HassFleet

This guide is for you if someone else, such as a family member or the company
that looks after your system, is going to connect your Home Assistant to their
HassFleet. It applies to HassFleet 0.17.2.

In this guide, "the owner" means the person who runs HassFleet.

## What connecting means

HassFleet is a dashboard that runs on the owner's computer. Once your Home
Assistant is connected, it shows up there. HassFleet checks it regularly (every
two minutes unless the owner changes that).

### What the owner can see

The owner, and anyone the owner gives access to your Home Assistant, can see:

- whether it is online, and how much of the time it has been online
- the Home Assistant version and type of installation, the location name and
  time zone, the number of integrations and entities, and a host name
- which updates are waiting
- Repairs and integrations that failed to start
- the warnings and errors in your Home Assistant log. Log lines can contain
  names of devices, addresses and other details of your home.
- the names of devices that do not respond and of devices with a low battery
- your list of backups and when the last one was made
- the names of your notify services, which often include the names of phones
  (the owner and other HassFleet admins)
- the name of the Home Assistant user whose rights are used
- your internet or network address, and the web addresses of your Home
  Assistant where known
- disk, memory and processor use, only with the connector app on Home
  Assistant OS or Supervised

The owner can also give you, or others in your household or company, a
**customer** account. It shows only that customer's Home Assistants, and less
than the list above: no log lines and no network or web addresses.

### What the owner can do through HassFleet

The owner, and people the owner gives enough rights, can:

- ask Home Assistant to look for new versions
- install updates, and skip a version
- accept Home Assistant's Marketplace warning for the user HassFleet acts as,
  after reading it, so that Marketplace updates can be installed (switched off
  together with installing updates)
- restart Home Assistant (also in safe mode). On Home Assistant OS and
  Supervised, also restart the whole machine.
- make a backup
- send a message with one of your notify services, for example to your phone
- copy your backups to their computer (read [Backup copies](#backup-copies))

HassFleet has no screen for controlling your lights, locks or other devices, or
for changing your settings.

With the connector you can switch off some of this. App: in its
**Configuration** tab, **Allow restart and reboot**, **Allow installing
updates**, **Allow notifications** and **Allow making backups**, then restart
it. Docker: set `HASSFLEET_ALLOW_RESTART`, `HASSFLEET_ALLOW_UPDATES`,
`HASSFLEET_ALLOW_NOTIFY` or `HASSFLEET_ALLOW_BACKUP` to `"false"` under
`environment:` and run `docker compose up -d`. All are on unless you switch them
off.

How far that promise reaches depends on how you connect:

- **With the connector**, a small program on your side only answers that fixed
  list of requests (plus [opening](#opening-your-home-assistant-through-hassfleet),
  if you allow it). No token leaves your machine. The owner publishes the
  connector from their own copy of HassFleet, whose source you cannot read, so
  you are trusting that too.
- **With a direct connection**, you give the owner a token. A token works like
  a password: whoever holds it can do everything your Home Assistant user can
  do, including controlling devices and changing settings. HassFleet itself
  only does the things above, but the token is not limited to them.

In both cases you are trusting the owner. Ask them who else has access.

## Choose how to connect

| | Connector app | Docker connector | Direct connection |
|---|---|---|---|
| For | Home Assistant OS, Supervised | Home Assistant Container | Any Home Assistant the owner can reach |
| What you do | Install one app | Run one extra container | Give the owner your address and a token |
| Token | None needed | You create one; it stays on your machine | Stored (encrypted) in their HassFleet |
| Open port at your home | Not needed | Not needed | HassFleet must be able to reach your Home Assistant |
| Backup copies | Only if you switch them on | Only if you switch them on | The owner can switch them on without asking you |

Use a **direct connection** only if the owner can already reach your Home
Assistant, for example because you are on the same network or you use Home
Assistant Cloud (Nabu Casa). A connection through Home Assistant Cloud was not
tried as part of this guide.

## The connector app (Home Assistant OS or Supervised)

The app had not been tried on Home Assistant OS or Supervised when this guide
was written.

1. The owner clicks **Add instance**, types a name, chooses **Home Assistant
   app** and clicks **Next**, then sends you the connection key (it starts with
   `hfk1_`). The key works once and expires after 7 days. The owner keeps that
   window open until you have connected.
2. In your Home Assistant, go to **Settings › Apps › Install app**, open the ⋮
   menu, choose **Repositories** and add
   `https://github.com/TheTractorHacker/hassfleet-addons`.
3. Install **HassFleet Connector**.
4. Open its **Configuration** tab, paste the key into **Connection key**, save,
   and start the app.
5. The app's **Log** tab says `connected to manager at` when it works.

Backup copies and opening through HassFleet are switches in the same
**Configuration** tab, both off. Restart the app after changing one.

## Create a long-lived access token

The Docker connector and a direct connection need a token; the app does not.
Use a Home Assistant user that is an **administrator**. Without that,
HassFleet cannot read Repairs and the log, and it refuses the token of a non-administrator for a direct connection.

1. Sign in to your Home Assistant as an administrator.
2. Open your profile (your name, at the bottom of the menu).
3. Open the **Security** tab and find **Long-lived access tokens**.
4. Create a token. Give it a name you will recognise, such as `HassFleet`.
5. Copy it straight away. Home Assistant shows it only once.

Do not post the token in a chat group or e-mail it around. Make one token for
HassFleet only, so you can delete it later without breaking anything else.

## Direct connection

1. Create a token (see above).
2. Find the address of your Home Assistant that the owner can reach, such as
   `http://192.168.1.10:8123` on a shared network, or your
   `https://….ui.nabu.casa` address. Use the address your browser ends up on:
   HassFleet does not follow redirects.
3. Give the owner the address and the token through a private channel, or sit
   together while they enter them.
4. The owner clicks **Add instance**, types a name, chooses **Direct
   connection**, clicks **Next**, fills in **Home Assistant URL** and
   **Long-lived access token**, and clicks **Connect**.

![The screen where the owner enters the address and token](images/add-direct.png)

*The owner's screen for a direct connection (here during HassFleet's first-time
setup).*

## Docker connector

The connector is a small program that runs next to your Home Assistant. It
makes the connection from your home to HassFleet, so you do not need to open a
port on your router. The owner does need to be reachable: your machine must be
able to reach their address, either a web address (`https://`, port 443) or TCP
port 7443.

This was tried with the connector, HassFleet and Home Assistant Container on
one Docker network. A connection over the internet was not tried.

### Step 1: get your connection key

1. The owner clicks **Add instance**, types a name, chooses **Docker
   container** and clicks **Next**.
2. The owner's screen shows a Compose example that holds your connection key
   (it starts with `hfk1_`). The owner sends you the key or the whole example.

The key works once and expires after 7 days.

**The owner must keep that window open until your connector has connected.**
Choosing **Cancel** or closing the window earlier removes the new instance, and
the key stops working. If you are not ready to do step 2 right away, the owner
can reload the web page instead: your instance then stays in the list as
**Waiting for connector**.

![The Add instance screen with the connector's Compose example](images/add-docker.png)

*What the owner sees.*

### Step 2: start the connector

1. Make a new, empty folder, for example `hassfleet-connector-setup`.
2. In it, make a file called `compose.yaml` with this content:

   ```yaml
   services:
     hassfleet-connector:
       image: ghcr.io/thetractorhacker/hassfleet-connector:latest
       restart: unless-stopped
       environment:
         HASSFLEET_KEY: "hfk1_paste-the-connection-key-here"
         HA_URL: "http://192.168.1.10:8123"
         HA_TOKEN: "paste-your-long-lived-token"
       volumes:
         - ./hassfleet-connector:/data
       cap_drop: [ALL]
       security_opt: ["no-new-privileges:true"]
       read_only: true
       mem_limit: 512m
       pids_limit: 100
   ```

   This is the example HassFleet shows. Docker downloads the image by itself,
   for Intel/AMD and 64-bit ARM machines. The last five lines limit what the
   connector can do on this machine; it needs no more. A file without them
   keeps working.
3. Fill in the three values:
   - `HASSFLEET_KEY`: the connection key from the owner.
   - `HA_URL`: the address of your Home Assistant as seen from this machine.
     Use the machine's network address. `localhost` usually does not work,
     because inside a container it means the container itself.
   - `HA_TOKEN`: the token you created.
4. In that folder, run:

   ```sh
   docker compose up -d
   ```

5. Check the log:

   ```sh
   docker compose logs hassfleet-connector
   ```

   When it works you see lines like these (each with a date and time):

   ```
   [hassfleet-connector] version 0.14.0
   [hassfleet-connector] Home Assistant 2026.12.3 reachable
   [hassfleet-connector] enrolled as "Cabin"
   [hassfleet-connector] connected to manager at https://hassfleet.example.com as "Cabin"
   ```

Keep `HASSFLEET_KEY` in the file after connecting. The connector reads it at
every start. Keep the `hassfleet-connector` folder too: it holds the
connector's own sign-in. Both the file and the folder are private. With the
`cap_drop` line the folder must belong to root, as Docker makes it: if the log
says *permission denied* for `/data`, run
`sudo chown -R root:root hassfleet-connector`.

When the owner updates HassFleet, run `docker compose pull` and then
`docker compose up -d`.

## Backup copies

A copy of a backup holds everything in that Home Assistant, including
passwords. HassFleet cannot open an encrypted backup. A backup that is not
encrypted can be read by whoever has the file. In HassFleet, each copy is
marked **encrypted** or **not encrypted**.

With the connector, no copies can be made until you allow it. App: switch on
**Allow backup copies** in its **Configuration** tab and restart it. Docker: add
this line under `environment:`:

```yaml
      HASSFLEET_BACKUP_COPIES: "true"
```

Then run `docker compose up -d`. The owner also has to switch on **Copy every
new backup to HassFleet** on your instance's page and confirm, or tick **Also
keep a copy in HassFleet** when making a backup. Switching it on also copies the
newest backup you already have. Once you allow copies, everyone with **Manage**
rights on your instance can have one made with **Back up now…**; with
**Update** rights only where **Copy every new backup** is on. Switching on
automatic copies and downloading a copy need **Manage**.

With a **direct connection** there is no such setting on your side.

To stop new copies, remove the line and run `docker compose up -d` again.
Copies that HassFleet already has stay there.

## Opening your Home Assistant through HassFleet

This lets people who have Manage rights on your instance, and your own
customer accounts when the owner allows that, open your Home Assistant in their
browser through HassFleet, even if it cannot be reached from outside. They still have to sign in to your Home Assistant. It only works with
a connector. It was tried with the Docker connector on Home Assistant
Container, not with the app on Home Assistant OS or Supervised.

It is off until you allow it. App: switch on **Allow opening from HassFleet** in
its **Configuration** tab and restart it. Docker: add this line under
`environment:` and run `docker compose up -d`:

```yaml
      HASSFLEET_ALLOW_OPENING: "true"
```

Before you do:

- What people do in your Home Assistant this way, including signing in, passes
  through the owner's HassFleet. Allow it only if you trust it.
- Home Assistant sees these visitors as coming from your local network. Users
  who may only sign in locally can sign in this way too.
- The owner also has to set up a domain name and switch it on for your
  instance.

To turn it off, remove the line and run `docker compose up -d` again.

## Disconnect and revoke the token

You can do this yourself at any time.

### Connector app

1. Stop and uninstall **HassFleet Connector** under **Settings › Apps**. You can
   also remove the repository there.
2. Ask the owner to remove your instance (⋮ menu, **Remove**).

### Docker connector

1. In the folder with your `compose.yaml`, run:

   ```sh
   docker compose down
   ```

   If you added the connector to a file that also runs other things, such as
   Home Assistant, do **not** run `down`. Run this instead, then delete the
   `hassfleet-connector` part from the file:

   ```sh
   docker compose rm --stop --force hassfleet-connector
   ```

2. Delete the `hassfleet-connector` data folder (you may need `sudo`).
3. In Home Assistant, open your profile, then **Security**, and delete the
   token under **Long-lived access tokens**.
4. Ask the owner to remove your instance (⋮ menu, **Remove**).

### Direct connection

1. In Home Assistant, open your profile, then **Security**, and delete the
   token. HassFleet can no longer use it.
2. Ask the owner to remove your instance (⋮ menu, **Remove**).

Deleting the token does not undo anything that was done with it. If you no
longer trust the owner, also check your Home Assistant users and settings.

Removing the instance deletes the backup copies HassFleet holds of it. Copies
that someone already downloaded are not affected, and the activity log keeps
its earlier entries.

## Troubleshooting

Connector app: read its **Log** tab. Where the table says to change
`HASSFLEET_KEY` or another setting, use the app's **Configuration** tab and
restart the app.

Docker connector: look at the log first:

```sh
docker compose logs hassfleet-connector
```

| The log or screen says | What it means and what to do |
|---|---|
| Docker says it cannot pull the image | Check the `image:` line, and that the machine can reach `ghcr.io`. |
| `no connection key: paste the key from HassFleet's Add instance wizard into the app configuration (or set HASSFLEET_KEY)` | `HASSFLEET_KEY` is empty or missing. |
| `not a HassFleet connection key (it should start with hfk1_)` | The wrong text was pasted as the key. |
| `connection key is damaged; copy it again` or `connection key is incomplete; copy it again` | Part of the key is missing. Copy the whole key again. |
| `HA_URL and HA_TOKEN are required outside a Home Assistant app` | Fill in both values. |
| `warning: cannot reach Home Assistant yet:` followed by a connection error | Check `HA_URL`, and that Home Assistant is running. |
| `warning: cannot reach Home Assistant yet: home assistant refused the token (401)` | The token is wrong or was deleted. Make a new one, put it in `HA_TOKEN` and run `docker compose up -d`. |
| `disconnected:` followed by `connection refused`, `i/o timeout` or `no such host` | Your machine cannot reach HassFleet. Ask the owner to check the address in the key and that it is reachable. The connector keeps trying by itself. |
| `disconnected: manager certificate does not match the connection key` | The address leads to a different HassFleet than the one that made your key. Ask the owner to check the address or make a new key. |
| `disconnected: no answer from the manager (its log may say why)` | Ask the owner to look at the HassFleet log. |
| `disconnected: connector and manager versions do not match; update both` | Update the connector (app update, or `docker compose pull`), and tell the owner. |
| `connection key rejected` with `this connection key was already used or has expired` | Ask for a new key. In HassFleet: ⋮ menu, **New connection key**. |
| `connection key rejected` with `wrong connection key` | Copy the key again, or ask for a new one. |
| `connection key rejected` with `whoever made this connection key may no longer connect this instance; make a new one` | The person who made the key lost that right. Ask the owner for a new key. |
| `unknown instance (was it removed?)` | The owner removed your instance, or closed the **Add instance** window before your connector connected. The owner has to add your instance again and send you the new key. |
| `token revoked; create a new connection key` | The connector's saved sign-in is no longer valid. Ask for a new key. |
| `not opening Home Assistant:` followed by a reason | Only when you allowed opening. The line says why the connector refused, for example `trusted_networks` or `ip_bans.yaml`. |

After a rejected key the connector stops, and Docker starts it again, so the
same messages repeat. Put the new key in `HASSFLEET_KEY` and run
`docker compose up -d`.

If the connector is connected but the owner sees **Error** for your instance,
check `HA_URL` and `HA_TOKEN`. If the owner sees that the user is **not an
administrator**, use a token of an administrator.

The connector also writes a line when it installs updates, restarts Home
Assistant, makes a backup or sends a backup copy. It does not write one for
everything: skipped versions, messages sent and reading your log do not show.
