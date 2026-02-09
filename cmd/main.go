package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"decentravault/internal/client"
	"decentravault/internal/crypto"
	"decentravault/internal/storage"
	"decentravault/internal/web"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: decentravault <command> [arguments]")
		fmt.Println("Commands:")
		fmt.Println("  node              Start a storage node")
		fmt.Println("  upload            Upload a file")
		fmt.Println("  download          Download a file")
		fmt.Println("  mnemonic          Generate a new BIP-39 mnemonic phrase")
		fmt.Println("  gui               Start the web dashboard")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "node":
		nodeCmd := flag.NewFlagSet("node", flag.ExitOnError)
		port := nodeCmd.String("port", "8080", "Port to run the storage node on")
		nodeCmd.Parse(os.Args[2:])
		fmt.Printf("Starting storage node on port %s...\n", *port)
		storage.StartNode(*port)

	case "mnemonic":
		phrase, err := crypto.GenerateMnemonic()
		if err != nil {
			log.Fatalf("Failed to generate mnemonic: %v", err)
		}
		fmt.Println("=== WARNING: SAVE THIS PHRASE SECURELY ===")
		fmt.Println("If you lose this phrase, your data is permanently lost.")
		fmt.Println(phrase)
		fmt.Println("==========================================")

	case "upload":
		uploadCmd := flag.NewFlagSet("upload", flag.ExitOnError)
		file := uploadCmd.String("file", "", "Path to the file to upload")
		nodesFlag := uploadCmd.String("nodes", "http://localhost:8080", "Comma-separated list of storage node URLs")
		password := uploadCmd.String("password", "", "Encryption password (or use --mnemonic)")
		mnemonic := uploadCmd.String("mnemonic", "", "BIP-39 Mnemonic phrase for encryption")
		uploadCmd.Parse(os.Args[2:])

		if *file == "" || (*password == "" && *mnemonic == "") {
			log.Fatal("Usage: decentravault upload --file <path> [--password <pwd> | --mnemonic <phrase>] [--nodes <url1,url2>]")
		}

		nodes := strings.Split(*nodesFlag, ",")
		err := client.UploadFile(*file, *password, *mnemonic, nodes)
		if err != nil {
			log.Fatalf("Upload failed: %v", err)
		}
		fmt.Println("Upload completed successfully.")

	case "download":
		downloadCmd := flag.NewFlagSet("download", flag.ExitOnError)
		manifest := downloadCmd.String("manifest", "", "Path to the manifest file")
		nodesFlag := downloadCmd.String("nodes", "http://localhost:8080", "Comma-separated list of storage node URLs")
		password := downloadCmd.String("password", "", "Decryption password (or use --mnemonic)")
		mnemonic := downloadCmd.String("mnemonic", "", "BIP-39 Mnemonic phrase for decryption")
		downloadCmd.Parse(os.Args[2:])

		if *manifest == "" || (*password == "" && *mnemonic == "") {
			log.Fatal("Usage: decentravault download --manifest <path> [--password <pwd> | --mnemonic <phrase>] [--nodes <url1,url2>]")
		}

		nodes := strings.Split(*nodesFlag, ",")
		err := client.DownloadFile(*manifest, *password, *mnemonic, nodes)
		if err != nil {
			log.Fatalf("Download failed: %v", err)
		}
		fmt.Println("Download completed successfully.")

	case "gui":
		guiCmd := flag.NewFlagSet("gui", flag.ExitOnError)
		port := guiCmd.String("port", "3000", "Port to run the web dashboard on")
		nodesFlag := guiCmd.String("nodes", "http://localhost:8080,http://localhost:8081,http://localhost:8082", "Comma-separated list of storage node URLs")
		guiCmd.Parse(os.Args[2:])
		web.StartGUI(*port, *nodesFlag)

	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}
}
