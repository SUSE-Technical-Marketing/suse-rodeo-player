import { createPinia } from "pinia";
import { createApp } from "vue";
import App from "./App.vue";
import "./styles/base.css";
import "./styles/controls.css";
import "./styles/cards.css";
import "./styles/content.css";

createApp(App).use(createPinia()).mount("#app");
