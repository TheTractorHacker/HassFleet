# Changelog

## 0.17.2

A home moved to another customer while something is under way: its new customer no longer reads how it went. **Nothing changes in the connector**: the ones you have keep working, and updating them only keeps the version numbers the same.

- Backups, backup copies and restarts, also the ones waiting their turn, now stay with the customer they were asked for, like installing updates does: their lines in **Activity**, their errors and how they ended on the home. So do skipping, checking for updates, replacing the token and accepting the Marketplace warning. Admins see everything, and the earlier customer keeps its lines.
- Why the last backup failed, which Home Assistant tells without saying when, is not shown to the new customer when it may be from before the move. That also holds while Home Assistant is still busy with a backup HassFleet stopped waiting for. HassFleet now keeps when it happened, so that a restart of HassFleet does not hide it from the customer it belongs to. Right after this update, an earlier reason is not shown to a customer, or to staff of one customer, for a home that has not been with them from the start.
- A backup failure that may be another customer's, such as one first seen after a home moved away and back, is in **Activity** for those who may see every customer only.

**Going back to 0.17.1** works on the same data. A HassFleet backup made by 0.17.2 cannot be restored on 0.17.1, so download one before you update, and 0.17.1 shows a moved home's new customer the earlier backup failure again.

## 0.17.1

Why an update did not install, and Home Assistant's Marketplace warning. **Update the connectors to 0.17.1** for both. Older connectors keep working.

- When an update fails, the home's page, **Updates**, the overview and **Activity** show the reason Home Assistant gave, per update, and the run ends at once instead of waiting. One that fails does not stop the others. A direct connection needs no connector for this; of Home Assistant's own words it shows only the Marketplace warning message, and the rest is in the HassFleet log.
- Home Assistant 2026.11 and newer install nothing from their Marketplace until its warning is accepted, per user, so accepting it in your own Home Assistant does not help the connector app. HassFleet says which homes wait for it, and people who may install updates there can read the warning and accept it, on one home or on several they tick, after confirming it's them. It is never accepted by itself, and it is recorded in Activity and the security log. With the connector app it is accepted for the **Supervisor** user, which other add-ons share; we found no way in Home Assistant to take it back.
- New connector operation for that (`marketplace_accept`), refused when the owner switched **Allow installing updates** off. It is offered for Home Assistant 2026.11 and 2026.12, whose warning HassFleet shows; newer versions are accepted in Home Assistant itself until HassFleet knows theirs.

## 0.17.0

Security fixes, customers kept further apart, progress while work goes on and a tidier look. Older connectors keep working. **Update the connectors to 0.17.0** for percentages and for switching actions off.

Read **Going back to 0.16.0** at the end before you update. Download HassFleet's own backup first (**Settings › Backups**): one made by 0.17.0 cannot be restored on 0.16.0.

Progress while work goes on:

- While updates install, the home is read every few seconds and a bar shows how far it is, and how many of several updates are in. Also for updates started in Home Assistant itself. A percentage is shown when Home Assistant gives one; through a connector that needs connector 0.17.0, and with an older one the bar moves without a number.
- Restarting, backing up and copying move in their own way, and stand still when the device asks for less motion.
- How an update, restart, backup or copy ended is shown on the home for five minutes. An update that is missing is called failed after 40 seconds with nothing installing.
- A customer's own page no longer says that updates can be installed in a home where they are being installed.
- **Install**, **Restart** and **Back up now** say at once that they are asking the home. Screen readers are told when work starts, gets on and ends.

The dashboard:

- The standard header is now a darker blue with white text (light mode). A header or main colour of your own still applies.
- An uploaded logo now lies directly on the header and the sign-in page, larger and without a white box; it gets a box only where it would not be seen. Fully transparent margins around it are left out when it is shown, also in the weekly summary. The picture you uploaded is kept as it is.
- **Settings › Branding** is laid out anew: the preview stays beside the settings and switches between light and dark, the logo has **Replace** and **Remove**, and **Save** stays at the bottom of the screen.
- With a white or very light header, and with a highlight colour that would not be seen on the page, another colour is used there so that marks stay visible; **Branding** says so.
- Pages with one column are in the middle of the screen. Links light up instead of being underlined when the pointer is on them, and the line under each home on a customer's card is gone.
- Names, addresses, numbers and most other fields of settings and dialogs are marked so that password managers leave them alone.

Signing in and security:

- Wrong passwords by strangers no longer keep you out. After 10 wrong passwords for an account in 15 minutes, a new address still gets 3 tries, up to 100 from all addresses together, and an address the account signed in from before is not held back by them. The last 8 such addresses are kept with the account, also over a restart. The code step is counted apart.
- Admins are told when requests arrive through a proxy that is not in `HASSFLEET_TRUSTED_PROXIES`.
- New option **Require HTTPS** (**Settings › Security**, or `HASSFLEET_REQUIRE_HTTPS`), **off by default**. It can only be switched on over HTTPS. A browser on a connection that is not encrypted now says so.
- **Confirm it's you** is now also asked for: inviting with manage rights; changing another person's role or rights and removing a person; a customer's sign-in group, level and alert addresses; removing a customer; lowering the number of backup copies to keep, for everyone or for one customer; changing the connector address after setup; the domain for opening homes; and where notifications go (also switching off sign-in problems). Accounts made by single sign-on through Dex cannot confirm (see 0.15.0), so those admins need an admin with a password for these.
- **Sign out everywhere** for yourself; admins can sign another person out, and **disable** and enable accounts. Making a reset link now logs the person out right away.
- An invite link closes after 5 tries with a username that is taken.
- New **security log**: sign-in problems, rights, settings and key changes are also written to `security.log` in the data folder, which HassFleet never edits (up to about 160 MB of older files are kept). Admins download it under **Activity**. It is not part of HassFleet's own backup. One person can make 100 such changes at once, then one every 10 seconds.
- Activity: when the lines about homes are full, the customer with the most loses the oldest first, so one customer with many homes no longer pushes out another's.
- **Revoke connection key** for a home. A warning is recorded when a connector's token is used from a second address while the first is still connected.
- New recovery codes are stored salted and slow to compute (argon2id). Existing codes keep working.
- The key that encrypts tokens can be kept outside the data folder with `HASSFLEET_SECRET_KEY_FILE`.

Building, releasing and running:

- The images now take in the fixes Alpine has published for its system packages (`apk upgrade`).
- The release workflow runs the tests first, and publishes nothing for a tag whose commit is not on `main` or that is released already. Every GitHub action and every image used to build is pinned to a commit or digest; Dependabot proposes newer ones.
- The Compose examples, the one **Add instance** shows included, now limit the container: no capabilities, no new privileges, a read-only file system and limits on memory and processes. Files you have keep working. To use the lines, the data folder must belong to root, as Docker makes it.
- The connector app's documentation says why it asks for the Supervisor's `homeassistant` role: for processor and memory use.
- The third-party notices list the libraries in the HassFleet manager too.

Customers kept further apart:

- **The team's notifications and weekly summary are never sent to a customer's home.** It can no longer be chosen under **Settings › Notifications** or moved to a customer while it is the one. **If the home chosen there belongs to a customer today, nothing is sent through Home Assistant after the update**: choose a home without a customer. The other notification settings can still be saved until you do. E-mail is not affected, and Activity and the settings page say so.
- The weekly summary lists homes per customer.
- Moving a home to another customer, or out of one, removes the rights given on that home itself, also in open invite links. The activity, history and backup copies from before stay with the old customer: your team sees them only with rights on it, and the move asks whether to keep or delete the history and copies. Moves made before this version are not known.
- Home names only need to be different within one customer. Where a name is shared, the customer is shown with it. Removing a customer adds its name to a home whose name is taken among the homes without one.
- A person on your team can get **All customers**, also those added later, without being an admin.
- Each customer can have its own offline time, backup warning, number of copies, time zone, team notifications and alert e-mail kinds (**Rules for this customer** on its page).
- **Export data** of one customer as a ZIP file, and on **Remove customer** an option to also remove its homes, copies, history and activity. The security log and backups of HassFleet downloaded before still hold some of it.
- New addresses for opening a customer's homes end in four random characters, so a number no longer tells that another home has the same name. Addresses that exist stay.
- New option **Remove cookies set for the whole domain** (**Settings › Remote access**), off by default, against one home's pages setting cookies that reach other homes. It cannot stop a page from setting them; a domain used for nothing else, ideally on the Public Suffix List, can.
- The security log download has a **customer** column.

Safer across customers and homes:

- **Restarting or backing up several homes starts with nothing ticked.** The list shows each home's customer and can be searched and filtered by customer, and a second step names the customers and homes before anything happens. A ticked home that the search hides is left out. One pass takes at most 200 homes.
- A customer filter on **Overview**, **Updates**, **Repairs** and **Activity**, and the customer's name in Activity, on the update and repair cards and in the update and restart questions.
- **Invite person** no longer preselects the first customer.
- Passwords, tokens and keys in Home Assistant's errors, logs and failure reasons are hidden before they are shown to anyone, also in lines stored before and in the security log download. This goes by the shape of the text and cannot find every secret.
- The domain for opening homes can no longer be set to a name on the same site as the dashboard, such as `ha.example.com` next to `hassfleet.example.com`: use a separate domain. **A domain like that which is already set keeps working**, with a warning under **Settings › Remote access**.
- Links that a home reports show where they lead, and HassFleet asks before opening one that is not expected or looks unusual.
- A new or changed direct connection can no longer point at the HassFleet computer itself or a link-local address. `HASSFLEET_ALLOW_LOCAL_DIRECT=true` allows it. Network addresses work as before, and connections saved before are not checked. People who are not admins can try 10 addresses in a row, then one every 10 seconds.
- The owner of a home can switch off restart and reboot, installing updates, notifications and making backups in the connector (**Allow restart and reboot** and so on, or `HASSFLEET_ALLOW_RESTART`, `HASSFLEET_ALLOW_UPDATES`, `HASSFLEET_ALLOW_NOTIFY`, `HASSFLEET_ALLOW_BACKUP` set to `false`). All are allowed unless switched off. Needs connector 0.17.0.
- **Settings › Connectors** is now three pages with one **Save** each: **General** (check interval, backup warning, limits), **Connectors** (the address) and **Remote access** (opening Home Assistant).
- The weekly summary's **Time zone** and the **Address of HassFleet in e-mails** are fields of their own. Saving notifications no longer takes them from the browser.
- E-mail without encryption to another machine now has to be ticked on purpose. A server saved like that before keeps sending.

Going back to 0.16.0:

- **What stays:** homes, customers and their people, rights on a customer or a home, branding and logo, backup copies, history and activity. Connectors updated to 0.17.0 keep working, and what their owner switched off stays refused; 0.16.0 only does not grey it out.
- **Lost as soon as someone signs in there, and not back when you return:** each customer's **Rules for this customer**, **All customers**, the note of which customer a moved home's past belongs to, **Require HTTPS**, the cookie option, the note that a direct address was checked, and the addresses each account signed in from. So backup copies may then be pruned to the number for everyone, people with **All customers** see no homes until you give them rights again, the new customer's staff see the past of homes moved before, and **Require HTTPS** stays off until you switch it on again.
- **Does not work there:** recovery codes made by 0.17.0 (they work again when you return), and HassFleet's own backup made by 0.17.0. Codes made before the update keep working.
- **With `HASSFLEET_SECRET_KEY_FILE`:** first copy the key back to `secret.key` in the data folder. Without it 0.16.0 makes a new key: nobody can sign in with a code, and no stored token can be read.
- **Not guarded there:** direct connections are not checked against local addresses; the team's notifications go to the chosen home even if it belongs to a customer; there is no security log, and none of the other fixes above.
- Disabled accounts stay locked for passwords and passkeys, but a disabled single sign-on account can be made anew by signing in, so switch it off at the provider too.


## 0.16.0

Security fixes and limits, a tidier dashboard and your own branding. Older connectors keep working.

- New **Settings › Branding** for admins: your own name, logo (PNG or JPEG), main colour (buttons and links), header colour (header bar and sign-in panel), highlight colour (badges, initials and selected marks), headline and welcome line of the sign-in page, and support contact, with a preview in light and dark and **Reset to default**. An empty header or highlight colour follows the main colour. A large picture is made smaller before it is sent. It is used when signing in, in setup, invite and reset pages, the header, the browser tab, e-mails, the weekly summary, and for authenticator apps and passkeys set up from then on. Text colours are worked out so that they stay readable; status colours never change. Customers see the support contact under **Need a hand?**. Each change is recorded as a security matter.
- **The support contact is now also shown on the sign-in page**, to anyone who can reach the dashboard. **Show support contact on the sign-in page** (**Settings › Branding**) switches that off.
- New sign-in screen: the brand on the left with a headline and a welcome line, the form on the right; on a phone a band with the logo and name, then the form. Setup, two-factor, invite and reset links and errors use the same layout.
- A long name no longer pushes the account button onto a second line of the header on a wide screen.
- Messages such as *Saved* are a line under the header (or under a dialog's title), so they no longer lie over buttons.
- Branding is kept in `brand.json` in the data folder and goes into HassFleet's own backup. An older HassFleet ignores the file and leaves it there.
- The connector app in Home Assistant, the About page and release notes keep the name HassFleet.
- The manager image now holds the licence file and third-party notices, as the connector image did.

- New colours: Home Assistant blue on a light grey (dark mode too), and a new icon to match. All colours are now set in one place.
- Drop-down lists are HassFleet's own: they match the rest, work with the keyboard, fit a phone and open upwards when there is no room below. Checkboxes, radio buttons, number and file fields and search boxes match too.
- Breadcrumbs sit right above the title; on a phone they are one link back. A home without a customer leads to **Without a customer**.
- On a phone the pages are in a bar at the bottom, and a home's buttons are laid out in rows, with **Check now** in the ⋮ menu. **Home Assistant address** and **Remove home** in the Connection card are in a ⋮ menu there.
- The ⋮ menu has one **Open Home Assistant** (through HassFleet when it can), and **Open at its own address** when both work.
- When HassFleet cannot be reached, a bar says so and since when the data on screen is; a list that did not load is no longer shown as empty.
- Dialogs keep the keyboard, hold the page behind still, close when you go to another page, and Enter sends them. A wrong password or code is shown in the dialog, without losing what you filled in.
- Fixes: the **with updates** number on the Overview now matches the Updates page and the number in the menu; no more card inside a card on Updates and Repairs; updates of an offline home say why they cannot be installed; a home that has not connected yet shows only how to connect it; one way of writing dates; page titles no longer move sideways between pages; setup keeps what you typed when the address is refused; and more small things.
- HassFleet's messages and activity lines now say **home** where they said instance. Lines recorded before stay as they were.
- The backup copies HassFleet holds of a home are listed, and can be downloaded, also while nothing is known of the home itself (offline since HassFleet started). The Backups card was empty then.

- Downloading a backup copy, and removing an instance that has backup copies or trends, now asks you to confirm it's you: password and code, a passkey, or for a single sign-on account signing in at the provider again. It counts for 5 minutes, for that session.
- New limits. Copies of one instance take at most 100 GB and those of one customer's instances together 500 GB (**Settings › Backups**); a copy that would go over is not made, and copies that are there stay. Staff who are not admins can add at most 100 instances per customer, 25 of them direct connections (**Settings › Connectors**).
- New option **Only keep encrypted copies** (**Settings › Backups**), off by default. Copies that are there stay.
- When more copies are there than HassFleet keeps, one that a newer copy made within 20 hours replaces goes first, so many backups in a row do not push out those of the days before.
- A crafted backup could make HassFleet run out of memory, at every start again, or keep it busy for a long time. The check now reads a limited number of files and listed parts and names at most 10 missing ones. A check that HassFleet did not survive three times is not tried again.
- What an instance sends is refused when it holds far more items than a real one.
- What happens by itself on one instance is recorded at most 60 lines at once and then one every 30 seconds (counted apart for offline and backup alerts, for status changes and for the rest), and Activity says when lines are left out. One notification holds at most 20 alerts of one instance and counts the others.

## 0.15.0

Customer accounts, single sign-on, a new dashboard and security fixes. Older connectors keep working.

- Groups are now called customers. A customer can have an external ID, a single sign-on group and level, **let their people open their homes** and alert e-mail addresses.
- Single sign-on through OpenID Connect, written for Authentik: groups at the provider make admins and customer accounts, existing accounts can be connected (with password and code; changing the password disconnects), and signing in with a password keeps working. HassFleet keeps at least one admin with a password. See [docs/single-sign-on.md](docs/single-sign-on.md).
- New role **customer**: an account for a customer's own people, at view or update on that customer only. It sees that customer's instances and may use only a fixed list of things; staff names, network addresses and the state of keys and tokens are left out of what it is sent. It reads activity and trends only of the time an instance has been its customer's; lines from before this update are not shown to it.
- Single sign-on: confirming a sensitive change needs the provider to say when the sign-in was (`auth_time`). Authentik does; **Dex does not**, so accounts made by single sign-on through Dex can no longer confirm such changes.
- Single sign-on: disconnecting, or connecting another identity in place of the old one, logs out the account's other sessions. Connecting that was started before a password change, reset or disconnect no longer completes, and switching single sign-on off or changing the issuer or client ID also stops sign-ins that are under way.
- Admins without a password are no longer shown an empty confirm dialog before the one that sends them to the provider.
- Alert addresses get the offline, back online and backup alerts of their own customer's instances, through the e-mail notification channel.
- Moving an instance to another customer ends an unused connection key and what is open of it through HassFleet. Removing a customer also removes its customer accounts and invite links.
- Instance views say whether the caller can open Home Assistant now, and if not, why.
- Opening through HassFleet: what the connector refuses (for example because of `trusted_networks`) is no longer listed under **Open now** or recorded as opened. Both now begin when Home Assistant gets the first request, not when the link is used. A request that was passed on but never answered still counts. Update the connector too, so that Home Assistant cannot pass its own answer off as the connector's refusal.
- The guides say that a reverse proxy must allow large uploads for opened homes, with an nginx example, and that a customer's own people need **Let their people open their homes**.
- Do not go back to an older HassFleet while customer accounts exist: it reads one as a user with rights on that group, and shows it more.

- Activity log: each person has their own share of it (2000 lines, 6000 for everyone together), so one person's repeated actions no longer push out what others did. Security matters (sign-in settings, rights, backup copy downloads, opening Home Assistant) have shares of their own of the same size, and within a share what is repeated most goes first, so nobody can push out their own record by repeating something. What happens by itself is shared out by instance. Actions that change nothing are not recorded.
- Updates can only be started for updates the instance lists, and not while HassFleet is already updating it.
- Lines are linked to instances and people by ID, never by name, so a renamed or reused name shows nothing of an earlier one. Lines recorded by older versions without an ID are now shown to admins only; this includes people's own sign-in history from before the update.
- People who are not admins no longer get others' network addresses in the activity log.
- What instances send is limited in size and number, and line breaks and other control characters are removed from it and from instance and group names. Very long texts are shortened with …
- Keeping a copy of a backup made with **Back up now…** needs manage rights on the instance, unless copies are switched on for it.
- A backup whose size Home Assistant does not report is no longer copied.
- The invite link is checked before a password is processed, only a few passwords are processed at once (sign-in may answer "busy"), and sign-in limits count an IPv6 /64 network as one address.

## 0.14.0

- Connectors can come in through your web proxy: set the connector address to `https://` and the dashboard's name, and no port besides 443 is needed. They open a WebSocket on the dashboard port (`/connect`) and run the same pinned TLS inside it, so the proxy cannot read or change what passes. Port 7443 works as before; the dashboard port takes connectors whatever address is set. List your proxy in `HASSFLEET_TRUSTED_PROXIES`. An address with `https://` used to be turned into `name:7443`.
- For a TCP proxy in front of port 7443: the PROXY protocol (v1 and v2), read only from the addresses in `HASSFLEET_PROXY_PROTOCOL_FROM` (`-proxy-protocol-from`, app option `proxy_protocol_from`), and required from them.
- Connectors need version 0.14.0 for a `https://` address; older ones keep working on port 7443.

## 0.13.0

Security and reliability fixes.

- Connectors delete their token only when the manager says it was revoked, not when it fails to save or speaks another version.
- Sign-in limits count every spelling of a username and attempts made at the same time. New opt-in trusted reverse proxies (`HASSFLEET_TRUSTED_PROXIES`, `-trusted-proxies`, app option `trusted_proxies`), so that not everyone behind a proxy shares one limit.
- The connector port limits what and how many may connect before signing in. Strangers can no longer push entries out of the activity log.
- Invite and reset links end when their maker is removed or demoted. A connection key works only while its maker may still connect the instance.
- Direct connections refuse addresses with `?`, `#` or a user name, do not follow redirects, and do not show response text in the dashboard. The address of a direct instance can be changed, with a new token.
- Opening through HassFleet: logging out also closes instances opened from an earlier sign-in, only the `__Host-` cookie is accepted over HTTPS, and the address of a removed instance is not reused.
- New alerts when backups stop or Home Assistant's own backup fails. The newest automatic backup copy is always kept, even beyond the number to keep.
- Updates, restarts and reboots wait for a running backup or restore. An update whose entity disappears is no longer reported as done.
- Backup copies keep 1 GiB of disk free and stop at the announced size. Large downloads are no longer cut off after a minute.
- "Integration works again" is now sent for instances with a connector.
- A restart of Home Assistant no longer raises false alerts (new updates, backups, batteries): what it reports while still starting is not used, and a restart from HassFleet counts as back once it is running. For instances with a connector, update the connector too.
- The connector image and the app repository to install it from are public: `https://github.com/TheTractorHacker/hassfleet-addons`.

## 0.12.0

- Open Home Assistant through HassFleet: people with manage rights open an instance's own web interface over the connector's connection, also when the instance cannot be reached from outside. They still log in to Home Assistant itself. For instances with a connector; off by default.
- Every instance opens at its own name below a domain you set under Settings › Connectors (`julian.ha.example.com`). It needs a wildcard DNS record and a reverse proxy with a wildcard certificate that sends `*.ha.example.com` to the dashboard; Test shows whether it leads to HassFleet. The README has the steps.
- The instance's owner has to allow it: new connector option Allow opening from HassFleet (`allow_opening`, or `HASSFLEET_ALLOW_OPENING=true` for Docker). The manager cannot switch it on.
- New card on the instance page: the switch, the address, who has it open now, Open and Close all. Also Open through HassFleet in the ⋮ menu, and the Open Home Assistant button uses it when HassFleet knows no address of the instance.
- An open instance closes right away, running websockets included, on Close all, on logging out of HassFleet, on a password change, and when someone loses the manage right or the switch goes off. It also ends after 30 minutes without use and after 12 hours.
- The connector refuses to open a Home Assistant that lets its address log in without a password (`trusted_networks`), and removes headers that say where the browser is. HassFleet keeps its own cookies away from instances, and refuses requests that a page of one instance sends to another.
- Opening, closing and switching it on or off are in the activity log, with the person and address.
- Fix: a wrong password or code when you changed someone's role or invited an admin still answered 401, which made the page show the login screen. It is 403 now, like the others since 0.10.0.
- New connector request `open`. Needs connector 0.12.0; connectors on 0.9.0 and later keep working for everything else.

## 0.11.0

- Trends: a new card on the instance page with disk use, memory use and time online over 7 days, 30 days or a year. Move over a chart (or use the arrow keys) for the values, or show them as a table. Disk and memory need Home Assistant OS or Supervised; time online works everywhere. New `GET /api/instances/{id}/history?range=7d|30d|1y` (view rights).
- Forecast: when the disk clearly filled up over the last two weeks, the card says when it reaches 90%, or when it is full once it is past that. It uses the median of the slopes between the days, so one large backup or clean-up does not decide it, and says nothing for a disk that goes up and down.
- HassFleet keeps the history itself, in `/data/history.json`: per hour for a month and per day for a year, about 70 kB per instance. It is written every 15 minutes and when HassFleet stops. Time that HassFleet itself was off counts as not measured, not as offline. Removing an instance deletes its history; HassFleet's own backup includes it.
- Weekly summary (Settings › Notifications, admins; off by default): on the day and time you choose. By e-mail a table with time online, updates, backup and what is worth knowing per instance, with what needs attention on top: offline, a disk that is or soon gets full, no recent backup, a damaged backup copy. Through Home Assistant only what needs attention. "Send now" sends it right away. When HassFleet was off at that time it is sent up to 12 hours late.
- E-mails can have an HTML part next to plain text, and are sent as quoted-printable.
- HassFleet saves its history when the container or app is stopped.
- No changes to the connector; connectors on 0.9.x and 0.10.0 keep working.

## 0.10.0

- Backup copies are checked. A new copy is read from start to end: the archive must be whole, `backup.json` readable, and everything it lists (Home Assistant, apps, folders) present. Parts that are not encrypted are unpacked in memory to check their checksum; for encrypted parts the length is compared with the one in their SecureTar header, since HassFleet does not have the backup key.
- The SHA-256 of each copy is stored next to it. HassFleet reads every copy again each week and reports one that changed or cannot be read. Copies made by 0.9.x get their first check after the update.
- The Backups card shows "Complete, checked today" or "Damaged: …" per copy. A damaged copy is a backup notification, once. Damaged copies do not count for the number to keep, so they never push out one that still works.
- HassFleet's own backup (Settings › Backups, admins): one file with the instances, people, settings, activity, the key of the stored tokens and the certificate connectors trust. It is encrypted with a password of your choice (Argon2id, AES-256-GCM). Downloading asks for your own password and a code, and is a security notification. Backup copies are not in it.
- Restore a backup on the first setup screen of a new HassFleet, with the setup code from its log. Connectors reconnect by themselves when the address leads to the new machine. A backup of a newer version is refused.
- Fix: a wrong password or code when confirming a sensitive change answered 401, which made the page show the login screen. It is 403 now.
- Fix: after newer backups were deleted on an instance, HassFleet could copy an older one, remove it right away because newer copies are kept, and start again at every check.
- No changes to the connector; connectors on 0.9.x keep working.

## 0.9.1

- Maintenance release; connectors on 0.9.0 keep working with manager 0.9.1.

## 0.9.0

- Health: a new card on the instance page with disk use (HA OS and Supervised), memory and processor use of Home Assistant (connector app, from the Supervisor's `/core/stats`), devices whose entities are all unavailable (with integration and since when), and batteries at 20% or lower (one per device). Fleet gets a Health column and the instance page a Health fact.
- New notification kind "A disk fills up or a battery runs low" (on by default): at 90% disk, when there is room again, and when a battery drops to 20% or lower.
- Log: a card with the number of errors and warnings in Home Assistant's system log since it started and the three most recent; Show all opens every entry with source and traceback, and Copy. New `GET /api/instances/{id}/logs` (view rights).
- Back up now…: like the automatic backups (`backup/generate_with_automatic_settings`) or Home Assistant only, per instance or for several one at a time from the backup button at the top of Fleet (update rights). HassFleet waits until it is done and records the result, with the reason when Home Assistant reports a failure.
- Backup copies in HassFleet: per instance switch (manage rights) to copy every new backup to the manager's `/data/backups`, keep the newest N (Settings › Backups, default 3), download (manage rights, in the activity log). A failed copy is a backup notification and is retried after 6 hours. Removing an instance deletes its copies.
- The connector sends a backup only when its owner turned on the new option Allow backup copies (`backup_copies`, or `HASSFLEET_BACKUP_COPIES=true` for Docker). The manager cannot switch it on.
- The connector app's `hassio_role` is now `homeassistant`, which adds read access to `/core/stats` for memory and processor use.
- New connector requests `logs`, `backup` and `backup_download`. Needs connector 0.9.0.
- Fix: the values in the top card of an instance had the small grey style of their labels.
- The dashboard's files are checked again on every use, so a new version shows without clearing the browser's cache.

## 0.8.0

- Restart: ⋮ › Restart… and Restart… on the instance page open a window with Restart Home Assistant, Restart in safe mode and Reboot the machine (only on Home Assistant OS and Supervised), followed by a confirmation. Needs update rights.
- Home Assistant's `homeassistant.restart` checks the configuration itself and refuses when it is not valid; before `hassio.host_reboot` HassFleet runs the configuration check (`/api/config/core/check_config`) and refuses too. The reason is shown.
- While an instance restarts it shows Restarting (with a bar on its page), offline notifications wait, and HassFleet checks every few seconds until Home Assistant answers again. Activity records "back after N seconds", or an error (with an offline notification) when it is not back within 5 minutes (10 for a reboot).
- Restart several instances: the restart button at the top of Fleet, pick the kind and the instances. They restart one at a time; the next starts when the one before is back, and a failure stops the rest.
- New connector request `restart` (core, safe_mode or host). Needs connector 0.8.0.

## 0.7.3

- Check now refreshes the update entities only. On HA OS and Supervised, Home Assistant then reloads the app store itself (the hassio app coordinator does so on every non-scheduled refresh). The WebSocket `supervisor/api` `/store/reload` call is gone: since August 2026 the Supervisor refuses `supervisor/` and `hassio/` commands that an app sends through its Home Assistant proxy, which is where `unauthorized` came from on connector-app instances. It was never about administrator rights.
- No more "the app store was not reloaded" note; from connectors 0.7.1 and 0.7.2 that answer counts as a completed check. Connectors 0.6.0 to 0.7.0 stop before refreshing and get a note to update.
- Connection shows the Home Assistant user HassFleet acts as (`auth/current_user`; "Supervisor" for the connector app) and whether it is an administrator, with how to fix it. An administrator is needed for repairs and the system log, not for looking for updates.
- Needs connector 0.7.3.

## 0.7.2

- The status says whether the token's user is a Home Assistant administrator (WS `auth/current_user`). When not, Connection shows Token: Not an administrator, with how to fix it (Replace token for direct instances, `HA_TOKEN` for Docker connectors). App connectors use the Supervisor's token, which is an administrator's.
- Adding a direct instance refuses a token of a user who is not an administrator.
- New: replace the token of a direct instance (⋮ › Access token, `PUT /api/instances/{id}/token`, manage rights). The new token is tested and must belong to an administrator; the change is in the activity log.
- Needs connector 0.7.2 for the token check on connector instances.

## 0.7.1

- Check now: when Home Assistant refuses the app store reload because the token's user is not an administrator (`unauthorized`), the connector still refreshes every update entity instead of stopping there, and HassFleet says the app store was not reloaded and why. Refreshing the update entities makes Home Assistant ask the Supervisor for new versions, so a new Home Assistant version still shows up.
- "Check all instances now" names the instances that had a problem, grouped by reason, instead of pointing to details that were not there.
- Fix: the connector's "operation not allowed" reached the screen as is; the messages that say which connector version is needed (check, skip, notifications) show again.
- Needs connector 0.7.1 for the first point.

## 0.7.0

- Repairs and failed integrations open a details window: the repair's description (or why setup failed), the last five warnings and errors from Home Assistant's system log for that integration (with count, source and traceback), and buttons to copy everything, open the logs filtered on the integration, and open the integration page or Repairs in Home Assistant.
- Updates Home Assistant cannot install (for example Synology packages) get their own block "Install on the device itself", with a link to the device's own page (its configuration URL) and Skip, which calls `update.skip`.
- The ⋮ menu always offers Open Home Assistant and lists Repairs. The address comes from, in order: an address you set (new menu item Home Assistant address), the external URL, Home Assistant Cloud remote access, the internal URL, the direct URL, or the local network address from the Supervisor.
- The menu stays inside the window when the table is wider than the screen.
- New connector request `skip` (update entities only). Log lines, device links and addresses need connector 0.7.0.

## 0.6.0

- "Check now" and "Check all instances now" ask Home Assistant to look for new versions: on HA OS and Supervised the app store is reloaded, then every update entity is refreshed. Before, a new app version (such as a new connector) only showed up after the Supervisor's own check, which can take hours.
- When an instance runs an older connector than the manager and Home Assistant does not offer the new one yet, HassFleet reloads that instance's app store by itself, at most every 6 hours.
- Updates that cannot be installed from Home Assistant (for example packages on a NAS) are no longer shown as selected, and say to install them on the device itself.
- Needs connector 0.6.0. To get there from an older connector, use Check for updates in Home Assistant's app store once.

## 0.5.0

- Notifications under Settings › Notifications: an instance offline for a set number of minutes (and back), an integration that fails to set up (and works again), updates done or not done, new updates, a backup that is too old, and sign-in problems or account changes. Alerts within 20 seconds of each other are bundled into one message.
- Send through Home Assistant's notify service on an instance of your choice (for example the Companion app on your phone), or by e-mail through your own SMTP server. Each channel has a test button and shows when it last sent or why it failed.
- The connector can list `notify` services and send a message with one, and nothing else; this needs connector 0.5.0 on the instance that sends.

## 0.4.0

- Integrations that failed to set up (for example a cloud integration that cannot reach its service) show under Repairs, count in the Repairs badge, and are logged in Activity when they break and when they work again. Needs connector 0.4.0.
- An update no longer stays on Updating after it is done: HassFleet watches the update entities and finishes as soon as nothing is in progress, logging what was and was not updated.
- The connector installs its own update after the other selected updates, so restarting itself does not cut them off.
- Settings is a list like in Home Assistant: People, Connectors, Appearance, Security and About. Users are now called People and moved from the sidebar to Settings.
- What's new appears once after an update; Settings › About shows the version and the notes of every version.
- App logos are 250×100, the size Home Assistant expects.

## 0.3.0

- Multiple users: admins invite people with a one-time link (48 hours). The invited person chooses a username and password and sets up two-factor sign-in.
- Instance groups: put instances in a group such as *Family* or *Customers* from the ⋮ menu. The Fleet page lists instances per group.
- Rights per group or per instance: View, Update (install updates, check now) or Manage (also rename, connection keys, remove, add instances to the group). Admins can do everything.
- Users only see the instances they have rights for, and only the activity of those instances and their own.
- Reset sign-in: an admin makes a link with which a user who lost their password or phone sets a new password and authenticator.
- Inviting or promoting an admin, and making a reset link, ask for the admin's password and a code again. HassFleet always keeps at least one admin.
- Users & groups page shows each user's rights, two-factor status, passkeys and last login.

## 0.2.0

- Two-factor sign-in is required: set up an authenticator app during first-run setup, or at the first login after upgrading. Comes with 10 single-use recovery codes.
- Passkeys: sign in with fingerprint, face, device PIN or a security key, added under Settings › Security. Needs HTTPS.
- First-run setup asks for the setup code printed in the HassFleet log, so nobody else can claim a new install.
- Settings › Security: new recovery codes, replace the authenticator, manage passkeys, log out other sessions. These, and changing the password, ask for the password and a code again.
- Sessions end after 30 minutes idle or 12 hours, and use a `__Host-` cookie over HTTPS. Failed sign-ins are rate limited.
- Activity records who did what and from which address, including sign-ins, failed attempts and logouts.
- Stricter security headers (Content-Security-Policy, HSTS over HTTPS and more).

## 0.1.2

- Instance page: double-click an instance (or choose Details in its menu) for version, updates, Repairs, system details, connection details and recent activity.
- Open Home Assistant from the instance menu and the instance page, using the instance's external or internal URL.
- Light, dark or follow-system theme, switched from the top bar or under Settings › Appearance.
- The instance menu opens next to its button instead of in the top-left corner.
- App store icon and logo for both apps.
- Connector: also reports the external and internal URL, time zone, number of integrations and entities, OS and Supervisor version, host name and disk usage. Update the connector on each instance to see these.

## 0.1.1

- The connect step of the Add instance wizard now shows the address connectors dial, with a Change button that saves a new address and issues a fresh key.
- The connector address accepts a domain or IP without a port (the control port is added) and strips a pasted URL; a warning appears for localhost.
- Copy buttons work when the dashboard is opened over plain HTTP.

## 0.1.0

First version.

- Fleet dashboard in Home Assistant style: status, version, updates, Repairs and last backup per instance.
- Install selected updates per instance, with a backup first where Home Assistant supports it.
- Guided first-run setup and a guided Add instance wizard that waits until the instance is online.
- Three ways to connect an instance: Home Assistant app (no token), Docker connector, or direct URL + token.
- Connectors dial out to the manager over TLS with a pinned certificate; only a fixed list of operations is allowed.
- Activity log, settings, password change.
