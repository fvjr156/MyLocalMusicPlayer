"use client";

import { useState } from "react";
import { useTheme, Theme } from "./ThemeProvider";

interface MobileNavProps {
  onRescan: () => void;
  isRescanning: boolean;
  onGoHome: () => void;
  stats: { total_albums: number; total_tracks: number } | null;
}

const THEMES: { value: Theme; label: string }[] = [
  { value: "light", label: "Light" },
  { value: "dark", label: "Dark" },
  { value: "warm", label: "Warm" },
  { value: "slate", label: "Slate" },
];

export default function MobileNav({ onRescan, isRescanning, onGoHome, stats }: MobileNavProps) {
  const { theme, setTheme } = useTheme();
  const [open, setOpen] = useState(false);

  return (
    <>
      <header
        className="fixed top-0 left-0 right-0 z-40 flex items-center justify-between px-4 h-14 border-b"
        style={{ background: "var(--surface)", borderColor: "var(--border)" }}
      >
        <button
          onClick={onGoHome}
          className="text-base font-semibold"
          style={{ color: "var(--text-primary)" }}
        >
          client
        </button>
        <button
          onClick={() => setOpen(!open)}
          className="p-2 rounded-lg"
          style={{ color: "var(--text-secondary)" }}
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            {open ? (
              <>
                <line x1="18" y1="6" x2="6" y2="18" />
                <line x1="6" y1="6" x2="18" y2="18" />
              </>
            ) : (
              <>
                <line x1="4" y1="6" x2="20" y2="6" />
                <line x1="4" y1="12" x2="20" y2="12" />
                <line x1="4" y1="18" x2="20" y2="18" />
              </>
            )}
          </svg>
        </button>
      </header>

      {open && (
        <div
          className="fixed inset-0 z-30 pt-14"
          style={{ background: "rgba(0,0,0,0.4)" }}
          onClick={() => setOpen(false)}
        >
          <div
            className="absolute top-14 right-0 w-64 p-4 shadow-xl animate-slide-up space-y-4"
            style={{ background: "var(--surface)" }}
            onClick={(e) => e.stopPropagation()}
          >
            <div>
              <p className="text-xs font-medium mb-2" style={{ color: "var(--text-muted)" }}>Theme</p>
              <div className="grid grid-cols-2 gap-1.5">
                {THEMES.map((t) => (
                  <button
                    key={t.value}
                    onClick={() => { setTheme(t.value); setOpen(false); }}
                    className="px-3 py-2 rounded-lg text-sm transition-colors"
                    style={{
                      background: theme === t.value ? "var(--accent)" : "var(--surface-2)",
                      color: theme === t.value ? "#fff" : "var(--text-secondary)",
                    }}
                  >
                    {t.label}
                  </button>
                ))}
              </div>
            </div>

            <div>
              <p className="text-xs font-medium mb-2" style={{ color: "var(--text-muted)" }}>Library</p>
              <button
                onClick={() => { onRescan(); setOpen(false); }}
                disabled={isRescanning}
                className="w-full px-3 py-2 rounded-lg text-sm transition-colors disabled:opacity-50"
                style={{ background: "var(--surface-2)", color: "var(--text-secondary)" }}
              >
                {isRescanning ? "Rescanning..." : "Rescan Library"}
              </button>
              {stats && (
                <p className="text-xs mt-1.5" style={{ color: "var(--text-muted)" }}>
                  {stats.total_albums} albums &middot; {stats.total_tracks} tracks
                </p>
              )}
            </div>
          </div>
        </div>
      )}
    </>
  );
}
