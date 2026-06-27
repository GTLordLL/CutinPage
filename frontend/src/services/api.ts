import type { APIResponse, AuthData, ChatRequest, Conversation, Message } from '@/types';

// 开发模式直连 Go 后端（端口 3000），避免 Next.js rewrite 代理缓冲 SSE
// 生产模式 Nginx 反代，相对路径即可
const API_BASE =
  typeof window !== 'undefined' && window.location.port === '3000'
    ? 'http://localhost:8080/api/v1'
    : '/api/v1';

// 通用 fetch 封装
async function request<T>(path: string, options?: RequestInit): Promise<APIResponse<T>> {
  const token = localStorage.getItem('token');
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options?.headers as Record<string, string>),
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  const data = await res.json();
  return data as APIResponse<T>;
}

// === 认证 ===

export async function register(email: string, password: string): Promise<APIResponse<AuthData>> {
  return request<AuthData>('/auth/register', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });
}

export async function login(email: string, password: string): Promise<APIResponse<AuthData>> {
  return request<AuthData>('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });
}

// === 会话 ===

export async function getConversations(): Promise<APIResponse<Conversation[]>> {
  return request<Conversation[]>('/conversations');
}

export async function getMessages(conversationId: string): Promise<APIResponse<Message[]>> {
  return request<Message[]>(`/conversations/${conversationId}/messages`);
}

// === 聊天 SSE ===

export function chatStream(
  chatReq: ChatRequest,
  onDelta: (content: string) => void,
  onDone: (conversationId: string, error?: string) => void,
  onError: (error: string) => void
): AbortController {
  const controller = new AbortController();
  const token = localStorage.getItem('token');

  fetch(`${API_BASE}/chat`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify(chatReq),
    signal: controller.signal,
  })
    .then(async (response) => {
      if (!response.ok) {
        const err = await response.json();
        onError(err.msg || `HTTP ${response.status}`);
        return;
      }

      const reader = response.body?.getReader();
      if (!reader) {
        onError('不支持流式读取');
        return;
      }

      const decoder = new TextDecoder();
      let buffer = '';

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;

        buffer += decoder.decode(value, { stream: true });

        // 解析 SSE 事件
        const lines = buffer.split('\n');
        buffer = lines.pop() || ''; // 剩余留在 buffer

        let currentEvent = '';
        for (const line of lines) {
          if (line.startsWith('event: ')) {
            currentEvent = line.slice(7).trim();
          } else if (line.startsWith('data: ')) {
            const data = line.slice(6);
            try {
              const parsed = JSON.parse(data);
              if (currentEvent === 'delta') {
                onDelta(parsed.content || '');
              } else if (currentEvent === 'done') {
                onDone(parsed.conversation_id, parsed.error);
              } else if (currentEvent === 'error') {
                onError(parsed.error || '未知错误');
              }
            } catch {
              // 非 JSON 直接忽略
            }
            // 处理完 data 后重置事件类型，防止残留导致重复触发
            currentEvent = '';
          }
        }
      }
    })
    .catch((err) => {
      if (err.name !== 'AbortError') {
        onError(err.message || '网络错误');
      }
    });

  return controller;
}
