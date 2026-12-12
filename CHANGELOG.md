# Changelog

What is new in Ragbag, newest first. The app shows this file as *What's new* (account menu), so it is written
for the people using it: what they can do now, not what changed in the code. Notes for people running their own
instance go below `### For self-hosters`; the app shows those to instance admins only. Versions without anything
worth telling have no entry. New entries go below `## Unreleased`, which `make release-…` turns into the version.

## Unreleased

## v0.41.0 – 2026-12-12

### For self-hosters

- **Two-factor authentication for admins:** with `ADMIN_2FA_REQUIRED=true` everything only instance admins may
  do (accounts, reset links, reports, backups) needs two-factor authentication. It is off by default and worth
  turning on for an instance that is reachable from the internet.
- Admins who have not set it up get `ADMIN_2FA_GRACE_DAYS` to do so (7 by default, counted from their next
  visit; 0 for none). Until then a notice below the header names the day and leads to the settings; it can be
  closed and returns with the next login, or when the app is opened 12 hours later. After that day the notice
  stays and the admin page is closed until two-factor authentication is on, while their own links and spaces
  keep working, so nobody is locked out.
- The time is given once: turning two-factor authentication off later, or having it reset (*Reset 2FA*,
  `ragbag reset-2fa`), closes the admin page at once until it is on again. Admins who only sign in with single
  sign-on (no password) are left to their provider.

## v0.40.0 – 2026-12-02

- **Add a news feed right away:** the quick add (the + on the dashboard) and the *Save a link* page (the
  bookmarklet and the share menu) now offer the same news-feed option as editing a link, so a card can show the
  latest headlines from the first moment. A new **Find feed** button next to the feed field looks up the RSS or
  Atom feed of the address (or, when it is empty, the link itself) and shows its title and newest headlines, so
  you can tell you picked the right one before saving.

## v0.39.0 – 2026-12-02

- **Dead link check:** Ragbag now quietly checks your saved links in the background and marks the ones that are
  gone (a removed page) or no longer reachable. A broken link shows a small amber warning on its card, and the
  bell in the header lists the broken links of a space for members who can edit them, so they are easy to find
  and fix. Links a site just hides from bots (a login wall, a rate limit) are not mistaken for broken, and a link
  is only flagged after it has really failed a few checks in a row.

### For self-hosters

- The link check runs inside the server (no extra service) and rechecks each link about once a week. It is on by
  default; set `LINK_CHECK_ENABLED=false` if you would rather the instance not contact every bookmarked site, or
  `LINK_CHECK_INTERVAL_MINUTES` to change how often links are rechecked. Nothing about the checked pages is stored
  beyond the last status.

## v0.38.2 – 2026-12-01

### For self-hosters

- **PostgreSQL:** the database connection pool is now bounded (as SQLite's already was). Without a limit a burst
  of requests could open a connection each and use up PostgreSQL's connections, so the server — and anything else
  on that database, including backups — started failing with "too many clients already"; now extra requests wait
  briefly for a free connection instead.

## v0.38.1 – 2026-12-01

- **Security:** the sign-in page no longer let someone tell by the response time whether a username or email
  has an account (a timing side channel); a login now takes the same time whether or not the account exists.

## v0.38.0 – 2026-12-01

- **What's new:** this page, behind the version at the bottom of the account menu. A dot marks it when a new
  version brought something worth telling.

### For self-hosters

- `CHANGELOG.md` tells what each release brought; the app shows it as *What's new*, with these notes for
  instance admins.

## v0.37.0 – 2026-11-28

- **Emails in a proper layout:** confirmation links, password resets and all other emails now come as HTML
  that follows the light or dark mode of your mail app, with a plain text version for apps that prefer it. They
  still contain no images and load nothing from elsewhere.

## v0.36.0 – 2026-11-28

- **First steps:** a space without links shows what to do first on its dashboard: create a collection, then add
  links or import the bookmarks of your browser.
- **One box for finding things:** the search field in the header and the quick switcher (⌘K, the magnifier on
  phones) are one now. It jumps to spaces and collections and finds the links of the space while you type.
- **Which address our emails come from:** after registering or asking for a new password, the sign-in page
  names the sender and reminds you of the spam folder.

## v0.35.0 – 2026-11-19

- **Single sign-on:** where an instance offers it, sign in with its login provider instead of a password.
  Existing accounts connect it under *Settings → Security*.
- **API description:** *Settings → Apps & API* links the description of the API for Postman, Bruno and code
  generators.

### For self-hosters

- Single sign-on works with any OpenID Connect provider (Authentik, Authelia, Keycloak, Pocket ID, Tinyauth, …):
  `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` and `PUBLIC_URL`. `OIDC_AUTO_REGISTER` lets people the
  provider knows create an account, `OIDC_ONLY` hides the password form. See the
  [guide](https://ragbag.dev/docs/self-hosting/single-sign-on/).
- Every instance serves the API description of exactly its version at `/api/openapi.yaml`.

## v0.34.0 – 2026-11-17

- **Who is in this space?** The dashboard header shows the faces of the members; a click opens them grouped by
  role, with the number of links each one added.
- **Faces where they answer "who?":** the bell shows who added the new links, and hovering a reaction shows who
  reacted.

## v0.33.0 – 2026-11-15

- **Sub-collections from the menu:** the menu of a collection creates a new collection right below it.
- **Smaller images:** uploaded previews, avatars and space icons take a fraction of the space and load faster.

## v0.32.1 – 2026-11-15

### For self-hosters

- When loading the details of a link, Ragbag identifies itself as a bot with a link to ragbag.dev.

## v0.32.0 – 2026-11-15

- **Better details for YouTube, X and TikTok:** links to them get their real title and preview image instead of
  a consent or empty page.

## v0.31.0 – 2026-11-13

- **Shorter addresses:** the app lives at the root of its address instead of below `/app`. Old links from
  emails, chats, bookmarks and installed apps are redirected.

### For self-hosters

- Ragbag wants a host of its own (e.g. `links.example.com`); the API stays below `/api`. Nothing to change in
  the reverse proxy.

## v0.30.3 – 2026-11-13

- **Confirmation link again:** an account that has not confirmed its email address yet can ask for a new link
  on the sign-in page.

## v0.30.1 – 2026-11-13

### For self-hosters

- The administration sends a test email to check the mail server settings.

## v0.30.0 – 2026-11-13

- **Headline board:** headline sections next to each other on the dashboard form one board, with columns on
  wide screens and tabs on narrow ones. Headlines published since your last visit are marked, and each section
  shows 5 to 20 of them.
- **On phones**, switching the space keeps the navigation open to pick a collection.

## v0.29.0 – 2026-11-12

- **Changed terms of use:** when an instance changes its terms, it announces the change and asks you to accept
  the new ones from the day they apply.

### For self-hosters

- Record a change of your terms under *Administration*, effective today or announced for a later day.

## v0.28.0 – 2026-11-11

- **Discord:** a space can post every new link to a Discord channel (*Space settings → Integrations*). Links in
  private collections and imports are never posted.
- **Pages that do not exist** say so instead of showing an empty app.

## v0.27.0 – 2026-11-11

- **Settings page:** everything personal is at *Settings* now, in five tabs. Every setting is a row with its
  current state and one button.
- **Space settings in tabs:** general, members, joining and the danger zone.
- **A calmer look:** quieter fields and cards, and collections keep their icon in the sidebar with a small mark
  for locked, private and shared ones. Cards name who added a link only in spaces with several members.

## v0.26.0 – 2026-11-11

- **API tokens:** personal tokens for scripts and apps, read only or read and write, with an optional expiry
  (*Settings → Apps & API*). They reach the links and collections of your spaces, never your account, members
  or locked collections.

### For self-hosters

- With plans, API tokens are part of Pro unless `PLANS_FREE_API_TOKENS=true`.

## v0.25.0 – 2026-11-11

- **Two-factor authentication:** protect your account with the codes of an authenticator app, with ten recovery
  codes in case the phone is gone (*Settings → Security*).

### For self-hosters

- Admins reset the two-factor authentication of an account in the accounts list; `ragbag reset-2fa <username>`
  is the way back in for an admin.

## v0.24.0 – 2026-11-11

- **Import the bookmarks of your browser:** the import takes the bookmarks file of Chrome, Firefox, Safari,
  Edge, Pocket, Raindrop & co. Folders become collections; tags, descriptions and dates are kept.
- **Smart collections:** a collection that shows the results of a search like `#recipe vegan` over the whole
  space.
- **Search:** finds links matching every word; `"phrases"` and exact `#tags` work too.
- **Headlines:** give a link its news feed (RSS or Atom) and its card shows the latest headlines, filtered by
  the words you care about. A dashboard section gathers several feeds.

### For self-hosters

- Plans (`PLANS_ENABLED`, off by default): Free accounts get the `QUOTA_*` limits, Pro accounts the
  `QUOTA_PRO_*` ones. Pro is granted by admins, nothing is sold.
- `SUPPORT_URL` links a donation page in the app.

## v0.23.0 – 2026-11-05

- **Invites for new people:** an invite link lets somebody without an account register and join the space in
  one go. Its preview in chat apps names who invites to which space.
- **Welcome:** a space greets new members with a message of its own, and a new account gets a short
  introduction.
- **Display names:** choose the name others see; the username stays your login.
- **Offline:** without a connection the app says so instead of showing an error page, and iPhones no longer
  zoom into fields.

### For self-hosters

- While `REGISTRATION_ENABLED` is off, invites of instance admins still let new people in.

## v0.22.0 – 2026-11-02

### For self-hosters

- Scheduled backups: `BACKUP_KEEP`, `BACKUP_INTERVAL_HOURS` and `BACKUP_DIR`; the administration lists,
  downloads and triggers them.
- `GET /api/health` checks the database, for monitoring and the container health check.
- `LOG_MAX_AGE_DAYS` limits how long logs are kept, `LOG_ANONYMIZE_IP` shortens the IP addresses in them.

## v0.21.0 – 2026-11-02

### For self-hosters

- Legal pages: imprint, privacy policy and terms of use as Markdown files in `DATA_DIR/legal`, or as addresses
  (`IMPRINT_URL`, `PRIVACY_URL`, `TERMS_URL`). With terms, registering needs accepting them.

## v0.20.0 – 2026-11-02

### For self-hosters

- Security headers: a strict Content-Security-Policy, HSTS over HTTPS, protection against framing.

## v0.19.0 – 2026-11-02

### For self-hosters

- The administration is a page of its own (account menu → *Administration*): overview, accounts, reports and
  backups in one place.

## v0.18.0 – 2026-11-02

- **Delete your account** yourself, with your password. Spaces only you are in go with it.
- **Report a public link** that should not be public.

### For self-hosters

- Admins block and delete accounts and decide about reported links.

## v0.17.0 – 2026-11-02

### For self-hosters

- The first start of an empty instance creates an admin account with a random password in
  `DATA_DIR/initial-admin-password` and leads through a setup.
- Backups of the whole instance in one file (`ragbag backup`, `ragbag restore`, or in the app), independent of
  the database: the way from SQLite to PostgreSQL and back.

## v0.16.0 – 2026-11-02

- **Email:** on instances that send email, new accounts confirm their address, and *Forgot your password?*
  sends a link to choose a new one.

### For self-hosters

- Set `SMTP_HOST`, `SMTP_FROM` and `PUBLIC_URL` to turn email on. Without them nothing changes.

## v0.15.0 – 2026-11-02

### For self-hosters

- Quotas for public instances: links, own spaces and uploaded images per account, collections per space
  (`QUOTA_*`, unlimited by default).

## v0.14.0 – 2026-11-02

### For self-hosters

- Rate limits against password guessing, bot sign-ups and floods (`RATE_LIMIT_ENABLED`).

## v0.13.2 – 2026-10-31

- **Pull to refresh** on phones and tablets, and the app offers a reload when a new version is there.

## v0.13.1 – 2026-10-30

- **Copy link** in the menu of a link.

## v0.13.0 – 2026-10-30

- **Planets:** new spaces start with a random planet as their icon; *Random planet* rolls another one.

## v0.12.0 – 2026-10-30

- **Start space:** choose the space Ragbag opens with; otherwise it is the one you visited last.

## v0.11.0 – 2026-10-30

- **Your own preview images:** upload an image for a link, name the address of one or show none. Links that
  point straight to an image become their own preview.

## v0.10.0 – 2026-10-30

- **Trash:** deleted links and collections can be restored for 30 days.
- **Several links at once:** select links to move, tag or delete them together.
- **Save from anywhere:** install Ragbag as an app and share links to it on Android, or use the bookmarklet.
- **Tags:** the tag field suggests the tags the space already uses.
- **Already saved?** Adding a link that is already in the space says where it is and who added it.

## v0.9.0 – 2026-10-30

- **Previews in chat apps:** a public link to a collection shows its name and description when you send it in
  a messenger.

## v0.8.0 – 2026-10-30

- **Add links from the dashboard:** with a button, or by pasting an address anywhere on it.

## v0.7.0 – 2026-10-29

### For self-hosters

- Request and event logs, optionally into a rotating file: `LOG_LEVEL`, `LOG_FORMAT`, `LOG_FILE`. Failed
  logins are logged as warnings with the IP address, usable for fail2ban.

## v0.6.0 – 2026-10-29

- **Sort links** by newest, oldest, name or domain.
- **Tag chips** above the links of a collection narrow them down to the tags you pick.

## v0.5.0 – 2026-10-29

- **Order of collections:** sort the collections in the sidebar by dragging them, for everybody in the space.

## v0.4.0 – 2026-10-29

- **Locked collections:** hide a collection from your own view until you unlock it with a PIN, against looks
  over the shoulder. Nobody else is affected.

## v0.3.0 – 2026-10-29

- **Public links:** share a collection and its sub-collections with anybody, read-only and without an account.
  Members, authors, reactions and private collections are never shown.

## v0.2.0 – 2026-10-29

- **New links:** links others added since your last visit are marked, counted in the sidebar and listed by the
  bell in the header.
- **Reactions:** react to a link with an emoji.
- **Space bar:** your own order and folders for your spaces.

## v0.1.0 – 2026-10-29

- **Ragbag in Go:** the first release of the new Ragbag, a single program with the app built in, on SQLite or
  PostgreSQL.
- **Public spaces:** spaces can be listed under *Discover spaces* for everybody to join.
- **Collections:** sub-collections as tiles, moving links by dragging them, pasting an address anywhere on a
  collection to add it.

### For self-hosters

- Installation with Docker or as a systemd service (`scripts/install.sh`), the version in the account menu.
  Exports of the former Java version are imported as they are.
