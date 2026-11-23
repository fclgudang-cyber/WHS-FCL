package oss

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

type GenerateFileNameType string

const (
	GenerateFileNameTypeUUID          GenerateFileNameType = "uuid"
	GenerateFileNameTypeContentSHA256 GenerateFileNameType = "content_sha256"
	GenerateFileNameTypeHMACContent   GenerateFileNameType = "hmac_content"
	GenerateFileNameTypeTimeBase      GenerateFileNameType = "time_base"
)

const (
	BucketImages = "images"
	BucketVideos = "videos"
	BucketAudios = "audios"
	BucketDocs   = "docs"
	BucketFiles  = "files"
)

var staticHMACSecret = []byte("0123456789abcdef0123456789abcdef") // 32 bytes secret for HMAC

// ContentTypeToBucketName gets the bucket name from the file type
func ContentTypeToBucketName(contentType string) string {
	if strings.TrimSpace(contentType) == "" {
		return BucketFiles
	}

	// Parse the media type, ignoring parameters (e.g., charset)
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mt = strings.ToLower(strings.TrimSpace(contentType))
	} else {
		mt = strings.ToLower(mt)
	}

	parts := strings.SplitN(mt, "/", 2)
	if len(parts) != 2 {
		return BucketFiles
	}

	main := parts[0]
	sub := parts[1]

	switch main {
	case "image":
		return BucketImages
	case "video":
		return BucketVideos
	case "audio":
		return BucketAudios
	case "text":
		return BucketDocs
	case "application":
		// Common document/office types map to docs; everything else to files
		switch sub {
		case "pdf", "json":
			return BucketDocs
		default:
			if strings.HasPrefix(sub, "vnd.ms-") ||
				strings.Contains(sub, "officedocument") ||
				strings.Contains(sub, "word") ||
				strings.Contains(sub, "excel") ||
				strings.Contains(sub, "powerpoint") {
				return BucketDocs
			}
			return BucketFiles
		}
	default:
		return BucketFiles
	}
}

// FileExtensionToBucketName gets the bucket name from the file extension
func FileExtensionToBucketName(ext string) string {
	if strings.TrimSpace(ext) == "" {
		return BucketFiles
	}

	s := strings.TrimSpace(ext)

	// If it looks like a MIME type, reuse ContentTypeToBucketName
	if strings.Contains(s, "/") {
		return ContentTypeToBucketName(s)
	}

	e := strings.ToLower(strings.TrimPrefix(s, "."))

	switch e {
	// images
	case "jpg", "jpeg", "png", "gif", "webp", "bmp", "ico", "svg", "tif", "tiff", "heic":
		return BucketImages
	// videos
	case "mp4", "webm", "mov", "mkv", "avi", "flv", "mpeg", "mpg":
		return BucketVideos
	// audios
	case "mp3", "wav", "ogg", "m4a", "flac", "aac":
		return BucketAudios
	// text / docs
	case "txt", "html", "htm", "css", "js", "csv", "md", "xml", "json":
		return BucketDocs
	// common office / documents
	case "pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx":
		return BucketDocs
	// archives / binaries -> defaults to files (can be changed to archives as needed)
	case "zip", "tar", "gz", "tgz", "7z", "rar", "bz2", "bin", "exe":
		return BucketFiles
	default:
		return BucketFiles
	}
}

// ContentTypeToFileExtension gets the file extension from the file type
func ContentTypeToFileExtension(contentType string) string {
	if strings.TrimSpace(contentType) == "" {
		return ""
	}

	// Ignore parameters (e.g., charset) and convert to lowercase
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mt = strings.ToLower(strings.TrimSpace(contentType))
	} else {
		mt = strings.ToLower(mt)
	}

	// Common type mappings
	switch mt {
	// images
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/bmp":
		return ".bmp"
	case "image/x-icon", "image/vnd.microsoft.icon":
		return ".ico"
	case "image/svg+xml":
		return ".svg"

	// video
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	case "video/quicktime":
		return ".mov"
	case "video/x-matroska", "video/mkv":
		return ".mkv"

	// audio
	case "audio/mpeg":
		return ".mp3"
	case "audio/wav", "audio/x-wav":
		return ".wav"
	case "audio/ogg", "audio/vorbis":
		return ".ogg"
	case "audio/mp4":
		return ".m4a"

	// text
	case "text/plain":
		return ".txt"
	case "text/html":
		return ".html"
	case "text/css":
		return ".css"
	case "text/csv":
		return ".csv"
	case "text/xml":
		return ".xml"

	// JavaScript
	case "text/javascript", "application/javascript", "application/x-javascript":
		return ".js"

	// Lua
	case "text/x-lua", "application/x-lua":
		return ".lua"

	// Python
	case "text/x-python", "application/x-python", "text/python":
		return ".py"

	// Shell scripts
	case "text/x-shellscript", "application/x-sh", "application/x-shellscript", "text/x-sh", "text/x-bash", "application/x-bash":
		return ".sh"

	// application / documents / archives
	case "application/pdf":
		return ".pdf"
	case "application/json":
		return ".json"
	case "application/zip":
		return ".zip"
	case "application/x-tar":
		return ".tar"
	case "application/gzip", "application/x-gzip":
		return ".gz"
	case "application/x-7z-compressed", "application/7z":
		return ".7z"
	case "application/msword":
		return ".doc"
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return ".docx"
	case "application/vnd.ms-excel":
		return ".xls"
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return ".xlsx"
	case "application/vnd.ms-powerpoint":
		return ".ppt"
	case "application/vnd.openxmlformats-officedocument.presentationml.presentation":
		return ".pptx"
	case "application/octet-stream":
		return ".bin"
	}

	// Fallback: try to obtain the extension using the standard library
	exts, _ := mime.ExtensionsByType(mt)
	if len(exts) > 0 {
		ext := exts[0]
		if !strings.HasPrefix(ext, ".") {
			return "." + ext
		}
		return ext
	}

	// Unknown type: return an empty string (the caller can decide what to do)
	return ""
}

// DetectFileType infers the MIME type and extension (with a leading dot) from file content.
// Input: a byte slice of the file content (the whole file or just its first bytes).
// Output: mimeType (e.g., "image/png") and ext (e.g., ".png", or an empty string if unknown).
func DetectFileType(fileContent []byte) (mimeType, ext string) {
	// Use the first 512 bytes for http.DetectContentType
	head := fileContent
	if len(head) > 512 {
		head = head[:512]
	}
	mimeType = http.DetectContentType(head)

	// Check common magic headers first
	switch {
	case len(fileContent) >= 8 && bytes.Equal(fileContent[:8], []byte("\x89PNG\r\n\x1a\n")):
		return "image/png", ".png"
	case len(fileContent) >= 3 && bytes.Equal(fileContent[:3], []byte{0xff, 0xd8, 0xff}):
		// JPG can start with FF D8 FF
		return "image/jpeg", ".jpg"
	case len(fileContent) >= 6 && (bytes.Equal(fileContent[:6], []byte("GIF87a")) || bytes.Equal(fileContent[:6], []byte("GIF89a"))):
		return "image/gif", ".gif"
	case len(fileContent) >= 5 && bytes.Equal(fileContent[:5], []byte("%PDF-")):
		return "application/pdf", ".pdf"
	case len(fileContent) >= 4 && bytes.Equal(fileContent[:4], []byte("PK\x03\x04")):
		// zip-based formats such as zip / docx / xlsx / jar default to .zip
		return "application/zip", ".zip"
	case len(fileContent) >= 12 && bytes.Equal(fileContent[4:8], []byte("ftyp")):
		// The ftyp box is common in MP4/ISO media files; finer detection requires reading the brand field
		return "video/mp4", ".mp4"
	case len(fileContent) >= 3 && bytes.Equal(fileContent[:3], []byte("ID3")):
		return "audio/mpeg", ".mp3"
	case len(fileContent) >= 2 && fileContent[0] == 0xFF && (fileContent[1]&0xE0) == 0xE0:
		// Another MP3 frame header check (0xFF Ex)
		return "audio/mpeg", ".mp3"
	case len(fileContent) >= 12 && bytes.Equal(fileContent[:4], []byte("RIFF")) && bytes.Equal(fileContent[8:12], []byte("WAVE")):
		return "audio/wav", ".wav"
	case len(fileContent) >= 2 && bytes.Equal(fileContent[:2], []byte("BM")):
		return "image/bmp", ".bmp"
	}

	// If no magic header matched, try to obtain the extension from the http.DetectContentType MIME type
	if mimeType != "" {
		exts, _ := mime.ExtensionsByType(mimeType)
		if len(exts) > 0 {
			ext = exts[0]
			// mime.ExtensionsByType may return multiple extensions; take the first
			return mimeType, ext
		}
	}

	// Additional simple mappings (when the mime mapping is unavailable)
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		// Try mapping common image types
		if mimeType == "image/svg+xml" {
			return mimeType, ".svg"
		}
	case strings.HasPrefix(mimeType, "video/"):
		if mimeType == "video/mp4" {
			return mimeType, ".mp4"
		}
	case strings.HasPrefix(mimeType, "audio/"):
		if mimeType == "audio/mpeg" {
			return mimeType, ".mp3"
		}
	}

	// Unknown extension: return the detected mimeType (ext is empty)
	return mimeType, ""
}

// GeneraUUIDFileName generates a UUID-based file name.
// - Description: generates a UUID without hyphens (128-bit random/unique).
// - Pros: virtually no collisions, content-independent, fast, secure (no content fingerprint leak).
// - Cons: long names, not time-sortable, cannot be used for content deduplication.
// - Use cases: general high-concurrency scenarios where deduplication is not needed and
//   minimal collision risk is desired.
func GeneraUUIDFileName(fileExt string) string {
	// Generate a UUID and remove the hyphens
	name := strings.ReplaceAll(uuid.New().String(), "-", "")

	// Ensure the extension has no leading dot
	cleanExt := strings.TrimPrefix(fileExt, ".")
	if cleanExt == "" {
		return name
	}

	return fmt.Sprintf("%s.%s", name, cleanExt)
}

// GeneraContentSHA265FileName generates a content-SHA256-based file name.
// - Description: the SHA-256 hexadecimal digest of the content (plaintext hash).
// - Pros: deterministic, extremely low collision risk, easy deduplication and verification.
// - Cons: vulnerable to offline matching (leaks a content fingerprint); requires reading and
//   hashing the whole file (I/O and CPU cost).
// - Use cases: deduplication, cache hits, verifiable content, but not privacy-sensitive public keys.
func GeneraContentSHA265FileName(fileContent []byte, fileExt string) string {
	// Compute the SHA256 digest of the content and encode it as a hex string
	sum := sha256.Sum256(fileContent)
	hash := hex.EncodeToString(sum[:])

	// Remove the leading dot from the extension
	cleanExt := strings.TrimPrefix(fileExt, ".")
	if cleanExt == "" {
		return hash
	}

	return fmt.Sprintf("%s.%s", hash, cleanExt)
}

// GenerateHMACContentFileName generates an HMAC-content-based file name.
// - Description: first hash the content with SHA-256, then HMAC the result with a secret.
// - Pros: consistent for the same content (deduplicable), but cannot be matched offline without
//   the secret; good resistance to probing (hides the content fingerprint).
// - Cons: requires managing the secret (compromise invalidates it); moderate cost (one hash + HMAC).
// - Use cases: scenarios needing deduplication while preventing hashes from being guessed/probed.
func GenerateHMACContentFileName(secret []byte, fileContent []byte, fileExt string) string {
	// First compute the content SHA256
	sum := sha256.Sum256(fileContent)

	// HMAC it with the secret
	mac := hmac.New(sha256.New, secret)
	mac.Write(sum[:])
	h := mac.Sum(nil)
	name := hex.EncodeToString(h)

	cleanExt := strings.TrimPrefix(fileExt, ".")
	if cleanExt == "" {
		return name
	}
	return fmt.Sprintf("%s.%s", name, cleanExt)
}

// GeneraTimeBaseFileName generates a timestamp-based file name.
// - Description: timestamp (seconds) + a short random suffix (currently 8 hex chars).
// - Pros: readable, time-sortable, cheap to generate.
// - Cons: higher collision risk under high concurrency within the same second (8 hex ≈ 32 bits of
//   entropy); cannot be used for content deduplication; exposes timing information.
// - Use cases: audits/time-based lookups, moderate concurrency, or switching to UnixNano/longer
//   suffixes/ULID.
// - Improvement suggestions: use UnixNano, increase the random suffix to 16 hex chars/a full UUID,
//   or use ULID (time-ordered with high entropy).
func GeneraTimeBaseFileName(fileExt string) string {
	// Remove the leading dot from the extension
	cleanExt := strings.TrimPrefix(fileExt, ".")

	// Use the first 8 characters of a hyphen-less UUID as the random suffix
	suffix := strings.ReplaceAll(uuid.New().String(), "-", "")
	if len(suffix) > 8 {
		suffix = suffix[:8]
	}

	timestamp := time.Now().UnixNano()

	if cleanExt == "" {
		return fmt.Sprintf("%d_%s", timestamp, suffix)
	}

	return fmt.Sprintf("%d_%s.%s", timestamp, suffix, cleanExt)
}

// GenerateFileName generates a file name
func GenerateFileName(fileExt string, typ GenerateFileNameType) string {
	switch typ {
	case GenerateFileNameTypeTimeBase:
		// Readable and time-sortable
		return GeneraTimeBaseFileName(fileExt)
	default:
		// Default UUID: maximum uniqueness, low latency, high concurrency, content-independent
		return GeneraUUIDFileName(fileExt)
	}
}

// GenerateObjectName generates an object name
func GenerateObjectName(fileDirectory string, fileExt string, typ GenerateFileNameType) string {
	// Generate the file name
	name := GenerateFileName(fileExt, typ)

	// Trim leading/trailing slashes to avoid double slashes or object names starting with a slash
	dir := strings.Trim(fileDirectory, "/")

	if dir == "" {
		return name
	}
	return dir + "/" + name
}

func EnsureObjectName(fileDirectory, sourceFileName, contentType string, typ GenerateFileNameType) string {
	if typ == "" {
		typ = GenerateFileNameTypeUUID
	}
	fileExt := EnsureFileExtension(sourceFileName, contentType)
	return GenerateObjectName(fileDirectory, fileExt, typ)
}

// JoinObjectName joins an object name
func JoinObjectName(contentType string, filePath, fileName *string) (string, string) {
	fileSuffix := ContentTypeToFileExtension(contentType)

	var _fileName string
	if fileName == nil {
		_fileName = uuid.New().String() + fileSuffix
	} else {
		_fileName = *fileName
	}

	var objectName string
	if filePath != nil {
		objectName = *filePath + "/" + _fileName
	} else {
		objectName = _fileName
	}

	return objectName, _fileName
}

// JoinObjectUrl joins an object URL
func JoinObjectUrl(endpoint, bucketName, objectName string) string {
	trimmedEndpoint := strings.TrimRight(endpoint, "/")
	trimmedBucket := strings.Trim(bucketName, "/")
	trimmedObject := strings.TrimLeft(objectName, "/")

	return fmt.Sprintf("%s/%s/%s", trimmedEndpoint, trimmedBucket, trimmedObject)
}

// ReplaceEndpointHost replaces the host part of a URL
func ReplaceEndpointHost(rawURL, host, endpoint string) string {
	if rawURL == "" || host == "" {
		return rawURL
	}
	return strings.Replace(rawURL, endpoint, host, -1)
}

func ExtractFileExtension(fileName string) string {
	// Find the last dot as the extension separator (a leading dot does not count)
	idx := strings.LastIndex(fileName, ".")
	if idx <= 0 {
		// No extension or the dot is at the start
		return ""
	}

	ext := strings.ToLower(fileName[idx+1:])
	return ext
}

// EnsureFileExtension ensures a file extension exists, inferring it from the file name and
// then the content type. With streaming uploads it no longer sniffs the file content; if
// nothing is found, it falls back to "bin".
func EnsureFileExtension(fileName, contentType string) string {
	ext := ExtractFileExtension(fileName)
	if ext != "" {
		return ext
	}

	ext = ContentTypeToFileExtension(contentType)
	if ext != "" {
		return ext
	}

	return "bin"
}

// SetDownloadRange sets the download range
func SetDownloadRange(opts *minio.GetObjectOptions, start, end *int64) {
	if opts == nil {
		return
	}

	if start != nil && end != nil {
		_ = opts.SetRange(*start, *end)
	} else if start != nil {
		_ = opts.SetRange(*start, 0)
	} else if end != nil {
		_ = opts.SetRange(0, *end)
	}
}
