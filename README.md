# Greenfield Collective web app

A Vite + React single-page application that introduces the Greenfield Collective farm community. The `/farm` route shares a data-driven story about the farm including its history, mission, key stats, and highlights that are fetched from a lightweight JSON API.

## Getting started

```bash
npm install
npm run dev
```

- `npm run dev` – start the local development server on <http://localhost:5173>
- `npm run build` – create a production build
- `npm run preview` – preview the production bundle locally after building

## Route map

| Route | Description |
| --- | --- |
| `/` | Landing content that summarizes the collective and links into the detailed farm profile. |
| `/farm` | Dedicated farm introduction page. Fetches `public/api/farm.json`, displays hero imagery, history & mission, key stats, highlights, timeline details, and a visit call-to-action with graceful loading/error states. |

## Farm data source

The farm profile is stored in `public/api/farm.json`. Updating this JSON file will automatically change the content rendered on `/farm`, which keeps the UI and data loosely coupled without requiring a backend for this demo.
