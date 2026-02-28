import { isEqual } from "lodash-es";
import { useEffect, useMemo, useState } from "react";
import { toast } from "react-hot-toast";
import { AISetting, fetchAISetting, getDefaultAISetting, updateAISetting } from "@/api/ai";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { useTranslate } from "@/utils/i18n";
import SettingGroup from "./SettingGroup";
import SettingRow from "./SettingRow";
import SettingSection from "./SettingSection";

const AISection = () => {
  const t = useTranslate();
  const [originalSetting, setOriginalSetting] = useState<AISetting>(getDefaultAISetting());
  const [setting, setSetting] = useState<AISetting>(getDefaultAISetting());
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchAISetting().then((s) => {
      setOriginalSetting(s);
      setSetting(s);
      setLoading(false);
    });
  }, []);

  const allowSave = useMemo(() => !isEqual(originalSetting, setting), [originalSetting, setting]);

  const update = (patch: Partial<AISetting>) => setSetting((prev) => ({ ...prev, ...patch }));

  const handleSave = async () => {
    try {
      await updateAISetting(setting);
      setOriginalSetting(setting);
      toast.success("Updated");
    } catch (error: unknown) {
      toast.error(String(error));
    }
  };

  if (loading) return null;
  return (
    <SettingSection>
      <SettingGroup title="AI Integration">
        <SettingRow label="Enable AI" description="Enable AI-powered features like auto-summary, tags, and RAG chat">
          <Switch checked={setting.enabled} onCheckedChange={(checked) => update({ enabled: checked })} />
        </SettingRow>

        <SettingRow label="Provider">
          <Select value={setting.provider || "none"} onValueChange={(v) => update({ provider: v === "none" ? "" : (v as AISetting["provider"]) })}>
            <SelectTrigger className="w-40">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="none">Select...</SelectItem>
              <SelectItem value="OPENAI">OpenAI</SelectItem>
              <SelectItem value="ANTHROPIC">Anthropic</SelectItem>
              <SelectItem value="LOCAL">Local (Ollama)</SelectItem>
            </SelectContent>
          </Select>
        </SettingRow>

        <SettingRow label="API Key">
          <Input className="w-64" type="password" value={setting.apiKey} onChange={(e) => update({ apiKey: e.target.value })} placeholder="sk-..." />
        </SettingRow>

        <SettingRow label="API Endpoint" description="Custom endpoint URL (optional)">
          <Input className="w-64" value={setting.apiEndpoint} onChange={(e) => update({ apiEndpoint: e.target.value })} placeholder="https://api.openai.com" />
        </SettingRow>

        <SettingRow label="Chat Model">
          <Input className="w-48" value={setting.chatModel} onChange={(e) => update({ chatModel: e.target.value })} placeholder="gpt-4o-mini" />
        </SettingRow>

        <SettingRow label="Embedding Model">
          <Input className="w-48" value={setting.embeddingModel} onChange={(e) => update({ embeddingModel: e.target.value })} placeholder="text-embedding-3-small" />
        </SettingRow>
      </SettingGroup>
      <SettingGroup title="Features" showSeparator>
        <SettingRow label="Auto Summary" description="Automatically generate summaries when memos are created or updated">
          <Switch checked={setting.autoSummaryEnabled} onCheckedChange={(checked) => update({ autoSummaryEnabled: checked })} />
        </SettingRow>

        <SettingRow label="Auto Tags" description="Automatically suggest tags for new memos">
          <Switch checked={setting.autoTagsEnabled} onCheckedChange={(checked) => update({ autoTagsEnabled: checked })} />
        </SettingRow>

        <SettingRow label="RAG Chat" description="Enable AI chat that answers questions based on your memos">
          <Switch checked={setting.ragEnabled} onCheckedChange={(checked) => update({ ragEnabled: checked })} />
        </SettingRow>

        <SettingRow label="Max Context Memos" description="Maximum number of memos used as context for RAG chat">
          <Input
            className="w-24 font-mono"
            type="number"
            value={String(setting.maxContextMemos)}
            onChange={(e) => update({ maxContextMemos: parseInt(e.target.value) || 5 })}
          />
        </SettingRow>
      </SettingGroup>

      <div className="w-full flex justify-end">
        <Button disabled={!allowSave} onClick={handleSave}>
          {t("common.save")}
        </Button>
      </div>
    </SettingSection>
  );
};

export default AISection;
