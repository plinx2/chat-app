import createClient from 'openapi-fetch';
import type { paths } from './api-schema';

// APIクライアントを作成
// Server Actionで使用するため、動的なbaseUrlを使用
export function createAPIClient() {
  const baseUrl = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

  return createClient<paths>({
    baseUrl,
    headers: {
      'Content-Type': 'application/json',
    },
  });
}

// デフォルトのクライアントをエクスポート
export const apiClient = createAPIClient();
