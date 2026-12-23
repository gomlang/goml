import * as assert from 'assert';
import * as fs from 'fs';
import * as path from 'path';
import * as vm from 'vm';
import type { ExtensionContext } from 'vscode';
import { DiagnosticsScheduler } from '../../diagnosticsScheduler';

interface Subscription {
  dispose(): void;
}

function activationHarness(initiallyEnabled?: boolean, failFirstStart = false) {
  const document = (scheme: string) => ({
    languageId: 'goml',
    uri: { scheme, toString: () => scheme + ':/example.goml' },
  });
  type Document = ReturnType<typeof document>;
  let onChange: ((event: { document: Document }) => void) | undefined;
  let onSave: ((document: Document) => void) | undefined;
  const notifications: string[] = [];
  let enabled = initiallyEnabled;
  let lookups = 0;
  let starts = 0;
  let stops = 0;
  let watchers = 0;
  let statusEnabled = true;
  let onConfiguration: ((event: { affectsConfiguration(name: string): boolean }) => void) | undefined;
  const errors: string[] = [];
  const disposable = (): Subscription => ({ dispose() {} });
  const extensionExports: {
    activate(context: ExtensionContext): Promise<void>;
    deactivate(): Promise<void>;
  } = {} as typeof extensionExports;
  const modules: Record<string, unknown> = {
    vscode: {
      commands: { registerCommand: disposable },
      languages: {
        match: (selector: { scheme: string; language: string }, doc: Document) =>
          selector.scheme === doc.uri.scheme && selector.language === doc.languageId ? 10 : 0,
      },
      workspace: {
        getConfiguration: () => ({
          get: (name: string, fallback: unknown) => name === 'lsp.enabled' ? enabled ?? fallback : fallback,
        }),
        onDidChangeConfiguration: (callback: typeof onConfiguration) => {
          onConfiguration = callback;
          return disposable();
        },
        createFileSystemWatcher: () => {
          watchers++;
          return { dispose() { watchers--; } };
        },
        onDidChangeTextDocument: (callback: typeof onChange) => {
          onChange = callback;
          return { dispose() { onChange = undefined; } };
        },
        onDidSaveTextDocument: (callback: typeof onSave) => {
          onSave = callback;
          return { dispose() { onSave = undefined; } };
        },
        onDidCloseTextDocument: disposable,
      },
      window: { showErrorMessage: (message: string) => errors.push(message) },
    },
    'vscode-languageclient/node': {
      LanguageClient: class {
        outputChannel = { error() {} };
        onDidChangeState = disposable;
        onNotification = disposable;
        state = 3;
        async start() {
          starts++;
          if (failFirstStart && starts === 1) {
            this.state = 4;
            throw new Error('invalid server executable');
          }
          this.state = 2;
        }
        async dispose() {
          stops++;
          if (this.state === 4) { throw new Error('client is not running'); }
          this.state = 3;
        }
        async sendNotification(_method: string, params: { textDocument: { uri: string } }) {
          notifications.push(params.textDocument.uri);
        }
      },
      NotificationType: class {},
      State: { Running: 2, Starting: 1, Stopped: 3, StartFailed: 4 },
      TransportKind: { stdio: 0 },
    },
    './status': {
      LanguageServerStatus: class {
        middleware = {};
        setEnabled(value: boolean) { statusEnabled = value; }
        setClientState() {}
        getOutputChannel() { return {}; }
        setUnavailable(message: string) { errors.push(message); }
        dispose() {}
      },
    },
    './diagnosticsScheduler': { DiagnosticsScheduler },
    './executables': {
      findExecutable: () => {
        lookups++;
        return '/fake/gomllsp';
      },
    },
    path,
  };
  const filename = path.resolve(__dirname, '../../extension.js');
  vm.runInNewContext(fs.readFileSync(filename, 'utf8'), {
    exports: extensionExports,
    require: (name: string) => {
      assert.ok(Object.prototype.hasOwnProperty.call(modules, name), `Unexpected module: ${name}`);
      return modules[name];
    },
    process,
  }, { filename });
  const subscriptions: Subscription[] = [];
  return {
    activate: () => extensionExports.activate({
      extensionPath: '/fake/extension',
      subscriptions,
    } as ExtensionContext),
    edit(scheme: string) { onChange?.({ document: document(scheme) }); },
    save(scheme: string) { onSave?.(document(scheme)); },
    notifications,
    async configure(value: boolean, setting = 'goml.lsp.enabled') {
      enabled = value;
      onConfiguration?.({ affectsConfiguration: name => name === setting });
      await new Promise<void>(resolve => setImmediate(resolve));
    },
    async dispose() {
      await extensionExports.deactivate();
      subscriptions.forEach(subscription => subscription.dispose());
    },
    snapshot: () => ({ lookups, starts, stops, watchers, statusEnabled, errors }),
  };
}

suite('GoML activation', () => {
  test('The language server is opt-in', async () => {
    const manifest = JSON.parse(
      fs.readFileSync(path.resolve(__dirname, '../../../package.json'), 'utf8')
    );
    assert.strictEqual(
      manifest.contributes.configuration.properties['goml.lsp.enabled'].default,
      false
    );
    const harness = activationHarness();
    try {
      await harness.activate();
      assert.strictEqual(harness.snapshot().starts, 0);
      assert.strictEqual(harness.snapshot().statusEnabled, false);
      await harness.configure(true);
      assert.strictEqual(harness.snapshot().starts, 1);
      assert.strictEqual(harness.snapshot().statusEnabled, true);
    } finally {
      await harness.dispose();
    }
  });

  test('Highlighting mode activates without resolving or starting a server', async () => {
    const harness = activationHarness(false);
    try {
      await harness.activate();
      assert.deepStrictEqual(harness.snapshot(), {
        lookups: 0, starts: 0, stops: 0, watchers: 0, statusEnabled: false, errors: [],
      });
    } finally {
      await harness.dispose();
    }
  });

  test('Configuration changes stop, dispose and restart server resources', async () => {
    const harness = activationHarness(true);
    try {
      await harness.activate();
      await harness.configure(false);
      assert.deepStrictEqual(harness.snapshot(), {
        lookups: 1, starts: 1, stops: 1, watchers: 0, statusEnabled: false, errors: [],
      });
      await harness.configure(true);
      assert.deepStrictEqual(harness.snapshot(), {
        lookups: 2, starts: 2, stops: 1, watchers: 1, statusEnabled: true, errors: [],
      });
    } finally {
      await harness.dispose();
    }
    assert.strictEqual(harness.snapshot().watchers, 0);
    assert.strictEqual(harness.snapshot().stops, 2);
  });

  test('A corrected server path starts on the first change after a failed launch', async () => {
    const harness = activationHarness(true, true);
    try {
      await harness.activate();
      assert.strictEqual(harness.snapshot().watchers, 0);
      assert.match(harness.snapshot().errors.join(' '), /invalid server executable/);
      await harness.configure(true, 'goml.serverPath');
      assert.strictEqual(harness.snapshot().starts, 2);
      assert.strictEqual(harness.snapshot().watchers, 1);
      harness.save('file');
      assert.deepStrictEqual(harness.notifications, ['file:/example.goml']);
    } finally {
      await harness.dispose();
    }
  });

  test('Diagnostics only request documents synchronized with the server', async () => {
    const harness = activationHarness(true);
    try {
      await harness.activate();
      harness.save('file');
      harness.save('git');
      harness.edit('untitled');
      await new Promise(resolve => setTimeout(resolve, 800));
      assert.deepStrictEqual(harness.notifications, ['file:/example.goml']);
    } finally {
      await harness.dispose();
    }
  });
});
