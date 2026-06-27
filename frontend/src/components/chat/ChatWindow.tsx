'use client';

import { useEffect, useRef } from 'react';
import MessageBubble from './MessageBubble';

type MsgRole = 'user' | 'assistant' | 'system';

interface Props {
  messages: { role: MsgRole; content: string }[];
  streamingContent?: string;
  isLoading?: boolean;
}

export default function ChatWindow({ messages, streamingContent, isLoading }: Props) {
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, streamingContent]);

  return (
    <div className="flex-1 overflow-y-auto p-3 md:p-4">
      <div className="md:max-w-3xl mx-auto">
        {messages.length === 0 && !streamingContent && (
          <div className="text-center text-gray-400 mt-16 md:mt-20">
            <h2 className="text-xl md:text-2xl font-bold mb-2">CutinPage AI</h2>
            <p className="text-sm md:text-base">
              由 DeepSeek-v4 驱动，开始你的第一个对话吧
            </p>
          </div>
        )}

        {messages.map((msg, i) => (
          <MessageBubble key={i} message={msg} />
        ))}

        {streamingContent && (
          <MessageBubble
            message={{ role: 'assistant', content: streamingContent }}
            isStreaming
          />
        )}

        {isLoading && !streamingContent && (
          <div className="flex justify-start mb-4">
            <div className="bg-gray-100 dark:bg-gray-800 rounded-lg px-4 py-3">
              <div className="flex gap-1">
                <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '0ms' }} />
                <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '150ms' }} />
                <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '300ms' }} />
              </div>
            </div>
          </div>
        )}

        <div ref={bottomRef} />
      </div>
    </div>
  );
}
