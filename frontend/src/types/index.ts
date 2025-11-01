import type { components } from '@/lib/api-schema';

// コンポーネントで使用する型をエクスポート
export type Session = components['schemas']['Session'];
export type Message = components['schemas']['Message'];
export type Knowledge = components['schemas']['Knowledge'];
export type File = components['schemas']['File'];

// リクエスト/レスポンスの型
export type CreateSessionRequestBody = components['schemas']['CreateSessionRequestBody'];
export type CreateSessionResponseBody = components['schemas']['CreateSessionResponseBody'];
export type SendMessageRequestBody = components['schemas']['SendMessageRequestBody'];
export type SendMessageResponseBody = components['schemas']['SendMessageResponseBody'];
export type ListSessionsResponseBody = components['schemas']['ListSessionsResponseBody'];
export type ListMessagesResponseBody = components['schemas']['ListMessagesResponseBody'];
export type GetSessionResponseBody = components['schemas']['GetSessionResponseBody'];

export type CreateKnowledgeRequestBody = components['schemas']['CreateKnowledgeRequestBody'];
export type CreateKnowledgeResponseBody = components['schemas']['CreateKnowledgeResponseBody'];
export type UpdateKnowledgeRequestBody = components['schemas']['UpdateKnowledgeRequestBody'];
export type UpdateKnowledgeResponseBody = components['schemas']['UpdateKnowledgeResponseBody'];
export type ListKnowledgeResponseBody = components['schemas']['ListKnowledgeResponseBody'];
export type GetKnowledgeResponseBody = components['schemas']['GetKnowledgeResponseBody'];

// Server Actionの戻り値の型
export type ActionResult<T> =
  | { success: true; data: T }
  | { success: false; error: string };

// Client-side types with formatted dates (to avoid hydration mismatch)
export type SessionWithFormattedDate = Session & {
  formattedUpdatedAt: string;
};

export type MessageWithFormattedDate = Message & {
  formattedCreatedAt: string;
};

export type KnowledgeWithFormattedDate = Knowledge & {
  formattedCreatedAt: string;
};
