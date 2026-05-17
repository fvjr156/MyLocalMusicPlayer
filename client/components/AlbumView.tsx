"use client";

import { useEffect, useState } from "react";
import { fetchAlbum, albumArtUrl, sortedTracks, Album, Track } from "@/lib/api";
import { usePlayerStore } from "@/lib/playerStore";

interface AlbumViewProps {
  hash: string;
  onBack: () => void;
}

export default function AlbumView({ hash, onBack }: AlbumViewProps) {
  const [album, setAlbum] = useState<Album | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [imgError, setImgError] = useState(false);

  const { currentTrack, isPlaying, setTrack, setIsPlaying } = usePlayerStore();

  useEffect(() => {
    setLoading(true);
    setError(null);
    fetchAlbum(hash)
      .then(setAlbum)
      .catch(() => setError("Failed to load album."))
      .finally(() => setLoading(false));
  }, [hash]);

  function handlePlayTrack(track: Track, index: number) {
    if (!album) return;
    const sorted = sortedTracks(album.tracks);
    if (currentTrack?.hash === track.hash) {
      setIsPlaying(!isPlaying);
    } else {
      setTrack(track, album, sorted, index);
      setIsPlaying(true);
    }
  }

  function handlePlayAll() {
    if (!album) return;
    const sorted = sortedTracks(album.tracks);
    if (sorted.length) {
      setTrack(sorted[0], album, sorted, 0);
      setIsPlaying(true);
    }
  }

  if (loading) {
    return (
      <div className="p-4 md:p-6 animate-fade-in">
        <div className="flex gap-5 mb-8">
          <div className="w-40 h-40 rounded-xl animate-pulse flex-shrink-0" style={{ background: "var(--surface-3)" }} />
          <div className="flex-1 space-y-3 pt-2">
            <div className="h-5 w-3/4 rounded animate-pulse" style={{ background: "var(--surface-3)" }} />
            <div className="h-4 w-1/2 rounded animate-pulse" style={{ background: "var(--surface-3)" }} />
            <div className="h-3 w-1/4 rounded animate-pulse" style={{ background: "var(--surface-3)" }} />
          </div>
        </div>
      </div>
    );
  }

  if (error || !album) {
    return (
      <div className="flex flex-col items-center justify-center h-64 gap-3 p-8">
        <p className="text-sm" style={{ color: "var(--text-muted)" }}>{error || "Album not found."}</p>
        <button
          onClick={onBack}
          className="text-sm underline"
          style={{ color: "var(--accent)" }}
        >
          Back to Albums
        </button>
      </div>
    );
  }

  const sorted = sortedTracks(album.tracks);
  const discs = [...new Set(sorted.map((t) => t["disc-number"] || 1))].sort((a, b) => a - b);
  const isMultiDisc = discs.length > 1;

  return (
    <div className="animate-fade-in">
      {/* Back button */}
      <div className="px-4 pt-4 md:px-6 md:pt-5">
        <button
          onClick={onBack}
          className="flex items-center gap-1.5 text-sm transition-opacity hover:opacity-80"
          style={{ color: "var(--text-muted)" }}
        >
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <polyline points="15 18 9 12 15 6" />
          </svg>
          All Albums
        </button>
      </div>

      {/* Album header */}
      <div className="flex flex-col sm:flex-row gap-5 px-4 pt-4 pb-6 md:px-6">
        <div className="flex-shrink-0">
          {!imgError ? (
            <img
              src={albumArtUrl(album["album-art-thumbnail"])}
              alt={album.name}
              className="w-40 h-40 sm:w-48 sm:h-48 rounded-xl object-cover"
              style={{ boxShadow: "var(--shadow-lg)" }}
              onError={() => setImgError(true)}
            />
          ) : (
            <div
              className="w-40 h-40 sm:w-48 sm:h-48 rounded-xl flex items-center justify-center"
              style={{ background: "var(--surface-3)", boxShadow: "var(--shadow-lg)" }}
            >
              <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1" style={{ color: "var(--text-muted)", opacity: 0.4 }}>
                <path d="M9 18V5l12-2v13" />
                <circle cx="6" cy="18" r="3" />
                <circle cx="18" cy="16" r="3" />
              </svg>
            </div>
          )}
        </div>

        <div className="flex flex-col justify-end gap-3">
          <div>
            <p className="text-xs font-medium uppercase tracking-wider mb-1" style={{ color: "var(--text-muted)" }}>
              Album
            </p>
            <h1 className="text-2xl md:text-3xl font-semibold leading-tight" style={{ color: "var(--text-primary)" }}>
              {album.name}
            </h1>
            <p className="text-base mt-1 font-medium" style={{ color: "var(--text-secondary)" }}>
              {album.artist}
            </p>
            <p className="text-sm mt-1 flex items-center gap-2" style={{ color: "var(--text-muted)" }}>
              {album.year > 0 && <span>{album.year}</span>}
              {album.year > 0 && <span>&middot;</span>}
              <span>{album["track-count"]} tracks</span>
              <span>&middot;</span>
              <span>{album.duration}</span>
              {album.genre && album.genre !== "Unknown" && (
                <>
                  <span>&middot;</span>
                  <span>{album.genre}</span>
                </>
              )}
            </p>
          </div>

          <button
            onClick={handlePlayAll}
            className="flex items-center gap-2 px-5 py-2.5 rounded-full text-sm font-medium self-start transition-transform hover:scale-105 active:scale-95"
            style={{ background: "var(--accent)", color: "#fff" }}
          >
            <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
              <polygon points="5 3 19 12 5 21 5 3" />
            </svg>
            Play All
          </button>
        </div>
      </div>

      {/* Track list */}
      <div className="px-4 pb-32 md:px-6">
        {discs.map((disc) => {
          const discTracks = sorted.filter((t) => (t["disc-number"] || 1) === disc);
          return (
            <div key={disc}>
              {isMultiDisc && (
                <p
                  className="text-xs font-medium uppercase tracking-wider mb-3 mt-2"
                  style={{ color: "var(--text-muted)" }}
                >
                  Disc {disc}
                </p>
              )}

              {/* Table header */}
              <div
                className="hidden sm:grid grid-cols-[24px_1fr_auto] gap-4 px-3 pb-2 mb-1 text-xs font-medium uppercase tracking-wider border-b"
                style={{ color: "var(--text-muted)", borderColor: "var(--border)" }}
              >
                <span>#</span>
                <span>Title</span>
                <span>Duration</span>
              </div>

              <div>
                {discTracks.map((track, i) => {
                  const isCurrentTrack = currentTrack?.hash === track.hash;
                  const globalIndex = sorted.indexOf(track);

                  return (
                    <button
                      key={track.hash}
                      className="track-row w-full grid grid-cols-[24px_1fr_auto] gap-4 items-center px-3 py-3 rounded-lg transition-colors text-left group"
                      style={{
                        background: isCurrentTrack ? "var(--surface-2)" : "transparent",
                      }}
                      onMouseEnter={(e) => {
                        if (!isCurrentTrack) e.currentTarget.style.background = "var(--surface-2)";
                      }}
                      onMouseLeave={(e) => {
                        if (!isCurrentTrack) e.currentTarget.style.background = "transparent";
                      }}
                      onClick={() => handlePlayTrack(track, globalIndex)}
                    >
                      <span className="relative flex items-center justify-center">
                        {isCurrentTrack && isPlaying ? (
                          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" style={{ color: "var(--accent)" }}>
                            <rect x="3" y="3" width="4" height="18" rx="1" fill="currentColor">
                              <animate attributeName="height" values="18;8;18" dur="0.8s" repeatCount="indefinite" />
                              <animate attributeName="y" values="3;8;3" dur="0.8s" repeatCount="indefinite" />
                            </rect>
                            <rect x="10" y="3" width="4" height="18" rx="1" fill="currentColor">
                              <animate attributeName="height" values="8;18;8" dur="0.8s" repeatCount="indefinite" />
                              <animate attributeName="y" values="8;3;8" dur="0.8s" repeatCount="indefinite" />
                            </rect>
                            <rect x="17" y="3" width="4" height="18" rx="1" fill="currentColor">
                              <animate attributeName="height" values="18;6;18" dur="1.2s" repeatCount="indefinite" />
                              <animate attributeName="y" values="3;9;3" dur="1.2s" repeatCount="indefinite" />
                            </rect>
                          </svg>
                        ) : (
                          <>
                            <span
                              className="text-xs tabular-nums group-hover:hidden"
                              style={{ color: isCurrentTrack ? "var(--accent)" : "var(--text-muted)" }}
                            >
                              {track["track-number"]}
                            </span>
                            <svg
                              width="12" height="12" viewBox="0 0 24 24" fill="currentColor"
                              className="hidden group-hover:block"
                              style={{ color: "var(--text-primary)" }}
                            >
                              <polygon points="5 3 19 12 5 21 5 3" />
                            </svg>
                          </>
                        )}
                      </span>

                      <div className="min-w-0">
                        <p
                          className="text-sm font-medium truncate"
                          style={{ color: isCurrentTrack ? "var(--accent)" : "var(--text-primary)" }}
                        >
                          {track.title}
                        </p>
                        {track["contributing-artists"] !== album.artist && (
                          <p className="text-xs truncate" style={{ color: "var(--text-muted)" }}>
                            {track["contributing-artists"]}
                          </p>
                        )}
                      </div>

                      <span
                        className="text-xs tabular-nums"
                        style={{ color: "var(--text-muted)" }}
                      >
                        {track.duration}
                      </span>
                    </button>
                  );
                })}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
