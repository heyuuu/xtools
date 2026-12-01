/**
 * 后端接口的唯一调用出口：负责编码请求、处理请求竞态与网络错误。
 * 组件只消费这里导出的函数，不直接接触 fetch。
 */

const ENDPOINT = "/api/parse";

/** 当前未完成的请求，用于在新请求发出时取消旧请求 */
let pending = null;

/**
 * 解析 Go 代码并返回 AST 文本。
 * @param {string} input Go 源码
 * @param {boolean} raw  true 为原始模式（ast.Fprint），false 为精简模式
 * @returns {Promise<{ok: boolean, message: string, data: {input: string, output: string}}>}
 * @throws {Error} 网络错误或非 2xx 响应；被新请求取消时返回 undefined
 */
export async function parseAst(input, raw) {
  pending?.abort();
  pending = new AbortController();

  try {
    const res = await fetch(ENDPOINT, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ input, raw }),
      signal: pending.signal,
    });
    if (!res.ok) {
      // 400 等错误响应同样是信封结构，尽量透传 message（如参数校验失败的原因）
      const body = await res.json().catch(() => null);
      throw new Error(body?.message ?? `HTTP ${res.status}`);
    }
    return await res.json();
  } catch (e) {
    if (e.name === "AbortError") {
      return undefined;
    }
    throw new Error(`请求失败，确认服务是否可用（${e.message}）`);
  }
}
