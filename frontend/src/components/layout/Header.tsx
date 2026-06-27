'use client';

import Link from 'next/link';
import { useAuth } from '@/contexts/AuthContext';

interface Props {
  onMenuToggle?: () => void;
}

export default function Header({ onMenuToggle }: Props) {
  const { token, logout } = useAuth();

  return (
    <header className="border-b h-14 flex items-center justify-between px-3 md:px-4 bg-background shrink-0">
      <div className="flex items-center gap-3">
        {/* 汉堡菜单 — 仅移动端 */}
        <button
          onClick={onMenuToggle}
          className="md:hidden p-2 -ml-1 rounded-md hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors"
          aria-label="切换菜单"
        >
          <svg
            width="20"
            height="16"
            viewBox="0 0 20 16"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
          >
            <line x1="0" y1="1" x2="20" y2="1" />
            <line x1="0" y1="8" x2="20" y2="8" />
            <line x1="0" y1="15" x2="20" y2="15" />
          </svg>
        </button>

        <Link
          href="/"
          className="text-lg md:text-xl font-bold hover:opacity-80 transition-opacity"
        >
          CutinPage
        </Link>
      </div>

      <div className="flex items-center gap-3">
        {token ? (
          <button
            onClick={logout}
            className="text-sm text-gray-500 hover:text-gray-700 dark:hover:text-gray-300 transition-colors"
          >
            退出登录
          </button>
        ) : (
          <div className="hidden md:flex gap-2">
            <Link
              href="/login"
              className="text-sm px-3 py-1.5 rounded-md border border-gray-300 dark:border-gray-600 hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors"
            >
              登录
            </Link>
            <Link
              href="/register"
              className="text-sm px-3 py-1.5 rounded-md bg-blue-600 text-white hover:bg-blue-700 transition-colors"
            >
              注册
            </Link>
          </div>
        )}
      </div>
    </header>
  );
}
