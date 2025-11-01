import Link from 'next/link';
import { listKnowledge } from '@/actions/knowledge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import KnowledgeListClient from './_components/KnowledgeListClient';
import type { KnowledgeWithFormattedDate } from '@/types';

interface KnowledgePageProps {
  searchParams: Promise<{ page?: string }>;
}

export default async function KnowledgePage({ searchParams }: KnowledgePageProps) {
  const params = await searchParams;
  const currentPage = Number(params.page) || 1;
  const itemsPerPage = 30;

  const result = await listKnowledge(undefined, currentPage, itemsPerPage);

  if (!result.success) {
    return (
      <div className="min-h-screen bg-gray-50">
        <header className="bg-white border-b">
          <div className="container mx-auto px-4 py-4 flex items-center justify-between">
            <div className="flex items-center gap-4">
              <Link href="/">
                <Button variant="outline">← 戻る</Button>
              </Link>
              <h1 className="text-2xl font-bold">Knowledge</h1>
            </div>
          </div>
        </header>
        <main className="container mx-auto px-4 py-8">
          <Card>
            <CardContent className="py-8 text-center text-red-600">
              エラーが発生しました: {result.error}
            </CardContent>
          </Card>
        </main>
      </div>
    );
  }

  // Format dates on the server to avoid hydration mismatch
  const knowledgeList: KnowledgeWithFormattedDate[] = (result.data.items || []).map((knowledge) => ({
    ...knowledge,
    formattedCreatedAt: new Date(knowledge.createdAt).toLocaleDateString('ja-JP'),
  }));
  const total = result.data.total || 0;
  const totalPages = Math.ceil(total / itemsPerPage);

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white border-b">
        <div className="container mx-auto px-4 py-4 flex items-center justify-between">
          <div className="flex items-center gap-4">
            <Link href="/">
              <Button variant="outline">← 戻る</Button>
            </Link>
            <h1 className="text-2xl font-bold">Knowledge</h1>
          </div>
          <Link href="/knowledge/new">
            <Button>+ 新規作成</Button>
          </Link>
        </div>
      </header>

      {/* Main Content */}
      <KnowledgeListClient
        initialKnowledgeList={knowledgeList}
        currentPage={currentPage}
        totalPages={totalPages}
      />
    </div>
  );
}
