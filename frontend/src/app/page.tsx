import Link from 'next/link';
import { listSessions } from '@/actions/chat';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import HomeClient from './_components/HomeClient';
import type { SessionWithFormattedDate } from '@/types';

export default async function Home() {
  const result = await listSessions();

  if (!result.success) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <Card>
          <CardContent className="py-8">
            <p className="text-red-600">エラーが発生しました: {result.error}</p>
          </CardContent>
        </Card>
      </div>
    );
  }

  // Format dates on the server to avoid hydration mismatch
  const sessions: SessionWithFormattedDate[] = (result.data.items || []).map((session) => ({
    ...session,
    formattedUpdatedAt: new Date(session.updatedAt).toLocaleString('ja-JP'),
  }));

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white border-b">
        <div className="container mx-auto px-4 py-4 flex items-center justify-between">
          <h1 className="text-2xl font-bold">AI Chat</h1>
          <Link href="/knowledge">
            <Button variant="outline">📚 Knowledge</Button>
          </Link>
        </div>
      </header>

      {/* Main Content */}
      <HomeClient initialSessions={sessions} />
    </div>
  );
}
