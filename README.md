# DecentraVault

**A Privacy-Preserving, Cryptographically Enforced Distributed Photo Storage System**

DecentraVault is a zero-knowledge distributed file storage system built in Go. Files are encrypted client-side using AES-256-GCM, split into fixed-size padded chunks, and replicated across multiple independent storage nodes. The server never sees plaintext data. Interact via the CLI or the built-in HTMX web dashboard.

---

## Features

### Cryptography & Security

- **AES-256-GCM Encryption** — Client-side encryption before any data leaves your machine.
- **PBKDF2 Key Derivation** — 100,000-iteration password-based key stretching (32-byte key, 16-byte salt).
- **BIP-39 Mnemonic Recovery** — Generate a 24-word seed phrase as an alternative to passwords. Lose your device, not your data.
- **Fixed-Size Padding** — Every chunk is padded to exactly 1 MB before encryption, producing ciphertext of exactly 1,048,604 bytes (1 MB + 12-byte nonce + 16-byte GCM tag). This defeats traffic analysis attacks.
- **Restrictive File Permissions** — Manifest files and encrypted chunks are written with `0600` permissions.

### Distributed Storage

- **Multi-Node Replication** — Chunks are uploaded to up to 3 nodes simultaneously (replication factor = 3).
- **Node Failure Fallback** — During download, the client automatically tries all known nodes for each chunk. If 2 out of 3 nodes are down, the file is still fully recoverable.
- **SHA-256 Integrity Verification** — Each chunk is verified against its hash after download, before decryption.
- **Per-Node Data Isolation** — Each node stores data in its own directory (`data-<port>/`) to support multiple nodes on one machine.

### LAN Auto-Discovery

- **UDP Broadcast Discovery** — Storage nodes broadcast their presence on UDP port 9999 every 3 seconds using a `DVAULT:` magic prefix.
- **Automatic Peer Registry** — The web dashboard and nodes listen for broadcasts and maintain a live peer list with a 10-second timeout.
- **Zero-Configuration Networking** — Nodes on the same LAN find each other automatically; no manual `--nodes` flag needed when using the GUI.

### Web Dashboard (GUI)

- **HTMX-Powered Single-Page Dashboard** — A dark-themed web UI served by an embedded Go HTTP server. No JavaScript framework, no build step.
- **Browser-Based Upload & Download** — Upload files and download recovered files directly through the browser with one-time secure download links.
- **Manifest Download Links** — After upload, the manifest file is served as a browser download (one-time link) so the user can save it locally.
- **Live Node Status** — View all discovered and manually-specified nodes with real-time online/offline status.
- **Auto-Discover Nodes** — The dashboard auto-fills the node list from LAN discovery on page load, with a manual refresh button.
- **Mnemonic Generation** — Generate and display BIP-39 phrases directly in the browser.
- **Tabbed Interface** — Four tabs: Upload, Download, Mnemonic, Nodes.

---

## Build

```bash
cd /path/to/DecentraVault
go build -o decentravault ./cmd/main.go
```

---

## Usage

### CLI Mode

#### Start Storage Nodes

Each node stores encrypted chunks on disk. Run each in a separate terminal:

```bash
./decentravault node --port 8080
./decentravault node --port 8081
./decentravault node --port 8082
```

Each node stores data in its own directory (`data-8080/`, `data-8081/`, etc.) and announces itself on the LAN via UDP broadcast.

#### Generate a BIP-39 Mnemonic

```bash
./decentravault mnemonic
```

Save the 24-word phrase securely. If you lose it, your data is permanently unrecoverable.

#### Upload a File

With a password:

```bash
./decentravault upload --file photo.jpg --password mysecretpass --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
```

With a mnemonic:

```bash
./decentravault upload --file photo.jpg --mnemonic "your twenty four word phrase ..." --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
```

This produces a `photo.jpg.manifest` file containing the salt and chunk hashes needed for recovery.

#### Download a File

```bash
./decentravault download --manifest photo.jpg.manifest --password mysecretpass --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
```

The recovered file is saved as `recovered_photo.jpg` (the original filename and extension are preserved from the manifest).

### Web Dashboard Mode (GUI)

Launch the HTMX web dashboard:

```bash
./decentravault gui
```

Options:

```
--port   Port for the web dashboard (default: 3000)
--nodes  Comma-separated list of storage node URLs (default: http://localhost:8080,http://localhost:8081,http://localhost:8082)
```

Example:

```bash
./decentravault gui --port 3000 --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
```

Then open **http://localhost:3000** in your browser.

**Dashboard workflow:**

1. **Upload tab** — Select a file, enter a password or mnemonic, and click Upload. A one-time download link for the manifest file appears on success.
2. **Download tab** — Upload your saved manifest file, enter the same password or mnemonic, and click Download. A one-time download link for the recovered file appears on success.
3. **Mnemonic tab** — Generate a new BIP-39 24-word phrase.
4. **Nodes tab** — View real-time online/offline status of all nodes (auto-discovered + manually specified). Click "Refresh Discovered Nodes" to re-scan the LAN.

---

## CLI Reference

| Command    | Description                        | Key Flags                                             |
| ---------- | ---------------------------------- | ----------------------------------------------------- |
| `node`     | Start a storage node               | `--port` (default: 8080)                              |
| `upload`   | Encrypt and upload a file          | `--file`, `--password` or `--mnemonic`, `--nodes`     |
| `download` | Download and decrypt a file        | `--manifest`, `--password` or `--mnemonic`, `--nodes` |
| `mnemonic` | Generate a BIP-39 24-word phrase   | —                                                     |
| `gui`      | Launch the web dashboard           | `--port` (default: 3000), `--nodes`                   |

---

## Testing

### Setup

```bash
go build -o decentravault ./cmd/main.go
```

Start 3 nodes in separate terminals:

```bash
./decentravault node --port 8080
./decentravault node --port 8081
./decentravault node --port 8082
```

Create test files:

```bash
echo "Hello DecentraVault!" > test.txt
dd if=/dev/urandom of=test.jpg bs=1024 count=500 2>/dev/null
```

### Test 1: Password-Based Round-Trip

```bash
./decentravault upload --file test.txt --password secret123 --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
./decentravault download --manifest test.txt.manifest --password secret123 --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
diff test.txt recovered_test.txt && echo "✅ PASS" || echo "❌ FAIL"
```

### Test 2: Binary/Image File Round-Trip

```bash
./decentravault upload --file test.jpg --password secret123 --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
./decentravault download --manifest test.jpg.manifest --password secret123 --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
diff test.jpg recovered_test.jpg && echo "✅ PASS" || echo "❌ FAIL"
```

### Test 3: BIP-39 Mnemonic Recovery

```bash
MNEMONIC=$(./decentravault mnemonic 2>&1 | sed -n '3p')
echo "Using mnemonic: $MNEMONIC"

./decentravault upload --file test.txt --mnemonic "$MNEMONIC" --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
rm -f recovered_test.txt
./decentravault download --manifest test.txt.manifest --mnemonic "$MNEMONIC" --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
diff test.txt recovered_test.txt && echo "✅ PASS" || echo "❌ FAIL"
```

### Test 4: Node Failure Fallback

```bash
./decentravault upload --file test.txt --password fallbacktest --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
rm -f recovered_test.txt

# Kill nodes on port 8081 and 8082 (Ctrl+C), then:
./decentravault download --manifest test.txt.manifest --password fallbacktest --nodes http://localhost:8080,http://localhost:8081,http://localhost:8082
diff test.txt recovered_test.txt && echo "✅ PASS" || echo "❌ FAIL"
```

### Test 5: Fixed-Size Padding Verification

```bash
echo "tiny" > small.txt
dd if=/dev/urandom of=medium.bin bs=500000 count=1 2>/dev/null

./decentravault upload --file small.txt --password padtest --nodes http://localhost:8080
./decentravault upload --file medium.bin --password padtest --nodes http://localhost:8080

# Every chunk should be exactly 1048604 bytes
ls -l data-8080/ | awk 'NR>1 {print $5}' | sort -u
SIZES=$(ls -l data-8080/ | awk 'NR>1 {print $5}' | sort -u | wc -l)
[ "$SIZES" -eq 1 ] && echo "✅ PASS" || echo "❌ FAIL"
```

### Test 6: Multi-Node Replication

```bash
# After uploading to all 3 nodes, verify chunks exist on each:
echo "Chunks on 8080: $(ls data-8080/ | wc -l)"
echo "Chunks on 8081: $(ls data-8081/ | wc -l)"
echo "Chunks on 8082: $(ls data-8082/ | wc -l)"
# All 3 should have the same count.
```

### Test 7: Wrong Password Fails Gracefully

```bash
./decentravault upload --file test.txt --password correct --nodes http://localhost:8080
./decentravault download --manifest test.txt.manifest --password wrong --nodes http://localhost:8080
# Should fail with a decryption error.
echo "Exit code: $? (non-zero = ✅ PASS)"
```

### Test 8: GUI Upload/Download via Browser

1. Start nodes and the GUI:
   ```bash
   ./decentravault node --port 8080 &
   ./decentravault gui --port 3000
   ```
2. Open **http://localhost:3000** in your browser.
3. **Upload tab**: Select a file, enter a password, click Upload. Click the manifest download link and save the `.manifest` file.
4. **Download tab**: Upload the saved manifest, enter the same password, click Download. Click the download link to get the recovered file.
5. Verify the recovered file matches the original.

### Cleanup

```bash
rm -f test.txt test.jpg small.txt medium.bin recovered_* *.manifest
rm -rf data-8080 data-8081 data-8082
```

---

## Test Matrix

| Test | Requirement                           | Status |
| ---- | ------------------------------------- | ------ |
| 1    | Basic encrypt/decrypt round-trip      | ✅     |
| 2    | Binary file support                   | ✅     |
| 3    | BIP-39 Mnemonic Seed Recovery         | ✅     |
| 4    | Node Failure / Churn Mitigation       | ✅     |
| 5    | Fixed-Size Padding (traffic analysis) | ✅     |
| 6    | Multi-Node Replication (factor = 3)   | ✅     |
| 7    | Wrong key → decryption fails          | ✅     |
| 8    | GUI browser-based upload/download     | ✅     |

---

## Architecture

```
                        ┌─────────────────────────────────┐
                        │        DecentraVault CLI        │
                        │   node | upload | download |    │
                        │   mnemonic | gui                │
                        └────────────┬────────────────────┘
                                     │
                 ┌───────────────────┼───────────────────┐
                 │                   │                   │
          ┌──────▼──────┐   ┌───────▼──────┐   ┌───────▼──────┐
          │  CLI Client │   │ Web Dashboard│   │  Mnemonic    │
          │  upload.go  │   │  server.go   │   │  Generator   │
          │  download.go│   │  template.go │   │  crypto.go   │
          └──────┬──────┘   └───────┬──────┘   └──────────────┘
                 │                  │
                 │    (both use client.UploadFile /
                 │     client.DownloadFile)
                 │                  │
          ┌──────▼──────────────────▼──────┐
          │        Crypto Pipeline         │
          │  Read → Chunk → Pad → Encrypt  │
          │  AES-256-GCM + PBKDF2          │
          └──────────────┬─────────────────┘
                         │
         ┌───────────────┼───────────────┐
         │               │               │
    ┌────▼────┐    ┌─────▼────┐    ┌─────▼────┐
    │ Node    │    │ Node     │    │ Node     │
    │ :8080   │    │ :8081    │    │ :8082    │
    │data-8080│    │data-8081 │    │data-8082 │
    └────┬────┘    └────┬─────┘    └────┬─────┘
         │              │               │
         └──────────────┼───────────────┘
                        │
              UDP Broadcast :9999
              (LAN Auto-Discovery)
```

### Data Flow

**Upload:**
`Read file → Chunk (1 MB) → Pad → AES-256-GCM Encrypt → SHA-256 Hash → PUT /chunk/<hash> to N nodes`

**Download:**
`Load manifest → GET /chunk/<hash> (fallback across nodes) → Verify hash → Decrypt → Unpad → Write file`

**Discovery:**
`Node starts → UDP broadcast DVAULT:http://<ip>:<port> every 3s → GUI/nodes listen on :9999 → auto-populate peer registry`

---

## Project Structure

```
DecentraVault/
├── cmd/
│   └── main.go                 # CLI entrypoint (node, upload, download, mnemonic, gui)
├── internal/
│   ├── client/
│   │   ├── upload.go           # Chunking, encryption, multi-node replication
│   │   └── download.go         # Fallback retrieval, integrity check, decryption
│   ├── crypto/
│   │   └── crypto.go           # AES-256-GCM, PBKDF2, BIP-39, padding
│   ├── discovery/
│   │   └── discovery.go        # UDP broadcast announcer, listener, peer registry
│   ├── manifest/
│   │   └── manifest.go         # JSON manifest save/load
│   ├── storage/
│   │   └── node.go             # HTTP storage node (PUT/GET /chunk/<hash>)
│   └── web/
│       ├── server.go           # HTMX web dashboard HTTP handlers
│       └── template.go         # Embedded HTML/CSS template (dark-themed SPA)
├── go.mod
├── readme.md
└── readme0.md                  # Phase 3 academic report
```

---

## Dependencies

| Module                                    | Purpose                    |
| ----------------------------------------- | -------------------------- |
| `github.com/tyler-smith/go-bip39 v1.1.0`  | BIP-39 mnemonic generation |
| `golang.org/x/crypto v0.21.0`             | PBKDF2 key derivation      |

---

## Limitations

- **Node Discovery Scope** — LAN-only via UDP broadcast. No internet-wide DHT.
- **Proof of Storage** — No cryptographic audit of whether nodes retain data over time.
- **One-Time Download Links** — Browser download links from the GUI are single-use; if the link is lost before clicking, re-upload is needed.

## Future Enhancements

- LibP2P Kademlia DHT for decentralized internet-wide node discovery
- Merkle-tree based Proofs of Retrievability (PoR)
- Persistent download links with authenticated sessions
