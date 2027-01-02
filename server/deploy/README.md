# Running Prostuti on the server

Production runs without Docker at `/opt/prostuti/server`, as the `prostuti` user, with these systemd units (examples in [`systemd/`](systemd/)):

| Unit | What it runs |
| --- | --- |
| `prostuti-web` | The website, admin panel and app API (`./prostuti`) |
| `prostuti-worker` | Queued jobs (`./prostuti queue:work`) |
| `prostuti-scheduler.timer` | Scheduled tasks every minute (`./prostuti schedule:run`), including error alerts every 5 minutes |
| `prostuti-backup.timer` | The nightly backup (`deploy/backup.sh`) at 03:30 Bangladesh time |

The Docker files in this folder (`docker-compose.yml`, `docker-compose.local.yml`) are a separate way to run Prostuti and are not used by the scripts below.

## First install

On a fresh Ubuntu or Debian server, as root:

1. Install the tools: Git, Go (the version in `server/go.mod`), Node.js 22, PostgreSQL 16 and `curl`.
2. Create the user and the database:

    ```sh
    useradd --system --create-home --home-dir /opt/prostuti prostuti
    sudo -u postgres createuser prostuti --pwprompt
    sudo -u postgres createdb prostuti --owner prostuti
    ```

3. Get the code and make the settings file:

    ```sh
    sudo -u prostuti git clone https://github.com/hello-nur/prostuti.git /opt/prostuti
    cd /opt/prostuti/server
    sudo -u prostuti cp .env.example .env
    ```

    In `.env` set at least `APP_ENV=production`, `APP_DEBUG=false`, `APP_URL`, `APP_KEY` (make one with `./prostuti key:generate --show` after the first build), `DATABASE_URL`, `ADMIN_EMAILS`, the mail settings (`MAIL_*`) and `BACKUP_DIR=/var/backups/prostuti`. Never commit `.env`.

4. Make the backup folder:

    ```sh
    mkdir -p /var/backups/prostuti && chown prostuti: /var/backups/prostuti && chmod 750 /var/backups/prostuti
    ```

5. Let the `prostuti` user restart its own services, so it can deploy without a root password. Run `visudo -f /etc/sudoers.d/prostuti` and add:

    ```text
    prostuti ALL=(root) NOPASSWD: /usr/bin/systemctl restart prostuti-web prostuti-worker, /usr/bin/systemctl status --no-pager --lines=20 prostuti-web
    ```

6. Install the units and start everything:

    ```sh
    cp /opt/prostuti/server/deploy/systemd/* /etc/systemd/system/
    systemctl daemon-reload
    systemctl enable prostuti-web prostuti-worker
    systemctl enable --now prostuti-scheduler.timer prostuti-backup.timer
    sudo -u prostuti /opt/prostuti/server/deploy/deploy.sh
    ```

7. Put a web server with HTTPS (Caddy or nginx) in front of `127.0.0.1:8000`.
8. Create the first admin: `sudo -u prostuti ./prostuti admin:create`.

## Deploy

```sh
sudo -u prostuti /opt/prostuti/server/deploy/deploy.sh
```

It pulls the code, goes on with the script it just pulled, installs frontend packages, builds the server and the frontend, migrates and seeds the database, puts the new version in place, restarts `prostuti-web` and `prostuti-worker`, and checks that `/up` answers. It stops at the first failing step and prints `DEPLOY FAILED` with the step's name. When it finishes, the admin Overview shows the time and commit under **Site health**.

The new server and frontend are built beside the live ones, as `prostuti.new` and `public/build.new`, and swapped in only after the database is migrated and seeded. A deploy that fails before the swap leaves the live site on the version it had, and the script says so: fix the problem and deploy again, without a rollback. Just before the swap it keeps the running version as `prostuti.prev` and `public/build.prev`.

Settings: `APP_DIR` (default: the folder above this script) `HEALTH_URL` (default: `/up` on the port that `prostuti-web` listens on) and `HEALTH_WAIT`, the seconds to wait for it (default 120). If `/up` does not answer in time, the script shows the last error and warns when `prostuti-web` crashed and systemd started it again; the site may still come up by itself, so check it and run the deploy again to record it.

## Deploy from GitHub

`.github/workflows/server-deploy.yml` runs `deploy.sh` on the server when you start it from the Actions tab (**Deploy server → Run workflow**). Merging to `main` does not deploy; check that **Server tests** passed first. It logs in with a key that can only run `deploy.sh`. Until its secrets are set, it skips with a warning.

1. On the server, as root, make sure the `prostuti` user has a shell (`usermod -s /bin/bash prostuti` if `getent passwd prostuti` ends in `nologin`), then make the key:

    ```sh
    ssh-keygen -t ed25519 -N '' -C github-deploy -f /root/prostuti-deploy-key
    install -d -m 700 -o prostuti -g prostuti /opt/prostuti/.ssh
    printf 'restrict,command="/opt/prostuti/server/deploy/deploy.sh" %s\n' "$(cat /root/prostuti-deploy-key.pub)" >> /opt/prostuti/.ssh/authorized_keys
    chown prostuti: /opt/prostuti/.ssh/authorized_keys && chmod 600 /opt/prostuti/.ssh/authorized_keys
    ```

2. In GitHub, **Settings → Secrets and variables → Actions → New repository secret**, add:

    | Secret | Value |
    | --- | --- |
    | `DEPLOY_HOST` | The server's IP address or host name |
    | `DEPLOY_PORT` | The SSH port (leave it out for 22) |
    | `DEPLOY_USER` | `prostuti` |
    | `DEPLOY_SSH_KEY` | All of `/root/prostuti-deploy-key`, then delete that file from the server |
    | `DEPLOY_KNOWN_HOSTS` | The output of `ssh-keyscan -p PORT HOST`, run from your own computer |

3. Run **Deploy server** once from the Actions tab and check it turns green.

A failed deploy shows red with the step that failed. Roll back as below.

## Roll back

```sh
sudo -u prostuti /opt/prostuti/server/deploy/rollback.sh
```

It puts back `prostuti.prev` and `public/build.prev`, restarts both services and checks `/up`. The database is not changed: migrations only add, so the previous version works with the newer database. The code folder keeps the new commit, so fix the problem, push, and deploy again.

If a deploy failed during or after the swap, the next deploy keeps the last good version for rollback instead of the half-built one.

## Textbooks

Students read NCTB's textbooks from Google Drive, which holds a book back for a while when many people open it and never shows a file over 100 MB. A copy on this server always opens. Admin → Textbook files lists every book with its link and the file name its copy must have, and uploads one book at a time. For many books, put the files in the folder yourself:

```sh
sudo -u prostuti mkdir -p /opt/prostuti/server/storage/app/private/books
sudo install -o prostuti -m 640 ssc_phy-bn.pdf /opt/prostuti/server/storage/app/private/books/
```

A copy is used as soon as its file is there; delete the file to go back to Google Drive.

Within 5 minutes the worker starts to cut each new file into single pages, one book after another, in `storage/app/private/book-pages`. From then on a student who opens a page loads only that page, some hundred kilobytes, and never the whole book. Nothing has to be run by hand: Admin → Textbook files shows which books are cut, and what went wrong with one that is not. The pages of a book need as much space as its file, so all 100 files with their pages need about 10 GB. They are not in git or in the backups, because NCTB has the originals and the pages are cut again when they are missing.

## Site speed

The build puts a compressed copy (`.br` and `.gz`) beside every script and style in `public/build`, and the app sends that copy to browsers that read it, so nginx needs no setting for it. File names in `public/build/assets` change with their content, so browsers keep them for a year.

Logos and icons (`/storage/site/`) are kept for a year too, because a new one gets a new name. Pictures in `public/images` keep their names and are kept for a week, so give a changed picture a new name when everyone must see it at once.

nginx speaks HTTP/1.1 until it is told otherwise, and then a phone loads only six files at a time. Turn on HTTP/2, which loads them all together:

```sh
# 1. What is set now. A line with "http2" means it is on already.
sudo grep -rnE 'listen[^;#]*443' /etc/nginx/sites-available /etc/nginx/conf.d
# 2. Keep a copy, then add http2 to those lines.
sudo cp -a /etc/nginx /root/nginx-before-http2
sudo grep -rlE 'listen[^;#]*\b443 ssl' /etc/nginx/sites-available /etc/nginx/conf.d | sudo xargs -r sed -i -E '/http2/! s/(listen[^;#]*\b443 ssl)/\1 http2/'
# 3. nginx loads the change only when the test passes.
sudo nginx -t && sudo systemctl reload nginx
# 4. Prints 2 when it works, 1.1 when it does not.
curl -sI https://prostuti.tech -o /dev/null -w '%{http_version}\n'
```

To undo it: `sudo cp -a /root/nginx-before-http2/. /etc/nginx/ && sudo nginx -t && sudo systemctl reload nginx`. This form is for nginx 1.24, which Ubuntu 24.04 has; from 1.25.1 on, nginx prefers a line `http2 on;` in the `server` block. Caddy has HTTP/2 on by itself.

## Backups

`deploy/backup.sh` writes a compressed `pg_dump` (`prostuti-YYYY-MM-DD-HHMM.dump`) and a copy of the uploaded pictures (`uploads-YYYY-MM-DD-HHMM.tar.gz`) to `BACKUP_DIR`, and deletes backups older than 14 days (`KEEP_DAYS`). It reads `DATABASE_URL` and `BACKUP_DIR` from `.env`. The admin Overview shows the newest `.dump` in `BACKUP_DIR` under **Site health**.

Run one now: `sudo -u prostuti /opt/prostuti/server/deploy/backup.sh`. See when the next one runs: `systemctl list-timers prostuti-backup.timer`.

Backups on the same disk do not survive losing the server, so send them to Google Drive too.

### Copy to Google Drive

1. Make a key for the server in the [Google Cloud console](https://console.cloud.google.com/), in the project that already holds Google sign-in, or in a new one. rclone's own shared key [is being retired during 2026](https://rclone.org/drive/#making-your-own-client-id), so we need ours.
    1. Turn on the [Google Drive API](https://console.cloud.google.com/apis/library/drive.googleapis.com).
    2. In a new project, fill in [Google Auth Platform](https://console.cloud.google.com/auth/overview) with the audience **External**.
    3. Under [Audience](https://console.cloud.google.com/auth/audience), the status must be **In production** (**Publish app**). In **Testing**, Google ends the connection after 7 days.
    4. Under [Clients](https://console.cloud.google.com/auth/clients), create a client of type **Desktop app**. Keep its ID and secret.
2. On the server, as root: `bash /opt/prostuti/server/deploy/setup-drive-backup.sh`

The script installs `rclone` and `gpg`, connects the Drive, makes a backup password, sends the first backup and opens it again to check it. From then on `deploy/backup.sh` puts a copy of each nightly backup in the Drive folder **Prostuti backups** and deletes copies older than 30 days (`DRIVE_KEEP_DAYS`). The server can only see the files it made in that Drive.

The copies hold students' personal data, so they are locked (GPG, AES-256) with the backup password. **Without the password nobody can open them**: keep it outside the server. The settings are in `/etc/prostuti-drive`. Run the script again to see the password or to connect again; delete that folder to stop the copies. The admin Overview shows the last copy, and warns when it is older than 36 hours.

To use a copy, download it from Drive and unlock it, then restore it as below:

```sh
gpg --output prostuti-2026-12-18-0330.dump --decrypt prostuti-2026-12-18-0330.dump.gpg
```

## Restore from a backup

Try a restore on a test database first, then on the real one.

```sh
# 1. A test database
sudo -u postgres createdb prostuti_restore --owner prostuti
pg_restore --no-owner --dbname=postgres://prostuti:PASSWORD@127.0.0.1/prostuti_restore /var/backups/prostuti/prostuti-2026-12-18-0330.dump
psql postgres://prostuti:PASSWORD@127.0.0.1/prostuti_restore -c 'select count(*) from questions'

# 2. The real database (stops the site while it runs)
systemctl stop prostuti-web prostuti-worker prostuti-scheduler.timer
pg_restore --no-owner --clean --if-exists --dbname=postgres://prostuti:PASSWORD@127.0.0.1/prostuti /var/backups/prostuti/prostuti-2026-12-18-0330.dump
systemctl start prostuti-web prostuti-worker prostuti-scheduler.timer

# Pictures
sudo -u prostuti tar -xzf /var/backups/prostuti/uploads-2026-12-18-0330.tar.gz -C /opt/prostuti/server/storage/app/public
```

## Error alerts

Every 5 minutes the scheduler counts server errors (pages and API calls that answered 500) and queued jobs that failed for good. When the count reaches **Alert threshold** in Admin → Settings, it sends an email or SMS, in Bangla and English, to **Alert contact** (or the support email, then the support phone, when it is empty). A threshold of 0 turns alerts off. Email alerts need the `MAIL_*` settings in `.env`; SMS alerts use the SMS gateway set in Admin → Settings.

Server errors are kept for 30 days. The admin Overview shows the count for the last 24 hours.

## Uptime monitor

Alerts only work while the server runs. Add an outside monitor that checks `https://prostuti.tech/up` every few minutes and emails or texts you when it fails, for example with UptimeRobot, Better Stack or Healthchecks.io (all have free plans). Choose a monitor of type HTTP(S) that expects status 200.
