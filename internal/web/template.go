package web

// indexHTML is the full HTMX-powered single-page dashboard, embedded as a Go string.
const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>DecentraVault</title>
    <script src="https://unpkg.com/htmx.org@2.0.4"></script>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }

        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', system-ui, sans-serif;
            background: #0a0a0f;
            color: #e0e0e0;
            min-height: 100vh;
        }

        header {
            background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
            border-bottom: 1px solid #2a2a4a;
            padding: 1.5rem 2rem;
            display: flex;
            align-items: center;
            gap: 1rem;
        }

        header h1 {
            font-size: 1.5rem;
            background: linear-gradient(135deg, #00d2ff, #7b2ff7);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
        }

        header .subtitle {
            color: #888;
            font-size: 0.85rem;
        }

        .container {
            max-width: 900px;
            margin: 0 auto;
            padding: 2rem;
        }

        .tabs {
            display: flex;
            gap: 0.5rem;
            margin-bottom: 2rem;
            border-bottom: 1px solid #2a2a4a;
            padding-bottom: 0;
        }

        .tab {
            padding: 0.75rem 1.5rem;
            background: none;
            border: none;
            color: #888;
            cursor: pointer;
            font-size: 0.95rem;
            border-bottom: 2px solid transparent;
            transition: all 0.2s;
        }

        .tab:hover { color: #ccc; }

        .tab.active {
            color: #00d2ff;
            border-bottom-color: #00d2ff;
        }

        .panel { display: none; }
        .panel.active { display: block; }

        .card {
            background: #12121f;
            border: 1px solid #2a2a4a;
            border-radius: 12px;
            padding: 2rem;
            margin-bottom: 1.5rem;
        }

        .card h2 {
            font-size: 1.2rem;
            margin-bottom: 0.5rem;
            color: #fff;
        }

        .card p.desc {
            color: #888;
            font-size: 0.9rem;
            margin-bottom: 1.5rem;
        }

        label {
            display: block;
            font-size: 0.85rem;
            color: #aaa;
            margin-bottom: 0.4rem;
            margin-top: 1rem;
        }

        label:first-of-type { margin-top: 0; }

        input[type="text"],
        input[type="password"],
        input[type="file"],
        textarea {
            width: 100%;
            padding: 0.7rem 1rem;
            background: #1a1a2e;
            border: 1px solid #2a2a4a;
            border-radius: 8px;
            color: #e0e0e0;
            font-size: 0.95rem;
            outline: none;
            transition: border-color 0.2s;
        }

        input:focus, textarea:focus {
            border-color: #00d2ff;
        }

        textarea {
            resize: vertical;
            min-height: 80px;
            font-family: monospace;
        }

        .or-divider {
            text-align: center;
            color: #555;
            font-size: 0.85rem;
            margin: 0.8rem 0;
        }

        button, .btn {
            display: inline-block;
            padding: 0.75rem 1.5rem;
            background: linear-gradient(135deg, #00d2ff, #7b2ff7);
            color: #fff;
            border: none;
            border-radius: 8px;
            font-size: 0.95rem;
            cursor: pointer;
            margin-top: 1.5rem;
            transition: opacity 0.2s;
        }

        button:hover, .btn:hover {
            opacity: 0.9;
        }

        button:disabled {
            opacity: 0.5;
            cursor: not-allowed;
        }

        .alert {
            padding: 1rem 1.25rem;
            border-radius: 8px;
            margin-top: 1rem;
            font-size: 0.9rem;
            line-height: 1.6;
        }

        .alert.success {
            background: #0a2e1a;
            border: 1px solid #1a5c35;
            color: #4ade80;
        }

        .alert.error {
            background: #2e0a0a;
            border: 1px solid #5c1a1a;
            color: #f87171;
        }

        .mnemonic-display {
            display: block;
            margin-top: 0.75rem;
            padding: 1rem;
            background: #1a1a2e;
            border: 1px solid #2a2a4a;
            border-radius: 8px;
            font-size: 1rem;
            word-spacing: 0.3rem;
            line-height: 1.8;
            user-select: all;
            color: #fbbf24;
        }

        .node-card {
            display: flex;
            align-items: center;
            gap: 0.75rem;
            padding: 0.75rem 1rem;
            background: #1a1a2e;
            border: 1px solid #2a2a4a;
            border-radius: 8px;
            margin-bottom: 0.5rem;
        }

        .node-dot {
            width: 10px;
            height: 10px;
            border-radius: 50%;
            flex-shrink: 0;
        }

        .status-online .node-dot { background: #4ade80; box-shadow: 0 0 6px #4ade80; }
        .status-offline .node-dot { background: #f87171; box-shadow: 0 0 6px #f87171; }

        .node-url {
            flex: 1;
            font-family: monospace;
            font-size: 0.9rem;
        }

        .node-status {
            font-size: 0.8rem;
            text-transform: uppercase;
            letter-spacing: 0.05em;
        }

        .status-online .node-status { color: #4ade80; }
        .status-offline .node-status { color: #f87171; }

        .htmx-indicator {
            display: none;
        }
        .htmx-request .htmx-indicator {
            display: inline-block;
        }
        .htmx-request button {
            opacity: 0.5;
            pointer-events: none;
        }

        .spinner {
            display: inline-block;
            width: 16px;
            height: 16px;
            border: 2px solid #555;
            border-top-color: #00d2ff;
            border-radius: 50%;
            animation: spin 0.6s linear infinite;
            vertical-align: middle;
            margin-right: 0.5rem;
        }

        @keyframes spin { to { transform: rotate(360deg); } }

        .info-text {
            font-size: 0.85rem;
            color: #666;
            margin-top: 0.5rem;
        }

        @media (max-width: 640px) {
            .container { padding: 1rem; }
            .card { padding: 1.25rem; }
            .tabs { overflow-x: auto; }
            .tab { padding: 0.6rem 1rem; font-size: 0.85rem; white-space: nowrap; }
        }
    </style>
</head>
<body>
    <header>
        <h1>🔐 DecentraVault</h1>
        <span class="subtitle">Privacy-Preserving Distributed Storage</span>
    </header>

    <div class="container">
        <div class="tabs">
            <button class="tab active" onclick="switchTab('upload')">Upload</button>
            <button class="tab" onclick="switchTab('download')">Download</button>
            <button class="tab" onclick="switchTab('mnemonic')">Mnemonic</button>
            <button class="tab" onclick="switchTab('nodes')">Nodes</button>
        </div>

        <!-- UPLOAD PANEL -->
        <div id="panel-upload" class="panel active">
            <div class="card">
                <h2>Upload File</h2>
                <p class="desc">Encrypt, chunk, and distribute a file across storage nodes.</p>

                <form hx-post="/api/upload"
                      hx-target="#upload-result"
                      hx-encoding="multipart/form-data"
                      hx-indicator="#upload-spinner">

                    <label for="upload-file">File</label>
                    <input type="file" name="file" id="upload-file" required>

                    <label for="upload-password">Password</label>
                    <input type="password" name="password" id="upload-password" placeholder="Enter encryption password">

                    <div class="or-divider">— or —</div>

                    <label for="upload-mnemonic">BIP-39 Mnemonic</label>
                    <textarea name="mnemonic" id="upload-mnemonic" placeholder="Enter your 24-word mnemonic phrase"></textarea>

                    <label for="upload-nodes">Storage Nodes</label>
                    <input type="text" name="nodes" id="upload-nodes" value="{{.Nodes}}">
                    <p class="info-text">Comma-separated node URLs. Chunks replicated to up to 3 nodes.</p>

                    <button type="submit">
                        <span id="upload-spinner" class="htmx-indicator"><span class="spinner"></span></span>
                        Upload &amp; Encrypt
                    </button>
                </form>

                <div id="upload-result"></div>
            </div>
        </div>

        <!-- DOWNLOAD PANEL -->
        <div id="panel-download" class="panel">
            <div class="card">
                <h2>Download File</h2>
                <p class="desc">Retrieve and decrypt a file using its manifest.</p>

                <form hx-post="/api/download"
                      hx-target="#download-result"
                      hx-encoding="multipart/form-data"
                      hx-indicator="#download-spinner">

                    <label for="download-manifest">Manifest File</label>
                    <input type="file" name="manifest" id="download-manifest" accept=".manifest" required>

                    <label for="download-password">Password</label>
                    <input type="password" name="password" id="download-password" placeholder="Enter decryption password">

                    <div class="or-divider">— or —</div>

                    <label for="download-mnemonic">BIP-39 Mnemonic</label>
                    <textarea name="mnemonic" id="download-mnemonic" placeholder="Enter your 24-word mnemonic phrase"></textarea>

                    <label for="download-nodes">Storage Nodes</label>
                    <input type="text" name="nodes" id="download-nodes" value="{{.Nodes}}">
                    <p class="info-text">Client will try all nodes with automatic fallback.</p>

                    <button type="submit">
                        <span id="download-spinner" class="htmx-indicator"><span class="spinner"></span></span>
                        Download &amp; Decrypt
                    </button>
                </form>

                <div id="download-result"></div>
            </div>
        </div>

        <!-- MNEMONIC PANEL -->
        <div id="panel-mnemonic" class="panel">
            <div class="card">
                <h2>Generate Mnemonic</h2>
                <p class="desc">Create a new BIP-39 24-word recovery phrase for key derivation.</p>

                <button hx-post="/api/mnemonic"
                        hx-target="#mnemonic-result"
                        hx-indicator="#mnemonic-spinner">
                    <span id="mnemonic-spinner" class="htmx-indicator"><span class="spinner"></span></span>
                    Generate New Phrase
                </button>

                <div id="mnemonic-result"></div>
            </div>
        </div>

        <!-- NODES PANEL -->
        <div id="panel-nodes" class="panel">
            <div class="card">
                <h2>Node Status</h2>
                <p class="desc">Live health check — nodes on the LAN are discovered automatically via UDP broadcast.</p>

                <button hx-get="/api/discover"
                        hx-target="#discovered-nodes-info"
                        hx-on::after-request="if(event.detail.successful){let v=event.detail.xhr.responseText;document.getElementById('upload-nodes').value=v;document.getElementById('download-nodes').value=v;}"
                        style="margin-bottom: 1rem;">
                    🔍 Refresh Discovered Nodes
                </button>
                <div id="discovered-nodes-info" style="display:none;"></div>

                <div hx-get="/api/nodes/status"
                     hx-trigger="load, every 5s"
                     hx-target="#nodes-list"
                     hx-indicator="#nodes-spinner">
                    <span id="nodes-spinner" class="htmx-indicator"><span class="spinner"></span> Checking...</span>
                </div>

                <div id="nodes-list" style="margin-top: 1rem;"></div>
            </div>
        </div>
    </div>

    <script>
        function switchTab(name) {
            document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
            document.querySelectorAll('.panel').forEach(p => p.classList.remove('active'));
            document.getElementById('panel-' + name).classList.add('active');
            event.target.classList.add('active');
        }

        // Auto-discover LAN nodes on page load and fill into forms
        fetch('/api/discover')
            .then(r => r.text())
            .then(nodes => {
                if (nodes) {
                    document.getElementById('upload-nodes').value = nodes;
                    document.getElementById('download-nodes').value = nodes;
                }
            })
            .catch(() => {});
    </script>
</body>
</html>`
