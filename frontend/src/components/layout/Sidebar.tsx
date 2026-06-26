'use client';

import { useState, useEffect, useCallback } from 'react';
import { getConversations } from '@/lib/api';
import type { Conversation } from '@/lib/types';
import { useAuth } from '@/contexts/AuthContext';

interface Props {
  currentId: string | null;
  onSelect: (id: string) => void;
  onNew: () => void;
}

export default function Sidebar({ currentId, onSelect, onNew }: Props) {
  const { token } = useAuth();
  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchConversations = useCallback(async () => {
    if (!token) return;
    setLoading(true);
    try {
      const res = await getConversations();
      if (res.code === 200 && res.data) {
        setConversations(res.data);
      }
    } catch {
      // 静默失败
    }
    setLoading(false);
  }, [token]);

  useEffect(() => {
    fetchConversations();
  }, [fetchConversations]);

  return (
    <aside className="w-64 border-r shrink-0 flex flex-col bg-gray-50 dark:bg-gray-900 h-full">
      <div className="p-3">
        <button
          onClick={onNew}
          className="w-full py-2 px-3 text-sm rounded-lg border border-gray-300 dark:border-gray-600 hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors"
        >
          + 新对话
        </button>
      </div>

      <div className="flex-1 overflow-y-auto">
        {loading ? (
          <p className="text-center text-gray-400 text-sm mt-4">加载中...</p>
        ) : conversations.length === 0 ? (
          <p className="text-center text-gray-400 text-sm mt-4">
            {token ? '暂无会话' : '登录后可查看历史'}
          </p>
        ) : (
          conversations.map((conv) => (
            <button
              key={conv.id}
              onClick={() => onSelect(conv.id)}
              className={`w-full text-left px-3 py-2 text-sm truncate hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors ${
                currentId === conv.id
                  ? 'bg-gray-200 dark:bg-gray-700 font-medium'
                  : ''
              }`}
            >
              {conv.title}
            </button>
          ))
        )}
      </div>
    </aside>
  );
}
