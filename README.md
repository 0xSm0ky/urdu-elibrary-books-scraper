# Urdu EPUB Downloader

A dynamic Go application that fetches Urdu books from the Urdu E-Library API and downloads them automatically.

## Features

✅ **Dynamic API Fetching** - Fetches book data directly from API without needing local JSON files
✅ **Automatic Downloads** - Downloads all books to a `downloads` folder
✅ **Smart Skipping** - Skips already downloaded files
✅ **Retry Logic** - Automatically retries failed downloads up to 3 times
✅ **Progress Tracking** - Shows download progress with emojis
✅ **Zero Configuration** - Just run and it works!

## Installation

### Prerequisites
- Go 1.16 or higher

### Build

```bash
go build -o epub-downloader.exe
```

## Usage

### Simple Run (Recommended)
```bash
go run main.go
```

Or run the compiled executable:
```bash
./epub-downloader.exe
```

This will:
1. 📥 Fetch books from API: `https://www.urdu-elibrary.com/api/Book/GetBookListing`
2. 📂 Create a `books` folder
3. ⬇️ Download all books with their Urdu titles
4. ✅ Show progress and completion stats

## How It Works

```
1. Load Books
   └─ Fetches from API endpoint
   └─ Parses JSON (categories or direct books)

2. Download Books
   └─ Creates downloads folder
   └─ Downloads each EPUB file
   └─ Names files with Urdu titles
   └─ Skips already downloaded books
   └─ Retries failed downloads

3. Progress
   └─ Shows real-time progress
   └─ Final statistics
```

## File Structure

```
urdu-epub-download/
├── main.go              # Main application code
├── Book.json            # (Optional) Local book data
├── GetBookListing.json  # (Optional) Local book listing
├── books/               # Downloaded books (created automatically)
└── README.md            # This file
```

## Configuration

The API endpoint and download base URL are configured in `main.go`:

```go
const (
    apiURL          = "https://www.urdu-elibrary.com/api/Book/GetBookListing"
    downloadBaseURL = "https://www.urdu-elibrary.com/EncryptedBooks/EPubBooks/"
    downloadDir     = "books"
)
```

## Example Output

```
🚀 Urdu EPUB Downloader
========================

📥 Fetching books from API...
✅ Successfully loaded 112 books

📂 Creating downloads folder...
⬇️  Starting downloads...

[1/112] 📖 پھول بن
       ✅ Downloaded
[2/112] 📖 دوسری کتاب
       ✅ Downloaded
[3/112] 📖 تیسری کتاب
       ⏭️  SKIPPED: (exists)

========================
✅ Downloaded: 110
❌ Failed: 2
📁 Location: books
```

## Data Source

Books are fetched from the **Urdu E-Library** API:
- API: https://www.urdu-elibrary.com/api/Book/GetBookListing
- Download Server: https://www.urdu-elibrary.com/EncryptedBooks/EPubBooks/

## Error Handling

- **Network Errors**: Automatically retries up to 3 times with delays
- **Missing Media**: Skips books without EPUB files
- **Existing Files**: Skips already downloaded books
- **File Write Errors**: Cleans up partially downloaded files

## Troubleshooting

### "Bad status" errors
- The API might be temporarily down
- Check your internet connection
- Try again in a few minutes

### Slow Downloads
- Downloads depend on network speed and server availability
- The program uses retry logic with exponential backoff for reliability

### Disk Space
- Ensure you have enough disk space for all books
- Average EPUB size: 1-5 MB per book

## Requirements

- Go 1.16+
- Internet connection
- Disk space for books

## License

This project is for educational purposes. Please respect the copyright of the Urdu E-Library.

## Support

For issues or questions about the books, visit: https://www.urdu-elibrary.com/
