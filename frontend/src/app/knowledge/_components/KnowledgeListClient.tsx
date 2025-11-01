'use client';

import { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import type { KnowledgeWithFormattedDate } from '@/types';
import { deleteKnowledge } from '@/actions/knowledge';
import { Button } from '@/components/ui/button';
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { toast } from 'sonner';

interface KnowledgeListClientProps {
  initialKnowledgeList: KnowledgeWithFormattedDate[];
  currentPage: number;
  totalPages: number;
}

export default function KnowledgeListClient({
  initialKnowledgeList,
  currentPage,
  totalPages,
}: KnowledgeListClientProps) {
  const router = useRouter();
  const [knowledgeList, setKnowledgeList] = useState<KnowledgeWithFormattedDate[]>(initialKnowledgeList);

  const handleDelete = async (id: string) => {
    if (!confirm('このKnowledgeを削除しますか？')) return;

    try {
      const result = await deleteKnowledge(id);
      if (result.success) {
        toast.success('Knowledgeを削除しました');
        setKnowledgeList(knowledgeList.filter(k => k.id !== id));
      } else {
        toast.error('Knowledgeの削除に失敗しました', {
          description: result.error,
        });
      }
    } catch (error) {
      console.error('Failed to delete knowledge:', error);
      toast.error('Knowledgeの削除に失敗しました');
    }
  };

  return (
    <main className="container mx-auto px-4 py-8">
      {knowledgeList.length === 0 ? (
        <Card>
          <CardContent className="py-8 text-center text-gray-500">
            <p className="text-lg mb-2">Knowledgeが登録されていません</p>
            <p className="text-sm">
              「新規作成」ボタンから最初のKnowledgeを登録してください
            </p>
          </CardContent>
        </Card>
      ) : (
        <>
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {knowledgeList.map((knowledge) => (
              <Card
                key={knowledge.id}
                className="hover:shadow-md transition-shadow cursor-pointer"
                onClick={() => router.push(`/knowledge/${knowledge.id}`)}
              >
                <CardHeader>
                  <CardTitle className="text-lg line-clamp-2">
                    {knowledge.title}
                  </CardTitle>
                  <CardDescription>
                    {knowledge.formattedCreatedAt}
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  {knowledge.tags && knowledge.tags.length > 0 && (
                    <div className="flex flex-wrap gap-2 mb-3">
                      {knowledge.tags.map((tag, idx) => (
                        <Badge key={idx} variant="secondary">
                          {tag}
                        </Badge>
                      ))}
                    </div>
                  )}
                  <div className="flex gap-2">
                    <Link
                      href={`/knowledge/${knowledge.id}`}
                      className="flex-1"
                      onClick={(e) => e.stopPropagation()}
                    >
                      <Button variant="default" size="sm" className="w-full">
                        詳細
                      </Button>
                    </Link>
                    <Button
                      variant="destructive"
                      size="sm"
                      onClick={(e) => {
                        e.stopPropagation();
                        handleDelete(knowledge.id);
                      }}
                    >
                      削除
                    </Button>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>

          {/* Pagination */}
          {totalPages > 1 && (
            <div className="flex items-center justify-center gap-4 mt-6">
              <Link href={`/knowledge?page=${Math.max(1, currentPage - 1)}`}>
                <Button
                  variant="outline"
                  disabled={currentPage === 1}
                >
                  Prev
                </Button>
              </Link>
              <span className="text-gray-700">
                {currentPage} / {totalPages}
              </span>
              <Link href={`/knowledge?page=${Math.min(totalPages, currentPage + 1)}`}>
                <Button
                  variant="outline"
                  disabled={currentPage === totalPages}
                >
                  Next
                </Button>
              </Link>
            </div>
          )}
        </>
      )}
    </main>
  );
}
