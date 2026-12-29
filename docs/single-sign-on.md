# Single sign-on

People can sign in to HassFleet with an account at your identity provider,
through OpenID Connect. This guide is written for
[Authentik](https://goauthentik.io). Another OpenID Connect provider works the
same way if it can do what is listed under [What HassFleet
needs](#what-hassfleet-needs).

The sign-in flow was tested against [Dex](https://dexidp.io). It was **not
tried against a running Authentik**: the Authentik steps below follow its
documentation and source code as of December 2026, and names in its screens may
differ in your version.

## Contents

- [How it works](#how-it-works)
- [Set up Authentik](#set-up-authentik)
- [Set up HassFleet](#set-up-hassfleet)
- [Accounts](#accounts)
- [What HassFleet needs](#what-hassfleet-needs)
- [Troubleshooting](#troubleshooting)

## How it works

The groups a person has at the provider decide what they are in HassFleet.

| Their groups | In HassFleet |
|---|---|
| The admin group | **Admin** |
| The sign-in group of one customer | **Customer** account of that customer, at view or update |
| The admin group and a customer's group | Admin |
| The groups of two or more customers | Turned away |
| None of these | Turned away |

Group names must be written exactly, capital letters included.

Staff with their own rights (role **user**) are not made from groups: give them
a HassFleet account with an invite and let them [connect
it](#connect-an-existing-account).

Signing in with a HassFleet password keeps working. **Keep at least one admin
with a password, an authenticator app and recovery codes**: that is your way in
when the provider is down.

## Set up Authentik

You need HassFleet's address as people open it, for example
`https://hassfleet.example.com`. The **callback URL** is that address followed
by `/api/sso/callback`.

### 1. Make the groups

Under **Directory › Groups**, make one group for your admins, for example
`hassfleet-admins`, and one group per customer whose people should sign in, for
example `hassfleet-jansen`. Add the users to their groups. A user belongs to at
most one customer group.

### 2. Make the application and provider

Go to **Applications › Applications**, choose **New Application** (in some
versions **Create with Provider**) and fill in a name, for example `HassFleet`,
and a slug, for example `hassfleet`. Choose **OAuth2/OpenID** as the provider
type and set:

| Setting | Value |
|---|---|
| Authorization flow | Your choice. The implicit consent flow asks nothing extra |
| Client type | **Confidential** |
| Grant types (if shown) | **Authorization Code** |
| Redirect URIs | **Strict**: `https://hassfleet.example.com/api/sso/callback` |
| Signing Key | **Choose one**, for example `authentik Self-signed Certificate` |
| Encryption Key (advanced) | Leave empty |
| Scopes (advanced) | `openid`, `email` and `profile` (the defaults) |
| Subject mode (advanced) | Leave at **Based on the User's hashed ID** |
| Include claims in id_token (advanced) | On |
| Issuer mode (advanced) | Each provider has a different issuer (the default) |

About two of these:

- **Signing key.** Without one, Authentik signs with `HS256` using the client
  secret. HassFleet refuses that: with a signing key, only Authentik can make a
  sign-in, and HassFleet can check it.
- **Scopes.** Authentik puts a person's groups in the `profile` scope, so no
  extra scope or property mapping is needed.

`email_verified` is `False` by default in Authentik 2025.10 and later. That does
not matter: HassFleet never matches accounts by e-mail address.

### 3. Copy three values

Open the provider and copy:

- **Client ID**
- **Client Secret** (shown when you edit the provider)
- **OpenID Configuration Issuer**, like
  `https://auth.example.com/application/o/hassfleet/` (with the `/` at the end)

### 4. Optional: who sees the application

You can bind your groups to the application (**Policy / Group / User
Bindings**), so that others are stopped by Authentik already. HassFleet turns
them away either way.

To let the tile in Authentik's library sign in directly, set the application's
**Launch URL** to
`https://hassfleet.example.com/api/sso/start?purpose=login`.

## Set up HassFleet

1. Sign in as an admin and go to **Settings › Single sign-on**.
2. Fill in:

   | Field | Value |
   |---|---|
   | Address of HassFleet | `https://hassfleet.example.com`, with nothing after the name |
   | Name on the sign-in button | for example `Authentik` |
   | Issuer address | the issuer from Authentik, exactly |
   | Client ID and client secret | from Authentik |
   | Admin group | `hassfleet-admins` |
   | Groups claim | `groups` |
   | Extra scopes | leave empty for Authentik |

3. Choose **Test**. It checks that HassFleet can reach the provider and accept
   how it signs. It does not check the client ID and secret.
4. Switch **Let people sign in with this provider** on and **Save**. HassFleet
   asks for your password and a code.
5. For each customer whose people should sign in this way, open the customer and
   set **Group at the sign-in provider** and whether they can only view or also
   update.
6. Try it in a private window: **Sign in with Authentik** on the sign-in page.

The client secret is stored encrypted, like other secrets, and is never shown
again. It is part of [HassFleet's own
backup](admin-guide.md#hassfleets-own-backup-and-restore). If you change the
issuer, enter the secret again.

HassFleet builds the callback URL from **Address of HassFleet**, never from the
request. If you open HassFleet at another address (such as an IP address on your
own network), sign in with your password there.

## Accounts

### Made by single sign-on

The first sign-in of someone in a matching group makes their account, named
after their username at the provider. Such an account:

- has no password, passkey or authenticator app in HassFleet; the provider asks
  for those, so require two-factor there;
- gets its role, customer and level from the groups **at every sign-in**. You
  cannot change them in HassFleet, only remove the account.

If someone is no longer in a matching group, their next sign-in is refused, the
account loses its rights and open sessions end.

A change at the provider reaches HassFleet at the next sign-in, not before. A
session already open lasts up to 12 hours (30 minutes without use). **To cut
someone off at once**, remove them at the provider *and* remove the account
under **Settings › People**.

HassFleet keeps at least one admin with a password: the last one cannot be
removed or lose the admin role. Should there be none, HassFleet does not take
admin away from anyone because of the groups, and the activity log has a
warning.

If the groups are not in the ID token and HassFleet cannot read them from the
userinfo endpoint, the sign-in is refused and the account stays as it was.

Where HassFleet asks for your password and a code before a sensitive change, such
an account is sent to the provider to sign in once more. That counts for 5
minutes.

The provider has to say in the ID token when that sign-in was (the `auth_time`
claim). Authentik does. **Dex does not**, so with Dex, and with any other
provider that leaves it out, HassFleet refuses to confirm: these accounts can
sign in and do everyday work, but not the things that ask for this. Sign in as
an admin with a password for those.

### Connect an existing account

Someone with a HassFleet account signs in with it, goes to **Security**,
chooses **Connect Authentik** and gives their password and a code. Then they
sign in at the provider. From then on both ways of signing in reach the same
account. Its role and rights stay as you set them in HassFleet; groups do
not change them, and removing the person from a group does not end their
access. Remove or change the HassFleet account for that.

Connecting can be undone under **Security**, again with password and code. That
also logs out your other sessions, including what they had open through
HassFleet; the session you do it in stays. The same happens when you connect
another account at the provider in place of the one that was connected.
Changing the password and a sign-in reset link also undo the connection: connect
again afterwards. **Log out other sessions** does not. The security
notification says which account at the provider was connected.

Connecting that was started but not finished is called off by changing the
password, a reset link or disconnecting: start it again.

Accounts are told apart by the provider's issuer and subject only. A username or
e-mail address that matches never gives access to an existing account.

### Switching it off

Switching single sign-on off, or changing the issuer or client ID, ends the
sessions of connected accounts. A sign-in that is under way at that moment does
nothing. While it is on and no admin has a password,
HassFleet refuses to switch it off or to change how it is set up (issuer, client
ID and secret, address, admin group, groups claim or scopes).

## What HassFleet needs

- OpenID Connect discovery, with the issuer on `https://`
- the authorization code flow with PKCE (`S256`), for a confidential client
- an ID token signed with a public key algorithm (RS, PS or ES, or EdDSA), not
  `HS256` and not encrypted
- a claim that lists the person's groups, in the ID token or from the userinfo
  endpoint (the name of the claim and extra scopes can be set; Dex needs the
  extra scope `groups`)
- for confirming sensitive changes: `prompt=login` or `max_age=0`, and the
  `auth_time` claim in the ID token, which OpenID Connect requires when
  `max_age` is asked for. Authentik does all of this; Dex sends no `auth_time`.
  Without it, or with a time from before the confirmation was asked for,
  HassFleet does not confirm. Signing in and connecting work without it

## Troubleshooting

The sign-in page only says roughly what went wrong. The HassFleet log says why,
in lines that start with `single sign-on:` (`docker logs hassfleet`, or the log
of the app in Home Assistant).

### Test or saving

| Message | What to do |
|---|---|
| Signs with HS256, or publishes no signing key | Choose a **Signing Key** on the Authentik provider |
| Needs a `/` at the end, or has none | Copy the issuer exactly as Authentik shows it |
| Calls itself by another address | Your reverse proxy must pass on the `Host` header and `X-Forwarded-Proto` to Authentik |
| Names an address that is not `https://` | The same: Authentik does not know it is behind HTTPS |
| Could not reach the provider | Check DNS and the firewall **from the HassFleet container** |
| Does not trust the certificate | Use a certificate from a public authority. With your own authority, mount its certificate into the container together with the usual ones and point `SSL_CERT_FILE` at that file |
| No OpenID configuration | The slug in the issuer is wrong, or the provider has no application |

### Signing in

| What you see | Cause and fix |
|---|---|
| Authentik says **Redirect URI Error** | The redirect URI at the provider must equal the callback URL HassFleet shows, character for character |
| *That sign-in took too long or was already used* | Start again from the sign-in page. If it always happens, you opened HassFleet at another address than the one set for single sign-on, or your proxy does not send `X-Forwarded-Proto` |
| *Your account is not in a group that may use HassFleet* | The log shows the groups HassFleet got. Check the spelling, that the person is in only one customer's group, and that the `profile` scope is selected. Groups inherited from a parent group may not be listed; add the person to the group itself |
| *A HassFleet account with your username already exists* | Sign in with that account's password and [connect it](#connect-an-existing-account). If it is an old account made by single sign-on (after moving to another provider or changing the subject mode), remove it under **Settings › People** |
| *Already connected to another HassFleet account* | Disconnect it there first, under **Security** |
| *The sign-in provider did not answer as expected* | See the log. `invalid_client`: the client secret is wrong. `encrypted`: empty the **Encryption Key**. `expired`: check the clocks of both machines |
| *Did not say when you signed in* | The provider sends no `auth_time` (Dex, for one), so it cannot be used to confirm. Do this as an admin with a password |
| Confirming does not work | The provider did not ask to sign in again, or its clock is more than a minute off |

### The provider is down

Sign in with a HassFleet password. Accounts made by single sign-on have none, so
they wait until the provider is back.
