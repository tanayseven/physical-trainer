// Copies the app into a folder for the Android and desktop apps, and the web bundle,
// to wrap: node scripts/build.mjs <out-dir>. There's nothing to compile, as the app is
// one page that loads Three.js, MediaPipe and the pose model from the internet
import { cp, mkdir, rm } from 'node:fs/promises';
import { join, resolve } from 'node:path';

const root = resolve(import.meta.dirname, '..');
const out = resolve(root, process.argv[2] ?? 'dist');
const files = ['index.html'];

await rm(out, { recursive: true, force: true });
await mkdir(out, { recursive: true });
for (const f of files) await cp(join(root, f), join(out, f), { recursive: true });
console.log(`Built ${files.join(', ')} into ${out}`);
