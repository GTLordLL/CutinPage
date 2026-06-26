'use client';

import Link from 'next/link';
import { useAuth } from '@/contexts/AuthContext';

export default function Header() {
  const { token, logout } = useAuth();

  return (
    <header className="border-b h-14 flex items-center justify-between px-4 bg-background shrink-0">
      <Link href="/" className="text-xl font-bold hover:opacity-80 transition-opacity">
        CutinPage
      </Link>

      <div className="flex items-center gap-3">
        {token ? (
          <button
            onClick={logout}
            className="text-sm text-gray-500 hover:text-gray-700 dark:hover:text-gray-300 transition-colors"
          >
            退出登录
          </button>
        ) : (
          <div className="flex gap-2">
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
