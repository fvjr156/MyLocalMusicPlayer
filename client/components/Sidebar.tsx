"use client";

import { useState } from "react";
import { useTheme, Theme } from "./ThemeProvider";

interface SidebarProps {
  onRescan: () => void;
  isRescanning: boolean;
  stats: { total_albums: number; total_tracks: number; music_directory: string } | null;
  onGoHome: () => void;
}

const THEMES: { value: Theme; label: string; dot: string }[] = [
  { value: "light", label: "Light", dot: "#f5f5f0" },
  { value: "dark",  label: "Dark",  dot: "#121212" },
  { value: "warm",  label: "Warm",  dot: "#fdf6ee" },
  { value: "slate", label: "Slate", dot: "#0e1118" },
];

export default function Sidebar({ onRescan, isRescanning, stats, onGoHome }: SidebarProps) {
  const { theme, setTheme } = useTheme();
  const [menuOpen, setMenuOpen] = useState(false);

  return (
    <aside
      className="fixed top-0 left-0 h-full w-56 flex flex-col z-40 border-r"
      style={{ background: "var(--surface)", borderColor: "var(--border)" }}
    >
      <div className="px-5 pt-6 pb-4">
        <h1
          className="text-lg font-semibold tracking-tight select-none"
          style={{ color: "var(--text-primary)" }}
        >
          client
        </h1>
      </div>

      <nav className="flex-1 px-3 space-y-1">
        <button
          onClick={onGoHome}
          className="w-full flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-colors text-left"
          style={{ color: "var(--text-secondary)" }}
          onMouseEnter={(e) => (e.currentTarget.style.background = "var(--surface-2)")}
          onMouseLeave={(e) => (e.currentTarget.style.background = "transparent")}
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <rect x="3" y="3" width="7" height="7" rx="1" />
            <rect x="14" y="3" width="7" height="7" rx="1" />
            <rect x="14" y="14" width="7" height="7" rx="1" />
            <rect x="3" y="14" width="7" height="7" rx="1" />
          </svg>
          Albums
        </button>
      </nav>

      {/* Collapsible settings */}
      <div className="px-3 pb-4 border-t pt-3" style={{ borderColor: "var(--border)" }}>
        <button
          onClick={() => setMenuOpen(!menuOpen)}
          className="w-full flex items-center justify-between px-3 py-2 rounded-lg text-sm transition-colors"
          style={{ color: "var(--text-muted)" }}
          onMouseEnter={(e) => (e.currentTarget.style.background = "var(--surface-2)")}
          onMouseLeave={(e) => (e.currentTarget.style.background = "transparent")}
        >
          <span className="flex items-center gap-2">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <circle cx="12" cy="12" r="3" />
              <path d="M19.07 4.93a10 10 0 0 1 0 14.14M4.93 4.93a10 10 0 0 0 0 14.14" />
            </svg>
            Settings
          </span>
          <svg
            width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"
            style={{ transform: menuOpen ? "rotate(180deg)" : "rotate(0deg)", transition: "transform 0.2s ease" }}
          >
            <polyline points="6 9 12 15 18 9" />
          </svg>
        </button>

        {menuOpen && (
          <div className="mt-2 space-y-3 px-1 animate-fade-in">
            {/* Theme */}
            <div>
              <p className="text-xs font-medium mb-2 px-2" style={{ color: "var(--text-muted)" }}>
                Theme
              </p>
              <div className="grid grid-cols-2 gap-1">
                {THEMES.map((t) => (
                  <button
                    key={t.value}
                    onClick={() => setTheme(t.value)}
                    className="flex items-center gap-2 px-2 py-1.5 rounded-md text-xs transition-colors text-left"
                    style={{
                      background: theme === t.value ? "var(--surface-3)" : "transparent",
                      color: theme === t.value ? "var(--text-primary)" : "var(--text-muted)",
                      border: theme === t.value ? "1px solid var(--border)" : "1px solid transparent",
                    }}
                  >
                    <span
                      className="w-3 h-3 rounded-full border flex-shrink-0"
                      style={{ background: t.dot, borderColor: "var(--border)" }}
                    />
                    {t.label}
                  </button>
                ))}
              </div>
            </div>

            {/* Rescan */}
            <div>
              <p className="text-xs font-medium mb-2 px-2" style={{ color: "var(--text-muted)" }}>
                Library
              </p>
              <button
                onClick={onRescan}
                disabled={isRescanning}
                className="w-full px-3 py-2 rounded-lg text-xs font-medium transition-colors disabled:opacity-50"
                style={{
                  background: "var(--surface-2)",
                  color: "var(--text-secondary)",
                  border: "1px solid var(--border)",
                }}
                onMouseEnter={(e) => { if (!isRescanning) e.currentTarget.style.background = "var(--surface-3)"; }}
                onMouseLeave={(e) => { e.currentTarget.style.background = "var(--surface-2)"; }}
              >
                {isRescanning ? "Rescanning..." : "Rescan Library"}
              </button>

              {stats && (
                <div className="mt-2 px-2 space-y-0.5">
                  <p className="text-xs" style={{ color: "var(--text-muted)" }}>
                    {stats.total_albums} albums &middot; {stats.total_tracks} tracks
                  </p>
                  <p
                    className="text-xs truncate"
                    style={{ color: "var(--text-muted)", opacity: 0.7 }}
                    title={stats.music_directory}
                  >
                    {stats.music_directory}
                  </p>
                </div>
              )}
            </div>
          </div>
        )}
      </div>
    </aside>
  );
}
