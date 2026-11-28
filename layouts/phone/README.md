# phone layout: cheatsheet

A subset of the `personal` layout for an Android phone. The definition is in the TOML files next to this file; this is the practical guide.

**Idea:** Android's default folders (`DCIM`, `Download`, ...) keep receiving new files as they do now. `bento` is where you put what is already there, so you can back it up, move it to the PC, or find it again.

## Where it lives

`/storage/emulated/0/bento`, shown as "Internal storage/bento" in file managers. Use internal storage, not the SD card: many apps cannot write there.

## Folders

```text
bento/
├── books/                 epub, pdf, papers
├── documents/
│   ├── work/              work documents (not code)
│   ├── personal/          notes, recipes, anything else
│   ├── legal/             contracts, leases, insurance
│   ├── finance/           invoices, receipts, tickets, tax, statements
│   ├── identity/          passport, ID, certificates
│   └── health/            medical records, prescriptions
├── media/
│   ├── photos/            camera photos
│   ├── pictures/
│   │   ├── memes/
│   │   ├── screenshots/   only the ones worth keeping
│   │   └── wallpapers/
│   ├── music/
│   ├── audio/             podcasts, voice recordings
│   └── videos/            films and camera videos
├── programs/
│   └── apks/              sideloaded APK installers
├── config/
│   ├── apps/              exported app settings and backups
│   └── secrets/           password database, 2FA exports
├── rebuildable/           offline maps, offline downloads (skipped by backups)
└── unsorted/              flat inbox for anything you have not placed yet
```

## Where does it go? (Android folder to bento)

| Found in                      | Goes to                                 |
| ----------------------------- | --------------------------------------- |
| `DCIM/Camera` photos          | `media/photos`                          |
| `DCIM/Camera` videos          | `media/videos`                          |
| `Pictures/Screenshots`        | `media/pictures/screenshots`, or delete |
| `Download`, kind known        | the matching folder above               |
| `Download`, kind unknown      | `unsorted`                              |
| `Documents` scans and exports | `documents/<subject>`                   |
| `Music`                       | `media/music`                           |
| `Podcasts`, `Recordings`      | `media/audio`                           |
| `Movies`                      | `media/videos`                          |
| `*.apk` anywhere              | `programs/apks`                         |
| Offline map files             | `rebuildable`                           |
| Password database, 2FA export | `config/secrets`                        |

Never move anything out of `Android/data` or `Android/media` (including WhatsApp media). That is app-private storage. Copy out what you want to keep.

## Rules of thumb

- **Type decides the folder, not status.** Do not create "old" or "archive" folders. A file stays where it is so its path never changes.
- **Not sure? `unsorted`.** It is flat (no subfolders) and meant to be emptied regularly.
- **One home per item.** If two folders seem to fit, pick the more specific one. The scenarios in `scenarios.toml` show the intended answer for common cases.
- **Names:** lowercase, no spaces, hyphens only (`family-photos`, not `Family Photos`). This applies to folders you add, not to file names.
- **Depth:** at most 3 levels below `bento`.
- **Adding a folder:** put it under an existing one and add it to `folders.toml` with a one-line description. Do not add new top-level folders.

## First migration, step by step

1. Create the folders. Material Files or Solid Explorer can create several at once.
2. Add an empty file named `.nomedia` to `documents`, `config` and `rebuildable`, so scans and map tiles stay out of the gallery.
3. Start with `DCIM` and `Download`, the biggest piles.
4. Move, don't copy, files from the default folders, so the old copy cannot linger. If you use cloud photo backup, check it has finished first.
5. Anything undecided goes to `unsorted`. Sort it in a second pass, on the PC if easier.
6. Point the music player at `media/music` and the e-reader at `books`.

## Backup and move to the PC

- Copy the whole `bento` folder with a USB cable, `adb pull /sdcard/bento`, or Syncthing.
- `rebuildable` is marked as skippable in the layout: leave it out of backups.
- `config/secrets` and `documents/identity` are sensitive. Do not put them in unencrypted cloud storage.
- Check the copy against the layout on the PC:

  ```sh
  bento-layout check --layout phone --path <path-to-the-copied-bento-folder>
  ```

  Missing folders and files where a folder belongs are failures. Extra folders are only shown.

## Deliberately left out

- `dev`, `projects`, `games`: desktop things. Android games live in app-private storage. If you start using Termux, add `dev/` with the same four subfolders as the `personal` layout.
- `downloads`: Android's own `Download` folder does this job.
- `programs/bin`: nothing on a phone is on PATH, so `programs/apks` replaces it.
