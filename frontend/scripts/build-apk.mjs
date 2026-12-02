import { spawnSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, resolve } from 'node:path'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const androidDir = resolve(root, 'android')
const isWindows = process.platform === 'win32'
const release = process.argv.includes('release')

function run(command, args, cwd = root) {
  console.log(`\n> ${command} ${args.join(' ')}`)
  const result = spawnSync(command, args, {
    cwd,
    stdio: 'inherit',
    shell: isWindows,
  })
  if (result.error) {
    console.error(result.error.message)
    process.exit(1)
  }
  if (result.status !== 0) {
    process.exit(result.status ?? 1)
  }
}

run('npm', ['run', 'build'])

if (!existsSync(androidDir)) {
  run('npx', ['cap', 'add', 'android'])
}

run('npx', ['cap', 'sync', 'android'])

const task = release ? 'assembleRelease' : 'assembleDebug'
run(isWindows ? 'gradlew.bat' : './gradlew', [task], androidDir)

const output = release ? 'release' : 'debug'
console.log(`\nAPK: android/app/build/outputs/apk/${output}/`)
