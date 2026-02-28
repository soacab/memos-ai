// AI setting types (matches the backend InstanceAISetting).
// Once buf generate is run, these can be replaced with proto-generated types.

export interface AISetting {
  enabled: boolean;
  autoSummaryEnabled: boolean;
  autoTagsEnabled: boolean;
  ragEnabled: boolean;
  provider: "OPENAI" | "ANTHROPIC" | "LOCAL" | "";
  apiKey: string;
  apiEndpoint: string;
  chatModel: string;
  embeddingModel: string;
  embeddingDimensions: number;
  maxContextMemos: number;
}

export interface ChatMessage {
  role: "user" | "assistant";
  content: string;
}

export interface SourceReference {
  name: string;
  snippet: string;
  score: number;
}

export interface ChatResponse {
  answer: string;
  sources: SourceReference[];
}

export interface RegenerateResponse {
  summary: string;
  suggestedTags: string[];
}

export function getDefaultAISetting(): AISetting {
  return {
    enabled: false,
    autoSummaryEnabled: false,
    autoTagsEnabled: false,
    ragEnabled: false,
    provider: "",
    apiKey: "",
    apiEndpoint: "",
    chatModel: "",
    embeddingModel: "",
    embeddingDimensions: 1536,
    maxContextMemos: 5,
  };
}

const AI_SETTING_NAME = "instance/settings/AI";

export async function fetchAISetting(): Promise<AISetting> {
  const resp = await fetch(`/api/v1/${AI_SETTING_NAME}`, {
    credentials: "include",
  });
  if (!resp.ok) {
    return getDefaultAISetting();
  }
  const data = await resp.json();
  return data?.aiSetting || data?.value?.aiSetting || getDefaultAISetting();
}

export async function updateAISetting(setting: AISetting): Promise<void> {
  const resp = await fetch(`/api/v1/${AI_SETTING_NAME}`, {
    method: "PATCH",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      setting: {
        name: AI_SETTING_NAME,
        aiSetting: setting,
      },
    }),
  });
  if (!resp.ok) {
    const err = await resp.text();
    throw new Error(err);
  }
}

export async function chatWithAI(message: string, history: ChatMessage[]): Promise<ChatResponse> {
  const resp = await fetch("/api/v1/ai/chat", {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ message, history }),
  });
  if (!resp.ok) {
    const err = await resp.text();
    throw new Error(err);
  }
  return resp.json();
}

export async function regenerateMemoAI(memoName: string): Promise<RegenerateResponse> {
  const resp = await fetch(`/api/v1/${memoName}/ai:regenerate`, {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
  });
  if (!resp.ok) {
    const err = await resp.text();
    throw new Error(err);
  }
  return resp.json();
}
