import { create } from "zustand";
import { Track, Album, trackStreamUrl } from "./api";

export type RepeatMode = "none" | "all" | "one";

interface PlayerState {
  currentTrack: Track | null;
  currentAlbum: Album | null;
  queue: Track[];
  queueIndex: number;
  isPlaying: boolean;
  currentTime: number;
  duration: number;
  volume: number;
  repeatMode: RepeatMode;
  shuffle: boolean;

  setTrack: (track: Track, album: Album, queue: Track[], index: number) => void;
  setIsPlaying: (playing: boolean) => void;
  setCurrentTime: (time: number) => void;
  setDuration: (duration: number) => void;
  setVolume: (volume: number) => void;
  setRepeatMode: (mode: RepeatMode) => void;
  setShuffle: (shuffle: boolean) => void;
  nextTrack: () => Track | null;
  prevTrack: () => Track | null;
}

export const usePlayerStore = create<PlayerState>((set, get) => ({
  currentTrack: null,
  currentAlbum: null,
  queue: [],
  queueIndex: -1,
  isPlaying: false,
  currentTime: 0,
  duration: 0,
  volume: 1,
  repeatMode: "none",
  shuffle: false,

  setTrack: (track, album, queue, index) =>
    set({ currentTrack: track, currentAlbum: album, queue, queueIndex: index, currentTime: 0 }),

  setIsPlaying: (isPlaying) => set({ isPlaying }),
  setCurrentTime: (currentTime) => set({ currentTime }),
  setDuration: (duration) => set({ duration }),
  setVolume: (volume) => set({ volume }),
  setRepeatMode: (repeatMode) => set({ repeatMode }),
  setShuffle: (shuffle) => set({ shuffle }),

  nextTrack: () => {
    const { queue, queueIndex, repeatMode, shuffle } = get();
    if (!queue.length) return null;

    if (repeatMode === "one") {
      return queue[queueIndex];
    }

    let nextIndex: number;
    if (shuffle) {
      nextIndex = Math.floor(Math.random() * queue.length);
    } else {
      nextIndex = queueIndex + 1;
      if (nextIndex >= queue.length) {
        if (repeatMode === "all") nextIndex = 0;
        else return null;
      }
    }

    const next = queue[nextIndex];
    set({ queueIndex: nextIndex, currentTrack: next, currentTime: 0 });
    return next;
  },

  prevTrack: () => {
    const { queue, queueIndex, currentTime } = get();
    if (!queue.length) return null;

    if (currentTime > 3) {
      return queue[queueIndex];
    }

    const prevIndex = Math.max(0, queueIndex - 1);
    const prev = queue[prevIndex];
    set({ queueIndex: prevIndex, currentTrack: prev, currentTime: 0 });
    return prev;
  },
}));
