import vue from "@vitejs/plugin-vue";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";

const at = (path: string) => fileURLToPath(new URL(path, import.meta.url));

export default defineConfig(({ command }) => ({
  plugins: [vue()],
  resolve: { alias: { "@": at("./src") } },
  // The player serves flat names under /static/; /assets/ is the track's images.
  base: command === "build" ? "/static/" : "/",
  build: {
    outDir: at("./dist"),
    emptyOutDir: true,
    assetsDir: "",
    target: "es2022",
    // The bundle carries other people's code; their licences ask to travel with it.
    license: { fileName: "THIRD-PARTY-LICENSES.txt" },
  },
  server: {
    // Same origin as in production, so pasting into the terminal works here too.
    proxy: {
      "/api": "http://127.0.0.1:8680",
      "/files": "http://127.0.0.1:7682",
      "/assets": "http://127.0.0.1:8680",
      "/terminal": { target: "http://127.0.0.1:7681", ws: true },
    },
  },
}));
