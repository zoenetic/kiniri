"use client";

import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { Prism as SyntaxHighlighter } from "react-syntax-highlighter";
import { vscDarkPlus } from "react-syntax-highlighter/dist/esm/styles/prism";

export function Markdown({ text }: { text: string }) {
  return (
    <ReactMarkdown
      remarkPlugins={[remarkGfm]}
      components={{
        code(props) {
          const { children, className, node, ...rest } = props as {
            children?: React.ReactNode;
            className?: string;
            node?: unknown;
          };
          const match = /language-(\w+)/.exec(className ?? "");
          const isBlock =
            (typeof children === "string" && children.includes("\n")) || !!match;
          if (!isBlock) {
            return (
              <code className={className} {...rest}>
                {children}
              </code>
            );
          }
          return (
            <SyntaxHighlighter
              language={match?.[1] ?? "text"}
              style={vscDarkPlus as never}
              PreTag="div"
              customStyle={{
                margin: 0,
                background: "transparent",
                fontSize: "0.85rem",
              }}
            >
              {String(children).replace(/\n$/, "")}
            </SyntaxHighlighter>
          );
        },
      }}
    >
      {text}
    </ReactMarkdown>
  );
}
