'use client';

import { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import type { SessionWithFormattedDate } from '@/types';
import { createSession, deleteSession } from '@/actions/chat';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/card';
import { toast } from 'sonner';

interface HomeClientProps {
  initialSessions: SessionWithFormattedDate[];
}

export default function HomeClient({ initialSessions }: HomeClientProps) {
  const router = useRouter();
  const [sessions, setSessions] = useState<SessionWithFormattedDate[]>(initialSessions);
  const [newChatQuery, setNewChatQuery] = useState('');
  const [creating, setCreating] = useState(false);

  const handleNewChat = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newChatQuery.trim() || creating) return;

    try {
      setCreating(true);
      const result = await createSession(newChatQuery);
      if (result.success) {
        toast.success('チャットを作成しました');
        router.push(`/chat/${result.data.session.id}`);
      } else {
        toast.error('チャットの作成に失敗しました', {
          description: result.error,
        });
      }
    } catch (error) {
      console.error('Failed to create session:', error);
      toast.error('チャットの作成に失敗しました');
    } finally {
      setCreating(false);
    }
  };

  const handleDeleteSession = async (sessionId: string) => {
    if (!confirm('このセッションを削除しますか？')) return;

    try {
      const result = await deleteSession(sessionId);
      if (result.success) {
        toast.success('セッションを削除しました');
        setSessions(sessions.filter(s => s.id !== sessionId));
      } else {
        toast.error('セッションの削除に失敗しました', {
          description: result.error,
        });
      }
    } catch (error) {
      console.error('Failed to delete session:', error);
      toast.error('セッションの削除に失敗しました');
    }
  };

  return (
    <main className="container mx-auto px-4 py-8">
      {/* New Chat Form */}
      <Card className="mb-8">
        <CardHeader>
          <CardTitle>新しいチャットを開始</CardTitle>
          <CardDescription>
            最初のメッセージを入力してチャットを開始してください
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleNewChat} className="flex gap-2">
            <Input
              placeholder="○○について教えてください"
              value={newChatQuery}
              onChange={(e) => setNewChatQuery(e.target.value)}
              disabled={creating}
            />
            <Button type="submit" disabled={!newChatQuery.trim() || creating}>
              {creating ? '作成中...' : 'チャット開始'}
            </Button>
          </form>
        </CardContent>
      </Card>

      {/* Session List */}
      <div>
        <h2 className="text-xl font-bold mb-4">チャット履歴</h2>
        {sessions.length === 0 ? (
          <Card>
            <CardContent className="py-8 text-center text-gray-500">
              チャット履歴がありません
            </CardContent>
          </Card>
        ) : (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {sessions.map((session) => (
              <Card key={session.id} className="hover:shadow-md transition-shadow">
                <CardHeader>
                  <CardTitle className="text-lg line-clamp-1">
                    {session.title}
                  </CardTitle>
                  <CardDescription>
                    {session.formattedUpdatedAt}
                  </CardDescription>
                </CardHeader>
                <CardContent className="flex gap-2">
                  <Link href={`/chat/${session.id}`} className="flex-1">
                    <Button variant="default" className="w-full">
                      開く
                    </Button>
                  </Link>
                  <Button
                    variant="destructive"
                    onClick={() => handleDeleteSession(session.id)}
                  >
                    削除
                  </Button>
                </CardContent>
              </Card>
            ))}
          </div>
        )}
      </div>
    </main>
  );
}
