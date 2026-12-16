import { describe, it } from 'node:test'
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const script = fileURLToPath(
  new URL('../../scripts/sync-sdks.mjs', import.meta.url),
)

describe('SDK downloads', () => {
  it('serves the same SDK files as /sdks', () => {
    const result = spawnSync(process.execPath, [script, '--check'], {
      encoding: 'utf8',
    })
    assert.equal(result.status, 0, result.stderr)
  })
})
