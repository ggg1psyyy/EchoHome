# Changelog

## 3.0.0-ea.22 (Early Access)

It offers emOS 2027.1.0-ea.1 and firmware v3.0.0-ea.18, which is ready for it. **Update an Echo's firmware first, then its emOS.** The database is unchanged (still v34).

### New emOS: 2027.1.0-ea.1

- **After two minutes without a network, emOS starts the firmware anyway**, and the ring empties while it waits. Before, it waited for as long as the network was missing.
- The version numbers now follow the calendar: 2027.1.0 comes after 0.12.
- **The emOS update rewrites the Echo's boot partition.** Keep the Echo powered until it is back in the setup tool. A power cut during the roughly one second of that write leaves an Echo that needs TWRP, a USB cable and the setup wizard. An image that does not start properly is rolled back by itself after three starts.
- EchoMuse's notes describe new WiFi from a phone. EchoHome does not have that yet.

### New in the firmware

- **The Sendspin player starts without a network** and appears in Music Assistant once the Echo has an address.

### Improved

- **The dashboard shows when Identify has ended**, also when it was stopped with the button on the Echo. This needs firmware v3.0.0-ea.18; with older firmware it goes by the time, as before.

## 3.0.0-ea.21 (Early Access)

Identify can now find an Echo you cannot see, and the setup wizard is safer around the boot partition. It offers firmware v3.0.0-ea.17 and emOS v0.12. The database is unchanged (still v34).

### New in the firmware

- **Identify also makes a sound**: the ring flashes for 30 seconds, then flashes and chimes for 15 more. A press of the Echo's action button stops it at any time. An Echo on older firmware flashes for 30 seconds, as before.
- **The listening ring points the right way**: it was half an LED off on the Echo Dot 2nd gen, and it now also works on the Echo Dot 3rd gen and the radar board (EchoMuse #1467, #1475).
- **Reading the WiFi status no longer writes to the Echo's flash** (EchoMuse #1469).

### Fixed

- **Setup wizard:** a stock boot copy that was only half written is no longer trusted, and there is no Cancel while the boot partition is being written (EchoMuse #1433).
- **WiFi change:** it is reported as successful only once the Echo has connected over the new network.
- **An uploaded test build** made after an Early Access release keeps its full version (EchoMuse #1471).

### Changed

- **Identify stays clickable while it runs**; another click starts it over.
- The Python packages in the image are pinned by checksum (EchoMuse #822).

## 3.0.0-ea.20 (Early Access)

It offers firmware v3.0.0-ea.16, whose listening ring points at the voice, and emOS v0.12. The setup tool itself is unchanged, and so is the database (still v34).

### New in the firmware

- **After a wake word, the listening ring gets brighter towards whoever said it** (Echo Dot 2nd gen). It stays plain after a button press, while the Echo is playing something, or when the direction is not clear.
- **The protection against loud peaks could let go too early**, and after 12.4 hours of audio without a pause the speaker could hang. Both are fixed (EchoMuse #1463).

## 3.0.0-ea.19 (Early Access)

SSH can be switched on for an Echo that follows the fleet, and the wizard no longer calls a normal ring a failure. It offers firmware v3.0.0-ea.15 (the ring can no longer stay lit after its animation ends) and emOS v0.12. The database is unchanged (still v34).

### Fixed

- **The SSH switch could not be clicked** while an Echo's Advanced section followed the fleet, which is the default (EchoMuse #1415).
- **Setup wizard:** two segments turning red after two minutes without WiFi are normal and are now described so; a failed boot is one red segment that does not move. The instructions to hold a button are for the Echo Dot 2nd gen only (EchoMuse #1431).
- **Support files** no longer contain WiFi names, IPv6 addresses or the setup tool's own address (EchoMuse #1430).
- **Echo cancel** with no stored value was shown as off with a 250 ms delay. The Echo uses on and 0 ms, and that is now shown.
- **The Approve box is readable** in both themes, and the update notice in Home Assistant no longer shows Docker commands (EchoMuse #1438).

### Removed

- **The app option "Device approval policy"**, which did nothing. The setting in the dashboard is unchanged; a saved copy of the option is ignored (EchoMuse #1434).

## 3.0.0-ea.18 (Early Access)

It offers firmware v3.0.0-ea.14 and emOS v0.12. The setup tool itself is unchanged, and so is the database (still v34).

### New in the firmware

- **Announcements no longer log `KeyError: MediaPlayerState.ANNOUNCING`** in Home Assistant: the player shows "playing" while it announces.
- **Bluetooth proxy:** a device with a steady signal is passed on every 0.5 s instead of every 1 s, for steadier presence in Bermuda.

## 3.0.0-ea.17 (Early Access)

Fixes from EchoMuse for updates and the dashboard. It offers firmware v3.0.0-ea.13 (the microphones reopen when capture ends; a damaged CA file no longer drops the link to plain ws) and emOS v0.12. The database is unchanged (still v34).

### Fixed

- **"Update all" could downgrade an Echo running a newer build** than the release, such as an Early Access one. It now skips it unless forced, as updating one Echo already did (EchoMuse #1394).
- **An emOS update could lose its trial mark** if the Echo reconnected before the reboot, so an image written but not yet booted could be kept without its trial boot (EchoMuse #1395).
- **A dashboard tab that stopped reading** (a sleeping laptop, a stalled browser) held up live updates to every other tab. It is now dropped instead (EchoMuse #1392).

## 3.0.0-ea.16 (Early Access)

It offers firmware v3.0.0-ea.12, whose LED Ring has a Festive effect, and emOS v0.12. The database is unchanged (still v34).

### Improved

- **CI checks every Python file with ruff's full pyflakes set** instead of undefined names only, and the firmware's tests have a coverage floor (after EchoMuse #1384, #1385). The 29 findings were fixed, among them unused imports; the API's error handling got its own tests.

## 3.0.0-ea.15 (Early Access)

The update notification's link opens the dashboard even when EchoHome is not in the sidebar. It offers firmware v3.0.0-ea.11 and emOS v0.12. The database is unchanged (still v34).

### Fixed

- **"Open the EchoHome dashboard" in Home Assistant's update notification went nowhere** unless "Show in sidebar" was on. It now opens the dashboard the way Home Assistant's own "Open web UI" does (from Home Assistant 2026.2; older versions get their own route).

## 3.0.0-ea.14 (Early Access)

It offers firmware v3.0.0-ea.11, whose Sendspin follows the spec (Music Assistant 2.10.7 or later), and emOS v0.12. The database is unchanged (still v34).

### Improved

- **The dashboard and the tests carry invented Echo serials** where real ones were used as examples (EchoMuse #1364).
- **CI checks the firmware with staticcheck** as a ratchet: the 19 findings on record may only go down (EchoMuse #1372).

Both by Wil Bowes.

## 3.0.0-ea.13 (Early Access)

Two wizard fixes, and it offers firmware v3.0.0-ea.10 (built with Go 1.27.5) and emOS v0.12. The database is unchanged (still v34).

### Fixed

- **Wizard step 1 can read the bootloader's unlock state in TWRP 3.2.3**: its BusyBox `od` has no `-A`, so the probe could never read `lk_a` there and reported it unreadable. The bytes are now pulled and decoded in the browser, as the emOS donor check does (EchoMuse #1209).
- **Wizard step 7's serial picker shows only the Echo**, and a USB interface another program holds names adb as the likely holder (EchoMuse #1354).

### Improved

- **Updated:** zeroconf 0.154.1.

Both fixes by Wil Bowes.

## 3.0.0-ea.12 (Early Access)

emOS v0.12, and the wizard's restore refuses another Echo's backup. It offers firmware v3.0.0-ea.9 and emOS v0.12. The database is unchanged (still v34).

### New

- **emOS v0.12** (EchoMuse's): if a WiFi change leaves the Echo without an address for three minutes, emOS puts the previous network back by itself, before the firmware starts; the DHCP client also tries both reply modes. Checked against EchoHome's firmware: it restores the backup the firmware writes, and the DHCP host name keeps working.

### Fixed

- **"Restore escrowed boot image" accepted any boot image**: another Echo's, another model's, or an emOS image from a second wizard run. Backups are now named for their Echo (`echohome-stock-boot-<last four of the serial>-<checksum>.img`) and recorded by this setup tool; a restore refuses another Echo's backup, compares a file it has no record of with the boot partition and asks first, and refuses if a different Echo is now connected. Not yet run on an Echo here; if it ever refuses a backup wrongly, the `dd` line the wizard shows still restores it from TWRP (EchoMuse #1353, by Wil Bowes).

**The emOS update rewrites the Echo's boot partition.** It checks the image before and after writing and rolls back after three boots that never reach the setup tool; an Echo that fails before that point needs TWRP and a USB cable. Keep the Echo powered while it updates.

## 3.0.0-ea.11 (Early Access)

Roll back asks first, the Refused hint points to pairing, and every file the image downloads is checked by sha256. It offers firmware v3.0.0-ea.9 and emOS v0.12-ea.2. The database is unchanged (still v34).

### Fixed

- **Roll back restarted the Echo on the old version at one click**; it now asks first, as the emOS update does (EchoMuse #1322).
- **The Refused hint said to delete the Echo and approve it again**, which can change its Home Assistant entity IDs. It now says to hold the action button for 7 seconds and approve the pairing, and to delete only if no prompt appears (EchoMuse #1322).
- **WiFi scan and switch showed for read-only users**, who could not use them; they now see why. An offline Echo with an update waiting says so beside the greyed-out button (EchoMuse #1322).

### Improved

- **Every file the image downloads at build time is checked by sha256** (the dashboard's scripts and fonts, and the esbuild that compiles it): a CDN can answer with an error page and a success status, and the build now fails instead of shipping it (EchoMuse #1333).
- **The wizard says "Provision an Echo" and "unlocked Echo"**, as it serves the Echo 2nd gen and the Dot 3 too, and names the Echo 2nd gen's USB id (EchoMuse #1340).
- **Updated:** cryptography 51.0.1, bcrypt 5.1.0 and the Python base image. The arm64 image is now built on an ARM runner instead of under emulation (EchoMuse #1337).

All from EchoMuse, by Wil Bowes.

## 3.0.0-ea.10 (Early Access)

A firmware update no longer fails beside an open terminal, and fleet settings say which Echoes keep their own. It offers firmware v3.0.0-ea.9 and emOS v0.12-ea.2. The database is unchanged (still v34).

### Fixed

- **A firmware update to an Echo with its terminal open, or once left open, failed** ("'NoneType' object has no attribute 'send'"), and an abandoned terminal made every later update to that Echo fail until the setup tool restarted. An update now refuses, saying why, while a terminal is open; a terminal whose Echo never connects gives up after 15 seconds (EchoMuse #896).

### Improved

- **Fleet settings name the Echoes a change will not reach**: beside a section an Echo keeps its own settings for ("Kitchen has its own settings"), and after a save ("Not changed on Kitchen: own settings") (EchoMuse #1315).

Both by Wil Bowes.

## 3.0.0-ea.9 (Early Access)

Fleet settings save again on a new install, and the emOS update reaches the Echo Dot 3. It offers firmware v3.0.0-ea.8 and emOS v0.12-ea.2. The database is unchanged (still v34).

### Fixed

- **Fleet settings could not be saved on a new install** (409, "would delete 2 existing settings: sshAuthorizedKeys, sshEnabled"), since 3.0.0-ea.8. The first save also cleans the stored row, so an install already stuck recovers. Upgraded installs were not affected (EchoMuse #1294).
- **An Echo's settings opened before the fleet settings had loaded** could show wrong values and refuse a save; the form now waits for them (EchoMuse #1296).
- **The emOS update refused every Echo Dot 3**: a rebuilt image necessarily states a new ramdisk size on its command line, and that was read as a changed command line. Only that size may differ now; everything else is still compared exactly (EchoMuse #1283).

All three by Wil Bowes. CI now saves settings in the browser and on databases built by earlier EchoHome releases, which would have caught the first (EchoMuse #1295).

## 3.0.0-ea.8 (Early Access)

SSH into an Echo running emOS, switched on per Echo. It offers firmware v3.0.0-ea.7 and emOS v0.12-ea.2. The database is unchanged (still v34).

### New

- **SSH on emOS, per Echo**: under the Echo's USB console settings, a switch and its Ed25519 public keys; the panel shows whether the Echo is listening on port 22 and its host key fingerprint. emOS's init runs the SSH server itself, so it is a way in even when the firmware does not start. Off by default, never set for the whole fleet. Needs emOS v0.12-ea.2, installed by this setup tool's emOS update, and firmware v3.0.0-ea.7 (EchoMuse #1168, by Wil Bowes).

## 3.0.0-ea.7 (Early Access)

The Echo's shell opens again in a dashboard reached through Home Assistant's local address. It offers firmware v3.0.0-ea.6. The database is unchanged (still v34).

### Fixed

- **The shell refused to open (401) through Home Assistant's ingress** when another app had left a `session` cookie on Home Assistant's address: the setup tool read that cookie before the dashboard's own token. The token is now checked first.

## 3.0.0-ea.6 (Early Access)

The wizard's first step no longer hangs on a normally booted Echo, and the link to the Echoes uses the cipher a Dot 2 runs fastest. It offers firmware v3.0.0-ea.5. The database is unchanged (still v34).

### Fixed

- **The wizard's first step on a normally booted Echo**: it crashed or waited forever at "Authenticating ADB…". The browser now keeps an ADB key, and after 20 s the step stops and says to start the Echo in TWRP (EchoMuse #1225, by Wil Bowes).

### Improved

- **Device-link TLS lets the Echo choose its cipher**: a Dot 2 gets ChaCha20, about three times faster on its CPU than AES (EchoMuse #1213).

## 3.0.0-ea.5 (Early Access)

While the setup tool runs, a Home Assistant notification says when an Echo has a firmware or emOS update. The database is unchanged (still v34).

**This version asks for access to Home Assistant's API** (`homeassistant_api`), used only to raise and clear that one notification.

### New

- **Update notifications in Home Assistant**: one notification (the bell) naming the new versions and the Echoes they are for, with a link to the dashboard; cleared once all are up to date. Dismissed, it comes back only for a newer release. None while the add-on is stopped, or with release checks off.

## 3.0.0-ea.4 (Early Access)

The sidebar's icon is a puck, as an Echo Dot is, and the wizard's refusal of an amonet v1 partition table under a v2 unlock now says what owners tried and where to ask. It offers firmware v3.0.0-ea.4. The database is unchanged (still v34).

### Changed

- **The sidebar icon**: `mdi:hockey-puck`, in place of EchoMuse's microphone.
- **The wizard's amonet v1/v2 refusal** says what got other owners past it, that it rewrites the partition table and the bootloader, and to ask on amonet's XDA thread first.

## 3.0.0-ea.3 (Early Access)

A new icon, and it offers firmware v3.0.0-ea.3, whose intercom no longer rings on the Echo that asked for it. The database is unchanged (still v34).

### Changed

- **The icon**: an Echo Dot in a house, for the add-on and the dashboard's tab.

## 3.0.0-ea.2 (Early Access)

Sendspin is paired here and then runs on the Echo without the setup tool, each Echo gets a DHCP name, and EchoHome is the name everywhere. Pair with firmware v3.0.0-ea.2, which this setup tool offers.

**The database is unchanged (still v34).** A `log_levels` option naming `echomuse.*` loggers matches nothing now: the loggers are `echohome.*`.

### New

- **Each Echo gives DHCP a name**: its label as a host name plus the last four characters of its serial (`living-room-00lq`). A rename whose name another Echo already has is refused.
- **Sendspin**: the switch, pairing and play without pairing stay here. Echoes on firmware 3.0.0-ea.2 also have a Sendspin player switch in Home Assistant; the two set the same thing, the last change winning.
- **Each Echo's ESPHome record is announced across VLANs** by the setup tool, as its satellite's already was, with the Echo's own MAC.
- The privacy line says when an Echo is in an intercom.

### Changed

- **EchoHome by name**: the dashboard, the downloads, the add-on's log, the setup tool's network name for new installs, and the container in the compose files.
- **emOS only**: an Echo on FireOS is shown as unsupported and gets no firmware update; the wizard installs emOS.

## 3.0.0-ea.1 (Early Access)

The first EchoHome release: the controller becomes a setup tool. Each Echo is now a Voice Incubator satellite and an ESPHome device of its own, and works with the add-on stopped. Pair with firmware v3.0.0-ea.1, which this controller offers; emOS still comes from EchoMuse.

**The database is unchanged (still v34)**, so going back to an EchoMuse controller keeps your devices and settings. Firmware from before EchoHome cannot be its own satellite and has no voice under this controller until it is updated.

### New

- **Every Echo is its own Voice Incubator satellite**, answering the app on its own wake word, with or without the controller.
- **Each Echo is an ESPHome device in Home Assistant**, added by its address with a key Home Assistant sets: media player, LED ring, mute, action button, ambient light, temperatures, the Bluetooth proxy, and its settings as switches and a select (the wake word microphone).
- **Settings changed in Home Assistant are the Echo's own** and survive reboots with no controller; the dashboard no longer has controls for them.
- **Firmware comes from EchoHome's releases, emOS from EchoMuse's**, each from its own repository (Settings → Release source).

### Removed

- The controller's own voice path: Home Assistant's voice pipeline through the controller, its wake word, barge-in, timers, announcements and media player, the emulated ESPHome satellites and Bluetooth proxy, the Activity tab and its recordings, and the custom wake word models and their trainer. Their settings are retired and no longer sent to an Echo.
- The add-on options for the wake word and the satellite ports.
## 2.27.0

EchoMuse's last release, which this add-on still names until EchoHome's first
general release. EchoHome starts at 3.0.0, in Early Access (the **EchoHome
(Early Access)** add-on), and publishes no image for 2.27.0.

EchoHome is built on [EchoMuse](https://github.com/wilbowes/EchoMuse) by Wil Bowes and the EchoMuse
contributors. The notes for 2.27.0 and every release before it are
EchoMuse's: [https://github.com/wilbowes/EchoMuse/blob/main/controller/CHANGELOG.md](https://github.com/wilbowes/EchoMuse/blob/main/controller/CHANGELOG.md).
