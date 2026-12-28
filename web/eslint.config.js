import vue from "eslint-plugin-vue";
import ts from "typescript-eslint";

export default ts.config(
  { ignores: ["dist", "node_modules", "test-results", "playwright-report"] },
  ts.configs.recommended,
  vue.configs["flat/recommended"],
  { files: ["**/*.vue"], languageOptions: { parserOptions: { parser: ts.parser } } },
  {
    rules: {
      "no-undef": "off",
      "vue/multi-word-component-names": "off",
      // Layout is left to the author.
      "vue/max-attributes-per-line": "off",
      "vue/singleline-html-element-content-newline": "off",
      "vue/html-self-closing": "off",
      "vue/html-indent": "off",
      "vue/html-closing-bracket-newline": "off",
      "vue/multiline-html-element-content-newline": "off",
      "vue/attributes-order": "off",
    },
  },
  // The only places that may insert HTML: sanitised track content and our own icons.
  { files: ["src/components/ui/TrackContent.vue", "src/components/ui/AppIcon.vue"], rules: { "vue/no-v-html": "off" } },
  // Playwright's fixtures take a callback that is named use().
  { files: ["e2e/**", "integration/**"], rules: { "@typescript-eslint/no-empty-object-type": "off" } },
);
