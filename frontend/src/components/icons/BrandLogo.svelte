<!--
  @component BrandLogo
  @description Renders crisp inline third-party brand marks (Google, GitHub) matching
  assets/third-party-logos/ without CSS mask-image data-URI fragility.
-->
<script lang="ts">
  export type BrandLogoName =
    | 'google'
    | 'google-calendar'
    | 'github'
    | 'claude'
    | 'openai'
    | 'codex'
    | 'antigravity'
    | 'cursor'
    | 'freebuff'

  interface Props {
    name: BrandLogoName
    size?: number
    class?: string
  }

  let { name, size = 16, class: className = '' }: Props = $props()
  const uid = $props.id()
</script>

{#if name === 'google'}
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    width={size}
    height={size}
    class={className}
    aria-hidden="true"
  >
    <path
      fill="#4285F4"
      d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"
    />
    <path
      fill="#34A853"
      d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"
    />
    <path
      fill="#FBBC05"
      d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"
    />
    <path
      fill="#EA4335"
      d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"
    />
  </svg>
{:else if name === 'google-calendar'}
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    width={size}
    height={size}
    class={className}
    aria-hidden="true"
  >
    <rect x="3" y="3" width="18" height="18" rx="3" fill="#fff" />
    <path fill="#4285F4" d="M6 3h12a3 3 0 0 1 3 3v12H18V6H6V3z" />
    <path fill="#1967D2" d="M18 3h3v3h-3z" />
    <path fill="#34A853" d="M3 18h15v3H6a3 3 0 0 1-3-3z" />
    <path fill="#FBBC04" d="M3 6h3v12H3z" />
    <path fill="#EA4335" d="M21 18l-3 3v-3h3z" />
    <text
      x="12"
      y="15.2"
      text-anchor="middle"
      font-family="Arial, sans-serif"
      font-size="9.5"
      font-weight="700"
      fill="#1A73E8"
    >
      31
    </text>
  </svg>
{:else if name === 'claude'}
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    width={size}
    height={size}
    fill="none"
    class={className}
    aria-hidden="true"
  >
    <path
      clip-rule="evenodd"
      d="M20.998 10.949H24v3.102h-3v3.028h-1.487V20H18v-2.921h-1.487V20H15v-2.921H9V20H7.488v-2.921H6V20H4.487v-2.921H3V14.05H0V10.95h3V5h17.998v5.949zM6 10.949h1.488V8.102H6v2.847zm10.51 0H18V8.102h-1.49v2.847z"
      fill="#D97757"
      fill-rule="evenodd"
    />
  </svg>
{:else if name === 'openai' || name === 'codex'}
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    width={size}
    height={size}
    fill="none"
    class={className}
    aria-hidden="true"
  >
    <path
      d="M9.064 3.344a4.578 4.578 0 012.285-.312c1 .115 1.891.54 2.673 1.275.01.01.024.017.037.021a.09.09 0 00.043 0 4.55 4.55 0 013.046.275l.047.022.116.057a4.581 4.581 0 012.188 2.399c.209.51.313 1.041.315 1.595a4.24 4.24 0 01-.134 1.223.123.123 0 00.03.115c.594.607.988 1.33 1.183 2.17.289 1.425-.007 2.71-.887 3.854l-.136.166a4.548 4.548 0 01-2.201 1.388.123.123 0 00-.081.076c-.191.551-.383 1.023-.74 1.494-.9 1.187-2.222 1.846-3.711 1.838-1.187-.006-2.239-.44-3.157-1.302a.107.107 0 00-.105-.024c-.388.125-.78.143-1.204.138a4.441 4.441 0 01-1.945-.466 4.544 4.544 0 01-1.61-1.335c-.152-.202-.303-.392-.414-.617a5.81 5.81 0 01-.37-.961 4.582 4.582 0 01-.014-2.298.124.124 0 00.006-.056.085.085 0 00-.027-.048 4.467 4.467 0 01-1.034-1.651 3.896 3.896 0 01-.251-1.192 5.189 5.189 0 01.141-1.6c.337-1.112.982-1.985 1.933-2.618.212-.141.413-.251.601-.33.215-.089.43-.164.646-.227a.098.098 0 00.065-.066 4.51 4.51 0 01.829-1.615 4.535 4.535 0 011.837-1.388zm3.482 10.565a.637.637 0 000 1.272h3.636a.637.637 0 100-1.272h-3.636zM8.462 9.23a.637.637 0 00-1.106.631l1.272 2.224-1.266 2.136a.636.636 0 101.095.649l1.454-2.455a.636.636 0 00.005-.64L8.462 9.23z"
      fill={`url(#${uid}-codex)`}
    />
    <defs>
      <linearGradient
        gradientUnits="userSpaceOnUse"
        id={`${uid}-codex`}
        x1="12"
        x2="12"
        y1="3"
        y2="21"
      >
        <stop stop-color="#B1A7FF" />
        <stop offset=".5" stop-color="#7A9DFF" />
        <stop offset="1" stop-color="#3941FF" />
      </linearGradient>
    </defs>
  </svg>
{:else if name === 'antigravity'}
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    width={size}
    height={size}
    fill="none"
    class={className}
    aria-hidden="true"
  >
    <mask
      height="23"
      id={`${uid}-ag-0`}
      maskUnits="userSpaceOnUse"
      width="24"
      x="0"
      y="1"
    >
      <path
        d="M21.751 22.607c1.34 1.005 3.35.335 1.508-1.508C17.73 15.74 18.904 1 12.037 1 5.17 1 6.342 15.74.815 21.1c-2.01 2.009.167 2.511 1.507 1.506 5.192-3.517 4.857-9.714 9.715-9.714 4.857 0 4.522 6.197 9.714 9.715z"
        fill="#fff"
      />
    </mask>
    <g mask={`url(#${uid}-ag-0)`}>
      <g filter={`url(#${uid}-ag-1)`}>
        <path
          d="M-1.018-3.992c-.408 3.591 2.686 6.89 6.91 7.37 4.225.48 7.98-2.043 8.387-5.633.408-3.59-2.686-6.89-6.91-7.37-4.225-.479-7.98 2.043-8.387 5.633z"
          fill="#FFE432"
        />
      </g>
      <g filter={`url(#${uid}-ag-2)`}>
        <path
          d="M15.269 7.747c1.058 4.557 5.691 7.374 10.348 6.293 4.657-1.082 7.575-5.653 6.516-10.21-1.058-4.556-5.691-7.374-10.348-6.292-4.657 1.082-7.575 5.653-6.516 10.21z"
          fill="#FC413D"
        />
      </g>
      <g filter={`url(#${uid}-ag-3)`}>
        <path
          d="M-12.443 10.804c1.338 4.703 7.36 7.11 13.453 5.378 6.092-1.733 9.947-6.95 8.61-11.652C8.282-.173 2.26-2.58-3.833-.848-9.925.884-13.78 6.1-12.443 10.804z"
          fill="#00B95C"
        />
      </g>
      <g filter={`url(#${uid}-ag-5)`}>
        <path
          d="M-7.608 14.703c3.352 3.424 9.126 3.208 12.896-.483 3.77-3.69 4.108-9.459.756-12.883C2.69-2.087-3.083-1.871-6.853 1.82c-3.77 3.69-4.108 9.458-.755 12.883z"
          fill="#00B95C"
        />
      </g>
      <g filter={`url(#${uid}-ag-6)`}>
        <path
          d="M9.932 27.617c1.04 4.482 5.384 7.303 9.7 6.3 4.316-1.002 6.971-5.448 5.93-9.93-1.04-4.483-5.384-7.304-9.7-6.301-4.316 1.002-6.971 5.448-5.93 9.93z"
          fill="#3186FF"
        />
      </g>
      <g filter={`url(#${uid}-ag-7)`}>
        <path
          d="M2.572-8.185C.392-3.329 2.778 2.472 7.9 4.771c5.122 2.3 11.042.227 13.222-4.63 2.18-4.855-.205-10.656-5.327-12.955-5.122-2.3-11.042-.227-13.222 4.63z"
          fill="#FBBC04"
        />
      </g>
      <g filter={`url(#${uid}-ag-8)`}>
        <path
          d="M-3.267 38.686c-5.277-2.072 3.742-19.117 5.984-24.83 2.243-5.712 8.34-8.664 13.616-6.592 5.278 2.071 11.533 13.482 9.29 19.195-2.242 5.713-23.613 14.298-28.89 12.227z"
          fill="#3186FF"
        />
      </g>
      <g filter={`url(#${uid}-ag-9)`}>
        <path
          d="M28.71 17.471c-1.413 1.649-5.1.808-8.236-1.878-3.135-2.687-4.531-6.201-3.118-7.85 1.412-1.649 5.1-.808 8.235 1.878s4.532 6.2 3.119 7.85z"
          fill="#749BFF"
        />
      </g>
      <g filter={`url(#${uid}-ag-10)`}>
        <path
          d="M18.163 9.077c5.81 3.93 12.502 4.19 14.946.577 2.443-3.612-.287-9.727-6.098-13.658-5.81-3.931-12.502-4.19-14.946-.577-2.443 3.612.287 9.727 6.098 13.658z"
          fill="#FC413D"
        />
      </g>
      <g filter={`url(#${uid}-ag-11)`}>
        <path
          d="M-.915 2.684c-1.44 3.473-.97 6.967 1.05 7.804 2.02.837 4.824-1.3 6.264-4.772 1.44-3.473.97-6.967-1.05-7.804-2.02-.837-4.824 1.3-6.264 4.772z"
          fill="#FFEE48"
        />
      </g>
    </g>
    <defs>
      <filter
        color-interpolation-filters="sRGB"
        filterUnits="userSpaceOnUse"
        height="17.587"
        id={`${uid}-ag-1`}
        width="19.838"
        x="-3.288"
        y="-11.917"
      >
        <feFlood flood-opacity="0" result="BackgroundImageFix" />
        <feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape" />
        <feGaussianBlur result="effect1" stdDeviation="1.117" />
      </filter>
      <filter
        color-interpolation-filters="sRGB"
        filterUnits="userSpaceOnUse"
        height="38.565"
        id={`${uid}-ag-2`}
        width="38.9"
        x="4.251"
        y="-13.493"
      >
        <feFlood flood-opacity="0" result="BackgroundImageFix" />
        <feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape" />
        <feGaussianBlur result="effect1" stdDeviation="5.4" />
      </filter>
      <filter
        color-interpolation-filters="sRGB"
        filterUnits="userSpaceOnUse"
        height="36.517"
        id={`${uid}-ag-3`}
        width="40.955"
        x="-21.889"
        y="-10.592"
      >
        <feFlood flood-opacity="0" result="BackgroundImageFix" />
        <feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape" />
        <feGaussianBlur result="effect1" stdDeviation="4.591" />
      </filter>
      <filter
        color-interpolation-filters="sRGB"
        filterUnits="userSpaceOnUse"
        height="36.595"
        id={`${uid}-ag-5`}
        width="36.632"
        x="-19.099"
        y="-10.278"
      >
        <feFlood flood-opacity="0" result="BackgroundImageFix" />
        <feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape" />
        <feGaussianBlur result="effect1" stdDeviation="4.591" />
      </filter>
      <filter
        color-interpolation-filters="sRGB"
        filterUnits="userSpaceOnUse"
        height="34.087"
        id={`${uid}-ag-6`}
        width="33.533"
        x=".981"
        y="8.758"
      >
        <feFlood flood-opacity="0" result="BackgroundImageFix" />
        <feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape" />
        <feGaussianBlur result="effect1" stdDeviation="4.363" />
      </filter>
      <filter
        color-interpolation-filters="sRGB"
        filterUnits="userSpaceOnUse"
        height="35.276"
        id={`${uid}-ag-7`}
        width="35.978"
        x="-6.143"
        y="-21.659"
      >
        <feFlood flood-opacity="0" result="BackgroundImageFix" />
        <feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape" />
        <feGaussianBlur result="effect1" stdDeviation="3.954" />
      </filter>
      <filter
        color-interpolation-filters="sRGB"
        filterUnits="userSpaceOnUse"
        height="46.523"
        id={`${uid}-ag-8`}
        width="45.114"
        x="-11.96"
        y="-.46"
      >
        <feFlood flood-opacity="0" result="BackgroundImageFix" />
        <feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape" />
        <feGaussianBlur result="effect1" stdDeviation="3.531" />
      </filter>
      <filter
        color-interpolation-filters="sRGB"
        filterUnits="userSpaceOnUse"
        height="24.054"
        id={`${uid}-ag-9`}
        width="25.094"
        x="10.485"
        y=".58"
      >
        <feFlood flood-opacity="0" result="BackgroundImageFix" />
        <feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape" />
        <feGaussianBlur result="effect1" stdDeviation="3.159" />
      </filter>
      <filter
        color-interpolation-filters="sRGB"
        filterUnits="userSpaceOnUse"
        height="30.007"
        id={`${uid}-ag-10`}
        width="33.508"
        x="5.833"
        y="-12.467"
      >
        <feFlood flood-opacity="0" result="BackgroundImageFix" />
        <feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape" />
        <feGaussianBlur result="effect1" stdDeviation="2.669" />
      </filter>
      <filter
        color-interpolation-filters="sRGB"
        filterUnits="userSpaceOnUse"
        height="26.151"
        id={`${uid}-ag-11`}
        width="22.194"
        x="-8.355"
        y="-8.876"
      >
        <feFlood flood-opacity="0" result="BackgroundImageFix" />
        <feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape" />
        <feGaussianBlur result="effect1" stdDeviation="3.303" />
      </filter>
    </defs>
  </svg>
{:else if name === 'cursor'}
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    width={size}
    height={size}
    fill="currentColor"
    fill-rule="evenodd"
    class={className}
    aria-hidden="true"
  >
    <path
      d="M22.106 5.68L12.5.135a.998.998 0 00-.998 0L1.893 5.68a.84.84 0 00-.419.726v11.186c0 .3.16.577.42.727l9.607 5.547a.999.999 0 00.998 0l9.608-5.547a.84.84 0 00.42-.727V6.407a.84.84 0 00-.42-.726zm-.603 1.176L12.228 22.92c-.063.108-.228.064-.228-.061V12.34a.59.59 0 00-.295-.51l-9.11-5.26c-.107-.062-.063-.228.062-.228h18.55c.264 0 .428.286.296.514z"
    />
  </svg>
{:else if name === 'freebuff'}
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    width={size}
    height={size}
    class={className}
    aria-hidden="true"
  >
    <path
      fill="currentColor"
      d="M5.414 1.5H18.586Q20.25 1.547 21.352 2.648Q22.453 3.75 22.5 5.414V18.586Q22.453 20.25 21.352 21.352Q20.25 22.453 18.586 22.5H5.414Q3.75 22.453 2.648 21.352Q1.547 20.25 1.5 18.586V5.414Q1.547 3.75 2.648 2.648Q3.75 1.547 5.414 1.5ZM6.844 17.156H9.422V9.422H17.156V6.844H6.844ZM10.195 17.156H12.773V12.75H15.328V10.172H10.195Z"
    />
  </svg>
{:else}
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    width={size}
    height={size}
    fill="currentColor"
    class={className}
    aria-hidden="true"
  >
    <path
      d="M12 .297c-6.63 0-12 5.373-12 12 0 5.303 3.438 9.8 8.205 11.385.6.113.82-.258.82-.577 0-.285-.01-1.04-.015-2.04-3.338.724-4.042-1.61-4.042-1.61C4.422 18.07 3.633 17.7 3.633 17.7c-1.087-.744.084-.729.084-.729 1.205.084 1.838 1.236 1.838 1.236 1.07 1.835 2.809 1.305 3.495.998.108-.776.417-1.305.76-1.605-2.665-.3-5.466-1.332-5.466-5.93 0-1.31.465-2.38 1.235-3.22-.135-.303-.54-1.523.105-3.176 0 0 1.005-.322 3.3 1.23.96-.267 1.98-.399 3-.405 1.02.006 2.04.138 3 .405 2.28-1.552 3.285-1.23 3.285-1.23.645 1.653.24 2.873.12 3.176.765.84 1.23 1.91 1.23 3.22 0 4.61-2.805 5.625-5.475 5.92.42.36.81 1.096.81 2.22 0 1.606-.015 2.896-.015 3.286 0 .315.21.69.825.57C20.565 22.092 24 17.592 24 12.297c0-6.627-5.373-12-12-12"
    />
  </svg>
{/if}
