# Chain Lens - Bitcoin Transaction Visualizer

This is a React-based frontend for the Chain Lens Bitcoin transaction visualizer.

## Prerequisites

- Node.js 18+ 
- npm or yarn

## Installation

```bash
cd frontend
npm install
```

## Development Mode

To run the frontend in development mode with hot reload:

```bash
npm run dev
```

This will start the Vite development server on http://localhost:5173

The dev server is configured to proxy API requests to the backend at http://127.0.0.1:3000

## Building for Production

To build the frontend for production:

```bash
npm run build
```

This will create a `dist` folder with the optimized build.

## Running with Backend

The Go backend can serve the React build directly. After building the frontend:

1. Build the Go backend:
```bash
go build -o bin/web ./cmd/web
```

2. Run web.sh:
```bash
./web.sh
```

The backend will automatically detect and serve the React build from the `frontend/dist` folder.

## Project Structure

```
frontend/
├── src/
│   ├── main.jsx       # Entry point
│   ├── App.jsx        # Main React component
│   └── index.css      # Styles
├── index.html         # HTML template
├── vite.config.js     # Vite configuration
└── package.json       # Dependencies
```

## Features

- **Transaction Analysis**: Paste JSON fixture or load from examples
- **Block Analysis**: Upload blk*.dat, rev*.dat, xor.dat files
- **Visual Flow Diagram**: Shows inputs → outputs → fee
- **SegWit Savings**: Visual comparison of actual vs legacy weight
- **Tooltips**: Hover over terms like "input", "output", "fee", etc.
- **Technical Details**: Expandable section with hex/scripts/witness data
- **Warnings**: Display alerts for HIGH_FEE, DUST_OUTPUT, RBF_SIGNALING

## API Endpoints

- `GET /api/health` - Health check
- `POST /api/analyze` - Analyze transaction
- `POST /api/analyze-block` - Analyze block files
