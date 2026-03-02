/**
 * 健康检查 API
 */

const BASE_URL = '';  // 使用 Vite 代理

export async function checkHealth(): Promise<string> {
    const res = await fetch(`${BASE_URL}/`);
    return res.text();
}
