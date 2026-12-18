# Google Play listing

Everything the Play Console asks for that can live in the repository. The owner pastes it into the Play Console
(an account and payment are needed, so this part is done by hand).

| File | Play Console field | Limit |
| --- | --- | --- |
| `en-US/title.txt`, `bn-BD/title.txt` | App name | 30 characters |
| `en-US/short-description.txt`, `bn-BD/short-description.txt` | Short description | 80 characters |
| `en-US/full-description.txt`, `bn-BD/full-description.txt` | Full description | 4,000 characters |
| `en-US/release-notes.txt`, `bn-BD/release-notes.txt` | Release notes ("What's new") | 500 characters |

- **Privacy policy:** `https://prostuti.com/privacy` (the website's `/privacy` page; change the address if the site
  lives elsewhere).
- **App bundle:** every build of `.github/workflows/build-apk.yml` uploads `Prostuti.aab` as the
  `Prostuti-Play-bundle` artifact, signed with the same key as the APK. Upload that file to a release.
- **Category:** Education. **In-app purchases:** No. **Target audience:** 13 and over is the
  simplest choice for SSC, HSC, admission and job candidates; choosing younger ages brings Google's Families rules.
- **Data safety form:** the app collects a name and a phone number or email when a student signs in (optional),
  practice answers and bookmarks to sync progress, and crash reports. Nothing is sold or shared for advertising.
  Data is encrypted in transit (HTTPS). Students can ask for their data to be deleted.
- **Versions:** after a release, set the new version code as "Latest version code" in Admin → Android app, so older
  phones see "Update available". Raise "Minimum version code" only when old versions must stop working.

## Steps for the owner

1. Create a Google Play developer account (one-time fee) at https://play.google.com/console.
2. Create the app "Prostuti", default language Bangla (bn-BD), add English (en-US) as a translation.
3. Paste the texts from the folders here; upload the 512×512 icon `server/public/icons/icon-512.png`, a 1024×500
   feature graphic, and at least two phone screenshots.
4. Let Google Play manage the app signing key and upload `Prostuti.aab` from the latest Actions run.
5. Fill in the content rating, target audience, data safety and privacy policy sections, then send for review.
