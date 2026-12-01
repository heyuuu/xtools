import { createApp, ref, shallowRef, watch } from "vue";
import { parseAst } from "./api.js";

const STORAGE_KEY = "code";
const RAW_HASH = "#raw";
const DEBOUNCE_MS = 300;

createApp({
  setup() {
    const code = ref(localStorage.getItem(STORAGE_KEY) || "package main");
    const raw = ref(location.hash === RAW_HASH);
    const output = shallowRef("");
    const error = shallowRef("");
    const loading = ref(false);

    // 模式与 URL hash 双向同步：刷新后保持，也方便分享特定模式的链接。
    // replaceState 的 url 传空字符串不会清除 hash，所以显式使用不带 fragment 的地址
    watch(raw, (v) => {
      const next = v ? RAW_HASH : "";
      if (location.hash === next) return;
      history.replaceState(null, "", v ? RAW_HASH : location.pathname + location.search);
    });

    watch(code, (v) => localStorage.setItem(STORAGE_KEY, v));

    let timer = null;
    watch(
      [code, raw],
      ([input, isRaw], _, onCleanup) => {
        clearTimeout(timer);
        loading.value = true;

        timer = setTimeout(async () => {
          try {
            const data = await parseAst(input, isRaw);
            if (!data) return; // 已被更新的请求取消
            if (data.ok) {
              output.value = data.data.output;
              error.value = "";
            } else {
              // 语法错误等业务失败：HTTP 200 + ok=false，原因在 message
              output.value = "";
              error.value = data.message;
            }
          } catch (e) {
            error.value = e.message;
          } finally {
            loading.value = false;
          }
        }, DEBOUNCE_MS);

        onCleanup(() => clearTimeout(timer));
      },
      { immediate: true },
    );

    return { code, raw, output, error, loading };
  },
  template: "#app-template",
}).mount("#app");
