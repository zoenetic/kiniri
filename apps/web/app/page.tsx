import { Chat } from "@/components/chat";

const harnessBase = process.env.HARNESS_URL ?? "http://localhost:8080";
const chatEndpoint = `${harnessBase.replace(/\/$/, "")}/v1/chat`;

export default function Home() {
  return (
    <main className="mx-auto flex h-screen max-w-3xl flex-col px-4">
      <header className="border-b border-[color:var(--color-border)] py-4">
        <h1 className="text-lg font-semibold">Kiniri</h1>
        <p className="text-xs text-[color:var(--color-muted)]">
          Local personal chat &mdash; via {chatEndpoint}
        </p>
      </header>
      <Chat endpoint={chatEndpoint} />
    </main>
  );
}
