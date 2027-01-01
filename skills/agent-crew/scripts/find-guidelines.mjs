// Inventory paths only. The coordinator checks relevance, scope and decision status.
import { spawnSync } from 'node:child_process';
import { lstatSync, realpathSync } from 'node:fs';
import { posix } from 'node:path';

// This command supplies its own glob and case rules, regardless of the caller's Git defaults.
const env = { ...process.env };
for (const mode of ['LITERAL', 'GLOB', 'NOGLOB', 'ICASE']) delete env[`GIT_${mode}_PATHSPECS`];

function git(...args) {
  const result = spawnSync('git', ['-c', 'core.fsmonitor=false', ...args], {
    env, stdio: ['ignore', 'pipe', 'pipe'], maxBuffer: 4 * 1024 * 1024,
  });
  // Git can exit successfully while warning that it skipped an unreadable directory.
  if (result.error || result.status !== 0 || result.stderr.length) throw Error('Incomplete search');
  return new TextDecoder('utf-8', { fatal: true }).decode(result.stdout);
}

// Check every directory component before inspecting a path from the index.
// A tracked directory may now be a symlink or absent in this worktree.
const directories = new Map([['.', true]]);
function localDirectory(path) {
  if (!directories.has(path)) {
    directories.set(path, localDirectory(posix.dirname(path)) &&
      Boolean(lstatSync(path, { throwIfNoEntry: false })?.isDirectory()));
  }
  return directories.get(path);
}

const trees = ['doc', 'docs', 'documentation', 'adr', 'adrs', 'decisions', 'architecture'];
function isGuide(path) {
  const head = path.indexOf('/');
  if (head === -1) return /^(README|CONTRIBUTING|ADR)([._ -]|$)/i.test(path);
  return trees.includes(path.slice(0, head).toLowerCase()) || /^\.github\/CONTRIBUTING([._ -]|$)/i.test(path);
}

function findGuidelines(module) {
  const root = realpathSync.native('.');
  if (['GIT_DIR', 'GIT_COMMON_DIR', 'GIT_WORK_TREE', 'GIT_INDEX_FILE'].some(key => env[key]) ||
      process.argv.length !== 3 || !module || /[\\\x00-\x1f\x7f:*?\[\]]/.test(module) ||
      (module !== '.' && module.split('/').some(part => !part || part === '.' || part === '..')) ||
      realpathSync.native(git('rev-parse', '--show-toplevel').replace(/\n$/, '')) !== root ||
      !localDirectory(module)) {
    throw Error('Expected a checkout-relative directory from the Git root');
  }

  // Use filesystem spelling on case-insensitive macOS checkouts.
  const canonical = posix.relative(root, realpathSync.native(module)) || '.';
  if (canonical === '..' || canonical.startsWith('../')) throw Error('Outside checkout');
  const scopes = [];
  for (let dir = canonical; dir !== '.'; dir = posix.dirname(dir)) {
    // A superproject's index cannot enumerate the contents of a nested checkout.
    if (lstatSync(dir + '/.git', { throwIfNoEntry: false })) throw Error('Nested checkout');
    scopes.push(dir + '/');
  }
  scopes.push('');
  const patterns = ['README*', 'CONTRIBUTING*', '.github/CONTRIBUTING*', 'ADR*',
    ...trees.map(name => name + '/**')];
  const specs = scopes.flatMap(prefix => patterns.map(pattern => ':(glob,icase)' + prefix + pattern));
  const files = git('ls-files', '-z', '--cached', '--others', '--exclude-standard', '--', ...specs);
  const candidates = new Set();
  for (const file of files.split('\0')) {
    if (!/\.(md|mdx|markdown|rst|adoc|asciidoc|txt|org)$|(?:^|\/)(README|CONTRIBUTING|ADR)$/i.test(file)) continue;
    // Match literal module prefixes, including when the task is inside a docs tree.
    if (!scopes.some(prefix => file.startsWith(prefix) && isGuide(file.slice(prefix.length)))) continue;
    if (localDirectory(posix.dirname(file)) && lstatSync(file, { throwIfNoEntry: false })?.isFile()) {
      candidates.add(file);
    }
  }
  return [...candidates].sort();
}

try {
  console.log(JSON.stringify(findGuidelines(process.argv[2])));
} catch {
  console.error('Guideline inventory unavailable. Check the checkout root and module, then use native search.');
  process.exitCode = 1;
}
