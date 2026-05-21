"use client";

import { useChat } from "@ai-sdk/react";
import { DefaultChatTransport } from "ai";
import { useEffect, useRef, useState } from "react";
import { Markdown } from "./markdown";

type ChatProps = {
  endpoint: string;
};

export function Chat({ endpoint }: ChatProps) {
  const { messages, sendMessage, status, error } = useChat({
    transport: new DefaultChatTransport({ api: endpoint }),
  });
  const [input, setInput] = useState("");
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  const onSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const text = input.trim();
    if (!text || status === "submitted" || status === "streaming") return;
    sendMessage({ text });
    setInput("");
  };

  const busy = status === "submitted" || status === "streaming";

  return (
    <>
      <section className="flex-1 overflow-y-auto py-6">
        {messages.length === 0 ? (
          <EmptyState />
        ) : (
          <ul className="flex flex-col gap-4">
            {messages.map((m) => (
              <Message key={m.id} role={m.role} parts={m.parts} />
            ))}
          </ul>
        )}
        {error ? (
          <p className="mt-4 rounded bg-red-950/40 px-3 py-2 text-sm text-red-300">
            {error.message}
          </p>
        ) : null}
        <div ref={bottomRef} />
      </section>

      <form
        onSubmit={onSubmit}
        className="sticky bottom-0 border-t border-[color:var(--color-border)] bg-[color:var(--color-bg)] py-4"
      >
        <div className="flex items-end gap-2">
          <textarea
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                onSubmit(e);
              }
            }}
            placeholder="Send a message…"
            rows={1}
            className="max-h-40 min-h-[44px] flex-1 resize-none rounded-lg border border-[color:var(--color-border)] bg-[color:var(--color-bg-elevated)] px-3 py-2 text-sm focus:border-[color:var(--color-accent)] focus:outline-none"
          />
          <button
            type="submit"
            disabled={busy || input.trim().length === 0}
            className="rounded-lg bg-[color:var(--color-accent)] px-4 py-2 text-sm font-medium text-white transition-opacity disabled:opacity-40"
          >
            {busy ? "…" : "Send"}
          </button>
        </div>
      </form>
    </>
  );
}

function EmptyState() {
  return (
    <div className="flex h-full flex-col items-center justify-center text-center text-sm text-[color:var(--color-muted)]">
      <p>Start a conversation.</p>
      <p className="mt-1 text-xs">Streamed through the local harness.</p>
    </div>
  );
}

type MessagePart = { type: string; text?: string };

function Message({
  role,
  parts,
}: {
  role: string;
  parts: ReadonlyArray<MessagePart>;
}) {
  const isUser = role === "user";
  return (
    <li
      className={
        "rounded-lg px-4 py-3 " +
        (isUser
          ? "ml-12 bg-[color:var(--color-bg-elevated)]"
          : "mr-12 border border-[color:var(--color-border)]")
      }
    >
      <div className="mb-1 text-[10px] uppercase tracking-wide text-[color:var(--color-muted)]">
        {role}
      </div>
      <div className="markdown text-sm leading-relaxed">
        {parts.map((p, i) => {
          if (p.type === "text") {
            return <Markdown key={i} text={p.text ?? ""} />;
          }
          return null;
        })}
      </div>
    </li>
  );
}
