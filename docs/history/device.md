# device/CLAUDE.md — history

The why behind `device/CLAUDE.md`'s rules: incidents, measurements, worked
examples and superseded approaches, moved verbatim from it on 2026-10-28.
Each heading matches a section there. Read the matching section when changing
that area.

## Building the device binary

- 2026-11-21: the EchoMuse imports (#1238 capture, #1237 beamformer and the
  rest) on 00LQ as v3.0.0-ea.4-18-gbcda775, stripped (13.0 MB, uploaded
  through the dashboard): wake word, calls, "stop", mute and the rest as
  before, on the centre mic and on an edge mic. 0SE7 not yet.

- 2026-11-21: an upload of the test firmware to 00LQ failed with "Deploy
  failed" and nothing in the setup tool's log: Supervisor's ingress refuses a
  request over 16 MiB (`MAX_CLIENT_SIZE = 1024**2 * 16`), and every EchoHome
  build was 18.4-18.5 MB (EchoMuse's 13.8 MB, so it never met it). 4.9 MB of
  that was DWARF and symbol tables: `-s -w` makes it 13.0 MB. Release and CI
  now check stripped and at most 15 MiB; a chunked upload stays to do.

- 2026-11-21: EchoMuse's fixes since EchoHome split off (2026-11-17,
  c953097), taken as Wil's commits (cherry-pick -x): the capture read a
  period behind the hardware pointer (#1238, with GoTinyAlsa's AvailMin
  commit d2ab078 on our fork), the beamformer over every period (#1237),
  the Dot 3's AEC (#1229, #1231, #1245), voicing (#1230) and fitted ADCs
  (#1232), the radar's idle mute and volume floor (#1228, #1227), and the
  setup tool's TLS cipher order (#1213). Not taken: the voice path EchoHome
  removed (speech gate #1226, barge #1223, beam lock #1131, announcements
  #1236) and the multi-microphone barge scoring (#1240), which leans on the
  removed scorer; #1245's ReplyTaps went with it. Dot 3 and radar changes
  are as measured on EchoMuse's hardware; EchoHome has neither board.

- 2026-11-20: GoTinyAlsa moves from wilbowes's fork to `ggg1psyyy/GoTinyAlsa`,
  a fork of `Binozo/GoTinyAlsa`. Upstream's master had taken three of the
  fork's four changes (the defer leak #1, frame storage #2, the whole-buffer
  write #3, the playback fix); compared by content, the fork before
  `GetAudioStreamChunked` differed from it only in one comment. That commit,
  Wil Bowes's, sits on upstream's master (5e1a2df) as 2c7122c, his
  authorship kept, and is not offered upstream (his work, not EchoHome's).
  The code equals the old pin 990b29c but for that comment; the firmware
  builds against it.

The Echo Dot runs FireOS 5 (API 22). Standard Go cross-compilation won't work — a custom Docker build environment is required.

**One-time setup:**

```bash
# GoTinyAlsa is a git submodule at the repo root — the wilbowes/GoTinyAlsa
# fork, NOT upstream Binozo. It carries two GetAudioStream fixes: the
# defer-in-loop leak (v2.9.2) and a fresh slice per read (fork PR #1, #607 —
# one reused buffer meant queued batches were overwritten by the next read),
# both now upstream (Binozo/GoTinyAlsa#2). It also carries a PLAYBACK fix
# upstream does not have: WriteFrames blocks signals around pcm_write (fork
# PR #2, #707). tinyalsa's pcm_write ignores the partial count a
# signal-interrupted WRITEI returns, so the rest of the buffer was silently
# dropped — ~15 audible clicks an hour per device, on every playback path,
# before; 0 after. Don't repoint it upstream until that one is there too.
# Fork PR #4 (2026-11-08) added GetAudioStreamChunked for the donut loopback
# (#1139), merged with a merge commit so 990b29c, the commit EchoMuse pins,
# stays reachable from the fork's master; a squash would orphan the pin.
git submodule update --init

# Build the compiler Docker image (from device/)
cd device
docker build -t echomuse-compiler compiler/
```

**The compiler base is pinned by DIGEST, and must stay that way.**
`compiler/Dockerfile` carries the Go toolchain (1.24.0) and NDK
(21.4.7075529) that compile the firmware, so it is the layer sitting
directly on top of FireOS 5 — a 2015 platform that cannot be upgraded. It
was `FROM ghcr.io/binozo/echogo:latest`, a third party's floating tag, and
`release.yml` rebuilds the image **from scratch on every tag push**: every
release was free to pick up a different compiler than the last, with no PR
and no CI signal. The first symptom would be a binary the hardware refuses
to run, which is the one failure here not recoverable from the dashboard.

Moving the pin needs **a real device in the loop**. The host tests and
`go vet` cannot speak to it — they run on amd64 with the host toolchain,
and this image is exercised only by `compile.sh` and `release.yml`, so a
green CI run on a pin change proves nothing about it.

**Compile:**

```bash
cd device
./compile.sh
# Output: build/server
```

`compile.sh` embeds the git version string via `-ldflags "-X .../client.Version=..."`. Dirty trees get a `YYYYMMDD-HHMM-dev` timestamp instead of the tag.

**Run Go tests (host):**

```bash
cd device
go test ./...
```

Tests only cover pure-Go logic — hardware-dependent code is not testable on the host.

**Run controller tests (host):**

```bash
cd controller
python -m pytest tests/        # needs: pytest numpy scipy pyyaml — not the full requirements.txt
```

Controller tests cover the pure-logic modules only (`em_eq`, `em_limiter`, `em_mbc`, `em_scenes`, `em_oww_models`, `em_oww_warmup`, `version`, `em_hostip`, `em_ingressauth`, and the decision modules — `em_linkauth`, `em_button`, `em_shadow`, `em_turnclock`, `em_runbarrier`, `em_announce`) — keep it that way unless you're prepared to pull openwakeword/aiohttp into the test environment. Both suites (plus `go vet`) run in CI on every push/PR (`.github/workflows/ci.yml`).

**Release:** pushing a `v*` tag triggers `.github/workflows/release.yml`, which builds the binary in the compiler image and attaches it to a GitHub release. **Tag with `git tag -a --cleanup=verbatim`** — the annotation message becomes the release body (`body_path` from `git tag -l --format='%(contents)'`), which is what the dashboard shows next to an available update. Write it for the person deciding whether to push firmware to a device they depend on: what changed, what to expect, anything required of them. GitHub's generated commit list is still appended below it. A lightweight tag yields an empty body and falls back to that list, which is a worse experience, not a broken one.

**`--cleanup=verbatim` is not optional if the notes use Markdown headings.**
`git tag -a` defaults to `--cleanup=strip`, which treats a line beginning with
`#` as a comment and deletes **the whole line** — so `## Volume` does not lose
its markers, it disappears entirely. v2.12.0 shipped that way: the notes were
structurally correct in the file, five headings gone from the published body,
and the only visible sign was a wall of paragraphs. Fixing it afterwards means
`gh api -X PATCH repos/<owner>/<repo>/releases/<id> -F body=@notes.md`
(`gh release edit` has no `--notes-file`), and re-appending GitHub's generated
commit list by hand, since the PATCH replaces the whole body.

- 2026-11-19: the compiler's Go moved from the image's 1.24.0 to 1.26.11
  (Dependabot's x/crypto 0.59 / x/sys 0.50 need `go 1.26`). Go 1.25 and 1.26
  change nothing for linux/android arm (their release notes' Ports). Tested
  before the move: the firmware built by the image with 1.26.11 swapped in is
  the same kind of binary (ELF 32-bit ARM, Android 22, /system/bin/linker),
  vet and every Go test passed under 1.26 with -race, and on 00LQ (emOS) it
  ran with no restart, a satellite call, the wake word, the button, both
  mutes, HA media, the ring and the Bluetooth proxy working. Not on
  hardware yet: Sendspin. On emOS the firmware runs against the FireOS
  system partition's bionic and linker, so a FireOS Echo's runtime is the
  one tested. Note: CI's govulncheck step cannot fail the job (`|| true`).
- 2026-12-14: Go 1.26.11 -> 1.27.5 in the compiler, go.mod go 1.27.0,
  x/crypto 0.61, x/sys 0.51, x/net 0.64 (EchoMuse #1339, #1359; Dependabot
  #26). On 00LQ (emOS), test build v3.0.0-ea.9-19-gb5abb1f with no
  controller after a restart: the wake word and a call, the button, both
  mutes, HA media, the ring, the HA switches and the Bluetooth proxy all
  worked. CPU was a little higher right after the first boot and then
  settled about where 0SE7 sits on the older firmware (1.27 makes the Green
  Tea GC the only collector).

## The microphone path (the satellite's)

Playback has a second plane: music rides `0x04`/`0x05` into its own buffer and
is mixed against voice at the ALSA write, so a voice turn **ducks** music
rather than pausing it. The rules for that mix — the constant-slew ramp, the
per-sample interpolation, `music_flush` vs `speaker_flush` — are under
"Ducking" in `controller/CLAUDE.md`.

Each mic buffer passes through, in order:

On the hardware reference the AEC stage cancels **all seven microphones**
and passes on the one the beamformer chose (see "One filter per microphone"
below); the diagram is the path the chosen one takes.

Note the real buffer cadence: GoTinyAlsa's `GetAudioStream` reads the whole ALSA buffer per chunk (PeriodSize 512 × PeriodCount 5), so the mic pipeline runs on **160ms batches of 2560 samples**, not single 32ms periods. Anything assuming 512-sample buffers must handle multiples (this silently disabled AEC for four releases — see `aec.Process`).

- **2026-11-06: the beamformer had the same bug.** `Process` decoded only the
  first 512 frames of each 2560-frame batch and stepped its smoothers, baseline
  and lock-back ring once per call, so it analysed 32ms of every 160ms and
  every time constant ran 5x long: lock-back window 10.24s (meant 2.05s),
  top-8 burst 1.28s (meant 256ms), warm-up 16s (meant 3.2s). A loud voice
  elsewhere in the room up to ~10s before the wake word could win the lock.
  It now analyses every 512-frame period in whatever it is handed, carrying a
  partial one over (`TestAnalysisIndependentOfBufferSize`). Same change:
  `angle` in auto mode was the loudest smoothed direction, not the locked
  mic, so the LED arc could point away from the audio. Found by an external
  review (Codex) of the mic pipeline.

The always-on wake stream (`mic_start` without `lock_mic`) is **ungated and AGC-free**: every 32ms period is sent continuously (batched into 80ms frames) so openwakeword scores an uninterrupted stream, and no adaptive gain state can drift with room noise. The VAD gate and AGC apply only to bounded `lock_mic` turn streams (button-triggered), which get a fresh `ResetAGC()` per stream.

- **Beamformer** (`internal/beamformer/`) — selects the perimeter mic with the highest onset energy ratio (fast/slow EWMA) at voice turn start, then locks for the duration. Its `extractChannel` also applies the fixed mic gain (`micGainDb`, default +24dB) against the full 24-bit sample before quantising to S16 — captured speech sits at ~−70dBFS, so gain must happen pre-truncation to recover real resolution. `vadThreshold` stays in pre-gain units (the device scales it by the gain internally). **It is a selector, not a summing beamformer, and that is settled — do not propose delay-and-sum.** A frequency-domain implementation (exact FFT phase shifts, no interpolation artefacts) exists in `device/tools/bf_capture` and was measured as only marginally better than mic selection. The reason is the 72mm aperture, not the code: diffuse-field noise coherence is 0.84–0.99 below 1.5kHz where speech energy lives, so a sum has almost nothing uncorrelated to cancel, and 36mm adjacent spacing puts spatial aliasing at 4.76kHz — a working window of roughly 2–4.7kHz. Superdirective/differential beamforming is the only class that works at this aperture and it trades against white-noise gain (20dB+ amplification of sensor self-noise) on unmatched capsules across four ADCs. Full derivation and the coherence table are in SETUP.md's mic-array section (SETUP.md is the architecture reference; the chronological log is JOURNAL.md, the rooting prerequisites docs/rooting.md). **Far-field reach is therefore not a beamforming problem here** — it is room noise floor, distance and placement; the single-channel levers (`nsAsr`, wake model) are the ones that exist. **Reopened by Wil on 2026-10-14** for superdirective, with the metric
  set as wake word and commands at normal voice in household noise. On quiet
  captures delay-and-sum gave +1.4dB speech-to-noise over the centre mic and
  superdirective +2.9dB at diagonal loading 0.1, falling to -4.2dB at 0.001;
  gain mismatch between the mics is within about 1dB, and correcting it moves
  nothing (2026-10-19). What does is the quiet-room noise being about a third
  mic self-noise (magnitude coherence 0.82-0.87 at 150-500Hz, against about
  0.99 for diffuse sound at 36mm), which superdirective amplifies. So quiet
  captures cannot rank beams; noisy-room captures (TV at an angle, fan, the
  Echo's own music) decide, and until they do the selector stays

- **AEC** (`internal/aec/`) — speexdsp echo canceller (vendored C, SpeexDSP-1.2.1), whole mic path including the wake stream; far-end reference tapped at the speaker ALSA write (every period incl. silence), delayed by `aecDelayMs` — **keep 0**: the mic side's 160ms batch reads absorb the speaker's output latency, and higher values make the echo non-causal (zero cancellation). The mic ALSA ring is only 160ms deep, so >160ms capture stalls silently lose whole batches (~every 20–30s in steady state, load-correlated); an occupancy governor trims the resulting reference backlog **without resetting the filter** — the trim restores the alignment the filter converged against, and the reset that used to live there thrashed convergence to ≤5dB (the v2.7.8 fix). `[aec] att=`/`far:` telemetry logs ~1/s during playback; `[mic] clock/stall` lines track capture loss. `far:` carries `rms`, `mean` and `peak` — **rms alone cannot tell audio from a constant offset**, since both read high, and that ambiguity cost an evening on #117 where the device was writing rms≈4000 to a codec while every speaker stayed silent. `mean≈±rms` with a small peak-to-peak is a DC offset; `mean≈0` with peak well above rms is real audio and the fault is downstream. Note this tap sits after the (L+R)/2 downmix and 3:1 decimation, so DC survives intact but `peak` is mildly smoothed — read it as a floor. It reports only while `aecEnabled`, so a diagnosis that needs it must not have AEC turned off. Default off (`aecEnabled`); ~14dB per response, held across turns

  **Implemented (#385), detected rather than assumed.** `beamformer.EchoRef`
  pulls ch8 out of the same raw period the mic channels come from, and
  `aec.ProcessWithRef` cancels against it with no ring, no `aecDelayMs` and no
  occupancy governor — all three are bypassed on that path, and `WriteFar`
  returns early so nothing fills a ring nothing drains. Measured 41.2dB in the
  unit test with the real 33-sample offset and polarity inversion applied.

  **One filter per microphone (#814, 2026-10-08).** The echo path from the
  speaker differs per microphone, the wake stream reads the centre one, and
  each turn locks to whichever edge microphone heard the wake word best and
  holds it through the reply. One filter after the selection is therefore
  converged on the LAST turn's microphone when the next turn starts, which is
  when the wake sound plays. Measured on 15LE from a raw capture: a filter
  learnt on a microphone removed 24-26dB of the wake sound on that microphone
  and between 23dB and MINUS 7dB on another (ch0/1, ch3/4 and ch2/5/6 share a
  path; across those groups it does nothing or adds echo). The same night a
  wake sound reached speech-to-text at -6.4dBFS, above the speech, and a
  command lost the word naming its room. `aec.ProcessMicsWithRef` runs a
  state per microphone on every period (`beamformer.MicChannels`,
  `OutputChannel`), so all seven are converged whichever is chosen: on that
  capture the second turn's wake sound, on a different microphone from the
  first, went from 6.2dB removed to 26.2dB. Cost: 6.04ms per 32ms period for
  the seven on an Echo, 19% of a core (JOURNAL 2026-10-03), while something
  plays. The six not in use rest after 256ms of a bit-exact silent reference
  (`quietHold`) and resume on the first frame that is not, which is the wake
  sound's first frame; a rested microphone cancels the same as one that never
  rested (35.1dB both in the test, over room noise). First run on 15LE: 17.6
  to 23.7dB of the wake sound removed on four turns across three microphones,
  leaving it 7.5-11.1dB below the speech where at the microphone it is 9-12dB
  above, and speech within 0.2dB. The saved echo paths are one file for the seven
  (`aec_echo_path.v2.bin` since #975), all or nothing on load. **Hardware reference
  only**: the software tap's ring is drained once per period and keeps one
  filter on the microphone in use. The beamformer still chooses on RAW
  energy, so playback still biases the choice; choosing on cancelled audio is
  the next step in #731. `ProcessWithRef` and the single saved path remain
  for `tools/aec_replay` and the tests, and the firmware no longer calls them.

  **The detector is deliberately narrow, and the narrowness is the point.**
  A reference channel is BIT-EXACT ZERO when nothing plays *and* carries audio
  when something does; only both together promote it (`data.go`,
  `noteEchoRef`). "Has energy" alone would promote a genuine microphone on a
  board that wires ch8 differently, and cancelling the near end against
  another mic is far worse than not cancelling at all. Confirmation is
  one-way — a device that flipped sources every time the room went quiet would
  throw away a converged filter for nothing. `EM_AEC_HW_REF=off|on` overrides
  it; an env var and not a config key, because this is a property of the board
  rather than a user preference, and it exists so the two paths can be A/B'd on
  one device without a controller round trip.

  **The reference needs no volume scaling, because the volume is applied
  before it.** Until 2026-09-24 the volume was the DAC's own digital control,
  downstream of the loopback, so every volume change was an echo-path gain
  step the filter could only find by re-converging — cancellation collapsed
  to −1.7dB after a change and took 3–4s to recover (2026-08-29), fixed then
  by multiplying the reference by `10^((level−127)/40)`. Volume is now applied
  to the PCM in the speaker's write loop (`speaker/swvolume.go`) with the DAC
  held at unity, so the loopback and the software tap both carry post-volume
  audio and the scalar is gone. The saved echo path is unaffected: it was
  learned against a reference already scaled to the same level. **Do not
  reintroduce a scalar** — it would apply the volume twice.

  **Unity gain on the extraction, non-negotiably.** Mic channels get
  `micGainDb` (+24dB default) applied pre-truncation because speech sits at
  ~−70dBFS; the reference is playback at −7.3dBFS, and the same gain on it is
  17dB of hard clipping — which does not merely cancel badly, it teaches the
  filter a distorted echo path. Pinned by test.

  **The hardware has been handing us a sample-aligned reference all along, on
  Ch7/Ch8** (measured 2026-08-29 — see SETUP.md's Mic Array section). Those
  two channels are not unconnected mics: they are a stereo loopback of the
  device's own playback, Ch7 left and Ch8 right, present unconditionally with
  no mixer change. It is every third sample of the bytes we write to ALSA
  (aliased, see below), so the win is not fidelity, it is that the
  reference arrives **in the same TDM frame as the mic samples**. The offset is
  fixed by hardware at +33 samples (2.06ms, polarity-inverted) instead of being
  inferred, which is what `aecDelayMs`, the occupancy governor and the
  capture-stall trim all exist to approximate. Anyone rebuilding this path
  should start there rather than tuning the delay further.

  Two bounds. It is **pre-DAC** (unchanged across a commanded 33.5dB DAC cut,
  which is why moving the volume into software made it post-volume). And it
  does not represent the acoustic echo once the DAC clips: at index 170 the
  mic's loudest component is the *seventh* harmonic while the reference stays
  a clean fundamental. Unreachable in shipping firmware, since the DAC is held
  at unity (127) — but it is a hard reason never to raise that.

  **It is also ALIASED, so the canceller is never handed it as captured
  (#975, 2026-10-18).** Ch8 keeps every third sample of the 48kHz output with
  no anti-aliasing filter: tones at 9, 12, 15 and 20kHz land in ch8 at 7, 4, 1
  and 4kHz at full level, while the mics, filtered by the codec, show nothing
  there. Music always has content above 8kHz, so the canceller chased signal
  the echo does not contain: pink noise through the firmware measured 1dB of
  cancellation. `internal/aec/dealias.go` finds ch8's position in the
  firmware's own 48kHz output by exact match (every third sample, ±1 LSB) and
  hands the canceller those output samples decimated through a 95-tap
  low-pass: 25dB on VVV, 22dB on 15LE, 17-22dB on C95, and barge-in over loud
  bass-heavy music at 70% went from 1/5 to 4/5. With no match (nothing feeding
  the tap, or a board whose loopback is filtered or scaled) ch8 is used as
  before, so a board needs no setting. **Do not "simplify" this back to ch8**:
  the plain channel passes every test that plays nothing above 8kHz, and the
  capture refuses 48kHz, so it cannot be fixed at the source. The search runs
  on a copy outside the speaker's lock (#866), backs off after three misses
  and allocates nothing once locked. Saved echo paths learnt against the
  aliased reference are versioned out (`aec_echo_path.v2.bin`; the old files
  are deleted at start). Shipped with it: while the canceller is armed the
  mics are extracted 6dB below `micGainDb` and the 6dB is given back after it
  (`aecHeadroom`), because at 24dB loud playback clipped the extraction (943
  samples a minute) and cost a wake word. The overall gain is unchanged.

- **Barge-in** (controller-side `_barge_watcher`) — wake word spoken during TTS cancels playback (device does a stateful `speaker_flush`: drains buffer + discards until stream EOS, since the rest of the stream is typically still in TCP buffers; controller-side, both `stream_speaker` and the post-playback drain sleep race `cancel_event`). `bargeInThreshold` is used as-is and sits *below* `owwThreshold` by design (0.05–0.10): echo at the mic is ~25dB louder than the person, so speech-over-TTS scores are depressed (~0.3–0.5 observed), while converged self-echo scores 0.002–0.003. **A barge must abort HA's run before starting the interrupting turn** — see the voice backend section in `controller/CLAUDE.md`

- **AGC** (`internal/processor/`) — lock_mic turns only; release is frozen during silence (RMS speech flag), preventing noise floor amplification. (Device-side RNNoise NS was removed 2026-07-12 — noise suppression is controller-side now: `em_ns.py`/DTLN on the ASR-bound stream, per-device `nsAsr` flag)

- **VAD** (lock_mic turns only) runs on pre-NS/AGC audio; opens gate after `VAD_SPEECH_MS` of speech, closes after `VAD_SILENCE_MS` of silence, then sends an end-of-speech sentinel

- **2026-11-03, the Dot 3 woke 1 time in 5 beside the radar's 5 of 5** (41C8
  and 035T side by side, normal voice, "Hey Verona"). Not mic gain: on the one
  wake both heard the Dot 3 was louder by only 1.2 dB, noise floors matched
  (0.0074 vs 0.0066-0.0122), and a raw capture puts its four mics at -65 dBFS
  against a Dot 2's -63..-65 in the same quiet room. Its wake stream is ONE
  corner mic (ch1, no centre mic), so the leading suspect is the body shading
  that mic from a talker on another side; not yet tested per corner. Its high
  clip count (29,631 in 13 min, against hundreds on a Dot 2) came while it
  played, i.e. its own speaker into its mics.
- **2026-11-03, superdirective beams are the direction** (Wil), for the Dot 2
  and the Dot 3, still gated on noisy-room captures. The 10-14 "noisy" run
  (`log-noisy.txt`) was SYNTHETIC: quiet-room takes with their own noise
  raised 12-30 dB, so a real TV/fan/music/own-reply capture has never been
  made. Commercial devices (Echo, HomePod, XMOS-based satellites) cancel echo
  per mic, form fixed directional beams and score the wake word per beam or
  best stream; none uses one raw mic or a plain sum. Tooling for the capture:
  `device/tools/capture_session` with the bench raw tap.

### The speaker's voicing (stock sound, #229, 2026-10)

**Firmware that announces `stock_sound` always voices its own speaker; there
is no key to turn it off** (Wil, 2026-10-22: replace the legacy sound as soon
as possible). **The voicing is board data** (`board.Speaker.Voicing`,
`pkg/board/voicing.go`, Wil 2026-10-24): every number is measured on that
board's driver, so a board with none (radar, until it is measured) plays the
plain chain with its own bass band and does not announce `stock_sound`, and
`outchain` clears `StockSound` from the params in force so the speaker keeps
the plain law. While the chain runs on the device and no plug is in the jack,
the order is volume → user EQ → driver correction → bass guard + three upper
compressor bands → limiter (`outchain`, with `speaker.refreshStock` choosing
the law). **The law is on only with a voicing** (`stockLawOn`, #1028):
`DefaultParams` asks for the profile on every board, and the chain clears it
only on its own copy, so radar applied the law with a nil voicing and
panicked on every connect (035T, 2026-10-24, four restarts). With a plug in, or behind a controller that processes the audio
itself, the plain chain and the old law stay, because the correction is for
this driver and nothing else.

- **Volume law** (`StockVolumeDb`): the plain 0.5dB per level lifted by the
  voicing's `CeilingDb` (biscuit: 10dB), so unity is level 107 and the top 20 levels push into the compressors. Applied
  in float BEFORE the chain. Stock's own 31-step table was measured and
  dropped: uneven presses, and its top 30% bought compression, not loudness.
  The volume-button tone follows the law in force (`CueVolumeGain`), capped
  at unity because it is mixed after the chain.

- **Correction** (`em_eq.CORRECTION_*`, biscuit's `Voicing`): picked by ear on
  2026-10-18 between stock's curve and the measured inverse (Yeti Nano, 30cm),
  with an 80Hz high-pass and a 65Hz notch, since boosting where the driver
  cannot radiate is what distorted the first trial. A voice-plane filter
  (`VoiceFilter`) shapes replies only.

- **Compressor bands**: the upper bands need a smoothed attack (10-20ms) and
  a hold; instant attack was the grit heard at every volume on 2026-10-16.

- **The bass guard is held on** whatever `bassGuardEnabled` says (`apply`),
  and the dashboard hides that switch for an Echo announcing `stock_sound`:
  the voicing was tuned with it on and drives the chain past full scale near
  the top.

- **The user's EQ presets are relative to this voicing**, so Flat is the
  voicing and refining it moves everyone with it. Changing a preset's own
  values strands whoever chose it at "Custom", which is why schema v32 had to
  reset the old Speech/Music presets: they were partial driver corrections
  and stacked +4-8dB at 250Hz on this one.

Python (`em_eq`, `em_mbc`, `em_volume`) is the reference, with biscuit's
numbers, and Go is held bit-exact to it by `outchain/testdata` vectors; regenerate with
`gen_vectors.py` after any change to either. The model, captures and stock's
own files that informed it stay off the repo (Amazon's).

- **2026-11-17, the echo canceller is near its linear ceiling; the rest is
  non-linear** (Fable, offline, 15LE's 11-06 captures;
  `/root/em-diag/fable-2026-11-16-aec/REPORT.md`, local only). Speex settles
  at 15.5dB against 17.5dB for the best per-bin least-squares filter; it
  neither diverges nor freezes under real double talk; 98.6% of the echo's
  energy arrives within 16ms, so tails of 32-256ms all give 15.4-15.9dB; a
  saved path from another room still starts 4dB above cold. The residual is
  12-33dB above the noise floor at 300Hz-2kHz and scales 1:1 with level:
  non-linear (speaker or chassis), at a talker's level at 1-3m. Not measured:
  the donut (the only loopback capture predates #1139 and is zeros), level
  dependence (every capture is at volume 89), A53 timings.
  - **Frame 1280 / tail 80 adopted.** The firmware's own `aec_replay`, same
    captures: steady +1.3 to +2.3dB on replies, music unchanged; cold start
    slower through second 4 (once per Echo, the v2 path does not carry over);
    warm about even in the first second, ahead after (mix1 trails at second 4,
    11.9 vs 14.0, level by 6).
  - **Choosing the turn's microphone on cancelled energy is NOT a win**
    (local branch `wip/lock-after-cancelling`, `tools/lock_replay` there). At
    each real barge: talker at 1m, the best microphone 6/6 (+2 to +7dB
    talker-to-residual); at 3m, worse 4/9, better 2/9, because the bursty
    residual on ch3/ch4 wins the onset ratio after cancelling too. The premise
    (raw onset favours the echo-hot microphones) skipped the per-microphone
    baseline in the ratio. The beam bank is where this is decided.
  - The bench post-filter moved real-barge recall +0.05/+0.08/-0.21 (n=17):
    keep it off the single-microphone wake path. AEC3 and speex's preprocess
    suppressor stay dropped: no new evidence.
  - Lock()'s baseline smoother (`baselineAlpha` 0.995) advances once per
    Process call, a 160ms batch, so its time constant is ~32s, not the ~10s
    its comment says.

## Key Go packages

| Package | Role |
|---------|------|
| `cmd/server.go` | Entry point: wires hardware, callbacks, and clients together |
| `internal/client/control.go` | WebSocket client to controller `/control` — registration, message dispatch |
| `internal/client/data.go` | WebSocket client to controller `/data` — mic streaming, speaker playback |
| `internal/server/` | Local state machine: mute, volume, LED mode priority |
| `internal/config/config.go` | Global runtime config; env var defaults, overridden by controller push |
| `internal/bindings/` | Hardware drivers: mic PCM, speaker PCM, LED I2C, button evdev. None of them names hardware by number: each opens what `pkg/board` resolved (see "Boards" below) |
| `pkg/board/` | Which board this is (idme `device_type_id`), where its parts are BY NAME (`Hardware`), the lookup (`Resolve`), and the emOS thermal tuning. `guard_test.go` fails on an event number, i2c bus address, pcm path or `NewDevice` with literal numbers anywhere outside this package |
| `internal/bindings/als/` | Ambient light (ams **TSL2540** on i2c). Android does not expose it AT ALL — `dumpsys sensorservice` reports an empty list, nothing under `/sys/class/sensors`, no input device; it is visible only on the raw i2c bus, the same shape as the mute LED being on a different GPIO than the vendor HAL believed. Resolved **by name, not address** (`0-0039` is an enumeration accident). **The bus listing is not a hardware inventory**: both ALS names are registered by Amazon's board file, so a `tsl2540` at 0x39 and a `tsl2584tsv` at 0x29 appear on every unit whatever is soldered on (`modalias` is static kernel data). Which one answers differs by batch — ours have the 2540 and nothing at 0x29 (`taos_probe() err = -6`, ENXIO), the `G090LF096` batch has the 2584 instead, reachable only through IIO at `/sys/bus/iio/devices/iio:device0` (#90). A second-sourced part, not a driver fault, so the board lists both (`board.LightSensors`, tried in order: the 2540's `als_lux` on i2c, then the 2584's `illuminance0_input` on IIO), never a looser `tsl` match. **Never read the 2584's `calibrated_lux`**: its `parse_alscal_idme()` kfree()s a pointer strsep() has moved, which corrupts kernel memory and surfaces later as an oops or a watchdog reset (#90, found by the reporter in `drivers/misc/tsl2583.c`; a test fails on the name in any firmware string). `illuminance0_input` is safe only when the idme `alscal` string has an `ams_0_0` baseline: `get_baseline()` (compiled into the FireOS 5 and 6 kernels, checked by its strings) otherwise leaks its copy and logs two lines on every lit read, so without one the status is `unsafe` and the sensor is not read. The **boot log is the real inventory** — both drivers probe on every unit and log what replied — but `dmesg` rolls, so it needs reading soon after a reboot. Never `unbind` the driver to experiment: it succeeds, leaves the `als_*` attributes in place, and the next read hangs the device until a power cycle. **Polled every 5s, not every 1s, and the reason is the kernel log rather than the syscalls.** The driver prints a line on every read under its darkness threshold (`tsl2540_get_lux: darkness (0 <= 10)`), so a 1Hz poll is ~86,000 kernel lines a day — and it only fires in the dark, so it runs all night, which is exactly when a device sits idle and a crash most needs explaining. Measured on EFF 2026-09-04: the whole log ring was that one line and `messages.last` had reached 609KB. The cost is not disk — MediaTek's ram_console is the ONLY crash channel this kernel has and it is a fixed-size ring we do not control, so anything filling it evicts the evidence. `MinInterval` already refuses to report more often than every 2s, so 1Hz was finer than the reporting floor it feeds; if #296 ever wants faster, make the poll adaptive rather than paying a permanent flood. `Lux()` returns **nil, never 0** — a covered sensor reads a genuine 0. `Watch` reports a step change immediately (25% relative, 10-lux floor, measured noise ±1.5%); the steady value rides the ~30s stats tick. `Report()` says **why** there is no sensor (`ok`/`no_chip`/`no_attribute`/`unknown`, plus every i2c name it saw) and rides the register message as `ambient_light_status` — absence used to be logged only to the device's own stdout, which support bundles do not collect, so two users could not be told apart without a shell session (#90). The whole bus is enumerated **before** matching: returning at the match truncated the list on working devices, which is exactly the side you compare against |
| `internal/bindings/jack/` | Headphone jack detect (`/sys/class/switch/h2w`, mediatek accdet). Polled, not evented — the ACCDET input node reports no keys on this hardware. `Watch` dispatches the state it STARTS in as well as every change: accdet is edge-triggered and a boot has no edge, so a device booted with a cable in got no correction at all. The callback (`PcmSpeaker.SetJackRouting`) owns both positions — the amp switch, and the `HP Driver Gain Volume` that accdet drops to the floor of its range on insert and nothing used to raise. Output *destination* is still physical, done by the jack's own switch contacts, so no mux layer should be driven — but level is ours |
| `internal/outchain/` | Speaker output chain — EQ → bass guard → limiter — run on the MIX at the ALSA write, after the duck and before the taps. A port of `em_eq`/`em_mbc`/`em_limiter`, held **bit-exact** to vectors the Python generates (`testdata/gen_vectors.py`), on the host and on VVV's A53. Inactive until the controller's ack carries `output_chain`, so it never runs twice. Processing is mono (L+R)/2 written to both channels — exact, since the wire is mono. Idles after ~2 silent periods, so a quiet speaker costs nothing. **Cost on VVV, 2026-09-22: 1.9ms per 42.7ms period at defaults (4.4% of one core), 2.6ms worst case (shaped EQ + speech boost, 6.2%)**, only while audio plays. Most of it is per-sample `Log`/`Exp` in the guard and 13 biquads; a `%` in the limiter cost a runtime divide call per sample, since Go's 32-bit ARM build has no divide instruction |
| `internal/sendspin/` | Sendspin player (#89, EA): Music Assistant connects to the Echo directly for synchronised multi-room audio. Noise KKpsk2 responder, token pairing, the spec's Kalman time filter, FLAC decode, and a **pull** scheduler: `PcmSpeaker.SetMusicSource` makes the write loop read the substream's ALSA `delay` each period and ask for the audio due when that period reaches the DAC — the `0x04` plane plays in order and has no timestamps, so a push could not place anything. Consulted only while `0x04` is empty (HA wins), and the player reports itself taken while `0x04` has anything. **Speaks aiosendspin 9.1.1's wire, which disagrees with the spec in seven places** — EchoMuse's `docs/audio-states.md` §6.4 lists them; re-run `tools/sendspin_interop/run.sh` against any new aiosendspin before trusting a Music Assistant upgrade. Held to references rather than readings: the time filter to aiosendspin's to the microsecond, FLAC bit-exact against its encoder, the token and Sentinel psk_id to the spec's vectors. **It is the first thing on the Echo that LISTENS, and emOS drops inbound** (init's `firewall()`): `internal/firewall` inserts an ACCEPT for 8928 before `Start` advertises and removes it on every stop, so an Echo with Sendspin off stays outbound-only. Without it the player logs "listening" and every connection times out, and Music Assistant does not list the player at all, so it looks like discovery failing. First heard on 15LE (emOS 32-bit) 2026-09-30: play, duck, seek, volume both ways, pause/resume, discovery. 2026-10-01, 15LE + C95 grouped: in sync by ear, 0.1–0.4ms self-reported, corrections 2–7/min settled (bursts to ~300/min for a minute or two), playback cost below what /proc resolves, both players stop in the same second as the controller link and resume with it, and a Music Assistant left/right stereo pair works with the mono player (MA picks the channel before encoding). `[sendspin] playing:` logs the counts once a minute. The occasional crackle was dropped audio, not corrections: tinyalsa's `pcm_write` discards the rest of a signal-interrupted write, fixed in the fork (see the GoTinyAlsa note above). `OutputClock` gates any reading over 3ms from prediction and `pullSource` brackets its status read with two clock reads (#710) |
| `internal/wifi/` | Safe WiFi network change with auto-rollback (wifi_change/wifi_commit/wifi_scan control messages; pending-marker recovery at startup). Reload path is `svc wifi disable/enable` ONLY — see package comment for the hardware-proven constraints. **An SSID is 0–32 arbitrary BYTES and is handled as bytes** (`ssid.go`): decoded from wpa_cli's printf_encode, carried as `ssid_hex`, compared as bytes, and written quoted when wpa_supplicant's quoted form can hold it (it reads to the LAST `"`, so quotes and backslashes are literal) or as hex when not. Until 2026-09-19 every path refused `"` and `\`, trimmed spaces, and wrote escaped text back as a different network — and the emOS wizard put SSIDs into a shell command |
| `internal/bluetooth/` | BLE proxy — raw HCI passive scan over `/dev/stpbt` (single-owner, so Android's Bluedroid is durably `pm disable`d first), parsed into adverts and forwarded to the controller. `emit.go` decides which of them are worth sending; see "The BLE proxy" below, and read it before changing the scan cadence or the filtering |
| `pkg/led/`, `pkg/mic/`, `pkg/speaker/`, `pkg/buttons/` | Hardware abstractions (interfaces) |

- **2026-11-02, FireOS's WifiService rewrites `wpa_supplicant.conf` from
  memory on `svc wifi enable`**, so restoring a backed-up conf by copying it
  and toggling WiFi does nothing (VVV lost its network that way). Change WiFi
  through the firmware's own wifi change path, never by copying the conf.
- 2026-11-02: on 64-bit emOS (no busybox payload) the shell's `nslookup` and
  `wget` are Amazon's bionic builds, which resolve through netd's
  `dnsproxyd` and so fail; the firmware resolves since #1085. Debugging only.

- **2026-11-10, Sendspin asks for stereo Opus** (Wil: stereo from the
  source, downmixed on the device where the output is mono). libopus 1.5.2
  decoder, fixed point with NEON, measured on VVV at 1.3GHz with 60s of
  synthetic audio: stereo 128k **2.14%** of one core, 160k 2.22%, mono 64k
  speech 1.42%, music and speech at once 3.53-3.62%, three identical runs.
  Mono FLAC, what it replaces, was 3.28% (PR #271), at about three times the
  bytes. Firmware +193KB. Built from libopus's own source lists with the NDK
  clang in echomuse-compiler: no cmake; the encoder needs OPUS_SOURCES_FLOAT
  (analysis.c), the decoder alone does not.
- **2026-11-10, Music Assistant 2.10.9 pins aiosendspin 10.2.1** (dev: 10.3.0),
  not the 9.1.1 the interop test was written against. 10.x always sends the
  13-byte chunk header; renames `decode_token` to `decode_psk_token` with the
  `SP:0` token format unchanged (an Echo's token still pairs); and wants
  `client_id` in a `PairingAttempt`. The interop test now runs both versions.
- **2026-11-10, `client/state` carries the delay under both names.** 9.1.1
  reads `static_delay_ms`, 10.x `output_delay_ms` (it maps the old key, logs
  "non-compliant client ... pre-rename" twice per connection, key and
  `set_static_delay`, and aiosendspin #393 plans to stop accepting them).
  Neither handshake identifies the server, and 9.1.1 rejects an unknown
  command name, so the command keeps its 9.1.1 name. MA moved to 10.x in
  2.10.7 (2026-10-17); 2.10.0-2.10.6 run 9.1.1. Drop the old names when
  supporting those stops being worth the warnings. Interop now checks the
  delay round trip on both.
- **2026-12-13, 9.1.1 dropped: the device sends the spec's forms only
  (EchoMuse #1371, Wil Bowes; taken by EchoHome 2026-12-18).**
  MA 2.10.16's log flagged C95 (and GA Office) "non-compliant client" on four
  forms; the interop run found a fifth (`pair-finalize` without `pair-init`).
  aiosendspin is at 13.1.0 (2026-12-09) and #393 (open) removes acceptance of
  all of them, which would leave every Echo unpairable on a current MA; MA
  2.10.0-2.10.6 (9.1.1, before 2026-10-17) is the only server that needs
  them. Also fixed with it: `client/state` listed only `set_static_delay`, so
  under the current spec (the state's list is the one a server reads) a strict
  server must treat volume and mute as read-only. Interop: 13.1.0 and 10.2.1,
  both with `allow_noncompliant_clients=False`, every scenario PASS and no
  warning; the same harness on main's code fails with all five.
- **2026-12-15, Opus turned to noise 15-30s into a track on 2.21.0-ea.1
  (EchoMuse #1377, its firmware; taken by EchoHome 2026-12-18 with #1371).**
  Reported on an Echo Dot 3rd gen with Music Assistant 2.11.0rc10 (aiosendspin
  14.0.0), Spotify through MA's Opus; firmware 2.20.0 played the same thing
  cleanly. Cause: the hello change above. aiosendspin sends 9.1.1's 9-byte
  chunk header to a client whose hello lists player `supported_commands`
  (`_legacy_hello`, `connection.py`), so 2.20.0 got 9 bytes; the spec hello
  gets 13. The device guessed the length for Opus from byte 9, the top byte
  of `send_ahead` (µs), which is zero only under 2^24µs = 16.78s ahead. MA
  sends a non-live stream up to 30s ahead, so once it got past 16.78s every
  packet reached libopus with four header bytes in front. FLAC was safe (told
  apart by its sync code). The interop Opus scenario never got past ~3s
  ahead. Fix: the header is always 13 bytes; new interop scenario
  `scenario_opus_far_ahead` sends 23.5s ahead and fails on the old parser
  (decode error), passes on 14.0.0, 13.1.0 and 10.2.1.
- **2026-11-10, left/right pairs survive a stereo request.** MA 2.10.9
  (`controllers/streams/audio.py`) pans a left or right player with
  `pan=stereo|c0=FL|c1=FL` when the format is stereo, so the Echo gets its own
  side on both channels and the average is that side. From the code; by ear
  on 2026-11-15 (below).
- **2026-11-10, under 10.x a stream that starts before the player's first
  `client/state` loses ~its lead (~1.8-2s for us).** Not the clock and not a
  drop on the device: 10.x keeps a role "awaiting state" out of every stream
  (`SendspinClient.join_active_stream`), and when the state arrives joins it
  to the running stream as a late joiner at now + that role's lead
  (`get_late_join_target_timestamp_us`); the skipped audio is never sent.
  Timeline (interop, ms after activation): stream started 52, our state 78,
  first chunk stamped 1.86s past the stream's start. Generic to every spec
  client (the spec holds the first state until the clock converges); ours
  loses more because we ask for a 2s lead. Narrowed, spec-aligned: the
  clock now converges in two round trips (onTime asks again at once) where
  the 200ms ladder took ~250ms. Wil: keep spec-aligned, no early state. Real
  exposure: MA starting a stream within ~80ms of connecting. The fix belongs
  upstream: hold a stream whose members all await state rather than skip.
- **2026-11-15, real music through Music Assistant 2.10.9, on hardware.** MA
  chose `opus 48000Hz 2ch` on its own for VVV, 15LE and C95, 0 underruns.
  The `server` process's CPU (utime+stime over 60s, music minus idle, % of
  one core), ea.4's FLAC → #1159's Opus: 15LE 36.4 → 35.5, VVV 43.1 → 38.4,
  C95 40.9 → 38.4; one window each, so read it as "no worse", the decoder
  difference being ~1 point. **Playing music costs 35-43% of a core whatever
  the codec**: decode is a few percent of that; the rest is the playback path
  (voicing, mix, ALSA writes, the echo cancellers waking on a live reference),
  which is where to look if music ever needs to get cheaper. aiosendspin
  10.2.1 opens libopus with no bitrate (its options argument is ignored), so
  it is FFmpeg's default: 96k stereo, 64k mono, VBR, 20ms frames. A 15LE +
  C95 left/right group passed by ear (Wil); each Echo held syncErr 68-73us
  against the server clock and ~30s buffered (MA sends a group that far
  ahead). ea.4 drops a standalone aiosendspin 9.1.1 or 10.2.1 server after
  the hello (WS 1006) yet plays with MA; not chased, #1159 replaces it.

## Boards: hardware is found by name (#541, 2026-10-04)

**`docs/boards.md` is the guide for anyone trying a new board; this is what
must stay true.** A board states its parts in `pkg/board/hardware.go`: the two
input devices, the ring's i2c driver, the mic and speaker PCM stream names,
the light sensor and its lux attribute, the mute LED GPIO and the Bluetooth
HCI device. `board.Resolve` finds them (`/proc/bus/input/devices`,
`/proc/asound/pcm`, `/sys/bus/i2c/devices/*/name`) once per process, and the
bindings open `board.CurrentLayout()`. Biscuit, radar (the Echo gen 2,
never "Dot 3": that is donut) and donut (the Echo Dot 3rd gen) are registered.

- **Biscuit keeps its old numbers as a FALLBACK, and a new board must not get
  one.** The fallback exists so a FireOS build that names a part differently
  behaves as before; it is used only when the name is absent, logged, and sent
  to the controller once per start as a `[board]` warning
  (`Layout.Problems`), because the device's own log is RAM-backed and nobody
  reads it on a working Echo. No unit we own takes that path: it is covered
  by tests only, and the EA is how we learn whether any unit does.

- **An unidentified device gets biscuit's layout**, as every build before
  this assumed. That includes gpio444, so a new board is ADDED before the
  firmware is run on it. On the Dot 3 that pin is an audio clock, and
  exporting it silences the speaker until reboot.

- **Ambiguous is refused, never first-match.** Biscuit has four
  `tlv320aic3101` ADCs; a name that matches twice does not identify a part.

- **Match input devices by NAME, not by key capability.** Both of biscuit's
  claim `KEY_VOLUMEDOWN`; only `keys` sends it.

- **The Bluetooth node is stated, never probed.** `/dev/stpbt` exists on the
  Dot 3 too, where the radio is an MT7668 over SDIO.

- **`server board`** prints the layout and changes nothing, so it runs beside
  the supervised server: push the binary to a temp path and run it before
  installing a build that changes any of this.

Names were read on 2026-10-04 from VVV (FireOS 5.5.5.4), 15LE (emOS, FireOS 6
32-bit kernel) and C95 (emOS, FireOS 5 64-bit kernel): `mtk-kpd` on event1,
`keys` on event2, `is31fl3236` at 0-003f, `TLV320AIC3204 Playback` 0-23,
`TLV320AIC3101 Capture` 0-24, identical on all three. VVV's output is the
fixture `pkg/board/testdata/biscuit-fireos5/`.

**Radar is biscuit's board with a different speaker (#1016, 2026-10-23).**
Read on 035T (stock FireOS 6, NS6575): every input device, PCM and i2c client
matches biscuit by name and number, the capture is the same 9 channels in the
same order (a tap test on each mic hole: ch1,2,3,4,5,0 clockwise from the
action button, ch6 centre), the ring runs the same way, and the right channel
reaches the driver (58dB apart, 07MU 2026-10-24). The differences are data in
`Hardware.Speaker`, never a branch in a driver (`TestNothingBranchesOnBoardIdentity`):

- **`AmpMute` (`MFP Gpio Mute`).** The codec driver asserts it at every stream
  open and close and keeps it across an XRUN, so the speaker is silent until
  it is released. Biscuit has a control of that name that drives nothing,
  hence "" there.

- **`Filter`, the codec's 117-byte `biquad coefficients`**, read at start-up
  from the unit's own `/system/etc/audio_device.xml` (the speaker and
  headphone paths' "turnon"), never compiled in: the codec resets to zeros,
  which is silence (#535), and the values are Amazon's. Swapped while a plug is
  in.

- **`Setup`** (`DRC Control` Disabled), written once before the stream opens,
  as both HAL output paths do.

- **`BassGuard` 70Hz / -25dB**, radar's own stock MBCL band 1. Biscuit's
  115Hz / -50dB took the woofer's bass off at any normal level.

**Start-up is amp, then DAC, then the mute released once the stream is
RUNNING**, chosen by recording radar's own mics through each order. The driver
ramps for ~1.25s in prepare on BOTH boards (RUNNING after it), so biscuit's
start now waits for it too and starts ~1.1s later than before #1016.
`Ignore Ramp Up` On skips the ramp and clicks; it was tried and rejected.

**The capture is board data too (#1037, #1038, #1040, 2026-10-25).**
`Hardware.Mics` is a `MicArray`: the channel count, the sample format
(S24LE3, or S32LE read as its top three bytes), the edge microphones in
steering order with each one's channel and angle, the centre channel or -1,
and an in-frame loopback channel or -1. Microphones are channels 0 to
NumMics-1, which is how the canceller indexes its per-microphone filters; a
board test holds every array to it. The beamformer and canceller are sized
from it (`beamformer.New(array)`, `aec.New(nMics)`), and with no centre
microphone the wake word listens on the first edge one. Proven unchanged on
biscuit by replaying a VVV capture through main and the branch: byte-identical
mic, reference and cancelled output.

**The Dot 3 (donut, 41C8)** has one microphone beside each button and none in
the centre: with volume up at 12 o'clock, ch0 by volume up, ch1 by action at 3,
ch2 by volume down at 6, ch3 by mute at 9 (one tap per hole, each 10-25dB
above the rest). Its TDM is 4ch S32_LE at 16kHz on two tlv320aic3101, and:

- **`Loopback` (`DL1_AWB_Record`, 48kHz x2) must be OPEN AND DELIVERING
  before the microphones open**, or the TAS2770 loses its clock until reboot.
  The mic binding opens it, waits for its first audio, and retries for 4s
  because `stop mixer` returns before Amazon's mixer lets the PCM go (the
  first open on 41C8 failed at once). A board that states a loopback the
  kernel does not list gets NO microphones, never an open in the wrong order.
  It is drained and unused until it becomes the hardware AEC reference: it
  carries exactly the samples played (correlation 1.0 per channel), in 16ms
  periods in step with the TDM's.

- **2026-11-07, it became the AEC reference (#1139, #1140, 41C8).** Read as a
  whole ring per `pcm_read` (`GetAudioStream`), the loopback-to-echo delay
  jumped 144 ms and then 32 ms within one minute of speech: a read completes
  only when the ring is full, a late reader is lapped, and tinyalsa restarts
  on EPIPE without a word. With `GetAudioStreamChunked` (768-frame reads, the
  same ring, 160 ms slices out) there was no jump in 50 s and three 16 ms
  single-period slips in a second play, which a tracker can follow. Between
  slips the delay held to half a millisecond, hence a slow search (1/s,
  decimated) and two agreeing searches before a move. Live: lead 3.9 ms
  (correlation 0.84), cancellation 26.3 / 27.6 / 27.3 dB against the software
  tap's 8.5-17. **The first live run cancelled 0 dB**: the lead was inverted,
  the reference 4 ms BEHIND the echo, and the unit test asserted the same
  wrong sign, so it passed. The live check caught it; the test now checks
  samples against first principles. Also learned: the canceller runs only
  during a stream, so anything that must be warm before a turn (the aligner)
  has to run from the capture loop. `tools/echoref_replay` caught every jump
  the offline analysis found on four raw captures.

- **2026-11-19, barge-in over a reply almost never fired on 41C8 (C95
  fine): the reference, not the acoustics.** Three faults, all in how the
  loopback reaches the canceller. (1) A locked `Take` that came back nil
  (late) dropped the canceller to the software tap and back, rebuilding it
  from the saved path each time: 86-380 flaps an hour at idle, so every reply
  started at ~4 dB and took ~10 s to reach 25. Now silence for that batch
  (`fillRefGap`) and a `[echoref]` line when the counters move. (2) The
  aligner flipped ±21-25 samples between two peaks of the echo's own
  correlation (0.85/1.00, ringing near 650 Hz); the talker's voice tipped it,
  so it moved exactly on the wake words (cap1: 68.2, 71.5, 77.1, 79.4 s,
  `tools/echoref_replay`) and mis-registered a converged filter. Real slips
  are whole 16 ms periods (256 samples), so a locked move under 128 is the
  echo, not a slip (benched separately). (3) Sub-period steps are real too
  (−4.1 samples at 55.8 s: 1-2 kHz cancellation 15 → −4 dB); a 10 ms speex
  frame inside the 80 ms block recovers in ~3 s against 6-12 s, at ~1.9x
  CPU. Offline over two captures, device-like 0-1 barges, all three fixed ~5.
  **Ruled out, measured:** voicing (residual ≈ linear in level), mic clipping
  (0.1-0.2%), the wake scorer (offline chain = device scores on the device's
  own scorer input), frame drops (0), the mixer (ADC_A/B PGA 40, digital 88,
  unmuted, no AGC; the ADC_C/D write failures are the 8-mic table on a 4-mic
  board), a delay-and-sum beam (mics within ±1 sample). The donut has less
  margin than the biscuit to begin with: echo over a clean wake in the
  scorer band 26-29 dB on ch1 against C95's 18-25. Data and scripts:
  `/root/em-diag/donut-barge-2026-11-19` (local).

- **2026-11-20, the aligner needs no faster follow once the reads are
  fixed.** With this change on 41C8 the echoref made 0 moves and 0
  re-centres across a 3 m barge session; the '200 ppm' loopback drift, the
  16 ms slips and the stale locks were all the stale reads. A branch that
  followed slips in one search, gated moves on a correlation margin and
  re-centred on the arrival gap was dropped. Kept on a local branch
  (`fix/echoref-stale-lock`): dropping a lock whose Takes come back late
  three times running. Rig sweep (30 s of silence losing N periods, then
  speech): same as main for N <= 8; N = 10-20 gets a good reference 1.28 s
  into speech against 3.52 s; N = 26 (past the ±500 ms wide search) recovers
  in neither. Worth a PR only if `[mic] loopback stall` lines show periods
  lost in the field.

- **`MicMutes`** are the board's ADC mutes; the donut has only ADC_A and ADC_B
  fitted.

- **`RingLED0`** is the angle of the ring's LED 0 in the microphones' frame:
  240 on biscuit, 195 on the donut, whose LEDs straddle the hours, LED 0 the
  first clockwise past 6 o'clock (`ringLEDFor`).

- The idme `miccal.0-3` values are not applied: read as Q30 they are within
  0.3dB of each other, and stock's config names a Q14 default, so the format
  is unconfirmed.

- The TAS2770 plays left and right equally (biscuit and radar: right only).

**Still biscuit's, inside the drivers:** the amp switch and DAC unity, the
jack tables and the Android `stop <service>` names.

- **2026-11-03, the Dot 3 runs EchoMuse under emOS** (41C8): packer image
  from its own stock boot_a + the emos-v0.11-ea.2 release init, firmware
  v2.19.0-ea.4 installed as the wizard does, started by init through
  `start_server.sh`; registered, a full voice turn, ambient light and mute
  work. The packer refuses the 16 MB partition as its reference: trim it to
  the image's own length from the header first (9,336,832 bytes here), as the
  wizard does.
- **The Dot 3's eMMC cannot report wear.** H4G2a is eMMC 4.5 (EXT_CSD_REV 6);
  the life-time bytes 267-269 arrived in 5.0 and read 00 00 00, the spec's
  "not defined". "Not reported by this part" is the right answer.
- **2026-12-29: the stats tick wrote to the eMMC through wpa_cli.** Android
  5.1's wpa_cli (`/system/bin`, so FireOS 5 and the 64-bit emOS image) binds
  its client socket to a file in `/data/misc/wifi/sockets`, made and deleted
  on every call. C95: 60,000 write requests, 640 MB, in 5.3 days; 035T on the
  32-bit image, whose own `/sbin/wpa_cli` uses `/tmp`: 223. On the same C95,
  96 requests in 11 min 48 s before `wifi.Status` asked the supplicant itself,
  0 in 11 min 42 s after. Life time estimate 01/01 before and since 2026-09-06.
  Found from the folder's modification time: the file is always gone again.
  `/sys/block/mmcblk0/stat` field 5 is the count, and reading it writes
  nothing. On VVV (FireOS 5) 989 requests in 41 min before, about
  1,450 an hour, and 190 in 21 min after, 543 an hour, with the sockets folder
  untouched since the install. The rest is Android's own: `batterystats.bin`,
  `procstats`, `property`, `timeservice_db`. (VVV also moved from a 12-24 build
  to this one, so the fall is not all this change's.)
- The Dot 3's boot reason after a plain `adb reboot` is `wdt_by_pass_pwk`,
  which the dashboard shows as a warning: its normal reboot misread as a
  fault (not fixed).
- **2026-11-08, fixed by #1135 (schema v33).** MediaTek sends its own software
  restarts through the watchdog, so every reboot of a donut or an emOS Dot
  reports `wdt_by_pass_pwk`. The previous boot's saved kernel log
  (`em_crashlog`) now decides: it is stored as `device_boots.prev_clean`, and a
  watchdog reason with a clean log reads "(clean restart)". 41C8 and C95 both
  save `/proc/last_kmsg` under emOS; 41C8's last restart ends `reboot:
  Restarting system`.
- **2026-11-07, Bluetooth on the donut under emOS (#1134).** Two things were
  missing. emOS loaded only the WiFi modules, so `btmtksdio.ko` never loaded
  and `/dev/stpbt` never existed; init now loads it after them and makes the
  node from its uevent (a failure costs Bluetooth only). And the driver's
  `read()` returns 0 bytes when nothing is queued, which `os.File` reads as
  EOF, ending every session at its first command; the poll reader is
  @Starker3's from #1044 (co-author), on @technotiger's diagnosis in #527.
  41C8: the scan starts ~30 s after boot, no HCI errors, adverts reach HA.

## The old voice path (removed in EchoHome)

Private listening through the controller, the on-device openWakeWord
(shadow mode and `on`) and the controller's asset distribution were
EchoMuse's voice path, removed in EchoHome (2026-11-18). Their history is
EchoMuse's: [docs/history/device.md](https://github.com/wilbowes/EchoMuse/blob/main/docs/history/device.md),
"Private listening" and "On-device wake word (shadow mode)".

## The external audio jack

Three separate faults, all fixed 2026-08-09 (#80), and one non-fault worth
knowing so nobody builds it.

**Boot with a plug inserted used to strand the whole device.** Android's
mediaserver claims the speaker PCM when a headset is present, and ALSA parks a
blocking open behind it with no timeout:

```
/proc/<pid>/task/<tid>/wchan          -> snd_pcm_open   (parked indefinitely)
/proc/asound/card0/pcm23p/sub0/status -> PREPARED, owner_pid: 659
fuser /dev/snd/pcmC0D23p              -> 258 (/system/bin/mediaserver)
```

`main()` initialises the speaker **before** `SubscribeToButton`, mDNS and the
control client, so one held device cost everything — no buttons, no wake word,
no registration. That is the whole of the "no wake word and no working
buttons" report. `Init()` now runs `stop media` first (the same stock-service
takeover as `stop mixer` beside it and `stop smarthomewifid` in `main`) and
waits on the substream status before opening.

**`stop media` does NOT stick, and the fix does not depend on it doing so.**
Android restarts mediaserver — measured on hardware: `init.svc.media` reads
`running` again, with a live pid, while our server still owns `pcm23p` in
`RUNNING` state. What makes this work is winning the race ONCE and then
holding the device for the life of the process, and `Init()` re-runs
`stop media` on every start, so an OTA or a supervisor restart gets the same
treatment. Do not "improve" this into a permanent disable: mediaserver
returning is what keeps Amazon's audio HAL — and therefore the DSP and the
I2S clock — initialised, which SETUP.md's Audio Notes describe as load-bearing.

**Android still reacts to jack events.** With mediaserver back, an insert
makes its `AudioOut_2` thread reconfigure the amp, DAC mux and ramp
underneath us (`EXTAMP Enable=0`, `Audio_DacMux_Set()`, `set_ignore_ramp`).
Removal produced no such reaction — only our own `tinymix`. Worth knowing
before blaming our code for codec state changing without us. **The speaker is card 0 device
23**; the mic is 24. Checking `pcm0p` reads `closed` and proves nothing — that
is Android's own device, and mistaking it for ours cost a wrong conclusion.
On timeout it opens anyway, which is the pre-existing behaviour: the wait is
there to make the common case work and to leave a log line naming the holder.

**The log looks healthy while this happens**, which is most of why it went
undiagnosed: `[mic] clock` lines keep appearing every 60s from a goroutine
started before the block. The tell is what is *missing* — `PcmSpeaker
initialised` never appears.

**Unplugging left the speaker silent until the next reboot.** accdet mutes
`Ext_Speaker_Amp_Switch` on insert, which is correct — the Dot should not also
play to the room — and nothing ever turned it back on. `Init()` was the only
thing that set it, which is exactly why a reboot appeared to fix it.
`internal/bindings/jack` watches `h2w`, and `PcmSpeaker.SetJackRouting` now
applies BOTH positions rather than only re-enabling the amp on removal.

**Booting with a plug in was a third instance of the same gap, and it is
edge-triggering all the way down.** accdet acts on the insert *transition*;
`jack.Watch` used to seed its baseline from the first reading and dispatch
nothing; and `Init()` sets the speaker amp **On unconditionally**, because its
click-free startup order needs the amp brought up onto a DAC already clocking
silence and it has no idea whether a plug is present. A boot has no transition,
so nothing corrected it: measured 2026-09-03 with `h2w=1` and
`Ext_Speaker_Amp_Switch=On`, i.e. the Dot playing to the room with a cable
connected, and the jack simultaneously at minimum gain. That is why unplugging
and replugging was the folk remedy — it manufactures the edge the boot never
had. `Watch` now dispatches the state it starts in, which is why
`SetJackRouting` must stay idempotent.

**Routing is PHYSICAL and needs no code — but LEVEL is not, and that
distinction cost three weeks.** The jack's own switch contacts divert the
signal: a voice response was heard in headphones while the mixer still read
`Ext_Speaker_Amp_Switch=On`, `Ext_Headphone_Amp_Switch=Off` and
`Headphone_Speaker_Mux=Speaker`, so those controls do **not** describe where
audio goes and no mux/destination layer should be built.

That is still true. What it was read as — "the mixer has nothing to do with the
jack" — is not, and it is why nobody looked at the gain. **`HP Driver Gain
Volume` (ctl 62) is the jack's output stage**, and accdet drops it to **0, the
FLOOR of a 0..35 range** on insert. On a stock Dot the audio HAL then raises it
to 11; we had nothing that did, so the external output sat at minimum gain.
Measured 2026-09-03 by diffing all 239 mixer controls across an insert on both
a stock FireOS 5.5.5.4 Dot and ours: writing ctl 62 with music playing took the
jack from inaudible to audible, while the `ref` loopback tap stayed flat —
confirming it is a post-DAC analog stage and not something upstream.

**`Audio_DacMux_Setting` is the jack's second missing piece (#700, found by
@Kozikodi).** emOS left it Off and stock runs it On; with it Off the jack sat
20-30dB under stock's level on FireOS 5, and on FireOS 6 only one channel
played (@sascha-hemi, #669). It is written On with a plug in and Off on
removal, and it is in the 30s reconcile. Merged 2026-10-06 on those two
contributors' hardware runs; the internal speaker after an unplug has not
been checked on our own Echoes.

Stock changes five controls on insert, we now change three. `Right Channel Only`
and `Ignore Ramp Up` are deliberately **not** copied: our wire is mono and
`toStereo` duplicates L into R, so channel selection carries the same samples
either way (it becomes real the day the wire carries stereo), and the ramp
control's effect on this hardware has never been measured. Copying a stock
value whose effect is unknown is not the same as matching stock.

**Unresolved, and it is not only on removal (#117, #141).** A plug in the
jack degrades the whole audio subsystem for as long as it is present — mic
capture stalls on a ~102.3s metronome, and output dies and cycles between
three audible outcomes, recovering instantly on removal. Downstream the
controller sees `no mic frames for 10s`, breaches `ping_timeout` and tears
down the ESPHome satellite, BLE proxy and data plane, and **that teardown is
what users report** as music pausing and skipping (#141).

**Characterisation, exonerated surfaces and the live hypothesis are on issue
#117 and in JOURNAL.md (2026-08-12) — read them before touching this.** The
short version, so nobody repeats the work: all 6016 codec registers, all 218
MediaTek SoC audio registers and the full ALSA mixer are IDENTICAL between
audible and silent, so **do not go looking there again**; the fault is
load-independent (3-pole, 4-pole and headphones all fail); a stock Alexa Dot
plays the same speaker correctly, so it is ours, not the hardware; and the
live hypothesis is the audio HAL, which we displace by taking `pcm23p`.

Two traps for whoever picks this up:

- **`Ext_Speaker_Amp_Switch` was observed `Off` while the internal speaker
  was audibly playing**, and that observation has NOT been retested since
  the jack gain was fixed. It matters: if the control does not gate the
  internal driver, `SetJackRouting` cannot deliver "external only", and the
  remaining lever is unknown. The test is cheap and specific — cable in the
  jack with the powered speaker switched OFF, so the mic array can only be
  hearing the internal driver, then toggle ctl 5 with music playing and
  watch the `[aec] mic=` level.
  The older warning attached to this — that making the mute deterministic
  would turn "wrong speaker" into "no sound" — **no longer applies**. It was
  conditional on the external path being dead, and it was dead because
  nothing set ctl 62. Now that it is set, muting the internal driver on
  insert leaves a working output rather than silence. Note the residual
  risk this shifts onto volume: a user at a low `PCM Playback Volume` who
  plugs in now gets a quiet external output instead of a loud internal one,
  which reads as a fault. Stock avoids this by sitting at unity (127) and
  attenuating in software; we sit wherever the user left the control.

- The mic stall log line says "ALSA overrun", which is an interpretation.
  It measures the arrival gap in `readLoop`, and the GoTinyAlsa stream
  channel is 16 batches (2.56s) deep, so a stall of that goroutine looks
  the same. A **positive** clock skew does show audio is genuinely lost —
  and the sign is the whole reading. Every healthy device runs negative and
  grows more so forever: the ALSA sample clock is ~345ppm fast (measured on
  SPJ over 11.8h, 2026-09-02), which banks a whole 160ms batch every ~7.7
  minutes and reached -14.8s in one uptime with `stalls=0`. That growth is
  step-shaped, so steps do not distinguish drift from overruns either. The
  field is named `skew` and says `lost`/`capture fast` for this reason.

**Stereo is not supported and the device end is not the blocker.** ALSA is
already opened with two channels and `PumpPeriod` duplicates L=R; the mono
downmix happens at the controller, in three ffmpeg calls (`-ac 1`). That was
right when a mono internal speaker was the only output. With a jack it throws
information away — see the stereo issue rather than reinventing the analysis.

**`tinymix` IS on these devices** (`/system/bin/tinymix`), and the codec
regmap is readable at `/sys/kernel/debug/regmap/2-0018/registers`
(`tlv320aic32x4`). Do not drive `tinyplay` while the server is running: it
contends for the same PCM and wedged a device hard enough to need a power
cycle.

**MIXER CONTROL IDS ARE NOT STABLE ACROSS KERNELS, and addressing a control by
number is therefore a bug waiting for a new board.** FireOS 6's kernel exposes
two more controls than FireOS 5's, early enough in the list that everything
after shifts by two. Measured 2026-09-16 on two Dots running emOS side by side:

| Package | Role |
|---------|------|
|  | FireOS 5 | FireOS 6 |
|---|---|---|
| controls in the mixer | 239 | 241 |
| `HPR Output Mixer R_DAC Switch` | 234 | 236 |
| `ADC_A Left Ip Select ADC_A DIF1_L switch` | 223 | 225 |

Until 2026-09-17 `codec.Routes` addressed all ten of its DAPM switches by
number, so on every FireOS 6 device all ten landed two places early: 234 set
`Left Input Mixer IN3_L P Switch` and the DAC was never connected to the output
mixer (silence), while the eight capture writes set the single-ended IN2 inputs
when the array is on the differential DIF1 ones. Reported as #546 by
@jthoward64 and reproduced here on 2026-09-16. The shift starts after id 160,
so mute (105–160), volume (61), the amp (5) and mic gain were right on both
kernels; only the routes were not.

**The failure is SILENT by construction and that is the general lesson.**
Writing `1` to the wrong control is a perfectly valid write — `tinymix` exits
0, the route loop's failure count stays 0, and its own "audio may be silent"
warning cannot fire. A device logs a clean boot and plays nothing. This is the
same shape as the mute LED being on a different GPIO than Amazon's HAL
believed, and as `event2` being the volume button on biscuit and a touchscreen
on checkers: **resolve by NAME, and let a name that is absent be loud.**

**Fixed: every mixer write goes through `internal/bindings/mixer`**, which
calls tinyalsa's `mixer_get_ctl_by_name` — the lookup is native, a control this
board lacks is an error, and there is no process spawn per write. The
firmware no longer runs `tinymix` at all (`guard_test.go` fails on
`exec.Command("tinymix"`), and `start_server.sh` names its controls too
(`controller/tests/test_mixer_names.py`). Four things to keep:

- **Call only functions both devices' `libtinyalsa.so` export.** The NDK
  sysroot header is tinyalsa 2.x and the devices are not; a symbol the device
  library lacks stops the binary loading, which is a crash-loop and an A/B
  rollback. Checked 2026-09-17 with `llvm-nm -D` against both libraries; do
  it again when adding a call.

- **The names are measured**, present and unique on both kernels and on stock
  FireOS 5 (32 controls). `device/tools/mixer_probe` reads any list of them
  through the same code path, for comparing against `tinymix -D 0 <name>`.

- **`tinymix` accepts names on both kernels' binaries**, quoted, which is what
  the script relies on.

- **Verified on the bench 2026-09-17 on both kernels**, with the installed
  server paused and the routes opened first: the new binary closed all ten,
  the DAC path registers (`003f`, `0089`, `008c/8d`) returned to their
  running values, and capture was live (VAD rms 0.0019–0.0023 against the
  dead-path 0.00035). On EFF (FireOS 5, the fleet's kernel) the full 239-control
  listing under the new binary matched the old one except a timestamp control.
  The four mic ADCs (`tlv320aic3101`, `0-0018`..`0-001b`) have no regmap, so
  capture is proven by signal, not by register.

## The Bluetooth proxy, and what it costs the Echo

Passive HCI scan over `/dev/stpbt`, forwarded to the controller and
re-presented to Home Assistant as a second ESPHome device. The recon and the
scan cadence are in `controller/CLAUDE.md`; this is about what it does to the
Echo it runs on.

**It degrades the control plane of its own device, and that is measured, not
suspected** (#404). Crossover on two Dots on one desk, same room as the AP,
2026-09-01: the one running the proxy logged **3615 idle RTT excursions in
24h against its neighbour's 2**, worst 20049ms against 4792ms, and 5
keepalive timeouts against 0. Moving the proxy to the other device moved the
fault within minutes and reproduced the same *rate* — 2.64/min against
2.49/min — on different hardware. This section used to conclude "It is not
RF coexistence", on the grounds that stock FireOS drove a Bluetooth speaker
while streaming over WiFi. **That was wrong, and the next section is what
replaced it** — the traffic below was real, but most of the fault was the scan
itself.

### The LE scan costs the WiFi link, and the scan YIELDS for it (2026-09-23)

Measured AP-side, from UniFi's per-client counters, which nobody had looked at:
while a Dot scans, the AP resends **47-150% of the frames it sends that Dot**,
against **0.2-0.4%** for other Amazon devices and an LG TV on the SAME radio
at weaker signal (VVV at -43dBm: 66%; an Amazon device at -53dBm: 0.4%).
Crossover both ways and on both userspaces: VVV (FireOS) 126% → 0.1% with the
proxy off, 15LE (emOS) 168% → 0.2%, ping loss 8% → 0, RTT excursions gone. The
frames that exhaust the AP's retries are lost, and TCP backing off over them
is the multi-second "RTT", the choppy reply and the stuttering console.
Absolute rates depend on the traffic (146% under server traffic, ~37%
ping-only), so compare within one session only.

What the bench (`tools/ble_probe`, `-tags bench` for `internal/bluetooth/bench.go`)
established, so nobody repeats it:

- **The chip ignores the scan interval and window.** 320/30, 1280/120, 1280/30
  and 10240/3 caught the same adverts (~1000 in 4 min) and cost the same;
  adverts arrive on a fixed 80ms grid whatever is asked. The payload is
  spec-correct (Core Vol 4 Part E 7.8.10) and answers status 0.

- **Bluetooth powered, reset and NOT scanning costs nothing** (0.0%). Only
  the scan does.

- **Amazon's vendor init does not fix it.** `libbluetooth_mtk.so` sends six
  vendor commands, none of them coexistence; the likely one, sleep `0xFC7A`
  `03 40 1f 40 1f 00 04` (from `/data/nvram/APCFG/APRDEB/BT_Addr`, struct
  offset = file offset + 4), plus radio `0xFC79` and `0xFC93`, made no
  difference. The kernel sends the chip only `coex_wmt_ant_mode` (1, shared
  antenna); the rest of MediaTek's coex table is compiled out
  (`CFG_SUBSYS_COEX_NEED 0`).

- **Damage is proportional to time scanning and recovers at once.** Toggling
  the scan from our side: 50% on → 15%, 25% → 7-18%, 10% → 3%, against ~37%
  continuous in the same session. Adverts fall in the same proportion, so
  there is no ratio that keeps Bermuda and frees the link.

- **The antenna really is shared, so `coex_wmt_ant_mode=1` is right.** Two
  antennas on the board, both fed from one source (FCC ID 2AHSE-2045 photos).

- **WiFi power save does not help, and Amazon forces it off anyway.** The
  driver replaces any power-save request with CAM for `"biscuit"` by name
  (FireOS 6 GPL source, `wlan_oid.c:7216`). With that line removed in a kernel
  built from Amazon's source, fast and max power save left AP resends where CAM
  had them, and max multiplied control-link RTT excursions 4-6x (JOURNAL
  2026-09-25). Do not rebuild the kernel to try it again.

- **2.4GHz is worse, not better**: the shared-antenna cost is band-independent,
  and 2.4 adds overlap with advertising channels 37/38 and slower frames — and
  Amazon's driver caps 2.4GHz Block Ack at 2 frames on biscuit.

- Every Dot reports BD address `00:00:46:81:63:01`, the NVRAM default.

**So the scan runs whenever nothing needs the link and stops while something
does** — `Scanner.Yield`, driven by a 100ms poll in `cmd/server.go` over a
button turn streaming, a private-listening session open, a voice reply still
arriving (`PcmSpeaker.VoiceArriving`, which also ends 2s after the last period
so a lost EOS cannot hold it), and any shell session (console, OTA, asset
pushes). Polled rather than set and cleared at each edge, so no missed "done"
can leave the proxy quiet. Only the scan stops — `/dev/stpbt` stays open, so
resuming is one HCI command — and the silence watchdog is disarmed while
yielded, or it would re-initialise the chip mid-turn. `scanning` in the stats
still means "session up"; `yields`/`yieldedMs` count the pauses.

Why this shape: Bermuda (source, 2026-07) re-decides areas every 1.05s,
refuses adverts older than 10s for an area contest and calls a device away
after 30s, and even a continuous scan gave nearby devices a fresh advert in
only 35-77% of its cycles. A voice turn's few seconds fit that; music does
not (hours), so music gets BURSTS instead of a yield (`bluetooth.MusicDuty`). Scanning
straight through music was the earlier rule and it failed: on VVV with Music
Assistant, 23 RTT excursions over 250ms in 2.7 min (worst 2.1s) and 15+
audible dropouts, none with the proxy off.

**Bursts are sized from the buffer, never the clock (#1004, 2026-10-22).**
The first duty was 2s of scan every 7s, none below 2.5s buffered, and on
Sendspin it never ran: Music Assistant streams a LIVE source (Spotify,
radio, plugin sources) at exactly the player's declared `min_buffer_ms`,
which was 2000 — 1862ms measured against aiosendspin 9.1.1 — while library
tracks get up to 30s (`_PRODUCER_BUFFER_LIMIT_US`). How much a source buffers
is the source's choice, so: a burst starts once 5s have passed and the lead
covers the reserve plus 0.5s, and ends after 2s or the moment the lead falls
to the reserve. The reserve (start 1.5s, 1–3s) is LEARNED from the lowest
lead between a burst's start and the buffer's recovery: under 750ms raises
it by the shortfall, a clean burst lowers it 100ms. A link still short at the
3s cap backs the bursts off fourfold to 5 min, because each probe there can
cost a dropout: the music wins, and the lost presence is counted. A lead that
falls faster than real time is a flush or seek and teaches nothing. The HA
music plane runs ~5s ahead (a flow stream at 1.03x) and, paced from a clock
estimate, stays low after a real dropout; it now gets short bursts there
rather than none for the rest of the stream. While the
proxy is on, the Sendspin player declares `bluetooth.MusicHeadroom` (4s) and
gets 3812ms on a live source; the cost is that a group containing that Echo
starts and responds ~2s later. Stats carry `ble.music` (bursts, scanMs, cut,
nearMisses, lowMarginMs, reserveMs, starved, starvedMs), and the log says
`[ble] no scan for 8s of music` with the lead and what a burst needed — that
is the line to read when someone reports Bermuda going quiet during music.
The tests simulate a link that stalls for the whole burst plus a tail, and
assert both goals: never dry, and no gap past 8s (Bermuda's AREA_MAX_AD_AGE
is 10s). A controller-scoring device's always-on stream does not count as a turn. Remaining idle loss
(pings, keepalives) is for TCP tolerance to absorb, not the scanner.

**The mechanism was our own traffic on the liveness channel.**
`SendBleAdverts` wrote to the CONTROL WebSocket through `writeJSON`, which
takes `connMu` — the same mutex and the same TCP stream as the RTT echo, the
keepalive pong, wake events and stats. So bulk telemetry
head-of-line-blocked the channel a device's health is judged on, and RTT
excursions were partly measuring the advert traffic itself.

**Fixed by moving them to the data plane as `frameTypeBleAdverts` (`0x06`),
and the negotiation is the part not to unpick.** The device sends `0x06` only
when the controller announced `ble_adverts_data` in its `ack`; otherwise it
keeps using the control message. Unknown frame types are ignored in both
directions, so an unnegotiated `0x06` would drop every advertisement in
silence — a worse fault than the one being fixed, and one nothing would
report. The controller keeps handling the control-plane message forever, for
firmware that predates this.

**Two sender-side rules in `DataClient.SendBleAdverts`, both of which look
like caution and are not:**

- **A batch that cannot be sent is DROPPED, never failed back to the control
  plane.** Falling back puts bulk telemetry on the liveness channel exactly
  when the link is already struggling. The scanner's own
  `emitGlobalMaxSilence` is 30s and HA retires a scanner after 90s, against a
  data reconnect measured in seconds, so a normal blip costs nothing.

- **Nothing is sent while a BOUNDED TURN is streaming** — and it must be the
  turn, not `micActive`. The always-on wake stream is always on for any device
  scoring controller-side, so gating on "is the mic streaming" drops every
  batch forever and the proxy dies in silence; that bug was written and caught
  in review on 2026-09-02, one branch below the negotiation that exists to
  prevent exactly this. `advertsYieldToTurn` is split out so the decision is
  testable without a socket.
  The rule is narrow on purpose. One WebSocket is one TCP stream and a written
  frame cannot be preempted, so admission control is the only lever — but an
  advert batch is a few hundred bytes against ~32KB/s of mic, so it buys
  little. The control plane suffered because adverts took `connMu` against the
  keepalive pong AND because RTT is measured on that stream; neither is true
  here.

The plane is chosen **per batch** in `cmd/server.go`, not once at
registration: the control connection can drop and re-register against a
different controller without the scanner callback being rebuilt.

### Each Echo's own Bluetooth address (#1136, 2026-11-07)

Amazon writes each Echo's address into idme and its own stack loads it after
power-on. Nothing did under emOS or under our scanner, so every Dot 2
reported the NVRAM default `00:00:46:81:63:01` (seen fleet-wide 2026-09-22)
and the donut a different default. A passive scan does not care; a
connection, pairing or the A2DP speaker output does, since two Echoes with
one address cannot both be one device's peer. The write is `0xFC1A`, six
bytes little-endian, the command Linux's `btmtk` uses for set_bdaddr. It does
not survive an HCI Reset or a power cycle, so it follows the reset that opens
every session. On C95 and 41C8 the chip read back exactly the idme address
and HA kept taking adverts through the proxy.

### The emission gate (`emit.go`) — derived from what HA reads, not from taste

Nothing downstream wants every broadcast. `habluetooth` tolerates 195s
(connectable) to 900s between advertisements per device before treating one
as stale and retires a *scanner* only after 90s of total silence; it smooths
RSSI itself (EWMA α=0.3) and switches which proxy owns a device on 16dB with
a 6dB deadband. The binding constraint is **Bermuda re-deciding which area a
device is in every second**. So the requirement is about one advertisement
per device per second, and a beacon broadcasting every 100ms is 10x waste.

The gate forwards on: a payload a **known** address has not sent before; an
RSSI move ≥3dB, rate-limited to one per 250ms; or nothing sent for that
payload in 1s (0.5s since 2026-12-23, below). A global 30s ceiling keeps the
scanner alive to HA with 3x margin. Output is therefore bounded by **devices in range, not by how fast
they broadcast** — measured at 20 devices: 10x reduction at 100ms intervals,
5x at 200ms, 2x at 500ms, forwarding 1200 in every case.

**A first sighting is NOT an arrival, and treating it as one is the trap.**
BLE privacy addresses rotate every ~15 minutes, so "never seen this address"
fires continuously in any room with phones in it. The first version of the
gate flushed immediately on that branch, which in a busy room emits **more**
small writes than the plain 250ms batching it replaced — on the goroutine
that reads HCI. Urgency now requires a *known* address whose payload changed
(a button press, a sensor reading), and an early flush **resets the flush
ticker** so it moves a write earlier rather than adding one. A genuine
arrival waits at most one tick, which nothing downstream can perceive.

**0.5s, not 1s (2026-12-23).** Bermuda 0.8.7 looks every 1.05s, takes the
latest advert only and skips one whose stamp it has seen
(`bermuda_advert.update_advertisement`). With 1s, a still beacon broadcasting
every 300 or 400ms left 14 of 113 rounds with nothing new (simulated, every
broadcast heard, `TestEveryBermudaRoundGetsANewAdvert`); with 0.5s none. It
costs up to twice the adverts sent (2400 against 1200 a minute for 20 still
devices at 100ms), and no scan time. A steady signal was never misreported,
only refreshed late, so expect steadier rather than different areas; what the
chip does not hear (35-77% of rounds fed, above) this cannot mend. Not yet
measured on an Echo: compare Bermuda's rounds with a new reading from 00LQ.

**Two things that look like the fix and are not:**

- **Lowering the scan duty cycle.** The chip ignores it (above). 320/30 stays
  because it is `esp32_ble_tracker`'s default, not because it does anything.

- **`filter_duplicates=1` at the chip.** It suppresses identical
  advertisements — but RSSI is the field that varies and the field Bermuda
  consumes, so the chip filter discards the signal and keeps the noise.
  Filtering on the device can be RSSI-aware; the chip cannot.

### The HCI transport resets, unresolved as of 2026-09-01

**Two on C95 in ~40 minutes of gate runtime, against zero on EFF in 23.5h
with the proxy and no gate.** `read /dev/stpbt: socket operation on
non-socket` (ENOTSOCK), then ~30s of `network is unreachable` — the WiFi
interface itself, not a dropped socket. The counter has been on the Status
tab as `HCI errors / restarts` since 2026-07-12 and read zero for seven
weeks, so these are the first ever observed.

Four things to know before picking this up:

- **BLE is not the first thing to fail.** A **mic capture stall** precedes
  the BLE read error by ten seconds, in a different goroutine reading ALSA.
  Audio, then Bluetooth, then WiFi. Something stalls the whole process and
  the read error is what that looks like from the driver.

- **The WiFi was already failing BEFORE our reopen of `/dev/stpbt`.** The
  "reopening re-initialises the radio WiFi shares" text in `em_ble_proxy`'s
  warning is a hypothesis printed as a fact, and it produced a confident
  wrong call on the night — the timestamps rule it out. Fix that wording.

- **Coexistence costs the link while scanning** (see "The LE scan costs the
  WiFi link"), so "not RF coexistence" no longer holds as a general
  statement. Whether it explains these resets is untested.

- **Memory pressure from the gate's table is RULED OUT — do not re-derive
  it.** The theory was that a 250ms buffer became a 5-minute retained table
  and cost GC pauses. The table is ~300 entries at ~200 bytes (privacy
  addresses rotate every ~15min, so a 5-minute window holds one or two per
  device, not a stream), and C95's own `[mem]` lines show `heap_sys` flat at
  7.4MB and RSS flat at 26MB of 471MB. Decisively: **`pause_total` moved 2ms
  → 22ms across five minutes**, against mic stalls of 465ms, 1661ms and
  2481ms — three orders of magnitude short. EFF, with no gate, runs *more*
  GC than C95 (39/min against 17/min).

**What is left is restart proximity and something below us.** Both resets
came 3-7 minutes after a fresh process start on a device flashed four times
that evening, and every `/dev/stpbt` open triggers WMT BT function-on plus a
firmware patch download; EFF's clean record was earned running for days
between restarts. The gate remains correlated (2 events against 0) with **no
known mechanism**, which is where it honestly sits — resist the urge to
promote that to a cause without one.

## CPU topology, thermals and why `cpuPct` lies

The MT8163 is a **quad-core** Cortex-A53 (`/sys/devices/system/cpu/present` =
`0-3`) and MediaTek's hotplug strategy parks all but cpu0 when idle. So
`/proc/cpuinfo` showing one processor is a **power state, not a limit** — a
mistake worth not making twice, because it turns a comfortable measurement into
an apparent ceiling.

HPS (`/proc/hps/`) governs it: `up_threshold=80` / `up_times=2` bring another
core online after two samples above 80% utilisation, `down_threshold=70` /
`down_times=20` park it again (slowly), `rush_boost_threshold=98`,
`input_boost_cpu_num=2` boosts on button presses. cpu0 runs at 1.3GHz — its
maximum — under the `interactive` governor, so no frequency headroom is being
withheld. The `num_limit_*` files are ceilings (all 4 = nothing capping);
**`num_base_perf_serv` is the FLOOR**, and the firmware raises it to 2 at
startup (`applyCoreFloor`). That is deliberate: the mic pipeline has a hard
160ms deadline and now shares a core with wake word inference running in ~31ms
bursts, and a floor of 2 lets them run in parallel instead of relying on
hotplug reacting to a burst that has already begun. It is procfs, so it does
not survive a reboot — hence applying it in the binary, which re-applies every
start. Do NOT write `cpu1/online` directly: HPS re-parks it within
`down_times`, giving a setting that appears to work and silently stops.

**Board tuning under emOS (`pkg/board`, 2026-09-17).** Nothing in emOS applies
what FireOS's `thermal_manager` and init did, so the kernel's compiled-in
defaults ran instead — measured against a stock device: the FireOS 6 kernel
scales cores at 50/30% (FireOS 5: 80/70), CPU throttling starts at 65°C (stock
84°C) and the board sensor `tmp103` at 50.25°C (stock 56.5°C). `server
platform-init`, run once per boot by `start_server.sh` on emOS only, applies
stock's values. Three rules: the board is identified POSITIVELY by idme
`device_type_id` (the device tree says only `MT8163`, as every MT8163 product
does — and idme values are NUL-terminated); every zone and cooler the profile
names is resolved by type before ANY write, else nothing is written; and every
value is read back. An unknown board keeps the kernel defaults, which are the
stricter setting — the wrong profile on the wrong device is the failure to
avoid. The script greps the binary for `EM_PLATFORM_INIT_V1` first, because a
binary without the mode ignores the argument and starts a second server.
Stock's `.tp/thermal.conf` is MediaTek's obfuscated format (char minus
position mod 10); Amazon's `thermal.policy.conf` is plaintext. The
`thermal_budget` cooler's `levels` are written 0-based and read back 1-based.

**`cpuPct` is a share of ONLINE capacity**, derived from the aggregate
`/proc/stat` line. The same absolute work therefore reads as *half* the
percentage once a second core comes up — measured on Lounge, 51% on one core
became 25.5% on two with the workload unchanged. Always read it next to
`coresOnline`; a `cpu_avg` series without the core count can show a "drop" that
is purely a change of divisor. That is why both are reported and persisted.

Thermals: 11 zones. `mtktscpu` is the CPU/SoC (reported as `cpuTempC`),
`mtktspmic` the PMIC and `tmp103` a discrete board sensor; `maxTempC` is the
hottest of all of them, because trouble does not always appear on the zone you
thought to watch. Idle sits at 31–34°C, nowhere near throttling.
**`thermalCoreLimit` (`num_limit_thermal`) is the sharpest throttling signal
this SoC offers** — below `coresTotal` means the governor is already capping
capacity, which bites well before any temperature reading looks alarming.

- **2026-11-03, the Dot 3's `cpuPct` (18-20%) is not an outlier.** With the
  on-device wake word running on both, it is about 36% of a core (2 cores
  online) against the radar's 45% (15% of 3); inference 33 ms vs 19 ms. A
  muted Echo scores nothing, so compare unmuted. Its load average (~3.6 at
  86% idle) is Amazon kernel threads asleep in D state (`GCPU`, `fuse_log`,
  `entropy_thread`), counted in load, using no CPU.

- 2026-11-18 (00LQ, emOS): **a Dot 2 on a PC's USB port alone resets in a
  loop** — Windows shows "MT65xx Preloader" for a second and then loses it,
  again and again, and the Echo never reaches WiFi. On its own supply it booted
  at once, on the same firmware (v2.20.0-ea.1-79). The preloader's one-second
  appearance is on EVERY boot and means nothing by itself; only its RETURN is a
  loop. Rule out power before suspecting a firmware change: the server is
  userspace, and emOS restarts or rolls it back without rebooting.

- 2026-11-18 (00LQ): **a timer stored as Unix time is moved by a clock
  step.** The ESPHome server's keepalive and time refresh kept `UnixNano()`
  marks; after the clock was stepped an hour back (testing the clock from
  Home Assistant) "since" read negative and neither fired for an hour. Fixed
  with monotonic offsets from the connection's start
  (`TestTheTimersNeverReadTheWallClock`). The same pattern is still in
  `internal/bindings/speaker` (`lastTakeNs`, `VoiceSoundingUntil`,
  `playedWithin`/`arriving` compare against `time.Now()`): a step back
  would hold "voice audible" true, a step forward end it early. Unfixed;
  look there first if barge or the BLE yield misbehave right after a clock
  step.

- 2026-11-18 (00LQ): **a server killed and restarted at once leaves the
  audio devices to a process that has not let go.** The old process held
  the speaker past the new one's 10 s wait (`STILL held by pid ... opening
  anyway`), and the new capture open never delivered: no `[mic] clock` for
  ten minutes, the satellite heard nothing, nothing was logged. The user
- 2026-11-21, donut 41C8 moved to the lounge (no other Echo listening), volume
  21%, Wil at 6, 4 and 8 o'clock, 3 m at 6 and nearer 4 m at 4 and 8. Quiet
  wake 10/10 first try (crossings 0.51-0.87, peaks 0.79-0.92). Barge over a
  28 s announcement, one try each, on the 11-20 bench build (taps + stale
  reads, speex frame 1280): 4 of 8; every miss peaked 0.03 or lower against
  the 0.25 bar, i.e. nothing heard, and 6 o'clock went 0 of 3. Replaying the
  captures through speex at 10 ms frames removed 19.4-21 dB of the reply
  against 14-15 dB at 80 ms (the device's own 14.5-19 dB, which was the
  "gap at source" of 11-20), and the misses scored 0.57, 0.90 and 0.85 on a
  tap at 160 against 0.00 at 1280; one miss (the first announcement of a
  window) scored nothing at any frame. 20 ms frames removed 18.6 dB, 40 ms
  17.2 dB, and recovered fewer. Bench build at 160: 11 of 12 live (5/6 then
  6/6, 6 o'clock 4 of 4), +6% of one core during a reply (112% vs 106%),
  idle unchanged, reply self-score peak 0.09. The one miss (8 o'clock, ~4 m)
  showed no voice burst in the cancelled audio and scored at most 0.35 with
  residual suppression: level or model, not residue. The same replay on
  15LE's 11-20 Dot 2 round gave +0.1-0.4 dB at 160 (9.9-13.9 vs 10.2-14.0),
  so #1211's one-block filter costs the Dot 2 nothing and donut 6 dB. Not
  established why: a longer or more diffuse echo path on the donut needing
  the finer partition is the guess. Captures in
  em-diag/donut-lounge-2026-11-21 (local).
  heard constant crackling from that boot on. A clean restart (nothing
  holding the devices) cleared both. The capture now waits for its
  substream as the speaker does, logs `[mic] capture running` on its first
  audio and warns every minute while it has none. A test restart should be
  a single kill with nothing else killing it, or an OTA.
- 2026-11-18 (00LQ): **the LED ring is audible through the speaker.** A spin
  (a frame every 90 ms) is heard as ticking: each frame is an I2C write to
  the is31fl3236 and a step in LED current. Continuous idle animations (the
  LED Ring light's effects) make it constant. The Bluetooth radio adds a
  little (less with the proxy off). Unmeasured; nothing is mitigated yet.

## Volume / mute persistence

**Volume is applied in software, and the DAC stays at unity (2026-09-24).**
`PcmSpeaker.SetVolume` scales each period after the output chain, ramped
across one period so a change never lands as a step; the DAC's
`PCM Playback Volume` sits at 127 while audio is live and is only used to
mute around amp and stream changes. That is stock FireOS's arrangement
(AudioFlinger attenuates, the DAC is never written). It was done so the wake
sound (#120), mixed in AFTER the volume, plays at its own level whatever the
volume — with the volume in the DAC nothing we write can escape it. The level
keeps the control's law (0.5dB per step, unity at 127), so the controller, HA
and stored `startupVolume` values are unchanged; level 0 is now true silence
rather than −63.5dB. The speaker is silent until told a volume, and the
volume controller applies its level the moment it is wired (`SetVolumeApply`),
starting from 100, which is where Init used to leave the DAC.

**The scale stops at the codec's unity gain, and that ceiling is load-bearing.**
tinymix ctl 61 is the tlv320aic32x4 DAC *digital* volume: 176 steps of 0.5dB
spanning −63.5…+24dB, with 0dB at index **127**. The firmware shipped
`volumeMax = 175` — the control's own maximum — so the top 27% of the range
applied up to +24dB of digital gain to already near-full-scale PCM and
saturated inside the DAC. Measured on hardware 2026-08-13 (1kHz at −6dBFS,
recorded through the mic array): THD 1.5% at index 127, 2.3% at 136, **65% at
153, 89% at 170**, with the output level *flat* from 153 upward because it had
stopped being able to get louder, and h3 at −1.1dB relative to the fundamental
(very nearly a square wave). The control that isolates it: index 170 with the
source scaled down to land at the same acoustic level reads 1.1% — clean — so
the gain stage is fine and it is purely source × gain exceeding full scale.
Stock FireOS never writes this control **at all** (absent from
`/system/etc/audio_device.xml` and from every `/system` binary), leaving the
DAC at its 0dB reset default and taking user volume from AudioFlinger's
software attenuation, which only ever attenuates — that is why native Alexa
has no such distortion.

Two things not to undo: `DEVICE_VOLUME_MAX`/`volumeMax` stay at 127 (both
pinned by test), and the conversion lives in **one** place — `em_volume.py`,
because `level / 175` was copy-pasted into `em_controller`, `em_esphome` and
`em_api` with no test on any of them, which is how the wrong ceiling survived.
The lost headroom **cannot** be bought back from `Ext_Amp_Gain` (ctl 13): that
control is inert on this board — sweeping its full 6/12/18/24dB range moves
the output 0.0dB while still reading its new value back, the same shape as the
mute LED being on a different GPIO than Amazon's own HAL believed.
`HP Driver Gain Volume` (ctl 62) *is* live (+18dB commanded → +18.1dB actual,
THD 2.25%) if more output is ever wanted, but that is a taste call to make by
ear, and the speaker's behaviour above stock level is unmeasured.

The **physical buttons** traverse `volumeButtonFloor`(47, −40dB)…127 in 4dB
steps rather than the whole control: the scale is dB-linear, so the bottom
third is indistinguishable from silence and stepping across it spends presses
to go nowhere. Silencing the device is the mute button's job. Explicit `Set()`
calls are deliberately **not** floored — HA's volume 0.0 must still mean
silent — and a press from below the floor lands *on* it, so one press always
reaches audible.

`volumeButtonSound` is the optional physical-button preview (#637). It plays
only when the button actually changes the level and both voice and music have
been quiet for 100ms; HA/controller volume sets never play it. The cue mixer
sits after software volume for the wake sound's sake, so `VolumeCue` receives
`speaker.VolumeGain(newLevel)` and bakes that gain into its samples exactly
once. The cue is a single 350Hz electronic beep: a 36ms level body followed by
a 125ms exponential release, with only 3% second harmonic so the fundamental
remains dominant on the Echo's raw speaker path. Its rendered peak is
normalised to -3dBFS at maximum volume; the extra headroom keeps the sustained
low tone clean at the top of the range. It still bypasses EQ and the output
chain so its timbre never changes, while `VolumeGain` makes its level follow
playback's 0.5dB-per-index law. An extra Volume Up press at the ceiling replays
the max-level cue even though the level cannot change; Volume Down at the floor
remains silent. Repeated button presses replace the in-flight cue instead of
queueing.
The dashboard gates the setting on `volume_cue`, separate from `wake_cue`, so
firmware that can play wake sounds but predates the volume behaviour is not
offered a switch it will ignore.

Volume is **state, not a setting** — it rides the config channel but has no dashboard control (the slider was removed 2026-07-25: `SeedVolume` ignores later pushes, so moving it did nothing until the device restarted and any real volume change overwrote it). It is listed in `em_config_sections.STATE_KEYS`, exempt from section scoping, and shown read-only on the Status tab.

Volume persists through reboots **controller-side**: every device `volume_state` report is stored into the device's `startupVolume` config, and the device restores it via `Server.SeedVolume` on the **first config push per run only** (later pushes must not stomp live changes). Until seeded (or a local volume change makes the device authoritative), the device suppresses its connect-time `volume_state` report — reporting the boot-default level is what used to clobber the stored value on reboot. Mute is the opposite: **device-sovereign**, persisted locally in `/data/local/etc/echomuse/state.json` (survives OTA slot flips; written on toggle, restored at boot pre-connect — ADC mute immediately, red ring/button LED after LED init). **The write is synced, not only atomic (#849, 2026-10-11):** temp file, `Sync`, rename, then a sync of the directory. Write-then-rename alone survives a torn write but not a power cut: ext4 can commit the rename ahead of the data. In the 2.26.0 UAT a mute followed by pulling the power within seconds left VVV with a zero-length `state.json` ("unreadable, ignoring", boots unmuted) and 15LE with the previous `{"muted":false}`, twice each, while C95 kept its mute on timing; the same step had passed in the 2.25.0 UAT for the same reason. An unreadable file still boots unmuted. `sendspin/store.go`, `aec/persist.go` and `config/report.go` use the unsynced pattern and were left: losing them costs a re-pair, a re-learn or a snapshot.

## LED ring

- **2026-12-02, Dot 3 mute follows the privacy latch (EchoMuse #1300, measured there on 41C8).** Before the fix
  (v2.20.0-ea.3), presses about 0.17 s apart left the ring and the button LED
  opposite until a reboot: the gpio-privacy driver merges flips into one
  `KEY_MUTE`, and we toggled per event. On the fix build (20261130-0751-dev):
  6 slow presses, 5 double-taps, and runs of 3 and 4 quick presses all kept
  `state` and `state.json` in agreement, the saved mute following within
  ~0.25 s. A mute press raised the gpio-privacy interrupt count by 3 to 5, an
  unmute by 1. **Presses faster than about 0.2 s are partly dropped by the
  hardware**: three quick presses flipped the latch only twice (muted for
  0.2 s), so neither LED showed anything; a deliberate press mutes. Wake word
  ignored while muted, answered unmuted. Restart, reboot and power-cut checks
  not yet done.

- **2026-12-29: the listening ring points at the voice again.** The direction
  went with the old voice mode (f91902fd, 2026-11-18) as a side effect: its
  beam lock fed the ring, and nothing replaced it. That one showed the locked
  microphone, which EchoMuse measured as no direction (6 of 39 wakes near the
  talker). The estimate is EchoMuse's bf9ff6b (#1451), arrival times over the
  3.5 s before the wake word: 28 right, 0 wrong, 8 plain of 36 on their Dot 2.
  Here the satellite asks for it once a wake word has started a call
  (`Device.FindDirection`), and the answer belongs to that call: a late one is
  dropped. The marker is in the listening ring's colours (`server.PointAt`),
  not an overlay, so the volume arc's end brings it back. Checked by
  the owner on an Echo the same day: good.
  - **The same day, half an LED off (EchoMuse 0f4860f, #1467).** v3.0.0-ea.16
    went out with biscuit's `RingLED0` at 240, taken over from EchoMuse; three
    LEDs read off the clock face there give 225, and our test held the mapping
    to the old number. Both Dots' LEDs straddle the hours, so a voice between
    two LEDs now lights both alike. The Dot 3 points too: its array is 65 mm
    between opposite microphones, and its loopback being its own PCM, the
    aligner says when it last carried anything (`PlayedWithin`, held 500 ms).
    Radar had 240 and no direction until 2026-12-30, when Wil saw its action
    button between LEDs 7 and 8: 225 there too, with biscuit's microphones
    (EchoMuse 73a63bb, #1475). No raw radar capture exists.
- **2026-12-31: Identify also sounds, and can be stopped** (the owner). It was
  30 s of flashing that nothing ended and that says nothing of an Echo out of
  sight. Now 30 s of light, 15 s of light and chime; the action button ends it.
  The setup tool was not told of that press in v3.0.0-ea.17, so its Identify
  stays clickable; since then the Echo reports it (`identify_state`).
- **2026-12-29: a press during an announcement starts a call, and stays so**
  (the owner). EchoMuse's now stops the announcement (6a7a2fc, #1464), which is
  the more logical, but Voice Incubator's own firmware for the Voice PE starts
  a call there, and matching it counts for more.

## LED priority system


Turn-state ring colours (listening ring, thinking spinner) come from **LED scenes** (`em_scenes.py`), configurable per device (`ledScene` + custom colours). Firmware with the `led_anim` capability (v2.9+) **animates locally**: the controller sends one `led_anim` message per state change ({pattern: solid|spin|rotate|pulse|meter|off, colors, periodMs, ttlSec}) and the device renders frames on its own ticker (`internal/server/animator.go`) — controller/WiFi jitter can't judder the ring. `meter` throbs with the live speaker RMS (tapped at the ALSA write, so it tracks audible audio, not the ~5.5s-ahead send) — measured on the **voice plane only, before the music mix**, unlike the AEC far-end tap which deliberately sees the mixed output; a meter fed the mix throbs to the music bed before the response has started; its response curve is config-tunable (`meter*` keys → `AnimSpec` pointer fields → `resolveMeter`, which clamps independently of the dashboard ranges) because it is a taste parameter that needs iterating in a real room, not a firmware OTA per pass. `ttlSec` is bounded per phase — 30s listening, 135s spinner (**coupled to `_fetch_tts_audio`'s 60s timeout ×2 attempts, since the spinner spans HA think time AND the fetch — move one and move the other**), and computed per response for `meter` via `em_scenes.meter_ttl` so a long TTS cannot self-clear mid-answer. Loss-resilience: newer spec or raw `leds` frame atomically replaces the animation (generation counter), and `ttlSec` is a dead-man that self-clears the ring if the controller dies mid-turn. Legacy firmware falls back to controller-streamed frames. Controller `leds` messages carry an explicit `listening: true` flag on listening-ring frames — the device's direction overlay keys off it (pre-scene firmware inferred "listening" from an all-green ring, which breaks for any other scene; the heuristic remains as fallback for old controllers). The direction overlay brightens the base ring colour instead of painting green. Mute ring (red) and volume arc (cyan) are device-local and scene-independent by design.

Turn *outcomes* are distinguished by rhythm, not colour (red/orange/cyan are taken by mute/link/volume): `no_speech` gets one slow throb, `no_tts`/`tts_error`/`timeout` fast blinks, everything else ends silently. Both ride the existing `pulse` pattern with a 1s TTL so they retire on the device's own ticker — no follow-up message to lose. Driven by `device.last_turn_outcome` (set in `em_esphome._persist_turn` **and in `_record_dropped_turn`**, consumed once by `_leds_turn_end`).

**`no_ha` is the one cue that uses colour, deliberately.** A turn with no ESPHome server or no HA connection behind it does not report an outcome of the turn — it reports that there is nothing above the device to answer — and orange already carries exactly that on this hardware, since it is what `pulseOrange` shows while the device cannot find a *controller*. HA missing is the same condition one hop further up, and no rhythm in the scene colour can say "the fault is upstream". It runs as two throbs (500ms period against the 1s TTL floor; `runPulse` starts and ends dim, so the count is the readable part) after a 600ms hold of the listening ring — the wake word WAS heard, and the ack has to land before the fault or the two read as one signal. The hold costs the wake listener the same delay before it restarts.

**Start a device-local pulse ONCE per state, never once per attempt.** `OnDisconnected` fires at the top of every reconnect-loop iteration and again after each failed connect, and the handler used to cancel the running goroutine and start a new one at phase zero — mid-brightness, rising. So the ring ran ~two cycles and hard-cut back to the middle, at an interval that is not a multiple of the pulse period, which is why the jump landed somewhere different each time ("like a poorly repeating gif", reported 2026-08-29). `pulseKind` at the call site makes the restart idempotent; all three state callbacks run on the single `Run` goroutine, so it needs no lock. Phase is derived from elapsed time (`pulsePhase`), not a step counter, for `runPulse`'s reason: a step counter advances one step per tick however late the tick was, so the cycle stretches under load instead of skipping ahead within it.

Playback ring clearing waits for the device's `playback_stats` (`device.playback_done`), NOT a wall-clock estimate. The old estimate subtracted socket-write time — which completes near-instantly however slow the wire is — so it cleared the ring up to 6.1s early on exactly the links that needed longest. `playback_stats` is emitted once the audio channel drains after EOS, i.e. the real end of audio; the timeout is only a backstop for the report never arriving.

`server.go` maintains a `ledMode` (direction arc vs. system). System-level LEDs (controller commands, mute ring, pulse animations) always win over the beamformer direction arc. Two paint suppressions in `SetLEDs`/`SetDirectionLEDs` (state is still recorded in `baseLEDs` so the ring can be restored):

- **The ring belongs to the LINK STATE, and mute yields to it.** `linkDown`
  (disconnected OR pending approval) is set by the connection callbacks, and
  `suppressPaint` — pure, truth-tabled — lets the device's own orange/white
  pulse paint through the mute suppression. A muted device that lost its
  controller used to sit showing red, which is not merely less useful than the
  pulse, it is FALSE: red says "muted and working". `OnConnected` has always
  called `RestoreMuteRing` with the comment "orange pulse overwrote the red
  ring — restore it", and the pulse never overwrote it, because the
  suppression below could not tell a controller frame from the device's own.
  The same bug hid the white pending pulse.
  **The action and volume buttons go inert while `linkDown`**, gated at the
  consumers in `cmd` rather than in the evdev binding, which is the portable
  hardware layer and knows nothing about sessions. **The MUTE button stays
  live**: the ADC mute is hardware and its button LED is a GPIO, so it is the
  one control that works with no controller at all — and making it inert would
  hand back a live mic on reconnect, since mute is persisted in `state.json`.
  **One action-button gesture is handled BEFORE that gate: a 5 s hold asks
  to pair** (`client.PairHold` → `StartPairing`, `internal/client/pairing.go`),
  since the device that cannot connect is the one that needs it. The press is
  forwarded as usual (the controller ignores presses); the release ending the
  hold is swallowed so it does not also reach HA as a long press. The window
  is two minutes and closes early when the credential files change — the
  approval installs new ones and bounces the link, and a redial still
  carrying `pairing` would raise a second request for a device already paired.
  **Three link rings, and they must stay three.** Orange pulse: no controller
  answered. Orange with odd and even LEDs alternating: a controller answered
  and refused this device (`errRefused`: a certificate our CA did not sign, or
  the controller's `refused` message), which the owner fixes by holding the
  button. White pulse: pending approval. The first two looked identical until
  2026-09-26, so a device that needed pairing looked like one waiting for its
  network. Run keeps whichever held state it is in across redials (`held`).

- **On a FireOS 6 kernel the mute button LED is Amazon's, not ours.** Its
  `amz_privacy` driver (`amz_priv.c`) owns gpio444, toggles its own state on
  every mute release, can be put INTO privacy from software
  (`privacy_trigger`) but never out, and always boots unmuted. So after a
  reboot while muted the two ran opposite for good, including a lit button
  over a live mic (15LE, 2026-09-26). `internal/bindings/led/privacy.go`
  finds it by name; `server/privacy.go` reconciles after every press and at
  boot, and every disagreement resolves to muted. FireOS 5's kernel has no
  such driver and we drive gpio444 ourselves. Never read its
  `power_button_state`: it blocked the console.

- **Mute ring** (solid red) is device-sovereign — enforced since v2.7.8: controller LED writes are recorded but not painted while muted. Needed because muting now terminates an active turn (controller cancels + `speaker_flush` on `mute_state`), so the cancelled turn's LED cleanup arrives after the red ring is up.

- **Volume arc** owns the ring for its 2s display window against *animations* — they repaint ~every 100ms and would otherwise stomp the arc within one frame. It does **not** outrank a deliberate action-button press: a dot release calls `CancelVolumeDisplay()`, which drops the hold so the listening frame paints (it deliberately does not repaint — the controller's frame lands within an RTT, and clearing to black would put a dark gap between the two). The arc is protection from repaint churn, not from the user. On expiry the ring repaints the latest `baseLEDs` frame (`onDisplayExpire` → `paintBaseLEDs`), handing back mid-animation. The arc shows only for physical volume button presses (v2.9.5): remote sets and the boot-time volume seed apply silently (`volumeController.Set` showRing flag). The mute-button LED is sysfs gpio444, active-high — not the gpio445 in Amazon's `libled_hal.so`, whose constant is off by one and whose pad is muxed away (stock drives the pin via the `/dev/mtgpio` ioctl; see `mute_button.go`).

## Where the serial comes from

The whole fleet is keyed on it, so a missing one is not cosmetic: every device
that cannot resolve a serial registers as `unknown-device` and they collide
with each other. Three sources, in `GetSerialNo`, and emOS's `init.c` mirrors
the same order for the same reasons:

1. **`/proc/idme/serial`** — Amazon's ID Manager, exported by their kernel
   driver and world-readable. The hardware value, needing no property service
   and no bootloader argument, and it answers identically under FireOS, emOS
   and TWRP. Verified 2026-09-15 on a v1 (matching `getprop` exactly) and a v2
   in recovery.

2. **`getprop ro.serialno`** — needs Android's property service, so FireOS only.

3. **`androidboot.serialno` on the kernel cmdline** — needs Android's init NOT
   to have run, since it consumes every `androidboot.*` argument and strips it.

**idme leads because the cmdline is not reliably there to be read.** On FireOS 6
the kernel is 32-bit, so `COMMAND_LINE_SIZE` is 1024; LK wraps the image cmdline
with 421 bytes of prefix and 344 of suffix, and emOS's own cmdline is 385 bytes
against stock's 70. Total 1150, and `androidboot.serialno` — near the end of
LK's suffix — starts at byte 1040 and is cut off before the kernel sees it.
FireOS 5 boots aarch64 where the limit is 2048 and the same string fits, which
is why this presented as specific to amonet 2.x. Measured on the spare,
2026-09-15.

**The cmdline is the only source that can be WRONG rather than absent**, and it
cannot be guarded against: a value cut mid-truncation is short but well formed,
and procfs appends a newline either way, so it is byte-identical to a serial
legitimately last on the line. Using it at all is therefore logged.

A value that is not printable ASCII is **rejected**, not passed on. This is an
identifier the controller stores, logs and keys rows on, so a plausible-looking
wrong one is worse than none — `unknown-device` at least says it does not know.
EchoMuse's `emos/init/serialcheck.c` covers both parsers off-target, in emOS's CI.

**`/proc/idme` carries more than the serial**: `board_id`, `product_name`,
`productid`, `device_type_id`, and per-unit `alscal` and `miccal.0`–`miccal.6`.
The board fields are the identity candidate for #541 — `/proc/device-tree/model`
reads `MT8163` on every board using that SoC and cannot discriminate between
them, while `device_type_id` (`A3S5BH2HU6VAYF` on a Dot 2) can. The calibration
values have never been read by anything here.

## The emOS console password

`consolePassword` arrives on the config push and the firmware does exactly one
thing with it: writes `/data/local/etc/echomuse/console.pw`
(`config.WriteConsolePassword`). It never checks it. **emOS's init reads that
file and puts the prompt in front of the shell**, because the console has to
work when the firmware is not running — which is precisely when someone needs
it.

Three things not to undo:

- **The field is a POINTER.** An empty record is the legitimate "no password"
  setting, so with a plain string plus `omitempty` a removal would be
  indistinguishable from a field nobody sent, and clearing the password could
  never reach a device. Same reason `DuckDb` is a pointer.

- **Written only when the content changes.** The config push repeats every
  setting on every reconnect, and this device runs for years on eMMC that
  cannot be replaced, so an unconditional write spends a flash write per
  reconnect to store bytes already there.

- **Written from the config handler in `control.go`, not through
  `OnConfigApplied`.** There is no in-process consumer for a callback to serve,
  and a callback nobody registers is a feature that silently does nothing.

Written to a temp file and renamed, so init can never read a half-written
record: a truncated one parses as unusable, which is read as NO password, and
would leave the console open exactly while it looked configured.

The record is `<iterations>:<salt hex>:<hash hex>`, already hashed by the
controller — no plaintext passes through the firmware. The rest of the design,
including why hashing is worth it when deleting the file defeats it, is in
`controller/CLAUDE.md`.

## The Voice Incubator satellite (`internal/incubator`)

- 2026-11-23: protocol 3. The app (voice-incubator 6e3aa08, in 0.3.4) sends
  AUDIO_OUT at 48 kHz to a satellite whose HELLO lists it in
  `output_sample_rates`, after a CONFIG; the Echo now offers 16000 and
  48000 and plays a 48 kHz reply as it comes, past the Upsampler. Firmware
  for the Voice PE with it (firmware-voice-incubator 3db3ccd, named in the
  app's commit) was not public, so this follows the app's protocol.py; the
  interop vectors are regenerated against it (3597763), the app's own
  Hello.parse reading our rates and its own CONFIG read by our codec.

- **2026-11-17, the Voice Incubator's wake word stack on an Echo (00LQ,
  emOS, v2.19.0), by `tools/mixednet_probe`.** Front end
  (`internal/microfeatures`) plus one `okay_nabu` stream (`internal/mixednet`),
  paced at 80 ms of audio a tick: 4.2% of one core for one model, 7.1% for
  two, 12.3% for four, no late tick (longest 4 / 10 / 24 ms); 2 cores online,
  42 °C, the server running beside it (CPU frequency not recorded). Against
  the ~23% this file gives for openWakeWord, measured earlier on another
  Echo, not in this run.
  Parity: the app's okay-nabu recording gives every frame, probability and
  the detection (frame 138, report 235/255) identical to the host. The
  probe's seeded broadband audio does not quite: with the input bytes
  identical (hash `d122071c` both sides), 2 of its 998 frames differ, both in
  channel 38 (~7 kHz) and both one int8 step higher on the Echo (frame 64: 19
  against 20; frame 741: 17 against 18). One channel, one direction, fits a
  single table entry: the front end builds its filterbank tables once with
  float math from the C library, and bionic's rounding a last bit
  differently from glibc's is the suspect (not yet confirmed by a table
  dump). Neither
  is known to equal the ESP32's (newlib). Accepted as is: one step in 256, a
  few frames, the top of the band. A first report of a mismatch was the
  probe's own fault: its audio came from Go's float math, which rounds
  differently on 32-bit ARM, so it now generates the audio in integers.
  The parser's refusal table, field sweep (5.7 s), trial test, frame-width
  refusal and cutoff conversion pass on the Echo, 29 tests and subtests
  under `-test.v`: the first run of the range checks on the real 32-bit
  target. Phase 1 hashes for reference: host `4d99a062`, 00LQ `2b79ae70`.

- **2026-11-17, the Echo as its own Incubator satellite: who a reply's end
  belongs to (00LQ, feat/integration).** The voice plane has one stats
  slot, and a satellite reply's end must go to the satellite
  (PLAYBACK_DRAINED), not the controller (it reads as a turn's
  `playback_stats`; seen once on 00LQ, a cancel during a reply logging the
  stream's barge window at the controller and the app waiting 12 s for the
  fallback drain). `cmd/incubator.go` owns the plane from a satellite
  period to its report, and at the satellite's own flush keeps it only if a
  period sounded within 50 ms (`VoiceSoundingUntil`): a stream cut while
  priming never reports. Whether it was playing is known only to the ALSA
  loop, so the sign can misroute in two rare cases, both accepted: a stream
  cut after a stall longer than that (its report goes to the controller),
  and a priming stream cut just after another finished (ownership held
  until the next satellite stream's report). The session lets an awaited
  PLAYBACK_DRAINED go at any cut, so neither stalls the app.

- **2026-11-17, the app's wake words on the Echo's own satellite
  (`incubator_wake`, host tests only so far).** One path carries the
  microphone: the device's callback queues each 80 ms chunk to the
  session's worker (16 deep, dropped and counted when full), which keeps the
  1.5 s pre-roll, feeds a listening call, then runs the front end and
  detector. A detection's call starts with the pre-roll up to the chunk
  that detected, and the next chunk follows as live audio, proven
  byte-for-byte on the app's okay-nabu recording against the stack run
  directly. Three choices: (1) four slots, the measured figure, not the
  executor's six; (2) the Echo's own wake word stands down while a model is
  loaded (its crossing opened a session to a controller that runs no turns
  here); (3) `WakeWordOn()` does not gate the app's words: HA's picker is
  unreachable under this backend, and 00LQ's has been off since a test.
  Mute must close the satellite's microphone, not only cancel the call:
  with a model loaded the tap kept the stream running through
  `stopMic`, and a wake soon after unmute would have sent up to 1.5 s heard
  while muted. Each chunk carries the microphone opening it came in; one
  from an earlier opening is dropped, and a new one empties the pre-roll (a
  chunk queued before the mute but taken after the unmute leaked one chunk
  in a test run before that). The first server build to link the front
  end failed on duplicate `kiss_fft*` symbols: `internal/aec` vendors
  speex's kiss_fft under the same names (the probe never linked the AEC).
  The front end's are renamed `msf_kiss_*` by `-D` in its cgo flags, the
  vendored files untouched.

- **2026-11-18, the Echo's own satellite on 00LQ: the call-only stream, a
  dropped data link, and the cost (v2.20.0-ea.1-66-gfe6588e).** The
  call-only microphone stream (data_call.go) runs on every restart: the
  app's models load before the controller's mic_start, so the satellite
  opens its own stream (`call microphone started`) and hands over when the
  controller's arrives (`stopped`, about 30 s later); wake calls worked
  throughout. The data link was dropped by blocking its local port's output
  for 60 s (iptables, the second of the firmware's connections to :8770):
  the Echo noticed after about 30 s, redialled at once, restored the mic
  stream on the new link, and a hey_jarvis call 7 s later went through; the
  controller closed the old link on its keepalive timeout and kept the new
  one (data_ws is compared by identity). Cost with three of the app's wake
  words loaded beside openWakeWord: the server process 51% of one core over
  30 s, about a quarter of the two cores online; the controller's hourly
  cpuPct averages read 17-19% the day before and 16-22% since. 33-40 °C, no
  dropped microphone audio logged.

- **2026-11-18, the Echo announcing its own satellite (incubator_mdns,
  fe72d4b) and VLANs (00LQ).** The Echo's record (zeroconf RegisterProxy,
  host `<name>-vi`) was sent, but the app is on another VLAN and mDNS does
  not cross: with the controller standing down the app lost the Echo
  ("Satellite went away", no new "appeared" for minutes). The controller's
  record is what bridges VLANs (announced on its own network, at the Echo's
  address), so it announces as before, beside the Echo's (f2fad2d). Both
  under the same instance name and host register without a rename, and the
  app connected within a second. The Echo's own record matters only where
  the app shares its network, or without a controller.

- 2026-11-19: a recognized speaker's color. The app sends it on
  `processing` as `r`, `g`, `b` (server.py `_speaker_event`, absent when
  nobody was recognized, "so the device keeps its own"), and its design
  says the satellite's ring takes that person's color while the command is
  processed (DESIGN.md, People). The Echo paints its thinking spinner in
  it (the head; the trail at 30%, the scene's own ratio), the scene's
  speed and time-out kept; the call owns the color, so it ends with it.
  The firmware-voice-incubator reference has no LED code of its own for it.

- 2026-11-19: the app's voice enrolment and wake word recording read a
  satellite's second capture while monitored (`AUDIO_MONITOR_AEC`, asked for
  by HELLO `monitor_aec`; voice_incubator server.py, enrollment.py). Nothing
  else reads it. The second capture in calls (`AUDIO_IN_AEC`, HELLO `aec`)
  is optional: speaker identification, the wake word check and the
  transcript fall back to the first capture. On a VPE the two differ (AGC
  vs echo-cancelled, no AGC); the Echo's one capture is already
  echo-cancelled with a fixed gain and no AGC, so it sends the same frames
  as both monitor messages, and says `monitor_aec` exactly when it says
  `monitor` (the live listening switch). Calls send one capture. The
  monitor queue doubled (64) for the two frames per chunk. Checked by the
  app's own parser (the interop vectors, regenerated).

- 2026-11-18: `internal/microfeatures` passed here (glibc 2.41) and failed
  on CI's ubuntu-24.04 (glibc 2.39): 3 of 6 reference cases differed. The
  frontend's set-up tables take their last bit from libm; under 2.39 two
  filterbank weights of ~800 were one step in 4096 off (`log1pf`; 2.41's is
  correctly rounded, CORE-MATH), the window (`cosf`) and PCAN (`powf`)
  tables matched. The same cause fits the Echo's 2-in-998 frames of
  2026-11-17 (channel 38, bionic's libm). Fixed by computing the three in
  double and rounding once (`msf_math.h`, by `-include`, vendored sources
  untouched): all 963 table entries equal the reference under 2.41, 2.39
  and 2.36, and the test fails on 2.36 without it.
- 2026-11-19: the button over music, as the Voice PE's centre button
  (firmware-voice-incubator `devices/voice-pe.yaml`, one gesture, a click
  under 1 s): intercom, ringing timer, call, then music playing → pause
  (`media_player.pause` on the Sendspin group), music the button paused →
  play, then a call unless muted. So over music a press never starts a call
  there either; the wake word does. The Echo pauses HA's media player or
  its Sendspin group (`controller@v1`, now in `supported_roles`;
  `client/command` only for a command the server lists in `server/state`,
  only while the Echo holds `player@v1`), proven against aiosendspin 10.2.1
  and 9.1.1 (`tools/sendspin_interop`, "the button"). The controller role
  needs no playback rights: the activation check now asks for them only
  when `player@v1` is among the roles. The interop runner's builder went to
  golang:1.26.11 with `-buildvcs=false` (git in the container cannot read
  the checkout's status).
- 2026-12-23: Home Assistant is told `playing` during an announcement, never
  `ANNOUNCING` (`esphome.MediaPlayer.Set`): its ESPHome integration has no
  entry for it and raised `KeyError` on each one (2026.12.3; dev the same),
  so the player stayed on idle. ESPHome's own firmware does the same. The app
  still gets `announcing`/`announced`, which come from the player itself.
- 2026-11-19: `announcing` and `announced` (DEVICE_EVENT), the Voice PE's
  from its media player's on_announcement and on_state. The app waits on
  them (server.py `_speak_stream`, 10 s to start, 120 s to end) when its
  reply is Home Assistant's TTS on the satellite's own media player; before
  them it logged "the announcement did not start in time" on every reply.
  The Echo sends them on its media player's change into and out of
  Announcing, in order through one goroutine (OnState runs under the
  player's lock). A press that stops a ringing timer or cancels a call
  also ends an HA announcement (`StopAnnouncement`, music underneath
  carries on), as the Voice PE's.
- 2026-11-19: HELLO `stop_word`. The app then pushes "stop" with the wake
  words and it stays (server.py `_kept_stop`); the satellite runs it only
  while armed, which on the Voice PE is `responding` until the call ends,
  or a timer ringing (voice-pe.yaml `listen_for_stop`). Heard in a call it
  ends it as the button does (`on_stop_word`: cancel, and stop an HA
  announcement); outside one (a ring) it starts a call "stop" as before.
  The arming is computed in `showLocked` (every state change passes there)
  into an atomic the wake worker applies under `detMu` before each chunk,
  so the session lock and the detector's are never held together. A
  disarmed model is skipped by the detector; "stop" takes the fourth of
  `ModelSlots` (4) beside the app's three wake words. Before this, "stop"
  ran armed throughout but was loaded only for a ring.
- 2026-11-19: the intercom (HELLO `intercom`), with the Echo's own rule on
  top of the Voice PE's: called (MONITOR `intercom`), it rings and waits, a
  green pulse and a ring tone on the cue path (`PlayCue`: no stream, so the
  app's playback accounting is untouched), microphone closed and the other
  side's AUDIO_OUT dropped, until a tap here answers. Then the first capture
  alone goes as AUDIO_MONITOR (no second capture, no WAKE_REPORT, as
  set_monitoring_ with intercom), it reports `monitored` and `intercom`
  `connected`, and the dashboard's privacy line says intercom. Unanswered
  for 30 s, or muted while it rings, it sends `intercom_end` (the app ends it
  on the other satellite, voice_incubator server.py `end_intercom`); a tap
  answered ends it the same way; the app's MONITOR off ends it with nothing
  back. Wake words are not answered meanwhile. No switch (the owner's call):
  the consent is the tap. The protocol has no "ringing" for the caller, who
  hears the app's connect tone and then silence until the answer. Until
  this, `intercom` was simply never built; no decision against it is on
  record.
- 2026-11-19: a standalone satellite serves with or without its app
  connected. With the controller stopped, the app (0.3.2, across VLANs) lost
  the Echo: the controller's mDNS goodbye made it drop the session
  (discover.py: Removed ends it), and after a reboot only the Echo's own
  record existed, on its VLAN. `Serving` required the app connected, so the
  Echo then fell back to "no controller": the orange pulse, and the volume
  and action buttons inert. Now a running standalone satellite is enough.
  Upstream 0d6df75 (after 0.3.2) keeps a session through an mDNS removal
  and reconnects to the last address.

## emOS without a network (2027.1.0, 2027-01-01)

- **emOS 2027.1.0-ea.1 starts the firmware after two minutes with no network**
  (its `net_wait`; 0.12 waited for ever). A router slower than the Echo after a
  power cut is enough. Read through for it: the ESPHome and
  satellite records already wait for an address (`cmd/mdns.go`), a pending WiFi
  change is undone by us at the start and no longer by init, the DHCP wrapper
  goes in with no client running. The Sendspin player did not: it registered
  its record once, failed without an address and stayed off until the next
  config push. It uses `announce` now, which also follows a changed address.
- **Run on an Echo the same day** (the owner; emOS 2027.1.0-ea.1, firmware
  v3.0.0-ea.17-3-gd1705906): started with its DHCP address refused, which is no
  network to init (it asks for an IPv4 address). The ring went to our orange
  pulse; given the address, it reconnected at once and Music Assistant played.
- The setup tool accepts that release as it is: version order, trial support.
  EchoMuse's firmware is not needed for it; "firmware first" in its notes is for
  new WiFi from a phone (660b85706), which EchoHome does not have. Taking that:
  offer it only without WiFi, never because no controller answers, since ours
  is stopped on purpose.

## The Echo's ESPHome device (`internal/esphome`, `cmd/esphome.go`)

- 2026-11-19: the device reports its WiFi chip's factory MAC
  (`platform.WiFiMAC`: a wireless interface, `addr_assign_type` 0, a
  globally unique unicast address; the default route's first), kept in
  `esphome.mac`. Until then it reported `02:EC` + sha256("echohome:" +
  serial), a scheme from the controller's emulated ESPHome devices, which
  lived on the controller's host and had no chip. That address can never
  match a DHCP lease, so Home Assistant's dhcp integration
  (`registered_devices`, by the device registry's MAC connection) could
  not follow an Echo's changed IP. Real ESPHome devices follow a changed
  IP by mDNS (own subnet), by DHCP/router-integration matching on the real
  MAC, or by DNS when the router registers the DHCP hostname; HA's ESPHome
  integration discovers new devices only by mDNS and MQTT
  (`esphome/discover/#`). Measured: the router's DNS has no name for 00LQ
  (reverse lookup NXDOMAIN): emOS's `udhcpc` is started without
  `-x hostname:`, so no hostname reaches the router. The satellite takes
  the same MAC (Voice Incubator matches a satellite to its ESPHome device's
  media player by MAC, `hass.py` `device_media_player`) and reports it in
  `incubator_state`, so the controller's record across VLANs carries it.
  Ruled out: unicast mDNS to the HA host (a dozen sockets on its UDP 5353;
  Linux hands a unicast datagram to one of them).
- 2026-11-19: Sendspin plays without the setup tool. `sendspinEnabled` is
  owned (switch 29, "Sendspin player"), and the player no longer stops when
  the controller link goes (`sendspinLinkDown`, EchoMuse's one-system rule
  of 2026-09-30, removed): it starts at boot from the kept config and the
  Echo's setting. Pairing stays the setup tool's (the owner's choice): the
  token and `sendspinUnpaired` are there only, and HA's switch refuses to
  turn on until the Echo holds a pairing (`sendspin.PairedServers`, read off
  `sendspin.json` without a player) or unpaired access is on. The
  dashboard's switch sets the same value, since it turns the player on to
  pair: the controller re-pushes its value on every connect, so a pushed
  value counts only when it differs from the last pushed (kept as
  `sendspinEnabledPushed`), and the last change of the two wins. A first
  version had HA switches for both keys and the token as a text sensor
  (keys 30, 31, never released, not reused). Tested on 00LQ with Music
  Assistant across VLANs by "Manual IP addresses for discovery" in its
  Sendspin provider: playback, and the button's pause and resume.
- 2026-11-19: switched off, the player says goodbye "restart", not
  "user_request". Across VLANs Music Assistant dials the address entered
  under "Manual IP addresses for discovery" only when its Sendspin provider
  starts (music_assistant providers/sendspin/provider.py, `connect_to_client`
  with `retry_initial_connection`), and after a dialled connection ends it
  dials again only after "restart" (aiosendspin 9.1.1 and 10.2.1,
  `should_retry_server_initiated_connection`; "shutdown" does not either,
  tried). With "user_request" 00LQ switched off and on in HA stayed gone
  until Music Assistant restarted. Proven by the interop's "switched off
  and on" scenario against both versions. Backoff doubles to 300 s.
- 2026-12-18: switched off, the player now says goodbye "shutdown" (EchoMuse
  #1360, 3a60885), the spec's word for a device going offline, after which
  a server SHOULD reconnect; a rename still sends "restart". aiosendspin
  redials after "shutdown" from 11.0.0 (`_AUTO_RECONNECT_GOODBYE_REASONS`,
  read in each version's source); 9.1.1 and 10.2.1 only after "restart",
  which is why it was "restart" from 2026-11-19. The owner, the only user,
  runs Music Assistant with aiosendspin 11.0.0 and chose to stay current.
  The interop's "switched off and on" passes on 11.0.0 and fails on 10.2.1,
  as read; its harness does not run on 13.1.0 or 14.0.0 yet
  (`trust_unpaired` is gone), which EchoMuse #1371 addresses.
- 2026-11-19: the ring while music plays, the owner's ask: a select (32,
  "Ring while music plays", kept on the Echo as an index into an
  append-only list: Off, Level meter, Colour drift) so more can follow. It
  takes the idle ring in place of the LED Ring light while HA's media
  player plays or a Sendspin stream is active (polled every 250 ms,
  `watchMusicRing`), under everything the satellite shows. The meter is the
  scene's reply meter with `Source: "music"`: the speaker's levelTap is the
  voice plane's alone by design, so the music plane's RMS is measured
  beside it (`PcmSpeaker.MusicLevel`, before mixing) and the animator reads
  that instead.
- 2026-11-19: the ring while music plays takes the LED Ring light's colour
  and brightness, on or off (the owner's ask, after trying the scene's
  reply colours): meter and drift alike; the meter keeps the scene's
  response curve. A colour change on the light repaints it at once.
- 2026-11-19: with the link ring standing aside for a running satellite, an
  app that is away showed nothing. Now a 200 ms flash of the link pulse's
  orange every 5 s once it has been away 15 s (`watchAppMissing`), through
  `Server.Flash`, which hands the ring back: the continuous orange pulse
  had overlapped the music ring and the LED Ring light.
- 2026-11-19: with the setup tool stopped for a while, the Echo found it
  again only after up to ~2 min (the controller link's static backoff: 5,
  5, 10, 20, then 60 s per endpoint, the setup tool's address plus one mDNS
  try; across VLANs mDNS can't shorten it). Capping it at 15 s was offered
  and declined: the delay is acceptable as it is.

## The DHCP hostname (`internal/dhcpname`, `cmd/dhcpname.go`)

- 2026-11-19: the DHCP hostname without changing emOS. On 00LQ emOS runs
  `/sbin/udhcpc -B -f -i wlan0 -s /tmp/udhcpc.sh` (init.c net_main,
  `dhcp_fos6`), no hostname; `/sbin/udhcpc` is a symlink to busybox on the
  rootfs RAM disk, which is writable; init (its net worker, the client's
  parent) respawns the client when it exits (`dhc = -1`, then `spawn(dhcp)`
  on the next 5 s turn with carrier). So the firmware swaps the symlink for
  a wrapper adding `-x hostname:` and stops the client: every request and
  renewal carries the name, where a second one-shot client would have left
  renewals without it. emOS's hook acts on bound and renew only, so the
  address is not flushed in the gap. The name is the label as a DNS label
  plus the serial's last four (`em_labels.hostname`); a rename whose
  hostname another Echo has is refused.
- 2026-11-19: verified on 00LQ: the running client is `/sbin/busybox udhcpc
  -x hostname:<name>-00lq -B -f -i wlan0 -s /tmp/udhcpc.sh`, the address
  unchanged, and the router's lease shows the host name (class ID
  `udhcp 1.38.0`). The emOS change for a DHCP hostname, once planned for a
  fork of EchoMuse, is not needed.
