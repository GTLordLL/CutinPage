// 统一 API 响应
export interface APIResponse<T = unknown> {
  code: number;
  data: T;
  msg: string;
}

// 认证
export interface AuthData {
  token: string;
}

// 会话
export interface Conversation {
  id: string;
  user_id: string | null;
  title: string;
  model: string;
  created_at: string;
}

// 消息
export interface Message {
  id: string;
  conversation_id: string;
  role: 'user' | 'assistant' | 'system';
  content: string;
  token_count: number;
  created_at: string;
}

// Chat 请求
export interface ChatRequest {
  conversation_id?: string;
  message: string;
}

// SSE 事件数据
export interface SSEDelta {
  content: string;
}

export interface SSEDone {
  conversation_id: string;
  status?: string;
  error?: string;
}

export interface SSEError {
  error: string;
  conversation_id?: string;
}
