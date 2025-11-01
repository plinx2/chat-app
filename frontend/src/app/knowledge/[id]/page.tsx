import Link from 'next/link';
import { notFound } from 'next/navigation';
import { getKnowledge } from '@/actions/knowledge';
import { Button } from '@/components/ui/button';
import KnowledgeDetailClient from './_components/KnowledgeDetailClient';

interface KnowledgeDetailPageProps {
  params: Promise<{ id: string }>;
}

export default async function KnowledgeDetailPage({ params }: KnowledgeDetailPageProps) {
  const { id } = await params;

  const result = await getKnowledge(id);

  if (!result.success) {
    notFound();
  }

  const knowledge = result.data.knowledge;

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white border-b">
        <div className="container mx-auto px-4 py-4 flex items-center justify-between">
          <div className="flex items-center gap-4">
            <Link href="/knowledge">
              <Button variant="outline">← 戻る</Button>
            </Link>
            <h1 className="text-2xl font-bold">Knowledge</h1>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <KnowledgeDetailClient knowledge={knowledge} />
    </div>
  );
}
