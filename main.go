package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Media struct {
	FileName string `json:"FileName"`
	IsSample bool   `json:"IsSample"`
	Book_Id  int    `json:"Book_Id"`
	Id       int    `json:"Id"`
}

type Book struct {
	Id         int     `json:"Id"`
	Title      string  `json:"Title"`
	Title_Urdu string  `json:"Title_Urdu"`
	Media      []Media `json:"Media"`
}

type Category struct {
	Id    int    `json:"Id"`
	Name  string `json:"Name"`
	Books []Book `json:"Books"`
}

// Config holds the configuration for the application
type Config struct {
	JSONSource       string
	DownloadBaseURL  string
	DownloadDir      string
	RequestTimeout   time.Duration
	MaxRetries       int
}

func main() {
	downloadMode := flag.Bool("download", false, "Download EPUB files")
	renameMode := flag.Bool("rename", false, "Rename UUID files to Urdu names")
	cleanupMode := flag.Bool("cleanup", false, "Delete UUID-named files after renaming")
	verifyMode := flag.Bool("verify", false, "Verify all books are downloaded")
	jsonSource := flag.String("json", "https://www.urdu-elibrary.com/api/Book/GetBookListing", "JSON source (file path or API URL)")
	baseURL := flag.String("url", "https://www.urdu-elibrary.com/EncryptedBooks/EPubBooks/", "Base URL for downloading books")
	downloadDir := flag.String("dir", "books", "Download directory")
	flag.Parse()

	// Create configuration
	config := &Config{
		JSONSource:      *jsonSource,
		DownloadBaseURL: *baseURL,
		DownloadDir:     *downloadDir,
		RequestTimeout:  30 * time.Second,
		MaxRetries:      3,
	}

	// Load books from JSON source (file or API)
	fmt.Printf("Loading books from: %s\n", config.JSONSource)
	allBooks, err := loadBooksFromSource(config.JSONSource)
	if err != nil {
		fmt.Printf("Error loading books: %v\n", err)
		return
	}

	fmt.Printf("Successfully loaded %d books\n\n", len(allBooks))

	if *downloadMode {
		downloadFilesWithConfig(allBooks, config)
	} else if *renameMode {
		renameFiles(allBooks, config)
	} else if *cleanupMode {
		cleanupUUIDFiles(allBooks, config)
	} else if *verifyMode {
		verifyDownloads(allBooks, config)
	} else {
		downloadFilesWithConfig(allBooks, config)
	}
}

// loadBooksFromSource loads books from either a file path or API URL
func loadBooksFromSource(source string) ([]Book, error) {
	var data []byte
	var err error

	// Check if source is a URL or file path
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		fmt.Printf("Fetching from API: %s\n", source)
		data, err = fetchFromAPI(source)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch from API: %w", err)
		}
	} else {
		fmt.Printf("Reading from file: %s\n", source)
		data, err = os.ReadFile(source)
		if err != nil {
			return nil, fmt.Errorf("failed to read file: %w", err)
		}
	}

	// Try to unmarshal as Category array first (GetBookListing.json format)
	var categories []Category
	err = json.Unmarshal(data, &categories)
	if err == nil && len(categories) > 0 {
		// Successfully unmarshalled as categories
		var allBooks []Book
		for _, category := range categories {
			allBooks = append(allBooks, category.Books...)
		}
		fmt.Printf("Loaded %d categories\n", len(categories))
		return allBooks, nil
	}

	// Try to unmarshal as Book array directly (Book.json format)
	var books []Book
	err = json.Unmarshal(data, &books)
	if err == nil && len(books) > 0 {
		fmt.Printf("Loaded %d books directly\n", len(books))
		return books, nil
	}

	return nil, fmt.Errorf("could not parse JSON as categories or books array")
}

// fetchFromAPI fetches data from an API endpoint
func fetchFromAPI(url string) ([]byte, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set User-Agent
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func renameFiles(allBooks []Book, config *Config) {
	fmt.Printf("Found %d books to rename\n\n", len(allBooks))

	renamedCount := 0
	skippedCount := 0
	notFoundCount := 0

	// Map to track duplicate counts
	duplicateCount := make(map[string]int)

	// Rename files
	for i, book := range allBooks {
		if len(book.Media) == 0 {
			continue
		}

		epubFileName := book.Media[0].FileName
		bookTitleUrdu := book.Title_Urdu

		// Skip empty Urdu titles
		if strings.TrimSpace(bookTitleUrdu) == "" {
			continue
		}

		// Create source and destination paths
		oldPath := filepath.Join(config.DownloadDir, epubFileName)

		// Check if old file exists
		if _, err := os.Stat(oldPath); os.IsNotExist(err) {
			notFoundCount++
			continue
		}

		// Handle duplicates by adding suffix
		newFileName := bookTitleUrdu + ".epub"
		duplicateCount[bookTitleUrdu]++

		if duplicateCount[bookTitleUrdu] > 1 {
			newFileName = bookTitleUrdu + " (" + fmt.Sprintf("%d", duplicateCount[bookTitleUrdu]) + ").epub"
		}

		newPath := filepath.Join(config.DownloadDir, newFileName)

		// Check if new file already exists
		if _, err := os.Stat(newPath); err == nil {
			fmt.Printf("[%d/%d] SKIPPED: %s (already exists)\n", i+1, len(allBooks), newFileName)
			skippedCount++
			continue
		}

		// Rename the file
		err := os.Rename(oldPath, newPath)
		if err != nil {
			fmt.Printf("[%d/%d] ERROR renaming %s: %v\n", i+1, len(allBooks), epubFileName, err)
		} else {
			fmt.Printf("[%d/%d] RENAMED: %s -> %s\n", i+1, len(allBooks), epubFileName, newFileName)
			renamedCount++
		}
	}

	fmt.Printf("\n=== Rename Complete ===\n")
	fmt.Printf("Total files renamed: %d\n", renamedCount)
	fmt.Printf("Total files skipped: %d\n", skippedCount)
	fmt.Printf("Total files not found: %d\n", notFoundCount)
}

func cleanupUUIDFiles(allBooks []Book, config *Config) {
	fmt.Printf("Cleaning up UUID-named files...\n\n")

	deletedCount := 0
	skippedCount := 0

	// List all files in downloads directory
	files, err := os.ReadDir(config.DownloadDir)
	if err != nil {
		fmt.Printf("Error reading downloads directory: %v\n", err)
		return
	}

	// Delete UUID-named files (36 character UUID + .epub)
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		fileName := file.Name()

		// Check if this is a UUID file format (8-4-4-4-12 hex characters followed by .epub)
		isUUID := len(fileName) == 40 && fileName[36:] == ".epub"
		if isUUID {
			// Verify it's actually hex characters
			uuidPart := fileName[:36]
			isValidUUID := true
			for i, ch := range uuidPart {
				if i == 8 || i == 13 || i == 18 || i == 23 {
					if ch != '-' {
						isValidUUID = false
						break
					}
				} else if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f')) {
					isValidUUID = false
					break
				}
			}

			if isValidUUID {
				filePath := filepath.Join(config.DownloadDir, fileName)
				err := os.Remove(filePath)
				if err != nil {
					fmt.Printf("ERROR deleting %s: %v\n", fileName, err)
					skippedCount++
				} else {
					fmt.Printf("DELETED: %s\n", fileName)
					deletedCount++
				}
			}
		}
	}

	fmt.Printf("\n=== Cleanup Complete ===\n")
	fmt.Printf("Total files deleted: %d\n", deletedCount)
	fmt.Printf("Total files skipped: %d\n", skippedCount)
}

func verifyDownloads(allBooks []Book, config *Config) {
	fmt.Printf("Verifying downloads...\n\n")

	downloadedCount := 0
	missingCount := 0
	var missingBooks []string

	// Check each book
	for i, book := range allBooks {
		if len(book.Media) == 0 {
			continue
		}

		bookTitleUrdu := book.Title_Urdu

		// Skip empty Urdu titles
		if strings.TrimSpace(bookTitleUrdu) == "" {
			continue
		}

		// Check if file exists with Urdu name
		urduFilePath := filepath.Join(config.DownloadDir, bookTitleUrdu+".epub")
		if _, err := os.Stat(urduFilePath); err == nil {
			downloadedCount++
			fmt.Printf("[%d/%d] ✓ %s\n", i+1, len(allBooks), bookTitleUrdu)
		} else {
			// Check for duplicates with suffix
			found := false
			for j := 2; j <= 10; j++ {
				dupFilePath := filepath.Join(config.DownloadDir, bookTitleUrdu+" ("+fmt.Sprintf("%d", j)+").epub")
				if _, err := os.Stat(dupFilePath); err == nil {
					downloadedCount++
					fmt.Printf("[%d/%d] ✓ %s (%d)\n", i+1, len(allBooks), bookTitleUrdu, j)
					found = true
					break
				}
			}

			if !found {
				missingCount++
				missingBooks = append(missingBooks, bookTitleUrdu)
				fmt.Printf("[%d/%d] ✗ MISSING: %s\n", i+1, len(allBooks), bookTitleUrdu)
			}
		}
	}

	fmt.Printf("\n=== Verification Complete ===\n")
	fmt.Printf("Total downloaded: %d\n", downloadedCount)
	fmt.Printf("Total missing: %d\n", missingCount)

	if missingCount > 0 {
		fmt.Printf("\nMissing books:\n")
		for _, book := range missingBooks {
			fmt.Printf("  - %s\n", book)
		}
	}
}

func downloadFilesWithConfig(allBooks []Book, config *Config) {
	fmt.Printf("Found %d books to download\n\n", len(allBooks))

	// Create downloads directory if it doesn't exist
	err := os.MkdirAll(config.DownloadDir, os.ModePerm)
	if err != nil {
		fmt.Printf("Error creating downloads directory: %v\n", err)
		return
	}

	successCount := 0
	errorCount := 0

	// Download each EPUB
	for i, book := range allBooks {
		bookTitle := book.Title
		bookTitleUrdu := book.Title_Urdu

		// Skip books without media files
		if len(book.Media) == 0 {
			fmt.Printf("[%d/%d] SKIPPED: %s (no media files)\n", i+1, len(allBooks), bookTitle)
			continue
		}

		// Get the first EPUB filename
		epubFileName := book.Media[0].FileName

		// Construct the URL using config
		url := config.DownloadBaseURL + epubFileName

		// Create Urdu filename with .epub extension
		urduFileName := bookTitleUrdu + ".epub"
		urduFilePath := filepath.Join(config.DownloadDir, urduFileName)

		// Download the file with retries
		fmt.Printf("[%d/%d] Downloading: %s\n", i+1, len(allBooks), bookTitle)
		err := downloadFileWithRetry(url, urduFilePath, config.MaxRetries, config.RequestTimeout)
		if err != nil {
			fmt.Printf("  ERROR: %v\n", err)
			errorCount++
		} else {
			fmt.Printf("  SUCCESS: Downloaded as %s\n", urduFileName)
			successCount++
		}
	}

	fmt.Printf("\n=== Download Complete ===\n")
	fmt.Printf("Total downloaded: %d\n", successCount)
	fmt.Printf("Total errors: %d\n", errorCount)
}

func downloadFileWithRetry(url, filepath string, maxRetries int, timeout time.Duration) error {
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := downloadFile(url, filepath, timeout)
		if err == nil {
			return nil
		}

		lastErr = err
		if attempt < maxRetries {
			fmt.Printf("  Retry %d/%d...\n", attempt, maxRetries-1)
			time.Sleep(time.Second * time.Duration(attempt))
		}
	}

	return lastErr
}

func downloadFile(url, filepath string, timeout time.Duration) error {
	client := &http.Client{
		Timeout: timeout,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set User-Agent to avoid being blocked
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	// Create the file
	out, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	// Copy response body to file
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		// Clean up the file if copy failed
		os.Remove(filepath)
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
