"use client";

import { useEffect, useRef, useCallback } from "react";
import { usePlayerStore } from "@/lib/playerStore";
import { trackStreamUrl, albumArtUrl } from "@/lib/api";

function formatTime(seconds: number): string {
  if (!isFinite(seconds) || isNaN(seconds)) return "0:00";
  const m = Math.floor(seconds / 60);
  const s = Math.floor(seconds % 60);
  return `${m}:${s.toString().padStart(2, "0")}`;
}

export default function Player() {
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const seekingRef = useRef(false);

  const {
    currentTrack,
    currentAlbum,
    isPlaying,
    currentTime,
    duration,
    volume,
    repeatMode,
    shuffle,
    setIsPlaying,
    setCurrentTime,
    setDuration,
    setVolume,
    setRepeatMode,
    setShuffle,
    nextTrack,
    prevTrack,
  } = usePlayerStore();

  useEffect(() => {
    if (!audioRef.current) return;
    if (!currentTrack) return;
    audioRef.current.src = trackStreamUrl(currentTrack.hash);
    audioRef.current.load();
    if (isPlaying) audioRef.current.play().catch(() => {});
  }, [currentTrack]);

  useEffect(() => {
    if (!audioRef.current) return;
    if (isPlaying) {
      audioRef.current.play().catch(() => {});
    } else {
      audioRef.current.pause();
    }
  }, [isPlaying]);

  useEffect(() => {
    if (audioRef.current) audioRef.current.volume = volume;
  }, [volume]);

  const handleEnded = useCallback(() => {
    const next = nextTrack();
    if (next) {
      setIsPlaying(true);
    } else {
      setIsPlaying(false);
    }
  }, [nextTrack, setIsPlaying]);

  const handleTimeUpdate = useCallback(() => {
    if (!audioRef.current || seekingRef.current) return;
    setCurrentTime(audioRef.current.currentTime);
  }, [setCurrentTime]);

  const handleLoadedMetadata = useCallback(() => {
    if (!audioRef.current) return;
    setDuration(audioRef.current.duration);
  }, [setDuration]);

  const handleSeekChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const val = parseFloat(e.target.value);
    setCurrentTime(val);
    if (audioRef.current) audioRef.current.currentTime = val;
  };

  const handleSeekMouseDown = () => { seekingRef.current = true; };
  const handleSeekMouseUp = () => { seekingRef.current = false; };

  const handlePrev = () => {
    const prev = prevTrack();
    if (prev && audioRef.current) {
      if (audioRef.current.currentTime > 3) {
        audioRef.current.currentTime = 0;
      } else {
        audioRef.current.src = trackStreamUrl(prev.hash);
        audioRef.current.load();
        if (isPlaying) audioRef.current.play().catch(() => {});
      }
    }
  };

  const handleNext = () => {
    const next = nextTrack();
    if (next && audioRef.current) {
      audioRef.current.src = trackStreamUrl(next.hash);
      audioRef.current.load();
      if (isPlaying) audioRef.current.play().catch(() => {});
    }
  };

  const progressPercent = duration > 0 ? (currentTime / duration) * 100 : 0;

  const seekStyle = {
    background: `linear-gradient(to right, var(--accent) ${progressPercent}%, var(--seek-track) ${progressPercent}%)`,
  };

  if (!currentTrack) {
    return (
      <div
        className="fixed bottom-0 left-0 right-0 h-[72px] flex items-center justify-center border-t"
        style={{ background: "var(--player-bg)", borderColor: "var(--border)" }}
      >
        <p style={{ color: "var(--text-muted)", fontFamily: "var(--font-sans)" }} className="text-sm">
          No track selected
        </p>
        <audio ref={audioRef} />
      </div>
    );
  }

  return (
    <div
      className="fixed bottom-0 left-0 right-0 border-t z-50"
      style={{
        background: "var(--player-bg)",
        borderColor: "var(--border)",
        boxShadow: "0 -4px 24px rgba(0,0,0,0.08)",
      }}
    >
      <audio
        ref={audioRef}
        onTimeUpdate={handleTimeUpdate}
        onLoadedMetadata={handleLoadedMetadata}
        onEnded={handleEnded}
        preload="metadata"
      />

      {/* Seek bar at top of player */}
      <div className="px-0 pt-0">
        <input
          type="range"
          className="seek-bar w-full"
          min={0}
          max={duration || 100}
          step={0.5}
          value={currentTime}
          onChange={handleSeekChange}
          onMouseDown={handleSeekMouseDown}
          onMouseUp={handleSeekMouseUp}
          onTouchStart={handleSeekMouseDown}
          onTouchEnd={handleSeekMouseUp}
          style={seekStyle}
        />
      </div>

      <div className="flex items-center gap-3 px-4 py-2 md:px-6 md:py-3">
        {/* Track info */}
        <div className="flex items-center gap-3 min-w-0 flex-1 md:flex-none md:w-64">
          {currentAlbum && (
            <img
              src={albumArtUrl(currentAlbum["album-art-thumbnail"])}
              alt={currentAlbum.name}
              className="w-10 h-10 rounded object-cover flex-shrink-0"
              style={{ boxShadow: "var(--shadow)" }}
              onError={(e) => { (e.target as HTMLImageElement).style.display = "none"; }}
            />
          )}
          <div className="min-w-0">
            <p
              className="text-sm font-medium truncate"
              style={{ color: "var(--text-primary)" }}
            >
              {currentTrack.title}
            </p>
            <p
              className="text-xs truncate"
              style={{ color: "var(--text-muted)" }}
            >
              {currentTrack["contributing-artists"]}
            </p>
          </div>
        </div>

        {/* Controls */}
        <div className="flex items-center gap-1 md:gap-2 mx-auto">
          {/* Shuffle */}
          <button
            onClick={() => setShuffle(!shuffle)}
            className="p-2 rounded-full transition-opacity"
            style={{
              color: shuffle ? "var(--accent)" : "var(--text-muted)",
              opacity: shuffle ? 1 : 0.6,
            }}
            title="Shuffle"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <polyline points="16 3 21 3 21 8" />
              <line x1="4" y1="20" x2="21" y2="3" />
              <polyline points="21 16 21 21 16 21" />
              <line x1="15" y1="15" x2="21" y2="21" />
            </svg>
          </button>

          {/* Prev */}
          <button
            onClick={handlePrev}
            className="p-2 rounded-full transition-opacity hover:opacity-100"
            style={{ color: "var(--text-secondary)", opacity: 0.8 }}
            title="Previous"
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
              <polygon points="19 20 9 12 19 4 19 20" />
              <line x1="5" y1="19" x2="5" y2="5" stroke="currentColor" strokeWidth="2" strokeLinecap="round" fill="none" />
            </svg>
          </button>

          {/* Play / Pause */}
          <button
            onClick={() => setIsPlaying(!isPlaying)}
            className="w-10 h-10 rounded-full flex items-center justify-center transition-transform hover:scale-105 active:scale-95"
            style={{ background: "var(--accent)", color: "#fff" }}
            title={isPlaying ? "Pause" : "Play"}
          >
            {isPlaying ? (
              <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                <rect x="6" y="4" width="4" height="16" rx="1" />
                <rect x="14" y="4" width="4" height="16" rx="1" />
              </svg>
            ) : (
              <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                <polygon points="5 3 19 12 5 21 5 3" />
              </svg>
            )}
          </button>

          {/* Next */}
          <button
            onClick={handleNext}
            className="p-2 rounded-full transition-opacity hover:opacity-100"
            style={{ color: "var(--text-secondary)", opacity: 0.8 }}
            title="Next"
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
              <polygon points="5 4 15 12 5 20 5 4" />
              <line x1="19" y1="5" x2="19" y2="19" stroke="currentColor" strokeWidth="2" strokeLinecap="round" fill="none" />
            </svg>
          </button>

          {/* Repeat */}
          <button
            onClick={() => {
              const modes = ["none", "all", "one"] as const;
              const next = modes[(modes.indexOf(repeatMode) + 1) % 3];
              setRepeatMode(next);
            }}
            className="p-2 rounded-full transition-opacity"
            style={{
              color: repeatMode !== "none" ? "var(--accent)" : "var(--text-muted)",
              opacity: repeatMode !== "none" ? 1 : 0.6,
            }}
            title={`Repeat: ${repeatMode}`}
          >
            {repeatMode === "one" ? (
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="17 1 21 5 17 9" />
                <path d="M3 11V9a4 4 0 0 1 4-4h14" />
                <polyline points="7 23 3 19 7 15" />
                <path d="M21 13v2a4 4 0 0 1-4 4H3" />
                <text x="10" y="14" fontSize="7" fill="currentColor" stroke="none" fontWeight="bold">1</text>
              </svg>
            ) : (
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="17 1 21 5 17 9" />
                <path d="M3 11V9a4 4 0 0 1 4-4h14" />
                <polyline points="7 23 3 19 7 15" />
                <path d="M21 13v2a4 4 0 0 1-4 4H3" />
              </svg>
            )}
          </button>
        </div>

        {/* Time + Volume (hidden on small screens) */}
        <div className="hidden md:flex items-center gap-3 w-64 justify-end">
          <span className="text-xs tabular-nums" style={{ color: "var(--text-muted)" }}>
            {formatTime(currentTime)} / {formatTime(duration)}
          </span>
          <div className="flex items-center gap-2 w-34">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" style={{ color: "var(--text-muted)", flexShrink: 0 }}>
              <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5" />
              {volume > 0.5 && <path d="M19.07 4.93a10 10 0 0 1 0 14.14" />}
              {volume > 0 && <path d="M15.54 8.46a5 5 0 0 1 0 7.07" />}
            </svg>
            <input
              type="range"
              className="volume-bar flex-1"
              min={0}
              max={1}
              step={0.02}
              value={volume}
              onChange={(e) => setVolume(parseFloat(e.target.value))}
              style={{
                background: `linear-gradient(to right, var(--text-secondary) ${volume * 100}%, var(--seek-track) ${volume * 100}%)`,
              }}
            />
          </div>
        </div>
      </div>
    </div>
  );
}
