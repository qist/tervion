import pluginVue from 'eslint-plugin-vue'
import globals from 'globals'

export default [
  {
    // locales 为翻译数据文件（键对称性由 npm run i18n:audit 校验），
    // 其中存在历史重复键不纳入代码 lint。
    ignores: ['dist/**', 'node_modules/**', 'scripts/**', 'src/locales/**'],
  },
  ...pluginVue.configs['flat/essential'],
  {
    files: ['src/**/*.{js,vue}'],
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      globals: {
        ...globals.browser,
        ...globals.es2021,
      },
    },
    rules: {
      'no-undef': 'error',
      'no-dupe-keys': 'error',
      'no-dupe-args': 'error',
      'no-unreachable': 'error',
      'no-const-assign': 'error',
      'no-unused-vars': ['warn', { args: 'none', caughtErrors: 'none', varsIgnorePattern: '^_' }],
      'no-empty': ['warn', { allowEmptyCatch: true }],
      'vue/multi-word-component-names': 'off',
      'vue/no-v-html': 'off',
      'vue/no-mutating-props': 'off',
    },
  },
]
