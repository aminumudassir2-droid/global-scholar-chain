import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Global Scholar Chain — Trust in Knowledge",
  description:
    "A global platform for transparent scholar credential verification and sustainable educational opportunities.",
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
