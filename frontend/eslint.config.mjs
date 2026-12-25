import js from '@eslint/js'
import reactHooks from 'eslint-plugin-react-hooks'
import globals from 'globals'
import tseslint from 'typescript-eslint'

// 標準の規則に、決まり事(1 文字の変数名の禁止)を足す
export default tseslint.config(
  { ignores: ['node_modules/**', 'dist/**'] },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  {
    files: ['src/**/*.{ts,tsx}'],
    languageOptions: { globals: globals.browser },
    plugins: { 'react-hooks': reactHooks },
    rules: {
      'react-hooks/rules-of-hooks': 'error',
      'react-hooks/exhaustive-deps': 'warn',
      // 図の座標(x, y, w, h)のような属性の名前は見ない。変数の名前を見る。
      'id-length': ['error', { min: 2, exceptions: ['_'], properties: 'never' }],
      'no-restricted-syntax': [
        'error',
        {
          selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']",
          message: '利用者の入れた文字を HTML として入れない(React の描画を通す)',
        },
      ],
    },
  },
)
