import { RefreshCwIcon, SparklesIcon, TagIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "react-hot-toast";
import { regenerateMemoAI } from "@/api/ai";

interface Props {
  aiSummary?: string;
  aiSuggestedTags?: string[];
  memoName: string;
  readonly?: boolean;
}

const MemoAISummary = ({ aiSummary, aiSuggestedTags, memoName, readonly }: Props) => {
  const [summary, setSummary] = useState(aiSummary || "");
  const [tags, setTags] = useState(aiSuggestedTags || []);
  const [regenerating, setRegenerating] = useState(false);

  if (!summary && (!tags || tags.length === 0)) return null;

  const handleRegenerate = async () => {
    if (regenerating || readonly) return;
    setRegenerating(true);
    try {
      const resp = await regenerateMemoAI(memoName);
      setSummary(resp.summary);
      setTags(resp.suggestedTags || []);
      toast.success("AI content regenerated");
    } catch (err: unknown) {
      toast.error(String(err));
    } finally {
      setRegenerating(false);
    }
  };

  return (
    <div className="w-full bg-accent/30 rounded-lg p-3 text-sm space-y-2">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-1.5 text-xs text-muted-foreground font-medium">
          <SparklesIcon className="w-3.5 h-3.5" />
          <span>AI Summary</span>
        </div>
        {!readonly && (
          <button
            type="button"
            onClick={handleRegenerate}
            disabled={regenerating}
            className="text-xs text-muted-foreground hover:text-foreground transition-colors"
          >
            <RefreshCwIcon className={`w-3.5 h-3.5 ${regenerating ? "animate-spin" : ""}`} />
          </button>
        )}
      </div>
      {summary && <p className="text-muted-foreground leading-relaxed">{summary}</p>}
      {tags.length > 0 && (
        <div className="flex flex-wrap gap-1.5">
          {tags.map((tag) => (
            <span key={tag} className="inline-flex items-center gap-1 text-xs bg-accent px-2 py-0.5 rounded-full text-muted-foreground">
              <TagIcon className="w-3 h-3" />
              {tag}
            </span>
          ))}
        </div>
      )}
    </div>
  );
};

export default MemoAISummary;
