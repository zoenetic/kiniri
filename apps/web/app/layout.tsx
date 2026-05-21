import "./globals.css";
import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Kiniri",
  description: "Personal AI chat",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" className="dark">
      <body className="min-h-screen antialiased">{children}</body>
    </html>
  );
}
