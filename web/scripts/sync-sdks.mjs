// Copies the SDKs of /sdks into public/sdks, where the docs page links to them.
// The web image is built from this folder alone, so the copies are committed.
//
//   node scripts/sync-sdks.mjs          copy the files
//   node scripts/sync-sdks.mjs --check  fail when a copy is not the same as its source

import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { dirname, relative } from 'node:path'
import { fileURLToPath } from 'node:url'

const web = fileURLToPath(new URL('..', import.meta.url))
const sdks = fileURLToPath(new URL('../../sdks/', import.meta.url))

const files = [
  ['node/sigmamsg.mjs', 'node/sigmamsg.mjs'],
  ['node/sigmamsg.d.mts', 'node/sigmamsg.d.mts'],
  ['python/sigmamsg.py', 'python/sigmamsg.py'],
  ['php/src/sigmamsg.php', 'php/sigmamsg.php'],
  [
    'java/src/main/java/com/cybersigmacs/sigmamsg/SigmaMsg.java',
    'java/SigmaMsg.java',
  ],
]

const check = process.argv.includes('--check')
const stale = []

for (const [source, target] of files) {
  const from = sdks + source
  const to = fileURLToPath(new URL(`../public/sdks/${target}`, import.meta.url))
  const content = await readFile(from)
  if (check) {
    const copy = await readFile(to).catch(() => null)
    if (!copy || !copy.equals(content)) stale.push(relative(web, to))
    continue
  }
  await mkdir(dirname(to), { recursive: true })
  await writeFile(to, content)
  console.log(`copied ${relative(web, to)}`)
}

if (stale.length > 0) {
  console.error(
    `These files are not the same as /sdks. Run node scripts/sync-sdks.mjs:\n  ${stale.join('\n  ')}`,
  )
  process.exit(1)
}
