/**
 * Wire types shared between the Next.js web app and the Go harness.
 *
 * The web app talks to the harness in the Vercel AI SDK UI Message format. The
 * harness responds with the Vercel AI SDK UI Message Stream protocol. Keeping
 * these definitions co-located prevents drift if either side changes the
 * envelope.
 */

export type UITextPart = {
  type: "text";
  text: string;
};

export type UIPart = UITextPart | { type: string; [key: string]: unknown };

export type UIMessageRole = "user" | "assistant" | "system";

export type UIMessage = {
  id: string;
  role: UIMessageRole;
  parts: UIPart[];
};

export type ChatRequestBody = {
  id?: string;
  messages: UIMessage[];
  trigger?: string;
};

export type UIStreamEvent =
  | { type: "start"; messageId: string }
  | { type: "start-step" }
  | { type: "text-start"; id: string }
  | { type: "text-delta"; id: string; delta: string }
  | { type: "text-end"; id: string }
  | { type: "finish-step" }
  | { type: "finish" }
  | { type: "error"; errorText: string };
