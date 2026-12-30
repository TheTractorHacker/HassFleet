# HassFleet user guide

This guide is for you if you were invited to a HassFleet dashboard. HassFleet
shows one or more Home Assistant systems on one screen. Each one is called an
**instance**. This guide applies to HassFleet 0.17.1.

The screenshots show demo data.

## Accept your invite

The person who invites you (an admin) sends you a link. It works once and
expires after 48 hours.

You need an authenticator app on your phone, such as Google Authenticator,
Microsoft Authenticator, 1Password, Bitwarden or Aegis. Install one first.

1. Open the link. You see **Join HassFleet**.

   ![The Join HassFleet screen](images/invite-accept.png)

2. Fill in **Username**, **Password** and **Repeat password**. The password
   needs at least 10 characters.
3. Click **Continue**. You see **Secure your account**.
4. In your authenticator app, add a new account and scan the QR code. If you
   cannot scan it, type in the key shown under the code.

   ![The Secure your account screen with a QR code](images/two-factor.png)

   *An example. Scan the code on your own screen, not this one.*

5. Type the 6-digit code the app shows into **Code** and click **Verify**.
6. You see **Save your recovery codes**. There are 10 codes. Click **Copy** or
   **Download** and keep them somewhere safe, not only on your phone.
7. Tick **I have saved these codes** and click **Continue**.

A **What's new** window may appear. Click **Close**.

![The Fleet page of an invited person, with one instance](images/member-fleet.png)

*The Fleet page of an invited person: only the instances they were given.*

If the link does not work:

- **Link not valid** ("This link was already used, was withdrawn or has
  expired"): ask the admin for a new one.
- **You are logged in as …**: click **Log out**, or open the link in a private
  window.
- The page does not load: ask the admin whether the link only works on their
  home network.

If you were interrupted after step 3, your account already exists. Log in with
your username and password, and HassFleet asks you to set up the
authenticator app.

## Sign in

1. Open the HassFleet address your admin gave you.
2. Fill in **Username** and **Password** and click **Log in**.
3. Type the 6-digit code from your authenticator app and click **Verify**.

You are signed out after 30 minutes without activity, and after 12 hours at
most. After too many wrong tries, wait 15 minutes.

If HassFleet is opened over HTTPS, you may also see **Sign in with a passkey**.
You can add a passkey under **Settings** › **Security** with **Add passkey**.
This needs a web address with a name, not a number such as `192.168.1.20`.
Passkeys were not tried as part of this guide.

## What you are allowed to do

The admin gives you a level for each instance or customer (group of instances). You only
see the instances you have a level for. On an instance's page, under its name,
HassFleet shows **you can view** or **you can view and update**. Nothing is
shown there if you can manage it.

| What you can do | View | Update | Manage |
|---|---|---|---|
| See status, updates, repairs, health, the log, trends, backups and activity | yes | yes | yes |
| Open Home Assistant in your browser, when HassFleet knows its address | yes | yes | yes |
| **Check now** | no | yes | yes |
| Install updates, or skip a version | no | yes | yes |
| Restart Home Assistant, or reboot the machine | no | yes | yes |
| Make a backup with **Back up now…** | no | yes | yes |
| Ask for a copy of that backup in HassFleet (with update rights only where **Copy every new backup** is on) | no | no | yes |
| **Rename**, set the **Home Assistant address**, **Remove** | no | no | yes |
| **New connection key**, or **Address and token** for a direct connection | no | no | yes |
| Switch on **Copy every new backup to HassFleet**, and download copies | no | no | yes |
| Open through HassFleet | no | no | yes |

Before you download a copy, or remove an instance that has copies or trends,
HassFleet asks you to confirm it is you: your password and a code, a passkey,
or with single sign-on a new sign-in at the provider.

With Manage on a whole **customer**, you can also add instances to that customer.
Admins can do everything, including inviting people and changing settings.

With a **customer** account, from your IT company, you see only your own
instances. With view rights you can look; with update rights you can also check
now, install and skip updates and make backups, but not restart. You can open
Home Assistant through HassFleet when your IT team allows it. You do not see the
log or change settings, and in **Activity** your IT team appears as **IT team**.

Signing in to Home Assistant itself is separate: HassFleet does not give you a
Home Assistant account.

Note that **Activity** shows who did what on the instances you can see,
including their username. Only admins see the network address of others.

## Check how things are

Click **Fleet** in the menu. There is one row per instance.

![The Fleet page with two instances](images/fleet.png)

*The Fleet page as an admin sees it. The **Add instance** button only shows if
you may add instances.*

- Click a row once to see its updates and repairs below the list.
- Click the **⋮** button and **Details** (or double-click the row) to open the
  instance's own page, with health, backups, the log and trends.

![The menu of an instance](images/instance-menu.png)

*The ⋮ menu for someone who can manage the instance. With View or Update you
see fewer choices. **Restart…** and **Back up now…** are missing here because
the instance is updating.*

The **Status** column says:

| Status | Meaning |
|---|---|
| Online | HassFleet can reach it |
| Updating, Restarting, Backing up | It is busy |
| Waiting to restart, Waiting to back up | It is in a queue |
| Waiting for connector | It was added but has never connected |
| Offline | HassFleet cannot reach it |
| Error | It is connected, but the last check failed |
| Not running yet | Home Assistant answers but is still starting or stopping. Wait a few minutes. |

HassFleet checks on its own. To check right away, click **Check now** on the
instance, or the **Check all instances now** button at the top (needs Update).
On a phone, **Check now** on an instance's own page is in its ⋮ menu.

## Install updates

You need Update or Manage.

1. Click the instance on the **Fleet** page, or click **Updates** in the menu.
2. All updates that can be installed are ticked. Untick the ones you want to
   leave for later.
3. Leave **Back up first** switched on. A backup is then made first where Home
   Assistant supports it for that update.
4. Click **Update selected**.
5. Read the message. It tells you if Home Assistant restarts. Click **Update**.

The status changes to **Updating** and a bar shows how far it is, with a
percentage when Home Assistant gives one. When it ends, the instance says for
five minutes whether it worked, and the result also appears under
**Activity**.

When an update does not install, the instance, the **Updates** page and
**Activity** say why, in Home Assistant's words. For a **Direct** connection only
the Marketplace warning message is shown; ask your admin to look in the
HassFleet log for the rest.

Home Assistant 2026.11 and newer install nothing from their **Marketplace**
until its warning is accepted, for each user separately. HassFleet says so next
to those updates. With Update or Manage rights you can click **Read the
warning…**, tick **I understand the risks and agree** and click **Accept**, then
confirm it's you. Several homes can be done at once from the **Updates** page or
the **⋮** button on the **Fleet** page: tick each home, then check the list of
homes before you accept. It is accepted for the
Home Assistant user HassFleet acts as (with the connector app, the Supervisor's
user, which other add-ons share).

Updates listed under **Install on the device itself** cannot be installed from
HassFleet. Update them on the device or service itself. **Skip this** (or
**Skip these**) hides them until a newer version comes out.

## Restart

You need Update or Manage. Automations stop while Home Assistant restarts.

1. On the instance, click **Restart…**.
2. Choose **Restart Home Assistant**, **Restart in safe mode** (without custom
   integrations and themes) or **Reboot the machine** (only on Home Assistant
   OS and Supervised).
3. Confirm with **Restart**, **Restart in safe mode** or **Reboot**.

![The restart choices](images/restart.png)

*The choices when you use the restart button at the top of the Fleet page. You
then tick the instances to restart.*

## Make a backup

You need Update or Manage.

1. Click **Back up now…** on the instance.
2. Choose **Like the automatic backups** or **Home Assistant only**.
3. Tick **Also keep a copy in HassFleet** if you want a copy off that machine.
   If it is greyed out, the instance does not allow copies.
4. Click **Back up**.

![The Back up window](images/backup-now.png)

If the backup is encrypted, you need that instance's backup key to open it.
HassFleet cannot open it for you.

## When something is red or orange

| What you see | What to do |
|---|---|
| **Offline** | Check that the Home Assistant machine has power and internet. The row shows when it was last seen. If it stays offline, tell your admin. For a **Direct** connection it can also mean that the address or token no longer works: read **Problem** on the instance's page. |
| **Error** | Open the instance's page and read **Problem** in the **Connection** card. Tell your admin what it says. |
| A red number under **Repairs** | Open the instance and click the repair to see what was logged. **Open in Home Assistant** takes you there to fix it, if HassFleet knows the address and you have a sign-in. |
| A red **Last backup** | The last backup is too old (by default older than 7 days) or there is none. Click **Back up now…**, or tell your admin. |
| A red disk warning under **Health** | The disk is 90% full or more. Free up space in Home Assistant, or tell your admin. |
| Orange under **Health** | Devices are not responding, a battery is low (20% or lower), or the disk is 80% full or more. Open the instance to see which. |
| **Failed:** in the Backups card | The last backup did not work. Try **Back up now…** again, then tell your admin. |
| **Damaged:** next to a backup copy | Do not rely on that copy. Make a new backup with a copy, and tell your admin. |

If an update or restart does not come back, look at **Activity** to see what
HassFleet recorded.

## Lost your phone or password

### You lost your phone but have your recovery codes

Keep two codes ready: one to sign in and one to replace the authenticator. If
you have only one left, ask an admin for **Reset sign-in** instead (see below).

1. Log in with your username and password.
2. Click **Use a recovery code**, type a code and click **Verify**.
3. Go to **Settings** › **Security** and click **Replace authenticator**.
4. Type your **Password**. In **Code from your authenticator app**, type your
   second recovery code. Click **Continue**.
5. Scan the new QR code with your new phone, type the 6-digit code and click
   **Verify**.
6. Save the new recovery codes. The old ones no longer work.

![The Security page](images/settings-security.png)

### You forgot your password, or you have no recovery codes

There is no "forgot password" button. Ask an admin to use **Reset sign-in** for
you. The admin sends you a link that works once, for 48 hours. It shows **Set a
new password**. Choose a password, then set up the authenticator app again. Your
passkeys are removed.

### Someone else may have your phone or password

1. Go to **Settings** › **Security**.
2. Click **Sign out everywhere** and sign in again. This logs out every
   device.
3. Change your password under **Password** with **Change password**. This also
   disconnects single sign-on, if you had connected it.
4. Click **Replace authenticator**.
5. If the **Security** page lists a passkey you do not know, click **Remove**
   next to it.
6. Tell your admin. If you can no longer sign in, ask for **Reset sign-in**.

### Running out of recovery codes

The **Security** page shows how many are left. Click **New recovery codes** to
get 10 new ones.
