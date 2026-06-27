'use client';

import { useState, useCallback, useRef } from 'react';
import Header from '@/components/layout/Header';
import Sidebar from '@/components/layout/Sidebar';
import ChatWindow from '@/components/chat/ChatWindow';
import ChatInput from '@/components/chat/ChatInput';
import { chatStream, getMessages } from '@/services/api';
import type { Message } from '@/types';

interface ChatMessage {
  role: 'user' | 'assistant' | 'system';
  content: string;
}

export default function Home() {
  const [conversationId, setConversationId] = useState<string | null>(null);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [streamingContent, setStreamingContent] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const abortRef = useRef<AbortController | null>(null);
  const streamRef = useRef(''); // 追踪流式累积内容，避免嵌套 setState

  // 加载历史消息
  const handleSelectConversation = useCallback(async (id: string) => {
    setConversationId(id);
    setMessages([]);
    setStreamingContent('');
    streamRef.current = '';
    setSidebarOpen(false);

    const res = await getMessages(id);
    if (res.code === 200 && res.data) {
      setMessages(
        res.data.map((m: Message) => ({
          role: m.role,
          content: m.content,
        }))
      );
    }
  }, []);

  // 新对话
  const handleNew = useCallback(() => {
    if (abortRef.current) {
      abortRef.current.abort();
    }
    setConversationId(null);
    setMessages([]);
    setStreamingContent('');
    streamRef.current = '';
    setSidebarOpen(false);
  }, []);

  // 发送消息
  const handleSend = useCallback(
    (message: string) => {
      // 取消旧请求
      if (abortRef.current) {
        abortRef.current.abort();
      }

      const userMsg: ChatMessage = { role: 'user', content: message };
      setMessages((prev) => [...prev, userMsg]);
      setStreamingContent('');
      streamRef.current = '';
      setIsLoading(true);

      const controller = chatStream(
        {
          message,
          ...(conversationId ? { conversation_id: conversationId } : {}),
        },
        // onDelta — 同步更新 ref 和 state
        (content) => {
          streamRef.current += content;
          setStreamingContent(streamRef.current);
        },
        // onDone — 从 ref 读取最终内容，不再嵌套 setState
        (convId, error) => {
          setIsLoading(false);
          const finalContent = streamRef.current;
          streamRef.current = '';
          setStreamingContent('');

          if (finalContent && !error) {
            setMessages((prev) => [
              ...prev,
              { role: 'assistant', content: finalContent },
            ]);
          }

          if (convId && !conversationId) {
            setConversationId(convId);
          }
        },
        // onError
        (error) => {
          setIsLoading(false);
          streamRef.current = '';
          setStreamingContent('');
          setMessages((prev) => [
            ...prev,
            { role: 'system', content: `[错误] ${error}` },
          ]);
        }
      );

      abortRef.current = controller;
    },
    [conversationId]
  );

  return (
    <div className="flex flex-col h-screen">
      <Header onMenuToggle={() => setSidebarOpen((v) => !v)} />
      <div className="flex flex-1 overflow-hidden">
        <Sidebar
          currentId={conversationId}
          onSelect={handleSelectConversation}
          onNew={handleNew}
          isOpen={sidebarOpen}
          onClose={() => setSidebarOpen(false)}
        />
        <main className="flex flex-1 flex-col min-w-0">
          <ChatWindow
            messages={messages}
            streamingContent={streamingContent}
            isLoading={isLoading}
          />
          <ChatInput onSend={handleSend} disabled={isLoading} />
        </main>
      </div>
    </div>
  );
}
