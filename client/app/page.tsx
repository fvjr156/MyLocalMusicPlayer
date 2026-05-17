"use client";

import { useState, useEffect, useCallback } from "react";
import { fetchAlbums, fetchStats, triggerRescan, AlbumSummary } from "@/lib/api";
import Sidebar from "@/components/Sidebar";
import MobileNav from "@/components/MobileNav";
import AlbumsView from "@/components/AlbumsView";
import AlbumView from "@/components/AlbumView";
import Player from "@/components/Player";

type View = { type: "albums" } | { type: "album"; hash: string };

export default function Home() {
  const [albums, setAlbums] = useState<AlbumSummary[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [view, setView] = useState<View>({ type: "albums" });
  const [isRescanning, setIsRescanning] = useState(false);
  const [stats, setStats] = useState<{ total_albums: number; total_tracks: number; music_directory: string } | null>(null);

  const loadAlbums = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await fetchAlbums();
      
      const sorted = [...data].sort((a, b) =>
        a.name.localeCompare(b.name, undefined, { sensitivity: "base" })
      );
      setAlbums(sorted);
    } catch {
      setError("Could not connect to the media service. Make sure it's running on localhost:3000.");
    } finally {
      setLoading(false);
    }
  }, []);

  const loadStats = useCallback(async () => {
    try {
      const s = await fetchStats();
      setStats(s);
    } catch {}
  }, []);

  useEffect(() => {
    loadAlbums();
    loadStats();
  }, [loadAlbums, loadStats]);

  const handleRescan = async () => {
    setIsRescanning(true);
    try {
      await triggerRescan();
      setTimeout(async () => {
        await loadAlbums();
        await loadStats();
        setIsRescanning(false);
      }, 3000);
    } catch {
      setIsRescanning(false);
    }
  };

  const goHome = () => setView({ type: "albums" });

  return (
    <div className="min-h-screen">
      {/* Desktop sidebar */}
      <div className="hidden md:block">
        <Sidebar
          onRescan={handleRescan}
          isRescanning={isRescanning}
          stats={stats}
          onGoHome={goHome}
        />
      </div>

      {/* Mobile header */}
      <div className="md:hidden">
        <MobileNav
          onRescan={handleRescan}
          isRescanning={isRescanning}
          onGoHome={goHome}
          stats={stats}
        />
      </div>

      {/* Main content */}
      <main
        className="md:ml-56 pt-14 md:pt-0 pb-24 min-h-screen overflow-y-auto"
        style={{ background: "var(--bg)" }}
      >
        {view.type === "albums" && (
          <AlbumsView
            albums={albums}
            onSelect={(hash) => setView({ type: "album", hash })}
            loading={loading}
            error={error}
          />
        )}
        {view.type === "album" && (
          <AlbumView
            hash={view.hash}
            onBack={goHome}
          />
        )}
      </main>

      <Player />
    </div>
  );
}
