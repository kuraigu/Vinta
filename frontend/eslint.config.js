import js from '@eslint/js'
import ts from 'typescript-eslint'
import svelte from 'eslint-plugin-svelte'
import globals from 'globals'

export default ts.config(
  js.configs.recommended,
  ...ts.configs.recommended,
  ...svelte.configs['flat/recommended'],
  {
    languageOptions: {
      globals: {
        ...globals.browser,
        ...globals.node,
        __VINTA_DEVTEST__: 'readonly'
      }
    },
    linterOptions: {
      reportUnusedDisableDirectives: 'off'
    }
  },
  {
    files: ['**/*.svelte'],
    languageOptions: {
      parserOptions: {
        parser: ts.parser
      }
    },
    rules: {
      'no-restricted-imports': [
        'error',
        {
          paths: [
            {
              name: '@wailsio/runtime',
              importNames: ['Events'],
              message:
                "Import { Events } from '$lib/events' instead so listeners auto-unsubscribe on unmount."
            }
          ]
        }
      ],
      'no-restricted-syntax': [
        'error',
        {
          selector:
            "CallExpression[callee.name='onMount'] CallExpression[callee.object.name='Events'][callee.property.name=/^(On|OnMultiple)$/]",
          message:
            'Call Events.On() at the top level of <script>, not inside onMount(), so onDestroy() can register properly.'
        },
        {
          selector:
            "CallExpression[callee.object.name='window'][callee.property.name='addEventListener'][arguments.0.value='scroll']",
          message:
            'Avoid per-component window scroll listeners; use <ScrollView> or a single ref-counted service listener.'
        }
      ]
    }
  },
  {
    files: ['**/*.svelte', '**/*.ts', '**/*.js'],
    rules: {
      'no-empty': ['error', { allowEmptyCatch: true }],
      'no-useless-assignment': 'off',
      '@typescript-eslint/no-unused-vars': [
        'warn',
        {
          argsIgnorePattern: '^_',
          varsIgnorePattern: '^_',
          caughtErrorsIgnorePattern: '^_'
        }
      ],
      '@typescript-eslint/no-explicit-any': 'off',
      'svelte/no-dom-manipulating': 'off',
      'svelte/no-unused-svelte-ignore': 'off'
    }
  },
  {
    ignores: ['dist/', 'wailsjs/', 'bindings/']
  }
)
