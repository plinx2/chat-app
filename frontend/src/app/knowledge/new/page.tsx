import Link from 'next/link';
import { Button } from '@/components/ui/button';
import KnowledgeNewClient from './_components/KnowledgeNewClient';

export default function NewKnowledgePage() {
  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white border-b">
        <div className="container mx-auto px-4 py-4 flex items-center justify-between">
          <div className="flex items-center gap-4">
            <Link href="/knowledge">
              <Button variant="outline">← 戻る</Button>
            </Link>
            <h1 className="text-2xl font-bold">Knowledge作成</h1>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <KnowledgeNewClient />
    </div>
  );
}
