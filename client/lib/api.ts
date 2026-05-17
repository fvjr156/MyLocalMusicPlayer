const API_BASE = "http://192.168.8.127:3000";

export interface AlbumSummary {
  name: string;
  artist: string;
  "album-art-thumbnail": string;
  hash: string;
}

export interface Track {
  title: string;
  "contributing-artists": string;
  duration: string;
  "track-number": number;
  "disc-number": number;
  hash: string;
}

export interface Album {
  name: string;
  artist: string;
  year: number;
  genre: string;
  duration: string;
  "track-count": number;
  "album-art-thumbnail": string;
  hash: string;
  tracks: Track[];
}

export interface LibraryStats {
  total_albums: number;
  total_tracks: number;
  music_directory: string;
}

export function albumArtUrl(thumbKey: string): string {
  return `${API_BASE}/api/album-art/${thumbKey}`;
}

export function trackStreamUrl(hash: string): string {
  return `${API_BASE}/api/play/${hash}`;
}

export async function fetchAlbums(): Promise<AlbumSummary[]> {
  const res = await fetch(`${API_BASE}/api/albums`, { cache: "no-store" });
  if (!res.ok) throw new Error("Failed to fetch albums");
  const data = await res.json();
  console.log('fetchAlbums OK');
  return data["request-albums"].albums;
}

export async function fetchAlbum(hash: string): Promise<Album> {
  const res = await fetch(`${API_BASE}/api/album/${hash}`, { cache: "no-store" });
  if (!res.ok) throw new Error("Failed to fetch album");
  const data = await res.json();
  return data["request-album"].album;
}

export async function fetchStats(): Promise<LibraryStats> {
  const res = await fetch(`${API_BASE}/api/stats`, { cache: "no-store" });
  if (!res.ok) throw new Error("Failed to fetch stats");
  return res.json();
}

export async function triggerRescan(): Promise<void> {
  await fetch(`${API_BASE}/api/admin/rescan`, { method: "POST" });
}

export function sortedTracks(tracks: Track[]): Track[] {
  return [...tracks].sort((a, b) => {
    const discDiff = (a["disc-number"] || 1) - (b["disc-number"] || 1);
    if (discDiff !== 0) return discDiff;
    return (a["track-number"] || 0) - (b["track-number"] || 0);
  });
}
