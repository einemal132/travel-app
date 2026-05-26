package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	mailNewDir    = "/home/exedev/Maildir/new"
	mailCurDir    = "/home/exedev/Maildir/cur"
	parseEndpoint = "http://localhost:8080/api/parse-email"
	pendingFile   = "/home/exedev/travel-app/pending-emails.json"
)

type PendingEntry struct {
	Timestamp string          `json:"timestamp"`
	Filename  string          `json:"filename"`
	Subject   string          `json:"subject"`
	From      string          `json:"from"`
	Parsed    json.RawMessage `json:"parsed"`
}

func main() {
	log.Println("Email watcher starting...")
	log.Printf("Watching: %s\n", mailNewDir)
	log.Printf("Pending file: %s\n", pendingFile)

	// Ensure directories exist
	for _, dir := range []string{mailNewDir, mailCurDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("Failed to create directory %s: %v", dir, err)
		}
	}

	// Process any existing files first
	entries, err := os.ReadDir(mailNewDir)
	if err != nil {
		log.Fatalf("Failed to read mail directory: %v", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			processEmail(filepath.Join(mailNewDir, entry.Name()))
		}
	}

	// Set up inotify
	fd, err := syscall.InotifyInit()
	if err != nil {
		log.Fatalf("Failed to initialize inotify: %v", err)
	}
	defer syscall.Close(fd)

	_, err = syscall.InotifyAddWatch(fd, mailNewDir, syscall.IN_CREATE|syscall.IN_MOVED_TO)
	if err != nil {
		log.Fatalf("Failed to add inotify watch: %v", err)
	}

	log.Println("Watching for new emails...")

	buf := make([]byte, 4096)
	for {
		n, err := syscall.Read(fd, buf)
		if err != nil {
			log.Printf("Error reading inotify events: %v", err)
			continue
		}

		offset := 0
		for offset < n {
			event := (*syscall.InotifyEvent)(unsafe.Pointer(&buf[offset]))
			nameBytes := buf[offset+syscall.SizeofInotifyEvent : offset+syscall.SizeofInotifyEvent+int(event.Len)]
			// Trim null bytes
			nameBytes = bytes.TrimRight(nameBytes, "\x00")
			name := string(nameBytes)

			if name != "" {
				// Small delay to ensure file is fully written
				time.Sleep(100 * time.Millisecond)
				fullPath := filepath.Join(mailNewDir, name)
				processEmail(fullPath)
			}

			offset += syscall.SizeofInotifyEvent + int(event.Len)
		}
	}
}

func processEmail(path string) {
	log.Printf("Processing: %s", path)

	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Error reading %s: %v", path, err)
		return
	}

	// Parse MIME message to extract text body
	msg, err := mail.ReadMessage(bytes.NewReader(data))
	var textBody string
	var subject, from string

	if err != nil {
		// Not a valid MIME message, treat entire content as text
		log.Printf("Not a valid MIME message, using raw content: %v", err)
		textBody = string(data)
	} else {
		subject = msg.Header.Get("Subject")
		from = msg.Header.Get("From")
		textBody = extractTextBody(msg)
	}

	if strings.TrimSpace(textBody) == "" {
		log.Printf("No text content found in %s", path)
		return
	}

	// Include subject in the text for better parsing
	fullText := textBody
	if subject != "" {
		fullText = "Subject: " + subject + "\n\n" + textBody
	}

	// POST to parse endpoint
	reqBody, _ := json.Marshal(map[string]string{"raw_email": fullText})
	resp, err := http.Post(parseEndpoint, "application/json", bytes.NewReader(reqBody))
	if err != nil {
		log.Printf("Error posting to parse endpoint: %v", err)
		return
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading parse response: %v", err)
		return
	}

	if resp.StatusCode != 200 {
		log.Printf("Parse endpoint returned %d: %s", resp.StatusCode, string(respBody))
		return
	}

	// Append to pending file
	entry := PendingEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Filename:  filepath.Base(path),
		Subject:   subject,
		From:      from,
		Parsed:    json.RawMessage(respBody),
	}

	if err := appendToPending(entry); err != nil {
		log.Printf("Error saving to pending file: %v", err)
		return
	}

	// Move email to cur/
	destPath := filepath.Join(mailCurDir, filepath.Base(path))
	if err := os.Rename(path, destPath); err != nil {
		log.Printf("Error moving email to cur: %v", err)
		return
	}

	log.Printf("Processed and moved: %s -> %s", filepath.Base(path), mailCurDir)
}

func extractTextBody(msg *mail.Message) string {
	contentType := msg.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "text/plain"
	}

	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		// Fallback: read body directly
		body, _ := io.ReadAll(msg.Body)
		return string(body)
	}

	if strings.HasPrefix(mediaType, "text/plain") {
		body, _ := io.ReadAll(msg.Body)
		return string(body)
	}

	if strings.HasPrefix(mediaType, "text/html") {
		body, _ := io.ReadAll(msg.Body)
		return stripHTML(string(body))
	}

	if strings.HasPrefix(mediaType, "multipart/") {
		boundary := params["boundary"]
		if boundary == "" {
			body, _ := io.ReadAll(msg.Body)
			return string(body)
		}
		return readMultipart(msg.Body, boundary)
	}

	// Unknown content type, try reading as text
	body, _ := io.ReadAll(msg.Body)
	return string(body)
}

func readMultipart(r io.Reader, boundary string) string {
	mr := multipart.NewReader(r, boundary)
	var textParts []string

	for {
		part, err := mr.NextPart()
		if err != nil {
			break
		}

		partType := part.Header.Get("Content-Type")
		if partType == "" {
			partType = "text/plain"
		}

		pMediaType, pParams, err := mime.ParseMediaType(partType)
		if err != nil {
			continue
		}

		if strings.HasPrefix(pMediaType, "text/plain") {
			body, _ := io.ReadAll(part)
			textParts = append(textParts, string(body))
		} else if strings.HasPrefix(pMediaType, "text/html") {
			body, _ := io.ReadAll(part)
			textParts = append(textParts, stripHTML(string(body)))
		} else if strings.HasPrefix(pMediaType, "multipart/") {
			if b := pParams["boundary"]; b != "" {
				textParts = append(textParts, readMultipart(part, b))
			}
		}
	}

	if len(textParts) > 0 {
		return textParts[0] // Prefer first text/plain part
	}
	return ""
}

func stripHTML(html string) string {
	// Basic HTML to text: remove tags, decode common entities
	result := html

	// Remove script and style blocks
	for _, tag := range []string{"script", "style"} {
		for {
			start := strings.Index(strings.ToLower(result), "<"+tag)
			if start == -1 {
				break
			}
			end := strings.Index(strings.ToLower(result[start:]), "</"+tag+">")
			if end == -1 {
				break
			}
			result = result[:start] + result[start+end+len(tag)+3:]
		}
	}

	// Replace <br> and <p> with newlines
	for _, br := range []string{"<br>", "<br/>", "<br />", "</p>", "</div>", "</tr>"} {
		result = strings.ReplaceAll(strings.ToLower(result), br, "\n")
	}

	// Remove remaining tags
	var out strings.Builder
	inTag := false
	for _, ch := range result {
		if ch == '<' {
			inTag = true
			continue
		}
		if ch == '>' {
			inTag = false
			continue
		}
		if !inTag {
			out.WriteRune(ch)
		}
	}

	// Decode common HTML entities
	text := out.String()
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&quot;", "\"")
	text = strings.ReplaceAll(text, "&#39;", "'")
	text = strings.ReplaceAll(text, "&nbsp;", " ")

	return text
}

func appendToPending(entry PendingEntry) error {
	// Read existing entries
	var entries []PendingEntry

	data, err := os.ReadFile(pendingFile)
	if err == nil {
		json.Unmarshal(data, &entries) // ignore error for empty/corrupt file
	}

	entries = append(entries, entry)

	// Write back
	out, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling pending entries: %w", err)
	}

	return os.WriteFile(pendingFile, out, 0644)
}
