import type { ReactNode } from "react";
import Providers from "./providers";
import "@/styles/globals.css";

export const metadata = { title: "Aptly Go", description: "AI-native adaptive learning" };

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body className="bg-gray-950 text-gray-100 antialiased">
        <Providers>
          {children}
        </Providers>
      </body>
    </html>
  );
}
