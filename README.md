# Form Coach 3D

Live workout coaching in the browser. Point your webcam at yourself, pick an exercise,
and start moving: a 3D skeleton mirrors you in real time, counts your reps, and tells
you (on screen and out loud) when your form slips.

Pose tracking is done by Google's
[MediaPipe Pose Landmarker](https://ai.google.dev/edge/mediapipe/solutions/vision/pose_landmarker),
which finds 33 body landmarks in every camera frame and estimates where they sit in 3D.
Those landmarks drive a skeleton rendered with [Three.js](https://threejs.org) that you
can orbit and zoom while you train. Everything runs on your device: no video or pose
data ever leaves the browser.

## Contents

- [What it coaches](#what-it-coaches)
- [Downloads](#downloads)
- [Setup](#setup)
- [Running it](#running-it)
- [Using it](#using-it)
- [How it works](#how-it-works)
- [Tuning and adding exercises](#tuning-and-adding-exercises)
- [Releases](#releases)
- [Troubleshooting](#troubleshooting)
- [Limitations](#limitations)

## What it coaches

Every exercise needs your whole body in frame for reps to count.

### Strength

| Exercise | Counts a rep when | Form checks | Camera placement |
| --- | --- | --- | --- |
| Squat | knee angle drops below 100° and you stand back up past 165° | forward lean over 45°, knees caving inward | 45° to you, whole body in frame |
| Push-up | elbow angle drops below 95° and you press back past 155° | hips sagging or piking out of line | side-on, at floor height |
| Bicep curl | an arm curls below 50° and fully extends past 150° (left and right counted separately) | elbows drifting off your sides | facing you, whole body in frame |
| Shoulder press | elbows lock out above 160° with both wrists over your head | leaning back | facing you, whole body in frame, room above your head |
| Lunge | front knee drops below 100° and you stand back up past 160° | torso leaning forward | side-on |
| Romanian deadlift | hips hinge below 110° and you stand tall past 165° | knees bending into a squat | side-on |
| Bent-over row | an elbow pulls below 90° and lowers past 150°, while you stay hinged forward | standing up out of the hinge | side-on |
| Lateral raise | arms rise above 80° from your sides and lower below 25° | bent elbows, going above shoulder height, swinging | facing you |
| Glute bridge | hips extend past 165° and lower back below 145° | heels too far from your hips | side-on, at floor height, lying on your back |

### Cardio

Faster moves, each counted on a simple cycle. The HUD shows your pace in good reps per
minute over the last 30 seconds.

| Exercise | Counts a rep when | Form checks | Camera placement |
| --- | --- | --- | --- |
| Jumping jacks | hands go overhead (above 140°) with feet at least 1.6 hip widths apart, then back down | arms up but feet still together | facing you, room above your head |
| High knees | a thigh lifts above 70° from vertical, nearly level (each knee counts) | leaning back | facing you or at 45° |
| Burpees | you go from standing, to a straight plank, and back up tall | sagging out of the plank | side-on, room to kick back |
| Mountain climbers | from a plank, a knee drives in until the hip closes below 100° (each knee counts) | not in a plank (counting pauses) | side-on, at floor height |

Burpees don't check for the jump at the end, since the 3D landmarks are measured
relative to your hips and can't see you leave the floor.

A rep that goes through the motion but misses the range (a half squat, a half curl) is
logged as **not counted** along with the reason, so you can see exactly what to fix.

## Downloads

Every release on the [releases page](https://github.com/tanayseven/physical-trainer/releases)
has the app for each platform. Each wraps the same page in the system's web view, and
needs an internet connection to load the pose model and libraries when it starts.

| Platform | File | Notes |
| --- | --- | --- |
| Android | `form-coach-3d-<version>-android.apk` | Allow installing from your browser or file manager. Asks for the camera when you start it. No session recording. |
| Windows | `…-windows-x64-setup.exe`, or `…-windows-x64.zip` to run without installing (`arm64` for Arm PCs) | Not signed, so SmartScreen warns: **More info → Run anyway**. |
| macOS | `…-macos.dmg`, or the `.app` in `…-macos.zip` | One app for Intel and Apple silicon. Unless it's notarized, open it once from **System Settings → Privacy & Security → Open Anyway**. Asks for the camera when you start it. |
| Linux | `.deb`, `.rpm`, `.pkg.tar.zst` (Arch), or `…-linux-x64.tar.gz` | Needs GTK 3 and WebKitGTK 4.1; the camera goes through GStreamer's `plugins-good`. |
| Web | `…-web.zip` | Static files to serve from anywhere over https. |

## Setup

### 1. Install mise

Tooling is pinned with [mise](https://mise.jdx.dev). The app itself is a single
`index.html` with no build step. `mise.toml` pins Node, which runs the local dev server,
and the tools the Android and desktop apps are built with (Java, Go, Wails, nfpm), at
exact versions whose downloads are checked against `mise.lock`.

```bash
brew install mise                   # macOS
curl https://mise.run | sh          # anywhere else
```

Activate it in your shell once, so pinned tools land on your `PATH`:

```bash
echo 'eval "$(mise activate zsh)"' >> ~/.zshrc && exec zsh    # bash: swap zsh for bash
```

Don't want to change your shell config? Run `mise en` from this directory for a subshell
with the project's tools on `PATH`, or prefix one-off commands with `mise exec --`.

### 2. Install the pinned tools

```bash
cd form-coach-3d
mise trust      # review mise.toml first; it pins the tools and defines a few tasks
mise install    # Node only needs `mise install node`; the rest build the apps
```

After changing a version in `mise.toml`, run `mise lock` and commit both files.

<details>
<summary>Prefer not to use mise?</summary>

Nothing requires mise. Any Node 20.11 or newer runs the dev server:

```bash
node scripts/serve.mjs
```

Or serve the folder with anything that serves static files on localhost, such as
`python3 -m http.server 5173`.
</details>

## Running it

Browsers only give camera access to pages served from `localhost` or `https`, so open
the app through the dev server rather than double-clicking `index.html`:

```bash
mise run dev     # serves on http://localhost:5173
mise run open    # same, and opens it in your default browser
```

Set `PORT` to use a different port, e.g. `PORT=8080 mise run dev`.

The first start downloads the pose model (about 9 MB) and the libraries from jsDelivr,
so it needs an internet connection; after that the browser caches them.

## Using it

1. Pick an exercise from the bar at the top. The panel on the right shows where to put
   the camera for it.
2. Click **Start camera** and allow access when the browser asks.
3. Step back until your whole body is in the camera preview, usually 2–3 m away.
4. Train. The big number is your count of good reps.

### Reading the screen

- **3D view.** Drag to orbit, scroll to zoom, right-drag to pan. It's mirrored, like a
  mirror, when you use the webcam.
- **Joint colours.** Green joints are the ones the current exercise is judged on. A
  joint (and the bones attached to it) turns red while it has a form problem.
- **Message bar.** Shows the result of each rep for a moment, then any current form
  problem.
- **Angle gauge.** The live angle the exercise is measured by, with the two thresholds
  marked: the bottom of the rep and the top.
- **Rep log.** Every rep, counted or not, with the reason and the time into the session.

### Voice cues

With **Voice cues** on, it calls out each rep count, the reason for a rep that isn't
counted, and form corrections (each correction at most once every 5 seconds, so it
doesn't nag). It uses the browser's built-in speech, so the voice depends on your OS.

### Recording a session

Click **Record session** after the camera starts, and **Stop recording** when you're
done. The video downloads automatically (the desktop apps ask where to save it; the
Android app can't record): the 3D view at 1280×720, with your camera
feed and 2D skeleton in the corner, the rep count, the current angle and messages
burned in. It's WebM in Chrome, Edge and Firefox, and MP4 in Safari.

### Analysing a recorded video

**Use video file** runs the same tracking and coaching on a clip from your phone or
camera instead of the live webcam. It loops, and isn't mirrored.

## How it works

Every camera frame goes through the same pipeline:

1. **Detect.** MediaPipe's `PoseLandmarker` (the "full" model, on the GPU, falling back
   to the CPU) returns two sets of the same 33 landmarks: positions in the image, used
   for the 2D overlay on the camera preview, and *world* landmarks in metres, centred on
   the hips, used for everything else.
2. **Smooth.** Raw landmarks jitter from frame to frame, so each one is passed through an
   exponential moving average (`ALPHA = 0.5`) before any angle is measured.
3. **Measure.** Joint angles are computed in 3D from three landmarks, e.g. hip, knee and
   ankle for the knee. Measuring in 3D rather than on the image keeps the angle honest
   when you aren't perfectly side-on to the camera. Torso lean and upper-arm drift are
   measured against vertical.
4. **Count.** Each exercise is a small state machine. A squat, for example, goes `up` →
   `down` when the knee bends past 140°, tracks the deepest angle reached, and on the
   way back up past 165° counts the rep if that depth was below 100°, or logs it as not
   counted if it wasn't. Curls keep a separate state machine per arm. Reps only count
   while your whole body is in frame: your nose, shoulders, elbows, wrists, hips, knees
   and ankles must all be inside the image, and the detector must clearly see your nose
   and at least one of each left/right pair (side-on, your far side is hidden). If you leave the frame for more than 300 ms, the
   rep in progress is dropped, and counting starts again once you're back at the start
   position.
5. **Check form.** Rules that only apply in the relevant part of the movement (no point
   flagging lean while you're standing up straight) produce faults, each naming the
   joints to colour red.
6. **Render.** The world landmarks are converted to Three.js coordinates (flipping y and
   z, and x when mirrored), dropped so the lowest point of the body rests on the floor
   grid, and used to place a sphere per joint and a cylinder per bone.

### Project layout

```
index.html            the whole app: layout, styles, 3D scene, pose pipeline, coaching
scripts/serve.mjs     a dependency-free static server for localhost
scripts/build.mjs     copies the app into dist/ (or another folder) for the apps to wrap
scripts/release/      the Android version code for a release tag
android/              the Android app: Capacitor's project around dist/
desktop/              the Windows, macOS and Linux app (Wails, in Go) and its packaging
assets/               the app icon, as SVG, and the PNGs rendered from it
.github/workflows/    the nightly release and each platform's build
mise.toml, mise.lock  the pinned tools, and their checked downloads
```

Three.js (0.160.0) and MediaPipe Tasks Vision (0.10.14) are loaded as ES modules from
jsDelivr at pinned versions, so the page itself has nothing to build. `node_modules`
only holds Capacitor, for the Android app.

## Tuning and adding exercises

Everything exercise-specific lives in the `EX` object in `index.html`. Each entry has:

| Field | Purpose |
| --- | --- |
| `name` | Label for the exercise button and HUD |
| `label`, `lo`, `hi`, `marks` | Gauge title, its range in degrees, and the two threshold markers |
| `key` | Landmark indices to highlight green |
| `hint`, `tip` | Short gauge hint and camera-placement tip |
| `run(w, v)` | Called every frame with smoothed world landmarks `w` and visibility `v` |

`run` returns `{ a, f }`: the angle to show on the gauge, and a list of faults, each
`{ msg, j }` with a message and the landmark indices to colour red. When a rep finishes
it calls `rep(true, message)` or `rep(false, reason)`. State that persists between
frames lives on `st` (`st.phase`, `st.ext` for the extreme angle reached); add the
starting phase for a new exercise to `INIT`.

Helpers available inside `run`: `ang(a, b, c)` is the angle at `b` in degrees;
`fromUp(v)` and `fromDown(v)` are a vector's angle from vertical; `sub` and `mid` do
vector subtraction and midpoints.

Two optional fields: `group: 'cardio'` puts the exercise in the Cardio group and shows
pace on the HUD, and `sides: true` shows left and right counts (track each side's state
on `st.L` and `st.R`, and pass `'L'` or `'R'` as the third argument to `rep`).

Every state machine also needs a `reset` phase: when your body leaves the frame the
rep in progress is dropped and the phase set to `'reset'`, and `run` should only move
on from it once you're back at the start position.

For example, the built-in lunge, counted on the front knee:

```js
lunge: { name: 'Lunge', label: 'Front knee angle', lo: 60, hi: 180, marks: [100, 160], key: [23, 24, 25, 26, 27, 28],
  hint: 'Below 100° counts', tip: 'Stand side-on to the camera with your whole body in frame, room to step forward.',
  run(w) {
    const a = Math.min(ang(w[23], w[25], w[27]), ang(w[24], w[26], w[28])), f = [];
    if (a < 130 && fromUp(sub(mid(w[11], w[12]), mid(w[23], w[24]))) > 25) f.push({ msg: 'Keep your torso upright', j: [11, 12, 23, 24] });
    if (st.phase === 'reset') { if (a > 160) st.phase = 'up'; }
    else if (st.phase === 'up' && a < 140) { st.phase = 'down'; st.ext = a; }
    else if (st.phase === 'down') { st.ext = Math.min(st.ext, a);
      if (a > 160) { st.phase = 'up'; st.ext <= 100 ? rep(true, `Good lunge, ${Math.round(st.ext)}°`) : rep(false, 'Drop lower, not counted'); } }
    return { a, f };
  } },
```

…plus `lunge: 'up'` in `INIT`. `hdist(a, b)` gives the distance between two landmarks
across the floor, ignoring height. The landmark indices are listed in
[MediaPipe's pose landmark model](https://ai.google.dev/edge/mediapipe/solutions/vision/pose_landmarker#pose_landmarker_model):
11/12 shoulders, 13/14 elbows, 15/16 wrists, 23/24 hips, 25/26 knees, 27/28 ankles (odd
numbers are your left side).

## Releases

Releases are named after their date, `YYYY.MM.DD`, or `YYYY.MM.DD.N` for the Nth that
day, and each is a GitHub release with every platform's build attached.

- **Nightly.** At 11:30 PM IST, `nightly-tag.yml` tags `main` with the date if anything
  that goes into the app has changed since the last release (changes only to the README,
  the workflows or the dev server don't count), then runs the three builds for that tag.
  Run it by hand from the Actions tab to release now.
- **By tag.** Pushing a date tag yourself builds and releases it too.
- **Each build** (`android.yml`, `desktop.yml`, `web.yml`) attaches its files to the tag's
  release, making the release if it's first. Run `android.yml` or `desktop.yml` by hand
  without a tag to build the branch as `dev` and download the result from the run,
  without releasing it. Pull requests that change the Android or desktop apps build them
  the same way.

The Android version code is the days since 1 January 2026 times 100 plus the release's
number that day (`scripts/release/version.sh`), so every release installs over the last.
The APK is signed with a debug key, which is fine for installing from the file, but not
for a store.

**Signing the macOS app.** Without secrets it's signed ad hoc. To sign it with a
Developer ID and notarize it, set these repository secrets: `APPLE_CERTIFICATE` (the
`.p12`, as base64) and `APPLE_CERTIFICATE_PASSWORD`, `APPLE_SIGNING_IDENTITY`, and for
notarizing `APPLE_ID`, `APPLE_TEAM_ID` and `APPLE_APP_PASSWORD` (an app-specific
password).

### Building the apps locally

```bash
npm ci
npm run android:build                    # needs the Android SDK; APK in android/app/build/outputs/apk/debug/
desktop/package.sh macos                 # on a Mac; also linux (needs libgtk-3-dev and
                                         # libwebkit2gtk-4.1-dev) or windows (needs NSIS)
RELEASE_TAG=2026.12.08 desktop/package.sh macos   # versioned as a release
mise run generate:icons                  # after changing assets/*.svg
```

### Camera access in the apps

Each platform's web view gives the page the camera in its own way. On Android,
Capacitor asks for the `CAMERA` permission in `AndroidManifest.xml` when the page first
asks. On Windows, Wails allows WebView2 every permission. On macOS, WebKit asks you,
giving the reason in `desktop/build/darwin/Info.plist` (without it macOS would close the
app), and the signed app's hardened runtime is allowed the camera by
`desktop/build/darwin/entitlements.plist`. On Linux, WebKitGTK keeps the camera off and
refuses it unless the app allows it, so `desktop/camera_linux.go` turns it on and allows
it once the page loads.

## Troubleshooting

**"Couldn't start: Permission denied" or similar.** The page isn't on `localhost` or
`https`, or camera access was blocked. Use `mise run dev`, then allow the camera from
the icon in the address bar. On macOS, also check System Settings → Privacy & Security →
Camera for your browser.

**The model never finishes loading.** It downloads from `storage.googleapis.com` and
jsDelivr; a firewall, VPN or content blocker may be stopping it. The browser console
names the request that failed.

**"Step into frame" even though I'm visible.** The detector needs most of your body.
Step back, improve the lighting, and avoid a busy or backlit background.

**"Get your whole body in frame, reps paused".** Some part of you, often your feet or
a raised hand, is outside the image or too hidden for the detector to be sure of. Step
back or move the camera until the whole skeleton shows in the preview, then return to
the start position: the rep you were in the middle of isn't counted.

**Reps aren't counting.** Watch the angle gauge while you move: if it doesn't cross both
markers, either your range is short (which is the point) or the camera angle is
hiding the joint. Move the camera to the placement in the tip, or loosen the thresholds
in `EX`.

**The skeleton is jittery.** Better light helps most. Lowering `ALPHA` smooths more, at
the cost of a little lag.

**It's slow.** Check the console for a GPU delegate failure (it falls back to the
slower CPU). Swapping `pose_landmarker_full` for `pose_landmarker_lite` in
`ensureModel()` trades some accuracy for speed.

## Limitations

- **One camera, one person.** It tracks a single person, and depth comes from a model's
  estimate rather than a second camera, so movements straight towards or away from the
  camera are tracked less precisely than side-to-side ones.
- **Floor work is harder.** In push-ups and anything else on the ground, limbs hide each
  other more often. Side-on placement at floor height helps.
- **Form checks are heuristics,** not a physiotherapist. They catch common faults with
  fixed thresholds that suit most people, not everyone. Tune them to your body and
  your coach's advice.
