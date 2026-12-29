# HassFleet

Runs the HassFleet manager on this Home Assistant. Open the web UI to start
the guided setup.

- **Dashboard:** port 8080.
- **Connector port:** 7443. Other instances on your network reach it
  directly. For instances at other sites, forward TCP 7443 to this machine
  (or use Tailscale). The dashboard port does not need to be exposed.
- **Through a web proxy instead:** set the connector address to `https://` and
  the dashboard's name. Connectors then need no port besides 443.

If you put a reverse proxy in front of the dashboard, fill in its address
under **Trusted reverse proxies** (`trusted_proxies`) in this app's
configuration, for example `192.168.1.5`. To find the address, sign in
through the proxy and look at your sign-in in Activity. Without the option
everyone seems to come from the proxy, shares one sign-in limit and shows the proxy's address in
the activity log. Leave it empty when there is no proxy.

Data (accounts, instances, the certificate connectors trust) is kept in this
app's data folder and included in Home Assistant backups. You can also
download HassFleet's own backup under Settings › Backups, encrypted with a
password you choose, and restore it on the first screen of a new HassFleet.

People can open the Home Assistant of other instances through HassFleet when
you give it a domain under **Settings › Connectors**, such as
`ha.example.com`. That needs a reverse proxy with a wildcard certificate that
sends `*.ha.example.com` to port 8080 and lets large uploads through (a backup
uploaded in an opened Home Assistant is one request). The
[README](https://github.com/TheTractorHacker/HassFleet#open-home-assistant-through-hassfleet)
has the steps.

HassFleet also keeps the history behind **Trends** there: disk use, memory
use and time online per instance, per hour for a month and per day for a
year.

Backup copies of other instances (when you switch them on) are kept in
`backups` in the same folder, so they are also part of this Home Assistant's
own backups. Keep the number of copies low (Settings › Backups) if that
makes its backups too large. Besides that number, the newest automatic backup
of each instance is always kept. HassFleet leaves 1 GB of the disk free: a copy
that would use that is not made.
