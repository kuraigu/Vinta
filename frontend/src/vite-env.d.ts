/* eslint-disable @typescript-eslint/no-explicit-any */
/// <reference types="svelte" />
/// <reference types="vite/client" />
/// <reference types="unplugin-icons/types/svelte" />

interface Window {
  go: any
  runtime: any
}

declare const __VINTA_DEVTEST__: boolean

declare module '@appicon' {
  const src: string
  export default src
}

declare module '@appicon-svg' {
  const src: string
  export default src
}
