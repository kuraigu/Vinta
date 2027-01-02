import { defineConfig, type Plugin } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import wails from '@wailsio/runtime/plugins/vite'
import path from 'path'
import Icons from 'unplugin-icons/vite'

/**
 * Converts a PascalCase icon identifier to kebab-case for direct file imports.
 *
 * @param str - PascalCase icon name (for example `BellRing` or `Volume2`).
 * @returns Lowercase kebab-case filename stem.
 */
function pascalToKebab(str: string): string {
  return str
    .replace(/([a-zA-Z])([0-9])/g, '$1-$2')
    .replace(/([0-9])([a-zA-Z])/g, '$1-$2')
    .replace(/([a-z])([A-Z])/g, '$1-$2')
    .replace(/([A-Z]+)([A-Z][a-z])/g, '$1-$2')
    .toLowerCase()
}

/**
 * Rewrites named `lucide-svelte` imports into per-icon module imports so Vite
 * only bundles icons actually used rather than evaluating all 1500+ icons.
 *
 * @returns Vite pre-transform plugin.
 */
function optimizeLucideImports(): Plugin {
  return {
    name: 'optimize-lucide-imports',
    enforce: 'pre',
    transform(code, id) {
      if (id.includes('node_modules')) return null
      if (!id.endsWith('.svelte') && !id.endsWith('.ts') && !id.endsWith('.js'))
        return null

      const lucideImportRegex =
        /import\s+\{([^}]+)\}\s+from\s+['"]lucide-svelte['"]/g
      if (!lucideImportRegex.test(code)) return null

      const transformed = code.replace(lucideImportRegex, (_, importsStr) => {
        const specifiers = importsStr
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean)

        const directImports = specifiers.map((specifier) => {
          const parts = specifier.split(/\s+as\s+/).map((p) => p.trim())
          const iconName = parts[0]
          const alias = parts[1] || iconName
          const kebabName = pascalToKebab(iconName)
          return `import ${alias} from 'lucide-svelte/icons/${kebabName}.js'`
        })

        return directImports.join('\n')
      })

      return {
        code: transformed,
        map: null
      }
    }
  }
}

/**
 * Injects `-webkit-backdrop-filter` and `isolation: isolate` into CSS blocks
 * using `backdrop-filter` so WebView2 bounds blur contexts cleanly without
 * forcing GPU `translateZ(0)` layers on fixed-position descendants.
 *
 * @returns Vite pre-transform plugin.
 */
function optimizeBackdropFilter(): Plugin {
  const transformCss = (css: string): string => {
    if (!css.includes('backdrop-filter')) return css
    return css.replace(
      /([^{}]+)\{([^{}]*backdrop-filter\s*:\s*(?!none\b)[^;{}]+;[^{}]*)\}/g,
      (fullMatch, selector: string, body: string) => {
        const trimmedSel = selector.trim()
        // Never inject declarations into @keyframes step blocks (from, to, 0%, 100%).
        if (
          trimmedSel === 'from' ||
          trimmedSel === 'to' ||
          /(?:^|[\s,])\d+(?:\.\d+)?%$/.test(trimmedSel) ||
          trimmedSel.includes('@keyframes')
        ) {
          return fullMatch
        }

        let nextBody = body
        const match = body.match(/(^|[;\s])backdrop-filter\s*:\s*([^;{}]+);/)
        if (!match) return fullMatch

        const val = match[2].trim()
        if (!/-webkit-backdrop-filter\s*:/.test(nextBody)) {
          nextBody = nextBody.replace(
            /(^|[;\s])(backdrop-filter\s*:\s*[^;{}]+;)/,
            `$1-webkit-backdrop-filter: ${val};\n  $2`
          )
        }
        // Bound the backdrop-filter stacking context without transform: translateZ(0),
        // which breaks position: fixed popovers/modals and disables Windows ClearType text smoothing.
        if (!/\bisolation\s*:/.test(nextBody)) {
          nextBody += '\n  isolation: isolate;'
        }
        return `${selector}{${nextBody}}`
      }
    )
  }

  return {
    name: 'optimize-backdrop-filter',
    enforce: 'pre',
    transform(code, id) {
      const cleanId = id.split('?')[0]
      if (!cleanId.endsWith('.css') && !cleanId.endsWith('.svelte')) return null
      if (!code.includes('backdrop-filter')) return null

      let transformed = code
      if (cleanId.endsWith('.svelte')) {
        // Scope CSS transforms strictly to <style> blocks so script/template expressions are untouched.
        transformed = code.replace(
          /(<style\b[^>]*>)([\s\S]*?)(<\/style>)/gi,
          (_m, open: string, css: string, close: string) =>
            `${open}${transformCss(css)}${close}`
        )
      } else {
        transformed = transformCss(code)
      }

      if (transformed === code) return null
      return { code: transformed, map: null }
    }
  }
}

// https://vitejs.dev/config/
export default defineConfig(({ command }) => ({
  define: {
    __VINTA_DEVTEST__: JSON.stringify(
      process.env.VITE_ENABLE_DEVTEST === '1' || command === 'serve'
    )
  },
  server: {
    host: '127.0.0.1',
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    cors: true,
    hmr: {
      host: '127.0.0.1',
      port: Number(process.env.WAILS_VITE_PORT) || 9245
    }
  },
  plugins: [
    optimizeLucideImports(),
    optimizeBackdropFilter(),
    Icons({ compiler: 'svelte' }),
    svelte(),
    wails('./bindings')
  ],
  optimizeDeps: {
    include: ['svelte', 'svelte/internal', 'svelte/transition', 'svelte/store'],
    exclude: ['lucide-svelte']
  },
  build: {
    emptyOutDir: true,
    target: 'esnext',
    cssTarget: 'chrome120',
    sourcemap: false,
    modulePreload: { polyfill: false },
    rollupOptions: {
      output: {
        manualChunks(id) {
          const normalized = id.replace(/\\/g, '/')
          if (normalized.includes('node_modules/svelte')) return 'vendor-svelte'
          if (normalized.includes('node_modules/@wailsio'))
            return 'vendor-wails'
          if (normalized.includes('node_modules/lucide-svelte'))
            return 'vendor-icons'
          if (normalized.includes('node_modules/')) return 'vendor-misc'
          const localeMatch = normalized.match(/src\/locales\/([^/]+)\.json$/)
          if (localeMatch) {
            const localeName = localeMatch[1].toLowerCase()
            if (localeName === 'en') return undefined
            return `locale-${localeName}`
          }
          if (
            normalized.includes('src/stores/') ||
            normalized.includes('src/services/')
          ) {
            return 'core-state'
          }
          if (normalized.includes('src/devtest/ShowcaseDevControls'))
            return 'devtest-showcase'
          if (normalized.includes('src/devtest/VirtualCursor'))
            return 'devtest-cursor'
          if (normalized.includes('src/devtest/')) return 'devtest'
          if (
            normalized.includes('src/pages/SettingsPage') ||
            normalized.includes('src/components/settings/')
          ) {
            return 'page-settings'
          }
          if (
            normalized.includes('src/pages/CalendarPage') ||
            normalized.includes('src/components/Calendar') ||
            normalized.includes('src/components/calendar/') ||
            normalized.includes('src/components/AgendaEventCard')
          ) {
            return 'page-calendar'
          }
          if (
            normalized.includes('src/pages/DevHubPage') ||
            normalized.includes('src/pages/FlashcardsPage') ||
            normalized.includes('src/pages/HabitsPage') ||
            normalized.includes('src/pages/NotesPage') ||
            normalized.includes('src/pages/TimerPage') ||
            normalized.includes('src/components/timer/')
          ) {
            return 'page-productivity'
          }
          if (
            normalized.includes('src/pages/WeatherPage') ||
            normalized.includes('src/pages/MediaPage') ||
            normalized.includes('src/pages/FileShelfPage') ||
            normalized.includes('src/pages/CalculatorPage') ||
            normalized.includes('src/pages/ColorPickerPage') ||
            normalized.includes('src/pages/AudioMixerPage') ||
            normalized.includes('src/pages/GameModePage') ||
            normalized.includes('src/pages/WebAppPage')
          ) {
            return 'page-utilities'
          }
          if (
            normalized.includes('src/pages/OnboardingPage') ||
            normalized.includes('src/pages/onboarding/')
          ) {
            return 'page-onboarding'
          }
        }
      }
    }
  },
  resolve: {
    alias: {
      $lib: path.resolve(import.meta.dirname, 'src/lib'),
      'lucide-svelte/icons': path.resolve(
        import.meta.dirname,
        'node_modules/lucide-svelte/dist/icons'
      ),
      '@appicon': path.resolve(import.meta.dirname, '../build/appicon.png'),
      '@appicon-svg': path.resolve(import.meta.dirname, '../build/appicon.svg')
    }
  }
}))
