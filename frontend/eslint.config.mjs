import nextVitals from "eslint-config-next/core-web-vitals"
import nextTs from "eslint-config-next/typescript"

// Next.js の標準の規則に、決まり事(1 文字の変数名の禁止)を足す
const config = [
  ...nextVitals,
  ...nextTs,
  {
    rules: {
      "id-length": ["error", { min: 2, exceptions: ["_"] }],
      "no-restricted-syntax": [
        "error",
        {
          selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']",
          message: "利用者の入れた文字を HTML として入れない(React の描画を通す)",
        },
      ],
    },
  },
  { ignores: [".next/**", "node_modules/**", "next-env.d.ts", "test-results/**", "playwright-report/**"] },
]

export default config
