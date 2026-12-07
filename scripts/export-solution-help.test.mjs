import assert from 'node:assert/strict';
import fs from 'node:fs';
import http from 'node:http';
import os from 'node:os';
import { execFile, spawn, spawnSync } from 'node:child_process';
import { createRequire } from 'node:module';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { promisify } from 'node:util';
import { test } from 'vitest';

const require = createRequire(import.meta.url);
const {
  fetchSolutions,
  makeRows,
  readFrontend,
  toCsv
} = require('./export-solution-help.cjs');
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const execFileAsync = promisify(execFile);

function parseCsv(text) {
  if (text.startsWith('\uFEFF')) text = text.slice(1);
  const rows = [];
  let row = [];
  let cell = '';
  let quoted = false;
  for (let i = 0; i < text.length; i += 1) {
    const char = text[i];
    if (quoted && char === '"' && text[i + 1] === '"') {
      cell += '"';
      i += 1;
    } else if (char === '"') {
      quoted = !quoted;
    } else if (!quoted && (char === ',' || char === '\r')) {
      row.push(cell);
      cell = '';
      if (char === '\r') {
        assert.equal(text[++i], '\n');
        rows.push(row);
        row = [];
      }
    } else {
      cell += char;
    }
  }
  assert.equal(quoted, false);
  return rows;
}

test('extracts help and resolves reused timelines', () => {
  const { translations } = readFrontend();
  assert.ok(translations.INNOVATION.about.components[0].items.length > 1);
  assert.deepEqual(
    translations.ACO_OS.timeline,
    translations.INNOVATION.timeline
  );
  for (const key of ['CONNECT', 'LOI', 'POST_PORTAL', 'RFA']) {
    assert.deepEqual(translations[key].timeline, translations.ARS.timeline);
  }
  assert.match(
    JSON.stringify(translations.ARS),
    /\$\{window\.location\.origin\}/
  );
});

test('joins all keys and preserves requested fields and CSV content', () => {
  const frontend = {
    catalog: {
      A: { name: 'front', acronym: 'FA' },
      B: { name: 'only frontend' }
    },
    translations: {
      A: {
        about: { description: 'If you’re using "GovDelivery",\ncontact us.' }
      },
      C: { about: {} }
    }
  };
  const rows = makeRows(
    [
      {
        key: 'A',
        name: 'backend',
        type: 'OTHER',
        subjects: ['DATA'],
        filterView: 'CCW'
      },
      { key: 'D', name: 'only backend' }
    ],
    frontend
  );
  assert.deepEqual(
    rows.map(row => row.key),
    ['A', 'B', 'C', 'D']
  );
  const output = toCsv(rows);
  assert.equal(
    Buffer.from(output, 'utf8').subarray(0, 3).toString('hex'),
    'efbbbf'
  );
  const csv = parseCsv(output);
  assert.deepEqual(csv[0], [
    'key',
    'name',
    'acronym',
    'type',
    'subjects',
    'filter_view',
    'help'
  ]);
  const first = Object.fromEntries(csv[0].map((name, i) => [name, csv[1][i]]));
  assert.equal(first.name, 'backend');
  assert.equal(first.acronym, 'FA');
  assert.equal(first.type, 'OTHER');
  assert.deepEqual(JSON.parse(first.subjects), ['DATA']);
  assert.equal(first.filter_view, 'CCW');
  assert.equal(
    JSON.parse(first.help).about.description,
    'If you’re using "GovDelivery",\ncontact us.'
  );
  assert.equal(rows[1].name, 'only frontend');
  assert.throws(
    () => makeRows([{ key: 'A' }, { key: 'A' }], frontend),
    /duplicate/
  );
});

test('reports HTTP, GraphQL and response errors and rejects insecure remote URLs', async () => {
  await assert.rejects(
    fetchSolutions('http://localhost/query', '', async () => ({
      ok: false,
      status: 400,
      text: async () =>
        JSON.stringify({ errors: [{ message: 'Unauthorized' }] })
    })),
    /HTTP 400: Unauthorized/
  );
  await assert.rejects(
    fetchSolutions('http://localhost/query', '', async () => ({
      ok: false,
      status: 502,
      text: async () => 'Bad Gateway'
    })),
    /HTTP 502/
  );
  await assert.rejects(
    fetchSolutions('http://example.com/query', 'Bearer token'),
    /HTTPS/
  );
  await assert.rejects(
    fetchSolutions('https://example.com/query', '', async () => ({
      ok: true,
      json: async () => ({ errors: [{ message: 'Unauthorized' }] })
    })),
    /Unauthorized/
  );
  await assert.rejects(
    fetchSolutions('https://example.com/query', '', async () => ({
      ok: true,
      json: async () => ({})
    })),
    /missing data.mtoCommonSolutions/
  );
});

test('dev task keeps errors out of CSV output', () => {
  const result = spawnSync(
    'scripts/dev',
    ['export:solution_help', 'url', 'output', 'extra'],
    {
      cwd: root,
      encoding: 'utf8'
    }
  );
  assert.equal(result.status, 1);
  assert.equal(result.stdout, '');
  assert.match(result.stderr, /Usage:/);
});

test('dev task defaults endpoint, output and local auth without overriding auth', () => {
  const directory = fs.mkdtempSync(
    path.join(os.tmpdir(), 'solution-help-test-')
  );
  try {
    fs.writeFileSync(
      path.join(directory, 'node'),
      '#!/bin/sh\nprintf "%s\\n" "$MINT_GRAPHQL_AUTH" "$@"\n',
      { mode: 0o755 }
    );
    const env = {
      ...process.env,
      PATH: `${directory}${path.delimiter}${process.env.PATH}`
    };
    delete env.MINT_GRAPHQL_AUTH;
    const args = ['export:solution_help'];
    const defaults = spawnSync('scripts/dev', args, {
      cwd: root,
      env,
      encoding: 'utf8'
    });
    assert.equal(defaults.status, 0, defaults.stderr);
    assert.deepEqual(defaults.stdout.trimEnd().split('\n'), [
      'Local {"euaId":"ABCD","favorLocalAuth":true,"jobCodes":["MINT_USER_NONPROD"]}',
      'scripts/export-solution-help.cjs',
      'http://localhost:8085/api/graph/query',
      'solution-help.csv'
    ]);
    const override = spawnSync('scripts/dev', args, {
      cwd: root,
      env: { ...env, MINT_GRAPHQL_AUTH: 'Local custom' },
      encoding: 'utf8'
    });
    assert.equal(override.status, 0, override.stderr);
    assert.equal(override.stdout.split('\n')[0], 'Local custom');
  } finally {
    fs.rmSync(directory, { recursive: true, force: true });
  }
});

test('dev task queries GraphQL and emits content-focused CSV', async () => {
  let request;
  const server = http.createServer((req, res) => {
    let body = '';
    req.on('data', chunk => {
      body += chunk;
    });
    req.on('end', () => {
      request = {
        authorization: req.headers.authorization,
        body: JSON.parse(body)
      };
      res.setHeader('content-type', 'application/json');
      res.end(
        JSON.stringify({
          data: {
            mtoCommonSolutions: [
              {
                key: 'INNOVATION',
                name: 'DB innovation',
                type: 'IT_SYSTEM',
                subjects: ['DATA'],
                filterView: 'CCW'
              },
              {
                key: 'BACKEND_ONLY',
                name: 'DB only',
                type: 'OTHER',
                subjects: [],
                filterView: null
              }
            ]
          }
        })
      );
    });
  });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  try {
    const child = spawn(
      'scripts/dev',
      [
        'export:solution_help',
        `http://127.0.0.1:${server.address().port}/query`
      ],
      {
        cwd: root,
        env: { ...process.env, MINT_GRAPHQL_AUTH: 'Bearer test-token' }
      }
    );
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', chunk => {
      stdout += chunk;
    });
    child.stderr.on('data', chunk => {
      stderr += chunk;
    });
    const code = await new Promise((resolve, reject) => {
      child.on('error', reject);
      child.on('close', resolve);
    });
    assert.equal(code, 0, stderr);
    assert.equal(request.authorization, 'Bearer test-token');
    assert.match(request.body.query, /mtoCommonSolutions/);
    assert.doesNotMatch(request.body.query, /contact|contractor|systemOwner/i);
    const csv = parseCsv(stdout);
    const entries = csv
      .slice(1)
      .map(row => Object.fromEntries(csv[0].map((name, i) => [name, row[i]])));
    const innovation = entries.find(row => row.key === 'INNOVATION');
    assert.equal(innovation.name, 'DB innovation');
    assert.equal(innovation.type, 'IT_SYSTEM');
    assert.deepEqual(JSON.parse(innovation.subjects), ['DATA']);
    assert.equal(innovation.filter_view, 'CCW');
    assert.ok(JSON.parse(innovation.help).timeline.items.length > 1);
    assert.deepEqual(
      JSON.parse(entries.find(row => row.key === 'ACO_OS').help).timeline,
      JSON.parse(innovation.help).timeline
    );
    assert.equal(
      entries.find(row => row.key === 'BACKEND_ONLY').name,
      'DB only'
    );

    const directory = fs.mkdtempSync(
      path.join(os.tmpdir(), 'solution-help-test-')
    );
    try {
      const output = path.join(directory, 'solution-help.csv');
      const result = await execFileAsync(
        'scripts/dev',
        [
          'export:solution_help',
          `http://127.0.0.1:${server.address().port}/query`,
          output
        ],
        {
          cwd: root,
          env: { ...process.env, MINT_GRAPHQL_AUTH: 'Bearer test-token' }
        }
      );
      assert.equal(result.stdout, '');
      assert.equal(fs.readFileSync(output, 'utf8'), stdout);
      const failure = spawnSync(
        'scripts/dev',
        ['export:solution_help', 'http://example.com/query', output],
        {
          cwd: root,
          encoding: 'utf8'
        }
      );
      assert.equal(failure.status, 1);
      assert.equal(failure.stdout, '');
      assert.match(failure.stderr, /HTTPS/);
      assert.equal(fs.readFileSync(output, 'utf8'), stdout);
    } finally {
      fs.rmSync(directory, { recursive: true, force: true });
    }
  } finally {
    await new Promise((resolve, reject) =>
      server.close(error => (error ? reject(error) : resolve()))
    );
  }
});
