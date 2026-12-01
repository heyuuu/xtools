/**
 * /api 的唯一调用出口：负责编码请求、处理请求竞态与网络错误。
 * 组件只消费这里导出的函数，不直接接触 fetch。
 */

const ENDPOINT = "/api";

/** 当前未完成的请求，用于在新请求发出时取消旧请求 */
let pending = null;

/**
 * 解析 Go 代码并返回 AST 文本。
 * @param {string} input Go 源码
 * @param {boolean} raw  true 为原始模式（ast.Fprint），false 为精简模式
 * @returns {Promise<{Output: string, Error: string}>}
 * @throws {Error} 网络错误或非 2xx 响应；被新请求取消时返回 undefined
 */
export async function parseAst(input, raw) {
  pending?.abort();
  pending = new AbortController();

  try {
    // 后端使用 ParseForm 读取表单，因此沿用 URLSearchParams 而非 JSON body
    const res = await fetch(ENDPOINT, {
      method: "POST",
      body: new URLSearchParams({ input, raw }),
      signal: pending.signal,
    });
    if (!res.ok) {
      throw new Error(`HTTP ${res.status}`);
    }
    return await res.json();
  } catch (e) {
    if (e.name === "AbortError") {
      return undefined;
    }
    throw new Error(`请求失败，确认服务是否可用（${e.message}）`);
  }
}
