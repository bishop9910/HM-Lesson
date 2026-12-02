import { createSSRApp } from "vue";
import { createPinia } from "pinia";
import App from "./App.vue";
import { installPageLoading } from "@/utils/page-loading";

installPageLoading();

export function createApp() {
  const app = createSSRApp(App);
  app.use(createPinia());
  return { app };
}
