#!/usr/bin/env node

// Usage: scripts/dev export:solution_help
// Or: MINT_GRAPHQL_AUTH='Bearer ...' scripts/dev export:solution_help \
//   https://mint.example/graphql > solution-help.csv
// MINT_GRAPHQL_AUTH is optional and may also contain a Local authorization header.
// JSON cells preserve the English translation structure and markup. References to
// window.location.origin remain literal.

const fs = require('node:fs');
const path = require('node:path');
const ts = require('typescript');

const root = path.resolve(__dirname, '..');
const mapPath = 'src/features/HelpAndKnowledge/SolutionsHelp/solutionsMap.tsx';
const translationsPath = 'src/i18n/en-US/helpAndKnowledge/helpAndKnowledge.ts';
const query = `query ExportSolutionHelp {
  mtoCommonSolutions { key name type subjects filterView }
}`;

function sourceFile(relativePath) {
  const filename = path.join(root, relativePath);
  const source = ts.createSourceFile(
    filename,
    fs.readFileSync(filename, 'utf8'),
    ts.ScriptTarget.Latest,
    true,
    filename.endsWith('.tsx') ? ts.ScriptKind.TSX : ts.ScriptKind.TS
  );
  if (source.parseDiagnostics.length) {
    throw new Error(
      `Could not parse ${relativePath}: ${source.parseDiagnostics[0].messageText}`
    );
  }
  return source;
}

function findVariable(source, name) {
  for (const statement of source.statements) {
    if (ts.isVariableStatement(statement)) {
      const declaration = statement.declarationList.declarations.find(
        item => ts.isIdentifier(item.name) && item.name.text === name
      );
      if (declaration && declaration.initializer)
        return declaration.initializer;
    }
  }
  throw new Error(`Variable ${name} not found in ${source.fileName}`);
}

function readEnums(relativePath, names) {
  const source = sourceFile(relativePath);
  const enums = {};
  for (const statement of source.statements) {
    if (
      !ts.isEnumDeclaration(statement) ||
      !names.includes(statement.name.text)
    )
      continue;
    enums[statement.name.text] = Object.fromEntries(
      statement.members.map(member => {
        if (!member.initializer || !ts.isStringLiteral(member.initializer)) {
          throw new Error(
            `Expected string enum member in ${statement.name.text}`
          );
        }
        return [
          member.name.getText(source).replace(/^['"]|['"]$/g, ''),
          member.initializer.text
        ];
      })
    );
  }
  for (const name of names) {
    if (!enums[name])
      throw new Error(`Enum ${name} not found in ${relativePath}`);
  }
  return enums;
}

function evaluate(node, enums, source) {
  if (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node))
    return node.text;
  if (ts.isNumericLiteral(node)) return Number(node.text);
  if (node.kind === ts.SyntaxKind.TrueKeyword) return true;
  if (node.kind === ts.SyntaxKind.FalseKeyword) return false;
  if (node.kind === ts.SyntaxKind.NullKeyword) return null;
  if (ts.isIdentifier(node) && node.text === 'undefined') return null;
  if (ts.isParenthesizedExpression(node) || ts.isAsExpression(node)) {
    return evaluate(node.expression, enums, source);
  }
  if (ts.isPropertyAccessExpression(node) && ts.isIdentifier(node.expression)) {
    const values = enums[node.expression.text];
    if (values && Object.hasOwn(values, node.name.text))
      return values[node.name.text];
  }
  if (ts.isTemplateExpression(node)) {
    return (
      node.head.text +
      node.templateSpans
        .map(span => {
          if (span.expression.getText(source) !== 'window.location.origin') {
            throw new Error(
              `Unsupported template expression: ${span.expression.getText(source)}`
            );
          }
          return `\${window.location.origin}${span.literal.text}`;
        })
        .join('')
    );
  }
  if (ts.isArrayLiteralExpression(node)) {
    return node.elements.map(element => evaluate(element, enums, source));
  }
  if (ts.isObjectLiteralExpression(node)) {
    return Object.fromEntries(
      node.properties.map(property => {
        if (!ts.isPropertyAssignment(property)) {
          throw new Error(
            `Unsupported object property: ${property.getText(source)}`
          );
        }
        const name = ts.isComputedPropertyName(property.name)
          ? evaluate(property.name.expression, enums, source)
          : property.name.text;
        if (name === undefined)
          throw new Error(
            `Unsupported property name: ${property.name.getText(source)}`
          );
        return [name, evaluate(property.initializer, enums, source)];
      })
    );
  }
  if (ts.isArrowFunction(node)) {
    let translationKey;
    function visit(child) {
      if (ts.isJsxAttribute(child) && child.name.text === 'solution') {
        if (
          !child.initializer ||
          !ts.isJsxExpression(child.initializer) ||
          !child.initializer.expression ||
          translationKey
        ) {
          throw new Error(
            `Unsupported solution prop: ${child.getText(source)}`
          );
        }
        const solution = evaluate(child.initializer.expression, enums, source);
        if (!solution || typeof solution.key !== 'string') {
          throw new Error(
            `Unsupported solution prop: ${child.getText(source)}`
          );
        }
        translationKey = solution.key;
      }
      ts.forEachChild(child, visit);
    }
    visit(node);
    return { translationKey };
  }
  const position = source.getLineAndCharacterOfPosition(node.getStart(source));
  throw new Error(
    `Unsupported expression at ${source.fileName}:${position.line + 1}: ${node.getText(source)}`
  );
}

function readFrontend() {
  const enums = {
    ...readEnums('src/gql/generated/graphql.ts', [
      'MtoCommonSolutionKey',
      'MtoCommonSolutionSubject',
      'MtoSolutionType'
    ]),
    ...readEnums('src/types/operationalSolutionCategories.ts', [
      'OperationalSolutionSubCategories'
    ])
  };
  const mapSource = sourceFile(mapPath);
  const translationsSource = sourceFile(translationsPath);
  const catalog = evaluate(
    findVariable(mapSource, 'helpSolutions'),
    enums,
    mapSource
  );
  const translations = evaluate(
    findVariable(translationsSource, 'solutions'),
    enums,
    translationsSource
  );
  for (const [key, solution] of Object.entries(catalog)) {
    for (const [section, component] of Object.entries(solution.components)) {
      if (!component.translationKey) continue;
      const content = translations[component.translationKey]?.[section];
      if (content === undefined) {
        throw new Error(
          `Missing ${section} content for ${key}: ${component.translationKey}`
        );
      }
      translations[key] = { ...translations[key], [section]: content };
    }
  }
  return { catalog, translations };
}

async function fetchSolutions(url, authorization, fetchImpl = fetch) {
  const endpoint = new URL(url);
  if (
    endpoint.protocol !== 'https:' &&
    !(
      endpoint.protocol === 'http:' &&
      ['localhost', '127.0.0.1', '[::1]'].includes(endpoint.hostname)
    )
  ) {
    throw new Error('GraphQL URL must use HTTPS, except for localhost');
  }
  const response = await fetchImpl(endpoint, {
    method: 'POST',
    redirect: 'error',
    headers: {
      'content-type': 'application/json',
      ...(authorization ? { authorization } : {})
    },
    body: JSON.stringify({ query })
  });
  if (!response.ok) {
    const body = await response.text();
    let messages = [];
    try {
      const result = JSON.parse(body);
      if (Array.isArray(result?.errors)) {
        messages = result.errors
          .map(error => error?.message)
          .filter(message => typeof message === 'string');
      }
    } catch (error) {
      if (!(error instanceof SyntaxError)) throw error;
    }
    const detail = messages.length ? `: ${messages.join('; ')}` : '';
    throw new Error(
      `GraphQL request failed with HTTP ${response.status}${detail}`
    );
  }
  const result = await response.json();
  if (result.errors?.length) {
    throw new Error(
      `GraphQL errors: ${result.errors.map(error => error.message).join('; ')}`
    );
  }
  if (!Array.isArray(result.data?.mtoCommonSolutions)) {
    throw new Error('GraphQL response is missing data.mtoCommonSolutions');
  }
  return result.data.mtoCommonSolutions;
}

function makeRows(backend, frontend) {
  const byKey = new Map();
  for (const solution of backend) {
    if (
      !solution ||
      typeof solution.key !== 'string' ||
      byKey.has(solution.key)
    ) {
      throw new Error(
        `Invalid or duplicate GraphQL solution key: ${solution?.key}`
      );
    }
    byKey.set(solution.key, solution);
  }
  const keys = [
    ...new Set([
      ...byKey.keys(),
      ...Object.keys(frontend.catalog),
      ...Object.keys(frontend.translations)
    ])
  ].sort();
  return keys.map(key => {
    const db = byKey.get(key);
    const catalog = frontend.catalog[key];
    const { about, timeline, ...other } = frontend.translations[key] ?? {};
    let description;
    let capabilities;
    let aboutSections;
    let timelineDescription;
    let timelineSteps;

    if (about && typeof about === 'object' && !Array.isArray(about)) {
      const { description: text, components, ...rest } = about;
      description = text;
      if (Array.isArray(components)) {
        const isCapability = section =>
          typeof section?.header === 'string' &&
          /\bcapabilit(?:y|ies)\b/i.test(section.header);
        const matching = components.filter(isCapability);
        const remaining = components.filter(section => !isCapability(section));
        if (matching.length) capabilities = matching;
        if (remaining.length || !components.length) aboutSections = remaining;
      } else if (components !== undefined) {
        rest.components = components;
      }
      if (Object.keys(rest).length || !Object.keys(about).length) {
        other.about = rest;
      }
    } else if (about !== undefined) {
      other.about = about;
    }

    if (timeline && typeof timeline === 'object' && !Array.isArray(timeline)) {
      const { description: text, items, ...rest } = timeline;
      timelineDescription = text;
      timelineSteps = items;
      if (Object.keys(rest).length || !Object.keys(timeline).length) {
        other.timeline = rest;
      }
    } else if (timeline !== undefined) {
      other.timeline = timeline;
    }

    return {
      key,
      name: db?.name ?? catalog?.name,
      acronym: catalog?.acronym,
      type: db?.type,
      subjects: db?.subjects,
      filter_view: db?.filterView,
      help_description: description,
      help_capabilities: capabilities,
      help_about_sections: aboutSections,
      help_timeline_description: timelineDescription,
      help_timeline_steps: timelineSteps,
      help_other: Object.keys(other).length ? other : undefined
    };
  });
}

function toCsv(rows) {
  const columns = [
    'key',
    'name',
    'acronym',
    'type',
    'subjects',
    'filter_view',
    'help_description',
    'help_capabilities',
    'help_about_sections',
    'help_timeline_description',
    'help_timeline_steps',
    'help_other'
  ];
  const cell = value => {
    if (value === undefined || value === null) return '';
    const text =
      typeof value === 'object' ? JSON.stringify(value) : String(value);
    return `"${text.replace(/"/g, '""')}"`;
  };
  return `\uFEFF${[
    columns.join(','),
    ...rows.map(row => columns.map(column => cell(row[column])).join(','))
  ].join('\r\n')}\r\n`;
}

async function main() {
  const [url, output] = process.argv.slice(2);
  if (!url || url === '--help' || process.argv.length > 4) {
    console.error(
      'Usage: scripts/dev export:solution_help [<graphql-url> [<output-file>]]'
    );
    console.error(
      'With a URL and no output file, CSV is written to stdout. Use MINT_GRAPHQL_AUTH for authorization.'
    );
    process.exitCode = url === '--help' && process.argv.length === 3 ? 0 : 1;
    return;
  }
  const frontend = readFrontend();
  const backend = await fetchSolutions(url, process.env.MINT_GRAPHQL_AUTH);
  const csv = toCsv(makeRows(backend, frontend));
  if (output) {
    fs.writeFileSync(output, csv);
  } else {
    process.stdout.write(csv);
  }
}

if (require.main === module) {
  main().catch(error => {
    console.error(`Export failed: ${error.message}`);
    process.exitCode = 1;
  });
}

module.exports = { fetchSolutions, makeRows, readFrontend, toCsv };
