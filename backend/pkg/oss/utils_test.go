package oss

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestContentTypeToBucketName(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"image jpeg", "image/jpeg", "images"},
		{"image uppercase", "IMAGE/JPEG", "images"},
		{"image svg xml", "image/svg+xml", "images"},
		{"text plain with charset", "text/plain; charset=utf-8", "docs"},
		{"text html mixed case", "Text/HTML; Charset=UTF-8", "docs"},
		{"application pdf", "application/pdf", "docs"},
		{"application json", "application/json", "docs"},
		{"application word (openxml)", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", "docs"},
		{"application ms-excel", "application/vnd.ms-excel", "docs"},
		{"video mp4", "video/mp4", "videos"},
		{"audio mpeg", "audio/mpeg", "audios"},
		{"application octet-stream", "application/octet-stream", "files"},
		{"unknown no slash", "invalid-type", "files"},
		{"application unknown subtype", "application/unknown", "files"},
		{"empty input", "", "files"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ContentTypeToBucketName(tt.in)
			if got != tt.want {
				t.Errorf("ContentTypeToBucketName(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestFileExtensionToBucketName(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"image mime", "image/jpeg", BucketImages},
		{"jpg lowercase", "jpg", BucketImages},
		{"jpg uppercase with dot", ".JPG", BucketImages},
		{"png with dot", ".png", BucketImages},
		{"video mp4", "mp4", BucketVideos},
		{"video MP4 uppercase with dot", ".MP4", BucketVideos},
		{"audio mp3", "mp3", BucketAudios},
		{"js extension", "js", BucketDocs},
		{"json extension", "json", BucketDocs},
		{"pdf extension", "pdf", BucketDocs},
		{"text mime with charset", "text/plain; charset=utf-8", BucketDocs},
		{"application octet-stream mime", "application/octet-stream", BucketFiles},
		{"unknown extension", "unknownext", BucketFiles},
		{"empty input", "", BucketFiles},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := FileExtensionToBucketName(tt.in)
			if got != tt.want {
				t.Errorf("FileExtensionToBucketName(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestContentTypeToFileExtension_Rewritten(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"image jpeg", "image/jpeg", ".jpg"},
		{"image jpeg uppercase", "IMAGE/JPEG", ".jpg"},
		{"image svg xml", "image/svg+xml", ".svg"},
		{"image x-icon", "image/x-icon", ".ico"},
		{"text plain with charset", "text/plain; charset=utf-8", ".txt"},
		{"text html", "text/html", ".html"},
		{"text css", "text/css", ".css"},
		{"js text/javascript", "text/javascript", ".js"},
		{"js application/javascript", "application/javascript", ".js"},
		{"js x-javascript", "application/x-javascript", ".js"},
		{"lua text/x-lua", "text/x-lua", ".lua"},
		{"lua application/x-lua", "application/x-lua", ".lua"},
		{"python text/x-python", "text/x-python", ".py"},
		{"python application/x-python", "application/x-python", ".py"},
		{"shell text/x-shellscript", "text/x-shellscript", ".sh"},
		{"shell application/x-sh", "application/x-sh", ".sh"},
		{"video mp4", "video/mp4", ".mp4"},
		{"audio mpeg", "audio/mpeg", ".mp3"},
		{"application pdf", "application/pdf", ".pdf"},
		{"application json", "application/json", ".json"},
		{"application zip", "application/zip", ".zip"},
		{"application x-tar", "application/x-tar", ".tar"},
		{"application gzip", "application/gzip", ".gz"},
		{"application 7z", "application/x-7z-compressed", ".7z"},
		{"octet stream", "application/octet-stream", ".bin"},
		{"text xml fallback (mime.ExtensionsByType)", "text/xml", ".xml"},
		{"unknown application subtype", "application/unknown", ""},
		{"invalid mime without slash", "not-a-mime", ""},
		{"empty input", "", ""},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ContentTypeToFileExtension(tt.in)
			if got != tt.want {
				t.Errorf("ContentTypeToFileExtension(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestGeneraUUIDFileName_NoExt(t *testing.T) {
	got := GeneraUUIDFileName("")
	if len(got) != 32 {
		t.Fatalf("expected length 32, got %d (%q)", len(got), got)
	}
	matched, _ := regexp.MatchString(`^[0-9a-f]{32}$`, got)
	if !matched {
		t.Fatalf("expected 32 lowercase hex chars, got %q", got)
	}
}

func TestGeneraUUIDFileName_WithDotExt_Lowercase(t *testing.T) {
	got := GeneraUUIDFileName(".jpg")
	if !strings.HasSuffix(got, ".jpg") {
		t.Fatalf("expected suffix .jpg, got %q", got)
	}
	if len(got) != 32+1+3 {
		t.Fatalf("expected total length %d, got %d (%q)", 36, len(got), got)
	}
	matched, _ := regexp.MatchString(`^[0-9a-f]{32}\.jpg$`, got)
	if !matched {
		t.Fatalf("unexpected format: %q", got)
	}
}

func TestGeneraUUIDFileName_WithExt_NoLeadingDot_And_CasePreserved(t *testing.T) {
	got := GeneraUUIDFileName("txt")
	if !strings.HasSuffix(got, ".txt") {
		t.Fatalf("expected suffix .txt, got %q", got)
	}

	got2 := GeneraUUIDFileName(".JPG")
	if !strings.HasSuffix(got2, ".JPG") {
		t.Fatalf("expected suffix .JPG (case preserved), got %q", got2)
	}
	matched, _ := regexp.MatchString(`^[0-9a-f]{32}\.JPG$`, got2)
	if !matched {
		t.Fatalf("unexpected format for uppercase ext: %q", got2)
	}
}

func TestGeneraUUIDFileName_Uniqueness(t *testing.T) {
	a := GeneraUUIDFileName(".png")
	b := GeneraUUIDFileName(".png")
	if a == b {
		t.Fatalf("expected two generated names to differ, both: %q", a)
	}
	t.Logf("Generated names: %q and %q", a, b)
}

func TestGeneraContentSHA265FileName_NoExt(t *testing.T) {
	t.Parallel()
	// Known SHA256("hello") value
	want := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	got := GeneraContentSHA265FileName([]byte("hello"), "")
	if got != want {
		t.Fatalf("GeneraContentSHA265FileName(%q, %q) = %q, want %q", "hello", "", got, want)
	}
}

func TestGeneraContentSHA265FileName_WithDotExt(t *testing.T) {
	t.Parallel()
	got := GeneraContentSHA265FileName([]byte("some data"), ".txt")
	if !strings.HasSuffix(got, ".txt") {
		t.Fatalf("expected suffix .txt, got %q", got)
	}
	matched, _ := regexp.MatchString(`^[0-9a-f]{64}\.txt$`, got)
	if !matched {
		t.Fatalf("unexpected format: %q", got)
	}
	t.Logf("Generated name: %q", got)
}

func TestGeneraContentSHA265FileName_WithExt_NoLeadingDot_And_CasePreserved(t *testing.T) {
	t.Parallel()
	got := GeneraContentSHA265FileName([]byte("some data"), "JPG")
	if !strings.HasSuffix(got, ".JPG") {
		t.Fatalf("expected suffix .JPG, got %q", got)
	}
	matched, _ := regexp.MatchString(`^[0-9a-f]{64}\.JPG$`, got)
	if !matched {
		t.Fatalf("unexpected format for uppercase ext: %q", got)
	}
}

func TestGeneraContentSHA265FileName_DifferentContentDifferentName(t *testing.T) {
	t.Parallel()
	a := GeneraContentSHA265FileName([]byte("first"), ".bin")
	b := GeneraContentSHA265FileName([]byte("second"), ".bin")
	if a == b {
		t.Fatalf("expected different names for different content, both: %q", a)
	}
	// Verify the hash length and suffix
	if len(strings.TrimSuffix(a, ".bin")) != 64 || len(strings.TrimSuffix(b, ".bin")) != 64 {
		t.Fatalf("expected 64-hex hash prefix, got %q and %q", a, b)
	}
}

func TestGenerateHMACContentFileName_DeterministicAndMatchesManual(t *testing.T) {
	t.Parallel()
	secret := []byte("test-secret-123")
	content := []byte("hello hmac content")
	ext := ".bin"

	// Call the function under test
	got := GenerateHMACContentFileName(secret, content, ext)
	got2 := GenerateHMACContentFileName(secret, content, ext)
	if got != got2 {
		t.Fatalf("expected deterministic results, got %q and %q", got, got2)
	}

	// Compute the expected value manually (in the same way as the implementation)
	sum := sha256.Sum256(content)
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(sum[:])
	expected := hex.EncodeToString(mac.Sum(nil))
	expectedWithExt := expected + ".bin"

	if got != expectedWithExt {
		t.Fatalf("expected %q, got %q", expectedWithExt, got)
	}
}

func TestGenerateHMACContentFileName_NoExt_Format(t *testing.T) {
	t.Parallel()
	secret := []byte("s")
	content := []byte("payload")
	got := GenerateHMACContentFileName(secret, content, "")
	// Exactly 64 lowercase hexadecimal characters
	matched, _ := regexp.MatchString(`^[0-9a-f]{64}$`, got)
	if !matched {
		t.Fatalf("unexpected format without ext: %q", got)
	}
	t.Logf("Generated name without ext: %q", got)
}

func TestGenerateHMACContentFileName_WithExt_CasePreserved(t *testing.T) {
	t.Parallel()
	secret := []byte("s2")
	content := []byte("payload")
	got := GenerateHMACContentFileName(secret, content, ".txt")
	if !strings.HasSuffix(got, ".txt") {
		t.Fatalf("expected suffix .txt, got %q", got)
	}
	matched, _ := regexp.MatchString(`^[0-9a-f]{64}\.txt$`, got)
	if !matched {
		t.Fatalf("unexpected format with .txt ext: %q", got)
	}

	got2 := GenerateHMACContentFileName(secret, content, "JPG")
	if !strings.HasSuffix(got2, ".JPG") {
		t.Fatalf("expected suffix .JPG (case preserved), got %q", got2)
	}
	matched2, _ := regexp.MatchString(`^[0-9a-f]{64}\.JPG$`, got2)
	if !matched2 {
		t.Fatalf("unexpected format with JPG ext: %q", got2)
	}
}

func TestGenerateHMACContentFileName_DifferentSecretOrContent(t *testing.T) {
	t.Parallel()
	secretA := []byte("a")
	secretB := []byte("b")
	contentA := []byte("one")
	contentB := []byte("two")

	a := GenerateHMACContentFileName(secretA, contentA, ".bin")
	b := GenerateHMACContentFileName(secretB, contentA, ".bin")
	if a == b {
		t.Fatalf("expected different names for different secrets, both: %q", a)
	}
	t.Logf("Generated names with different secrets: %q and %q", a, b)

	c := GenerateHMACContentFileName(secretA, contentB, ".bin")
	if a == c {
		t.Fatalf("expected different names for different content, both: %q", a)
	}
	t.Logf("Generated names with different content: %q and %q", a, c)
}

func TestGeneraTimeBaseFileName_NoExt(t *testing.T) {
	got := GeneraTimeBaseFileName("")

	// Format: <timestamp>_<8hex>
	parts := strings.SplitN(got, "_", 2)
	if len(parts) != 2 {
		t.Fatalf("unexpected format, want timestamp_suffix, got: %q", got)
	}

	tsStr, suffix := parts[0], parts[1]

	// The timestamp can be parsed as an integer (possibly seconds/ms/ns); normalize it to seconds
	// and check it is close to now (5s tolerance)
	tsRaw, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		t.Fatalf("timestamp not integer: %q", tsStr)
	}

	// Normalize to seconds: very large values are likely milliseconds or nanoseconds
	ts := tsRaw
	switch {
	case tsRaw > 1e15:
		// very large -> nanoseconds
		ts = tsRaw / 1e9
	case tsRaw > 1e12:
		// medium large -> milliseconds
		ts = tsRaw / 1e3
	default:
		// already seconds
		ts = tsRaw
	}

	now := time.Now().Unix()
	if diff := now - ts; diff < -5 || diff > 5 {
		t.Fatalf("timestamp %d not within 5s of now %d", ts, now)
	}

	// suffix: 8 lowercase hexadecimal characters
	matched, _ := regexp.MatchString(`^[0-9a-f]{8}$`, suffix)
	if !matched {
		t.Fatalf("suffix not 8 hex chars: %q", suffix)
	}
}

func TestGeneraTimeBaseFileName_WithDotExt(t *testing.T) {
	t.Parallel()
	got := GeneraTimeBaseFileName(".txt")
	// Should end with ".txt"
	if !strings.HasSuffix(got, ".txt") {
		t.Fatalf("expected suffix .txt, got %q", got)
	}

	// Check the prefix format after removing the extension
	base := strings.TrimSuffix(got, ".txt")
	parts := strings.SplitN(base, "_", 2)
	if len(parts) != 2 {
		t.Fatalf("unexpected format before ext, got: %q", base)
	}
	// Verify the timestamp is parseable
	if _, err := strconv.ParseInt(parts[0], 10, 64); err != nil {
		t.Fatalf("timestamp not integer: %q", parts[0])
	}
	// Verify the suffix is 8 hex characters
	matched, _ := regexp.MatchString(`^[0-9a-f]{8}$`, parts[1])
	if !matched {
		t.Fatalf("suffix not 8 hex chars: %q", parts[1])
	}
}

func TestGeneraTimeBaseFileName_WithExt_NoLeadingDot_And_CasePreserved(t *testing.T) {
	t.Parallel()
	got := GeneraTimeBaseFileName("JPG")
	// Should end with ".JPG" (case preserved)
	if !strings.HasSuffix(got, ".JPG") {
		t.Fatalf("expected suffix .JPG, got %q", got)
	}
	// Verify the prefix format
	base := strings.TrimSuffix(got, ".JPG")
	parts := strings.SplitN(base, "_", 2)
	if len(parts) != 2 {
		t.Fatalf("unexpected format before ext, got: %q", base)
	}
	matched, _ := regexp.MatchString(`^[0-9a-f]{8}$`, parts[1])
	if !matched {
		t.Fatalf("suffix not 8 hex chars: %q", parts[1])
	}
}

func TestGeneraTimeBaseFileName_Uniqueness(t *testing.T) {
	t.Parallel()
	a := GeneraTimeBaseFileName(".bin")
	b := GeneraTimeBaseFileName(".bin")
	if a == b {
		t.Fatalf("expected two generated names to differ, both: %q", a)
	}
	t.Logf("Generated names: %q and %q", a, b)
}
