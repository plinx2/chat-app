'use client';

import { useState, useRef, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import type { Session, MessageWithFormattedDate } from '@/types';
import { sendMessage, deleteSession } from '@/actions/chat';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Card } from '@/components/ui/card';
import { toast } from 'sonner';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

interface ChatClientProps {
  session: Session;
  initialMessages: MessageWithFormattedDate[];
}

export default function ChatClient({ session, initialMessages }: ChatClientProps) {
  const router = useRouter();
  const [messages, setMessages] = useState<MessageWithFormattedDate[]>(initialMessages);
  const [inputValue, setInputValue] = useState('');
  const [loading, setLoading] = useState(false);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  const handleSendMessage = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!inputValue.trim() || loading) return;

    const userMessage = inputValue.trim();
    setInputValue('');
    setLoading(true);

    // Add user message immediately
    const now = new Date();
    const tempUserMessage: MessageWithFormattedDate = {
      id: `temp-${Date.now()}`,
      sessionId: session.id,
      role: 'user',
      content: userMessage,
      files: null,
      createdAt: now.toISOString(),
      formattedCreatedAt: now.toLocaleTimeString('ja-JP', {
        hour: '2-digit',
        minute: '2-digit',
      }),
    };
    setMessages((prev) => [...prev, tempUserMessage]);

    try {
      const result = await sendMessage(session.id, userMessage);

      if (result.success) {
        // Remove temp message and add real messages with formatted dates
        // Server returns messages in descending order, reverse to ascending (oldest first)
        setMessages((prev) => {
          const withoutTemp = prev.filter((m) => m.id !== tempUserMessage.id);
          const formattedMessages: MessageWithFormattedDate[] = result.data.messages
            .map((msg) => ({
              ...msg,
              formattedCreatedAt: new Date(msg.createdAt).toLocaleTimeString('ja-JP', {
                hour: '2-digit',
                minute: '2-digit',
              }),
            }))
            .reverse();
          return [...withoutTemp, ...formattedMessages];
        });
      } else {
        toast.error('メッセージの送信に失敗しました', {
          description: result.error,
        });
        // Remove temp message on error
        setMessages((prev) => prev.filter((m) => m.id !== tempUserMessage.id));
      }
    } catch (error) {
      console.error('Failed to send message:', error);
      toast.error('メッセージの送信に失敗しました');
      // Remove temp message on error
      setMessages((prev) => prev.filter((m) => m.id !== tempUserMessage.id));
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteSession = async () => {
    if (!confirm('このセッションを削除しますか？')) return;

    try {
      const result = await deleteSession(session.id);
      if (result.success) {
        toast.success('セッションを削除しました');
        router.push('/');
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
    <>
      {/* Messages */}
      <div className="flex-1 overflow-y-auto p-4 space-y-4 custom-scrollbar">
        {messages.length === 0 ? (
          <div className="flex items-center justify-center h-full">
            <div className="text-center text-gray-500">
              <p className="text-lg">メッセージがありません</p>
            </div>
          </div>
        ) : (
          messages.map((message) => (
            <div
              key={message.id}
              className={`flex ${
                message.role === 'user' ? 'justify-end' : 'justify-start'
              }`}
            >
              <Card
                className={`max-w-[80%] p-4 ${
                  message.role === 'user'
                    ? 'bg-primary-600 text-white'
                    : 'bg-white'
                }`}
              >
                {message.role === 'user' ? (
                  <p className="whitespace-pre-wrap">{message.content}</p>
                ) : (
                  <div className="prose prose-sm max-w-none">
                    <ReactMarkdown remarkPlugins={[remarkGfm]}>
                      {message.content}
                    </ReactMarkdown>
                  </div>
                )}
                <div
                  className={`text-xs mt-2 ${
                    message.role === 'user' ? 'text-primary-100' : 'text-gray-500'
                  }`}
                >
                  {message.formattedCreatedAt}
                </div>
              </Card>
            </div>
          ))
        )}
        {loading && (
          <div className="flex justify-start">
            <Card className="bg-white p-4">
              <div className="flex space-x-2">
                <div className="w-2 h-2 bg-gray-400 rounded-full animate-bounce"></div>
                <div className="w-2 h-2 bg-gray-400 rounded-full animate-bounce delay-100"></div>
                <div className="w-2 h-2 bg-gray-400 rounded-full animate-bounce delay-200"></div>
              </div>
            </Card>
          </div>
        )}
        <div ref={messagesEndRef} />
      </div>

      {/* Input */}
      <div className="border-t bg-white p-4">
        <div className="max-w-4xl mx-auto flex gap-2">
          <form onSubmit={handleSendMessage} className="flex gap-2 flex-1">
            <Input
              type="text"
              value={inputValue}
              onChange={(e) => setInputValue(e.target.value)}
              placeholder="メッセージを入力..."
              disabled={loading}
              className="flex-1"
            />
            <Button type="submit" disabled={!inputValue.trim() || loading}>
              送信
            </Button>
          </form>
          <Button variant="destructive" onClick={handleDeleteSession}>
            削除
          </Button>
        </div>
      </div>
    </>
  );
}
