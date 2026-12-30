import { describe, expect, it, vi } from 'vitest';
import { SupportedLanguages, type ParsedFile } from 'gitnexus-shared';
import { collectJsFamilyScopeContextPaths } from '../../src/core/ingestion/languages/js-family-scope-context.js';
import {
  javascriptProvider,
  typescriptProvider,
} from '../../src/core/ingestion/languages/typescript.js';
import { vueScopeResolver } from '../../src/core/ingestion/languages/vue/scope-resolver.js';

function parsedFile(filePath: string, ...targets: string[]): ParsedFile {
  return {
    filePath,
    moduleScope: filePath,
    scopes: [],
    localDefs: [],
    referenceSites: [],
    parsedImports: targets.map((targetRaw) => ({
      kind: 'named',
      importedName: 'value',
      localName: 'value',
      targetRaw,
    })),
  };
}

const tsPass = {
  provider: typescriptProvider,
  siblingProvider: javascriptProvider,
  siblingLanguage: SupportedLanguages.JavaScript,
  resolutionConfig: undefined,
  entryFileContents: new Map<string, string>(),
} as const;

describe('JS-family scope context', () => {
  it('expands each scanned sibling once across duplicate imports and cycles', () => {
    const root = parsedFile('app.ts', 'barrels', ' ');
    const first = parsedFile('first.jsx', 'second.js');
    const second = parsedFile('second.js', 'first.jsx', 'app.ts');
    const parsed = [root, first, second];
    const resolveImportTarget = vi.fn((target: string) =>
      target === 'barrels' ? ['first.jsx', 'first.jsx', 'missing.js', 'foreign.py'] : target,
    );
    const paths = collectJsFamilyScopeContextPaths({
      ...tsPass,
      primaryFilePaths: [root.filePath],
      preExtractedByPath: new Map(parsed.map((file) => [file.filePath, file])),
      allScannedPaths: new Set([...parsed.map((file) => file.filePath), 'foreign.py']),
      resolveImportTarget,
    });

    expect(paths).toEqual(new Set(['app.ts', 'first.jsx', 'second.js']));
    expect(resolveImportTarget.mock.calls.map(([target]) => target)).toEqual([
      'barrels',
      'second.js',
      'first.jsx',
      'app.ts',
    ]);
  });

  it('returns a discovered file even when its parse record and source are unavailable', () => {
    const root = parsedFile('app.ts', 'facade.js');
    const paths = collectJsFamilyScopeContextPaths({
      ...tsPass,
      primaryFilePaths: [root.filePath],
      preExtractedByPath: new Map([[root.filePath, root]]),
      allScannedPaths: new Set(['app.ts', 'facade.js', 'unrelated.js']),
      resolveImportTarget: (target) => target,
    });

    expect(paths).toEqual(new Set(['app.ts', 'facade.js']));
  });

  // What a file holds while somebody types an import.
  it.each([
    ['a dynamic import without an argument', 'export const lazy = () => import();'],
    ['a bare import keyword', 'import \nexport function page() {}'],
  ])('skips %s', (_name, halfTyped) => {
    const source = `import { value } from "./facade.js";\n${halfTyped}\n`;
    const collect = {
      primaryFilePaths: ['app.ts'],
      preExtractedByPath: new Map<string, ParsedFile>(),
      entryFileContents: new Map([['app.ts', source]]),
      allScannedPaths: new Set(['app.ts', 'facade.js']),
    };
    const paths = collectJsFamilyScopeContextPaths({
      ...tsPass,
      ...collect,
      resolveImportTarget: () => 'facade.js',
    });
    expect(paths).toEqual(new Set(['app.ts', 'facade.js']));

    const vuePaths = vueScopeResolver.collectScopeContextPaths?.({
      primaryFilePaths: ['App.vue'],
      preExtractedByPath: new Map(),
      entryFileContents: new Map([['App.vue', `<script lang="ts">\n${source}</script>\n`]]),
      allScannedPaths: new Set(['App.vue', 'facade.js']),
      resolutionConfig: undefined,
    });
    expect(vuePaths).toEqual(new Set(['App.vue', 'facade.js']));
  });
});
