package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

const (
	defaultWriteSizeMB = 10
	defaultMountPath   = "/data"
	defaultInterval    = 1 * time.Minute
)

func main() {
	var (
		writeSizeMB = flag.Int("size", defaultWriteSizeMB, "Size of each file to write in MB")
		mountPath   = flag.String("path", defaultMountPath, "Path to the mounted volume")
		interval    = flag.Duration("interval", defaultInterval, "Interval between writes (e.g., 1m, 30s)")
	)
	flag.Parse()

	// Validate mount path exists
	if _, err := os.Stat(*mountPath); os.IsNotExist(err) {
		log.Fatalf("Mount path %s does not exist", *mountPath)
	}

	// Validate write size
	if *writeSizeMB <= 0 {
		log.Fatalf("Write size must be greater than 0, got %d MB", *writeSizeMB)
	}

	writeSizeBytes := int64(*writeSizeMB) * 1024 * 1024

	log.Printf("Starting writer application:")
	log.Printf("  Mount path: %s", *mountPath)
	log.Printf("  Write size: %d MB (%d bytes)", *writeSizeMB, writeSizeBytes)
	log.Printf("  Interval: %v", *interval)

	// Create data directory if it doesn't exist
	dataDir := filepath.Join(*mountPath, "data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	// Start writing files
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	// Write immediately on start
	writeFile(dataDir, writeSizeBytes, 0)

	counter := 1
	for range ticker.C {
		writeFile(dataDir, writeSizeBytes, counter)
		counter++
	}
}

func writeFile(dataDir string, sizeBytes int64, counter int) {
	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("data-%s-%d.bin", timestamp, counter)
	filepath := filepath.Join(dataDir, filename)

	file, err := os.Create(filepath)
	if err != nil {
		log.Printf("ERROR: Failed to create file %s: %v", filepath, err)
		return
	}
	defer file.Close()

	// Write data in chunks to avoid high memory usage
	chunkSize := int64(1024 * 1024) // 1MB chunks
	written := int64(0)
	chunk := make([]byte, chunkSize)

	for written < sizeBytes {
		remaining := sizeBytes - written
		if remaining < chunkSize {
			chunk = make([]byte, remaining)
		}

		n, err := file.Write(chunk)
		if err != nil {
			log.Printf("ERROR: Failed to write to file %s: %v", filepath, err)
			return
		}
		written += int64(n)
	}

	if err := file.Sync(); err != nil {
		log.Printf("ERROR: Failed to sync file %s: %v", filepath, err)
		return
	}

	stat, err := file.Stat()
	if err != nil {
		log.Printf("WARNING: Failed to stat file %s: %v", filepath, err)
	} else {
		log.Printf("SUCCESS: Written file %s (%d bytes)", filepath, stat.Size())
	}
}

