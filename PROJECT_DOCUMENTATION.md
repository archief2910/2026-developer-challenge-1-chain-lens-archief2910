# Chain Lens - Bitcoin Transaction Analyzer & Visualizer

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go" alt="Go Version">
  <img src="https://img.shields.io/badge/React-18+-61DAFB?style=for-the-badge&logo=react" alt="React Version">
  <img src="https://img.shields.io/badge/Bitcoin-Protocol-F7931A?style=for-the-badge&logo=bitcoin" alt="Bitcoin">
</p>

A comprehensive Bitcoin transaction analyzer and visualizer that parses raw Bitcoin transactions and blocks, providing both machine-checkable JSON output (CLI) and human-friendly explanations (Web UI).

<img width="1919" height="952" alt="image" src="https://github.com/user-attachments/assets/1666dce2-f8a7-4ff1-bec7-fd1e3a3e4beb" />
<img width="1918" height="938" alt="image" src="https://github.com/user-attachments/assets/96406ae4-11fe-4068-bdf3-c61e61e6d75f" />
<img width="1873" height="728" alt="image" src="https://github.com/user-attachments/assets/dc387f7a-8980-4859-82ef-715dedddf23b" />
<img width="1919" height="884" alt="image" src="https://github.com/user-attachments/assets/5069d4b1-c289-4392-a8be-9bbe270a74d7" />
<img width="1919" height="956" alt="image" src="https://github.com/user-attachments/assets/efd32142-1687-4e1d-ae4a-d716b5a14dec" />
<img width="1919" height="907" alt="image" src="https://github.com/user-attachments/assets/fb35bc49-de65-4e01-a0ef-ea9bb448af10" />

---

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Why Go and React?](#why-go-and-react)
3. [System Design](#system-design)
4. [Bitcoin Fundamentals](#bitcoin-fundamentals)
5. [Component Breakdown](#component-breakdown)
6. [Data Flow](#data-flow)
7. [Bitcoin Terminology](#bitcoin-terminology)
8. [Running the Project](#running-the-project)
9. [API Reference](#api-reference)

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Chain Lens                                     │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────┐         ┌─────────────────────┐                    │
│  │       CLI           │         │      Web UI         │                    │
│  │  (cmd/cli/main.go)  │         │  (React + Vite)     │                    │
│  └──────────┬──────────┘         └──────────┬──────────┘                    │
│             │                               │                               │
│             │         ┌────────────────────┴──────────────────── ┐          │
│             │         │            Go Backend                    │          │
│             │         │         (cmd/web/main.go)                │          │
│             │         │                                          │          │
│             │         │  ┌─────────────────────────────────────┐ │          │
│             │         │  │         Internal Packages           │ │          │
│             │         │  │                                     │ │          │
│             │         │  │  ┌─────────┐  ┌──────────┐          │ │          │
│             │         │  │  │analyzer │  │  parser  │          │ │          │
│             │         │  │  └─────────┘  └──────────┘          │ │          │
│             │         │  │  ┌─────────┐  ┌──────────┐          │ │          │
│             │         │  │  │ script  │  │ address  │          │ │          │
│             │         │  │  └─────────┘  └──────────┘          │ │          │
│             │         │  │  ┌─────────┐  ┌──────────┐          │ │          │
│             │         │  │  │ crypto  │  │  block   │          │ │          │
│             │         │  │  └─────────┘  └──────────┘          │ │          │
│             │         │  │  ┌─────────┐                        │ │          │
│             │         │  │  │  types  │                        │ │          │
│             │         │  │  └─────────┘                        │ │          │
│             │         │  └─────────────────────────────────────┘ │          │
│             │         └──────────────────────────────────────────┘          │
│             │                                                               │
│             ▼                                                               │
│  ┌─────────────────────┐                                                    │
│  │   JSON Output       │                                                    │
│  │  (Machine Readable) │                                                    │
│  └─────────────────────┘                                                    │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Why Go and React?

### Why Go for CLI and Backend?

| Reason | Explanation |
|--------|-------------|
| **Performance** | Go compiles to a single binary with excellent performance for parsing binary data (Bitcoin blocks/transactions). Ideal for CPU-intensive parsing tasks. |
| **Native Binary Parsing** | Go's `encoding/binary` package and byte slicing capabilities make it perfect for parsing Bitcoin's wire format. |
| **Concurrency** | Go's goroutines make it easy to process multiple blocks in parallel. |
| **Static Binary** | Go produces a single static binary - no runtime dependencies, making CLI deployment trivial. |
| **Standard Library** | Excellent HTTP server, JSON handling, and file I/O built-in. |

### Why React for Frontend?

| Reason | Explanation |
|--------|-------------|
| **Component-Based** | React's component model maps perfectly to transaction visualization (inputs, outputs, flow diagrams). |
| **State Management** | Complex transaction data can be managed cleanly with hooks (`useState`, `useEffect`). |
| **Rich Ecosystem** | Easy integration with `react-tooltip` for educational tooltips. |
| **Vite** | Lightning-fast development server and optimized production builds. |
| **Single Page App** | Perfect for the interactive transaction/block explorer pattern. |

---

## System Design

### Layer Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Presentation Layer                   │
│  (React Frontend - User Interface & Visualizations)     │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                    API Layer                            │
│  (Go HTTP Server - REST Endpoints)                      │
│  /api/health  /api/analyze  /api/analyze-block          │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                  Business Logic Layer                   │
│                                                         │
│  ┌──────────────┐  ┌──────────────┐  ┌─────────────┐    │
│  │   analyzer   │  │    block     │  │  types      │    │
│  │ Transaction  │  │ Block Parsing│  │ Data Models │    │
│  │ Analysis     │  │ & Merkle     │  │             │    │
│  └──────────────┘  └──────────────┘  └─────────────┘    │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                   Parsing Layer                         │
│                                                         │
│  ┌──────────────┐  ┌──────────────┐  ┌─────────────┐    │
│  │   parser     │  │   script     │  │  address    │    │
│  │ Binary Data  │  │Classification│  │ Derivation  │    │
│  │ Parsing      │  │ & ASM        │  │             │    │
│  └──────────────┘  └──────────────┘  └─────────────┘    │
│                                                         │
│  ┌──────────────┐  ┌──────────────┐                     │
│  │   crypto     │  │  opreturn    │                     │
│  │ Hashing &    │  │  Protocol    │                     │
│  │ Signatures   │  │  Detection   │                     │
│  └──────────────┘  └──────────────┘                     │
└─────────────────────────────────────────────────────────┘
```

### Module Responsibilities

| Package | Responsibility | Key Functions |
|---------|---------------|---------------|
| `parser` | Binary Bitcoin data parsing | `ParseTransaction()`, `ReadVarInt()`, `ParseBlocks()` |
| `script` | Script classification & disassembly | `ClassifyOutput()`, `ClassifyInput()`, `Disassemble()` |
| `address` | Bitcoin address derivation | `DeriveAddress()`, `Base58Check()`, `SegwitAddress()` |
| `crypto` | Hash computations | `DoubleSHA256()`, `Hash160()`, `TxID()`, `WTxID()` |
| `analyzer` | Transaction analysis | `AnalyzeTransaction()`, Fee calculation, Warning detection |
| `block` | Block parsing & merkle verification | `ProcessBlockFiles()`, Merkle root validation |
| `types` | Data structures | All Go structs for input/output JSON |

---

## Bitcoin Fundamentals

### What is a Bitcoin Transaction?

A Bitcoin transaction is a data structure that transfers value from one party to another. Think of it like a digital check:

```
┌─────────────────────────────────────────────────────────────────┐
│                    BITCOIN TRANSACTION                          │
│                                                                 │
│  ┌──────────────────────┐        ┌──────────────────────┐       │
│  │       INPUTS         │        │      OUTPUTS         │       │
│  │  (Money Coming From) │  ──►   │  (Money Going To)    │       │
│  │                      │        │                      │       │
│  │  • Previous TX ID    │        │  • Recipient Address │       │
│  │  • Output Index      │        │  • Amount (satoshis) │       │
│  │  • Signature         │        │  • Script (Locking)  │       │
│  └──────────────────────┘        └──────────────────────┘       │
│                                                                 │
│        Total Input - Total Output = FEE (Miner's Reward)        │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Transaction Components

| Component | Description |
|----------|-------------|
| **Version** | Transaction format version (typically 1 or 2) |
| **Inputs** | References to previous outputs being spent |
| **Outputs** | New outputs being created (who gets what) |
| **Witness** | Signature data (SegWit transactions) |
| **Locktime** | Earliest time/block this tx can be included |

### SegWit (Segregated Witness)

SegWit separates signature ("witness") data from the transaction:

```
┌─────────────────────────────────────────────────────────────┐
│                    LEGACY TRANSACTION                       │
│  ┌─────────────────────────────────────────────────────┐    │
│  │ Version + Inputs + Outputs + Scripts + Signatures   │    │
│  └─────────────────────────────────────────────────────┘    │
│  Full bytes counted for fee                                 │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│                    SEGWIT TRANSACTION                       │
│  ┌──────────────────────┐ ┌───────────────────────────┐     │
│  │ Version + In + Out   │ │ Witness (Signatures)      │     │
│  └──────────────────────┘ └───────────────────────────┘     │
│  ✓ Counts 1/4 for weight    ✓ 75% discount                 |
└─────────────────────────────────────────────────────────────┘
```

### Bitcoin Address Types

| Type | Format | Example | Description |
|------|--------|---------|-------------|
| **P2PKH** | Legacy | `1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa` | Original Bitcoin addresses |
| **P2SH** | Legacy | `3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy` | Pay-to-script-hash (multisig) |
| **P2WPKH** | SegWit | `bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq` | Native SegWit |
| **P2WSH** | SegWit | `bc1qrp33g0q5c5txsp9arysrx4k6zdkfs4nce4xj0gdcccefvpysxf3qccfmv3` | SegWit script |
| **P2TR** | Taproot | `bc1p0cw2c4a5r6z8v9yu0j1k2l3m4n5o6p7q8r9s0t1u2v3w4x5y6z7a8b9c` | Latest (Schnorr signatures) |

---

## Component Breakdown

### 1. Parser (`internal/parser/`)

The parser handles low-level binary Bitcoin data:

```
Transaction Binary Format:
┌────────┬────────┬────────────┬────────────┬─────────────┬─────────┐
│ Version│  #In   │  Inputs    │  #Out      │   Outputs   │Locktime │
│ 4 bytes│VarInt  │ (vin[])    │VarInt      │  (vout[])   │ 4 bytes │
└────────┴────────┴────────────┴────────────┴─────────────┴─────────┘
         │
         │ SegWit marker & flag (if SegWit)
         │
         ▼
┌────────────────────────┐
│    Witness Data        │ (for each input)
│ (variable length)      │
└────────────────────────┘
```

**Key Functions:**
- `ParseTransaction(hex string)` → Parses raw transaction bytes
- `ReadVarInt()` → Reads Bitcoin's variable-length integers
- `parseBlocks()` → Parses block data from blk*.dat files

### 2. Script Classifier (`internal/script/`)

Classifies Bitcoin scripts into types:

```
Input Script Classification:
┌─────────────────────────────────────────────────────────┐
│                   INPUT CLASSIFICATION                  │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  prevout script ─────► script.ClassifyOutput()          │
│                                                         │
│    ├─ P2PKH  ─────────► "p2pkh"                         │
│    ├─ P2SH   ─────────► "p2sh"                          │
│    ├─ P2WPKH ─────────► "p2wpkh"                        │
│    ├─ P2WSH  ─────────► "p2wsh"                         │
│    ├─ P2TR   ─────────► "p2tr_keypath" or               │
│    │                        "p2tr_scriptpath"           │
│    └─ OP_RETURN ─────────► "unknown"                    │
│                                                         │
│  witness data ──────► Additional classification         │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

### 3. Address Derivation (`internal/address/`)

Derives human-readable Bitcoin addresses:

```
┌─────────────────────────────────────────────────────────┐
│              ADDRESS DERIVATION FLOW                    |
├─────────────────────────────────────────────────────────┤
│                                                         │
│  scriptPubKey Hex                                       │
│         │                                               │
│         ▼                                               │
│  ┌──────────────┐                                       │
│  │   Decode     │                                       │
│  │  Hex → Bytes │                                       │
│  └──────┬───────┘                                       │
│         │                                               │
│         ▼ Check Pattern                                 │
│  ┌──────────────────────────────────────────┐           │
│  │ 25 bytes: OP_DUP OP_HASH160 <20> OP...   | ─► P2PKH  │
│  │ 23 bytes: OP_HASH160 <20> OP_EQUAL       │ ─► P2SH   │
│  │ 22 bytes: OP_0 <20>                      │ ─► P2WPKH │
│  │ 34 bytes: OP_0 <32>                      │ ─► P2WSH  │
│  │ 34 bytes: OP_1 <32>                      │ ─► P2TR   │
│  └──────────────────────────────────────────┘           │
│         │                                               │
│         ▼                                               │
│  ┌──────────────────────────────────────────┐           │
│  │ Base58Check (P2PKH/P2SH)                 │           │
│  │ Version + Payload + Checksum → Base58    │           │
│  └──────────────────────────────────────────┘           │
│         │                                               │
│         ▼                                               │
│  ┌──────────────────────────────────────────┐           │
│  │ Bech32/Bech32m (SegWit)                  │           │
│  │ HRP + 1 + data5bits + checksum → Bech32  │           │
│  └──────────────────────────────────────────┘           │
│         │                                               │
│         ▼                                               │
│  "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa"  (P2PKH)          │
│  "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq" (P2WPKH)  │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

### 4. Cryptography (`internal/crypto/`)

Handles Bitcoin's hash algorithms:

```
┌─────────────────────────────────────────────────────────┐
│                  HASH ALGORITHMS                        │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  TXID (Transaction ID)                                  │
│  ┌─────────────────────────────────────────────────┐    │
│  │ doubleSHA256(legacy_serialization)              │    │
│  │ SHA256(SHA256(data)) → reversed_hex             │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  WTXID (Witness Transaction ID)                         │
│  ┌─────────────────────────────────────────────────┐    │
│  │ doubleSHA256(full_serialization_with_witness)   │    │
│  │ → reversed_hex                                  │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  HASH160 (Address Generation)                           │
│  ┌─────────────────────────────────────────────────┐    │
│  │ RIPEMD160(SHA256(data))                         │    │
│  │ → 20-byte hash used in addresses                │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  Merkle Root                                            │
│  ┌─────────────────────────────────────────────────┐    │
│  │ All tx hashes → paired → hashed → repeated      │    │
│  │ until single root (merkle root)                 │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

### 5. Block Processing (`internal/block/`)

Parses raw Bitcoin block files:

```
Block Files:
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   blk*.dat      │  │   rev*.dat      │  │   xor.dat       │
│ (Block Data)    │  │ (Undo Data)     │  │ (XOR Key)       │
└────────┬────────┘  └────────┬────────┘  └────────┬────────┘
         │                     │                    │
         ▼                     ▼                    ▼
┌─────────────────────────────────────────────────────────┐
│                    PARSING                              │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  1. XOR-decode block & undo data                        │
│  2. Parse block header (80 bytes)                       │
│     • Version, PrevBlockHash, MerkleRoot                │
│     • Timestamp, Bits, Nonce                            │
│  3. Parse transactions                                  │
│  4. Parse undo data (prevouts for each input)           │
│  5. Compute & verify merkle root                        │
│  6. Extract coinbase (first tx)                         │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

---

## Data Flow

### CLI Transaction Analysis Flow

```
User Input (fixture JSON)
        │
        ▼
┌───────────────────┐
│  Read Fixture     │
│  (JSON parsing)   │
└────────┬──────────┘
         │
         ▼
┌───────────────────┐
│  Parse Raw Tx     │ ◄── Hex bytes → Binary parsing
│  (parser.Parse)   │
└────────┬──────────┘
         │
         ▼
┌───────────────────┐
│  Match Prevouts   │ ◄── Build map of previous outputs
│  (analyzer)       │
└────────┬──────────┘
         │
         ▼
┌───────────────────┐
│  Analyze Inputs   │ ◄── Script classification, addresses
│  & Outputs        │
└────────┬──────────┘
         │
         ▼
┌───────────────────┐
│  Compute Fees     │ ◄── Total Input - Total Output
│  & Metrics        │
└────────┬──────────┘
         │
         ▼
┌───────────────────┐
│  Generate JSON    │ ◄── AnalysisResult struct
│  Output           │
└────────┬──────────┘
         │
         ▼
    ┌───┴───┐
    │ stdout│  → Human-readable
    │ out/  │  → Machine-readable (txid.json)
    └───────┘
```

### Web API Flow

```
┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│   Browser    │ ──►  │  Go HTTP     │ ──►  │  Analyzer    │
│  (React UI)  │      │  Server      │      │  Package     │
└──────────────┘      └──────────────┘      └──────────────┘
       │                    │                     │
       │ JSON Request       │                     │
       │ ─────────────►     │                     │
       │                    │ Parse JSON          │
       │                    │ ──────────────►     │
       │                    │                     │ Analyze
       │                    │                     │ ─────────►
       │                    │                     │
       │ JSON Response      │                     │
       │ ◄──────────────    │                     │
       │                    │                     │
       ▼                    ▼                     ▼
  Display Results      Return JSON          Output
  (Visualization)      to Client
```

---

## Bitcoin Terminology

### Key Terms Every Bitcoin Developer Should Know

| Term | Definition |
|------|------------|
| **Satoshi (sat)** | Smallest Bitcoin unit = 0.00000001 BTC |
| **UTXO** | Unspent Transaction Output - the "coins" available to spend |
| **TXID** | Transaction ID - double SHA256 of transaction (legacy format) |
| **WTXID** | Witness Transaction ID - includes SegWit data |
| **vBytes** | Virtual bytes - transaction size with SegWit discount |
| **Weight Units (WU)** | Measure: (non-witness × 4) + witness bytes |
| **Fee Rate** | Satoshis per virtual byte (sat/vB) |
| **RBF** | Replace-By-Fee - allows replacing unconfirmed tx with higher fee |
| **Locktime** | Minimum time/block before transaction can be included |
| **Merkle Root** | Single hash representing all transactions in a block |
| **Coinbase** | First transaction in block - creates new Bitcoin |
| **BIP** | Bitcoin Improvement Proposal |

### Script Types

| Type | Full Name | Description |
|------|-----------|-------------|
| **P2PKH** | Pay to Public Key Hash | Original Bitcoin addresses |
| **P2SH** | Pay to Script Hash | Wraps complex scripts |
| **P2WPKH** | Pay to Witness PKH | Native SegWit (bc1q...) |
| **P2WSH** | Pay to Witness Script Hash | SegWit multisig |
| **P2TR** | Pay to Taproot | Latest, most efficient |
| **OP_RETURN** | - | Data storage (not spendable) |

---

## Running the Project

### Prerequisites

- **Go 1.21+** (for backend)
- **Node.js 18+** (for frontend development)
- **Bash** (for shell scripts)

### Quick Start

```bash
# Clone and enter directory
cd chain-lens

# Run the web interface (automatically builds frontend + backend)
bash web.sh
```

This will:
1. Build the Go backend (if not exists)
2. Build the React frontend (if not exists)
3. Start the server at `http://127.0.0.1:3000`

### CLI Usage

```bash
# Single transaction analysis
bash cli.sh fixtures/transactions/tx_legacy_p2pkh.json

# Block analysis
bash cli.sh --block fixtures/blocks/blk05051.dat fixtures/blocks/rev05051.dat fixtures/blocks/xor.dat
```

### Environment Variables

```bash
# Custom port (default: 3000)
PORT=8080 bash web.sh
```

---

## API Reference

### Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/health` | Health check |
| POST | `/api/analyze` | Analyze transaction |
| POST | `/api/analyze-block` | Analyze block files |

### Request/Response Examples

**Analyze Transaction**
```bash
curl -X POST http://127.0.0.1:3000/api/analyze \
  -H "Content-Type: application/json" \
  -d '{"network":"mainnet","raw_tx":"...","prevouts":[...]}'
```

**Response:**
```json
{
  "ok": true,
  "txid": "b63352b92ae590abe04ec9f913e349858c0985046f1bbe82d6cf66548f0755a2",
  "fee_sats": 800,
  "fee_rate_sat_vb": 7.69,
  "vin": [...],
  "vout": [...],
  "warnings": []
}
```

---

## Project Structure

```
chain-lens/
├── cmd/
│   ├── cli/main.go          # CLI entry point
│   └── web/main.go           # Web server entry point
├── internal/
│   ├── analyzer/            # Transaction analysis
│   ├── address/             # Bitcoin address derivation
│   ├── block/               # Block file parsing
│   ├── crypto/             # Hashing algorithms
│   ├── parser/              # Binary data parsing
│   ├── script/              # Script classification
│   └── types/               # Data structures
├── frontend/
│   ├── src/
│   │   ├── App.jsx         # Main React component
│   │   ├── main.jsx        # React entry point
│   │   └── index.css       # Styles
│   └── vite.config.js      # Vite configuration
├── fixtures/                 # Test fixtures
│   ├── transactions/        # Transaction fixtures
│   └── blocks/             # Block data files
├── cli.sh                   # CLI wrapper script
├── web.sh                   # Web server wrapper
└── README.md                # This file
```

---

## License

MIT License - Feel free to use and modify!

---

<p align="center">
  Built with ❤️ for the Bitcoin Community
</p>
