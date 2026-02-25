package web

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"decentravault/internal/client"
	"decentravault/internal/crypto"
	"decentravault/internal/discovery"
)

// StartGUI launches the HTMX-powered web dashboard
func StartGUI(port string, nodesCSV string) {
	nodes := strings.Split(nodesCSV, ",")

	// Start LAN discovery listener to find nodes automatically
	reg := discovery.NewRegistry()
	discovery.StartListener(reg)

	// Seed the registry with any manually-specified nodes
	for _, n := range nodes {
		n = strings.TrimSpace(n)
		if n != "" {
			reg.Add(n)
		}
	}

	mux := http.NewServeMux()

	// pendingFiles stores temp files that users can download via the browser
	type pendingFile struct {
		Path     string
		FileName string
	}
	var pendingMu sync.Mutex
	pendingFiles := make(map[string]pendingFile)

	// Helper: register a file for browser download, returns a unique ID
	registerFile := func(filePath, fileName string) string {
		b := make([]byte, 16)
		cryptorand.Read(b)
		id := hex.EncodeToString(b)
		pendingMu.Lock()
		pendingFiles[id] = pendingFile{Path: filePath, FileName: fileName}
		pendingMu.Unlock()
		return id
	}

	// Serve pending files to the browser (one-time download, then cleanup)
	mux.HandleFunc("/api/file/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/api/file/")
		pendingMu.Lock()
		pf, ok := pendingFiles[id]
		if ok {
			delete(pendingFiles, id)
		}
		pendingMu.Unlock()

		if !ok {
			http.Error(w, "File not found or already downloaded", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, pf.FileName))
		w.Header().Set("Content-Type", "application/octet-stream")
		http.ServeFile(w, r, pf.Path)

		// Cleanup temp file after serving
		go func() { os.Remove(pf.Path) }()
	})

	// Serve the main page
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		tmpl, err := template.New("index").Parse(indexHTML)
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}
		data := map[string]string{
			"Nodes": nodesCSV,
		}
		tmpl.Execute(w, data)
	})

	// HTMX endpoint: Generate mnemonic
	mux.HandleFunc("/api/mnemonic", func(w http.ResponseWriter, r *http.Request) {
		phrase, err := crypto.GenerateMnemonic()
		if err != nil {
			fmt.Fprintf(w, `<div class="alert error">Failed to generate mnemonic: %s</div>`, template.HTMLEscapeString(err.Error()))
			return
		}
		fmt.Fprintf(w, `<div class="alert success">
			<p><strong>⚠️ WARNING: Save this phrase securely!</strong></p>
			<p>If you lose this phrase, your data is permanently lost.</p>
			<code class="mnemonic-display">%s</code>
		</div>`, template.HTMLEscapeString(phrase))
	})

	// HTMX endpoint: Upload file
	mux.HandleFunc("/api/upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		// Parse multipart form (max 64MB in memory)
		if err := r.ParseMultipartForm(64 << 20); err != nil {
			fmt.Fprintf(w, `<div class="alert error">Failed to parse form: %s</div>`, template.HTMLEscapeString(err.Error()))
			return
		}

		password := r.FormValue("password")
		mnemonic := r.FormValue("mnemonic")
		uploadNodes := r.FormValue("nodes")

		if password == "" && mnemonic == "" {
			fmt.Fprint(w, `<div class="alert error">Please provide a password or mnemonic phrase.</div>`)
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			fmt.Fprintf(w, `<div class="alert error">No file selected: %s</div>`, template.HTMLEscapeString(err.Error()))
			return
		}
		defer file.Close()

		// Save uploaded file to a temp location
		tmpPath := filepath.Join(os.TempDir(), header.Filename)
		tmpFile, err := os.Create(tmpPath)
		if err != nil {
			fmt.Fprintf(w, `<div class="alert error">Failed to save temp file: %s</div>`, template.HTMLEscapeString(err.Error()))
			return
		}
		if _, err := io.Copy(tmpFile, file); err != nil {
			tmpFile.Close()
			fmt.Fprintf(w, `<div class="alert error">Failed to write temp file: %s</div>`, template.HTMLEscapeString(err.Error()))
			return
		}
		tmpFile.Close()

		nodeList := strings.Split(uploadNodes, ",")
		if err := client.UploadFile(tmpPath, password, mnemonic, nodeList); err != nil {
			fmt.Fprintf(w, `<div class="alert error">Upload failed: %s</div>`, template.HTMLEscapeString(err.Error()))
			return
		}

		manifestPath := tmpPath + ".manifest"
		manifestName := header.Filename + ".manifest"

		// Register manifest for browser download
		fileID := registerFile(manifestPath, manifestName)

		fmt.Fprintf(w, `<div class="alert success">
			<p>✅ <strong>Upload successful!</strong></p>
			<p>File: <code>%s</code></p>
			<p>⬇️ <a href="/api/file/%s" style="color:#00d2ff;font-weight:bold;">Download your manifest file</a></p>
			<p style="color:#fbbf24;font-size:0.85rem;">⚠️ Save this manifest! You need it to recover your file. This link works only once.</p>
		</div>`, template.HTMLEscapeString(header.Filename), fileID)

		// Cleanup temp upload file (manifest cleanup happens after browser download)
		os.Remove(tmpPath)
	})

	// HTMX endpoint: Download file
	mux.HandleFunc("/api/download", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseMultipartForm(10 << 20); err != nil {
			fmt.Fprintf(w, `<div class="alert error">Failed to parse form: %s</div>`, template.HTMLEscapeString(err.Error()))
			return
		}

		password := r.FormValue("password")
		mnemonic := r.FormValue("mnemonic")
		downloadNodes := r.FormValue("nodes")

		if password == "" && mnemonic == "" {
			fmt.Fprint(w, `<div class="alert error">Please provide a password or mnemonic phrase.</div>`)
			return
		}

		file, header, err := r.FormFile("manifest")
		if err != nil {
			fmt.Fprintf(w, `<div class="alert error">No manifest file selected: %s</div>`, template.HTMLEscapeString(err.Error()))
			return
		}
		defer file.Close()

		// Save manifest to temp location
		tmpManifest := filepath.Join(os.TempDir(), header.Filename)
		tmpFile, err := os.Create(tmpManifest)
		if err != nil {
			fmt.Fprintf(w, `<div class="alert error">Failed to save manifest: %s</div>`, template.HTMLEscapeString(err.Error()))
			return
		}
		if _, err := io.Copy(tmpFile, file); err != nil {
			tmpFile.Close()
			fmt.Fprintf(w, `<div class="alert error">Failed to write manifest: %s</div>`, template.HTMLEscapeString(err.Error()))
			return
		}
		tmpFile.Close()

		nodeList := strings.Split(downloadNodes, ",")
		if err := client.DownloadFile(tmpManifest, password, mnemonic, nodeList); err != nil {
			fmt.Fprintf(w, `<div class="alert error">Download failed: %s</div>`, template.HTMLEscapeString(err.Error()))
			os.Remove(tmpManifest)
			return
		}

		// Find the recovered file and serve it to the browser
		origName := strings.TrimSuffix(header.Filename, ".manifest")
		recoveredName := "recovered_" + origName
		recoveredPath := recoveredName

		// Register recovered file for browser download
		fileID := registerFile(recoveredPath, recoveredName)

		fmt.Fprintf(w, `<div class="alert success">
			<p>✅ <strong>Decryption successful!</strong></p>
			<p>⬇️ <a href="/api/file/%s" style="color:#00d2ff;font-weight:bold;">Download %s</a></p>
			<p style="color:#888;font-size:0.85rem;">This link works only once.</p>
		</div>`, fileID, template.HTMLEscapeString(recoveredName))

		os.Remove(tmpManifest)
	})

	// HTMX endpoint: Check node status (uses discovered + manual nodes)
	mux.HandleFunc("/api/nodes/status", func(w http.ResponseWriter, r *http.Request) {
		allNodes := reg.LivePeers()
		var sb strings.Builder
		if len(allNodes) == 0 {
			sb.WriteString(`<div class="alert error">No nodes found. Start a node or wait for LAN discovery.</div>`)
		}
		for _, node := range allNodes {
			node = strings.TrimSpace(node)
			resp, err := http.Get(node + "/chunk/healthcheck")
			status := "offline"
			statusClass := "status-offline"
			if err == nil {
				resp.Body.Close()
				status = "online"
				statusClass = "status-online"
			}
			sb.WriteString(fmt.Sprintf(`<div class="node-card %s">
				<span class="node-dot"></span>
				<span class="node-url">%s</span>
				<span class="node-status">%s</span>
			</div>`, statusClass, template.HTMLEscapeString(node), status))
		}
		w.Write([]byte(sb.String()))
	})

	// HTMX endpoint: Return discovered nodes as comma-separated string (for auto-filling forms)
	mux.HandleFunc("/api/discover", func(w http.ResponseWriter, r *http.Request) {
		peers := reg.LivePeers()
		if len(peers) == 0 {
			fmt.Fprint(w, nodesCSV)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, strings.Join(peers, ","))
	})

	addr := ":" + port
	fmt.Printf("DecentraVault GUI running at http://localhost:%s\n", port)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start GUI: %v\n", err)
		os.Exit(1)
	}
}
