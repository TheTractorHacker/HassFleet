# HassFleet admin guide

This guide is for the person who runs HassFleet. HassFleet shows many Home
Assistants on one screen, with their updates, repairs and backups.

Words used here:

- **Instance**: one Home Assistant that HassFleet looks after.
- **Connector**: a small program that runs next to an instance and connects
  out to HassFleet.
- **Admin**: a HassFleet account that can do everything.

The pictures come from a test run with made-up demo data. Your names,
addresses and numbers will differ.

## Contents

1. [What was tried and what was not](#what-was-tried-and-what-was-not)
2. [Before you connect someone else's Home Assistant](#before-you-connect-someone-elses-home-assistant)
3. [First-run setup](#first-run-setup)
4. [Adding instances](#adding-instances)
5. [The Fleet page and updates](#the-fleet-page-and-updates)
6. [Restarts](#restarts)
7. [Backups and backup copies](#backups-and-backup-copies)
8. [HassFleet's own backup and restore](#hassfleets-own-backup-and-restore)
9. [People, customers and rights](#people-customers-and-rights)
10. [Notifications](#notifications)
11. [Settings](#settings)
12. [Security](#security)
13. [Reverse proxy and trusted proxies](#reverse-proxy-and-trusted-proxies)
14. [Cloudflare](#cloudflare)
15. [Troubleshooting](#troubleshooting)

## What was tried and what was not

Tried on 2026-12-28 with HassFleet 0.13.0 and Home Assistant Container
2026.12.3:

- First-run setup.
- Direct connection and Docker connector.
- Updates with a backup first, and **Back up now…**.
- Backup copies to HassFleet.
- Restarting Home Assistant.
- Inviting a person, and that person's setup.

Tried later, on a build of the version after 0.14.0 with Home Assistant
Container 2026.12.4: opening Home Assistant through HassFleet, as an admin and
as a customer account, directly and behind nginx with a test certificate.

**Not tried.** These are described from the program's code and its README, so
they may not work as written:

- The Home Assistant app connector.
- Home Assistant OS and Supervised.
- Sending notifications.
- Opening through HassFleet with the connector app on Home Assistant OS or
  Supervised (its way of working was only tried with a stand-in for the
  Supervisor).
- Passkeys.
- A reverse proxy with a certificate from a public authority, or one that is
  reached over the internet.
- Restoring HassFleet's own backup.
- Restart in safe mode and rebooting the machine.
- Downloading a backup copy, and downloading HassFleet's own backup.

Anything else in this guide that is not said to be tried above was also taken
from the code, not tried.

## Before you connect someone else's Home Assistant

Ask the owner first, and tell them what follows.

**What HassFleet can see.** Anyone you give at least **View** on the instance
can see:

- The Home Assistant version, type of installation, location name and time
  zone.
- The host name of the connector, and the machine type (app connector only).
- The addresses Home Assistant reports about itself, the network address the
  connector connects from (or the URL of a direct connection), and the name of
  the Home Assistant user whose token is used.
- How many integrations and entities there are.
- Available updates, repairs and integrations that failed to set up.
- Warnings and errors from the Home Assistant log. Log lines can contain names
  of devices, people and network addresses.
- Devices that do not respond and low batteries, by name.
- Disk, memory and processor use, only with the Home Assistant app connector.
- The backups there are, the list of copies in HassFleet, and when the
  instance was online.

**What can be done from HassFleet.**

| Who | Can do |
|---|---|
| **Update** level or higher | Install or skip updates, make a backup, restart Home Assistant, and reboot the machine (Home Assistant OS and Supervised) |
| **Manage** level or admin | Also keep a copy of a backup in HassFleet, switch on automatic backup copies and download copies, open Home Assistant through HassFleet (if the owner allowed it), change how the instance is connected, rename and remove it |
| Admin only | Send HassFleet's notifications through one of the instance's notify services, for example to the owner's phone |

**A backup holds everything** of that Home Assistant, including passwords.
Keep copies only if the owner agrees. A copy is encrypted only when their
backup is encrypted in Home Assistant.

**The two ways of connecting are very different.**

- **Connector, app or Docker (preferred for other people's homes).** No access
  token leaves their machine. The connector accepts a fixed list of requests
  (status, updates, restart, backup, log, notify messages). Backup copies and
  opening through HassFleet work only if **they** switch them on in the
  connector. Without opening, HassFleet has no way to control their devices or
  change their configuration. With it, whoever opens their Home Assistant and
  logs in there can do what that login allows.
- **Direct connection.** HassFleet stores an administrator token of their
  Home Assistant. That token gives full access to their Home Assistant, more
  than the dashboard offers. It is stored encrypted, but the key is in the
  same data folder, so whoever can read that folder can use the token. Backup
  copies need no permission on their side.

**How they can end it.**

- Connector app: they stop and uninstall it under **Settings › Apps**.
- Docker connector: they stop and remove the connector container.
- Direct connection: they delete the long-lived access token in Home Assistant
  (their profile › **Security**).
- You: choose **Remove** in the instance's ⋮ menu. This also deletes its backup
  copies and history. When there are any,
  [confirm it's you](#confirm-its-you). Lines about it stay in **Activity**.

When only they end it, the copies and history HassFleet already has stay until
you choose **Remove**.

## First-run setup

You need an authenticator app on your phone (for example Google
Authenticator, Microsoft Authenticator, 1Password, Bitwarden or Aegis) and
access to the computer HassFleet runs on.

1. On that computer, run `docker logs hassfleet` and find the line
   `First-run setup code:`. A new code is made at every start until the first
   account exists, so use the last one.
2. In a browser, open your HassFleet address, for example
   `http://10.1.0.8:8080`.
3. Fill in **Setup code**, **Username**, **Password** (at least 10 characters)
   and **Repeat password**. Choose **Create account**.

   ![The welcome screen with fields for setup code, username and password](images/setup-welcome.png)

4. On **Secure your account**, scan the QR code with your authenticator app,
   enter the 6-digit **Code** and choose **Verify**.
5. On **Save your recovery codes**, choose **Copy** or **Download** and keep
   the codes in a password manager. Tick **I have saved these codes** and
   choose **Continue**.
6. On **Where can connectors reach HassFleet?**, enter the address of the
   HassFleet computer as other machines see it, for example `10.1.0.8:7443`.
   If connectors should come through your web proxy, enter `https://` and the
   dashboard's name instead. Do not use `localhost` or `127.0.0.1`. Choose
   **Next**.

   ![The connector address step; this demo shows 127.0.0.1 and the warning that goes with it](images/setup-address.png)

7. On **Add your first instance**, follow [Adding instances](#adding-instances),
   or choose **Skip for now**.
8. Choose **Open dashboard**.

A **What's new** window may appear. Choose **Close**.

## Adding instances

After setup: go to **Fleet** and choose **Add instance**.

### Choose the way to connect

![The three ways to connect; Home Assistant app is preselected](images/setup-add-instance.png)

| Choice on screen | Use it for | Available now? |
|---|---|---|
| **Home Assistant app** | Home Assistant OS, Supervised | Yes (not tried on those) |
| **Docker container** | Home Assistant Container | Yes |
| **Direct connection** | Any Home Assistant that HassFleet can reach | Yes |

The app and the Docker image are public. HassFleet itself and its source are
not.

### Connector app (not tried)

1. Choose **Add instance**, enter a **Name**, choose **Home Assistant app**,
   then **Next**, and check the address the connector connects to.
2. On that Home Assistant, use **Add to my Home Assistant**, or add
   `https://github.com/TheTractorHacker/hassfleet-addons` under **Settings ›
   Apps › Install app › ⋮ › Repositories**.
3. Install **HassFleet Connector**, paste the connection key in its
   **Configuration** tab, save and start it. No token is needed.
4. Wait until the window says the instance is connected, choose **Continue**,
   then **Finish**. Keep the window open until then: **Cancel**, the X or the
   Esc key (during first-run setup: **Back**) removes the new instance and the
   key stops working.

The key works once and expires after 7 days. For a new one: ⋮ menu › **New
connection key**, paste it in the app's **Configuration** tab and restart the
app.

### Create a token (Docker connector and direct connection)

1. In the Home Assistant you want to add, log in as an **administrator**.
2. Open your profile › **Security** › **Long-lived access tokens**.
3. Create a token and copy it. Home Assistant shows it only once.

### Direct connection

HassFleet connects to the instance, so the instance's address must be
reachable from the HassFleet computer (on your network, or a Nabu Casa
address).

1. Enter a **Name**, choose **Direct connection**, then **Next**.
2. In **Home Assistant URL**, enter for example `http://192.168.1.10:8123`.
   Use the address your browser ends up on. HassFleet does not follow
   redirects, and `?`, `#` and user names are not accepted.
3. Paste the token in **Long-lived access token**.
4. Choose **Connect**.

![The direct connection form with fields for the URL and the token](images/add-direct.png)

When it works you see the version, type of installation, and the number of
updates and repairs. Choose **Next** (during first-run setup) or **Finish**.

![A demo instance shown as connected, with version, installation, updates and repairs](images/add-connected.png)

With an `http://` address the token travels unencrypted over the network.

HassFleet does not accept an address that only leads to the HassFleet computer
itself or to a link-local address (`127.0.0.1`, `localhost`, `169.254.x.x` and
the like, also through a DNS name). Addresses on your network, such as
`192.168.x.x`, `10.x.x.x` or `homeassistant.local`, work as before. If Home
Assistant runs on the same computer and you can only reach it that way, set
`HASSFLEET_ALLOW_LOCAL_DIRECT=true` on the manager, or enter its address on
your network instead. Connections that were saved before keep working; the rule
applies when an address is entered or changed. People who are not admins can
try 10 addresses in a row, and then one every 10 seconds.

To change the address or token later, open the instance's ⋮ menu and choose
**Address and token**. You need to paste a token even when only the address
changes.

### Docker connector

1. In HassFleet, choose **Add instance**, enter a **Name**, choose **Docker
   container**, then **Next**.
2. Check the line **The connector connects to …**. It must be an address that
   machine can reach. If not, choose **Change**, correct it and choose
   **Save**. This makes a new key and changes the address under **Settings ›
   Connectors**; only an admin can do it.
3. Copy the Compose text shown on screen into a file named
   `docker-compose.yml` on the other machine.

   ![The connection address and the Compose text for the Docker connector](images/add-docker.png)

4. Fill in `HA_URL` with the address of Home Assistant (use the machine's IP
   address; `localhost` would mean the connector container itself) and
   `HA_TOKEN` with the token.
5. Optional: to allow backup copies, add this under `environment:`, indented
   like the other lines:

   ```yaml
         HASSFLEET_BACKUP_COPIES: "true"
   ```

6. In the folder with that file, run `docker compose up -d`.
7. Wait until the window says the instance is connected, choose **Continue**,
   then **Finish**.

**Keep the Add instance window open until the instance has connected.** If you
choose **Cancel**, the X or the Esc key earlier (during first-run setup:
**Back**), HassFleet removes the new instance and the key stops working.

The key works once and expires after 7 days. The connector then keeps its own
login in the `hassfleet-connector` folder next to the Compose file. Do not
delete that folder. If you do, make a new key: ⋮ menu › **New connection key**,
put it in `HASSFLEET_KEY`, and run `docker compose up -d` again.

## The Fleet page and updates

![The Fleet page with two demo instances and the cards of the selected one](images/fleet.png)

Each row is one instance: **Status**, **Version**, **Updates**, **Repairs**,
**Health**, **Last backup** and **Connection**. Choose a row once to see its
cards below. Choose it twice, or use ⋮ › **Details**, to open its own page.

The buttons at the top right back up instances, restart instances, check all
instances now, and change between light and dark.

![The menu behind the three dots of one instance](images/instance-menu.png)

HassFleet checks instances every two minutes unless you change that under
**Settings › General**. **Check now** asks Home
Assistant to look for new versions; they can take a minute to appear. On a
phone, **Check now** on an instance's own page is in its ⋮ menu.

### Install updates

1. Select the instance, or open **Updates** in the side menu.
2. Untick what you do not want.
3. Leave **Back up first** on. A backup is made first where the update
   supports it.
4. Choose **Update selected**, then **Update**.

Updates to Home Assistant itself or its operating system restart it.

Items under **Install on the device itself** cannot be installed by Home
Assistant. **Skip this** (or **Skip these**) hides them until a newer version
comes out.

On Home Assistant Container, you update Home Assistant itself by pulling a new
image on that machine, not from HassFleet.

The result appears in **Activity**. If HassFleet hears nothing for 24 minutes,
it says so; check the instance.

With homes of more than one customer, **Overview**, **Updates**, **Repairs**
and **Activity** have a list to show one customer at a time. The choice stays
while you move between these pages, until you sign out or reload.

### What a home's owner can switch off

In the connector's own configuration the owner of a home can switch off single
actions. All are allowed unless switched off, and HassFleet cannot switch them
on again. It greys out or hides what is off and says so.

| App option | Docker connector | When off |
|---|---|---|
| **Allow restart and reboot** | `HASSFLEET_ALLOW_RESTART: "false"` | No restart, safe mode or reboot |
| **Allow installing updates** | `HASSFLEET_ALLOW_UPDATES: "false"` | No installing or skipping of updates |
| **Allow notifications** | `HASSFLEET_ALLOW_NOTIFY: "false"` | No messages through its notify services |
| **Allow making backups** | `HASSFLEET_ALLOW_BACKUP: "false"` | No **Back up now**, and no backup before an update |

This needs the connector of this version. A direct connection has no connector,
so there is nothing to switch off there.

### Links that a home reports

The addresses of a home's Home Assistant, of its devices and of release notes
come from the home itself. HassFleet shows where such a link leads. It asks
first when the address is not one your team typed in, not on a local network
and not at Home Assistant Cloud, and when something about it is unusual. What
you agree to is remembered in that browser.

### Other information

**Repairs** lists open repairs; choose one to see what Home Assistant logged.
The instance page also shows **Health**, **Trends** (7 days, 30 days, 1 year),
**Log**, **System**, **Connection** and **Activity**. Disk and memory numbers
come only from the Home Assistant app connector on Home Assistant OS and
Supervised, so you will not see them with a direct or Docker connection.

## Restarts

1. Open the instance and choose **Restart…**.
2. Choose **Restart Home Assistant**, **Restart in safe mode** (without custom
   integrations and themes) or **Reboot the machine** (only Home Assistant OS
   and Supervised).
3. Confirm with **Restart**, **Restart in safe mode** or **Reboot**.

Home Assistant checks its configuration first. Automations stop while it
restarts. In the test run it was back after 63 seconds. HassFleet waits and
reports in **Activity**. It gives up after 5 minutes (10 for a reboot) and
says so there.

While Home Assistant is starting or stopping, the instance shows **Not running
yet**. HassFleet does not compare anything with what it reads then, so a restart
does not send false alerts about updates, backups or batteries, and it reports
the restart as done only when Home Assistant is running. If it answers but is
still not running after 5 minutes (10 for a reboot), you get **Answers, but
still not running**. A very slow start, such as a long database upgrade, can
cause that. Connector instances need the connector from the same build.

To restart several, use the restart button at the top of **Fleet** and choose
the kind. **Nothing is ticked at first.** Search or choose a customer, tick the
homes (**Tick all shown** ticks the ones listed), and choose **Next**. A second
step names the customers and homes before anything happens. A ticked home that
your search hides is left out. One pass takes at most 200 homes. If one does
not come back, HassFleet stops there. **Back up now** for several homes works
the same way.

![The choice between a normal restart and safe mode for several instances](images/restart.png)

A restart button is greyed out while the instance is offline, updating,
already restarting or busy with a backup. A restart cuts off a backup copy that
HassFleet is making; the window warns you.

## Backups and backup copies

A **backup** is made by Home Assistant and stored where Home Assistant stores
it. A **copy** is a second file that HassFleet keeps, so you still have it when
the instance's disk fails.

Making backups needs Home Assistant 2025.1 or newer.

### Back up now

1. Open the instance and choose **Back up now…**.
2. Choose one:
   - **Like the automatic backups**: same contents, places and encryption key
     as set in Home Assistant. If it fails, set up automatic backups in Home
     Assistant first.
   - **Home Assistant only**: settings and history, without apps and media.
3. Optional: tick **Also keep a copy in HassFleet**.
4. Choose **Back up**.

![The backup window with the two kinds of backup](images/backup-now.png)

The backup button at the top of **Fleet** does several instances, one at a
time. Every instance that can make a backup is already ticked.

### Keep copies of every new backup

1. A connector has to allow it. App: switch on **Allow backup copies** in its
   **Configuration** tab and restart it. Docker:
   `HASSFLEET_BACKUP_COPIES: "true"` (see above), followed by
   `docker compose up -d`. A direct connection needs nothing.
2. On the instance page, in the **Backups** card, switch on **Copy every new
   backup to HassFleet**.
3. Read the confirmation and choose **Keep copies**.

HassFleet starts with the newest backup.

![An instance page; the Backups card on the right has the copy switch and the download button](images/instance.png)

- To get a copy, choose the download button next to it (needs **Manage**) and
  [confirm it's you](#confirm-its-you).
- HassFleet has no button to put a backup back into Home Assistant. You
  download the copy and restore it with Home Assistant's own tools. That was
  not tried.
- **Keep the encryption key** of each instance. HassFleet cannot open an
  encrypted backup.
- HassFleet checks each copy when it is made and again every week, and shows
  **Damaged** if something is wrong. It cannot look inside encrypted parts, so
  try a restore now and then.

### How much space copies use

Set **Copies to keep per instance** under **Settings › Backups** (3 by
default) and choose **Save**. The newest automatic copy is always kept, so
there can be one more. When there are too many, a copy that a newer one made
within 20 hours replaces goes first, so that many backups in a row do not push
out those of the days before. Lowering the number deletes copies right away,
after you confirm.

There is no button to delete a single copy. Switching copies off keeps the
copies you have. Removing the instance deletes them.

HassFleet leaves 1 GB of its disk free and refuses a copy that would use it.

Under **Settings › Backups** you also set the most space the copies of one
instance may take (100 GB by default) and those of one customer's instances
together (500 GB). A copy that would go over is not made, and **Activity** says
so. Copies that are there stay.

**Only keep encrypted copies** refuses backups that are not encrypted. An
instance without an encryption key for its backups then gets no copies. Copies
that are there stay.

### Confirm it's you

HassFleet asks for your **Password** and a **Code from your authenticator
app**, or a passkey, before you:

- download a backup copy or export a customer's data, remove an instance that
  has copies or trends, or delete these when moving it;
- invite someone with **Manage**, with **All customers** or as admin, change another person's role or
  rights, or remove or disable a person;
- lower the number of copies to keep, for everyone or for one customer;
- change a customer's sign-in group, level or alert addresses, or remove a
  customer;
- change the connector address (after setup), the domain for opening homes, or
  where notifications go;
- revoke a connection key, or switch **Require HTTPS** on or off.

With an account that signs in only through single sign-on, sign in at the
provider again and then do the step once more. A confirmation counts for 5
minutes, on that device only. Making a reset link or an admin always asks for
password and code.

![The Backups settings: number of copies, space used, free space and HassFleet's own backup](images/settings-backups.png)

## HassFleet's own backup and restore

This is a different thing: a backup of HassFleet itself (instances, people,
settings, branding, activity, history and keys). Backup copies of your instances are
**not** in it. Make a new one after you add instances or people.

### Download

1. Go to **Settings › Backups**.
2. Under **HassFleet's own backup**, enter **Password for the backup** (at
   least 10 characters) and **Repeat password**.
3. Choose **Download**.
4. Confirm with your **Password** and a **Code from your authenticator app**,
   and choose **Download**.

The file name ends in `.hfbackup`. Keep the file and its password somewhere
other than the HassFleet computer. Without the password nobody can open it.

### Restore (not tried)

1. Switch the old HassFleet off.
2. Start a new, empty HassFleet of the same version or newer.
3. On the welcome screen choose **Restore a backup**.
4. Enter the **Setup code** from the log, choose the **Backup file**, enter
   the **Password of the backup** and choose **Restore**.
5. Choose **Log in** and use your old account.

Connectors dial the address that was in their connection key. If that address
now leads to the new computer, they come back by themselves. If it does not,
give each connector a new key.

## People, customers and rights

### Rights

| Level | Can |
|---|---|
| **View** | See status, updates, repairs, the log and activity |
| **Update** | Also install and skip updates, check now, make backups, and restart or reboot |
| **Manage** | Also rename, replace the token, make connection keys, remove, keep, switch on and download backup copies, and open through HassFleet. Given on a whole customer, it also lets the person add instances to that customer |
| **Admin** | Everything, including people, customers and settings |

**View** includes Home Assistant's errors and logs. HassFleet hides what looks
like a password, token or key in them, and in failure reasons, before anyone
sees it. It goes by the shape of the text, so it cannot find every secret.

People who are not admins can add at most 100 instances to one customer, 25 of
them direct connections. An admin changes both under **Settings ›
General**. With 0 direct connections, only admins add them or change their
address.

Changing the URL of a direct connection also needs the right to add instances
to its customer. If HassFleet sends its notifications through an instance, only an
admin can connect that instance somewhere else.

Note that the invite window describes **Update** only as installing updates and
checking. It also allows restarting and backing up.

People see only the instances they have a level for.

**All customers** is a level on every customer there is and will be, without
making the person an admin. Homes without a customer are not part of it.

The **same name** can be used for homes of different customers. Where homes are
listed together, the customer is shown with a name that is used twice.

The table and the steps above and below are about your own people (**admin**
and **user** accounts). Your customers' people get **customer** accounts.

### Customers

A customer is a set of instances, such as *Family* or *Jansen BV* (HassFleet
0.14 and older called it a group). An instance belongs to at most one.

For each customer an admin can set:

- **External ID**: what another system of yours calls this customer.
- **Sign-in group** and **level**: for single sign-on, the group at your
  identity provider whose members are this customer's people. It must differ
  from every other customer's and from the admin group. See
  [Single sign-on](single-sign-on.md).
- **Let their people open their homes**: the customer's own people may open
  their Home Assistant through HassFleet. The connector there must still allow it, opening must be
  switched on for the instance, and Home Assistant still asks for its login.
- **Alert e-mails**: these addresses get the offline, back online and backup
  alerts of this customer's instances, and nothing about other instances. It
  uses the mail server under [Notifications](#notifications), which must be
  switched on. You can leave out either kind.
- **Rules for this customer**: the offline time, the backup warning, the number
  of backup copies per home, the time zone (for the days in the history and the
  dates in the weekly summary) and what your team is told of these homes. An
  empty field does as for everyone. Sign-in and account alerts always follow
  **Settings › Notifications**. The weekly summary is still sent at one moment,
  in the time zone of the fleet.

### Export or erase a customer

On the customer's page, ⋮ › **Export data** downloads a ZIP file with its
settings, people (without passwords or keys), homes, history, the activity as
the customer reads it, and the list of backup copies; optionally the copies
themselves. Only what is from the time the homes were theirs is in it. A home
that has left the customer is listed under the name it had then.

⋮ › **Remove customer** with **Also remove its homes, backup copies, history and
activity** deletes these too, including what was kept from before of homes that
are elsewhere by now. The security log (`security.log`), backups of HassFleet
that you downloaded before and mails that were sent are not changed. Home
Assistant itself and its own backups are not touched.

### Customer accounts

A customer account belongs to one customer, at **view** or **update**. Make one
with an invite link for that customer, or change an existing person's role.

| | View | Update |
|---|---|---|
| See the customer's instances: status, updates, repairs, trends, backups and activity | yes | yes |
| Check now, install and skip updates, make a backup | no | yes |
| Open Home Assistant through HassFleet, when the customer has **Let their people open their homes** ticked | yes | yes |
| Change their own password, two-factor, passkeys and sessions | yes | yes |

They cannot do anything else: no settings, people, restarts, logs, keys, tokens
or downloads of backup copies, and no adding, renaming, moving or removing.

What they are told:

- Staff are shown as **IT team**. No network addresses, no direct or internal
  URLs, and nothing about connection keys or tokens.
- Activity and trends only of the time the instance has been theirs. Lines
  recorded before HassFleet kept the customer with them are not shown. For
  instances that were in a group before the update, their time starts at the
  update.

**Moving an instance** to another customer, or out of one, ends a connection
key that was not used yet, closes what people have open through HassFleet and
removes the old customer's access at once. Rights given to your own staff on
the instance itself are removed, also in open invite links.

The activity, trends and backup copies from before stay with the old customer:
your staff see them only with rights on that customer (admins always do). The
move asks whether to keep or delete the trends and copies. HassFleet does not
know of moves made before this update; after those, staff of the new customer
can still see what is from before.

**Removing a customer** also removes its customer accounts and open invite
links. Its instances stay, without a customer, unless you choose to erase them
(see above). One whose name a home without a customer already has gets the
customer's name added.

An older HassFleet reads a customer account as a user with rights on that one
group, and then shows it more than described here.

### Invite a person

1. Go to **Settings › People** and choose **Invite person**.

   ![The People settings with the Invite person and Add group buttons](images/settings-people.png)

2. Choose **User** or **Admin**. For a user, choose a level per customer or per
   instance.

   ![The invite window with the choice between User and Admin and a level per instance](images/invite.png)

3. Choose **Make invite link**. For an admin, also enter your password and a
   code.
4. Copy the link and send it to the person through a channel you trust.
   Anyone who has the link can use it. It works once, for 48 hours.

The link closes after 5 tries with a username that is already taken; make a
new one then.

The link starts with the address you were using. A link with `10.1.0.8` only
works on your local network.

The person then:

1. Opens the link, fills in **Username**, **Password** and **Repeat
   password**, and chooses **Continue**.

   ![The Join HassFleet screen for an invited person](images/invite-accept.png)

2. Scans the QR code with an authenticator app, enters the code and chooses
   **Verify**.

   ![The screen for setting up the authenticator app, with a demo QR code](images/two-factor.png)

3. Saves the recovery codes, ticks **I have saved these codes** and chooses
   **Continue**.

At first sign-in they see **What's new**; after **Close** they see only their
instances.

![A member's Fleet page, showing only the one instance they were given](images/member-fleet.png)

### Change or remove a person

- **Rights** next to the name changes their level.
- ⋮ › **Reset sign-in** makes a link to set a new password and authenticator.
  Use it for a forgotten password or lost phone. They are logged out as soon as
  you make the link.
- ⋮ › **Sign out their sessions** logs them out everywhere. They can sign in
  again.
- ⋮ › **Disable account** logs them out and keeps them out until you choose
  **Enable account**. Their rights and sign-in details are kept.
- ⋮ › **Remove** logs them out and deletes the account.
- **Withdraw** under **Open invite links** cancels a link.

**Have a second admin, or keep your password very safe.** Only another admin
can reset a password. There is no reset from the command line.

## Notifications

Go to **Settings › Notifications**. Sending was **not tried**, so use **Send
test**.

![The notification settings: what to report, Home Assistant, e-mail and weekly summary](images/settings-notifications.png)

1. Under **Notify me when**, tick what you want to hear about. All are on at
   first except **New updates are available**.
2. **Offline for at least (minutes)** is 5 by default.
3. Turn on one or both:
   - **Send through Home Assistant**: choose an **Instance** and a **Notify
     service** (for example `notify.mobile_app_…` for your phone).
   - **Send by e-mail**: fill in **Mail server**, **Port**, **Encryption**,
     **Username**, **Password**, **From** and **To**.
4. Choose **Send test** and check that the message arrives.
5. Optional: tick **Send a summary every week** and pick **Day** and **Time**.
6. Choose **Save**.

The **Time zone** of the weekly summary and the **Address of HassFleet in
e-mails** are fields under **Weekly summary**. Saving no longer changes them to
those of the browser you happen to use.

**Encryption: None** to a mail server on another computer is only accepted when
you also tick **Send without encryption to this server anyway**, and never with
a username. A server that was saved like that before keeps sending.

**Your team's messages name the homes of all customers**, so the home they are
sent through cannot belong to a customer. The weekly summary lists homes per
customer and goes only to you. If the home chosen before an update belongs to a
customer, nothing is sent through it, and you can still save the other settings
until you choose another.

If HassFleet itself is off, you get no messages. E-mail does not arrive while
HassFleet cannot reach your mail server, and messages through Home Assistant do
not arrive while it cannot reach that instance.

## Settings

![The Settings page](images/settings.png)

| Section | What is there |
|---|---|
| **People** | Invitations, rights, customers |
| **Notifications** | See above |
| **General** | Check interval, backup warning, how many homes staff can add |
| **Connectors** | Connector address |
| **Remote access** | Opening Home Assistant through HassFleet |
| **Backups** | Backup copies and HassFleet's own backup |
| **Branding** | Your own name, logo, colours, sign-in page and support contact |
| **Appearance** | Light, dark or follow your system (saved in this browser) |
| **Security** | Your own sign-in |
| **About** | Version and release notes |

Only admins see **People**, **Notifications**, **General**, **Connectors**,
**Remote access**, **Backups** and **Branding**. Each page has its own **Save**.

### General

- **Check every (seconds)**: 120 by default, from 30 to 3600.
- **Warn when the last backup is older than (days)**: 7 by default.
- **Homes staff can add per customer** and **Of those, direct connections**:
  100 and 25 by default. Admins are not held to these.

### Connectors

- **Domain or IP address for connectors**: used in **new** connection keys.
  Existing connectors keep the address they were given. If the old address
  stops working, give them a new key.

A home's ⋮ › **Revoke connection key** disconnects its connector and ends its
token and any unused key. Make a new connection key to connect it again. Use it
when a key or token may have been copied. **Activity** warns when one token is
used from a second address while the first is still connected; a home whose
internet address just changed can cause that too.

### Open Home Assistant through HassFleet

This lets people with **Manage**, and a customer's own people when you allow
that, open an instance's own Home Assistant through HassFleet. It works only
with a connector and needs:

1. A **separate domain**, used for nothing else, such as `example-homes.net`,
   a DNS record for `*.example-homes.net`, and
   a reverse proxy with a wildcard certificate that sends those names to the
   dashboard. The proxy must allow large and slow uploads for them; see
   [Reverse proxy and trusted proxies](#reverse-proxy-and-trusted-proxies).
   Enter the domain under **Domain for homes**, choose **Save**, then **Test**.
   The dashboard itself needs a name on another domain, for example
   `hassfleet.example.com`. A name under the dashboard's own domain, such as
   `ha.example.com` next to `hassfleet.example.com`, is refused: the pages of
   a home could set cookies for the dashboard and your other sites there. A
   domain that was set before keeps working, with a warning.
2. The owner's permission in the connector: **Allow opening from HassFleet** in
   the app's **Configuration** tab, or `HASSFLEET_ALLOW_OPENING: "true"` for
   Docker.
3. The switch in the **Open through HassFleet** card on the instance page.
4. For a customer's own people: on the customer's page, tick **Let their people
   open their homes**, and **Save**. They then open it from **My homes** and
   sign in with their Home Assistant login. Without this they read *You may not
   open this home.*

All homes are below the same domain. Their pages cannot read each other, but a
page can set a cookie for the whole domain, which the browser then sends to
every home. Use a domain for this that nothing else uses (ideally listed on the
[Public Suffix List](https://publicsuffix.org), which stops such cookies in the
browser). **Remove cookies set for the whole domain** (**Settings ›
Remote access**, off by default) makes HassFleet tell the browser to forget them;
leave it off when a sign-in service in front of HassFleet keeps its cookie on
that same domain. New addresses of a customer's homes end in four random
characters.

The card shows who has it open, and **Activity** says it was opened, once Home
Assistant has had their first request. When the connector refuses to open it,
for example because of `trusted_networks`, neither happens.

What people do there, including their Home Assistant login, passes through
HassFleet. See
[the README](../README.md#open-home-assistant-through-hassfleet) for the
details and cautions.

### Branding

**Settings › Branding** puts your own name on this install, for everyone who
uses it. There is one branding for all customers.

- **Name**: at most 40 characters. Empty means HassFleet.
- **Logo**: a PNG or JPEG picture, at least 32 pixels wide and high. A large one
  is made smaller by your browser, and HassFleet keeps only the picture itself.
  SVG is not taken. The logo is also the icon of the browser tab. If it already
  says your name, untick **Show the name beside the logo**.
- **Colours**, each written as `#1a73e8`. **Standard** empties a field.
  - **Main colour**: buttons and links. Empty means HassFleet's blue.
  - **Header colour**: the header bar and the panel of the sign-in page. Empty
    means it follows the main colour.
  - **Highlight colour**: badges, initials and selected marks. Empty means they
    follow the main colour.

  Black or white text is chosen for each, and a darker or lighter shade where
  that is needed to read or see something; the page says which. In dark mode a
  header colour that is not dark is shown as a dark shade of it. The status
  colours of a home (green, amber, red, and blue for updates) never change.
- **Headline** and **Welcome line**: the words on the sign-in page, at most 60
  and 160 characters. Empty means *Your homes, looked after.* and *See that
  everything is running, and ask us when it is not.* A phone shows neither.
- **Support contact**: a name, phone number and e-mail address. Customers see
  them under **Need a hand?** on **My homes**.
- **Show support contact on the sign-in page**: on unless you switch it off.

The preview shows light and dark before you choose **Save**. **Reset to
default** brings back HassFleet's own look.

Your name, logo, colours, headline and welcome line are on the sign-in page, so
anyone who can reach the dashboard sees them. So is the support contact, unless
you switch that off. The same page is used for first-run setup, the two-factor
code, invite and reset links, and errors.

The name and logo are also used in setup, invite and reset pages, the header,
e-mails and the weekly summary (the logo only in the summary; alerts are plain
text), and the name in notifications through Home Assistant. Authenticator apps
and passkeys show the name they were set up with: earlier ones still say what
they said.

These keep the name HassFleet: the **HassFleet Connector** app in Home
Assistant and its options, the **About** page and release notes, the file name
of HassFleet's own backup, the certificate on the connector port, and the
server log.

Branding is kept in `brand.json` in the data folder, is part of HassFleet's own
backup, and each change is listed in **Activity**. An older HassFleet ignores
the file; a backup you make with that older one does not contain it.

## Security

![The Security settings](images/settings-security.png)

- Every account needs a password and an authenticator app.
- You get 10 recovery codes; each works once. **New recovery codes** replaces
  them.
- **Replace authenticator** moves you to a new phone or app.
- **Change password** logs out your other sessions and disconnects
  [single sign-on](single-sign-on.md).
- **Log out other sessions** appears when you are signed in more than once.
  **Sign out everywhere** logs out this device too.
- You are logged out after 30 minutes without activity, and after 12 hours at
  most.
- After too many wrong passwords or codes, wait 15 minutes. Others guessing at
  your account do not keep you out: an address you signed in from before is not
  held back by them, and a new one still gets 3 tries (100 from all addresses
  together). A password reset makes HassFleet forget your earlier addresses.
- **Activity** shows who did what and from which address.

### Security log

**Activity** keeps a limited number of lines. Sign-in problems and changes to
accounts, rights, settings and keys are also added to `security.log` in the data
folder. HassFleet never edits it; it starts a new file at 8 MB and keeps 20 of
them. Admins get all of it with **Activity** › **Download security log**. It is
not part of HassFleet's own backup, so copy the file elsewhere if you need it
to outlive the machine.

### Require HTTPS

Off by default. Switch it on under **Settings › Security**, over `https://`.
The dashboard then refuses plain HTTP, except on `localhost`; connectors are not
affected. A reverse proxy must send `X-Forwarded-Proto: https`.

`HASSFLEET_REQUIRE_HTTPS=true` or `false` sets it from the server instead. If
you are locked out, set it to `false` and recreate the container.

### Passkeys (not tried)

A passkey (fingerprint, face, device PIN or security key) can replace password
and code. It needs HassFleet to be opened over **HTTPS with a name**, not an IP
address. Then choose **Add passkey** under **Settings › Security**.

### Keep it safe

- Do not forward port 8080 to the internet without HTTPS in front of it.
  Without HTTPS, passwords travel unencrypted.
- The data folder holds the keys and tokens. Protect it and any copy of it.

### The encryption key outside the data folder

Stored tokens and secrets are encrypted with `secret.key` in the data folder.
To keep a copy of that folder from holding the key too, move the key and name
its new place in `HASSFLEET_SECRET_KEY_FILE`, for example a Docker secret.

1. Copy `secret.key` from the data folder to the new place. Keep a copy of it
   somewhere safe: without it every token and authenticator is lost.
2. Set `HASSFLEET_SECRET_KEY_FILE` to that file and recreate the container. It
   does not start when the file is missing or holds another key.
3. Remove `secret.key` from the data folder.

HassFleet's own backup still holds the key, under the backup's password. Before
going back to 0.16.0 or older, put `secret.key` back in the data folder.

## Reverse proxy and trusted proxies

A reverse proxy gives you HTTPS and a name. The connector part was tried with
Dunree, and opening Home Assistant with nginx, both with test certificates and
not with a real internet connection.

1. Point the proxy at the dashboard, port 8080. It should pass
   `X-Forwarded-For` and `X-Forwarded-Proto`.
2. For the connectors, set the connector address to `https://` and the
   dashboard's name. They then use this same rule, and need no other port. The
   proxy passes their WebSocket on but cannot read it. The dashboard port takes
   connectors this way whatever address is set. If your proxy blocks bots, let
   `HassFleet-Connector` through.
3. Tell HassFleet the proxy's IP address: set the environment variable
   `HASSFLEET_TRUSTED_PROXIES` (more than one: separate with commas) and
   recreate the container.
4. Sign in through the proxy and look at your address in **Activity**. It
   should be your own device, not the proxy. If it shows the proxy, the address
   in the variable is wrong; use the one Activity shows.

Without this setting, everyone shares one sign-in limit: one person's wrong
passwords can lock the others out. HassFleet tells admins on the Overview when
requests arrive through a proxy that is not listed. List only the proxy, because a listed
address can claim to be anyone.

To [open Home Assistant through HassFleet](#open-home-assistant-through-hassfleet),
the proxy also sends `*.example-homes.net` to port 8080, and for those names it
must:

- pass on the host name, `X-Forwarded-Proto` and WebSockets;
- **allow requests of any size.** A backup uploaded in an opened Home Assistant
  is one request as big as the backup, many MB or several GB;
- allow it time: the upload can be slow, and Home Assistant may take long to
  answer.

A proxy that does the first but keeps its usual limits refuses such an upload,
often with error 413.

### nginx example

One server block for both names. It goes in nginx's `http` part, such as a file
in `conf.d`. The certificate must cover `hassfleet.example.com` and
`*.example-homes.net`; put your HassFleet machine's address in `proxy_pass`.

```nginx
map $http_upgrade $connection_upgrade {
    default upgrade;
    ''      close;
}

server {
    listen 443 ssl;
    server_name hassfleet.example.com *.example-homes.net;
    ssl_certificate     /etc/nginx/certs/fullchain.pem;
    ssl_certificate_key /etc/nginx/certs/privkey.pem;

    client_max_body_size    0;    # no limit: a backup can be several GB
    proxy_request_buffering off;  # pass an upload on, do not store it first
    proxy_read_timeout      1h;
    proxy_send_timeout      1h;

    location / {
        proxy_pass http://192.168.1.10:8080;
        proxy_http_version 1.1;
        proxy_set_header Host              $host;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header Upgrade           $http_upgrade;
        proxy_set_header Connection        $connection_upgrade;
    }
}
```

## Cloudflare

Not tried. You can keep DNS at Cloudflare and use your own reverse proxy:

- **Connectors through your web proxy** (`https://` address): DNS only or the
  orange cloud both work. Connectors run their own encryption inside, so
  Cloudflare cannot read them.
- **Connectors on port 7443:** a **DNS only** record and a router forward of
  TCP 7443. Cloudflare's proxy does not carry that port.
- **Dashboard with the orange cloud:** Cloudflare sees what people send,
  passwords included. Uploads over 100 MB fail. The free certificate does not
  cover `*.example-homes.net`, so opening instances through HassFleet needs a paid
  certificate, and the 100 MB limit then also stops larger backups uploaded in
  an opened Home Assistant. Add Cloudflare's
  [address ranges](https://www.cloudflare.com/ips/) to
  `HASSFLEET_TRUSTED_PROXIES` next to your proxy's, or everyone who signs in
  shows a Cloudflare address.

## Troubleshooting

The HassFleet log is the first place to look: `docker logs hassfleet`.

| Problem | What to do |
|---|---|
| **the setup code is not right** | Use the newest code in the log. It changes at every restart. |
| Code from the authenticator is refused | Check that the clocks of your phone and the server are right. Wait for the next code. |
| Lost your phone | Use **Use a recovery code**, or ask an admin for **Reset sign-in**. |
| Too many attempts | Wait 15 minutes. |
| **Not running yet** stays on an instance | Home Assistant answers but has not finished starting, or is stopping. If it lasts, check that Home Assistant itself. No alert is sent for it, except after a restart from HassFleet. |
| Logged out unexpectedly | 30 minutes without activity, 12 hours, or HassFleet restarted. |
| Direct connection: **Could not connect:** or **could not reach Home Assistant** | An admin sees the reason after **Could not connect:**; the log has it too. Check the URL from the HassFleet computer. A self-signed HTTPS certificate is not accepted. |
| Direct connection: the address redirects | Use the address your browser ends up on, often `https://`. |
| Token refused as not an administrator | Create the token while logged in as an administrator. |
| Docker: image not found or pull denied | Use `image: ghcr.io/thetractorhacker/hassfleet-connector:latest` and check the machine can reach `ghcr.io`. |
| Instance stays **Waiting for connector** | Read the app's **Log** tab, or run `docker compose logs` on that machine. Check the key is complete, the address is right and reachable (port 7443, or 443 for a `https://` address). |
| Connector says **connection key rejected** | Make a new one: ⋮ › **New connection key**. App: paste it in **Configuration** and restart. Docker: put it in `HASSFLEET_KEY` and run `docker compose up -d`. |
| Instance **Offline** | Check the machine and its network. For a connector, check its app or container is running. |
| Copy fails: **copying backups is switched off** | App: switch on **Allow backup copies** and restart it. Docker: set `HASSFLEET_BACKUP_COPIES: "true"` and run `docker compose up -d`. |
| Uploading a backup in an opened Home Assistant fails, for example with error 413 | The reverse proxy limits the size of a request. Lift the limit for `*.example-homes.net`; see [nginx example](#nginx-example). |
| Copy fails: **not enough room** | Free disk space, or keep fewer copies. |
| Backup fails: no place to store backups | Set up backups in Home Assistant (Settings › System › Backups). |
| **Update selected** or **Restart…** is greyed out | The instance is offline, updating, restarting or busy with a backup. **Update selected** is also greyed out when nothing is ticked. |
| **Press Ctrl+C to copy the selected text** | The browser did not allow copying; press Ctrl+C. |
