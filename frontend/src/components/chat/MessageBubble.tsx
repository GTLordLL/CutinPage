'use client';

import type { Message } from '@/types';

interface Props {
  message: Pick<Message, 'role' | 'content'>;
  isStreaming?: boolean;
}

export default function MessageBubble({ message, isStreaming }: Props) {
  const isUser = message.role === 'user';

  return (
    <div className={`flex ${isUser ? 'justify-end' : 'justify-start'} mb-4`}>
      <div
        className={`max-w-[90%] md:max-w-[80%] rounded-lg px-4 py-2 ${
          isUser
            ? 'bg-blue-600 text-white rounded-br-sm'
            : 'bg-gray-100 dark:bg-gray-800 text-foreground rounded-bl-sm'
        }`}
      >
        {isStreaming ? (
          <span>
            {message.content}
            <span className="inline-block w-1.5 h-4 bg-current ml-0.5 animate-pulse" />
          </span>
        ) : (
          <p className="whitespace-pre-wrap break-words">{message.content}</p>
        )}
      </div>
    </div>
  );
}
