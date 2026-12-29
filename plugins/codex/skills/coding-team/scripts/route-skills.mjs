// Resolve a project's explicit preferences against the client's eligible names.
// Native description matching and permission checks stay with the coordinator.
import { spawnSync } from 'node:child_process';
import { lstatSync, readdirSync, readFileSync, realpathSync } from 'node:fs';
import { isAbsolute, join } from 'node:path';

const stages = new Set([
  'intake', 'discover', 'plan', 'design', 'reproduce', 'implement', 'verify', 'debug', 'integrate',
  'review', 'risk-review', 'document', 'diagram', 'audit', 'report', 'deliver',
]);
const bundledNames = ['coding-team', 'coding-teams', 'team-audit', 'archify', 'clarify', 'test-first'];
const bundled = new Set(bundledNames.flatMap(name => [name, `agent-crew:${name}`]));
const routeFile = '.agents/skill-routes.json';
const validName = name => typeof name === 'string' && /^[a-zA-Z0-9][a-zA-Z0-9_.:-]*$/.test(name);
const validPath = path => typeof path === 'string' && (path === '.' ||
  (!/[\\\x00-\x1f\x7f:*?\[\]]/.test(path) && path.split('/').every(part => part && part !== '.' && part !== '..')));

function git(...args) {
  return spawnSync('git', ['-c', 'core.fsmonitor=false', '-c', 'advice.sparseIndexExpanded=false', ...args], {
    env: {...process.env, GIT_NO_LAZY_FETCH: '1', GIT_OPTIONAL_LOCKS: '0'},
    stdio: ['ignore', 'pipe', 'pipe'],
  });
}

function atWorktreeRoot() {
  if (['GIT_DIR', 'GIT_COMMON_DIR', 'GIT_WORK_TREE', 'GIT_INDEX_FILE'].some(key => process.env[key])) {
    return false;
  }
  const result = git('rev-parse', '--show-toplevel');
  if (result.error || result.status !== 0 || result.stderr.length) return false;
  try {
    const root = new TextDecoder('utf-8', { fatal: true }).decode(result.stdout).replace(/\n$/, '');
    return isAbsolute(root) && realpathSync.native(root) === realpathSync.native('.');
  } catch {
    return false;
  }
}

function gitPaths(...args) {
  const result = git(...args);
  if (result.error || result.status !== 0 || result.stderr.length) {
    throw Error('Cannot confirm whether Git tracks ' + routeFile);
  }
  return result.stdout.toString('utf8').split('\0').filter(Boolean);
}

function rootFoldsCase() {
  // Probe an existing checkout entry. Git's core.ignoreCase can be stale or overridden.
  const actual = lstatSync('.git', { bigint: true });
  const variant = lstatSync('.Git', { bigint: true, throwIfNoEntry: false });
  return variant?.dev === actual.dev && variant.ino === actual.ino;
}

function headTracksRoute(head, foldCase) {
  if (!foldCase) return gitPaths('ls-tree', '-z', head, '--', routeFile).length > 0;
  // ls-tree's pathspec does not support case-insensitive matching.
  const directories = gitPaths('ls-tree', '-d', '-z', head);
  return directories.some(entry => {
    const separator = entry.indexOf('\t');
    if (!/^\.agents$/iu.test(entry.slice(separator + 1))) return false;
    const [, , tree] = entry.slice(0, separator).split(' ');
    return gitPaths('ls-tree', '--name-only', '-z', tree).some(file => /^skill-routes\.json$/iu.test(file));
  });
}

function checkMissingRouteFile() {
  const foldCase = rootFoldsCase();
  const indexPath = foldCase ? ':(icase,glob).agent*/*' : routeFile;
  const trackedInIndex = gitPaths('ls-files', '--cached', '-z', '--', indexPath).some(
    path => foldCase ? /^\.agents\/skill-routes\.json$/iu.test(path) : path === routeFile,
  );
  if (trackedInIndex) throw Error('Missing ' + routeFile + ' from the worktree; Git tracks it in the index');

  // A quiet status 1 is expected for a repository with an unborn HEAD.
  const diagnostic = 'Cannot confirm whether Git tracks ' + routeFile;
  const head = git('rev-parse', '--verify', '--quiet', 'HEAD');
  if (head.error || head.stderr.length) throw Error(diagnostic);
  if (head.status === 1 && !head.stdout.length) return;
  if (head.status !== 0 || !head.stdout.length) throw Error(diagnostic);
  if (headTracksRoute(head.stdout.toString('ascii').trim(), foldCase)) {
    throw Error('Missing ' + routeFile + ' from the worktree; Git tracks it in HEAD');
  }
}

function readRoutes() {
  // A missing file means no rules only after confirming the worktree root.
  if (!atWorktreeRoot()) {
    throw Error('Run the installed resolver from the Git root of this worktree with no Git path overrides.');
  }
  const parent = lstatSync('.agents', { throwIfNoEntry: false });
  if (parent && !parent.isDirectory()) throw Error('Expected a local .agents directory');
  const stat = parent && lstatSync(routeFile, { throwIfNoEntry: false });
  if (!stat) {
    checkMissingRouteFile();
    return [];
  }
  if (!stat.isFile() || stat.size > 65536) throw Error('Expected a regular route file up to 64 KiB');
  let map, text;
  try {
    text = new TextDecoder('utf-8', { fatal: true }).decode(readFileSync(routeFile));
    map = JSON.parse(text);
  } catch {
    throw Error('Cannot read .agents/skill-routes.json as UTF-8 JSON');
  }
  if (map?.version !== 1 || !Array.isArray(map.rules) || Object.keys(map).length !== 2) {
    throw Error('Expected version 1 and a rules array');
  }
  for (const [index, rule] of map.rules.entries()) {
    if (!rule || !validPath(rule.scope) || !stages.has(rule.stage) ||
        !validName(rule.skill) || bundled.has(rule.skill) ||
        ('required' in rule && typeof rule.required !== 'boolean') ||
        Object.keys(rule).some(key => !['scope', 'stage', 'skill', 'required'].includes(key))) {
      throw Error('Invalid skill route at rule ' + (index + 1));
    }
  }
  // JSON.parse silently keeps the last occurrence of a field. In this flat
  // schema every colon outside a string must correspond to a surviving key.
  // Count after validation so quoted values and escaped keys work correctly.
  const fields = text.replace(/"(?:[^"\\]|\\.)*"/g, '').split(':').length - 1;
  const unique = map.rules.reduce((count, rule) => count + Object.keys(rule).length, 2);
  if (fields !== unique) throw Error('Duplicate field in .agents/skill-routes.json');
  return map.rules;
}

function canonicalDirectory(path, listings) {
  if (path === '.') return path;
  const parts = path.split('/');
  let parent = '.';
  for (const [index, part] of parts.entries()) {
    const stat = lstatSync(join(parent, part), { bigint: true, throwIfNoEntry: false });
    if (!stat) break; // Keep the spelling of planned components.
    if (stat.isSymbolicLink()) throw Error('Directory path contains a symlink: ' + path);
    if (!stat.isDirectory()) throw Error('Expected a directory path: ' + path);
    if (!listings.has(parent)) {
      const directories = readdirSync(parent, { withFileTypes: true }).filter(entry => entry.isDirectory());
      listings.set(parent, new Set(directories.map(entry => entry.name)));
    }
    const names = listings.get(parent);
    if (!names.has(part)) {
      // Ask the filesystem which actual directory the input names. Lowercasing
      // strings merges distinct case-sensitive siblings and misses Unicode aliases.
      const matches = [...names].filter(name => {
        const entry = lstatSync(join(parent, name), { bigint: true, throwIfNoEntry: false });
        return entry?.isDirectory() && entry.dev === stat.dev && entry.ino === stat.ino;
      });
      if (matches.length !== 1) throw Error('Cannot determine the spelling of directory path: ' + path);
      parts[index] = matches[0];
    }
    parent = join(parent, parts[index]);
  }
  return parts.join('/');
}

function resolve(module, eligible) {
  if (!validPath(module)) throw Error('Supply a checkout-relative module directory or .');
  if (!eligible.every(validName)) throw Error('Supply only eligible skill names after the module');
  const available = new Set(eligible);
  const routes = readRoutes();
  const listings = new Map();
  module = canonicalDirectory(module, listings);
  const rules = routes.map(rule => ({...rule, scope: canonicalDirectory(rule.scope, listings)}));
  const matches = rules.filter(({scope}) =>
    scope === '.' || module === scope || module.startsWith(scope + '/'));
  const depth = scope => scope === '.' ? 0 : scope.split('/').length;
  matches.sort((a, b) => depth(b.scope) - depth(a.scope));
  const byStage = {};
  for (const stage of stages) {
    const choices = new Map();
    for (const rule of matches) {
      if (rule.stage !== stage) continue;
      choices.set(rule.skill, Boolean(rule.required || choices.get(rule.skill)));
    }
    if (!choices.size) continue;
    const entry = {required: [], preferred: [], missing: [], blocked: []};
    for (const [skill, required] of choices) {
      const key = available.has(skill)
        ? (required ? 'required' : 'preferred')
        : (required ? 'blocked' : 'missing');
      entry[key].push(skill);
    }
    byStage[stage] = entry;
  }
  return {module, scopedNames: [...new Set(rules.map(rule => rule.skill))], stages: byStage};
}

try {
  console.log(JSON.stringify(resolve(process.argv[2], process.argv.slice(3)), null, 2));
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
}
