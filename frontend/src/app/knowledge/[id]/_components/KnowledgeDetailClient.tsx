'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import type { Knowledge } from '@/types';
import { updateKnowledge, deleteKnowledge } from '@/actions/knowledge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { toast } from 'sonner';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

type Mode = 'view' | 'edit';

interface KnowledgeDetailClientProps {
  knowledge: Knowledge;
}

export default function KnowledgeDetailClient({ knowledge }: KnowledgeDetailClientProps) {
  const router = useRouter();
  const [mode, setMode] = useState<Mode>('view');
  const [title, setTitle] = useState(knowledge.title);
  const [content, setContent] = useState(knowledge.content);
  const [tags, setTags] = useState<string[]>(knowledge.tags || []);
  const [tagInput, setTagInput] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const handleAddTag = () => {
    const trimmed = tagInput.trim();
    if (trimmed && !tags.includes(trimmed)) {
      setTags([...tags, trimmed]);
      setTagInput('');
    }
  };

  const handleRemoveTag = (tagToRemove: string) => {
    setTags(tags.filter((t) => t !== tagToRemove));
  };

  const handleUpdate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim() || !content.trim()) return;

    setSubmitting(true);
    try {
      const result = await updateKnowledge(
        knowledge.id,
        title,
        content,
        tags.length > 0 ? tags : null
      );
      if (result.success) {
        toast.success('Knowledgeを更新しました');
        setMode('view');
        router.refresh();
      } else {
        toast.error('Knowledgeの更新に失敗しました', {
          description: result.error,
        });
      }
    } catch (error) {
      console.error('Failed to update knowledge:', error);
      toast.error('Knowledgeの更新に失敗しました');
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async () => {
    if (!confirm('このKnowledgeを削除しますか？')) return;

    try {
      const result = await deleteKnowledge(knowledge.id);
      if (result.success) {
        toast.success('Knowledgeを削除しました');
        router.push('/knowledge');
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

  // 詳細表示モード
  if (mode === 'view') {
    return (
      <main className="container mx-auto px-4 py-8 max-w-4xl">
        <Card>
          <CardHeader>
            <div className="flex items-start justify-between">
              <div className="flex-1">
                <CardTitle className="text-2xl">{knowledge.title}</CardTitle>
                <CardDescription>
                  作成日: {new Date(knowledge.createdAt).toLocaleString('ja-JP')}
                </CardDescription>
              </div>
              <div className="flex gap-2">
                <Button variant="outline" onClick={() => setMode('edit')}>
                  編集
                </Button>
                <Button variant="destructive" onClick={handleDelete}>
                  削除
                </Button>
              </div>
            </div>
          </CardHeader>
          <CardContent>
            {knowledge.tags && knowledge.tags.length > 0 && (
              <div className="flex flex-wrap gap-2 mb-6">
                {knowledge.tags.map((tag, idx) => (
                  <Badge key={idx} variant="secondary">
                    {tag}
                  </Badge>
                ))}
              </div>
            )}

            <div className="prose prose-lg max-w-none">
              <ReactMarkdown remarkPlugins={[remarkGfm]}>
                {knowledge.content}
              </ReactMarkdown>
            </div>
          </CardContent>
        </Card>
      </main>
    );
  }

  // 編集モード
  return (
    <main className="container mx-auto px-4 py-8 max-w-4xl">
      <Card>
        <CardHeader>
          <CardTitle>Knowledgeを編集</CardTitle>
          <CardDescription>
            タイトル、内容、タグを編集してKnowledgeを更新してください
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleUpdate} className="space-y-6">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Title <span className="text-red-500">*</span>
              </label>
              <Input
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="{Title}"
                required
              />
            </div>

            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Contents <span className="text-red-500">*</span>
              </label>
              <Textarea
                value={content}
                onChange={(e) => setContent(e.target.value)}
                placeholder="# ABC&#10;Knowledge Contents.....&#10;&#10;# Foo&#10;fugafuga&#10;&#10;# Hoge&#10;hogehoge"
                required
                rows={12}
                className="font-mono"
              />
              <p className="text-xs text-gray-500 mt-1">
                Markdown形式で入力できます
              </p>
            </div>

            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Tag
              </label>
              <div className="flex gap-2 mb-2">
                <Input
                  type="text"
                  value={tagInput}
                  onChange={(e) => setTagInput(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      e.preventDefault();
                      handleAddTag();
                    }
                  }}
                  placeholder="fronte|"
                />
                <Button type="button" variant="secondary" onClick={handleAddTag}>
                  追加
                </Button>
              </div>
              {tags.length > 0 && (
                <div className="flex flex-wrap gap-2">
                  {tags.map((tag, idx) => (
                    <Badge key={idx} variant="secondary" className="cursor-pointer">
                      {tag}
                      <button
                        type="button"
                        onClick={() => handleRemoveTag(tag)}
                        className="ml-2 hover:text-red-600"
                      >
                        ×
                      </button>
                    </Badge>
                  ))}
                </div>
              )}
            </div>

            <div className="flex justify-between pt-4">
              <Button
                type="button"
                variant="outline"
                onClick={() => setMode('view')}
              >
                キャンセル
              </Button>
              <Button type="submit" disabled={submitting}>
                {submitting ? '保存中...' : '更新'}
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>
    </main>
  );
}
