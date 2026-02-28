import { ArrowUpIcon, SparklesIcon } from "lucide-react";
import { useCallback, useRef, useState } from "react";
import { chatWithAI, type ChatMessage, type SourceReference } from "@/api/ai";
import MobileHeader from "@/components/MobileHeader";
import { Button } from "@/components/ui/button";
import useMediaQuery from "@/hooks/useMediaQuery";

const AIChat = () => {
  const sm = useMediaQuery("sm");
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [sources, setSources] = useState<SourceReference[]>([]);
  const [input, setInput] = useState("");
  const [loading, setLoading] = useState(false);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  const scrollToBottom = useCallback(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }, []);

  const handleSend = async () => {
    const trimmed = input.trim();
    if (!trimmed || loading) return;

    const userMsg: ChatMessage = { role: "user", content: trimmed };
    const newHistory = [...messages, userMsg];
    setMessages(newHistory);
    setInput("");
    setLoading(true);
    setSources([]);

    try {
      const resp = await chatWithAI(trimmed, messages);
      setMessages([...newHistory, { role: "assistant", content: resp.answer }]);
      setSources(resp.sources || []);
    } catch (err: unknown) {
      setMessages([...newHistory, { role: "assistant", content: `Error: ${err}` }]);
    } finally {
      setLoading(false);
      setTimeout(scrollToBottom, 100);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };
  return (
    <section className="@container w-full max-w-4xl min-h-full flex flex-col sm:pt-3 md:pt-6 pb-8">
      {!sm && <MobileHeader />}
      <div className="w-full px-4 sm:px-6 flex flex-col flex-1">
        <div className="flex items-center gap-2 mb-4">
          <SparklesIcon className="w-5 h-5 text-primary" />
          <h2 className="text-lg font-semibold">AI Chat</h2>
        </div>

        <div className="flex-1 overflow-y-auto space-y-4 mb-4 min-h-0">
          {messages.length === 0 && (
            <div className="text-center text-muted-foreground py-12">
              <SparklesIcon className="w-10 h-10 mx-auto mb-3 opacity-40" />
              <p>Ask anything about your memos</p>
            </div>
          )}
          {messages.map((msg, i) => (
            <div key={i} className={`flex ${msg.role === "user" ? "justify-end" : "justify-start"}`}>
              <div
                className={`max-w-[80%] rounded-xl px-4 py-2.5 text-sm whitespace-pre-wrap ${
                  msg.role === "user" ? "bg-primary text-primary-foreground" : "bg-accent text-accent-foreground"
                }`}
              >
                {msg.content}
              </div>
            </div>
          ))}
          {loading && (
            <div className="flex justify-start">
              <div className="bg-accent text-accent-foreground rounded-xl px-4 py-2.5 text-sm animate-pulse">Thinking...</div>
            </div>
          )}
          <div ref={messagesEndRef} />
        </div>

        {sources.length > 0 && (
          <div className="mb-3 flex flex-wrap gap-2">
            {sources.map((src, i) => (
              <a
                key={i}
                href={`/${src.name}`}
                className="text-xs bg-muted px-2 py-1 rounded-md hover:bg-accent transition-colors"
                title={src.snippet}
              >
                {src.name} ({(src.score * 100).toFixed(0)}%)
              </a>
            ))}
          </div>
        )}

        <div className="flex gap-2 items-end border border-border rounded-xl p-2 bg-background">
          <textarea
            className="flex-1 resize-none bg-transparent outline-none text-sm min-h-[40px] max-h-[120px] py-1 px-2"
            placeholder="Ask about your memos..."
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            rows={1}
          />
          <Button size="icon" variant="ghost" onClick={handleSend} disabled={!input.trim() || loading}>
            <ArrowUpIcon className="w-4 h-4" />
          </Button>
        </div>
      </div>
    </section>
  );
};

export default AIChat;
