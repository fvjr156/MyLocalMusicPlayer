# client

A local music player that connects to your Media Service API.

## Requirements

- Node.js 18+
- Media Service running at `http://localhost:3000`

## Setup

```bash
npm install
npm run dev
```

Open [http://localhost:3001](http://localhost:3001) — or whichever port Next.js assigns.

## Features

- Albums view, sorted alphabetically
- Album detail with track listing (sorted by disc then track number)
- Full audio playback with seek bar
- Play/pause, prev/next, shuffle, repeat (none / all / one)
- Volume control
- Library rescan via collapsible settings menu
- Four themes: Light, Dark, Warm, Slate
- Responsive — mobile first, desktop sidebar
- Google Fonts (DM Sans + DM Mono)

## Project Structure

```
app/
  globals.css        — Tailwind v4 + CSS variables for theming
  layout.tsx         — Root layout with ThemeProvider
  page.tsx           — Main page, view routing (albums / album detail)
components/
  AlbumsView.tsx     — Album grid
  AlbumView.tsx      — Single album, track list, play controls
  Player.tsx         — Fixed bottom player bar with seek
  Sidebar.tsx        — Desktop sidebar with nav + collapsible settings
  MobileNav.tsx      — Mobile top header with slide-out menu
  ThemeProvider.tsx  — Theme context + localStorage persistence
lib/
  api.ts             — API client (fetchAlbums, fetchAlbum, etc.)
  playerStore.ts     — Zustand store for playback state
```
