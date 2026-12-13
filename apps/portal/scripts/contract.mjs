import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import SwaggerParser from '@apidevtools/swagger-parser'

const spec = JSON.parse(await readFile(new URL('../../../contracts/openapi/sandbox-v1.json', import.meta.url), 'utf8'))
await SwaggerParser.validate(spec)
const paths = Object.keys(spec.paths).filter(path => path.startsWith('/api/v1/sandbox/'))
assert.equal(paths.length, 9)
for (const path of paths) {
  const operation = Object.values(spec.paths[path])[0]
  assert(operation.responses['429'] && operation.responses['503'], `Missing error contract for ${path}`)
  assert((operation.security ?? spec.security).length === (path.endsWith('/keys') ? 0 : 1))
}
const fixture = JSON.parse(await readFile(new URL('../app/lib/overview-example.json', import.meta.url), 'utf8'))
assert.equal(fixture.meta.environment, 'sandbox')
assert.equal(fixture.meta.synthetic, true)
assert.equal(fixture.meta.sample_size, fixture.data.valid)
assert.deepEqual(spec.paths['/api/v1/sandbox/market/overview'].get.responses['200'].content['application/json'].example.data, fixture.data)
console.log(`OpenAPI validated with ${paths.length} sandbox endpoints and a recorded fixture response.`)
