import Link from 'next/link';
import { notFound } from 'next/navigation';
import { getSession, getMessages } from '@/actions/chat';
import { Button } from '@/components/ui/button';
import ChatClient from './_components/ChatClient';
import type { MessageWithFormattedDate } from '@/types';

interface ChatPageProps {
  params: Promise<{ id: string }>;
}

export default async function ChatPage({ params }: ChatPageProps) {
  const { id } = await params;

  const [sessionResult, messagesResult] = await Promise.all([
    getSession(id),
    getMessages(id),
  ]);

  if (!sessionResult.success) {
    notFound();
  }

  const session = sessionResult.data.session;

  // Format dates on the server to avoid hydration mismatch
  // Reverse the order: server returns descending (newest first), but we want ascending (oldest first)
  const messages: MessageWithFormattedDate[] = (messagesResult.success ? messagesResult.data.items : [])
    .map((message) => ({
      ...message,
      formattedCreatedAt: new Date(message.createdAt).toLocaleTimeString('ja-JP', {
        hour: '2-digit',
        minute: '2-digit',
      }),
    }))
    .reverse();

  return (
    <div className="flex flex-col h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white border-b px-4 py-3 flex items-center justify-between">
        <div className="flex items-center gap-4">
          <Link href="/">
            <Button variant="outline" size="sm">← 戻る</Button>
          </Link>
          <h1 className="text-xl font-bold">{session.title}</h1>
        </div>
        <div className="flex gap-2">
          <Link href="/knowledge">
            <Button variant="outline" size="sm">📚 Knowledge</Button>
          </Link>
        </div>
      </header>

      {/* Chat Content */}
      <ChatClient session={session} initialMessages={messages} />
    </div>
  );
}
