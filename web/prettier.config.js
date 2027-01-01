/** @type {import("prettier").Config} */
export default {
  useTabs: false,
  tabWidth: 2,
  semi: false,
  singleQuote: true,
  printWidth: 100,
  plugins: ['prettier-plugin-svelte', 'prettier-plugin-tailwindcss'],
  overrides: [{ files: '*.svelte', options: { parser: 'svelte' } }],
  // Tailwind 类名排序要认得本仓的语义色（@theme inline 里的 --color-*）
  tailwindStylesheet: './src/index.css',
}
