"use client";

import { albumArtUrl, AlbumSummary } from "@/lib/api";

interface AlbumsViewProps {
  albums: AlbumSummary[];
  onSelect: (hash: string) => void;
  loading: boolean;
  error: string | null;
}

export default function AlbumsView({ albums, onSelect, loading, error }: AlbumsViewProps) {
  if (loading) {
    return (
      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4 p-4 md:p-6">
        {Array.from({ length: 12 }).map((_, i) => (
          <div key={i} className="space-y-2">
            <div
              className="w-full aspect-square rounded-lg animate-pulse"
              style={{ background: "var(--surface-3)" }}
            />
            <div className="h-3 rounded animate-pulse" style={{ background: "var(--surface-3)", width: "80%" }} />
            <div className="h-3 rounded animate-pulse" style={{ background: "var(--surface-3)", width: "60%" }} />
          </div>
        ))}
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex flex-col items-center justify-center h-64 gap-3 p-8">
        <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" style={{ color: "var(--text-muted)", opacity: 0.5 }}>
          <circle cx="12" cy="12" r="10" />
          <line x1="12" y1="8" x2="12" y2="12" />
          <line x1="12" y1="16" x2="12.01" y2="16" />
        </svg>
        <p className="text-sm text-center" style={{ color: "var(--text-muted)" }}>{error}</p>
      </div>
    );
  }

  if (!albums.length) {
    return (
      <div className="flex flex-col items-center justify-center h-64 gap-3 p-8">
        <p className="text-sm" style={{ color: "var(--text-muted)" }}>No albums found. Try rescanning your library.</p>
      </div>
    );
  }

  return (
    <div>
      <div className="px-4 pt-5 pb-3 md:px-6">
        <h2 className="text-xl font-semibold" style={{ color: "var(--text-primary)" }}>
          Albums
        </h2>
        <p className="text-sm mt-0.5" style={{ color: "var(--text-muted)" }}>
          {albums.length} {albums.length === 1 ? "album" : "albums"}
        </p>
      </div>

      <div className="album-grid grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4 px-4 pb-4 md:px-6 md:pb-6">
        {albums.map((album) => (
          <button
            key={album.hash}
            onClick={() => onSelect(album.hash)}
            className="group text-left rounded-xl p-3 transition-colors"
            style={{ background: "var(--surface)" }}
            onMouseEnter={(e) => (e.currentTarget.style.background = "var(--surface-2)")}
            onMouseLeave={(e) => (e.currentTarget.style.background = "var(--surface)")}
          >
            <div className="relative w-full aspect-square mb-3 overflow-hidden rounded-lg">
              <img
                src={albumArtUrl(album["album-art-thumbnail"])}
                alt={album.name}
                className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-105"
                loading="lazy"
                onError={(e) => {
                  const el = e.target as HTMLImageElement;
                  el.style.display = "none";
                  el.parentElement!.style.background = "var(--surface-3)";
                }}
              />
            </div>
            <p
              className="text-sm font-medium leading-tight truncate"
              style={{ color: "var(--text-primary)" }}
            >
              {album.name}
            </p>
            <p
              className="text-xs mt-0.5 truncate"
              style={{ color: "var(--text-muted)" }}
            >
              {album.artist}
            </p>
          </button>
        ))}
      </div>
    </div>
  );
}
