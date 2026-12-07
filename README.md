# Form Coach 3D

Live workout coaching in the browser. Your webcam feeds
[MediaPipe Pose Landmarker](https://ai.google.dev/edge/mediapipe/solutions/vision/pose_landmarker),
which tracks 33 body landmarks in 3D; those drive a skeleton rendered with
[Three.js](https://threejs.org) that you can orbit and zoom while you train. Everything
runs on your device; no video leaves the browser.

## What it coaches

| Exercise | Counts a rep when | Form checks |
| --- | --- | --- |
| Squat | knee angle drops below 100° and you stand back up | forward lean, knees caving in |
| Push-up | elbow angle drops below 95° and you press back up | hips sagging or piking |
| Bicep curl | each arm curls below 50° and fully extends (left and right counted separately) | elbows drifting off your sides |
| Shoulder press | elbows lock out above 160° with wrists overhead | leaning back |

Joints that matter for the current exercise glow green on the 3D skeleton; joints with a
form problem turn red. Reps that miss the range are logged as "not counted" with the
reason, and optional voice cues call out the count and corrections.

**Record session** saves a video (WebM, or MP4 in Safari) of the 3D view with the camera
inset and rep counter. **Use video file** runs the same analysis on a recorded workout.

## Setup

Tooling is pinned with [mise](https://mise.jdx.dev). Node only runs the local dev
server; the app itself is a single `index.html` with no build step.

```bash
brew install mise
mise lock        # first time only: records URLs and checksums for the pinned Node
mise install
```

## Run

Browsers only give camera access to pages served from `localhost` or `https`, so open
the app through the dev server rather than the file directly:

```bash
mise run dev     # http://localhost:5173
mise run open    # same, and opens it in your browser
```

Set `PORT` to use another port. For best tracking, stand 2–3 m from the camera with
your whole body in frame; each exercise shows its own camera-placement tip.

## Tuning and adding exercises

All thresholds and form checks live in the `EX` object in `index.html`. Each exercise
has a `run(w, v)` function that receives the smoothed world landmarks (metres, hip-centred,
y pointing down) and their visibility, returns the angle to show on the gauge plus any
form faults, and calls `rep(ok, message)` when a rep finishes.
