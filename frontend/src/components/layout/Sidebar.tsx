'use client';

import { useState, useEffect, useCallback } from 'react';
import { getConversations } from '@/services/api';
import type { Conversation } from '@/types';
import { useAuth } from '@/contexts/AuthContext';

interface Props {
  currentId: string | null;
  onSelect: (id: string) => void;
  onNew: () => void;
  isOpen?: boolean;
  onClose?: () => void;
}

export default function Sidebar({
  currentId,
  onSelect,
  onNew,
  isOpen,
  onClose,
}: Props) {
  const { token } = useAuth();
  const [conversations, setConversations] = useState<Conversation[] | null>(null);

  useEffect(() => {
    if (!token) return;

    let ignore = false;

    getConversations()
      .then((res) => {
        if (ignore) return;
        if (res.code === 200 && res.data) {
          setConversations(res.data);
        } else {
          setConversations([]);
        }
      })
      .catch(() => {
        if (!ignore) setConversations([]);
      });

    return () => {
      ignore = true;
    };
  }, [token]);

  const handleSelect = useCallback(
    (id: string) => {
      onSelect(id);
      onClose?.();
    },
    [onSelect, onClose]
  );

  const handleNew = useCallback(() => {
    onNew();
    onClose?.();
  }, [onNew, onClose]);

  const sidebarContent = (
    <aside
      className={`w-64 shrink-0 flex flex-col bg-gray-50 dark:bg-gray-900 h-full border-r
        /* 移动端：固定定位抽屉 */
        fixed inset-y-0 left-0 z-50 transform transition-transform duration-300 ease-in-out
        ${isOpen ? 'translate-x-0' : '-translate-x-full'}
        /* 桌面端：恢复静态流式布局 */
        md:static md:translate-x-0
      `}
    >
      <div className="p-3">
        <button
          onClick={handleNew}
          className="w-full py-2 px-3 text-sm rounded-lg border border-gray-300 dark:border-gray-600 hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors"
        >
          + 新对话
        </button>
      </div>

      <div className="flex-1 overflow-y-auto">
        {!token ? (
          <p className="text-center text-gray-400 text-sm mt-4">
            登录后可查看历史
          </p>
        ) : conversations === null ? (
          <p className="text-center text-gray-400 text-sm mt-4">加载中...</p>
        ) : conversations.length === 0 ? (
          <p className="text-center text-gray-400 text-sm mt-4">暂无会话</p>
        ) : (
          conversations.map((conv) => (
            <button
              key={conv.id}
              onClick={() => handleSelect(conv.id)}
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

  return (
    <>
      {/* 移动端：遮罩层 */}
      {isOpen && (
        <div
          className="fixed inset-0 bg-black/50 z-40 md:hidden"
          onClick={() => onClose?.()}
        />
      )}
      {sidebarContent}
    </>
  );
}
